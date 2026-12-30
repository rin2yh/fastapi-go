//go:build !arm64 && !amd64

package p67

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p66"
	"unsafe"
)

func Fn809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, do, b, aS, aT, s, aU, aw, ax, aV, ay, aW, az, aX, aY, aZ int32
	var dp, a0, dq, a1, dr, a2, ds, a3, aa, a4, aA, aB, a5, dt, a6, a7 int32
	var aC, H, I, du, dv, dw, dx, a8, ab, a9, aD, aE, ba, aF, bb, dy int32
	var bc, dz, bd, N, be, h, d, dA, aG, dB, O, bf, ac, dC, dD, dE int32
	var bg, dF, dG, dH, bh, j, dI, bi, dJ, bj, dK, dL, t, ad, bk, dM int32
	var dN, aH, aI, bl, bm, bn, bo, J, P, bp, bq, c, br, bs, bt, bu int32
	var dO, bv, dP, bw, dQ, dR, B, bx, by, bz, bA, bB, dS, dT, Q, R int32
	var bC, bD, aJ, aK, bE, bF, ae, x, C, af, bG, y, bH, bI, bJ, bK int32
	var dU, bL, dV, bM, dW, dX, e, bN, bO, D, bP, k, bQ, bR, dY, bS int32
	var aL, dZ, d0, bT, d1, d2, d3, d4, bU, ag, bV, bW, bX, bY, d5, bZ int32
	var d6, b0, d7, d8, E, aM, d9, ea, eb, b1, b2, ec, b3, ed, b4, ee int32
	var ef, l, b5, b6, b7, b8, eg, eh, ei, ej, g, b9, ca, ek, el, em int32
	var en, cb, cc, cd, ce, cf, cg, ch, ci, eo, ep, aN, aO, cj, ck, cl int32
	var cm, K, cn, S, co, cp, z, cq, cr, cs, ct, eq, cu, er, cv, es int32
	var et, f, cw, cx, cy, F, cz, n, cA, cB, eu, cC, aP, ev, ew, cD int32
	var ex, ey, ez, eA, cE, ah, cF, cG, cH, cI, cJ, eB, eC, T, U, cK int32
	var cL, aQ, aR, cM, cN, A, G, ai, aj, V, cO, cP, cQ, cR, ak, cS int32
	var cT, cU, i, o, p, cV, cW, cX, cY, q, cZ, u, v, w, c0, c1 int32
	var W, X, al, am, c2, c3, an, c4, r, c5, c6, L, ao, c7, c8, ap int32
	var c9, da, aq, db, dc, dd, de, Y, ar, eD, eE, eF, as, df, dg, at int32
	var dh, di, au, dj, dk, dl, dm, dn, Z int32
	var eG, eH int64
	_, _ = dE, eF
	av = 0
	do = m.G0
	b = do - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aS = 3
	if aS < l2 {
		goto ad
	}
	aT = aS
ae:
	s = m.Env.PyTuple_FromArray(m, l1+12, aT+-3)
	a = m.M
	if s == 0 {
		Z = av
		goto f
	}
	aU = m.G1
	eG = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eH
	if l3 == 0 {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto z
	}
	if aw == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aV {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aV + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
ah:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aW + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
ag:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aX + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
af:
	aY = 3
	if l2 < aY {
		goto al
	}
	aZ = aY
am:
	dp = m.G1
	a0 = 0
	dq = Fn524(m, l3, l1+l2<<2, b+64, 0, b+80, aZ, aw, dp+34799, a0)
	a = m.M
	if dq < a0 {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a1 != 0 {
		aa = a1
		goto an
	}
	dr = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < a2 {
		goto ao
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = a2 + 1
ao:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	aa = a3
an:
	if 1 < l2 {
		N = aa
		goto e
	}
	a4 = (2 - l2) & 3
	if a4 == 0 {
		aC = l2
		goto ap
	}
	aA = b + 80 + l2<<2
	aB = l2
	a5 = a4
aq:
	dt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dt == 0 {
		Y = aB
		goto g
	}
	a6 = aB + 1
	a7 = a5 + -1
	if a7 != 0 {
		aA = aA + 4
		aB = a6
		a5 = a7
		goto aq
	}
	aC = a6
ap:
	if uint32(l2+1) < 3 {
		N = aa
		goto e
	}
	H = b + 80 + aC<<2
	I = aC
ar:
	du = *(*int32)(unsafe.Add(a, uint32(H)))
	if du == 0 {
		Y = I
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if dv != 0 {
		goto as
	}
	Y = I + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 34799
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 30434
	eD = m.G10
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, ar+123345, b+32)
	a = m.M
z:
	as = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if as == 0 {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < df {
		goto h
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dg
	if dg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
h:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if at == 0 {
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dh {
		goto l
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = di
	if di != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if au == 0 {
		goto m
	}
	dj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dj {
		goto m
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dk
	if dk != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= dl {
		goto A
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dm
	if dm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	dn = m.G1
	Fn388(m, dn+34780, 4105, dn+2422)
	a = m.M
	Z = av
f:
	m.G0 = b + 96
	return Z
ad:
	aT = l2
	goto ae
at:
	Y = I + 2
	goto g
au:
	Y = I + 3
	goto g
i:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ao == 0 {
		goto n
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c7 {
		goto n
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c8
	if c8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
n:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == 0 {
		goto o
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c9 {
		goto o
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = da
	if da != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
o:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq == 0 {
		goto p
	}
	db = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < db {
		goto p
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dc
	if dc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
p:
	dd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= dd {
		Z = L
		goto f
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = de
	if de != 0 {
		Z = L
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	Z = L
	goto f
c:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		L = r
		goto i
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 != 0 {
		L = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	L = r
	goto i
j:
	c4 = m.G1
	Fn388(m, c4+34780, an, c4+2422)
	a = m.M
	r = 0
	goto c
B:
	c2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c2 {
		an = am
		goto j
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c3
	if c3 != 0 {
		an = am
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	an = am
	goto j
k:
	if W == 0 {
		an = X
		goto j
	}
	al = W
	am = X
	goto B
d:
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c0 {
		W = u
		X = v
		goto k
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c1
	if c1 != 0 {
		W = u
		X = v
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	W = u
	X = v
	goto k
a:
	cZ = m.G1
	Fn388(m, cZ+34780, q, cZ+2422)
	a = m.M
	r = 0
	goto c
C:
	u = 0
	v = cX
	w = cY
	goto d
b:
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cV {
		goto D
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cW
	if cW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	if p == 0 {
		q = o
		goto a
	}
	cX = o
	cY = p
	goto C
E:
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		goto F
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	if cf != 0 {
		goto av
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ci {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ci + 1
aw:
	eo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ep = m.G43
	if eo == ep {
		goto ax
	}
	K = 0
	cn = b + 68
	S = h
	co = -2147483648
ay:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	z = Fn399(m, S, cn, co)
	a = m.M
	if K == cp {
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cq {
		goto q
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cr
	if cr != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	cs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cs {
		goto G
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ct
	if ct != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
G:
	if z != 0 {
		goto az
	}
	q = 4121
	goto a
H:
	L = 0
	goto i
r:
	ce = m.G1
	Fn388(m, ce+34780, 4113, ce+2422)
	a = m.M
	goto H
s:
	dI = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[2])))
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bj == 0 {
		goto aA
	}
	dK = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, j, bi)
	a = m.M
	t = dK
aB:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if t == 0 {
		goto aC
	}
	if 1073741823 < ad {
		goto I
	}
	bk = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	dM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dN = m.G43
	if dM == dN {
		goto aD
	}
	J = 0
	P = t
	bp = b + 68
	bq = -2147483646
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	c = Fn399(m, P, bp, bq)
	a = m.M
	if J == 0 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	bt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bt {
		goto J
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bu
	if bu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
J:
	if c == 0 {
		goto r
	}
	dO = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[3])))
	dP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if bw == 0 {
		goto aF
	}
	dQ = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, d, bv)
	a = m.M
	B = dQ
aG:
	if B != 0 {
		goto aH
	}
	q = 4114
	goto a
aI:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aJ
	}
	dF = m.G11
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, bg, dG)
	a = m.M
	if dH == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bh = Fn410(m, aG)
	a = m.M
	if bh == 0 {
		goto r
	}
	j = bh
	goto s
aK:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 34799
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 30434
	dC = m.G10
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, ac+123345, b)
	a = m.M
	goto h
e:
	be = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dA = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[4])))
	aG = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[5])))
	dB = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dA, aG, dB)
	a = m.M
	if O == 0 {
		goto aI
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bf {
		j = O
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bf + 1
	j = O
	goto s
y:
	switch l2 {
	case 0, 1:
		goto aK
	case 2:
		aD = 0
		goto aL
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a9 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a9 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	aD = ab
aL:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ba {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ba + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bb {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bb + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	if aD != 0 {
		N = aD
		goto e
	}
	dy = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < bc {
		goto aP
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = bc + 1
aP:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	N = bd
	goto e
al:
	aZ = l2
	goto am
as:
	dw = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if dw == 0 {
		goto at
	}
	dx = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if dx == 0 {
		goto au
	}
	a8 = I + 4
	if a8 != 2 {
		H = H + 16
		I = a8
		goto ar
	}
	N = aa
	goto e
aA:
	dL = m.Env.PyObject_GetAttr(m, j, bi)
	a = m.M
	t = dL
	goto aB
aC:
	if 1073741823 < ad {
		goto K
	}
	cc = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cc
	if cc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	cd = m.G1
	Fn388(m, cd+34780, 4113, cd+2422)
	a = m.M
	goto H
aD:
	aH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bl {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bl + 1
aQ:
	bm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bm {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bm + 1
aR:
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	J = aI
	P = aH
	bp = b + 64
	bq = 3
	goto aE
aF:
	dR = m.Env.PyObject_GetAttr(m, d, bv)
	a = m.M
	B = dR
	goto aG
aH:
	bx = 0
	by = m.Env.PySequence_Contains(m, B, c)
	a = m.M
	if !(bx <= by) {
		i = B
		o = 4114
		p = bx
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	if by != 1 {
		goto aS
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
aT:
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = m.G43
	if dS == dT {
		goto aU
	}
	ae = b + 68
	x = 0
	C = c
	af = -2147483648
u:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	y = Fn399(m, C, ae, af)
	a = m.M
	if x == bG {
		goto v
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto v
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	if y != 0 {
		goto aV
	}
	q = 4116
	goto a
aS:
	d5 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[6])))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if b0 == 0 {
		goto aW
	}
	d7 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, d, bZ)
	a = m.M
	E = d7
aX:
	if E != 0 {
		goto aY
	}
	q = 4118
	goto a
aU:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bC {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bC + 1
aZ:
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bD {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD + 1
a0:
	aJ = 1
	aK = b + 64
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		ae = aK
		x = R
		C = Q
		af = aJ
		goto u
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		ae = aK
		x = R
		C = Q
		af = aJ
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = aK
	x = R
	C = Q
	af = aJ
	goto u
aV:
	dU = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[7])))
	dV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bM == 0 {
		goto a1
	}
	dW = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, y, bL)
	a = m.M
	e = dW
a2:
	if e != 0 {
		goto a3
	}
	i = y
	o = 4116
	p = 0
	goto b
a1:
	dX = m.Env.PyObject_GetAttr(m, y, bL)
	a = m.M
	e = dX
	goto a2
a3:
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	D = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if D == 0 {
		u = 0
		v = 4116
		w = e
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bP + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = d
	k = m.Env.PyNumber_Add(m, D, s)
	a = m.M
	if k == 0 {
		i = D
		o = 4116
		p = e
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bQ {
		goto P
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bR
	if bR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	dY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dY)+64))
	if bS == 0 {
		goto a5
	}
	aL = 4116
	dZ = m.G1
	d0 = m.Env.Py_EnterRecursiveCall(m, dZ+19374)
	a = m.M
	if d0 != 0 {
		u = k
		v = aL
		w = e
		goto d
	}
	bT = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, e, k, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bT != 0 {
		ag = bT
		goto Q
	}
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 != 0 {
		u = k
		v = aL
		w = e
		goto d
	}
	d2 = m.G1
	d3 = m.G12
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	m.Env.PyErr_SetString(m, d4, d2+55649)
	a = m.M
	u = k
	v = aL
	w = e
	goto d
Q:
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		goto R
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	if bW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bX {
		r = ag
		goto c
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bY
	if bY != 0 {
		r = ag
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	r = ag
	goto c
a5:
	bU = m.Env.PyObject_Call(m, e, k, int32(0))
	a = m.M
	if bU != 0 {
		ag = bU
		goto Q
	}
	u = k
	v = 4116
	w = e
	goto d
aW:
	d8 = m.Env.PyObject_GetAttr(m, d, bZ)
	a = m.M
	E = d8
	goto aX
aY:
	aM = 0
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[8])))
	eb = m.Env.PyObject_SetItem(m, E, c, ea)
	a = m.M
	if !(aM <= eb) {
		i = E
		o = 4118
		p = aM
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b1 {
		goto S
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b2
	if b2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	ec = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[9])))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if b4 == 0 {
		goto a6
	}
	ee = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, d, b3)
	a = m.M
	l = ee
a7:
	if l != 0 {
		goto a8
	}
	q = 4119
	goto a
a6:
	ef = m.Env.PyObject_GetAttr(m, d, b3)
	a = m.M
	l = ef
	goto a7
a8:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+52))
	b7 = *(*int32)(unsafe.Add(a, uint32(b5)+56))
	if b7 == 0 {
		goto T
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if b8 == 0 {
		goto T
	}
	eg = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, l, c)
	a = m.M
	g = eg
U:
	if g != 0 {
		goto a9
	}
	i = l
	o = 4119
	p = aM
	goto b
T:
	if b6 == 0 {
		goto ba
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	if eh != 0 {
		ei = Fn534(m, l, c)
		a = m.M
		g = ei
		goto U
	}
ba:
	ej = Fn535(m, l, c)
	a = m.M
	g = ej
	goto U
a9:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto V
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	ek = m.G31
	if g == ek {
		goto W
	}
	el = m.G30
	if g == el {
		goto W
	}
	em = m.G5
	if g != em {
		goto bb
	}
W:
	en = m.G31
	cf = base.B2i32(g == en)
	goto E
bb:
	cb = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= cb {
		cf = cb
		goto E
	}
	W = g
	X = 4119
	goto k
av:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ + 1
bc:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eC = m.G43
	if eB == eC {
		goto bd
	}
	A = 0
	G = c
	ai = -2147483647
	aj = b + 68
w:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	V = Fn399(m, G, aj, ai)
	a = m.M
	if A == 0 {
		goto x
	}
	cO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cO {
		goto x
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cP
	if cP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cQ {
		goto X
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cR
	if cR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
X:
	ak = 4125
	if V == 0 {
		q = ak
		goto a
	}
	cS = 0
	Fn401(m, V, cS, cS)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cT {
		q = ak
		goto a
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cU
	if cU != 0 {
		q = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	q = ak
	goto a
ax:
	aN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cj {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cj + 1
be:
	ck = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ck {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ck + 1
bf:
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	K = aO
	cn = b + 64
	S = aN
	co = 1
	goto ay
az:
	eq = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[7])))
	er = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if cv == 0 {
		goto bg
	}
	es = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, z, cu)
	a = m.M
	f = es
bh:
	if f != 0 {
		goto bi
	}
	al = z
	am = 4121
	goto B
bg:
	et = m.Env.PyObject_GetAttr(m, z, cu)
	a = m.M
	f = et
	goto bh
bi:
	cw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cw {
		goto Z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cx
	if cx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Z:
	cy = 4121
	F = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if F == 0 {
		cX = cy
		cY = f
		goto C
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cz {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cz + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = d
	n = m.Env.PyNumber_Add(m, F, s)
	a = m.M
	if n == 0 {
		u = F
		v = cy
		w = f
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cA {
		goto aa
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cB
	if cB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	eu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(eu)+64))
	if cC == 0 {
		goto bk
	}
	aP = 4121
	ev = m.G1
	ew = m.Env.Py_EnterRecursiveCall(m, ev+19374)
	a = m.M
	if ew != 0 {
		i = n
		o = aP
		p = f
		goto b
	}
	cD = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, f, n, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cD != 0 {
		ah = cD
		goto ab
	}
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex != 0 {
		i = n
		o = aP
		p = f
		goto b
	}
	ey = m.G1
	ez = m.G12
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	m.Env.PyErr_SetString(m, eA, ey+55649)
	a = m.M
	i = n
	o = aP
	p = f
	goto b
ab:
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cF {
		goto ac
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cG
	if cG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	cH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cH {
		r = ah
		goto c
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cI
	if cI != 0 {
		r = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	r = ah
	goto c
bk:
	cE = m.Env.PyObject_Call(m, f, n, int32(0))
	a = m.M
	if cE != 0 {
		ah = cE
		goto ab
	}
	i = n
	o = 4121
	p = f
	goto b
bd:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cK {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cK + 1
bl:
	cL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cL {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cL + 1
bm:
	aQ = 2
	aR = b + 64
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		A = U
		G = T
		ai = aQ
		aj = aR
		goto w
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cN
	if cN != 0 {
		A = U
		G = T
		ai = aQ
		aj = aR
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = U
	G = T
	ai = aQ
	aj = aR
	goto w
}
func Fn1829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, du, b, c, dv, dw, aU, dx, dy, dz, aV, aW, aX, dA, at, dB int32
	var N, aY, aZ, dC, dD, dE, au, av, aw, a0, dF, dG, a1, dH, ax, ay int32
	var az, a2, a3, a4, o, dI, dJ, Z, aA, a5, a6, a7, a8, C, O, a9 int32
	var ba, bb, t, bc, bd, be, bf, bg, aB, dK, bh, bi, u, dL, bj, bk int32
	var bl, p, dM, bm, bn, v, bo, bp, bq, aa, dN, br, w, dO, ab, aC int32
	var bs, bt, bu, bv, D, P, bw, bx, by, E, bz, bA, bB, bC, bD, bE int32
	var bF, bG, dP, dQ, ac, bH, bI, aD, Q, g, bJ, bK, dR, aE, x, dS int32
	var bL, aF, bM, aG, bN, dT, h, i, j, bO, ad, aH, bP, dU, bQ, bR int32
	var y, dV, dW, bS, bT, bU, bV, dX, dY, z, aI, bW, bX, dZ, d0, q int32
	var bY, bZ, d1, R, d2, d3, d4, d5, d6, F, b0, b1, d7, d8, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, S, cb, aJ, cc, cd, ae, d9, ea, ce int32
	var eb, ec, ed, T, U, cf, cg, ch, ci, cj, ck, cl, ee, cm, ef, cn int32
	var eg, eh, k, r, V, G, s, ei, ej, ek, el, em, aK, co, cp, en int32
	var eo, ep, eq, aL, l, H, n, cq, af, cr, cs, ct, cu, ag, cv, cw int32
	var ah, cx, cy, cz, ai, cA, cB, cC, aj, cD, cE, cF, ak, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, e, er, cP, es, cQ, et, eu, ev, cR, ew int32
	var ex, ey, ez, A, cS, cT, cU, cV, cW, cX, cY, eA, al, cZ, c0, aM int32
	var aN, c1, c2, am, aO, c3, eB, c4, c5, I, eC, eD, c6, c7, c8, c9 int32
	var B, da, eE, W, eF, eG, eH, eI, eJ, f, db, dc, eK, eL, aP, X int32
	var aQ, dd, de, df, dg, dh, eM, aR, an, di, ao, dj, dk, d, ap, dl int32
	var dm, J, aq, dn, do, ar, dp, dq, eN, dr, K, Y, eO, ds, dt int32
	var as, aS, aT int64
	_, _ = dV, eC
	L = 0
	du = m.G0
	b = du - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dv {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	default:
		ds = b
		dt = L
	}
aj:
	m.G0 = ds + 32
	return dt
h:
	eO = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	ds = Y
	dt = eO
	goto aj
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1644(m, l0)
	a = m.M
	Y = K
	goto h
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aq == 0 {
		goto j
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dn {
		goto j
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = do
	if do != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
j:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ar == 0 {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dp {
		goto k
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dq
	if dq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
k:
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eN == 0 {
		K = b
		goto c
	}
	Fn1816(m, 0)
	a = m.M
	dr = m.G1
	Fn1633(m, dr+40698, J, dr+1586)
	a = m.M
	K = b
	goto c
a:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ap == 0 {
		J = d
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dl {
		J = d
		goto d
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dm
	if dm != 0 {
		J = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	J = d
	goto d
f:
	c2 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[10])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[11])))
	if c3 < 1 {
		goto C
	}
	eB = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if eB != 24 {
		goto C
	}
	c4 = m.G1
	c5 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[11]))) = c5
	I = *(*int32)(unsafe.Add(a, uint32(c4+913364+c5<<2)+1140))
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(I))) = aT
	eC = m.Env.PyObject_Init(m, I, am)
	a = m.M
	m.Env.PyObject_GC_Track(m, I)
	a = m.M
	B = I
ak:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aO
	da = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < da {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = da + 1
al:
	eE = m.G2
	W = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[12])))
	eG = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[13])))
	eH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[14])))
	eI = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[15])))
	eJ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[16])))
	f = Fn1815(m, eF, eE+851, eG, B, eH, eI, eJ)
	a = m.M
	if f == 0 {
		X = B
		goto l
	}
	db = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < db {
		goto D
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dc
	if dc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	eK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eL = m.G21
	if eK != eL {
		goto am
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP <= 1073741823 {
		goto an
	}
	aR = f
	an = aP
E:
	if 1073741823 < an {
		goto F
	}
	di = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = di
	if di != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR
	if ao == 0 {
		K = b
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dj {
		K = b
		goto c
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dk
	if dk != 0 {
		K = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	K = b
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if 1073741823 < aN {
		goto f
	}
	c1 = aN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = c1
	if c1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto f
b:
	if e == 0 {
		goto f
	}
	er = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[17])))
	es = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(es)+64))
	if cQ != 0 {
		goto ao
	}
	et = m.Env.PyObject_Call(m, e, cP, int32(0))
	a = m.M
	A = et
H:
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto I
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	cU = 90
	if A == 0 {
		d = cU
		goto a
	}
	cV = Fn1830(m, l0, A, b+28)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cW {
		goto J
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cX
	if cX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	if cV == 1 {
		goto ap
	}
	if cV != 0 {
		d = cU
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(cY)))
	aM = cY
	aN = eA
	goto G
K:
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	e = cN
	goto b
aq:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ah == 0 {
		goto m
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cx {
		goto m
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cy
	if cy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cz
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ai == cz {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cA {
		goto n
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cB
	if cB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cC
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aj == cC {
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cD {
		goto o
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cE
	if cE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = V
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cG
	if ak == cG {
		goto p
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cH {
		goto p
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cI
	if cI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cJ {
		goto q
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cK
	if cK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if s == 0 {
		e = G
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cL {
		e = G
		goto b
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cM
	if cM != 0 {
		e = G
		goto b
	}
	cN = G
	cO = s
	goto K
e:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = H
	if af == 0 {
		goto r
	}
	cr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cr {
		goto r
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cs
	if cs != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
r:
	if l == 0 {
		goto s
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		goto s
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cu
	if cu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	ag = 90
	if n == 0 {
		d = ag
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cv {
		d = ag
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cw
	if cw != 0 {
		d = ag
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	d = ag
	goto a
t:
	ei = m.G31
	if k == ei {
		goto L
	}
	ej = m.G30
	if k == ej {
		goto L
	}
	ek = m.G5
	if k != ek {
		goto ar
	}
L:
	el = m.G31
	aK = base.B2i32(k == el)
as:
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto M
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	if aK < 0 {
		l = r
		H = V
		n = s
		goto e
	}
	if aK != 0 {
		goto aq
	}
	en = m.Env.PyThreadState_Get(m)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn1662(m, en, eo, ep, eq)
	a = m.M
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	l = r
	H = V
	n = s
	goto e
i:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn1608(m, d9)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn1608(m, ea)
	a = m.M
	Fn1608(m, ae)
	a = m.M
	ce = m.G1
	Fn1633(m, ce+40646, 91, ce+1586)
	a = m.M
	Fn1817(m, l1, b+16, b+24, b+20)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ed
	T = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	if T == 0 {
		l = h
		H = i
		n = j
		goto e
	}
	U = Fn1671(m, g, T)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cf {
		goto N
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cg
	if cg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	ch = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ch {
		goto O
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ci
	if ci != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	if U == 0 {
		l = h
		H = i
		n = j
		goto e
	}
	cj = Fn1830(m, l0, U, b+28)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ck {
		goto P
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cl
	if cl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
P:
	if cj == 1 {
		goto at
	}
	if cj != 0 {
		l = h
		H = i
		n = j
		goto e
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cm
	k = ee
	r = h
	V = i
	G = cm
	s = j
	goto t
u:
	cb = m.G1
	Fn1633(m, cb+32783, 91, cb+1586)
	a = m.M
	aJ = 0
	cc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cc {
		ae = aJ
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cd
	if cd != 0 {
		ae = aJ
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	ae = aJ
	goto i
Q:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 1
au:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aH
	bZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bZ + 1
av:
	d1 = m.G2
	R = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[12])))
	d3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[18])))
	d4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[14])))
	d5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[15])))
	d6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[16])))
	F = Fn1815(m, d2, d1+850, d3, q, d4, d5, d6)
	a = m.M
	if F == 0 {
		S = q
		goto u
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b0 {
		goto R
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	if b1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d8 = m.Env.PyList_Extend(m, d7, F)
	a = m.M
	if d8 == -1 {
		ae = F
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b2 {
		goto S
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b3
	if b3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b4
	if h == b4 {
		goto v
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto v
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if i == 0 {
		goto w
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if j == 0 {
		e = g
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		e = g
		goto b
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca == 0 {
		cN = g
		cO = j
		goto K
	}
	e = g
	goto b
aw:
	dZ = m.G4
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	m.Env.PyErr_SetObject(m, d0, bi)
	a = m.M
	d = aB
	goto a
g:
	aI = 90
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bW {
		d = aI
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bX
	if bX != 0 {
		d = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d = aI
	goto a
ax:
	dX = m.G4
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	m.Env.PyErr_SetObject(m, dY, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	z = p
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bJ {
		goto T
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bK
	if bK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aE = dR
ay:
	x = *(*int32)(unsafe.Add(a, uint32(aE)))
	if x == 0 {
		goto az
	}
	dS = m.G5
	if x != dS {
		goto aA
	}
az:
	bL = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if bL != 0 {
		aE = bL
		goto ay
	}
	aF = 0
	h = aF
	i = aF
	j = aF
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bO = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[19])))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[20])))
	if bP < 1 {
		goto U
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if dU != 28 {
		goto U
	}
	bQ = m.G1
	bR = bP + -1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[20]))) = bR
	y = *(*int32)(unsafe.Add(a, uint32(bQ+913364+bR<<2)+1104))
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 0
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = aS
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(y))) = aS
	dV = m.Env.PyObject_Init(m, y, ad)
	a = m.M
	m.Env.PyObject_GC_Track(m, y)
	a = m.M
	q = y
	goto Q
V:
	dI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dJ = m.G43
	if dI == dJ {
		goto aC
	}
	C = 0
	O = o
	a9 = b + 8
	ba = -2147483648
aD:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	t = Fn1631(m, O, a9, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	if C == bb {
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < be {
		goto W
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bf
	if bf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bg
	aB = 90
	if t == bg {
		d = aB
		goto a
	}
	dK = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[21])))
	u = m.Env.X_PyType_Lookup(m, bh, bi)
	a = m.M
	if u == 0 {
		goto aw
	}
	dL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dL)+136))
	if bj != 0 {
		goto aE
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		p = u
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bk + 1
	p = u
X:
	dM = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[22])))
	v = m.Env.X_PyType_Lookup(m, bm, bn)
	a = m.M
	if v == 0 {
		goto ax
	}
	bo = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+136))
	if bp != 0 {
		goto aF
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bq + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	br = bo
	w = v
aH:
	dO = m.G43
	if br == dO {
		goto aI
	}
	D = 0
	P = w
	bw = -2147483648
	bx = b + 8
aJ:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	E = Fn1631(m, P, bx, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	if D == by {
		goto z
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto z
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		goto Y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Y:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bD
	if E == bD {
		z = p
		goto g
	}
	bE = Fn1830(m, l0, E, b+28)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bF {
		goto Z
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bG
	if bG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if bE == 1 {
		goto aK
	}
	if bE != 0 {
		z = p
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aD = dP
	Q = dQ
	g = p
	goto x
ai:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	if l2 != 0 {
		goto aL
	}
	d = 90
	goto a
ah:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	as = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = as
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = as
	ax = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = as
	az = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dH
	if l2 == 0 {
		l = ay
		H = ax
		n = az
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a2 {
		k = l2
		r = ay
		V = ax
		G = a1
		s = az
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a2 + 1
	k = l2
	r = ay
	V = ax
	G = a1
	s = az
	goto t
ag:
	av = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	if l2 == 0 {
		z = av
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a0 {
		aD = l2
		Q = aw
		g = av
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a0 + 1
	aD = l2
	Q = aw
	g = av
	goto x
af:
	dw = m.G5
	if l2 == dw {
		goto aM
	}
	aU = 80
	if l2 == 0 {
		d = aU
		goto a
	}
	dx = m.G1
	dy = m.G10
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	m.Env.PyErr_SetString(m, dz, dx+78268)
	a = m.M
	d = aU
	goto a
aM:
	aV = m.Env.PyList_New(m, int32(0))
	a = m.M
	if aV == 0 {
		J = 89
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aV
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[23])))
	at = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[24])))
	dB = *(*int32)(unsafe.Add(a, uint32(at)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dA, at, dB)
	a = m.M
	if N == aW {
		goto aN
	}
	aY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aY {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aY + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	o = N
	goto V
aN:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto aa
	}
	dC = m.G11
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, aZ, dD)
	a = m.M
	if dE != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = 90
	goto a
aa:
	au = Fn1636(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	if au != 0 {
		o = au
		goto V
	}
	d = 90
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aL:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(a3 < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
		goto f
	}
	a4 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = a4
	aM = l2
	aN = a4
	goto G
aC:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a5 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a5 + 1
aQ:
	a6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a6 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a6 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto ab
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	C = aA
	O = Z
	a9 = b + 4
	ba = 1
	goto aD
aE:
	bl = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, u, t, bh)
	a = m.M
	if bl == 0 {
		d = aB
		goto a
	}
	p = bl
	goto X
aF:
	aa = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, v, t, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	if aa == 0 {
		z = p
		goto g
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	br = dN
	w = aa
	goto aH
aI:
	ab = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bs {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bs + 1
aS:
	bt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bt {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bt + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		goto ac
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	if bv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	D = aC
	P = ab
	bw = 1
	bx = b + 4
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ac == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bH {
		goto A
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bI
	if bI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Y = b
	goto h
aA:
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bM + 1
aU:
	aG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bN {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bN + 1
aV:
	dT = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	h = aG
	i = x
	j = dT
	goto aB
U:
	dW = *(*int32)(unsafe.Add(a, uint32(ad)+152))
	bS = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, ad, 0)
	a = m.M
	if bS != 0 {
		q = bS
		goto Q
	}
	bT = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < bU {
		S = bT
		goto u
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU + 1
	S = bV
	goto u
at:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ef
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cn
	eg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eg
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cn
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	eh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eh
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	Y = b
	goto h
ar:
	em = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aK = em
	goto as
ao:
	eu = m.G1
	ev = m.Env.Py_EnterRecursiveCall(m, eu+19374)
	a = m.M
	if ev != 0 {
		goto ad
	}
	cR = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, e, cP, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cR != 0 {
		A = cR
		goto H
	}
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew != 0 {
		goto ad
	}
	ex = m.G1
	ey = m.G12
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	m.Env.PyErr_SetString(m, ez, ex+55649)
	a = m.M
ad:
	A = 0
	goto H
ap:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto B
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	Y = b
	goto h
am:
	dh = m.Env.PySequence_Tuple(m, f)
	a = m.M
	if dh != 0 {
		goto aW
	}
	J = 93
	goto d
an:
	dg = aP + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dg
	aR = f
	an = dg
	goto E
l:
	aQ = 93
	dd = m.G1
	Fn1633(m, dd+32783, aQ, dd+1586)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < de {
		goto ae
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = df
	if df != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = aQ
	goto a
C:
	eD = *(*int32)(unsafe.Add(a, uint32(am)+152))
	c6 = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, am, 0)
	a = m.M
	if c6 != 0 {
		B = c6
		goto ak
	}
	c7 = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < c8 {
		X = c7
		goto l
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = c8 + 1
	X = c9
	goto l
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = aQ
	goto a
aW:
	eM = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = dh
	an = eM
	goto E
}
func Fn3693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bB, ed, b, c, ee, ef, bC, eg, eh, ei, aF, ej, ek, bD, el, a5 int32
	var em, X, bE, bF, en, eo, ep, bG, bH, eq, bI, k, er, es, a6, a7 int32
	var bJ, bK, bL, bM, Y, bN, bO, D, et, bP, bQ, bR, bS, bT, a8, bU int32
	var eu, a9, ev, Z, bV, bW, ew, ex, ey, bX, l, ez, eA, ba, bb, bY int32
	var bZ, b0, b1, b2, aa, b3, E, b4, i, b5, b6, b7, b8, b9, ca, eB int32
	var eC, eD, eE, eF, eG, eH, q, cb, eI, eJ, ab, cc, cd, ce, cf, cg int32
	var ch, bc, F, ci, cj, ck, eK, aG, cl, cm, bd, j, G, cn, eL, eM int32
	var co, cp, cq, cr, aH, ac, r, eN, cs, be, e, aI, n, eO, eP, ct int32
	var eQ, bf, cu, bg, cv, cw, bh, bi, cx, cy, eR, eS, eT, cz, cA, aJ int32
	var cB, cC, d, aK, cD, eU, eV, cE, cF, aL, cG, eW, bj, aM, cH, eX int32
	var bk, aN, cI, eY, bl, aO, cJ, eZ, cK, bm, cL, cM, ad, e0, e1, e2 int32
	var e3, bn, cN, cO, cP, e4, e5, e6, aP, cQ, aQ, cR, aR, cS, aS, cT int32
	var bo, cU, cV, cW, cX, cY, bp, cZ, ae, af, ag, ah, ai, c0, c1, aT int32
	var f, c2, c3, e7, e8, H, s, aU, e9, bq, p, c4, fa, t, fb, I int32
	var fc, aj, c5, fd, fe, c6, c7, c8, c9, da, db, dc, dd, ak, al, am int32
	var an, ao, aV, de, df, aW, dg, dh, aX, di, dj, aY, dk, dl, aZ, dm int32
	var dn, a0, ff, ap, fg, fh, do, dp, dq, fi, br, fj, aq, dr, ds, fk int32
	var fl, fm, dt, o, fn, fo, bs, bt, du, dv, dw, dx, J, dy, ar, dz int32
	var fp, bu, dA, dB, dC, dD, dE, a1, h, bv, dF, fq, dG, bw, dH, fr int32
	var dI, bx, dJ, fs, dK, by, dL, ft, dM, fu, bz, fv, fw, dN, dO, bA int32
	var a2, a3, a4, as, K, at, L, N, dP, dQ, dR, fx, fy, fz, fA, fB int32
	var au, av, aw, ax, ay, az, aA, dS, aB, aC, aD, aE, O, P, Q, R int32
	var S, T, U, V, W, dT, dU, u, v, w, x, y, z, A, B, C int32
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var g, fC, eb, fD, ec int32
	_, _, _ = e3, e6, fB
	bB = 0
	ed = m.G0
	b = ed - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ee {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
		ec = bB
	}
aj:
	m.G0 = b + 80
	return ec
E:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ec = fD
	goto aj
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3450(m, l0)
	a = m.M
	goto E
a:
	fC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fC == 0 {
		goto b
	}
	eb = m.G1
	Fn3644(m)
	a = m.M
	Fn3437(m, eb+47716, g, eb+1025)
	a = m.M
	goto b
e:
	if u == 0 {
		goto i
	}
	dV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dV {
		goto i
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dW
	if dW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	if z == 0 {
		goto j
	}
	dX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dX {
		goto j
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dY
	if dY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	if y == 0 {
		goto k
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dZ {
		goto k
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d0
	if d0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	if v == 0 {
		goto l
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d1 {
		goto l
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d2
	if d2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if A == 0 {
		goto m
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d3 {
		goto m
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d4
	if d4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	if x == 0 {
		goto n
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d5 {
		goto n
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d6
	if d6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if B == 0 {
		goto o
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d7 {
		goto o
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d8
	if d8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	if C == 0 {
		g = w
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d9 {
		g = w
		goto a
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ea
	if ea != 0 {
		g = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	g = w
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bd
	j = m.Env.PyList_New(m, int32(0))
	a = m.M
	if j != 0 {
		goto ak
	}
	g = 681
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a8
	bU = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[25])))
	a9 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[26])))
	ev = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eu, a9, ev)
	a = m.M
	if Z == 0 {
		goto al
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bV {
		l = Z
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bV + 1
	l = Z
F:
	ez = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eA = m.G43
	if ez == eA {
		goto am
	}
	b2 = b + 52
	aa = l
	b3 = -2147483648
	E = 0
an:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	i = Fn3427(m, aa, b2, b3)
	a = m.M
	if E == b4 {
		goto r
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b5 {
		goto r
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b6
	if b6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	b7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b7 {
		goto G
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b8
	if b8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	b9 = 678
	if i == 0 {
		g = b9
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ca + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	eB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eB
	eG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eG
	eH = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[27])))
	if q == 0 {
		bc = i
		goto ap
	}
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cb {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cb + 1
aq:
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[28])))
	ab = m.Env.PyObject_VectorcallMethod(m, eJ, b+48, int32(-2147483645), q)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cc {
		goto H
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cd
	if cd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ce {
		goto I
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cf
	if cf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cg {
		goto J
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ch
	if ch != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	if ab != 0 {
		goto ar
	}
	bc = 0
ap:
	F = 0
	u = bc
	v = F
	w = 678
	x = F
	y = bc
	z = F
	A = F
	B = F
	C = F
	goto e
s:
	er = *(*int32)(unsafe.Add(a, uint32(k)+4))
	es = m.G43
	if er == es {
		goto as
	}
	Y = k
	bN = b + 52
	bO = -2147483647
	D = 0
at:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	et = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = et
	bP = Fn3427(m, Y, bN, bO)
	a = m.M
	if D == 0 {
		goto t
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bQ {
		goto t
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bR
	if bR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	bS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bS {
		goto K
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bT
	if bT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
K:
	if bP != 0 {
		a8 = bP
		goto q
	}
	g = 677
	goto a
ai:
	if l2 != 0 {
		goto au
	}
	g = 678
	goto a
ah:
	ef = m.G5
	if l2 == ef {
		goto av
	}
	bC = 647
	if l2 == 0 {
		g = bC
		goto a
	}
	eg = m.G1
	eh = m.G10
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	m.Env.PyErr_SetString(m, ei, eg+78268)
	a = m.M
	g = bC
	goto a
av:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ej = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+87)))
	if ek&16 == 0 {
		goto aw
	}
	bD = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[25])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[29])))
	em = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, el, a5, em)
	a = m.M
	if X == 0 {
		goto ax
	}
	bE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bE {
		k = X
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bE + 1
	k = X
	goto s
aw:
	bH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bH {
		a8 = aF
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bH + 1
	eq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a8 = eq
	goto q
ax:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto L
	}
	en = m.G11
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, bF, eo)
	a = m.M
	if ep != 0 {
		goto ay
	}
	g = 677
	goto a
L:
	bG = Fn3440(m, a5)
	a = m.M
	if bG != 0 {
		k = bG
		goto s
	}
	g = 677
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
au:
	bI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bI {
		bd = l2
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bI + 1
	bd = l2
	goto p
as:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bJ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bJ + 1
az:
	bK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bK {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bK + 1
aA:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto M
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	Y = a6
	bN = b + 48
	bO = 2
	D = a7
	goto at
al:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto N
	}
	ew = m.G11
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, bW, ex)
	a = m.M
	if ey != 0 {
		goto aB
	}
	g = 678
	goto a
N:
	bX = Fn3440(m, a9)
	a = m.M
	if bX != 0 {
		l = bX
		goto F
	}
	g = 678
	goto a
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
am:
	ba = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bY {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bY + 1
aC:
	bZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bZ + 1
aD:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b0 {
		goto O
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b1
	if b1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	b2 = b + 48
	aa = ba
	b3 = 1
	E = bb
	goto an
ar:
	ci = Fn3655(m, l0, ab, b+76)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cj {
		goto P
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ck
	if ck != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	if ci == 1 {
		goto aE
	}
	if ci != 0 {
		g = b9
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bd = eK
	goto p
aE:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aG == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cl {
		goto u
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cm
	if cm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto E
ak:
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eL = m.G20
	if cn == eL {
		goto aF
	}
	eM = m.G21
	if cn != eM {
		goto aG
	}
aF:
	co = *(*int32)(unsafe.Add(a, uint32(G)))
	if co <= 1073741823 {
		goto aH
	}
	be = 0
	e = G
	aI = 0
Q:
	n = be
v:
	if aI != 0 {
		goto aI
	}
	eO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eP = m.G20
	ct = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eO != eP {
		goto aJ
	}
	if ct <= n {
		goto f
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(eQ+n<<2)))
	cu = *(*int32)(unsafe.Add(a, uint32(bf)))
	if cu < 1073741824 {
		cw = cu
		bh = bf
		goto R
	}
	bi = bf
S:
	d = bi
	aK = n + 1
aK:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eU = m.G21
	if cD == eU {
		goto aL
	}
	eV = m.G20
	if cD != eV {
		goto aM
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cE != 5 {
		ad = cE
		goto T
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cG {
		bj = cF
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cG + 1
	eW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bj = eW
aN:
	aM = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cH {
		bk = bj
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cH + 1
	eX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bk = eX
aO:
	aN = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cI {
		bl = bk
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cI + 1
	eY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bl = eY
aP:
	aO = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cJ {
		cK = bl
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cJ + 1
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cK = eZ
aQ:
	bm = *(*int32)(unsafe.Add(a, uint32(cK)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if cL <= 1073741823 {
		cV = aL
		cW = cL
		cX = aM
		cY = aN
		bp = bm
		cZ = aO
		goto U
	}
	ae = aL
	af = aM
	ag = aN
	ah = bm
	ai = aO
V:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c0 {
		ak = ae
		al = af
		am = ag
		an = ah
		ao = ai
		goto g
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c1
	if c1 == 0 {
		c8 = ae
		c9 = d
		da = af
		db = ag
		dc = ah
		dd = ai
		goto W
	}
	ak = ae
	al = af
	am = ag
	an = ah
	ao = ai
g:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	if aV == 0 {
		goto w
	}
	de = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < de {
		goto w
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = df
	if df != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
w:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = al
	if aW == 0 {
		goto x
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dg {
		goto x
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dh
	if dh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
x:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = am
	if aX == 0 {
		goto y
	}
	di = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < di {
		goto y
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dj
	if dj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
y:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	if aY == 0 {
		goto z
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dk {
		goto z
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dl
	if dl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = an
	if aZ == 0 {
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dm {
		goto A
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dn
	if dn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
A:
	a0 = 0
	ff = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ap = Fn3627(m, ff, a0, a0)
	a = m.M
	if ap != 0 {
		goto aR
	}
	a2 = a0
	a3 = 685
B:
	a4 = 0
	au = a2
	av = a3
	aw = a4
	ax = e
	ay = a4
	az = a4
	aA = a4
h:
	dS = 0
	O = au
	P = dS
	Q = av
	R = aw
	S = ax
	T = ay
	U = az
	V = aA
	W = dS
C:
	dT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dT {
		u = O
		v = P
		w = Q
		x = R
		y = S
		z = T
		A = U
		B = V
		C = W
		goto e
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dU
	if dU != 0 {
		u = O
		v = P
		w = Q
		x = R
		y = S
		z = T
		A = U
		B = V
		C = W
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	u = O
	v = P
	w = Q
	x = R
	y = S
	z = T
	A = U
	B = V
	C = W
	goto e
c:
	aE = 0
	O = aB
	P = aC
	Q = aD
	R = aE
	S = e
	T = aE
	U = aE
	V = aE
	W = aE
	goto C
aG:
	cq = 683
	cr = 0
	aH = m.Env.PyObject_GetIter(m, G)
	a = m.M
	if aH != 0 {
		goto aS
	}
	ac = 0
	au = cr
	av = cq
	aw = ac
	ax = ac
	ay = ac
	az = ac
	aA = ac
	goto h
aH:
	*(*int32)(unsafe.Add(a, uint32(G))) = co + 1
	cp = 0
	be = cp
	e = G
	aI = cp
	goto Q
aS:
	r = 0
	eN = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(eN)+112))
	if cs == r {
		O = cr
		P = r
		Q = cq
		R = r
		S = aH
		T = r
		U = r
		V = r
		W = r
		goto C
	}
	be = -1
	e = aH
	aI = cs
	goto Q
d:
	dP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dP {
		goto X
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dQ
	if dQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	dR = 0
	fx = Fn3657(m)
	a = m.M
	if fx != 0 {
		au = s
		av = aT
		aw = K
		ax = e
		ay = L
		az = N
		aA = dR
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	fy = m.G1
	fz = m.G25
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, fy+59554, b+32)
	a = m.M
	au = s
	av = aT
	aw = K
	ax = e
	ay = L
	az = N
	aA = dR
	goto h
Y:
	a2 = a0
	a3 = 682
	goto B
Z:
	bA = 0
	au = a1
	av = 681
	aw = h
	ax = e
	ay = bA
	az = bA
	aA = bA
	goto h
f:
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	if aJ == 0 {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cB {
		goto b
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cC
	if cC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto b
aI:
	cx = m.T0[aI].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if cx != 0 {
		d = cx
		aK = n
		goto aK
	}
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto f
	}
	eR = m.G22
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = Fn3473(m, cy, eS)
	a = m.M
	if eT != 0 {
		goto aT
	}
	a2 = 0
	a3 = 683
	goto B
R:
	*(*int32)(unsafe.Add(a, uint32(bh))) = cw + 1
	bi = bh
	goto S
aJ:
	if ct <= n {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e+16+n<<2)))
	cv = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cv {
		bi = bg
		goto S
	}
	cw = cv
	bh = bg
	goto R
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
W:
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
	ak = c8
	al = da
	am = db
	an = dc
	ao = dd
	goto g
aM:
	aT = 683
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto aU
	}
	aB = 0
	aC = d
	aD = aT
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(bp))) = cW + 1
	ae = cV
	af = cX
	ag = cY
	ah = bp
	ai = cZ
	goto V
aV:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cQ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cQ + 1
aW:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cR {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cR + 1
aX:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cS {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cS + 1
aY:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cT {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cT + 1
aZ:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741824 <= cU {
		ae = aP
		af = aQ
		ag = aR
		ah = bo
		ai = aS
		goto V
	}
	cV = aP
	cW = cU
	cX = aQ
	cY = aR
	bp = bo
	cZ = aS
	goto U
T:
	if ad < 6 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	e0 = m.G1
	e1 = m.G25
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, e0+123429, b)
	a = m.M
	aB = 0
	aC = d
	aD = 683
	goto c
aL:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cM == 5 {
		goto aV
	}
	ad = cM
	goto T
a0:
	bn = 0
	cN = 683
	if ad < bn {
		aB = bn
		aC = d
		aD = cN
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	cO = m.G1
	if ad == 1 {
		goto a1
	}
	cP = 30434
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cO + cP
	e4 = m.G25
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, cO+59554, b+16)
	a = m.M
	aB = bn
	aC = d
	aD = cN
	goto c
a1:
	cP = 123923
	goto a2
aU:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c2 {
		goto ab
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c3
	if c3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = *(*int32)(unsafe.Add(a, uint32(e8)+112))
	s = m.T0[H].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if s == 0 {
		aU = 0
		as = e7 + 30434
		K = aU
		at = aU
		L = aU
		N = aU
		goto d
	}
	e9 = m.G1
	bq = 0
	p = m.T0[H].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if p == 0 {
		c4 = 0
		as = e9 + 123923
		K = bq
		at = 1
		L = c4
		N = c4
		goto d
	}
	fa = m.G1
	t = m.T0[H].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if t == 0 {
		as = fa + 30434
		K = bq
		at = 2
		L = p
		N = 0
		goto d
	}
	fb = m.G1
	I = m.T0[H].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if I == 0 {
		as = fb + 30434
		K = bq
		at = 3
		L = p
		N = t
		goto d
	}
	fc = m.G1
	aj = m.T0[H].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aj == 0 {
		as = fc + 30434
		K = I
		at = 4
		L = p
		N = t
		goto d
	}
	c5 = 0
	fd = m.T0[H].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	fe = Fn3658(m, fd, 5)
	a = m.M
	if !(c5 <= fe) {
		O = s
		P = c5
		Q = aT
		R = I
		S = e
		T = p
		U = t
		V = aj
		W = f
		goto C
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c6 {
		ak = s
		al = p
		am = t
		an = aj
		ao = I
		goto g
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c7
	if c7 != 0 {
		ak = s
		al = p
		am = t
		an = aj
		ao = I
		goto g
	}
	c8 = s
	c9 = f
	da = p
	db = t
	dc = aj
	dd = I
	goto W
aR:
	fg = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+84))
	do = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < do {
		goto ac
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dp
	if dp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ac:
	if fh&16777216 != 0 {
		n = aK
		goto v
	}
	dq = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[25])))
	br = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[30])))
	fj = *(*int32)(unsafe.Add(a, uint32(br)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, fi, br, fj)
	a = m.M
	if aq == 0 {
		goto a3
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dr {
		o = aq
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dr + 1
	o = aq
ad:
	fn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fo = m.G43
	if fn == fo {
		goto a4
	}
	J = 0
	dy = -2147483647
	ar = o
	dz = b + 52
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	fp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fp
	bu = Fn3427(m, ar, dz, dy)
	a = m.M
	if J == 0 {
		goto D
	}
	dA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dA {
		goto D
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dB
	if dB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
D:
	dC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dC {
		goto ae
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dD
	if dD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ae:
	dE = 682
	a1 = 0
	if bu == a1 {
		a2 = a1
		a3 = dE
		goto B
	}
	h = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if h == 0 {
		aB = a1
		aC = bu
		aD = dE
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dF {
		dG = bv
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dF + 1
	fq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dG = fq
a6:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = dG
	bw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dH = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dH {
		dI = bw
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dH + 1
	fr = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dI = fr
a7:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = dI
	bx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dJ {
		dK = bx
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dJ + 1
	fs = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dK = fs
a8:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = dK
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dL {
		dM = by
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dL + 1
	ft = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dM = ft
a9:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bu
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = dM
	fu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fu <= bz {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bz + 1
	fv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(fv+bz<<2))) = h
	n = aK
	goto v
a3:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto bb
	}
	fk = m.G11
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, ds, fl)
	a = m.M
	if fm == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	dt = Fn3440(m, br)
	a = m.M
	if dt == 0 {
		goto Y
	}
	o = dt
	goto ad
a4:
	bs = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < du {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = du + 1
bc:
	dv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dv {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dv + 1
bd:
	dw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dw {
		goto af
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dx
	if dx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	J = bt
	dy = 2
	ar = bs
	dz = b + 48
	goto a5
ba:
	fw = m.Env.PyList_Append(m, j, h)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dN {
		goto ag
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dO
	if dO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	if fw == 0 {
		n = aK
		goto v
	}
	goto Z
	goto Z
}
func Fn3710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, dB, b, c, dC, dD, bf, dE, dF, dG, dH, aB, D, dI, bg, aC int32
	var bh, aD, bi, dJ, e, f, g, bj, dK, aE, dL, T, bk, bl, dM, dN int32
	var dO, aF, k, dP, bm, aG, dQ, bn, dR, dS, n, dT, bo, aH, dU, bp int32
	var dV, dW, E, dX, dY, ah, aI, bq, br, bs, bt, U, I, bu, bv, J int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, dZ, ai, bI, bJ int32
	var aJ, aK, aL, bK, bL, aM, aN, K, L, bM, aj, bN, bO, bP, bQ, bR int32
	var bS, bT, ak, bU, bV, v, w, x, bW, bX, bY, bZ, b0, b1, V, y int32
	var z, al, b2, b3, b4, b5, d0, am, F, A, d1, b6, d2, d3, d4, d5 int32
	var d6, aO, b7, b8, aP, d7, b9, aQ, ca, d8, d9, aR, cb, aS, cc, cd int32
	var ea, aT, eb, W, ce, cf, ec, ed, ee, cg, d, ef, ch, aU, eg, ci int32
	var eh, ei, h, N, aV, cj, aW, ej, ck, cl, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, an, cm, ev, ao, aX, cn, j, ew, co, aY, ex int32
	var cp, ey, ez, i, aZ, eA, cq, cr, eB, eC, eD, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, ap, eM, aq, a0, cs, l, G, a1, eN, ct, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, X, B, a2, e0, e1, e2, cu int32
	var e3, e4, e5, cv, a3, a4, a5, a6, cw, Y, cx, cy, cz, cA, cB, cC int32
	var e6, e7, a7, a8, cD, cE, cF, cG, O, cH, Z, cI, aa, cJ, cK, cL int32
	var cM, cN, cO, ar, ab, e8, cP, cQ, ac, ad, a9, o, p, H, q, r int32
	var P, as, cR, cS, cT, cU, cV, cW, cX, cY, cZ, s, ba, e9, c0, c1 int32
	var bb, c2, ae, c3, bc, c4, af, c5, ag, bd, c6, c7, c8, c9, at, da int32
	var db, dc, dd, de, df, Q, au, av, fa, fb, aw, dg, dh, di, dj, dk int32
	var dl, be, t, C, dm, ax, dn, do, dp, dq, dr, ds, R, S, ay, dt int32
	var du, az, dv, dw, aA, dx, dy, fc, dz, fd, dA int32
	_ = fb
	u = 0
	dB = m.G0
	b = dB - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dC {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
		dA = u
	}
aj:
	m.G0 = b + 80
	return dA
J:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dA = fd
	goto aj
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3450(m, l0)
	a = m.M
	goto J
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay == 0 {
		goto i
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dt {
		goto i
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = du
	if du != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
i:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az == 0 {
		goto j
	}
	dv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dv {
		goto j
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dw
	if dw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
j:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aA == 0 {
		goto k
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dx {
		goto k
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dy
	if dy != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
k:
	fc = *(*int32)(unsafe.Add(a, uint32(R)+88))
	if fc == 0 {
		goto b
	}
	dz = m.G1
	Fn3644(m)
	a = m.M
	Fn3437(m, dz+19277, S, dz+1025)
	a = m.M
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al == 0 {
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b2 {
		goto l
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b3
	if b3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	d0 = m.G67
	am = 950
	if b5 == b4 {
		t = l1
		C = am
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d0)))
	if F == A {
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(d1)+84))
	if b6&67108864 == 0 {
		goto ak
	}
	d2 = Fn3633(m, F, A)
	a = m.M
	aR = d2
K:
	if aR == 0 {
		t = l1
		C = am
		goto g
	}
m:
	cb = m.G1
	Fn3437(m, cb+19241, 950, cb+1025)
	a = m.M
	Fn3634(m, l1, b+72, b+68, b+64)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cc {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cc + 1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aS
	cd = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[25])))
	aT = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[31])))
	eb = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ea, aT, eb)
	a = m.M
	if W == 0 {
		goto am
	}
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ce {
		d = W
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ce + 1
	d = W
L:
	ef = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[32])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if ci == 0 {
		goto an
	}
	eh = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, aU, ch)
	a = m.M
	h = eh
ao:
	N = 953
	aV = 0
	if h != 0 {
		goto ap
	}
	cj = 0
	o = cj
	p = d
	H = N
	q = aV
	r = cj
d:
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	if p == as {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cT {
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cU
	if cU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if o == 0 {
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cV {
		goto p
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cW
	if cW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cX {
		goto q
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cY
	if cY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	cZ = *(*int32)(unsafe.Add(a, uint32(P)+92))
	s = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ba
	if s == ba {
		goto aq
	}
	e9 = m.G5
	if s != e9 {
		goto ar
	}
aq:
	if s == 0 {
		goto r
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c0 {
		goto r
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c1
	if c1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	c4 = 0
	af = c4
	c5 = ba
	ag = c4
as:
	Fn3634(m, P, b+28, b+24, b+20)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c6 {
		goto M
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = c7
	if c7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
M:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+92))
	at = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = c5
	if at == c8 {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < da {
		goto s
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = db
	if db != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
s:
	if ag == 0 {
		goto t
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dc {
		goto t
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dd
	if dd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	if af == 0 {
		goto u
	}
	de = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < de {
		goto u
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = df
	if df != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if av == 0 {
		goto N
	}
	fa = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if fa == Q {
		goto N
	}
	fb = m.Env.PyException_SetTraceback(m, av, Q)
	a = m.M
N:
	aw = *(*int32)(unsafe.Add(a, uint32(P)+88))
	*(*int32)(unsafe.Add(a, uint32(P)+88)) = av
	if aw == 0 {
		goto v
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dg {
		goto v
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dh
	if dh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
v:
	if au == 0 {
		goto w
	}
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < di {
		goto w
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dj
	if dj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
w:
	if Q == 0 {
		goto x
	}
	dk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dk {
		goto x
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dl
	if dl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be
	t = P
	C = H
g:
	dm = *(*int32)(unsafe.Add(a, uint32(t)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = V
	if ax == 0 {
		goto y
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dn {
		goto y
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = do
	if do != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
y:
	if y == 0 {
		goto z
	}
	dp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dp {
		goto z
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dq
	if dq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if z == 0 {
		R = t
		S = C
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dr {
		R = t
		S = C
		goto c
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ds
	if ds != 0 {
		R = t
		S = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	R = t
	S = C
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bX {
		goto P
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	if n == bZ {
		V = e
		y = f
		z = g
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b0 {
		V = e
		y = f
		z = g
		goto e
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b1
	if b1 != 0 {
		V = e
		y = f
		z = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	V = e
	y = f
	z = g
	goto e
a:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	V = v
	y = w
	z = x
	goto e
at:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == 0 {
		v = e
		w = f
		x = g
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bU {
		v = e
		w = f
		x = g
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bV
	if bV != 0 {
		v = e
		w = f
		x = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	v = e
	w = f
	x = g
	goto a
A:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aN
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	if aj == bN {
		goto B
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bO {
		goto B
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bP
	if bP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	if K == 0 {
		goto C
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bQ {
		goto C
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bR
	if bR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
C:
	if L == 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bT
	if bT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto b
ai:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bK
	if l2 == bK {
		v = aJ
		w = aK
		x = aL
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bL {
		aM = l2
		aN = aJ
		K = aK
		L = aL
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bL + 1
	aM = l2
	aN = aJ
	K = aK
	L = aL
	goto A
ah:
	dD = m.G5
	if l2 == dD {
		goto au
	}
	bf = 947
	if l2 == 0 {
		R = l1
		S = bf
		goto c
	}
	dE = m.G1
	dF = m.G10
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	m.Env.PyErr_SetString(m, dG, dE+78268)
	a = m.M
	R = l1
	S = bf
	goto c
au:
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aB = dH
av:
	D = *(*int32)(unsafe.Add(a, uint32(aB)))
	if D == 0 {
		goto aw
	}
	dI = m.G5
	if D != dI {
		goto ax
	}
aw:
	bg = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if bg != 0 {
		aB = bg
		goto av
	}
	aC = 0
	e = aC
	f = aC
	g = aC
ay:
	bj = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[25])))
	aE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[33])))
	dL = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dK, aE, dL)
	a = m.M
	if T == 0 {
		goto az
	}
	bk = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bk {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bk + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	k = T
aB:
	dP = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[32])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bn == 0 {
		goto aC
	}
	dR = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, aG, bm)
	a = m.M
	n = dR
aD:
	if n == 0 {
		goto O
	}
	dT = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[34])))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bp == 0 {
		goto aE
	}
	dV = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, aH, bo)
	a = m.M
	E = dV
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	if E == 0 {
		goto O
	}
	dX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dY = m.G43
	if dX == dY {
		goto aG
	}
	U = k
	I = 0
	bu = b + 36
	bv = -2147483646
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	J = Fn3427(m, U, bu, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	if I == 0 {
		goto D
	}
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		goto D
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	if bx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto Q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto R
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bC {
		goto S
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bD
	if bD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bE
	if J == bE {
		goto at
	}
	bF = Fn3655(m, l0, J, b+76)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		goto T
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
T:
	if bF == 1 {
		goto aI
	}
	if bF != 0 {
		v = e
		w = f
		x = g
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aM = dZ
	aN = e
	K = f
	L = g
	goto A
ax:
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bh + 1
aJ:
	aD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bi {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bi + 1
aK:
	dJ = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	e = D
	f = aD
	g = dJ
	goto ay
az:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aL
	}
	dM = m.G11
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_GivenExceptionMatches(m, bl, dN)
	a = m.M
	if dO == 0 {
		v = e
		w = f
		x = g
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	aF = Fn3440(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	if aF == 0 {
		v = e
		w = f
		x = g
		goto a
	}
	k = aF
	goto aB
aC:
	dS = m.Env.PyObject_GetAttr(m, aG, bm)
	a = m.M
	n = dS
	goto aD
aE:
	dW = m.Env.PyObject_GetAttr(m, aH, bo)
	a = m.M
	E = dW
	goto aF
aG:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bq {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bq + 1
aM:
	br = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < br {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = br + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto U
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	U = ah
	I = aI
	bu = b + 32
	bv = 3
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bI {
		goto E
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bJ
	if bJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto J
ak:
	d3 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+84))
	if -1 < d4 {
		goto h
	}
	if -1 < b6 {
		goto h
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(F)+84))
	if d5&1073741824 == 0 {
		goto h
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if d6&64 == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(F)+172))
	if aO == 0 {
		goto aO
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if b7 < 1 {
		t = l1
		C = am
		goto g
	}
	b8 = b7
	aP = aO + 16
aP:
	d7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if d7 == A {
		goto m
	}
	b9 = b8 + -1
	if b9 == 0 {
		t = l1
		C = am
		goto g
	}
	b8 = b9
	aP = aP + 4
	goto aP
h:
	d9 = m.Env.PyErr_GivenExceptionMatches(m, F, A)
	a = m.M
	aR = d9
	goto K
aO:
	aQ = F
aQ:
	if aQ == 0 {
		goto aR
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aQ)+128))
	if ca != A {
		aQ = ca
		goto aQ
	}
	goto m
aR:
	d8 = m.G14
	aR = base.B2i32(A == d8)
	goto K
f:
	a9 = 0
	o = ac
	p = a9
	H = ad
	q = a9
	r = a9
	goto d
V:
	ac = 0
	ad = 952
	goto f
am:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto aS
	}
	ec = m.G11
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, cf, ed)
	a = m.M
	if ee == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	cg = Fn3440(m, aT)
	a = m.M
	if cg == 0 {
		goto V
	}
	d = cg
	goto L
an:
	ei = m.Env.PyObject_GetAttr(m, aU, ch)
	a = m.M
	h = ei
	goto ao
ap:
	aW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ej = m.G17
	if aW != ej {
		goto aT
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if ck <= 1073741823 {
		goto aU
	}
	j = h
F:
	ew = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[34])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cp == 0 {
		goto aV
	}
	ey = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, aY, co)
	a = m.M
	i = ey
aW:
	if i != 0 {
		goto aX
	}
	o = j
	p = d
	H = N
	q = aV
	r = 0
	goto d
W:
	if 1073741823 < aX {
		j = ao
		goto F
	}
	cn = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		j = ao
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = ao
	goto F
aT:
	ek = m.G36
	if aW != ek {
		goto aY
	}
	el = m.G36
	em = *(*int32)(unsafe.Add(a, uint32(el)+44))
	en = m.T0[em].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	an = en
X:
	if an != 0 {
		goto aZ
	}
	cm = 0
	o = cm
	p = d
	H = N
	q = h
	r = cm
	goto d
aU:
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	ao = h
	aX = cl
	goto W
aY:
	eo = m.G35
	if aW == eo {
		ep = m.G35
		eq = *(*int32)(unsafe.Add(a, uint32(ep)+44))
		er = m.T0[eq].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		an = er
		goto X
	}
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[35])))
	eu = m.Env.PyObject_Format(m, h, et)
	a = m.M
	an = eu
	goto X
aZ:
	ev = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = an
	aX = ev
	goto W
aV:
	ez = m.Env.PyObject_GetAttr(m, aY, co)
	a = m.M
	i = ez
	goto aW
aX:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eA = m.G17
	if aZ != eA {
		goto a0
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if cq <= 1073741823 {
		goto a1
	}
	l = i
G:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eN = m.G17
	if a1 != eN {
		goto a2
	}
	ct = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ct {
		B = G
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ct + 1
	eO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = eO
H:
	if X == 0 {
		o = j
		p = d
		H = N
		q = aV
		r = l
		goto d
	}
	B = X
a3:
	a2 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	cu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a3 = 25
	a4 = 31
	a5 = 2
	a6 = 7
	cw = *(*int32)(unsafe.Add(a, uint32(B)+16))
	Y = Fn3679(m, b+32, 6, e3+e4+e5+23, cv<<(uint(a3)%32)>>(uint(a4)%32)+int32(uint32(cv)>>(uint(a5)%32))&a6|(cu<<(uint(a3)%32)>>(uint(a4)%32)+int32(uint32(cu)>>(uint(a5)%32))&a6)|(cw<<(uint(a3)%32)>>(uint(a4)%32)+int32(uint32(cw)>>(uint(a5)%32))&a6))
	a = m.M
	if Y != 0 {
		goto a4
	}
	o = j
	p = d
	H = N
	q = B
	r = l
	goto d
Y:
	if 1073741823 < a0 {
		l = aq
		goto G
	}
	cs = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cs
	if cs != 0 {
		l = aq
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = aq
	goto G
a0:
	eB = m.G36
	if aZ != eB {
		goto a5
	}
	eC = m.G36
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+44))
	eE = m.T0[eD].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ap = eE
Z:
	if ap != 0 {
		goto a6
	}
	o = j
	p = d
	H = N
	q = i
	r = 0
	goto d
a1:
	cr = cq + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	aq = i
	a0 = cr
	goto Y
a5:
	eF = m.G35
	if aZ == eF {
		eG = m.G35
		eH = *(*int32)(unsafe.Add(a, uint32(eG)+44))
		eI = m.T0[eH].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		ap = eI
		goto Z
	}
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[35])))
	eL = m.Env.PyObject_Format(m, i, eK)
	a = m.M
	ap = eL
	goto Z
a6:
	eM = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = ap
	a0 = eM
	goto Y
a2:
	eP = m.G36
	if a1 == eP {
		eQ = m.G36
		eR = *(*int32)(unsafe.Add(a, uint32(eQ)+44))
		eS = m.T0[eR].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		X = eS
		goto H
	}
	eT = m.G35
	if a1 == eT {
		eU = m.G35
		eV = *(*int32)(unsafe.Add(a, uint32(eU)+44))
		eW = m.T0[eV].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		X = eW
		goto H
	}
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[35])))
	eZ = m.Env.PyObject_Format(m, G, eY)
	a = m.M
	X = eZ
	goto H
a4:
	cx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cx {
		goto aa
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cy
	if cy != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto ab
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	cB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cB {
		goto ac
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cC
	if cC != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e7 = m.G43
	if e6 == e7 {
		goto a7
	}
	O = 0
	cH = b + 16
	Z = d
	cI = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	aa = Fn3427(m, Z, cH, cI)
	a = m.M
	if O == 0 {
		goto I
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cJ {
		goto I
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cK
	if cK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	cL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cL {
		goto ad
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cM
	if cM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ad:
	cN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cN {
		goto ae
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cO
	if cO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ae:
	ar = 952
	if aa != 0 {
		goto a9
	}
	ac = 0
	ad = ar
	goto f
a7:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cD {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cD + 1
ba:
	cE = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cE {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cE + 1
bb:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cF {
		goto af
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cG
	if cG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	O = a8
	cH = b + 12
	Z = a7
	cI = 2
	goto a8
a9:
	ab = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn3472(m, aa, ab, ab, e8)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cP {
		ac = ab
		ad = ar
		goto f
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cQ
	if cQ != 0 {
		ac = ab
		ad = ar
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ac = ab
	ad = ar
	goto f
ar:
	bb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < c2 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = c2 + 1
bc:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ae != 0 {
		goto bd
	}
	bc = 0
ag:
	af = bc
	c5 = s
	ag = bb
	goto as
bd:
	c3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c3 {
		bc = ae
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = c3 + 1
	bc = ae
	goto ag
}
func Fn6293(m *base.Module) int32 {
	a := m.M
	var aY, b, W, c, j, aZ, a0, a1, a2, a3, a4, a5, a6, X, F, a7 int32
	var a8, a9, ba, bb, Y, t, bc, bd, be, bf, bg, bh, Z, G, bi, bj int32
	var bk, bl, bm, aa, z, bn, bo, bp, bq, br, bs, ab, d, bt, bu, bv int32
	var bw, bx, by, ac, bz, bA, bB, bC, bD, bE, bF, bG, ad, H, bH, bI int32
	var bJ, bK, bL, ae, k, bM, bN, bO, bP, bQ, bR, bS, bT, af, l, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, ag, e, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, ah, ai, aj, ca, cb, cc, cd, ak, A, ce, al, cf, cg, ch, ci int32
	var am, I, cj, ck, cl, cm, cn, an, J, co, cp, cq, cr, cs, ao, K int32
	var ct, cu, cv, cw, cx, ap, B, cy, cz, cA, cB, cC, cD, aq, f, cE int32
	var cF, cG, ar, as, cH, cI, cJ, cK, cL, cM, cN, cO, cP, at, L, cQ int32
	var cR, cS, cT, cU, au, N, cV, cW, cX, cY, cZ, av, O, c0, c1, c2 int32
	var c3, c4, aw, n, c5, c6, c7, c8, c9, da, db, dc, ax, o, dd, de int32
	var df, dg, dh, di, dj, dk, ay, u, dl, dm, dn, do, dp, dq, dr, az int32
	var P, ds, dt, du, dv, dw, aA, p, dx, dy, dz, dA, dB, dC, dD, dE int32
	var aB, C, dF, dG, dH, dI, dJ, dK, aC, D, dL, dM, dN, dO, dP, dQ int32
	var aD, Q, dR, dS, dT, dU, dV, aE, R, dW, dX, dY, dZ, d0, aF, h int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, aG, v, eb, ec, ed, ee int32
	var ef, eg, eh, aH, w, ei, ej, ek, el, em, en, eo, aI, x, ep, eq int32
	var er, es, et, eu, ev, aJ, q, ew, ex, ey, ez, eA, eB, eC, eD, aK int32
	var r, eE, eF, eG, eH, eI, eJ, eK, eL, aL, i, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, eU, aM, g, eV, eW, eX, eY, aN, eZ, e0, e1, e2, e3 int32
	var e4, e5, aO, E, e6, e7, e8, e9, fa, fb, aP, y, fc, fd, fe, ff int32
	var fg, fh, fi, aQ, s, fj, fk, fl, fm, fn, fo, fp, aR, S, fq, fr int32
	var fs, ft, fu, aS, aT, aU, U, aV, V, aW, aX, T int32
	var fv, fw int64
	aY = m.G0
	b = aY - 224
	m.G0 = b
	W = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		T = W
		goto b
	}
	j = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[45])))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	X = Fn6320(m, b+156, b+160, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47]))) = X
	if X == 0 {
		goto a
	}
	F = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[44])))
	ba = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[49])))
	bb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[50])))
	Y = Fn6320(m, b+152, b+160, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[51]))) = Y
	if Y == 0 {
		goto a
	}
	t = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bc
	fv = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fv
	bd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[55])))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[56])))
	Z = Fn6320(m, b+148, b+160, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[57]))) = Z
	if Z == 0 {
		goto a
	}
	G = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[44])))
	bl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[59])))
	bm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[60])))
	aa = Fn6320(m, b+144, b+160, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[61]))) = aa
	if aa == 0 {
		goto a
	}
	z = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[44])))
	br = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[64])))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[65])))
	ab = Fn6320(m, b+140, b+160, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[66]))) = ab
	if ab == 0 {
		goto a
	}
	d = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = by
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ac
	bz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	ad = Fn6320(m, b+136, b+160, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79]))) = ad
	if ad == 0 {
		goto a
	}
	H = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[44])))
	bK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[72])))
	bL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[82])))
	ae = Fn6320(m, b+132, b+160, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[83]))) = ae
	if ae == 0 {
		goto a
	}
	k = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	bT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	af = Fn6320(m, b+128, b+160, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[88]))) = af
	if af == 0 {
		goto a
	}
	l = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86])))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	ag = Fn6320(m, b+124, b+160, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[90]))) = ag
	if ag == 0 {
		goto a
	}
	e = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b9
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aj
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	ak = Fn6320(m, b+120, b+160, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99]))) = ak
	if ak == 0 {
		goto a
	}
	A = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ce
	al = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = al
	cf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44])))
	ch = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[94])))
	ci = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[102])))
	am = Fn6320(m, b+116, b+160, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103]))) = am
	if am == 0 {
		goto a
	}
	I = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[44])))
	cm = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[100])))
	cn = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[106])))
	an = Fn6320(m, b+112, b+160, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[107]))) = an
	if an == 0 {
		goto a
	}
	J = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[44])))
	cr = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[95])))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[109])))
	ao = Fn6320(m, b+108, b+160, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[110]))) = ao
	if ao == 0 {
		goto a
	}
	K = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[44])))
	cw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[96])))
	cx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[112])))
	ap = Fn6320(m, b+104, b+160, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[113]))) = ap
	if ap == 0 {
		goto a
	}
	B = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	cC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[115])))
	cD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[116])))
	aq = Fn6320(m, b+100, b+160, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[117]))) = aq
	if aq == 0 {
		goto a
	}
	f = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cG
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = as
	cH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	cO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	cP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	at = Fn6320(m, b+96, b+160, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129]))) = at
	if at == 0 {
		goto a
	}
	L = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[44])))
	cT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[121])))
	cU = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[132])))
	au = Fn6320(m, b+92, b+160, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[133]))) = au
	if au == 0 {
		goto a
	}
	N = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[44])))
	cY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[122])))
	cZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[135])))
	av = Fn6320(m, b+88, b+160, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[136]))) = av
	if av == 0 {
		goto a
	}
	O = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[44])))
	c3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[139])))
	c4 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[140])))
	aw = Fn6320(m, b+84, b+160, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[141]))) = aw
	if aw == 0 {
		goto a
	}
	n = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	db = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[144])))
	dc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	ax = Fn6320(m, b+80, b+160, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[146]))) = ax
	if ax == 0 {
		goto a
	}
	o = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = de
	df = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	dj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148])))
	dk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
	ay = Fn6320(m, b+76, b+160, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150]))) = ay
	if ay == 0 {
		goto a
	}
	u = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	dq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[153])))
	dr = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[154])))
	az = Fn6320(m, b+72, b+160, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155]))) = az
	if az == 0 {
		goto a
	}
	P = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[44])))
	dv = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[157])))
	dw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[158])))
	aA = Fn6320(m, b+68, b+160, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[159]))) = aA
	if aA == 0 {
		goto a
	}
	p = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44])))
	dD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[163])))
	dE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[164])))
	aB = Fn6320(m, b+64, b+160, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[165]))) = aB
	if aB == 0 {
		goto a
	}
	C = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[44])))
	dJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[153])))
	dK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[167])))
	aC = Fn6320(m, b+60, b+160, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[168]))) = aC
	if aC == 0 {
		goto a
	}
	D = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[44])))
	dP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[170])))
	dQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[171])))
	aD = Fn6320(m, b+56, b+160, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[172]))) = aD
	if aD == 0 {
		goto a
	}
	Q = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[44])))
	dU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[153])))
	dV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[174])))
	aE = Fn6320(m, b+52, b+160, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[175]))) = aE
	if aE == 0 {
		goto a
	}
	R = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[44])))
	dZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[177])))
	d0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[178])))
	aF = Fn6320(m, b+48, b+160, dY, dZ, d0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[179]))) = aF
	if aF == 0 {
		goto a
	}
	h = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	d9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	ea = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	aG = Fn6320(m, b+44, b+160, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183]))) = aG
	if aG == 0 {
		goto a
	}
	v = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[44])))
	eg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[185])))
	eh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[186])))
	aH = Fn6320(m, b+40, b+160, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[187]))) = aH
	if aH == 0 {
		goto a
	}
	w = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = el
	em = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	en = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[185])))
	eo = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[189])))
	aI = Fn6320(m, b+36, b+160, em, en, eo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[190]))) = aI
	if aI == 0 {
		goto a
	}
	x = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = er
	es = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = es
	et = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[44])))
	eu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[185])))
	ev = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[192])))
	aJ = Fn6320(m, b+32, b+160, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[193]))) = aJ
	if aJ == 0 {
		goto a
	}
	q = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[44])))
	eC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[195])))
	eD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[196])))
	aK = Fn6320(m, b+28, b+160, eB, eC, eD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[197]))) = aK
	if aK == 0 {
		goto a
	}
	r = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[44])))
	eK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[195])))
	eL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[196])))
	aL = Fn6320(m, b+24, b+160, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[199]))) = aL
	if aL == 0 {
		goto a
	}
	i = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	eT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[195])))
	eU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[201])))
	aM = Fn6320(m, b+20, b+160, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[202]))) = aM
	if aM == 0 {
		goto a
	}
	g = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eY
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aN
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205])))
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[206])))
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e5
	aO = Fn6320(m, b+16, b+160, e2, e3, e4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[208]))) = aO
	if aO == 0 {
		goto a
	}
	E = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[44])))
	fa = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[211])))
	fb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[212])))
	aP = Fn6320(m, b+12, b+160, e9, fa, fb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[213]))) = aP
	if aP == 0 {
		goto a
	}
	y = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[44])))
	fh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[157])))
	fi = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[216])))
	aQ = Fn6320(m, b+8, b+160, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[217]))) = aQ
	if aQ == 0 {
		goto a
	}
	s = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fj
	fw = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fw
	fk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[44])))
	fo = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[163])))
	fp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[219])))
	aR = Fn6320(m, b+4, b+160, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[220]))) = aR
	if aR == 0 {
		goto a
	}
	S = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[44])))
	ft = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[222])))
	fu = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[223])))
	aS = Fn6320(m, b, b+160, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[224]))) = aS
	if aS == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		T = 0
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	U = 0
	if aU == U {
		aX = U
		goto c
	}
	T = U
b:
	m.G0 = b + 224
	return T
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	T = aX
	goto b
a:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		T = W
		goto b
	}
	V = -1
	aW = aV + V
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		T = V
		goto b
	}
	aX = V
	goto c
}
func Fn9319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, cS, c, cT, O, P, ai, Q, cU, cV, s, H, cW, cX, cY, I int32
	var aj, b, ak, al, am, cZ, an, c0, J, c1, c2, c3, ao, ap, c4, aq int32
	var ar, c5, as, c6, at, c7, c8, c9, da, au, db, av, dc, aw, dd, de int32
	var df, dg, ax, ay, dh, R, di, y, az, aA, dj, dk, dl, aB, e, dm int32
	var aC, dn, aD, do, dp, f, aE, aF, dq, dr, S, T, aG, aH, aI, aJ int32
	var w, z, aK, aL, U, t, aM, aN, aO, aP, ds, aQ, dt, aR, du, dv int32
	var aS, aT, aU, aV, u, dw, aW, dx, aX, dy, dz, aY, aZ, a0, a1, dA int32
	var a2, dB, a3, dC, dD, dE, dF, a4, a5, a6, a7, dG, a8, dH, dI, a9 int32
	var dJ, ba, dK, bb, dL, dM, dN, dO, bc, V, dP, dQ, g, dR, bd, dS int32
	var be, dT, dU, h, K, bf, dV, dW, W, X, bg, bh, bi, bj, Y, bk int32
	var A, bl, dX, dY, n, bm, bn, dZ, bo, d0, bp, d1, d2, o, bq, br int32
	var d3, bs, d4, bt, d5, d6, bu, bv, bw, d7, bx, d8, by, d9, ea, eb int32
	var ec, bz, bA, bB, ed, ee, p, ef, bC, eg, bD, eh, ei, i, bE, bF int32
	var ej, ek, Z, aa, bG, bH, bI, bJ, bK, B, ab, bL, bM, C, bN, bO int32
	var el, em, L, bP, bQ, bR, bS, bT, bU, en, bV, eo, bW, ep, eq, er int32
	var es, bX, bY, bZ, b0, et, b1, eu, ev, b2, ew, b3, ex, b4, ey, ez int32
	var eA, eB, b5, eC, b6, eD, b7, eE, eF, eG, eH, b8, eI, b9, eJ, ca int32
	var eK, eL, eM, eN, cb, eO, cc, eP, cd, eQ, eR, eS, eT, ce, eU, eV int32
	var q, eW, cf, eX, cg, eY, eZ, j, ch, ci, e0, e1, ac, ad, cj, ck int32
	var cl, cm, cn, D, ae, co, cp, v, cq, cr, e2, cs, e3, ct, e4, e5 int32
	var cu, cv, cw, e6, cx, e7, cy, e8, e9, fa, fb, cz, fc, cA, fd, cB int32
	var fe, ff, fg, fh, cC, cD, cE, cF, cG, cH, k, l, r, cI, cJ, cK int32
	var cL, E, F, cM, cN, af, ag, d, cO, x, N, cP, cQ, cR, G int32
	var fi int64
	_, _ = cY, c3
	ah = 0
	cS = m.G0
	c = cS - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ah
	cT = m.G1
	fi = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fi
	if l3 == ah {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto b
	}
	if O == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 103078
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J + 123923
	c1 = m.G10
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, J+123345, c)
	a = m.M
b:
	cR = m.G1
	Fn8947(m, cR+101347, 423, cR+967)
	a = m.M
	G = 0
d:
	m.G0 = c + 64
	return G
i:
	ar = 0
	if ar <= aq {
		goto M
	}
	d = 424
a:
	cO = m.G1
	Fn8947(m, cO+101347, d, cO+967)
	a = m.M
	x = ar
j:
	N = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if N == 0 {
		G = x
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cP {
		G = x
		goto d
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cQ
	if cQ != 0 {
		G = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	G = x
	goto d
N:
	c4 = m.Env.PyObject_SetAttr(m, b, am, al)
	a = m.M
	aq = c4
	goto i
O:
	if s == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
e:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[226])))
	am = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[227])))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(cZ)+76))
	if an == 0 {
		goto N
	}
	c0 = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, b, am, al)
	a = m.M
	aq = c0
	goto i
g:
	if l2 != 1 {
		goto L
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I
	b = I
	goto e
h:
	Q = 0
	cU = m.G1
	cV = Fn9245(m, l3, l1+l2<<2, c+56, Q, c+52, l2, O, cU+103078, Q)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cV < Q {
		goto O
	}
	if l2 != 0 {
		b = s
		goto e
	}
	if s != 0 {
		b = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H + 103078
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H + 123923
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, H+123345, c+32)
	a = m.M
	goto b
K:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P
	goto h
M:
	c5 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[228])))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(c6)+76))
	if at == 0 {
		goto R
	}
	c7 = m.G30
	c8 = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, b, as, c7)
	a = m.M
	au = c8
S:
	if 0 <= au {
		goto T
	}
	d = 425
	goto a
R:
	c9 = m.G30
	da = m.Env.PyObject_SetAttr(m, b, as, c9)
	a = m.M
	au = da
	goto S
T:
	db = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[229])))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(dc)+76))
	if aw == 0 {
		goto U
	}
	dd = m.G30
	de = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, b, av, dd)
	a = m.M
	ax = de
V:
	if 0 <= ax {
		goto W
	}
	d = 426
	goto a
U:
	df = m.G30
	dg = m.Env.PyObject_SetAttr(m, b, av, df)
	a = m.M
	ax = dg
	goto V
W:
	ay = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[230])))
	R = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[231])))
	di = *(*int32)(unsafe.Add(a, uint32(R)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, dh, R, di)
	a = m.M
	if y == 0 {
		goto X
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		e = y
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = az + 1
	e = y
k:
	dm = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[232])))
	dn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if aD == 0 {
		goto Y
	}
	do = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, e, aC)
	a = m.M
	f = do
Z:
	if f != 0 {
		goto aa
	}
	E = e
	F = 427
l:
	cM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cM {
		d = F
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cN
	if cN != 0 {
		d = F
		goto a
	}
	af = E
	ag = F
m:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	d = ag
	goto a
X:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto n
	}
	dj = m.G11
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_GivenExceptionMatches(m, aA, dk)
	a = m.M
	if dl != 0 {
		goto ab
	}
	d = 427
	goto a
n:
	aB = Fn8967(m, R)
	a = m.M
	if aB != 0 {
		e = aB
		goto k
	}
	d = 427
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
Y:
	dp = m.Env.PyObject_GetAttr(m, e, aC)
	a = m.M
	f = dp
	goto Z
aa:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dr = m.G43
	if dq == dr {
		goto ac
	}
	w = 0
	z = f
	aK = c + 60
	aL = -2147483648
ad:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	t = Fn8957(m, z, aK, aL, U)
	a = m.M
	if w == U {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto p
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	if t != 0 {
		goto ae
	}
	d = 427
	goto a
ac:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aG + 1
af:
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aH + 1
ag:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	w = T
	z = S
	aK = c + 56
	aL = 1
	goto ad
ae:
	ds = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[233])))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(dt)+76))
	if aR == 0 {
		goto ah
	}
	du = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, b, aQ, t)
	a = m.M
	aS = du
ai:
	aT = 0
	if aT <= aS {
		goto aj
	}
	k = aT
	l = 427
	r = t
c:
	cI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cI {
		goto r
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cJ
	if cJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if k == 0 {
		d = l
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cK {
		d = l
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cL
	if cL == 0 {
		af = k
		ag = l
		goto m
	}
	d = l
	goto a
ah:
	dv = m.Env.PyObject_SetAttr(m, b, aQ, t)
	a = m.M
	aS = dv
	goto ai
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto s
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = m.Env.PyList_New(m, int32(0))
	a = m.M
	if u == 0 {
		d = 428
		goto a
	}
	dw = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[234])))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(dx)+76))
	if aX == 0 {
		goto ak
	}
	dy = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, b, aW, u)
	a = m.M
	aY = dy
al:
	aZ = 0
	if aZ <= aY {
		goto am
	}
	k = aZ
	l = 428
	r = u
	goto c
ak:
	dz = m.Env.PyObject_SetAttr(m, b, aW, u)
	a = m.M
	aY = dz
	goto al
am:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto t
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	dA = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[235])))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(dB)+76))
	if a3 == 0 {
		goto an
	}
	dC = m.G5
	dD = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, b, a2, dC)
	a = m.M
	a4 = dD
ao:
	if 0 <= a4 {
		goto ap
	}
	d = 429
	goto a
an:
	dE = m.G5
	dF = m.Env.PyObject_SetAttr(m, b, a2, dE)
	a = m.M
	a4 = dF
	goto ao
ap:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[226])))
	a7 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[236])))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dG)+76))
	if a8 == 0 {
		goto aq
	}
	dH = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, b, a7, a6)
	a = m.M
	a9 = dH
ar:
	if 0 <= a9 {
		goto as
	}
	d = 430
	goto a
aq:
	dI = m.Env.PyObject_SetAttr(m, b, a7, a6)
	a = m.M
	a9 = dI
	goto ar
as:
	dJ = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[237])))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dK)+76))
	if bb == 0 {
		goto at
	}
	dL = m.G5
	dM = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, b, ba, dL)
	a = m.M
	bc = dM
au:
	if 0 <= bc {
		goto av
	}
	d = 433
	goto a
at:
	dN = m.G5
	dO = m.Env.PyObject_SetAttr(m, b, ba, dN)
	a = m.M
	bc = dO
	goto au
av:
	V = 434
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[238])))
	g = Fn8951(m, dQ)
	a = m.M
	if g == 0 {
		d = V
		goto a
	}
	dR = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[239])))
	dS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if be == 0 {
		goto aw
	}
	dT = m.T0[be].(func(*base.Module, int32, int32) int32)(m, g, bd)
	a = m.M
	h = dT
ax:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto ay
	}
	if 1073741823 < K {
		goto u
	}
	bf = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	dV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dW = m.G43
	if dV == dW {
		goto az
	}
	Y = 0
	bk = c + 60
	A = h
	bl = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Y
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dY
	n = Fn8957(m, A, bk, bl, 0)
	a = m.M
	Fn8899(m, Y)
	a = m.M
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
	if n == 0 {
		d = V
		goto a
	}
	dZ = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[241])))
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bp == 0 {
		goto aB
	}
	d1 = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, n, bo)
	a = m.M
	o = d1
aC:
	if o != 0 {
		goto aD
	}
	k = 0
	l = 434
	r = n
	goto c
aw:
	dU = m.Env.PyObject_GetAttr(m, g, bd)
	a = m.M
	h = dU
	goto ax
w:
	k = 0
	l = bB
	r = b
	goto c
ay:
	if 1073741823 < K {
		d = V
		goto a
	}
	cG = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	cH = 434
	if cG != 0 {
		d = cH
		goto a
	}
	af = g
	ag = cH
	goto m
az:
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bg {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bg + 1
aE:
	bh = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bh {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bh + 1
aF:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto x
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	Y = X
	bk = c + 56
	A = W
	bl = 2
	goto aA
aB:
	d2 = m.Env.PyObject_GetAttr(m, n, bo)
	a = m.M
	o = d2
	goto aC
aD:
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		goto y
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	d3 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[242])))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(d4)+76))
	if bt == 0 {
		goto aG
	}
	d5 = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, b, bs, o)
	a = m.M
	bu = d5
aH:
	if 0 <= bu {
		goto aI
	}
	E = o
	F = 434
	goto l
aG:
	d6 = m.Env.PyObject_SetAttr(m, b, bs, o)
	a = m.M
	bu = d6
	goto aH
aI:
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bv {
		goto z
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bw
	if bw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	d7 = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[243])))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	by = *(*int32)(unsafe.Add(a, uint32(d8)+76))
	if by == 0 {
		goto aJ
	}
	d9 = m.G5
	ea = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, b, bx, d9)
	a = m.M
	bz = ea
aK:
	if 0 <= bz {
		goto aL
	}
	d = 435
	goto a
aJ:
	eb = m.G5
	ec = m.Env.PyObject_SetAttr(m, b, bx, eb)
	a = m.M
	bz = ec
	goto aK
aL:
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bA {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bA + 1
aM:
	bB = 436
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[244])))
	p = Fn8951(m, ee)
	a = m.M
	if p == 0 {
		goto w
	}
	ef = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[245])))
	eg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bD == 0 {
		goto aN
	}
	eh = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, p, bC)
	a = m.M
	i = eh
aO:
	if i != 0 {
		goto aP
	}
	k = p
	l = bB
	r = b
	goto c
aN:
	ei = m.Env.PyObject_GetAttr(m, p, bC)
	a = m.M
	i = ei
	goto aO
aP:
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto A
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	ej = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ek = m.G43
	if ej == ek {
		goto aQ
	}
	bK = c + 60
	B = i
	ab = 0
	bL = -2147483648
aR:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ab
	C = Fn8957(m, B, bK, bL, bM)
	a = m.M
	Fn8899(m, ab)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bN {
		goto B
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bO
	if bO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	if C == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = C
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	L = m.Env.PyObject_VectorcallMethod(m, em, c+56, int32(-2147483646), int32(0))
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bP {
		goto C
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ
	if bQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
C:
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bR {
		goto D
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bS
	if bS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	if L != 0 {
		goto aS
	}
	d = 436
	goto a
aQ:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bG {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bG + 1
aT:
	bH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bH {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bH + 1
aU:
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto E
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bK = c + 56
	B = Z
	ab = aa
	bL = 1
	goto aR
aS:
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bT {
		goto F
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bU
	if bU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	en = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[247])))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eo)+76))
	if bW == 0 {
		goto aV
	}
	ep = m.G5
	eq = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, b, bV, ep)
	a = m.M
	bX = eq
aW:
	if 0 <= bX {
		goto aX
	}
	d = 438
	goto a
aV:
	er = m.G5
	es = m.Env.PyObject_SetAttr(m, b, bV, er)
	a = m.M
	bX = es
	goto aW
aX:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[248])))
	b0 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[249])))
	et = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(et)+76))
	if b1 == 0 {
		goto aY
	}
	eu = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, b, b0, bZ)
	a = m.M
	b2 = eu
aZ:
	if 0 <= b2 {
		goto a0
	}
	d = 441
	goto a
aY:
	ev = m.Env.PyObject_SetAttr(m, b, b0, bZ)
	a = m.M
	b2 = ev
	goto aZ
a0:
	ew = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[250])))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ex)+76))
	if b4 == 0 {
		goto a1
	}
	ey = m.G5
	ez = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, b, b3, ey)
	a = m.M
	b5 = ez
a2:
	if 0 <= b5 {
		goto a3
	}
	d = 442
	goto a
a1:
	eA = m.G5
	eB = m.Env.PyObject_SetAttr(m, b, b3, eA)
	a = m.M
	b5 = eB
	goto a2
a3:
	eC = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[251])))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eD)+76))
	if b7 == 0 {
		goto a4
	}
	eE = m.G5
	eF = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, b, b6, eE)
	a = m.M
	b8 = eF
a5:
	if 0 <= b8 {
		goto a6
	}
	d = 443
	goto a
a4:
	eG = m.G5
	eH = m.Env.PyObject_SetAttr(m, b, b6, eG)
	a = m.M
	b8 = eH
	goto a5
a6:
	eI = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[252])))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eJ)+76))
	if ca == 0 {
		goto a7
	}
	eK = m.G30
	eL = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, b, b9, eK)
	a = m.M
	cb = eL
a8:
	if 0 <= cb {
		goto a9
	}
	d = 444
	goto a
a7:
	eM = m.G30
	eN = m.Env.PyObject_SetAttr(m, b, b9, eM)
	a = m.M
	cb = eN
	goto a8
a9:
	eO = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[253])))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eP)+76))
	if cd == 0 {
		goto ba
	}
	eQ = m.G5
	eR = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, b, cc, eQ)
	a = m.M
	ce = eR
bb:
	if 0 <= ce {
		goto bc
	}
	d = 445
	goto a
ba:
	eS = m.G5
	eT = m.Env.PyObject_SetAttr(m, b, cc, eS)
	a = m.M
	ce = eT
	goto bb
bc:
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[254])))
	q = Fn8951(m, eV)
	a = m.M
	if q == 0 {
		d = 449
		goto a
	}
	eW = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[255])))
	eX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if cg == 0 {
		goto bd
	}
	eY = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, q, cf)
	a = m.M
	j = eY
be:
	if j != 0 {
		goto bf
	}
	k = 0
	l = 449
	r = q
	goto c
bd:
	eZ = m.Env.PyObject_GetAttr(m, q, cf)
	a = m.M
	j = eZ
	goto be
bf:
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ch {
		goto G
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ci
	if ci != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e1 = m.G43
	if e0 == e1 {
		goto bg
	}
	cn = c + 60
	D = j
	ae = 0
	co = -2147483648
bh:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ae
	v = Fn8957(m, D, cn, co, cp)
	a = m.M
	Fn8899(m, ae)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cq {
		goto H
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cr
	if cr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	if v != 0 {
		goto bi
	}
	d = 449
	goto a
bg:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cj {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cj + 1
bj:
	ck = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ck {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck + 1
bk:
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto I
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	cn = c + 56
	D = ac
	ae = ad
	co = 1
	goto bh
bi:
	e2 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[256])))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(e3)+76))
	if ct == 0 {
		goto bl
	}
	e4 = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, b, cs, v)
	a = m.M
	cu = e4
bm:
	if 0 <= cu {
		goto bn
	}
	E = v
	F = 449
	goto l
bl:
	e5 = m.Env.PyObject_SetAttr(m, b, cs, v)
	a = m.M
	cu = e5
	goto bm
bn:
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cv {
		goto J
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cw
	if cw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
J:
	e6 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[257])))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(e7)+76))
	if cy == 0 {
		goto bo
	}
	e8 = m.G30
	e9 = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, b, cx, e8)
	a = m.M
	cz = e9
bp:
	if 0 <= cz {
		goto bq
	}
	d = 451
	goto a
bo:
	fa = m.G30
	fb = m.Env.PyObject_SetAttr(m, b, cx, fa)
	a = m.M
	cz = fb
	goto bp
bq:
	fc = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[258])))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fd)+76))
	if cB == 0 {
		goto br
	}
	fe = m.G30
	ff = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, b, cA, fe)
	a = m.M
	cC = ff
bs:
	if 0 <= cC {
		goto bt
	}
	d = 453
	goto a
br:
	fg = m.G30
	fh = m.Env.PyObject_SetAttr(m, b, cA, fg)
	a = m.M
	cC = fh
	goto bs
bt:
	cD = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < cE {
		x = cD
		goto j
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = cE + 1
	x = cF
	goto j
}
func Fn9718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, cX, b, cY, ai, aj, az, ak, cZ, c0, z, V, c1, c2, c3, W int32
	var aA, c, O, c4, aB, c5, aC, c6, X, c7, c8, c9, aD, aE, da, o int32
	var db, dc, dd, de, aF, aG, aH, aI, aJ, aK, aL, aM, df, aN, dg, aO int32
	var dh, di, dj, dk, aP, aQ, aR, dl, aS, dm, aT, dn, do, g, dp, aU int32
	var dq, dr, ds, dt, aV, du, dv, aW, dw, aX, aY, aZ, a0, A, a1, a2 int32
	var dx, dy, al, am, a3, a4, dz, Y, Z, P, an, ao, i, a5, a6, a7 int32
	var a8, a9, d, ba, dA, h, bb, bc, dB, dC, bd, dD, be, dE, dF, p int32
	var Q, dG, dH, dI, dJ, bf, bg, bh, dK, bi, dL, bj, dM, dN, E, bk int32
	var bl, dO, dP, bm, dQ, bn, dR, dS, F, bo, bp, dT, dU, bq, dV, br int32
	var dW, dX, q, bs, bt, bu, dY, dZ, R, bv, ap, bw, bx, by, bz, bA int32
	var d0, d1, bB, d2, bC, d3, d4, j, bD, bE, bF, d5, d6, u, bG, aq int32
	var bH, bI, bJ, bK, d7, d8, d9, ea, bL, bM, bN, bO, eb, ec, y, ed int32
	var bP, ee, bQ, ef, eg, w, bR, bS, eh, ei, G, S, bT, bU, ar, as int32
	var bV, bW, B, aa, ab, ac, ej, ek, ad, el, bX, bY, bZ, b0, H, em int32
	var b1, en, b2, eo, ep, r, b3, b4, eq, er, ae, b5, at, b6, b7, b8 int32
	var b9, ca, cb, es, au, et, eu, av, cc, ev, cd, ew, ex, ey, ez, eA int32
	var af, ce, cf, cg, eB, eC, eD, ch, ci, cj, eE, eF, eG, ck, cl, cm int32
	var cn, eH, co, eI, cp, eJ, eK, s, cq, cr, eL, eM, v, cs, aw, ct int32
	var cu, cv, eN, eO, eP, eQ, cw, cx, cy, cz, eR, cA, eS, cB, eT, eU int32
	var t, cC, cD, cE, eV, eW, T, cF, ax, cG, cH, cI, cJ, cK, I, J int32
	var K, cL, cM, k, l, n, cN, cO, e, f, ag, cP, cQ, C, D, cR int32
	var L, N, cS, cT, x, ah, cU, cV, cW, U int32
	var eX int64
	_, _, _ = c3, c9, ds
	ay = 0
	cX = m.G0
	b = cX - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	cY = m.G1
	eX = *(*int64)(unsafe.Add(a, uint32(cY)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eX
	if l3 == ay {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto c
	}
	if ai == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X + 74106
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X + 123923
	c7 = m.G10
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, X+123345, b+16)
	a = m.M
c:
	cW = m.G1
	Fn9575(m, cW+73399, 99, cW+1085)
	a = m.M
	U = 0
g:
	m.G0 = b + 112
	return U
w:
	if o != 0 {
		goto W
	}
	e = 0
	f = 100
a:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag == 0 {
		C = e
		D = f
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cP {
		C = e
		D = f
		goto d
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cQ
	if cQ != 0 {
		C = e
		D = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	C = e
	D = f
d:
	cR = m.G1
	Fn9575(m, cR+73399, D, cR+1085)
	a = m.M
	L = C
	N = 0
x:
	if L == 0 {
		x = N
		goto e
	}
	cS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cS {
		x = N
		goto e
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cT
	if cT != 0 {
		x = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	x = N
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah == 0 {
		U = x
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cU {
		U = x
		goto g
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cV
	if cV != 0 {
		U = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	U = x
	goto g
X:
	da = m.Env.PyObject_GetAttr(m, c, aB)
	a = m.M
	o = da
	goto w
Y:
	if z == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
k:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	c4 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[260])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if aC == O {
		goto X
	}
	c6 = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, aB)
	a = m.M
	o = c6
	goto w
u:
	if l2 != 1 {
		goto V
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aA + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	c = W
	goto k
v:
	ak = 0
	cZ = m.G1
	c0 = Fn9685(m, l3, l1+l2<<2, b+80, ak, b+76, l2, ai, cZ+74106, ak)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if c0 < ak {
		goto Y
	}
	if l2 != 0 {
		c = z
		goto k
	}
	if z != 0 {
		c = z
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V + 74106
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V + 123923
	c1 = m.G10
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, V+123345, b+48)
	a = m.M
	goto c
U:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = az + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	goto v
W:
	db = m.G31
	if o == db {
		goto y
	}
	dc = m.G30
	if o == dc {
		goto y
	}
	dd = m.G5
	if o != dd {
		goto ab
	}
y:
	de = m.G31
	aH = base.B2i32(o == de)
ac:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if aH == 0 {
		goto ad
	}
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		x = aK
		goto e
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	x = aM
	goto e
b:
	cN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cN {
		e = k
		f = n
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cO
	if cO != 0 {
		e = k
		f = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = k
	f = n
	goto a
ab:
	aF = 0
	aG = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if aF <= aG {
		aH = aG
		goto ac
	}
	k = aF
	l = o
	n = 100
	goto b
ad:
	df = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[260])))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(dg)+76))
	if aO == 0 {
		goto ae
	}
	dh = m.G31
	di = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, dh)
	a = m.M
	aP = di
af:
	aQ = 0
	if aQ <= aP {
		goto ag
	}
	e = aQ
	f = 102
	goto a
ae:
	dj = m.G31
	dk = m.Env.PyObject_SetAttr(m, c, aN, dj)
	a = m.M
	aP = dk
	goto af
ag:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	dl = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[261])))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if aT == aR {
		goto ah
	}
	dn = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	g = dn
ai:
	if g != 0 {
		goto aj
	}
	e = 0
	f = 104
	goto a
ah:
	do = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	g = do
	goto ai
aj:
	dp = m.G5
	if g != dp {
		goto ak
	}
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aU + 26581
	dq = m.G4
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, aU+123566, b)
	a = m.M
	dt = m.G5
	I = 0
	J = dt
	K = 104
l:
	cL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cL {
		e = I
		f = K
		goto a
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cM
	if cM != 0 {
		e = I
		f = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	e = I
	f = K
	goto a
ak:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	du = m.G9
	dv = m.G1
	if aV == du {
		goto al
	}
	aW = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[262])))
	dw = m.G28
	if aV != dw {
		goto am
	}
al:
	aX = m.Env.PyDict_Size(m, g)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if aY <= 1073741823 {
		goto an
	}
	P = g
	an = 1
	ao = aX
A:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	if P != 0 {
		i = P
		a5 = an
		a6 = ao
		goto B
	}
	I = 0
	J = g
	K = 104
	goto l
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a9
	d = a9
h:
	ba = 104
	dA = Fn9708(m, i, a6, b+108, 0, b+ba, a5)
	a = m.M
	switch dA + 1 {
	case 0:
		k = d
		l = i
		n = ba
		goto b
	case 1:
		goto ao
	default:
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dB = m.G5
	if h == dB {
		d = h
		goto h
	}
	dC = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[263])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if be == 0 {
		goto ap
	}
	dE = m.T0[be].(func(*base.Module, int32, int32) int32)(m, c, bd)
	a = m.M
	p = dE
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	Q = 111
	if p != 0 {
		goto ar
	}
	k = h
	l = i
	n = Q
	goto b
D:
	i = A
	a5 = a0
	a6 = 0
	goto B
am:
	if aW == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	a0 = 0
	A = m.Env.PyObject_VectorcallMethod(m, aW, b+80, int32(-2147483647), a0)
	a = m.M
	if A != 0 {
		goto at
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
	I = a1
	J = g
	K = 104
	goto l
an:
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY + aZ
	P = g
	an = aZ
	ao = aX
	goto A
i:
	P = Y
	an = 0
	ao = Z
	goto A
as:
	dz = m.Env.PyObject_GetIter(m, g)
	a = m.M
	Y = dz
	Z = 0
	goto i
at:
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dx = m.G21
	if a2 == dx {
		goto D
	}
	dy = m.G20
	if a2 == dy {
		goto D
	}
	al = m.Env.PyObject_GetIter(m, A)
	a = m.M
	am = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		Y = al
		Z = am
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		Y = al
		Z = am
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	Y = al
	Z = am
	goto i
E:
	cl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cl {
		goto F
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cm
	if cm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cn
	if ck == cn {
		d = h
		goto h
	}
	eH = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[263])))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if cp == 0 {
		goto au
	}
	eJ = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, c, co)
	a = m.M
	s = eJ
av:
	if s != 0 {
		goto aw
	}
	k = h
	l = i
	n = Q
	goto b
ao:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	dK = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[264])))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bj == 0 {
		goto ax
	}
	dM = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	E = dM
ay:
	if E != 0 {
		goto az
	}
	e = d
	f = 114
	goto a
ap:
	dF = m.Env.PyObject_GetAttr(m, c, bd)
	a = m.M
	p = dF
	goto aq
ar:
	dG = m.G31
	if p == dG {
		goto H
	}
	dH = m.G30
	if p == dH {
		goto H
	}
	dI = m.G5
	if p != dI {
		goto aA
	}
H:
	dJ = m.G31
	ck = base.B2i32(p == dJ)
	goto E
aA:
	bf = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= bf {
		ck = bf
		goto E
	}
	k = h
	l = i
	n = Q
	goto b
ax:
	dN = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	E = dN
	goto ay
az:
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto I
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	dO = m.G5
	if E == dO {
		goto f
	}
	dP = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[265])))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bn == 0 {
		goto aB
	}
	dR = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, bm)
	a = m.M
	F = dR
aC:
	if F != 0 {
		goto aD
	}
	e = d
	f = 116
	goto a
aE:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9692(m, H, eE, eF, eG)
	a = m.M
	e = d
	f = 125
	goto a
f:
	ch = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ci {
		L = d
		N = ch
		goto x
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = ci + 1
	L = d
	N = cj
	goto x
aB:
	dS = m.Env.PyObject_GetAttr(m, c, bm)
	a = m.M
	F = dS
	goto aC
aD:
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	dT = m.G5
	if F != dT {
		goto f
	}
	dU = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[264])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if br == 0 {
		goto aF
	}
	dW = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	q = dW
aG:
	bs = 119
	if q == 0 {
		e = d
		f = bs
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bt + 1
aH:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	R = m.Env.PyObject_VectorcallMethod(m, dZ, b+80, int32(-2147483647), bu)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if bv < 1073741824 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
n:
	if R == 0 {
		e = d
		f = bs
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bz {
		goto K
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bA
	if bA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
K:
	d0 = m.G5
	if R != d0 {
		goto f
	}
	d1 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[263])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bC == 0 {
		goto aJ
	}
	d3 = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, c, bB)
	a = m.M
	j = d3
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	bD = 121
	if j == 0 {
		C = d
		D = bD
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bE + 1
aL:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	u = m.Env.PyObject_VectorcallMethod(m, d6, b+80, int32(-2147483647), bF)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto o
	}
	aq = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		bI = aq
		goto aM
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto o
	}
	bI = bH
aM:
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bJ
	if bJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	if u == bK {
		C = d
		D = bD
		goto d
	}
	d7 = m.G31
	if u == d7 {
		goto L
	}
	d8 = m.G30
	if u == d8 {
		goto L
	}
	d9 = m.G5
	if u != d9 {
		goto aN
	}
L:
	ea = m.G31
	bM = base.B2i32(u == ea)
aO:
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		goto M
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	if bM == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[268])))
	y = Fn9566(m, ec)
	a = m.M
	if y != 0 {
		goto aP
	}
	C = d
	D = 122
	goto d
aF:
	dX = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	q = dX
	goto aG
aI:
	ap = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bx = ap
aR:
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto n
aQ:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto n
	}
	bx = bw
	goto aR
aJ:
	d4 = m.Env.PyObject_GetAttr(m, c, bB)
	a = m.M
	j = d4
	goto aK
aN:
	bL = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= bL {
		bM = bL
		goto aO
	}
	k = d
	l = u
	n = 121
	goto b
j:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9688(m, H, b+100, b+96, b+92)
	a = m.M
	em = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[264])))
	en = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if b2 == 0 {
		goto aS
	}
	eo = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, c, b1)
	a = m.M
	r = eo
aT:
	if r == 0 {
		goto N
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b3 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = b3 + 1
aU:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	ae = m.Env.PyObject_VectorcallMethod(m, er, b+80, int32(-2147483647), b4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b5 {
		goto p
	}
	at = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		b7 = at
		goto aV
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6
aV:
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b8
	if b8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b9
	if ae == b9 {
		goto N
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ca {
		goto O
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cb
	if cb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
O:
	es = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9553(m, es)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	et = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn9553(m, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	eu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9553(m, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	goto f
aP:
	ed = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[270])))
	ee = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if bQ == 0 {
		goto aW
	}
	ef = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, y, bP)
	a = m.M
	w = ef
aX:
	if w != 0 {
		goto aY
	}
	I = d
	J = y
	K = 122
	goto l
aW:
	eg = m.Env.PyObject_GetAttr(m, y, bP)
	a = m.M
	w = eg
	goto aX
aY:
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	eh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ei = m.G43
	if eh == ei {
		goto aZ
	}
	B = w
	aa = 0
	ab = -2147483646
	ac = b + 84
q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ek
	ad = Fn9579(m, B, ac, ab)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9553(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	if ad != 0 {
		goto a0
	}
	e = d
	f = 122
	goto a
aZ:
	G = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	S = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bT + 1
a1:
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bU {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bU + 1
a2:
	ar = 3
	as = b + 80
	bV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bV {
		B = S
		aa = G
		ab = ar
		ac = as
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bW
	if bW != 0 {
		B = S
		aa = G
		ab = ar
		ac = as
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	B = S
	aa = G
	ab = ar
	ac = as
	goto q
a0:
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bZ {
		goto j
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b0
	if b0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto j
aS:
	ep = m.Env.PyObject_GetAttr(m, c, b1)
	a = m.M
	r = ep
	goto aT
N:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	cc = *(*int32)(unsafe.Add(a, uint32(H)+88))
	if cc == av {
		cd = av
		goto a3
	}
	ev = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	cd = ev
a3:
	ew = m.G78
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.G72
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = Fn9613(m, cd, ez, ex)
	a = m.M
	if eA == 0 {
		goto aE
	}
	af = *(*int32)(unsafe.Add(a, uint32(H)+88))
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = ce
	if af == ce {
		goto r
	}
	cf = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cf {
		goto r
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cg
	if cg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
r:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9692(m, H, eB, eC, eD)
	a = m.M
	goto f
au:
	eK = m.Env.PyObject_GetAttr(m, c, co)
	a = m.M
	s = eK
	goto av
aw:
	cq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cq {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cq + 1
a4:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cr
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	v = m.Env.PyObject_VectorcallMethod(m, eM, b+80, int32(-2147483647), cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	cs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cs {
		goto s
	}
	aw = cs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		cu = aw
		goto a5
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ct {
		goto s
	}
	cu = ct
a5:
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cv
	if cv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if v == 0 {
		k = h
		l = i
		n = Q
		goto b
	}
	eN = m.G31
	if v == eN {
		goto R
	}
	eO = m.G30
	if v == eO {
		goto R
	}
	eP = m.G5
	if v != eP {
		goto a6
	}
R:
	eQ = m.G31
	cx = base.B2i32(v == eQ)
a7:
	cy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cy {
		goto S
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cz
	if cz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if cx != 0 {
		d = h
		goto h
	}
	eR = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[273])))
	eS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if cB == 0 {
		goto a8
	}
	eT = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, h, cA)
	a = m.M
	t = eT
a9:
	cC = 112
	if t != 0 {
		goto ba
	}
	k = h
	l = i
	n = cC
	goto b
a6:
	cw = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if 0 <= cw {
		cx = cw
		goto a7
	}
	k = h
	l = i
	n = Q
	goto b
a8:
	eU = m.Env.PyObject_GetAttr(m, h, cA)
	a = m.M
	t = eU
	goto a9
ba:
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cD {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cD + 1
bb:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cE
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	T = m.Env.PyObject_VectorcallMethod(m, eW, b+80, int32(-2147483647), cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		goto t
	}
	ax = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		cH = ax
		goto bc
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cG {
		goto t
	}
	cH = cG
bc:
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cI
	if cI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if T == 0 {
		k = h
		l = i
		n = cC
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cJ {
		goto T
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cK
	if cK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d = h
	goto h
}
func Fn11258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, dT, b, dU, ax, ay, a7, dV, dW, u, U, dX, dY, dZ, V, a8 int32
	var c, y, h, d0, az, v, d1, a9, aA, W, d2, d3, d4, ba, bb, bc int32
	var aB, bd, d5, w, i, j, d6, be, d7, bf, d8, d9, l, bg, bh, ea int32
	var eb, X, bi, aC, bj, bk, bl, bm, bn, bo, ec, ed, ee, bp, H, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, s, aD, bA, z, bB, A, bC int32
	var o, d, bD, ef, aE, eg, I, bE, bF, eh, ei, ej, bG, f, ek, el int32
	var em, en, bH, eo, bI, aF, bJ, aG, aH, bK, bL, aI, bM, ep, J, bN int32
	var aJ, aK, bO, eq, bP, aL, B, er, es, et, Y, aM, bQ, aN, bR, eu int32
	var bS, aO, bT, ev, bU, K, aP, ew, Z, bV, bW, ex, ey, aa, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, aQ, ez, eA, ab, b6, b7, b8, b9, ac int32
	var ca, cb, ad, cc, cd, ae, ce, cf, t, cg, ch, C, ci, D, cj, p int32
	var e, ck, eB, aR, eC, L, cl, cm, eD, eE, eF, cn, q, eG, co, eH int32
	var cp, eI, eJ, g, cq, cr, eK, eL, eM, eN, cs, eO, ct, aS, cu, aT int32
	var aU, cv, cw, aV, cx, eP, N, cy, aW, aX, cz, eQ, cA, aY, E, eR int32
	var eS, eT, af, aZ, cB, a0, cC, eU, cD, a1, cE, eV, cF, O, a2, eW int32
	var ag, cG, cH, eX, eY, ah, cI, cJ, cK, cL, cM, cN, ai, cO, k, cP int32
	var cQ, eZ, e0, aj, cR, cS, cT, cU, cV, cW, ak, cX, cY, cZ, c0, al int32
	var c1, c2, P, c3, r, a3, e1, c4, c5, a4, c6, Q, c7, a5, c8, R int32
	var S, c9, da, db, dc, am, dd, de, df, dg, dh, di, F, an, ao, e2 int32
	var e3, ap, dj, dk, dl, dm, dn, do, aq, dp, dq, ar, dr, ds, dt, du int32
	var dv, dw, n, x, dx, as, dy, dz, dA, dB, dC, dD, at, dE, dF, au int32
	var dG, dH, av, dI, dJ, dK, dL, dM, dN, dO, dP, G, aw, dQ, dR, dS int32
	var T int32
	var e4 int64
	_, _, _, _, _ = dZ, d4, ey, eY, e3
	a6 = 0
	dT = m.G0
	b = dT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	dU = m.G1
	e4 = *(*int64)(unsafe.Add(a, uint32(dU)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e4
	if l3 == a6 {
		goto U
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto c
	}
	if ax == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 82061
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 123923
	d2 = m.G10
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, W+123345, b)
	a = m.M
c:
	dS = m.G1
	Fn11106(m, dS+82032, 561, dS+2272)
	a = m.M
	T = 0
k:
	m.G0 = b + 96
	return T
W:
	d6 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[276])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bf == 0 {
		goto aC
	}
	d8 = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, c, be)
	a = m.M
	l = d8
aD:
	if l == 0 {
		goto X
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bg + 1
aE:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	X = m.Env.PyObject_VectorcallMethod(m, eb, b+64, int32(-2147483647), bh)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if bi < 1073741824 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
l:
	if X == 0 {
		goto X
	}
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bm {
		goto Y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bn
	if bn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bo + 1
aG:
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ec
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bp = 0
	H = m.Env.PyObject_VectorcallMethod(m, ee, b+64, int32(-2147483646), bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto Z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if H != 0 {
		goto aH
	}
	n = bp
	x = 569
d:
	dx = *(*int32)(unsafe.Add(a, uint32(h)+92))
	as = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = w
	if as == 0 {
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dy {
		goto m
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dz
	if dz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
m:
	if i == 0 {
		goto n
	}
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dA {
		goto n
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dB
	if dB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dC {
		goto o
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dD
	if dD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	at = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if at == 0 {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
p:
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if au == 0 {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dG {
		goto q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dH
	if dH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
q:
	av = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if av == 0 {
		goto r
	}
	dI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dI {
		goto r
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dJ
	if dJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	if n == 0 {
		goto s
	}
	dK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dK {
		goto s
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dL
	if dL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	dM = m.G1
	Fn11106(m, dM+82032, x, dM+2272)
	a = m.M
	G = 0
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw == 0 {
		T = G
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dQ {
		T = G
		goto k
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dR
	if dR != 0 {
		T = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	T = G
	goto k
aI:
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bc {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bc + 1
aJ:
	aB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bd + 1
aK:
	d5 = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = v
	i = aB
	j = d5
	goto W
aL:
	if u == 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
t:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	az = d0
aM:
	v = *(*int32)(unsafe.Add(a, uint32(az)))
	if v == 0 {
		goto aN
	}
	d1 = m.G5
	if v != d1 {
		goto aI
	}
aN:
	a9 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if a9 != 0 {
		az = a9
		goto aM
	}
	aA = 0
	w = aA
	i = aA
	j = aA
	goto W
U:
	if l2 != 1 {
		goto aB
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a8 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a8 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	c = V
	goto t
V:
	dV = m.G1
	dW = Fn11177(m, l3, l1+l2<<2, b+64, b+60, l2, ax, dV+82061)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dW < 0 {
		goto aL
	}
	if l2 != 0 {
		c = u
		goto t
	}
	if u != 0 {
		c = u
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 82061
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 123923
	dX = m.G10
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, U+123345, b+32)
	a = m.M
	goto c
aA:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a7 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	goto V
aC:
	d9 = m.Env.PyObject_GetAttr(m, c, be)
	a = m.M
	l = d9
	goto aD
a:
	dN = m.G5
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < dO {
		G = dN
		goto aa
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = dO + 1
	G = dP
	goto aa
ab:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
X:
	s = *(*int32)(unsafe.Add(a, uint32(h)+88))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	if s != 0 {
		goto aQ
	}
	bA = 0
	o = bA
	d = bA
u:
	bD = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[279])))
	aE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[280])))
	eg = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aE, eg)
	a = m.M
	if I == 0 {
		goto aR
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		f = I
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bE + 1
	f = I
ac:
	if d == f {
		Z = 1
		goto v
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+84))
	if -1 < el {
		goto w
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if em&64 == 0 {
		goto w
	}
	en = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(en)+84))
	if -1 < bH {
		goto ad
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if eo&64 == 0 {
		goto ad
	}
	bI = 1
	if d == f {
		J = bI
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aF == 0 {
		goto aS
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if 1 <= bJ {
		goto aT
	}
	bN = 0
aU:
	Z = bN
v:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto ae
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	if s == 0 {
		goto af
	}
	ex = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ex == o {
		goto af
	}
	ey = m.Env.PyException_SetTraceback(m, s, o)
	a = m.M
af:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = s
	if aa == 0 {
		goto x
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bX {
		goto x
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bY
	if bY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
x:
	if d == 0 {
		goto y
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if o == 0 {
		goto z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b1 {
		goto z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b2
	if b2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b3
	if Z == b3 {
		goto aV
	}
	b4 = m.G1
	Fn11106(m, b4+82032, 563, b4+2272)
	a = m.M
	Fn11107(m, h, b+88, b+84, b+92)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b5 + 1
aW:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, eA, b+64, int32(-2147483647), aQ)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto ag
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	if ab != 0 {
		goto aX
	}
	n = aQ
	x = 565
	goto d
aF:
	aC = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bk = aC
aZ:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto l
aY:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj
	goto aZ
aH:
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto ah
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ah:
	if i == 0 {
		goto A
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto A
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if w == 0 {
		goto B
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bw {
		goto B
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bx
	if bx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	if j == 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		goto a
	}
	goto ab
aQ:
	z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bB + 1
a0:
	A = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	if A == 0 {
		o = 0
		d = z
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		o = A
		d = z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bC + 1
	o = A
	d = z
	goto u
ai:
	n = 0
	x = 564
	goto d
aR:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto a1
	}
	eh = m.G11
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bF, ei)
	a = m.M
	if ej == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	bG = Fn11122(m, aE)
	a = m.M
	if bG == 0 {
		goto ai
	}
	f = bG
	goto ac
w:
	ew = m.Env.PyErr_GivenExceptionMatches(m, d, f)
	a = m.M
	Z = ew
	goto v
ad:
	if bH&67108864 == 0 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= aJ {
		goto a2
	}
	aP = 0
aj:
	Z = aP
	goto v
e:
	bN = J
	goto aU
aS:
	aI = d
a3:
	if aI == 0 {
		goto a4
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aI)+128))
	if bM != f {
		aI = bM
		goto a3
	}
	J = bI
	goto e
aT:
	aG = aF + 16
	aH = bJ + -1
a5:
	bK = *(*int32)(unsafe.Add(a, uint32(aG)))
	bL = base.B2i32(bK == f)
	if bK == f {
		J = bL
		goto e
	}
	if aH != 0 {
		aG = aG + 4
		aH = aH + -1
		goto a5
	}
	J = bL
	goto e
a4:
	ep = m.G14
	J = base.B2i32(f == ep)
	goto e
a2:
	aK = f + 16
	bO = aJ
a6:
	eq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if d == eq {
		goto a7
	}
	bP = bO + -1
	if bP != 0 {
		aK = aK + 4
		bO = bP
		goto a6
	}
	aL = 0
a8:
	B = *(*int32)(unsafe.Add(a, uint32(f+16+aL<<2)))
	er = *(*int32)(unsafe.Add(a, uint32(B)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+84))
	if -1 < es {
		goto f
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(B)+87)))
	if et&64 == 0 {
		goto f
	}
	Y = 1
	if d == B {
		K = Y
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aM == 0 {
		goto a9
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if bQ < 1 {
		goto f
	}
	aN = aM + 16
	bR = bQ
ba:
	eu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if eu == B {
		K = Y
		goto g
	}
	bS = bR + -1
	if bS == 0 {
		goto f
	}
	aN = aN + 4
	bR = bS
	goto ba
a7:
	aP = 1
	goto aj
g:
	aP = K
	goto aj
bb:
	K = 0
	goto g
f:
	bU = aL + 1
	if bU != aJ {
		aL = bU
		goto a8
	}
	goto bb
a9:
	aO = d
bc:
	if aO == 0 {
		goto bd
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aO)+128))
	if bT != B {
		aO = bT
		goto bc
	}
	K = Y
	goto g
bd:
	ev = m.G14
	if B == ev {
		K = Y
		goto g
	}
	goto f
b:
	dq = *(*int32)(unsafe.Add(a, uint32(h)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = w
	if ar == 0 {
		goto C
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dr {
		goto C
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ds
	if ds != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	dt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dt {
		goto D
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = du
	if du != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	if j == 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dv {
		goto a
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dw
	if dw == 0 {
		goto ab
	}
	goto a
ak:
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	goto b
aV:
	t = *(*int32)(unsafe.Add(a, uint32(h)+88))
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	if t != 0 {
		goto be
	}
	ch = 0
	p = ch
	e = ch
E:
	ck = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[279])))
	aR = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[282])))
	eC = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aR, eC)
	a = m.M
	if L == 0 {
		goto bf
	}
	cl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cl {
		q = L
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cl + 1
	q = L
al:
	eG = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[283])))
	eH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if cp == 0 {
		goto bg
	}
	eI = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, q, co)
	a = m.M
	g = eI
bh:
	if g != 0 {
		goto bi
	}
	n = q
	x = 566
	goto d
aX:
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto am
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
am:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ac == 0 {
		goto F
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ca {
		goto F
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cb
	if cb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
F:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto G
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cc {
		goto G
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cd
	if cd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
G:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ae == 0 {
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ce {
		goto b
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cf
	if cf != 0 {
		goto b
	}
	dp = ae
	goto ak
be:
	C = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ci {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ci + 1
bj:
	D = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	if D == 0 {
		p = 0
		e = C
		goto E
	}
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cj {
		p = D
		e = C
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cj + 1
	p = D
	e = C
	goto E
an:
	n = 0
	x = 566
	goto d
bf:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto bk
	}
	eD = m.G11
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, cm, eE)
	a = m.M
	if eF == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cn = Fn11122(m, aR)
	a = m.M
	if cn == 0 {
		goto an
	}
	q = cn
	goto al
bg:
	eJ = m.Env.PyObject_GetAttr(m, q, co)
	a = m.M
	g = eJ
	goto bh
bi:
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cq {
		goto ao
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cr
	if cr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ao:
	if e == g {
		ag = 1
		goto H
	}
	eK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+84))
	if -1 < eL {
		goto I
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if eM&64 == 0 {
		goto I
	}
	eN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(eN)+84))
	if -1 < cs {
		goto ap
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if eO&64 == 0 {
		goto ap
	}
	ct = 1
	if e == g {
		N = ct
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aS == 0 {
		goto bl
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if 1 <= cu {
		goto bm
	}
	cy = 0
bn:
	ag = cy
H:
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cG {
		goto aq
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cH
	if cH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	if t == 0 {
		goto ar
	}
	eX = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if eX == p {
		goto ar
	}
	eY = m.Env.PyException_SetTraceback(m, t, p)
	a = m.M
ar:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = t
	if ah == 0 {
		goto J
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cI {
		goto J
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cJ
	if cJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
J:
	if e == 0 {
		goto K
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		goto K
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cL
	if cL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if p == 0 {
		goto L
	}
	cM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cM {
		goto L
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cN
	if cN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	if ag != 0 {
		goto bo
	}
	n = ai
	x = 563
	goto d
I:
	eW = m.Env.PyErr_GivenExceptionMatches(m, e, g)
	a = m.M
	ag = eW
	goto H
ap:
	if cs&67108864 == 0 {
		goto I
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= aW {
		goto bp
	}
	a2 = 0
as:
	ag = a2
	goto H
h:
	cy = N
	goto bn
bl:
	aV = e
bq:
	if aV == 0 {
		goto br
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aV)+128))
	if cx != g {
		aV = cx
		goto bq
	}
	N = ct
	goto h
bm:
	aT = aS + 16
	aU = cu + -1
bs:
	cv = *(*int32)(unsafe.Add(a, uint32(aT)))
	cw = base.B2i32(cv == g)
	if cv == g {
		N = cw
		goto h
	}
	if aU != 0 {
		aT = aT + 4
		aU = aU + -1
		goto bs
	}
	N = cw
	goto h
br:
	eP = m.G14
	N = base.B2i32(g == eP)
	goto h
bp:
	aX = g + 16
	cz = aW
bt:
	eQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if e == eQ {
		goto bu
	}
	cA = cz + -1
	if cA != 0 {
		aX = aX + 4
		cz = cA
		goto bt
	}
	aY = 0
bv:
	E = *(*int32)(unsafe.Add(a, uint32(g+16+aY<<2)))
	eR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+84))
	if -1 < eS {
		goto i
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if eT&64 == 0 {
		goto i
	}
	af = 1
	if e == E {
		O = af
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aZ == 0 {
		goto bw
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if cB < 1 {
		goto i
	}
	a0 = aZ + 16
	cC = cB
bx:
	eU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if eU == E {
		O = af
		goto j
	}
	cD = cC + -1
	if cD == 0 {
		goto i
	}
	a0 = a0 + 4
	cC = cD
	goto bx
bu:
	a2 = 1
	goto as
j:
	a2 = O
	goto as
by:
	O = 0
	goto j
i:
	cF = aY + 1
	if cF != aW {
		aY = cF
		goto bv
	}
	goto by
bw:
	a1 = e
bz:
	if a1 == 0 {
		goto bA
	}
	cE = *(*int32)(unsafe.Add(a, uint32(a1)+128))
	if cE != E {
		a1 = cE
		goto bz
	}
	O = af
	goto j
bA:
	eV = m.G14
	if E == eV {
		O = af
		goto j
	}
	goto i
bo:
	cO = m.G1
	Fn11106(m, cO+82032, 563, cO+2272)
	a = m.M
	Fn11107(m, h, b+88, b+84, b+92)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cP {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cP + 1
bB:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cQ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, e0, b+64, int32(-2147483646), int32(0))
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		goto at
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cS
	if cS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	if aj == 0 {
		goto bD
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cT {
		goto au
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cU
	if cU != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
au:
	cV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cV {
		goto av
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cW
	if cW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto M
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto M
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
M:
	cZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cZ {
		goto aw
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c0
	if c0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aw:
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if al == 0 {
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c1 {
		goto b
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c2
	if c2 == 0 {
		dp = al
		goto ak
	}
	goto b
bD:
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+92))
	r = *(*int32)(unsafe.Add(a, uint32(c3)))
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(c3))) = a3
	if r == a3 {
		goto bE
	}
	e1 = m.G5
	if r != e1 {
		goto bF
	}
bE:
	if r == 0 {
		goto N
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c4 {
		goto N
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c5
	if c5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	c8 = 0
	R = c8
	S = c8
	c9 = a3
bG:
	Fn11107(m, P, b+80, b+76, b+72)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < da {
		goto ax
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = db
	if db != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	dc = *(*int32)(unsafe.Add(a, uint32(P)+92))
	am = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = c9
	if am == 0 {
		goto O
	}
	dd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dd {
		goto O
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = de
	if de != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
O:
	if S == 0 {
		goto P
	}
	df = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < df {
		goto P
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dg
	if dg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	if R == 0 {
		goto Q
	}
	dh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dh {
		goto Q
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = di
	if di != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Q:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ao == 0 {
		goto ay
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if e2 == F {
		goto ay
	}
	e3 = m.Env.PyException_SetTraceback(m, ao, F)
	a = m.M
ay:
	ap = *(*int32)(unsafe.Add(a, uint32(P)+88))
	*(*int32)(unsafe.Add(a, uint32(P)+88)) = ao
	if ap == 0 {
		goto R
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dj {
		goto R
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dk
	if dk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
R:
	if an == 0 {
		goto S
	}
	dl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dl {
		goto S
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dm
	if dm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
S:
	if F == 0 {
		goto T
	}
	dn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dn {
		goto T
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = do
	if do != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	n = aq
	x = 567
	goto d
bF:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < c6 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = c6 + 1
bH:
	Q = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if Q != 0 {
		goto bI
	}
	a5 = 0
az:
	R = a5
	S = a4
	c9 = r
	goto bG
bI:
	c7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c7 {
		a5 = Q
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = c7 + 1
	a5 = Q
	goto az
}
func Fn11928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, c5, b, e, c6, c7, aE, c8, c9, da, aF, db, af, dc, F, aG int32
	var aH, dd, de, df, aI, g, dg, aJ, dh, aK, di, dj, h, aL, aM, dk int32
	var dl, ag, ah, aN, aO, aP, aQ, G, aR, v, aS, ai, r, aT, aU, aV int32
	var aW, aX, aY, dm, dn, aZ, a0, a1, a2, do, aj, dp, H, a3, a4, dq int32
	var dr, ds, a5, i, dt, a6, du, a7, dv, dw, f, a8, a9, ba, dx, ak int32
	var dy, I, bb, bc, dz, dA, dB, bd, w, dC, dD, al, am, be, bf, bg int32
	var bh, J, x, bi, bj, dE, bk, an, bl, bm, bn, bo, bp, bq, y, br int32
	var dF, bs, dG, dH, S, bt, bu, bv, bw, bx, dI, ao, dJ, K, by, bz int32
	var dK, dL, dM, bA, j, dN, dO, ap, aq, bB, bC, bD, bE, z, L, bF int32
	var bG, ar, bH, bI, bJ, bK, bL, bM, dP, as, dQ, N, bN, bO, dR, dS int32
	var dT, bP, k, dU, bQ, dV, bR, dW, dX, l, bS, bT, dY, dZ, at, au int32
	var bU, bV, bW, bX, O, A, bY, bZ, b0, T, b1, b2, b3, b4, b5, b6 int32
	var U, b7, b8, d0, d1, V, b9, ca, d2, cb, av, cc, cd, B, ce, d3 int32
	var d4, d5, W, cf, cg, ch, ci, cj, d6, aw, d7, P, ck, cl, d8, d9 int32
	var ea, cm, n, eb, cn, ec, co, ed, ee, o, cp, cq, ef, eg, ax, ay int32
	var cr, cs, ct, cu, C, Q, cv, cw, cx, X, cy, cz, cA, cB, cC, cD int32
	var cE, cF, eh, az, Y, t, Z, cG, ei, ej, ek, aa, cH, cI, aA, el int32
	var em, s, en, cJ, eo, cK, ep, eq, p, cL, cM, er, es, aB, aC, cN int32
	var cO, cP, cQ, aD, R, cR, cS, ab, cT, cU, cV, cW, et, eu, ev, ew int32
	var ex, ey, u, ac, ez, eA, eB, eC, eD, eE, cX, cY, ad, ae, cZ, c0 int32
	var D, E, c1, c2, c, d, eF, c3, eG, c4 int32
	var eH, eI, eJ int64
	q = 0
	c5 = m.G0
	b = c5 - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c6 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
		c4 = q
	}
af:
	m.G0 = b + 48
	return c4
m:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c4 = eG
	goto af
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11712(m, l0)
	a = m.M
	goto m
a:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if eF == 0 {
		goto b
	}
	c3 = m.G1
	Fn11914(m)
	a = m.M
	Fn11698(m, c3+13331, d, c3+1714)
	a = m.M
	goto b
c:
	c1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c1 {
		c = l1
		d = E
		goto a
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c2
	if c2 != 0 {
		c = l1
		d = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = l1
	d = E
	goto a
n:
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cZ {
		c = l1
		d = ae
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c0
	if c0 != 0 {
		c = l1
		d = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	c = l1
	d = ae
	goto a
d:
	Y = 0
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	Fn11661(m, Y)
	a = m.M
	Fn11901(m, t, b+28, b+24, b+20)
	a = m.M
	Fn11877(m, t, b+40, b+36, b+32)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cG {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cG + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	ei = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ei
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[296])))
	aa = m.Env.PyObject_VectorcallMethod(m, ek, b+8, int32(-2147483646), int32(0))
	a = m.M
	Fn11661(m, Z)
	a = m.M
	if aa != 0 {
		goto ah
	}
	u = Y
	ac = 563
e:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn11696(m, t, ez, eA, eB)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11661(m, eC)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn11661(m, eD)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11661(m, eE)
	a = m.M
	if u == 0 {
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cX {
		goto f
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cY
	if cY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	c = t
	d = ac
	goto a
o:
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ce + 1
ai:
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d3
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	W = m.Env.PyObject_VectorcallMethod(m, d5, b+8, int32(-2147483646), int32(0))
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cf {
		goto p
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cg
	if cg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	if W != 0 {
		goto aj
	}
	c = l1
	d = 563
	goto a
g:
	dg = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[286])))
	dh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if aK == 0 {
		goto ak
	}
	di = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, g, aJ)
	a = m.M
	h = di
al:
	if h != 0 {
		goto am
	}
	D = g
	E = 548
	goto c
ae:
	if l2 != 0 {
		goto o
	}
	az = 561
	goto d
ad:
	c7 = m.G5
	if l2 == c7 {
		goto an
	}
	aE = 545
	if l2 == 0 {
		c = l1
		d = aE
		goto a
	}
	c8 = m.G1
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	m.Env.PyErr_SetString(m, da, c8+78268)
	a = m.M
	c = l1
	d = aE
	goto a
an:
	aF = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[284])))
	af = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[285])))
	dc = *(*int32)(unsafe.Add(a, uint32(af)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, db, af, dc)
	a = m.M
	if F == 0 {
		goto ao
	}
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aG {
		g = F
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aG + 1
	g = F
	goto g
ao:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto q
	}
	dd = m.G11
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, aH, de)
	a = m.M
	if df != 0 {
		goto ap
	}
	c = l1
	d = 548
	goto a
q:
	aI = Fn11701(m, af)
	a = m.M
	if aI != 0 {
		g = aI
		goto g
	}
	c = l1
	d = 548
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
ak:
	dj = m.Env.PyObject_GetAttr(m, g, aJ)
	a = m.M
	h = dj
	goto al
am:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto r
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	dk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dl = m.G43
	if dk == dl {
		goto aq
	}
	G = h
	aR = b + 12
	v = 0
	aS = -2147483648
ar:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	r = Fn11686(m, G, aR, aS, ai)
	a = m.M
	if v == ai {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aW
	if aW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if r != 0 {
		goto as
	}
	c = l1
	d = 548
	goto a
aq:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aN {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aN + 1
at:
	aO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aO + 1
au:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	G = ag
	aR = b + 8
	v = ah
	aS = 1
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aX + 1
av:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	aZ = m.Env.PyObject_VectorcallMethod(m, dn, b+8, int32(-2147483647), aY)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto u
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	if a1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if aZ == 0 {
		c = l1
		d = 549
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aZ
	a2 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[284])))
	aj = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[288])))
	dp = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, do, aj, dp)
	a = m.M
	if H == 0 {
		goto aw
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		i = H
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a3 + 1
	i = H
v:
	dt = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[289])))
	du = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if a7 == 0 {
		goto ax
	}
	dv = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, i, a6)
	a = m.M
	f = dv
ay:
	if f != 0 {
		goto az
	}
	ad = i
	ae = 550
	goto n
aw:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto w
	}
	dq = m.G11
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, a4, dr)
	a = m.M
	if ds != 0 {
		goto aA
	}
	c = l1
	d = 550
	goto a
w:
	a5 = Fn11701(m, aj)
	a = m.M
	if a5 != 0 {
		i = a5
		goto v
	}
	c = l1
	d = 550
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
ax:
	dw = m.Env.PyObject_GetAttr(m, i, a6)
	a = m.M
	f = dw
	goto ay
az:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto x
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	ba = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[284])))
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[290])))
	dy = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dx, ak, dy)
	a = m.M
	if I == 0 {
		goto aB
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		w = I
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bb + 1
	w = I
y:
	dC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dD = m.G43
	if dC == dD {
		goto aC
	}
	J = f
	x = 0
	bi = b + 12
	bj = -2147483646
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	dE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dE
	bk = 0
	an = Fn11686(m, J, bi, bj, bk)
	a = m.M
	if x == bk {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bp {
		goto A
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bq
	if bq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	if an != 0 {
		goto aE
	}
	c = l1
	d = 550
	goto a
aB:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto B
	}
	dz = m.G11
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, bc, dA)
	a = m.M
	if dB != 0 {
		goto aF
	}
	D = f
	E = 550
	goto c
B:
	bd = Fn11701(m, ak)
	a = m.M
	if bd != 0 {
		w = bd
		goto y
	}
	D = f
	E = 550
	goto c
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
aC:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < be {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = be + 1
aG:
	bf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bf {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bf + 1
aH:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	J = al
	x = am
	bi = b + 8
	bj = 3
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = an
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		bs = an
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = br + 1
	dF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bs = dF
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	S = m.Env.PyObject_VectorcallMethod(m, dH, b+8, int32(-2147483646), int32(0))
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto D
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if S == 0 {
		c = l1
		d = 551
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bv {
		goto E
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bw
	if bw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	bx = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[284])))
	ao = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[292])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dI, ao, dJ)
	a = m.M
	if K == 0 {
		goto aJ
	}
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		j = K
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = by + 1
	j = K
F:
	dN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dO = m.G43
	if dN == dO {
		goto aK
	}
	z = 0
	L = j
	bF = b + 12
	bG = -2147483648
aL:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	bH = Fn11686(m, L, bF, bG, ar)
	a = m.M
	if z == ar {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ
	if bJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bK {
		goto G
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bL
	if bL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	if bH != 0 {
		goto aM
	}
	c = l1
	d = 554
	goto a
aJ:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto H
	}
	dK = m.G11
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bz, dL)
	a = m.M
	if dM != 0 {
		goto aN
	}
	c = l1
	d = 554
	goto a
H:
	bA = Fn11701(m, ao)
	a = m.M
	if bA != 0 {
		j = bA
		goto F
	}
	c = l1
	d = 554
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aK:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bB {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bB + 1
aO:
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bC {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bC + 1
aP:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto I
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	z = aq
	L = ap
	bF = b + 8
	bG = 1
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bH
	bM = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[284])))
	as = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[293])))
	dQ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dP, as, dQ)
	a = m.M
	if N == 0 {
		goto aQ
	}
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bN {
		k = N
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bN + 1
	k = N
J:
	dU = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[294])))
	dV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bR == 0 {
		goto aR
	}
	dW = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, k, bQ)
	a = m.M
	l = dW
aS:
	if l != 0 {
		goto aT
	}
	D = k
	E = 555
	goto c
aQ:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto K
	}
	dR = m.G11
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, bO, dS)
	a = m.M
	if dT != 0 {
		goto aU
	}
	c = l1
	d = 555
	goto a
K:
	bP = Fn11701(m, as)
	a = m.M
	if bP != 0 {
		k = bP
		goto J
	}
	c = l1
	d = 555
	goto a
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aR:
	dX = m.Env.PyObject_GetAttr(m, k, bQ)
	a = m.M
	l = dX
	goto aS
aT:
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto L
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	dY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dZ = m.G43
	if dY == dZ {
		goto aV
	}
	O = l
	A = 0
	bY = b + 12
	bZ = -2147483646
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	eH = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = base.I64_rotl(eH, int64(32))
	b0 = 0
	T = Fn11686(m, O, bY, bZ, b0)
	a = m.M
	if A == b0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b1 {
		goto k
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b2
	if b2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b3 {
		goto M
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b4
	if b4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	if T != 0 {
		goto aX
	}
	c = l1
	d = 555
	goto a
aV:
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bU {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bU + 1
aY:
	bV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bV {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bV + 1
aZ:
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	O = at
	A = au
	bY = b + 8
	bZ = 3
	goto aW
aX:
	b5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b5 {
		goto O
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b6
	if b6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b7 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b7 + 1
a0:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[295])))
	V = m.Env.PyObject_VectorcallMethod(m, d1, b+8, int32(-2147483647), b8)
	a = m.M
	Fn11661(m, U)
	a = m.M
	if V == 0 {
		az = 558
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b9 {
		goto P
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ca
	if ca != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
P:
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cb = Fn11913(m, l0, d2, b+44)
	a = m.M
	if cb == 1 {
		goto a1
	}
	if cb != 0 {
		az = 561
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cc {
		goto Q
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cd
	if cd != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto o
a1:
	Fn11722(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
aj:
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto R
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
R:
	cj = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[284])))
	aw = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[293])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aw, d7)
	a = m.M
	if P == 0 {
		goto a2
	}
	ck = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ck {
		n = P
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ck + 1
	n = P
S:
	eb = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[297])))
	ec = *(*int32)(unsafe.Add(a, uint32(n)+4))
	co = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if co == 0 {
		goto a3
	}
	ed = m.T0[co].(func(*base.Module, int32, int32) int32)(m, n, cn)
	a = m.M
	o = ed
a4:
	if o != 0 {
		goto a5
	}
	ad = n
	ae = 564
	goto n
a2:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto T
	}
	d8 = m.G11
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, cl, d9)
	a = m.M
	if ea != 0 {
		goto a6
	}
	c = l1
	d = 564
	goto a
T:
	cm = Fn11701(m, aw)
	a = m.M
	if cm != 0 {
		n = cm
		goto S
	}
	c = l1
	d = 564
	goto a
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
a3:
	ee = m.Env.PyObject_GetAttr(m, n, cn)
	a = m.M
	o = ee
	goto a4
a5:
	cp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cp {
		goto U
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cq
	if cq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	ef = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eg = m.G43
	if ef == eg {
		goto a7
	}
	C = 0
	Q = o
	cv = b + 12
	cw = -2147483646
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	eI = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = base.I64_rotl(eI, int64(32))
	cx = 0
	X = Fn11686(m, Q, cv, cw, cx)
	a = m.M
	if C == cx {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cy {
		goto l
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cz
	if cz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	cA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cA {
		goto V
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cB
	if cB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
V:
	if X != 0 {
		goto a9
	}
	c = l1
	d = 564
	goto a
a7:
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cr {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cr + 1
ba:
	cs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cs {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cs + 1
bb:
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		goto W
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	C = ay
	Q = ax
	cv = b + 8
	cw = 3
	goto a8
a9:
	cC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cC {
		goto X
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cD
	if cD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
X:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < cF {
		goto b
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = cF + 1
	goto b
ah:
	cH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cH {
		goto Y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cI
	if cI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Y:
	aA = 564
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[293])))
	s = Fn11685(m, em)
	a = m.M
	if s == 0 {
		u = Y
		ac = aA
		goto e
	}
	en = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[297])))
	eo = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if cK == 0 {
		goto bc
	}
	ep = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, s, cJ)
	a = m.M
	p = ep
bd:
	if p != 0 {
		goto be
	}
	u = s
	ac = aA
	goto e
bc:
	eq = m.Env.PyObject_GetAttr(m, s, cJ)
	a = m.M
	p = eq
	goto bd
be:
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cL {
		goto Z
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cM
	if cM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	er = *(*int32)(unsafe.Add(a, uint32(p)+4))
	es = m.G43
	if er == es {
		goto bf
	}
	aD = 0
	R = p
	cR = b + 12
	cS = -2147483646
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	eJ = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = base.I64_rotl(eJ, int64(32))
	ab = Fn11686(m, R, cR, cS, 0)
	a = m.M
	Fn11661(m, aD)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cT {
		goto aa
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cU
	if cU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aa:
	if ab != 0 {
		goto bh
	}
	u = 0
	ac = aA
	goto e
bf:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cN {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cN + 1
bi:
	cO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cO {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cO + 1
bj:
	cP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cP {
		goto ab
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cQ
	if cQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	aD = aC
	R = aB
	cR = b + 8
	cS = 3
	goto bg
bh:
	cV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cV {
		goto ac
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cW
	if cW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ac:
	et = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn11696(m, t, et, eu, ev)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11708(m, t, ew, ex, ey)
	a = m.M
	c = t
	d = az
	goto a
}
func Fn12878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, dT, b, aN, aO, aP, bd, aQ, be, aR, bf, aS, bg, dU, dV, bh int32
	var dW, Z, bi, aa, bj, dX, bk, dY, bl, ab, bm, dZ, bn, d0, bo, ac int32
	var d1, aT, d2, ad, bp, bq, ae, br, aU, aV, aW, bs, aX, bt, d3, af int32
	var bu, bv, d4, bw, d5, bx, by, d6, bz, d7, bA, P, d8, bB, bC, d9 int32
	var ea, eb, l, r, i, bD, s, bE, bF, bG, ec, ed, bH, ag, ee, ef int32
	var bI, eg, eh, Q, bJ, bK, bL, aY, ei, bM, bN, ej, ek, ah, el, bO int32
	var em, bP, en, t, eo, ai, bQ, bR, u, j, k, bS, n, ep, eq, er int32
	var bT, aZ, bU, bV, bW, bX, es, et, eu, ev, ew, ex, bY, a0, bZ, ey int32
	var R, ez, aj, a1, b0, c, b1, b2, b3, b4, b5, b6, b7, eA, eB, eC int32
	var eD, y, eE, eF, S, T, b8, b9, a2, a3, ca, cb, ak, v, z, al int32
	var F, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, eG, eH int32
	var G, a4, cp, cq, cr, eI, eJ, eK, eL, eM, eN, eO, eP, cs, ct, cu int32
	var cv, cw, eQ, H, U, cx, cy, cz, cA, cB, A, B, cC, cD, cE, w int32
	var p, q, cF, o, eR, eS, eT, cG, a5, cH, cI, cJ, cK, eU, eV, eW int32
	var eX, eY, eZ, cL, a6, cM, e0, V, e1, am, a7, cN, d, cO, cP, cQ int32
	var cR, cS, cT, e2, e3, e4, e5, x, cU, cV, cW, cX, cY, cZ, c0, e6 int32
	var e7, I, a8, c1, c2, c3, e8, e9, fa, fb, fc, fd, fe, ff, c4, c5 int32
	var fg, J, W, c6, c7, c8, c9, da, C, D, db, an, ao, ap, aq, ar int32
	var dc, dd, as, at, au, av, aw, de, df, ax, ay, az, aA, aB, e, f int32
	var g, h, dg, a9, ba, E, dh, K, L, N, O, di, dj, dk, dl, dm int32
	var dn, aC, do, dp, aD, dq, dr, aE, ds, dt, aF, du, dv, aG, dw, dx int32
	var dy, aH, fh, fi, fj, aI, dz, dA, aJ, dB, dC, aK, dD, dE, aL, dF int32
	var dG, aM, dH, dI, dJ, X int32
	var dK, fk, fl, fm, fn, fo, dL, bb, dM, fp, fq, dN, dO, fr, fs, dP int64
	var bc, dQ, ft, fu, dR, dS int64
	var fv, fw float64
	_, _, _ = d8, eb, fj
	Y = 0
	dK = 0
	dT = m.G0
	b = dT - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dK
	aN = m.G1
	fk = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fm
	if l3 == Y {
		goto F
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto m
	}
	if aO == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 14438
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 30434
	d8 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ag
	}
	bB = P + 6331
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	if l2 < 2 {
		goto ai
	}
	bC = 4
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	d9 = m.G10
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, P+123345, b)
	a = m.M
e:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aJ == 0 {
		goto n
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dB {
		goto n
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dC
	if dC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
n:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aK == 0 {
		goto o
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dD {
		goto o
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dE
	if dE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
o:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aL == 0 {
		goto p
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dF {
		goto p
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dG
	if dG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
p:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aM == 0 {
		goto q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dH {
		goto q
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dI
	if dI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
q:
	dJ = m.G1
	Fn12830(m, dJ+14431, 21, dJ+811)
	a = m.M
	X = 0
f:
	m.G0 = b + 128
	return X
m:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aI == 0 {
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dz {
		goto e
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dA
	if dA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 14438
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 30434
	fh = m.G10
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, aH+123345, b+32)
	a = m.M
	goto m
g:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bE + 1
ak:
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bF + 1
al:
	bG = 0
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[301])))
	bH = Fn12879(m, i, ed)
	a = m.M
	if bG <= bH {
		goto am
	}
	e = 0
	f = r
	g = i
	h = 34
a:
	dg = m.G1
	Fn12830(m, dg+14431, h, dg+811)
	a = m.M
	K = e
	L = f
	N = g
	O = bG
L:
	if K == 0 {
		goto r
	}
	di = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < di {
		goto r
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dj
	if dj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	if N == 0 {
		goto s
	}
	dk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dk {
		goto s
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dl
	if dl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
s:
	if L == 0 {
		goto t
	}
	dm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dm {
		goto t
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dn
	if dn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aC == 0 {
		goto u
	}
	do = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < do {
		goto u
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dp
	if dp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
u:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aD == 0 {
		goto v
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dq {
		goto v
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dr
	if dr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
v:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE == 0 {
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ds {
		goto w
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dt
	if dt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aF == 0 {
		goto x
	}
	du = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < du {
		goto x
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dv
	if dv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aG == 0 {
		X = O
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dw {
		X = O
		goto f
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dx
	if dx != 0 {
		X = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	X = O
	goto f
F:
	switch l2 + -2 {
	case 0:
		aU = Y
		aV = 0
		goto M
	case 1:
		bq = Y
		goto N
	case 2:
		goto an
	default:
		goto af
	}
G:
	dU = m.G1
	dV = Fn12873(m, l3, l1+l2<<2, b+64, b+96, l2, aO, dU+14438)
	a = m.M
	if dV < 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bh != 0 {
		aa = bh
		goto ao
	}
	dW = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[301])))
	bi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bi {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bi + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = Z
ao:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bj != 0 {
		ab = bj
		goto aq
	}
	dX = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < bk {
		goto ar
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = bk + 1
ar:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	ab = bl
aq:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bm != 0 {
		ac = bm
		goto as
	}
	dZ = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bn {
		goto at
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bn + 1
at:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bo
	ac = bo
as:
	if 1 < uint32(l2) {
		l = ac
		r = ab
		i = aa
		goto g
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if d1 == 0 {
		dy = l2
		goto K
	}
	aT = l2 + 1
	if aT == 2 {
		l = ac
		r = ab
		i = aa
		goto g
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b+96+aT<<2)))
	if d2 == 0 {
		dy = aT
		goto K
	}
	l = ac
	r = ab
	i = aa
	goto g
H:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bg {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bg + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	goto G
I:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bf {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bf + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	goto H
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < be {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = be + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	goto I
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bd {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bd + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
	goto J
M:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bs {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bs + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bt {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bt + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	if aV != 0 {
		bv = aV
		goto aA
	}
	d3 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[301])))
	bu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bu {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bu + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	bv = af
aA:
	if aU != 0 {
		by = aU
		goto aC
	}
	d4 = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < bw {
		goto aD
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = bw + 1
aD:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	by = bx
aC:
	d6 = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < bz {
		goto aE
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d7))) = bz + 1
aE:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bA
	l = bA
	r = by
	i = bv
	goto g
N:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	br = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < br {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = br + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	aU = bq
	aV = ae
	goto M
an:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bp {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bp + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	bq = ad
	goto N
ag:
	bB = P + 7301
	goto ah
ai:
	bC = 2
	goto aj
O:
	dh = *(*int32)(unsafe.Add(a, uint32(E)))
	if dh <= 1073741823 {
		goto aH
	}
	K = a9
	L = ba
	N = E
	O = E
	goto L
am:
	if bH == 0 {
		goto aI
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ef
	bI = 35
	eg = m.G25
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	Q = Fn12853(m, eh, b+68, -2147483647)
	a = m.M
	if Q == ag {
		e = ag
		f = r
		g = i
		h = bI
		goto a
	}
	Fn12880(m, Q)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bJ {
		e = ag
		f = r
		g = i
		h = bI
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bK
	bL = 35
	aY = 0
	if bK == aY {
		ax = Q
		ay = aY
		az = r
		aA = i
		aB = bL
		goto h
	}
	e = aY
	f = r
	g = i
	h = bL
	goto a
h:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	e = ay
	f = az
	g = aA
	h = aB
	goto a
aI:
	ei = m.G5
	if r != ei {
		t = r
		goto i
	}
	bM = m.Env.PyObject_Size(m, s)
	a = m.M
	bN = 37
	ej = m.G5
	if bM != -1 {
		goto aJ
	}
	e = 0
	f = ej
	g = i
	h = bN
	goto a
i:
	eo = m.G5
	ai = Fn12881(m, i, t)
	a = m.M
	if l == eo {
		goto aK
	}
	bQ = 0
	bR = 48
	if ai < bQ {
		e = bQ
		f = t
		g = i
		h = bR
		goto a
	}
	u = 0
	j = t
	k = i
	bS = ai
aL:
	if bS != 0 {
		goto aM
	}
	a9 = u
	ba = j
	E = k
	goto O
aJ:
	ek = m.G5
	ah = m.Env.PyLong_FromSsize_t(m, bM)
	a = m.M
	if ah == 0 {
		e = 0
		f = ek
		g = i
		h = bN
		goto a
	}
	el = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < bO {
		t = ah
		goto i
	}
	em = m.G5
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = bP
	if bP != 0 {
		t = ah
		goto i
	}
	en = m.G5
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
	t = ah
	goto i
P:
	de = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < de {
		e = at
		f = au
		g = av
		h = aw
		goto a
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = df
	if df != 0 {
		e = at
		f = au
		g = av
		h = aw
		goto a
	}
	ax = as
	ay = at
	az = au
	aA = av
	aB = aw
	goto h
Q:
	dc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dc {
		e = ao
		f = ap
		g = aq
		h = ar
		goto a
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dd
	if dd == 0 {
		ax = an
		ay = ao
		az = ap
		aA = aq
		aB = ar
		goto h
	}
	e = ao
	f = ap
	g = aq
	h = ar
	goto a
aK:
	cD = 0
	cE = 41
	if ai < cD {
		e = cD
		f = t
		g = i
		h = cE
		goto a
	}
	w = 0
	p = t
	q = i
	cF = ai
aN:
	if cF == 0 {
		a9 = w
		ba = p
		E = q
		goto O
	}
	o = Fn12882(m, q, p)
	a = m.M
	if o != 0 {
		goto aO
	}
	e = w
	f = p
	g = q
	h = 42
	goto a
aM:
	n = Fn12882(m, k, j)
	a = m.M
	if n == 0 {
		e = u
		f = j
		g = k
		h = 49
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eq = m.G36
	er = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[303])))
	if ep != eq {
		goto aP
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aZ&1 == 0 {
		goto aQ
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if bU <= 1073741823 {
		goto aR
	}
	c = n
y:
	if u == 0 {
		goto z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b1 {
		goto z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	if b2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b3 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b3 + 1
aS:
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+52))
	b6 = *(*int32)(unsafe.Add(a, uint32(b4)+56))
	if b6 == 0 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if b7 == 0 {
		goto R
	}
	eA = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, s, c)
	a = m.M
	y = eA
S:
	if y == 0 {
		goto aT
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eF = m.G43
	if eE == eF {
		goto aU
	}
	ak = -2147483647
	v = 0
	z = l
	al = b + 68
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	F = Fn12853(m, z, al, ak)
	a = m.M
	if v == 0 {
		goto B
	}
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cc {
		goto B
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cd
	if cd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		goto T
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	if cf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	cg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cg {
		goto U
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ch
	if ch != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	if F != 0 {
		goto aV
	}
	e = c
	f = j
	g = k
	h = 50
	goto a
V:
	if 1073741823 < a1 {
		c = aj
		goto y
	}
	b0 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b0
	if b0 != 0 {
		c = aj
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = aj
	goto y
j:
	if R != 0 {
		goto aW
	}
	an = n
	ao = u
	ap = j
	aq = k
	ar = 49
	goto Q
aX:
	bY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bW != 0 {
		goto aY
	}
	a0 = bY
aZ:
	bZ = base.I32_div_s(a0, int32(2))
	ey = m.Env.PyLong_FromLong(m, bZ-base.B2i32(a0 < bZ<<1))
	a = m.M
	R = ey
	goto j
aP:
	ex = m.Env.PyNumber_FloorDivide(m, n, bT)
	a = m.M
	R = ex
	goto j
aQ:
	bW = aZ & 2
	bX = int32(uint32(aZ) >> 3)
	if bX == 1 {
		goto aX
	}
	if bX != 2 {
		goto a0
	}
	fn = int64(*(*uint32)(unsafe.Add(a, uint32(n)+16)))
	fo = int64(*(*uint32)(unsafe.Add(a, uint32(n)+12)))
	dL = fn<<30 | fo
	if bW != 0 {
		goto a1
	}
	bb = dL
a2:
	dM = base.I64_div_s(bb, int64(2))
	es = m.Env.PyLong_FromLongLong(m, dM-base.I64_extend_i32_u(base.B2i32(bb < dM<<1)))
	a = m.M
	R = es
	goto j
aR:
	bV = bU + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = bV
	aj = n
	a1 = bV
	goto V
a0:
	et = m.G36
	eu = *(*int32)(unsafe.Add(a, uint32(et)+48))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+116))
	ew = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, n, bT)
	a = m.M
	R = ew
	goto j
a1:
	bb = 0 - dL
	goto a2
aY:
	a0 = 0 - bY
	goto aZ
aW:
	ez = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = R
	a1 = ez
	goto V
R:
	if b5 == 0 {
		goto a3
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	if eB != 0 {
		eC = Fn12883(m, s, c)
		a = m.M
		y = eC
		goto S
	}
a3:
	eD = Fn12884(m, s, c)
	a = m.M
	y = eD
	goto S
b:
	cC = Fn12881(m, B, A)
	a = m.M
	if 0 <= cC {
		u = c
		j = A
		k = B
		bS = cC
		goto aL
	}
	e = c
	f = A
	g = B
	h = bR
	goto a
W:
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	A = cz
	B = cA
	goto b
C:
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if cx <= 1073741823 {
		goto a4
	}
	A = j
	B = U
	goto b
c:
	if H != 0 {
		U = H
		goto C
	}
	e = c
	f = j
	g = k
	h = 53
	goto a
a5:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cq != 0 {
		goto a6
	}
	cw = cv
a7:
	eQ = m.Env.PyLong_FromLong(m, cw+1)
	a = m.M
	H = eQ
	goto c
aT:
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	if cs <= 1073741823 {
		goto a8
	}
	e = c
	f = j
	g = k
	h = 50
	goto a
aU:
	S = *(*int32)(unsafe.Add(a, uint32(l)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b8 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b8 + 1
a9:
	b9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b9 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b9 + 1
ba:
	a2 = 2
	a3 = b + 64
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		ak = a2
		v = T
		z = S
		al = a3
		goto A
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb != 0 {
		ak = a2
		v = T
		z = S
		al = a3
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ak = a2
	v = T
	z = S
	al = a3
	goto A
aV:
	ci = Fn12881(m, bD, F)
	a = m.M
	if !(0 <= ci) {
		as = F
		at = c
		au = j
		av = k
		aw = 50
		goto P
	}
	cj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	if ci == 0 {
		goto bb
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cl + 1
bc:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if cm <= 1073741823 {
		goto bd
	}
	A = c
	B = k
	goto b
bb:
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eG = m.G36
	eH = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[304])))
	if co != eG {
		goto be
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4&1 == 0 {
		goto bf
	}
	cp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cp {
		U = G
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cp + 1
	U = G
	goto C
bd:
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn == 0 {
		cz = c
		cA = k
		cB = j
		goto W
	}
	A = c
	B = k
	goto b
be:
	eN = m.G35
	if co != eN {
		goto bg
	}
	fv = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eO = m.Env.PyFloat_FromDouble(m, base.F64_add(fv, float64(1)))
	a = m.M
	H = eO
	goto c
bf:
	cq = a4 & 2
	cr = int32(uint32(a4) >> 3)
	if cr == 1 {
		goto a5
	}
	if cr != 2 {
		goto bh
	}
	fp = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	fq = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	dN = fp<<30 | fq
	if cq != 0 {
		goto bi
	}
	dO = dN
bj:
	eI = m.Env.PyLong_FromLongLong(m, dO+1)
	a = m.M
	H = eI
	goto c
bh:
	eJ = m.G36
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+48))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	H = eM
	goto c
bi:
	dO = 0 - dN
	goto bj
bg:
	eP = m.Env.PyNumber_Add(m, c, G)
	a = m.M
	H = eP
	goto c
a8:
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ct
	cu = 50
	if ct != 0 {
		e = c
		f = j
		g = k
		h = cu
		goto a
	}
	ax = l
	ay = c
	az = j
	aA = k
	aB = cu
	goto h
a6:
	cw = 0 - cv
	goto a7
a4:
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		A = j
		B = U
		goto b
	}
	cz = j
	cA = U
	cB = k
	goto W
bk:
	e = d
	f = C
	g = D
	h = cE
	goto a
aO:
	eR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eS = m.G36
	eT = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[303])))
	if eR != eS {
		goto bl
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if a5&1 == 0 {
		goto bm
	}
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	if cH <= 1073741823 {
		goto bn
	}
	d = o
D:
	if w == 0 {
		goto E
	}
	cO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cO {
		goto E
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cP
	if cP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+52))
	cS = *(*int32)(unsafe.Add(a, uint32(cQ)+56))
	if cS == 0 {
		goto Y
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if cT == 0 {
		goto Y
	}
	e2 = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, s, d)
	a = m.M
	x = e2
Z:
	if x != 0 {
		goto bo
	}
	e = d
	f = p
	g = q
	h = 43
	goto a
aa:
	if 1073741823 < a7 {
		d = am
		goto D
	}
	cN = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cN
	if cN != 0 {
		d = am
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = am
	goto D
k:
	if V != 0 {
		goto bp
	}
	as = o
	at = w
	au = p
	av = q
	aw = 42
	goto P
bq:
	cL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if cJ != 0 {
		goto br
	}
	a6 = cL
bs:
	cM = base.I32_div_s(a6, int32(2))
	e0 = m.Env.PyLong_FromLong(m, cM-base.B2i32(a6 < cM<<1))
	a = m.M
	V = e0
	goto k
bl:
	eZ = m.Env.PyNumber_FloorDivide(m, o, cG)
	a = m.M
	V = eZ
	goto k
bm:
	cJ = a5 & 2
	cK = int32(uint32(a5) >> 3)
	if cK == 1 {
		goto bq
	}
	if cK != 2 {
		goto bt
	}
	fr = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	fs = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	dP = fr<<30 | fs
	if cJ != 0 {
		goto bu
	}
	bc = dP
bv:
	dQ = base.I64_div_s(bc, int64(2))
	eU = m.Env.PyLong_FromLongLong(m, dQ-base.I64_extend_i32_u(base.B2i32(bc < dQ<<1)))
	a = m.M
	V = eU
	goto k
bn:
	cI = cH + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = cI
	am = o
	a7 = cI
	goto aa
bt:
	eV = m.G36
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+48))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+116))
	eY = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, o, cG)
	a = m.M
	V = eY
	goto k
bu:
	bc = 0 - dP
	goto bv
br:
	a6 = 0 - cL
	goto bs
bp:
	e1 = *(*int32)(unsafe.Add(a, uint32(o)))
	am = V
	a7 = e1
	goto aa
Y:
	if cR == 0 {
		goto bw
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	if e3 != 0 {
		e4 = Fn12883(m, s, d)
		a = m.M
		x = e4
		goto Z
	}
bw:
	e5 = Fn12884(m, s, d)
	a = m.M
	x = e5
	goto Z
bo:
	cU = Fn12881(m, bD, x)
	a = m.M
	if !(0 <= cU) {
		an = x
		ao = d
		ap = p
		aq = q
		ar = 43
		goto Q
	}
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cV {
		goto ab
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cW
	if cW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	if cU == 0 {
		goto bx
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cX {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cX + 1
by:
	cY = *(*int32)(unsafe.Add(a, uint32(p)))
	if cY <= 1073741823 {
		goto bz
	}
	C = d
	D = q
l:
	db = Fn12881(m, D, C)
	a = m.M
	if 0 <= db {
		w = d
		p = C
		q = D
		cF = db
		goto aN
	}
	goto bk
ac:
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	C = c9
	D = da
	goto l
bx:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e6 = m.G36
	e7 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[304])))
	if c0 != e6 {
		goto bA
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a8&1 == 0 {
		goto bB
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c1 {
		W = I
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c1 + 1
	W = I
ad:
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if c6 <= 1073741823 {
		goto bC
	}
	C = p
	D = W
	goto l
bz:
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cZ
	if cZ == 0 {
		c8 = p
		c9 = d
		da = q
		goto ac
	}
	C = d
	D = q
	goto l
d:
	if J != 0 {
		W = J
		goto ad
	}
	e = d
	f = p
	g = q
	h = 46
	goto a
bD:
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c2 != 0 {
		goto bE
	}
	c5 = c4
bF:
	fg = m.Env.PyLong_FromLong(m, c5+1)
	a = m.M
	J = fg
	goto d
bA:
	fd = m.G35
	if c0 != fd {
		goto bG
	}
	fw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fe = m.Env.PyFloat_FromDouble(m, base.F64_add(fw, float64(1)))
	a = m.M
	J = fe
	goto d
bB:
	c2 = a8 & 2
	c3 = int32(uint32(a8) >> 3)
	if c3 == 1 {
		goto bD
	}
	if c3 != 2 {
		goto bH
	}
	ft = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	fu = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	dR = ft<<30 | fu
	if c2 != 0 {
		goto bI
	}
	dS = dR
bJ:
	e8 = m.Env.PyLong_FromLongLong(m, dS+1)
	a = m.M
	J = e8
	goto d
bH:
	e9 = m.G36
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+48))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, d, I)
	a = m.M
	J = fc
	goto d
bI:
	dS = 0 - dR
	goto bJ
bG:
	ff = m.Env.PyNumber_Add(m, d, I)
	a = m.M
	J = ff
	goto d
bE:
	c5 = 0 - c4
	goto bF
bC:
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c7
	if c7 != 0 {
		C = p
		D = W
		goto l
	}
	c8 = q
	c9 = p
	da = W
	goto ac
aH:
	*(*int32)(unsafe.Add(a, uint32(E))) = dh + 1
	K = a9
	L = ba
	N = E
	O = E
	goto L
}
func Fn12895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, dX, b, aN, aO, aP, bd, aQ, be, aR, bf, aS, bg, dY, dZ, bh int32
	var d0, Z, bi, aa, bj, d1, bk, d2, bl, ab, bm, d3, bn, d4, bo, ac int32
	var d5, aT, d6, ad, bp, bq, ae, br, aU, aV, aW, bs, aX, bt, d7, af int32
	var bu, bv, d8, bw, d9, bx, by, ea, bz, eb, bA, P, ec, bB, bC, ed int32
	var ee, ef, l, r, i, bD, s, bE, bF, bG, eg, eh, bH, ag, ei, ej int32
	var bI, ek, el, Q, bJ, bK, bL, aY, em, bM, bN, en, eo, ah, ep, bO int32
	var eq, bP, er, t, es, ai, bQ, bR, u, j, k, bS, n, et, eu, ev int32
	var bT, aZ, bU, bV, bW, bX, ew, ex, ey, ez, eA, eB, bY, a0, bZ, eC int32
	var R, eD, aj, a1, b0, c, b1, b2, b3, b4, b5, b6, b7, eE, eF, eG int32
	var eH, y, eI, eJ, S, T, b8, b9, a2, a3, ca, cb, ak, v, z, al int32
	var B, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, eK, eL, C, a4, cm int32
	var cn, co, eM, eN, eO, eP, eQ, eR, eS, eT, cp, cq, cr, cs, ct, cu int32
	var cv, cw, eU, D, U, cx, cy, cz, cA, cB, cC, cD, E, F, cE, cF int32
	var cG, w, p, q, cH, o, eV, eW, eX, cI, a5, cJ, cK, cL, cM, eY int32
	var eZ, e0, e1, e2, e3, cN, a6, cO, e4, V, e5, am, a7, cP, d, cQ int32
	var cR, cS, cT, cU, cV, e6, e7, e8, e9, x, cW, cX, cY, cZ, fa, fb int32
	var G, a8, c0, c1, c2, fc, fd, fe, ff, fg, fh, fi, fj, c3, c4, c5 int32
	var c6, c7, fk, H, W, c8, c9, da, db, dc, dd, de, I, J, df, an int32
	var ao, ap, aq, ar, dg, dh, as, at, au, av, aw, di, dj, ax, ay, az int32
	var aA, aB, e, f, g, h, dk, a9, ba, A, dl, K, L, N, O, dm int32
	var dn, do, dp, dq, dr, aC, ds, dt, aD, du, dv, aE, dw, dx, aF, dy int32
	var dz, aG, dA, dB, dC, aH, fl, fm, fn, aI, dD, dE, aJ, dF, dG, aK int32
	var dH, dI, aL, dJ, dK, aM, dL, dM, dN, X int32
	var dO, fo, fp, fq, fr, fs, dP, bb, dQ, ft, fu, dR, dS, fv, fw, dT int64
	var bc, dU, fx, fy, dV, dW int64
	var fz, fA float64
	_, _, _ = ec, ef, fn
	Y = 0
	dO = 0
	dX = m.G0
	b = dX - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dO
	aN = m.G1
	fo = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fq
	if l3 == Y {
		goto F
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto l
	}
	if aO == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 14527
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 30434
	ec = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ag
	}
	bB = P + 6331
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	if l2 < 2 {
		goto ai
	}
	bC = 4
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	ed = m.G10
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, P+123345, b)
	a = m.M
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aJ == 0 {
		goto m
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dF {
		goto m
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dG
	if dG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
m:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aK == 0 {
		goto n
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dH {
		goto n
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dI
	if dI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
n:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aL == 0 {
		goto o
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dJ {
		goto o
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dK
	if dK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
o:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aM == 0 {
		goto p
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dL {
		goto p
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dM
	if dM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
p:
	dN = m.G1
	Fn12830(m, dN+14520, 74, dN+811)
	a = m.M
	X = 0
e:
	m.G0 = b + 128
	return X
l:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aI == 0 {
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dD {
		goto d
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dE
	if dE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 14527
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 30434
	fl = m.G10
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, aH+123345, b+32)
	a = m.M
	goto l
f:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bE + 1
ak:
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bF + 1
al:
	bG = 0
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[301])))
	bH = Fn12879(m, i, eh)
	a = m.M
	if bG <= bH {
		goto am
	}
	e = 0
	f = r
	g = i
	h = 87
a:
	dk = m.G1
	Fn12830(m, dk+14520, h, dk+811)
	a = m.M
	K = e
	L = f
	N = g
	O = bG
L:
	if K == 0 {
		goto q
	}
	dm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dm {
		goto q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dn
	if dn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	if N == 0 {
		goto r
	}
	do = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < do {
		goto r
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dp
	if dp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	if L == 0 {
		goto s
	}
	dq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dq {
		goto s
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dr
	if dr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aC == 0 {
		goto t
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ds {
		goto t
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dt
	if dt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
t:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aD == 0 {
		goto u
	}
	du = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < du {
		goto u
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dv
	if dv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE == 0 {
		goto v
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dw {
		goto v
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dx
	if dx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
v:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aF == 0 {
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dy {
		goto w
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dz
	if dz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
w:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aG == 0 {
		X = O
		goto e
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dA {
		X = O
		goto e
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dB
	if dB != 0 {
		X = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	X = O
	goto e
F:
	switch l2 + -2 {
	case 0:
		aU = Y
		aV = 0
		goto M
	case 1:
		bq = Y
		goto N
	case 2:
		goto an
	default:
		goto af
	}
G:
	dY = m.G1
	dZ = Fn12873(m, l3, l1+l2<<2, b+64, b+96, l2, aO, dY+14527)
	a = m.M
	if dZ < 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bh != 0 {
		aa = bh
		goto ao
	}
	d0 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[301])))
	bi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bi {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bi + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = Z
ao:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bj != 0 {
		ab = bj
		goto aq
	}
	d1 = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bk {
		goto ar
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = bk + 1
ar:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	ab = bl
aq:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bm != 0 {
		ac = bm
		goto as
	}
	d3 = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bn {
		goto at
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = bn + 1
at:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bo
	ac = bo
as:
	if 1 < uint32(l2) {
		l = ac
		r = ab
		i = aa
		goto f
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if d5 == 0 {
		dC = l2
		goto K
	}
	aT = l2 + 1
	if aT == 2 {
		l = ac
		r = ab
		i = aa
		goto f
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b+96+aT<<2)))
	if d6 == 0 {
		dC = aT
		goto K
	}
	l = ac
	r = ab
	i = aa
	goto f
H:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bg {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bg + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	goto G
I:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bf {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bf + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	goto H
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < be {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = be + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	goto I
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bd {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bd + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
	goto J
M:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bs {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bs + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bt {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bt + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	if aV != 0 {
		bv = aV
		goto aA
	}
	d7 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[301])))
	bu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bu {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bu + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	bv = af
aA:
	if aU != 0 {
		by = aU
		goto aC
	}
	d8 = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < bw {
		goto aD
	}
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d9))) = bw + 1
aD:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	by = bx
aC:
	ea = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < bz {
		goto aE
	}
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(eb))) = bz + 1
aE:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bA
	l = bA
	r = by
	i = bv
	goto f
N:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	br = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < br {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = br + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	aU = bq
	aV = ae
	goto M
an:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bp {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bp + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	bq = ad
	goto N
ag:
	bB = P + 7301
	goto ah
ai:
	bC = 2
	goto aj
O:
	dl = *(*int32)(unsafe.Add(a, uint32(A)))
	if dl <= 1073741823 {
		goto aH
	}
	K = a9
	L = ba
	N = A
	O = A
	goto L
am:
	if bH == 0 {
		goto aI
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ej
	bI = 88
	ek = m.G25
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	Q = Fn12853(m, el, b+68, -2147483647)
	a = m.M
	if Q == ag {
		e = ag
		f = r
		g = i
		h = bI
		goto a
	}
	Fn12880(m, Q)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bJ {
		e = ag
		f = r
		g = i
		h = bI
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bK
	bL = 88
	aY = 0
	if bK == aY {
		ax = Q
		ay = aY
		az = r
		aA = i
		aB = bL
		goto g
	}
	e = aY
	f = r
	g = i
	h = bL
	goto a
g:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	e = ay
	f = az
	g = aA
	h = aB
	goto a
aI:
	em = m.G5
	if r != em {
		t = r
		goto h
	}
	bM = m.Env.PyObject_Size(m, s)
	a = m.M
	bN = 90
	en = m.G5
	if bM != -1 {
		goto aJ
	}
	e = 0
	f = en
	g = i
	h = bN
	goto a
h:
	es = m.G5
	ai = Fn12881(m, i, t)
	a = m.M
	if l == es {
		goto aK
	}
	bQ = 0
	bR = 101
	if ai < bQ {
		e = bQ
		f = t
		g = i
		h = bR
		goto a
	}
	u = 0
	j = t
	k = i
	bS = ai
aL:
	if bS != 0 {
		goto aM
	}
	a9 = u
	ba = j
	A = k
	goto O
aJ:
	eo = m.G5
	ah = m.Env.PyLong_FromSsize_t(m, bM)
	a = m.M
	if ah == 0 {
		e = 0
		f = eo
		g = i
		h = bN
		goto a
	}
	ep = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < bO {
		t = ah
		goto h
	}
	eq = m.G5
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = bP
	if bP != 0 {
		t = ah
		goto h
	}
	er = m.G5
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	t = ah
	goto h
P:
	di = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < di {
		e = at
		f = au
		g = av
		h = aw
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dj
	if dj != 0 {
		e = at
		f = au
		g = av
		h = aw
		goto a
	}
	ax = as
	ay = at
	az = au
	aA = av
	aB = aw
	goto g
Q:
	dg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dg {
		e = ao
		f = ap
		g = aq
		h = ar
		goto a
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dh
	if dh == 0 {
		ax = an
		ay = ao
		az = ap
		aA = aq
		aB = ar
		goto g
	}
	e = ao
	f = ap
	g = aq
	h = ar
	goto a
aK:
	cF = 0
	cG = 94
	if ai < cF {
		e = cF
		f = t
		g = i
		h = cG
		goto a
	}
	w = 0
	p = t
	q = i
	cH = ai
aN:
	if cH == 0 {
		a9 = w
		ba = p
		A = q
		goto O
	}
	o = Fn12882(m, q, p)
	a = m.M
	if o != 0 {
		goto aO
	}
	e = w
	f = p
	g = q
	h = 95
	goto a
aM:
	n = Fn12882(m, k, j)
	a = m.M
	if n == 0 {
		e = u
		f = j
		g = k
		h = 102
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eu = m.G36
	ev = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[303])))
	if et != eu {
		goto aP
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aZ&1 == 0 {
		goto aQ
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if bU <= 1073741823 {
		goto aR
	}
	c = n
x:
	if u == 0 {
		goto y
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b1 {
		goto y
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	if b2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b3 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b3 + 1
aS:
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+52))
	b6 = *(*int32)(unsafe.Add(a, uint32(b4)+56))
	if b6 == 0 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if b7 == 0 {
		goto R
	}
	eE = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, s, c)
	a = m.M
	y = eE
S:
	if y == 0 {
		goto aT
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eJ = m.G43
	if eI == eJ {
		goto aU
	}
	ak = -2147483647
	v = 0
	z = l
	al = b + 68
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	B = Fn12853(m, z, al, ak)
	a = m.M
	if v == 0 {
		goto A
	}
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cc {
		goto A
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cd
	if cd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		goto T
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	if cf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	cg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cg {
		goto U
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ch
	if ch != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	if B != 0 {
		goto aV
	}
	e = c
	f = j
	g = k
	h = 103
	goto a
V:
	if 1073741823 < a1 {
		c = aj
		goto x
	}
	b0 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b0
	if b0 != 0 {
		c = aj
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = aj
	goto x
i:
	if R != 0 {
		goto aW
	}
	an = n
	ao = u
	ap = j
	aq = k
	ar = 102
	goto Q
aX:
	bY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bW != 0 {
		goto aY
	}
	a0 = bY
aZ:
	bZ = base.I32_div_s(a0, int32(2))
	eC = m.Env.PyLong_FromLong(m, bZ-base.B2i32(a0 < bZ<<1))
	a = m.M
	R = eC
	goto i
aP:
	eB = m.Env.PyNumber_FloorDivide(m, n, bT)
	a = m.M
	R = eB
	goto i
aQ:
	bW = aZ & 2
	bX = int32(uint32(aZ) >> 3)
	if bX == 1 {
		goto aX
	}
	if bX != 2 {
		goto a0
	}
	fr = int64(*(*uint32)(unsafe.Add(a, uint32(n)+16)))
	fs = int64(*(*uint32)(unsafe.Add(a, uint32(n)+12)))
	dP = fr<<30 | fs
	if bW != 0 {
		goto a1
	}
	bb = dP
a2:
	dQ = base.I64_div_s(bb, int64(2))
	ew = m.Env.PyLong_FromLongLong(m, dQ-base.I64_extend_i32_u(base.B2i32(bb < dQ<<1)))
	a = m.M
	R = ew
	goto i
aR:
	bV = bU + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = bV
	aj = n
	a1 = bV
	goto V
a0:
	ex = m.G36
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+48))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+116))
	eA = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, n, bT)
	a = m.M
	R = eA
	goto i
a1:
	bb = 0 - dP
	goto a2
aY:
	a0 = 0 - bY
	goto aZ
aW:
	eD = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = R
	a1 = eD
	goto V
R:
	if b5 == 0 {
		goto a3
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	if eF != 0 {
		eG = Fn12883(m, s, c)
		a = m.M
		y = eG
		goto S
	}
a3:
	eH = Fn12884(m, s, c)
	a = m.M
	y = eH
	goto S
j:
	cE = Fn12881(m, F, E)
	a = m.M
	if 0 <= cE {
		u = c
		j = E
		k = F
		bS = cE
		goto aL
	}
	e = c
	f = E
	g = F
	h = bR
	goto a
W:
	E = cD
	F = cC
	goto j
X:
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	cC = cz
	cD = cA
	goto W
B:
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		cC = U
		cD = j
		goto W
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		E = j
		F = U
		goto j
	}
	cz = U
	cA = j
	cB = k
	goto X
b:
	if D != 0 {
		U = D
		goto B
	}
	e = c
	f = j
	g = k
	h = 104
	goto a
a4:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cn != 0 {
		goto a5
	}
	cw = cv
a6:
	eU = m.Env.PyLong_FromLong(m, cw+1)
	a = m.M
	D = eU
	goto b
aT:
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	if cs <= 1073741823 {
		goto a7
	}
	e = c
	f = j
	g = k
	h = 103
	goto a
aU:
	S = *(*int32)(unsafe.Add(a, uint32(l)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b8 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b8 + 1
a8:
	b9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b9 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b9 + 1
a9:
	a2 = 2
	a3 = b + 64
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		ak = a2
		v = T
		z = S
		al = a3
		goto z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb != 0 {
		ak = a2
		v = T
		z = S
		al = a3
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ak = a2
	v = T
	z = S
	al = a3
	goto z
aV:
	ci = Fn12881(m, B, bD)
	a = m.M
	if !(0 <= ci) {
		as = B
		at = c
		au = j
		av = k
		aw = 103
		goto P
	}
	cj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cj {
		goto Y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ck
	if ck != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	if ci == 0 {
		goto ba
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eK = m.G36
	eL = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[304])))
	if cl != eK {
		goto bb
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4&1 == 0 {
		goto bc
	}
	cm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cm {
		U = C
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cm + 1
	U = C
	goto B
ba:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cp + 1
bd:
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if cq <= 1073741823 {
		goto be
	}
	E = c
	F = k
	goto j
bb:
	eR = m.G35
	if cl != eR {
		goto bf
	}
	fz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eS = m.Env.PyFloat_FromDouble(m, base.F64_add(fz, float64(1)))
	a = m.M
	D = eS
	goto b
bc:
	cn = a4 & 2
	co = int32(uint32(a4) >> 3)
	if co == 1 {
		goto a4
	}
	if co != 2 {
		goto bg
	}
	ft = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	fu = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	dR = ft<<30 | fu
	if cn != 0 {
		goto bh
	}
	dS = dR
bi:
	eM = m.Env.PyLong_FromLongLong(m, dS+1)
	a = m.M
	D = eM
	goto b
bg:
	eN = m.G36
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+48))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	D = eQ
	goto b
bh:
	dS = 0 - dR
	goto bi
bf:
	eT = m.Env.PyNumber_Add(m, c, C)
	a = m.M
	D = eT
	goto b
be:
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		E = c
		F = k
		goto j
	}
	cz = k
	cA = c
	cB = j
	goto X
a7:
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ct
	cu = 103
	if ct != 0 {
		e = c
		f = j
		g = k
		h = cu
		goto a
	}
	ax = l
	ay = c
	az = j
	aA = k
	aB = cu
	goto g
a5:
	cw = 0 - cv
	goto a6
bj:
	e = d
	f = I
	g = J
	h = cG
	goto a
aO:
	eV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eW = m.G36
	eX = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[303])))
	if eV != eW {
		goto bk
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if a5&1 == 0 {
		goto bl
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if cJ <= 1073741823 {
		goto bm
	}
	d = o
C:
	if w == 0 {
		goto D
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cQ {
		goto D
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cR
	if cR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	cS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+52))
	cU = *(*int32)(unsafe.Add(a, uint32(cS)+56))
	if cU == 0 {
		goto Z
	}
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if cV == 0 {
		goto Z
	}
	e6 = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, s, d)
	a = m.M
	x = e6
aa:
	if x != 0 {
		goto bn
	}
	e = d
	f = p
	g = q
	h = 96
	goto a
ab:
	if 1073741823 < a7 {
		d = am
		goto C
	}
	cP = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cP
	if cP != 0 {
		d = am
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = am
	goto C
k:
	if V != 0 {
		goto bo
	}
	as = o
	at = w
	au = p
	av = q
	aw = 95
	goto P
bp:
	cN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if cL != 0 {
		goto bq
	}
	a6 = cN
br:
	cO = base.I32_div_s(a6, int32(2))
	e4 = m.Env.PyLong_FromLong(m, cO-base.B2i32(a6 < cO<<1))
	a = m.M
	V = e4
	goto k
bk:
	e3 = m.Env.PyNumber_FloorDivide(m, o, cI)
	a = m.M
	V = e3
	goto k
bl:
	cL = a5 & 2
	cM = int32(uint32(a5) >> 3)
	if cM == 1 {
		goto bp
	}
	if cM != 2 {
		goto bs
	}
	fv = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	dT = fv<<30 | fw
	if cL != 0 {
		goto bt
	}
	bc = dT
bu:
	dU = base.I64_div_s(bc, int64(2))
	eY = m.Env.PyLong_FromLongLong(m, dU-base.I64_extend_i32_u(base.B2i32(bc < dU<<1)))
	a = m.M
	V = eY
	goto k
bm:
	cK = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = cK
	am = o
	a7 = cK
	goto ab
bs:
	eZ = m.G36
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+48))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+116))
	e2 = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, o, cI)
	a = m.M
	V = e2
	goto k
bt:
	bc = 0 - dT
	goto bu
bq:
	a6 = 0 - cN
	goto br
bo:
	e5 = *(*int32)(unsafe.Add(a, uint32(o)))
	am = V
	a7 = e5
	goto ab
Z:
	if cT == 0 {
		goto bv
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	if e7 != 0 {
		e8 = Fn12883(m, s, d)
		a = m.M
		x = e8
		goto aa
	}
bv:
	e9 = Fn12884(m, s, d)
	a = m.M
	x = e9
	goto aa
bn:
	cW = Fn12881(m, x, bD)
	a = m.M
	if !(0 <= cW) {
		an = x
		ao = d
		ap = p
		aq = q
		ar = 96
		goto Q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cX {
		goto ac
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cY
	if cY != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	if cW == 0 {
		goto bw
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fa = m.G36
	fb = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[304])))
	if cZ != fa {
		goto bx
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a8&1 == 0 {
		goto by
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c0 {
		W = G
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = c0 + 1
	W = G
ad:
	c8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c8 {
		dd = W
		de = p
		goto bz
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c9
	if c9 != 0 {
		I = p
		J = W
		goto E
	}
	da = W
	db = q
	dc = p
bA:
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	dd = da
	de = dc
bz:
	I = de
	J = dd
E:
	df = Fn12881(m, J, I)
	a = m.M
	if 0 <= df {
		w = d
		p = I
		q = J
		cH = df
		goto aN
	}
	goto bj
c:
	if H != 0 {
		W = H
		goto ad
	}
	e = d
	f = p
	g = q
	h = 97
	goto a
bB:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c1 != 0 {
		goto bC
	}
	c7 = c6
bD:
	fk = m.Env.PyLong_FromLong(m, c7+1)
	a = m.M
	H = fk
	goto c
bw:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c3 + 1
bE:
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c4 <= 1073741823 {
		goto bF
	}
	I = d
	J = q
	goto E
bx:
	fh = m.G35
	if cZ != fh {
		goto bG
	}
	fA = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fi = m.Env.PyFloat_FromDouble(m, base.F64_add(fA, float64(1)))
	a = m.M
	H = fi
	goto c
by:
	c1 = a8 & 2
	c2 = int32(uint32(a8) >> 3)
	if c2 == 1 {
		goto bB
	}
	if c2 != 2 {
		goto bH
	}
	fx = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	fy = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	dV = fx<<30 | fy
	if c1 != 0 {
		goto bI
	}
	dW = dV
bJ:
	fc = m.Env.PyLong_FromLongLong(m, dW+1)
	a = m.M
	H = fc
	goto c
bH:
	fd = m.G36
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+48))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	H = fg
	goto c
bI:
	dW = 0 - dV
	goto bJ
bG:
	fj = m.Env.PyNumber_Add(m, d, G)
	a = m.M
	H = fj
	goto c
bF:
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c5
	if c5 != 0 {
		I = d
		J = q
		goto E
	}
	da = q
	db = p
	dc = d
	goto bA
bC:
	c7 = 0 - c6
	goto bD
aH:
	*(*int32)(unsafe.Add(a, uint32(A))) = dl + 1
	K = a9
	L = ba
	N = A
	O = A
	goto L
}
func Fn13397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, c4, b, c5, ai, aj, aL, c6, aM, c7, t, X, c8, c9, da, Y int32
	var aN, c, ak, db, aO, dc, aP, dd, Z, de, df, dg, aQ, aR, dh, j int32
	var di, aS, aT, u, dj, aU, aV, dk, dl, aW, d, dm, aX, aY, v, aZ int32
	var a0, a1, aa, dn, w, a2, do, ab, al, a3, a4, a5, a6, C, z, a7 int32
	var a8, a9, D, ba, bb, bc, bd, be, bf, bg, bh, bi, E, dp, am, x int32
	var dq, bj, an, bk, ao, bl, dr, F, p, q, ds, bm, dt, bn, du, dv int32
	var f, G, bo, dw, ap, dx, H, bp, bq, dy, dz, dA, aq, I, br, bs int32
	var bt, bu, dB, ar, dC, J, bv, bw, dD, dE, dF, as, K, bx, by, bz int32
	var bA, bB, dG, bC, dH, bD, dI, bE, bF, at, bG, dJ, e, L, bH, dK int32
	var au, dL, N, bI, bJ, dM, dN, dO, av, O, bK, bL, bM, bN, dP, aw int32
	var dQ, P, bO, bP, dR, dS, dT, ax, Q, bQ, bR, bS, bT, bU, dU, dV int32
	var r, bV, bW, bX, ay, bY, dW, bZ, dX, b0, dY, dZ, b1, b2, b3, b4 int32
	var d0, b5, d1, b6, d2, d3, i, b7, b8, b9, d4, d5, R, ca, az, cb int32
	var cc, cd, aA, ce, cf, cg, d6, ch, d7, ci, d8, d9, ea, cj, eb, ec int32
	var ed, ee, y, ck, cl, cm, cn, ef, eg, aB, aC, co, cp, cq, aD, S int32
	var cr, ac, cs, ct, cu, cv, cw, cx, eh, cy, ei, cz, ej, ek, el, cA int32
	var em, en, eo, ep, A, cB, cC, cD, cE, aE, aF, g, h, eq, er, cF int32
	var aG, B, aH, T, k, cG, cH, cI, cJ, es, et, eu, ev, ew, aI, cK int32
	var cL, ex, ad, ae, cM, aJ, ey, ez, U, cN, cO, cP, cQ, cR, cS, cT int32
	var l, n, af, cU, cV, s, V, ag, cW, cX, cY, cZ, c0, o, ah, c1 int32
	var c2, c3, W int32
	var eA int64
	_, _ = da, dg
	aK = 0
	c4 = m.G0
	b = c4 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	c5 = m.G1
	eA = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eA
	if l3 == aK {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto b
	}
	if ai == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 56272
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 123923
	de = m.G10
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, Z+123345, b)
	a = m.M
b:
	c3 = m.G1
	Fn13203(m, c3+56240, 359, c3+2568)
	a = m.M
	W = 0
e:
	m.G0 = b + 80
	return W
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	if j != 0 {
		goto af
	}
	s = 0
	V = 365
f:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag == 0 {
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cW {
		goto i
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cX
	if cX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
i:
	if s == 0 {
		goto j
	}
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cY {
		goto j
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cZ
	if cZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	c0 = m.G1
	Fn13203(m, c0+56240, V, c0+2568)
	a = m.M
	o = 0
c:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah == 0 {
		W = o
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c1 {
		W = o
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c2
	if c2 != 0 {
		W = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	W = o
	goto e
ag:
	dh = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	j = dh
	goto x
ah:
	if t == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
k:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	db = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[306])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if aP == ak {
		goto ag
	}
	dd = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	j = dd
	goto x
v:
	if l2 != 1 {
		goto ae
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	c = Y
	goto k
w:
	c6 = m.G1
	aM = 0
	c7 = Fn13324(m, l3, l1+l2<<2, b+56, b+52, l2, ai, c6+56272, aM)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if c7 < aM {
		goto ah
	}
	if l2 != 0 {
		c = t
		goto k
	}
	if t != 0 {
		c = t
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 56272
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 123923
	c8 = m.G10
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, X+123345, b+32)
	a = m.M
	goto b
ad:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	goto w
af:
	di = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[307])))
	u = m.Env.X_PyType_Lookup(m, aS, aT)
	a = m.M
	if u == 0 {
		goto ak
	}
	dj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(dj)+136))
	if aU != 0 {
		goto al
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		d = u
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aV + 1
	d = u
y:
	dm = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[308])))
	v = m.Env.X_PyType_Lookup(m, aX, aY)
	a = m.M
	if v == 0 {
		goto am
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+136))
	if a0 != 0 {
		goto an
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a1 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	w = v
	a2 = aZ
ap:
	do = m.G43
	if a2 == do {
		goto aq
	}
	C = w
	z = 0
	a7 = b + 60
	a8 = -2147483648
ar:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	D = Fn13193(m, C, a7, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	if z == a9 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	if bb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	if D == be {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto A
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	if bg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto B
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(E)+92))
	am = dp
as:
	x = *(*int32)(unsafe.Add(a, uint32(am)))
	if x == 0 {
		goto at
	}
	dq = m.G5
	if x != dq {
		goto au
	}
at:
	bj = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if bj != 0 {
		am = bj
		goto as
	}
	an = 0
	F = an
	p = an
	q = an
av:
	ds = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[309])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bn == 0 {
		goto aw
	}
	du = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, bm)
	a = m.M
	f = du
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	G = 366
	if f != 0 {
		goto ay
	}
	g = 0
	h = G
a:
	Fn13174(m, g)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn13174(m, eq)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn13174(m, er)
	a = m.M
	cF = m.G1
	Fn13203(m, cF+56240, h, cF+2568)
	a = m.M
	Fn13334(m, E, b+76, b+68, b+72)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	T = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if T == 0 {
		ae = B
		goto n
	}
	k = Fn13200(m, d, T)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto C
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	cI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cI {
		goto D
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cJ
	if cJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	if k == 0 {
		ae = B
		goto n
	}
	es = m.G31
	if k == es {
		goto E
	}
	et = m.G30
	if k == et {
		goto E
	}
	eu = m.G5
	if k != eu {
		goto az
	}
E:
	ev = m.G31
	aI = base.B2i32(k == ev)
aA:
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cK {
		goto F
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cL
	if cL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	if aI < 0 {
		ae = B
		goto n
	}
	if aI != 0 {
		goto aB
	}
	ex = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13227(m, ex, aG, B, aH)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = ad
n:
	Fn13335(m, E, p, F, q)
	a = m.M
	l = ae
	n = 365
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		s = l
		V = n
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cU {
		s = l
		V = n
		goto f
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cV
	if cV != 0 {
		s = l
		V = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	s = l
	V = n
	goto f
g:
	l = 0
	n = 365
	goto d
al:
	aW = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, u, j, aS)
	a = m.M
	if aW == 0 {
		goto g
	}
	d = aW
	goto y
ak:
	dk = m.G4
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	m.Env.PyErr_SetObject(m, dl, aT)
	a = m.M
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cM + 1
aC:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	U = m.Env.PyObject_VectorcallMethod(m, ez, b+56, int32(-2147483647), aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto G
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if U != 0 {
		goto aD
	}
	l = aJ
	n = 375
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	g = aE
	h = aF
	goto a
H:
	aE = f
	aF = 366
	goto o
p:
	cr = *(*int32)(unsafe.Add(a, uint32(E)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = F
	if ac == 0 {
		goto q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cs {
		goto q
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ct
	if ct != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	if p == 0 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cu {
		goto r
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cv
	if cv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if q == 0 {
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		goto s
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	eh = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[311])))
	ei = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(ei)+64))
	if cz != 0 {
		goto aE
	}
	ej = m.Env.PyObject_Call(m, d, cy, int32(0))
	a = m.M
	A = ej
I:
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto J
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	if cC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	if A == 0 {
		goto g
	}
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cD {
		o = S
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cE
	if cE != 0 {
		o = S
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	o = S
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(aD))) = cq + 1
	S = aD
	goto p
m:
	aB = 365
	aC = 0
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		l = aC
		n = aB
		goto d
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp != 0 {
		l = aC
		n = aB
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = aC
	n = aB
	goto d
am:
	ef = m.G4
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	m.Env.PyErr_SetObject(m, eg, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto m
an:
	aa = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, v, j, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	if aa == 0 {
		goto m
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	w = aa
	a2 = dn
	goto ap
aq:
	ab = *(*int32)(unsafe.Add(a, uint32(w)+8))
	al = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a3 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a3 + 1
aF:
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a4 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		goto L
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a6
	if a6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	C = ab
	z = al
	a7 = b + 56
	a8 = 1
	goto ar
au:
	bk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bk {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bk + 1
aH:
	ao = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bl {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bl + 1
aI:
	dr = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	F = x
	p = ao
	q = dr
	goto av
aw:
	dv = m.Env.PyObject_GetAttr(m, c, bm)
	a = m.M
	f = dv
	goto ax
ay:
	bo = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[312])))
	ap = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[313])))
	dx = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dw, ap, dx)
	a = m.M
	if H == 0 {
		goto aJ
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bp + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = H
aL:
	br = Fn13350(m, f, I)
	a = m.M
	if br < 0 {
		g = f
		h = G
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto M
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if br != 0 {
		goto aM
	}
	bu = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[312])))
	ar = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[314])))
	dC = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dB, ar, dC)
	a = m.M
	if J == 0 {
		goto aN
	}
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bv + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = J
aP:
	bx = Fn13350(m, f, K)
	a = m.M
	if bx < 0 {
		g = f
		h = G
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto O
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if bx != 0 {
		goto P
	}
	dG = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[309])))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bD == 0 {
		goto aQ
	}
	dI = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	e = dI
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	L = 369
	if e != 0 {
		goto aS
	}
	g = 0
	h = L
	goto a
aJ:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aT
	}
	dy = m.G11
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bq, dz)
	a = m.M
	if dA == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	aq = Fn13206(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	if aq == 0 {
		g = f
		h = G
		goto a
	}
	I = aq
	goto aL
aQ:
	dJ = m.Env.PyObject_GetAttr(m, c, bC)
	a = m.M
	e = dJ
	goto aR
P:
	at = m.G30
	bG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741824 <= bG {
		S = at
		goto p
	}
	cq = bG
	aD = at
	goto K
aM:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto P
aN:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto aU
	}
	dD = m.G11
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bw, dE)
	a = m.M
	if dF == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	as = Fn13206(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	if as == 0 {
		g = f
		h = G
		goto a
	}
	K = as
	goto aP
aS:
	bH = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[312])))
	au = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[315])))
	dL = *(*int32)(unsafe.Add(a, uint32(au)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dK, au, dL)
	a = m.M
	if N == 0 {
		goto aV
	}
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bI {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bI + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = N
aX:
	bK = Fn13350(m, e, O)
	a = m.M
	if bK < 0 {
		g = e
		h = L
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		goto R
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bM
	if bM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if bK != 0 {
		goto aY
	}
	bN = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[312])))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[316])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dP, aw, dQ)
	a = m.M
	if P == 0 {
		goto aZ
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bO + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = P
a1:
	bQ = Fn13350(m, e, Q)
	a = m.M
	if bQ < 0 {
		g = e
		h = L
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if bQ != 0 {
		goto U
	}
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[315])))
	r = Fn13192(m, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	bV = 372
	if r != 0 {
		goto a2
	}
	g = 0
	h = bV
	goto a
aV:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto V
	}
	dM = m.G11
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_GivenExceptionMatches(m, bJ, dN)
	a = m.M
	if dO != 0 {
		goto a3
	}
	aE = e
	aF = 369
	goto o
V:
	av = Fn13206(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	if av == 0 {
		g = e
		h = L
		goto a
	}
	O = av
	goto aX
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
a2:
	dW = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[309])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dX)+76))
	if b0 == 0 {
		goto a4
	}
	dY = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, c, bZ, r)
	a = m.M
	b1 = dY
a5:
	if b1 < 0 {
		g = r
		h = bV
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b2 {
		goto W
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b3
	if b3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
W:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b4
	d0 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[306])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if b6 == b4 {
		goto a6
	}
	d2 = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	i = d2
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	b7 = 373
	if i != 0 {
		goto a8
	}
	g = 0
	h = b7
	goto a
U:
	ay = m.G31
	bY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bY < 1073741824 {
		cq = bY
		aD = ay
		goto K
	}
	S = ay
	goto p
aY:
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		goto X
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto U
aZ:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto Y
	}
	dR = m.G11
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, bP, dS)
	a = m.M
	if dT != 0 {
		goto a9
	}
	aE = e
	aF = 369
	goto o
Y:
	ax = Fn13206(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	if ax == 0 {
		g = e
		h = L
		goto a
	}
	Q = ax
	goto a1
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
a4:
	dZ = m.Env.PyObject_SetAttr(m, c, bZ, r)
	a = m.M
	b1 = dZ
	goto a5
a6:
	d3 = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	i = d3
	goto a7
a8:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b8 + 1
ba:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b9
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	R = m.Env.PyObject_VectorcallMethod(m, d5, b+56, int32(-2147483647), b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if ca < 1073741824 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
t:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	if R == aA {
		g = aA
		h = b7
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ce {
		goto Z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cf
	if cf != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Z:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cg
	Fn13174(m, p)
	a = m.M
	Fn13174(m, F)
	a = m.M
	Fn13174(m, q)
	a = m.M
	d6 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[311])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(d7)+64))
	if ci != 0 {
		goto bc
	}
	d8 = m.Env.PyObject_Call(m, d, ch, int32(0))
	a = m.M
	y = d8
u:
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto aa
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	if cl != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	if y == 0 {
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cm {
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cn
	if cn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto h
bb:
	az = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cc = az
be:
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cd
	if cd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto t
bd:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb
	goto be
bc:
	d9 = m.G1
	ea = m.Env.Py_EnterRecursiveCall(m, d9+19374)
	a = m.M
	if ea != 0 {
		y = cg
		goto u
	}
	cj = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, d, ch, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cj != 0 {
		y = cj
		goto u
	}
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb != 0 {
		goto bf
	}
	ec = m.G1
	ed = m.G12
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	m.Env.PyErr_SetString(m, ee, ec+55649)
	a = m.M
bf:
	y = 0
	goto u
aE:
	ek = m.G1
	el = m.Env.Py_EnterRecursiveCall(m, ek+19374)
	a = m.M
	if el != 0 {
		goto ab
	}
	cA = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, d, cy, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cA != 0 {
		A = cA
		goto I
	}
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em != 0 {
		goto ab
	}
	en = m.G1
	eo = m.G12
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	m.Env.PyErr_SetString(m, ep, en+55649)
	a = m.M
ab:
	A = 0
	goto I
aB:
	Fn13174(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Fn13174(m, B)
	a = m.M
	Fn13174(m, aH)
	a = m.M
	Fn13335(m, E, p, F, q)
	a = m.M
	goto h
az:
	ew = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aI = ew
	goto aA
aD:
	cP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cP {
		goto ac
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cQ
	if cQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ac:
	cR = m.G31
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < cS {
		o = cR
		goto c
	}
	cT = m.G31
	*(*int32)(unsafe.Add(a, uint32(cT))) = cS + 1
	o = cT
	goto c
}
func Fn13491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var co, b, aA, cp, I, aB, ag, aC, ah, aD, ai, cq, cr, aj, aE, ak int32
	var aF, J, cs, ct, cu, al, cv, cw, aG, am, an, aH, cx, aI, aJ, ao int32
	var w, x, cy, cz, cA, cB, aK, cC, aL, K, c, cD, aM, cE, cF, d int32
	var cG, cH, cI, cJ, aN, aO, cK, aP, cL, aQ, cM, cN, k, aR, cO, cP int32
	var cQ, cR, aS, aT, aU, aV, aW, cS, aX, cT, aY, cU, cV, l, cW, cX int32
	var cY, cZ, aZ, a0, a1, a2, a3, c0, a4, c1, a5, c2, c3, p, c4, a6 int32
	var c5, a7, c6, c7, f, L, a8, a9, ap, c8, ba, bb, c9, da, db, dc int32
	var dd, de, df, dg, dh, di, dj, N, dk, aq, O, bc, h, dl, bd, dm int32
	var be, dn, do, g, ar, dp, bf, bg, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, P, dB, as, Q, bh, o, dC, dD, bi, dE, dF, at, bj int32
	var bk, bl, bm, R, bn, bo, bp, bq, br, bs, dG, bt, dH, bu, dI, dJ int32
	var q, dK, bv, dL, bw, dM, dN, e, bx, by, dO, dP, dQ, dR, bz, bA int32
	var bB, u, bC, dS, bD, dT, bE, dU, dV, r, y, au, s, bF, bG, bH int32
	var t, v, dW, dX, dY, bI, bJ, bK, S, av, dZ, d0, d1, bL, bM, d2 int32
	var d3, n, bN, bO, bP, bQ, d4, d5, T, bR, aw, bS, bT, bU, bV, bW int32
	var d6, bX, d7, bY, d8, d9, bZ, b0, b1, b2, b3, U, b4, b5, z, A int32
	var B, V, ax, ay, az, b6, b7, W, X, Y, b8, b9, C, D, Z, aa int32
	var ca, cb, i, j, cc, E, F, cd, ce, ab, cf, cg, ac, ch, ci, G int32
	var ad, ea, eb, ec, ae, cj, ck, af, cl, cm, cn, H int32
	var ed int64
	_, _ = cu, ec
	co = m.G0
	b = co - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aA = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cp
	ed = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ed
	if l3 == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto f
	}
	if I == 0 {
		goto r
	}
	aB = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto s
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 30434
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, J+123345, b)
	a = m.M
g:
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cl {
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cm
	if cm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	cn = m.G1
	Fn13446(m, cn+102958, 41, cn+2870)
	a = m.M
	H = 0
h:
	m.G0 = b + 96
	return H
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ae == 0 {
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cj {
		goto g
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ck
	if ck != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 30434
	ea = m.G10
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, ad+123345, b+32)
	a = m.M
	goto f
X:
	G = w + 2
	goto c
Y:
	G = w + 3
	goto c
i:
	cC = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[320])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aM == 0 {
		goto Z
	}
	cE = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	d = cE
aa:
	if d != 0 {
		goto ab
	}
	i = 0
	j = 42
a:
	cc = m.G1
	Fn13446(m, cc+102958, j, cc+2870)
	a = m.M
	E = i
	F = 0
ac:
	if E == 0 {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cd {
		goto l
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ce
	if ce != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab == 0 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cf {
		goto m
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg
	if cg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		H = F
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ch {
		H = F
		goto h
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ci
	if ci != 0 {
		H = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	H = F
	goto h
t:
	aG = (2 - l2) & 3
	if aG == 0 {
		ao = l2
		goto ad
	}
	am = l2
	an = b + 56 + l2<<2
	aH = aG
ae:
	cx = *(*int32)(unsafe.Add(a, uint32(an)))
	if cx == 0 {
		G = am
		goto c
	}
	aI = am + 1
	aJ = aH + -1
	if aJ != 0 {
		am = aI
		an = an + 4
		aH = aJ
		goto ae
	}
	ao = aI
ad:
	if uint32(l2+1) < 3 {
		goto i
	}
	w = ao
	x = b + 56 + ao<<2
af:
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if cy == 0 {
		G = w
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cz != 0 {
		goto ag
	}
	G = w + 1
	goto c
U:
	al = 0
	cv = m.G1
	cw = Fn13492(m, l3, aB, b+80, al, b+56, l2, I, cv+103078, al)
	a = m.M
	if cw < al {
		goto f
	}
	goto t
r:
	if l2 != 2 {
		goto W
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aF {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aF + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	goto i
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aD + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = 0
	cq = m.G1
	cr = Fn13492(m, l3, aB, b+80, ai, b+56, l2, I, cq+103078, ai)
	a = m.M
	if cr < ai {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto t
V:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aC {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aC + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto s
ag:
	cA = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if cA == 0 {
		goto X
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cB == 0 {
		goto Y
	}
	aK = w + 4
	if aK != 2 {
		w = aK
		x = x + 16
		goto af
	}
	goto i
Z:
	cF = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	d = cF
	goto aa
ab:
	cG = m.G31
	if d == cG {
		goto u
	}
	cH = m.G30
	if d == cH {
		goto u
	}
	cI = m.G5
	if d != cI {
		goto al
	}
u:
	cJ = m.G31
	aO = base.B2i32(d == cJ)
am:
	if aO == 0 {
		goto an
	}
	t = d
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto ao
	}
	dW = m.G1
	dX = m.G6
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	m.Env.PyErr_SetString(m, dY, dW+54851)
	a = m.M
	U = 48
n:
	i = t
	j = U
	goto a
al:
	aN = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aN {
		aO = aN
		goto am
	}
	i = d
	j = 43
	goto a
v:
	ca = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ca {
		i = d
		j = aa
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cb
	if cb != 0 {
		i = d
		j = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	i = d
	j = aa
	goto a
j:
	if C == 0 {
		i = d
		j = D
		goto a
	}
	Z = C
	aa = D
	goto v
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b8 {
		C = W
		D = X
		goto j
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b9
	if b9 != 0 {
		C = W
		D = X
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	C = W
	D = X
	goto j
x:
	b6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b6 {
		goto y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	if az == 0 {
		C = ax
		D = ay
		goto j
	}
	W = ax
	X = ay
	Y = az
	goto w
e:
	V = z
	ax = A
	ay = B
	az = 0
	goto x
z:
	z = b4
	A = b5
	B = 44
	goto e
an:
	cK = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[321])))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if aQ == 0 {
		goto ap
	}
	cM = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	k = cM
aq:
	aR = 44
	if k == 0 {
		i = d
		j = aR
		goto a
	}
	cO = m.G31
	if k == cO {
		goto A
	}
	cP = m.G30
	if k == cP {
		goto A
	}
	cQ = m.G5
	if k != cQ {
		goto ar
	}
A:
	cR = m.G31
	aU = base.B2i32(k == cR)
as:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if aU == 0 {
		goto C
	}
	cS = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[322])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if aY == 0 {
		goto at
	}
	cU = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	l = cU
au:
	if l == 0 {
		i = d
		j = aR
		goto a
	}
	cW = m.G31
	if l == cW {
		goto D
	}
	cX = m.G30
	if l == cX {
		goto D
	}
	cY = m.G5
	if l != cY {
		goto av
	}
D:
	cZ = m.G31
	a1 = base.B2i32(l == cZ)
aw:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if a1 == 0 {
		goto C
	}
	c0 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[321])))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if a5 == 0 {
		goto ax
	}
	c2 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	p = c2
ay:
	if p != 0 {
		goto az
	}
	i = d
	j = 45
	goto a
ap:
	cN = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	k = cN
	goto aq
ar:
	aS = 0
	aT = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if aT < aS {
		b4 = k
		b5 = aS
		goto z
	}
	aU = aT
	goto as
F:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = bH
	goto d
C:
	dG = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[321])))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bu == 0 {
		goto aA
	}
	dI = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	q = dI
aB:
	if q != 0 {
		goto aC
	}
	i = d
	j = 47
	goto a
at:
	cV = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	l = cV
	goto au
av:
	aZ = 0
	a0 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if a0 < aZ {
		b4 = l
		b5 = aZ
		goto z
	}
	a1 = a0
	goto aw
ax:
	c3 = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	p = c3
	goto ay
az:
	c4 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[323])))
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a7 == 0 {
		goto aD
	}
	c6 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, p, a6)
	a = m.M
	f = c6
aE:
	L = 45
	if f != 0 {
		goto aF
	}
	z = p
	A = 0
	B = L
	goto e
aD:
	c7 = m.Env.PyObject_GetAttr(m, p, a6)
	a = m.M
	f = c7
	goto aE
aF:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c8 = m.G17
	if ap != c8 {
		goto aG
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if ba <= 1073741823 {
		goto aH
	}
	h = f
o:
	dl = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[322])))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if be == 0 {
		goto aI
	}
	dn = m.T0[be].(func(*base.Module, int32, int32) int32)(m, c, bd)
	a = m.M
	g = dn
aJ:
	if g != 0 {
		goto aK
	}
	z = h
	A = 0
	B = L
	goto e
H:
	if 1073741823 < aq {
		h = O
		goto o
	}
	bc = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		h = O
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = O
	goto o
aG:
	c9 = m.G36
	if ap != c9 {
		goto aL
	}
	da = m.G36
	db = *(*int32)(unsafe.Add(a, uint32(da)+44))
	dc = m.T0[db].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	N = dc
I:
	if N != 0 {
		goto aM
	}
	W = 0
	X = 45
	Y = f
	goto w
aH:
	bb = ba + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	aq = bb
	O = f
	goto H
aL:
	dd = m.G35
	if ap == dd {
		de = m.G35
		df = *(*int32)(unsafe.Add(a, uint32(de)+44))
		dg = m.T0[df].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		N = dg
		goto I
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[324])))
	dj = m.Env.PyObject_Format(m, f, di)
	a = m.M
	N = dj
	goto I
aM:
	dk = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = dk
	O = N
	goto H
aI:
	do = m.Env.PyObject_GetAttr(m, c, bd)
	a = m.M
	g = do
	goto aJ
aK:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dp = m.G17
	if ar != dp {
		goto aN
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if bf <= 1073741823 {
		goto aO
	}
	o = g
p:
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	bi = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	dE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	at = 2
	bj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bk = 25
	bl = 31
	bm = 7
	R = Fn13493(m, b+80, 3, dE+dF+at, bj<<(uint(bk)%32)>>(uint(bl)%32)+int32(uint32(bj)>>(uint(at)%32))&bm|(bi<<(uint(bk)%32)>>(uint(bl)%32)+int32(uint32(bi)>>(uint(at)%32))&bm))
	a = m.M
	if R != 0 {
		goto aP
	}
	z = h
	A = o
	B = L
	goto e
J:
	if 1073741823 < as {
		o = Q
		goto p
	}
	bh = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		o = Q
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = Q
	goto p
aN:
	dq = m.G36
	if ar != dq {
		goto aQ
	}
	dr = m.G36
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+44))
	dt = m.T0[ds].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	P = dt
K:
	if P != 0 {
		goto aR
	}
	V = h
	ax = 0
	ay = L
	az = g
	goto x
aO:
	bg = bf + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	as = bg
	Q = g
	goto J
aQ:
	du = m.G35
	if ar == du {
		dv = m.G35
		dw = *(*int32)(unsafe.Add(a, uint32(dv)+44))
		dx = m.T0[dw].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		P = dx
		goto K
	}
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[324])))
	dA = m.Env.PyObject_Format(m, g, dz)
	a = m.M
	P = dA
	goto K
aR:
	dB = *(*int32)(unsafe.Add(a, uint32(g)))
	as = dB
	Q = P
	goto J
aP:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		t = R
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs == 0 {
		bH = R
		goto F
	}
	t = R
	goto d
aA:
	dJ = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	q = dJ
	goto aB
aC:
	dK = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[323])))
	dL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bw == 0 {
		goto aS
	}
	dM = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, q, bv)
	a = m.M
	e = dM
aT:
	if e != 0 {
		goto aU
	}
	Z = q
	aa = 47
	goto v
aS:
	dN = m.Env.PyObject_GetAttr(m, q, bv)
	a = m.M
	e = dN
	goto aT
aU:
	bx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	dO = m.G31
	if e == dO {
		goto O
	}
	dP = m.G30
	if e == dP {
		goto O
	}
	dQ = m.G5
	if e != dQ {
		goto aV
	}
O:
	dR = m.G31
	bB = base.B2i32(e == dR)
aW:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if bB != 0 {
		goto aX
	}
	if 1073741823 < u {
		goto P
	}
	bC = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	if bC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	dS = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[322])))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bE == 0 {
		goto aY
	}
	dU = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, c, bD)
	a = m.M
	r = dU
aZ:
	if r != 0 {
		goto a0
	}
	i = d
	j = 47
	goto a
aV:
	bz = 0
	bA = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bz <= bA {
		bB = bA
		goto aW
	}
	z = e
	A = bz
	B = 47
	goto e
b:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		t = s
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		t = s
		goto d
	}
	bH = s
	goto F
Q:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	s = au
	goto b
a0:
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		s = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
	if y == 1073741823 {
		s = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y
	if y != 0 {
		s = r
		goto b
	}
	au = r
	goto Q
aX:
	if 1073741823 < u {
		s = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	if u == 1073741823 {
		s = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u == 0 {
		au = e
		goto Q
	}
	s = e
	goto b
aY:
	dV = m.Env.PyObject_GetAttr(m, c, bD)
	a = m.M
	r = dV
	goto aZ
ao:
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bI + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	bJ = b + 72
	bK = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[326])))
	av = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[327])))
	if av != dZ {
		goto a2
	}
	bL = 24
a3:
	bM = *(*int32)(unsafe.Add(a, uint32(S+bL)))
	if bM == 0 {
		goto R
	}
	d2 = m.T0[bM].(func(*base.Module, int32, int32, int32, int32) int32)(m, S, bJ, -2147483646, 0)
	a = m.M
	n = d2
a4:
	bN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bN {
		goto S
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bO
	if bO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	bP = 48
	if n == 0 {
		U = bP
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	T = m.Env.PyObject_VectorcallMethod(m, d5, b+68, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto q
	}
	aw = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		bT = aw
		goto a6
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto q
	}
	bT = bS
a6:
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if T == 0 {
		U = bP
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
T:
	d6 = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[329])))
	d7 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(d7)+76))
	if bY == 0 {
		goto a7
	}
	d8 = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, K, bX, c)
	a = m.M
	bZ = d8
a8:
	if 0 <= bZ {
		goto a9
	}
	U = 49
	goto n
R:
	d3 = m.Env.PyObject_VectorcallDict(m, S, bJ, int32(-2147483646), int32(0))
	a = m.M
	n = d3
	goto a4
a2:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+85)))
	if d0&8 == 0 {
		goto R
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(av)+28))
	bL = d1
	goto a3
a7:
	d9 = m.Env.PyObject_SetAttr(m, K, bX, c)
	a = m.M
	bZ = d9
	goto a8
a9:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		b3 = b0
		goto ba
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 + 1
	b3 = b2
ba:
	E = t
	F = b3
	goto ac
}
