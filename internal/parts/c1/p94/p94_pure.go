//go:build !arm64 && !amd64

package p94

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p93"
	"unsafe"
)

func Fn2391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, cM, b, aH, Q, aI, aj, aJ, ak, aK, al, aL, am, cN, cO, an int32
	var aM, ao, aN, ap, aO, R, cP, cQ, cR, aq, cS, cT, aP, aQ, ar, as int32
	var cU, at, au, s, t, cV, cW, cX, cY, aR, cZ, c0, o, c, aS, aT int32
	var aU, u, aV, c1, c2, c3, aW, aX, aY, c4, c5, p, S, aZ, a0, a1 int32
	var a2, a3, c6, av, c7, D, a4, a5, c8, c9, da, a6, k, db, a7, dc int32
	var a8, dd, de, g, a9, ba, df, dg, E, dh, di, aw, ax, bb, bc, bd int32
	var be, F, bf, v, bg, bh, h, bi, bj, bk, bl, bm, bn, dj, dk, dl int32
	var dm, bo, bp, bq, br, bs, bt, bu, bv, bw, dn, ay, do, G, bx, by int32
	var dp, dq, dr, bz, l, ds, bA, dt, bB, du, dv, i, bC, bD, dw, dx int32
	var H, dy, dz, az, aA, bE, bF, bG, bH, w, I, bI, bJ, bK, x, bL int32
	var bM, bN, bO, bP, bQ, bR, dA, dB, dC, bS, bT, dD, bU, dE, dF, dG int32
	var dH, J, dI, dJ, bV, d, bW, dK, bX, dL, bY, bZ, dM, dN, dO, dP int32
	var b0, dQ, b1, dR, dS, j, K, dT, dU, aB, aC, b2, b3, b4, b5, L int32
	var y, b6, b7, T, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var U, N, V, W, ck, cl, aD, X, z, Y, Z, cm, cn, aE, aF, co int32
	var cp, cq, aa, ab, cr, cs, e, f, ct, cu, A, B, C, cv, cw, q int32
	var r, cx, cy, n, ac, cz, cA, ad, cB, cC, ae, cD, cE, O, af, dV int32
	var dW, dX, ag, cF, cG, ah, cH, cI, ai, cJ, cK, cL, P int32
	var dY, dZ int64
	_, _ = cR, dX
	aG = 0
	cM = m.G0
	b = cM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aH = m.G1
	dY = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dZ
	if l3 == aG {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto c
	}
	if Q == 0 {
		goto s
	}
	aI = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 82070
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 29282
	cP = m.G16
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, R+106922, b)
	a = m.M
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == 0 {
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cH {
		goto j
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cI
	if cI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cJ {
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	cL = m.G1
	Fn2266(m, cL+81827, 188, cL+777)
	a = m.M
	P = 0
e:
	m.G0 = b + 96
	return P
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ag == 0 {
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cF {
		goto d
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cG
	if cG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 82070
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 29282
	dV = m.G16
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, af+106922, b+32)
	a = m.M
	goto c
ae:
	O = t + 2
	goto b
af:
	O = t + 3
	goto b
ag:
	O = l2 + as
	goto b
f:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto ah
	}
	aS = m.G1
	Fn2266(m, aS+81827, 189, aS+777)
	a = m.M
	n = 0
g:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cz {
		goto l
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cA
	if cA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cB {
		goto m
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC
	if cC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		P = n
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cD {
		P = n
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cE
	if cE != 0 {
		P = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	P = n
	goto e
v:
	aP = 3
	aQ = l2 & aP
	if aQ == aP {
		au = l2
		goto ai
	}
	ar = b + 80 + l2<<2
	as = 0
aj:
	cU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cU == 0 {
		goto ag
	}
	at = as + 1
	if aQ^at != 3 {
		ar = ar + 4
		as = at
		goto aj
	}
	au = l2 + at
ai:
	if uint32(l2) < 3 {
		goto f
	}
	s = b + 80 + au<<2
	t = au
ak:
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	if cV == 0 {
		O = t
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if cW != 0 {
		goto al
	}
	O = t + 1
	goto b
ab:
	aq = 0
	cS = m.G1
	cT = Fn2356(m, l3, aI, b+64, aq, b+80, l2, Q, cS+82070, aq)
	a = m.M
	if cT < aq {
		goto c
	}
	goto v
s:
	if l2 != 3 {
		goto ad
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aM {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aM + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aO {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aO + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	goto f
t:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aL {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aL + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	am = 0
	cN = m.G1
	cO = Fn2356(m, l3, aI, b+64, am, b+80, l2, Q, cN+82070, am)
	a = m.M
	if cO < am {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto v
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	goto t
ac:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aJ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aJ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	goto u
al:
	cX = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if cX == 0 {
		goto ae
	}
	cY = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if cY == 0 {
		goto af
	}
	aR = t + 4
	if aR != 3 {
		s = s + 16
		t = aR
		goto ak
	}
	goto f
ah:
	aT = 189
	aU = 0
	u = m.Env.PyList_New(m, aU)
	a = m.M
	if u != 0 {
		goto as
	}
	U = 0
	N = c
	V = aU
	W = aT
w:
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ck {
		goto x
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cl
	if cl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	aD = 0
	if U == aD {
		aE = V
		aF = aD
		co = W
		goto at
	}
	X = aD
	z = U
	Y = V
	Z = W
n:
	cm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cm {
		goto y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cn
	if cn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	aE = Y
	aF = X
	co = Z
at:
	cp = m.G1
	Fn2266(m, cp+81827, co, cp+777)
	a = m.M
	cq = 0
	if aE != 0 {
		A = aE
		B = aF
		C = cq
		goto h
	}
	q = aF
	r = cq
o:
	if q == 0 {
		n = r
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		n = r
		goto g
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cy
	if cy != 0 {
		n = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	n = r
	goto g
h:
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cv {
		q = B
		r = C
		goto o
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cw
	if cw != 0 {
		q = B
		r = C
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = B
	r = C
	goto o
z:
	A = c
	B = cu
	C = 0
	goto h
a:
	ct = m.G1
	Fn2266(m, ct+81827, f, ct+777)
	a = m.M
	cu = e
	goto z
A:
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		e = p
		f = aa
		goto a
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		e = p
		f = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	e = p
	f = aa
	goto a
as:
	aV = 0
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[2])))
	c3 = m.Env.PyDict_SetItem(m, c, c2, u)
	a = m.M
	if !(aV <= c3) {
		U = u
		N = c
		V = aV
		W = aT
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aY + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	p = 0
	S = m.Env.PyObject_VectorcallMethod(m, c5, b+64, int32(-2147483645), p)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if S == 0 {
		e = p
		f = 190
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
D:
	a3 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[4])))
	av = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[5])))
	c7 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, c6, av, c7)
	a = m.M
	if D == 0 {
		goto av
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		k = D
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a4 + 1
	k = D
E:
	db = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[6])))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if a8 == 0 {
		goto aw
	}
	dd = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, k, a7)
	a = m.M
	g = dd
ax:
	if g != 0 {
		goto ay
	}
	aa = 191
	ab = k
	goto A
av:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto F
	}
	c8 = m.G20
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, a5, c9)
	a = m.M
	if da != 0 {
		goto az
	}
	e = p
	f = 191
	goto a
F:
	a6 = Fn2273(m, av)
	a = m.M
	if a6 != 0 {
		k = a6
		goto E
	}
	e = p
	f = 191
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aw:
	de = m.Env.PyObject_GetAttr(m, k, a7)
	a = m.M
	g = de
	goto ax
ay:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[7])))
	E = Fn2392(m, c, dg)
	a = m.M
	if E == 0 {
		goto aA
	}
	dh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	di = m.G32
	if dh == di {
		goto aB
	}
	F = g
	bf = b + 68
	v = 0
	bg = -2147483647
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	bh = 0
	h = Fn2257(m, F, bf, bg, bh)
	a = m.M
	if v == bh {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto H
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto I
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	if h != 0 {
		goto aD
	}
	e = 0
	f = 191
	goto a
J:
	U = ch
	N = ci
	V = c
	W = cj
	goto w
K:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	if bt == 0 {
		goto i
	}
	bw = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[4])))
	ay = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[5])))
	do = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dn, ay, do)
	a = m.M
	if G == 0 {
		goto aE
	}
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bx {
		l = G
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bx + 1
	l = G
M:
	ds = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[8])))
	dt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bB == 0 {
		goto aF
	}
	du = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, l, bA)
	a = m.M
	i = du
aG:
	if i != 0 {
		goto aH
	}
	aa = 192
	ab = l
	goto A
aA:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	bs = m.G1
	Fn2266(m, bs+81827, 191, bs+777)
	a = m.M
	cu = 0
	goto z
aB:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bb {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bb + 1
aI:
	bc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bc {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bc + 1
aJ:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto O
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	F = aw
	bf = b + 64
	v = ax
	bg = 2
	goto aC
aD:
	dj = m.G26
	if h == dj {
		goto P
	}
	dk = m.G14
	if h == dk {
		goto P
	}
	dl = m.G5
	if h != dl {
		goto aK
	}
P:
	dm = m.G26
	bt = base.B2i32(h == dm)
	goto K
aK:
	bo = 0
	bp = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bo <= bp {
		bt = bp
		goto K
	}
	ch = bo
	ci = h
	cj = 191
	goto J
Q:
	e = 0
	f = 192
	goto a
i:
	dD = m.G33
	bU = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bU {
		goto aL
	}
	dE = m.G33
	*(*int32)(unsafe.Add(a, uint32(dE))) = bU + 1
aL:
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[7])))
	dH = m.G33
	J = Fn2392(m, c, dG)
	a = m.M
	if J != 0 {
		goto aM
	}
	X = 0
	z = dH
	Y = c
	Z = 193
	goto n
aE:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aN
	}
	dp = m.G20
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, by, dq)
	a = m.M
	if dr == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bz = Fn2273(m, ay)
	a = m.M
	if bz == 0 {
		goto Q
	}
	l = bz
	goto M
aF:
	dv = m.Env.PyObject_GetAttr(m, l, bA)
	a = m.M
	i = dv
	goto aG
aH:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto R
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[7])))
	H = Fn2392(m, c, dx)
	a = m.M
	if H == 0 {
		X = 0
		z = i
		Y = c
		Z = 192
		goto n
	}
	dy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dz = m.G32
	if dy == dz {
		goto aO
	}
	w = 0
	I = i
	bI = b + 68
	bJ = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	bK = 0
	x = Fn2257(m, I, bI, bJ, bK)
	a = m.M
	if w == bK {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bL {
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bM
	if bM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	bN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bN {
		goto S
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bO
	if bO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bP {
		goto T
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	if bQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	if x != 0 {
		goto aQ
	}
	e = 0
	f = 192
	goto a
aO:
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bE {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bE + 1
aR:
	bF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bF {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bF + 1
aS:
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto U
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	w = aA
	I = az
	bI = b + 64
	bJ = 2
	goto aP
aQ:
	bR = 0
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[7])))
	dC = m.Env.PyDict_SetItem(m, c, dB, x)
	a = m.M
	if !(bR <= dC) {
		ch = bR
		ci = x
		cj = 192
		goto J
	}
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bS {
		goto i
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bT
	if bT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto i
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[9])))
	bV = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bV
	d = m.Env.PyObject_VectorcallMethod(m, dJ, b+64, int32(-2147483645), int32(0))
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		goto V
	}
	dK = m.G33
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = bX
	if bX != 0 {
		goto V
	}
	dL = m.G33
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
V:
	bY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bY {
		goto W
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bZ
	if bZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	if d == 0 {
		e = 0
		f = 193
		goto a
	}
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[7])))
	dO = m.Env.PyDict_DelItem(m, c, dN)
	a = m.M
	if !(0 <= dO) {
		e = d
		f = 194
		goto a
	}
	dP = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[10])))
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if b1 == 0 {
		goto aT
	}
	dR = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, b0)
	a = m.M
	j = dR
aU:
	if j != 0 {
		goto aV
	}
	e = d
	f = 195
	goto a
aT:
	dS = m.Env.PyObject_GetAttr(m, d, b0)
	a = m.M
	j = dS
	goto aU
aV:
	K = m.Env.PyDict_Copy(m, c)
	a = m.M
	if K == 0 {
		X = d
		z = j
		Y = c
		Z = 195
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dU = m.G32
	if dT == dU {
		goto aW
	}
	L = j
	y = 0
	b6 = b + 68
	b7 = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	T = m.Env.PyObject_VectorcallDict(m, L, b6, b7, K)
	a = m.M
	if y == 0 {
		goto r
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b8 {
		goto r
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto X
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	if cb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
X:
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cc {
		goto Y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cd
	if cd != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	if T != 0 {
		goto aY
	}
	e = d
	f = 195
	goto a
aW:
	aB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b2 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b2 + 1
aZ:
	b3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b3 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b3 + 1
a0:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto Z
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	L = aB
	y = aC
	b6 = b + 64
	b7 = 2
	goto aX
aY:
	ce = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ce {
		goto aa
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cf
	if cf != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(cg <= 1073741823) {
		A = c
		B = d
		C = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cg + 1
	A = c
	B = d
	C = d
	goto h
}
func Fn2405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bg, b, bh, F, G, S, H, bi, bj, l, z, bk, bl, bm, A int32
	var T, h, U, V, bn, I, bo, s, W, B, bp, bq, br, X, Y, Z int32
	var bs, bt, bu, aa, i, bv, ab, bw, ac, bx, by, j, ad, ae, bz, bA int32
	var J, K, af, ag, ah, ai, t, o, aj, ak, al, c, am, an, ao, ap int32
	var aq, bB, bC, ar, as, C, at, bD, au, L, av, aw, u, bE, bF, bG int32
	var bH, ax, ay, bI, bJ, bK, D, az, N, aA, aB, aC, O, v, w, aD int32
	var aE, d, aF, aG, bL, P, g, n, bM, bN, aH, aI, aJ, aK, aL, e int32
	var f, aM, aN, bO, bP, bQ, bR, bS, bT, aO, aP, bU, bV, bW, bX, aQ int32
	var bY, aR, aS, aT, aU, p, q, aV, aW, aX, aY, Q, aZ, a0, a1, a2 int32
	var bZ, a3, a4, b0, b1, b2, k, a5, a6, a7, a8, a9, ba, r, x, bb int32
	var bc, E, bd, be, bf, y int32
	var b3 int64
	_, _, _, _, _ = bm, br, bH, bK, b2
	R = 0
	bg = m.G0
	b = bg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	bh = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b3
	if l3 == R {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B + 41467
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B + 107542
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, B+106922, b+48)
	a = m.M
a:
	bf = m.G1
	Fn2266(m, bf+41432, 329, bf+777)
	a = m.M
	y = 0
c:
	m.G0 = b + 112
	return y
f:
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto p
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		y = r
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		y = r
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		y = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	y = r
	goto c
g:
	r = 0
	x = h
	goto f
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ba = m.G1
	Fn2266(m, ba+41432, 331, ba+777)
	a = m.M
	goto g
b:
	if k == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	a7 = m.G1
	Fn2266(m, a7+41432, 331, a7+777)
	a = m.M
	goto g
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bZ = Fn2359(m)
	a = m.M
	if bZ != 0 {
		k = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	a3 = m.G1
	if g != 0 {
		goto I
	}
	a4 = 29282
J:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3 + a4
	b0 = m.G34
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, a3+55781, b+32)
	a = m.M
	k = g
	goto b
t:
	if 1073741823 < Q {
		goto u
	}
	aZ = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	r = aY
	x = f
	goto f
i:
	aX = m.G1
	Fn2266(m, aX+41432, 331, aX+777)
	a = m.M
	goto g
j:
	bv = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[13])))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ac == 0 {
		goto K
	}
	bx = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, i, ab)
	a = m.M
	j = bx
L:
	if j != 0 {
		goto M
	}
	p = 0
	q = i
k:
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		k = p
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		k = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = p
	goto b
N:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto O
	}
	bs = m.G20
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, Z, bt)
	a = m.M
	if bu == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	aa = Fn2273(m, I)
	a = m.M
	if aa == 0 {
		goto i
	}
	i = aa
	goto j
P:
	if l == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
l:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
Q:
	V = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	I = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12])))
	bo = *(*int32)(unsafe.Add(a, uint32(I)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bn, I, bo)
	a = m.M
	if s == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		i = s
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
	i = s
	goto j
n:
	if l2 != 1 {
		goto H
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	h = A
	goto l
o:
	H = 0
	bi = m.G1
	bj = Fn2356(m, l3, l1+l2<<2, b+104, H, b+100, l2, F, bi+41467, H)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bj < H {
		goto P
	}
	if l2 != 0 {
		h = l
		goto l
	}
	if l != 0 {
		h = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z + 41467
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z + 107542
	bk = m.G16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, z+106922, b+80)
	a = m.M
	goto a
G:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	goto o
K:
	by = m.Env.PyObject_GetAttr(m, i, ab)
	a = m.M
	j = by
	goto L
M:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto v
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	bz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bA = m.G32
	if bz == bA {
		goto T
	}
	t = j
	o = 0
	aj = b + 108
	ak = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	al = 0
	c = Fn2257(m, t, aj, ak, al)
	a = m.M
	if o == al {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto m
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto w
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if c == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G13
	if aq == bB {
		goto V
	}
	bC = m.G11
	if aq != bC {
		goto W
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar != 2 {
		u = ar
		goto x
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < at {
		au = as
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = at + 1
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = bD
X:
	L = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if av <= 1073741823 {
		aB = C
		aC = av
		O = L
		goto y
	}
	v = C
	w = L
z:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		e = v
		f = w
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE == 0 {
		aJ = v
		aK = c
		aL = w
		goto A
	}
	e = v
	f = w
e:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[14])))
	if bP == 0 {
		goto C
	}
	bQ = m.G26
	if f == bQ {
		goto D
	}
	bR = m.G14
	if f == bR {
		goto D
	}
	bS = m.G5
	if f != bS {
		goto Y
	}
D:
	bT = m.G26
	aP = base.B2i32(f == bT)
Z:
	if aP == 0 {
		goto C
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[15])))
	bW = m.G12
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	Fn2299(m, bX, bV, 0)
	a = m.M
aa:
	aQ = m.G1
	Fn2266(m, aQ+41432, 332, aQ+777)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = 0
	Q = bY
	goto t
T:
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
ab:
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto E
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	t = J
	o = K
	aj = b + 104
	ak = 2
	goto U
ad:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		p = g
		q = d
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		p = g
		q = d
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = g
	q = d
	goto k
A:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	e = aJ
	f = aL
	goto e
W:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto F
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(bL)+112))
	g = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if g != 0 {
		goto ae
	}
	a0 = 0
	goto r
y:
	*(*int32)(unsafe.Add(a, uint32(O))) = aC + 1
	v = aB
	w = O
	goto z
af:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = az + 1
ag:
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741824 <= aA {
		v = D
		w = N
		goto z
	}
	aB = D
	aC = aA
	O = N
	goto y
x:
	if u < 3 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	bE = m.G1
	bF = m.G34
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, bE+107006, b)
	a = m.M
	goto d
V:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw == 2 {
		goto af
	}
	u = aw
	goto x
ah:
	if u < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	ax = m.G1
	if u != 0 {
		goto ai
	}
	ay = 29282
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax + ay
	bI = m.G34
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, ax+55781, b+16)
	a = m.M
	goto d
ai:
	ay = 107542
	goto aj
ae:
	n = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if n == 0 {
		a0 = 1
		goto r
	}
	bM = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bN = Fn2357(m, bM)
	a = m.M
	if bN < 0 {
		goto ad
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		e = g
		f = n
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		e = g
		f = n
		goto e
	}
	aJ = g
	aK = d
	aL = n
	goto A
C:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR <= 1073741823 {
		goto ak
	}
	r = e
	x = f
	goto f
Y:
	aO = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aO < 0 {
		goto aa
	}
	aP = aO
	goto Z
ak:
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	aY = e
	Q = aS
	goto t
I:
	a4 = 107542
	goto J
}
func Fn4024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bo, b, bp, e, s, t, P, u, Q, v, bq, br, bs, w, R int32
	var bt, bu, S, bv, bw, bx, by, T, bz, bA, bB, bC, U, bD, bE, bF int32
	var bG, V, bH, bI, bJ, bK, W, bL, bM, bN, bO, x, X, bP, bQ, Y int32
	var bR, bS, bT, bU, Z, bV, bW, bX, bY, aa, bZ, b0, b1, b2, ab, b3 int32
	var b4, b5, b6, ac, b7, b8, b9, ca, ad, cb, cc, cd, ce, ae, cf, cg int32
	var ch, ci, af, cj, ck, cl, cm, ag, cn, co, cp, cq, ah, cr, cs, ct int32
	var y, ai, cu, cv, aj, cw, cx, cy, cz, ak, cA, cB, cC, cD, al, cE int32
	var cF, am, i, an, j, ao, cG, ap, cH, aq, k, ar, cI, as, cJ, at int32
	var l, cK, z, cL, A, au, B, av, cM, C, aw, cN, cO, ax, cP, cQ int32
	var cR, cS, ay, cT, cU, cV, cW, az, cX, cY, cZ, c0, aA, c1, c2, c3 int32
	var c4, aB, c5, c6, c7, c8, D, aC, c9, da, aD, db, dc, dd, de, aE int32
	var df, dg, dh, di, aF, dj, dk, dl, dm, aG, dn, do, dp, dq, aH, dr int32
	var ds, dt, du, aI, dv, dw, dx, dy, aJ, dz, dA, dB, dC, aK, dD, dE int32
	var dF, dG, aL, dH, dI, dJ, dK, aM, dL, dM, dN, E, aN, dO, dP, aO int32
	var dQ, dR, dS, dT, aP, dU, dV, dW, dX, aQ, dY, dZ, aR, n, aS, F int32
	var aT, d0, aU, d1, aV, G, aW, d2, aX, d3, aY, o, d4, d5, d6, f int32
	var g, h, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, aZ, H, eu, a0, ev, ew, c int32
	var I, a1, J, ex, d, a2, ey, ez, a3, a4, a5, a6, a7, a8, a9, K int32
	var ba, bb, bc, bd, be, L, p, bf, bg, bh, bi, q, eA, eB, eC, N int32
	var r, bj, bk, bl, bm, bn int32
	_, _ = d6, eC
	O = 0
	bo = m.G0
	b = bo - 288
	m.G0 = b
	base.MemoryFill(m, b+176, O, int32(104))
	bp = m.G1
	base.MemoryCopy(m, b+64, bp+764800, int32(108))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 74572
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, o+106922, b)
	a = m.M
c:
	N = 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(b+176+N)))
	if r == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bl = N + 4
	if bl != 104 {
		N = bl
		goto o
	}
	bm = m.G1
	Fn3811(m, bm+74543, 4632, bm+1634)
	a = m.M
	bn = 0
p:
	m.G0 = b + 288
	return bn
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 74572
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29282
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, q+106922, b+32)
	a = m.M
	goto c
b:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+216))
	el = *(*int32)(unsafe.Add(a, uint32(b)+212))
	em = *(*int32)(unsafe.Add(a, uint32(b)+208))
	en = *(*int32)(unsafe.Add(a, uint32(b)+204))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	er = *(*int32)(unsafe.Add(a, uint32(b)+188))
	es = *(*int32)(unsafe.Add(a, uint32(b)+184))
	et = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aZ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[17])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if a0 == 0 {
		goto q
	}
	ev = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, H, aZ)
	a = m.M
	c = ev
r:
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		J = I
		goto s
	}
	a1 = I + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	J = a1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ex = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[18])))
	if d == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
u:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[19])))
	a3 = m.Env.PyObject_VectorcallMethod(m, ez, b+64, int32(-2147483646), d)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if a3 == 0 {
		goto a
	}
	be = a3
v:
	L = 0
w:
	p = *(*int32)(unsafe.Add(a, uint32(b+176+L)))
	if p == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	bh = L + 4
	if bh != 104 {
		L = bh
		goto w
	}
	bn = be
	goto p
f:
	if l2 != 2 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	cM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cM != 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
z:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cN != 0 {
		goto B
	}
	cO = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ax {
		goto C
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = ax + 1
C:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cQ
B:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cR != 0 {
		goto D
	}
	cS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ay {
		goto E
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = ay + 1
E:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cU
D:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cV != 0 {
		goto F
	}
	cW = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < az {
		goto G
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = az + 1
G:
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cY
F:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cZ != 0 {
		goto H
	}
	c0 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aA {
		goto I
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aA + 1
I:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
H:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c3 != 0 {
		goto J
	}
	c4 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aB {
		goto K
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aB + 1
K:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c6
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c7 != 0 {
		goto L
	}
	c8 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[16])))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = D
L:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c9 != 0 {
		goto N
	}
	da = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aD {
		goto O
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aD + 1
O:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dc
N:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dd != 0 {
		goto P
	}
	de = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aE {
		goto Q
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = aE + 1
Q:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
P:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dh != 0 {
		goto R
	}
	di = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aF {
		goto S
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aF + 1
S:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dk
R:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dl != 0 {
		goto T
	}
	dm = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aG {
		goto U
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aG + 1
U:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = do
T:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dp != 0 {
		goto V
	}
	dq = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aH {
		goto W
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = aH + 1
W:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ds
V:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dt != 0 {
		goto X
	}
	du = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aI {
		goto Y
	}
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(dv))) = aI + 1
Y:
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dw
X:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dx != 0 {
		goto Z
	}
	dy = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aJ {
		goto aa
	}
	dz = m.G14
	*(*int32)(unsafe.Add(a, uint32(dz))) = aJ + 1
aa:
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dA
Z:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dB != 0 {
		goto ab
	}
	dC = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < aK {
		goto ac
	}
	dD = m.G14
	*(*int32)(unsafe.Add(a, uint32(dD))) = aK + 1
ac:
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dE
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dF != 0 {
		goto ad
	}
	dG = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < aL {
		goto ae
	}
	dH = m.G14
	*(*int32)(unsafe.Add(a, uint32(dH))) = aL + 1
ae:
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dI
ad:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dJ != 0 {
		goto af
	}
	dK = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < aM {
		goto ag
	}
	dL = m.G26
	*(*int32)(unsafe.Add(a, uint32(dL))) = aM + 1
ag:
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dM
af:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dN != 0 {
		goto ah
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = E
ah:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dO != 0 {
		goto aj
	}
	dP = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < aO {
		goto ak
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aO + 1
ak:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dR
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dS != 0 {
		goto al
	}
	dT = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < aP {
		goto am
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = aP + 1
am:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dV
al:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dW != 0 {
		goto an
	}
	dX = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < aQ {
		goto ao
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = aQ + 1
ao:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dZ
an:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aR != 0 {
		F = aR
		goto ap
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	F = n
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aT != 0 {
		G = aT
		goto ar
	}
	d0 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < aU {
		goto as
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = aU + 1
as:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aV
	G = aV
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aW != 0 {
		f = aW
		g = G
		h = F
		goto b
	}
	d2 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < aX {
		goto at
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = aX + 1
at:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aY
	f = aY
	g = G
	h = F
	goto b
g:
	v = 0
	bq = m.G1
	br = Fn3972(m, l3, l1+l2<<2, b+64, v, b+176, l2, s, bq+74572, v)
	a = m.M
	if br < v {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bs != 0 {
		goto au
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = w
au:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bt != 0 {
		goto aw
	}
	bu = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < S {
		goto ax
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = S + 1
ax:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bw
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bx != 0 {
		goto ay
	}
	by = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < T {
		goto az
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = T + 1
az:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bA
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bB != 0 {
		goto aA
	}
	bC = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < U {
		goto aB
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = U + 1
aB:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bF != 0 {
		goto aC
	}
	bG = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < V {
		goto aD
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = V + 1
aD:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bI
aC:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bJ != 0 {
		goto aE
	}
	bK = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < W {
		goto aF
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = W + 1
aF:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bM
aE:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bN != 0 {
		goto aG
	}
	bO = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[16])))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bP != 0 {
		goto aI
	}
	bQ = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Y {
		goto aJ
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = Y + 1
aJ:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bS
aI:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bT != 0 {
		goto aK
	}
	bU = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Z {
		goto aL
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = Z + 1
aL:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
aK:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bX != 0 {
		goto aM
	}
	bY = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aa {
		goto aN
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aa + 1
aN:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b1 != 0 {
		goto aO
	}
	b2 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ab {
		goto aP
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = ab + 1
aP:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b4
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if b5 != 0 {
		goto aQ
	}
	b6 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ac {
		goto aR
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = ac + 1
aR:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b8
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if b9 != 0 {
		goto aS
	}
	ca = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ad {
		goto aT
	}
	cb = m.G26
	*(*int32)(unsafe.Add(a, uint32(cb))) = ad + 1
aT:
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cc
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cd != 0 {
		goto aU
	}
	ce = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ae {
		goto aV
	}
	cf = m.G14
	*(*int32)(unsafe.Add(a, uint32(cf))) = ae + 1
aV:
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cg
aU:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ch != 0 {
		goto aW
	}
	ci = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < af {
		goto aX
	}
	cj = m.G14
	*(*int32)(unsafe.Add(a, uint32(cj))) = af + 1
aX:
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ck
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cl != 0 {
		goto aY
	}
	cm = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ag {
		goto aZ
	}
	cn = m.G14
	*(*int32)(unsafe.Add(a, uint32(cn))) = ag + 1
aZ:
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cp != 0 {
		goto a0
	}
	cq = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ah {
		goto a1
	}
	cr = m.G26
	*(*int32)(unsafe.Add(a, uint32(cr))) = ah + 1
a1:
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cs
a0:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ct != 0 {
		goto a2
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
a2:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cu != 0 {
		goto a4
	}
	cv = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aj {
		goto a5
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aj + 1
a5:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cx
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cy != 0 {
		goto a6
	}
	cz = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ak {
		goto a7
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = ak + 1
a7:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cB
a6:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cC != 0 {
		goto a8
	}
	cD = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < al {
		goto a9
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = al + 1
a9:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cF
a8:
	am = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if am != 0 {
		j = am
		goto ba
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i
	j = i
ba:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ao != 0 {
		k = ao
		goto bc
	}
	cG = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ap {
		goto bd
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = ap + 1
bd:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aq
	k = aq
bc:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ar != 0 {
		l = ar
		goto be
	}
	cI = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < as {
		goto bf
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = as + 1
bf:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = at
	l = at
be:
	if 1 < uint32(l2) {
		f = l
		g = k
		h = j
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if cK == 0 {
		bi = l2
		goto i
	}
	z = l2 + 1
	if z == 2 {
		f = l
		g = k
		h = j
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+176+z<<2)))
	if cL == 0 {
		bi = z
		goto i
	}
	f = l
	g = k
	h = j
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Q {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Q + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	goto g
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	goto h
q:
	ew = m.Env.PyObject_GetAttr(m, H, aZ)
	a = m.M
	c = ew
	goto r
a:
	bd = m.G1
	Fn3811(m, bd+74543, 5003, bd+1634)
	a = m.M
	be = 0
	goto v
t:
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		bb = K
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba
bi:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn4674(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, e, A, ag, B, j, C, D, E, F, ah, ai, G, H, aj int32
	var o, I, J, ak, f, b, al, d, am, an, ao, h, p, q, K, L int32
	var r, s, N, t, ap, u, O, aq, P, v, Q, w, x, R, S, y int32
	var T, ar, c, k, as, at, U, l, i, V, W, X, au, Y, av, n int32
	var Z, aa, z, aw, ab, ax, ay, az, ac, ad, aA, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	Fn4676(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
l:
	ag = Fn4691(m, e)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == B {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ag != 0 {
		goto m
	}
k:
	ah = m.G35
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetNone(m, ai)
	a = m.M
m:
	G = 0
	H = 1
	aj = Fn4679(m, l0, G, l1, H)
	a = m.M
	switch aj + H {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = av
p:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	z = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[21])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 11586
r:
	if ab == ax {
		goto s
	}
	ad = ac
t:
	m.Env.PyErr_SetString(m, az, z+ad)
	a = m.M
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aA)
	goto j
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = m.G5
	if X != au {
		n = X
		goto p
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Y)
	return Y
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if J == I {
		g = G
		goto b
	}
	ak = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	b = *(*int32)(unsafe.Add(a, uint32(J)+4))
	al = m.G15
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	if b == d {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if -1 < an {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if ao&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if K != f {
		q = K
		goto w
	}
	c = h
a:
	k = c
e:
	U = k
y:
	if U == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		g = i
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	as = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if as != 0 {
		goto d
	}
	at = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	U = at
	goto y
u:
	P = 1
	if b == d {
		c = P
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= Q {
		goto A
	}
	k = 0
	goto e
x:
	ap = m.G23
	if f == ap {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if O != d {
		u = O
		goto B
	}
	c = h
	goto a
v:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= L) {
		k = 0
		goto e
	}
	r = p + 16
	s = L + -1
D:
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(N == f) | base.B2i32(N == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	aq = m.G23
	k = base.B2i32(d == aq)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if T != d {
		y = T
		goto E
	}
	c = P
	goto a
A:
	w = v + 16
	x = Q + -1
G:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(R == d)
	if R == d {
		c = S
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = S
	goto a
F:
	ar = m.G23
	c = base.B2i32(d == ar)
	goto a
q:
	ac = 11580
	goto r
s:
	ad = 11618
	goto t
}
func Fn4685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aC, b, aD, aE, c, H, aF, d, aG, aH, aI, aJ, I, aK, J, u int32
	var K, v, w, L, N, x, O, aL, k, P, y, z, Q, aM, R, A int32
	var g, aN, aO, aP, p, B, S, C, T, aQ, U, D, V, aR, W, l int32
	var E, aS, q, aT, X, Y, Z, r, aa, ab, ac, F, aU, aV, ad, aW int32
	var aX, aY, ae, aZ, a0, a1, f, af, ag, a2, ah, a3, ai, a4, a5, a6 int32
	var aj, a7, a8, a9, ba, ak, al, bb, e, am, an, h, ao, ap, bc, G int32
	var s, aq, ar, bd, be, n, as, bf, at, au, bg, i, bh, bi, bj, av int32
	var aw, ax, t, bk, j, bl, bm, bn, ay, az, aA, aB, o int32
	_, _ = a1, be
	aC = m.G0
	b = aC - 32
	m.G0 = b
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	if aD == 0 {
		goto u
	}
	Fn4676(m, l0)
	a = m.M
a:
	o = 0
f:
	m.G0 = b + 32
	return o
u:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
v:
	aF = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aF)))
	if l1 == d {
		q = 1
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if -1 < aH {
		goto j
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aI&64 == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aJ)+84))
	if -1 < I {
		goto n
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aK&64 == 0 {
		goto n
	}
	J = 1
	if l1 == d {
		k = J
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if u == 0 {
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= K {
		goto x
	}
	P = 0
y:
	q = P
i:
	if l5 == 0 {
		goto o
	}
	if q == 0 {
		goto o
	}
	aT = Fn4691(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Z
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == Z {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	if 0 <= aT {
		goto h
	}
z:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	bk = Fn4679(m, l0, t, b, t)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	switch bk {
	case 0:
		goto A
	case 1:
		o = j
		goto f
	default:
		goto a
	}
q:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto a
h:
	Fn4693(m, l1, l2, l3, 0)
	a = m.M
	goto z
j:
	aS = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	q = aS
	goto i
n:
	if I&67108864 == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= y {
		goto B
	}
	E = 0
r:
	q = E
	goto i
b:
	P = k
	goto y
w:
	x = l1
C:
	if x == 0 {
		goto D
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if O != d {
		x = O
		goto C
	}
	k = J
	goto b
x:
	v = u + 16
	w = K + -1
E:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	N = base.B2i32(L == d)
	if L == d {
		k = N
		goto b
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto E
	}
	k = N
	goto b
D:
	aL = m.G23
	k = base.B2i32(d == aL)
	goto b
B:
	z = d + 16
	Q = y
F:
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if l1 == aM {
		goto G
	}
	R = Q + -1
	if R != 0 {
		z = z + 4
		Q = R
		goto F
	}
	A = 0
H:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+A<<2)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	if -1 < aO {
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aP&64 == 0 {
		goto c
	}
	p = 1
	if l1 == g {
		l = p
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if B == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if S < 1 {
		goto c
	}
	C = B + 16
	T = S
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aQ == g {
		l = p
		goto d
	}
	U = T + -1
	if U == 0 {
		goto c
	}
	C = C + 4
	T = U
	goto J
G:
	E = 1
	goto r
d:
	E = l
	goto r
K:
	l = 0
	goto d
c:
	W = A + 1
	if W != y {
		A = W
		goto H
	}
	goto K
I:
	D = l1
L:
	if D == 0 {
		goto M
	}
	V = *(*int32)(unsafe.Add(a, uint32(D)+128))
	if V != g {
		D = V
		goto L
	}
	l = p
	goto d
M:
	aR = m.G23
	if g == aR {
		l = p
		goto d
	}
	goto c
o:
	ac = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[22])))
	if F == aU {
		goto N
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[21])))
	if F != aV {
		goto O
	}
N:
	ad = Fn4685(m, c, l1, l2, l3, l4, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	h = ad
g:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if h == 0 {
		goto P
	}
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bc)
	o = h
	goto f
Q:
	Fn4680(m, l0)
	a = m.M
	goto h
O:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[23])))
	if F == aX {
		aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn4685(m, aY, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		h = ae
		goto g
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[24])))
	a1 = m.Env.PyObject_GetOptionalAttr(m, c, a0, b)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto Q
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ah)
	o = ah
	goto f
R:
	if l4 == 0 {
		goto S
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a3)+64))
	if ai != 0 {
		goto T
	}
	a4 = m.Env.PyObject_Call(m, f, l4, int32(0))
	a = m.M
	e = a4
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		h = e
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		h = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = e
	goto g
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	al = 0
	bb = Fn4655(m, f, b|4, ak+base.B2i32(l3 != al)|-2147483648, al)
	a = m.M
	e = bb
	goto e
T:
	a5 = m.G1
	a6 = m.Env.Py_EnterRecursiveCall(m, a5+14230)
	a = m.M
	if a6 != 0 {
		e = 0
		goto e
	}
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, f, l4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aj != 0 {
		e = aj
		goto e
	}
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 != 0 {
		e = 0
		goto e
	}
	a8 = m.G1
	a9 = m.G24
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+53211)
	a = m.M
	e = 0
	goto e
U:
	ak = 2
	goto V
P:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == G {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	bd = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	be = Fn4692(m, bd, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	as = 0
	bf = Fn4679(m, l0, n, b+28, as)
	a = m.M
	if n == as {
		goto m
	}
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
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bg)
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch bf {
	case 0:
	case 1:
		o = i
		goto f
	default:
		goto a
	}
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[20])))
	av = 0
	Fn4683(m, i, base.B2i32(bi == bj), av)
	a = m.M
	if i == av {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax == 0 {
		aB = i
		goto q
	}
	goto a
A:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[20])))
	ay = 0
	Fn4683(m, j, base.B2i32(bm == bn), ay)
	a = m.M
	if j == ay {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto a
	}
	aB = j
	goto q
}
func Fn4691(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, e, y, z, A, B, C, D, E, k, F, g, h, l int32
	var n, G, H, I, J, K, L, N, O, P, f, i, Q, o, p, q int32
	var r, c, s, t, R, d, j, u, v int32
	_ = P
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	x = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22])))
	if e != y {
		goto e
	}
	z = Fn4674(m, l0, b+4)
	a = m.M
	c = z
a:
	s = -1
	if c == s {
		goto f
	}
	t = 0
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = R
	j = t
c:
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	m.G0 = b + 16
	return j
e:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[21])))
	if e == B {
		C = Fn4674(m, l0, b+4)
		a = m.M
		c = C
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[23])))
	if e != E {
		goto h
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = Fn4674(m, F, b+8)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == k {
		c = g
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < l {
		c = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	if n != 0 {
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = g
	goto a
h:
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[25])))
	if e == H {
		I = Fn4695(m, l0, b)
		a = m.M
		d = I
		j = 0
		goto c
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[26])))
	if e == K {
		L = Fn4696(m, l0, b)
		a = m.M
		d = L
		j = 0
		goto c
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[27])))
	P = m.Env.PyObject_GetOptionalAttr(m, l0, O, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto i
	}
	i = 0
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = 0
	p = Fn4655(m, f, b+8|4, -2147483648, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if p != 0 {
		c = o
		goto a
	}
	c = -1
	goto a
f:
	t = s
	goto g
}
func Fn4695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G35
	k = Fn4700(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G15
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G35
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G63
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+11618)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G23
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G23
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G23
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G23
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G23
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn4696(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G35
	k = Fn4701(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G15
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G35
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G63
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+11618)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G23
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G23
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G23
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G23
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G23
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn4700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, p, q, r, s, t, c, u, e, v, w, x, f, g, d int32
	var y, h, z, i, j, A, B, C, D, E, k, F, l, n int32
	_ = x
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch p {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = q
f:
	d = 0
	switch l2 + -1 {
	case 0:
		i = d
		j = d
		goto a
	case 1:
		h = d
		goto b
	case 2:
		goto g
	default:
	}
	C = m.G1
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.Env.PyErr_SetString(m, E, C+16658)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn4702(m, F, k, 0)
	a = m.M
	if l != 0 {
		n = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
c:
	n = 0
i:
	m.G0 = b + 16
	return n
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+70)))
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 7271
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+59296, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+107133)
	a = m.M
	goto c
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+70)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	g = c
	goto f
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = Fn4685(m, g, A, i, j, 0, 1)
	a = m.M
	k = B
	goto h
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = z
	j = h
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = y
	goto b
}
func Fn4701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, i, Z, aa, ab, ac, ad, l, ae, af, y, z, ag, ah, ai, A int32
	var B, n, aj, C, ak, D, E, al, f, am, an, ao, ap, aq, ar, as int32
	var F, at, G, au, H, av, I, J, aw, K, L, ax, ay, az, N, aA int32
	var j, b, aB, g, aC, d, aD, aE, aF, h, o, p, O, P, q, r int32
	var Q, s, aG, t, R, aH, S, u, T, v, w, U, V, x, W, aI int32
	var c, k, aJ, aK, X, aL, aM, e int32
	_ = ai
	Y = m.G0
	i = Y - 16
	m.G0 = i
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch Z {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = aa
m:
	n = 0
	switch l2 + -1 {
	case 0:
		D = n
		E = n
		goto e
	case 1:
		C = n
		goto f
	case 2:
		goto n
	default:
	}
	aq = m.G1
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+16658)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn4702(m, au, G, 0)
	a = m.M
	if H != 0 {
		e = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+70)) = uint8(I)
	e = I
b:
	m.G0 = i + 16
	return e
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l)+70)))
	if ae == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = m.G1
	if af != 0 {
		goto q
	}
	z = 65178
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+59296, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+107047)
	a = m.M
	e = 0
	goto b
p:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+70)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	B = l
	goto m
q:
	z = 5348
	goto r
h:
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	if b == 0 {
		e = j
		goto b
	}
	aB = m.G63
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = m.G35
	if b == g {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	if b == d {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if -1 < aE {
		goto i
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aF&64 == 0 {
		goto i
	}
	if g == 0 {
		goto s
	}
	h = 1
	if b == g {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto t
	}
	p = b
u:
	if p == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if O != g {
		p = O
		goto u
	}
	c = h
a:
	k = c
d:
	X = k
w:
	if X == 0 {
		e = j
		goto b
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetNone(m, aM)
	a = m.M
	e = j
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	N = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aA)+70)) = uint8(N)
	j = N
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	J = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aw)+70)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ax = m.G1
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+11580)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn4685(m, B, al, D, E, 0, 1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am != 0 {
		G = f
		goto o
	}
	if f == 0 {
		goto g
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[28])))
	if ao == ap {
		goto x
	}
	j = f
	goto h
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = ak
	E = C
	goto e
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = aj
	goto f
i:
	aJ = m.Env.PyErr_GivenExceptionMatches(m, b, g)
	a = m.M
	if aJ != 0 {
		goto c
	}
	aK = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	X = aK
	goto w
s:
	S = 1
	if b == d {
		c = S
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= T {
		goto z
	}
	k = 0
	goto d
v:
	aG = m.G23
	if g == aG {
		c = h
		goto a
	}
	t = b
A:
	if t == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if R != d {
		t = R
		goto A
	}
	c = h
	goto a
t:
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= P) {
		k = 0
		goto d
	}
	q = o + 16
	r = P + -1
C:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(Q == g) | base.B2i32(Q == d)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	c = s
	goto a
B:
	aH = m.G23
	k = base.B2i32(d == aH)
	goto d
y:
	x = b
D:
	if x == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if W != d {
		x = W
		goto D
	}
	c = S
	goto a
z:
	v = u + 16
	w = T + -1
F:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = base.B2i32(U == d)
	if U == d {
		c = V
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto F
	}
	c = V
	goto a
E:
	aI = m.G23
	c = base.B2i32(d == aI)
	goto a
}
func Fn6887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cQ, b, aP, cR, av, S, cS, cT, d, i, aQ, aR, cU, cV, cW, cX int32
	var cY, aS, aT, aw, cZ, c0, c1, c2, c3, C, c4, ax, c5, c6, c7, c8 int32
	var c9, T, da, db, dc, aU, p, dd, de, df, dg, dh, ay, aV, aW, aX int32
	var aY, aZ, di, az, dj, D, a0, a1, dk, dl, dm, a2, q, dn, a3, do int32
	var a4, dp, dq, j, aA, a5, a6, a7, a8, dr, ds, g, a9, aB, ba, bb int32
	var bc, dt, E, du, dv, aC, dw, dx, dy, bd, r, dz, dA, dB, dC, dD int32
	var aD, be, bf, dE, F, bg, bh, bi, bj, bk, bl, dF, aE, dG, G, bm int32
	var bn, dH, dI, dJ, bo, s, dK, bp, dL, bq, dM, dN, k, br, bs, bt int32
	var dO, dP, l, bu, aF, bv, bw, bx, dQ, dR, dS, dT, by, H, I, bz int32
	var bA, bB, bC, bD, bE, dU, aG, dV, J, bF, bG, dW, dX, dY, bH, t int32
	var dZ, bI, d0, bJ, d1, d2, e, bK, bL, bM, aH, d3, bN, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, U, h, bO, ef, aI, eg, K, bP int32
	var bQ, eh, ei, ej, bR, u, V, bS, f, bT, bU, aJ, ek, bV, bW, el int32
	var em, en, eo, ep, eq, er, es, et, eu, ev, W, ew, aK, X, bX, n int32
	var aL, ex, ey, ez, bY, eA, eB, bZ, b0, b1, b2, b3, A, b4, b5, b6 int32
	var b7, eC, eD, aM, aN, b8, b9, ca, cb, B, v, cc, cd, ce, eE, w int32
	var cf, Y, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, aO, Z, aa, ab, ac, ad, ae, L, af, ag, ah, ai, cw, cx int32
	var aj, ak, al, am, an, cy, cz, N, O, P, Q, ao, ap, aq, ar, cA int32
	var cB, x, y, z, cC, cD, cE, cF, cG, cH, c, cI, o, as, cJ, cK int32
	var at, cL, cM, au, cN, cO, cP, R int32
	var eF int64
	_, _, _ = cY, c2, dc
	cQ = m.G0
	b = cQ - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aP = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
	eF = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eF
	if l3 == 0 {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto c
	}
	if av == 0 {
		goto v
	}
	if l2 != 0 {
		goto w
	}
	S = 0
	cS = m.G1
	cT = Fn6687(m, l3, l1+l2<<2, b+80, S, b+56, S, av, cS+40337, S)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cT < S {
		goto ae
	}
	if d != 0 {
		goto af
	}
	aQ = b + 80
ag:
	aR = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR + 40337
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cV
	cW = m.G16
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, aR+97034, b+48)
	a = m.M
ae:
	if d == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	au = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au == 0 {
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cN {
		goto k
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cO
	if cO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
k:
	cP = m.G1
	Fn6255(m, cP+40321, 2254, cP+2714)
	a = m.M
	R = 0
d:
	m.G0 = b + 112
	return R
b:
	as = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if as == 0 {
		goto l
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cJ {
		goto l
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cK
	if cK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
l:
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if at == 0 {
		R = o
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cL {
		R = o
		goto d
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cM
	if cM != 0 {
		R = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	R = o
	goto d
a:
	cI = m.G1
	Fn6255(m, cI+40321, c, cI+2714)
	a = m.M
	o = 0
	goto b
e:
	aZ = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[32])))
	az = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[33])))
	dj = *(*int32)(unsafe.Add(a, uint32(az)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, di, az, dj)
	a = m.M
	if D == 0 {
		goto ah
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		q = D
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a0 + 1
	q = D
x:
	dn = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[34])))
	do = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if a4 == 0 {
		goto ai
	}
	dp = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, q, a3)
	a = m.M
	j = dp
aj:
	if j != 0 {
		goto ak
	}
	aA = 0
	aj = aA
	ak = q
	al = 2261
	am = aA
	an = aA
al:
	cy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cy {
		N = aj
		O = al
		P = am
		Q = an
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cz
	if cz != 0 {
		N = aj
		O = al
		P = am
		Q = an
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	N = aj
	O = al
	P = am
	Q = an
m:
	if P == 0 {
		x = N
		y = O
		z = Q
		goto n
	}
	ao = N
	ap = O
	aq = P
	ar = Q
am:
	cA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cA {
		x = ao
		y = ap
		z = ar
		goto n
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cB
	if cB != 0 {
		x = ao
		y = ap
		z = ar
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	x = ao
	y = ap
	z = ar
n:
	if z == 0 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	if x == 0 {
		c = y
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		c = y
		goto a
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		c = y
		goto a
	}
	cG = x
	cH = y
an:
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	c = cH
	goto a
y:
	if aX == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		o = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aY + 1
	o = i
	goto b
f:
	aU = 2259
	p = m.Env.PyObject_RichCompare(m, i, C, int32(3))
	a = m.M
	if p == 0 {
		c = aU
		goto a
	}
	dd = m.G26
	if p == dd {
		goto z
	}
	de = m.G14
	if p == de {
		goto z
	}
	df = m.G5
	if p != df {
		goto ao
	}
z:
	dg = m.G26
	ay = base.B2i32(p == dg)
ap:
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if ay < 0 {
		c = aU
		goto a
	}
	aX = ay
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T + 40337
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T + 29282
	da = m.G16
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, T+106922, b+16)
	a = m.M
	goto c
aq:
	c3 = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[35])))
	c4 = m.G5
	if C == c4 {
		goto ar
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c5 = m.G25
	if ax == c5 {
		goto f
	}
	c6 = m.G27
	if ax != c6 {
		goto as
	}
	if i == C {
		goto e
	}
	goto f
v:
	if l2 != 0 {
		goto w
	}
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 40337
	cZ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cZ
	c0 = m.G16
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, aw+97034, b)
	a = m.M
	goto c
af:
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if i != 0 {
		goto aq
	}
	aQ = b + 80 | 4
	goto ag
ar:
	c9 = m.G5
	if i != c9 {
		goto f
	}
	goto e
as:
	c7 = m.G33
	if ax != c7 {
		goto f
	}
	if i == C {
		goto e
	}
	c8 = m.Env.PyUnicode_Equal(m, i, C)
	a = m.M
	aX = base.B2i32(c8 == 0)
	goto y
ao:
	dh = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	ay = dh
	goto ap
ah:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto B
	}
	dk = m.G20
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, a1, dl)
	a = m.M
	if dm != 0 {
		goto at
	}
	c = 2261
	goto a
B:
	a2 = Fn6258(m, az)
	a = m.M
	if a2 != 0 {
		q = a2
		goto x
	}
	c = 2261
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ai:
	dq = m.Env.PyObject_GetAttr(m, q, a3)
	a = m.M
	j = dq
	goto aj
ak:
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
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a7 + 1
au:
	a8 = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	g = m.Env.PyObject_VectorcallMethod(m, ds, b+80, int32(-2147483646), int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto p
	}
	aB = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		bb = aB
		goto av
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba
av:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if g == 0 {
		c = 2261
		goto a
	}
	dt = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[38])))
	du = m.G5
	if E != du {
		goto aw
	}
	dv = m.G5
	if g != dv {
		goto g
	}
	F = 0
h:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if F == 0 {
		goto ax
	}
	bi = m.G26
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bj {
		o = bi
		goto b
	}
	bk = m.G26
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj + 1
	o = bk
	goto b
q:
	cw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cw {
		goto E
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cx
	if cx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
E:
	if af == 0 {
		N = ae
		O = ag
		P = ah
		Q = ai
		goto m
	}
	aj = ae
	ak = af
	al = ag
	am = ah
	an = ai
	goto al
i:
	ae = Z
	L = aa
	af = ab
	ag = ac
	ah = ad
	ai = 0
	goto q
F:
	aO = 0
	Z = aO
	aa = cu
	ab = aO
	ac = cv
	ad = aO
	goto i
G:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto H
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if bB != 0 {
		goto j
	}
	bE = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[32])))
	aG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[39])))
	dV = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dU, aG, dV)
	a = m.M
	if J == 0 {
		goto ay
	}
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		t = J
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bF + 1
	t = J
I:
	dZ = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[40])))
	d0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bJ == 0 {
		goto az
	}
	d1 = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, t, bI)
	a = m.M
	e = d1
aA:
	if e != 0 {
		goto aB
	}
	bK = 0
	ao = bK
	ap = 2264
	aq = t
	ar = bK
	goto am
r:
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bz {
		c = I
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bA
	if bA == 0 {
		cG = H
		cH = I
		goto an
	}
	c = I
	goto a
aC:
	dE = m.Env.PyUnicode_Equal(m, g, E)
	a = m.M
	F = base.B2i32(dE == 0)
	goto h
g:
	bd = 2261
	r = m.Env.PyObject_RichCompare(m, g, E, int32(3))
	a = m.M
	if r == 0 {
		H = g
		I = bd
		goto r
	}
	dz = m.G26
	if r == dz {
		goto J
	}
	dA = m.G14
	if r == dA {
		goto J
	}
	dB = m.G5
	if r != dB {
		goto aD
	}
J:
	dC = m.G26
	aD = base.B2i32(r == dC)
aE:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		goto K
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	if bf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	if 0 <= aD {
		F = aD
		goto h
	}
	H = g
	I = bd
	goto r
aw:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dw = m.G25
	if aC == dw {
		goto g
	}
	dx = m.G27
	if aC != dx {
		goto aF
	}
	if g != E {
		goto g
	}
	F = 0
	goto h
aF:
	dy = m.G33
	if aC != dy {
		goto g
	}
	if g != E {
		goto aC
	}
	F = 0
	goto h
aD:
	dD = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	aD = dD
	goto aE
ax:
	bl = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[32])))
	aE = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[33])))
	dG = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aE, dG)
	a = m.M
	if G == 0 {
		goto aG
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		s = G
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bm + 1
	s = G
L:
	dK = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[41])))
	dL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bq == 0 {
		goto aH
	}
	dM = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, s, bp)
	a = m.M
	k = dM
aI:
	if k != 0 {
		goto aJ
	}
	cu = s
	cv = 2263
	goto F
aG:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto M
	}
	dH = m.G20
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, bn, dI)
	a = m.M
	if dJ != 0 {
		goto aK
	}
	c = 2263
	goto a
M:
	bo = Fn6258(m, aE)
	a = m.M
	if bo != 0 {
		s = bo
		goto L
	}
	c = 2263
	goto a
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aH:
	dN = m.Env.PyObject_GetAttr(m, s, bp)
	a = m.M
	k = dN
	goto aI
aJ:
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < br {
		goto N
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bs
	if bs != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bt {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bt + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	l = m.Env.PyObject_VectorcallMethod(m, dP, b+80, int32(-2147483646), int32(0))
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto s
	}
	aF = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		bw = aF
		goto aM
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bv {
		goto s
	}
	bw = bv
aM:
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if l == 0 {
		c = 2263
		goto a
	}
	dQ = m.G26
	if l == dQ {
		goto O
	}
	dR = m.G14
	if l == dR {
		goto O
	}
	dS = m.G5
	if l != dS {
		goto aN
	}
O:
	dT = m.G26
	bB = base.B2i32(l == dT)
	goto G
aN:
	by = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= by {
		bB = by
		goto G
	}
	H = l
	I = 2263
	goto r
P:
	ct = 0
	Z = ct
	aa = e
	ab = ct
	ac = 2266
	ad = h
	goto i
aO:
	Z = A
	aa = B
	ab = v
	ac = 2264
	ad = 0
	goto i
j:
	cq = m.G14
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < cr {
		o = cq
		goto b
	}
	cs = m.G14
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr + 1
	o = cs
	goto b
ay:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto Q
	}
	dW = m.G20
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, bG, dX)
	a = m.M
	if dY != 0 {
		goto aP
	}
	c = 2264
	goto a
Q:
	bH = Fn6258(m, aG)
	a = m.M
	if bH != 0 {
		t = bH
		goto I
	}
	c = 2264
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
az:
	d2 = m.Env.PyObject_GetAttr(m, t, bI)
	a = m.M
	e = d2
	goto aA
aB:
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto R
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d3 = m.G33
	if aH != d3 {
		goto aQ
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		h = d
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bN + 1
	h = d
S:
	bO = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[32])))
	aI = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[43])))
	eg = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aI, eg)
	a = m.M
	if K == 0 {
		goto aR
	}
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bP {
		u = K
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bP + 1
	u = K
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	bS = 2266
	f = Fn6235(m, u, b+84, -2147483647, V)
	a = m.M
	if f != 0 {
		goto aS
	}
	ae = 0
	L = e
	af = V
	ag = bS
	ah = h
	ai = u
	goto q
aQ:
	d4 = m.G27
	if aH != d4 {
		goto aT
	}
	d5 = m.G27
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+44))
	d7 = m.T0[d6].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	U = d7
U:
	if U != 0 {
		h = U
		goto S
	}
	cu = e
	cv = 2265
	goto F
aT:
	d8 = m.G25
	if aH == d8 {
		d9 = m.G25
		ea = *(*int32)(unsafe.Add(a, uint32(d9)+44))
		eb = m.T0[ea].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		U = eb
		goto U
	}
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[44])))
	ee = m.Env.PyObject_Format(m, d, ed)
	a = m.M
	U = ee
	goto U
aR:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto aU
	}
	eh = m.G20
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bQ, ei)
	a = m.M
	if ej == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	bR = Fn6258(m, aI)
	a = m.M
	if bR == 0 {
		goto P
	}
	u = bR
	goto T
aS:
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto V
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	if bU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ek = m.G33
	if aJ != ek {
		goto aV
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if bV <= 1073741823 {
		goto aW
	}
	n = f
t:
	aL = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	bY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	eA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b0 = 25
	b1 = 31
	b2 = 2
	b3 = 7
	A = Fn6750(m, b+80, 5, eA+eB+64, bZ<<(uint(b0)%32)>>(uint(b1)%32)+int32(uint32(bZ)>>(uint(b2)%32))&b3|(bY<<(uint(b0)%32)>>(uint(b1)%32)+int32(uint32(bY)>>(uint(b2)%32))&b3))
	a = m.M
	if A != 0 {
		goto aX
	}
	ae = 0
	L = e
	af = V
	ag = 2265
	ah = h
	ai = n
	goto q
W:
	if 1073741823 < aK {
		n = X
		goto t
	}
	bX = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		n = X
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = X
	goto t
aV:
	el = m.G27
	if aJ != el {
		goto aY
	}
	em = m.G27
	en = *(*int32)(unsafe.Add(a, uint32(em)+44))
	eo = m.T0[en].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	W = eo
X:
	if W != 0 {
		goto aZ
	}
	Z = f
	aa = e
	ab = 0
	ac = bS
	ad = h
	goto i
aW:
	bW = bV + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	aK = bW
	X = f
	goto W
aY:
	ep = m.G25
	if aJ == ep {
		eq = m.G25
		er = *(*int32)(unsafe.Add(a, uint32(eq)+44))
		es = m.T0[er].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		W = es
		goto X
	}
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[44])))
	ev = m.Env.PyObject_Format(m, f, eu)
	a = m.M
	W = ev
	goto X
aZ:
	ew = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = ew
	X = W
	goto W
aX:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		goto Y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	if b5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	b6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b6 {
		goto Z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b7
	if b7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	eC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eD = m.G32
	if eC == eD {
		goto a0
	}
	B = e
	v = 0
	cc = b + 72
	cd = -2147483647
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	ce = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eE
	w = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[49])))
	if w == 0 {
		goto aO
	}
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cf {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cf + 1
a2:
	Y = m.Env.PyObject_Vectorcall(m, B, cc, cd, w)
	a = m.M
	if v == 0 {
		goto u
	}
	cg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cg {
		goto u
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ch
	if ch != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	ci = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ci {
		goto aa
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cj
	if cj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ck {
		goto ab
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	if cl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	cm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cm {
		goto ac
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cn
	if cn != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	if Y != 0 {
		goto a3
	}
	c = 2264
	goto a
a0:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b8 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b8 + 1
a4:
	b9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b9 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b9 + 1
a5:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto ad
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	B = aM
	v = aN
	cc = b + 68
	cd = 2
	goto a1
a3:
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < co {
		goto j
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp
	if cp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto j
}
func Fn6966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bp, b, bq, f, v, w, P, x, Q, y, br, bs, bt, z, R int32
	var bu, bv, S, bw, bx, by, bz, T, bA, bB, bC, bD, U, bE, bF, bG int32
	var bH, V, bI, bJ, bK, bL, W, bM, bN, bO, bP, A, X, bQ, bR, Y int32
	var bS, bT, bU, bV, Z, bW, bX, bY, bZ, aa, b0, b1, b2, b3, ab, b4 int32
	var b5, b6, b7, ac, b8, b9, ca, cb, ad, cc, cd, ce, cf, ae, cg, ch int32
	var ci, cj, af, ck, cl, cm, cn, ag, co, cp, cq, cr, ah, cs, ct, cu int32
	var B, ai, cv, cw, aj, cx, cy, cz, cA, ak, cB, cC, cD, cE, al, cF int32
	var cG, am, l, an, n, ao, cH, ap, cI, aq, o, ar, cJ, as, cK, at int32
	var p, cL, C, cM, D, au, E, av, cN, F, aw, cO, cP, ax, cQ, cR int32
	var cS, cT, ay, cU, cV, cW, cX, az, cY, cZ, c0, c1, aA, c2, c3, c4 int32
	var c5, aB, c6, c7, c8, c9, G, aC, da, db, aD, dc, dd, de, df, aE int32
	var dg, dh, di, dj, aF, dk, dl, dm, dn, aG, do, dp, dq, dr, aH, ds int32
	var dt, du, dv, aI, dw, dx, dy, dz, aJ, dA, dB, dC, dD, aK, dE, dF int32
	var dG, dH, aL, dI, dJ, dK, dL, aM, dM, dN, dO, H, aN, dP, dQ, aO int32
	var dR, dS, dT, dU, aP, dV, dW, dX, dY, aQ, dZ, d0, aR, q, aS, I int32
	var aT, d1, aU, d2, aV, J, aW, d3, aX, d4, aY, r, d5, d6, d7, g int32
	var h, i, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, d, aZ, c, eu, K, a0, ev, ew int32
	var a1, ex, ey, e, a2, ez, eA, a3, a4, a5, a6, a7, a8, a9, j, ba int32
	var bb, bc, bd, k, be, bf, L, s, bg, bh, bi, bj, t, eB, eC, eD int32
	var N, u, bk, bl, bm, bn, bo int32
	_, _ = d7, eD
	O = 0
	bp = m.G0
	b = bp - 288
	m.G0 = b
	base.MemoryFill(m, b+64, O, int32(104))
	bq = m.G1
	base.MemoryCopy(m, b+176, bq+820368, int32(108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 13583
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29282
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, r+106922, b)
	a = m.M
c:
	N = 0
p:
	u = *(*int32)(unsafe.Add(a, uint32(b+64+N)))
	if u == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	bm = N + 4
	if bm != 104 {
		N = bm
		goto p
	}
	bn = m.G1
	Fn6255(m, bn+13410, 3916, bn+2714)
	a = m.M
	bo = 0
q:
	m.G0 = b + 288
	return bo
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 13583
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, t+106922, b+32)
	a = m.M
	goto c
a:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+104))
	el = *(*int32)(unsafe.Add(a, uint32(b)+100))
	em = *(*int32)(unsafe.Add(a, uint32(b)+96))
	en = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	er = *(*int32)(unsafe.Add(a, uint32(b)+76))
	es = *(*int32)(unsafe.Add(a, uint32(b)+72))
	et = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
r:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto s
	}
	j = 4301
t:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c == 0 {
		k = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		k = j
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
b:
	be = m.G1
	Fn6255(m, be+13410, k, be+2714)
	a = m.M
	bf = 0
u:
	L = 0
v:
	s = *(*int32)(unsafe.Add(a, uint32(b+64+L)))
	if s == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	bi = L + 4
	if bi != 104 {
		L = bi
		goto v
	}
	bo = bf
	goto q
f:
	if l2 != 2 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	cN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cN != 0 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
y:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cO != 0 {
		goto A
	}
	cP = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ax {
		goto B
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ax + 1
B:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
A:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cS != 0 {
		goto C
	}
	cT = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ay {
		goto D
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = ay + 1
D:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cV
C:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cW != 0 {
		goto E
	}
	cX = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < az {
		goto F
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = az + 1
F:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cZ
E:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c0 != 0 {
		goto G
	}
	c1 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aA {
		goto H
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aA + 1
H:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c4 != 0 {
		goto I
	}
	c5 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aB {
		goto J
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aB + 1
J:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c8 != 0 {
		goto K
	}
	c9 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[50])))
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aC + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
K:
	da = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if da != 0 {
		goto M
	}
	db = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aD {
		goto N
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aD + 1
N:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
M:
	de = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if de != 0 {
		goto O
	}
	df = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aE {
		goto P
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aE + 1
P:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dh
O:
	di = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if di != 0 {
		goto Q
	}
	dj = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < aF {
		goto R
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = aF + 1
R:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dm != 0 {
		goto S
	}
	dn = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < aG {
		goto T
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = aG + 1
T:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dp
S:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dq != 0 {
		goto U
	}
	dr = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < aH {
		goto V
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = aH + 1
V:
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
U:
	du = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if du != 0 {
		goto W
	}
	dv = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < aI {
		goto X
	}
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(dw))) = aI + 1
X:
	dx = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
W:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dy != 0 {
		goto Y
	}
	dz = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < aJ {
		goto Z
	}
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(dA))) = aJ + 1
Z:
	dB = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
Y:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dC != 0 {
		goto aa
	}
	dD = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < aK {
		goto ab
	}
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(dE))) = aK + 1
ab:
	dF = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dF
aa:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dG != 0 {
		goto ac
	}
	dH = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < aL {
		goto ad
	}
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(dI))) = aL + 1
ad:
	dJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dJ
ac:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dK != 0 {
		goto ae
	}
	dL = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < aM {
		goto af
	}
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(dM))) = aM + 1
af:
	dN = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
ae:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dO != 0 {
		goto ag
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
ag:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dP != 0 {
		goto ai
	}
	dQ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < aO {
		goto aj
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = aO + 1
aj:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dS
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dT != 0 {
		goto ak
	}
	dU = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < aP {
		goto al
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = aP + 1
al:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dW
ak:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dX != 0 {
		goto am
	}
	dY = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < aQ {
		goto an
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aQ + 1
an:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d0
am:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aR != 0 {
		I = aR
		goto ao
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aS + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	I = q
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aT != 0 {
		J = aT
		goto aq
	}
	d1 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < aU {
		goto ar
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = aU + 1
ar:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aV
	J = aV
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aW != 0 {
		g = I
		h = J
		i = aW
		goto a
	}
	d3 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < aX {
		goto as
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = aX + 1
as:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	g = I
	h = J
	i = aY
	goto a
g:
	y = 0
	br = m.G1
	bs = Fn6687(m, l3, l1+l2<<2, b+176, y, b+64, l2, v, br+13583, y)
	a = m.M
	if bs < y {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bt != 0 {
		goto at
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
at:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bu != 0 {
		goto av
	}
	bv = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < S {
		goto aw
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = S + 1
aw:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
av:
	by = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if by != 0 {
		goto ax
	}
	bz = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < T {
		goto ay
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = T + 1
ay:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bC != 0 {
		goto az
	}
	bD = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < U {
		goto aA
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = U + 1
aA:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
az:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bG != 0 {
		goto aB
	}
	bH = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < V {
		goto aC
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = V + 1
aC:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
aB:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bK != 0 {
		goto aD
	}
	bL = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < W {
		goto aE
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = W + 1
aE:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bO != 0 {
		goto aF
	}
	bP = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[50])))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
aF:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bQ != 0 {
		goto aH
	}
	bR = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Y {
		goto aI
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = Y + 1
aI:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bU != 0 {
		goto aJ
	}
	bV = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < Z {
		goto aK
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = Z + 1
aK:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY != 0 {
		goto aL
	}
	bZ = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aa {
		goto aM
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aa + 1
aM:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b2 != 0 {
		goto aN
	}
	b3 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ab {
		goto aO
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ab + 1
aO:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
aN:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b6 != 0 {
		goto aP
	}
	b7 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ac {
		goto aQ
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = ac + 1
aQ:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ca != 0 {
		goto aR
	}
	cb = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ad {
		goto aS
	}
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(cc))) = ad + 1
aS:
	cd = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cd
aR:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ce != 0 {
		goto aT
	}
	cf = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ae {
		goto aU
	}
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(cg))) = ae + 1
aU:
	ch = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ch
aT:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ci != 0 {
		goto aV
	}
	cj = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < af {
		goto aW
	}
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(ck))) = af + 1
aW:
	cl = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
aV:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cm != 0 {
		goto aX
	}
	cn = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ag {
		goto aY
	}
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(co))) = ag + 1
aY:
	cp = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cp
aX:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cq != 0 {
		goto aZ
	}
	cr = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ah {
		goto a0
	}
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(cs))) = ah + 1
a0:
	ct = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ct
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cu != 0 {
		goto a1
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ai {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
a1:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cv != 0 {
		goto a3
	}
	cw = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aj {
		goto a4
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aj + 1
a4:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
a3:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cz != 0 {
		goto a5
	}
	cA = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ak {
		goto a6
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = ak + 1
a6:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cC
a5:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cD != 0 {
		goto a7
	}
	cE = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < al {
		goto a8
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = al + 1
a8:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cG
a7:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am != 0 {
		n = am
		goto a9
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	n = l
a9:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ao != 0 {
		o = ao
		goto bb
	}
	cH = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ap {
		goto bc
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = ap + 1
bc:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aq
	o = aq
bb:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ar != 0 {
		p = ar
		goto bd
	}
	cJ = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < as {
		goto be
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = as + 1
be:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = at
	p = at
bd:
	if 1 < uint32(l2) {
		g = n
		h = o
		i = p
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cL == 0 {
		bj = l2
		goto i
	}
	C = l2 + 1
	if C == 2 {
		g = n
		h = o
		i = p
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+64+C<<2)))
	if cM == 0 {
		bj = C
		goto i
	}
	g = n
	h = o
	i = p
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	goto g
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	goto h
s:
	eu = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[51])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[51])))
	a1 = ew
bh:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	ey = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[52])))
	if e == 0 {
		goto bi
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
bj:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[53])))
	a3 = m.Env.PyObject_VectorcallMethod(m, eA, b+176, int32(-2147483647), e)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if a3 != 0 {
		bf = a3
		goto u
	}
	k = 4290
	goto b
bi:
	j = 4290
	goto t
}
func Fn6967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bp, b, bq, f, v, w, P, x, Q, y, br, bs, bt, z, R int32
	var bu, bv, S, bw, bx, by, bz, T, bA, bB, bC, bD, U, bE, bF, bG int32
	var bH, V, bI, bJ, bK, bL, W, bM, bN, bO, bP, A, X, bQ, bR, Y int32
	var bS, bT, bU, bV, Z, bW, bX, bY, bZ, aa, b0, b1, b2, b3, ab, b4 int32
	var b5, b6, b7, ac, b8, b9, ca, cb, ad, cc, cd, ce, cf, ae, cg, ch int32
	var ci, cj, af, ck, cl, cm, cn, ag, co, cp, cq, cr, ah, cs, ct, cu int32
	var B, ai, cv, cw, aj, cx, cy, cz, cA, ak, cB, cC, cD, cE, al, cF int32
	var cG, am, l, an, n, ao, cH, ap, cI, aq, o, ar, cJ, as, cK, at int32
	var p, cL, C, cM, D, au, E, av, cN, F, aw, cO, cP, ax, cQ, cR int32
	var cS, cT, ay, cU, cV, cW, cX, az, cY, cZ, c0, c1, aA, c2, c3, c4 int32
	var c5, aB, c6, c7, c8, c9, G, aC, da, db, aD, dc, dd, de, df, aE int32
	var dg, dh, di, dj, aF, dk, dl, dm, dn, aG, do, dp, dq, dr, aH, ds int32
	var dt, du, dv, aI, dw, dx, dy, dz, aJ, dA, dB, dC, dD, aK, dE, dF int32
	var dG, dH, aL, dI, dJ, dK, dL, aM, dM, dN, dO, H, aN, dP, dQ, aO int32
	var dR, dS, dT, dU, aP, dV, dW, dX, dY, aQ, dZ, d0, aR, q, aS, I int32
	var aT, d1, aU, d2, aV, J, aW, d3, aX, d4, aY, r, d5, d6, d7, g int32
	var h, i, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, d, aZ, c, eu, K, a0, ev, ew int32
	var a1, ex, ey, e, a2, ez, eA, a3, a4, a5, a6, a7, a8, a9, j, ba int32
	var bb, bc, bd, k, be, bf, L, s, bg, bh, bi, bj, t, eB, eC, eD int32
	var N, u, bk, bl, bm, bn, bo int32
	_, _ = d7, eD
	O = 0
	bp = m.G0
	b = bp - 288
	m.G0 = b
	base.MemoryFill(m, b+64, O, int32(104))
	bq = m.G1
	base.MemoryCopy(m, b+176, bq+820368, int32(108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 7771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29282
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, r+106922, b)
	a = m.M
c:
	N = 0
p:
	u = *(*int32)(unsafe.Add(a, uint32(b+64+N)))
	if u == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	bm = N + 4
	if bm != 104 {
		N = bm
		goto p
	}
	bn = m.G1
	Fn6255(m, bn+7712, 4319, bn+2714)
	a = m.M
	bo = 0
q:
	m.G0 = b + 288
	return bo
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 7771
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, t+106922, b+32)
	a = m.M
	goto c
a:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+104))
	el = *(*int32)(unsafe.Add(a, uint32(b)+100))
	em = *(*int32)(unsafe.Add(a, uint32(b)+96))
	en = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	er = *(*int32)(unsafe.Add(a, uint32(b)+76))
	es = *(*int32)(unsafe.Add(a, uint32(b)+72))
	et = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
r:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto s
	}
	j = 4709
t:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c == 0 {
		k = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		k = j
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
b:
	be = m.G1
	Fn6255(m, be+7712, k, be+2714)
	a = m.M
	bf = 0
u:
	L = 0
v:
	s = *(*int32)(unsafe.Add(a, uint32(b+64+L)))
	if s == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	bi = L + 4
	if bi != 104 {
		L = bi
		goto v
	}
	bo = bf
	goto q
f:
	if l2 != 2 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	cN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cN != 0 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
y:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cO != 0 {
		goto A
	}
	cP = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ax {
		goto B
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ax + 1
B:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
A:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cS != 0 {
		goto C
	}
	cT = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ay {
		goto D
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = ay + 1
D:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cV
C:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cW != 0 {
		goto E
	}
	cX = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < az {
		goto F
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = az + 1
F:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cZ
E:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c0 != 0 {
		goto G
	}
	c1 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aA {
		goto H
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aA + 1
H:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c4 != 0 {
		goto I
	}
	c5 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aB {
		goto J
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aB + 1
J:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c8 != 0 {
		goto K
	}
	c9 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[50])))
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aC + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
K:
	da = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if da != 0 {
		goto M
	}
	db = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aD {
		goto N
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aD + 1
N:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
M:
	de = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if de != 0 {
		goto O
	}
	df = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aE {
		goto P
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aE + 1
P:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dh
O:
	di = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if di != 0 {
		goto Q
	}
	dj = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < aF {
		goto R
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = aF + 1
R:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dm != 0 {
		goto S
	}
	dn = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < aG {
		goto T
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = aG + 1
T:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dp
S:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dq != 0 {
		goto U
	}
	dr = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < aH {
		goto V
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = aH + 1
V:
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
U:
	du = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if du != 0 {
		goto W
	}
	dv = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < aI {
		goto X
	}
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(dw))) = aI + 1
X:
	dx = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
W:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dy != 0 {
		goto Y
	}
	dz = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < aJ {
		goto Z
	}
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(dA))) = aJ + 1
Z:
	dB = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
Y:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dC != 0 {
		goto aa
	}
	dD = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < aK {
		goto ab
	}
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(dE))) = aK + 1
ab:
	dF = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dF
aa:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dG != 0 {
		goto ac
	}
	dH = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < aL {
		goto ad
	}
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(dI))) = aL + 1
ad:
	dJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dJ
ac:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dK != 0 {
		goto ae
	}
	dL = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < aM {
		goto af
	}
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(dM))) = aM + 1
af:
	dN = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
ae:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dO != 0 {
		goto ag
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
ag:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dP != 0 {
		goto ai
	}
	dQ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < aO {
		goto aj
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = aO + 1
aj:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dS
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dT != 0 {
		goto ak
	}
	dU = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < aP {
		goto al
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = aP + 1
al:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dW
ak:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dX != 0 {
		goto am
	}
	dY = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < aQ {
		goto an
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aQ + 1
an:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d0
am:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aR != 0 {
		I = aR
		goto ao
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aS + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	I = q
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aT != 0 {
		J = aT
		goto aq
	}
	d1 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < aU {
		goto ar
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = aU + 1
ar:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aV
	J = aV
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aW != 0 {
		g = I
		h = J
		i = aW
		goto a
	}
	d3 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < aX {
		goto as
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = aX + 1
as:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	g = I
	h = J
	i = aY
	goto a
g:
	y = 0
	br = m.G1
	bs = Fn6687(m, l3, l1+l2<<2, b+176, y, b+64, l2, v, br+7771, y)
	a = m.M
	if bs < y {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bt != 0 {
		goto at
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
at:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bu != 0 {
		goto av
	}
	bv = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < S {
		goto aw
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = S + 1
aw:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
av:
	by = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if by != 0 {
		goto ax
	}
	bz = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < T {
		goto ay
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = T + 1
ay:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bC != 0 {
		goto az
	}
	bD = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < U {
		goto aA
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = U + 1
aA:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
az:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bG != 0 {
		goto aB
	}
	bH = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < V {
		goto aC
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = V + 1
aC:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
aB:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bK != 0 {
		goto aD
	}
	bL = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < W {
		goto aE
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = W + 1
aE:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bO != 0 {
		goto aF
	}
	bP = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[50])))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
aF:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bQ != 0 {
		goto aH
	}
	bR = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Y {
		goto aI
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = Y + 1
aI:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bU != 0 {
		goto aJ
	}
	bV = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < Z {
		goto aK
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = Z + 1
aK:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY != 0 {
		goto aL
	}
	bZ = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aa {
		goto aM
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aa + 1
aM:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b2 != 0 {
		goto aN
	}
	b3 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ab {
		goto aO
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ab + 1
aO:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
aN:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b6 != 0 {
		goto aP
	}
	b7 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ac {
		goto aQ
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = ac + 1
aQ:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ca != 0 {
		goto aR
	}
	cb = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ad {
		goto aS
	}
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(cc))) = ad + 1
aS:
	cd = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cd
aR:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ce != 0 {
		goto aT
	}
	cf = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ae {
		goto aU
	}
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(cg))) = ae + 1
aU:
	ch = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ch
aT:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ci != 0 {
		goto aV
	}
	cj = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < af {
		goto aW
	}
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(ck))) = af + 1
aW:
	cl = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
aV:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cm != 0 {
		goto aX
	}
	cn = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ag {
		goto aY
	}
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(co))) = ag + 1
aY:
	cp = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cp
aX:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cq != 0 {
		goto aZ
	}
	cr = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ah {
		goto a0
	}
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(cs))) = ah + 1
a0:
	ct = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ct
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cu != 0 {
		goto a1
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ai {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
a1:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cv != 0 {
		goto a3
	}
	cw = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aj {
		goto a4
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aj + 1
a4:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
a3:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cz != 0 {
		goto a5
	}
	cA = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ak {
		goto a6
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = ak + 1
a6:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cC
a5:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cD != 0 {
		goto a7
	}
	cE = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < al {
		goto a8
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = al + 1
a8:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cG
a7:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am != 0 {
		n = am
		goto a9
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	n = l
a9:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ao != 0 {
		o = ao
		goto bb
	}
	cH = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ap {
		goto bc
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = ap + 1
bc:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aq
	o = aq
bb:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ar != 0 {
		p = ar
		goto bd
	}
	cJ = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < as {
		goto be
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = as + 1
be:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = at
	p = at
bd:
	if 1 < uint32(l2) {
		g = n
		h = o
		i = p
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cL == 0 {
		bj = l2
		goto i
	}
	C = l2 + 1
	if C == 2 {
		g = n
		h = o
		i = p
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+64+C<<2)))
	if cM == 0 {
		bj = C
		goto i
	}
	g = n
	h = o
	i = p
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	goto g
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	goto h
s:
	eu = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[54])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[54])))
	a1 = ew
bh:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	ey = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[52])))
	if e == 0 {
		goto bi
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
bj:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[53])))
	a3 = m.Env.PyObject_VectorcallMethod(m, eA, b+176, int32(-2147483647), e)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if a3 != 0 {
		bf = a3
		goto u
	}
	k = 4698
	goto b
bi:
	j = 4698
	goto t
}
func Fn6968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bp, b, bq, f, v, w, P, x, Q, y, br, bs, bt, z, R int32
	var bu, bv, S, bw, bx, by, bz, T, bA, bB, bC, bD, U, bE, bF, bG int32
	var bH, V, bI, bJ, bK, bL, W, bM, bN, bO, bP, A, X, bQ, bR, Y int32
	var bS, bT, bU, bV, Z, bW, bX, bY, bZ, aa, b0, b1, b2, b3, ab, b4 int32
	var b5, b6, b7, ac, b8, b9, ca, cb, ad, cc, cd, ce, cf, ae, cg, ch int32
	var ci, cj, af, ck, cl, cm, cn, ag, co, cp, cq, cr, ah, cs, ct, cu int32
	var B, ai, cv, cw, aj, cx, cy, cz, cA, ak, cB, cC, cD, cE, al, cF int32
	var cG, am, l, an, n, ao, cH, ap, cI, aq, o, ar, cJ, as, cK, at int32
	var p, cL, C, cM, D, au, E, av, cN, F, aw, cO, cP, ax, cQ, cR int32
	var cS, cT, ay, cU, cV, cW, cX, az, cY, cZ, c0, c1, aA, c2, c3, c4 int32
	var c5, aB, c6, c7, c8, c9, G, aC, da, db, aD, dc, dd, de, df, aE int32
	var dg, dh, di, dj, aF, dk, dl, dm, dn, aG, do, dp, dq, dr, aH, ds int32
	var dt, du, dv, aI, dw, dx, dy, dz, aJ, dA, dB, dC, dD, aK, dE, dF int32
	var dG, dH, aL, dI, dJ, dK, dL, aM, dM, dN, dO, H, aN, dP, dQ, aO int32
	var dR, dS, dT, dU, aP, dV, dW, dX, dY, aQ, dZ, d0, aR, q, aS, I int32
	var aT, d1, aU, d2, aV, J, aW, d3, aX, d4, aY, r, d5, d6, d7, g int32
	var h, i, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, d, aZ, c, eu, K, a0, ev, ew int32
	var a1, ex, ey, e, a2, ez, eA, a3, a4, a5, a6, a7, a8, a9, j, ba int32
	var bb, bc, bd, k, be, bf, L, s, bg, bh, bi, bj, t, eB, eC, eD int32
	var N, u, bk, bl, bm, bn, bo int32
	_, _ = d7, eD
	O = 0
	bp = m.G0
	b = bp - 288
	m.G0 = b
	base.MemoryFill(m, b+64, O, int32(104))
	bq = m.G1
	base.MemoryCopy(m, b+176, bq+820368, int32(108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 7835
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29282
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, r+106922, b)
	a = m.M
c:
	N = 0
p:
	u = *(*int32)(unsafe.Add(a, uint32(b+64+N)))
	if u == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	bm = N + 4
	if bm != 104 {
		N = bm
		goto p
	}
	bn = m.G1
	Fn6255(m, bn+7775, 4727, bn+2714)
	a = m.M
	bo = 0
q:
	m.G0 = b + 288
	return bo
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 7835
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, t+106922, b+32)
	a = m.M
	goto c
a:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+104))
	el = *(*int32)(unsafe.Add(a, uint32(b)+100))
	em = *(*int32)(unsafe.Add(a, uint32(b)+96))
	en = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	er = *(*int32)(unsafe.Add(a, uint32(b)+76))
	es = *(*int32)(unsafe.Add(a, uint32(b)+72))
	et = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
r:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto s
	}
	j = 5117
t:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c == 0 {
		k = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		k = j
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
b:
	be = m.G1
	Fn6255(m, be+7775, k, be+2714)
	a = m.M
	bf = 0
u:
	L = 0
v:
	s = *(*int32)(unsafe.Add(a, uint32(b+64+L)))
	if s == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	bi = L + 4
	if bi != 104 {
		L = bi
		goto v
	}
	bo = bf
	goto q
f:
	if l2 != 2 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	cN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cN != 0 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
y:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cO != 0 {
		goto A
	}
	cP = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ax {
		goto B
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ax + 1
B:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
A:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cS != 0 {
		goto C
	}
	cT = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ay {
		goto D
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = ay + 1
D:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cV
C:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cW != 0 {
		goto E
	}
	cX = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < az {
		goto F
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = az + 1
F:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cZ
E:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c0 != 0 {
		goto G
	}
	c1 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aA {
		goto H
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aA + 1
H:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c4 != 0 {
		goto I
	}
	c5 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aB {
		goto J
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aB + 1
J:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c8 != 0 {
		goto K
	}
	c9 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[50])))
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aC + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
K:
	da = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if da != 0 {
		goto M
	}
	db = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aD {
		goto N
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aD + 1
N:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
M:
	de = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if de != 0 {
		goto O
	}
	df = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aE {
		goto P
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aE + 1
P:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dh
O:
	di = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if di != 0 {
		goto Q
	}
	dj = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < aF {
		goto R
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = aF + 1
R:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dm != 0 {
		goto S
	}
	dn = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < aG {
		goto T
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = aG + 1
T:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dp
S:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dq != 0 {
		goto U
	}
	dr = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < aH {
		goto V
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = aH + 1
V:
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
U:
	du = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if du != 0 {
		goto W
	}
	dv = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < aI {
		goto X
	}
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(dw))) = aI + 1
X:
	dx = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
W:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dy != 0 {
		goto Y
	}
	dz = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < aJ {
		goto Z
	}
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(dA))) = aJ + 1
Z:
	dB = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
Y:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dC != 0 {
		goto aa
	}
	dD = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < aK {
		goto ab
	}
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(dE))) = aK + 1
ab:
	dF = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dF
aa:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dG != 0 {
		goto ac
	}
	dH = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < aL {
		goto ad
	}
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(dI))) = aL + 1
ad:
	dJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dJ
ac:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dK != 0 {
		goto ae
	}
	dL = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < aM {
		goto af
	}
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(dM))) = aM + 1
af:
	dN = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
ae:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dO != 0 {
		goto ag
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
ag:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dP != 0 {
		goto ai
	}
	dQ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < aO {
		goto aj
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = aO + 1
aj:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dS
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dT != 0 {
		goto ak
	}
	dU = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < aP {
		goto al
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = aP + 1
al:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dW
ak:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dX != 0 {
		goto am
	}
	dY = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < aQ {
		goto an
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aQ + 1
an:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d0
am:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aR != 0 {
		I = aR
		goto ao
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aS + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	I = q
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aT != 0 {
		J = aT
		goto aq
	}
	d1 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < aU {
		goto ar
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = aU + 1
ar:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aV
	J = aV
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aW != 0 {
		g = I
		h = J
		i = aW
		goto a
	}
	d3 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < aX {
		goto as
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = aX + 1
as:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	g = I
	h = J
	i = aY
	goto a
g:
	y = 0
	br = m.G1
	bs = Fn6687(m, l3, l1+l2<<2, b+176, y, b+64, l2, v, br+7835, y)
	a = m.M
	if bs < y {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bt != 0 {
		goto at
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
at:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bu != 0 {
		goto av
	}
	bv = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < S {
		goto aw
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = S + 1
aw:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
av:
	by = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if by != 0 {
		goto ax
	}
	bz = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < T {
		goto ay
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = T + 1
ay:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bC != 0 {
		goto az
	}
	bD = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < U {
		goto aA
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = U + 1
aA:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
az:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bG != 0 {
		goto aB
	}
	bH = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < V {
		goto aC
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = V + 1
aC:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
aB:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bK != 0 {
		goto aD
	}
	bL = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < W {
		goto aE
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = W + 1
aE:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bO != 0 {
		goto aF
	}
	bP = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[50])))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
aF:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bQ != 0 {
		goto aH
	}
	bR = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Y {
		goto aI
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = Y + 1
aI:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bU != 0 {
		goto aJ
	}
	bV = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < Z {
		goto aK
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = Z + 1
aK:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY != 0 {
		goto aL
	}
	bZ = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aa {
		goto aM
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aa + 1
aM:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b2 != 0 {
		goto aN
	}
	b3 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ab {
		goto aO
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ab + 1
aO:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
aN:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b6 != 0 {
		goto aP
	}
	b7 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ac {
		goto aQ
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = ac + 1
aQ:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ca != 0 {
		goto aR
	}
	cb = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ad {
		goto aS
	}
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(cc))) = ad + 1
aS:
	cd = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cd
aR:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ce != 0 {
		goto aT
	}
	cf = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ae {
		goto aU
	}
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(cg))) = ae + 1
aU:
	ch = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ch
aT:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ci != 0 {
		goto aV
	}
	cj = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < af {
		goto aW
	}
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(ck))) = af + 1
aW:
	cl = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
aV:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cm != 0 {
		goto aX
	}
	cn = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ag {
		goto aY
	}
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(co))) = ag + 1
aY:
	cp = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cp
aX:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cq != 0 {
		goto aZ
	}
	cr = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ah {
		goto a0
	}
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(cs))) = ah + 1
a0:
	ct = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ct
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cu != 0 {
		goto a1
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ai {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
a1:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cv != 0 {
		goto a3
	}
	cw = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aj {
		goto a4
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aj + 1
a4:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
a3:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cz != 0 {
		goto a5
	}
	cA = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ak {
		goto a6
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = ak + 1
a6:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cC
a5:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cD != 0 {
		goto a7
	}
	cE = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < al {
		goto a8
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = al + 1
a8:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cG
a7:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am != 0 {
		n = am
		goto a9
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	n = l
a9:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ao != 0 {
		o = ao
		goto bb
	}
	cH = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ap {
		goto bc
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = ap + 1
bc:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aq
	o = aq
bb:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ar != 0 {
		p = ar
		goto bd
	}
	cJ = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < as {
		goto be
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = as + 1
be:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = at
	p = at
bd:
	if 1 < uint32(l2) {
		g = n
		h = o
		i = p
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cL == 0 {
		bj = l2
		goto i
	}
	C = l2 + 1
	if C == 2 {
		g = n
		h = o
		i = p
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+64+C<<2)))
	if cM == 0 {
		bj = C
		goto i
	}
	g = n
	h = o
	i = p
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	goto g
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	goto h
s:
	eu = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[55])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[55])))
	a1 = ew
bh:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	ey = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[52])))
	if e == 0 {
		goto bi
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
bj:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[53])))
	a3 = m.Env.PyObject_VectorcallMethod(m, eA, b+176, int32(-2147483647), e)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if a3 != 0 {
		bf = a3
		goto u
	}
	k = 5106
	goto b
bi:
	j = 5106
	goto t
}
func Fn6969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bp, b, bq, f, v, w, P, x, Q, y, br, bs, bt, z, R int32
	var bu, bv, S, bw, bx, by, bz, T, bA, bB, bC, bD, U, bE, bF, bG int32
	var bH, V, bI, bJ, bK, bL, W, bM, bN, bO, bP, A, X, bQ, bR, Y int32
	var bS, bT, bU, bV, Z, bW, bX, bY, bZ, aa, b0, b1, b2, b3, ab, b4 int32
	var b5, b6, b7, ac, b8, b9, ca, cb, ad, cc, cd, ce, cf, ae, cg, ch int32
	var ci, cj, af, ck, cl, cm, cn, ag, co, cp, cq, cr, ah, cs, ct, cu int32
	var B, ai, cv, cw, aj, cx, cy, cz, cA, ak, cB, cC, cD, cE, al, cF int32
	var cG, am, l, an, n, ao, cH, ap, cI, aq, o, ar, cJ, as, cK, at int32
	var p, cL, C, cM, D, au, E, av, cN, F, aw, cO, cP, ax, cQ, cR int32
	var cS, cT, ay, cU, cV, cW, cX, az, cY, cZ, c0, c1, aA, c2, c3, c4 int32
	var c5, aB, c6, c7, c8, c9, G, aC, da, db, aD, dc, dd, de, df, aE int32
	var dg, dh, di, dj, aF, dk, dl, dm, dn, aG, do, dp, dq, dr, aH, ds int32
	var dt, du, dv, aI, dw, dx, dy, dz, aJ, dA, dB, dC, dD, aK, dE, dF int32
	var dG, dH, aL, dI, dJ, dK, dL, aM, dM, dN, dO, H, aN, dP, dQ, aO int32
	var dR, dS, dT, dU, aP, dV, dW, dX, dY, aQ, dZ, d0, aR, q, aS, I int32
	var aT, d1, aU, d2, aV, J, aW, d3, aX, d4, aY, r, d5, d6, d7, g int32
	var h, i, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, d, aZ, c, eu, K, a0, ev, ew int32
	var a1, ex, ey, e, a2, ez, eA, a3, a4, a5, a6, a7, a8, a9, j, ba int32
	var bb, bc, bd, k, be, bf, L, s, bg, bh, bi, bj, t, eB, eC, eD int32
	var N, u, bk, bl, bm, bn, bo int32
	_, _ = d7, eD
	O = 0
	bp = m.G0
	b = bp - 288
	m.G0 = b
	base.MemoryFill(m, b+64, O, int32(104))
	bq = m.G1
	base.MemoryCopy(m, b+176, bq+820368, int32(108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 63339
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29282
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, r+106922, b)
	a = m.M
c:
	N = 0
p:
	u = *(*int32)(unsafe.Add(a, uint32(b+64+N)))
	if u == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	bm = N + 4
	if bm != 104 {
		N = bm
		goto p
	}
	bn = m.G1
	Fn6255(m, bn+63277, 5135, bn+2714)
	a = m.M
	bo = 0
q:
	m.G0 = b + 288
	return bo
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 63339
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, t+106922, b+32)
	a = m.M
	goto c
a:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+104))
	el = *(*int32)(unsafe.Add(a, uint32(b)+100))
	em = *(*int32)(unsafe.Add(a, uint32(b)+96))
	en = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	er = *(*int32)(unsafe.Add(a, uint32(b)+76))
	es = *(*int32)(unsafe.Add(a, uint32(b)+72))
	et = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
r:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto s
	}
	j = 5520
t:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c == 0 {
		k = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		k = j
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
b:
	be = m.G1
	Fn6255(m, be+63277, k, be+2714)
	a = m.M
	bf = 0
u:
	L = 0
v:
	s = *(*int32)(unsafe.Add(a, uint32(b+64+L)))
	if s == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	bi = L + 4
	if bi != 104 {
		L = bi
		goto v
	}
	bo = bf
	goto q
f:
	if l2 != 2 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	cN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cN != 0 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
y:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cO != 0 {
		goto A
	}
	cP = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ax {
		goto B
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ax + 1
B:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
A:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cS != 0 {
		goto C
	}
	cT = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ay {
		goto D
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = ay + 1
D:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cV
C:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cW != 0 {
		goto E
	}
	cX = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < az {
		goto F
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = az + 1
F:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cZ
E:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c0 != 0 {
		goto G
	}
	c1 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aA {
		goto H
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aA + 1
H:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c4 != 0 {
		goto I
	}
	c5 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aB {
		goto J
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aB + 1
J:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c8 != 0 {
		goto K
	}
	c9 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[50])))
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aC + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
K:
	da = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if da != 0 {
		goto M
	}
	db = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aD {
		goto N
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aD + 1
N:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
M:
	de = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if de != 0 {
		goto O
	}
	df = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aE {
		goto P
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aE + 1
P:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dh
O:
	di = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if di != 0 {
		goto Q
	}
	dj = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < aF {
		goto R
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = aF + 1
R:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dm != 0 {
		goto S
	}
	dn = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < aG {
		goto T
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = aG + 1
T:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dp
S:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dq != 0 {
		goto U
	}
	dr = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < aH {
		goto V
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = aH + 1
V:
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
U:
	du = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if du != 0 {
		goto W
	}
	dv = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < aI {
		goto X
	}
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(dw))) = aI + 1
X:
	dx = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
W:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dy != 0 {
		goto Y
	}
	dz = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < aJ {
		goto Z
	}
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(dA))) = aJ + 1
Z:
	dB = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
Y:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dC != 0 {
		goto aa
	}
	dD = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < aK {
		goto ab
	}
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(dE))) = aK + 1
ab:
	dF = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dF
aa:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dG != 0 {
		goto ac
	}
	dH = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < aL {
		goto ad
	}
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(dI))) = aL + 1
ad:
	dJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dJ
ac:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dK != 0 {
		goto ae
	}
	dL = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < aM {
		goto af
	}
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(dM))) = aM + 1
af:
	dN = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
ae:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dO != 0 {
		goto ag
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
ag:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dP != 0 {
		goto ai
	}
	dQ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < aO {
		goto aj
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = aO + 1
aj:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dS
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dT != 0 {
		goto ak
	}
	dU = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < aP {
		goto al
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = aP + 1
al:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dW
ak:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dX != 0 {
		goto am
	}
	dY = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < aQ {
		goto an
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aQ + 1
an:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d0
am:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aR != 0 {
		I = aR
		goto ao
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aS + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	I = q
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aT != 0 {
		J = aT
		goto aq
	}
	d1 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < aU {
		goto ar
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = aU + 1
ar:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aV
	J = aV
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aW != 0 {
		g = I
		h = J
		i = aW
		goto a
	}
	d3 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < aX {
		goto as
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = aX + 1
as:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	g = I
	h = J
	i = aY
	goto a
g:
	y = 0
	br = m.G1
	bs = Fn6687(m, l3, l1+l2<<2, b+176, y, b+64, l2, v, br+63339, y)
	a = m.M
	if bs < y {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bt != 0 {
		goto at
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
at:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bu != 0 {
		goto av
	}
	bv = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < S {
		goto aw
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = S + 1
aw:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
av:
	by = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if by != 0 {
		goto ax
	}
	bz = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < T {
		goto ay
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = T + 1
ay:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bC != 0 {
		goto az
	}
	bD = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < U {
		goto aA
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = U + 1
aA:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
az:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bG != 0 {
		goto aB
	}
	bH = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < V {
		goto aC
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = V + 1
aC:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
aB:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bK != 0 {
		goto aD
	}
	bL = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < W {
		goto aE
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = W + 1
aE:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bO != 0 {
		goto aF
	}
	bP = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[50])))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
aF:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bQ != 0 {
		goto aH
	}
	bR = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Y {
		goto aI
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = Y + 1
aI:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bU != 0 {
		goto aJ
	}
	bV = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < Z {
		goto aK
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = Z + 1
aK:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY != 0 {
		goto aL
	}
	bZ = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aa {
		goto aM
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aa + 1
aM:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b2 != 0 {
		goto aN
	}
	b3 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ab {
		goto aO
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ab + 1
aO:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
aN:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b6 != 0 {
		goto aP
	}
	b7 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ac {
		goto aQ
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = ac + 1
aQ:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ca != 0 {
		goto aR
	}
	cb = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ad {
		goto aS
	}
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(cc))) = ad + 1
aS:
	cd = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cd
aR:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ce != 0 {
		goto aT
	}
	cf = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ae {
		goto aU
	}
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(cg))) = ae + 1
aU:
	ch = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ch
aT:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ci != 0 {
		goto aV
	}
	cj = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < af {
		goto aW
	}
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(ck))) = af + 1
aW:
	cl = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
aV:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cm != 0 {
		goto aX
	}
	cn = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ag {
		goto aY
	}
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(co))) = ag + 1
aY:
	cp = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cp
aX:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cq != 0 {
		goto aZ
	}
	cr = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ah {
		goto a0
	}
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(cs))) = ah + 1
a0:
	ct = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ct
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cu != 0 {
		goto a1
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ai {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
a1:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cv != 0 {
		goto a3
	}
	cw = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aj {
		goto a4
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aj + 1
a4:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
a3:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cz != 0 {
		goto a5
	}
	cA = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ak {
		goto a6
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = ak + 1
a6:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cC
a5:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cD != 0 {
		goto a7
	}
	cE = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < al {
		goto a8
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = al + 1
a8:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cG
a7:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am != 0 {
		n = am
		goto a9
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	n = l
a9:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ao != 0 {
		o = ao
		goto bb
	}
	cH = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ap {
		goto bc
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = ap + 1
bc:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aq
	o = aq
bb:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ar != 0 {
		p = ar
		goto bd
	}
	cJ = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < as {
		goto be
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = as + 1
be:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = at
	p = at
bd:
	if 1 < uint32(l2) {
		g = n
		h = o
		i = p
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cL == 0 {
		bj = l2
		goto i
	}
	C = l2 + 1
	if C == 2 {
		g = n
		h = o
		i = p
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+64+C<<2)))
	if cM == 0 {
		bj = C
		goto i
	}
	g = n
	h = o
	i = p
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	goto g
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	goto h
s:
	eu = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[56])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[56])))
	a1 = ew
bh:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	ey = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[52])))
	if e == 0 {
		goto bi
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
bj:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[53])))
	a3 = m.Env.PyObject_VectorcallMethod(m, eA, b+176, int32(-2147483647), e)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if a3 != 0 {
		bf = a3
		goto u
	}
	k = 5509
	goto b
bi:
	j = 5509
	goto t
}
func Fn6970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bp, b, bq, f, v, w, P, x, Q, y, br, bs, bt, z, R int32
	var bu, bv, S, bw, bx, by, bz, T, bA, bB, bC, bD, U, bE, bF, bG int32
	var bH, V, bI, bJ, bK, bL, W, bM, bN, bO, bP, A, X, bQ, bR, Y int32
	var bS, bT, bU, bV, Z, bW, bX, bY, bZ, aa, b0, b1, b2, b3, ab, b4 int32
	var b5, b6, b7, ac, b8, b9, ca, cb, ad, cc, cd, ce, cf, ae, cg, ch int32
	var ci, cj, af, ck, cl, cm, cn, ag, co, cp, cq, cr, ah, cs, ct, cu int32
	var B, ai, cv, cw, aj, cx, cy, cz, cA, ak, cB, cC, cD, cE, al, cF int32
	var cG, am, l, an, n, ao, cH, ap, cI, aq, o, ar, cJ, as, cK, at int32
	var p, cL, C, cM, D, au, E, av, cN, F, aw, cO, cP, ax, cQ, cR int32
	var cS, cT, ay, cU, cV, cW, cX, az, cY, cZ, c0, c1, aA, c2, c3, c4 int32
	var c5, aB, c6, c7, c8, c9, G, aC, da, db, aD, dc, dd, de, df, aE int32
	var dg, dh, di, dj, aF, dk, dl, dm, dn, aG, do, dp, dq, dr, aH, ds int32
	var dt, du, dv, aI, dw, dx, dy, dz, aJ, dA, dB, dC, dD, aK, dE, dF int32
	var dG, dH, aL, dI, dJ, dK, dL, aM, dM, dN, dO, H, aN, dP, dQ, aO int32
	var dR, dS, dT, dU, aP, dV, dW, dX, dY, aQ, dZ, d0, aR, q, aS, I int32
	var aT, d1, aU, d2, aV, J, aW, d3, aX, d4, aY, r, d5, d6, d7, g int32
	var h, i, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, d, aZ, c, eu, K, a0, ev, ew int32
	var a1, ex, ey, e, a2, ez, eA, a3, a4, a5, a6, a7, a8, a9, j, ba int32
	var bb, bc, bd, k, be, bf, L, s, bg, bh, bi, bj, t, eB, eC, eD int32
	var N, u, bk, bl, bm, bn, bo int32
	_, _ = d7, eD
	O = 0
	bp = m.G0
	b = bp - 288
	m.G0 = b
	base.MemoryFill(m, b+64, O, int32(104))
	bq = m.G1
	base.MemoryCopy(m, b+176, bq+820368, int32(108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 20840
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29282
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, r+106922, b)
	a = m.M
c:
	N = 0
p:
	u = *(*int32)(unsafe.Add(a, uint32(b+64+N)))
	if u == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	bm = N + 4
	if bm != 104 {
		N = bm
		goto p
	}
	bn = m.G1
	Fn6255(m, bn+20777, 5538, bn+2714)
	a = m.M
	bo = 0
q:
	m.G0 = b + 288
	return bo
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 20840
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, t+106922, b+32)
	a = m.M
	goto c
a:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+104))
	el = *(*int32)(unsafe.Add(a, uint32(b)+100))
	em = *(*int32)(unsafe.Add(a, uint32(b)+96))
	en = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	er = *(*int32)(unsafe.Add(a, uint32(b)+76))
	es = *(*int32)(unsafe.Add(a, uint32(b)+72))
	et = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
r:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto s
	}
	j = 5923
t:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c == 0 {
		k = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		k = j
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
b:
	be = m.G1
	Fn6255(m, be+20777, k, be+2714)
	a = m.M
	bf = 0
u:
	L = 0
v:
	s = *(*int32)(unsafe.Add(a, uint32(b+64+L)))
	if s == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	bi = L + 4
	if bi != 104 {
		L = bi
		goto v
	}
	bo = bf
	goto q
f:
	if l2 != 2 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	cN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cN != 0 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
y:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cO != 0 {
		goto A
	}
	cP = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ax {
		goto B
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ax + 1
B:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
A:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cS != 0 {
		goto C
	}
	cT = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ay {
		goto D
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = ay + 1
D:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cV
C:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cW != 0 {
		goto E
	}
	cX = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < az {
		goto F
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = az + 1
F:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cZ
E:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c0 != 0 {
		goto G
	}
	c1 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aA {
		goto H
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aA + 1
H:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c4 != 0 {
		goto I
	}
	c5 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aB {
		goto J
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aB + 1
J:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c8 != 0 {
		goto K
	}
	c9 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[50])))
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aC + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
K:
	da = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if da != 0 {
		goto M
	}
	db = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aD {
		goto N
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aD + 1
N:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
M:
	de = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if de != 0 {
		goto O
	}
	df = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aE {
		goto P
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aE + 1
P:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dh
O:
	di = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if di != 0 {
		goto Q
	}
	dj = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < aF {
		goto R
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = aF + 1
R:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dm != 0 {
		goto S
	}
	dn = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < aG {
		goto T
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = aG + 1
T:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dp
S:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dq != 0 {
		goto U
	}
	dr = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < aH {
		goto V
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = aH + 1
V:
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
U:
	du = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if du != 0 {
		goto W
	}
	dv = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < aI {
		goto X
	}
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(dw))) = aI + 1
X:
	dx = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
W:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dy != 0 {
		goto Y
	}
	dz = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < aJ {
		goto Z
	}
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(dA))) = aJ + 1
Z:
	dB = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
Y:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dC != 0 {
		goto aa
	}
	dD = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < aK {
		goto ab
	}
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(dE))) = aK + 1
ab:
	dF = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dF
aa:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dG != 0 {
		goto ac
	}
	dH = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < aL {
		goto ad
	}
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(dI))) = aL + 1
ad:
	dJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dJ
ac:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dK != 0 {
		goto ae
	}
	dL = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < aM {
		goto af
	}
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(dM))) = aM + 1
af:
	dN = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
ae:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dO != 0 {
		goto ag
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
ag:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dP != 0 {
		goto ai
	}
	dQ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < aO {
		goto aj
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = aO + 1
aj:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dS
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dT != 0 {
		goto ak
	}
	dU = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < aP {
		goto al
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = aP + 1
al:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dW
ak:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dX != 0 {
		goto am
	}
	dY = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < aQ {
		goto an
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aQ + 1
an:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d0
am:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aR != 0 {
		I = aR
		goto ao
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aS + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	I = q
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aT != 0 {
		J = aT
		goto aq
	}
	d1 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < aU {
		goto ar
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = aU + 1
ar:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aV
	J = aV
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aW != 0 {
		g = I
		h = J
		i = aW
		goto a
	}
	d3 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < aX {
		goto as
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = aX + 1
as:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	g = I
	h = J
	i = aY
	goto a
g:
	y = 0
	br = m.G1
	bs = Fn6687(m, l3, l1+l2<<2, b+176, y, b+64, l2, v, br+20840, y)
	a = m.M
	if bs < y {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bt != 0 {
		goto at
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
at:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bu != 0 {
		goto av
	}
	bv = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < S {
		goto aw
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = S + 1
aw:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
av:
	by = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if by != 0 {
		goto ax
	}
	bz = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < T {
		goto ay
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = T + 1
ay:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bC != 0 {
		goto az
	}
	bD = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < U {
		goto aA
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = U + 1
aA:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
az:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bG != 0 {
		goto aB
	}
	bH = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < V {
		goto aC
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = V + 1
aC:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
aB:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bK != 0 {
		goto aD
	}
	bL = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < W {
		goto aE
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = W + 1
aE:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bO != 0 {
		goto aF
	}
	bP = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[50])))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
aF:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bQ != 0 {
		goto aH
	}
	bR = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Y {
		goto aI
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = Y + 1
aI:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bU != 0 {
		goto aJ
	}
	bV = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < Z {
		goto aK
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = Z + 1
aK:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY != 0 {
		goto aL
	}
	bZ = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aa {
		goto aM
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aa + 1
aM:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b2 != 0 {
		goto aN
	}
	b3 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ab {
		goto aO
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ab + 1
aO:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
aN:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b6 != 0 {
		goto aP
	}
	b7 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ac {
		goto aQ
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = ac + 1
aQ:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ca != 0 {
		goto aR
	}
	cb = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ad {
		goto aS
	}
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(cc))) = ad + 1
aS:
	cd = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cd
aR:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ce != 0 {
		goto aT
	}
	cf = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ae {
		goto aU
	}
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(cg))) = ae + 1
aU:
	ch = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ch
aT:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ci != 0 {
		goto aV
	}
	cj = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < af {
		goto aW
	}
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(ck))) = af + 1
aW:
	cl = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
aV:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cm != 0 {
		goto aX
	}
	cn = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ag {
		goto aY
	}
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(co))) = ag + 1
aY:
	cp = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cp
aX:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cq != 0 {
		goto aZ
	}
	cr = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ah {
		goto a0
	}
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(cs))) = ah + 1
a0:
	ct = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ct
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cu != 0 {
		goto a1
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ai {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
a1:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cv != 0 {
		goto a3
	}
	cw = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aj {
		goto a4
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aj + 1
a4:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
a3:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cz != 0 {
		goto a5
	}
	cA = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ak {
		goto a6
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = ak + 1
a6:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cC
a5:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cD != 0 {
		goto a7
	}
	cE = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < al {
		goto a8
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = al + 1
a8:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cG
a7:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am != 0 {
		n = am
		goto a9
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	n = l
a9:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ao != 0 {
		o = ao
		goto bb
	}
	cH = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ap {
		goto bc
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = ap + 1
bc:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aq
	o = aq
bb:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ar != 0 {
		p = ar
		goto bd
	}
	cJ = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < as {
		goto be
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = as + 1
be:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = at
	p = at
bd:
	if 1 < uint32(l2) {
		g = n
		h = o
		i = p
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cL == 0 {
		bj = l2
		goto i
	}
	C = l2 + 1
	if C == 2 {
		g = n
		h = o
		i = p
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+64+C<<2)))
	if cM == 0 {
		bj = C
		goto i
	}
	g = n
	h = o
	i = p
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	goto g
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	goto h
s:
	eu = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[57])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[57])))
	a1 = ew
bh:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	ey = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[52])))
	if e == 0 {
		goto bi
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
bj:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[53])))
	a3 = m.Env.PyObject_VectorcallMethod(m, eA, b+176, int32(-2147483647), e)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if a3 != 0 {
		bf = a3
		goto u
	}
	k = 5912
	goto b
bi:
	j = 5912
	goto t
}
func Fn6971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bp, b, bq, f, v, w, P, x, Q, y, br, bs, bt, z, R int32
	var bu, bv, S, bw, bx, by, bz, T, bA, bB, bC, bD, U, bE, bF, bG int32
	var bH, V, bI, bJ, bK, bL, W, bM, bN, bO, bP, A, X, bQ, bR, Y int32
	var bS, bT, bU, bV, Z, bW, bX, bY, bZ, aa, b0, b1, b2, b3, ab, b4 int32
	var b5, b6, b7, ac, b8, b9, ca, cb, ad, cc, cd, ce, cf, ae, cg, ch int32
	var ci, cj, af, ck, cl, cm, cn, ag, co, cp, cq, cr, ah, cs, ct, cu int32
	var B, ai, cv, cw, aj, cx, cy, cz, cA, ak, cB, cC, cD, cE, al, cF int32
	var cG, am, l, an, n, ao, cH, ap, cI, aq, o, ar, cJ, as, cK, at int32
	var p, cL, C, cM, D, au, E, av, cN, F, aw, cO, cP, ax, cQ, cR int32
	var cS, cT, ay, cU, cV, cW, cX, az, cY, cZ, c0, c1, aA, c2, c3, c4 int32
	var c5, aB, c6, c7, c8, c9, G, aC, da, db, aD, dc, dd, de, df, aE int32
	var dg, dh, di, dj, aF, dk, dl, dm, dn, aG, do, dp, dq, dr, aH, ds int32
	var dt, du, dv, aI, dw, dx, dy, dz, aJ, dA, dB, dC, dD, aK, dE, dF int32
	var dG, dH, aL, dI, dJ, dK, dL, aM, dM, dN, dO, H, aN, dP, dQ, aO int32
	var dR, dS, dT, dU, aP, dV, dW, dX, dY, aQ, dZ, d0, aR, q, aS, I int32
	var aT, d1, aU, d2, aV, J, aW, d3, aX, d4, aY, r, d5, d6, d7, g int32
	var h, i, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, d, aZ, c, eu, K, a0, ev, ew int32
	var a1, ex, ey, e, a2, ez, eA, a3, a4, a5, a6, a7, a8, a9, j, ba int32
	var bb, bc, bd, k, be, bf, L, s, bg, bh, bi, bj, t, eB, eC, eD int32
	var N, u, bk, bl, bm, bn, bo int32
	_, _ = d7, eD
	O = 0
	bp = m.G0
	b = bp - 288
	m.G0 = b
	base.MemoryFill(m, b+64, O, int32(104))
	bq = m.G1
	base.MemoryCopy(m, b+176, bq+820368, int32(108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 79671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29282
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, r+106922, b)
	a = m.M
c:
	N = 0
p:
	u = *(*int32)(unsafe.Add(a, uint32(b+64+N)))
	if u == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	bm = N + 4
	if bm != 104 {
		N = bm
		goto p
	}
	bn = m.G1
	Fn6255(m, bn+79611, 5941, bn+2714)
	a = m.M
	bo = 0
q:
	m.G0 = b + 288
	return bo
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 79671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, t+106922, b+32)
	a = m.M
	goto c
a:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+104))
	el = *(*int32)(unsafe.Add(a, uint32(b)+100))
	em = *(*int32)(unsafe.Add(a, uint32(b)+96))
	en = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	er = *(*int32)(unsafe.Add(a, uint32(b)+76))
	es = *(*int32)(unsafe.Add(a, uint32(b)+72))
	et = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
r:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto s
	}
	j = 6331
t:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c == 0 {
		k = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		k = j
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
b:
	be = m.G1
	Fn6255(m, be+79611, k, be+2714)
	a = m.M
	bf = 0
u:
	L = 0
v:
	s = *(*int32)(unsafe.Add(a, uint32(b+64+L)))
	if s == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	bi = L + 4
	if bi != 104 {
		L = bi
		goto v
	}
	bo = bf
	goto q
f:
	if l2 != 2 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	cN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cN != 0 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
y:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cO != 0 {
		goto A
	}
	cP = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ax {
		goto B
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ax + 1
B:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
A:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cS != 0 {
		goto C
	}
	cT = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ay {
		goto D
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = ay + 1
D:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cV
C:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cW != 0 {
		goto E
	}
	cX = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < az {
		goto F
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = az + 1
F:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cZ
E:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c0 != 0 {
		goto G
	}
	c1 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aA {
		goto H
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aA + 1
H:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c4 != 0 {
		goto I
	}
	c5 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aB {
		goto J
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aB + 1
J:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c8 != 0 {
		goto K
	}
	c9 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[50])))
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aC + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
K:
	da = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if da != 0 {
		goto M
	}
	db = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aD {
		goto N
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aD + 1
N:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
M:
	de = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if de != 0 {
		goto O
	}
	df = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aE {
		goto P
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aE + 1
P:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dh
O:
	di = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if di != 0 {
		goto Q
	}
	dj = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < aF {
		goto R
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = aF + 1
R:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dm != 0 {
		goto S
	}
	dn = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < aG {
		goto T
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = aG + 1
T:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dp
S:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dq != 0 {
		goto U
	}
	dr = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < aH {
		goto V
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = aH + 1
V:
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
U:
	du = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if du != 0 {
		goto W
	}
	dv = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < aI {
		goto X
	}
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(dw))) = aI + 1
X:
	dx = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
W:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dy != 0 {
		goto Y
	}
	dz = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < aJ {
		goto Z
	}
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(dA))) = aJ + 1
Z:
	dB = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
Y:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dC != 0 {
		goto aa
	}
	dD = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < aK {
		goto ab
	}
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(dE))) = aK + 1
ab:
	dF = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dF
aa:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dG != 0 {
		goto ac
	}
	dH = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < aL {
		goto ad
	}
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(dI))) = aL + 1
ad:
	dJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dJ
ac:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dK != 0 {
		goto ae
	}
	dL = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < aM {
		goto af
	}
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(dM))) = aM + 1
af:
	dN = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
ae:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dO != 0 {
		goto ag
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
ag:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dP != 0 {
		goto ai
	}
	dQ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < aO {
		goto aj
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = aO + 1
aj:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dS
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dT != 0 {
		goto ak
	}
	dU = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < aP {
		goto al
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = aP + 1
al:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dW
ak:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dX != 0 {
		goto am
	}
	dY = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < aQ {
		goto an
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aQ + 1
an:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d0
am:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aR != 0 {
		I = aR
		goto ao
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aS + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	I = q
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aT != 0 {
		J = aT
		goto aq
	}
	d1 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < aU {
		goto ar
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = aU + 1
ar:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aV
	J = aV
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aW != 0 {
		g = I
		h = J
		i = aW
		goto a
	}
	d3 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < aX {
		goto as
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = aX + 1
as:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	g = I
	h = J
	i = aY
	goto a
g:
	y = 0
	br = m.G1
	bs = Fn6687(m, l3, l1+l2<<2, b+176, y, b+64, l2, v, br+79671, y)
	a = m.M
	if bs < y {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bt != 0 {
		goto at
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
at:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bu != 0 {
		goto av
	}
	bv = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < S {
		goto aw
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = S + 1
aw:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
av:
	by = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if by != 0 {
		goto ax
	}
	bz = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < T {
		goto ay
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = T + 1
ay:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bC != 0 {
		goto az
	}
	bD = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < U {
		goto aA
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = U + 1
aA:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
az:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bG != 0 {
		goto aB
	}
	bH = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < V {
		goto aC
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = V + 1
aC:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
aB:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bK != 0 {
		goto aD
	}
	bL = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < W {
		goto aE
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = W + 1
aE:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bO != 0 {
		goto aF
	}
	bP = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[50])))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
aF:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bQ != 0 {
		goto aH
	}
	bR = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Y {
		goto aI
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = Y + 1
aI:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bU != 0 {
		goto aJ
	}
	bV = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < Z {
		goto aK
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = Z + 1
aK:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY != 0 {
		goto aL
	}
	bZ = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aa {
		goto aM
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aa + 1
aM:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b2 != 0 {
		goto aN
	}
	b3 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ab {
		goto aO
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ab + 1
aO:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
aN:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b6 != 0 {
		goto aP
	}
	b7 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ac {
		goto aQ
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = ac + 1
aQ:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ca != 0 {
		goto aR
	}
	cb = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ad {
		goto aS
	}
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(cc))) = ad + 1
aS:
	cd = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cd
aR:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ce != 0 {
		goto aT
	}
	cf = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ae {
		goto aU
	}
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(cg))) = ae + 1
aU:
	ch = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ch
aT:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ci != 0 {
		goto aV
	}
	cj = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < af {
		goto aW
	}
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(ck))) = af + 1
aW:
	cl = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
aV:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cm != 0 {
		goto aX
	}
	cn = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ag {
		goto aY
	}
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(co))) = ag + 1
aY:
	cp = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cp
aX:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cq != 0 {
		goto aZ
	}
	cr = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ah {
		goto a0
	}
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(cs))) = ah + 1
a0:
	ct = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ct
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cu != 0 {
		goto a1
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ai {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
a1:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cv != 0 {
		goto a3
	}
	cw = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aj {
		goto a4
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aj + 1
a4:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
a3:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cz != 0 {
		goto a5
	}
	cA = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ak {
		goto a6
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = ak + 1
a6:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cC
a5:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cD != 0 {
		goto a7
	}
	cE = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < al {
		goto a8
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = al + 1
a8:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cG
a7:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am != 0 {
		n = am
		goto a9
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	n = l
a9:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ao != 0 {
		o = ao
		goto bb
	}
	cH = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ap {
		goto bc
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = ap + 1
bc:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aq
	o = aq
bb:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ar != 0 {
		p = ar
		goto bd
	}
	cJ = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < as {
		goto be
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = as + 1
be:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = at
	p = at
bd:
	if 1 < uint32(l2) {
		g = n
		h = o
		i = p
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cL == 0 {
		bj = l2
		goto i
	}
	C = l2 + 1
	if C == 2 {
		g = n
		h = o
		i = p
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+64+C<<2)))
	if cM == 0 {
		bj = C
		goto i
	}
	g = n
	h = o
	i = p
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	goto g
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	goto h
s:
	eu = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[58])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[58])))
	a1 = ew
bh:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	ey = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[52])))
	if e == 0 {
		goto bi
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
bj:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[53])))
	a3 = m.Env.PyObject_VectorcallMethod(m, eA, b+176, int32(-2147483647), e)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if a3 != 0 {
		bf = a3
		goto u
	}
	k = 6320
	goto b
bi:
	j = 6320
	goto t
}
func Fn6972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bp, b, bq, f, v, w, P, x, Q, y, br, bs, bt, z, R int32
	var bu, bv, S, bw, bx, by, bz, T, bA, bB, bC, bD, U, bE, bF, bG int32
	var bH, V, bI, bJ, bK, bL, W, bM, bN, bO, bP, A, X, bQ, bR, Y int32
	var bS, bT, bU, bV, Z, bW, bX, bY, bZ, aa, b0, b1, b2, b3, ab, b4 int32
	var b5, b6, b7, ac, b8, b9, ca, cb, ad, cc, cd, ce, cf, ae, cg, ch int32
	var ci, cj, af, ck, cl, cm, cn, ag, co, cp, cq, cr, ah, cs, ct, cu int32
	var B, ai, cv, cw, aj, cx, cy, cz, cA, ak, cB, cC, cD, cE, al, cF int32
	var cG, am, l, an, n, ao, cH, ap, cI, aq, o, ar, cJ, as, cK, at int32
	var p, cL, C, cM, D, au, E, av, cN, F, aw, cO, cP, ax, cQ, cR int32
	var cS, cT, ay, cU, cV, cW, cX, az, cY, cZ, c0, c1, aA, c2, c3, c4 int32
	var c5, aB, c6, c7, c8, c9, G, aC, da, db, aD, dc, dd, de, df, aE int32
	var dg, dh, di, dj, aF, dk, dl, dm, dn, aG, do, dp, dq, dr, aH, ds int32
	var dt, du, dv, aI, dw, dx, dy, dz, aJ, dA, dB, dC, dD, aK, dE, dF int32
	var dG, dH, aL, dI, dJ, dK, dL, aM, dM, dN, dO, H, aN, dP, dQ, aO int32
	var dR, dS, dT, dU, aP, dV, dW, dX, dY, aQ, dZ, d0, aR, q, aS, I int32
	var aT, d1, aU, d2, aV, J, aW, d3, aX, d4, aY, r, d5, d6, d7, g int32
	var h, i, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, d, aZ, c, eu, K, a0, ev, ew int32
	var a1, ex, ey, e, a2, ez, eA, a3, a4, a5, a6, a7, a8, a9, j, ba int32
	var bb, bc, bd, k, be, bf, L, s, bg, bh, bi, bj, t, eB, eC, eD int32
	var N, u, bk, bl, bm, bn, bo int32
	_, _ = d7, eD
	O = 0
	bp = m.G0
	b = bp - 288
	m.G0 = b
	base.MemoryFill(m, b+64, O, int32(104))
	bq = m.G1
	base.MemoryCopy(m, b+176, bq+820368, int32(108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 57889
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29282
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, r+106922, b)
	a = m.M
c:
	N = 0
p:
	u = *(*int32)(unsafe.Add(a, uint32(b+64+N)))
	if u == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	bm = N + 4
	if bm != 104 {
		N = bm
		goto p
	}
	bn = m.G1
	Fn6255(m, bn+57828, 6349, bn+2714)
	a = m.M
	bo = 0
q:
	m.G0 = b + 288
	return bo
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 57889
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, t+106922, b+32)
	a = m.M
	goto c
a:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+104))
	el = *(*int32)(unsafe.Add(a, uint32(b)+100))
	em = *(*int32)(unsafe.Add(a, uint32(b)+96))
	en = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	er = *(*int32)(unsafe.Add(a, uint32(b)+76))
	es = *(*int32)(unsafe.Add(a, uint32(b)+72))
	et = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
r:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto s
	}
	j = 6739
t:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c == 0 {
		k = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		k = j
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
b:
	be = m.G1
	Fn6255(m, be+57828, k, be+2714)
	a = m.M
	bf = 0
u:
	L = 0
v:
	s = *(*int32)(unsafe.Add(a, uint32(b+64+L)))
	if s == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	bi = L + 4
	if bi != 104 {
		L = bi
		goto v
	}
	bo = bf
	goto q
f:
	if l2 != 2 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	cN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cN != 0 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
y:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cO != 0 {
		goto A
	}
	cP = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ax {
		goto B
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ax + 1
B:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
A:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cS != 0 {
		goto C
	}
	cT = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ay {
		goto D
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = ay + 1
D:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cV
C:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cW != 0 {
		goto E
	}
	cX = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < az {
		goto F
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = az + 1
F:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cZ
E:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c0 != 0 {
		goto G
	}
	c1 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aA {
		goto H
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aA + 1
H:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c4 != 0 {
		goto I
	}
	c5 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aB {
		goto J
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aB + 1
J:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c8 != 0 {
		goto K
	}
	c9 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[50])))
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aC + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
K:
	da = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if da != 0 {
		goto M
	}
	db = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aD {
		goto N
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aD + 1
N:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
M:
	de = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if de != 0 {
		goto O
	}
	df = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aE {
		goto P
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aE + 1
P:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dh
O:
	di = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if di != 0 {
		goto Q
	}
	dj = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < aF {
		goto R
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = aF + 1
R:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dm != 0 {
		goto S
	}
	dn = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < aG {
		goto T
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = aG + 1
T:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dp
S:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dq != 0 {
		goto U
	}
	dr = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < aH {
		goto V
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = aH + 1
V:
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
U:
	du = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if du != 0 {
		goto W
	}
	dv = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < aI {
		goto X
	}
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(dw))) = aI + 1
X:
	dx = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
W:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dy != 0 {
		goto Y
	}
	dz = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < aJ {
		goto Z
	}
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(dA))) = aJ + 1
Z:
	dB = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
Y:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dC != 0 {
		goto aa
	}
	dD = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < aK {
		goto ab
	}
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(dE))) = aK + 1
ab:
	dF = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dF
aa:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dG != 0 {
		goto ac
	}
	dH = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < aL {
		goto ad
	}
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(dI))) = aL + 1
ad:
	dJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dJ
ac:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dK != 0 {
		goto ae
	}
	dL = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < aM {
		goto af
	}
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(dM))) = aM + 1
af:
	dN = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
ae:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dO != 0 {
		goto ag
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
ag:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dP != 0 {
		goto ai
	}
	dQ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < aO {
		goto aj
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = aO + 1
aj:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dS
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dT != 0 {
		goto ak
	}
	dU = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < aP {
		goto al
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = aP + 1
al:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dW
ak:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dX != 0 {
		goto am
	}
	dY = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < aQ {
		goto an
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aQ + 1
an:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d0
am:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aR != 0 {
		I = aR
		goto ao
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aS + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	I = q
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aT != 0 {
		J = aT
		goto aq
	}
	d1 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < aU {
		goto ar
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = aU + 1
ar:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aV
	J = aV
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aW != 0 {
		g = I
		h = J
		i = aW
		goto a
	}
	d3 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < aX {
		goto as
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = aX + 1
as:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	g = I
	h = J
	i = aY
	goto a
g:
	y = 0
	br = m.G1
	bs = Fn6687(m, l3, l1+l2<<2, b+176, y, b+64, l2, v, br+57889, y)
	a = m.M
	if bs < y {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bt != 0 {
		goto at
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
at:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bu != 0 {
		goto av
	}
	bv = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < S {
		goto aw
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = S + 1
aw:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
av:
	by = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if by != 0 {
		goto ax
	}
	bz = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < T {
		goto ay
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = T + 1
ay:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bC != 0 {
		goto az
	}
	bD = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < U {
		goto aA
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = U + 1
aA:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
az:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bG != 0 {
		goto aB
	}
	bH = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < V {
		goto aC
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = V + 1
aC:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
aB:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bK != 0 {
		goto aD
	}
	bL = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < W {
		goto aE
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = W + 1
aE:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bO != 0 {
		goto aF
	}
	bP = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[50])))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
aF:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bQ != 0 {
		goto aH
	}
	bR = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Y {
		goto aI
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = Y + 1
aI:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bU != 0 {
		goto aJ
	}
	bV = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < Z {
		goto aK
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = Z + 1
aK:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY != 0 {
		goto aL
	}
	bZ = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aa {
		goto aM
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aa + 1
aM:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b2 != 0 {
		goto aN
	}
	b3 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ab {
		goto aO
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ab + 1
aO:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
aN:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b6 != 0 {
		goto aP
	}
	b7 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ac {
		goto aQ
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = ac + 1
aQ:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ca != 0 {
		goto aR
	}
	cb = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ad {
		goto aS
	}
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(cc))) = ad + 1
aS:
	cd = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cd
aR:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ce != 0 {
		goto aT
	}
	cf = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ae {
		goto aU
	}
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(cg))) = ae + 1
aU:
	ch = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ch
aT:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ci != 0 {
		goto aV
	}
	cj = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < af {
		goto aW
	}
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(ck))) = af + 1
aW:
	cl = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
aV:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cm != 0 {
		goto aX
	}
	cn = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ag {
		goto aY
	}
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(co))) = ag + 1
aY:
	cp = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cp
aX:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cq != 0 {
		goto aZ
	}
	cr = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ah {
		goto a0
	}
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(cs))) = ah + 1
a0:
	ct = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ct
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cu != 0 {
		goto a1
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ai {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
a1:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cv != 0 {
		goto a3
	}
	cw = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aj {
		goto a4
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aj + 1
a4:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
a3:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cz != 0 {
		goto a5
	}
	cA = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ak {
		goto a6
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = ak + 1
a6:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cC
a5:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cD != 0 {
		goto a7
	}
	cE = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < al {
		goto a8
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = al + 1
a8:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cG
a7:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am != 0 {
		n = am
		goto a9
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	n = l
a9:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ao != 0 {
		o = ao
		goto bb
	}
	cH = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ap {
		goto bc
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = ap + 1
bc:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aq
	o = aq
bb:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ar != 0 {
		p = ar
		goto bd
	}
	cJ = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < as {
		goto be
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = as + 1
be:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = at
	p = at
bd:
	if 1 < uint32(l2) {
		g = n
		h = o
		i = p
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cL == 0 {
		bj = l2
		goto i
	}
	C = l2 + 1
	if C == 2 {
		g = n
		h = o
		i = p
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+64+C<<2)))
	if cM == 0 {
		bj = C
		goto i
	}
	g = n
	h = o
	i = p
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	goto g
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	goto h
s:
	eu = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[59])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[59])))
	a1 = ew
bh:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	ey = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[52])))
	if e == 0 {
		goto bi
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
bj:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[53])))
	a3 = m.Env.PyObject_VectorcallMethod(m, eA, b+176, int32(-2147483647), e)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if a3 != 0 {
		bf = a3
		goto u
	}
	k = 6728
	goto b
bi:
	j = 6728
	goto t
}
func Fn6973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bp, b, bq, f, v, w, P, x, Q, y, br, bs, bt, z, R int32
	var bu, bv, S, bw, bx, by, bz, T, bA, bB, bC, bD, U, bE, bF, bG int32
	var bH, V, bI, bJ, bK, bL, W, bM, bN, bO, bP, A, X, bQ, bR, Y int32
	var bS, bT, bU, bV, Z, bW, bX, bY, bZ, aa, b0, b1, b2, b3, ab, b4 int32
	var b5, b6, b7, ac, b8, b9, ca, cb, ad, cc, cd, ce, cf, ae, cg, ch int32
	var ci, cj, af, ck, cl, cm, cn, ag, co, cp, cq, cr, ah, cs, ct, cu int32
	var B, ai, cv, cw, aj, cx, cy, cz, cA, ak, cB, cC, cD, cE, al, cF int32
	var cG, am, l, an, n, ao, cH, ap, cI, aq, o, ar, cJ, as, cK, at int32
	var p, cL, C, cM, D, au, E, av, cN, F, aw, cO, cP, ax, cQ, cR int32
	var cS, cT, ay, cU, cV, cW, cX, az, cY, cZ, c0, c1, aA, c2, c3, c4 int32
	var c5, aB, c6, c7, c8, c9, G, aC, da, db, aD, dc, dd, de, df, aE int32
	var dg, dh, di, dj, aF, dk, dl, dm, dn, aG, do, dp, dq, dr, aH, ds int32
	var dt, du, dv, aI, dw, dx, dy, dz, aJ, dA, dB, dC, dD, aK, dE, dF int32
	var dG, dH, aL, dI, dJ, dK, dL, aM, dM, dN, dO, H, aN, dP, dQ, aO int32
	var dR, dS, dT, dU, aP, dV, dW, dX, dY, aQ, dZ, d0, aR, q, aS, I int32
	var aT, d1, aU, d2, aV, J, aW, d3, aX, d4, aY, r, d5, d6, d7, g int32
	var h, i, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, d, aZ, c, eu, K, a0, ev, ew int32
	var a1, ex, ey, e, a2, ez, eA, a3, a4, a5, a6, a7, a8, a9, j, ba int32
	var bb, bc, bd, k, be, bf, L, s, bg, bh, bi, bj, t, eB, eC, eD int32
	var N, u, bk, bl, bm, bn, bo int32
	_, _ = d7, eD
	O = 0
	bp = m.G0
	b = bp - 288
	m.G0 = b
	base.MemoryFill(m, b+64, O, int32(104))
	bq = m.G1
	base.MemoryCopy(m, b+176, bq+820368, int32(108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 74572
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29282
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, r+106922, b)
	a = m.M
c:
	N = 0
p:
	u = *(*int32)(unsafe.Add(a, uint32(b+64+N)))
	if u == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	bm = N + 4
	if bm != 104 {
		N = bm
		goto p
	}
	bn = m.G1
	Fn6255(m, bn+74511, 6757, bn+2714)
	a = m.M
	bo = 0
q:
	m.G0 = b + 288
	return bo
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 74572
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, t+106922, b+32)
	a = m.M
	goto c
a:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+104))
	el = *(*int32)(unsafe.Add(a, uint32(b)+100))
	em = *(*int32)(unsafe.Add(a, uint32(b)+96))
	en = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	er = *(*int32)(unsafe.Add(a, uint32(b)+76))
	es = *(*int32)(unsafe.Add(a, uint32(b)+72))
	et = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
r:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto s
	}
	j = 7147
t:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c == 0 {
		k = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		k = j
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
b:
	be = m.G1
	Fn6255(m, be+74511, k, be+2714)
	a = m.M
	bf = 0
u:
	L = 0
v:
	s = *(*int32)(unsafe.Add(a, uint32(b+64+L)))
	if s == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	bi = L + 4
	if bi != 104 {
		L = bi
		goto v
	}
	bo = bf
	goto q
f:
	if l2 != 2 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	cN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cN != 0 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
y:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cO != 0 {
		goto A
	}
	cP = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ax {
		goto B
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ax + 1
B:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
A:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cS != 0 {
		goto C
	}
	cT = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ay {
		goto D
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = ay + 1
D:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cV
C:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cW != 0 {
		goto E
	}
	cX = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < az {
		goto F
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = az + 1
F:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cZ
E:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c0 != 0 {
		goto G
	}
	c1 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aA {
		goto H
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aA + 1
H:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c4 != 0 {
		goto I
	}
	c5 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aB {
		goto J
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aB + 1
J:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c8 != 0 {
		goto K
	}
	c9 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[50])))
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aC + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
K:
	da = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if da != 0 {
		goto M
	}
	db = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aD {
		goto N
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aD + 1
N:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
M:
	de = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if de != 0 {
		goto O
	}
	df = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aE {
		goto P
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aE + 1
P:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dh
O:
	di = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if di != 0 {
		goto Q
	}
	dj = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < aF {
		goto R
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = aF + 1
R:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dm != 0 {
		goto S
	}
	dn = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < aG {
		goto T
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = aG + 1
T:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dp
S:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dq != 0 {
		goto U
	}
	dr = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < aH {
		goto V
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = aH + 1
V:
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
U:
	du = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if du != 0 {
		goto W
	}
	dv = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < aI {
		goto X
	}
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(dw))) = aI + 1
X:
	dx = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
W:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dy != 0 {
		goto Y
	}
	dz = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < aJ {
		goto Z
	}
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(dA))) = aJ + 1
Z:
	dB = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
Y:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dC != 0 {
		goto aa
	}
	dD = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < aK {
		goto ab
	}
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(dE))) = aK + 1
ab:
	dF = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dF
aa:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dG != 0 {
		goto ac
	}
	dH = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < aL {
		goto ad
	}
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(dI))) = aL + 1
ad:
	dJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dJ
ac:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dK != 0 {
		goto ae
	}
	dL = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < aM {
		goto af
	}
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(dM))) = aM + 1
af:
	dN = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
ae:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dO != 0 {
		goto ag
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
ag:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dP != 0 {
		goto ai
	}
	dQ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < aO {
		goto aj
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = aO + 1
aj:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dS
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dT != 0 {
		goto ak
	}
	dU = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < aP {
		goto al
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = aP + 1
al:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dW
ak:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dX != 0 {
		goto am
	}
	dY = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < aQ {
		goto an
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aQ + 1
an:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d0
am:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aR != 0 {
		I = aR
		goto ao
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aS + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	I = q
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aT != 0 {
		J = aT
		goto aq
	}
	d1 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < aU {
		goto ar
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = aU + 1
ar:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aV
	J = aV
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aW != 0 {
		g = I
		h = J
		i = aW
		goto a
	}
	d3 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < aX {
		goto as
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = aX + 1
as:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	g = I
	h = J
	i = aY
	goto a
g:
	y = 0
	br = m.G1
	bs = Fn6687(m, l3, l1+l2<<2, b+176, y, b+64, l2, v, br+74572, y)
	a = m.M
	if bs < y {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bt != 0 {
		goto at
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
at:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bu != 0 {
		goto av
	}
	bv = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < S {
		goto aw
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = S + 1
aw:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
av:
	by = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if by != 0 {
		goto ax
	}
	bz = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < T {
		goto ay
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = T + 1
ay:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bC != 0 {
		goto az
	}
	bD = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < U {
		goto aA
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = U + 1
aA:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
az:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bG != 0 {
		goto aB
	}
	bH = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < V {
		goto aC
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = V + 1
aC:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
aB:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bK != 0 {
		goto aD
	}
	bL = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < W {
		goto aE
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = W + 1
aE:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bO != 0 {
		goto aF
	}
	bP = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[50])))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
aF:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bQ != 0 {
		goto aH
	}
	bR = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Y {
		goto aI
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = Y + 1
aI:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bU != 0 {
		goto aJ
	}
	bV = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < Z {
		goto aK
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = Z + 1
aK:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY != 0 {
		goto aL
	}
	bZ = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aa {
		goto aM
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aa + 1
aM:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b2 != 0 {
		goto aN
	}
	b3 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ab {
		goto aO
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ab + 1
aO:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
aN:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b6 != 0 {
		goto aP
	}
	b7 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ac {
		goto aQ
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = ac + 1
aQ:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ca != 0 {
		goto aR
	}
	cb = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ad {
		goto aS
	}
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(cc))) = ad + 1
aS:
	cd = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cd
aR:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ce != 0 {
		goto aT
	}
	cf = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ae {
		goto aU
	}
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(cg))) = ae + 1
aU:
	ch = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ch
aT:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ci != 0 {
		goto aV
	}
	cj = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < af {
		goto aW
	}
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(ck))) = af + 1
aW:
	cl = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
aV:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cm != 0 {
		goto aX
	}
	cn = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ag {
		goto aY
	}
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(co))) = ag + 1
aY:
	cp = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cp
aX:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cq != 0 {
		goto aZ
	}
	cr = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ah {
		goto a0
	}
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(cs))) = ah + 1
a0:
	ct = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ct
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cu != 0 {
		goto a1
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ai {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
a1:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cv != 0 {
		goto a3
	}
	cw = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aj {
		goto a4
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aj + 1
a4:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
a3:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cz != 0 {
		goto a5
	}
	cA = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ak {
		goto a6
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = ak + 1
a6:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cC
a5:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cD != 0 {
		goto a7
	}
	cE = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < al {
		goto a8
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = al + 1
a8:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cG
a7:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am != 0 {
		n = am
		goto a9
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	n = l
a9:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ao != 0 {
		o = ao
		goto bb
	}
	cH = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ap {
		goto bc
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = ap + 1
bc:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aq
	o = aq
bb:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ar != 0 {
		p = ar
		goto bd
	}
	cJ = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < as {
		goto be
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = as + 1
be:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = at
	p = at
bd:
	if 1 < uint32(l2) {
		g = n
		h = o
		i = p
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cL == 0 {
		bj = l2
		goto i
	}
	C = l2 + 1
	if C == 2 {
		g = n
		h = o
		i = p
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+64+C<<2)))
	if cM == 0 {
		bj = C
		goto i
	}
	g = n
	h = o
	i = p
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	goto g
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	goto h
s:
	eu = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[60])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[60])))
	a1 = ew
bh:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	ey = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[52])))
	if e == 0 {
		goto bi
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
bj:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[53])))
	a3 = m.Env.PyObject_VectorcallMethod(m, eA, b+176, int32(-2147483647), e)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if a3 != 0 {
		bf = a3
		goto u
	}
	k = 7136
	goto b
bi:
	j = 7136
	goto t
}
func Fn9421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, cJ, b, aJ, N, aK, ai, aL, aj, aM, ak, aN, cK, cL, al, aO int32
	var am, aP, an, aQ, O, cM, cN, cO, cP, cQ, aR, aS, ao, ap, cR, aq int32
	var ar, v, w, cS, cT, cU, cV, aT, cW, cX, cY, P, aU, cZ, as, c0 int32
	var C, aV, aW, c1, c2, c3, aX, e, c4, aY, c5, aZ, c6, c7, at, a0 int32
	var a1, a2, c8, au, c9, D, a3, a4, da, db, dc, a5, f, dd, de, av int32
	var aw, a6, a7, a8, a9, E, x, ba, bb, F, bc, bd, be, bf, n, df int32
	var dg, dh, Q, R, bg, bh, bi, bj, y, G, bk, bl, g, bm, bn, bo int32
	var bp, bq, br, i, di, bs, bt, o, dj, bu, bv, bw, c, dk, bx, by int32
	var p, bz, bA, bB, S, dl, bC, q, dm, T, ax, bD, bE, bF, bG, H int32
	var z, bH, bI, bJ, d, bK, bL, bM, bN, bO, bP, bQ, I, dn, ay, r int32
	var do, bR, az, bS, aA, bT, dp, U, s, t, V, bU, aB, aC, aD, J int32
	var h, bV, bW, bX, bY, dq, dr, ds, dt, bZ, W, b0, b1, b2, b3, b4 int32
	var b5, b6, du, b7, dv, b8, dw, dx, aE, b9, ca, dy, aF, dz, dA, cb int32
	var dB, dC, dD, dE, A, cc, cd, ce, cf, dF, dG, cg, ch, aG, ci, cj int32
	var ck, dH, dI, j, B, X, Y, cl, cm, Z, cn, co, cp, cq, aa, cr int32
	var cs, ct, aH, k, l, cu, cv, u, ab, cw, cx, ac, cy, cz, ad, cA int32
	var cB, K, ae, dJ, dK, dL, af, cC, cD, ag, cE, cF, ah, cG, cH, cI int32
	var L int32
	var dM, dN int64
	_, _ = cO, dL
	aI = 0
	cJ = m.G0
	b = cJ - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aJ = m.G1
	dM = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dN
	if l3 == aI {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto A
	}
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 40190
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 29282
	cM = m.G16
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, O+106922, b)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ag == 0 {
		goto i
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cE {
		goto i
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cF
	if cF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah == 0 {
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cG {
		goto j
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cH
	if cH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	cI = m.G1
	Fn9238(m, cI+40185, 198, cI+3054)
	a = m.M
	L = 0
g:
	m.G0 = b + 112
	return L
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if af == 0 {
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cC {
		goto f
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cD
	if cD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 40190
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 29282
	dJ = m.G16
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ae+106922, b+32)
	a = m.M
	goto e
aa:
	K = w + 2
	goto b
ab:
	K = w + 3
	goto b
ac:
	K = l2 + ap
	goto b
h:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	aU = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[63])))
	as = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[64])))
	c0 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, as, c0)
	a = m.M
	if C == P {
		goto ad
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		e = C
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aV + 1
	e = C
D:
	c4 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[65])))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if aZ == 0 {
		goto ae
	}
	c6 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, e, aY)
	a = m.M
	at = c6
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	if at == 0 {
		j = e
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	a2 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[63])))
	au = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[66])))
	c9 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, c8, au, c9)
	a = m.M
	if D == 0 {
		goto ag
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		f = D
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a3 + 1
	f = D
F:
	dd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	de = m.G32
	if dd == de {
		goto ah
	}
	E = f
	x = 0
	ba = b + 80 | 4
	bb = -2147483645
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	F = Fn9231(m, E, ba, bb)
	a = m.M
	if x == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	if F == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	df = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dg = m.G32
	if df == dg {
		goto aj
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	y = dh
	G = n
	bk = b + 84
	bl = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	g = Fn9231(m, G, bk, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	if y == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
H:
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	if g == i {
		j = i
		goto a
	}
	di = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[67])))
	o = m.Env.X_PyType_Lookup(m, bs, bt)
	a = m.M
	if o == 0 {
		goto al
	}
	dj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dj)+136))
	if bu != 0 {
		goto am
	}
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bv {
		c = o
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bv + 1
	c = o
J:
	dk = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[68])))
	p = m.Env.X_PyType_Lookup(m, bx, by)
	a = m.M
	if p == 0 {
		goto an
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+136))
	if bA != 0 {
		goto ao
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bB + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	bC = bz
	q = p
aq:
	dm = m.G32
	if bC == dm {
		goto ar
	}
	H = q
	z = 0
	bH = b + 84
	bI = -2147483648
as:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	d = Fn9231(m, H, bH, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	if z == bJ {
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		goto m
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	bM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bM {
		goto K
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bN
	if bN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	if d == bO {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bP {
		goto L
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bQ
	if bQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(I)+92))
	ay = dn
at:
	r = *(*int32)(unsafe.Add(a, uint32(ay)))
	if r == 0 {
		goto au
	}
	do = m.G5
	if r != do {
		goto av
	}
au:
	bR = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if bR != 0 {
		ay = bR
		goto at
	}
	az = 0
	U = az
	s = az
	t = az
aw:
	V = m.Env.PySequence_List(m, d)
	a = m.M
	if V != 0 {
		goto ax
	}
	bU = m.G1
	Fn9238(m, bU+40185, 200, bU+3054)
	a = m.M
	Fn9412(m, I, b+104, b+108, b+100)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	J = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if J == 0 {
		goto o
	}
	h = Fn9274(m, c, J)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bX {
		goto N
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bY
	if bY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	if h == 0 {
		goto o
	}
	dq = m.G26
	if h == dq {
		goto O
	}
	dr = m.G14
	if h == dr {
		goto O
	}
	ds = m.G5
	if h != ds {
		goto ay
	}
O:
	dt = m.G26
	aE = base.B2i32(h == dt)
az:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		goto P
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ca
	if ca != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	if aE < 0 {
		goto o
	}
	if aE != 0 {
		goto aA
	}
	dy = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9263(m, dy, aB, aC, aD)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
o:
	Fn9397(m, I, s, U, t)
	a = m.M
	B = 0
	X = d
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y == 0 {
		goto p
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		goto p
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm
	if cm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z == 0 {
		goto q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cn {
		goto q
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = co
	if co != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	if B == 0 {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cp {
		goto r
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cq
	if cq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa == 0 {
		goto s
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cr {
		goto s
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cs
	if cs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	ct = m.G1
	Fn9238(m, ct+40185, 199, ct+3054)
	a = m.M
	aH = 0
	if X == aH {
		u = aH
		goto t
	}
	k = aH
	l = X
d:
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cu {
		u = k
		goto t
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cv
	if cv != 0 {
		u = k
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	u = k
t:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ab == 0 {
		goto u
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cw {
		goto u
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cx
	if cx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
u:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ac == 0 {
		goto v
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		goto v
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cz
	if cz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
v:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad == 0 {
		L = u
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cA {
		L = u
		goto g
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cB
	if cB != 0 {
		L = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	L = u
	goto g
R:
	aR = 3
	aS = l2 & aR
	if aS == aR {
		ar = l2
		goto aB
	}
	ao = b + 64 + l2<<2
	ap = 0
aC:
	cR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cR == 0 {
		goto ac
	}
	aq = ap + 1
	if aS^aq != 3 {
		ao = ao + 4
		ap = aq
		goto aC
	}
	ar = l2 + aq
aB:
	if uint32(l2) < 3 {
		goto h
	}
	v = b + 64 + ar<<2
	w = ar
aD:
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	if cS == 0 {
		K = w
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cT != 0 {
		goto aE
	}
	K = w + 1
	goto b
X:
	cP = m.G1
	cQ = Fn9389(m, l3, aK, b+80, b+64, l2, N, cP+40190)
	a = m.M
	if cQ < 0 {
		goto e
	}
	goto R
A:
	if l2 != 3 {
		goto Z
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aO {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aO + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aP {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aP + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aQ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aQ + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	goto h
B:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aN {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aN + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	cK = m.G1
	cL = Fn9389(m, l3, aK, b+80, b+64, l2, N, cK+40190)
	a = m.M
	if cL < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto R
C:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aM {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aM + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	goto B
Y:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aL {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aL + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	goto C
aE:
	cU = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cU == 0 {
		goto aa
	}
	cV = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cV == 0 {
		goto ab
	}
	aT = w + 4
	if aT != 3 {
		v = v + 16
		w = aT
		goto aD
	}
	goto h
a:
	B = j
	X = 0
	goto Q
c:
	j = 0
	goto a
ad:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto aL
	}
	c1 = m.G20
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, aW, c2)
	a = m.M
	if c3 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	aX = Fn9245(m, as)
	a = m.M
	if aX == 0 {
		goto c
	}
	e = aX
	goto D
ae:
	c7 = m.Env.PyObject_GetAttr(m, e, aY)
	a = m.M
	at = c7
	goto af
ag:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto aM
	}
	da = m.G20
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, a4, db)
	a = m.M
	if dc == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	a5 = Fn9245(m, au)
	a = m.M
	if a5 == 0 {
		goto c
	}
	f = a5
	goto F
ah:
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a6 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a6 + 1
aN:
	a7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a7 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a7 + 1
aO:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto S
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	E = av
	x = aw
	ba = b + 80
	bb = 4
	goto ai
aj:
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bg {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bg + 1
aP:
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bh {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bh + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto T
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	y = Q
	G = R
	bk = b + 80
	bl = 2
	goto ak
al:
	dH = m.G4
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	m.Env.PyErr_SetObject(m, dI, bt)
	a = m.M
	j = i
	goto a
am:
	bw = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, o, g, bs)
	a = m.M
	if bw == 0 {
		j = i
		goto a
	}
	c = bw
	goto J
aA:
	Fn9206(m, aB)
	a = m.M
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	Fn9206(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	Fn9206(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	Fn9397(m, I, s, U, t)
	a = m.M
	ci = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < cj {
		k = ci
		l = d
		goto d
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = cj + 1
	k = ck
	l = d
	goto d
n:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		j = i
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		j = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
	goto a
an:
	dF = m.G4
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	m.Env.PyErr_SetObject(m, dG, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto n
ao:
	S = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, p, g, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	if S == 0 {
		goto n
	}
	dl = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bC = dl
	q = S
	goto aq
ar:
	T = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bD {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bD + 1
aR:
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bE {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bE + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto U
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	H = T
	z = ax
	bH = b + 80
	bI = 1
	goto as
av:
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bS {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bS + 1
aT:
	aA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bT {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bT + 1
aU:
	dp = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	U = r
	s = aA
	t = dp
	goto aw
w:
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto V
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	if A != 0 {
		goto aV
	}
	B = 0
	X = d
	goto Q
aW:
	dz = m.G1
	dA = m.Env.Py_EnterRecursiveCall(m, dz+14230)
	a = m.M
	if dA != 0 {
		goto W
	}
	cb = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, c, b7, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cb != 0 {
		A = cb
		goto w
	}
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB != 0 {
		goto W
	}
	dC = m.G1
	dD = m.G24
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	m.Env.PyErr_SetString(m, dE, dC+53211)
	a = m.M
W:
	A = 0
	goto w
ay:
	dx = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aE = dx
	goto az
ax:
	bZ = *(*int32)(unsafe.Add(a, uint32(I)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = U
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b0
	if W == b0 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b1 {
		goto x
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b2
	if b2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	if s == 0 {
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b3 {
		goto y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b4
	if b4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if t == 0 {
		goto z
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b5 {
		goto z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b6
	if b6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	du = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[69])))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(dv)+64))
	if b8 != 0 {
		goto aW
	}
	dw = m.Env.PyObject_Call(m, c, b7, int32(0))
	a = m.M
	A = dw
	goto w
aV:
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ce {
		k = V
		l = d
		goto d
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cf
	if cf != 0 {
		k = V
		l = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	k = V
	l = d
	goto d
}
func Fn11092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cZ, b, aG, c0, aa, aH, ak, aI, al, aJ, am, c1, c2, an, aK, ao int32
	var aL, ab, c3, c4, c5, ap, c6, c7, aM, aq, ar, aN, c8, aO, aP, as int32
	var x, y, c9, da, db, dc, aQ, dd, c, de, df, f, aR, dg, aS, aT int32
	var dh, aU, di, aV, dj, dk, g, dl, aW, dm, aX, dn, do, l, aY, aZ int32
	var a0, a1, a2, dp, dq, dr, ds, z, a3, a4, a5, a6, a7, dt, at, du int32
	var K, a8, a9, dv, dw, dx, ba, n, dy, bb, dz, bc, dA, dB, d, bd int32
	var be, bf, dC, bg, dD, bh, dE, dF, h, bi, au, dG, dH, L, bj, av int32
	var bk, bl, bm, bn, dI, dJ, bo, bp, bq, br, bs, bt, bu, i, dK, bv int32
	var bw, bx, dL, by, dM, bz, dN, dO, j, dP, bA, dQ, bB, dR, dS, o int32
	var bC, bD, bE, bF, bG, dT, dU, dV, dW, A, bH, bI, bJ, bK, bL, dX int32
	var aw, dY, N, bM, bN, dZ, d0, d1, bO, p, d2, bP, d3, bQ, d4, d5 int32
	var e, bR, bS, bT, d6, bU, d7, bV, d8, d9, k, bW, ax, ea, eb, O int32
	var bX, ay, bY, bZ, b0, ec, ed, b1, b2, b3, b4, b5, b6, b7, u, b8 int32
	var ee, az, ef, P, b9, ca, eg, eh, ei, cb, q, ej, cc, ek, cd, el int32
	var em, r, ce, cf, en, eo, aA, aB, cg, ch, ci, cj, Q, B, ck, cl int32
	var cm, cn, co, cp, cq, cr, cs, ac, ad, ct, R, S, T, cu, cv, cw int32
	var cx, cy, aC, ae, aD, cz, cA, aE, C, D, E, F, G, cB, cC, cD int32
	var cE, cF, cG, cH, s, H, I, U, cI, cJ, cK, aF, V, W, X, cL int32
	var cM, v, w, cN, cO, J, cP, t, af, cQ, cR, ag, cS, cT, Y, ah int32
	var ep, eq, er, ai, cU, cV, aj, cW, cX, cY, Z int32
	var es int64
	_, _ = c5, er
	cZ = m.G0
	b = cZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aG = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c0
	es = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = es
	if l3 == 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto d
	}
	if aa == 0 {
		goto x
	}
	aH = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto y
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 58256
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 29282
	c3 = m.G16
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, ab+106922, b)
	a = m.M
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj == 0 {
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cW {
		goto m
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cX
	if cX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	cY = m.G1
	Fn10774(m, cY+58195, 910, cY+3421)
	a = m.M
	Z = 0
f:
	m.G0 = b + 80
	return Z
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ai == 0 {
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cU {
		goto e
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cV
	if cV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 58256
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 29282
	ep = m.G16
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, ah+106922, b+32)
	a = m.M
	goto d
ad:
	Y = x + 2
	goto a
ae:
	Y = x + 3
	goto a
g:
	dd = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	de = m.G14
	df = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aR = base.B2i32(c == df) | (base.B2i32(c == de) | base.B2i32(c == dd))
	if aR != 1 {
		goto af
	}
	dg = m.G26
	aT = base.B2i32(c == dg)
ag:
	if aT == 0 {
		goto ah
	}
	dh = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[72])))
	di = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if aV == 0 {
		goto ai
	}
	dj = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, f, aU)
	a = m.M
	g = dj
aj:
	if g != 0 {
		goto ak
	}
	J = 915
b:
	cP = m.G1
	Fn10774(m, cP+58195, J, cP+3421)
	a = m.M
	t = 0
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if af == 0 {
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cQ {
		goto n
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cR
	if cR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag == 0 {
		Z = t
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cS {
		Z = t
		goto f
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cT
	if cT != 0 {
		Z = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	Z = t
	goto f
z:
	aM = (2 - l2) & 3
	if aM == 0 {
		as = l2
		goto al
	}
	aq = l2
	ar = b + 56 + l2<<2
	aN = aM
am:
	c8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if c8 == 0 {
		Y = aq
		goto a
	}
	aO = aq + 1
	aP = aN + -1
	if aP != 0 {
		aq = aO
		ar = ar + 4
		aN = aP
		goto am
	}
	as = aO
al:
	if uint32(l2+1) < 3 {
		goto g
	}
	x = as
	y = b + 56 + as<<2
an:
	c9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if c9 == 0 {
		Y = x
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if da != 0 {
		goto ao
	}
	Y = x + 1
	goto a
aa:
	ap = 0
	c6 = m.G1
	c7 = Fn10963(m, l3, aH, b+64, ap, b+56, l2, aa, c6+58256, ap)
	a = m.M
	if c7 < ap {
		goto d
	}
	goto z
x:
	if l2 != 2 {
		goto ac
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aK {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aK + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	goto g
y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aJ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aJ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	am = 0
	c1 = m.G1
	c2 = Fn10963(m, l3, aH, b+64, am, b+56, l2, aa, c1+58256, am)
	a = m.M
	if c2 < am {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto z
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aI {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aI + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	goto y
ao:
	db = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if db == 0 {
		goto ad
	}
	dc = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dc == 0 {
		goto ae
	}
	aQ = x + 4
	if aQ != 2 {
		x = aQ
		y = y + 16
		goto an
	}
	goto g
af:
	aS = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aS {
		aT = aS
		goto ag
	}
	J = 916
	goto b
i:
	if w == 0 {
		t = v
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cN {
		t = v
		goto h
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cO
	if cO != 0 {
		t = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	t = v
	goto h
o:
	cL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cL {
		v = V
		w = W
		goto i
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cM
	if cM != 0 {
		v = V
		w = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	v = V
	w = W
	goto i
c:
	if s == 0 {
		goto p
	}
	cI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cI {
		goto p
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cJ
	if cJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	cK = m.G1
	Fn10774(m, cK+58195, U, cK+3421)
	a = m.M
	aF = 0
	if I == aF {
		v = aF
		w = H
		goto i
	}
	V = aF
	W = H
	X = I
	goto o
A:
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	s = cD
	H = cF
	I = cG
	U = cH
	goto c
j:
	cB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cB {
		s = C
		H = E
		I = F
		U = G
		goto c
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cC
	if cC != 0 {
		s = C
		H = E
		I = F
		U = G
		goto c
	}
	cD = C
	cE = D
	cF = E
	cG = F
	cH = G
	goto A
B:
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		goto C
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	if aC == 0 {
		J = aD
		goto b
	}
	aE = 0
	C = aE
	D = aC
	E = aE
	F = aE
	G = aD
	goto j
D:
	aC = 0
	ae = cx
	aD = cy
	goto B
k:
	if aR == 0 {
		goto at
	}
	dK = m.G26
	bx = base.B2i32(c == dK)
au:
	if bx == 0 {
		goto av
	}
	dL = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[73])))
	dM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bz == 0 {
		goto aw
	}
	dN = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, f, by)
	a = m.M
	j = dN
ax:
	if j != 0 {
		goto ay
	}
	ac = 920
	ad = 0
q:
	ct = m.G1
	Fn10774(m, ct+58195, ac, ct+3421)
	a = m.M
	V = 0
	W = ad
	X = i
	goto o
ah:
	a7 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[74])))
	at = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[75])))
	du = *(*int32)(unsafe.Add(a, uint32(at)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dt, at, du)
	a = m.M
	if K == 0 {
		goto az
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a8 {
		n = K
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a8 + 1
	n = K
E:
	dy = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[76])))
	dz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bc == 0 {
		goto aA
	}
	dA = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, n, bb)
	a = m.M
	d = dA
aB:
	if d != 0 {
		goto aC
	}
	cx = n
	cy = 917
	goto D
ai:
	dk = m.Env.PyObject_GetAttr(m, f, aU)
	a = m.M
	g = dk
	goto aj
ak:
	dl = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[77])))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if aX == 0 {
		goto aD
	}
	dn = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	l = dn
aE:
	aY = 915
	if l == 0 {
		cx = g
		cy = aY
		goto D
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	if a1 == 0 {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if a2 == 0 {
		goto F
	}
	dp = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, g, l)
	a = m.M
	z = dp
G:
	if z == 0 {
		aC = l
		ae = g
		aD = aY
		goto B
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		i = z
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		i = z
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = z
	goto k
aD:
	do = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	l = do
	goto aE
F:
	if a0 == 0 {
		goto aF
	}
	dq = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if dq != 0 {
		dr = Fn11087(m, g, l)
		a = m.M
		z = dr
		goto G
	}
aF:
	ds = Fn11088(m, g, l)
	a = m.M
	z = ds
	goto G
az:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto I
	}
	dv = m.G20
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, a9, dw)
	a = m.M
	if dx != 0 {
		goto aG
	}
	J = 917
	goto b
I:
	ba = Fn10781(m, at)
	a = m.M
	if ba != 0 {
		n = ba
		goto E
	}
	J = 917
	goto b
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aA:
	dB = m.Env.PyObject_GetAttr(m, n, bb)
	a = m.M
	d = dB
	goto aB
aC:
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bf + 1
aH:
	dC = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[72])))
	dD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bh == 0 {
		goto aI
	}
	dE = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, f, bg)
	a = m.M
	h = dE
aJ:
	if h != 0 {
		goto aK
	}
	bn = 0
aL:
	C = d
	D = d
	E = bn
	F = 0
	G = 917
	goto j
aI:
	dF = m.Env.PyObject_GetAttr(m, f, bg)
	a = m.M
	h = dF
	goto aJ
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bo = m.Env.PyObject_VectorcallMethod(m, dJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		goto L
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		goto M
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if bo != 0 {
		i = bo
		goto k
	}
	J = 917
	goto b
aK:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bi + 1
aN:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	L = m.Env.PyObject_VectorcallMethod(m, dH, b+64, int32(-2147483647), au)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto r
	}
	av = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		bl = av
		goto aO
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk
aO:
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if L != 0 {
		goto aM
	}
	bn = au
	goto aL
s:
	cu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cu {
		s = R
		H = 0
		I = i
		U = T
		goto c
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cv
	cw = 0
	if cv != 0 {
		s = R
		H = cw
		I = i
		U = T
		goto c
	}
	cD = R
	cE = S
	cF = cw
	cG = i
	cH = T
	goto A
at:
	bv = 0
	bw = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bv <= bw {
		bx = bw
		goto au
	}
	ac = 921
	ad = bv
	goto q
t:
	ac = 922
	ad = 0
	goto q
N:
	C = e
	D = e
	E = cs
	F = i
	G = 922
	goto j
l:
	b8 = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[74])))
	az = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[75])))
	ef = *(*int32)(unsafe.Add(a, uint32(az)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ee, az, ef)
	a = m.M
	if P == 0 {
		goto aP
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b9 {
		q = P
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b9 + 1
	q = P
O:
	ej = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[76])))
	ek = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if cd == 0 {
		goto aQ
	}
	el = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, q, cc)
	a = m.M
	r = el
aR:
	if r != 0 {
		goto aS
	}
	C = 0
	D = q
	E = u
	F = i
	G = 924
	goto j
av:
	bL = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[74])))
	aw = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[75])))
	dY = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aw, dY)
	a = m.M
	if N == 0 {
		goto aT
	}
	bM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bM {
		p = N
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bM + 1
	p = N
P:
	d2 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[76])))
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bQ == 0 {
		goto aU
	}
	d4 = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, p, bP)
	a = m.M
	e = d4
aV:
	if e != 0 {
		goto aW
	}
	R = 0
	S = p
	T = 922
	goto s
aw:
	dO = m.Env.PyObject_GetAttr(m, f, by)
	a = m.M
	j = dO
	goto ax
ay:
	dP = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[80])))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bB == 0 {
		goto aX
	}
	dR = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	o = dR
aY:
	bC = 920
	if o != 0 {
		goto aZ
	}
	R = 0
	S = j
	T = bC
	goto s
aX:
	dS = m.Env.PyObject_GetAttr(m, c, bA)
	a = m.M
	o = dS
	goto aY
aZ:
	bD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+52))
	bF = *(*int32)(unsafe.Add(a, uint32(bD)+56))
	if bF == 0 {
		goto Q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if bG == 0 {
		goto Q
	}
	dT = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, j, o)
	a = m.M
	A = dT
R:
	if A == 0 {
		R = o
		S = j
		T = bC
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto S
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		u = A
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		u = A
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	u = A
	goto l
Q:
	if bE == 0 {
		goto a0
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if dU != 0 {
		dV = Fn11087(m, j, o)
		a = m.M
		A = dV
		goto R
	}
a0:
	dW = Fn11088(m, j, o)
	a = m.M
	A = dW
	goto R
aT:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto a1
	}
	dZ = m.G20
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, bN, d0)
	a = m.M
	if d1 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	bO = Fn10781(m, aw)
	a = m.M
	if bO == 0 {
		goto t
	}
	p = bO
	goto P
aU:
	d5 = m.Env.PyObject_GetAttr(m, p, bP)
	a = m.M
	e = d5
	goto aV
aW:
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bR {
		goto T
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bS
	if bS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bT + 1
a2:
	d6 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[73])))
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bV == 0 {
		goto a3
	}
	d8 = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, f, bU)
	a = m.M
	k = d8
a4:
	if k != 0 {
		goto a5
	}
	cs = 0
	goto N
a3:
	d9 = m.Env.PyObject_GetAttr(m, f, bU)
	a = m.M
	k = d9
	goto a4
a5:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bW + 1
a6:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	O = m.Env.PyObject_VectorcallMethod(m, eb, b+64, int32(-2147483647), ax)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bX {
		goto u
	}
	ay = bX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		bZ = ay
		goto a7
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bY {
		goto u
	}
	bZ = bY
a7:
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b0
	if b0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if O == 0 {
		cs = ax
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	b1 = m.Env.PyObject_VectorcallMethod(m, ed, b+64, int32(-2147483646), int32(0))
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto U
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	b4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b4 {
		goto V
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b5
	if b5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
V:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b6 {
		goto W
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b7
	if b7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	if b1 == 0 {
		goto t
	}
	u = b1
	goto l
v:
	ac = 924
	ad = u
	goto q
aP:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto a8
	}
	eg = m.G20
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, ca, eh)
	a = m.M
	if ei == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	cb = Fn10781(m, az)
	a = m.M
	if cb == 0 {
		goto v
	}
	q = cb
	goto O
aQ:
	em = m.Env.PyObject_GetAttr(m, q, cc)
	a = m.M
	r = em
	goto aR
aS:
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ce {
		goto X
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cf
	if cf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	en = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eo = m.G32
	if en == eo {
		goto a9
	}
	Q = r
	B = 0
	ck = b + 68
	cl = -2147483646
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	cm = 0
	cn = Fn10766(m, Q, ck, cl, cm)
	a = m.M
	if B == cm {
		goto w
	}
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < co {
		goto w
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cp
	if cp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	cq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cq {
		goto Y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cr
	if cr != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Y:
	if cn != 0 {
		V = cn
		W = u
		X = i
		goto o
	}
	goto v
a9:
	aA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cg {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cg + 1
bb:
	ch = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ch {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ch + 1
bc:
	ci = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ci {
		goto Z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cj
	if cj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	Q = aA
	B = aB
	ck = b + 64
	cl = 3
	goto ba
}
