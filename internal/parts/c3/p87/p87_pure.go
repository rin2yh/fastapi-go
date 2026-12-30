//go:build !arm64 && !amd64

package p87

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p86"
	"unsafe"
)

func Fn466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, b, aN, cW, O, aO, am, aP, an, aQ, ao, cX, cY, ap, aR, aq int32
	var aS, P, cZ, c0, c1, ar, c2, c3, aT, as, at, aU, c4, aV, aW, au int32
	var v, w, c5, c6, c7, c8, aX, c, av, aY, aZ, c9, aw, da, E, a0 int32
	var a1, db, dc, dd, a2, ax, i, a3, de, df, a4, dg, dh, di, r, dj int32
	var dk, Q, ay, a5, a6, a7, a8, x, F, a9, ba, dl, dm, bb, R, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, dn, az, do, G, bo int32
	var bp, dp, dq, dr, bq, aA, j, br, ds, dt, bs, du, dv, dw, y, bt int32
	var dx, dy, S, T, bu, bv, bw, bx, H, z, by, bz, dz, dA, bA, U int32
	var bB, bC, bD, bE, bF, bG, V, bH, bI, bJ, A, bK, dB, dC, d, bL int32
	var bM, bN, bO, aB, aC, dD, bP, dE, dF, dG, bQ, dH, dI, bR, dJ, bS int32
	var bT, bU, bV, s, aD, bW, dK, dL, aE, aF, bX, bY, dM, W, X, I int32
	var aG, aH, bZ, b0, b1, b2, b3, t, u, k, b4, b5, b6, b7, Y, l int32
	var n, dN, aI, b8, b9, aJ, ca, cb, aK, cc, dO, aL, dP, J, cd, ce int32
	var dQ, dR, dS, cf, e, dT, dU, Z, aM, cg, ch, ci, cj, ck, K, cl int32
	var cm, cn, dV, aa, co, cp, cq, cr, ab, cs, ct, cu, cv, cw, cx, cy int32
	var ac, ad, ae, cz, cA, o, p, q, af, cB, cC, cD, cE, f, g, h int32
	var ag, cF, cG, cH, B, C, D, cI, cJ, cK, cL, ah, cM, cN, ai, cO int32
	var cP, L, aj, dW, dX, dY, ak, cQ, cR, al, cS, cT, cU, N int32
	var dZ int64
	_, _, _ = c1, dG, dY
	cV = m.G0
	b = cV - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aN = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cW
	dZ = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dZ
	if l3 == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto d
	}
	if O == 0 {
		goto u
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto v
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P + 94421
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P + 21920
	cZ = m.G12
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, P+104287, b+16)
	a = m.M
e:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al == 0 {
		goto j
	}
	cS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cS {
		goto j
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cT
	if cT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
j:
	cU = m.G1
	Fn269(m, cU+94327, 438, cU+2151)
	a = m.M
	N = 0
f:
	m.G0 = b + 112
	return N
d:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == 0 {
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cQ {
		goto e
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cR
	if cR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 94421
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj + 21920
	dW = m.G12
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, aj+104287, b+48)
	a = m.M
	goto d
Z:
	L = v + 2
	goto c
aa:
	L = v + 3
	goto c
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	aZ = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[2])))
	aw = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[3])))
	da = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c9, aw, da)
	a = m.M
	if E == aY {
		goto ab
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a0 + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	i = E
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = m.G11
	df = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[4])))
	if a3 == de {
		goto ae
	}
	dg = m.G33
	if a3 != dg {
		goto af
	}
ae:
	dh = Fn415(m, c, a4)
	a = m.M
	r = dh
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	if r != 0 {
		goto ah
	}
	t = 439
	u = 0
b:
	o = t
	p = u
	q = 0
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af == 0 {
		f = o
		g = p
		h = q
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		f = o
		g = p
		h = q
		goto a
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	if cC != 0 {
		f = o
		g = p
		h = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	f = o
	g = p
	h = q
a:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag == 0 {
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cF {
		goto k
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cG
	if cG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	cH = m.G1
	Fn269(m, cH+94327, f, cH+2151)
	a = m.M
	B = 0
	C = g
	D = h
w:
	if D == 0 {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cI {
		goto l
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cJ
	if cJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	if C == 0 {
		goto m
	}
	cK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cK {
		goto m
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cL
	if cL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah == 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cM {
		goto n
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cN
	if cN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai == 0 {
		N = B
		goto f
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cO {
		N = B
		goto f
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cP
	if cP != 0 {
		N = B
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	N = B
	goto f
x:
	aT = (2 - l2) & 3
	if aT == 0 {
		au = l2
		goto ai
	}
	as = l2
	at = b + 72 + l2<<2
	aU = aT
aj:
	c4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if c4 == 0 {
		L = as
		goto c
	}
	aV = as + 1
	aW = aU + -1
	if aW != 0 {
		as = aV
		at = at + 4
		aU = aW
		goto aj
	}
	au = aV
ai:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = au
	w = b + 72 + au<<2
ak:
	c5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if c5 == 0 {
		L = v
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if c6 != 0 {
		goto al
	}
	L = v + 1
	goto c
W:
	ar = 0
	c2 = m.G1
	c3 = Fn401(m, l3, aO, b+80, ar, b+72, l2, O, c2+94421, ar)
	a = m.M
	if c3 < ar {
		goto d
	}
	goto x
u:
	if l2 != 2 {
		goto Y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aR + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aS + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	goto g
v:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aQ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	ao = 0
	cX = m.G1
	cY = Fn401(m, l3, aO, b+80, ao, b+72, l2, O, cX+94421, ao)
	a = m.M
	if cY < ao {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto x
X:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aP + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	goto v
al:
	c7 = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if c7 == 0 {
		goto Z
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if c8 == 0 {
		goto aa
	}
	aX = v + 4
	if aX != 2 {
		v = aX
		w = w + 16
		goto ak
	}
	goto g
y:
	cE = 0
	f = cD
	g = cE
	h = cE
	goto a
z:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto A
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	l = Y
	n = Y
aq:
	dN = Fn413(m, k, b5, b+100, b+108, b+104, b4)
	a = m.M
	switch dN + 1 {
	case 0:
		ac = 441
		ad = l
		ae = n
		goto B
	case 1:
		goto ar
	default:
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		goto o
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	if b9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l == 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	cc = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[2])))
	aL = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[3])))
	dP = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aL, dP)
	a = m.M
	if J == aK {
		goto as
	}
	cd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cd {
		e = J
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cd + 1
	e = J
C:
	dT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dU = m.G21
	if dT == dU {
		goto at
	}
	ck = 0
	K = e
	cl = -2147483645
	cm = b + 80 | 4
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ck
	cn = 0
	dV = Fn255(m, K, cm, cl, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dV
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa == cn {
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < co {
		goto q
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cp
	if cp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cq {
		goto D
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cr
	if cr != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ab == 0 {
		goto r
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cs {
		goto E
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ct
	if ct != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	l = aJ
	n = aI
	goto aq
F:
	k = s
	b4 = bV
	b5 = 0
	goto z
av:
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	bn = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[2])))
	az = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[3])))
	do = *(*int32)(unsafe.Add(a, uint32(az)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dn, az, do)
	a = m.M
	if G == bm {
		goto aw
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bo + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	j = G
ay:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = m.G11
	dt = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[5])))
	if br == ds {
		goto az
	}
	du = m.G33
	if br != du {
		goto aA
	}
az:
	dv = Fn415(m, c, bs)
	a = m.M
	y = dv
aB:
	bt = 440
	if y != 0 {
		goto aC
	}
	t = bt
	u = 0
	goto b
H:
	f = 439
	g = 0
	h = bj
	goto a
ab:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto I
	}
	db = m.G16
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, a1, dc)
	a = m.M
	if dd != 0 {
		goto aD
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	bj = a2
	goto H
I:
	ax = Fn272(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	if ax != 0 {
		i = ax
		goto ad
	}
	cD = 439
	goto y
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
af:
	di = m.Env.PyObject_GetItem(m, c, a4)
	a = m.M
	r = di
	goto ag
ah:
	dj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dk = m.G21
	if dj == dk {
		goto aE
	}
	x = 0
	F = i
	a9 = b + 80 | 4
	ba = -2147483645
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dm
	bb = 0
	R = Fn255(m, F, a9, ba, bb)
	a = m.M
	if x == bb {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto s
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if R != 0 {
		goto av
	}
	bj = bg
	goto H
aE:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a5 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a5 + 1
aG:
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a6 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a6 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto L
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	x = ay
	F = Q
	a9 = b + 80
	ba = 4
	goto aF
aw:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto M
	}
	dp = m.G16
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bp, dq)
	a = m.M
	if dr != 0 {
		goto aI
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	t = 440
	u = bq
	goto b
M:
	aA = Fn272(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	if aA != 0 {
		j = aA
		goto ay
	}
	t = 440
	u = 0
	goto b
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aA:
	dw = m.Env.PyObject_GetItem(m, c, bs)
	a = m.M
	y = dw
	goto aB
aC:
	dx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dy = m.G21
	if dx == dy {
		goto aJ
	}
	H = j
	z = 0
	by = b + 80 | 4
	bz = -2147483645
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dA
	bA = 0
	U = Fn255(m, H, by, bz, bA)
	a = m.M
	if z == bA {
		goto t
	}
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		goto t
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bC
	if bC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		goto O
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bG
	if bG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	if U == V {
		o = bt
		p = V
		q = V
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bH {
		goto P
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bI
	if bI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
aL:
	A = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	if A == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	bK = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	d = m.Env.PyObject_VectorcallMethod(m, dC, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto Q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bN {
		goto R
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bO
	if bO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	aC = 441
	if d != 0 {
		goto aN
	}
	f = aC
	g = 0
	h = aB
	goto a
aJ:
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bu {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bu + 1
aO:
	bv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bv {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bv + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto S
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	H = T
	z = S
	by = b + 80
	bz = 4
	goto aK
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b0 <= 1073741823 {
		goto aQ
	}
	cD = 441
	goto y
aN:
	dD = m.G5
	if d == dD {
		bP = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bP + 16426
		dE = m.G4
		dF = *(*int32)(unsafe.Add(a, uint32(dE)))
		dG = m.Env.PyErr_Format(m, dF, bP+104538, b)
		a = m.M
		t = 441
		u = 0
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = m.G11
	dI = m.G1
	if bQ == dH {
		goto aR
	}
	bR = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[8])))
	dJ = m.G33
	if bQ != dJ {
		goto aS
	}
aR:
	bS = m.Env.PyDict_Size(m, d)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if bT <= 1073741823 {
		goto aT
	}
	I = d
	aG = 1
	aH = bS
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	bZ = 0
	if I == bZ {
		f = aC
		g = bZ
		h = aB
		goto a
	}
	k = I
	b4 = aG
	b5 = aH
	goto z
aS:
	if bR == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bV = 0
	s = m.Env.PyObject_VectorcallMethod(m, bR, b+80, int32(-2147483647), bV)
	a = m.M
	if s != 0 {
		goto aV
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	f = aC
	g = aD
	h = aD
	goto a
aT:
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT + bU
	I = d
	aG = bU
	aH = bS
	goto T
i:
	I = W
	aG = 0
	aH = X
	goto T
aU:
	dM = m.Env.PyObject_GetIter(m, d)
	a = m.M
	W = dM
	X = 0
	goto i
aV:
	bW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dK = m.G31
	if bW == dK {
		goto F
	}
	dL = m.G32
	if bW == dL {
		goto F
	}
	aE = m.Env.PyObject_GetIter(m, s)
	a = m.M
	aF = 0
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		W = aE
		X = aF
		goto i
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		W = aE
		X = aF
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	W = aE
	X = aF
	goto i
aQ:
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	b2 = 0
	b3 = 441
	if b1 != 0 {
		t = b3
		u = b2
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = b3
	u = b2
	goto b
B:
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cz {
		o = ac
		p = ad
		q = ae
		goto h
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		o = ac
		p = ad
		q = ae
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = ac
	p = ad
	q = ae
	goto h
r:
	ac = 442
	ad = aJ
	ae = aI
	goto B
ar:
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cu {
		goto U
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cv
	if cv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	cw = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < cx {
		B = cw
		C = l
		D = n
		goto w
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = cx + 1
	B = cy
	C = l
	D = n
	goto w
as:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto aW
	}
	dQ = m.G16
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, ce, dR)
	a = m.M
	if dS == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	cf = Fn272(m, aL)
	a = m.M
	if cf == 0 {
		goto r
	}
	e = cf
	goto C
at:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cg {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cg + 1
aX:
	ch = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ch {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ch + 1
aY:
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto V
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	if cj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	ck = Z
	K = aM
	cl = 4
	cm = b + 80
	goto au
}
func Fn1584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c2, b, a0, c3, ai, aj, a1, ak, a2, c4, c5, a3, c6, a4, c7, a5 int32
	var al, c8, N, c9, da, db, O, a6, a7, P, a8, am, an, a9, dc, ba int32
	var dd, bb, l, Q, bc, de, df, dg, dh, w, di, bd, be, bf, dj, dk int32
	var dl, R, bg, bh, bi, bj, bk, bl, dm, ao, bm, dn, do, S, i, dp int32
	var ap, bn, dq, dr, bo, bp, ds, aq, bq, dt, du, dv, ar, br, dw, as int32
	var bs, dx, dy, dz, at, bt, dA, au, bu, dB, dC, dD, av, bv, dE, aw int32
	var bw, dF, dG, dH, ax, bx, dI, ay, by, dJ, dK, dL, bz, bA, bB, az int32
	var bC, dM, aA, bD, dN, dO, T, j, dP, aB, bE, dQ, dR, bF, bG, dS int32
	var aC, bH, dT, dU, dV, aD, bI, dW, aE, bJ, dX, dY, dZ, aF, bK, d0 int32
	var aG, bL, d1, d2, d3, aH, bM, d4, aI, bN, d5, d6, d7, aJ, bO, d8 int32
	var aK, bP, d9, ea, eb, bQ, bR, bS, aL, bT, bU, bV, bW, bX, bY, ec int32
	var d, c, f, bZ, ed, ee, ef, aM, b0, b1, eg, aN, C, aO, b2, eh int32
	var e, b3, b4, b5, h, x, aP, ei, ej, aQ, ek, b6, b7, k, el, em int32
	var en, eo, ep, U, b8, b9, eq, er, D, es, n, y, ca, cb, g, V int32
	var et, eu, cc, cd, ce, aR, ev, cf, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, eF, eG, E, aS, cg, ch, ci, z, eH, eI, eJ, cj, ck, cl, eK int32
	var eL, W, aT, cm, A, eM, eN, cn, co, cp, cq, aU, cr, cs, ct, X int32
	var aV, cu, cv, aW, cw, cx, cy, cz, Y, u, v, Z, aa, ab, ac, cA int32
	var cB, aX, aY, cC, cD, cE, cF, cG, cH, F, G, H, I, J, o, ad int32
	var cI, cJ, ae, cK, cL, cM, cN, cO, p, q, r, s, t, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, af, cX, cY, ag, cZ, c0, K int32
	var eO int64
	var eP, eQ, eR, L, aZ, B, eS, eT, ah, c1 float64
	_, _, _ = db, di, dl
	c2 = m.G0
	b = c2 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a0 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c3
	eO = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eO
	if l3 == 0 {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto k
	}
	if ai == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 61551
	di = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto X
	}
	bd = w + 5130
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	if l2 < 1 {
		goto Z
	}
	be = 2
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = be
	if l2 < 1 {
		goto ab
	}
	bf = w + 21920
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf
	dj = m.G12
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, w+104287, b)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if R == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	bi = m.G1
	Fn1222(m, bi+61524, 1127, bi+1806)
	a = m.M
	K = 0
f:
	m.G0 = b + 96
	return K
b:
	if q == 0 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cT {
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cU
	if cU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if p == 0 {
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cV {
		goto p
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cW
	if cW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af == 0 {
		goto q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cX {
		goto q
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cY
	if cY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ag == 0 {
		K = r
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cZ {
		K = r
		goto f
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c0
	if c0 != 0 {
		K = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	K = r
	goto f
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto r
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cI {
		goto r
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cJ
	if cJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ae == 0 {
		goto s
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cK {
		goto s
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cL
	if cL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
s:
	if o == 0 {
		goto t
	}
	cM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cM {
		goto t
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cN
	if cN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	cO = m.G1
	Fn1222(m, cO+61524, I, cO+1806)
	a = m.M
	p = F
	q = G
	r = 0
	s = H
	t = J
	goto b
A:
	cH = 0
	F = cH
	G = cD
	H = cE
	I = cF
	J = cG
	o = cH
	goto c
u:
	cC = 0
	cD = aX
	cE = cC
	cF = aY
	cG = cC
	goto A
B:
	if bl == 0 {
		goto ad
	}
	dm = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[11])))
	bm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bm {
		S = ao
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bm + 1
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[11])))
	S = do
ae:
	i = m.Env.PyList_New(m, int32(6))
	a = m.M
	if i != 0 {
		goto af
	}
	aX = S
	aY = 1130
	goto u
ag:
	bj = 0
	bk = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bj <= bk {
		bl = bk
		goto B
	}
	aX = bj
	aY = 1128
	goto u
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	de = m.G9
	if l == de {
		goto C
	}
	df = m.G10
	if l == df {
		goto C
	}
	dg = m.G5
	if l != dg {
		goto ag
	}
C:
	dh = m.G9
	bl = base.B2i32(l == dh)
	goto B
x:
	switch l2 + -1 {
	case 0:
		am = 0
		goto D
	case 1:
		goto ah
	default:
		goto W
	}
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a6 {
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a7
	if a7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
y:
	c4 = m.G1
	c5 = Fn1434(m, l3, l1+l2<<2, b+64, b+80, l2, ai, c4+61551)
	a = m.M
	if c5 < 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a3 != 0 {
		al = a3
		goto ai
	}
	c6 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < a4 {
		goto aj
	}
	c7 = m.G10
	*(*int32)(unsafe.Add(a, uint32(c7))) = a4 + 1
aj:
	a5 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	al = a5
ai:
	if l2 != 0 {
		l = al
		goto g
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c8 != 0 {
		l = al
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 61551
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 104833
	c9 = m.G12
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, N+104287, b+32)
	a = m.M
	goto k
z:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a2 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a2 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	goto y
V:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a1 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	goto z
D:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a9 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a9 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	if am != 0 {
		l = am
		goto g
	}
	dc = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ba {
		goto an
	}
	dd = m.G10
	*(*int32)(unsafe.Add(a, uint32(dd))) = ba + 1
an:
	bb = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	l = bb
	goto g
ah:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a8 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a8 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	am = P
	goto D
X:
	bd = w + 5883
	goto Y
Z:
	be = 1
	goto aa
ab:
	bf = w + 104833
	goto ac
v:
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ed = m.G29
	if bZ != ed {
		goto ap
	}
	eP = *(*float64)(unsafe.Add(a, uint32(Q)+8))
	L = eP
E:
	if base.F64_ne(L, float64(-1)) != 0 {
		goto F
	}
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto F
	}
	cD = d
	cE = c
	cF = 1137
	cG = f
	goto A
G:
	*(*int32)(unsafe.Add(a, uint32(bY))) = bV + 1
	ec = *(*int32)(unsafe.Add(a, uint32(bX)))
	d = bU
	c = bW
	f = ec
	goto v
ad:
	dM = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[12])))
	bD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bD {
		T = aA
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bD + 1
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[12])))
	T = dO
aq:
	j = m.Env.PyList_New(m, int32(6))
	a = m.M
	if j != 0 {
		goto ar
	}
	aX = T
	aY = 1134
	goto u
af:
	dp = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[13])))
	bn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bn {
		bo = ap
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bn + 1
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[13])))
	bo = dr
as:
	bp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo
	ds = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[14])))
	bq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bq {
		ar = bp
		br = aq
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bq + 1
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[14])))
	dv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = dv
	br = du
at:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = br
	dw = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[15])))
	bs = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bs {
		at = ar
		bt = as
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bs + 1
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[15])))
	dz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	at = dz
	bt = dy
au:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bt
	dA = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[16])))
	bu = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bu {
		av = at
		bv = au
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bu + 1
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[16])))
	dD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	av = dD
	bv = dC
av:
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bv
	dE = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[17])))
	bw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bw {
		ax = av
		bx = aw
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bw + 1
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[17])))
	dH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = dH
	bx = dG
aw:
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = bx
	dI = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[18])))
	by = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < by {
		bz = ax
		bA = ay
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = by + 1
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[18])))
	dL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bz = dL
	bA = dK
ax:
	*(*int32)(unsafe.Add(a, uint32(bz)+20)) = bA
	bB = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[19])))
	bC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741824 <= bC {
		d = S
		c = i
		f = az
		goto v
	}
	bU = S
	bV = bC
	bW = i
	bX = bB + 882924
	bY = az
	goto G
ar:
	dP = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[13])))
	bE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bE {
		bF = aB
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bE + 1
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[13])))
	bF = dR
ay:
	bG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF
	dS = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[20])))
	bH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bH {
		aD = bG
		bI = aC
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bH + 1
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[20])))
	dV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aD = dV
	bI = dU
az:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bI
	dW = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[21])))
	bJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bJ {
		aF = aD
		bK = aE
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bJ + 1
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[21])))
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aF = dZ
	bK = dY
aA:
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bK
	d0 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[22])))
	bL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bL {
		aH = aF
		bM = aG
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bL + 1
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[22])))
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = d3
	bM = d2
aB:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bM
	d4 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[23])))
	bN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bN {
		aJ = aH
		bO = aI
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bN + 1
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[23])))
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aJ = d7
	bO = d6
aC:
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = bO
	d8 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[24])))
	bP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bP {
		bQ = aJ
		bR = aK
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bP + 1
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[24])))
	eb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bQ = eb
	bR = ea
aD:
	*(*int32)(unsafe.Add(a, uint32(bQ)+20)) = bR
	bS = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[25])))
	bT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bT {
		d = T
		c = j
		f = aL
		goto v
	}
	bU = T
	bV = bT
	bW = j
	bX = bS + 882928
	bY = aL
	goto G
ap:
	ee = m.G28
	if bZ == ee {
		eQ = m.Env.PyLong_AsDouble(m, Q)
		a = m.M
		L = eQ
		goto E
	}
	eR = Fn1585(m, Q)
	a = m.M
	L = eR
	goto E
F:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		b1 = aM
		goto aE
	}
	b0 = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	b1 = b0
aE:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= eg {
		goto aF
	}
	W = 0
	aT = b1
	c1 = L
aG:
	if 1073741823 < aT {
		goto H
	}
	cm = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	A = m.Env.PyFloat_FromDouble(m, c1)
	a = m.M
	if A == 0 {
		goto I
	}
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[26])))
	cn = m.Env.PyObject_Format(m, A, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cn
	if cn != 0 {
		goto aH
	}
	Z = W
	aa = A
	ab = 1143
	ac = 0
aI:
	cA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cA {
		F = Z
		G = d
		H = c
		I = ab
		J = f
		o = ac
		goto c
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cB
	if cB != 0 {
		F = Z
		G = d
		H = c
		I = ab
		J = f
		o = ac
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	F = Z
	G = d
	H = c
	I = ab
	J = f
	o = ac
	goto c
a:
	Z = e
	aa = c
	ab = u
	ac = v
	goto aI
h:
	u = Y
	v = 0
	goto a
J:
	X = Fn1586(m, b+92, ct)
	a = m.M
	if X == 0 {
		Y = V
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cu {
		goto K
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cv
	if cv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cw = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cw {
		goto L
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cx
	if cx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		p = e
		q = d
		r = X
		s = c
		t = f
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		p = e
		q = d
		r = X
		s = c
		t = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = e
	q = d
	r = X
	s = c
	t = f
	goto b
aF:
	aN = 0
	C = aN
	aO = aN
	aZ = L
	b2 = aN
aJ:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(eh+aO)))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b3 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	if C == 0 {
		goto w
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b4 {
		goto w
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b5
	if b5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	h = m.Env.PyFloat_FromDouble(m, base.F64_abs(aZ))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	x = 0
	aP = 1139
	if h == x {
		u = aP
		v = x
		goto a
	}
	ei = m.G5
	if d == ei {
		goto M
	}
	ej = m.G5
	if h == ej {
		goto M
	}
	B = *(*float64)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aQ) {
		goto aL
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_lt(B, base.F64_convert_i32_s(ek*(1-aQ&3))) == 0 {
		goto i
	}
	n = h
	y = 0
d:
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ca {
		goto N
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	if cb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	g = m.Env.PyFloat_FromDouble(m, aZ)
	a = m.M
	if y != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	V = 1140
	if g == 0 {
		u = V
		v = x
		goto a
	}
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[26])))
	cc = m.Env.PyObject_Format(m, g, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cc
	if cc == 0 {
		u = V
		v = x
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cd {
		goto O
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ce
	if ce != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ev = m.G27
	if aR != ev {
		goto aN
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cf {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cf + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ct = e
	goto J
aP:
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	W = e
	aT = eL
	c1 = ah
	goto aG
j:
	if D < 0 {
		Y = aP
		goto h
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+64))
	n = es
	y = base.B2i32(D == 0)
	goto d
M:
	eq = m.Env.PyObject_RichCompare(m, h, d, int32(0))
	a = m.M
	er = Fn1459(m, eq)
	a = m.M
	D = er
	goto j
i:
	n = h
	y = 1
	goto d
aL:
	if uint64(base.I64_reinterpret_f64(B)<<1) < 18437736874454810624 {
		goto aQ
	}
	if base.F64_lt(B, float64(0)) == 0 {
		goto i
	}
	n = h
	y = 0
	goto d
aQ:
	b6 = aQ & 3
	if base.F64_ge(B, float64(0)) == 0 {
		goto aR
	}
	if 1 < uint32(b6) {
		goto i
	}
	if base.F64_lt(B, float64(1.073741824e+09)) != 0 {
		n = h
		y = 0
		goto d
	}
aS:
	b7 = 0
	k = m.Env.PyObject_RichCompare(m, h, d, b7)
	a = m.M
	if k == b7 {
		Y = aP
		goto h
	}
	el = m.G9
	if k == el {
		goto P
	}
	em = m.G10
	if k == em {
		goto P
	}
	en = m.G5
	if k != en {
		goto aT
	}
P:
	eo = m.G9
	U = base.B2i32(k == eo)
aU:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		D = U
		goto j
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		D = U
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	D = U
	goto j
aR:
	if b6 == 0 {
		n = h
		y = 0
		goto d
	}
	if base.F64_gt(B, float64(-1.073741824e+09)) != 0 {
		goto i
	}
	goto aS
aT:
	ep = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	U = ep
	goto aU
aM:
	aS = 1141
	if g == 0 {
		u = aS
		v = x
		goto a
	}
	cg = m.Env.PyNumber_InPlaceTrueDivide(m, g, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cg
	if cg != 0 {
		goto aV
	}
	u = aS
	v = g
	goto a
aN:
	ew = m.G28
	if aR != ew {
		goto aW
	}
	ex = m.G28
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+44))
	ez = m.T0[ey].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	E = ez
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	if E != 0 {
		ct = E
		goto J
	}
	Y = V
	goto h
aW:
	eA = m.G29
	if aR == eA {
		eB = m.G29
		eC = *(*int32)(unsafe.Add(a, uint32(eB)+44))
		eD = m.T0[eC].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		E = eD
		goto Q
	}
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[27])))
	eG = m.Env.PyObject_Format(m, e, eF)
	a = m.M
	E = eG
	goto Q
aV:
	ch = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ch {
		goto R
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ci
	if ci != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eI = m.G29
	if eH != eI {
		goto aX
	}
	eS = *(*float64)(unsafe.Add(a, uint32(z)+8))
	ah = eS
aY:
	if base.F64_ne(ah, float64(-1)) != 0 {
		goto aZ
	}
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ != 0 {
		u = aS
		v = x
		goto a
	}
aZ:
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cj {
		goto S
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ck
	if ck != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cl = b2 + 1
	eK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cl < eK {
		C = e
		aO = aO + 4
		aZ = ah
		b2 = cl
		goto aJ
	}
	goto aP
aX:
	eT = m.Env.PyFloat_AsDouble(m, z)
	a = m.M
	ah = eT
	goto aY
I:
	F = W
	G = d
	H = c
	I = 1143
	J = f
	o = 0
	goto c
aH:
	co = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < co {
		goto T
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cp
	if cp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	cq = Fn1586(m, b+64, f)
	a = m.M
	if cq == 0 {
		goto I
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cr = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cr {
		goto U
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cs
	if cs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	p = W
	q = d
	r = cq
	s = c
	t = f
	goto b
}
func Fn5466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, bH, b, q, bI, bJ, ag, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var ah, K, bT, ai, bU, bV, s, aj, ak, bW, t, al, am, bX, bY, r int32
	var an, ao, C, bZ, ap, L, b0, aq, b1, b2, ar, D, as, u, at, b3 int32
	var b4, b5, c, au, av, aw, b6, N, b7, b8, b9, ca, cb, cc, ax, ay int32
	var cd, az, aA, aB, aC, ce, cf, cg, ch, aD, ci, cj, E, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, aE, f, cx, O, cy, cz int32
	var cA, cB, cC, P, aF, aG, cD, cE, cF, cG, cH, cI, Q, aH, aI, d int32
	var cJ, aJ, cK, cL, cM, cN, cO, cP, aK, aL, cQ, aM, aN, x, aO, aP int32
	var cR, aQ, cS, aR, aS, cT, cU, F, aT, aU, G, H, e, aV, aW, R int32
	var aX, aY, aZ, a0, cV, I, a1, a2, k, cW, y, S, cX, g, cY, h int32
	var cZ, c0, c1, c2, a3, c3, a4, T, a5, U, V, a6, a7, W, a8, c4 int32
	var z, a9, X, Y, ba, c5, bb, Z, v, c6, c7, c8, J, aa, bc, ab int32
	var bd, c9, be, ac, bf, da, bg, A, ad, db, ae, dc, i, bh, bi, dd int32
	var bj, j, bk, l, bl, bm, bn, bo, B, bp, bq, br, bs, n, o, p int32
	var bt, bu, bv, bw, bx, by, bz, de, df, w, bA, bB, dg, dh, bC, bD int32
	var bE, bF, di, bG int32
	var dj int64
	_, _ = cw, cC
	af = 0
	bH = m.G0
	b = bH - 80
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bI {
	case 0:
		goto J
	case 1:
		goto K
	default:
		bG = af
	}
L:
	m.G0 = b + 80
	return bG
s:
	di = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bG = di
	goto L
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5376(m, l0)
	a = m.M
	goto s
b:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cW == 0 {
		goto h
	}
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(y)+88))
	if S != 0 {
		goto M
	}
	g = 0
N:
	cY = m.G23
	h = *(*int32)(unsafe.Add(a, uint32(cY)))
	if g == h {
		i = S
		goto O
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+84))
	if -1 < c0 {
		goto l
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if c1&64 == 0 {
		goto l
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c2)+84))
	if -1 < a3 {
		goto t
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if c3&64 == 0 {
		goto t
	}
	a4 = 1
	if g == h {
		z = a4
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if T == 0 {
		goto P
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if 1 <= a5 {
		goto Q
	}
	a9 = 0
R:
	ae = a9
u:
	if ae == 0 {
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(y)+88))
	i = dc
O:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = bh
	if i != 0 {
		goto S
	}
	bi = *(*int32)(unsafe.Add(a, uint32(y)+92))
	dd = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	n = dd
	o = bj
	p = bh
e:
	if n == 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto m
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if p == 0 {
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto n
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if o == 0 {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bx {
		goto o
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = by
	if by != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bz + 39615
	de = m.G6
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	w = m.Env.PyObject_CallFunction(m, df, bz+21920, b)
	a = m.M
	if w != 0 {
		goto T
	}
	if i == 0 {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB == 0 {
		bE = i
		goto v
	}
c:
	bF = m.G1
	Fn5366(m, bF+93909, k, bF+1486)
	a = m.M
	goto h
U:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto s
i:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		goto h
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = a0 + 1
	goto h
a:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if e == 1 {
		goto U
	}
	if e != 0 {
		k = aw
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto i
j:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	e = G
	goto a
q:
	cJ = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[28])))
	if aJ != cK {
		goto V
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cL == 0 {
		goto W
	}
	cM = m.G1
	cN = m.G6
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	m.Env.PyErr_SetString(m, cO, cM+3386)
	a = m.M
	x = -1
x:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		e = x
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP == 0 {
		G = x
		H = d
		goto j
	}
	e = x
	goto a
k:
	if f != 0 {
		goto X
	}
	Fn5467(m, c)
	a = m.M
	e = -1
	goto a
Y:
	if 1073741823 < D {
		k = C
		goto b
	}
	aE = D + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		k = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = C
	goto b
K:
	if l2 != 0 {
		goto i
	}
	k = 96
	goto b
J:
	bJ = m.G5
	if l2 == bJ {
		goto Z
	}
	ag = 92
	if l2 == 0 {
		k = ag
		goto b
	}
	bK = m.G1
	bL = m.G12
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	m.Env.PyErr_SetString(m, bM, bK+57674)
	a = m.M
	k = ag
	goto b
Z:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[29])))
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bR = m.Env.PyObject_SetItem(m, bO, bP, bQ)
	a = m.M
	if !(0 <= bR) {
		k = 93
		goto b
	}
	bS = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[30])))
	K = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if ai == 0 {
		goto aa
	}
	bU = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, K, ah)
	a = m.M
	s = bU
ab:
	if s != 0 {
		goto ac
	}
	k = 94
	goto b
aa:
	bV = m.Env.PyObject_GetAttr(m, K, ah)
	a = m.M
	s = bV
	goto ab
ac:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto y
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	bW = m.G5
	if s != bW {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(q)+16))
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = al + 1
ad:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	r = m.Env.PyObject_VectorcallMethod(m, bY, b+48, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto z
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	C = 95
	if r == 0 {
		k = C
		goto b
	}
	bZ = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[30])))
	L = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(b0)+76))
	if aq == 0 {
		goto ae
	}
	b1 = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, L, ap, r)
	a = m.M
	ar = b1
af:
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if ar < 0 {
		goto Y
	}
	if 1073741823 < D {
		goto r
	}
	as = D + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	u = *(*int32)(unsafe.Add(a, uint32(q)+16))
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
ag:
	dj = *(*int64)(unsafe.Add(a, uint32(q)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = base.I64_rotl(dj, int64(32))
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	c = m.Env.PyObject_VectorcallMethod(m, b5, b+48, int32(-2147483644), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto A
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	aw = 96
	if c == 0 {
		k = aw
		goto b
	}
	b6 = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[28])))
	if N != b7 {
		goto ah
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b8 == 0 {
		goto ai
	}
	b9 = m.G1
	ca = m.G6
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	m.Env.PyErr_SetString(m, cb, b9+3386)
	a = m.M
	e = -1
	goto a
ae:
	b2 = m.Env.PyObject_SetAttr(m, L, ap, r)
	a = m.M
	ar = b2
	goto af
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(N)+40))
	if aB == 0 {
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC == 0 {
		goto B
	}
	ce = m.T0[aC].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	f = ce
	goto k
ai:
	cc = m.G5
	ax = Fn5381(m, c, cc, b+76)
	a = m.M
	if ax != 1 {
		e = ax
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
aj:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(cd)+40))
	if az == 0 {
		goto C
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if aA == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aA
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	e = 1
	goto a
B:
	cf = m.G73
	if N != cf {
		goto D
	}
	cg = m.Env.PyGen_GetCode(m, c)
	a = m.M
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+25)))
	if ch&1 == 0 {
		goto D
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aD {
		d = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
	d = c
	goto q
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[32])))
	E = m.Env.PyObject_VectorcallMethod(m, cj, b+48, int32(-2147483647), int32(0))
	a = m.M
	if E != 0 {
		f = E
		goto k
	}
	ck = m.G4
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_ExceptionMatches(m, cl)
	a = m.M
	if cm == 0 {
		f = E
		goto k
	}
	cn = m.G1
	co = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[32])))
	cq = m.Env.PyObject_HasAttr(m, c, cp)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, co)
	a = m.M
	if cq != 0 {
		f = E
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cs
	ct = m.G1
	cu = m.G12
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, ct+39823, b+32)
	a = m.M
	e = -1
	goto a
X:
	cx = m.Env.PyIter_Check(m, f)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cx != 0 {
		goto ak
	}
	cy = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cy
	cz = m.G1
	cA = m.G12
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, cz+104627, b+16)
	a = m.M
	P = -1
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		e = P
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG == 0 {
		G = P
		H = f
		goto j
	}
	e = P
	goto a
ak:
	cD = m.G74
	cE = m.G1
	if O == cD {
		goto al
	}
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[28])))
	if O != cF {
		d = f
		goto q
	}
al:
	cG = m.G1
	cH = m.G12
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	m.Env.PyErr_SetString(m, cI, cG+57801)
	a = m.M
	Q = -1
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		e = Q
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI == 0 {
		G = Q
		H = f
		goto j
	}
	e = Q
	goto a
V:
	cR = *(*int32)(unsafe.Add(a, uint32(aJ)+112))
	aQ = m.T0[cR].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	if aQ == 0 {
		goto am
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cS)+40))
	if aR == 0 {
		goto E
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if aS == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aS
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	e = 1
	goto a
W:
	cP = m.G5
	aK = Fn5381(m, d, cP, b+76)
	a = m.M
	if aK != 1 {
		x = aK
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
an:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cQ)+40))
	if aM == 0 {
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if aN == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aN
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	x = 1
	goto x
am:
	cT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cU = Fn5396(m, cT, b+76)
	a = m.M
	if cU != 0 {
		goto ao
	}
	F = 0
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		e = F
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		e = F
		goto a
	}
	G = F
	H = d
	goto j
ao:
	F = -1
	goto ap
M:
	cX = *(*int32)(unsafe.Add(a, uint32(S)+4))
	g = cX
	goto N
l:
	db = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	ae = db
	goto u
t:
	if a3&67108864 == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= X {
		goto aq
	}
	ad = 0
G:
	ae = ad
	goto u
d:
	a9 = z
	goto R
P:
	W = g
ar:
	if W == 0 {
		goto as
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if a8 != h {
		W = a8
		goto ar
	}
	z = a4
	goto d
Q:
	U = T + 16
	V = a5 + -1
at:
	a6 = *(*int32)(unsafe.Add(a, uint32(U)))
	a7 = base.B2i32(a6 == h)
	if a6 == h {
		z = a7
		goto d
	}
	if V != 0 {
		U = U + 4
		V = V + -1
		goto at
	}
	z = a7
	goto d
as:
	c4 = m.G18
	z = base.B2i32(h == c4)
	goto d
aq:
	Y = h + 16
	ba = X
au:
	c5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if g == c5 {
		goto av
	}
	bb = ba + -1
	if bb != 0 {
		Y = Y + 4
		ba = bb
		goto au
	}
	Z = 0
aw:
	v = *(*int32)(unsafe.Add(a, uint32(h+16+Z<<2)))
	c6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+84))
	if -1 < c7 {
		goto f
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if c8&64 == 0 {
		goto f
	}
	J = 1
	if g == v {
		A = J
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if aa == 0 {
		goto ax
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if bc < 1 {
		goto f
	}
	ab = aa + 16
	bd = bc
ay:
	c9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if c9 == v {
		A = J
		goto g
	}
	be = bd + -1
	if be == 0 {
		goto f
	}
	ab = ab + 4
	bd = be
	goto ay
av:
	ad = 1
	goto G
g:
	ad = A
	goto G
az:
	A = 0
	goto g
f:
	bg = Z + 1
	if bg != X {
		Z = bg
		goto aw
	}
	goto az
ax:
	ac = g
aA:
	if ac == 0 {
		goto aB
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	if bf != v {
		ac = bf
		goto aA
	}
	A = J
	goto g
aB:
	da = m.G18
	if v == da {
		A = J
		goto g
	}
	goto f
S:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bk + 1
aC:
	l = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	if l == 0 {
		goto H
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bl + 1
H:
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bm + 1
aD:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bn + 1
aE:
	bo = *(*int32)(unsafe.Add(a, uint32(y)+92))
	B = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = i
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto I
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	if l == 0 {
		n = B
		o = 0
		p = j
		goto e
	}
aF:
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		n = B
		o = l
		p = j
		goto e
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs != 0 {
		n = B
		o = l
		p = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = B
	o = l
	p = j
	goto e
I:
	if l != 0 {
		goto aF
	}
	n = B
	o = 0
	p = j
	goto e
v:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	goto c
T:
	m.Env.PyException_SetCause(m, w, i)
	a = m.M
	dg = m.G6
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	m.Env.PyErr_SetObject(m, dh, w)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto c
	}
	bE = w
	goto v
}
func Fn5638(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5640(m, l0)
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
	ag = Fn5654(m, e)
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
	ah = m.G24
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetNone(m, ai)
	a = m.M
m:
	G = 0
	H = 1
	aj = Fn5643(m, l0, G, l1, H)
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
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[33])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 8338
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
	ak = m.G24
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	b = *(*int32)(unsafe.Add(a, uint32(J)+4))
	al = m.G23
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
	ap = m.G18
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
	aq = m.G18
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
	ar = m.G18
	c = base.B2i32(d == ar)
	goto a
q:
	ac = 8332
	goto r
s:
	ad = 8370
	goto t
}
func Fn5648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aB, b, aC, aD, c, G, aE, d, aF, aG, aH, aI, H, aJ, I, u int32
	var J, v, w, K, L, x, N, aK, k, O, y, z, P, aL, Q, A int32
	var g, aM, aN, aO, p, B, R, C, S, aP, T, D, U, aQ, V, l int32
	var E, aR, q, aS, W, X, Y, r, Z, aa, aT, ab, aU, ac, aV, aW int32
	var aX, ad, aY, aZ, a0, e, ae, af, a1, ag, a2, ah, a3, a4, a5, ai int32
	var a6, a7, a8, a9, aj, ak, ba, f, al, am, h, an, ao, bb, F, s int32
	var ap, aq, bc, bd, n, ar, be, as, at, bf, i, bg, bh, bi, au, av int32
	var aw, t, bj, j, bk, bl, bm, ax, ay, az, aA, o int32
	_, _ = a0, bd
	aB = m.G0
	b = aB - 32
	m.G0 = b
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aD)
	if aC == 0 {
		goto v
	}
	Fn5640(m, l0)
	a = m.M
a:
	o = 0
e:
	m.G0 = b + 32
	return o
v:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
w:
	aE = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	if l1 == d {
		q = 1
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if -1 < aG {
		goto i
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aH&64 == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < H {
		goto n
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aJ&64 == 0 {
		goto n
	}
	I = 1
	if l1 == d {
		k = I
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if u == 0 {
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= J {
		goto y
	}
	O = 0
z:
	q = O
h:
	if l5 == 0 {
		goto o
	}
	if q == 0 {
		goto o
	}
	aS = Fn5654(m, c)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == Y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if 0 <= aS {
		goto g
	}
A:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	bj = Fn5643(m, l0, t, b, t)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	switch bj {
	case 0:
		goto B
	case 1:
		o = j
		goto e
	default:
		goto a
	}
q:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto a
g:
	Fn5656(m, l1, l2, l3)
	a = m.M
	goto A
i:
	aR = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	q = aR
	goto h
n:
	if H&67108864 == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= y {
		goto C
	}
	E = 0
r:
	q = E
	goto h
b:
	O = k
	goto z
x:
	x = l1
D:
	if x == 0 {
		goto E
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if N != d {
		x = N
		goto D
	}
	k = I
	goto b
y:
	v = u + 16
	w = J + -1
F:
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	L = base.B2i32(K == d)
	if K == d {
		k = L
		goto b
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto F
	}
	k = L
	goto b
E:
	aK = m.G18
	k = base.B2i32(d == aK)
	goto b
C:
	z = d + 16
	P = y
G:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if l1 == aL {
		goto H
	}
	Q = P + -1
	if Q != 0 {
		z = z + 4
		P = Q
		goto G
	}
	A = 0
I:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+A<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if -1 < aN {
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aO&64 == 0 {
		goto c
	}
	p = 1
	if l1 == g {
		l = p
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if B == 0 {
		goto J
	}
	R = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if R < 1 {
		goto c
	}
	C = B + 16
	S = R
K:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if aP == g {
		l = p
		goto d
	}
	T = S + -1
	if T == 0 {
		goto c
	}
	C = C + 4
	S = T
	goto K
H:
	E = 1
	goto r
d:
	E = l
	goto r
L:
	l = 0
	goto d
c:
	V = A + 1
	if V != y {
		A = V
		goto I
	}
	goto L
J:
	D = l1
M:
	if D == 0 {
		goto N
	}
	U = *(*int32)(unsafe.Add(a, uint32(D)+128))
	if U != g {
		D = U
		goto M
	}
	l = p
	goto d
N:
	aQ = m.G18
	if g == aQ {
		l = p
		goto d
	}
	goto c
o:
	aT = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[34])))
	if ab != aU {
		goto O
	}
	ac = Fn5648(m, c, l1, l2, l3, l4, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	h = ac
f:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if h == 0 {
		goto P
	}
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bb)
	o = h
	goto e
Q:
	Fn5644(m, l0)
	a = m.M
	goto g
O:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[35])))
	if ab == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn5648(m, aX, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		h = ad
		goto f
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[36])))
	a0 = m.Env.PyObject_GetOptionalAttr(m, c, aZ, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto R
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto Q
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	o = ag
	goto e
R:
	if l4 == 0 {
		goto S
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a2)+64))
	if ah != 0 {
		goto T
	}
	a3 = m.Env.PyObject_Call(m, e, l4, int32(0))
	a = m.M
	f = a3
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		h = f
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		h = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = f
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto U
	}
	aj = 1
V:
	ak = 0
	ba = Fn5617(m, e, b|4, aj+base.B2i32(l3 != ak)|-2147483648, ak)
	a = m.M
	f = ba
	goto k
T:
	a4 = m.G1
	a5 = m.Env.Py_EnterRecursiveCall(m, a4+11065)
	a = m.M
	if a5 != 0 {
		goto u
	}
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, e, l4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ai != 0 {
		f = ai
		goto k
	}
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 != 0 {
		goto u
	}
	a7 = m.G1
	a8 = m.G19
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+43629)
	a = m.M
u:
	f = 0
	goto k
U:
	aj = 2
	goto V
P:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	bc = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bd = Fn5655(m, bc, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = 0
	be = Fn5643(m, l0, n, b+28, ar)
	a = m.M
	if n == ar {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bf)
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch be {
	case 0:
	case 1:
		o = i
		goto e
	default:
		goto a
	}
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[33])))
	au = 0
	Fn5646(m, i, base.B2i32(bh == bi), au)
	a = m.M
	if i == au {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw == 0 {
		aA = i
		goto q
	}
	goto a
B:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[33])))
	ax = 0
	Fn5646(m, j, base.B2i32(bl == bm), ax)
	a = m.M
	if j == ax {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto a
	}
	aA = j
	goto q
}
func Fn5654(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, b, A, h, B, C, D, E, F, e, G, i, j, o, p, H int32
	var I, J, K, L, N, O, P, Q, f, k, R, q, r, l, s, t int32
	var c, d, u, v, n, w, g, x, y int32
	_ = Q
	z = m.G0
	b = z - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	A = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[34])))
	if h != B {
		goto e
	}
	C = Fn5638(m, l0, b+4)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = C
	d = D
a:
	u = -1
	if c == u {
		goto f
	}
	v = 0
g:
	w = v
	g = d
h:
	if g == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	m.G0 = b + 16
	return w
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	w = 0
	g = n
	goto h
e:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[35])))
	if h != F {
		goto i
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = Fn5638(m, G, b+8)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == e {
		c = i
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		c = i
		d = e
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	if p != 0 {
		c = i
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = i
	d = e
	goto a
i:
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[37])))
	if h == I {
		J = Fn5658(m, l0, b)
		a = m.M
		n = J
		goto c
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[38])))
	if h == L {
		N = Fn5659(m, l0, b)
		a = m.M
		n = N
		goto c
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[39])))
	Q = m.Env.PyObject_GetOptionalAttr(m, l0, P, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto j
	}
	k = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == k {
		c = k
		d = k
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	q = 0
	c = q
	d = q
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	r = 0
	l = Fn5617(m, f, b+8|4, -2147483648, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if l != 0 {
		c = r
		d = l
		goto a
	}
	c = -1
	d = 0
	goto a
f:
	v = u
	goto g
}
func Fn5658(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G24
	k = Fn5662(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G23
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G24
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
	aA = m.G75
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
	m.Env.PyErr_SetString(m, aR, aP+8370)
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
	av = m.G18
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
	aw = m.G18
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
	ax = m.G18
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
	aG = m.G18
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
	aM = m.G18
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn5659(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G24
	k = Fn5663(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G23
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G24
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
	aA = m.G75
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
	m.Env.PyErr_SetString(m, aR, aP+8370)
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
	av = m.G18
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
	aw = m.G18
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
	ax = m.G18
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
	aG = m.G18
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
	aM = m.G18
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn5662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = m.G12
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.Env.PyErr_SetString(m, E, C+13111)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn5664(m, F, k, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4784
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+47277, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+104489)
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
	B = Fn5648(m, g, A, i, j, 0, 1)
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
func Fn5663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ar = m.G12
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+13111)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn5664(m, au, G, 0)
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
	z = 53414
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+47277, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+104442)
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
	z = 3925
	goto r
h:
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	if b == 0 {
		e = j
		goto b
	}
	aB = m.G75
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = m.G24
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
	aL = m.G23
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
	m.Env.PyErr_SetString(m, az, ax+8332)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn5648(m, B, al, D, E, 0, 1)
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
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[40])))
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
	aG = m.G18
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
	aH = m.G18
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
	aI = m.G18
	c = base.B2i32(d == aI)
	goto a
}
func Fn6055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, dd, b, d, de, au, av, aV, df, dg, o, ad, dh, di, dj, ae int32
	var aW, e, aX, dk, aw, dl, F, aY, af, dm, dn, do, aZ, a0, a1, dp int32
	var dq, dr, a2, h, a3, ds, ax, dt, G, a4, a5, du, dv, dw, a6, i int32
	var dx, a7, dy, a8, dz, dA, p, a9, dB, dC, ay, az, ba, bb, bc, bd int32
	var z, q, be, bf, dD, dE, r, bg, H, bh, bi, bj, bk, bl, bm, bn int32
	var bo, aA, bp, bq, br, dF, dG, aB, aC, bs, bt, bu, bv, bw, A, I int32
	var bx, by, c, bz, bA, bB, bC, bD, bE, bF, s, B, bG, bH, dH, bI int32
	var k, l, dI, aD, bJ, dJ, g, aE, bK, dK, f, bL, bM, bN, bO, dL int32
	var dM, bP, bQ, n, dN, dO, bR, bS, bT, bU, bV, bW, bX, bY, dP, dQ int32
	var ag, bZ, b0, b1, b2, b3, b4, b5, dR, aF, dS, J, b6, b7, dT, dU int32
	var dV, b8, j, b9, aG, dW, dX, K, ca, cb, L, dY, dZ, N, O, cc int32
	var cd, aH, aI, ce, cf, P, t, ah, ai, aj, cg, ch, ci, cj, ck, d0 int32
	var u, cl, d1, d2, cm, cn, co, cp, cq, cr, aJ, ak, cs, ct, v, d3 int32
	var cu, cv, cw, cx, d4, d5, d6, d7, cy, C, D, cz, cA, cB, cC, cD int32
	var d8, d9, ea, cE, Q, R, cF, cG, aK, aL, aM, aN, aO, aP, S, cH int32
	var cI, aQ, cJ, cK, cL, cM, cN, aR, al, am, E, an, ao, ap, aq, ar int32
	var as, cO, cP, T, U, V, W, cQ, X, aS, aT, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, aU, Y, Z, aa, c2, c3, w, x, c4, c5 int32
	var y, at, c6, c7, c8, c9, da, db, dc, ab int32
	var eb int64
	_, _ = dj, do
	ac = 0
	dd = m.G0
	b = dd - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == ac {
		ab = ac
		goto d
	}
	de = m.G1
	eb = *(*int64)(unsafe.Add(a, uint32(de)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eb
	if l3 == 0 {
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto a
	}
	if au == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 16536
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 104833
	dm = m.G12
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, af+104287, b)
	a = m.M
a:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto A
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	dc = m.G1
	Fn5898(m, dc+16507, 163, dc+1745)
	a = m.M
	ab = ac
d:
	m.G0 = b + 80
	return ab
b:
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if at == 0 {
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c6 {
		goto g
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c7
	if c7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
g:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c8 {
		ab = y
		goto d
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c9
	if c9 != 0 {
		ab = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ab = y
	goto d
e:
	if x == 0 {
		y = w
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c4 {
		y = w
		goto b
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c5
	if c5 != 0 {
		y = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	y = w
	goto b
h:
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c2 {
		w = Y
		x = aa
		goto e
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c3
	if c3 != 0 {
		w = Y
		x = aa
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	w = Y
	x = aa
	goto e
B:
	if W == 0 {
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cR {
		goto i
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cS
	if cS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	if X == 0 {
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cT {
		goto j
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cU
	if cU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	if V == 0 {
		goto k
	}
	cV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cV {
		goto k
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cW
	if cW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	if U == 0 {
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cX {
		goto l
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cY
	if cY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	if T == 0 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cZ {
		goto m
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c0
	if c0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	c1 = m.G1
	Fn5898(m, c1+16507, cQ, c1+1745)
	a = m.M
	aU = 0
	if aS == aU {
		w = aU
		x = aT
		goto e
	}
	Y = aU
	Z = aS
	aa = aT
	goto h
f:
	cO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cO {
		goto C
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cP
	if cP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	T = al
	U = am
	V = an
	W = ap
	cQ = aq
	X = ao
	aS = ar
	aT = as
	goto B
D:
	aR = 0
	al = cJ
	am = cK
	E = h
	an = cL
	ao = cM
	ap = aR
	aq = cN
	ar = aR
	as = aR
	goto f
E:
	aQ = 0
	cJ = aQ
	cK = aQ
	cL = cH
	cM = aQ
	cN = cI
	goto D
F:
	cH = 0
	cI = 164
	goto E
G:
	S = 0
	if aL == S {
		T = aK
		U = S
		V = aM
		W = aN
		cQ = aO
		X = S
		aS = c
		aT = aP
		goto B
	}
	al = aK
	am = S
	E = aL
	an = aM
	ao = S
	ap = aN
	aq = aO
	ar = c
	as = aP
	goto f
c:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cF {
		goto H
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cG
	if cG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	aK = Q
	aL = c
	aM = R
	aN = s
	aO = 165
	aP = 0
	goto G
aj:
	d8 = m.G1
	d9 = m.G6
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	m.Env.PyErr_SetString(m, ea, d8+39568)
	a = m.M
	cE = 0
	Q = cE
	R = cE
	goto c
n:
	cD = m.G1
	Fn5898(m, cD+16507, 164, cD+1745)
	a = m.M
	y = 0
	goto b
o:
	a3 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[42])))
	ax = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[43])))
	dt = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, ds, ax, dt)
	a = m.M
	if G == 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		i = G
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a4 + 1
	i = G
I:
	dx = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[44])))
	dy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if a8 == 0 {
		goto al
	}
	dz = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, e, a7)
	a = m.M
	p = dz
am:
	a9 = 164
	if p == 0 {
		cH = i
		cI = a9
		goto E
	}
	dB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dC = m.G21
	if dB == dC {
		goto an
	}
	z = i
	q = 0
	be = b + 60
	bf = -2147483647
ao:
	dD = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	dE = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[45])))
	if r == 0 {
		bp = p
		bq = z
		br = q
		goto ap
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bg + 1
aq:
	H = m.Env.PyObject_Vectorcall(m, z, be, bf, r)
	a = m.M
	if q == 0 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	if H != 0 {
		goto ar
	}
	aA = 0
	bp = aA
	bq = aA
	br = aA
ap:
	cJ = 0
	cK = bp
	cL = bq
	cM = br
	cN = a9
	goto D
as:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto at
	}
	dp = m.G16
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, a1, dq)
	a = m.M
	if dr == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	a2 = Fn5901(m, aw)
	a = m.M
	if a2 == 0 {
		goto n
	}
	h = a2
	goto o
au:
	if o == 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
q:
	aX = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[42])))
	aw = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[46])))
	dl = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dk, aw, dl)
	a = m.M
	if F == 0 {
		goto as
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		h = F
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
	h = F
	goto o
y:
	if l2 != 1 {
		goto ai
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aW {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aW + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	e = ae
	goto q
z:
	df = m.G1
	dg = Fn6017(m, l3, l1+l2<<2, b+56, d, b+52, l2, au, df+16536, 1)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dg < 0 {
		goto au
	}
	if l2 != 0 {
		e = o
		goto q
	}
	if o != 0 {
		e = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 16536
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 104833
	dh = m.G12
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, ad+104287, b+32)
	a = m.M
	goto a
ah:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aV {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aV + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	goto z
ak:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto ax
	}
	du = m.G16
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, a5, dv)
	a = m.M
	if dw == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	a6 = Fn5901(m, ax)
	a = m.M
	if a6 == 0 {
		goto F
	}
	i = a6
	goto I
al:
	dA = m.Env.PyObject_GetAttr(m, e, a7)
	a = m.M
	p = dA
	goto am
an:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ba {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ba + 1
ay:
	bb = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bb {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bb + 1
az:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto M
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	z = ay
	q = az
	be = b + 56
	bf = 2
	goto ao
ar:
	dF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dG = m.G21
	if dF == dG {
		goto aA
	}
	bw = -2147483647
	A = 0
	I = h
	bx = b + 60
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	by = 0
	c = Fn5893(m, I, bx, bw, by)
	a = m.M
	if A == by {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	bD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if c == 0 {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bF + 1
aC:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s != 0 {
		goto aD
	}
	B = 0
	al = B
	am = B
	E = c
	an = B
	ao = B
	ap = B
	aq = 165
	ar = c
	as = B
	goto f
aA:
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bs {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bs + 1
aE:
	bt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bt {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bt + 1
aF:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto P
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	bw = 2
	A = aC
	I = aB
	bx = b + 56
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bG = m.Env.PyDict_Size(m, d)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bH + 1
aG:
	dH = m.Env.PyDict_Size(m, d)
	a = m.M
	if bG != dH {
		goto aj
	}
	bI = 0
	k = bI
	l = bI
aH:
	dI = m.Env.PyDict_Next(m, d, b+72, b+56, b+76)
	a = m.M
	if dI == 0 {
		goto aI
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bJ {
		g = aD
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bJ + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = dJ
aJ:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bK {
		f = aE
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bK + 1
	dK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = dK
aK:
	if l == 0 {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto s
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if k == 0 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bO
	if bO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	dL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dM = m.G27
	if dL != dM {
		goto aL
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bP {
		n = g
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bP + 1
	n = g
Q:
	dN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dO = m.G27
	if dN != dO {
		goto aM
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		v = f
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bR + 1
	v = f
R:
	d3 = m.Env.PyDict_SetItem(m, s, n, v)
	a = m.M
	if d3 != 0 {
		C = n
		D = v
		goto S
	}
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cu {
		goto T
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cv
	if cv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	cw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cw {
		goto U
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cx
	if cx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	d4 = m.Env.PyDict_Size(m, d)
	a = m.M
	if bG == d4 {
		k = f
		l = g
		goto aH
	}
	d5 = m.G1
	d6 = m.G6
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	m.Env.PyErr_SetString(m, d7, d5+39568)
	a = m.M
aN:
	cy = 0
	C = cy
	D = cy
S:
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		goto V
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	if cA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	if f == 0 {
		Q = C
		R = D
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cB {
		Q = C
		R = D
		goto c
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cC
	if cC != 0 {
		Q = C
		R = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	Q = C
	R = D
	goto c
aI:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto W
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if l == 0 {
		goto u
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto u
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if k == 0 {
		goto v
	}
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bX {
		goto v
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bY
	if bY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ag = m.Env.PyObject_VectorcallMethod(m, dQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto X
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto Y
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	if ag != 0 {
		goto aO
	}
	ak = 165
w:
	cs = m.G1
	Fn5898(m, cs+16507, ak, cs+1745)
	a = m.M
	ct = 0
	Y = ct
	Z = c
	aa = ct
	goto h
aL:
	bQ = m.Env.PyObject_Str(m, g)
	a = m.M
	if bQ == 0 {
		goto aN
	}
	n = bQ
	goto Q
aM:
	bS = m.Env.PyObject_Str(m, f)
	a = m.M
	if bS != 0 {
		v = bS
		goto R
	}
	C = n
	D = 0
	goto S
aO:
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b3 {
		goto Z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b4
	if b4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Z:
	b5 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[42])))
	aF = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[48])))
	dS = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aF, dS)
	a = m.M
	if J == 0 {
		goto aP
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		j = J
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = b6 + 1
	j = J
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b9 + 1
aQ:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	K = m.Env.PyObject_VectorcallMethod(m, dX, b+56, int32(-2147483647), aG)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto ab
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if K != 0 {
		goto aR
	}
	L = 0
	al = L
	am = L
	E = j
	an = aG
	ao = L
	ap = L
	aq = 166
	ar = c
	as = L
	goto f
aP:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto ac
	}
	dT = m.G16
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, b7, dU)
	a = m.M
	if dV != 0 {
		goto aS
	}
	ak = 166
	goto w
ac:
	b8 = Fn5901(m, aF)
	a = m.M
	if b8 != 0 {
		j = b8
		goto aa
	}
	ak = 166
	goto w
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
aR:
	dY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dZ = m.G21
	if dY == dZ {
		goto aT
	}
	P = 0
	t = j
	ah = -2147483647
	ai = b + 60
x:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	aj = Fn5893(m, t, ai, ah, 0)
	a = m.M
	Fn5873(m, P)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cg {
		goto ad
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ch
	if ch != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ad:
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ci {
		goto ae
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cj
	if cj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	if aj != 0 {
		goto aU
	}
	ak = 166
	goto w
aT:
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cc {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cc + 1
aV:
	cd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cd {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cd + 1
aW:
	aH = 2
	aI = b + 56
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		P = O
		t = N
		ah = aH
		ai = aI
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cf
	if cf != 0 {
		P = O
		t = N
		ah = aH
		ai = aI
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	P = O
	t = N
	ah = aH
	ai = aI
	goto x
aU:
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ck + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	d0 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[50])))
	if u != 0 {
		goto aY
	}
	cr = e
aZ:
	aJ = 0
	aK = aJ
	aL = cr
	aM = aJ
	aN = aJ
	aO = 167
	aP = aj
	goto G
aY:
	cl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cl {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cl + 1
a0:
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[51])))
	cm = m.Env.PyObject_VectorcallMethod(m, d2, b+56, int32(-2147483647), u)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto af
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	cp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cp {
		goto ag
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cq
	if cq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	if cm != 0 {
		Y = cm
		Z = c
		aa = aj
		goto h
	}
	cr = 0
	goto aZ
}
func Fn6142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, b, af, cW, ag, ah, aJ, ai, aK, aj, aL, ak, aM, al, cX, cY int32
	var aN, cZ, aO, c0, aP, am, aQ, c1, aR, c2, aS, an, aT, c3, aU, c4 int32
	var aV, ao, c5, O, c6, c7, c8, P, aW, aX, A, Q, aY, aZ, R, a0 int32
	var a1, a2, S, a3, ap, aq, ar, as, a4, c9, a5, da, a6, at, db, a7 int32
	var dc, a8, au, dd, a9, de, ba, i, y, k, j, T, z, B, df, bb int32
	var bc, bd, dg, dh, di, U, be, bf, V, bg, bh, W, bi, bj, bk, dj int32
	var bl, dk, bm, dl, dm, bn, bo, bp, bq, dn, do, dp, dq, dr, ds, br int32
	var dt, du, dv, dw, dx, bs, dy, dz, bt, c, bu, dA, dB, bv, dC, bw int32
	var bx, by, av, t, bz, bA, dD, dE, aw, bB, bC, dF, C, bD, ax, ay int32
	var l, az, aA, bE, o, p, dG, e, bF, bG, bH, d, bI, bJ, bK, bL int32
	var dH, dI, n, bM, bN, aB, bO, bP, dJ, dK, aC, bQ, aD, bR, bS, bT int32
	var bU, bV, dL, dM, aE, bW, bX, X, q, dN, aF, dO, dP, bY, bZ, b0 int32
	var b1, dQ, b2, dR, b3, dS, dT, b4, b5, aG, aH, D, E, u, b6, b7 int32
	var G, H, Y, b8, b9, ca, cb, dU, dV, dW, dX, dY, dZ, cc, d0, d1 int32
	var d2, cd, d3, ce, d4, d5, cf, cg, d6, ch, d7, d8, ci, d9, ea, eb int32
	var f, ec, ed, ee, cj, ck, cl, cm, ef, cn, aI, co, r, eg, cp, eh int32
	var cq, ei, ej, cr, cs, ct, cu, ek, el, em, cv, cw, cx, cy, cz, cA int32
	var s, v, w, x, cB, cC, I, J, K, cD, cE, g, h, Z, cF, cG int32
	var aa, cH, cI, cJ, cK, L, cL, F, ab, cM, cN, ac, cO, cP, ad, cQ int32
	var cR, ae, cS, cT, N int32
	var cU, en, eo int64
	_, _, _ = c8, df, di
	cV = m.G0
	b = cV - 128
	m.G0 = b
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cU
	af = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cW
	en = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eo
	if l3 == 0 {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto j
	}
	if ag == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 80351
	df = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto X
	}
	bb = B + 5130
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	if l2 < 1 {
		goto Z
	}
	bc = 4
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	if l2 < 1 {
		goto ab
	}
	bd = B + 21920
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	dg = m.G12
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, B+104287, b)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if U == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if V == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	bk = m.G1
	Fn5898(m, bk+75223, 529, bk+1745)
	a = m.M
	N = 0
g:
	m.G0 = b + 128
	return N
n:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ab == 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cO {
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cP
	if cP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad == 0 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cQ {
		goto q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cR
	if cR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		N = F
		goto g
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cS {
		N = F
		goto g
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cT
	if cT != 0 {
		N = F
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	N = F
	goto g
d:
	cL = m.G1
	Fn5898(m, cL+75223, L, cL+1745)
	a = m.M
	F = T
	goto n
ad:
	dj = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[55])))
	dk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dk)+76))
	if bm == 0 {
		goto ae
	}
	dl = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, j, bl, z)
	a = m.M
	bn = dl
af:
	bo = 0
	if bo <= bn {
		goto ag
	}
	s = z
	v = bo
	w = 535
	x = 0
c:
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	if x == 0 {
		g = v
		h = w
		goto a
	}
	I = v
	J = w
	K = x
E:
	cD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cD {
		g = I
		h = J
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cE
	if cE != 0 {
		g = I
		h = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	g = I
	h = J
a:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Z == 0 {
		goto r
	}
	cF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cF {
		goto r
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cG
	if cG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aa == 0 {
		goto s
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cH {
		goto s
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cI
	if cI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	if g == 0 {
		L = h
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		L = h
		goto d
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cK
	if cK != 0 {
		L = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	L = h
	goto d
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	z = m.Env.PyList_New(m, T)
	a = m.M
	if z != 0 {
		goto ad
	}
	L = 535
	goto d
y:
	A = 0
	switch l2 + -1 {
	case 0:
		ap = A
		aq = A
		ar = A
		goto F
	case 1:
		a1 = A
		a2 = A
		goto G
	case 2:
		aZ = A
		goto H
	case 3:
		goto ah
	default:
		goto W
	}
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if P == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aW {
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aX
	if aX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto f
z:
	al = 0
	cX = m.G1
	cY = Fn6017(m, l3, l1+l2<<2, b+64, al, b+96, l2, ag, cX+80351, al)
	a = m.M
	if cY < al {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aN != 0 {
		am = aN
		goto ai
	}
	cZ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < aO {
		goto aj
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = aO + 1
aj:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	am = aP
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aQ != 0 {
		an = aQ
		goto ak
	}
	c1 = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aR {
		goto al
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aR + 1
al:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	an = aS
ak:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aT != 0 {
		ao = aT
		goto am
	}
	c3 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aU {
		goto an
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = aU + 1
an:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	ao = aV
am:
	if l2 != 0 {
		i = am
		y = an
		k = ao
		goto h
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c5 != 0 {
		i = am
		y = an
		k = ao
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 104833
	c6 = m.G12
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, O+104287, b+32)
	a = m.M
	goto j
A:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aM + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	goto z
B:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aL {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	goto A
C:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aK {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	goto B
V:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aJ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	goto C
F:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a4 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a4 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	if ap != 0 {
		at = ap
		goto at
	}
	c9 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < a5 {
		goto au
	}
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(da))) = a5 + 1
au:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	at = a6
at:
	if aq != 0 {
		au = aq
		goto av
	}
	db = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < a7 {
		goto aw
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = a7 + 1
aw:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	au = a8
av:
	if ar != 0 {
		i = at
		y = au
		k = ar
		goto h
	}
	dd = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < a9 {
		goto ax
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(de))) = a9 + 1
ax:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba
	i = at
	y = au
	k = ba
	goto h
G:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a3 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	ap = S
	aq = a1
	ar = a2
	goto F
H:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a0 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	a1 = R
	a2 = aZ
	goto G
ah:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aY {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aY + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	aZ = Q
	goto H
X:
	bb = B + 5883
	goto Y
Z:
	bc = 1
	goto aa
ab:
	bd = B + 104833
	goto ac
ae:
	dm = m.Env.PyObject_SetAttr(m, j, bl, z)
	a = m.M
	bn = dm
	goto af
ag:
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		goto I
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	dn = m.G5
	if i == dn {
		goto aB
	}
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[56])))
	if dp == 0 {
		goto J
	}
	dq = m.G5
	if y == dq {
		goto aC
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[57])))
	br = 0
	dt = m.G40
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	Fn5932(m, du, ds, br)
	a = m.M
	g = br
	h = 537
	goto a
b:
	cy = m.G5
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < cz {
		F = cy
		goto n
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = cz + 1
	F = cA
	goto n
K:
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	goto b
aB:
	dU = m.G5
	if y == dU {
		goto aD
	}
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[56])))
	if dW == 0 {
		goto L
	}
	dX = m.G5
	if k == dX {
		goto L
	}
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[58])))
	cc = 0
	d0 = m.G40
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	Fn5932(m, d1, dZ, cc)
	a = m.M
	g = cc
	h = 541
	goto a
J:
	bt = 0
	c = m.Env.PyList_New(m, bt)
	a = m.M
	if c != 0 {
		goto aE
	}
	g = bt
	h = 539
	goto a
aC:
	dv = m.G5
	if k == dv {
		goto J
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[59])))
	bs = 0
	dy = m.G40
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	Fn5932(m, dz, dx, bs)
	a = m.M
	g = bs
	h = 538
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dA = m.G11
	dB = m.G1
	if bu == dA {
		goto aF
	}
	bv = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[60])))
	dC = m.G33
	if bu != dC {
		goto aG
	}
aF:
	bw = m.Env.PyDict_Size(m, i)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		l = i
		az = bw
		aA = 1
		goto M
	}
	by = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx + by
	l = i
	az = bw
	aA = by
M:
	bE = 0
	o = bE
	p = bE
N:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dG = Fn6056(m, l, az, b+124, b+120, b+116, aA)
	a = m.M
	switch dG + 1 {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if p == 0 {
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bF {
		goto t
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bG
	if bG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bH
	d = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if o == bH {
		goto u
	}
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto u
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bK + 1
aJ:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	n = m.Env.PyObject_VectorcallMethod(m, dI, b+64, int32(-2147483647), bL)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	aB = 0
	if n == aB {
		D = aB
		E = d
		u = e
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bO + 1
aK:
	bP = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aC = m.Env.PyObject_VectorcallMethod(m, dK, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if bQ < 1073741824 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
v:
	if aC == 0 {
		D = aB
		E = d
		u = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bU + 1
aM:
	bV = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aE = m.Env.PyObject_VectorcallMethod(m, dM, b+64, int32(-2147483646), int32(0))
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	if aE == X {
		D = X
		E = d
		u = e
		goto e
	}
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	if q != 0 {
		goto aN
	}
	D = aE
	E = d
	u = e
e:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b6 {
		goto Q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	G = D
	H = E
aO:
	Y = 539
	if H == 0 {
		s = c
		v = G
		w = Y
		x = l
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b8 {
		s = c
		v = G
		w = Y
		x = l
		goto c
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b9
	if b9 != 0 {
		s = c
		v = G
		w = Y
		x = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	s = c
	v = G
	w = Y
	x = l
	goto c
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb == 0 {
		cx = c
		goto K
	}
	goto b
aH:
	aH = 0
	if p == aH {
		G = aH
		H = o
		goto aO
	}
	D = aH
	E = o
	u = p
	goto e
w:
	s = c
	v = aG
	w = 539
	x = 0
	goto c
aG:
	if bv == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	av = 0
	t = m.Env.PyObject_VectorcallMethod(m, bv, b+64, int32(-2147483647), av)
	a = m.M
	if t != 0 {
		goto aR
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	aG = bz
	goto w
x:
	l = ax
	az = 0
	aA = ay
	goto M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	bD = 0
	if C == bD {
		aG = bD
		goto w
	}
	ax = C
	ay = 0
	goto x
aQ:
	dF = m.Env.PyObject_GetIter(m, i)
	a = m.M
	C = dF
	goto i
aR:
	bA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dD = m.G31
	if bA == dD {
		ax = t
		ay = av
		goto x
	}
	dE = m.G32
	if bA == dE {
		ax = t
		ay = av
		goto x
	}
	aw = m.Env.PyObject_GetIter(m, t)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		C = aw
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		C = aw
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	C = aw
	goto i
aI:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b0 {
		goto R
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b1
	if b1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	Fn5873(m, p)
	a = m.M
	Fn5873(m, o)
	a = m.M
	dQ = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[55])))
	dR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(dR)+76))
	if b3 == 0 {
		goto aS
	}
	dS = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, j, b2, c)
	a = m.M
	b4 = dS
aT:
	b5 = 0
	if b5 <= b4 {
		goto aP
	}
	aG = b5
	goto w
aL:
	aD = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bS = aD
aV:
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto v
aU:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto v
	}
	bS = bR
	goto aV
aN:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(dN <= aF) {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF + 1
		dO = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(dO+aF<<2))) = q
		o = d
		p = e
		goto N
	}
	dP = m.Env.PyList_Append(m, c, q)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if dP == 0 {
		o = d
		p = e
		goto N
	}
	D = X
	E = d
	u = e
	goto e
aS:
	dT = m.Env.PyObject_SetAttr(m, j, b2, c)
	a = m.M
	b4 = dT
	goto aT
aD:
	d6 = m.G5
	if k == d6 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d7 = m.G11
	d8 = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[64])))
	if ch == d7 {
		goto aW
	}
	d9 = m.G33
	if ch != d9 {
		goto aX
	}
aW:
	ea = Fn6022(m, k, ci)
	a = m.M
	f = ea
aY:
	if f != 0 {
		goto aZ
	}
	g = 0
	h = 546
	goto a
L:
	d2 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[55])))
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(d3)+76))
	if ce == 0 {
		goto a0
	}
	d4 = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, j, cd, y)
	a = m.M
	cf = d4
a1:
	cg = 0
	if cg <= cf {
		goto b
	}
	g = cg
	h = 542
	goto a
a0:
	d5 = m.Env.PyObject_SetAttr(m, j, cd, y)
	a = m.M
	cf = d5
	goto a1
aX:
	eb = m.Env.PyObject_GetItem(m, k, ci)
	a = m.M
	f = eb
	goto aY
aZ:
	ec = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ed = m.G32
	if ec != ed {
		goto T
	}
	ee = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, f)
	a = m.M
	if ee == 0 {
		goto T
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		r = f
		goto a2
	}
	ck = cj + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	cn = f
	aI = ck
a3:
	if 1073741823 < aI {
		goto U
	}
	co = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	r = cn
a2:
	eg = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[55])))
	eh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eh)+76))
	if cq == 0 {
		goto a4
	}
	ei = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, j, cp, r)
	a = m.M
	cr = ei
a5:
	cs = 0
	ct = 546
	if cs <= cr {
		goto a6
	}
	I = cs
	J = ct
	K = r
	goto E
T:
	cl = m.Env.PySequence_List(m, f)
	a = m.M
	if cl == 0 {
		cm = 0
		s = f
		v = cm
		w = 546
		x = cm
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(f)))
	cn = cl
	aI = ef
	goto a3
a4:
	ej = m.Env.PyObject_SetAttr(m, j, cp, r)
	a = m.M
	cr = ej
	goto a5
a6:
	cu = 0
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[64])))
	em = m.Env.PyObject_SetItem(m, k, el, r)
	a = m.M
	if !(cu <= em) {
		I = cu
		J = ct
		K = r
		goto E
	}
	cv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cv {
		goto b
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cw
	if cw != 0 {
		goto b
	}
	cx = r
	goto K
}
func Fn8122(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn8124(m, l0)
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
	ag = Fn8139(m, e)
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
	ah = m.G24
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetNone(m, ai)
	a = m.M
m:
	G = 0
	H = 1
	aj = Fn8127(m, l0, G, l1, H)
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
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[65])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[66])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 8338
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
	ak = m.G24
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	b = *(*int32)(unsafe.Add(a, uint32(J)+4))
	al = m.G23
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
	ap = m.G18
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
	aq = m.G18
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
	ar = m.G18
	c = base.B2i32(d == ar)
	goto a
q:
	ac = 8332
	goto r
s:
	ad = 8370
	goto t
}
func Fn8133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aB, b, aC, aD, c, H, aE, d, aF, aG, aH, aI, I, aJ, J, u int32
	var K, v, w, L, N, x, O, aK, k, P, y, z, Q, aL, R, A int32
	var g, aM, aN, aO, p, B, S, C, T, aP, U, D, V, aQ, W, l int32
	var E, aR, q, aS, X, Y, Z, r, aa, ab, ac, F, aT, aU, ad, aV int32
	var aW, aX, ae, aY, aZ, a0, f, af, ag, a1, ah, a2, ai, a3, a4, a5 int32
	var aj, a6, a7, a8, a9, ak, ba, e, al, am, h, an, ao, bb, G, s int32
	var ap, aq, bc, bd, n, ar, be, as, at, bf, i, bg, bh, bi, au, av int32
	var aw, t, bj, j, bk, bl, bm, ax, ay, az, aA, o int32
	_, _ = a0, bd
	aB = m.G0
	b = aB - 32
	m.G0 = b
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aD)
	if aC == 0 {
		goto u
	}
	Fn8124(m, l0)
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
	aE = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	if l1 == d {
		q = 1
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if -1 < aG {
		goto j
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aH&64 == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < I {
		goto n
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aJ&64 == 0 {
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
	aS = Fn8139(m, c)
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
	if 0 <= aS {
		goto h
	}
z:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	bj = Fn8127(m, l0, t, b, t)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	switch bj {
	case 0:
		goto A
	case 1:
		o = j
		goto f
	default:
		goto a
	}
q:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto a
h:
	Fn8141(m, l1, l2, l3)
	a = m.M
	goto z
j:
	aR = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	q = aR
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
	aK = m.G18
	k = base.B2i32(d == aK)
	goto b
B:
	z = d + 16
	Q = y
F:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if l1 == aL {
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
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if -1 < aN {
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aO&64 == 0 {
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
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if aP == g {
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
	aQ = m.G18
	if g == aQ {
		l = p
		goto d
	}
	goto c
o:
	ac = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[67])))
	if F == aT {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[66])))
	if F != aU {
		goto O
	}
N:
	ad = Fn8133(m, c, l1, l2, l3, l4, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	h = ad
g:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if h == 0 {
		goto P
	}
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bb)
	o = h
	goto f
Q:
	Fn8128(m, l0)
	a = m.M
	goto h
O:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[68])))
	if F == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn8133(m, aX, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		h = ae
		goto g
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[69])))
	a0 = m.Env.PyObject_GetOptionalAttr(m, c, aZ, b)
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
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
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
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a2)+64))
	if ai != 0 {
		goto T
	}
	a3 = m.Env.PyObject_Call(m, f, l4, int32(0))
	a = m.M
	e = a3
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		h = e
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		h = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = e
	goto g
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	ba = Fn8096(m, f, b|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	e = ba
	goto e
T:
	a4 = m.G1
	a5 = m.Env.Py_EnterRecursiveCall(m, a4+11065)
	a = m.M
	if a5 != 0 {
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
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 != 0 {
		e = 0
		goto e
	}
	a7 = m.G1
	a8 = m.G19
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+43629)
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
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	bc = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bd = Fn8140(m, bc, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = 0
	be = Fn8127(m, l0, n, b+28, ar)
	a = m.M
	if n == ar {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bf)
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch be {
	case 0:
	case 1:
		o = i
		goto f
	default:
		goto a
	}
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[65])))
	au = 0
	Fn8131(m, i, base.B2i32(bh == bi), au)
	a = m.M
	if i == au {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw == 0 {
		aA = i
		goto q
	}
	goto a
A:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[65])))
	ax = 0
	Fn8131(m, j, base.B2i32(bl == bm), ax)
	a = m.M
	if j == ax {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto a
	}
	aA = j
	goto q
}
func Fn8139(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, b, w, e, x, y, z, A, B, C, D, k, E, g, h, l int32
	var n, F, G, H, I, J, K, L, N, O, f, i, P, o, p, q int32
	var c, r, s, Q, d, j, t, u int32
	_ = O
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	w = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[67])))
	if e != x {
		goto e
	}
	y = Fn8122(m, l0, b+4)
	a = m.M
	c = y
a:
	r = -1
	if c == r {
		goto f
	}
	s = 0
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = Q
	j = s
c:
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	m.G0 = b + 16
	return j
e:
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[66])))
	if e == A {
		B = Fn8122(m, l0, b+4)
		a = m.M
		c = B
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[68])))
	if e != D {
		goto h
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = Fn8122(m, E, b+8)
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
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[70])))
	if e == G {
		H = Fn8143(m, l0, b)
		a = m.M
		d = H
		j = 0
		goto c
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[71])))
	if e == J {
		K = Fn8144(m, l0, b)
		a = m.M
		d = K
		j = 0
		goto c
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[72])))
	O = m.Env.PyObject_GetOptionalAttr(m, l0, N, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto i
	}
	i = 0
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn8096(m, f, b+8|4, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if o != 0 {
		c = 0
		goto a
	}
	c = -1
	goto a
f:
	s = r
	goto g
}
func Fn8143(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G24
	k = Fn8148(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G23
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G24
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
	aA = m.G75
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
	m.Env.PyErr_SetString(m, aR, aP+8370)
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
	av = m.G18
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
	aw = m.G18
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
	ax = m.G18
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
	aG = m.G18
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
	aM = m.G18
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn8144(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G24
	k = Fn8149(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G23
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G24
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
	aA = m.G75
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
	m.Env.PyErr_SetString(m, aR, aP+8370)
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
	av = m.G18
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
	aw = m.G18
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
	ax = m.G18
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
	aG = m.G18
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
	aM = m.G18
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn8148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = m.G12
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.Env.PyErr_SetString(m, E, C+13111)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn8150(m, F, k, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4784
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+47277, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+104489)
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
	B = Fn8133(m, g, A, i, j, 0, 1)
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
func Fn8149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ar = m.G12
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+13111)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn8150(m, au, G, 0)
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
	z = 53414
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+47277, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+104442)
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
	z = 3925
	goto r
h:
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	if b == 0 {
		e = j
		goto b
	}
	aB = m.G75
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = m.G24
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
	aL = m.G23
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
	m.Env.PyErr_SetString(m, az, ax+8332)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn8133(m, B, al, D, E, 0, 1)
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
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[73])))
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
	aG = m.G18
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
	aH = m.G18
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
	aI = m.G18
	c = base.B2i32(d == aI)
	goto a
}
func Fn9994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, bZ, b, e, q, r, aa, s, ab, t, ac, u, ad, v, ae, w int32
	var af, x, ag, y, ah, z, ai, A, aj, B, ak, C, b0, b1, b2, b3 int32
	var D, al, b4, b5, E, am, b6, b7, F, an, b8, b9, ao, ca, cb, cc int32
	var cd, ap, ce, cf, cg, ch, aq, ci, cj, ck, cl, ar, cm, cn, co, cp int32
	var as, cq, cr, cs, ct, at, cu, cv, cw, cx, G, au, cy, cz, av, cA int32
	var cB, aw, cC, i, ax, H, cD, j, cE, cF, cG, I, ay, J, az, K int32
	var aA, L, aB, N, aC, O, aD, P, aE, Q, aF, R, aG, k, aH, aI int32
	var S, aJ, cH, aK, cI, T, aL, cJ, cK, U, aM, cL, cM, V, aN, cN int32
	var cO, aO, cP, cQ, cR, cS, aP, cT, cU, cV, cW, aQ, cX, cY, cZ, c0 int32
	var aR, c1, c2, c3, c4, aS, c5, c6, c7, c8, aT, c9, da, db, dc, W int32
	var aU, dd, de, aV, df, dg, aW, dh, l, aX, h, di, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, c, dj, ba, dk, f, dl, bb, bc int32
	var bd, dm, dn, do, X, n, be, bf, bg, bh, dp, bi, bj, dq, bk, dr int32
	var bl, ds, dt, bm, du, bn, dv, bo, dw, dx, bp, dy, bq, dz, br, dA int32
	var dB, bs, dC, bt, dD, bu, dE, dF, bv, dG, bw, dH, bx, dI, dJ, by int32
	var dK, bz, dL, bA, dM, dN, bB, dO, bC, dP, bD, dQ, dR, bE, dS, bF int32
	var dT, bG, dU, dV, bH, dW, bI, dX, bJ, dY, dZ, bK, d0, bL, d1, bM int32
	var d2, d3, bN, d4, bO, d5, bP, d6, d7, bQ, bR, bS, bT, d, bU, Y int32
	var Z, o, bV, bW, bX, bY int32
	var g, d8, d9, ea, eb, ec, ed, ee int64
	_, _, _ = cG, dl, do
	p = 0
	bZ = m.G0
	b = bZ - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = p
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	e = m.G1
	d8 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ee
	if l3 == p {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	case 11:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 80351
	dl = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto F
	}
	bb = f + 5130
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	if l2 < 1 {
		goto H
	}
	bc = 11
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	if l2 < 1 {
		goto J
	}
	bd = f + 21920
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	dm = m.G12
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, f+104287, b)
	a = m.M
c:
	X = 0
L:
	n = *(*int32)(unsafe.Add(a, uint32(b+128+X)))
	if n == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	bg = X + 4
	if bg != 52 {
		X = bg
		goto L
	}
	bh = m.G1
	Fn9920(m, bh+76334, 112, bh+1941)
	a = m.M
	bY = 0
M:
	m.G0 = b + 192
	return bY
r:
	bj = 0
	if bj <= bi {
		goto N
	}
	d = 126
a:
	bU = m.G1
	Fn9920(m, bU+76334, d, bU+1941)
	a = m.M
	Y = bj
s:
	Z = 0
O:
	o = *(*int32)(unsafe.Add(a, uint32(b+128+Z)))
	if o == 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	bX = Z + 4
	if bX != 52 {
		Z = bX
		goto O
	}
	bY = Y
	goto M
P:
	dp = m.Env.PyObject_SetAttr(m, c, aY, a9)
	a = m.M
	bi = dp
	goto r
b:
	di = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[85])))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dj)+76))
	if ba == 0 {
		goto P
	}
	dk = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, c, aY, a9)
	a = m.M
	bi = dk
	goto r
f:
	switch l2 + -1 {
	case 0:
		aI = p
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
		goto y
	case 6:
		goto z
	case 7:
		goto A
	case 8:
		goto B
	case 9:
		goto C
	case 10:
		goto Q
	default:
		goto E
	}
g:
	C = 0
	b0 = m.G1
	b1 = Fn9995(m, l3, l1+l2<<2, b+64, C, b+128, l2, q, b0+80351, C)
	a = m.M
	if b1 < C {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b2 != 0 {
		goto R
	}
	b3 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[81])))
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
R:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b4 != 0 {
		goto T
	}
	b5 = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[82])))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < am {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = am + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
T:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b6 != 0 {
		goto V
	}
	b7 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[82])))
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = an + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = F
V:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b8 != 0 {
		goto X
	}
	b9 = m.G9
	ao = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ao {
		goto Y
	}
	ca = m.G9
	*(*int32)(unsafe.Add(a, uint32(ca))) = ao + 1
Y:
	cb = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cb
X:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cc != 0 {
		goto Z
	}
	cd = m.G9
	ap = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ap {
		goto aa
	}
	ce = m.G9
	*(*int32)(unsafe.Add(a, uint32(ce))) = ap + 1
aa:
	cf = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cf
Z:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cg != 0 {
		goto ab
	}
	ch = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aq {
		goto ac
	}
	ci = m.G10
	*(*int32)(unsafe.Add(a, uint32(ci))) = aq + 1
ac:
	cj = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cj
ab:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ck != 0 {
		goto ad
	}
	cl = m.G9
	ar = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ar {
		goto ae
	}
	cm = m.G9
	*(*int32)(unsafe.Add(a, uint32(cm))) = ar + 1
ae:
	cn = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cn
ad:
	co = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if co != 0 {
		goto af
	}
	cp = m.G9
	as = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < as {
		goto ag
	}
	cq = m.G9
	*(*int32)(unsafe.Add(a, uint32(cq))) = as + 1
ag:
	cr = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cr
af:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cs != 0 {
		goto ah
	}
	ct = m.G9
	at = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < at {
		goto ai
	}
	cu = m.G9
	*(*int32)(unsafe.Add(a, uint32(cu))) = at + 1
ai:
	cv = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cv
ah:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cw != 0 {
		goto aj
	}
	cx = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[83])))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = au + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = G
aj:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cy != 0 {
		goto al
	}
	cz = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < av {
		goto am
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = av + 1
am:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cB
al:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aw != 0 {
		H = aw
		goto an
	}
	cC = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[84])))
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ax + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = i
	H = i
an:
	if l2 != 0 {
		h = H
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cD != 0 {
		h = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	cE = m.G12
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, j+104287, b+32)
	a = m.M
	goto c
h:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ak {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ak + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	goto g
i:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aj {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aj + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	goto h
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ai {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ai + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	goto i
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ah {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ah + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = y
	goto j
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = x
	goto k
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ae {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ae + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	goto m
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ad + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = u
	goto n
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ac + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = t
	goto o
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ab + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = s
	goto p
D:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aa + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r
	goto q
t:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aJ {
		aK = aI
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aJ + 1
	cH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aK = cH
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	if aK != 0 {
		goto aB
	}
	cI = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[81])))
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aL {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aL + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
aB:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cJ != 0 {
		goto aD
	}
	cK = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[82])))
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aM {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aM + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
aD:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cL != 0 {
		goto aF
	}
	cM = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[82])))
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aN {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aN + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
aF:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cN != 0 {
		goto aH
	}
	cO = m.G9
	aO = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < aO {
		goto aI
	}
	cP = m.G9
	*(*int32)(unsafe.Add(a, uint32(cP))) = aO + 1
aI:
	cQ = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cQ
aH:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cR != 0 {
		goto aJ
	}
	cS = m.G9
	aP = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < aP {
		goto aK
	}
	cT = m.G9
	*(*int32)(unsafe.Add(a, uint32(cT))) = aP + 1
aK:
	cU = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cU
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cV != 0 {
		goto aL
	}
	cW = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < aQ {
		goto aM
	}
	cX = m.G10
	*(*int32)(unsafe.Add(a, uint32(cX))) = aQ + 1
aM:
	cY = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cY
aL:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cZ != 0 {
		goto aN
	}
	c0 = m.G9
	aR = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aR {
		goto aO
	}
	c1 = m.G9
	*(*int32)(unsafe.Add(a, uint32(c1))) = aR + 1
aO:
	c2 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c2
aN:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if c3 != 0 {
		goto aP
	}
	c4 = m.G9
	aS = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aS {
		goto aQ
	}
	c5 = m.G9
	*(*int32)(unsafe.Add(a, uint32(c5))) = aS + 1
aQ:
	c6 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c6
aP:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if c7 != 0 {
		goto aR
	}
	c8 = m.G9
	aT = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < aT {
		goto aS
	}
	c9 = m.G9
	*(*int32)(unsafe.Add(a, uint32(c9))) = aT + 1
aS:
	da = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = da
aR:
	db = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if db != 0 {
		goto aT
	}
	dc = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[83])))
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aU {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aU + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = W
aT:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dd != 0 {
		goto aV
	}
	de = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aV {
		goto aW
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = aV + 1
aW:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dg
aV:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aW != 0 {
		h = aW
		goto b
	}
	dh = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[84])))
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aX + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l
	h = l
	goto b
u:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aH + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	aI = k
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aG {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aG + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	goto u
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aF {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Q
	goto v
x:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aE {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aE + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	goto w
y:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aD {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aD + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = O
	goto x
z:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aC {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aC + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = N
	goto y
A:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aB {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aB + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = L
	goto z
B:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aA {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aA + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = K
	goto A
C:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < az {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = az + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = J
	goto B
Q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ay + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I
	goto C
F:
	bb = f + 5883
	goto G
H:
	bc = 1
	goto I
J:
	bd = f + 104833
	goto K
N:
	dq = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[86])))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dr)+76))
	if bl == 0 {
		goto a8
	}
	ds = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, c, bk, a8)
	a = m.M
	bm = ds
a9:
	if 0 <= bm {
		goto ba
	}
	d = 127
	goto a
a8:
	dt = m.Env.PyObject_SetAttr(m, c, bk, a8)
	a = m.M
	bm = dt
	goto a9
ba:
	du = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[87])))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dv)+76))
	if bo == 0 {
		goto bb
	}
	dw = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, c, bn, a7)
	a = m.M
	bp = dw
bc:
	if 0 <= bp {
		goto bd
	}
	d = 128
	goto a
bb:
	dx = m.Env.PyObject_SetAttr(m, c, bn, a7)
	a = m.M
	bp = dx
	goto bc
bd:
	dy = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[88])))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dz)+76))
	if br == 0 {
		goto be
	}
	dA = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, c, bq, a6)
	a = m.M
	bs = dA
bf:
	if 0 <= bs {
		goto bg
	}
	d = 129
	goto a
be:
	dB = m.Env.PyObject_SetAttr(m, c, bq, a6)
	a = m.M
	bs = dB
	goto bf
bg:
	dC = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[89])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dD)+76))
	if bu == 0 {
		goto bh
	}
	dE = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, c, bt, a5)
	a = m.M
	bv = dE
bi:
	if 0 <= bv {
		goto bj
	}
	d = 130
	goto a
bh:
	dF = m.Env.PyObject_SetAttr(m, c, bt, a5)
	a = m.M
	bv = dF
	goto bi
bj:
	dG = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[90])))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dH)+76))
	if bx == 0 {
		goto bk
	}
	dI = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, c, bw, a4)
	a = m.M
	by = dI
bl:
	if 0 <= by {
		goto bm
	}
	d = 131
	goto a
bk:
	dJ = m.Env.PyObject_SetAttr(m, c, bw, a4)
	a = m.M
	by = dJ
	goto bl
bm:
	dK = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[91])))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dL)+76))
	if bA == 0 {
		goto bn
	}
	dM = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, c, bz, a3)
	a = m.M
	bB = dM
bo:
	if 0 <= bB {
		goto bp
	}
	d = 132
	goto a
bn:
	dN = m.Env.PyObject_SetAttr(m, c, bz, a3)
	a = m.M
	bB = dN
	goto bo
bp:
	dO = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[92])))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dP)+76))
	if bD == 0 {
		goto bq
	}
	dQ = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, c, bC, a2)
	a = m.M
	bE = dQ
br:
	if 0 <= bE {
		goto bs
	}
	d = 133
	goto a
bq:
	dR = m.Env.PyObject_SetAttr(m, c, bC, a2)
	a = m.M
	bE = dR
	goto br
bs:
	dS = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[93])))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dT)+76))
	if bG == 0 {
		goto bt
	}
	dU = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, c, bF, a1)
	a = m.M
	bH = dU
bu:
	if 0 <= bH {
		goto bv
	}
	d = 134
	goto a
bt:
	dV = m.Env.PyObject_SetAttr(m, c, bF, a1)
	a = m.M
	bH = dV
	goto bu
bv:
	dW = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[94])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dX)+76))
	if bJ == 0 {
		goto bw
	}
	dY = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, c, bI, a0)
	a = m.M
	bK = dY
bx:
	if 0 <= bK {
		goto by
	}
	d = 135
	goto a
bw:
	dZ = m.Env.PyObject_SetAttr(m, c, bI, a0)
	a = m.M
	bK = dZ
	goto bx
by:
	d0 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[95])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(d1)+76))
	if bM == 0 {
		goto bz
	}
	d2 = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, c, bL, aZ)
	a = m.M
	bN = d2
bA:
	if 0 <= bN {
		goto bB
	}
	d = 136
	goto a
bz:
	d3 = m.Env.PyObject_SetAttr(m, c, bL, aZ)
	a = m.M
	bN = d3
	goto bA
bB:
	d4 = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[96])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(d5)+76))
	if bP == 0 {
		goto bC
	}
	d6 = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, c, bO, h)
	a = m.M
	bQ = d6
bD:
	if 0 <= bQ {
		goto bE
	}
	d = 137
	goto a
bC:
	d7 = m.Env.PyObject_SetAttr(m, c, bO, h)
	a = m.M
	bQ = d7
	goto bD
bE:
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
		Y = bR
		goto s
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	Y = bT
	goto s
}
func Fn10003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cX, c, aP, cY, Z, aQ, am, aR, an, aS, ao, cZ, c0, ap, aT, aq int32
	var aU, aa, c1, c2, c3, ar, c4, c5, aV, as, at, aW, c6, aX, aY, au int32
	var t, u, c7, c8, c9, da, aZ, db, i, av, aw, a0, dc, dd, K, de int32
	var a1, df, a2, dg, dh, l, di, a3, dj, a4, dk, dl, d, a5, a6, ax int32
	var a7, b, a8, j, dm, dn, ay, L, az, a9, aA, ba, bb, bc, bd, N int32
	var be, bf, aB, aC, aD, do, dp, aE, bg, bh, dq, bi, dr, ds, O, bj int32
	var ab, P, bk, bl, bm, dt, du, v, aF, bn, bo, bp, dv, dw, dx, dy int32
	var dz, dA, dB, dC, bq, br, bs, bt, bu, dD, w, n, bv, bw, bx, by int32
	var dE, dF, dG, dH, e, ac, ad, bz, bA, bB, bC, bD, dI, bE, dJ, dK int32
	var dL, dM, Q, aG, bF, bG, dN, bH, dO, dP, dQ, dR, dS, bI, dT, bJ int32
	var dU, R, dV, bK, ae, bL, bM, bN, bO, bP, bQ, bR, dW, dX, dY, dZ int32
	var q, d0, d1, S, T, bS, bT, aH, aI, bU, bV, af, r, o, ag, k int32
	var bW, bX, bY, bZ, b0, b1, d2, d3, d4, d5, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, d6, d7, x, aJ, ca, cb, cc, d8, d9, ea, eb, ec, ed, ee int32
	var ef, cd, eg, eh, y, aK, ce, cf, cg, ei, ej, ek, el, em, en, eo int32
	var ep, ch, ci, eq, cj, ck, er, z, U, cl, cm, A, s, es, et, eu int32
	var cn, co, cp, ev, ew, B, aL, cq, cr, cs, ex, ey, ez, eA, eB, eC int32
	var eD, eE, ct, cu, eF, C, V, cv, cw, cx, D, cy, E, F, G, cz int32
	var cA, aM, aN, aO, f, g, h, cB, H, p, I, J, cC, cD, cE, cF int32
	var ah, cG, cH, ai, cI, cJ, W, aj, eG, eH, eI, ak, cK, cL, al, cM int32
	var cN, cO, X, Y int32
	var eJ, eK, eL, cP, cQ, eM, eN, cR, cS, eO, eP, cT, cU, eQ, eR, cV int64
	var cW int64
	var eS, eT, eU, eV float64
	_, _ = c3, eI
	cX = m.G0
	c = cX - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	aP = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cY
	eJ = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eJ
	if l3 == 0 {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto h
	}
	if Z == 0 {
		goto y
	}
	aQ = l1 + l2<<2
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto z
	case 2:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 17841
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa + 21920
	c1 = m.G12
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, aa+104287, c)
	a = m.M
i:
	al = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if al == 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cM {
		goto n
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cN
	if cN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	cO = m.G1
	Fn9920(m, cO+17820, 179, cO+1941)
	a = m.M
	X = c
	Y = 0
j:
	m.G0 = X + 80
	return Y
h:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ak == 0 {
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cK {
		goto i
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cL
	if cL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj + 17841
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aj + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aj + 21920
	eG = m.G12
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, aj+104287, c+32)
	a = m.M
	goto h
ab:
	W = t + 2
	goto b
ac:
	W = t + 3
	goto b
k:
	db = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+76))
	av = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[99])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a0 {
		K = aw
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a0 + 1
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[99])))
	K = dd
ad:
	de = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[100])))
	df = *(*int32)(unsafe.Add(a, uint32(av)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if a2 == 0 {
		goto ae
	}
	dg = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, av, a1)
	a = m.M
	l = dg
af:
	if l != 0 {
		goto ag
	}
	f = K
	g = 189
	h = 0
a:
	cB = m.G1
	Fn9920(m, cB+17820, g, cB+1941)
	a = m.M
	H = f
	p = c
	I = 0
	J = h
A:
	if H == 0 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	if J == 0 {
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cE {
		goto p
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cF
	if cF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(p)+72))
	if ah == 0 {
		goto q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cG {
		goto q
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cH
	if cH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(p)+76))
	if ai == 0 {
		X = p
		Y = I
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cI {
		X = p
		Y = I
		goto j
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cJ
	if cJ != 0 {
		X = p
		Y = I
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	X = p
	Y = I
	goto j
B:
	aV = (2 - l2) & 3
	if aV == 0 {
		au = l2
		goto ah
	}
	as = l2
	at = c + 72 + l2<<2
	aW = aV
ai:
	c6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if c6 == 0 {
		W = as
		goto b
	}
	aX = as + 1
	aY = aW + -1
	if aY != 0 {
		as = aX
		at = at + 4
		aW = aY
		goto ai
	}
	au = aX
ah:
	if uint32(l2+1) < 3 {
		goto k
	}
	t = au
	u = c + 72 + au<<2
aj:
	c7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if c7 == 0 {
		W = t
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if c8 != 0 {
		goto ak
	}
	W = t + 1
	goto b
Y:
	ar = 0
	c4 = m.G1
	c5 = Fn9995(m, l3, aQ, c+56, ar, c+72, l2, Z, c4+17841, ar)
	a = m.M
	if c5 < ar {
		goto h
	}
	goto B
y:
	if l2 != 2 {
		goto aa
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aT {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aT + 1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aU {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aU + 1
am:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aq
	goto k
z:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aS + 1
an:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = an
	ao = 0
	cZ = m.G1
	c0 = Fn9995(m, l3, aQ, c+56, ao, c+72, l2, Z, cZ+17841, ao)
	a = m.M
	if c0 < ao {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto B
Z:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aR {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aR + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = am
	goto z
ak:
	c9 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if c9 == 0 {
		goto ab
	}
	da = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if da == 0 {
		goto ac
	}
	aZ = t + 4
	if aZ != 2 {
		t = aZ
		u = u + 16
		goto aj
	}
	goto k
ae:
	dh = m.Env.PyObject_GetAttr(m, av, a1)
	a = m.M
	l = dh
	goto af
ag:
	di = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[101])))
	dj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if a4 == 0 {
		goto ap
	}
	dk = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, l, a3)
	a = m.M
	d = dk
aq:
	if d != 0 {
		goto ar
	}
	E = K
	F = l
	G = 189
r:
	cz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cz {
		f = E
		g = G
		h = d
		goto a
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cA
	if cA != 0 {
		f = E
		g = G
		h = d
		goto a
	}
	aM = E
	aN = F
	aO = G
C:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	f = aM
	g = aO
	h = d
	goto a
ap:
	dl = m.Env.PyObject_GetAttr(m, l, a3)
	a = m.M
	d = dl
	goto aq
ar:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	ax = 190
	a7 = m.Env.PyObject_Size(m, i)
	a = m.M
	if a7 == -1 {
		f = K
		g = ax
		h = d
		goto a
	}
	b = K
	a8 = a7
as:
	j = m.Env.PyLong_FromSsize_t(m, a8+-1)
	a = m.M
	if j == 0 {
		f = b
		g = ax
		h = d
		goto a
	}
	dm = m.G5
	if b == dm {
		goto E
	}
	dn = m.G5
	if j == dn {
		goto E
	}
	ay = 0
	if b == j {
		P = ay
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if L != az {
		goto at
	}
	N = int32(uint32(L) >> 3)
au:
	if N == 0 {
		P = ay
		goto l
	}
	if N == 1 {
		goto av
	}
	be = N << 2
	bf = 8
	aB = b + be + bf
	aC = N
	aD = j + be + bf
aw:
	do = *(*int32)(unsafe.Add(a, uint32(aB)))
	dp = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = do - dp
	if uint32(aC) < 2 {
		O = aE
		goto F
	}
	bg = -4
	if aE == 0 {
		aB = aB + bg
		aC = aC + -1
		aD = aD + bg
		goto aw
	}
	O = aE
F:
	if O == 0 {
		P = ay
		goto l
	}
	if L&2 != 0 {
		goto ax
	}
	bj = O
ay:
	ab = bj
s:
	P = int32(uint32(ab) >> 31)
l:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	if P == 0 {
		goto az
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dt = m.G28
	du = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[102])))
	if bm != dt {
		goto aA
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aF&1 == 0 {
		goto aB
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		n = v
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bn + 1
	n = v
H:
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+52))
	bx = *(*int32)(unsafe.Add(a, uint32(bv)+56))
	if bx == 0 {
		goto I
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if by == 0 {
		goto I
	}
	dE = m.T0[by].(func(*base.Module, int32, int32) int32)(m, i, n)
	a = m.M
	e = dE
J:
	if e != 0 {
		goto aC
	}
	ac = n
	ad = 191
aD:
	bz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bz {
		f = b
		g = ad
		h = d
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bA
	if bA == 0 {
		aM = b
		aN = ac
		aO = ad
		goto C
	}
	f = b
	g = ad
	h = d
	goto a
aE:
	f = D
	g = ax
	h = d
	goto a
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bD = 1
	dI = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[103])))
	if e == bE {
		ae = bD
		goto t
	}
	dJ = m.G5
	if e == dJ {
		goto L
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dL = m.G27
	if dK != dL {
		goto aF
	}
	dM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dM != 1 {
		goto L
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aG = Q & 32
	bF = int32(uint32(Q)>>2) & 7
	if bF == 1 {
		goto aG
	}
	if bF != 2 {
		goto aH
	}
	if aG == 0 {
		goto aI
	}
	if Q&64 != 0 {
		goto aJ
	}
	bG = 28
aK:
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(e+bG))))
	R = dN
m:
	if R == 32 {
		ae = bD
		goto t
	}
L:
	ae = 0
t:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto M
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if ae == 0 {
		goto N
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bN + 1
aL:
	bO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+52))
	bQ = *(*int32)(unsafe.Add(a, uint32(bO)+56))
	if bQ == 0 {
		goto O
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if bR == 0 {
		goto O
	}
	dW = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, i, b)
	a = m.M
	q = dW
P:
	if q == 0 {
		goto aM
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d1 = m.G21
	if d0 == d1 {
		goto aN
	}
	af = -2147483647
	r = d
	o = 0
	ag = c + 60
u:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	k = Fn9916(m, r, ag, af)
	a = m.M
	if o == 0 {
		goto v
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto v
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto R
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	if k != 0 {
		goto aO
	}
	f = b
	g = 191
	h = d
	goto a
av:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(j)+12))
	O = dr - ds
	goto F
E:
	bh = 0
	dq = m.Env.PyObject_RichCompare(m, b, j, bh)
	a = m.M
	bi = Fn10004(m, dq)
	a = m.M
	if bh <= bi {
		P = bi
		goto l
	}
	ac = j
	ad = 190
	goto aD
at:
	a9 = 3
	aA = L & a9
	ba = az & a9
	if !(uint32(aA) <= uint32(ba)) {
		ab = -1
		goto s
	}
	if !(uint32(ba) <= uint32(aA)) {
		ab = 1
		goto s
	}
	bb = 3
	bc = int32(uint32(L) >> (uint(bb) % 32))
	bd = (bc - int32(uint32(az)>>(uint(bb)%32))) * (1 - aA)
	if bd != 0 {
		ab = bd
		goto s
	}
	N = bc
	goto au
ax:
	bj = 0 - O
	goto ay
c:
	if w != 0 {
		n = w
		goto H
	}
	f = b
	g = 191
	h = d
	goto a
aP:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bo != 0 {
		goto aQ
	}
	bu = bt
aR:
	dD = m.Env.PyLong_FromLong(m, bu+1)
	a = m.M
	w = dD
	goto c
az:
	bq = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < br {
		H = b
		p = c
		I = bq
		J = d
		goto A
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = br + 1
	H = b
	p = c
	I = bs
	J = d
	goto A
aA:
	dA = m.G29
	if bm != dA {
		goto aS
	}
	eS = *(*float64)(unsafe.Add(a, uint32(b)+8))
	dB = m.Env.PyFloat_FromDouble(m, base.F64_add(eS, float64(1)))
	a = m.M
	w = dB
	goto c
aB:
	bo = aF & 2
	bp = int32(uint32(aF) >> 3)
	if bp == 1 {
		goto aP
	}
	if bp != 2 {
		goto aT
	}
	eK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	eL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	cP = eK<<30 | eL
	if bo != 0 {
		goto aU
	}
	cQ = cP
aV:
	dv = m.Env.PyLong_FromLongLong(m, cQ+1)
	a = m.M
	w = dv
	goto c
aT:
	dw = m.G28
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+48))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, b, v)
	a = m.M
	w = dz
	goto c
aU:
	cQ = 0 - cP
	goto aV
aS:
	dC = m.Env.PyNumber_Add(m, b, v)
	a = m.M
	w = dC
	goto c
aQ:
	bu = 0 - bt
	goto aR
I:
	if bw == 0 {
		goto aW
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if dF != 0 {
		dG = Fn10005(m, i, n)
		a = m.M
		e = dG
		goto J
	}
aW:
	dH = Fn10006(m, i, n)
	a = m.M
	e = dH
	goto J
aF:
	dV = m.Env.PyObject_RichCompare(m, e, bE, int32(2))
	a = m.M
	bK = Fn10004(m, dV)
	a = m.M
	if 0 <= bK {
		ae = bK
		goto t
	}
	E = b
	F = e
	G = 191
	goto r
aH:
	if aG == 0 {
		goto aX
	}
	if Q&64 != 0 {
		goto aY
	}
	bI = 28
aZ:
	bJ = e + bI
a0:
	dU = *(*int32)(unsafe.Add(a, uint32(bJ)))
	R = dU
	goto m
aI:
	dR = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	R = dS
	goto m
aG:
	if aG == 0 {
		goto a1
	}
	if Q&64 != 0 {
		goto a2
	}
	bH = 28
a3:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(e+bH))))
	R = dO
	goto m
aJ:
	bG = 20
	goto aK
a1:
	dP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	R = dQ
	goto m
a2:
	bH = 20
	goto a3
aX:
	dT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bJ = dT
	goto a0
aY:
	bI = 20
	goto aZ
d:
	cy = m.Env.PyObject_Size(m, i)
	a = m.M
	if cy != -1 {
		b = D
		a8 = cy
		goto as
	}
	goto aE
S:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	D = cx
	goto d
w:
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[104])))
	eu = m.Env.PyObject_SetItem(m, i, s, et)
	a = m.M
	if 0 <= eu {
		goto a4
	}
	E = b
	F = s
	G = 192
	goto r
e:
	if A != 0 {
		s = A
		goto w
	}
	f = b
	g = 192
	h = d
	goto a
x:
	cl = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cl {
		D = U
		goto d
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cm
	if cm == 0 {
		cx = U
		goto S
	}
	D = U
	goto d
f:
	if z != 0 {
		U = z
		goto x
	}
	f = b
	g = 195
	h = d
	goto a
a5:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cf != 0 {
		goto a6
	}
	ck = cj
a7:
	er = m.Env.PyLong_FromLong(m, ck+1)
	a = m.M
	z = er
	goto f
a8:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cb != 0 {
		goto a9
	}
	ci = ch
ba:
	eq = m.Env.PyLong_FromLong(m, ci+1)
	a = m.M
	A = eq
	goto e
N:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eg = m.G28
	eh = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[102])))
	if cd != eg {
		goto bb
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aK&1 == 0 {
		goto bc
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		U = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ce + 1
	U = y
	goto x
O:
	if bP == 0 {
		goto bd
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if dX != 0 {
		dY = Fn10005(m, i, b)
		a = m.M
		q = dY
		goto P
	}
bd:
	dZ = Fn10006(m, i, b)
	a = m.M
	q = dZ
	goto P
T:
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	if b6 == 0 {
		goto N
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d6 = m.G28
	d7 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[102])))
	if b9 != d6 {
		goto be
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aJ&1 == 0 {
		goto bf
	}
	ca = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ca {
		s = x
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ca + 1
	s = x
	goto w
aM:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b3 <= 1073741823 {
		goto bg
	}
	f = b
	g = 191
	h = d
	goto a
aN:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bS {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bS + 1
bh:
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bT {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bT + 1
bi:
	aH = 2
	aI = c + 56
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		af = aH
		r = S
		o = T
		ag = aI
		goto u
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		af = aH
		r = S
		o = T
		ag = aI
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	af = aH
	r = S
	o = T
	ag = aI
	goto u
aO:
	d2 = m.G9
	if k == d2 {
		goto V
	}
	d3 = m.G10
	if k == d3 {
		goto V
	}
	d4 = m.G5
	if k != d4 {
		goto bj
	}
V:
	d5 = m.G9
	b6 = base.B2i32(k == d5)
	goto T
bj:
	b2 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= b2 {
		b6 = b2
		goto T
	}
	E = b
	F = k
	G = 191
	goto r
bg:
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	b5 = 191
	if b4 != 0 {
		f = b
		g = b5
		h = d
		goto a
	}
	aM = b
	aN = d
	aO = b5
	goto C
be:
	ed = m.G29
	if b9 != ed {
		goto bk
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ee = m.Env.PyFloat_FromDouble(m, base.F64_add(eT, float64(1)))
	a = m.M
	A = ee
	goto e
bf:
	cb = aJ & 2
	cc = int32(uint32(aJ) >> 3)
	if cc == 1 {
		goto a8
	}
	if cc != 2 {
		goto bl
	}
	eM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	eN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	cR = eM<<30 | eN
	if cb != 0 {
		goto bm
	}
	cS = cR
bn:
	d8 = m.Env.PyLong_FromLongLong(m, cS+1)
	a = m.M
	A = d8
	goto e
bl:
	d9 = m.G28
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+48))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, b, x)
	a = m.M
	A = ec
	goto e
bm:
	cS = 0 - cR
	goto bn
bk:
	ef = m.Env.PyNumber_Add(m, b, x)
	a = m.M
	A = ef
	goto e
bb:
	en = m.G29
	if cd != en {
		goto bo
	}
	eU = *(*float64)(unsafe.Add(a, uint32(b)+8))
	eo = m.Env.PyFloat_FromDouble(m, base.F64_add(eU, float64(1)))
	a = m.M
	z = eo
	goto f
bc:
	cf = aK & 2
	cg = int32(uint32(aK) >> 3)
	if cg == 1 {
		goto a5
	}
	if cg != 2 {
		goto bp
	}
	eO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	eP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	cT = eO<<30 | eP
	if cf != 0 {
		goto bq
	}
	cU = cT
br:
	ei = m.Env.PyLong_FromLongLong(m, cU+1)
	a = m.M
	z = ei
	goto f
bp:
	ej = m.G28
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+48))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.T0[el].(func(*base.Module, int32, int32) int32)(m, b, y)
	a = m.M
	z = em
	goto f
bq:
	cU = 0 - cT
	goto br
bo:
	ep = m.Env.PyNumber_InPlaceAdd(m, b, y)
	a = m.M
	z = ep
	goto f
a9:
	ci = 0 - ch
	goto ba
a6:
	ck = 0 - cj
	goto a7
a4:
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto W
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ev = m.G28
	ew = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[105])))
	if cp != ev {
		goto bs
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL&1 == 0 {
		goto bt
	}
	cq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cq {
		V = B
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cq + 1
	V = B
X:
	cv = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cv {
		D = V
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cw
	if cw != 0 {
		D = V
		goto d
	}
	cx = V
	goto S
g:
	if C != 0 {
		V = C
		goto X
	}
	f = b
	g = 193
	h = d
	goto a
bu:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cr != 0 {
		goto bv
	}
	cu = ct
bw:
	eF = m.Env.PyLong_FromLong(m, cu+2)
	a = m.M
	C = eF
	goto g
bs:
	eC = m.G29
	if cp != eC {
		goto bx
	}
	eV = *(*float64)(unsafe.Add(a, uint32(b)+8))
	eD = m.Env.PyFloat_FromDouble(m, base.F64_add(eV, float64(2)))
	a = m.M
	C = eD
	goto g
bt:
	cr = aL & 2
	cs = int32(uint32(aL) >> 3)
	if cs == 1 {
		goto bu
	}
	if cs != 2 {
		goto by
	}
	eQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	eR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	cV = eQ<<30 | eR
	if cr != 0 {
		goto bz
	}
	cW = cV
bA:
	ex = m.Env.PyLong_FromLongLong(m, cW+2)
	a = m.M
	C = ex
	goto g
by:
	ey = m.G28
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+48))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, b, B)
	a = m.M
	C = eB
	goto g
bz:
	cW = 0 - cV
	goto bA
bx:
	eE = m.Env.PyNumber_InPlaceAdd(m, b, B)
	a = m.M
	C = eE
	goto g
bv:
	cu = 0 - ct
	goto bw
}
func Fn10340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, c4, b, aK, c5, al, c6, F, aL, aM, c7, c8, c9, am, G, da int32
	var aN, aO, s, db, aP, aQ, aR, c, aS, dc, aT, aU, t, an, aV, aW int32
	var ao, dd, o, ap, de, Q, aq, aX, aY, aZ, a0, H, a1, a2, a3, a4 int32
	var R, S, a5, a6, a7, a8, a9, ba, ar, bb, bc, bd, I, df, as, u int32
	var dg, be, at, bf, au, bg, dh, T, d, e, bh, di, av, dj, J, bi int32
	var bj, dk, dl, dm, bk, l, dn, bl, do, bm, dp, dq, i, bn, bo, dr int32
	var ds, x, K, bp, bq, aw, ax, br, bs, p, v, U, V, bt, f, bu int32
	var bv, bw, bx, W, dt, du, dv, ay, by, bz, az, dw, aA, L, bA, bB int32
	var bC, dx, aB, dy, N, bD, bE, dz, dA, dB, bF, n, dC, bG, dD, bH int32
	var dE, dF, j, bI, bJ, dG, dH, y, O, bK, bL, aC, aD, bM, bN, q int32
	var w, X, Y, bO, g, bP, bQ, bR, bS, Z, dI, dJ, dK, aE, bT, bU int32
	var aF, dL, aG, P, bV, aa, bW, bX, bY, bZ, b0, ab, aH, b1, b2, b3 int32
	var b4, b5, b6, dM, b7, dN, b8, dO, dP, dQ, b9, dR, dS, dT, dU, z int32
	var ca, cb, cc, cd, dV, dW, ce, cf, dX, dY, k, ac, cg, ch, r, ci int32
	var ad, cj, ck, cl, ae, cm, cn, co, cp, cq, cr, A, B, C, D, dZ int32
	var cs, d0, d1, d2, ct, d3, d4, d5, d6, h, cu, cv, cw, cx, d7, d8 int32
	var d9, ea, eb, aI, cy, cz, ec, aJ, cA, cB, cC, cD, cE, cF, cG, af int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, ag, cR, cS, cT, cU, cV int32
	var cW, ah, cX, cY, ai, cZ, c0, aj, c1, c2, c3, E int32
	ak = 0
	c4 = m.G0
	b = c4 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	aK = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[106])))
	al = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[107])))
	c6 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c5, al, c6)
	a = m.M
	if F == ak {
		goto ae
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aL + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	G = F
ag:
	da = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[108])))
	s = m.Env.X_PyType_Lookup(m, aN, aO)
	a = m.M
	if s == 0 {
		goto ah
	}
	db = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(db)+136))
	if aP != 0 {
		goto ai
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		c = s
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ + 1
	c = s
D:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aS
	dc = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[109])))
	t = m.Env.X_PyType_Lookup(m, aT, aU)
	a = m.M
	if t == aS {
		goto aj
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(an)+136))
	if aV != 0 {
		goto ak
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		o = t
		ap = an
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aW + 1
	o = t
	ap = an
E:
	de = m.G21
	if ap == de {
		goto al
	}
	H = o
	a1 = 0
	a2 = b + 12
	a3 = -2147483648
am:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	R = Fn10092(m, H, a2, a3)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if S == a4 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a5 {
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a6
	if a6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	if R == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bb {
		goto H
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bc
	if bc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
H:
	bd = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(I)+92))
	as = df
an:
	u = *(*int32)(unsafe.Add(a, uint32(as)))
	if u == 0 {
		goto ao
	}
	dg = m.G5
	if u != dg {
		goto ap
	}
ao:
	be = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if be != 0 {
		as = be
		goto an
	}
	at = 0
	T = at
	d = at
	e = at
aq:
	bh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[106])))
	av = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[110])))
	dj = *(*int32)(unsafe.Add(a, uint32(av)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, di, av, dj)
	a = m.M
	if J == 0 {
		goto ar
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		l = J
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bi + 1
	l = J
I:
	dn = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[111])))
	do = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bm == 0 {
		goto as
	}
	dp = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, l, bl)
	a = m.M
	i = dp
at:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		k = l
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	dr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ds = m.G21
	if dr == ds {
		goto au
	}
	p = 0
	v = i
	U = bd
	V = -2147483648
i:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	f = Fn10092(m, v, U, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if p == bt {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto K
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	if f == W {
		k = W
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	du = m.G32
	if dt != du {
		goto L
	}
	dv = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, f)
	a = m.M
	if dv == 0 {
		goto L
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		bz = ay
		goto av
	}
	by = ay + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	bz = by
av:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	aA = bz
	L = f
aw:
	if 1073741823 < aA {
		goto M
	}
	bA = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bB
	bC = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[106])))
	aB = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[112])))
	dy = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dx, aB, dy)
	a = m.M
	if N == bB {
		goto ax
	}
	bD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bD {
		n = N
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bD + 1
	n = N
N:
	dC = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[111])))
	dD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bH == 0 {
		goto ay
	}
	dE = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, n, bG)
	a = m.M
	j = dE
az:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		k = n
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	dG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dH = m.G21
	if dG == dH {
		goto aA
	}
	q = 0
	w = j
	X = bd
	Y = -2147483648
k:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	g = Fn10092(m, w, X, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if q == bO {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	if g == Z {
		k = Z
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dJ = m.G32
	if dI != dJ {
		goto Q
	}
	dK = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, g)
	a = m.M
	if dK == 0 {
		goto Q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		bU = aE
		goto aB
	}
	bT = aE + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bT
	bU = bT
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	aG = bU
	P = g
aC:
	if 1073741823 < aG {
		goto R
	}
	bV = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	aa = m.Env.PyNumber_Add(m, L, P)
	a = m.M
	if aa != 0 {
		goto aD
	}
	r = 0
e:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ci
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ad == ci {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cl
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ae == cl {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cm {
		goto n
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cn
	if cn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = co
	if r == co {
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto o
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	cr = m.G1
	Fn10080(m, cr+51726, 1666, cr+2360)
	a = m.M
	Fn10081(m, I, b+28, b+20, b+24)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	D = m.Env.PyTuple_FromArray(m, b+8, int32(3))
	a = m.M
	if D == 0 {
		goto p
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(dZ)+64))
	if cs != 0 {
		goto aE
	}
	d0 = m.Env.PyObject_Call(m, c, D, int32(0))
	a = m.M
	h = d0
S:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto T
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cw {
		goto U
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cx
	if cx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
U:
	if h == 0 {
		goto p
	}
	d7 = m.G9
	if h == d7 {
		goto V
	}
	d8 = m.G10
	if h == d8 {
		goto V
	}
	d9 = m.G5
	if h != d9 {
		goto aF
	}
V:
	ea = m.G9
	aI = base.B2i32(h == ea)
aG:
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		goto W
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	if cz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	if aI < 0 {
		goto p
	}
	if aI != 0 {
		goto aH
	}
	ec = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10170(m, ec, A, B, C)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aJ
p:
	cQ = *(*int32)(unsafe.Add(a, uint32(I)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = T
	if ag == 0 {
		goto q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cR {
		goto q
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cS
	if cS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto r
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if e == 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cV {
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cW
	if cW != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah == 0 {
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cX {
		goto c
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cY
	if cY != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ai == 0 {
		goto s
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cZ {
		goto s
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c0
	if c0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aj == 0 {
		goto t
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c1 {
		goto t
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c2
	if c2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	c3 = m.G1
	Fn10080(m, c3+51726, 1665, c3+2360)
	a = m.M
	E = 0
d:
	m.G0 = b + 32
	return E
ae:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto aI
	}
	c7 = m.G16
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, aM, c8)
	a = m.M
	if c9 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	am = Fn10099(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	if am == 0 {
		goto c
	}
	G = am
	goto ag
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ac == 0 {
		r = k
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cg {
		r = k
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ch
	if ch != 0 {
		r = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	r = k
	goto e
f:
	k = 0
	goto b
ah:
	dX = m.G4
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	m.Env.PyErr_SetObject(m, dY, aO)
	a = m.M
	goto a
ai:
	aR = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, s, G, aN)
	a = m.M
	if aR == 0 {
		goto a
	}
	c = aR
	goto D
h:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
aj:
	dV = m.G4
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	m.Env.PyErr_SetObject(m, dW, aU)
	a = m.M
	goto h
ak:
	ao = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, t, G, aT)
	a = m.M
	if ao == 0 {
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	o = ao
	ap = dd
	goto E
al:
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aX {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aX + 1
aJ:
	aY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aY + 1
aK:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto X
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	H = aq
	a1 = Q
	a2 = b + 8
	a3 = 1
	goto am
ap:
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bf {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bf + 1
aL:
	au = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bg {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bg + 1
aM:
	dh = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	T = u
	d = au
	e = dh
	goto aq
ar:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto aN
	}
	dk = m.G16
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, bj, dl)
	a = m.M
	if dm == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bk = Fn10099(m, av)
	a = m.M
	if bk == 0 {
		goto f
	}
	l = bk
	goto I
as:
	dq = m.Env.PyObject_GetAttr(m, l, bl)
	a = m.M
	i = dq
	goto at
au:
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bp + 1
aO:
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bq + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	aw = 1
	ax = b + 8
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		p = K
		v = x
		U = ax
		V = aw
		goto i
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		p = K
		v = x
		U = ax
		V = aw
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = K
	v = x
	U = ax
	V = aw
	goto i
L:
	az = m.Env.PySequence_List(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	if az == 0 {
		k = W
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = dw
	L = az
	goto aw
ax:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aQ
	}
	dz = m.G16
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, bE, dA)
	a = m.M
	if dB == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bF = Fn10099(m, aB)
	a = m.M
	if bF == 0 {
		goto f
	}
	n = bF
	goto N
ay:
	dF = m.Env.PyObject_GetAttr(m, n, bG)
	a = m.M
	j = dF
	goto az
aA:
	y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bK {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bK + 1
aR:
	bL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bL {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bL + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	aC = 1
	aD = b + 8
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		q = O
		w = y
		X = aD
		Y = aC
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	if bN != 0 {
		q = O
		w = y
		X = aD
		Y = aC
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = O
	w = y
	X = aD
	Y = aC
	goto k
Q:
	aF = m.Env.PySequence_List(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	if aF == 0 {
		k = Z
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = dL
	P = aF
	goto aC
aD:
	bW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bW {
		goto Y
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bX
	if bX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		goto Z
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ
	if bZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = T
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH
	if ab == aH {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
u:
	if d == 0 {
		goto v
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto v
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	dM = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[113])))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(dN)+64))
	if b8 != 0 {
		goto aT
	}
	dO = m.Env.PyObject_Call(m, c, b7, int32(0))
	a = m.M
	z = dO
aa:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto ab
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if z == 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cc {
		E = aa
		goto d
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cd
	if cd != 0 {
		E = aa
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	E = aa
	goto d
aT:
	dP = m.G1
	dQ = m.Env.Py_EnterRecursiveCall(m, dP+11065)
	a = m.M
	if dQ != 0 {
		goto ac
	}
	b9 = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, c, b7, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b9 != 0 {
		z = b9
		goto aa
	}
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR != 0 {
		goto ac
	}
	dS = m.G1
	dT = m.G19
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	m.Env.PyErr_SetString(m, dU, dS+43629)
	a = m.M
ac:
	z = 0
	goto aa
aE:
	d1 = m.G1
	d2 = m.Env.Py_EnterRecursiveCall(m, d1+11065)
	a = m.M
	if d2 != 0 {
		goto ad
	}
	ct = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, c, D, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ct != 0 {
		h = ct
		goto S
	}
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 != 0 {
		goto ad
	}
	d4 = m.G1
	d5 = m.G19
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	m.Env.PyErr_SetString(m, d6, d4+43629)
	a = m.M
ad:
	h = 0
	goto S
aF:
	eb = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aI = eb
	goto aG
aH:
	if A == 0 {
		goto x
	}
	cA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cA {
		goto x
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cB
	if cB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if B == 0 {
		goto y
	}
	cC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cC {
		goto y
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cD
	if cD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if C == 0 {
		goto z
	}
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cE {
		goto z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cF
	if cF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	cG = *(*int32)(unsafe.Add(a, uint32(I)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = T
	if af == 0 {
		goto A
	}
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cH {
		goto A
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cI
	if cI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
A:
	if d == 0 {
		goto B
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cJ {
		goto B
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cK
	if cK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cL {
		goto C
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	if cM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	cN = m.G5
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < cO {
		E = cN
		goto d
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO + 1
	E = cP
	goto d
}
func Fn10973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, dx, b, dy, aF, aG, a5, aH, dz, dA, t, ag, dB, dC, dD, ah int32
	var a6, y, a7, dE, aI, dF, N, a8, dG, ai, dH, dI, dJ, a9, ba, bb int32
	var bc, dK, dL, dM, aJ, dN, aK, O, bd, dO, dP, be, dQ, aL, dR, P int32
	var bf, bg, dS, dT, dU, bh, o, dV, bi, dW, bj, dX, dY, k, bk, bl int32
	var bm, dZ, aM, d0, Q, bn, bo, d1, d2, d3, bp, p, d4, bq, d5, br int32
	var d6, d7, z, bs, bt, d8, d9, aN, aO, bu, bv, bw, bx, by, A, R int32
	var bz, ea, eb, B, bA, bB, bC, bD, bE, bF, bG, bH, ec, ed, ee, bI int32
	var bJ, bK, bL, ef, aP, eg, S, bM, bN, eh, ei, ej, bO, q, ek, bP int32
	var el, bQ, em, en, r, bR, bS, eo, ep, aQ, aR, bT, bU, bV, bW, bX int32
	var C, T, bY, c, bZ, b0, b1, b2, b3, b4, eq, er, es, et, b5, b6 int32
	var aj, b7, b8, b9, ca, ak, cb, cc, aS, eu, ev, e, cd, ce, cf, ew int32
	var ex, cg, ch, al, ci, ey, cj, aT, ck, cl, U, ez, eA, eB, eC, cm int32
	var cn, co, eD, eE, eF, am, cp, aU, cq, cr, aV, cs, V, W, ct, cu int32
	var n, cv, cw, cx, eG, aW, s, X, eH, eI, cy, cz, cA, cB, cC, l int32
	var d, eJ, eK, eL, eM, cD, an, eN, cE, eO, eP, cF, cG, cH, aX, f int32
	var eQ, cI, eR, eS, eT, eU, Y, aY, cJ, cK, eV, cL, eW, eX, eY, eZ int32
	var e0, cM, e1, cN, e2, Z, cO, e3, cP, D, E, F, G, H, cQ, cR int32
	var ao, cS, cT, e4, e5, cU, cV, cW, u, ap, cX, cY, cZ, c0, c1, e6 int32
	var c2, c3, e7, e8, e9, aZ, aq, ar, c4, c5, c6, c7, c8, c9, da, db int32
	var I, J, K, L, dc, as, at, au, av, dd, de, aa, ab, ac, aw, ax int32
	var ay, df, dg, az, dh, di, dj, dk, dl, ad, ae, dm, g, h, i, j int32
	var dn, a0, a1, a2, a3, aA, aB, aC, aD, do, dp, v, w, x, dq, dr int32
	var ds, dt, aE, du, dv, dw, af int32
	var fa int64
	_, _, _, _, _ = dD, dJ, eC, eF, e9
	a4 = 0
	dx = m.G0
	b = dx - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	dy = m.G1
	fa = *(*int64)(unsafe.Add(a, uint32(dy)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fa
	if l3 == a4 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto b
	}
	if aF == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai + 5151
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai + 104833
	dH = m.G12
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, ai+104287, b+48)
	a = m.M
b:
	dw = m.G1
	Fn10711(m, dw+5138, 1265, dw+2414)
	a = m.M
	af = 0
f:
	m.G0 = b + 128
	return af
g:
	if w == 0 {
		goto m
	}
	dq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dq {
		goto m
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dr
	if dr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if x == 0 {
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ds {
		goto n
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dt
	if dt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aE == 0 {
		af = v
		goto f
	}
	du = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < du {
		af = v
		goto f
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dv
	if dv != 0 {
		af = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	af = v
	goto f
w:
	do = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < do {
		v = aB
		w = aC
		x = aD
		goto g
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dp
	if dp != 0 {
		v = aB
		w = aC
		x = aD
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	v = aB
	w = aC
	x = aD
	goto g
x:
	if a0 == 0 {
		v = a1
		w = a2
		x = a3
		goto g
	}
	aA = a0
	aB = a1
	aC = a2
	aD = a3
	goto w
a:
	dn = m.G1
	Fn10711(m, dn+5138, j, dn+2414)
	a = m.M
	a0 = g
	a1 = 0
	a2 = h
	a3 = i
	goto x
d:
	dm = 0
	g = ad
	h = dm
	i = dm
	j = ae
	goto a
y:
	ad = 0
	ae = 1268
	goto d
o:
	ad = 0
	ae = 1269
	goto d
z:
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	g = dh
	h = dj
	i = dk
	j = dl
	goto a
A:
	df = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < df {
		ad = aw
		ae = ay
		goto d
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dg
	az = 0
	if dg != 0 {
		g = aw
		h = az
		i = az
		j = ay
		goto a
	}
	dh = aw
	di = ax
	dj = az
	dk = az
	dl = ay
	goto z
h:
	if ac == 0 {
		ad = aa
		ae = ab
		goto d
	}
	aw = aa
	ax = ac
	ay = ab
	goto A
B:
	dd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dd {
		aa = as
		ab = au
		ac = av
		goto h
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = de
	if de != 0 {
		aa = as
		ab = au
		ac = av
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	aa = as
	ab = au
	ac = av
	goto h
C:
	dc = 0
	as = dc
	at = k
	au = 1269
	av = dc
	goto B
D:
	ad = 0
	ae = 1271
	goto d
e:
	if J == 0 {
		aa = I
		ab = K
		ac = L
		goto h
	}
	as = I
	at = J
	au = K
	av = L
	goto B
E:
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	I = c7
	J = c9
	K = da
	L = db
	goto e
al:
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c5
	c6 = 1273
	if c5 != 0 {
		I = c
		J = aq
		K = c6
		L = ar
		goto e
	}
	c7 = c
	c8 = s
	c9 = aq
	da = c6
	db = ar
	goto E
am:
	g = c
	h = 0
	i = aZ
	j = 1273
	goto a
F:
	c4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if c4 <= 1073741823 {
		goto al
	}
	I = c
	J = aq
	K = 1273
	L = ar
	goto e
G:
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c0 {
		goto H
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c1
	if c1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	e6 = Fn10874(m)
	a = m.M
	if e6 != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cZ
	c2 = m.G1
	if s != 0 {
		goto ao
	}
	c3 = 21920
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c2 + c3
	e7 = m.G22
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, c2+45284, b+32)
	a = m.M
an:
	aZ = 0
	if s == aZ {
		goto am
	}
	aq = aZ
	ar = 0
	goto F
p:
	ap = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ap != 0 {
		goto aq
	}
	g = c
	h = l
	i = u
	j = 1276
	goto a
i:
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cS {
		goto I
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cT
	if cT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if ao == 0 {
		u = d
		goto p
	}
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[117])))
	cU = m.Env.PyNumber_Add(m, e5, d)
	a = m.M
	if cU != 0 {
		goto ar
	}
	g = c
	h = l
	i = d
	j = 1275
	goto a
j:
	cQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cQ {
		g = D
		h = F
		i = G
		j = H
		goto a
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cR
	if cR == 0 {
		dh = D
		di = E
		dj = F
		dk = G
		dl = H
		goto z
	}
	g = D
	h = F
	i = G
	j = H
	goto a
J:
	if cb == 0 {
		goto as
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
at:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	e = m.Env.PyObject_VectorcallMethod(m, ev, b+112, int32(-2147483647), aS)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto K
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if e != 0 {
		goto au
	}
	g = c
	h = aS
	i = 0
	j = 1273
	goto a
L:
	b7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if b7 <= 1073741823 {
		goto av
	}
	b8 = 0
	I = b8
	J = k
	K = 1269
	L = b8
	goto e
c:
	bL = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[115])))
	aP = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[116])))
	eg = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aP, eg)
	a = m.M
	if S == 0 {
		goto aw
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		q = S
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bM + 1
	q = S
M:
	ek = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[119])))
	el = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if bQ == 0 {
		goto ax
	}
	em = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, q, bP)
	a = m.M
	r = em
ay:
	if r != 0 {
		goto az
	}
	aw = 0
	ax = q
	ay = 1271
	goto A
q:
	be = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[115])))
	aL = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[120])))
	dR = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aL, dR)
	a = m.M
	if P == 0 {
		goto aA
	}
	bf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bf {
		o = P
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bf + 1
	o = P
N:
	dV = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[121])))
	dW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bj == 0 {
		goto aB
	}
	dX = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, o, bi)
	a = m.M
	k = dX
aC:
	if k == 0 {
		aj = o
		goto L
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		goto O
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	bm = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[115])))
	aM = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[120])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aM, d0)
	a = m.M
	if Q == 0 {
		goto aD
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bn {
		p = Q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bn + 1
	p = Q
P:
	d4 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[122])))
	d5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	br = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if br == 0 {
		goto aE
	}
	d6 = m.T0[br].(func(*base.Module, int32, int32) int32)(m, p, bq)
	a = m.M
	z = d6
aF:
	if z == 0 {
		aj = p
		goto L
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto Q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	d8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d9 = m.G21
	if d8 == d9 {
		goto aG
	}
	by = b + 116
	A = 0
	R = k
	bz = -2147483646
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eb
	B = Fn10701(m, R, by, bz)
	a = m.M
	if A == 0 {
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bA {
		goto r
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bB
	if bB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bC {
		goto R
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bD
	if bD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto S
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
S:
	if B == 0 {
		goto o
	}
	bG = 0
	bH = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[115])))
	ed = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[116])))
	ee = m.Env.PyDict_SetItem(m, ec, ed, B)
	a = m.M
	if bG <= ee {
		goto aI
	}
	bI = 0
	D = bG
	E = B
	F = bI
	G = bI
	H = 1269
	goto j
T:
	if 1073741823 < aK {
		goto U
	}
	bd = aK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bd
	if bd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	dO = m.G5
	if O == dO {
		goto q
	}
	goto c
aJ:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aK
	}
	dK = m.G16
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bc, dL)
	a = m.M
	if dM == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aJ = Fn10718(m, aI)
	a = m.M
	if aJ == 0 {
		goto y
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = dN
	O = aJ
	goto T
aL:
	bb = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = bb
	aK = bb
	O = N
	goto T
aM:
	if t == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
s:
	a7 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[115])))
	aI = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[116])))
	dF = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aI, dF)
	a = m.M
	if N == 0 {
		goto aJ
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a8 < 1073741824 {
		goto aL
	}
	dG = m.G5
	if N == dG {
		goto q
	}
	goto c
u:
	if l2 != 1 {
		goto ak
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a6 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a6 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	y = ah
	goto s
v:
	aH = 0
	dz = m.G1
	dA = Fn10842(m, l3, l1+l2<<2, b+112, aH, b+108, l2, aF, dz+5151, aH)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dA < aH {
		goto aM
	}
	if l2 != 0 {
		y = t
		goto s
	}
	if t != 0 {
		y = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag + 5151
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag + 104833
	dB = m.G12
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, ag+104287, b+80)
	a = m.M
	goto b
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < a5 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = a5 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	goto v
U:
	dP = m.G5
	if O != dP {
		goto c
	}
	goto q
aA:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aP
	}
	dS = m.G16
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bg, dT)
	a = m.M
	if dU == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bh = Fn10718(m, aL)
	a = m.M
	if bh == 0 {
		goto o
	}
	o = bh
	goto N
aB:
	dY = m.Env.PyObject_GetAttr(m, o, bi)
	a = m.M
	k = dY
	goto aC
aD:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto aQ
	}
	d1 = m.G16
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bo, d2)
	a = m.M
	if d3 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bp = Fn10718(m, aM)
	a = m.M
	if bp == 0 {
		goto C
	}
	p = bp
	goto P
aE:
	d7 = m.Env.PyObject_GetAttr(m, p, bq)
	a = m.M
	z = d7
	goto aF
aG:
	aN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bu {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bu + 1
aR:
	bv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bv {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bv + 1
aS:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto V
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	by = b + 112
	A = aO
	R = aN
	bz = 3
	goto aH
aI:
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bK
	if bK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
aw:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aT
	}
	eh = m.G16
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bN, ei)
	a = m.M
	if ej == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bO = Fn10718(m, aP)
	a = m.M
	if bO == 0 {
		goto D
	}
	q = bO
	goto M
ax:
	en = m.Env.PyObject_GetAttr(m, q, bP)
	a = m.M
	r = en
	goto ay
az:
	bR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bR {
		goto W
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	eo = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ep = m.G21
	if eo == ep {
		goto aU
	}
	bX = b + 116
	C = 0
	T = r
	bY = -2147483647
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	c = Fn10701(m, T, bX, bY)
	a = m.M
	if C == 0 {
		goto t
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bZ {
		goto t
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b0
	if b0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b1 {
		goto X
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b2
	if b2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
X:
	b3 = 0
	if c != 0 {
		goto aW
	}
	b4 = 0
	g = b4
	h = b3
	i = b4
	j = 1271
	goto a
aU:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bT {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bT + 1
aX:
	bU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bU {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bU + 1
aY:
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bV {
		goto Y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bW
	if bW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	bX = b + 112
	C = aR
	T = aQ
	bY = 2
	goto aV
aW:
	eq = m.G9
	if c == eq {
		goto Z
	}
	er = m.G10
	if c == er {
		goto Z
	}
	es = m.G5
	if c != es {
		goto aZ
	}
Z:
	et = m.G9
	cb = base.B2i32(c == et)
	goto J
aZ:
	b5 = 0
	b6 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if b5 <= b6 {
		cb = b6
		goto J
	}
	g = c
	h = 0
	i = b5
	j = 1272
	goto a
av:
	b9 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b9
	ca = 1269
	ak = 0
	if b9 != 0 {
		I = ak
		J = k
		K = ca
		L = ak
		goto e
	}
	c7 = ak
	c8 = aj
	c9 = k
	da = ca
	db = ak
	goto E
aa:
	if cH == 0 {
		u = d
		goto p
	}
	aX = 0
	f = Fn10866(m, d, aX, aX)
	a = m.M
	if f != 0 {
		goto a0
	}
	g = c
	h = l
	i = d
	j = 1274
	goto a
as:
	an = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if an != 0 {
		goto a1
	}
	g = c
	h = b3
	i = 0
	j = 1277
	goto a
au:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ew = m.G31
	if cf == ew {
		goto a2
	}
	ex = m.G32
	if cf != ex {
		goto a3
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cg != 2 {
		U = cg
		goto ab
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ci {
		cj = ch
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ci + 1
	ey = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cj = ey
a4:
	aT = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(aT)))
	if ck <= 1073741823 {
		cr = al
		aV = aT
		cs = ck
		goto ac
	}
	V = al
	W = aT
ad:
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		l = V
		d = W
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu == 0 {
		cA = e
		cB = V
		cC = W
		goto ae
	}
	l = V
	d = W
k:
	eJ = m.G9
	if d == eJ {
		goto af
	}
	eK = m.G10
	if d == eK {
		goto af
	}
	eL = m.G5
	if d != eL {
		goto a5
	}
af:
	eM = m.G9
	cH = base.B2i32(d == eM)
	goto aa
ae:
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	l = cB
	d = cC
	goto k
a6:
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		goto ag
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cx
	if cx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	eG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(eG)+112))
	s = m.T0[aW].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if s != 0 {
		goto a7
	}
	cZ = 0
	goto G
ah:
	cv = 0
	D = c
	E = e
	F = cv
	G = cv
	H = 1273
	goto j
a3:
	n = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if n != 0 {
		goto a6
	}
	goto ah
ac:
	*(*int32)(unsafe.Add(a, uint32(aV))) = cs + 1
	V = cr
	W = aV
	goto ad
a8:
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cp {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cp + 1
a9:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741824 <= cq {
		V = am
		W = aU
		goto ad
	}
	cr = am
	aV = aU
	cs = cq
	goto ac
ab:
	if U < 3 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ez = m.G1
	eA = m.G22
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, ez+104371, b)
	a = m.M
	goto ah
a2:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cl == 2 {
		goto a8
	}
	U = cl
	goto ab
ba:
	cm = 0
	if U < cm {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	cn = m.G1
	if U == 1 {
		goto bc
	}
	co = 21920
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cn + co
	eD = m.G22
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, cn+45284, b+16)
	a = m.M
bb:
	D = c
	E = e
	F = cm
	G = 0
	H = 1273
	goto j
bc:
	co = 104833
	goto bd
a7:
	X = m.T0[aW].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if X == 0 {
		cZ = 1
		goto G
	}
	eH = m.T0[aW].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	eI = Fn10872(m, eH, 2)
	a = m.M
	if eI < 0 {
		aq = X
		ar = n
		goto F
	}
	cy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cy {
		l = s
		d = X
		goto k
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cz
	if cz != 0 {
		l = s
		d = X
		goto k
	}
	cA = n
	cB = s
	cC = X
	goto ae
a5:
	cD = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cD {
		cH = cD
		goto aa
	}
	g = c
	h = l
	i = d
	j = 1274
	goto a
a1:
	eN = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < cE {
		goto be
	}
	eO = m.G5
	*(*int32)(unsafe.Add(a, uint32(eO))) = cE + 1
be:
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = eP
	cF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cF {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cF + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = y
	cG = 0
	a0 = c
	a1 = an
	a2 = cG
	a3 = cG
	goto x
a0:
	eQ = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[117])))
	if f == cI {
		ao = aX
		goto i
	}
	eR = m.G5
	if f == eR {
		ao = 1
		goto i
	}
	eS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eT = m.G27
	if eS != eT {
		goto bg
	}
	eU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eU != 1 {
		goto bh
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aY = Y & 32
	cJ = int32(uint32(Y)>>2) & 7
	if cJ == 1 {
		goto bi
	}
	if cJ != 2 {
		goto bj
	}
	if aY == 0 {
		goto bk
	}
	if Y&64 != 0 {
		goto bl
	}
	cK = 28
bm:
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(f+cK))))
	Z = eV
l:
	if Z == 47 {
		cO = 2
		goto bn
	}
bh:
	cO = 3
bn:
	ao = base.B2i32(3 == cO)
	goto i
bg:
	e3 = m.Env.PyObject_RichCompare(m, f, cI, int32(3))
	a = m.M
	cP = Fn10856(m, e3)
	a = m.M
	if 0 <= cP {
		ao = cP
		goto i
	}
	D = c
	E = f
	F = l
	G = d
	H = 1274
	goto j
bj:
	if aY == 0 {
		goto bo
	}
	if Y&64 != 0 {
		goto bp
	}
	cM = 28
bq:
	cN = f + cM
br:
	e2 = *(*int32)(unsafe.Add(a, uint32(cN)))
	Z = e2
	goto l
bk:
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(eZ))))
	Z = e0
	goto l
bi:
	if aY == 0 {
		goto bs
	}
	if Y&64 != 0 {
		goto bt
	}
	cL = 28
bu:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(f+cL))))
	Z = eW
	goto l
bl:
	cK = 20
	goto bm
bs:
	eX = *(*int32)(unsafe.Add(a, uint32(f)+28))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	Z = eY
	goto l
bt:
	cL = 20
	goto bu
bo:
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cN = e1
	goto br
bp:
	cM = 20
	goto bq
ar:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		goto ai
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cW
	if cW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	u = cU
	goto p
aq:
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cX {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cX + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = l
	cY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cY {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cY + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = u
	aA = c
	aB = ap
	aC = l
	aD = u
	goto w
ao:
	c3 = 104833
	goto ap
}
func Fn11876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, da, b, db, au, av, aW, dc, dd, t, W, de, df, dg, X, aX int32
	var c, Y, dh, aY, di, aZ, dj, Z, dk, dl, dm, a0, a1, dn, u, a2 int32
	var do, aw, dp, N, a3, a4, dq, dr, ds, a5, ax, O, k, a6, a7, a8 int32
	var a9, dt, du, dv, dw, ba, bb, ay, bc, bd, be, bf, az, bg, bh, bi int32
	var bj, bk, aA, bl, bm, aB, bn, bo, bp, bq, dx, e, H, dy, aC, v int32
	var dz, br, aD, bs, aE, bt, dA, aa, d, f, dB, bu, dC, bv, dD, dE int32
	var g, bw, dF, dG, aF, bx, aG, by, bz, bA, dH, bB, dI, bC, dJ, dK int32
	var l, bD, dL, aH, dM, P, bE, bF, dN, dO, dP, bG, aI, I, J, bH int32
	var bI, ab, Q, bJ, bK, bL, bM, bN, bO, o, bP, ac, ad, bQ, bR, bS int32
	var bT, bU, bV, ae, bW, bX, bY, af, bZ, b0, b1, ag, b2, b3, w, b4 int32
	var dQ, ah, x, p, dR, b5, dS, dT, dU, dV, dW, aJ, b6, aK, b7, dX int32
	var b8, aL, b9, dY, dZ, aM, aN, ca, d0, cb, d1, d2, h, y, cc, cd int32
	var d3, d4, R, z, ce, aO, cf, cg, ch, d5, ci, d6, cj, d7, d8, n int32
	var ck, cl, d9, aP, ea, S, cm, cn, eb, ec, ed, co, A, aQ, cp, cq int32
	var cr, cs, B, ct, aR, cu, cv, aS, cw, cx, aT, cy, cz, cA, ai, cB int32
	var cC, cD, cE, cF, cG, cH, cI, K, L, aU, C, D, E, F, G, cJ int32
	var aj, cK, cL, cM, cN, cO, cP, ak, al, am, an, ao, ap, cQ, cR, q int32
	var r, T, U, s, aq, cS, cT, ar, cU, cV, as, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, i, j, c5, c6, at, c7, c8, c9, V int32
	var ee int64
	_, _ = dg, dm
	aV = 0
	da = m.G0
	b = da - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	db = m.G1
	ee = *(*int64)(unsafe.Add(a, uint32(db)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ee
	if l3 == aV {
		goto D
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto b
	}
	if au == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 17900
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 104833
	dk = m.G12
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, Z+104287, b)
	a = m.M
b:
	c9 = m.G1
	Fn11626(m, c9+17884, 568, c9+2932)
	a = m.M
	V = 0
f:
	m.G0 = b + 80
	return V
F:
	if u != 0 {
		goto ag
	}
	be = 0
	bf = 569
ah:
	az = 0
	q = az
	r = az
	T = be
	U = bf
	s = az
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto i
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cS {
		goto i
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cT
	if cT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ar == 0 {
		goto j
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cU {
		goto j
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cV
	if cV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as == 0 {
		goto k
	}
	cW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cW {
		goto k
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cX
	if cX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
k:
	if s == 0 {
		goto l
	}
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cY {
		goto l
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cZ
	if cZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c0 {
		goto m
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c1
	if c1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c2 {
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c3
	if c3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	c4 = m.G1
	Fn11626(m, c4+17884, U, c4+2932)
	a = m.M
	i = T
	j = 0
a:
	if i == 0 {
		goto o
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c5 {
		goto o
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c6
	if c6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if at == 0 {
		V = j
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c7 {
		V = j
		goto f
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c8
	if c8 != 0 {
		V = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	V = j
	goto f
ai:
	dn = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	u = dn
	goto F
aj:
	if t == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
p:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	dh = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[125])))
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if aZ == Y {
		goto ai
	}
	dj = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	u = dj
	goto F
D:
	if l2 != 1 {
		goto af
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aX + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	c = X
	goto p
E:
	dc = m.G1
	dd = Fn11780(m, l3, l1+l2<<2, b+56, b+52, l2, au, dc+17900)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dd < 0 {
		goto aj
	}
	if l2 != 0 {
		c = t
		goto p
	}
	if t != 0 {
		c = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 17900
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 104833
	de = m.G12
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, W+104287, b+32)
	a = m.M
	goto b
ae:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aW + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	goto E
G:
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cQ {
		q = ak
		r = al
		T = an
		U = ao
		s = ap
		goto g
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cR
	if cR != 0 {
		q = ak
		r = al
		T = an
		U = ao
		s = ap
		goto g
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	q = ak
	r = al
	T = an
	U = ao
	s = ap
	goto g
H:
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	if bg == bj {
		goto am
	}
	bk = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[126])))
	bl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741824 <= bl {
		e = aA
		goto J
	}
	bo = bk + 978536
	bp = bl
	bq = aA
an:
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp + 1
	dx = *(*int32)(unsafe.Add(a, uint32(bo)))
	e = dx
J:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aC = dy
ao:
	v = *(*int32)(unsafe.Add(a, uint32(aC)))
	if v == 0 {
		goto ap
	}
	dz = m.G5
	if v != dz {
		goto aq
	}
ap:
	br = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if br != 0 {
		aC = br
		goto ao
	}
	aD = 0
	aa = aD
	d = aD
	f = aD
ar:
	dB = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[127])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bv == 0 {
		goto as
	}
	dD = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	g = dD
at:
	if g == 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bw + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	aF = m.Env.PyObject_VectorcallMethod(m, dG, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if bx < 1073741824 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
q:
	if aF == 0 {
		goto c
	}
	dH = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[125])))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bC == 0 {
		goto aw
	}
	dJ = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, c, bB)
	a = m.M
	l = dJ
ax:
	if l == 0 {
		goto c
	}
	bD = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[129])))
	aH = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[130])))
	dM = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aH, dM)
	a = m.M
	if P == 0 {
		goto ay
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bE + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	I = P
aA:
	J = m.Env.PyNumber_Invert(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	if J == 0 {
		Q = I
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bH {
		goto K
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bI
	if bI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
K:
	ab = Fn11870(m, l, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	if ab != 0 {
		goto aB
	}
	Q = 0
r:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	if Q == 0 {
		goto c
	}
	ae = Q
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bW {
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bX
	if bX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
c:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bY
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == bY {
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bZ {
		goto s
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b0
	if b0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
s:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ag == b1 {
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b2 {
		goto t
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b3
	if b3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	b4 = *(*int32)(unsafe.Add(a, uint32(H)+88))
	dQ = m.G84
	ah = 574
	if b4 == w {
		K = ah
		L = w
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	p = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if x == p {
		goto u
	}
	dR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(dR)+84))
	if b5&67108864 == 0 {
		goto aD
	}
	dS = Fn11646(m, x, p)
	a = m.M
	aM = dS
M:
	if aM == 0 {
		K = ah
		L = w
		goto d
	}
u:
	aN = m.G1
	Fn11626(m, aN+17884, 574, aN+2932)
	a = m.M
	Fn11627(m, H, b+68, b+76, b+72)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[127])))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if cb == 0 {
		goto aE
	}
	d1 = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	h = d1
aF:
	y = 576
	if h == 0 {
		K = y
		L = w
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cc + 1
aG:
	cd = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	R = 0
	z = m.Env.PyObject_VectorcallMethod(m, d4, b+56, int32(-2147483646), R)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		goto v
	}
	aO = ce + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		cg = aO
		goto aH
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cf {
		goto v
	}
	cg = cf
aH:
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ch
	if ch != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if z == 0 {
		K = y
		L = R
		goto d
	}
	d5 = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[125])))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if cj == 0 {
		goto aI
	}
	d7 = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, c, ci)
	a = m.M
	n = d7
aJ:
	if n != 0 {
		goto aK
	}
	ck = 0
	C = ck
	D = ck
	E = z
	F = y
	G = R
e:
	cJ = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aa
	if aj == 0 {
		goto w
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cK {
		goto w
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cL
	if cL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
w:
	if d == 0 {
		goto x
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto x
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if cN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		goto y
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cP
	if cP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if E == 0 {
		q = C
		r = D
		T = e
		U = F
		s = G
		goto g
	}
	ak = C
	al = D
	am = E
	an = e
	ao = F
	ap = G
	goto G
ag:
	a2 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[129])))
	aw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[130])))
	dp = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, do, aw, dp)
	a = m.M
	if N == 0 {
		goto aL
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a3 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a3 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	O = N
aN:
	k = Fn11870(m, u, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	if k == 0 {
		goto N
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		goto O
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a7
	if a7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a8 {
		goto P
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a9
	if a9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	dt = m.G9
	if k == dt {
		goto Q
	}
	du = m.G10
	if k == du {
		goto Q
	}
	dv = m.G5
	if k != dv {
		goto aO
	}
Q:
	dw = m.G9
	bg = base.B2i32(k == dw)
	goto H
aO:
	bc = 0
	bd = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bc <= bd {
		bg = bd
		goto H
	}
	be = bc
	bf = 569
	goto ah
R:
	ay = 0
	ak = ay
	al = ay
	am = u
	an = ba
	ao = bb
	ap = ay
	goto G
N:
	ba = 0
	bb = 569
	goto R
aL:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto S
	}
	dq = m.G16
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, a4, dr)
	a = m.M
	if ds != 0 {
		goto aP
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	ba = a5
	bb = 569
	goto R
S:
	ax = Fn11645(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	if ax == 0 {
		goto N
	}
	O = ax
	goto aN
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
am:
	bm = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[132])))
	bn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bn {
		e = aB
		goto J
	}
	bo = bm + 978692
	bp = bn
	bq = aB
	goto an
aq:
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bs {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bs + 1
aQ:
	aE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bt {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bt + 1
aR:
	dA = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	aa = v
	d = aE
	f = dA
	goto ar
as:
	dE = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	g = dE
	goto at
d:
	aU = 0
	C = aU
	D = aU
	E = aU
	F = K
	G = L
	goto e
T:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = e
	j = cI
	goto a
av:
	aG = bx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bz = aG
aT:
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto q
aS:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto q
	}
	bz = by
	goto aT
aw:
	dK = m.Env.PyObject_GetAttr(m, c, bB)
	a = m.M
	l = dK
	goto ax
aB:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto U
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		goto V
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bO
	if bO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
V:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	if o == 0 {
		ae = ab
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aF
	bP = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aa
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	if ac == ad {
		goto z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bQ {
		goto z
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bR
	if bR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	if d == 0 {
		goto A
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto A
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if f == 0 {
		i = e
		j = o
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		i = e
		j = o
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV == 0 {
		cI = o
		goto T
	}
	i = e
	j = o
	goto a
ay:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto W
	}
	dN = m.G16
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bF, dO)
	a = m.M
	if dP != 0 {
		goto aU
	}
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG
	Q = bG
	goto r
W:
	aI = Fn11645(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	if aI != 0 {
		I = aI
		goto aA
	}
	Q = 0
	goto r
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aD:
	dT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+84))
	if -1 < dU {
		goto h
	}
	if -1 < b5 {
		goto h
	}
	dV = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if dV&1073741824 == 0 {
		goto h
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dW&64 == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if aJ == 0 {
		goto aV
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if b6 < 1 {
		K = ah
		L = w
		goto d
	}
	aK = aJ + 16
	b7 = b6
aW:
	dX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dX == p {
		goto u
	}
	b8 = b7 + -1
	if b8 == 0 {
		K = ah
		L = w
		goto d
	}
	aK = aK + 4
	b7 = b8
	goto aW
h:
	dZ = m.Env.PyErr_GivenExceptionMatches(m, x, p)
	a = m.M
	aM = dZ
	goto M
aV:
	aL = x
aX:
	if aL == 0 {
		goto aY
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)+128))
	if b9 != p {
		aL = b9
		goto aX
	}
	goto u
aY:
	dY = m.G18
	aM = base.B2i32(p == dY)
	goto M
aE:
	d2 = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	h = d2
	goto aF
aI:
	d8 = m.Env.PyObject_GetAttr(m, c, ci)
	a = m.M
	n = d8
	goto aJ
aK:
	cl = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[129])))
	aP = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[130])))
	ea = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aP, ea)
	a = m.M
	if S == 0 {
		goto aZ
	}
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cm {
		A = S
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cm + 1
	A = S
X:
	aQ = Fn11869(m, n, A, 0)
	a = m.M
	if aQ != 0 {
		goto a0
	}
	C = 0
	D = n
	E = z
	F = y
	G = A
	goto e
aZ:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto Y
	}
	eb = m.G16
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, cn, ec)
	a = m.M
	if ed != 0 {
		goto a1
	}
	C = 0
	D = n
	E = z
	F = y
	G = R
	goto e
Y:
	co = Fn11645(m, aP)
	a = m.M
	if co != 0 {
		A = co
		goto X
	}
	C = 0
	D = n
	E = z
	F = y
	G = R
	goto e
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
a0:
	cp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cp {
		goto Z
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cq
	if cq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	cr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cr {
		goto aa
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cs
	if cs != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if B == 0 {
		ct = 0
		C = aQ
		D = ct
		E = z
		F = y
		G = ct
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = z
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cu {
		goto ab
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cv
	if cv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cw = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cw {
		goto ac
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cx
	if cx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cy = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cy {
		goto ad
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cz
	if cz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ad:
	cA = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aa
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	if ai == cB {
		goto B
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cC {
		goto B
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cD
	if cD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	if d == 0 {
		goto C
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto C
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	if f == 0 {
		i = e
		j = B
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cG {
		i = e
		j = B
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cH
	if cH != 0 {
		i = e
		j = B
		goto a
	}
	cI = B
	goto T
}
func Fn11918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, cX, c, cY, aH, aI, aU, cZ, c0, y, as, c1, c2, c3, at, aV int32
	var d, c4, aW, c5, aX, c6, au, c7, c8, c9, aY, aZ, da, i, a0, db int32
	var a1, dc, a2, dd, de, z, aJ, a3, a4, df, a5, av, dg, dh, di, a6 int32
	var e, a7, a8, dj, a9, dk, ba, dl, dm, j, aK, aw, bb, dn, bc, do int32
	var bd, dp, dq, A, be, bf, dr, ax, ds, dt, du, bg, o, bh, bi, bj int32
	var dv, dw, bk, dx, dy, aL, bl, bm, bn, bo, aM, bp, bq, br, bs, b int32
	var bt, dz, dA, bu, dB, bv, dC, dD, f, dE, dF, dG, dH, bw, bx, by int32
	var bz, bA, dI, bB, dJ, bC, dK, dL, p, dM, bD, bE, ay, dN, dO, dP int32
	var bF, D, bG, bH, dQ, dR, k, bI, bJ, bK, az, bL, dS, dT, bM, aA int32
	var dU, aB, bN, dV, dW, bO, bP, dX, bQ, dY, bR, dZ, d0, q, bS, d1 int32
	var aN, d2, K, bT, bU, d3, d4, d5, bV, B, bW, bX, bY, bZ, b0, b1 int32
	var b2, d6, aO, d7, L, b3, b4, d8, d9, ea, b5, l, eb, b6, ec, b7 int32
	var ed, ee, g, b8, b9, ca, cb, ef, cc, eg, cd, eh, ei, C, ej, ce int32
	var ek, cf, el, em, E, en, eo, aP, aQ, cg, ch, ci, cj, ck, F, N int32
	var cl, r, cm, cn, co, cp, cq, cr, cs, ct, ep, aR, eq, cu, er, es int32
	var et, eu, h, cv, cw, cx, aC, cy, ev, ew, cz, cA, cB, aD, ex, aE int32
	var cC, ey, ez, eA, eB, cD, n, cE, cF, cG, cH, cI, O, P, Q, R int32
	var S, T, U, V, W, X, Y, cJ, cK, Z, aa, ab, ac, ad, s, t int32
	var u, v, w, cL, cM, ae, af, ag, ah, G, H, I, J, cN, cO, ai int32
	var aj, ak, al, am, an, cP, cQ, ao, aF, cR, aS, ap, aq, cS, cT, x int32
	var aG, cU, cV, cW, ar int32
	var eC int64
	_, _ = c3, c9
	aT = 0
	cX = m.G0
	c = cX - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aT
	cY = m.G1
	eC = *(*int64)(unsafe.Add(a, uint32(cY)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = eC
	if l3 == aT {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto b
	}
	if aH == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 87816
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au + 104833
	c7 = m.G12
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, au+104287, c)
	a = m.M
b:
	cW = m.G1
	Fn11626(m, cW+87561, 1041, cW+2932)
	a = m.M
	ar = 0
e:
	m.G0 = c + 96
	return ar
q:
	if i != 0 {
		goto ad
	}
	a0 = m.G1
	Fn11626(m, a0+87561, 1042, a0+2932)
	a = m.M
	x = 0
f:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aG == 0 {
		ar = x
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cU {
		ar = x
		goto e
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cV
	if cV != 0 {
		ar = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ar = x
	goto e
ae:
	da = m.Env.PyObject_GetAttr(m, d, aW)
	a = m.M
	i = da
	goto q
af:
	if y == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
h:
	c4 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[133])))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if aX == 0 {
		goto ae
	}
	c6 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, d, aW)
	a = m.M
	i = c6
	goto q
o:
	if l2 != 1 {
		goto ac
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aV {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aV + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = at
	d = at
	goto h
p:
	cZ = m.G1
	c0 = Fn11780(m, l3, l1+l2<<2, c+80, c+64, l2, aH, cZ+87816)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if c0 < 0 {
		goto af
	}
	if l2 != 0 {
		d = y
		goto h
	}
	if y != 0 {
		d = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = as + 87816
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = as + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = as + 104833
	c1 = m.G12
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, as+104287, c+32)
	a = m.M
	goto b
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aU {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = aU + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aI
	goto p
ad:
	db = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[134])))
	dc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if a2 == 0 {
		goto ai
	}
	dd = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, i, a1)
	a = m.M
	z = dd
aj:
	if z != 0 {
		goto ak
	}
	aJ = 0
	O = aJ
	P = i
	Q = aJ
	R = aJ
	S = 1042
g:
	T = O
	U = P
	V = Q
	W = 0
	X = R
	Y = S
r:
	cJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cJ {
		Z = T
		aa = V
		ab = W
		ac = X
		ad = Y
		goto i
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cK
	if cK != 0 {
		Z = T
		aa = V
		ab = W
		ac = X
		ad = Y
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	Z = T
	aa = V
	ab = W
	ac = X
	ad = Y
i:
	if aa == 0 {
		ae = Z
		af = ab
		ag = ac
		ah = ad
		goto j
	}
	s = Z
	t = aa
	u = ab
	v = ac
	w = ad
d:
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cL {
		ae = s
		af = u
		ag = v
		ah = w
		goto j
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cM
	if cM != 0 {
		ae = s
		af = u
		ag = v
		ah = w
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ae = s
	af = u
	ag = v
	ah = w
j:
	if ae == 0 {
		ai = af
		aj = ag
		ak = ah
		goto k
	}
	G = ae
	H = af
	I = ag
	J = ah
l:
	cN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cN {
		ai = H
		aj = I
		ak = J
		goto k
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cO
	if cO != 0 {
		ai = H
		aj = I
		ak = J
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	ai = H
	aj = I
	ak = J
k:
	if aj == 0 {
		ao = ai
		aF = ak
		goto m
	}
	al = ai
	am = aj
	an = ak
s:
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cP {
		ao = al
		aF = an
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cQ
	if cQ != 0 {
		ao = al
		aF = an
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	ao = al
	aF = an
m:
	cR = m.G1
	Fn11626(m, cR+87561, aF, cR+2932)
	a = m.M
	aS = 0
	if ao == aS {
		x = aS
		goto f
	}
	ap = aS
	aq = ao
t:
	cS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cS {
		x = ap
		goto f
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cT
	if cT != 0 {
		x = ap
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	x = ap
	goto f
ai:
	de = m.Env.PyObject_GetAttr(m, i, a1)
	a = m.M
	z = de
	goto aj
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto u
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	df = m.G1
	a5 = 0
	av = m.Env.PyObject_Str(m, z)
	a = m.M
	if av == a5 {
		goto v
	}
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[135])))
	dh = *(*int32)(unsafe.Add(a, uint32(av)+4))
	di = m.G27
	if dh == di {
		e = av
		goto al
	}
	a6 = Fn11862(m, av, dg)
	a = m.M
	if a6 == 0 {
		goto v
	}
	e = a6
al:
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	dj = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[133])))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if ba == 0 {
		goto am
	}
	dl = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	j = dl
an:
	aK = 1043
	aw = 0
	if j != 0 {
		goto ao
	}
	bb = 0
	O = bb
	P = e
	Q = bb
	R = aw
	S = aK
	goto g
v:
	cI = 0
	s = a5
	t = z
	u = cI
	v = cI
	w = 1042
	goto d
am:
	dm = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	j = dm
	goto an
ao:
	dn = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[136])))
	do = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bd == 0 {
		goto ap
	}
	dp = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, j, bc)
	a = m.M
	A = dp
aq:
	if A != 0 {
		goto ar
	}
	O = 0
	P = e
	Q = j
	R = aw
	S = aK
	goto g
ap:
	dq = m.Env.PyObject_GetAttr(m, j, bc)
	a = m.M
	A = dq
	goto aq
ar:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto x
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	dr = m.G1
	ax = m.Env.PyObject_Str(m, A)
	a = m.M
	if ax == 0 {
		goto y
	}
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[135])))
	dt = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	du = m.G27
	if dt == du {
		o = ax
		goto as
	}
	bg = Fn11862(m, ax, ds)
	a = m.M
	if bg == 0 {
		goto y
	}
	o = bg
as:
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	bj = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = dw
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = e
	bk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = o
	dx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aL = 2
	bl = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bm = 25
	bn = 31
	bo = 7
	aM = Fn11863(m, c+80, 4, dx+dy+aL, bl<<(uint(bm)%32)>>(uint(bn)%32)+int32(uint32(bl)>>(uint(aL)%32))&bo|(bk<<(uint(bm)%32)>>(uint(bn)%32)+int32(uint32(bk)>>(uint(aL)%32))&bo))
	a = m.M
	if aM != 0 {
		goto at
	}
	O = 0
	P = e
	Q = o
	R = aw
	S = 1042
	goto g
y:
	O = A
	P = e
	Q = 0
	R = aw
	S = aK
	goto g
at:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto A
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto B
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	b = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b == 0 {
		bt = 0
		G = aM
		H = bt
		I = bt
		J = 1042
		goto l
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dz))) = aM
	dA = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[139])))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bv == 0 {
		goto au
	}
	dC = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, d, bu)
	a = m.M
	f = dC
av:
	if f != 0 {
		goto aw
	}
	n = 1044
a:
	cE = m.G1
	Fn11626(m, cE+87561, n, cE+2932)
	a = m.M
	ap = 0
	aq = b
	goto t
au:
	dD = m.Env.PyObject_GetAttr(m, d, bu)
	a = m.M
	f = dD
	goto av
C:
	cH = 0
	s = cH
	t = cF
	u = b
	v = cH
	w = cG
	goto d
D:
	cF = q
	cG = 1046
	goto C
aw:
	dE = m.G9
	if f == dE {
		goto E
	}
	dF = m.G10
	if f == dF {
		goto E
	}
	dG = m.G5
	if f != dG {
		goto ax
	}
E:
	dH = m.G9
	by = base.B2i32(f == dH)
ay:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto F
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if by != 0 {
		goto az
	}
	dI = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[140])))
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bC == 0 {
		goto aA
	}
	dK = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, d, bB)
	a = m.M
	p = dK
aB:
	if p != 0 {
		goto aC
	}
	n = 1045
	goto a
ax:
	bw = 0
	bx = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bw <= bx {
		by = bx
		goto ay
	}
	Z = 0
	aa = f
	ab = b
	ac = bw
	ad = 1044
	goto i
c:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ex = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[141])))
	if cB <= aD {
		goto G
	}
	if aD <= cB>>1 {
		goto G
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cC {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cC + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD + 1
	ey = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ey+aD<<2))) = aE
aE:
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[142])))
	cD = m.Env.PyUnicode_Join(m, eB, b)
	a = m.M
	if cD != 0 {
		ap = cD
		aq = b
		goto t
	}
	n = 1053
	goto a
H:
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto I
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	dX = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[143])))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bR == 0 {
		goto aF
	}
	dZ = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, d, bQ)
	a = m.M
	q = dZ
aG:
	if q != 0 {
		goto aH
	}
	n = 1046
	goto a
az:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dU = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[144])))
	if bM <= aA {
		goto J
	}
	if aA <= bM>>1 {
		goto J
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bN {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bN + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA + 1
	dV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dV+aA<<2))) = aB
	goto c
aA:
	dL = m.Env.PyObject_GetAttr(m, d, bB)
	a = m.M
	p = dL
	goto aB
aC:
	dM = m.G1
	bD = 1045
	bE = 0
	ay = m.Env.PyObject_Repr(m, p)
	a = m.M
	if ay == 0 {
		s = 0
		t = p
		u = b
		v = bE
		w = bD
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[135])))
	dO = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dP = m.G27
	if dO == dP {
		D = ay
		goto K
	}
	bF = Fn11862(m, ay, dN)
	a = m.M
	if bF != 0 {
		D = bF
		goto K
	}
	s = 0
	t = p
	u = b
	v = bE
	w = bD
	goto d
K:
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[145])))
	k = m.Env.PyUnicode_Concat(m, dR, D)
	a = m.M
	if k == 0 {
		G = D
		H = b
		I = 0
		J = 1045
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bK <= az {
		goto N
	}
	if az <= bK>>1 {
		goto N
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bL + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az + 1
	dS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dS+az<<2))) = k
	goto H
N:
	dT = m.Env.PyList_Append(m, b, k)
	a = m.M
	if dT != -1 {
		goto H
	}
	cF = k
	cG = 1045
	goto C
J:
	dW = m.Env.PyList_Append(m, b, aB)
	a = m.M
	if dW != -1 {
		goto c
	}
	n = 1051
	goto a
aF:
	d0 = m.Env.PyObject_GetAttr(m, d, bQ)
	a = m.M
	q = d0
	goto aG
aH:
	bS = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[129])))
	aN = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[146])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aN, d2)
	a = m.M
	if K == 0 {
		goto aK
	}
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bT {
		B = K
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bT + 1
	B = K
O:
	bW = 0
	bX = Fn11835(m, q, B)
	a = m.M
	if bW <= bX {
		goto aL
	}
	s = B
	t = q
	u = b
	v = bW
	w = 1046
	goto d
aK:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto aM
	}
	d3 = m.G16
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bU, d4)
	a = m.M
	if d5 == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bV = Fn11645(m, aN)
	a = m.M
	if bV == 0 {
		goto D
	}
	B = bV
	goto O
aL:
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bY {
		goto P
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	if bZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		goto Q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b1
	if b1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	if bX == 0 {
		goto c
	}
	b2 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[129])))
	aO = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[147])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aO, d7)
	a = m.M
	if L == 0 {
		goto aN
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		l = L
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b3 + 1
	l = L
R:
	eb = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[148])))
	ec = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if b7 == 0 {
		goto aO
	}
	ed = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, l, b6)
	a = m.M
	g = ed
aP:
	b8 = 0
	if g != 0 {
		goto aQ
	}
	b9 = 0
	T = b8
	U = l
	V = b9
	W = b
	X = b9
	Y = 1048
	goto r
aN:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto S
	}
	d8 = m.G16
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, b4, d9)
	a = m.M
	if ea != 0 {
		goto aR
	}
	n = 1048
	goto a
S:
	b5 = Fn11645(m, aO)
	a = m.M
	if b5 != 0 {
		l = b5
		goto R
	}
	n = 1048
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aO:
	ee = m.Env.PyObject_GetAttr(m, l, b6)
	a = m.M
	g = ee
	goto aP
aQ:
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		goto T
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	ef = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[143])))
	eg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if cd == 0 {
		goto aS
	}
	eh = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, d, cc)
	a = m.M
	C = eh
aT:
	if C != 0 {
		goto aU
	}
	al = b
	am = g
	an = 1048
	goto s
aS:
	ei = m.Env.PyObject_GetAttr(m, d, cc)
	a = m.M
	C = ei
	goto aT
aU:
	ej = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[143])))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if cf == 0 {
		goto aV
	}
	el = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, d, ce)
	a = m.M
	E = el
aW:
	if E != 0 {
		goto aX
	}
	T = b8
	U = C
	V = 0
	W = b
	X = g
	Y = 1049
	goto r
aV:
	em = m.Env.PyObject_GetAttr(m, d, ce)
	a = m.M
	E = em
	goto aW
aX:
	en = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eo = m.G21
	if en == eo {
		goto aY
	}
	ck = c + 72
	F = 0
	N = g
	cl = -2147483646
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = F
	r = Fn11635(m, N, ck, cl)
	a = m.M
	if F == 0 {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cm {
		goto n
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cn
	if cn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	co = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < co {
		goto U
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cp
	if cp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cq {
		goto V
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cr
	if cr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
V:
	cs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	if r != 0 {
		goto a0
	}
	n = 1048
	goto a
aY:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cg {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cg + 1
a1:
	ch = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ch {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ch + 1
a2:
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ci {
		goto X
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cj
	if cj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	ck = c + 68
	F = aQ
	N = aP
	cl = 3
	goto aZ
a0:
	ep = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[149])))
	eq = m.G5
	if aR == eq {
		goto a3
	}
	cu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	er = *(*int32)(unsafe.Add(a, uint32(cu)+84))
	es = m.G27
	if cu == es {
		goto Y
	}
	if er&268435456 == 0 {
		goto Y
	}
a3:
	et = m.Env.PyNumber_Remainder(m, aR, r)
	a = m.M
	h = et
a4:
	if h != 0 {
		goto a5
	}
	G = r
	H = b
	I = 0
	J = 1047
	goto l
Y:
	eu = m.Env.PyUnicode_Format(m, aR, r)
	a = m.M
	h = eu
	goto a4
a5:
	cv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cv {
		goto Z
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cw
	if cw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cx <= aC {
		goto aa
	}
	if aC <= cx>>1 {
		goto aa
	}
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cy + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC + 1
	ev = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ev+aC<<2))) = h
a7:
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto c
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cA
	if cA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
aa:
	ew = m.Env.PyList_Append(m, b, h)
	a = m.M
	if ew != -1 {
		goto a7
	}
	al = b
	am = h
	an = 1047
	goto s
G:
	ez = m.Env.PyList_Append(m, b, aE)
	a = m.M
	if ez != -1 {
		goto aE
	}
	n = 1052
	goto a
}
func Fn11920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, c, aH, cW, ay, az, aI, aA, aJ, cX, cY, aK, cZ, ag, aL, aB int32
	var c0, ah, c1, c2, c3, ai, aM, aN, aj, aO, aC, aD, aP, c4, ak, aQ int32
	var V, c5, aR, b, c6, aS, c7, Q, c8, aT, aU, aV, c9, da, db, al int32
	var aW, aX, aY, dc, H, aZ, a0, a1, a2, e, dd, a3, de, a4, df, dg int32
	var g, a5, a6, dh, di, dj, a7, a8, dk, a9, ba, dl, dm, dn, bb, do int32
	var bc, bd, dp, dq, dr, ds, h, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var dt, du, bn, d, bo, bp, bq, br, I, dv, bs, dw, bt, dx, dy, J int32
	var bu, bv, bw, bx, by, bz, dz, am, dA, bA, dB, dC, k, dD, bB, dE int32
	var bC, dF, dG, u, an, ao, bD, aE, dH, bE, W, dI, R, bF, bG, bH int32
	var bI, bJ, bK, bL, K, bM, bN, dJ, bO, dK, bP, dL, dM, bQ, bR, bS int32
	var bT, bU, bV, bW, dN, bX, dO, dP, bY, dQ, bZ, dR, dS, v, b0, b1 int32
	var b2, S, L, b3, b4, b5, b6, b7, dT, b8, dU, b9, dV, dW, ca, cb int32
	var cc, cd, j, dX, ce, dY, cf, dZ, d0, i, d1, cg, d2, ch, d3, d4 int32
	var l, ci, d5, cj, d6, ck, d7, d8, f, ap, X, cl, d9, ea, T, aF int32
	var cm, cn, co, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en int32
	var cp, cq, eo, U, w, cr, cs, ct, aG, ep, eq, Y, er, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, es, et, eu, ev, ew, aq, ar, as, at, cD int32
	var x, y, z, A, B, C, cE, cF, n, o, p, q, r, cG, cH, Z int32
	var aa, ab, ac, D, E, F, G, cI, cJ, N, O, P, cK, cL, s, t int32
	var au, av, cM, ad, ae, cN, cO, aw, cP, cQ, ax, cR, cS, af int32
	var ex, ey, ez, cT, cU int64
	var eA float64
	_, _, _, _, _ = c3, c8, db, en, ew
	cV = m.G0
	c = cV - 112
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	aH = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cW
	ex = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ex
	if l3 == 0 {
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay < 0 {
		goto k
	}
	if ay == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 44981
	c8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Y
	}
	aT = Q + 5130
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aT
	if l2 < 1 {
		goto aa
	}
	aU = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	if l2 < 1 {
		goto ac
	}
	aV = Q + 21920
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aV
	c9 = m.G12
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, Q+104287, c)
	a = m.M
g:
	al = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if al == 0 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aW {
		goto l
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = aX
	if aX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	aY = m.G1
	Fn11626(m, aY+44962, 1071, aY+2932)
	a = m.M
	af = 0
h:
	m.G0 = c + 112
	return af
x:
	if H != 0 {
		goto ae
	}
	au = 0
	av = 1073
m:
	cM = m.G1
	Fn11626(m, cM+44962, av, cM+2932)
	a = m.M
	ad = au
	ae = 0
af:
	if ad == 0 {
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cN {
		goto n
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO
	if cO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aw == 0 {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cP {
		goto o
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cQ
	if cQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if ax == 0 {
		af = ae
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cR {
		af = ae
		goto h
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cS
	if cS != 0 {
		af = ae
		goto h
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	af = ae
	goto h
ag:
	dc = m.Env.PyObject_GetAttr(m, b, aR)
	a = m.M
	H = dc
	goto x
i:
	c5 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[153])))
	b = *(*int32)(unsafe.Add(a, uint32(c)+104))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if aS == 0 {
		goto ag
	}
	c7 = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, b, aR)
	a = m.M
	H = c7
	goto x
u:
	switch l2 + -1 {
	case 0:
		aC = 0
		goto y
	case 1:
		goto ah
	default:
		goto X
	}
k:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if ai == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto g
v:
	cX = m.G1
	cY = Fn11780(m, l3, l1+l2<<2, c+88, c+104, l2, ay, cX+44981)
	a = m.M
	if cY < 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if aK != 0 {
		aB = aK
		goto ai
	}
	cZ = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[152])))
	aL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ag
	aB = ag
ai:
	if l2 != 0 {
		V = aB
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if c0 != 0 {
		V = aB
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ah + 44981
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ah + 5883
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ah + 104833
	c1 = m.G12
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, ah+104287, c+64)
	a = m.M
	goto k
w:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aJ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aJ + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aA
	goto v
W:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aI {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aI + 1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = az
	goto w
y:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aP {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = aP + 1
am:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aD
	if aC != 0 {
		V = aC
		goto i
	}
	c4 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[152])))
	aQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aQ + 1
an:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ak
	V = ak
	goto i
ah:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aO {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aO + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aj
	aC = aj
	goto y
Y:
	aT = Q + 5883
	goto Z
aa:
	aU = 1
	goto ab
ac:
	aV = Q + 104833
	goto ad
ae:
	aZ = m.Env.PyObject_Size(m, H)
	a = m.M
	if aZ != -1 {
		goto ap
	}
	a0 = 0
	aq = H
	ar = a0
	as = a0
	at = 1073
p:
	cD = 0
	x = aq
	y = ar
	z = cD
	A = cD
	B = as
	C = at
d:
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		goto z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	if y == 0 {
		Z = z
		aa = A
		ab = B
		ac = C
		goto q
	}
	n = y
	o = z
	p = A
	q = B
	r = C
b:
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		Z = o
		aa = p
		ab = q
		ac = r
		goto q
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		Z = o
		aa = p
		ab = q
		ac = r
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	Z = o
	aa = p
	ab = q
	ac = r
q:
	if Z == 0 {
		N = aa
		O = ab
		P = ac
		goto r
	}
	D = Z
	E = aa
	F = ab
	G = ac
e:
	cI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cI {
		N = E
		O = F
		P = G
		goto r
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cJ
	if cJ != 0 {
		N = E
		O = F
		P = G
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	N = E
	O = F
	P = G
r:
	if N == 0 {
		s = O
		t = P
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cK {
		s = O
		t = P
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cL
	if cL != 0 {
		s = O
		t = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	s = O
	t = P
a:
	au = s
	av = t
	goto m
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	e = m.Env.PyLong_FromSsize_t(m, aZ)
	a = m.M
	if e == 0 {
		au = 0
		av = 1073
		goto m
	}
	dd = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[154])))
	de = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if a4 == 0 {
		goto aq
	}
	df = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, b, a3)
	a = m.M
	g = df
ar:
	a5 = 1073
	a6 = 0
	if g != 0 {
		goto as
	}
	aq = e
	ar = 0
	as = a6
	at = a5
	goto p
aq:
	dg = m.Env.PyObject_GetAttr(m, b, a3)
	a = m.M
	g = dg
	goto ar
as:
	dh = m.G5
	if e == dh {
		goto at
	}
	di = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dj = m.G28
	if di != dj {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(a7) {
		goto au
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(a8) {
		goto B
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a9 = dk * (1 - a8&3)
	if a9 != 0 {
		goto av
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		h = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ba + 1
	h = e
c:
	if h == 0 {
		aq = e
		ar = g
		as = a6
		at = a5
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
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
	bi = 0
	bj = Fn11837(m, V, h)
	a = m.M
	if bi <= bj {
		goto aw
	}
	D = h
	E = 0
	F = bi
	G = 1073
	goto e
at:
	dr = m.G5
	ds = m.Env.PyNumber_Subtract(m, dr, g)
	a = m.M
	h = ds
	goto c
s:
	dq = Fn11828(m, e, g, 0)
	a = m.M
	h = dq
	goto c
B:
	do = m.G28
	bc = *(*int32)(unsafe.Add(a, uint32(do)+48))
	if bc == 0 {
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if bd == 0 {
		goto s
	}
	dp = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	h = dp
	goto c
au:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if dn&1 == 0 {
		goto B
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		h = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bb + 1
	h = e
	goto c
av:
	dl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dm = m.Env.PyLong_FromSsize_t(m, dl*(1-a7&3)-a9)
	a = m.M
	h = dm
	goto c
aw:
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if bj != 0 {
		goto ax
	}
	j = 0
j:
	dX = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[153])))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if cf == 0 {
		goto ay
	}
	dZ = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, b, ce)
	a = m.M
	i = dZ
az:
	if i != 0 {
		goto aA
	}
	s = j
	t = 1082
	goto a
t:
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cr {
		goto F
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	if cs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	ct = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ct)+56))
	if aG == 0 {
		goto G
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if ep == 0 {
		goto G
	}
	eq = m.G5
	Y = m.Env.PySlice_New(m, l, w, eq)
	a = m.M
	if Y == 0 {
		x = l
		y = i
		z = ap
		A = w
		B = j
		C = X
		goto d
	}
	er = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	cu = m.T0[er].(func(*base.Module, int32, int32) int32)(m, i, Y)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		goto H
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	if cu == 0 {
		x = l
		y = i
		z = ap
		A = w
		B = j
		C = X
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cx {
		goto I
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cy
	if cy != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto J
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cB {
		goto K
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cC
	if cC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	ad = j
	ae = cu
	goto af
f:
	if U != 0 {
		w = U
		goto t
	}
	x = l
	y = i
	z = f
	A = 0
	B = j
	C = X
	goto d
aB:
	cp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cn != 0 {
		goto aC
	}
	cq = cp
aD:
	eo = m.Env.PyLong_FromLong(m, cq+512)
	a = m.M
	U = eo
	goto f
L:
	ej = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ej
	ek = m.G1
	el = m.G12
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ek+61493, c+48)
	a = m.M
	n = k
	o = u
	p = ao
	q = d
	r = an
	goto b
ax:
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bm {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bm + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = V
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b
	bn = 0
	d = m.Env.PyObject_VectorcallMethod(m, du, c+88, int32(-2147483646), bn)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
M:
	if d == 0 {
		au = bn
		av = 1074
		goto m
	}
	bq = 1075
	br = m.Env.PyObject_Size(m, d)
	a = m.M
	if br == -1 {
		s = d
		t = bq
		goto a
	}
	I = m.Env.PyLong_FromSsize_t(m, br)
	a = m.M
	if I == 0 {
		s = d
		t = bq
		goto a
	}
	dv = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[154])))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if bt == 0 {
		goto aF
	}
	dx = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, b, bs)
	a = m.M
	J = dx
aG:
	bu = 0
	if J != 0 {
		goto aH
	}
	D = I
	E = bu
	F = d
	G = 1075
	goto e
aF:
	dy = m.Env.PyObject_GetAttr(m, b, bs)
	a = m.M
	J = dy
	goto aG
aH:
	bv = Fn11853(m, I, J)
	a = m.M
	if !(0 <= bv) {
		n = J
		o = I
		p = bu
		q = d
		r = 1075
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		goto O
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
O:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bv == 0 {
		goto aI
	}
	dA = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[153])))
	if am == 0 {
		goto aJ
	}
	dB = m.T0[am].(func(*base.Module, int32, int32) int32)(m, b, bA)
	a = m.M
	k = dB
aK:
	if k != 0 {
		goto aL
	}
	s = d
	t = 1076
	goto a
aI:
	dQ = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[154])))
	if am == 0 {
		goto aM
	}
	dR = m.T0[am].(func(*base.Module, int32, int32) int32)(m, b, bZ)
	a = m.M
	v = dR
aN:
	if v != 0 {
		goto aO
	}
	s = d
	t = 1079
	goto a
aJ:
	dC = m.Env.PyObject_GetAttr(m, b, bA)
	a = m.M
	k = dC
	goto aK
aL:
	dD = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[154])))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bC == 0 {
		goto aP
	}
	dF = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, b, bB)
	a = m.M
	u = dF
aQ:
	an = 1076
	ao = 0
	if u != 0 {
		goto aR
	}
	n = k
	o = 0
	p = ao
	q = d
	r = an
	goto b
aP:
	dG = m.Env.PyObject_GetAttr(m, b, bB)
	a = m.M
	u = dG
	goto aQ
aR:
	bD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bD)+56))
	if aE == 0 {
		goto L
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if dH == 0 {
		goto L
	}
	bE = m.G5
	W = m.Env.PySlice_New(m, u, bE, bE)
	a = m.M
	if W == 0 {
		n = k
		o = u
		p = ao
		q = d
		r = an
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	R = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, k, W)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bF {
		goto P
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
P:
	if R == 0 {
		n = k
		o = u
		p = ao
		q = d
		r = an
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto Q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bJ {
		goto R
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	if bK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
R:
	bL = 0
	K = Fn11827(m, d, R, bL)
	a = m.M
	if K == 0 {
		aq = R
		ar = bL
		as = d
		at = 1076
		goto p
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		goto S
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
S:
	dJ = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[153])))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dK)+76))
	if bP == 0 {
		goto aS
	}
	dL = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, b, bO, K)
	a = m.M
	bQ = dL
aT:
	bR = 0
	if bR <= bQ {
		goto aU
	}
	D = K
	E = bR
	F = d
	G = 1076
	goto e
aS:
	dM = m.Env.PyObject_SetAttr(m, b, bO, K)
	a = m.M
	bQ = dM
	goto aT
aU:
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		goto T
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bT
	if bT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[156])))
	bW = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[154])))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(dN)+76))
	if bX == 0 {
		goto aV
	}
	dO = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, b, bW, bV)
	a = m.M
	bY = dO
aW:
	if 0 <= bY {
		j = d
		goto j
	}
	s = d
	t = 1077
	goto a
aV:
	dP = m.Env.PyObject_SetAttr(m, b, bW, bV)
	a = m.M
	bY = dP
	goto aW
aM:
	dS = m.Env.PyObject_GetAttr(m, b, bZ)
	a = m.M
	v = dS
	goto aN
aO:
	b0 = 0
	b1 = 1079
	b2 = m.Env.PyObject_Size(m, d)
	a = m.M
	if b2 == -1 {
		D = v
		E = b0
		F = d
		G = b1
		goto e
	}
	S = m.Env.PyLong_FromSsize_t(m, b2)
	a = m.M
	if S == 0 {
		D = v
		E = b0
		F = d
		G = b1
		goto e
	}
	L = Fn11921(m, v, S, 1)
	a = m.M
	if L == 0 {
		b3 = 0
		x = S
		y = b3
		z = v
		A = b3
		B = d
		C = 1079
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b4 {
		goto U
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b5
	if b5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	b6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b6 {
		goto V
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b7
	if b7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
V:
	dT = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[154])))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(dU)+76))
	if b9 == 0 {
		goto aX
	}
	dV = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, b, b8, L)
	a = m.M
	ca = dV
aY:
	cb = 0
	if cb <= ca {
		goto aZ
	}
	n = L
	o = cb
	p = 0
	q = d
	r = 1079
	goto b
aX:
	dW = m.Env.PyObject_SetAttr(m, b, b8, L)
	a = m.M
	ca = dW
	goto aY
aZ:
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cc {
		j = d
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cd
	if cd != 0 {
		j = d
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	j = d
	goto j
ay:
	d0 = m.Env.PyObject_GetAttr(m, b, ce)
	a = m.M
	i = d0
	goto az
aA:
	d1 = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[154])))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if ch == 0 {
		goto a0
	}
	d3 = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, b, cg)
	a = m.M
	l = d3
a1:
	if l != 0 {
		goto a2
	}
	ci = 0
	n = i
	o = ci
	p = ci
	q = j
	r = 1082
	goto b
a0:
	d4 = m.Env.PyObject_GetAttr(m, b, cg)
	a = m.M
	l = d4
	goto a1
a2:
	d5 = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[154])))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if ck == 0 {
		goto a3
	}
	d7 = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, b, cj)
	a = m.M
	f = d7
a4:
	ap = 0
	X = 1082
	if f != 0 {
		goto a5
	}
	x = l
	y = i
	z = ap
	A = 0
	B = j
	C = X
	goto d
a3:
	d8 = m.Env.PyObject_GetAttr(m, b, cj)
	a = m.M
	f = d8
	goto a4
a5:
	cl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d9 = m.G28
	ea = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[157])))
	if cl != d9 {
		goto a6
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aF&1 == 0 {
		goto a7
	}
	cm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cm {
		w = T
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cm + 1
	w = T
	goto t
a6:
	eg = m.G29
	if cl != eg {
		goto a8
	}
	eA = *(*float64)(unsafe.Add(a, uint32(f)+8))
	eh = m.Env.PyFloat_FromDouble(m, base.F64_add(eA, float64(512)))
	a = m.M
	U = eh
	goto f
a7:
	cn = aF & 2
	co = int32(uint32(aF) >> 3)
	if co == 1 {
		goto aB
	}
	if co != 2 {
		goto a9
	}
	ey = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	ez = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	cT = ey<<30 | ez
	if cn != 0 {
		goto ba
	}
	cU = cT
bb:
	eb = m.Env.PyLong_FromLongLong(m, cU+512)
	a = m.M
	U = eb
	goto f
a9:
	ec = m.G28
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+48))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	U = ef
	goto f
ba:
	cU = 0 - cT
	goto bb
a8:
	ei = m.Env.PyNumber_Add(m, f, T)
	a = m.M
	U = ei
	goto f
aC:
	cq = 0 - cp
	goto aD
G:
	es = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = es
	et = m.G1
	eu = m.G12
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, et+61493, c+32)
	a = m.M
	x = l
	y = i
	z = ap
	A = w
	B = j
	C = X
	goto d
}
func Fn12007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c6, b, aQ, c7, c8, aq, c9, G, aR, aS, da, db, dc, aT, l, dd int32
	var aU, de, aV, df, dg, g, V, aW, aX, dh, di, W, n, aY, ar, aZ int32
	var a0, a1, dj, dk, dl, dm, a2, a3, as, at, a4, a5, a6, a7, a8, a9 int32
	var dn, au, do, H, ba, bb, dp, dq, dr, bc, x, ds, dt, X, bd, be int32
	var bf, bg, bh, bi, av, bj, du, aw, dv, I, bk, bl, dw, dx, dy, bm int32
	var p, dz, bn, dA, bo, dB, dC, h, bp, bq, br, bs, dD, dE, bt, o int32
	var bu, ax, bv, bw, bx, dF, dG, dH, dI, by, bz, bA, bB, bC, dJ, dK int32
	var dL, dM, bD, bE, bF, bG, dN, dO, bH, Y, bI, bJ, bK, bL, bM, dP int32
	var ay, dQ, J, bN, bO, dR, dS, dT, bP, q, dU, bQ, dV, bR, dW, dX int32
	var r, az, bS, bT, dY, dZ, aA, aB, bU, bV, bW, bX, y, bY, K, bZ int32
	var z, b0, b1, b2, b3, c, b4, b5, b6, d0, L, d1, aC, N, aD, b7 int32
	var d2, i, b8, b9, ca, cb, d3, aE, d4, O, cc, cd, d5, d6, d7, ce int32
	var s, d8, cf, d9, cg, ea, eb, j, aF, ch, ci, cj, ec, ed, u, ck int32
	var aG, cl, cm, cn, co, ee, aH, ef, P, cp, cq, eg, eh, ei, cr, t int32
	var ej, cs, ek, ct, el, em, k, cu, cv, cw, en, eo, A, cx, aI, cy int32
	var cz, cA, cB, cC, ep, eq, er, Z, cD, cE, cF, cG, cH, cI, cJ, es int32
	var aa, cK, cL, cM, cN, v, cO, cP, cQ, cR, cS, cT, ab, ac, ad, cU int32
	var aJ, aK, aL, aM, aN, ae, af, Q, ag, ah, ai, cV, cW, aj, ak, al int32
	var am, an, cX, cY, R, S, T, U, B, C, D, E, cZ, c0, ao, ap int32
	var w, c1, c2, d, e, f, c3, aO, aP, F, c4, c5 int32
	_ = er
	c6 = m.G0
	b = c6 - 32
	m.G0 = b
	aQ = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c8 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[129])))
	aq = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[158])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, c8, aq, c9)
	a = m.M
	if G == 0 {
		goto ad
	}
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		l = G
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aR + 1
	l = G
u:
	dd = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[159])))
	de = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if aV == 0 {
		goto ae
	}
	df = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, l, aU)
	a = m.M
	g = df
af:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if g == 0 {
		goto ag
	}
	if 1073741823 < V {
		goto v
	}
	aW = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aX + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	W = 0
	n = m.Env.PyObject_VectorcallMethod(m, di, b+16, int32(-2147483646), W)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto h
	}
	ar = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		a0 = ar
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ
ai:
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if n != 0 {
		goto aj
	}
	d = b
	e = W
	f = 2419
a:
	c3 = m.G1
	Fn11626(m, c3+35258, f, c3+2932)
	a = m.M
	aO = 0
	aP = d
	F = e
w:
	if F == 0 {
		goto i
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c4 {
		goto i
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c5
	if c5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	m.G0 = aP + 32
	return aO
x:
	d = b
	e = 0
	f = 2419
	goto a
ad:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ak
	}
	da = m.G16
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, aS, db)
	a = m.M
	if dc == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aT = Fn11645(m, aq)
	a = m.M
	if aT == 0 {
		goto x
	}
	l = aT
	goto u
ae:
	dg = m.Env.PyObject_GetAttr(m, l, aU)
	a = m.M
	g = dg
	goto af
c:
	if w == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c1 {
		goto j
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c2
	if c2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	d = b
	e = ao
	f = ap
	goto a
d:
	cZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cZ {
		ao = C
		ap = D
		w = E
		goto c
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c0
	if c0 != 0 {
		ao = C
		ap = D
		w = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ao = C
	ap = D
	w = E
	goto c
e:
	if R == 0 {
		ao = S
		ap = T
		w = U
		goto c
	}
	B = R
	C = S
	D = T
	E = U
	goto d
y:
	cX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cX {
		R = ak
		S = al
		T = am
		U = an
		goto e
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cY
	if cY != 0 {
		R = ak
		S = al
		T = am
		U = an
		goto e
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	R = ak
	S = al
	T = am
	U = an
	goto e
k:
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cV {
		goto z
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW
	if cW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	if ae == 0 {
		R = af
		S = ag
		T = ah
		U = ai
		goto e
	}
	aj = ae
	ak = af
	al = ag
	am = ah
	an = ai
	goto y
l:
	ae = aJ
	af = 0
	Q = aK
	ag = aL
	ah = aM
	ai = aN
	goto k
f:
	cU = 0
	aJ = cU
	aK = ab
	aL = ac
	aM = ad
	aN = cU
	goto l
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if a5 == 0 {
		goto al
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < a8 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = a8 + 1
am:
	a9 = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[129])))
	au = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[161])))
	do = *(*int32)(unsafe.Add(a, uint32(au)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dn, au, do)
	a = m.M
	if H == 0 {
		goto an
	}
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ba {
		x = H
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ba + 1
	x = H
C:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	X = m.Env.PyObject_VectorcallMethod(m, dt, b+16, int32(-2147483644), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bd {
		goto D
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = be
	if be != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
D:
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	if X != 0 {
		goto ao
	}
	d = b
	e = 0
	f = 2420
	goto a
ag:
	as = 2419
	at = 0
	if 1073741823 < V {
		d = b
		e = at
		f = as
		goto a
	}
	a4 = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		d = b
		e = at
		f = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = b
	e = at
	f = as
	goto a
aj:
	dj = m.G9
	if n == dj {
		goto F
	}
	dk = m.G10
	if n == dk {
		goto F
	}
	dl = m.G5
	if n != dl {
		goto ap
	}
F:
	dm = m.G9
	a5 = base.B2i32(n == dm)
	goto A
ap:
	a2 = 0
	a3 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if a2 <= a3 {
		a5 = a3
		goto A
	}
	ab = n
	ac = a2
	ad = 2419
	goto f
G:
	cT = 0
	B = l1
	C = cT
	D = 2420
	E = cT
	goto d
m:
	d = b
	e = 0
	f = 2424
	goto a
H:
	cS = 0
	aJ = cS
	aK = c
	aL = i
	aM = 2426
	aN = cS
	goto l
I:
	ae = cR
	af = u
	Q = c
	ag = i
	ah = aF
	ai = 0
	goto k
n:
	cR = 0
	goto I
b:
	cO = m.G5
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if cP <= 1073741823 {
		goto aq
	}
	aO = cO
	aP = b
	F = v
	goto w
J:
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	v = cN
	goto b
al:
	bj = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[129])))
	aw = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[158])))
	dv = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, du, aw, dv)
	a = m.M
	if I == 0 {
		goto ar
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		p = I
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bk + 1
	p = I
K:
	dz = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[159])))
	dA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bo == 0 {
		goto as
	}
	dB = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, p, bn)
	a = m.M
	h = dB
at:
	if h != 0 {
		goto au
	}
	bp = 0
	B = p
	C = bp
	D = 2421
	E = bp
	goto d
an:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto av
	}
	dp = m.G16
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bb, dq)
	a = m.M
	if dr == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bc = Fn11645(m, au)
	a = m.M
	if bc == 0 {
		goto G
	}
	x = bc
	goto C
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(X)))
	if !(bh <= 1073741823) {
		v = 0
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bi
	av = 0
	if bi == av {
		cM = X
		cN = av
		goto J
	}
	v = av
	goto b
ar:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto L
	}
	dw = m.G16
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bl, dx)
	a = m.M
	if dy != 0 {
		goto aw
	}
	d = b
	e = W
	f = 2421
	goto a
L:
	bm = Fn11645(m, aw)
	a = m.M
	if bm != 0 {
		p = bm
		goto K
	}
	d = b
	e = W
	f = 2421
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
as:
	dC = m.Env.PyObject_GetAttr(m, p, bn)
	a = m.M
	h = dC
	goto at
au:
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto M
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bs + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	bt = 0
	o = m.Env.PyObject_VectorcallMethod(m, dE, b+16, int32(-2147483646), bt)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto o
	}
	ax = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		bw = ax
		goto ay
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv
ay:
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if o == 0 {
		d = b
		e = bt
		f = 2421
		goto a
	}
	dF = m.G9
	if o == dF {
		goto N
	}
	dG = m.G10
	if o == dG {
		goto N
	}
	dH = m.G5
	if o != dH {
		goto az
	}
N:
	dI = m.G9
	bA = base.B2i32(o == dI)
aA:
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	if bA != 0 {
		goto aB
	}
	v = 0
	goto b
az:
	by = 0
	bz = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if by <= bz {
		bA = bz
		goto aA
	}
	ab = o
	ac = by
	ad = 2421
	goto f
aB:
	dJ = m.G9
	if l3 == dJ {
		goto P
	}
	dK = m.G10
	if l3 == dK {
		goto P
	}
	dL = m.G5
	if l3 != dL {
		goto aC
	}
P:
	dM = m.G9
	bF = base.B2i32(l3 == dM)
aD:
	if bF == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bG {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bG + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	bH = 0
	Y = m.Env.PyObject_VectorcallMethod(m, dO, b+16, int32(-2147483645), bH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bI {
		goto Q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bJ
	if bJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
Q:
	if Y != 0 {
		goto aF
	}
	d = b
	e = bH
	f = 2423
	goto a
aC:
	bD = 0
	bE = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if bD <= bE {
		bF = bE
		goto aD
	}
	d = b
	e = bD
	f = 2422
	goto a
g:
	bM = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[129])))
	ay = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[158])))
	dQ = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dP, ay, dQ)
	a = m.M
	if J == 0 {
		goto aG
	}
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		q = J
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bN + 1
	q = J
R:
	dU = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[164])))
	dV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bR == 0 {
		goto aH
	}
	dW = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, q, bQ)
	a = m.M
	r = dW
aI:
	if r != 0 {
		goto aJ
	}
	az = 0
	aj = q
	ak = az
	al = az
	am = 2424
	an = az
	goto y
aF:
	bK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bK {
		goto g
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bL
	if bL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto g
aG:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aK
	}
	dR = m.G16
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, bO, dS)
	a = m.M
	if dT == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bP = Fn11645(m, ay)
	a = m.M
	if bP == 0 {
		goto m
	}
	q = bP
	goto R
aH:
	dX = m.Env.PyObject_GetAttr(m, q, bQ)
	a = m.M
	r = dX
	goto aI
aJ:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto S
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	dY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dZ = m.G21
	if dY == dZ {
		goto aL
	}
	y = 0
	bY = b + 20
	K = r
	bZ = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	z = Fn11635(m, K, bY, bZ)
	a = m.M
	if y == 0 {
		goto p
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b0 {
		goto p
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b1
	if b1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b2 {
		goto T
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b3
	if b3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	if z == 0 {
		goto m
	}
	c = m.Env.PySequence_List(m, z)
	a = m.M
	if c != 0 {
		goto aN
	}
	ab = z
	ac = 0
	ad = 2424
	goto f
aL:
	aA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bU {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bU + 1
aO:
	bV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bV {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bV + 1
aP:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto U
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	y = aB
	bY = b + 16
	K = aA
	bZ = 2
	goto aM
aN:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b4 {
		goto V
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b5
	if b5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	b6 = 0
	d0 = m.Env.PyList_Sort(m, c)
	a = m.M
	if !(b6 <= d0) {
		B = c
		C = 0
		D = 2424
		E = b6
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	if L == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= d1 {
		goto aQ
	}
	aa = 0
aR:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cK {
		v = aa
		goto b
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		v = aa
		goto b
	}
	cM = c
	cN = aa
	goto J
aQ:
	aC = 0
	N = aC
	aD = aC
	b7 = aC
aS:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(d2+aD)))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b8 + 1
aT:
	if N == 0 {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b9 {
		goto r
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ca
	if ca != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	cb = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[129])))
	aE = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[158])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aE, d4)
	a = m.M
	if O == 0 {
		goto aU
	}
	cc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cc {
		s = O
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cc + 1
	s = O
W:
	d8 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[159])))
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if cg == 0 {
		goto aV
	}
	ea = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, s, cf)
	a = m.M
	j = ea
aW:
	aF = 2426
	if j != 0 {
		goto aX
	}
	aJ = s
	aK = c
	aL = i
	aM = aF
	aN = 0
	goto l
aY:
	aa = i
	goto aR
aU:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto aZ
	}
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, cd, d6)
	a = m.M
	if d7 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	ce = Fn11645(m, aE)
	a = m.M
	if ce == 0 {
		goto H
	}
	s = ce
	goto W
aV:
	eb = m.Env.PyObject_GetAttr(m, s, cf)
	a = m.M
	j = eb
	goto aW
aX:
	ch = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ch {
		goto X
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ci
	if ci != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	cj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cj {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cj + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	u = m.Env.PyObject_VectorcallMethod(m, ed, b+16, int32(-2147483645), int32(0))
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ck {
		goto s
	}
	aG = ck + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		cm = aG
		goto a1
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl
a1:
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if u == 0 {
		ab = c
		ac = i
		ad = aF
		goto f
	}
	co = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[129])))
	aH = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[158])))
	ef = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aH, ef)
	a = m.M
	if P == 0 {
		goto a2
	}
	cp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cp {
		t = P
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cp + 1
	t = P
Y:
	ej = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[159])))
	ek = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if ct == 0 {
		goto a3
	}
	el = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, t, cs)
	a = m.M
	k = el
a4:
	if k != 0 {
		goto a5
	}
	cR = t
	goto I
a2:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto a6
	}
	eg = m.G16
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, cq, eh)
	a = m.M
	if ei == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cr = Fn11645(m, aH)
	a = m.M
	if cr == 0 {
		goto n
	}
	t = cr
	goto Y
a3:
	em = m.Env.PyObject_GetAttr(m, t, cs)
	a = m.M
	k = em
	goto a4
a5:
	cu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cu {
		goto Z
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cv
	if cv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cw {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cw + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	A = m.Env.PyObject_VectorcallMethod(m, eo, b+16, int32(-2147483645), int32(0))
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto t
	}
	aI = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		cz = aI
		goto a8
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cy {
		goto t
	}
	cz = cy
a8:
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if A == 0 {
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if cB != 0 {
		goto a9
	}
	cC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cC + 35271
	ep = m.G13
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, cC+57119, b)
	a = m.M
ba:
	ae = 0
	af = u
	Q = c
	ag = i
	ah = 2425
	ai = A
	goto k
bb:
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cD {
		goto aa
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cE
	if cE != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cF {
		goto ab
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cG
	if cG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	cH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cH {
		goto ac
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cI
	if cI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ac:
	cJ = b7 + 1
	es = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cJ < es {
		N = i
		aD = aD + 4
		b7 = cJ
		goto aS
	}
	goto aY
a9:
	Z = Fn12007(m, cB, l1, u, A)
	a = m.M
	if Z != 0 {
		goto bb
	}
	goto ba
aq:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cP + 1
	aO = cQ
	aP = b
	F = v
	goto w
}
