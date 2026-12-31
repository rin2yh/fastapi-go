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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 81598
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 29262
	cP = m.G16
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, R+106450, b)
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
	Fn2266(m, cL+81355, 188, cL+777)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 81598
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 29262
	dV = m.G16
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, af+106450, b+32)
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
	Fn2266(m, aS+81355, 189, aS+777)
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
	cT = Fn2356(m, l3, aI, b+64, aq, b+80, l2, Q, cS+81598, aq)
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
	cO = Fn2356(m, l3, aI, b+64, am, b+80, l2, Q, cN+81598, am)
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
	Fn2266(m, cp+81355, co, cp+777)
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
	Fn2266(m, ct+81355, f, ct+777)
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
	Fn2266(m, bs+81355, 191, bs+777)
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
func Fn2813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, cZ, b, g, aN, aO, k, aP, aQ, aR, aq, ar, aS, as, aT, aU int32
	var aV, c0, c1, aW, c2, aX, c3, aY, T, aZ, at, au, a0, c4, a1, a2 int32
	var av, A, B, c5, c6, c7, c8, a3, aw, a4, ax, a5, c9, a6, da, a7 int32
	var l, c, a8, a9, ba, db, dc, f, bb, bc, U, dd, de, df, dg, H int32
	var dh, di, ay, dj, dk, dl, bd, n, be, dm, dn, do, dp, dq, az, bf int32
	var bg, bh, dr, I, bi, bj, bk, bl, ds, dt, C, bm, bn, bo, bp, bq int32
	var br, du, dv, p, dw, dx, dy, bs, dz, dA, o, bt, bu, bv, dB, dC int32
	var aA, aB, bw, bx, by, bz, J, D, bA, bB, bC, V, bD, bE, bF, bG int32
	var bH, bI, aC, bJ, dD, h, dE, bK, bL, dF, dG, u, aD, dH, dI, aE int32
	var aF, bM, bN, bO, bP, E, bQ, v, bR, dJ, w, bS, d, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, aG, b1, b2, b3, dK, b4, dL, b5, dM, dN, e int32
	var K, i, dO, b6, dP, dQ, b7, dR, dS, dT, dU, b8, W, b9, ca, cb int32
	var cc, cd, ce, dV, dW, dX, dY, cf, cg, dZ, d0, ch, d1, d2, d3, ci int32
	var d4, d5, X, cj, ck, cl, cm, cn, co, cp, q, j, r, s, cq, cr int32
	var L, cs, aH, aI, aJ, aK, aL, Y, Z, aa, ab, ac, ct, cu, N, O int32
	var P, Q, ad, ae, af, ag, cv, cw, R, x, ah, cx, cy, cz, aM, F int32
	var G, cA, cB, ai, cC, y, aj, cD, cE, ak, cF, cG, al, cH, cI, cJ int32
	var cK, cL, cM, cN, S, am, d6, d7, d8, an, cO, cP, ao, cQ, cR, ap int32
	var cS, cT, cU, cV, cW, cX, cY, z int32
	var d9, ea int64
	_, _ = df, d8
	t = 0
	cZ = m.G0
	b = cZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == t {
		z = t
		goto b
	}
	aN = 2
	if aN < l2 {
		goto ad
	}
	aO = aN
ae:
	k = m.Env.PyTuple_FromArray(m, l1+8, aO+-2)
	a = m.M
	if k != 0 {
		goto af
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		z = t
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ == 0 {
		cN = t
		goto y
	}
	z = t
b:
	m.G0 = b + 96
	return z
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao == 0 {
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cQ {
		goto o
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cR
	if cR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap == 0 {
		goto p
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cS {
		goto p
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cT
	if cT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	cU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= cU {
		goto z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cV
	if cV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto A
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	cY = m.G1
	Fn2591(m, cY+8779, 1183, cY+2886)
	a = m.M
	z = t
	goto b
q:
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if an == 0 {
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cO {
		goto c
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cP
	if cP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 8802
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 29262
	d6 = m.G16
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, am+106450, b+32)
	a = m.M
	goto q
ag:
	S = B + 2
	goto d
ah:
	S = B + 3
	goto d
y:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	z = cN
	goto b
af:
	aR = m.G1
	d9 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ea
	if l3 == 0 {
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto q
	}
	if aq == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aS + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
aj:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aT {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aT + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
ai:
	aU = 2
	if l2 < aU {
		goto am
	}
	aV = aU
an:
	c0 = m.G1
	c1 = Fn2694(m, l3, l1+l2<<2, b+64, g, b+80, aV, aq, c0+8802, 1)
	a = m.M
	if c1 < 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aW != 0 {
		T = aW
		goto ao
	}
	c2 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < aX {
		goto ap
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = aX + 1
ap:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	T = aY
ao:
	if 1 < l2 {
		l = T
		goto g
	}
	aZ = (2 - l2) & 3
	if aZ == 0 {
		av = l2
		goto aq
	}
	at = b + 80 + l2<<2
	au = l2
	a0 = aZ
ar:
	c4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if c4 == 0 {
		S = au
		goto d
	}
	a1 = au + 1
	a2 = a0 + -1
	if a2 != 0 {
		at = at + 4
		au = a1
		a0 = a2
		goto ar
	}
	av = a1
aq:
	if uint32(l2+1) < 3 {
		l = T
		goto g
	}
	A = b + 80 + av<<2
	B = av
as:
	c5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if c5 == 0 {
		S = B
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if c6 != 0 {
		goto at
	}
	S = B + 1
	goto d
ad:
	aO = l2
	goto ae
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aj == 0 {
		goto r
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cD {
		goto r
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cE
	if cE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
r:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ak == 0 {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cF {
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cG
	if cG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
s:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if al == 0 {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cH {
		goto t
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cI
	if cI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	cJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= cJ {
		goto C
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cK
	if cK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		z = y
		goto b
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM != 0 {
		z = y
		goto b
	}
	cN = y
	goto y
h:
	cC = m.G1
	Fn2591(m, cC+8779, ai, cC+2886)
	a = m.M
	y = 0
	goto e
au:
	dg = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[13])))
	dh = m.G5
	if H != dh {
		goto av
	}
	di = m.G5
	if f != di {
		goto i
	}
	I = 0
j:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if I != 0 {
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + 1
aw:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.Env.PyObject_VectorcallMethod(m, dt, b+64, int32(-2147483647), bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if C != 0 {
		goto ax
	}
	ai = 1185
	goto h
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 8802
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 29262
	dd = m.G16
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, U+106450, b)
	a = m.M
	goto c
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
az:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, dc, b+64, int32(-2147483647), ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if f != 0 {
		goto au
	}
	ai = 1184
	goto h
B:
	if l2 < 2 {
		goto ay
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a4 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a4 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a5 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a5 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	c9 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < a6 {
		goto aC
	}
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(da))) = a6 + 1
aC:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	l = a7
	goto g
am:
	aV = l2
	goto an
at:
	c7 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if c7 == 0 {
		goto ag
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if c8 == 0 {
		goto ah
	}
	a3 = B + 4
	if a3 != 2 {
		A = A + 16
		B = a3
		goto as
	}
	l = T
	goto g
k:
	cA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cA {
		y = F
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cB
	if cB != 0 {
		y = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	y = F
	goto e
l:
	if x == 0 {
		goto u
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cx {
		goto u
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cy
	if cy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	cz = m.G1
	Fn2591(m, cz+8779, ah, cz+2886)
	a = m.M
	aM = 0
	if R == aM {
		y = aM
		goto e
	}
	F = aM
	G = R
	goto k
H:
	cv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cv {
		R = ae
		x = af
		ah = ag
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cw
	if cw != 0 {
		R = ae
		x = af
		ah = ag
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	R = ae
	x = af
	ah = ag
	goto l
m:
	if N == 0 {
		R = O
		x = P
		ah = Q
		goto l
	}
	ad = N
	ae = O
	af = P
	ag = Q
	goto H
I:
	ct = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ct {
		N = Z
		O = aa
		P = ab
		Q = ac
		goto m
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cu
	if cu != 0 {
		N = Z
		O = aa
		P = ab
		Q = ac
		goto m
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	N = Z
	O = aa
	P = ab
	Q = ac
	goto m
J:
	if aH == 0 {
		N = aI
		O = aJ
		P = aK
		Q = aL
		goto m
	}
	Y = aH
	Z = aI
	aa = aJ
	ab = aK
	ac = aL
	goto I
f:
	cs = m.G1
	Fn2591(m, cs+8779, L, cs+2886)
	a = m.M
	F = 0
	G = d
	goto k
a:
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto K
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	aH = q
	aI = 0
	aJ = r
	aK = 0
	aL = s
	goto J
aD:
	dr = m.Env.PyUnicode_Equal(m, f, H)
	a = m.M
	I = base.B2i32(dr == 0)
	goto j
i:
	bd = 1184
	n = m.Env.PyObject_RichCompare(m, f, H, int32(3))
	a = m.M
	if n != 0 {
		goto aE
	}
	be = 0
	q = be
	j = f
	r = be
	s = bd
	goto a
av:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dj = m.G25
	if ay == dj {
		goto i
	}
	dk = m.G27
	if ay != dk {
		goto aF
	}
	if f != H {
		goto i
	}
	I = 0
	goto j
aF:
	dl = m.G33
	if ay != dl {
		goto i
	}
	if f != H {
		goto aD
	}
	I = 0
	goto j
aE:
	dm = m.G26
	if n == dm {
		goto L
	}
	dn = m.G14
	if n == dn {
		goto L
	}
	do = m.G5
	if n != do {
		goto aG
	}
L:
	dp = m.G26
	az = base.B2i32(n == dp)
aH:
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto M
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	bh = 0
	if bh <= az {
		I = az
		goto j
	}
	q = bh
	j = f
	r = 0
	s = bd
	goto a
aG:
	dq = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	az = dq
	goto aH
n:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bJ {
		h = aC
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bJ + 1
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = dD
aI:
	dE = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[16])))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if bL == 0 {
		goto aJ
	}
	dF = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, c, bK)
	a = m.M
	u = dF
aK:
	if u != 0 {
		goto aL
	}
	aD = 0
	Y = h
	Z = aD
	aa = aD
	ab = aD
	ac = 1187
	goto I
E:
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[17])))
	p = m.Env.PyNumber_Add(m, dv, a9)
	a = m.M
	if p != 0 {
		goto aM
	}
	ai = 1186
	goto h
ax:
	bo = 0
	bp = Fn2746(m, C, a9)
	a = m.M
	if !(bo <= bp) {
		q = 0
		j = C
		r = bo
		s = 1185
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	if bp == 0 {
		goto n
	}
	goto E
aM:
	dw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+87)))
	if dx&16 == 0 {
		goto O
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bs == 0 {
		goto O
	}
	dz = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	o = dz
aN:
	if o != 0 {
		goto aO
	}
	bt = 0
	ad = p
	ae = bt
	af = bt
	ag = 1186
	goto H
O:
	dA = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	o = dA
	goto aN
aO:
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bu {
		goto P
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	dB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dC = m.G32
	if dB == dC {
		goto aP
	}
	J = o
	D = 0
	bA = -2147483648
	bB = b + 68
aQ:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	V = Fn2583(m, J, bB, bA)
	a = m.M
	if D == bC {
		goto v
	}
	bD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bD {
		goto v
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bE
	if bE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		goto Q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bG
	if bG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	if V != 0 {
		goto aR
	}
	ai = 1186
	goto h
aP:
	aA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bw {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bw + 1
aS:
	bx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bx {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bx + 1
aT:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto R
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	J = aA
	D = aB
	bA = 1
	bB = b + 64
	goto aQ
aR:
	bH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bH {
		goto n
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bI
	if bI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto n
aJ:
	dG = m.Env.PyObject_GetAttr(m, c, bK)
	a = m.M
	u = dG
	goto aK
aL:
	dH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dI = m.G32
	if dH == dI {
		goto aU
	}
	E = h
	bQ = b + 68
	v = 0
	bR = -2147483648
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	dJ = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[18])))
	if w == 0 {
		b1 = E
		b2 = u
		b3 = v
		goto aW
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bS + 1
aX:
	d = m.Env.PyObject_Vectorcall(m, E, bQ, bR, w)
	a = m.M
	if v == 0 {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bV {
		goto S
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bW
	if bW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bX {
		goto T
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bY
	if bY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	bZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bZ {
		goto U
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b0
	if b0 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	if d != 0 {
		goto aY
	}
	aG = 0
	b1 = aG
	b2 = aG
	b3 = aG
aW:
	aH = b1
	aI = b2
	aJ = 0
	aK = b3
	aL = 1187
	goto J
aU:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bM {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bM + 1
aZ:
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bN {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bN + 1
a0:
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	E = aE
	bQ = b + 64
	v = aF
	bR = 1
	goto aV
aY:
	dK = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[19])))
	dL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if b5 == 0 {
		goto a1
	}
	dM = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, d, b4)
	a = m.M
	e = dM
a2:
	if e != 0 {
		goto a3
	}
	L = 1188
	goto f
a1:
	dN = m.Env.PyObject_GetAttr(m, d, b4)
	a = m.M
	e = dN
	goto a2
a3:
	K = 1188
	i = m.Env.PyDict_Copy(m, g)
	a = m.M
	if i == 0 {
		q = 0
		j = e
		r = d
		s = K
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dO)+64))
	if b6 == 0 {
		goto a4
	}
	dP = m.G1
	dQ = m.Env.Py_EnterRecursiveCall(m, dP+14230)
	a = m.M
	if dQ != 0 {
		q = i
		j = e
		r = d
		s = K
		goto a
	}
	b7 = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, e, k, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b7 != 0 {
		W = b7
		goto W
	}
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR != 0 {
		q = i
		j = e
		r = d
		s = K
		goto a
	}
	dS = m.G1
	dT = m.G24
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	m.Env.PyErr_SetString(m, dU, dS+53042)
	a = m.M
	q = i
	j = e
	r = d
	s = K
	goto a
W:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto X
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto Y
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cd {
		goto Z
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ce
	if ce != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Z:
	dV = m.G26
	if l == dV {
		goto aa
	}
	dW = m.G14
	if l == dW {
		goto aa
	}
	dX = m.G5
	if l != dX {
		goto a5
	}
aa:
	dY = m.G26
	cg = base.B2i32(l == dY)
a6:
	if cg == 0 {
		goto x
	}
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[20])))
	ch = m.Env.PySequence_Contains(m, d, d0)
	a = m.M
	if 0 <= ch {
		goto a7
	}
	L = 1189
	goto f
a4:
	b8 = m.Env.PyObject_Call(m, e, k, i)
	a = m.M
	if b8 == 0 {
		q = i
		j = e
		r = d
		s = K
		goto a
	}
	W = b8
	goto W
a5:
	cf = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= cf {
		cg = cf
		goto a6
	}
	L = 1189
	goto f
x:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	X = m.Env.PyObject_VectorcallMethod(m, d5, b+64, int32(-2147483646), int32(0))
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto ab
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	if ck != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if X != 0 {
		goto a9
	}
	L = 1191
	goto f
a7:
	if ch != 0 {
		goto x
	}
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[22])))
	d3 = m.Env.PyObject_SetItem(m, d, d2, l)
	a = m.M
	if 0 <= d3 {
		goto x
	}
	L = 1190
	goto f
a9:
	cl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cl {
		goto ac
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cm
	if cm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ac:
	cn = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < co {
		F = cn
		G = d
		goto k
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = co + 1
	F = cp
	G = d
	goto k
}
func Fn3673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cG, b, an, cH, N, ao, ad, ap, cI, cJ, ae, cK, cL, cM, cN, O int32
	var cO, cP, cQ, cR, cS, cT, P, cU, cV, cW, Q, aq, cX, cY, cZ, c0 int32
	var c1, R, ar, as, S, at, au, av, aw, T, k, ax, c2, ay, az, B int32
	var c3, c4, aA, aB, aC, aD, aE, c, aF, aG, c5, af, c6, C, aH, aI int32
	var c7, c8, c9, aJ, l, aK, da, ag, db, D, aL, aM, dc, dd, de, aN int32
	var v, df, dg, ah, ai, aO, aP, aQ, aR, aS, E, w, aT, aU, n, aV int32
	var aW, aX, aY, aZ, a0, dh, di, dj, dk, a1, a2, a3, a4, dl, a5, a6 int32
	var a7, a8, x, a9, dm, dn, U, ba, bb, bc, bd, do, be, dp, bf, dq int32
	var dr, h, ds, dt, du, dv, bg, bh, dw, aj, dx, F, bi, bj, dy, dz int32
	var dA, bk, p, dB, dC, ak, al, bl, bm, bn, bo, y, bp, G, bq, br int32
	var o, bs, bt, bu, bv, bw, V, bx, dD, by, bz, z, dE, dF, bA, bB int32
	var bC, bD, t, bE, bF, dG, H, dH, dI, dJ, dK, dL, i, bG, bH, bI int32
	var bJ, dM, dN, bK, dO, dP, dQ, I, bL, bM, bN, bO, bP, dR, dS, bQ int32
	var W, bR, bS, am, bT, bU, bV, bW, bX, bY, bZ, b0, dT, b1, dU, b2 int32
	var dV, dW, j, b3, X, b4, dX, b5, b6, A, dY, dZ, b7, b8, b9, ca int32
	var u, cb, cc, d0, J, d1, d2, d3, d4, d5, q, cd, ce, cf, cg, d6 int32
	var d7, ch, d8, d9, ea, K, ci, cj, ck, cl, cm, cn, co, cp, eb, ec int32
	var cq, Y, cr, cs, r, s, ct, cu, Z, aa, cv, cw, d, e, cx, g int32
	var f, cy, cz, ab, cA, cB, ac, cC, cD, L int32
	var ed, cE, cF int64
	_, _, _, _, _, _, _, _, _ = cN, cQ, cW, c1, c3, dE, dS, dY, ec
	cG = m.G0
	b = cG - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	an = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cH
	ed = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ed
	if l3 == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto d
	}
	if N == 0 {
		goto m
	}
	ao = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O + 28308
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O + 107070
	cO = m.G16
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, O+106450, b+16)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if S == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	av = m.G1
	Fn3552(m, av+28289, 250, av+3459)
	a = m.M
	L = 0
f:
	m.G0 = b + 112
	return L
T:
	aw = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[26])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[27])))
	if ax < 1 {
		goto n
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if c2 != 12 {
		goto n
	}
	ay = m.G1
	az = ax + -1
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[27]))) = az
	B = *(*int32)(unsafe.Add(a, uint32(ay+934404+az<<2)+1820))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = 0
	c3 = m.Env.PyObject_Init(m, B, T)
	a = m.M
	m.Env.PyObject_GC_Track(m, B)
	a = m.M
	c = B
U:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aF {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF + 1
V:
	aG = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[28])))
	af = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[29])))
	c6 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, c5, af, c6)
	a = m.M
	if C == 0 {
		goto W
	}
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aH {
		l = C
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aH + 1
	l = C
o:
	aK = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[28])))
	ag = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[30])))
	db = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, da, ag, db)
	a = m.M
	if D == 0 {
		goto X
	}
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aL {
		v = D
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aL + 1
	v = D
p:
	df = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dg = m.G32
	if df == dg {
		goto Y
	}
	aS = b + 100
	E = l
	w = 0
	aT = -2147483646
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	aU = 0
	n = Fn3548(m, E, aS, aT, aU)
	a = m.M
	if w == aU {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	if n != 0 {
		goto aa
	}
	d = c
	e = 253
a:
	cx = m.G1
	Fn3552(m, cx+28289, e, cx+3459)
	a = m.M
	g = d
	f = 0
b:
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cy {
		goto s
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cz
	if cz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ab == 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cA {
		goto i
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cB
	if cB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ac == 0 {
		L = f
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cC {
		L = f
		goto f
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cD
	if cD != 0 {
		L = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	L = f
	goto f
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = as
	if as != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto e
t:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Q != 0 {
		goto T
	}
	aq = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq + 28308
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cY
	cZ = m.G16
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, aq+96562, b+48)
	a = m.M
	goto d
Q:
	cR = m.G1
	cS = Fn3650(m, l3, ao, b+96, b+88, l2, N, cR+28308)
	a = m.M
	if cS < 0 {
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cT != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P + 28308
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P + 107070
	cU = m.G16
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, P+106450, b+64)
	a = m.M
	goto d
m:
	if l2 != 1 {
		goto S
	}
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 28308
	cK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cK
	cL = m.G16
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, ae+96562, b)
	a = m.M
	goto d
R:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ap + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	cI = m.G1
	cJ = Fn3650(m, l3, ao, b+96, b+88, l2, N, cI+28308)
	a = m.M
	if cJ < 0 {
		goto d
	}
	goto t
n:
	c4 = *(*int32)(unsafe.Add(a, uint32(T)+152))
	aA = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, T, 0)
	a = m.M
	if aA != 0 {
		c = aA
		goto U
	}
	aB = 250
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		d = aC
		e = aB
		goto a
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	d = aE
	e = aB
	goto a
W:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto u
	}
	c7 = m.G20
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, aI, c8)
	a = m.M
	if c9 != 0 {
		goto ac
	}
	d = c
	e = 253
	goto a
u:
	aJ = Fn3555(m, af)
	a = m.M
	if aJ != 0 {
		l = aJ
		goto o
	}
	d = c
	e = 253
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
v:
	cv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cv {
		d = c
		e = aa
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw
	if cw != 0 {
		d = c
		e = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	d = c
	e = aa
	goto a
X:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ad
	}
	dc = m.G20
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, aM, dd)
	a = m.M
	if de == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aN = Fn3555(m, ag)
	a = m.M
	if aN != 0 {
		v = aN
		goto p
	}
ae:
	Z = l
	aa = 253
	goto v
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aO {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aO + 1
af:
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aP + 1
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	aS = b + 96
	E = ah
	w = ai
	aT = 3
	goto Z
aa:
	dh = m.G26
	if n == dh {
		goto x
	}
	di = m.G14
	if n == di {
		goto x
	}
	dj = m.G5
	if n != dj {
		goto ah
	}
x:
	dk = m.G26
	a2 = base.B2i32(n == dk)
ai:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if a2 == 0 {
		goto aj
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = m.Env.PySequence_Contains(m, dl, k)
	a = m.M
	if 0 <= a5 {
		goto ak
	}
	d = c
	e = 254
	goto a
z:
	Z = q
	aa = 260
	goto v
c:
	ct = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ct {
		d = c
		e = s
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cu
	if cu != 0 {
		d = c
		e = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = c
	e = s
	goto a
ah:
	a1 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= a1 {
		a2 = a1
		goto ai
	}
	r = n
	s = 253
	goto c
al:
	eb = m.G5
	ec = Fn3570(m, q, eb, b+96)
	a = m.M
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+60)) = uint8(cq)
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Y == cq {
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cr {
		g = c
		f = Y
		goto b
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cs
	if cs != 0 {
		g = c
		f = Y
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = c
	f = Y
	goto b
A:
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	r = co
	s = cp
	goto c
B:
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto C
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	if bV == 0 {
		goto am
	}
	bY = m.G26
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < bZ {
		g = c
		f = bY
		goto b
	}
	b0 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b0))) = bZ + 1
	g = c
	f = b0
	goto b
aj:
	bh = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[28])))
	aj = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[31])))
	dx = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dw, aj, dx)
	a = m.M
	if F == 0 {
		goto an
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		p = F
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bi + 1
	p = F
D:
	dB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dC = m.G32
	if dB == dC {
		goto ao
	}
	y = 0
	bp = b + 100
	G = p
	bq = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	br = 0
	o = Fn3548(m, G, bp, bq, br)
	a = m.M
	if y == br {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	bu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	if o != 0 {
		goto aq
	}
	d = c
	e = 267
	goto a
ak:
	if a5 != 1 {
		goto ar
	}
	a6 = m.G14
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		g = c
		f = a6
		goto b
	}
	a8 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	g = c
	f = a8
	goto b
ar:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a9 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a9 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	U = m.Env.PyObject_VectorcallMethod(m, dn, b+96, int32(-2147483646), int32(0))
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if U == 0 {
		d = c
		e = 256
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	do = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[33])))
	dp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bf == 0 {
		goto at
	}
	dq = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, k, be)
	a = m.M
	h = dq
au:
	if h != 0 {
		goto av
	}
	d = c
	e = 257
	goto a
at:
	dr = m.Env.PyObject_GetAttr(m, k, be)
	a = m.M
	h = dr
	goto au
av:
	ds = m.G26
	if h == ds {
		goto H
	}
	dt = m.G14
	if h == dt {
		goto H
	}
	du = m.G5
	if h != du {
		goto aw
	}
H:
	dv = m.G26
	bV = base.B2i32(h == dv)
	goto B
aw:
	bg = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bg {
		bV = bg
		goto B
	}
	r = h
	s = 257
	goto c
an:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto I
	}
	dy = m.G20
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bj, dz)
	a = m.M
	if dA != 0 {
		goto ax
	}
	d = c
	e = 267
	goto a
I:
	bk = Fn3555(m, aj)
	a = m.M
	if bk != 0 {
		p = bk
		goto D
	}
	d = c
	e = 267
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ao:
	ak = *(*int32)(unsafe.Add(a, uint32(p)+8))
	al = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bl {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bl + 1
ay:
	bm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bm {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bm + 1
az:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	y = al
	bp = b + 96
	G = ak
	bq = 2
	goto ap
aq:
	bw = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[34])))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[35])))
	if bx < 1 {
		goto K
	}
	dD = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if dD != 20 {
		goto K
	}
	by = m.G1
	bz = bx + -1
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[35]))) = bz
	z = *(*int32)(unsafe.Add(a, uint32(by+934404+bz<<2)+1892))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cE
	*(*int64)(unsafe.Add(a, uint32(z))) = cE
	dE = m.Env.PyObject_Init(m, z, V)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	t = z
aA:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bE + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = o
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bF {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bF + 1
aC:
	dG = m.G2
	H = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[36])))
	dI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[37])))
	dJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[38])))
	dK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[39])))
	dL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[40])))
	i = Fn3675(m, dH, dG+1846, dI, t, dJ, dK, dL)
	a = m.M
	if i == 0 {
		I = t
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+60)))
	dN = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+60)) = uint8(dN)
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK
	if dM == bK {
		goto aD
	}
	dO = m.G1
	dP = m.G34
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	m.Env.PyErr_SetString(m, dQ, dO+57949)
	a = m.M
aE:
	am = 266
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		d = c
		e = am
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU != 0 {
		d = c
		e = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = c
	e = am
	goto a
aD:
	dR = m.G5
	dS = Fn3570(m, i, dR, b+96)
	a = m.M
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+60)) = uint8(bQ)
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if W == bQ {
		goto aE
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		g = c
		f = W
		goto b
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		g = c
		f = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = c
	f = W
	goto b
k:
	bL = 266
	bM = m.G1
	Fn3552(m, bM+35085, bL, bM+3459)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bN {
		r = o
		s = bL
		goto c
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bO
	bP = 266
	if bO == 0 {
		cn = I
		co = o
		cp = bP
		goto A
	}
	r = o
	s = bP
	goto c
K:
	dF = *(*int32)(unsafe.Add(a, uint32(V)+152))
	bA = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, V, 0)
	a = m.M
	if bA != 0 {
		t = bA
		goto aA
	}
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		I = bB
		goto k
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	I = bD
	goto k
am:
	dT = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[41])))
	dU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if b2 == 0 {
		goto aF
	}
	dV = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, k, b1)
	a = m.M
	j = dV
aG:
	if j != 0 {
		goto aH
	}
	d = c
	e = 263
	goto a
aF:
	dW = m.Env.PyObject_GetAttr(m, k, b1)
	a = m.M
	j = dW
	goto aG
aH:
	b3 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[42])))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[43])))
	if b4 < 1 {
		goto N
	}
	dX = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if dX != 20 {
		goto N
	}
	b5 = m.G1
	b6 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[43]))) = b6
	A = *(*int32)(unsafe.Add(a, uint32(b5+934404+b6<<2)+1856))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	cF = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = cF
	*(*int64)(unsafe.Add(a, uint32(A))) = cF
	dY = m.Env.PyObject_Init(m, A, X)
	a = m.M
	m.Env.PyObject_GC_Track(m, A)
	a = m.M
	u = A
aI:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	cc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cc {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cc + 1
aK:
	d0 = m.G2
	J = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[36])))
	d2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[44])))
	d3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[38])))
	d4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[39])))
	d5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[40])))
	q = Fn3675(m, d1, d0+1847, d2, u, d3, d4, d5)
	a = m.M
	if q == 0 {
		K = u
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cd {
		goto O
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ce
	if ce != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	cf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cf {
		goto P
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cg
	if cg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+60)))
	d7 = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+60)) = uint8(d7)
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ch
	if d6 == ch {
		goto al
	}
	d8 = m.G1
	d9 = m.G34
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	m.Env.PyErr_SetString(m, ea, d8+57949)
	a = m.M
	goto z
l:
	ci = 260
	cj = m.G1
	Fn3552(m, cj+35085, ci, cj+3459)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ck {
		r = j
		s = ci
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cl
	cm = 260
	if cl != 0 {
		r = j
		s = cm
		goto c
	}
	cn = K
	co = j
	cp = cm
	goto A
N:
	dZ = *(*int32)(unsafe.Add(a, uint32(X)+152))
	b7 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, X, 0)
	a = m.M
	if b7 != 0 {
		u = b7
		goto aI
	}
	b8 = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < b9 {
		K = b8
		goto l
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = b9 + 1
	K = ca
	goto l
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
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[45])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[46])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[47])))
	if F == aU {
		goto N
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[46])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[48])))
	if F == aX {
		aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn4685(m, aY, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		h = ae
		goto g
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[49])))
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
	m.Env.PyErr_SetString(m, ba, a8+53042)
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
	bj = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[45])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[45])))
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
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[47])))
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
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[46])))
	if e == B {
		C = Fn4674(m, l0, b+4)
		a = m.M
		c = C
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[48])))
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
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[50])))
	if e == H {
		I = Fn4695(m, l0, b)
		a = m.M
		d = I
		j = 0
		goto c
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[51])))
	if e == K {
		L = Fn4696(m, l0, b)
		a = m.M
		d = L
		j = 0
		goto c
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[52])))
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
	m.Env.PyErr_SetString(m, E, C+16638)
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
	x = m.Env.PyErr_Format(m, w, e+58867, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+106661)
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
	m.Env.PyErr_SetString(m, as, aq+16638)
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
	z = 64749
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+58867, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+106575)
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
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[53])))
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
func Fn6272(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn6274(m, l0)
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
	ag = Fn6289(m, e)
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
	aj = Fn6277(m, l0, G, l1, H)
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
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[54])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[55])))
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
func Fn6283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn6274(m, l0)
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
	aT = Fn6289(m, c)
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
	bk = Fn6277(m, l0, t, b, t)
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
	Fn6291(m, l1, l2, l3, 0)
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
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[56])))
	if F == aU {
		goto N
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[55])))
	if F != aV {
		goto O
	}
N:
	ad = Fn6283(m, c, l1, l2, l3, l4, l5)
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
	Fn6278(m, l0)
	a = m.M
	goto h
O:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[57])))
	if F == aX {
		aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn6283(m, aY, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		h = ae
		goto g
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[58])))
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
	bb = Fn6235(m, f, b|4, ak+base.B2i32(l3 != al)|-2147483648, al)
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
	m.Env.PyErr_SetString(m, ba, a8+53042)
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
	be = Fn6290(m, bd, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	as = 0
	bf = Fn6277(m, l0, n, b+28, as)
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
	bj = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[54])))
	av = 0
	Fn6281(m, i, base.B2i32(bi == bj), av)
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
	bn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[54])))
	ay = 0
	Fn6281(m, j, base.B2i32(bm == bn), ay)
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
func Fn6289(m *base.Module, l0 int32) int32 {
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
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[56])))
	if e != y {
		goto e
	}
	z = Fn6272(m, l0, b+4)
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
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[55])))
	if e == B {
		C = Fn6272(m, l0, b+4)
		a = m.M
		c = C
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[57])))
	if e != E {
		goto h
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = Fn6272(m, F, b+8)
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
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[59])))
	if e == H {
		I = Fn6293(m, l0, b)
		a = m.M
		d = I
		j = 0
		goto c
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[60])))
	if e == K {
		L = Fn6294(m, l0, b)
		a = m.M
		d = L
		j = 0
		goto c
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[61])))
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
	p = Fn6235(m, f, b+8|4, -2147483648, o)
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
func Fn6293(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn6298(m, l0, ap, 1)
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
func Fn6294(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn6299(m, l0, ap, 1)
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
func Fn6298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, E, C+16638)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn6300(m, F, k, 0)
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
	x = m.Env.PyErr_Format(m, w, e+58867, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+106661)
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
	B = Fn6283(m, g, A, i, j, 0, 1)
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
func Fn6299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, as, aq+16638)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn6300(m, au, G, 0)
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
	z = 64749
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+58867, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+106575)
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
	f = Fn6283(m, B, al, D, E, 0, 1)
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
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[62])))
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
	cR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
	eF = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[64])))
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
	cT = Fn6687(m, l3, l1+l2<<2, b+80, S, b+56, S, av, cS+40233, S)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR + 40233
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cV
	cW = m.G16
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, aR+96562, b+48)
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
	Fn6255(m, cP+40217, 2254, cP+2714)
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
	Fn6255(m, cI+40217, c, cI+2714)
	a = m.M
	o = 0
	goto b
e:
	aZ = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[66])))
	az = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[67])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[68])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T + 40233
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T + 29262
	da = m.G16
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, T+106450, b+16)
	a = m.M
	goto c
aq:
	c3 = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[69])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 40233
	cZ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cZ
	c0 = m.G16
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, aw+96562, b)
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
	dr = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[71])))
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
	E = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[72])))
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
	dU = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[66])))
	aG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[73])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[74])))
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
	dF = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[66])))
	aE = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[67])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[75])))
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
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[76])))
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
	ef = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[66])))
	aI = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[77])))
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
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[78])))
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
	ex = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[81])))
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
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[78])))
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
	eE = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eE
	w = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[83])))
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
	base.MemoryCopy(m, b+176, bq+818544, int32(108))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29262
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, r+106450, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29262
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, t+106450, b+32)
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
	G = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[84])))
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
	A = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[84])))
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
	K = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[85])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[85])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[86])))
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
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[87])))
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
	base.MemoryCopy(m, b+176, bq+818544, int32(108))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 62910
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29262
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, r+106450, b)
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
	Fn6255(m, bn+62848, 5135, bn+2714)
	a = m.M
	bo = 0
q:
	m.G0 = b + 288
	return bo
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 62910
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29262
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, t+106450, b+32)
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
	Fn6255(m, be+62848, k, be+2714)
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
	G = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[84])))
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
	bs = Fn6687(m, l3, l1+l2<<2, b+176, y, b+64, l2, v, br+62910, y)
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
	A = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[84])))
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
	K = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[88])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[88])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[86])))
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
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[87])))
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
	base.MemoryCopy(m, b+176, bq+818544, int32(108))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 20820
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29262
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, r+106450, b)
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
	Fn6255(m, bn+20757, 5538, bn+2714)
	a = m.M
	bo = 0
q:
	m.G0 = b + 288
	return bo
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 20820
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29262
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, t+106450, b+32)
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
	Fn6255(m, be+20757, k, be+2714)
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
	G = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[84])))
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
	bs = Fn6687(m, l3, l1+l2<<2, b+176, y, b+64, l2, v, br+20820, y)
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
	A = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[84])))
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
	K = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[89])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[89])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[86])))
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
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[87])))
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
	base.MemoryCopy(m, b+176, bq+818544, int32(108))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 79199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29262
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, r+106450, b)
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
	Fn6255(m, bn+79139, 5941, bn+2714)
	a = m.M
	bo = 0
q:
	m.G0 = b + 288
	return bo
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 79199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29262
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, t+106450, b+32)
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
	Fn6255(m, be+79139, k, be+2714)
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
	G = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[84])))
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
	bs = Fn6687(m, l3, l1+l2<<2, b+176, y, b+64, l2, v, br+79199, y)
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
	A = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[84])))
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
	K = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[90])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[90])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[86])))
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
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[87])))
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
	base.MemoryCopy(m, b+176, bq+818544, int32(108))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 57460
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29262
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, r+106450, b)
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
	Fn6255(m, bn+57399, 6349, bn+2714)
	a = m.M
	bo = 0
q:
	m.G0 = b + 288
	return bo
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 57460
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29262
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, t+106450, b+32)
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
	Fn6255(m, be+57399, k, be+2714)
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
	G = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[84])))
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
	bs = Fn6687(m, l3, l1+l2<<2, b+176, y, b+64, l2, v, br+57460, y)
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
	A = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[84])))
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
	K = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[91])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[91])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[86])))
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
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[87])))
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
	base.MemoryCopy(m, b+176, bq+818544, int32(108))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 74100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29262
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, r+106450, b)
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
	Fn6255(m, bn+74039, 6757, bn+2714)
	a = m.M
	bo = 0
q:
	m.G0 = b + 288
	return bo
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 74100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29262
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, t+106450, b+32)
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
	Fn6255(m, be+74039, k, be+2714)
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
	G = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[84])))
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
	bs = Fn6687(m, l3, l1+l2<<2, b+176, y, b+64, l2, v, br+74100, y)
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
	A = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[84])))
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
	K = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[92])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[92])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[86])))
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
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[87])))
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
func Fn8525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, bn, b, bo, F, G, U, bp, bq, j, y, br, bs, bt, z, V int32
	var H, W, bu, I, bv, q, X, A, bw, bx, by, Y, Z, aa, bz, bA int32
	var bB, ab, e, bC, bD, J, K, ac, ad, ae, af, o, r, ag, ah, ai int32
	var bE, bF, c, aj, ak, al, am, an, bG, bH, ao, ap, B, aq, bI, ar int32
	var L, as, at, s, bJ, bK, bL, bM, au, av, bN, bO, bP, C, aw, N int32
	var ax, ay, az, O, t, u, aA, aB, d, aC, aD, bQ, P, f, k, bR int32
	var bS, aE, aF, aG, aH, aI, h, i, aJ, bT, Q, bU, v, aK, aL, bV int32
	var bW, bX, aM, g, bY, bZ, R, S, aN, aO, aP, aQ, aR, w, p, aS int32
	var aT, aU, aV, aW, aX, aY, D, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, b0, a9, ba, b1, b2, b3, bb, l, bc, bd, be, bf, bg, bh, bi int32
	var bj, n, E, bk, bl, bm, x int32
	var b4 int64
	_, _, _, _, _ = bt, by, bM, bP, b3
	T = 0
	bn = m.G0
	b = bn - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	bo = m.G1
	b4 = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b4
	if l3 == T {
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 63335
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + 107070
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, A+106450, b+48)
	a = m.M
a:
	bm = m.G1
	Fn8440(m, bm+63312, 95, bm+2696)
	a = m.M
	x = 0
b:
	m.G0 = b + 128
	return x
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		x = n
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		x = n
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		x = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	x = n
	goto b
d:
	n = 0
	goto c
e:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	bj = m.G1
	Fn8440(m, bj+63312, 101, bj+2696)
	a = m.M
	goto d
f:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if l == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	bg = m.G1
	Fn8440(m, bg+63312, 101, bg+2696)
	a = m.M
	goto d
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto s
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	b0 = Fn8527(m)
	a = m.M
	if b0 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	a9 = m.G1
	if f != 0 {
		goto I
	}
	ba = 29262
J:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9 + ba
	b1 = m.G34
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, a9+55352, b+32)
	a = m.M
H:
	if f != 0 {
		l = 0
		goto f
	}
	bb = m.G1
	Fn8440(m, bb+63312, 101, bb+2696)
	a = m.M
	goto d
i:
	a5 = m.G1
	Fn8440(m, a5+63312, 101, a5+2696)
	a = m.M
	goto d
j:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bD = m.G32
	if bC == bD {
		goto K
	}
	o = 0
	r = e
	ag = b + 112 | 4
	ah = -2147483645
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	ai = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bF
	c = Fn8439(m, r, ag, ah)
	a = m.M
	if o == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if c == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = m.G13
	if an == bG {
		goto M
	}
	bH = m.G11
	if an != bH {
		goto N
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ao != 2 {
		s = ao
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aq {
		ar = ap
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aq + 1
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = bI
O:
	L = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if as <= 1073741823 {
		ay = B
		az = as
		O = L
		goto v
	}
	t = B
	u = L
w:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		h = t
		i = u
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB == 0 {
		aG = c
		aH = t
		aI = u
		goto x
	}
	h = t
	i = u
g:
	aJ = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[94])))
	Q = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[98])))
	bU = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bT, Q, bU)
	a = m.M
	if v == 0 {
		goto P
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		g = v
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
	g = v
y:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bZ = m.G32
	if bY == bZ {
		goto Q
	}
	aR = b + 116
	w = g
	p = 0
	aS = -2147483646
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	aT = Fn8439(m, w, aR, aS)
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
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if aT != 0 {
		D = aT
		goto S
	}
A:
	aY = m.G1
	Fn8440(m, aY+63312, 102, aY+2696)
	a = m.M
	D = 0
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		n = D
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		n = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = D
	goto c
T:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto U
	}
	bz = m.G20
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, aa, bA)
	a = m.M
	if bB == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ab = Fn8446(m, I)
	a = m.M
	if ab == 0 {
		goto i
	}
	e = ab
	goto j
V:
	if j == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
m:
	W = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[94])))
	I = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[95])))
	bv = *(*int32)(unsafe.Add(a, uint32(I)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bu, I, bv)
	a = m.M
	if q == 0 {
		goto T
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		e = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
	e = q
	goto j
n:
	if l2 != 1 {
		goto G
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	H = z
	goto m
o:
	bp = m.G1
	bq = Fn8516(m, l3, l1+l2<<2, b+112, b+108, l2, F, bp+63335)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bq < 0 {
		goto V
	}
	if l2 != 0 {
		H = j
		goto m
	}
	if j != 0 {
		H = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y + 63335
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y + 107070
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+106450, b+80)
	a = m.M
	goto a
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto o
K:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
Z:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto C
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	o = K
	r = J
	ag = b + 112
	ah = 4
	goto L
aa:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		l = d
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		l = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = d
	goto f
x:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	h = aH
	i = aI
	goto g
N:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto D
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(bQ)+112))
	f = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if f != 0 {
		goto ab
	}
	a6 = 0
	goto r
v:
	*(*int32)(unsafe.Add(a, uint32(O))) = az + 1
	t = ay
	u = O
	goto w
ac:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
ad:
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741824 <= ax {
		t = C
		u = N
		goto w
	}
	ay = C
	az = ax
	O = N
	goto v
u:
	if s < 3 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	bJ = m.G1
	bK = m.G34
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, bJ+106534, b)
	a = m.M
	goto e
M:
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at == 2 {
		goto ac
	}
	s = at
	goto u
ae:
	if s < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	au = m.G1
	if s != 0 {
		goto af
	}
	av = 29262
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au + av
	bN = m.G34
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, au+55352, b+16)
	a = m.M
	goto e
af:
	av = 107070
	goto ag
ab:
	k = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if k == 0 {
		a6 = 1
		goto r
	}
	bR = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bS = Fn8526(m, bR)
	a = m.M
	if bS < 0 {
		goto aa
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		h = f
		i = k
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		h = f
		i = k
		goto g
	}
	aG = d
	aH = f
	aI = k
	goto x
P:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto ah
	}
	bV = m.G20
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, aL, bW)
	a = m.M
	if bX == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aM = Fn8446(m, Q)
	a = m.M
	if aM == 0 {
		goto A
	}
	g = aM
	goto y
Q:
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aN + 1
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aO {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aO + 1
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	aR = b + 112
	w = R
	p = S
	aS = 3
	goto R
I:
	ba = 107070
	goto J
}
func Fn9046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, er, b, es, a9, ba, bF, bb, et, eu, u, as, ev, ew, ex, at int32
	var bG, v, w, c, bH, au, ey, ez, eA, bI, bJ, bK, eB, bc, eC, Z int32
	var bL, bM, eD, eE, eF, bN, h, bO, eG, eH, bP, bQ, bR, bS, bT, av int32
	var aw, eI, bU, eJ, bd, ax, ay, az, bV, e, aA, aa, s, j, eK, eL int32
	var bW, eM, be, bX, bf, bY, bZ, bg, bh, b0, b1, eN, eO, eP, b2, b3 int32
	var b4, b5, eQ, b6, eR, eS, b7, eT, eU, ab, b8, bi, aB, b9, ca, cb int32
	var x, bj, eV, eW, i, cc, eX, bk, eY, ac, cd, ce, eZ, e0, e1, cf int32
	var q, cg, ch, ci, cj, e2, e3, e4, e5, g, ad, ck, cl, cm, cn, e6 int32
	var e7, co, cp, cq, aC, aD, e8, cr, cs, e9, bl, aE, aF, aG, ct, aH int32
	var f, ae, cu, t, n, o, fa, fb, cv, fc, bm, cw, bn, cx, cy, bo int32
	var bp, cz, cA, fd, fe, ff, cB, cC, cD, d, bq, cE, fg, fh, cF, cG int32
	var aI, cH, fi, cI, br, cJ, cK, af, fj, fk, fl, fm, bs, cL, cM, fn int32
	var fo, fp, aJ, cN, bt, cO, cP, cQ, bu, ag, ah, cR, cS, k, cT, cU int32
	var fq, bv, y, ai, cV, fr, fs, cW, cX, cY, cZ, c0, l, p, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, ft, c9, fu, da, fv, fw, db, bw, fx, bx int32
	var by, dc, dd, de, fy, df, dg, fz, fA, fB, dh, aK, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, r, bz, dw, dx, fC, fD int32
	var dy, fE, fF, dz, B, fG, fH, fI, fJ, dA, fK, fL, dB, aj, dC, dD int32
	var dE, dF, fM, bA, aL, aM, bB, bC, dG, dH, aN, aO, aP, aQ, bD, dI int32
	var dJ, dK, dL, aR, dM, dN, dO, dP, dQ, dR, dS, C, D, E, F, G int32
	var H, I, J, dT, K, aS, aT, aU, aV, ak, aW, aX, aY, aZ, dU, dV int32
	var dW, dX, a0, a1, a2, a3, a4, a5, a6, a7, dY, dZ, z, L, N, O int32
	var P, Q, A, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, ee, R, S, T, U, V, W, X, ef, al, am, Y, an, ao, ap int32
	var eg, eh, ei, ej, ek, el, em, en, a8, eo, ep, eq, aq, ar int32
	var fN int64
	_, _, _, _, _ = ex, eA, fm, fp, fB
	bE = 0
	er = m.G0
	b = er - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bE
	es = m.G1
	fN = *(*int64)(unsafe.Add(a, uint32(es)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fN
	if l3 == bE {
		goto y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 < 0 {
		goto a
	}
	if a9 == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au + 58754
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au + 107070
	ey = m.G16
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, au+106450, b+48)
	a = m.M
a:
	eq = m.G1
	Fn8855(m, eq+58744, 188, eq+1770)
	a = m.M
	aq = b
	ar = 0
d:
	m.G0 = aq + 112
	return ar
A:
	if ao == 0 {
		goto j
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eg {
		goto j
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eh
	if eh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
j:
	if ap == 0 {
		goto k
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ei {
		goto k
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ej
	if ej != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	if am == 0 {
		goto l
	}
	ek = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ek {
		goto l
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = el
	if el != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
l:
	if al == 0 {
		goto m
	}
	em = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < em {
		goto m
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = en
	if en != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+100))
	if a8 == 0 {
		aq = Y
		ar = an
		goto d
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eo {
		aq = Y
		ar = an
		goto d
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ep
	if ep != 0 {
		aq = Y
		ar = an
		goto d
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aq = Y
	ar = an
	goto d
b:
	ef = m.G1
	Fn8855(m, ef+58744, W, ef+1770)
	a = m.M
	al = R
	am = S
	Y = T
	an = U
	ao = V
	ap = X
	goto A
B:
	R = ee
	S = ea
	T = b
	U = w
	V = eb
	W = ec
	X = ed
	goto b
C:
	ea = N
	eb = L
	ec = O
	ed = P
	ee = Q
	goto B
D:
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	ea = d4
	eb = d5
	ec = d6
	ed = d7
	ee = d8
	goto B
e:
	if z == 0 {
		goto n
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d0 {
		goto n
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d1
	if d1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	if A == 0 {
		goto C
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d2 {
		goto C
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d3
	if d3 != 0 {
		R = Q
		S = N
		T = b
		U = w
		V = L
		W = O
		X = P
		goto b
	}
	d4 = N
	d5 = L
	d6 = O
	d7 = P
	d8 = Q
	d9 = A
	goto D
E:
	dY = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dY {
		z = a0
		L = a2
		N = a3
		O = a4
		P = a5
		Q = a6
		A = a7
		goto e
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dZ
	if dZ != 0 {
		z = a0
		L = a2
		N = a3
		O = a4
		P = a5
		Q = a6
		A = a7
		goto e
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	z = a0
	L = a2
	N = a3
	O = a4
	P = a5
	Q = a6
	A = a7
	goto e
o:
	dU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dU {
		goto F
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dV
	if dV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
F:
	if K == 0 {
		goto p
	}
	dW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dW {
		goto p
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dX
	if dX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	if aT == 0 {
		z = aS
		L = aU
		N = aV
		O = aW
		P = aX
		Q = aY
		A = aZ
		goto e
	}
	a0 = aS
	a1 = aT
	a2 = aU
	a3 = aV
	a4 = aW
	a5 = aX
	a6 = aY
	a7 = aZ
	goto E
c:
	dT = 0
	K = C
	aS = dT
	aT = D
	aU = E
	aV = F
	ak = G
	aW = H
	aX = I
	aY = J
	aZ = dT
	goto o
G:
	dS = 0
	C = dS
	D = dS
	E = dM
	F = dN
	G = dO
	H = dP
	I = dQ
	J = dR
	goto c
H:
	aR = 0
	dM = aR
	dN = aR
	dO = c
	dP = 191
	dQ = aR
	dR = aR
	goto G
I:
	dL = 0
	R = dL
	S = dL
	T = b
	U = w
	V = dI
	W = dJ
	X = dK
	goto b
ap:
	bK = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[100])))
	bc = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[101])))
	eC = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eB, bc, eC)
	a = m.M
	if Z == 0 {
		goto aq
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bL {
		h = Z
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bL + 1
	h = Z
J:
	bO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eG = m.G11
	if bO == eG {
		goto ar
	}
	eH = m.G13
	if bO != eH {
		goto as
	}
ar:
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if bP <= 1073741823 {
		goto at
	}
	e = h
	aA = 0
	aa = 0
q:
	s = aA
	j = 0
K:
	if aa != 0 {
		goto au
	}
	eK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eL = m.G11
	bW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eK != eL {
		goto av
	}
	if bW <= s {
		goto f
	}
	eM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	be = *(*int32)(unsafe.Add(a, uint32(eM+s<<2)))
	bX = *(*int32)(unsafe.Add(a, uint32(be)))
	if bX < 1073741824 {
		bZ = bX
		bg = be
		goto L
	}
	bh = be
M:
	r = bh
	bz = s + 1
aw:
	if j == 0 {
		goto r
	}
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dw {
		goto r
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dx
	if dx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	fC = m.Env.PyObject_GetOptionalAttr(m, v, r, b+104)
	a = m.M
	if fC != 0 {
		goto ax
	}
	fD = m.G5
	dy = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < dy {
		goto ay
	}
	fE = m.G5
	*(*int32)(unsafe.Add(a, uint32(fE))) = dy + 1
ay:
	fF = m.G5
	B = fF
az:
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[102])))
	fI = m.Env.PyObject_GetOptionalAttr(m, fH, r, b+104)
	a = m.M
	if fI != 0 {
		goto aA
	}
	fJ = m.G5
	dA = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < dA {
		goto aB
	}
	fK = m.G5
	*(*int32)(unsafe.Add(a, uint32(fK))) = dA + 1
aB:
	fL = m.G5
	aj = fL
aC:
	dC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dC {
		goto N
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dD
	if dD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	dE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dE {
		goto O
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dF
	if dF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
O:
	if B == aj {
		s = bz
		j = r
		goto K
	}
	fM = m.Env.PySet_Add(m, c, r)
	a = m.M
	if fM == 0 {
		s = bz
		j = r
		goto K
	}
	bA = r
P:
	aL = 0
	aM = bA
aD:
	bB = 191
	bC = 0
	dG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dG {
		aN = aL
		aO = e
		aP = bC
		aQ = bB
		goto s
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dH
	if dH != 0 {
		aN = aL
		aO = e
		aP = bC
		aQ = bB
		goto s
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	aN = aL
	aO = e
	aP = bC
	aQ = bB
s:
	bD = 0
	C = aN
	D = aO
	E = aP
	F = bD
	G = c
	H = aQ
	I = bD
	J = bD
	goto c
aE:
	if u == 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
t:
	w = 0
	c = m.Env.PySet_New(m, w)
	a = m.M
	if c != 0 {
		goto ap
	}
	bH = 0
	dI = bH
	dJ = 191
	dK = bH
	goto I
y:
	if l2 != 1 {
		goto ao
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bG {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bG + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	v = at
	goto t
z:
	bb = 0
	et = m.G1
	eu = Fn9016(m, l3, l1+l2<<2, b+104, bb, b+100, l2, a9, et+58754, bb)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eu < bb {
		goto aE
	}
	if l2 != 0 {
		v = u
		goto t
	}
	if u != 0 {
		v = u
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as + 58754
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as + 107070
	ev = m.G16
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, as+106450, b+80)
	a = m.M
	goto a
an:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bF {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bF + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	goto z
aq:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aH
	}
	eD = m.G20
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, bM, eE)
	a = m.M
	if eF == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bN = Fn8853(m, bc)
	a = m.M
	if bN == 0 {
		goto H
	}
	h = bN
	goto J
Q:
	if 1073741823 < bd {
		e = ax
		aA = ay
		aa = az
		goto q
	}
	bV = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		e = ax
		aA = ay
		aa = az
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = ax
	aA = ay
	aa = az
	goto q
as:
	bS = 191
	bT = 0
	av = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if av != 0 {
		goto aI
	}
	aw = 0
	C = h
	D = aw
	E = bT
	F = aw
	G = c
	H = bS
	I = aw
	J = aw
	goto c
at:
	bQ = bP + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	bR = 0
	bd = bQ
	ax = h
	ay = bR
	az = bR
	goto Q
aI:
	eI = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(eI)+112))
	if bU == 0 {
		aN = h
		aO = av
		aP = bT
		aQ = bS
		goto s
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(h)))
	bd = eJ
	ax = av
	ay = -1
	az = bU
	goto Q
R:
	C = 0
	D = dp
	E = dq
	F = dr
	G = ds
	H = dt
	I = du
	J = dv
	goto c
S:
	do = 0
	R = do
	S = dm
	T = b
	U = w
	V = c
	W = dn
	X = do
	goto b
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[103])))
	i = Fn8843(m, eW, b+108, -2147483647)
	a = m.M
	if i != 0 {
		goto aK
	}
	dm = bj
	dn = 194
	goto S
aL:
	aB = 0
	Fn8888(m, ab, aB, aB, aB)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		dm = aB
		dn = b7
		goto S
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ca
	cb = 193
	x = 0
	if ca == x {
		d4 = x
		d5 = c
		d6 = cb
		d7 = x
		d8 = x
		d9 = ab
		goto D
	}
	R = x
	S = x
	T = b
	U = w
	V = c
	W = cb
	X = x
	goto b
aM:
	b8 = 0
	if j == b8 {
		goto aN
	}
	bA = j
	goto P
f:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto T
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	if j == 0 {
		goto u
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto u
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eQ != 0 {
		goto aJ
	}
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b6
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eS
	b7 = 193
	eT = m.G34
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	ab = Fn8843(m, eU, b+108, -2147483647)
	a = m.M
	if ab != 0 {
		goto aL
	}
	dI = c
	dJ = b7
	dK = b6
	goto I
au:
	b0 = m.T0[aa].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if b0 != 0 {
		r = b0
		bz = s
		goto aw
	}
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto f
	}
	eN = m.G15
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = Fn8879(m, b1, eO)
	a = m.M
	if eP == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(bg))) = bZ + 1
	bh = bg
	goto M
av:
	if bW <= s {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e+16+s<<2)))
	bY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bY {
		bh = bf
		goto M
	}
	bZ = bY
	bg = bf
	goto L
aN:
	bi = 0
	dp = e
	dq = b8
	dr = bi
	ds = c
	dt = 191
	du = bi
	dv = bi
	goto R
aK:
	cc = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[100])))
	bk = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[101])))
	eY = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, eX, bk, eY)
	a = m.M
	if ac == 0 {
		goto aO
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cd {
		q = ac
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cd + 1
	q = ac
U:
	cg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+52))
	ci = *(*int32)(unsafe.Add(a, uint32(cg)+56))
	if ci == 0 {
		goto V
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if cj == 0 {
		goto V
	}
	e2 = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, q, i)
	a = m.M
	g = e2
W:
	ad = 195
	if g != 0 {
		goto aP
	}
	ck = 0
	dM = c
	dN = ck
	dO = q
	dP = ad
	dQ = i
	dR = ck
	goto G
X:
	R = 0
	S = bj
	T = b
	U = w
	V = c
	W = 195
	X = i
	goto b
aO:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto aQ
	}
	eZ = m.G20
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, ce, e0)
	a = m.M
	if e1 == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	cf = Fn8853(m, bk)
	a = m.M
	if cf == 0 {
		goto X
	}
	q = cf
	goto U
V:
	if ch == 0 {
		goto aR
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	if e3 != 0 {
		e4 = Fn9047(m, q, i)
		a = m.M
		g = e4
		goto W
	}
aR:
	e5 = Fn9048(m, q, i)
	a = m.M
	g = e5
	goto W
aP:
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e6 = m.G11
	if cn == e6 {
		goto aS
	}
	e7 = m.G13
	if cn != e7 {
		goto aT
	}
aS:
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if co <= 1073741823 {
		goto aU
	}
	aH = 0
	f = g
	ae = 0
v:
	cu = 0
	t = aH
	n = cu
	o = cu
Z:
	if ae != 0 {
		goto aV
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fb = m.G11
	cv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fa != fb {
		goto aW
	}
	if cv <= t {
		goto g
	}
	fc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(fc+t<<2)))
	cw = *(*int32)(unsafe.Add(a, uint32(bm)))
	if cw < 1073741824 {
		cy = cw
		bo = bm
		goto aa
	}
	bp = bm
ab:
	d = bp
	bq = t + 1
aX:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fg = m.G13
	if cE == fg {
		goto aY
	}
	fh = m.G11
	if cE != fh {
		goto aZ
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cF != 2 {
		af = cF
		goto ac
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cH {
		cI = cG
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cH + 1
	fi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cI = fi
a0:
	br = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(br)))
	if cJ <= 1073741823 {
		cP = cJ
		cQ = aI
		bu = br
		goto ad
	}
	ag = aI
	ah = br
ae:
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		l = ag
		p = ah
		goto h
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cS
	if cS == 0 {
		cY = ag
		cZ = d
		c0 = ah
		goto af
	}
	l = ag
	p = ah
h:
	if n == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		goto w
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if o == 0 {
		goto x
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c3 {
		goto x
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c4
	if c4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	c5 = m.Env.PySet_Contains(m, c, l)
	a = m.M
	if -1 < c5 {
		c8 = c5
		goto ag
	}
	c6 = 0
	c7 = Fn9050(m, c, l)
	a = m.M
	if c6 <= c7 {
		c8 = c7
		goto ag
	}
	bx = c6
	by = 196
ah:
	di = bx
	dj = l
	dk = by
	dl = p
a1:
	C = di
	D = 0
	E = c
	F = dj
	G = f
	H = dk
	I = i
	J = dl
	goto c
ai:
	if 1073741823 < bl {
		aH = aE
		f = aF
		ae = aG
		goto v
	}
	ct = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		aH = aE
		f = aF
		ae = aG
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aH = aE
	f = aF
	ae = aG
	goto v
aT:
	aC = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if aC != 0 {
		goto a2
	}
	aD = 0
	a0 = aD
	a1 = g
	a2 = c
	a3 = aD
	a4 = 195
	a5 = i
	a6 = aD
	a7 = aD
	goto E
aU:
	cp = co + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cp
	cq = 0
	bl = cp
	aE = cq
	aF = g
	aG = cq
	goto ai
a2:
	e8 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(e8)+112))
	if cr == 0 {
		cs = 0
		dp = g
		dq = c
		dr = cs
		ds = aC
		dt = 195
		du = i
		dv = cs
		goto R
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(g)))
	bl = e9
	aE = -1
	aF = aC
	aG = cr
	goto ai
i:
	C = aK
	D = d
	E = c
	F = n
	G = f
	H = ad
	I = i
	J = o
	goto c
aj:
	dd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dd {
		goto ak
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = de
	if de != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ak:
	fy = Fn9051(m)
	a = m.M
	if fy != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dc
	df = m.G1
	if y != 0 {
		goto a4
	}
	dg = 29262
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = df + dg
	fz = m.G34
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, df+55352, b+32)
	a = m.M
a3:
	dh = 0
	K = 0
	aS = y
	aT = dh
	aU = c
	aV = n
	ak = f
	aW = ad
	aX = i
	aY = o
	aZ = dh
	goto o
a6:
	bx = bw
	by = 198
	goto ah
g:
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cB {
		goto al
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cC
	if cC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
al:
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cD {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cD + 1
a7:
	al = o
	am = n
	Y = b
	an = v
	ao = c
	ap = i
	goto A
aV:
	cz = m.T0[ae].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if cz != 0 {
		d = cz
		bq = t
		goto aX
	}
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto g
	}
	fd = m.G15
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = Fn8879(m, cA, fe)
	a = m.M
	if ff != 0 {
		goto a8
	}
	di = 0
	dj = n
	dk = ad
	dl = o
	goto a1
aa:
	*(*int32)(unsafe.Add(a, uint32(bo))) = cy + 1
	bp = bo
	goto ab
aW:
	if cv <= t {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f+16+t<<2)))
	cx = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cx {
		bp = bn
		goto ab
	}
	cy = cx
	bo = bn
	goto aa
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
af:
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	l = cY
	p = c0
	goto h
aZ:
	k = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if k != 0 {
		goto a9
	}
	aK = 0
	goto i
ad:
	*(*int32)(unsafe.Add(a, uint32(bu))) = cP + 1
	ag = cQ
	ah = bu
	goto ae
ba:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cN {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cN + 1
bb:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741824 <= cO {
		ag = aJ
		ah = bt
		goto ae
	}
	cP = cO
	cQ = aJ
	bu = bt
	goto ad
ac:
	if af < 3 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fj = m.G1
	fk = m.G34
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, fj+106534, b)
	a = m.M
	aK = 0
	goto i
aY:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cK == 2 {
		goto ba
	}
	af = cK
	goto ac
bc:
	bs = 0
	if af < bs {
		aK = bs
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	cL = m.G1
	if af == 1 {
		goto bd
	}
	cM = 29262
be:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cL + cM
	fn = m.G34
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, cL+55352, b+16)
	a = m.M
	aK = bs
	goto i
bd:
	cM = 107070
	goto be
a9:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto am
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	fq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(fq)+112))
	y = m.T0[bv].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if y == 0 {
		dc = 0
		goto aj
	}
	ai = m.T0[bv].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ai == 0 {
		dc = 1
		goto aj
	}
	cV = 0
	fr = m.T0[bv].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	fs = Fn9049(m, fr, 2)
	a = m.M
	if !(cV <= fs) {
		K = ai
		aS = y
		aT = cV
		aU = c
		aV = n
		ak = f
		aW = ad
		aX = i
		aY = o
		aZ = k
		goto o
	}
	cW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cW {
		l = y
		p = ai
		goto h
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cX
	if cX != 0 {
		l = y
		p = ai
		goto h
	}
	cY = y
	cZ = k
	c0 = ai
	goto af
ag:
	if c8 != 0 {
		t = bq
		n = l
		o = p
		goto Z
	}
	ft = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[105])))
	fu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fu)+76))
	if da == 0 {
		goto bf
	}
	fv = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, p, c9, l)
	a = m.M
	db = fv
bg:
	bw = 0
	if bw <= db {
		goto bh
	}
	bx = bw
	by = 197
	goto ah
bf:
	fw = m.Env.PyObject_SetAttr(m, p, c9, l)
	a = m.M
	db = fw
	goto bg
bh:
	fx = m.Env.PyObject_SetAttr(m, v, l, p)
	a = m.M
	if fx != -1 {
		t = bq
		n = l
		o = p
		goto Z
	}
	goto a6
a4:
	dg = 107070
	goto a5
ax:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dz == 0 {
		bA = r
		goto P
	}
	B = dz
	goto az
aA:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dB == 0 {
		aL = B
		aM = r
		goto aD
	}
	aj = dB
	goto aC
}
func Fn9382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dM = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[107])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 40086
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 29262
	cM = m.G16
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, O+106450, b)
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
	Fn9199(m, cI+40081, 198, cI+3054)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 40086
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 29262
	dJ = m.G16
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ae+106450, b+32)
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
	cZ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[108])))
	as = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[109])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[110])))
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
	c8 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[108])))
	au = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[111])))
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
	F = Fn9192(m, E, ba, bb)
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
	g = Fn9192(m, G, bk, bl)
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
	bt = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[112])))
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
	by = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[113])))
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
	d = Fn9192(m, H, bH, bI)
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
	Fn9199(m, bU+40081, 200, bU+3054)
	a = m.M
	Fn9373(m, I, b+104, b+108, b+100)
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
	h = Fn9235(m, c, J)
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
	Fn9224(m, dy, aB, aC, aD)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
o:
	Fn9358(m, I, s, U, t)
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
	Fn9199(m, ct+40081, 199, ct+3054)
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
	cQ = Fn9350(m, l3, aK, b+80, b+64, l2, N, cP+40086)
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
	cL = Fn9350(m, l3, aK, b+80, b+64, l2, N, cK+40086)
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
	aX = Fn9206(m, as)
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
	a5 = Fn9206(m, au)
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
	Fn9167(m, aB)
	a = m.M
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	Fn9167(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	Fn9167(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	Fn9358(m, I, s, U, t)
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
	m.Env.PyErr_SetString(m, dE, dC+53042)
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
	b7 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[114])))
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
