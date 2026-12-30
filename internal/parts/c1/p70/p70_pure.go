//go:build !arm64 && !amd64

package p70

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p69"
	"unsafe"
)

func Fn614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cI, b, aK, cJ, ah, ai, aL, cK, cL, aM, cM, aN, cN, aO, aj, cO int32
	var U, cP, cQ, cR, V, aP, aQ, ak, aR, cS, aS, cT, aT, u, c, aU int32
	var cU, cV, cW, cX, W, cY, cZ, c0, X, aV, aW, aX, aY, aZ, a0, a1 int32
	var c1, al, c2, F, a2, a3, c3, c4, c5, a4, n, c6, c7, am, an, a5 int32
	var a6, a7, a8, x, G, a9, ba, q, bb, bc, bd, be, c8, bf, c9, bg int32
	var da, db, h, bh, bi, dc, dd, de, df, bj, dg, dh, ao, bk, bl, bm int32
	var d, di, dj, dk, ap, bn, dl, dm, bo, dn, aq, do, H, bp, bq, dp int32
	var dq, dr, br, j, y, bs, ds, dt, du, I, J, bt, bu, ar, as, bv int32
	var bw, r, v, Y, Z, w, bx, by, bz, bA, bB, bC, bD, K, l, aa int32
	var bE, bF, bG, bH, dv, at, dw, L, bI, bJ, dx, dy, dz, bK, k, bL int32
	var dA, au, dB, N, bM, bN, dC, dD, dE, bO, o, dF, dG, av, aw, bP int32
	var bQ, bR, bS, z, O, bT, bU, s, bV, bW, bX, bY, dH, bZ, dI, b0 int32
	var dJ, dK, A, b1, b2, dL, dM, ax, ay, b3, b4, b5, b6, P, b7, B int32
	var b8, i, b9, ca, cb, cc, cd, ce, dN, dO, dP, dQ, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, dR, az, co, dS, dT, aA, cp, cq, dU, aB, cr int32
	var dV, dW, cs, ct, aC, aD, ab, aE, cu, cv, ac, ad, ae, cw, cx, cy int32
	var aF, aG, aH, aI, aJ, e, f, g, cz, C, D, E, Q, R, S, cA int32
	var cB, p, t, cC, cD, af, cE, cF, ag, cG, cH, T int32
	var dX int64
	_, _ = cR, c0
	cI = m.G0
	b = cI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aK = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cJ
	dX = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dX
	if l3 == 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto f
	}
	if ah == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 39387
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 95378
	cY = m.G10
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, W+94797, b)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	aX = m.G1
	Fn481(m, aX+39375, 329, aX+2093)
	a = m.M
	T = 0
e:
	m.G0 = b + 80
	return T
b:
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cC {
		goto u
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cD
	if cD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cE {
		goto h
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cF
	if cF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		T = p
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cG {
		T = p
		goto e
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cH
	if cH != 0 {
		T = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	T = p
	goto e
i:
	cA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cA {
		p = Q
		t = S
		goto b
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cB
	if cB != 0 {
		p = Q
		t = S
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	p = Q
	t = S
	goto b
c:
	if D == 0 {
		p = C
		t = E
		goto b
	}
	Q = C
	R = D
	S = E
	goto i
a:
	cz = m.G1
	Fn481(m, cz+39375, g, cz+2093)
	a = m.M
	C = 0
	D = e
	E = f
	goto c
v:
	if a0 != 0 {
		goto ab
	}
	a1 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[2])))
	al = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[4])))
	c2 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c1, al, c2)
	a = m.M
	if F == 0 {
		goto ac
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		n = F
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a2 + 1
	n = F
w:
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c7 = m.G21
	if c6 == c7 {
		goto ad
	}
	x = 0
	G = n
	a9 = b + 60
	ba = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	q = Fn479(m, G, a9, ba)
	a = m.M
	if x == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto x
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	if q == 0 {
		goto k
	}
	c8 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[5])))
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if bg == 0 {
		goto af
	}
	da = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, q, bf)
	a = m.M
	h = da
ag:
	if h != 0 {
		goto ah
	}
	aC = 0
	aD = c
	ab = q
	aE = 339
ai:
	cu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cu {
		goto y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cv
	if cv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
y:
	if aC == 0 {
		aI = aD
		aJ = aE
		goto z
	}
	ac = aC
	ad = aD
	ae = aE
aj:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cx {
		e = cw
		f = ad
		g = ae
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cy
	if cy != 0 {
		e = cw
		f = ad
		g = ae
		goto a
	}
	aF = ac
	aG = ad
	aH = ae
A:
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aI = aG
	aJ = aH
z:
	e = 0
	f = aI
	g = aJ
	goto a
ak:
	aY = 0
	aZ = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if aY <= aZ {
		a0 = aZ
		goto v
	}
	e = aY
	f = c
	g = 338
	goto a
l:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
al:
	cU = m.G12
	if u == cU {
		goto B
	}
	cV = m.G11
	if u == cV {
		goto B
	}
	cW = m.G5
	if u != cW {
		goto ak
	}
B:
	cX = m.G12
	a0 = base.B2i32(u == cX)
	goto v
s:
	if l2 != 1 {
		goto aa
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aR + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	cS = m.G12
	aS = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < aS {
		goto an
	}
	cT = m.G12
	*(*int32)(unsafe.Add(a, uint32(cT))) = aS + 1
an:
	aT = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	u = aT
	goto l
f:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
t:
	cK = m.G1
	cL = Fn569(m, l3, l1+l2<<2, b+56, b+72, l2, ah, cK+39387)
	a = m.M
	if cL < 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aM != 0 {
		aj = aM
		goto ao
	}
	cM = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aN {
		goto ap
	}
	cN = m.G12
	*(*int32)(unsafe.Add(a, uint32(cN))) = aN + 1
ap:
	aO = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	aj = aO
ao:
	if l2 != 0 {
		u = aj
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cO != 0 {
		u = aj
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 39387
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 95378
	cP = m.G10
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, U+94797, b+32)
	a = m.M
	goto f
Z:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	goto t
k:
	e = 0
	f = c
	g = 339
	goto a
C:
	if cq != 0 {
		goto ar
	}
	dU = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[6])))
	cr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cr {
		C = aB
		D = h
		E = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cr + 1
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[6])))
	C = dW
	D = h
	E = c
	goto c
ab:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+87)))
	if dh&2 == 0 {
		d = c
		goto D
	}
	ao = 0
	bk = Fn601(m, c, ao, ao)
	a = m.M
	if bk != 0 {
		goto as
	}
	e = ao
	f = c
	g = 345
	goto a
ac:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto at
	}
	c3 = m.G15
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, a3, c4)
	a = m.M
	if c5 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	a4 = Fn484(m, al)
	a = m.M
	if a4 == 0 {
		goto k
	}
	n = a4
	goto w
ad:
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a5 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a5 + 1
au:
	a6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a6 + 1
av:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	x = an
	G = am
	a9 = b + 56
	ba = 2
	goto ae
af:
	db = m.Env.PyObject_GetAttr(m, q, bf)
	a = m.M
	h = db
	goto ag
ah:
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto F
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	dc = m.G12
	if h == dc {
		goto G
	}
	dd = m.G11
	if h == dd {
		goto G
	}
	de = m.G5
	if h != de {
		goto aw
	}
G:
	df = m.G12
	cq = base.B2i32(h == df)
	goto C
aw:
	bj = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bj {
		cq = bj
		goto C
	}
	e = h
	f = c
	g = 340
	goto a
D:
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di)+87)))
	if dj&16 != 0 {
		goto ax
	}
	dk = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[6])))
	bn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bn {
		p = ap
		t = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bn + 1
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[6])))
	p = dm
	t = d
	goto b
as:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	d = bk
	goto D
ax:
	bo = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[2])))
	aq = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[3])))
	do = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dn, aq, do)
	a = m.M
	if H == 0 {
		goto ay
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		j = H
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bp + 1
	j = H
I:
	y = m.Env.PyList_New(m, int32(1))
	a = m.M
	if y == 0 {
		goto az
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bs + 1
aA:
	ds = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(ds))) = d
	dt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	du = m.G21
	if dt == du {
		goto aB
	}
	r = 0
	v = j
	Y = b + 60
	Z = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	w = Fn479(m, v, Y, Z)
	a = m.M
	if r == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	bD = 350
	if w == 0 {
		aI = d
		aJ = bD
		goto z
	}
	K = 0
	l = Fn601(m, w, K, K)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == K {
		goto aC
	}
	if 1073741823 < aa {
		goto L
	}
	bE = aa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto M
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bH = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[2])))
	at = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[7])))
	dw = *(*int32)(unsafe.Add(a, uint32(at)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dv, at, dw)
	a = m.M
	if L == 0 {
		goto aD
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		k = L
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bI + 1
	k = L
N:
	bL = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[2])))
	au = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[4])))
	dB = *(*int32)(unsafe.Add(a, uint32(au)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dA, au, dB)
	a = m.M
	if N == 0 {
		goto aE
	}
	bM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bM {
		o = N
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bM + 1
	o = N
O:
	dF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dG = m.G21
	if dF == dG {
		goto aF
	}
	z = 0
	O = o
	bT = b + 60
	bU = -2147483647
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	s = Fn479(m, O, bT, bU)
	a = m.M
	if z == 0 {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bV {
		goto o
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	if bW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		goto P
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	if s == 0 {
		goto p
	}
	dH = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[5])))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if b0 == 0 {
		goto aH
	}
	dJ = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, s, bZ)
	a = m.M
	A = dJ
aI:
	if A != 0 {
		goto aJ
	}
	aC = k
	aD = l
	ab = s
	aE = 351
	goto ai
Q:
	e = 0
	f = d
	g = 350
	goto a
ay:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aK
	}
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bq, dq)
	a = m.M
	if dr == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	br = Fn484(m, aq)
	a = m.M
	if br == 0 {
		goto Q
	}
	j = br
	goto I
q:
	e = 0
	f = l
	g = 351
	goto a
p:
	ac = k
	ad = l
	ae = 351
	goto aj
aL:
	aA = 0
	cp = Fn601(m, i, aA, aA)
	a = m.M
	if cp == aA {
		goto aM
	}
	Q = cp
	R = i
	S = l
	goto i
aN:
	*(*int32)(unsafe.Add(a, uint32(az))) = co + 1
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[6])))
	C = dT
	D = i
	E = l
	goto c
R:
	e = i
	f = l
	g = 353
	goto a
S:
	if cm == 0 {
		goto aO
	}
	cn = m.Env.PyObject_Size(m, i)
	a = m.M
	if cn == -1 {
		goto R
	}
	if cn < 2 {
		goto aL
	}
aO:
	dR = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[6])))
	co = *(*int32)(unsafe.Add(a, uint32(az)))
	if co <= 1073741823 {
		goto aN
	}
	C = az
	D = i
	E = l
	goto c
aC:
	if 1073741823 < aa {
		e = K
		f = d
		g = bD
		goto a
	}
	ck = aa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	cl = 350
	if ck != 0 {
		e = K
		f = d
		g = cl
		goto a
	}
	aF = w
	aG = d
	aH = cl
	goto A
az:
	cg = 0
	ch = *(*int32)(unsafe.Add(a, uint32(j)))
	if ch <= 1073741823 {
		goto aP
	}
	e = cg
	f = d
	g = 350
	goto a
aB:
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bt {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bt + 1
aQ:
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bu {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bu + 1
aR:
	ar = 2
	as = b + 56
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		r = J
		v = I
		Y = as
		Z = ar
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		r = J
		v = I
		Y = as
		Z = ar
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	r = J
	v = I
	Y = as
	Z = ar
	goto m
aD:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto aS
	}
	dx = m.G15
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bJ, dy)
	a = m.M
	if dz == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bK = Fn484(m, at)
	a = m.M
	if bK == 0 {
		goto q
	}
	k = bK
	goto N
aE:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aT
	}
	dC = m.G15
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bN, dD)
	a = m.M
	if dE == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bO = Fn484(m, au)
	a = m.M
	if bO == 0 {
		goto p
	}
	o = bO
	goto O
aF:
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bP + 1
aU:
	bQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bQ + 1
aV:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto T
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	z = aw
	O = av
	bT = b + 56
	bU = 2
	goto aG
aH:
	dK = m.Env.PyObject_GetAttr(m, s, bZ)
	a = m.M
	A = dK
	goto aI
aJ:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	dL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dM = m.G21
	if dL == dM {
		goto aW
	}
	P = k
	b7 = b + 60
	B = 0
	b8 = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	i = Fn479(m, P, b7, b8)
	a = m.M
	if B == 0 {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto r
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	cb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cb {
		goto V
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cc
	if cc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cd {
		goto W
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ce
	if ce != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	if i == 0 {
		goto q
	}
	dN = m.G12
	if i == dN {
		goto X
	}
	dO = m.G11
	if i == dO {
		goto X
	}
	dP = m.G5
	if i != dP {
		goto aY
	}
X:
	dQ = m.G12
	cm = base.B2i32(i == dQ)
	goto S
aW:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b3 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = b3 + 1
aZ:
	b4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b4 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b4 + 1
a0:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto Y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	P = ax
	b7 = b + 56
	B = ay
	b8 = 2
	goto aX
aY:
	cf = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= cf {
		cm = cf
		goto S
	}
	goto R
aP:
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ci
	cj = 350
	if ci == 0 {
		aF = j
		aG = d
		aH = cj
		goto A
	}
	e = cg
	f = d
	g = cj
	goto a
aM:
	e = i
	f = l
	g = 356
	goto a
ar:
	cs = 0
	ct = Fn601(m, h, cs, cs)
	a = m.M
	if ct != 0 {
		Q = ct
		R = h
		S = c
		goto i
	}
	e = h
	f = c
	g = 342
	goto a
}
func Fn777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c4, b, c, c5, c6, aW, c7, c8, c9, da, aq, r, db, aX, ar int32
	var aY, as, aZ, dc, G, H, I, s, a0, dd, de, df, dg, dh, J, a1 int32
	var a2, a3, a4, a5, a6, at, a7, a8, Z, a9, ba, bb, bc, bd, v, au int32
	var w, p, av, be, x, bf, y, bg, i, d, bh, di, aw, dj, K, bi int32
	var bj, dk, dl, dm, bk, e, dn, do, dp, dq, bl, dr, bm, ax, bn, ay int32
	var az, bo, bp, aA, bq, ds, L, br, aB, aC, bs, dt, bt, aD, z, du int32
	var dv, dw, aa, aE, bu, aF, bv, dx, bw, aG, bx, dy, by, N, aH, dz int32
	var ab, bz, bA, dA, dB, ac, bB, bC, bD, bE, bF, bG, aI, bH, ad, bI int32
	var aJ, bJ, dC, dD, bK, dE, dF, dG, f, t, dH, O, dI, dJ, aK, dK int32
	var dL, dM, j, dN, dO, dP, dQ, dR, aL, bL, bM, dS, P, bN, bO, bP int32
	var dT, aM, dU, Q, bQ, bR, dV, dW, dX, bS, k, dY, dZ, aN, aO, bT int32
	var bU, bV, bW, bX, R, A, bY, d0, g, bZ, b0, b1, b2, aP, b3, d1 int32
	var d2, d3, d4, b4, b5, b6, b7, d5, S, b8, B, ae, d6, d7, af, b9 int32
	var ca, cb, cc, cd, ce, ag, cf, cg, d8, d9, ea, aQ, eb, ch, h, l int32
	var C, ah, ci, cj, ck, n, aR, ec, cl, cm, aS, cn, T, co, aT, cp int32
	var U, V, cq, aU, cr, cs, ct, cu, ai, cv, cw, cx, cy, cz, cA, D int32
	var aj, ak, ed, ee, al, cB, cC, cD, cE, cF, cG, aV, q, u, cH, am int32
	var cI, cJ, cK, cL, cM, cN, E, F, an, cO, cP, ao, cQ, cR, ap, cS int32
	var cT, ef, cU, W, X, Y, cV, cW, cX, cY, cZ, c0, c1, c2, eg, eh int32
	var c3 int32
	_, _, _, _ = dB, d7, ea, ee
	o = 0
	c4 = m.G0
	b = c4 - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c5 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
		c3 = o
	}
al:
	m.G0 = b + 64
	return c3
L:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c3 = eh
	goto al
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn662(m, l0)
	a = m.M
	goto L
M:
	if W == 0 {
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cV {
		goto i
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cW
	if cW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	if X == 0 {
		goto j
	}
	cX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cX {
		goto j
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cY
	if cY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	if Y == 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < c2 {
		goto f
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = c2 + 1
	goto f
b:
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an == 0 {
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cO {
		goto l
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cP
	if cP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao == 0 {
		goto m
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cQ {
		goto m
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cR
	if cR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
m:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ap == 0 {
		goto n
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cS {
		goto n
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cT
	if cT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
n:
	ef = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if ef == 0 {
		goto f
	}
	cU = m.G1
	Fn758(m)
	a = m.M
	Fn649(m, cU+82336, F, cU+1288)
	a = m.M
	goto f
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	if p != 0 {
		goto am
	}
	be = 0
	i = be
	d = be
p:
	bh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[8])))
	aw = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[9])))
	dj = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, di, aw, dj)
	a = m.M
	if K == 0 {
		goto an
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		e = K
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bi + 1
	e = K
N:
	if d == e {
		ab = 1
		goto q
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+84))
	if -1 < do {
		goto r
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if dp&64 == 0 {
		goto r
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dq)+84))
	if -1 < bl {
		goto O
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if dr&64 == 0 {
		goto O
	}
	bm = 1
	if d == e {
		L = bm
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ax == 0 {
		goto ao
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if 1 <= bn {
		goto ap
	}
	br = 0
aq:
	ab = br
q:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	if p == 0 {
		goto Q
	}
	dA = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if dA == i {
		goto Q
	}
	dB = m.Env.PyException_SetTraceback(m, p, i)
	a = m.M
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = p
	if ac == 0 {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
s:
	if d == 0 {
		goto t
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto t
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if i == 0 {
		goto u
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto u
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	if bG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	if ab != 0 {
		goto ar
	}
	q = l1
	u = 67
v:
	cH = *(*int32)(unsafe.Add(a, uint32(q)+92))
	am = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = au
	if am == 0 {
		goto w
	}
	cI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cI {
		goto w
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cJ
	if cJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	if v == 0 {
		goto x
	}
	cK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cK {
		goto x
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cL
	if cL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	if w == 0 {
		E = q
		F = u
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cM {
		E = q
		F = u
		goto b
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cN
	if cN != 0 {
		E = q
		F = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	E = q
	F = u
	goto b
ak:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	if l2 != 0 {
		W = bc
		X = bb
		Y = bd
		goto M
	}
	v = bc
	au = bb
	w = bd
	goto o
aj:
	c6 = m.G5
	if l2 == c6 {
		goto as
	}
	aW = 65
	if l2 == 0 {
		E = l1
		F = aW
		goto b
	}
	c7 = m.G1
	c8 = m.G10
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	m.Env.PyErr_SetString(m, c9, c7+56311)
	a = m.M
	E = l1
	F = aW
	goto b
as:
	da = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aq = da
at:
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	if r == 0 {
		goto au
	}
	db = m.G5
	if r != db {
		goto av
	}
au:
	aX = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if aX != 0 {
		aq = aX
		goto at
	}
	ar = 0
	G = ar
	H = ar
	I = ar
aw:
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a0 + 1
ax:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = de
	df = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = df
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	J = m.Env.PyObject_VectorcallMethod(m, dh, b+16, int32(-2147483644), int32(0))
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto R
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	if J == a3 {
		v = G
		au = H
		w = I
		goto o
	}
	a4 = Fn778(m, l0, J, b+60)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		goto S
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a6
	if a6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if a4 == 1 {
		goto ay
	}
	if a4 != 0 {
		v = G
		au = H
		w = I
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a7 {
		goto T
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = a8
	if a8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	W = G
	X = H
	Y = I
	goto M
av:
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aY + 1
az:
	as = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aZ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aZ + 1
aA:
	dc = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	G = as
	H = r
	I = dc
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a9 {
		goto y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto L
am:
	x = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bf + 1
aB:
	y = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	if y == 0 {
		i = 0
		d = x
		goto p
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		i = y
		d = x
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bg + 1
	i = y
	d = x
	goto p
an:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto U
	}
	dk = m.G15
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, bj, dl)
	a = m.M
	if dm != 0 {
		goto aC
	}
	q = l1
	u = 68
	goto v
U:
	bk = Fn652(m, aw)
	a = m.M
	if bk != 0 {
		e = bk
		goto N
	}
	q = l1
	u = 68
	goto v
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
r:
	dz = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	ab = dz
	goto q
O:
	if bl&67108864 == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= aB {
		goto aD
	}
	aH = 0
V:
	ab = aH
	goto q
c:
	br = L
	goto aq
ao:
	aA = d
aE:
	if aA == 0 {
		goto aF
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aA)+128))
	if bq != e {
		aA = bq
		goto aE
	}
	L = bm
	goto c
ap:
	ay = ax + 16
	az = bn + -1
aG:
	bo = *(*int32)(unsafe.Add(a, uint32(ay)))
	bp = base.B2i32(bo == e)
	if bo == e {
		L = bp
		goto c
	}
	if az != 0 {
		ay = ay + 4
		az = az + -1
		goto aG
	}
	L = bp
	goto c
aF:
	ds = m.G18
	L = base.B2i32(e == ds)
	goto c
aD:
	aC = e + 16
	bs = aB
aH:
	dt = *(*int32)(unsafe.Add(a, uint32(aC)))
	if d == dt {
		goto aI
	}
	bt = bs + -1
	if bt != 0 {
		aC = aC + 4
		bs = bt
		goto aH
	}
	aD = 0
aJ:
	z = *(*int32)(unsafe.Add(a, uint32(e+16+aD<<2)))
	du = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+84))
	if -1 < dv {
		goto d
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if dw&64 == 0 {
		goto d
	}
	aa = 1
	if d == z {
		N = aa
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aE == 0 {
		goto aK
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if bu < 1 {
		goto d
	}
	aF = aE + 16
	bv = bu
aL:
	dx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dx == z {
		N = aa
		goto e
	}
	bw = bv + -1
	if bw == 0 {
		goto d
	}
	aF = aF + 4
	bv = bw
	goto aL
aI:
	aH = 1
	goto V
e:
	aH = N
	goto V
aM:
	N = 0
	goto e
d:
	by = aD + 1
	if by != aB {
		aD = by
		goto aJ
	}
	goto aM
aK:
	aG = d
aN:
	if aG == 0 {
		goto aO
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if bx != z {
		aG = bx
		goto aN
	}
	N = aa
	goto e
aO:
	dy = m.G18
	if z == dy {
		N = aa
		goto e
	}
	goto d
ar:
	bH = m.G1
	Fn649(m, bH+82090, 67, bH+1288)
	a = m.M
	Fn759(m, l1, b+48, b+52, b+56)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bI {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bI + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dC = m.G9
	dD = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[11])))
	if bJ == dC {
		goto aQ
	}
	dE = m.G32
	if bJ != dE {
		goto aR
	}
aQ:
	dF = Fn779(m, aJ, bK)
	a = m.M
	f = dF
aS:
	t = 69
	if f != 0 {
		goto aT
	}
	h = 0
	l = t
a:
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	if h == ah {
		goto z
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ci {
		goto z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	if cj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	ck = *(*int32)(unsafe.Add(a, uint32(C)+92))
	n = *(*int32)(unsafe.Add(a, uint32(ck)))
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(ck))) = aR
	if n == aR {
		goto aU
	}
	ec = m.G5
	if n != ec {
		goto aV
	}
aU:
	if n == 0 {
		goto A
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cl {
		goto A
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cm
	if cm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	cp = 0
	U = cp
	V = cp
	cq = aR
aW:
	Fn759(m, C, b+44, b+40, b+36)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cr {
		goto W
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cs
	if cs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
W:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(C)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cq
	if ai == ct {
		goto B
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cv {
		goto B
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cw
	if cw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	if V == 0 {
		goto C
	}
	cx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cx {
		goto C
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cy
	if cy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	if U == 0 {
		goto D
	}
	cz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cz {
		goto D
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cA
	if cA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ak == 0 {
		goto X
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if ed == D {
		goto X
	}
	ee = m.Env.PyException_SetTraceback(m, ak, D)
	a = m.M
X:
	al = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = ak
	if al == 0 {
		goto E
	}
	cB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cB {
		goto E
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cC
	if cC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	if aj == 0 {
		goto F
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cD {
		goto F
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cE
	if cE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	if D == 0 {
		goto G
	}
	cF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cF {
		goto G
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cG
	if cG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV
	q = C
	u = l
	goto v
aR:
	dG = m.Env.PyObject_GetItem(m, aJ, bK)
	a = m.M
	f = dG
	goto aS
aT:
	dH = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[12])))
	dI = m.G5
	if O != dI {
		goto aX
	}
	dJ = m.G5
	if f != dJ {
		goto g
	}
	P = 1
h:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto Y
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	if P == 0 {
		S = ad
		goto aY
	}
	bP = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[8])))
	aM = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[13])))
	dU = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dT, aM, dU)
	a = m.M
	if Q == 0 {
		goto aZ
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bQ {
		k = Q
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ + 1
	k = Q
Z:
	dY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dZ = m.G21
	if dY == dZ {
		goto a0
	}
	bX = b + 20
	R = k
	A = 0
	bY = -2147483647
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d0
	g = Fn679(m, R, bX, bY)
	a = m.M
	if A == 0 {
		goto H
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bZ {
		goto H
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b0
	if b0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b1 {
		goto aa
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b2
	if b2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aa:
	aP = 0
	if g == aP {
		h = aP
		l = t
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b3 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b3 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	d1 = m.G12
	if g == d1 {
		goto ab
	}
	d2 = m.G11
	if g == d2 {
		goto ab
	}
	d3 = m.G5
	if g != d3 {
		goto a3
	}
ab:
	d4 = m.G12
	b5 = base.B2i32(g == d4)
a4:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto ac
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	if b5 != 0 {
		goto a5
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	S = d5
aY:
	b8 = m.Env.PyThreadState_Get(m)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if S == 0 {
		goto ad
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if d6 == B {
		goto ad
	}
	d7 = m.Env.PyException_SetTraceback(m, S, B)
	a = m.M
ad:
	af = *(*int32)(unsafe.Add(a, uint32(b8)+88))
	*(*int32)(unsafe.Add(a, uint32(b8)+88)) = S
	if af == 0 {
		goto I
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b9 {
		goto I
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ca
	if ca != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
I:
	if ae == 0 {
		goto J
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cb {
		goto J
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cc
	if cc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
J:
	if B == 0 {
		goto K
	}
	cd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cd {
		goto K
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ce
	if ce != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	h = ag
	l = 71
	goto a
a6:
	dS = m.Env.PyUnicode_Equal(m, f, O)
	a = m.M
	P = base.B2i32(dS != 0)
	goto h
g:
	j = m.Env.PyObject_RichCompare(m, f, O, int32(2))
	a = m.M
	if j == 0 {
		h = f
		l = t
		goto a
	}
	dN = m.G12
	if j == dN {
		goto ae
	}
	dO = m.G11
	if j == dO {
		goto ae
	}
	dP = m.G5
	if j != dP {
		goto a7
	}
ae:
	dQ = m.G12
	aL = base.B2i32(j == dQ)
a8:
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		goto af
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	if 0 <= aL {
		P = aL
		goto h
	}
	h = f
	l = t
	goto a
aX:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dK = m.G33
	if aK == dK {
		goto g
	}
	dL = m.G34
	if aK != dL {
		goto a9
	}
	if f != O {
		goto g
	}
	P = 1
	goto h
a9:
	dM = m.G20
	if aK != dM {
		goto g
	}
	if f != O {
		goto a6
	}
	P = 1
	goto h
a7:
	dR = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	aL = dR
	goto a8
a5:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cf != 0 {
		goto ba
	}
	cg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cg + 33702
	d8 = m.G37
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, cg+9457, b)
	a = m.M
	ch = aP
bb:
	h = ch
	l = 70
	goto a
aZ:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto ag
	}
	dV = m.G15
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, bR, dW)
	a = m.M
	if dX != 0 {
		goto bc
	}
	h = 0
	l = t
	goto a
ag:
	bS = Fn652(m, aM)
	a = m.M
	if bS != 0 {
		k = bS
		goto Z
	}
	h = 0
	l = t
	goto a
bc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
a0:
	aN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bT {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bT + 1
bd:
	bU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bU {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bU + 1
be:
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto ah
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ah:
	bX = b + 16
	R = aN
	A = aO
	bY = 2
	goto a1
a3:
	b4 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= b4 {
		b5 = b4
		goto a4
	}
	h = g
	l = t
	goto a
ba:
	aQ = 0
	eb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn685(m, cf, aQ, aQ, eb)
	a = m.M
	ch = aQ
	goto bb
aV:
	aS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cn {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cn + 1
bf:
	T = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if T != 0 {
		goto bg
	}
	aT = 0
ai:
	U = aT
	V = aS
	cq = n
	goto aW
bg:
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < co {
		aT = T
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = co + 1
	aT = T
	goto ai
}
func Fn1106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cE, b, aA, cF, ai, aB, cG, cH, o, aC, aD, aj, aE, V, aF, i int32
	var cI, cJ, d, aG, aH, aI, ak, cK, cL, cM, cN, aJ, cO, al, cP, H int32
	var aK, aL, cQ, cR, cS, aM, am, W, cT, cU, cV, p, cW, cX, X, an int32
	var aN, aO, aP, aQ, I, aR, F, aS, aT, c, aU, aV, aW, aX, aY, ao int32
	var aZ, a0, a1, cY, ap, cZ, J, a2, a3, c0, c1, c2, a4, aq, q, c3 int32
	var c4, Y, ar, a5, a6, a7, a8, a9, K, G, ba, bb, r, bc, bd, be int32
	var bf, Z, bg, bh, c5, c6, bi, c7, c8, c9, e, bj, bk, bl, da, bm int32
	var db, dc, dd, bn, de, df, bo, dg, bp, bq, br, bs, y, bt, bu, dh int32
	var di, as, at, bv, bw, dj, aa, ab, L, au, av, aw, z, bx, by, bz int32
	var bA, ac, f, g, dk, ax, bB, bC, bD, ay, bE, bF, dl, bG, bH, dm int32
	var bI, dn, bJ, do, dp, h, bK, bL, bM, dq, dr, A, bN, az, bO, bP int32
	var bQ, bR, ds, bS, dt, bT, du, dv, bU, bV, bW, dw, bX, dx, bY, dy int32
	var dz, s, dA, bZ, dB, b0, dC, dD, b1, b2, b3, dE, b4, dF, b5, dG int32
	var dH, t, dI, b6, dJ, b7, dK, dL, b8, b9, ca, cb, B, C, D, E int32
	var cc, cd, N, O, P, j, k, l, n, ad, ce, cf, u, v, w, x int32
	var ae, cg, ch, ci, Q, R, S, T, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, af, ct, cu, ag, cv, cw, cx, cy, dM, dN, dO, dP, dQ, cz int32
	var cA, ah, cB, cC, cD, U int32
	var dR int64
	_, _, _, _ = cN, cV, dd, dQ
	cE = m.G0
	b = cE - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aA = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cF
	dR = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dR
	if l3 == 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto b
	}
	if ai == 0 {
		goto u
	}
	if l2 != 0 {
		goto v
	}
	aB = 0
	cG = m.G1
	cH = Fn1066(m, l3, l1+l2<<2, b+72, b+88, aB, ai, cG+40852)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cH < aB {
		goto R
	}
	if o != 0 {
		goto S
	}
	cx = b + 72
T:
	cy = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(cx)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cy + 40852
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dN
	dO = m.G10
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, cy+84514, b+48)
	a = m.M
R:
	if o == 0 {
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cz {
		goto b
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cA
	if cA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ah == 0 {
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cB {
		goto h
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cC
	if cC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
h:
	cD = m.G1
	Fn969(m, cD+40833, 384, cD+4316)
	a = m.M
	U = 0
e:
	m.G0 = b + 112
	return U
w:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto x
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if d == 0 {
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto i
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if S == 0 {
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto j
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	if T == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	if Q == 0 {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cr {
		goto l
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cs
	if cs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ct {
		goto m
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cu
	if cu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ag == 0 {
		U = R
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cv {
		U = R
		goto e
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cw
	if cw != 0 {
		U = R
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	U = R
	goto e
a:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ae == 0 {
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		goto n
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	ci = m.G1
	Fn969(m, ci+40833, v, ci+4316)
	a = m.M
	Q = u
	R = 0
	S = w
	T = x
	goto w
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ad == 0 {
		u = j
		v = k
		w = l
		x = n
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ce {
		u = j
		v = k
		w = l
		x = n
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cf
	if cf != 0 {
		u = j
		v = k
		w = l
		x = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	u = j
	v = k
	w = l
	x = n
	goto a
d:
	j = 0
	k = N
	l = O
	n = P
	goto c
U:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[16])))
	ap = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[17])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cY, ap, cZ)
	a = m.M
	if J == a0 {
		goto V
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a2 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a2 + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	q = J
X:
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c4 = m.G21
	if c3 == c4 {
		goto Y
	}
	a9 = b + 76
	K = q
	G = 0
	ba = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	bb = 0
	r = Fn965(m, K, a9, ba, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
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
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		goto y
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	bg = 388
	if r == Z {
		N = bg
		O = c
		P = Z
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c5 = m.G9
	c6 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[18])))
	if bh == c5 {
		goto aa
	}
	c7 = m.G32
	if bh != c7 {
		goto ab
	}
aa:
	c8 = Fn1082(m, r, bi)
	a = m.M
	e = c8
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	if e == 0 {
		N = bg
		O = c
		P = Z
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto z
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	da = m.G5
	if e != da {
		goto ad
	}
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm + 18391
	db = m.G4
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, bm+95018, b+64)
	a = m.M
	aw = bl
A:
	u = aw
	v = 388
	w = c
	x = 0
	goto a
p:
	aZ = 0
	u = ao
	v = 387
	w = aZ
	x = aZ
	goto a
B:
	cW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cX = m.G21
	if cW == cX {
		goto ae
	}
	I = p
	aR = b + 76
	F = 0
	aS = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	aT = 0
	c = Fn965(m, I, aR, aS, aT)
	a = m.M
	if F == aT {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		goto q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	if aV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	if c != 0 {
		goto U
	}
	ao = aY
	goto p
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W + 40852
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W + 24961
	cT = m.G10
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, W+94797, b+16)
	a = m.M
	goto b
ag:
	aJ = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[16])))
	al = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[19])))
	cP = *(*int32)(unsafe.Add(a, uint32(al)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cO, al, cP)
	a = m.M
	if H == 0 {
		goto ah
	}
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aK + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	p = H
	goto B
u:
	if l2 != 0 {
		goto v
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 40852
	cK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cK
	cL = m.G10
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, ak+84514, b)
	a = m.M
	goto b
S:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aC == 0 {
		cx = b + 72 | 4
		goto T
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741824 <= aE {
		i = aj
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aE + 1
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aF {
		i = V
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aF + 1
	i = V
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aC
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	d = m.Env.PyObject_VectorcallMethod(m, cJ, b+72, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto E
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if d != 0 {
		goto ag
	}
	aI = 0
	N = 386
	O = aI
	P = aI
	goto d
ah:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto F
	}
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, aL, cR)
	a = m.M
	if cS != 0 {
		goto aj
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	ao = aM
	goto p
F:
	am = Fn972(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	if am != 0 {
		p = am
		goto B
	}
	ao = 0
	goto p
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ae:
	X = *(*int32)(unsafe.Add(a, uint32(p)+8))
	an = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aN + 1
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aO + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto G
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	I = X
	aR = b + 72
	F = an
	aS = 2
	goto af
V:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto H
	}
	c0 = m.G15
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, a3, c1)
	a = m.M
	if c2 != 0 {
		goto am
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	N = 388
	O = c
	P = a4
	goto d
H:
	aq = Fn972(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	if aq != 0 {
		q = aq
		goto X
	}
	N = 388
	O = c
	P = 0
	goto d
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
Y:
	Y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a5 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a5 + 1
an:
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a6 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a6 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto I
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	a9 = b + 72
	K = Y
	G = ar
	ba = 2
	goto Z
ab:
	c9 = m.Env.PyObject_GetItem(m, r, bi)
	a = m.M
	e = c9
	goto ac
J:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto K
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	f = ac
	g = ac
ap:
	dk = Fn1093(m, z, bx, b+104, b+108, b+100, by)
	a = m.M
	switch dk + 1 {
	case 0:
		B = f
		C = 388
		D = g
		E = z
		goto f
	case 1:
		goto aq
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if g == 0 {
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto r
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bD
	ay = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if f == bD {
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
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dl = m.Env.PyObject_SetAttr(m, c, ax, ay)
	a = m.M
	if dl != -1 {
		f = ay
		g = ax
		goto ap
	}
	B = ay
	C = 389
	D = ax
	E = z
f:
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cc {
		j = B
		k = C
		l = c
		n = D
		goto c
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cd
	if cd != 0 {
		j = B
		k = C
		l = c
		n = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	j = B
	k = C
	l = c
	n = D
	goto c
L:
	z = y
	bx = 0
	by = bs
	goto J
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	de = m.G9
	df = m.G1
	if bn == de {
		goto ar
	}
	bo = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[22])))
	dg = m.G32
	if bn != dg {
		goto as
	}
ar:
	bp = m.Env.PyDict_Size(m, e)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if bq <= 1073741823 {
		goto at
	}
	L = e
	au = bp
	av = 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	if L != 0 {
		z = L
		bx = au
		by = av
		goto J
	}
	aw = 0
	goto A
as:
	if bo == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	bs = 0
	y = m.Env.PyObject_VectorcallMethod(m, bo, b+72, int32(-2147483647), bs)
	a = m.M
	if y != 0 {
		goto av
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	aw = bt
	goto A
at:
	br = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq + br
	L = e
	au = bp
	av = br
	goto M
g:
	L = aa
	au = ab
	av = 0
	goto M
au:
	dj = m.Env.PyObject_GetIter(m, e)
	a = m.M
	aa = dj
	ab = 0
	goto g
av:
	bu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dh = m.G31
	if bu == dh {
		goto L
	}
	di = m.G30
	if bu == di {
		goto L
	}
	as = m.Env.PyObject_GetIter(m, y)
	a = m.M
	at = 0
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		aa = as
		ab = at
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		aa = as
		ab = at
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	aa = as
	ab = at
	goto g
aq:
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	dm = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[23])))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bJ == 0 {
		goto aw
	}
	do = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, d, bI)
	a = m.M
	h = do
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	bK = 390
	if h == 0 {
		u = f
		v = bK
		w = c
		x = g
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bL + 1
ay:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	A = m.Env.PyObject_VectorcallMethod(m, dr, b+72, int32(-2147483647), bM)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if bN < 1073741824 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
t:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bR
	if A == bR {
		u = f
		v = bK
		w = c
		x = g
		goto a
	}
	ds = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[23])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dt)+76))
	if bT == 0 {
		goto aA
	}
	du = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, c, bS, A)
	a = m.M
	bU = du
aB:
	if 0 <= bU {
		goto aC
	}
	B = f
	C = 390
	D = g
	E = A
	goto f
aw:
	dp = m.Env.PyObject_GetAttr(m, d, bI)
	a = m.M
	h = dp
	goto ax
az:
	az = bN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bP = az
aE:
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	if bQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto t
aD:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		goto t
	}
	bP = bO
	goto aE
aA:
	dv = m.Env.PyObject_SetAttr(m, c, bS, A)
	a = m.M
	bU = dv
	goto aB
aC:
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	dw = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[24])))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bY == 0 {
		goto aF
	}
	dy = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, d, bX)
	a = m.M
	s = dy
aG:
	if s != 0 {
		goto aH
	}
	j = f
	k = 391
	l = c
	n = g
	goto c
aF:
	dz = m.Env.PyObject_GetAttr(m, d, bX)
	a = m.M
	s = dz
	goto aG
aH:
	dA = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[24])))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dB)+76))
	if b0 == 0 {
		goto aI
	}
	dC = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, c, bZ, s)
	a = m.M
	b1 = dC
aJ:
	if 0 <= b1 {
		goto aK
	}
	B = f
	C = 391
	D = g
	E = s
	goto f
aI:
	dD = m.Env.PyObject_SetAttr(m, c, bZ, s)
	a = m.M
	b1 = dD
	goto aJ
aK:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b2 {
		goto P
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b3
	if b3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	dE = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[25])))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if b5 == 0 {
		goto aL
	}
	dG = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, d, b4)
	a = m.M
	t = dG
aM:
	if t != 0 {
		goto aN
	}
	j = f
	k = 392
	l = c
	n = g
	goto c
aL:
	dH = m.Env.PyObject_GetAttr(m, d, b4)
	a = m.M
	t = dH
	goto aM
aN:
	dI = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[25])))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(dJ)+76))
	if b7 == 0 {
		goto aO
	}
	dK = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, c, b6, t)
	a = m.M
	b8 = dK
aP:
	if 0 <= b8 {
		goto aQ
	}
	B = f
	C = 392
	D = g
	E = t
	goto f
aO:
	dL = m.Env.PyObject_SetAttr(m, c, b6, t)
	a = m.M
	b8 = dL
	goto aP
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
aR:
	Q = f
	R = c
	S = c
	T = g
	goto w
}
func Fn3099(m *base.Module) int32 {
	a := m.M
	var J, b, s, k, d, K, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, t, l, av, aw, ax, ay, u int32
	var e, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, v, f, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, w, g, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, x, h, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, y, c, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, z, n int32
	var de, df, dg, dh, A, i, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, B, j, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, ef, eg, eh, C, o, ei, ej, ek, el, D, E, F, q int32
	var G, r, H, I, p int32
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int64
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP int64
	J = m.G0
	b = J - 256
	m.G0 = b
	s = -1
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		p = s
		goto b
	}
	d = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	em = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = em
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	en = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = en
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	eo = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eo
	t = Fn3124(m, b+88, b+96, au, at, as, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65]))) = t
	if t == 0 {
		goto a
	}
	l = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	ep = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ep
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63])))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	u = Fn3124(m, b+80, b+96, aw, ax, ay, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[69]))) = u
	if u == 0 {
		goto a
	}
	e = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	eq = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eq
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	er = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = er
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	es = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = es
	v = Fn3124(m, b+72, b+96, a4, a3, a2, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72]))) = v
	if v == 0 {
		goto a
	}
	f = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	et = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = et
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	eu = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eu
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	ev = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ev
	w = Fn3124(m, b+64, b+96, bA, bz, by, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75]))) = w
	if w == 0 {
		goto a
	}
	g = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	ew = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ew
	bC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bC
	ex = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ex
	bD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bZ
	ey = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = base.I64_rotl(ey, int64(32))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	ez = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ez
	x = Fn3124(m, b+56, b+96, b5, b4, b3, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b6
	eA = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eA
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b7
	eB = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eB
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	eC = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eC
	y = Fn3124(m, b+48, b+96, cB, cA, cz, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81]))) = y
	if y == 0 {
		goto a
	}
	c = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cC
	eD = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eD
	cD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cF
	eE = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eE
	cG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = da
	db = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	eF = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eF
	z = Fn3124(m, b+40, b+96, dd, dc, db, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = z
	if z == 0 {
		goto a
	}
	n = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = de
	eG = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eG
	df = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	dg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67])))
	dh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[68])))
	A = Fn3124(m, b+32, b+96, df, dg, dh, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[88]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = di
	eH = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eH
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dk
	eI = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = eI
	dl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dG
	eJ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = base.I64_rotl(eJ, int64(32))
	dH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	dL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	dM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	eK = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eK
	B = Fn3124(m, b+24, b+96, dM, dL, dK, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91]))) = B
	if B == 0 {
		goto a
	}
	j = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dN
	eL = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eL
	dO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dP
	eM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = eM
	dQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eb
	eN = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = base.I64_rotl(eN, int64(32))
	ec = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	eg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	eh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63])))
	eO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eO
	C = Fn3124(m, b+16, b+96, eh, eg, ef, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93]))) = C
	if C == 0 {
		goto a
	}
	o = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ei
	eP = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eP
	ej = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	ek = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
	el = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	D = Fn3124(m, b+8, b+96, ej, ek, el, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[97]))) = D
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		p = 0
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	q = 0
	if F == q {
		I = q
		goto c
	}
	p = q
b:
	m.G0 = b + 256
	return p
c:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = I
	goto b
a:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		p = s
		goto b
	}
	r = -1
	H = G + r
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		p = r
		goto b
	}
	I = r
	goto c
}
func Fn4622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cW, b, ai, cX, aj, ak, aL, al, aM, am, aN, an, aO, cY, cZ, aP int32
	var c0, aQ, c1, aR, K, aS, c2, L, aT, N, c3, ao, c4, ap, O, aU int32
	var aV, P, aW, aq, ar, as, aX, at, aY, c5, aZ, c6, a0, au, c7, Q int32
	var a1, x, c8, a2, a3, c9, da, db, n, q, dc, dd, de, a4, df, av int32
	var dg, y, a5, a6, dh, di, dj, a7, g, dk, a8, dl, a9, dm, dn, h int32
	var ba, bb, do, dp, aw, ax, bc, bd, be, bf, z, bg, r, bh, bi, f int32
	var bj, bk, bl, bm, bn, bo, dq, dr, bp, bq, ay, br, bs, bt, bu, ds int32
	var az, bv, dt, du, c, bw, dv, aA, dw, A, bx, by, dx, dy, dz, bz int32
	var i, dA, bA, dB, bB, dC, dD, d, bC, bD, bE, bF, dE, aB, dF, B int32
	var bG, bH, dG, dH, dI, bI, j, dJ, bJ, dK, bK, dL, dM, e, bL, bM int32
	var bN, bO, C, dN, dO, aC, aD, bP, bQ, bR, bS, s, D, bT, bU, bV int32
	var aE, bW, bX, bY, bZ, b0, b1, R, k, b2, b3, dP, dQ, E, b4, b5 int32
	var dR, dS, aF, aG, b6, b7, b8, b9, ca, t, cb, F, cc, S, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, G, H, aH, aI int32
	var aJ, cr, cs, T, U, V, ct, cu, o, I, cv, cw, cx, W, X, Y int32
	var cy, cz, u, p, cA, aK, v, w, cB, cC, l, Z, cD, cE, aa, cF int32
	var cG, ab, cH, cI, ac, cJ, cK, cL, ad, dT, dU, dV, ae, cM, cN, af int32
	var cO, cP, ag, cQ, cR, ah, cS, cT, cU, J int32
	var cV, dW, dX int64
	_, _, _ = c8, db, dV
	cW = m.G0
	b = cW - 112
	m.G0 = b
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cV
	ai = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cX
	dW = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dX
	if l3 == 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto h
	}
	if aj == 0 {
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
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 10691
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 24961
	c8 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aa
	}
	a2 = x + 7248
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	if l2 < 2 {
		goto ac
	}
	a3 = 4
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, x+94797, b)
	a = m.M
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if af == 0 {
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cO {
		goto i
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cP
	if cP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag == 0 {
		goto j
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		goto j
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	if cR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah == 0 {
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cS {
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cT
	if cT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	cU = m.G1
	Fn4470(m, cU+10675, 35, cU+1187)
	a = m.M
	J = 0
e:
	m.G0 = b + 112
	return J
h:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ae == 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cM {
		goto d
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN
	if cN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 10691
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 24961
	dT = m.G10
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, ad+94797, b+32)
	a = m.M
	goto h
a:
	dc = m.G5
	dd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	de = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == dc {
		goto ae
	}
	a4 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[102])))
	av = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[107])))
	dg = *(*int32)(unsafe.Add(a, uint32(av)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, df, av, dg)
	a = m.M
	if y == 0 {
		goto af
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		g = y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a5 + 1
	g = y
C:
	dk = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[108])))
	dl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if a9 == 0 {
		goto ag
	}
	dm = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, g, a8)
	a = m.M
	h = dm
ah:
	if h != 0 {
		goto ai
	}
	W = g
	X = 36
	Y = 0
aj:
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		u = X
		p = Y
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		u = X
		p = Y
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	u = X
	p = Y
b:
	cA = m.G1
	Fn4470(m, cA+10675, u, cA+1187)
	a = m.M
	aK = 0
	if p == aK {
		l = aK
		goto f
	}
	v = aK
	w = p
l:
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cB {
		l = v
		goto f
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cC
	if cC != 0 {
		l = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = v
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Z == 0 {
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cD {
		goto m
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cE
	if cE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa == 0 {
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cF {
		goto n
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cG
	if cG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ab == 0 {
		goto o
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cH {
		goto o
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cI
	if cI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac == 0 {
		J = l
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		J = l
		goto e
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	if cK != 0 {
		J = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	J = l
	goto e
w:
	ap = 0
	switch l2 + -2 {
	case 0:
		aq = ap
		ar = ap
		goto D
	case 1:
		aV = ap
		goto E
	case 2:
		goto ak
	default:
		goto Z
	}
x:
	cY = m.G1
	cZ = Fn4623(m, l3, l1+l2<<2, b+64, b+96, l2, aj, cY+10691)
	a = m.M
	if cZ < 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aP != 0 {
		K = aP
		goto al
	}
	c0 = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aQ {
		goto am
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aQ + 1
am:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	K = aR
al:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aS != 0 {
		N = aS
		goto an
	}
	c2 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[101])))
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	N = L
an:
	if 1 < uint32(l2) {
		n = N
		q = K
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if c3 == 0 {
		cL = l2
		goto B
	}
	ao = l2 + 1
	if ao == 2 {
		n = N
		q = K
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b+96+ao<<2)))
	if c4 == 0 {
		cL = ao
		goto B
	}
	n = N
	q = K
	goto a
y:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aO + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	goto x
z:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aN {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aN + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	goto y
A:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aM {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aM + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	goto z
Y:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aL {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aL + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	goto A
D:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aX + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aY + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	if ar != 0 {
		au = ar
		goto av
	}
	c5 = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aZ {
		goto aw
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aZ + 1
aw:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	au = a0
av:
	if aq != 0 {
		n = aq
		q = au
		goto a
	}
	c7 = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[101])))
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a1 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a1 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	n = Q
	q = au
	goto a
E:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aW + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	aq = aV
	ar = P
	goto D
ak:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aU {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aU + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	aV = O
	goto E
aa:
	a2 = x + 7675
	goto ab
ac:
	a3 = 2
	goto ad
p:
	bw = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[102])))
	aA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[103])))
	dw = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, dv, aA, dw)
	a = m.M
	if A == 0 {
		goto aA
	}
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bx {
		i = A
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bx + 1
	i = A
F:
	dA = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[104])))
	dB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bB == 0 {
		goto aB
	}
	dC = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, i, bA)
	a = m.M
	d = dC
aC:
	if d != 0 {
		goto aD
	}
	bC = 0
	T = bC
	U = bC
	V = i
aE:
	ct = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ct {
		o = T
		I = U
		goto q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cu
	if cu != 0 {
		o = T
		I = U
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	o = T
	I = U
q:
	if o == 0 {
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cv {
		goto r
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cw
	if cw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	cx = 37
	if I == 0 {
		u = cx
		p = c
		goto b
	}
	W = I
	X = cx
	Y = c
	goto aj
ae:
	ds = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[101])))
	bv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bv {
		c = az
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bv + 1
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[101])))
	c = du
	goto p
g:
	bu = m.G1
	Fn4470(m, bu+10675, 36, bu+1187)
	a = m.M
	l = 0
	goto f
af:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto aF
	}
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, a6, di)
	a = m.M
	if dj == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	a7 = Fn4473(m, av)
	a = m.M
	if a7 == 0 {
		goto g
	}
	g = a7
	goto C
ag:
	dn = m.Env.PyObject_GetAttr(m, g, a8)
	a = m.M
	h = dn
	goto ah
ai:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto G
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	do = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dp = m.G21
	if do == dp {
		goto aG
	}
	z = h
	bg = b + 68
	r = 0
	bh = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bi = 0
	f = Fn4463(m, z, bg, bh, bi)
	a = m.M
	if r == bi {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto s
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	if f == 0 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bn + 1
aI:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bp = m.Env.PyObject_VectorcallMethod(m, dr, b+64, int32(-2147483647), bo)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto t
	}
	ay = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		bs = ay
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto t
	}
	bs = br
aJ:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if bp != 0 {
		c = bp
		goto p
	}
	goto g
aG:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bc {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bc + 1
aK:
	bd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bd {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bd + 1
aL:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto I
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	z = aw
	bg = b + 64
	r = ax
	bh = 2
	goto aH
aA:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto J
	}
	dx = m.G15
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, by, dy)
	a = m.M
	if dz != 0 {
		goto aM
	}
	u = 37
	p = c
	goto b
J:
	bz = Fn4473(m, aA)
	a = m.M
	if bz != 0 {
		i = bz
		goto F
	}
	u = 37
	p = c
	goto b
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aB:
	dD = m.Env.PyObject_GetAttr(m, i, bA)
	a = m.M
	d = dD
	goto aC
aD:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto K
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	bF = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[102])))
	aB = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[105])))
	dF = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aB, dF)
	a = m.M
	if B == 0 {
		goto aN
	}
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bG {
		j = B
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bG + 1
	j = B
L:
	dJ = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[106])))
	dK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bK == 0 {
		goto aO
	}
	dL = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, j, bJ)
	a = m.M
	e = dL
aP:
	if e == 0 {
		cp = j
		goto M
	}
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	bN = 0
	bO = m.Env.PyObject_Size(m, c)
	a = m.M
	if bO == -1 {
		G = bN
		H = e
		goto c
	}
	C = m.Env.PyLong_FromSsize_t(m, bO)
	a = m.M
	if C == 0 {
		G = bN
		H = e
		goto c
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dO = m.G21
	if dN == dO {
		goto aQ
	}
	s = 0
	D = e
	bT = b + 64 | 4
	bU = -2147483645
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bV = 0
	aE = Fn4463(m, D, bT, bU, bV)
	a = m.M
	if s == bV {
		goto u
	}
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		goto u
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	if bX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	bY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	b0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b0 {
		goto P
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b1
	if b1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	R = 0
	if aE == R {
		cp = R
		goto M
	}
	k = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if k != 0 {
		goto aS
	}
	aH = R
	aI = 0
	aJ = aE
aT:
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto Q
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cs
	if cs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if aJ == 0 {
		o = aH
		I = aI
		goto q
	}
	T = aH
	U = aI
	V = aJ
	goto aE
c:
	aH = G
	aI = H
	aJ = 0
	goto aT
R:
	cq = 0
	G = cq
	H = cq
	goto c
aN:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aU
	}
	dG = m.G15
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bH, dH)
	a = m.M
	if dI == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	bI = Fn4473(m, aB)
	a = m.M
	if bI == 0 {
		goto R
	}
	j = bI
	goto L
aO:
	dM = m.Env.PyObject_GetAttr(m, j, bJ)
	a = m.M
	e = dM
	goto aP
M:
	G = cp
	H = 0
	goto c
aQ:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bP {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bP + 1
aV:
	bQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bQ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bQ + 1
aW:
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	s = aD
	D = aC
	bT = b + 64
	bU = 4
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aE
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b2 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = c
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = b3 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = n
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[101])))
	E = m.Env.PyBytes_Join(m, dQ, k)
	a = m.M
	if E == 0 {
		G = R
		H = k
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	dR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dS = m.G21
	if dR == dS {
		goto aZ
	}
	ca = b + 68
	t = 0
	cb = -2147483647
	F = d
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	cc = 0
	S = Fn4463(m, F, ca, cb, cc)
	a = m.M
	if t == cc {
		goto v
	}
	cd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cd {
		goto v
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ch {
		goto V
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ci
	if ci != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	if S != 0 {
		goto a1
	}
	cj = m.G1
	Fn4470(m, cj+10675, 37, cj+1187)
	a = m.M
	v = 0
	w = c
	goto l
aZ:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b6 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = b6 + 1
a2:
	b7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b7 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b7 + 1
a3:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto W
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	ca = b + 64
	t = aG
	cb = 2
	F = aF
	goto a0
a1:
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
X:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		v = cm
		w = c
		goto l
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	v = co
	w = c
	goto l
}
func Fn6425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, co, b, R, S, T, al, U, am, V, an, W, ao, X, ap, Y int32
	var cp, cq, aq, cr, z, ar, A, as, cs, at, ct, au, B, cu, cv, av int32
	var cw, cx, cy, Z, cz, aa, ab, aw, ax, C, ay, az, aA, D, aB, aC int32
	var ac, ad, ae, aD, af, aE, cA, E, aF, ag, cB, aG, cC, aH, ah, cD int32
	var aI, cE, cF, t, cG, aJ, aK, cH, cI, cJ, p, q, r, aL, c, aM int32
	var cK, cL, j, aN, aO, cM, aP, cN, aQ, cO, cP, aR, aS, aT, cQ, aU int32
	var cR, aV, cS, cT, aW, cU, aX, cV, aY, cW, cX, aZ, cY, a0, cZ, a1 int32
	var c0, c1, c2, c3, a2, a3, c4, a4, c5, a5, c6, c7, c8, c9, a6, a7 int32
	var da, ai, db, u, a8, a9, dc, dd, de, ba, g, df, bb, dg, bc, dh int32
	var di, bd, be, bf, bg, dj, aj, dk, v, bh, bi, dl, dm, dn, bj, h int32
	var do, bk, dp, bl, dq, dr, bm, bn, bo, bp, ds, ak, dt, w, bq, br int32
	var du, dv, dw, bs, i, dx, bt, dy, bu, dz, dA, bv, bw, bx, dB, dC int32
	var k, dD, by, dE, bz, dF, dG, bA, bB, bC, dH, dI, l, dJ, bD, dK int32
	var bE, dL, dM, bF, bG, bH, dN, dO, n, dP, bI, dQ, bJ, dR, dS, bK int32
	var bL, bM, dT, dU, o, dV, bN, dW, bO, dX, dY, bP, bQ, bR, dZ, bS int32
	var d0, bT, d1, d2, d3, d4, bU, bV, bW, bX, e, f, bY, bZ, d, b0 int32
	var s, F, b1, b2, G, b3, b4, H, b5, b6, I, b7, b8, J, b9, ca int32
	var cb, K, d5, d6, d7, L, cc, cd, N, ce, cf, O, cg, ch, P, ci int32
	var cj, Q, ck, cl, cm, x int32
	var cn, d8, d9, ea int64
	_, _, _ = cG, cJ, d7
	y = 0
	co = m.G0
	b = co - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	R = m.G1
	d8 = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ea
	if l3 == y {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto f
	}
	if S == 0 {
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
		goto s
	case 4:
		goto t
	case 5:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24961
	cG = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Q
	}
	aJ = t + 7248
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	if l2 < 2 {
		goto S
	}
	aK = 5
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, t+94797, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N == 0 {
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ce {
		goto g
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cf
	if cf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O == 0 {
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cg {
		goto h
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ch
	if ch != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P == 0 {
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ci {
		goto i
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cj
	if cj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ck {
		goto j
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl
	if cl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	cm = m.G1
	Fn6298(m, cm+73285, 274, cm+1266)
	a = m.M
	x = 0
e:
	m.G0 = b + 128
	return x
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if L == 0 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cc {
		goto d
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cd
	if cd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 24961
	d5 = m.G10
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, K+94797, b+32)
	a = m.M
	goto f
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aL + 1
U:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aM = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	j = m.Env.PyObject_VectorcallMethod(m, cL, b+64, int32(-2147483646), int32(0))
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if j != 0 {
		goto V
	}
	d = 282
a:
	b0 = m.G1
	Fn6298(m, b0+73285, d, b0+1266)
	a = m.M
	s = 0
w:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b1 {
		goto k
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b2
	if b2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b3 {
		goto l
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b4
	if b4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b5 {
		goto m
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b6
	if b6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b7 {
		goto n
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b8
	if b8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		x = s
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b9 {
		x = s
		goto e
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ca
	if ca != 0 {
		x = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	x = s
	goto e
o:
	aa = 1
	switch l2 + -2 {
	case 0:
		aC = aa
		ac = y
		ad = 0
		goto x
	case 1:
		az = aa
		aA = y
		goto y
	case 2:
		ax = aa
		goto z
	case 3:
		goto W
	default:
		goto P
	}
p:
	Y = 0
	cp = m.G1
	cq = Fn6398(m, l3, l1+l2<<2, b+64, Y, b+96, l2, S, cp+74495, Y)
	a = m.M
	if cq < Y {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aq != 0 {
		A = aq
		goto X
	}
	cr = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[113])))
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ar + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	A = z
X:
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if as != 0 {
		B = as
		goto Z
	}
	cs = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < at {
		goto aa
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = at + 1
aa:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	B = au
Z:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cu != 0 {
		goto ab
	}
	cv = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < av {
		goto ac
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = av + 1
ac:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cx
ab:
	if 1 < uint32(l2) {
		p = B
		q = A
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cy == 0 {
		cb = l2
		goto u
	}
	Z = l2 + 1
	if Z == 2 {
		p = B
		q = A
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b+96+Z<<2)))
	if cz == 0 {
		cb = Z
		goto u
	}
	p = B
	q = A
	goto c
q:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	goto p
r:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	goto q
s:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	goto r
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < am {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	goto s
O:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	goto t
x:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aD + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	if ad != 0 {
		ag = ad
		goto ak
	}
	cA = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[113])))
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aF {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aF + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	ag = E
ak:
	if ac != 0 {
		ah = ac
		goto am
	}
	cB = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aG {
		goto an
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aG + 1
an:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	ah = aH
am:
	if aC == 0 {
		p = ah
		q = ag
		goto c
	}
	cD = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aI {
		goto ao
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aI + 1
ao:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cF
	p = ah
	q = ag
	goto c
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aB + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	aC = az
	ac = aA
	ad = D
	goto x
z:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ay {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ay + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	az = ax
	aA = C
	goto y
W:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	ax = 0
	goto z
Q:
	aJ = t + 7675
	goto R
S:
	aK = 2
	goto T
V:
	cM = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[116])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if aQ == 0 {
		goto as
	}
	cO = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, c, aP, j)
	a = m.M
	aR = cO
at:
	if 0 <= aR {
		goto au
	}
	e = j
	f = 282
b:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		d = f
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ != 0 {
		d = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = f
	goto a
as:
	cP = m.Env.PyObject_SetAttr(m, c, aP, j)
	a = m.M
	aR = cP
	goto at
au:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	cQ = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[117])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cR)+76))
	if aV == 0 {
		goto av
	}
	cS = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, c, aU, q)
	a = m.M
	aW = cS
aw:
	if 0 <= aW {
		goto ax
	}
	d = 283
	goto a
av:
	cT = m.Env.PyObject_SetAttr(m, c, aU, q)
	a = m.M
	aW = cT
	goto aw
ax:
	cU = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[118])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cV)+76))
	if aY == 0 {
		goto ay
	}
	cW = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aX, p)
	a = m.M
	aZ = cW
az:
	if 0 <= aZ {
		goto aA
	}
	d = 284
	goto a
ay:
	cX = m.Env.PyObject_SetAttr(m, c, aX, p)
	a = m.M
	aZ = cX
	goto az
aA:
	cY = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[119])))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cZ)+76))
	if a1 == 0 {
		goto aB
	}
	c0 = m.G5
	c1 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, c0)
	a = m.M
	a2 = c1
aC:
	a3 = 292
	if a2 < 0 {
		d = a3
		goto a
	}
	c4 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[120])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c5)+76))
	if a5 == 0 {
		goto aD
	}
	c6 = m.G5
	c7 = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, c6)
	a = m.M
	a6 = c7
aE:
	if a6 < 0 {
		d = a3
		goto a
	}
	a7 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[121])))
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[122])))
	db = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, da, ai, db)
	a = m.M
	if u == 0 {
		goto aF
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a8 {
		g = u
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a8 + 1
	g = u
B:
	df = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[123])))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dg)+76))
	if bc == 0 {
		goto aG
	}
	dh = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, c, bb, g)
	a = m.M
	bd = dh
aH:
	if 0 <= bd {
		goto aI
	}
	e = g
	f = 295
	goto b
aB:
	c2 = m.G5
	c3 = m.Env.PyObject_SetAttr(m, c, a0, c2)
	a = m.M
	a2 = c3
	goto aC
aD:
	c8 = m.G5
	c9 = m.Env.PyObject_SetAttr(m, c, a4, c8)
	a = m.M
	a6 = c9
	goto aE
aF:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto C
	}
	dc = m.G15
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, a9, dd)
	a = m.M
	if de != 0 {
		goto aJ
	}
	d = 295
	goto a
C:
	ba = Fn6301(m, ai)
	a = m.M
	if ba != 0 {
		g = ba
		goto B
	}
	d = 295
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
aG:
	di = m.Env.PyObject_SetAttr(m, c, bb, g)
	a = m.M
	bd = di
	goto aH
aI:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	bg = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[121])))
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[122])))
	dk = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, dj, aj, dk)
	a = m.M
	if v == 0 {
		goto aK
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		h = v
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bh + 1
	h = v
E:
	do = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[124])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dp)+76))
	if bl == 0 {
		goto aL
	}
	dq = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, c, bk, h)
	a = m.M
	bm = dq
aM:
	if 0 <= bm {
		goto aN
	}
	e = h
	f = 296
	goto b
aK:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto F
	}
	dl = m.G15
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, bi, dm)
	a = m.M
	if dn != 0 {
		goto aO
	}
	d = 296
	goto a
F:
	bj = Fn6301(m, aj)
	a = m.M
	if bj != 0 {
		h = bj
		goto E
	}
	d = 296
	goto a
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aL:
	dr = m.Env.PyObject_SetAttr(m, c, bk, h)
	a = m.M
	bm = dr
	goto aM
aN:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto G
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	bp = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[121])))
	ak = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[122])))
	dt = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ds, ak, dt)
	a = m.M
	if w == 0 {
		goto aP
	}
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bq {
		i = w
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bq + 1
	i = w
H:
	dx = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[125])))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dy)+76))
	if bu == 0 {
		goto aQ
	}
	dz = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, c, bt, i)
	a = m.M
	bv = dz
aR:
	if 0 <= bv {
		goto aS
	}
	e = i
	f = 297
	goto b
aP:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto I
	}
	du = m.G15
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, br, dv)
	a = m.M
	if dw != 0 {
		goto aT
	}
	d = 297
	goto a
I:
	bs = Fn6301(m, ak)
	a = m.M
	if bs != 0 {
		i = bs
		goto H
	}
	d = 297
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aQ:
	dA = m.Env.PyObject_SetAttr(m, c, bt, i)
	a = m.M
	bv = dA
	goto aR
aS:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto J
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[122])))
	k = Fn6279(m, dC)
	a = m.M
	if k == 0 {
		d = 299
		goto a
	}
	dD = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[126])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dE)+76))
	if bz == 0 {
		goto aU
	}
	dF = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, c, by, k)
	a = m.M
	bA = dF
aV:
	if 0 <= bA {
		goto aW
	}
	e = k
	f = 299
	goto b
aU:
	dG = m.Env.PyObject_SetAttr(m, c, by, k)
	a = m.M
	bA = dG
	goto aV
aW:
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[122])))
	l = Fn6279(m, dI)
	a = m.M
	if l == 0 {
		d = 300
		goto a
	}
	dJ = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[127])))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dK)+76))
	if bE == 0 {
		goto aX
	}
	dL = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, c, bD, l)
	a = m.M
	bF = dL
aY:
	if 0 <= bF {
		goto aZ
	}
	e = l
	f = 300
	goto b
aX:
	dM = m.Env.PyObject_SetAttr(m, c, bD, l)
	a = m.M
	bF = dM
	goto aY
aZ:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[122])))
	n = Fn6279(m, dO)
	a = m.M
	if n == 0 {
		d = 301
		goto a
	}
	dP = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[128])))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dQ)+76))
	if bJ == 0 {
		goto a0
	}
	dR = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, c, bI, n)
	a = m.M
	bK = dR
a1:
	if 0 <= bK {
		goto a2
	}
	e = n
	f = 301
	goto b
a0:
	dS = m.Env.PyObject_SetAttr(m, c, bI, n)
	a = m.M
	bK = dS
	goto a1
a2:
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		goto M
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	if bM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[122])))
	o = Fn6279(m, dU)
	a = m.M
	if o == 0 {
		d = 302
		goto a
	}
	dV = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[129])))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dW)+76))
	if bO == 0 {
		goto a3
	}
	dX = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, bN, o)
	a = m.M
	bP = dX
a4:
	if 0 <= bP {
		goto a5
	}
	e = o
	f = 302
	goto b
a3:
	dY = m.Env.PyObject_SetAttr(m, c, bN, o)
	a = m.M
	bP = dY
	goto a4
a5:
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto N
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	dZ = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[130])))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(d0)+76))
	if bT == 0 {
		goto a6
	}
	d1 = m.G5
	d2 = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, c, bS, d1)
	a = m.M
	bU = d2
a7:
	if 0 <= bU {
		goto a8
	}
	d = 303
	goto a
a6:
	d3 = m.G5
	d4 = m.Env.PyObject_SetAttr(m, c, bS, d3)
	a = m.M
	bU = d4
	goto a7
a8:
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		s = bV
		goto w
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	s = bX
	goto w
}
func Fn6495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, a7, b, T, D, E, U, F, V, G, W, H, a8, a9, X, ba int32
	var Y, bb, Z, s, bc, I, bd, t, aa, J, K, ab, L, ac, be, ad int32
	var bf, ae, n, bg, af, ag, bh, bi, bj, f, bk, ah, bl, k, bm, ai int32
	var bn, bo, l, aj, ak, bp, o, bq, br, g, bs, bt, N, O, al, am int32
	var an, ao, P, ap, aq, p, ar, q, as, at, Q, au, av, bu, aw, bv int32
	var ax, bw, bx, e, ay, az, by, bz, c, aA, R, aB, aC, aD, bA, bB int32
	var bC, bD, aE, aF, j, aG, aH, d, bE, bF, bG, bH, bI, aI, aJ, bJ int32
	var bK, aK, aL, aM, aN, bL, aO, aP, aQ, S, u, aR, h, aS, i, v int32
	var aT, aU, w, aV, aW, x, aX, aY, aZ, y, bM, bN, bO, z, a0, a1 int32
	var A, a2, a3, B, a4, a5, a6, r int32
	var bP, bQ int64
	_, _, _ = bg, bj, bO
	C = 0
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	if l3 == C {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto f
	}
	if D == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 38903
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24961
	bg = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	af = n + 7248
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 2 {
		goto E
	}
	ag = 3
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, n+94797, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a6 = m.G1
	Fn6298(m, a6+38878, 780, a6+1266)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 38903
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24961
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, y+94797, b+32)
	a = m.M
	goto f
b:
	bk = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[119])))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ai == 0 {
		goto G
	}
	bn = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, k, ah)
	a = m.M
	l = bn
H:
	if l != 0 {
		goto I
	}
	h = 792
a:
	aS = m.G1
	Fn6298(m, aS+38878, h, aS+1266)
	a = m.M
J:
	i = 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		r = i
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		r = i
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		r = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = i
	goto d
m:
	switch l2 + -2 {
	case 0:
		J = C
		goto r
	case 1:
		goto K
	default:
		goto B
	}
n:
	H = 0
	a8 = m.G1
	a9 = Fn6398(m, l3, l1+l2<<2, b+64, H, b+80, l2, D, a8+38903, H)
	a = m.M
	if a9 < H {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X != 0 {
		s = X
		goto L
	}
	ba = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Y {
		goto M
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = Y + 1
M:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	s = Z
L:
	if 1 < uint32(l2) {
		f = s
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bc == 0 {
		aZ = l2
		goto q
	}
	I = l2 + 1
	if I == 2 {
		f = s
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+80+I<<2)))
	if bd == 0 {
		aZ = I
		goto q
	}
	f = s
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto n
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto p
r:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	if J != 0 {
		f = J
		goto b
	}
	be = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ad {
		goto S
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = ad + 1
S:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	f = ae
	goto b
K:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	J = t
	goto r
C:
	af = n + 7675
	goto D
E:
	ag = 2
	goto F
G:
	bo = m.Env.PyObject_GetAttr(m, k, ah)
	a = m.M
	l = bo
	goto H
I:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	bp = m.G5
	if l != bp {
		goto U
	}
	o = 793
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[134])))
	g = Fn6279(m, br)
	a = m.M
	if g == 0 {
		h = o
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = m.G21
	if bs == bt {
		goto V
	}
	P = 0
	ap = b + 68
	aq = -2147483648
	p = g
W:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	q = Fn6282(m, p, ap, aq, ar)
	a = m.M
	Fn6265(m, P)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if q == 0 {
		h = o
		goto a
	}
	Q = 0
	Fn6335(m, q, Q, Q, Q)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		h = o
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		h = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = o
	goto a
U:
	bu = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[119])))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ax == 0 {
		goto X
	}
	bw = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, k, aw)
	a = m.M
	e = bw
Y:
	ay = 794
	if e == 0 {
		h = ay
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = az + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = m.Env.PyObject_VectorcallMethod(m, bz, b+64, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto k
	}
	R = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		aC = R
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB
aa:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if c == 0 {
		h = ay
		goto a
	}
	bA = m.G12
	if c == bA {
		goto u
	}
	bB = m.G11
	if c == bB {
		goto u
	}
	bC = m.G5
	if c != bC {
		goto ab
	}
u:
	bD = m.G12
	aF = base.B2i32(c == bD)
ac:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF != 0 {
		goto ad
	}
	if 1073741823 < j {
		goto v
	}
	aG = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		d = f
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
	d = f
w:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+87)))
	if bF&16 != 0 {
		goto x
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[135])))
	bI = m.Env.PyObject_HasAttrWithError(m, d, bH)
	a = m.M
	switch bI + 1 {
	case 0:
		aL = 795
		goto ae
	case 1:
		goto x
	default:
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[136])))
	aK = m.Env.PyUnicode_Join(m, bK, d)
	a = m.M
	if aK != 0 {
		aN = aK
		goto af
	}
	aL = 798
ae:
	aM = m.G1
	Fn6298(m, aM+38878, aL, aM+1266)
	a = m.M
	aN = 0
af:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	S = bL
	u = aN
ag:
	if 1073741823 < S {
		i = u
		goto e
	}
	aR = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		i = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = u
	goto e
V:
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
ah:
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
ai:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	P = O
	ap = b + 64
	aq = 1
	p = N
	goto W
X:
	bx = m.Env.PyObject_GetAttr(m, k, aw)
	a = m.M
	e = bx
	goto Y
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aQ = m.G1
	Fn6298(m, aQ+38878, 794, aQ+1266)
	a = m.M
	goto J
ab:
	aE = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aE < 0 {
		goto aj
	}
	aF = aE
	goto ac
ad:
	if 1073741823 < j {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	d = c
	goto w
x:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(aI <= 1073741823) {
		i = d
		goto e
	}
	aJ = aI + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	S = aJ
	u = d
	goto ag
}
func Fn6725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, dl, b, dm, av, aw, a5, dn, do, A, ah, dp, dq, dr, ai, a6 int32
	var g, a7, i, a8, aj, ds, dt, du, a9, ba, bb, bc, dv, dw, H, bd int32
	var be, bf, ak, c, ax, bg, bh, bi, dx, Y, ay, bj, bk, dy, bl, al int32
	var j, k, az, bm, dz, d, bn, bo, dA, dB, bp, bq, am, br, dC, bs int32
	var aA, bt, bu, Z, dD, dE, dF, dG, aB, bv, bw, bx, dH, dI, dJ, an int32
	var by, aC, bz, bA, aD, bB, aa, ab, bC, bD, e, bE, bF, dK, aE, B int32
	var ac, dL, dM, bG, bH, bI, bJ, bK, h, n, bL, bM, bN, bO, dN, bP int32
	var aF, ao, dO, dP, dQ, bQ, r, dR, bR, dS, bS, dT, dU, C, I, bT int32
	var bU, dV, dW, dX, l, bV, bW, bX, dY, dZ, bY, d0, d1, bZ, b0, b1 int32
	var b2, b3, o, b4, b5, b6, b7, b8, ap, b9, d2, d3, ca, cb, cc, d4 int32
	var d5, aG, s, t, cd, d6, ce, d7, cf, d8, d9, p, ea, cg, eb, ch int32
	var ec, ed, D, ci, cj, ee, ck, aq, ef, eg, eh, cl, f, cm, cn, co int32
	var ei, aH, ej, ad, cp, cq, ek, el, em, cr, E, aI, aJ, J, cs, ct int32
	var en, cu, ar, eo, ep, eq, cv, u, cw, cx, aK, er, es, et, cy, eu int32
	var ev, cz, cA, cB, cC, cD, as, cE, cF, cG, cH, aL, cI, aM, aN, aO int32
	var aP, aQ, aR, aS, cJ, aT, aU, aV, aW, aX, aY, aZ, cK, cL, cM, ew int32
	var cN, cO, ex, ey, ez, K, F, L, N, O, cP, cQ, ae, P, Q, G int32
	var R, S, T, U, V, cR, cS, at, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var W, X, a0, a1, a2, a3, c1, c2, c3, c4, c5, c6, c7, c8, c9, v int32
	var w, x, y, da, db, dc, dd, de, df, dg, dh, z, q, au, di, dj int32
	var dk, af, ag int32
	var eA int64
	_, _, _, _, _ = dr, du, dG, dJ, ez
	a4 = 0
	dl = m.G0
	b = dl - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	dm = m.G1
	eA = *(*int64)(unsafe.Add(a, uint32(dm)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eA
	if l3 == a4 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto a
	}
	if av == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj + 95378
	ds = m.G10
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, aj+94797, b+48)
	a = m.M
a:
	dk = m.G1
	Fn6578(m, dk+77834, 545, dk+2443)
	a = m.M
	af = 0
	ag = b
c:
	m.G0 = ag + 144
	return af
b:
	au = *(*int32)(unsafe.Add(a, uint32(q)+108))
	if au == 0 {
		af = z
		ag = q
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < di {
		af = z
		ag = q
		goto c
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dj
	if dj != 0 {
		af = z
		ag = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	af = z
	ag = q
	goto c
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bb + 1
ac:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	H = m.Env.PyObject_VectorcallMethod(m, dw, b+112, int32(-2147483647), bc)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if H != 0 {
		goto ad
	}
	bf = m.G1
	Fn6578(m, bf+77834, 547, bf+2443)
	a = m.M
	ak = 0
	v = ak
	w = ak
	x = ak
	y = ak
d:
	da = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < da {
		goto v
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = db
	if db != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if y == 0 {
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dc {
		goto h
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dd
	if dd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	if x == 0 {
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < de {
		goto i
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = df
	if df != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	if w == 0 {
		z = v
		q = b
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dg {
		z = v
		q = b
		goto b
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dh
	if dh != 0 {
		z = v
		q = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	z = v
	q = b
	goto b
ae:
	if A == 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto a
j:
	a7 = 0
	i = m.Env.PyList_New(m, a7)
	a = m.M
	if i != 0 {
		goto ab
	}
	a8 = m.G1
	Fn6578(m, a8+77834, 546, a8+2443)
	a = m.M
	z = a7
	q = b
	goto b
s:
	if l2 != 1 {
		goto aa
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a6 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a6 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	g = ai
	goto j
t:
	dn = m.G1
	do = Fn6669(m, l3, l1+l2<<2, b+112, b+108, l2, av, dn+77959)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if do < 0 {
		goto ae
	}
	if l2 != 0 {
		g = A
		goto j
	}
	if A != 0 {
		g = A
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah + 95378
	dp = m.G10
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, ah+94797, b+80)
	a = m.M
	goto a
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a5 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	goto t
ad:
	c = m.Env.PySequence_List(m, H)
	a = m.M
	if c != 0 {
		goto ah
	}
	ax = 0
	K = ax
	F = H
	L = 547
	N = ax
	O = ax
e:
	cP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	ae = 0
	if c == ae {
		W = K
		X = ae
		a0 = ae
		a1 = L
		a2 = N
		a3 = O
		goto x
	}
	P = ae
	Q = K
	G = c
	R = c
	S = L
	T = N
	U = O
	V = ae
f:
	cR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cR {
		goto y
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cS
	if cS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	if P == 0 {
		W = Q
		X = V
		a0 = R
		a1 = S
		a2 = T
		a3 = U
		goto x
	}
	at = P
	cT = Q
	cU = R
	cV = S
	cW = T
	cX = U
	cY = V
ai:
	cZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cZ {
		goto z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c0
	if c0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
z:
	W = cT
	X = cY
	a0 = cU
	a1 = cV
	a2 = cW
	a3 = cX
x:
	if W == 0 {
		goto k
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c1 {
		goto k
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c2
	if c2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	if X == 0 {
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c3 {
		goto l
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c4
	if c4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	c5 = a3
	c6 = a2
	c7 = a0
	c8 = a1
aj:
	c9 = m.G1
	Fn6578(m, c9+77834, c8, c9+2443)
	a = m.M
	v = 0
	w = c5
	x = c6
	y = c7
	goto d
ah:
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	bi = 0
	dx = m.Env.PyList_Sort(m, c)
	a = m.M
	if !(bi <= dx) {
		Y = 0
		P = bi
		Q = Y
		G = c
		R = Y
		S = 547
		T = Y
		U = Y
		V = Y
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		bk = ay
		goto ak
	}
	bj = ay + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	bk = bj
ak:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= dy {
		goto al
	}
	bl = 0
	aG = bk
	s = bl
	t = bl
am:
	if 1073741823 < aG {
		goto B
	}
	cd = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	d6 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[139])))
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if cf == 0 {
		goto an
	}
	d8 = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, g, ce)
	a = m.M
	p = d8
ao:
	if p != 0 {
		goto ap
	}
	c5 = s
	c6 = t
	c7 = c
	c8 = 550
	goto aj
C:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cL {
		goto D
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	if cM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	ew = Fn6689(m)
	a = m.M
	if ew != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cK
	cN = m.G1
	if B != 0 {
		goto ar
	}
	cO = 24961
as:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cN + cO
	ex = m.G24
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, cN+48057, b+32)
	a = m.M
aq:
	P = B
	Q = 0
	G = c
	R = c
	S = 548
	T = k
	U = j
	V = 0
	goto f
m:
	P = aT
	Q = aU
	G = aV
	R = c
	S = aY
	T = aX
	U = aW
	V = aZ
	goto f
n:
	cJ = 0
	aT = aR
	aU = cJ
	aV = c
	aW = h
	aX = n
	aY = aS
	aZ = cJ
	goto m
o:
	K = aQ
	F = r
	L = 549
	N = n
	O = h
	goto e
al:
	al = 0
	j = al
	k = al
	az = al
	bm = al
at:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(dz+az)))
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bn + 1
au:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dA = m.G31
	if bo == dA {
		goto av
	}
	dB = m.G30
	if bo != dB {
		goto aw
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bp != 2 {
		Z = bp
		goto E
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < br {
		bs = bq
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = br + 1
	dC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bs = dC
ax:
	aA = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bt <= 1073741823 {
		bA = bt
		aD = aA
		bB = am
		goto F
	}
	aa = aA
	ab = am
G:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		h = aa
		n = ab
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD == 0 {
		bI = d
		bJ = aa
		bK = ab
		goto H
	}
	h = aa
	n = ab
g:
	if k == 0 {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto p
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bN {
		goto q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bO
	if bO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	dN = m.G1
	bP = 549
	aF = 0
	ao = m.Env.PyObject_Str(m, n)
	a = m.M
	if ao == aF {
		aR = aF
		aS = bP
		goto n
	}
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[140])))
	dP = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dQ = m.G20
	if dP == dQ {
		r = ao
		goto ay
	}
	bQ = Fn6687(m, ao, dO)
	a = m.M
	if bQ == 0 {
		aR = aF
		aS = bP
		goto n
	}
	r = bQ
ay:
	dR = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[141])))
	dS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bS == 0 {
		goto az
	}
	dT = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, h, bR)
	a = m.M
	C = dT
aA:
	if C != 0 {
		goto aB
	}
	aQ = 0
	goto o
aC:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = d5
	s = h
	t = n
	goto am
H:
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	h = bJ
	n = bK
	goto g
aD:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto I
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	dK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(dK)+112))
	B = m.T0[aE].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if B != 0 {
		goto aE
	}
	cK = 0
	goto C
J:
	K = 0
	F = d
	L = 548
	N = k
	O = j
	goto e
aw:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e != 0 {
		goto aD
	}
	goto J
F:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bA + 1
	aa = aD
	ab = bB
	goto G
aF:
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < by {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = by + 1
aG:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741824 <= bz {
		aa = aC
		ab = an
		goto G
	}
	bA = bz
	aD = aC
	bB = an
	goto F
E:
	if Z < 3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dD = m.G1
	dE = m.G24
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, dD+94881, b)
	a = m.M
	goto J
av:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bu == 2 {
		goto aF
	}
	Z = bu
	goto E
aH:
	aB = 0
	bv = 548
	if Z < aB {
		K = aB
		F = d
		L = bv
		N = k
		O = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	bw = m.G1
	if Z == 1 {
		goto aI
	}
	bx = 24961
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bw + bx
	dH = m.G24
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, bw+48057, b+16)
	a = m.M
	K = aB
	F = d
	L = bv
	N = k
	O = j
	goto e
aI:
	bx = 95378
	goto aJ
aE:
	ac = m.T0[aE].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if ac == 0 {
		cK = 1
		goto C
	}
	dL = m.T0[aE].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	dM = Fn6684(m, dL, 2)
	a = m.M
	if !(0 <= dM) {
		P = B
		Q = ac
		G = c
		R = c
		S = 548
		T = k
		U = j
		V = e
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		h = ac
		n = B
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		h = ac
		n = B
		goto g
	}
	bI = e
	bJ = ac
	bK = B
	goto H
az:
	dU = m.Env.PyObject_GetAttr(m, h, bR)
	a = m.M
	C = dU
	goto aA
aB:
	I = m.Env.PyObject_Repr(m, C)
	a = m.M
	if I == 0 {
		aQ = C
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	dV = m.G5
	if I != dV {
		l = I
		goto aK
	}
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[142])))
	l = dX
aK:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bV + 1
aL:
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		goto L
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bX
	if bX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	bY = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	d0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b0 = 25
	b1 = 31
	b2 = 2
	b3 = 7
	o = Fn6688(m, b+132, 3, d0+d1+1, bZ<<(uint(b0)%32)>>(uint(b1)%32)+int32(uint32(bZ)>>(uint(b2)%32))&b3|(bY<<(uint(b0)%32)>>(uint(b1)%32)+int32(uint32(bY)>>(uint(b2)%32))&b3))
	a = m.M
	if o == 0 {
		aQ = l
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b4 {
		goto M
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b5
	if b5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b6 {
		goto N
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b7
	if b7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if b8 <= ap {
		goto O
	}
	if ap <= b8>>1 {
		goto O
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b9 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b9 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ap + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(d2+ap<<2))) = o
aN:
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		goto P
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	cc = bm + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cc < d4 {
		j = h
		k = n
		az = az + 4
		bm = cc
		goto at
	}
	goto aC
O:
	d3 = m.Env.PyList_Append(m, i, o)
	a = m.M
	if d3 != -1 {
		goto aN
	}
	aR = o
	aS = 549
	goto n
an:
	d9 = m.Env.PyObject_GetAttr(m, g, ce)
	a = m.M
	p = d9
	goto ao
ap:
	ea = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[144])))
	eb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if ch == 0 {
		goto aO
	}
	ec = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, p, cg)
	a = m.M
	D = ec
aP:
	if D == 0 {
		aL = p
		goto r
	}
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto Q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	ee = m.G1
	ck = 0
	aq = m.Env.PyObject_Str(m, D)
	a = m.M
	if aq == ck {
		goto R
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[140])))
	eg = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eh = m.G20
	if eg == eh {
		f = aq
		goto aQ
	}
	cl = Fn6687(m, aq, ef)
	a = m.M
	if cl == 0 {
		goto R
	}
	f = cl
aQ:
	cm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cm {
		goto S
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cn
	if cn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	co = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[145])))
	aH = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[146])))
	ej = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, ei, aH, ej)
	a = m.M
	if ad == 0 {
		goto aR
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		E = ad
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cp + 1
	E = ad
T:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = 550
	J = Fn6570(m, E, b+116, -2147483647)
	a = m.M
	if J == aI {
		aM = E
		aN = aI
		aO = f
		aP = aJ
		goto U
	}
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cs {
		goto V
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ct
	if ct != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
V:
	en = m.G1
	cu = 0
	ar = m.Env.PyObject_Str(m, J)
	a = m.M
	if ar == cu {
		goto W
	}
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[140])))
	ep = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eq = m.G20
	if ep == eq {
		u = ar
		goto aS
	}
	cv = Fn6687(m, ar, eo)
	a = m.M
	if cv == 0 {
		goto W
	}
	u = cv
aS:
	cw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cw {
		goto X
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cx
	if cx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
X:
	aK = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = er
	es = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = es
	et = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	cy = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	eu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cA = 25
	cB = 31
	cC = 2
	cD = 7
	as = Fn6688(m, b+112, 5, eu+ev+4, cz<<(uint(cA)%32)>>(uint(cB)%32)+int32(uint32(cz)>>(uint(cC)%32))&cD|(cy<<(uint(cA)%32)>>(uint(cB)%32)+int32(uint32(cy)>>(uint(cC)%32))&cD))
	a = m.M
	if as != 0 {
		goto aT
	}
	aM = u
	aN = 0
	aO = f
	aP = aJ
U:
	aT = aM
	aU = aN
	aV = aO
	aW = s
	aX = t
	aY = aP
	aZ = 0
	goto m
aO:
	ed = m.Env.PyObject_GetAttr(m, p, cg)
	a = m.M
	D = ed
	goto aP
r:
	cI = 0
	aM = cI
	aN = cI
	aO = aL
	aP = 550
	goto U
R:
	at = D
	cT = 0
	cU = c
	cV = 550
	cW = t
	cX = s
	cY = ck
	goto ai
aR:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto aU
	}
	ek = m.G15
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, cq, el)
	a = m.M
	if em == 0 {
		aL = f
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	cr = Fn6571(m, aH)
	a = m.M
	if cr == 0 {
		aL = f
		goto r
	}
	E = cr
	goto T
W:
	aT = 0
	aU = J
	aV = f
	aW = s
	aX = t
	aY = aJ
	aZ = cu
	goto m
aT:
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cE {
		goto Y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cF
	if cF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cG {
		v = as
		w = s
		x = t
		y = c
		goto d
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cH
	if cH != 0 {
		v = as
		w = s
		x = t
		y = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	v = as
	w = s
	x = t
	y = c
	goto d
ar:
	cO = 95378
	goto as
}
func Fn7281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, cH, b, cI, an, ao, aJ, ap, cJ, cK, q, ac, cL, cM, cN, ad int32
	var aK, H, aL, ae, aM, cO, aN, aO, I, cP, af, cQ, cR, cS, aP, aQ int32
	var cT, aR, aS, aT, aU, aV, aW, d, aX, J, cU, cV, cW, cX, aq, cY int32
	var ar, aY, aZ, cZ, as, c0, K, a0, a1, c1, c2, c3, a2, i, at, L int32
	var c4, c5, c6, c7, N, c8, c9, au, av, a3, a4, a5, a6, O, a7, x int32
	var a8, a9, g, ba, bb, bc, bd, be, bf, bg, da, aw, db, P, bh, bi int32
	var dc, dd, de, bj, j, ag, Q, df, dg, dh, di, R, dj, dk, ax, ay int32
	var bk, bl, bm, bn, S, bo, y, bp, bq, c, br, bs, bt, bu, bv, bw int32
	var bx, by, z, bz, az, dl, dm, e, bA, bB, bC, dn, do, dp, dq, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, r, bM, A, bN, aA, dr, ds, f int32
	var bO, bP, bQ, dt, du, dv, dw, bR, bS, s, bT, B, bU, aB, dx, dy int32
	var l, bV, bW, aC, aD, T, ah, h, dz, dA, U, V, bX, bY, aE, aF int32
	var bZ, b0, n, t, ai, aj, b1, W, b2, b3, b4, b5, b6, b7, b8, dB int32
	var dC, X, Y, b9, ca, aG, aH, cb, cc, ak, o, u, al, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, C, D, E, cn, co, cp, cq, cr, cs int32
	var ct, cu, cv, v, w, cw, Z, aa, cx, cy, cz, cA, F, G, cB, k int32
	var p, cC, cD, am, cE, cF, ab int32
	var dD, cG int64
	_, _, _ = cN, cP, cS
	aI = 0
	cH = m.G0
	b = cH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	cI = m.G1
	dD = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dD
	if l3 == aI {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto c
	}
	if an == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 22468
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 95378
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, af+94797, b)
	a = m.M
c:
	aW = m.G1
	Fn7008(m, aW+22411, 583, aW+4278)
	a = m.M
	ab = 0
f:
	m.G0 = b + 64
	return ab
d:
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cC {
		goto u
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cD
	if cD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am == 0 {
		ab = k
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cE {
		ab = k
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cF
	if cF != 0 {
		ab = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	ab = k
	goto f
e:
	cB = m.G1
	Fn7008(m, cB+22411, F, cB+4278)
	a = m.M
	k = 0
	p = G
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aX {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aX + 1
aa:
	J = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[153])))
	cV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[154])))
	cW = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[155])))
	cX = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[156])))
	aq = Fn6999(m, J+745780, 0, cU, d, cV, cW, cX)
	a = m.M
	if aq != 0 {
		goto ab
	}
	F = 599
	G = d
	goto e
w:
	cT = *(*int32)(unsafe.Add(a, uint32(ae)+152))
	aR = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, ae, 0)
	a = m.M
	if aR != 0 {
		d = aR
		goto v
	}
	aS = 583
	aT = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
		F = aS
		G = aT
		goto e
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU + 1
	F = aS
	G = aV
	goto e
ac:
	if q == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
h:
	aL = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[151])))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[152])))
	if aM < 1 {
		goto w
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if cO != 16 {
		goto w
	}
	aN = m.G1
	aO = aM + -1
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[152]))) = aO
	I = *(*int32)(unsafe.Add(a, uint32(aN+889188+aO<<2)+3832))
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = cG
	*(*int64)(unsafe.Add(a, uint32(I))) = cG
	cP = m.Env.PyObject_Init(m, I, ae)
	a = m.M
	m.Env.PyObject_GC_Track(m, I)
	a = m.M
	d = I
	goto v
s:
	if l2 != 1 {
		goto Z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	H = ad
	goto h
t:
	ap = 0
	cJ = m.G1
	cK = Fn7196(m, l3, l1+l2<<2, b+56, ap, b+52, l2, an, cJ+22468, ap)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cK < ap {
		goto ac
	}
	if l2 != 0 {
		H = q
		goto h
	}
	if q != 0 {
		H = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 22468
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 95378
	cL = m.G10
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, ac+94797, b+32)
	a = m.M
	goto c
Y:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aJ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aJ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	goto t
ab:
	cY = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(aq)+64)) = ar
	aY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aY {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aY + 1
af:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aq
	aZ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[155])))
	as = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[158])))
	c0 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, as, c0)
	a = m.M
	if K == 0 {
		goto ag
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		i = K
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	i = K
x:
	at = 0
	L = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[159])))
	c5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[154])))
	c6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[155])))
	c7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[160])))
	N = Fn6999(m, L+745796, at, c4, d, c5, c6, c7)
	a = m.M
	if N == at {
		goto ah
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c9 = m.G21
	if c8 == c9 {
		goto ai
	}
	O = i
	a7 = b + 60
	x = at
	a8 = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	a9 = 0
	g = Fn7000(m, O, a7, a8, a9)
	a = m.M
	if x == a9 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bd
	if bd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < be {
		goto z
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bf
	if bf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	if g != 0 {
		goto ak
	}
	F = 606
	G = d
	goto e
ag:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto A
	}
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, a1, c2)
	a = m.M
	if c3 != 0 {
		goto al
	}
	F = 606
	G = d
	goto e
A:
	a2 = Fn7015(m, as)
	a = m.M
	if a2 != 0 {
		i = a2
		goto x
	}
	F = 606
	G = d
	goto e
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
B:
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cx {
		goto C
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cy
	if cy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if aa == 0 {
		k = Z
		p = d
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cz {
		k = Z
		p = d
		goto d
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA
	if cA != 0 {
		k = Z
		p = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	k = Z
	p = d
	goto d
b:
	cw = m.G1
	Fn7008(m, cw+22411, w, cw+4278)
	a = m.M
	Z = 0
	aa = v
	goto B
g:
	v = 0
	w = 614
	goto b
D:
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	v = cu
	w = cv
	goto b
j:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto E
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if E == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if C == 0 {
		v = c
		w = D
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cr {
		v = c
		w = D
		goto b
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cs
	if cs != 0 {
		v = c
		w = D
		goto b
	}
	ct = C
	cu = c
	cv = D
	goto D
F:
	C = cl
	D = cm
	E = g
	goto j
a:
	dz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dA = m.G21
	if dz == dA {
		goto am
	}
	n = 0
	t = g
	ai = b + 60
	aj = -2147483647
l:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	b1 = 0
	W = Fn7000(m, t, ai, aj, b1)
	a = m.M
	if n == b1 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b2 {
		goto m
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b3
	if b3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		goto G
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	if b5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b6 {
		goto H
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b7
	if b7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	if W != 0 {
		goto an
	}
	b8 = 0
	C = b8
	D = 619
	E = b8
	goto j
n:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	h = ah
	goto a
ao:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		h = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = T + 1
	if T == 1073741823 {
		h = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		h = l
		goto a
	}
	ah = l
	goto n
ap:
	if 1073741823 < s {
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
	if s == 1073741823 {
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s == 0 {
		ah = f
		goto n
	}
	h = f
	goto a
o:
	C = aC
	D = aD
	E = g
	goto j
I:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if bL != 0 {
		goto aq
	}
	if 1073741823 < r {
		goto J
	}
	bM = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bN {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bN + 1
ar:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	f = m.Env.PyObject_VectorcallMethod(m, ds, b+56, int32(-2147483647), aA)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bO {
		goto K
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bP
	if bP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	bQ = 621
	if f == 0 {
		aC = aA
		aD = bQ
		goto o
	}
	dt = m.G12
	if f == dt {
		goto L
	}
	du = m.G11
	if f == du {
		goto L
	}
	dv = m.G5
	if f != dv {
		goto as
	}
L:
	dw = m.G12
	bS = base.B2i32(f == dw)
at:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if bS != 0 {
		goto ap
	}
	if 1073741823 < s {
		goto M
	}
	bT = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bU + 1
au:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	l = m.Env.PyObject_VectorcallMethod(m, dy, b+56, int32(-2147483647), aB)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	if l != 0 {
		goto ao
	}
	aC = aB
	aD = 622
	goto o
av:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	bJ = 0
	bK = 614
	if bI != 0 {
		v = bJ
		w = bK
		goto b
	}
	ct = j
	cu = bJ
	cv = bK
	goto D
ah:
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto O
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	bG = m.G1
	Fn7008(m, bG+22411, 606, bG+4278)
	a = m.M
	k = 0
	p = d
	goto d
ai:
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a3 + 1
aw:
	a4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a4 + 1
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto P
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	O = au
	a7 = b + 56
	x = av
	a8 = 2
	goto aj
ak:
	bg = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[155])))
	aw = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[158])))
	db = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, da, aw, db)
	a = m.M
	if P == 0 {
		goto ay
	}
	bh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bh {
		j = P
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bh + 1
	j = P
Q:
	ag = 0
	Q = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[161])))
	dg = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[154])))
	dh = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[155])))
	di = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[162])))
	R = Fn6999(m, Q+745812, ag, df, ag, dg, dh, di)
	a = m.M
	if R == ag {
		goto av
	}
	dj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dk = m.G21
	if dj == dk {
		goto az
	}
	S = j
	bo = b + 60
	y = ag
	bp = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	bq = 0
	c = Fn7000(m, S, bo, bp, bq)
	a = m.M
	if y == bq {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	bt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	bv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bv {
		goto S
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bw
	if bw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
S:
	if c == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bx + 1
aB:
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = by + 1
aC:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bz + 1
aD:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	e = m.Env.PyObject_VectorcallMethod(m, dm, b+56, int32(-2147483647), az)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bA {
		goto T
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bB
	if bB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	bC = 620
	if e == 0 {
		aC = az
		aD = bC
		goto o
	}
	dn = m.G12
	if e == dn {
		goto U
	}
	do = m.G11
	if e == do {
		goto U
	}
	dp = m.G5
	if e != dp {
		goto aE
	}
U:
	dq = m.G12
	bL = base.B2i32(e == dq)
	goto I
ay:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aF
	}
	dc = m.G15
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, bi, dd)
	a = m.M
	if de == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bj = Fn7015(m, aw)
	a = m.M
	if bj == 0 {
		goto g
	}
	j = bj
	goto Q
az:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bk {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bk + 1
aG:
	bl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bl {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bl + 1
aH:
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto V
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	S = ax
	bo = b + 56
	y = ay
	bp = 2
	goto aA
aE:
	bD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bD {
		bL = bD
		goto I
	}
	cl = e
	cm = bC
	goto F
as:
	bR = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bR < 0 {
		cl = f
		cm = bQ
		goto F
	}
	bS = bR
	goto at
aq:
	if 1073741823 < r {
		h = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	if r == 1073741823 {
		h = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r == 0 {
		ah = e
		goto n
	}
	h = e
	goto a
am:
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bX {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bX + 1
aI:
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bY {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bY + 1
aJ:
	aE = 2
	aF = b + 56
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bZ {
		n = V
		t = U
		ai = aF
		aj = aE
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b0
	if b0 != 0 {
		n = V
		t = U
		ai = aF
		aj = aE
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = V
	t = U
	ai = aF
	aj = aE
	goto l
an:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = m.G21
	if dB == dC {
		goto aK
	}
	ak = b + 60
	o = 0
	u = c
	al = -2147483647
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	cd = 0
	ce = Fn7000(m, u, ak, al, cd)
	a = m.M
	if o == cd {
		goto r
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cf {
		goto r
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	if cg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto W
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	if ce != 0 {
		Z = ce
		aa = c
		goto B
	}
	v = c
	w = 618
	goto b
aK:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b9 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b9 + 1
aL:
	ca = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ca {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ca + 1
aM:
	aG = 2
	aH = b + 56
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		ak = aH
		o = Y
		u = X
		al = aG
		goto q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		ak = aH
		o = Y
		u = X
		al = aG
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ak = aH
	o = Y
	u = X
	al = aG
	goto q
}
func Fn7432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, dx, b, dy, aM, aN, bt, dz, bu, dA, t, X, dB, dC, dD, Y int32
	var bv, d, aO, C, dE, dF, dG, dH, Z, bw, aa, dI, dJ, dK, bx, by int32
	var c, D, ab, dL, dM, q, bz, dN, dO, E, dP, dQ, dR, dS, F, dT int32
	var dU, bA, bB, dV, dW, dX, dY, dZ, f, bC, bD, bE, d0, d1, bF, bG int32
	var bH, ac, d2, bI, d3, aP, ad, ae, af, bJ, ag, g, G, bK, i, u int32
	var j, d4, d5, bL, d6, aQ, bM, aR, bN, bO, aS, aT, bP, bQ, d7, d8 int32
	var d9, bR, bS, bT, bU, bV, bW, bX, ea, bY, eb, bZ, ec, ed, k, ee int32
	var ef, eg, eh, b0, b1, ah, b2, b3, b4, b5, b6, ei, ej, aU, b7, b8 int32
	var l, ek, aV, b9, el, em, ca, cb, ai, cc, en, eo, aj, cd, ce, cf int32
	var cg, ep, eq, ak, ch, ci, cj, ck, cl, e, cm, cn, er, es, co, cp int32
	var al, cq, et, cr, aW, cs, ct, H, eu, ev, ew, ex, aX, cu, cv, ey int32
	var ez, eA, am, cw, aY, cx, cy, cz, aZ, I, J, cA, cB, h, cC, cD int32
	var eB, a0, v, K, cE, eC, eD, cF, cG, cH, cI, cJ, n, r, cK, cL int32
	var cM, cN, cO, a1, o, cP, cQ, cR, eE, a2, eF, a3, cS, cT, an, a4 int32
	var cU, cV, cW, eG, cX, cY, eH, eI, eJ, cZ, c0, c1, ao, c2, ap, aq int32
	var ar, as, L, a5, a6, a7, a8, a9, c3, c4, c5, c6, N, c7, c8, c9 int32
	var da, db, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, at, au, av, aw, ax, ay, az, aA, dc, dd, O, P int32
	var Q, R, S, T, U, aB, aC, aD, aE, aF, aG, aH, de, df, w, aI int32
	var x, aJ, y, z, dg, dh, di, dj, dk, dl, dm, dn, do, aK, dp, A int32
	var B, dq, dr, ds, dt, s, p, aL, du, dv, dw, V, W int32
	var eK int64
	_, _, _, _, _ = dD, dK, ex, eA, eJ
	bs = 0
	dx = m.G0
	b = dx - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bs
	dy = m.G1
	eK = *(*int64)(unsafe.Add(a, uint32(dy)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eK
	if l3 == bs {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto a
	}
	if aM == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa + 16901
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa + 95378
	dI = m.G10
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, aa+94797, b+64)
	a = m.M
a:
	dw = m.G1
	Fn7375(m, dw+16864, 105, dw+1612)
	a = m.M
	V = 0
	W = b
d:
	m.G0 = W + 128
	return V
b:
	aL = *(*int32)(unsafe.Add(a, uint32(p)+116))
	if aL == 0 {
		V = s
		W = p
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < du {
		V = s
		W = p
		goto d
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dv
	if dv != 0 {
		V = s
		W = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	V = s
	W = p
	goto d
ac:
	c = m.Env.PyList_New(m, int32(0))
	a = m.M
	if c != 0 {
		goto ad
	}
	aK = 113
i:
	dp = m.G1
	Fn7375(m, dp+16864, aK, dp+1612)
	a = m.M
	A = c
	B = 0
A:
	dq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dq {
		goto B
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dr
	if dr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	if A == 0 {
		s = B
		p = b
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ds {
		s = B
		p = b
		goto b
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dt
	if dt != 0 {
		s = B
		p = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = B
	p = b
	goto b
ae:
	if t == 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
j:
	aO = 0
	C = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[167])))
	dF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[168])))
	dG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[169])))
	dH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[170])))
	Z = Fn7369(m, C+747424, aO, dE, aO, dF, dG, dH)
	a = m.M
	if Z != 0 {
		goto ac
	}
	bw = m.G1
	Fn7375(m, bw+16864, 106, bw+1612)
	a = m.M
	s = aO
	p = b
	goto b
y:
	if l2 != 1 {
		goto ab
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bv {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bv + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	d = Y
	goto j
z:
	dz = m.G1
	bu = 0
	dA = Fn7421(m, l3, l1+l2<<2, b+120, b+116, l2, aM, dz+16901, bu)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dA < bu {
		goto ae
	}
	if l2 != 0 {
		d = t
		goto j
	}
	if t != 0 {
		d = t
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X + 16901
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X + 95378
	dB = m.G10
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, X+94797, b+96)
	a = m.M
	goto a
aa:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bt {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bt + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aN
	goto z
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	ab = 113
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[171])))
	q = Fn7372(m, dM, b+124, -2147483647)
	a = m.M
	if q != 0 {
		goto ah
	}
	bi = c
	bj = D
	bk = ab
	bl = 0
C:
	bm = bi
	bn = 0
	bo = bj
	bp = bk
	bq = bl
D:
	br = 0
	at = bm
	au = bn
	av = bo
	aw = br
	ax = bp
	ay = bq
	az = br
	aA = br
ai:
	dc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dc {
		O = au
		P = av
		Q = aw
		R = ax
		S = ay
		T = az
		U = aA
		goto k
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dd
	if dd != 0 {
		O = au
		P = av
		Q = aw
		R = ax
		S = ay
		T = az
		U = aA
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	O = au
	P = av
	Q = aw
	R = ax
	S = ay
	T = az
	U = aA
k:
	if S == 0 {
		w = O
		aI = P
		x = Q
		aJ = R
		y = T
		z = U
		goto l
	}
	aB = O
	aC = P
	aD = Q
	aE = R
	aF = S
	aG = T
	aH = U
aj:
	de = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < de {
		w = aB
		aI = aC
		x = aD
		aJ = aE
		y = aG
		z = aH
		goto l
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = df
	if df != 0 {
		w = aB
		aI = aC
		x = aD
		aJ = aE
		y = aG
		z = aH
		goto l
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	w = aB
	aI = aC
	x = aD
	aJ = aE
	y = aG
	z = aH
l:
	if w == 0 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dg {
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dh
	if dh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if y == 0 {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < di {
		goto n
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dj
	if dj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	if x == 0 {
		goto o
	}
	dk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dk {
		goto o
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dl
	if dl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if z == 0 {
		goto p
	}
	dm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dm {
		goto p
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dn
	if dn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	do = m.G1
	Fn7375(m, do+16864, aJ, do+1612)
	a = m.M
	A = aI
	B = 0
	goto A
ah:
	bz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dN = m.G9
	dO = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[172])))
	if bz == dN {
		goto ak
	}
	dP = m.G32
	if bz != dP {
		goto al
	}
ak:
	dQ = m.Env.PyDict_GetItemRef(m, q, E, b+120)
	a = m.M
	if dQ != 0 {
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+87)))
	if dS&4 == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	F = m.Env.PyTuple_Pack(m, int32(1), b+48)
	a = m.M
	if F == 0 {
		goto c
	}
	dT = m.G46
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	m.Env.PyErr_SetObject(m, dU, F)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	f = dV
E:
	if f != 0 {
		goto an
	}
	bi = c
	bj = D
	bk = ab
	bl = q
	goto C
al:
	dZ = m.Env.PyObject_GetItem(m, q, E)
	a = m.M
	f = dZ
	goto E
c:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	f = dY
	goto E
am:
	dW = m.G46
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	m.Env.PyErr_SetObject(m, dX, E)
	a = m.M
	goto c
an:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto F
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d0 = m.G30
	if bE == d0 {
		goto ao
	}
	d1 = m.G31
	if bE != d1 {
		goto ap
	}
ao:
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if bF <= 1073741823 {
		goto aq
	}
	ag = 0
	g = f
	G = 0
q:
	bK = 0
	i = bK
	u = ag
	j = bK
ar:
	if G != 0 {
		goto as
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d5 = m.G30
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d4 != d5 {
		goto at
	}
	if bL <= u {
		goto e
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(d6+u<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if bM < 1073741824 {
		bO = bM
		aS = aQ
		goto G
	}
	aT = aQ
H:
	e = aT
	cm = u + 1
au:
	cn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	er = m.G31
	if cn == er {
		goto av
	}
	es = m.G30
	if cn != es {
		goto aw
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if co != 2 {
		H = co
		goto I
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cq {
		cr = cp
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cq + 1
	et = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cr = et
ax:
	aW = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if cs <= 1073741823 {
		cy = al
		cz = cs
		aZ = aW
		goto J
	}
	I = al
	J = aW
K:
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		n = I
		r = J
		goto f
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB == 0 {
		cH = I
		cI = e
		cJ = J
		goto L
	}
	n = I
	r = J
f:
	if i == 0 {
		goto r
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		goto r
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto s
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	cO = 0
	a1 = Fn7435(m, r)
	a = m.M
	if a1 != 0 {
		goto ay
	}
	cP = 0
az:
	cQ = 0
	L = n
	a5 = cP
	a6 = cQ
	a7 = r
	a8 = cQ
	a9 = cO
M:
	c3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c3 {
		goto N
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c4
	if c4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	c5 = a5
	c6 = a6
	N = a7
	c7 = a8
	c8 = a9
aA:
	c9 = 0
	if N == c9 {
		goto t
	}
	da = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < da {
		goto t
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = db
	if db != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	ba = c
	bb = c5
	bc = c9
	bd = c6
	be = 113
	bf = g
	bg = c7
	bh = c8
aB:
	if ba == 0 {
		O = bb
		P = bc
		Q = bd
		R = be
		S = bf
		T = bg
		U = bh
		goto k
	}
	at = ba
	au = bb
	av = bc
	aw = bd
	ax = be
	ay = bf
	az = bg
	aA = bh
	goto ai
O:
	if 1073741823 < aP {
		ag = ad
		g = ae
		G = af
		goto q
	}
	bJ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ != 0 {
		ag = ad
		g = ae
		G = af
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ag = ad
	g = ae
	G = af
	goto q
ap:
	ac = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if ac != 0 {
		goto aC
	}
	bm = c
	bn = f
	bo = D
	bp = ab
	bq = 0
	goto D
aq:
	bG = bF + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	bH = 0
	aP = bG
	ad = bH
	ae = f
	af = bH
	goto O
aC:
	d2 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(d2)+112))
	if bI == 0 {
		bm = c
		bn = f
		bo = D
		bp = ab
		bq = ac
		goto D
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = d3
	ad = -1
	ae = ac
	af = bI
	goto O
u:
	if i == 0 {
		c5 = ap
		c6 = aq
		N = j
		c7 = ar
		c8 = as
		goto aA
	}
	L = i
	a5 = ap
	a6 = aq
	a7 = j
	a8 = ar
	a9 = as
	goto M
g:
	c2 = 0
	ap = e
	aq = c2
	ar = ao
	as = c2
	goto u
P:
	c1 = 0
	ap = c1
	aq = cZ
	ar = c0
	as = c1
	goto u
aD:
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cV {
		goto Q
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cW
	if cW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	eG = Fn7436(m)
	a = m.M
	if eG != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cU
	cX = m.G1
	if v != 0 {
		goto aF
	}
	cY = 24961
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cX + cY
	eH = m.G24
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, cX+48057, b+32)
	a = m.M
aE:
	cZ = 0
	c0 = v
	goto P
e:
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	if i == 0 {
		goto v
	}
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		goto v
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bV
	if bV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if j == 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	ea = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[173])))
	eb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if bZ == 0 {
		goto aH
	}
	ec = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, d, bY)
	a = m.M
	k = ec
aI:
	if k != 0 {
		goto aJ
	}
	aK = 114
	goto i
as:
	bP = m.T0[G].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if bP != 0 {
		e = bP
		cm = u
		goto au
	}
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto e
	}
	d7 = m.G25
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = Fn7433(m, bQ, d8)
	a = m.M
	if d9 != 0 {
		goto aK
	}
	bR = 0
	cZ = bR
	c0 = bR
	goto P
G:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bO + 1
	aT = aS
	goto H
at:
	if bL <= u {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+16+u<<2)))
	bN = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bN {
		aT = aR
		goto H
	}
	bO = bN
	aS = aR
	goto G
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
aH:
	ed = m.Env.PyObject_GetAttr(m, d, bY)
	a = m.M
	k = ed
	goto aI
aJ:
	ee = m.G12
	if k == ee {
		goto S
	}
	ef = m.G11
	if k == ef {
		goto S
	}
	eg = m.G5
	if k != eg {
		goto aL
	}
S:
	eh = m.G12
	b2 = base.B2i32(k == eh)
aM:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b3 {
		goto T
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b4
	if b4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	if b2 == 0 {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 + 1
aN:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b6
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	aU = m.Env.PyObject_VectorcallMethod(m, ej, b+120, int32(-2147483647), b6)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if aU != 0 {
		goto aO
	}
	aK = 115
	goto i
aL:
	b0 = 0
	b1 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if b0 <= b1 {
		b2 = b1
		goto aM
	}
	ah = 0
	ba = k
	bb = ah
	bc = c
	bd = ah
	be = 114
	bf = ah
	bg = b0
	bh = ah
	goto aB
h:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cl + 1
aP:
	A = c
	B = c
	goto A
aO:
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l == 0 {
		bi = aU
		bj = c
		bk = 115
		bl = 0
		goto C
	}
	ek = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[175])))
	b9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b9 {
		ca = aV
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = b9 + 1
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[175])))
	ca = em
aQ:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cb <= ai {
		goto V
	}
	if ai <= cb>>1 {
		goto V
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cc {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cc + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai + 1
	en = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(en+ai<<2))) = l
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cd {
		goto W
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	if ce != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cf + 1
aT:
	cg = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	ak = m.Env.PyObject_VectorcallMethod(m, eq, b+120, int32(-2147483646), int32(0))
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ch {
		goto X
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ci
	if ci != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	if ak != 0 {
		goto aU
	}
	aK = 116
	goto i
V:
	eo = m.Env.PyList_Append(m, c, l)
	a = m.M
	if eo != -1 {
		goto aS
	}
	aj = 0
	aB = aj
	aC = c
	aD = aj
	aE = 115
	aF = l
	aG = aj
	aH = aj
	goto aj
aU:
	cj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cj {
		goto h
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ck
	if ck != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto h
Y:
	goto aD
L:
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	n = cH
	r = cJ
	goto f
aw:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto aV
	}
	ao = 0
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cz + 1
	I = cy
	J = aZ
	goto K
aW:
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cw {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cw + 1
aX:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741824 <= cx {
		I = am
		J = aY
		goto K
	}
	cy = am
	cz = cx
	aZ = aY
	goto J
I:
	if H < 3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eu = m.G1
	ev = m.G24
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, eu+94881, b)
	a = m.M
	ao = 0
	goto g
av:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ct == 2 {
		goto aW
	}
	H = ct
	goto I
aY:
	aX = 0
	if H < aX {
		ao = aX
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	cu = m.G1
	if H != 0 {
		goto aZ
	}
	cv = 24961
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cu + cv
	ey = m.G24
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, cu+48057, b+16)
	a = m.M
	ao = aX
	goto g
aZ:
	cv = 95378
	goto a0
aV:
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto Z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cD
	if cD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	eB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(eB)+112))
	v = m.T0[a0].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if v == 0 {
		cU = 0
		goto Y
	}
	K = m.T0[a0].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if K == 0 {
		cU = 1
		goto Y
	}
	cE = 0
	eC = m.T0[a0].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	eD = Fn7434(m, eC)
	a = m.M
	if !(cE <= eD) {
		ap = cE
		aq = K
		ar = v
		as = h
		goto u
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		n = v
		r = K
		goto f
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		n = v
		r = K
		goto f
	}
	cH = v
	cI = h
	cJ = K
	goto L
a1:
	cR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cR {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cR + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = n
	eE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eE <= a2 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a2 + 1
	eF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eF+a2<<2))) = o
	an = 0
x:
	a4 = 0
	if an == a4 {
		i = n
		u = cm
		j = r
		goto ar
	}
	L = n
	a5 = a4
	a6 = o
	a7 = r
	a8 = a4
	a9 = cO
	goto M
ay:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o != 0 {
		goto a1
	}
	cP = a1
	goto az
a3:
	a3 = m.Env.PyList_Append(m, c, o)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cS {
		an = a3
		goto x
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cT
	if cT != 0 {
		an = a3
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	an = a3
	goto x
aF:
	cY = 95378
	goto aG
}
func Fn8827(m *base.Module) int32 {
	a := m.M
	var aD, b, O, c, s, aE, aF, aG, aH, aI, aJ, aK, P, t, aL, aM int32
	var aN, aO, aP, aQ, aR, Q, w, aS, aT, aU, aV, aW, aX, R, C, aY int32
	var aZ, a0, a1, a2, S, T, J, a3, a4, a5, a6, U, x, a7, a8, a9 int32
	var ba, bb, bc, V, D, bd, be, bf, bg, bh, W, e, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, X, n, bw, bx, by, bz int32
	var bA, bB, bC, bD, Y, i, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var Z, j, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, aa, f, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, ab, d, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, ac, E, cp, cq, cr int32
	var cs, ct, ad, o, cu, cv, cw, cx, cy, cz, cA, cB, ae, u, cC, cD int32
	var cE, cF, cG, cH, cI, af, y, cJ, cK, cL, cM, cN, cO, ag, F, cP int32
	var cQ, cR, cS, cT, ah, G, cU, cV, cW, cX, cY, ai, p, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, aj, q, c7, c8, c9, da, db, dc, dd, de, ak int32
	var g, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, al, r int32
	var ds, dt, du, dv, dw, dx, dy, dz, am, l, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, an, H, dJ, dK, dL, dM, dN, ao, h, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, ap, z, d0, d1, d2, d3, d4, d5 int32
	var aq, A, d6, d7, d8, d9, ea, eb, ar, as, K, ec, ed, ee, ef, at int32
	var v, eg, eh, ei, ej, ek, el, em, au, B, en, eo, ep, eq, er, es int32
	var av, k, et, aw, eu, ev, ew, ex, ey, ez, eA, eB, ax, ay, az, L int32
	var aA, N, aB, aC, I int32
	var eC, eD int64
	aD = m.G0
	b = aD - 176
	m.G0 = b
	O = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		I = O
		goto b
	}
	s = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[182])))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[183])))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[184])))
	P = Fn8850(m, b+124, b+128, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[185]))) = P
	if P == 0 {
		goto a
	}
	t = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[182])))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[190])))
	aR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[191])))
	Q = Fn8850(m, b+120, b+128, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[192]))) = Q
	if Q == 0 {
		goto a
	}
	w = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[182])))
	aW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[196])))
	aX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[197])))
	R = Fn8850(m, b+116, b+128, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[198]))) = R
	if R == 0 {
		goto a
	}
	C = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[182])))
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[201])))
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[202])))
	S = Fn8850(m, b+112, b+128, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[203]))) = S
	if S == 0 {
		goto a
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	J = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[182])))
	a5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[205])))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[206])))
	U = Fn8850(m, b+108, b+128, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[207]))) = U
	if U == T {
		goto a
	}
	x = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[182])))
	bb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[211])))
	bc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[212])))
	V = Fn8850(m, b+104, b+128, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[213]))) = V
	if V == 0 {
		goto a
	}
	D = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[182])))
	bg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[205])))
	bh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[216])))
	W = Fn8850(m, b+100, b+128, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[217]))) = W
	if W == 0 {
		goto a
	}
	e = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[226])))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[227])))
	X = Fn8850(m, b+96, b+128, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228]))) = X
	if X == 0 {
		goto a
	}
	n = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182])))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[233])))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[234])))
	Y = Fn8850(m, b+92, b+128, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[235]))) = Y
	if Y == 0 {
		goto a
	}
	i = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[240])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[241])))
	Z = Fn8850(m, b+88, b+128, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[242]))) = Z
	if Z == 0 {
		goto a
	}
	j = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[247])))
	bX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[248])))
	aa = Fn8850(m, b+84, b+128, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[249]))) = aa
	if aa == 0 {
		goto a
	}
	f = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b3
	eC = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eC
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[259])))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[260])))
	ab = Fn8850(m, b+80, b+128, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[261]))) = ab
	if ab == 0 {
		goto a
	}
	d = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	eD = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_rotl(eD, int64(32))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[270])))
	co = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[271])))
	ac = Fn8850(m, b+76, b+128, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[272]))) = ac
	if ac == 0 {
		goto a
	}
	E = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[182])))
	cs = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[274])))
	ct = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[275])))
	ad = Fn8850(m, b+72, b+128, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[276]))) = ad
	if ad == 0 {
		goto a
	}
	o = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[182])))
	cA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[281])))
	cB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[282])))
	ae = Fn8850(m, b+68, b+128, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[283]))) = ae
	if ae == 0 {
		goto a
	}
	u = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[182])))
	cH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[285])))
	cI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[286])))
	af = Fn8850(m, b+64, b+128, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[287]))) = af
	if af == 0 {
		goto a
	}
	y = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[182])))
	cN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[290])))
	cO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[291])))
	ag = Fn8850(m, b+60, b+128, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[292]))) = ag
	if ag == 0 {
		goto a
	}
	F = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[182])))
	cS = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[294])))
	cT = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[295])))
	ah = Fn8850(m, b+56, b+128, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[296]))) = ah
	if ah == 0 {
		goto a
	}
	G = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[182])))
	cX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[299])))
	cY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[300])))
	ai = Fn8850(m, b+52, b+128, cW, cX, cY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[301]))) = ai
	if ai == 0 {
		goto a
	}
	p = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[182])))
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[307])))
	c6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[308])))
	aj = Fn8850(m, b+48, b+128, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[309]))) = aj
	if aj == 0 {
		goto a
	}
	q = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = da
	db = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[182])))
	dd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[313])))
	de = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[314])))
	ak = Fn8850(m, b+44, b+128, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[315]))) = ak
	if ak == 0 {
		goto a
	}
	g = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	dq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[321])))
	dr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[322])))
	al = Fn8850(m, b+40, b+128, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[323]))) = al
	if al == 0 {
		goto a
	}
	r = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[182])))
	dy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[325])))
	dz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[326])))
	am = Fn8850(m, b+36, b+128, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[327]))) = am
	if am == 0 {
		goto a
	}
	l = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[182])))
	dH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[331])))
	dI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[332])))
	an = Fn8850(m, b+32, b+128, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[333]))) = an
	if an == 0 {
		goto a
	}
	H = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[182])))
	dM = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[336])))
	dN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[337])))
	ao = Fn8850(m, b+28, b+128, dL, dM, dN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[338]))) = ao
	if ao == 0 {
		goto a
	}
	h = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	dX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[343])))
	dY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[344])))
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dZ
	ap = Fn8850(m, b+24, b+128, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[346]))) = ap
	if ap == 0 {
		goto a
	}
	z = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[182])))
	d4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[348])))
	d5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[349])))
	aq = Fn8850(m, b+20, b+128, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[350]))) = aq
	if aq == 0 {
		goto a
	}
	A = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[182])))
	ea = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[211])))
	eb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[353])))
	ar = Fn8850(m, b+16, b+128, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[354]))) = ar
	if ar == 0 {
		goto a
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	K = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[182])))
	ee = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[356])))
	ef = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[357])))
	at = Fn8850(m, b+12, b+128, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[358]))) = at
	if at == as {
		goto a
	}
	v = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[182])))
	el = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[363])))
	em = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[364])))
	au = Fn8850(m, b+8, b+128, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[365]))) = au
	if au == 0 {
		goto a
	}
	B = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[182])))
	er = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[363])))
	es = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[367])))
	av = Fn8850(m, b+4, b+128, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[368]))) = av
	if av == 0 {
		goto a
	}
	k = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = et
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aw
	eu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182])))
	eA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[373])))
	eB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[374])))
	ax = Fn8850(m, b, b+128, ez, eA, eB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[375]))) = ax
	if ax == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		I = 0
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	L = 0
	if az == L {
		aC = L
		goto c
	}
	I = L
b:
	m.G0 = b + 176
	return I
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = aC
	goto b
a:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		I = O
		goto b
	}
	N = -1
	aB = aA + N
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		I = N
		goto b
	}
	aC = N
	goto c
}
func Fn8989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cS, b, aW, cT, ai, aX, ax, aY, ay, aZ, cU, cV, az, a0, aA, a1 int32
	var aj, cW, cX, cY, cZ, c0, a2, aB, aC, a3, c1, a4, a5, aD, B, C int32
	var c2, c3, c4, c5, a6, c, a7, p, c6, F, c7, a8, aE, c8, c9, da int32
	var db, a9, l, ba, dc, dd, de, df, dg, aF, bb, bc, bd, be, aG, aH int32
	var dh, di, bf, dj, dk, bg, bh, bi, dl, dm, bj, e, bk, bl, bm, dn int32
	var do, bn, bo, ak, bp, dp, aI, al, bq, dq, br, aJ, bs, bt, G, dr int32
	var ds, dt, du, bu, bv, bw, dv, dw, dx, am, bx, an, by, aK, bz, bA int32
	var bB, aL, bC, H, I, J, bD, bE, k, bF, bG, bH, dy, dz, ao, q int32
	var bI, dA, D, dB, K, dC, dD, bJ, bK, bL, bM, bN, bO, u, j, d int32
	var bP, bQ, dE, L, dF, dG, aM, dH, dI, dJ, dK, bR, bS, n, dL, dM int32
	var dN, dO, dP, aN, bT, bU, bV, bW, dQ, N, dR, dS, aO, dT, dU, dV int32
	var dW, bX, o, dX, dY, dZ, d0, d1, aP, bY, bZ, b0, b1, d2, d3, r int32
	var d4, d5, aQ, aR, b2, b3, b4, b5, O, aS, b6, b7, d6, d7, b8, b9 int32
	var ca, cb, cc, aT, v, s, w, d8, d9, E, ap, P, Q, R, S, T int32
	var cd, ce, cf, cg, aq, aU, aV, ch, ci, ea, eb, ec, ed, ee, U, cj int32
	var ck, cl, cm, cn, V, W, X, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var ar, cx, cy, cz, cA, cB, f, g, h, i, cC, Y, Z, aa, ab, ac int32
	var ad, ae, af, cD, cE, x, y, z, cF, cG, t, A, cH, cI, as, cJ int32
	var cK, at, cL, cM, ag, au, ef, eg, eh, av, cN, cO, aw, cP, cQ, cR int32
	var ah int32
	var ei int64
	_, _, _, _, _ = cY, du, dx, ee, eh
	cS = m.G0
	b = cS - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aW = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cT
	ei = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ei
	if l3 == 0 {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto c
	}
	if ai == 0 {
		goto x
	}
	aX = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto y
	case 2:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 37317
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj + 24961
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, aj+94797, b+48)
	a = m.M
d:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw == 0 {
		goto l
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cP {
		goto l
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cQ
	if cQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
l:
	cR = m.G1
	Fn8838(m, cR+37310, 375, cR+3178)
	a = m.M
	ah = 0
e:
	m.G0 = b + 128
	return ah
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av == 0 {
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cN {
		goto d
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cO
	if cO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au + 37317
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au + 24961
	ef = m.G10
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, au+94797, b+80)
	a = m.M
	goto c
af:
	ag = B + 2
	goto b
ag:
	ag = B + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
ah:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c6 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[378])))
	c7 = m.G5
	if F != c7 {
		goto ai
	}
	a8 = m.G5
	if p == a8 {
		aG = a8
		goto z
	}
m:
	a9 = 376
	l = m.Env.PyObject_RichCompare(m, p, F, int32(2))
	a = m.M
	if l != 0 {
		goto aj
	}
	ba = 0
	f = ba
	g = c
	h = ba
	i = a9
a:
	cC = m.G1
	Fn8838(m, cC+37310, i, cC+3178)
	a = m.M
	Y = 0
	Z = f
	aa = g
	ab = h
n:
	if Z == 0 {
		x = Y
		y = aa
		z = ab
		goto o
	}
	ac = Y
	ad = Z
	ae = aa
	af = ab
A:
	cD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cD {
		x = ac
		y = ae
		z = af
		goto o
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cE
	if cE != 0 {
		x = ac
		y = ae
		z = af
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	x = ac
	y = ae
	z = af
o:
	if z == 0 {
		t = x
		A = y
		goto g
	}
	cF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cF {
		t = x
		A = y
		goto g
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cG
	if cG != 0 {
		t = x
		A = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = x
	A = y
g:
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cH {
		goto B
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cI
	if cI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as == 0 {
		goto p
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cJ {
		goto p
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cK
	if cK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
p:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		ah = t
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cL {
		ah = t
		goto e
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cM
	if cM != 0 {
		ah = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	ah = t
	goto e
C:
	a2 = (2 - l2) & 3
	if a2 == 0 {
		aD = l2
		goto ak
	}
	aB = l2
	aC = b + 104 + l2<<2
	a3 = a2
al:
	c1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if c1 == 0 {
		ag = aB
		goto b
	}
	a4 = aB + 1
	a5 = a3 + -1
	if a5 != 0 {
		aB = a4
		aC = aC + 4
		a3 = a5
		goto al
	}
	aD = a4
ak:
	if uint32(l2+1) < 3 {
		goto f
	}
	B = aD
	C = b + 104 + aD<<2
am:
	c2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if c2 == 0 {
		ag = B
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if c3 != 0 {
		goto an
	}
	ag = B + 1
	goto b
ac:
	cZ = m.G1
	c0 = Fn8934(m, l3, aX, b+112, b+104, l2, ai, cZ+37317)
	a = m.M
	if c0 < 0 {
		goto c
	}
	goto C
x:
	if l2 != 2 {
		goto ae
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a0 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a1 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a1 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	goto f
y:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aZ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aZ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	cU = m.G1
	cV = Fn8934(m, l3, aX, b+112, b+104, l2, ai, cU+37317)
	a = m.M
	if cV < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto C
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aY {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aY + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	goto y
an:
	c4 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if c4 == 0 {
		goto af
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if c5 == 0 {
		goto ag
	}
	a6 = B + 4
	if a6 != 2 {
		B = a6
		C = C + 16
		goto am
	}
	goto f
D:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	f = cx
	g = cy
	h = cA
	i = cB
	goto a
E:
	if V == 0 {
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		goto q
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cp
	if cp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	if X == 0 {
		goto r
	}
	cq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cq {
		goto r
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cr
	if cr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	cs = 381
	ct = 0
	if W != 0 {
		goto as
	}
	f = ct
	g = c
	h = 0
	i = cs
	goto a
F:
	cm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cm {
		goto G
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	if cn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	V = cj
	W = cl
	X = ck
	goto E
s:
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ch {
		goto H
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ci
	if ci != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	ea = Fn8845(m)
	a = m.M
	if ea != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	eb = m.G1
	ec = m.G24
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, eb+48057, b+32)
	a = m.M
at:
	U = 0
	if q == U {
		V = aq
		W = U
		X = U
		goto E
	}
	cj = aq
	ck = U
	cl = U
	goto F
au:
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cf {
		Y = ap
		Z = v
		aa = s
		ab = w
		goto n
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cg
	if cg != 0 {
		Y = ap
		Z = v
		aa = s
		ab = w
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	Y = ap
	Z = v
	aa = s
	ab = w
	goto n
t:
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cd {
		f = P
		g = Q
		h = S
		i = T
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ce
	if ce == 0 {
		cx = P
		cy = Q
		cz = R
		cA = S
		cB = T
		goto D
	}
	f = P
	g = Q
	h = S
	i = T
	goto a
u:
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[379])))
	E = m.Env.PyNumber_Add(m, s, d9)
	a = m.M
	if E != 0 {
		goto av
	}
	f = v
	g = s
	h = w
	i = 386
	goto a
aw:
	dQ = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[380])))
	dR = m.G5
	if N != dR {
		goto ax
	}
	dS = m.G5
	if d != dS {
		goto h
	}
v:
	b1 = 385
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[307])))
	r = Fn8841(m, d3)
	a = m.M
	if r == 0 {
		f = j
		g = c
		h = d
		i = b1
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d5 = m.G21
	if d4 == d5 {
		goto ay
	}
	O = r
	aS = 0
	b6 = b + 116
	b7 = -2147483646
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d7
	b8 = Fn8842(m, O, b6, b7)
	a = m.M
	Fn8822(m, aS)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b9 {
		goto I
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ca
	if ca != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	if b8 == 0 {
		f = j
		g = c
		h = d
		i = b1
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto J
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	aT = aG
	v = j
	s = b8
	w = d
	goto u
i:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if bW <= 1073741823 {
		goto aA
	}
	ac = c
	ad = j
	ae = c
	af = d
	goto A
K:
	if bV == 0 {
		goto aw
	}
	goto i
j:
	bS = 382
	n = m.Env.PyObject_RichCompare(m, d, L, int32(2))
	a = m.M
	if n == 0 {
		f = j
		g = c
		h = d
		i = bS
		goto a
	}
	dL = m.G12
	if n == dL {
		goto L
	}
	dM = m.G11
	if n == dM {
		goto L
	}
	dN = m.G5
	if n != dN {
		goto aB
	}
L:
	dO = m.G12
	aN = base.B2i32(n == dO)
aC:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		goto M
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	if aN < 0 {
		f = j
		g = c
		h = d
		i = bS
		goto a
	}
	bV = aN
	goto K
aD:
	bR = 0
	aT = p
	v = bR
	s = c
	w = bR
	goto u
z:
	aH = 0
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[382])))
	bf = m.Env.PySequence_Contains(m, c, di)
	a = m.M
	if aH <= bf {
		goto aE
	}
	f = aH
	g = c
	h = 0
	i = 377
	goto a
w:
	aG = p
	goto z
N:
	if be == 0 {
		goto aD
	}
	goto w
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c8 = m.G33
	if aE == c8 {
		goto m
	}
	c9 = m.G34
	if aE != c9 {
		goto aF
	}
	if p != F {
		goto m
	}
	goto w
aF:
	da = m.G20
	if aE != da {
		goto m
	}
	if p == F {
		goto w
	}
	db = m.Env.PyUnicode_Equal(m, p, F)
	a = m.M
	be = base.B2i32(db != 0)
	goto N
aj:
	dc = m.G12
	if l == dc {
		goto O
	}
	dd = m.G11
	if l == dd {
		goto O
	}
	de = m.G5
	if l != de {
		goto aG
	}
O:
	df = m.G12
	aF = base.B2i32(l == df)
aH:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto P
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	bd = 0
	if bd <= aF {
		be = aF
		goto N
	}
	f = bd
	g = c
	h = 0
	i = a9
	goto a
aG:
	dg = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aF = dg
	goto aH
aE:
	if bf != 0 {
		goto aI
	}
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[383])))
	bg = m.Env.PyNumber_Add(m, c, dk)
	a = m.M
	if bg != 0 {
		t = bg
		A = c
		goto g
	}
	f = aH
	g = c
	h = 0
	i = 380
	goto a
aI:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
aJ:
	bi = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bj = 0
	e = m.Env.PyObject_VectorcallMethod(m, dm, b+112, int32(-2147483646), bj)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto Q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	if e == 0 {
		f = bj
		g = c
		h = 0
		i = 381
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dn = m.G31
	if bm == dn {
		goto aK
	}
	do = m.G30
	if bm != do {
		goto aL
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bn != 3 {
		G = bn
		goto R
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bp {
		aI = bo
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bp + 1
	dp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = dp
aM:
	al = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bq {
		br = aI
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bq + 1
	dq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = dq
aN:
	aJ = *(*int32)(unsafe.Add(a, uint32(br)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bs <= 1073741823 {
		bA = ak
		bB = al
		aL = aJ
		bC = bs
		goto S
	}
	H = ak
	I = al
	J = aJ
T:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		u = H
		j = I
		d = J
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE == 0 {
		bL = H
		bM = I
		bN = e
		bO = J
		goto U
	}
	u = H
	j = I
	d = J
k:
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto V
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	dE = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[385])))
	dF = m.G5
	if L != dF {
		goto aO
	}
	dG = m.G5
	if d != dG {
		goto j
	}
	goto i
U:
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	u = bL
	j = bM
	d = bO
	goto k
aP:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto W
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(dz)+112))
	q = m.T0[ao].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if q != 0 {
		goto aQ
	}
	bI = 0
	aq = bI
	aU = dy + 24961
	aV = bI
	goto s
X:
	bF = 0
	P = bF
	Q = c
	R = e
	S = bF
	T = 381
	goto t
aL:
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k != 0 {
		goto aP
	}
	goto X
S:
	*(*int32)(unsafe.Add(a, uint32(aL))) = bC + 1
	H = bA
	I = bB
	J = aL
	goto T
aR:
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bx {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bx + 1
aS:
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < by {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = by + 1
aT:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741824 <= bz {
		H = am
		I = an
		J = aK
		goto T
	}
	bA = am
	bB = an
	aL = aK
	bC = bz
	goto S
R:
	if G < 4 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	dr = m.G1
	ds = m.G24
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, dr+94881, b)
	a = m.M
	goto X
aK:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bt == 3 {
		goto aR
	}
	G = bt
	goto R
aU:
	bu = 0
	if G < bu {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	bv = m.G1
	if G == 1 {
		goto aW
	}
	bw = 24961
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bv + bw
	dv = m.G24
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, bv+48057, b+16)
	a = m.M
aV:
	P = bu
	Q = c
	R = e
	S = 0
	T = 381
	goto t
aW:
	bw = 95378
	goto aX
aQ:
	dA = m.G1
	D = m.T0[ao].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if D == 0 {
		aq = 0
		aU = dA + 95378
		aV = 1
		goto s
	}
	dB = m.G1
	K = m.T0[ao].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if K == 0 {
		aq = D
		aU = dB + 24961
		aV = 2
		goto s
	}
	dC = m.T0[ao].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	dD = Fn8846(m, dC, 3)
	a = m.M
	if dD < 0 {
		cj = D
		ck = K
		cl = k
		goto F
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bJ {
		u = q
		j = D
		d = K
		goto k
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	if bK != 0 {
		u = q
		j = D
		d = K
		goto k
	}
	bL = q
	bM = D
	bN = k
	bO = K
	goto U
aO:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = m.G33
	if aM == dH {
		goto j
	}
	dI = m.G34
	if aM != dI {
		goto aY
	}
	if d == L {
		goto i
	}
	goto j
aY:
	dJ = m.G20
	if aM != dJ {
		goto j
	}
	if d == L {
		goto i
	}
	dK = m.Env.PyUnicode_Equal(m, d, L)
	a = m.M
	bV = base.B2i32(dK != 0)
	goto K
aB:
	dP = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aN = dP
	goto aC
aA:
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
	ac = c
	ad = j
	ae = c
	af = d
	goto A
Y:
	if b0 != 0 {
		goto v
	}
	aT = aG
	v = j
	s = c
	w = d
	goto u
h:
	bX = 384
	o = m.Env.PyObject_RichCompare(m, d, N, int32(2))
	a = m.M
	if o == 0 {
		f = j
		g = c
		h = d
		i = bX
		goto a
	}
	dX = m.G12
	if o == dX {
		goto Z
	}
	dY = m.G11
	if o == dY {
		goto Z
	}
	dZ = m.G5
	if o != dZ {
		goto aZ
	}
Z:
	d0 = m.G12
	aP = base.B2i32(o == d0)
a0:
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto aa
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bZ
	if bZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	if aP < 0 {
		f = j
		g = c
		h = d
		i = bX
		goto a
	}
	b0 = aP
	goto Y
ax:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dT = m.G33
	if aO == dT {
		goto h
	}
	dU = m.G34
	if aO != dU {
		goto a1
	}
	if d == N {
		goto v
	}
	goto h
a1:
	dV = m.G20
	if aO != dV {
		goto h
	}
	if d == N {
		goto v
	}
	dW = m.Env.PyUnicode_Equal(m, d, N)
	a = m.M
	b0 = base.B2i32(dW != 0)
	goto Y
aZ:
	d1 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aP = d1
	goto a0
ay:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b2 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = b2 + 1
a2:
	b3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b3 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b3 + 1
a3:
	b4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b4 {
		goto ab
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b5
	if b5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	O = aQ
	aS = aR
	b6 = b + 112
	b7 = 3
	goto az
av:
	ap = Fn8967(m, E, aT, 0)
	a = m.M
	if ap != 0 {
		goto au
	}
	P = v
	Q = s
	R = E
	S = w
	T = 386
	goto t
as:
	cu = *(*int32)(unsafe.Add(a, uint32(W)))
	if !(cu <= 1073741823) {
		f = ct
		g = c
		h = 0
		i = cs
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cv
	cw = 381
	ar = 0
	if cv != 0 {
		f = ar
		g = c
		h = ar
		i = cw
		goto a
	}
	cx = ar
	cy = c
	cz = W
	cA = ar
	cB = cw
	goto D
}
func Fn9154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dp = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[386])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[387])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 66375
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 24961
	cC = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ac
	}
	aC = D + 7248
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 2 {
		goto ae
	}
	aD = 3
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	cD = m.G10
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, D+94797, b)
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
	Fn9023(m, cs+66252, 247, cs+2340)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 66375
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 24961
	dm = m.G10
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, W+94797, b+32)
	a = m.M
	goto g
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	aj = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	cH = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[390])))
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
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[391])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[392])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[393])))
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
	cR = m.G21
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
	g = Fn9033(m, F, aX, aY)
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
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[394])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[395])))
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
	Fn9023(m, b9+66252, 255, b9+2340)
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
	cv = Fn9127(m, l3, l1+l2<<2, b+80, b+64, l2, ab, cu+66375)
	a = m.M
	if cv < 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au != 0 {
		H = au
		goto ay
	}
	cw = m.G12
	av = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < av {
		goto az
	}
	cx = m.G12
	*(*int32)(unsafe.Add(a, uint32(cx))) = av + 1
az:
	aw = m.G12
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
	cA = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aA {
		goto aF
	}
	cB = m.G12
	*(*int32)(unsafe.Add(a, uint32(cB))) = aA + 1
aF:
	aB = m.G12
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
	aC = D + 7675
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
	df = m.Env.Py_EnterRecursiveCall(m, de+12646)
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
	di = m.G14
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	m.Env.PyErr_SetString(m, dj, dh+45831)
	a = m.M
T:
	z = 0
	goto N
au:
	bp = m.G1
	Fn9023(m, bp+66252, 256, bp+2340)
	a = m.M
	Fn9024(m, L, b+100, b+108, b+104)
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
	c8 = m.G12
	if f == c8 {
		goto X
	}
	c9 = m.G11
	if f == c9 {
		goto X
	}
	da = m.G5
	if f != da {
		goto aM
	}
X:
	db = m.G12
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
	Fn9062(m, dd, i, w, x)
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
	c3 = m.Env.Py_EnterRecursiveCall(m, c2+12646)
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
	c6 = m.G14
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	m.Env.PyErr_SetString(m, c7, c5+45831)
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
func Fn9155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, cG, b, aJ, ar, as, aK, at, aL, au, aM, cH, cI, aN, cJ, aO int32
	var cK, aP, X, cL, av, cM, Y, aQ, aw, ax, aR, ay, aS, cN, aT, cO int32
	var aU, C, cP, aV, aW, cQ, cR, cS, D, z, w, E, e, Z, aa, g int32
	var f, A, t, aX, aY, cT, cU, c, aZ, a0, a1, a2, a3, cV, cW, cX int32
	var cY, a4, a5, a6, a7, a8, a9, ba, cZ, c0, d, bb, bc, bd, be, az int32
	var ab, B, aA, h, bf, bg, bh, c1, bi, c2, c3, c4, c5, F, aB, bj int32
	var bk, c6, bl, c7, c8, c9, da, db, bm, dc, bn, dd, G, de, bo, ac int32
	var bp, bq, br, aC, df, aD, H, bs, I, bt, bu, dg, dh, bv, bw, bx int32
	var di, dj, dk, dl, by, dm, dn, do, dp, dq, bz, bA, bB, bC, bD, bE int32
	var s, bF, bG, bH, dr, ds, dt, du, dv, dw, dx, p, bI, bJ, bK, bL int32
	var bM, dy, dz, bN, bO, bP, ad, dA, bQ, q, aE, ae, u, r, dB, dC int32
	var bR, dD, aF, bS, aG, bT, bU, aH, aI, bV, bW, dE, dF, dG, bX, bY int32
	var af, x, bZ, b0, b1, b2, dH, dI, J, dJ, dK, ag, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, ah, ai, cb, cc, y, K, v, L, N, O, P, cd int32
	var ce, cf, cg, i, j, k, l, n, o, ch, Q, R, S, T, U, V int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, aj, cs, ct, ak, cu, cv int32
	var al, cw, cx, cy, am, dL, dM, dN, an, cz, cA, ao, cB, cC, ap, cD int32
	var cE, cF, W int32
	var dO, dP int64
	_, _, _, _, _ = cP, cS, dq, dv, dN
	aq = 0
	cG = m.G0
	b = cG - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	aJ = m.G1
	dO = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[396])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dP
	if l3 == aq {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto h
	}
	if ar == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 40077
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 24961
	cP = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ae
	}
	aV = C + 7248
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	if l2 < 2 {
		goto ag
	}
	aW = 3
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, C+94797, b)
	a = m.M
d:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao == 0 {
		goto i
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cB {
		goto i
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cC
	if cC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
i:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto j
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cD {
		goto j
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cE
	if cE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
j:
	cF = m.G1
	Fn9023(m, cF+40057, 258, cF+2340)
	a = m.M
	W = 0
e:
	m.G0 = b + 128
	return W
h:
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if an == 0 {
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cz {
		goto d
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cA
	if cA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am + 40077
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am + 24961
	dL = m.G10
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, am+94797, b+64)
	a = m.M
	goto h
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	E = 0
	e = E
	Z = E
	aa = E
	g = E
	f = E
k:
	A = aa
	t = Z
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aX + 1
aj:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	c = m.Env.PyObject_VectorcallMethod(m, cU, b+112, int32(-2147483647), aY)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto G
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	if c != 0 {
		goto ak
	}
	i = t
	j = A
	k = g
	l = e
	n = f
	o = 266
a:
	ch = m.G1
	Fn9023(m, ch+40057, o, ch+2340)
	a = m.M
	Q = 0
	R = i
	S = j
	T = k
	U = l
	V = n
al:
	if R == 0 {
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ci {
		goto l
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cj
	if cj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	if U == 0 {
		goto m
	}
	ck = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ck {
		goto m
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cl
	if cl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	if V == 0 {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cm {
		goto n
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cn
	if cn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	if T == 0 {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < co {
		goto o
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cp
	if cp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	if S == 0 {
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cq {
		goto p
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cr
	if cr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aj == 0 {
		goto q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cs {
		goto q
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ct
	if ct != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ak == 0 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cu {
		goto r
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cv
	if cv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if al == 0 {
		W = Q
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cw {
		W = Q
		goto e
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cx
	if cx != 0 {
		W = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	W = Q
	goto e
B:
	switch l2 + -2 {
	case 0:
		aw = aq
		goto H
	case 1:
		goto am
	default:
		goto ad
	}
C:
	cH = m.G1
	cI = Fn9127(m, l3, l1+l2<<2, b+112, b+96, l2, ar, cH+40077)
	a = m.M
	if cI < 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aN != 0 {
		X = aN
		goto an
	}
	cJ = m.G12
	aO = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aO {
		goto ao
	}
	cK = m.G12
	*(*int32)(unsafe.Add(a, uint32(cK))) = aO + 1
ao:
	aP = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	X = aP
an:
	if 1 < uint32(l2) {
		D = X
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cL == 0 {
		cy = l2
		goto F
	}
	av = l2 + 1
	if av == 2 {
		D = X
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+96+av<<2)))
	if cM == 0 {
		cy = av
		goto F
	}
	D = X
	goto b
D:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aM {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aM + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	goto C
E:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	goto D
ac:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aK {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aK + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	goto E
H:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aR {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aR + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aS {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aS + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	if aw != 0 {
		D = aw
		goto b
	}
	cN = m.G12
	aT = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aT {
		goto au
	}
	cO = m.G12
	*(*int32)(unsafe.Add(a, uint32(cO))) = aT + 1
au:
	aU = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	D = aU
	goto b
am:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aQ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aQ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	aw = Y
	goto H
ae:
	aV = C + 7675
	goto af
ag:
	aW = 2
	goto ah
c:
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cd {
		goto I
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ce
	if ce != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	if v == 0 {
		goto s
	}
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cf {
		goto s
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cg
	if cg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	i = K
	j = c
	k = L
	l = N
	n = O
	o = P
	goto a
J:
	cb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cb {
		i = d
		j = c
		k = g
		l = e
		n = f
		o = ai
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cc
	if cc != 0 {
		i = d
		j = c
		k = g
		l = e
		n = f
		o = ai
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	i = d
	j = c
	k = g
	l = e
	n = f
	o = ai
	goto a
K:
	ah = s
	ai = 274
	goto J
aw:
	y = b9
	K = d
	v = 0
	L = ca
	N = s
	O = p
	P = 275
	goto c
ax:
	bE = 0
	s = Fn9143(m, d, bE, bE)
	a = m.M
	if s != 0 {
		goto ay
	}
	i = d
	j = c
	k = g
	l = e
	n = f
	o = 274
	goto a
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a1 + 1
az:
	if A == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto t
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	cV = m.G12
	if c == cV {
		goto L
	}
	cW = m.G11
	if c == cW {
		goto L
	}
	cX = m.G5
	if c != cX {
		goto aA
	}
L:
	cY = m.G12
	a6 = base.B2i32(c == cY)
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto M
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if a6 == 0 {
		goto aC
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
aD:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ba
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	d = m.Env.PyObject_VectorcallMethod(m, c0, b+112, int32(-2147483647), ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto N
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if d != 0 {
		goto aE
	}
	i = t
	j = c
	k = g
	l = e
	n = f
	o = 267
	goto a
aA:
	a4 = 0
	a5 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if a4 <= a5 {
		a6 = a5
		goto aB
	}
	y = c
	K = t
	v = a4
	L = g
	N = e
	O = f
	P = 266
	goto c
O:
	if bD == 0 {
		A = c
		t = d
		goto ai
	}
	goto ax
aC:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		bC = bz
		goto aF
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	bC = bB
aF:
	Q = bC
	R = t
	S = c
	T = g
	U = e
	V = f
	goto al
aE:
	if t == 0 {
		goto u
	}
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = be
	if be != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	az = m.Env.PyObject_Size(m, d)
	a = m.M
	if az == -1 {
		i = d
		j = c
		k = g
		l = e
		n = f
		o = 268
		goto a
	}
	if az < 1 {
		goto v
	}
	ab = 0
aG:
	B = Fn9143(m, d, ab, 1)
	a = m.M
	if B != 0 {
		goto aH
	}
	i = d
	j = c
	k = g
	l = e
	n = f
	o = 269
	goto a
P:
	dm = *(*int32)(unsafe.Add(a, uint32(br)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dm
	dn = m.G1
	do = m.G10
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, dn+41968, b+48)
	a = m.M
	i = d
	j = c
	k = g
	l = e
	n = f
	o = 270
	goto a
v:
	di = m.G12
	if d == di {
		goto Q
	}
	dj = m.G11
	if d == dj {
		goto Q
	}
	dk = m.G5
	if d != dk {
		goto aI
	}
Q:
	dl = m.G12
	bD = base.B2i32(d == dl)
	goto O
aH:
	aA = 0
	h = Fn9143(m, B, aA, aA)
	a = m.M
	if h == 0 {
		y = B
		K = d
		v = aA
		L = g
		N = e
		O = f
		P = 269
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		goto R
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bg
	if bg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	bh = 1
	c1 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[400])))
	if h == bi {
		ac = bh
		goto w
	}
	c2 = m.G5
	if h == c2 {
		goto S
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c4 = m.G20
	if c3 != c4 {
		goto aJ
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c5 != 1 {
		goto S
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = F & 32
	bj = int32(uint32(F)>>2) & 7
	if bj == 1 {
		goto aK
	}
	if bj != 2 {
		goto aL
	}
	if aB == 0 {
		goto aM
	}
	if F&64 != 0 {
		goto aN
	}
	bk = 28
aO:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(h+bk))))
	G = c6
f:
	if G == 35 {
		ac = bh
		goto w
	}
S:
	ac = 0
w:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto T
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	if ac == 0 {
		goto aP
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(br)+56))
	if aC == 0 {
		goto P
	}
	df = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if df == 0 {
		goto P
	}
	aD = 270
	H = m.Env.PyLong_FromSsize_t(m, ab)
	a = m.M
	if H == 0 {
		i = d
		j = c
		k = g
		l = e
		n = f
		o = aD
		goto a
	}
	bs = m.G5
	I = m.Env.PySlice_New(m, H, bs, bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto U
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
U:
	if I == 0 {
		i = d
		j = c
		k = g
		l = e
		n = f
		o = aD
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	dh = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, d, I, 0)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto V
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	if 0 <= dh {
		goto v
	}
	i = d
	j = c
	k = g
	l = e
	n = f
	o = aD
	goto a
aJ:
	de = m.Env.PyObject_RichCompare(m, h, bi, int32(2))
	a = m.M
	bo = Fn9125(m, de)
	a = m.M
	if 0 <= bo {
		ac = bo
		goto w
	}
	ah = h
	ai = 269
	goto J
aL:
	if aB == 0 {
		goto aQ
	}
	if F&64 != 0 {
		goto aR
	}
	bm = 28
aS:
	bn = h + bm
aT:
	dd = *(*int32)(unsafe.Add(a, uint32(bn)))
	G = dd
	goto f
aM:
	da = *(*int32)(unsafe.Add(a, uint32(h)+28))
	db = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	G = db
	goto f
aK:
	if aB == 0 {
		goto aU
	}
	if F&64 != 0 {
		goto aV
	}
	bl = 28
aW:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(h+bl))))
	G = c7
	goto f
aN:
	bk = 20
	goto aO
aU:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	G = c9
	goto f
aV:
	bl = 20
	goto aW
aQ:
	dc = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bn = dc
	goto aT
aR:
	bm = 20
	goto aS
aP:
	bx = ab + 1
	if az != bx {
		ab = bx
		goto aG
	}
	goto v
aI:
	by = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= by {
		bD = by
		goto O
	}
	i = d
	j = c
	k = g
	l = e
	n = f
	o = 272
	goto a
ay:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+56))
	if bG == 0 {
		goto aX
	}
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if bH != 0 {
		goto aY
	}
aX:
	dr = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dr
	ds = m.G1
	dt = m.G10
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, ds+58379, b+32)
	a = m.M
	goto K
aY:
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[401])))
	p = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, d, dx)
	a = m.M
	if p == 0 {
		goto K
	}
	if e == 0 {
		goto x
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto x
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	if bJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bK {
		goto y
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bL
	if bL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	bM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dy = m.G30
	if bM == dy {
		goto aZ
	}
	dz = m.G31
	if bM != dz {
		goto a0
	}
aZ:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		q = p
		aE = bN
		ae = bN
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bO + 1
	bP = 0
	q = p
	aE = bP
	ae = bP
W:
	u = aE
	r = g
z:
	if ae != 0 {
		goto a1
	}
	dB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dC = m.G30
	bR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dB != dC {
		goto a2
	}
	if bR <= u {
		goto g
	}
	dD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(dD+u<<2)))
	bS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bS < 1073741824 {
		bU = bS
		aH = aF
		goto X
	}
	aI = aF
Y:
	af = u + 1
	x = aI
a3:
	if r == 0 {
		goto A
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		goto A
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	b1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b1 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b1 + 1
a4:
	b2 = 276
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[402])))
	J = m.Env.PyNumber_Add(m, dI, x)
	a = m.M
	if J != 0 {
		goto a5
	}
	y = q
	K = d
	v = w
	L = x
	N = s
	O = p
	P = b2
	goto c
Z:
	goto aw
a0:
	ad = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if ad == 0 {
		i = d
		j = c
		k = g
		l = s
		n = p
		o = 275
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dA)+112))
	if bQ == 0 {
		b9 = ad
		ca = g
		goto Z
	}
	q = ad
	aE = -1
	ae = bQ
	goto W
g:
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bX {
		e = s
		Z = d
		aa = c
		g = r
		f = p
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bY
	if bY != 0 {
		e = s
		Z = d
		aa = c
		g = r
		f = p
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = s
	Z = d
	aa = c
	g = r
	f = p
	goto k
a1:
	bV = m.T0[ae].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if bV != 0 {
		af = u
		x = bV
		goto a3
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto g
	}
	dE = m.G25
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = Fn9061(m, bW, dF)
	a = m.M
	if dG == 0 {
		b9 = q
		ca = r
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
X:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bU + 1
	aI = aH
	goto Y
a2:
	if bR <= u {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q+16+u<<2)))
	bT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bT {
		aI = aG
		goto Y
	}
	bU = bT
	aH = aG
	goto X
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	ag = m.Env.PyObject_VectorcallMethod(m, dK, b+112, int32(-2147483644), int32(0))
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto ab
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	if ag == 0 {
		y = q
		K = d
		v = 0
		L = x
		N = s
		O = p
		P = b2
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b7 {
		u = af
		r = x
		goto z
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b8
	if b8 != 0 {
		u = af
		r = x
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	u = af
	r = x
	goto z
}
func Fn10040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, cI, b, Y, D, Z, aI, aa, aJ, ab, aK, ac, aL, ad, aM, cJ int32
	var cK, ae, aN, af, ag, ah, aO, aP, aQ, ai, aj, cL, aR, aS, cM, cN int32
	var ak, aT, al, aU, cO, aV, cP, cQ, aW, cR, aX, cS, aY, E, aZ, cT int32
	var a0, cU, a1, F, a2, cV, a3, cW, a4, G, a5, am, an, a6, cX, a7 int32
	var a8, ao, p, q, cY, cZ, c0, c1, a9, ap, H, ba, bb, I, bc, bd int32
	var be, J, bf, aq, ar, as, at, bg, au, bh, c2, bi, c3, bj, av, c4 int32
	var bk, c5, bl, aw, c6, bm, c7, bn, r, s, t, bo, bp, c8, ax, c9 int32
	var x, bq, y, da, br, bs, db, dc, dd, bt, de, df, dg, bu, d, dh int32
	var di, dj, dk, dl, bv, ay, az, bw, bx, dm, by, dn, aA, do, z, bz int32
	var bA, dp, dq, dr, bB, ds, aB, dt, A, bC, bD, du, dv, dw, bE, bF int32
	var bG, f, dx, dy, aC, aD, bH, bI, bJ, bK, j, u, bL, bM, dz, k int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, g, dA, bV, dB, bW, dC, dD, h int32
	var bX, bY, dE, dF, aE, aF, bZ, b0, b1, b2, i, b3, b4, e, dG, l int32
	var b5, b6, b7, b8, b9, ca, cb, cc, K, cd, ce, aG, L, aH, cf, cg int32
	var n, o, ch, ci, cj, ck, c, cl, v, N, cm, cn, O, co, cp, P int32
	var cq, cr, Q, cs, ct, R, cu, cv, B, S, dH, dI, dJ, T, cw, cx int32
	var U, cy, cz, V, cA, cB, W, cC, cD, X, cE, cF, cG, C int32
	var cH, dK, dL, dM int64
	_, _, _ = da, dd, dJ
	w = 0
	cI = m.G0
	b = cI - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cH
	Y = m.G1
	dK = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dM
	if l3 == w {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 37571
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24961
	da = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto U
	}
	br = y + 7248
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	if l2 < 2 {
		goto W
	}
	bs = 5
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	db = m.G10
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, y+94797, b)
	a = m.M
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if U == 0 {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cy {
		goto h
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cz
	if cz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if V == 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cA {
		goto i
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cB
	if cB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W == 0 {
		goto j
	}
	cC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cC {
		goto j
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cD
	if cD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if X == 0 {
		goto k
	}
	cE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cE {
		goto k
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cF
	if cF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	cG = m.G1
	Fn9972(m, cG+37368, 433, cG+3962)
	a = m.M
	C = 0
f:
	m.G0 = b + 128
	return C
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if T == 0 {
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cw {
		goto e
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cx
	if cx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 37571
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 24961
	dH = m.G10
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, S+94797, b+32)
	a = m.M
	goto d
Y:
	B = q + 2
	goto b
Z:
	B = q + 3
	goto b
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if N == 0 {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cm {
		goto m
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cn
	if cn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		goto n
	}
	co = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < co {
		goto n
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cp
	if cp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cq {
		goto o
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cr
	if cr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cs {
		goto p
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct
	if ct != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if R == 0 {
		C = v
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cu {
		C = v
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cv
	if cv != 0 {
		C = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	C = v
	goto f
a:
	cl = m.G1
	Fn9972(m, cl+37368, c, cl+3962)
	a = m.M
	v = 0
	goto l
q:
	dh = m.G12
	if d == dh {
		goto A
	}
	di = m.G11
	if d == di {
		goto A
	}
	dj = m.G5
	if d != dj {
		goto aa
	}
A:
	dk = m.G12
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	az = dl
	bw = base.B2i32(d == dk)
ab:
	if 1073741823 < az {
		goto B
	}
	bx = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	dm = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[407])))
	if bw == 0 {
		goto ac
	}
	dn = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[408])))
	do = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, by, aA, do)
	a = m.M
	if z == 0 {
		goto ad
	}
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		g = z
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bz + 1
	g = z
C:
	dA = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[409])))
	dB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bW == 0 {
		goto ae
	}
	dC = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, g, bV)
	a = m.M
	h = dC
af:
	if h != 0 {
		goto ag
	}
	aG = 0
	L = g
	aH = 442
ah:
	cf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cf {
		goto D
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cg
	if cg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	if aG == 0 {
		c = aH
		goto a
	}
	n = aG
	o = aH
g:
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		c = o
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		c = o
		goto a
	}
	cj = n
	ck = o
ai:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	c = ck
	goto a
aj:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto E
	}
	de = m.G15
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, bt, df)
	a = m.M
	if dg != 0 {
		goto ak
	}
	c = 441
	goto a
c:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c8 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[407])))
	ax = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[408])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, c8, ax, c9)
	a = m.M
	if x == 0 {
		goto aj
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		d = x
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bq + 1
	d = x
	goto q
u:
	ap = 0
	switch l2 + -2 {
	case 0:
		aq = w
		ar = ap
		as = ap
		goto F
	case 1:
		bd = ap
		be = w
		goto G
	case 2:
		bb = w
		goto H
	case 3:
		goto al
	default:
		goto T
	}
v:
	cJ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+87)))
	if cK&4 == 0 {
		goto am
	}
	ae = l2 << 2
	aN = l1 + ae
	af = b + 64 + ae
	ag = 0
an:
	ah = ag << 2
	aO = *(*int32)(unsafe.Add(a, uint32(l3+16+ah)))
	aP = *(*int32)(unsafe.Add(a, uint32(af)))
	if aP == 0 {
		goto ao
	}
	aQ = aP
	ai = af + 4
	aj = b + 96 + ae
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cL == aO {
		goto aq
	}
	aR = 4
	aS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aS != 0 {
		aQ = aS
		ai = ai + aR
		aj = aj + aR
		goto ap
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cM = m.G1
	cN = Fn10019(m, aO, b+64, af, b+124, cM+37571)
	a = m.M
	switch cN + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto ar
	}
I:
	aV = ag + 1
	if aV != D {
		ag = aV
		goto an
	}
as:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aW != 0 {
		E = aW
		goto at
	}
	cR = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aX {
		goto au
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = aX + 1
au:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	E = aY
at:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aZ != 0 {
		F = aZ
		goto av
	}
	cT = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < a0 {
		goto aw
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = a0 + 1
aw:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1
	F = a1
av:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a2 != 0 {
		G = a2
		goto ax
	}
	cV = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < a3 {
		goto ay
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = a3 + 1
ay:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a4
	G = a4
ax:
	if 1 < l2 {
		r = G
		s = E
		t = F
		goto c
	}
	a5 = (2 - l2) & 3
	if a5 == 0 {
		ao = l2
		goto az
	}
	am = b + 96 + l2<<2
	an = l2
	a6 = a5
aA:
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if cX == 0 {
		B = an
		goto b
	}
	a7 = an + 1
	a8 = a6 + -1
	if a8 != 0 {
		am = am + 4
		an = a7
		a6 = a8
		goto aA
	}
	ao = a7
az:
	if uint32(l2+1) < 3 {
		r = G
		s = E
		t = F
		goto c
	}
	p = b + 96 + ao<<2
	q = ao
aB:
	cY = *(*int32)(unsafe.Add(a, uint32(p)))
	if cY == 0 {
		B = q
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cZ != 0 {
		goto aC
	}
	B = q + 1
	goto b
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aM {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aM + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	goto v
x:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aL {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aL + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	goto w
y:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aK {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aK + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	goto x
z:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aJ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aJ + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	goto y
S:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aI + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	goto z
am:
	cP = m.G1
	cQ = Fn10020(m, l3, b+64, b+96, l2, D, cP+37571, 1)
	a = m.M
	if cQ < 0 {
		goto d
	}
	goto as
ar:
	al = *(*int32)(unsafe.Add(a, uint32(aN+ah)))
	aU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aU {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aU + 1
aI:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+cO<<2))) = al
	goto I
aq:
	ak = *(*int32)(unsafe.Add(a, uint32(aN+ah)))
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aT {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	goto I
aC:
	c0 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if c0 == 0 {
		goto Y
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if c1 == 0 {
		goto Z
	}
	a9 = q + 4
	if a9 != 2 {
		p = p + 16
		q = a9
		goto aB
	}
	r = G
	s = E
	t = F
	goto c
F:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bg {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bg + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bh {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bh + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	if ar != 0 {
		av = ar
		goto aM
	}
	c2 = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < bi {
		goto aN
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = bi + 1
aN:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	av = bj
aM:
	if as != 0 {
		aw = as
		goto aO
	}
	c4 = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < bk {
		goto aP
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = bk + 1
aP:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	aw = bl
aO:
	if aq != 0 {
		r = aq
		s = av
		t = aw
		goto c
	}
	c6 = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < bm {
		goto aQ
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = bm + 1
aQ:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	r = bn
	s = av
	t = aw
	goto c
G:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bf + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	aq = be
	ar = J
	as = bd
	goto F
H:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bc + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	bd = I
	be = bb
	goto G
al:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ba {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ba + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	bb = H
	goto H
U:
	br = y + 7675
	goto V
W:
	bs = 2
	goto X
E:
	bu = Fn9974(m, ax)
	a = m.M
	if bu != 0 {
		d = bu
		goto q
	}
	c = 441
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
r:
	dx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dy = m.G21
	if dx == dy {
		goto aU
	}
	j = 0
	u = f
	bL = b + 64 | 4
	bM = -2147483647
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	dz = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[410])))
	if k == 0 {
		goto aW
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bN + 1
aX:
	bO = m.Env.PyObject_Vectorcall(m, u, bL, bM, k)
	a = m.M
	if j == 0 {
		goto s
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto s
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto J
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if bO != 0 {
		v = bO
		goto l
	}
	c = 448
	goto a
aY:
	if ay <= 1073741823 {
		goto aZ
	}
	c = 441
	goto a
aa:
	bv = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if bv < 0 {
		goto aY
	}
	az = ay
	bw = bv
	goto ab
ac:
	ds = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[411])))
	dt = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, by, aB, dt)
	a = m.M
	if A == 0 {
		goto a0
	}
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		f = A
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bC + 1
	f = A
	goto r
ad:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto L
	}
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bA, dq)
	a = m.M
	if dr != 0 {
		goto a1
	}
	c = 442
	goto a
L:
	bB = Fn9974(m, aA)
	a = m.M
	if bB != 0 {
		g = bB
		goto C
	}
	c = 442
	goto a
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
a0:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto M
	}
	du = m.G15
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bD, dv)
	a = m.M
	if dw != 0 {
		goto a2
	}
	c = 448
	goto a
M:
	bE = Fn9974(m, aB)
	a = m.M
	if bE != 0 {
		f = bE
		goto r
	}
	c = 448
	goto a
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aZ:
	bF = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	bG = 441
	if bF == 0 {
		cj = d
		ck = bG
		goto ai
	}
	c = bG
	goto a
aU:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bH {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bH + 1
a3:
	bI = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bI {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bI + 1
a4:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	j = aD
	u = aC
	bL = b + 64
	bM = 2
	goto aV
aW:
	aG = j
	L = u
	aH = 448
	goto ah
ae:
	dD = m.Env.PyObject_GetAttr(m, g, bV)
	a = m.M
	h = dD
	goto af
ag:
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		goto O
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	dE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dF = m.G21
	if dE == dF {
		goto a5
	}
	i = h
	b3 = b + 64 | 4
	b4 = -2147483647
	e = 0
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	dG = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[410])))
	if l == 0 {
		goto a7
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b5 + 1
a8:
	b6 = m.Env.PyObject_Vectorcall(m, i, b3, b4, l)
	a = m.M
	if e == 0 {
		goto t
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		goto t
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto P
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto Q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	if b6 != 0 {
		v = b6
		goto l
	}
	c = 442
	goto a
a5:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bZ {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bZ + 1
a9:
	b0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b0 + 1
ba:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto R
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b2
	if b2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	i = aE
	b3 = b + 64
	b4 = 2
	e = aF
	goto a6
a7:
	K = 442
	if e == 0 {
		n = i
		o = K
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		n = i
		o = K
		goto g
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		n = i
		o = K
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = i
	o = K
	goto g
}
func Fn11676(m *base.Module, l0 int32) int32 {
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
	ao = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[412])))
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
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[412]))) = l0
	O = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[413]))) = O
	W = 0
	if O != 0 {
		goto L
	}
	c = W
	d = 1
a:
	d1 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[412])))
	if b7 == 0 {
		goto M
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[413])))
	if c^1|base.B2i32(d3 == 0) != 0 {
		V = b7
		goto N
	}
	am = m.G1
	Fn11687(m, am+16709, d, am+1715)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[412])))
	if b8 == 0 {
		goto c
	}
	V = b8
N:
	d4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[412]))) = 0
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
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[412])))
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
	m.Env.PyErr_SetString(m, cg, ce+89076)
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
	at = m.Env.PyImport_AddModuleRef(m, as+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[414]))) = at
	if at == 0 {
		c = W
		d = 1
		goto a
	}
	au = m.G1
	av = m.Env.PyImport_AddModuleRef(m, au+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[415]))) = av
	if av == 0 {
		c = W
		d = 1
		goto a
	}
	aw = 0
	X = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[412])))
	ci = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[414])))
	cj = m.Env.PyObject_SetAttrString(m, ch, X+76223, ci)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z + 16714
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z + 49329
	ay = b + 48
	cl = m.Env.PyOS_snprintf(m, ay, int32(200), Z+66380, b+ax)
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
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[416]))) = aB
	if aB == 0 {
		c = aA
		d = 1
		goto a
	}
	aC = 0
	aD = m.G1
	aE = m.Env.PyBytes_FromStringAndSize(m, aD+95378, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[417]))) = aE
	if aE == 0 {
		c = aC
		d = 1
		goto a
	}
	ab = 0
	aF = m.G1
	aG = m.Env.PyUnicode_FromStringAndSize(m, aF+95378, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[418]))) = aG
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
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aH+625936+P))))
	aI = co & 63
	aJ = 0
	Q = m.Env.PyUnicode_DecodeUTF8(m, aH+626144+ad, aI, aJ)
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
	aN = m.Env.PyBytes_FromStringAndSize(m, aM+626144+aK, int32(117))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[419]))) = aN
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
	cs = *(*int32)(unsafe.Add(a, uint32(cr+934916+ag)))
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
	aS = Fn11677(m, 0, aR+810000, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[420]))) = aS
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
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[420])))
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
	*(*int32)(unsafe.Add(a, uint32(cq+934916+P+96))) = R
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
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[421])))
	if cA == 0 {
		goto Z
	}
	ah = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[412])))
	cC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[422])))
	cD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[423])))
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
	cG = m.Env.PyDict_GetItemString(m, ai, cF+16714)
	a = m.M
	if cG != 0 {
		goto aa
	}
	aW = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[412])))
	cI = m.Env.PyDict_SetItemString(m, ai, aW+16714, cH)
	a = m.M
	if cI < 0 {
		goto d
	}
aa:
	k = m.G1
	aj = m.G9
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[424]))) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[425]))) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[426]))) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[427]))) = k + 935208
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[428]))) = k + 935176
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[429]))) = k + 935128
	cJ = Fn11678(m)
	a = m.M
	if cJ < 0 {
		goto d
	}
	cK = Fn11679(m)
	a = m.M
	if cK < 0 {
		goto d
	}
	cL = Fn11680(m)
	a = m.M
	if cL < 0 {
		goto d
	}
	aX = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cM
	v = 1
	cN = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[431])))
	p = Fn11681(m, cN, b+48, v)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[430])))
	w = Fn11682(m, p, aZ)
	a = m.M
	if w == 0 {
		t = p
		u = aY
		goto e
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[413])))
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
	cS = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[433])))
	q = Fn11681(m, cT, b+48, 1)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[432])))
	x = Fn11682(m, q, a6)
	a = m.M
	if x == 0 {
		t = q
		u = a5
		goto e
	}
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[413])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[437])))
	e = Fn11681(m, c1, b+48, 3)
	a = m.M
	if e == 0 {
		c = 1
		d = 6
		goto a
	}
	ak = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[436])))
	bc = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[435])))
	y = 6
	bd = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[434])))
	z = Fn11682(m, e, bd)
	a = m.M
	if z == 0 {
		t = e
		u = y
		goto e
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[413])))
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
	A = Fn11682(m, e, bc)
	a = m.M
	if A == 0 {
		t = e
		u = y
		goto e
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[413])))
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
	B = Fn11682(m, e, bb)
	a = m.M
	if B == 0 {
		t = e
		u = y
		goto e
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[413])))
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
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[434])))
	j = Fn11683(m, dc)
	a = m.M
	if j == 0 {
		c = 1
		d = 8
		goto a
	}
	dd = m.G12
	if j == dd {
		goto u
	}
	de = m.G11
	if j == de {
		goto u
	}
	df = m.G5
	if j != df {
		goto ad
	}
u:
	dg = m.G12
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
	dh = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[439])))
	r = Fn11681(m, di, b+48, 1)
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
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[435])))
	E = Fn11683(m, du)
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
	bt = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[438])))
	C = Fn11682(m, r, bt)
	a = m.M
	if C == 0 {
		t = r
		u = bs
		goto e
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[413])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[441])))
	s = Fn11681(m, do, b+48, 1)
	a = m.M
	if s == 0 {
		c = 1
		d = 10
		goto a
	}
	bz = 10
	dp = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[440])))
	D = Fn11682(m, s, bA)
	a = m.M
	if D == 0 {
		t = s
		u = bz
		goto e
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[413])))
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
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[442])))
	F = Fn11684(m, E, dw)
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
	dx = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[413])))
	dy = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[443])))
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
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[430])))
	G = Fn11683(m, dB)
	a = m.M
	if G == 0 {
		goto B
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[422])))
	K = Fn11683(m, dD)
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
	H = Fn11685(m, G, b+52, -2147483647)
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
	dE = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[413])))
	dF = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[444])))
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
	dH = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[445])))
	dI = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[446])))
	dJ = m.Env.PyDict_SetItem(m, f, dH, dI)
	a = m.M
	if dJ < 0 {
		l = T
		n = f
		goto f
	}
	bS = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[447])))
	dL = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[446])))
	dM = m.Env.PyDict_SetItem(m, f, dK, dL)
	a = m.M
	if dM < 0 {
		l = T
		n = f
		goto f
	}
	bT = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[448])))
	dO = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[443])))
	dP = m.Env.PyDict_SetItem(m, f, dN, dO)
	a = m.M
	if dP < 0 {
		l = T
		n = f
		goto f
	}
	U = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[449])))
	dR = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[450])))
	dS = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[413])))
	dT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[451])))
	o = Fn11686(m, dQ, dR, dS, dT)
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
	dV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[413])))
	dW = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[449])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[413])))
	dZ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[452])))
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
	m.Env.PyErr_SetString(m, d8, d6+16709)
	a = m.M
	goto c
O:
	cb = 0
	goto P
}
