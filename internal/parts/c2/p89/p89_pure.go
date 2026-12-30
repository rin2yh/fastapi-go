//go:build !arm64 && !amd64

package p89

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p88"
	"unsafe"
)

func Fn279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cE, b, w, cF, aa, ab, aE, ac, aF, ad, aG, ae, aH, af, aI, ag int32
	var aJ, ah, cG, cH, aK, cI, x, aL, ai, aM, cJ, y, aN, aj, aO, cK int32
	var aP, cL, aQ, ak, aR, cM, aS, cN, aT, al, aU, cO, aV, cP, aW, am int32
	var cQ, z, cR, cS, cT, A, aX, aY, d, B, aZ, a0, C, a1, a2, a3 int32
	var D, a4, a5, a6, a7, E, a8, a9, ba, bb, bc, F, bd, an, ao, ap int32
	var aq, ar, as, be, cU, G, bf, at, cV, H, bg, au, cW, bh, cX, bi int32
	var av, cY, bj, cZ, bk, aw, c0, bl, c1, bm, p, c, I, J, K, c2 int32
	var bn, bo, c3, c4, bp, l, c5, bq, br, bs, c6, c7, c8, L, bt, bu int32
	var N, bv, bw, O, bx, by, P, bz, bA, Q, bB, bC, bD, bE, c9, ax int32
	var da, q, bF, bG, db, dc, dd, bH, g, de, bI, df, bJ, dg, dh, i int32
	var R, bK, di, dj, ay, az, bL, bM, bN, bO, n, r, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, j, bZ, dk, aA, dl, s, b0, b1, dm, dn int32
	var do, b2, b3, b4, h, dp, b5, dq, b6, dr, ds, k, S, b7, dt, du int32
	var aB, aC, b8, b9, ca, cb, o, t, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, e, f, cp, T, u, cq, cr, U, cs, ct, V int32
	var cu, cv, W, cw, cx, X, cy, cz, Y, cA, cB, Z, cC, cD, v int32
	var aD, dv, dw, dx int64
	_, _, _ = cT, c5, c8
	cE = m.G0
	b = cE - 128
	m.G0 = b
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	w = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cF
	dv = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dx
	if l3 == 0 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto e
	}
	if aa == 0 {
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
		goto y
	case 6:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 39469
	c5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto U
	}
	bq = l + 4536
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	if l2 < 1 {
		goto W
	}
	br = 6
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = br
	if l2 < 1 {
		goto Y
	}
	bs = l + 21106
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	c6 = m.G13
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, l+104387, b)
	a = m.M
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L == 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bt {
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bu
	if bu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bv {
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bw
	if bw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bx {
		goto h
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = by
	if by != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	bD = m.G1
	Fn225(m, bD+39456, 962, bD+2828)
	a = m.M
	v = 0
c:
	m.G0 = b + 128
	return v
z:
	cq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cq {
		goto A
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cr
	if cr != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto k
	}
	cs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cs {
		goto k
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ct
	if ct != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cu {
		goto l
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cv
	if cv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto m
	}
	cw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cw {
		goto m
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cx
	if cx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cy {
		goto n
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cz
	if cz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Y == 0 {
		goto o
	}
	cA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cA {
		goto o
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cB
	if cB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Z == 0 {
		v = u
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cC {
		v = u
		goto c
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cD
	if cD != 0 {
		v = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	v = u
	goto c
a:
	cp = m.G1
	Fn225(m, cp+39456, e, cp+2828)
	a = m.M
	T = f
	u = bo
	goto z
aa:
	if bp != 0 {
		j = c
		goto B
	}
	bE = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[7])))
	ax = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[8])))
	da = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, c9, ax, da)
	a = m.M
	if q == 0 {
		goto ab
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		g = q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bF + 1
	g = q
C:
	de = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[10])))
	df = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bJ == 0 {
		goto ac
	}
	dg = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, g, bI)
	a = m.M
	i = dg
ad:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto ae
	}
	if 1073741823 < R {
		goto D
	}
	bK = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	di = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dj = m.G22
	if di == dj {
		goto af
	}
	n = 0
	r = i
	bP = b + 100
	bQ = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	bR = 0
	bS = Fn236(m, r, bP, bQ, bR)
	a = m.M
	if n == bR {
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		goto p
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bV {
		goto E
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bW
	if bW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if bS != 0 {
		goto ah
	}
	e = 969
	f = c
	goto a
d:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
ai:
	bo = 0
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[6])))
	bp = m.Env.PySequence_Contains(m, p, c4)
	a = m.M
	if bo <= bp {
		goto aa
	}
	e = 968
	f = c
	goto a
s:
	d = 0
	switch l2 + -1 {
	case 0:
		an = d
		ao = d
		ap = d
		aq = d
		ar = d
		goto F
	case 1:
		a9 = d
		ba = d
		bb = d
		bc = d
		goto G
	case 2:
		a5 = d
		a6 = d
		a7 = d
		goto H
	case 3:
		a2 = d
		a3 = d
		goto I
	case 4:
		a0 = d
		goto J
	case 5:
		goto aj
	default:
		goto T
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
t:
	ah = 0
	cG = m.G1
	cH = Fn351(m, l3, l1+l2<<2, b+96, ah, b+64, l2, aa, cG+39469, ah)
	a = m.M
	if cH < ah {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aK != 0 {
		ai = aK
		goto ak
	}
	cI = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[4])))
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aL + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	ai = x
ak:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aM != 0 {
		aj = aM
		goto am
	}
	cJ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[5])))
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aj = y
am:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aO != 0 {
		ak = aO
		goto ao
	}
	cK = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < aP {
		goto ap
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = aP + 1
ap:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	ak = aQ
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aR != 0 {
		al = aR
		goto aq
	}
	cM = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aS {
		goto ar
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = aS + 1
ar:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	al = aT
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aU != 0 {
		am = aU
		goto as
	}
	cO = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < aV {
		goto at
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = aV + 1
at:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	am = aW
as:
	if l2 != 0 {
		p = ai
		c = ak
		I = aj
		J = al
		K = am
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cQ != 0 {
		p = ai
		c = ak
		I = aj
		J = al
		K = am
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 39469
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 104795
	cR = m.G13
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, z+104387, b+32)
	a = m.M
	goto e
u:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aJ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aJ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	goto t
v:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aI {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aI + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	goto u
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	goto v
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aG {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aG + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	goto w
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aF {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aF + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	goto x
S:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aE {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aE + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	goto y
F:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < be {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = be + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	if an != 0 {
		at = an
		goto aB
	}
	cU = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[4])))
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bf + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	at = G
aB:
	if ap != 0 {
		au = ap
		goto aD
	}
	cV = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[5])))
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bg + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	au = H
aD:
	if ao != 0 {
		av = ao
		goto aF
	}
	cW = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < bh {
		goto aG
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = bh + 1
aG:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bi
	av = bi
aF:
	if aq != 0 {
		aw = aq
		goto aH
	}
	cY = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < bj {
		goto aI
	}
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bj + 1
aI:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	aw = bk
aH:
	if ar != 0 {
		p = at
		c = av
		I = au
		J = aw
		K = ar
		goto d
	}
	c0 = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < bl {
		goto aJ
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = bl + 1
aJ:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bm
	p = at
	c = av
	I = au
	J = aw
	K = bm
	goto d
G:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bd + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	an = F
	ao = bb
	ap = bc
	aq = ba
	ar = a9
	goto F
H:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	a9 = a5
	ba = a6
	bb = a7
	bc = E
	goto G
I:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a4 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	a5 = a2
	a6 = a3
	a7 = D
	goto H
J:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a1 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	a2 = a0
	a3 = C
	goto I
aj:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	a0 = B
	goto J
U:
	bq = l + 5039
	goto V
W:
	br = 1
	goto X
Y:
	bs = l + 104795
	goto Z
K:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	e = cn
	f = co
	goto a
q:
	dp = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[9])))
	dq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if b6 == 0 {
		goto aP
	}
	dr = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, h, b5)
	a = m.M
	k = dr
aQ:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if k == 0 {
		goto aR
	}
	if 1073741823 < S {
		goto L
	}
	b7 = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b7
	if b7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	dt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	du = m.G22
	if dt == du {
		goto aS
	}
	o = 0
	t = k
	cc = b + 96 | 4
	cd = -2147483642
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	ce = 0
	cf = Fn236(m, t, cc, cd, ce)
	a = m.M
	if o == ce {
		goto r
	}
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto r
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ci {
		goto M
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cj
	if cj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	if cf == 0 {
		goto aU
	}
	T = j
	u = cf
	goto z
ae:
	if R <= 1073741823 {
		goto aV
	}
	e = 969
	f = c
	goto a
B:
	bZ = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[7])))
	aA = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[8])))
	dl = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, dk, aA, dl)
	a = m.M
	if s == 0 {
		goto aW
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b0 {
		h = s
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b0 + 1
	h = s
	goto q
ab:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto N
	}
	db = m.G17
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bG, dc)
	a = m.M
	if dd != 0 {
		goto aX
	}
	e = 969
	f = c
	goto a
N:
	bH = Fn244(m, ax)
	a = m.M
	if bH != 0 {
		g = bH
		goto C
	}
	e = 969
	f = c
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
ac:
	dh = m.Env.PyObject_GetAttr(m, g, bI)
	a = m.M
	i = dh
	goto ad
af:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bL {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bL + 1
aY:
	bM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bM {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bM + 1
aZ:
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	n = az
	r = ay
	bP = b + 96
	bQ = 2
	goto ag
ah:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto P
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	j = bS
	goto B
aW:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto Q
	}
	dm = m.G17
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, b1, dn)
	a = m.M
	if do != 0 {
		goto a0
	}
	e = 970
	f = j
	goto a
Q:
	b2 = Fn244(m, aA)
	a = m.M
	if b2 != 0 {
		h = b2
		goto q
	}
	e = 970
	f = j
	goto a
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aV:
	b3 = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	b4 = 969
	if b3 != 0 {
		e = b4
		f = c
		goto a
	}
	cm = g
	cn = b4
	co = c
	goto K
aP:
	ds = m.Env.PyObject_GetAttr(m, h, b5)
	a = m.M
	k = ds
	goto aQ
aR:
	if S <= 1073741823 {
		goto a1
	}
	e = 970
	f = j
	goto a
aS:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b8 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b8 + 1
a2:
	b9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b9 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b9 + 1
a3:
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	o = aC
	t = aB
	cc = b + 96
	cd = 7
	goto aT
aU:
	e = 970
	f = j
	goto a
a1:
	ck = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	cl = 970
	if ck != 0 {
		e = cl
		f = j
		goto a
	}
	cm = h
	cn = cl
	co = j
	goto K
}
func Fn828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cs, b, aF, ct, O, aG, ag, aH, ah, aI, ai, cu, cv, aj, aJ, ak int32
	var aK, P, cw, cx, cy, al, cz, cA, aL, am, an, aM, cB, aN, aO, ao int32
	var p, q, cC, cD, cE, cF, aP, cG, aQ, ap, g, cH, aR, cI, cJ, i int32
	var aS, cK, aT, cL, aU, cM, cN, c, aV, aW, aX, cO, cP, B, C, aY int32
	var aZ, aq, ar, a0, a1, Q, k, n, R, a2, r, a3, a4, a5, a6, as int32
	var h, a7, a8, cQ, cR, cS, cT, a9, ba, bb, bc, bd, cU, at, be, S int32
	var cV, cW, cX, bf, s, cY, cZ, D, bg, bh, au, c0, c1, E, bi, bj int32
	var bk, av, bl, bm, bn, bo, bp, c2, aw, c3, F, bq, br, c4, c5, c6 int32
	var bs, j, c7, c8, ax, ay, bt, bu, bv, bw, bx, t, G, by, bz, d int32
	var bA, bB, bC, bD, bE, bF, c9, da, H, I, bG, bH, az, aA, bI, bJ int32
	var l, o, T, U, bK, u, bL, bM, bN, bO, bP, J, bQ, bR, db, dc int32
	var v, bS, bT, bU, bV, V, bW, bX, bY, bZ, b0, dd, de, b1, b2, b3 int32
	var W, X, Y, b4, b5, K, w, x, y, b6, b7, b8, b9, aB, aC, aD int32
	var e, f, ca, Z, cb, cc, cd, ce, aa, z, aE, cf, cg, ch, ci, A int32
	var ab, cj, ck, ac, cl, cm, L, ad, df, dg, dh, ae, cn, co, af, cp int32
	var cq, cr, N int32
	var di int64
	_, _ = cy, dh
	cs = m.G0
	b = cs - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aF = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	di = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = di
	if l3 == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto c
	}
	if O == 0 {
		goto p
	}
	aG = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto q
	case 2:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 51209
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 21106
	cw = m.G13
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, P+104387, b)
	a = m.M
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cp {
		goto g
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cq
	if cq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
g:
	cr = m.G1
	Fn702(m, cr+51181, 152, cr+1578)
	a = m.M
	N = 0
e:
	m.G0 = b + 80
	return N
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == 0 {
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cn {
		goto d
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = co
	if co != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 51209
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 21106
	df = m.G13
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, ad+104387, b+32)
	a = m.M
	goto c
U:
	L = p + 2
	goto b
V:
	L = p + 3
	goto b
f:
	cG = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[13])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aR == 0 {
		goto W
	}
	cI = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, g, aQ)
	a = m.M
	i = cI
X:
	if i != 0 {
		goto Y
	}
	aS = m.G1
	Fn702(m, aS+51181, 154, aS+1578)
	a = m.M
	A = 0
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cj {
		goto h
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ck
	if ck != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		N = A
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cl {
		N = A
		goto e
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cm
	if cm != 0 {
		N = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	N = A
	goto e
s:
	aL = (2 - l2) & 3
	if aL == 0 {
		ao = l2
		goto Z
	}
	am = l2
	an = b + 72 + l2<<2
	aM = aL
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if cB == 0 {
		L = am
		goto b
	}
	aN = am + 1
	aO = aM + -1
	if aO != 0 {
		am = aN
		an = an + 4
		aM = aO
		goto aa
	}
	ao = aN
Z:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = ao
	q = b + 72 + ao<<2
ab:
	cC = *(*int32)(unsafe.Add(a, uint32(q)))
	if cC == 0 {
		L = p
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cD != 0 {
		goto ac
	}
	L = p + 1
	goto b
R:
	al = 0
	cz = m.G1
	cA = Fn785(m, l3, aG, b+56, al, b+72, l2, O, cz+51209, al)
	a = m.M
	if cA < al {
		goto c
	}
	goto s
p:
	if l2 != 2 {
		goto T
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	goto f
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = 0
	cu = m.G1
	cv = Fn785(m, l3, aG, b+56, ai, b+72, l2, O, cu+51209, ai)
	a = m.M
	if cv < ai {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
S:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	goto q
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cE == 0 {
		goto U
	}
	cF = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cF == 0 {
		goto V
	}
	aP = p + 4
	if aP != 2 {
		p = aP
		q = q + 16
		goto ab
	}
	goto f
W:
	cJ = m.Env.PyObject_GetAttr(m, g, aQ)
	a = m.M
	i = cJ
	goto X
Y:
	cK = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[14])))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if aU == 0 {
		goto ah
	}
	cM = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, i, aT)
	a = m.M
	c = cM
ai:
	if c != 0 {
		goto aj
	}
	Z = i
	cb = 154
ak:
	cc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cc {
		goto t
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cd
	if cd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	ce = m.G1
	Fn702(m, ce+51181, cb, ce+1578)
	a = m.M
	aa = 0
	if c == aa {
		A = aa
		goto r
	}
	z = aa
	aE = aa
u:
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto v
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if z == 0 {
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ch {
		goto i
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ci
	if ci != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = aE
	goto r
ah:
	cN = m.Env.PyObject_GetAttr(m, i, aT)
	a = m.M
	c = cN
	goto ai
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aX + 1
al:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = m.G22
	if cO == cP {
		goto am
	}
	Q = b + 60
	k = 0
	n = c
	R = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	a2 = 0
	r = Fn701(m, n, Q, R, a2)
	a = m.M
	if k == a2 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if r != 0 {
		goto an
	}
	e = 0
	f = 155
a:
	ca = m.G1
	Fn702(m, ca+51181, f, ca+1578)
	a = m.M
	z = e
	aE = 0
	goto u
am:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aY + 1
ao:
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ + 1
ap:
	aq = 2
	ar = b + 56
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		Q = ar
		k = C
		n = B
		R = aq
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		Q = ar
		k = C
		n = B
		R = aq
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Q = ar
	k = C
	n = B
	R = aq
	goto j
an:
	as = 0
	h = Fn817(m, r, as, as)
	a = m.M
	if h != 0 {
		goto aq
	}
	K = r
	w = 0
	x = as
	y = 155
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b6 {
		goto z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b7
	if b7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	if x == 0 {
		e = w
		f = y
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b8 {
		e = w
		f = y
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b9
	if b9 != 0 {
		e = w
		f = y
		goto a
	}
	aB = w
	aC = x
	aD = y
A:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	e = aB
	f = aD
	goto a
aq:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	cQ = m.G12
	if h == cQ {
		goto C
	}
	cR = m.G11
	if h == cR {
		goto C
	}
	cS = m.G5
	if h != cS {
		goto ar
	}
C:
	cT = m.G12
	bb = base.B2i32(h == cT)
as:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if bb == 0 {
		goto at
	}
	cU = m.G1
	at = 0
	be = 156
	S = m.Env.PyObject_Repr(m, ap)
	a = m.M
	if S == at {
		e = at
		f = be
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[15])))
	cW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cX = m.G25
	if cW == cX {
		s = S
		goto au
	}
	bf = Fn829(m, S, cV)
	a = m.M
	if bf == 0 {
		e = at
		f = be
		goto a
	}
	s = bf
au:
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[16])))
	D = m.Env.PyUnicode_Concat(m, cZ, s)
	a = m.M
	if D != 0 {
		goto av
	}
	Z = s
	cb = 156
	goto ak
E:
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b4 {
		e = W
		f = Y
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b5
	if b5 == 0 {
		aB = W
		aC = X
		aD = Y
		goto A
	}
	e = W
	f = Y
	goto a
ar:
	a9 = 0
	ba = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if a9 <= ba {
		bb = ba
		goto as
	}
	W = a9
	X = h
	Y = 155
	goto E
at:
	bp = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[17])))
	aw = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[18])))
	c3 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c2, aw, c3)
	a = m.M
	if F == 0 {
		goto aw
	}
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bq {
		j = F
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bq + 1
	j = F
F:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c8 = m.G22
	if c7 == c8 {
		goto ax
	}
	bx = b + 60
	t = 0
	G = j
	by = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	bz = 0
	d = Fn701(m, G, bx, by, bz)
	a = m.M
	if t == bz {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	if d == 0 {
		goto m
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bE + 1
az:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bF + 1
aA:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = m.G22
	if c9 == da {
		goto aB
	}
	l = 0
	o = c
	T = b + 60
	U = -2147483647
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	bK = 0
	u = Fn701(m, o, T, U, bK)
	a = m.M
	if l == bK {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto o
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bN {
		goto H
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bO
	if bO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	bP = 158
	if u != 0 {
		goto aC
	}
	K = d
	w = d
	x = 0
	y = bP
	goto y
av:
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	c0 = m.G26
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	E = Fn701(m, c1, b+60, -2147483647, au)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	bk = 156
	if E == 0 {
		e = au
		f = bk
		goto a
	}
	av = 0
	Fn735(m, E, av, av)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		e = av
		f = bk
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	bn = 0
	bo = 156
	if bm != 0 {
		e = bn
		f = bo
		goto a
	}
	aB = bn
	aC = E
	aD = bo
	goto A
m:
	e = 0
	f = 157
	goto a
aw:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto aD
	}
	c4 = m.G17
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, br, c5)
	a = m.M
	if c6 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bs = Fn709(m, aw)
	a = m.M
	if bs == 0 {
		goto m
	}
	j = bs
	goto F
ax:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bt {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bt + 1
aE:
	bu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bu {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bu + 1
aF:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bx = b + 56
	t = ay
	G = ax
	by = 2
	goto ay
aB:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bG {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bG + 1
aG:
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bH {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bH + 1
aH:
	az = 2
	aA = b + 56
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		l = I
		o = H
		T = aA
		U = az
		goto n
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		l = I
		o = H
		T = aA
		U = az
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = I
	o = H
	T = aA
	U = az
	goto n
aC:
	J = Fn817(m, u, 1, 0)
	a = m.M
	if J == 0 {
		K = d
		w = d
		x = u
		y = bP
		goto y
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto L
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	v = m.Env.PyObject_VectorcallMethod(m, dc, b+56, int32(-2147483646), int32(0))
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	if v == 0 {
		e = d
		f = 158
		goto a
	}
	V = Fn812(m, v, ap)
	a = m.M
	if V == 0 {
		W = d
		X = v
		Y = 158
		goto E
	}
	bW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bW {
		goto O
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bX
	if bX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto P
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b0 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	b1 = m.Env.PyObject_VectorcallMethod(m, de, b+56, int32(-2147483646), int32(0))
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		goto Q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	if b1 != 0 {
		z = V
		aE = b1
		goto u
	}
	e = V
	f = 159
	goto a
}
func Fn1059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cr, b, aJ, cs, ab, aK, an, aL, ao, aM, ct, cu, ap, aN, aq, aO int32
	var ac, cv, cw, cx, cy, cz, aP, ar, as, aQ, cA, aR, aS, at, n, o int32
	var cB, cC, cD, cE, aT, cF, aU, ad, p, cG, aV, cH, cI, k, ae, cJ int32
	var cK, aW, aX, aY, aZ, cL, au, cM, C, a0, a1, cN, cO, cP, a2, cQ int32
	var a3, cR, a4, cS, cT, e, cU, cV, cW, cX, a5, a6, a7, a8, a9, cY int32
	var cZ, ba, c0, bb, c1, av, c2, D, bc, bd, c3, c4, c5, be, c6, aw int32
	var c7, E, bf, bg, c8, c9, da, bh, bi, db, ax, dc, F, bj, bk, dd int32
	var de, df, bl, f, l, dg, bm, dh, di, dj, dk, q, bn, bo, r, bp int32
	var bq, br, bs, dl, dm, af, bt, bu, bv, g, bw, dn, ay, do, G, bx int32
	var by, dp, dq, dr, bz, h, ds, dt, az, aA, bA, bB, bC, bD, H, s int32
	var bE, bF, du, dv, t, bG, bH, bI, bJ, bK, ag, bL, bM, bN, bO, i int32
	var bP, dw, aB, dx, I, bQ, bR, dy, dz, dA, bS, j, dB, dC, aC, aD int32
	var bT, bU, bV, bW, J, bX, u, bY, dD, dE, v, bZ, b0, b1, b2, b3 int32
	var b4, ah, b5, b6, b7, b8, aE, aF, aG, aH, K, L, N, b9, ca, O int32
	var P, Q, aI, w, x, y, z, cb, cc, R, S, T, U, V, W, cd int32
	var ce, X, Y, A, B, cf, cg, c, ch, d, ai, ci, cj, aj, ck, cl int32
	var Z, ak, dF, dG, dH, al, cm, cn, am, co, cp, cq, aa int32
	var dI int64
	_, _, _ = cx, dj, dH
	cr = m.G0
	b = cr - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aJ = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cs
	dI = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dI
	if l3 == 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto d
	}
	if ab == 0 {
		goto t
	}
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto u
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac + 4532
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac + 21106
	cv = m.G13
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, ac+104387, b+16)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am == 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < co {
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cp
	if cp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
h:
	cq = m.G1
	Fn886(m, cq+4516, 541, cq+2447)
	a = m.M
	aa = 0
f:
	m.G0 = b + 96
	return aa
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == 0 {
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cm {
		goto e
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cn
	if cn != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 4532
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 21106
	dF = m.G13
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, ak+104387, b+48)
	a = m.M
	goto d
X:
	Z = n + 2
	goto c
Y:
	Z = n + 3
	goto c
g:
	cF = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[23])))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if aV == 0 {
		goto Z
	}
	cH = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, p, aU)
	a = m.M
	k = cH
aa:
	if k != 0 {
		goto ab
	}
	c = 542
a:
	ch = m.G1
	Fn886(m, ch+4516, c, ch+2447)
	a = m.M
	d = 0
b:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == 0 {
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ci {
		goto i
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cj
	if cj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		aa = d
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ck {
		aa = d
		goto f
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cl
	if cl != 0 {
		aa = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	aa = d
	goto f
v:
	aP = (2 - l2) & 3
	if aP == 0 {
		at = l2
		goto ac
	}
	ar = l2
	as = b + 72 + l2<<2
	aQ = aP
ad:
	cA = *(*int32)(unsafe.Add(a, uint32(as)))
	if cA == 0 {
		Z = ar
		goto c
	}
	aR = ar + 1
	aS = aQ + -1
	if aS != 0 {
		ar = aR
		as = as + 4
		aQ = aS
		goto ad
	}
	at = aR
ac:
	if uint32(l2+1) < 3 {
		goto g
	}
	n = at
	o = b + 72 + at<<2
ae:
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if cB == 0 {
		Z = n
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cC != 0 {
		goto af
	}
	Z = n + 1
	goto c
U:
	cy = m.G1
	cz = Fn978(m, l3, aK, b+80, b+72, l2, ab, cy+4532)
	a = m.M
	if cz < 0 {
		goto d
	}
	goto v
t:
	if l2 != 2 {
		goto W
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aN {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aN + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aO {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aO + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	goto g
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	ct = m.G1
	cu = Fn978(m, l3, aK, b+80, b+72, l2, ab, ct+4532)
	a = m.M
	if cu < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
V:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	goto u
af:
	cD = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cD == 0 {
		goto X
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cE == 0 {
		goto Y
	}
	aT = n + 4
	if aT != 2 {
		n = aT
		o = o + 16
		goto ae
	}
	goto g
Z:
	cI = m.Env.PyObject_GetAttr(m, p, aU)
	a = m.M
	k = cI
	goto aa
ab:
	ae = 0
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[24])))
	aW = Fn1057(m, k, cK)
	a = m.M
	if ae <= aW {
		goto ak
	}
	aG = k
	aH = 542
w:
	K = aG
	L = 0
	N = aH
x:
	b9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b9 {
		O = ae
		P = L
		Q = N
		goto j
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ca
	if ca != 0 {
		O = ae
		P = L
		Q = N
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	O = ae
	P = L
	Q = N
j:
	aI = 0
	if P == aI {
		R = O
		S = aI
		T = Q
		goto k
	}
	w = O
	x = aI
	y = P
	z = Q
l:
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cb {
		R = w
		S = x
		T = z
		goto k
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cc
	if cc != 0 {
		R = w
		S = x
		T = z
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	R = w
	S = x
	T = z
k:
	if R == 0 {
		X = S
		Y = T
		goto m
	}
	U = R
	V = S
	W = T
y:
	cd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cd {
		X = V
		Y = W
		goto m
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ce
	if ce != 0 {
		X = V
		Y = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	X = V
	Y = W
m:
	if X == 0 {
		c = Y
		goto a
	}
	A = X
	B = Y
n:
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cf {
		c = B
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cg
	if cg != 0 {
		c = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	c = B
	goto a
ak:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto z
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if aW == 0 {
		goto al
	}
	aZ = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[25])))
	au = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[26])))
	cM = *(*int32)(unsafe.Add(a, uint32(au)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cL, au, cM)
	a = m.M
	if C == 0 {
		goto am
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		d = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a0 + 1
	d = C
	goto b
al:
	cQ = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[27])))
	cR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if a4 == 0 {
		goto an
	}
	cS = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, p, a3)
	a = m.M
	e = cS
ao:
	if e != 0 {
		goto ap
	}
	c = 544
	goto a
am:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto A
	}
	cN = m.G17
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, a1, cO)
	a = m.M
	if cP != 0 {
		goto aq
	}
	c = 543
	goto a
A:
	a2 = Fn899(m, au)
	a = m.M
	if a2 != 0 {
		d = a2
		goto b
	}
	c = 543
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
an:
	cT = m.Env.PyObject_GetAttr(m, p, a3)
	a = m.M
	e = cT
	goto ao
ap:
	cU = m.G12
	if e == cU {
		goto B
	}
	cV = m.G11
	if e == cV {
		goto B
	}
	cW = m.G5
	if e != cW {
		goto ar
	}
B:
	cX = m.G12
	a7 = base.B2i32(e == cX)
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if a7 == 0 {
		goto at
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[28])))
	ba = Fn1003(m, ad, cZ)
	a = m.M
	if 0 <= ba {
		goto au
	}
	c = 545
	goto a
ar:
	a5 = 0
	a6 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a5 <= a6 {
		a7 = a6
		goto as
	}
	K = e
	L = a5
	N = 544
	goto x
D:
	aG = i
	aH = 546
	goto w
o:
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	d = aE
	goto b
p:
	bP = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[25])))
	aB = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[29])))
	dx = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dw, aB, dx)
	a = m.M
	if I == 0 {
		goto av
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bQ {
		j = I
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ + 1
	j = I
E:
	dB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dC = m.G22
	if dB == dC {
		goto aw
	}
	J = j
	bX = b + 84
	u = 0
	bY = -2147483646
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dE
	v = Fn895(m, J, bX, bY)
	a = m.M
	if u == 0 {
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bZ {
		goto q
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b0
	if b0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto F
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	b3 = 546
	if v == 0 {
		aG = i
		aH = b3
		goto w
	}
	b4 = 0
	ah = Fn997(m, i, v, b4)
	a = m.M
	if ah == b4 {
		K = i
		L = v
		N = b3
		goto x
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b5 {
		goto G
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	if b6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b7 {
		d = ah
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b8
	if b8 != 0 {
		d = ah
		goto b
	}
	aE = ah
	aF = v
	goto o
r:
	bw = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[25])))
	ay = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[29])))
	do = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dn, ay, do)
	a = m.M
	if G == 0 {
		goto ay
	}
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bx {
		h = G
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bx + 1
	h = G
H:
	ds = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dt = m.G22
	if ds == dt {
		goto az
	}
	H = h
	s = 0
	bE = b + 84
	bF = -2147483646
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dv
	t = Fn895(m, H, bE, bF)
	a = m.M
	if s == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto I
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	if t != 0 {
		goto aB
	}
	A = g
	B = 548
	goto n
at:
	bi = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[25])))
	ax = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[32])))
	dc = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, db, ax, dc)
	a = m.M
	if F == 0 {
		goto aC
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		f = F
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bj + 1
	f = F
J:
	l = m.Env.PyObject_Repr(m, ad)
	a = m.M
	if l != 0 {
		goto aD
	}
	U = f
	V = 0
	W = 550
	goto y
au:
	c0 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[25])))
	if ba == 0 {
		goto aE
	}
	c1 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[33])))
	c2 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, bb, av, c2)
	a = m.M
	if D == 0 {
		goto aF
	}
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		i = D
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bc + 1
	i = D
	goto p
aE:
	c6 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[34])))
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, bb, aw, c7)
	a = m.M
	if E == 0 {
		goto aG
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		g = E
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bf + 1
	g = E
	goto r
aF:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto K
	}
	c3 = m.G17
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, bd, c4)
	a = m.M
	if c5 != 0 {
		goto aH
	}
	c = 546
	goto a
K:
	be = Fn899(m, av)
	a = m.M
	if be != 0 {
		i = be
		goto p
	}
	c = 546
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aG:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto L
	}
	c8 = m.G17
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, bg, c9)
	a = m.M
	if da != 0 {
		goto aI
	}
	c = 548
	goto a
L:
	bh = Fn899(m, aw)
	a = m.M
	if bh != 0 {
		g = bh
		goto r
	}
	c = 548
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aC:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto M
	}
	dd = m.G17
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bk, de)
	a = m.M
	if df != 0 {
		goto aJ
	}
	c = 550
	goto a
M:
	bl = Fn899(m, ax)
	a = m.M
	if bl != 0 {
		f = bl
		goto J
	}
	c = 550
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aD:
	dg = m.G5
	if l == dg {
		bm = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bm + 53409
		dh = m.G4
		di = *(*int32)(unsafe.Add(a, uint32(dh)))
		dj = m.Env.PyErr_Format(m, di, bm+104551, b)
		a = m.M
		dk = m.G5
		w = f
		x = 0
		y = dk
		z = 550
		goto l
	}
	q = m.Env.PyUnicode_AsASCIIString(m, l)
	a = m.M
	if q == 0 {
		O = f
		P = l
		Q = 550
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	r = m.Env.PyNumber_Add(m, f, q)
	a = m.M
	if r == 0 {
		U = f
		V = q
		W = 550
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto O
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto P
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[35])))
	af = m.Env.PyNumber_Add(m, r, dm)
	a = m.M
	if af == 0 {
		bt = 0
		w = bt
		x = bt
		y = r
		z = 550
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bu {
		d = af
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bv
	if bv != 0 {
		d = af
		goto b
	}
	aE = af
	aF = r
	goto o
ay:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto Q
	}
	dp = m.G17
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, by, dq)
	a = m.M
	if dr != 0 {
		goto aK
	}
	A = g
	B = 548
	goto n
Q:
	bz = Fn899(m, ay)
	a = m.M
	if bz != 0 {
		h = bz
		goto H
	}
	A = g
	B = 548
	goto n
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
az:
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bA + 1
aL:
	bB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bB {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bB + 1
aM:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto R
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	H = az
	s = aA
	bE = b + 80
	bF = 3
	goto aA
aB:
	bK = 0
	ag = Fn997(m, g, t, bK)
	a = m.M
	if ag == 0 {
		w = bK
		x = g
		y = t
		z = 548
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		d = ag
		goto b
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bO
	if bO == 0 {
		aE = ag
		aF = t
		goto o
	}
	d = ag
	goto b
av:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto aN
	}
	dy = m.G17
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bR, dz)
	a = m.M
	if dA == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bS = Fn899(m, aB)
	a = m.M
	if bS == 0 {
		goto D
	}
	j = bS
	goto E
aw:
	aC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bT {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bT + 1
aO:
	bU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bU {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bU + 1
aP:
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	J = aC
	bX = b + 80
	u = aD
	bY = 3
	goto ax
}
func Fn2932(m *base.Module, l0 int32) int32 {
	a := m.M
	var b8, d, b9, am, ca, cb, cc, an, ao, J, W, ap, aq, ar, as, at int32
	var au, X, cd, ce, cf, cg, Y, av, Z, aw, ch, ax, aa, ci, ay, cj int32
	var az, aA, aB, aC, ab, aD, aE, ac, K, ad, ae, aF, ck, aG, aH, L int32
	var cl, N, cm, aI, aJ, aK, aL, aM, af, O, cn, aN, aO, ag, co, cp int32
	var cq, aP, cr, aQ, D, aR, aS, aT, aU, cs, ct, aV, cu, cv, cw, cx int32
	var ah, cy, cz, cA, cB, ai, cC, cD, aW, cE, cF, u, aX, cG, cH, aY int32
	var cI, cJ, o, aZ, cK, a0, v, cL, cM, cN, a1, a2, a3, a4, a5, cO int32
	var e, cP, p, a6, cQ, a7, w, cR, cS, cT, a8, a9, ba, bb, cU, cV int32
	var h, cW, cX, cY, cZ, bc, bd, be, bf, bg, bh, c0, c1, q, bi, c2 int32
	var bj, x, c3, c4, c5, bk, bl, bm, bn, bo, c6, c7, r, bp, c8, bq int32
	var y, c9, da, db, br, bs, bt, bu, z, dc, dd, l, f, bv, de, df int32
	var dg, E, dh, di, dj, dk, s, dl, F, A, bw, bx, by, bz, bA, bB int32
	var dm, dn, do, bC, bD, dp, dq, n, k, bE, bF, dr, ds, dt, G, du int32
	var dv, dw, dx, t, dy, H, B, bG, bH, bI, bJ, bK, bL, dz, dA, dB int32
	var bM, bN, C, bO, bP, dC, dD, dE, bQ, bR, bS, bT, bU, bV, P, Q int32
	var g, i, j, bW, bX, R, I, S, bY, bZ, T, U, aj, b0, b1, b2 int32
	var b, c, dF, b3, dG, dH, ak, b4, V, dI, b5, b6, dJ, dK, dL, dM int32
	var dN, dO, b7, al int32
	_, _, _ = ch, dl, dy
	b8 = m.G0
	d = b8 - 256
	m.G0 = d
	b9 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[36])))
	if am == 0 {
		goto G
	}
	if am != l0 {
		goto H
	}
	al = 0
k:
	m.G0 = d + 256
	return al
G:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = an + 1
I:
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[36]))) = l0
	J = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[37]))) = J
	W = 0
	if J != 0 {
		goto J
	}
	b = W
	c = 1
a:
	dF = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[36])))
	if b3 == 0 {
		goto K
	}
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[37])))
	if b^1|base.B2i32(dH == 0) != 0 {
		V = b3
		goto L
	}
	ak = m.G1
	Fn2941(m, ak+15371, c, ak+1112)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[36])))
	if b4 == 0 {
		goto c
	}
	V = b4
L:
	dI = m.G1
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[36]))) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b5 {
		goto c
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b6
	if b6 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
c:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[36])))
	if dO != 0 {
		goto M
	}
	b7 = -1
N:
	al = b7
	goto k
H:
	ca = m.G1
	cb = m.G6
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	m.Env.PyErr_SetString(m, cc, ca+100580)
	a = m.M
	al = -1
	goto k
J:
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ap {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ap + 1
O:
	aq = m.G1
	ar = m.Env.PyImport_AddModuleRef(m, aq+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[38]))) = ar
	if ar == 0 {
		b = W
		c = 1
		goto a
	}
	as = m.G1
	at = m.Env.PyImport_AddModuleRef(m, as+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[39]))) = at
	if at == 0 {
		b = W
		c = 1
		goto a
	}
	au = 0
	X = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[36])))
	ce = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[38])))
	cf = m.Env.PyObject_SetAttrString(m, cd, X+79008, ce)
	a = m.M
	if !(au <= cf) {
		b = au
		c = 1
		goto a
	}
	cg = m.G7
	Y = *(*int32)(unsafe.Add(a, uint32(cg)))
	if Y&-65536 == 51314688 {
		goto P
	}
	av = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(Y) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(Y)>>(uint(av)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z + 15376
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Z + 43003
	aw = d + 48
	ch = m.Env.PyOS_snprintf(m, aw, int32(200), Z+57353, d+av)
	a = m.M
	ax = 1
	aa = 0
	ci = m.Env.PyErr_WarnEx(m, aa, aw, ax)
	a = m.M
	if ci < aa {
		b = aa
		c = ax
		goto a
	}
P:
	ay = 0
	cj = m.G1
	az = m.Env.PyTuple_New(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[40]))) = az
	if az == 0 {
		b = ay
		c = 1
		goto a
	}
	aA = 0
	aB = m.G1
	aC = m.Env.PyBytes_FromStringAndSize(m, aB+104795, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[41]))) = aC
	if aC == 0 {
		b = aA
		c = 1
		goto a
	}
	ab = 0
	aD = m.G1
	aE = m.Env.PyUnicode_FromStringAndSize(m, aD+104795, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[42]))) = aE
	if aE == ab {
		b = ab
		c = 1
		goto a
	}
	ac = 0
	K = ac
	ad = ac
	ae = ac
Q:
	aF = m.G1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aF+267344+K))))
	aG = ck & 63
	aH = 0
	L = m.Env.PyUnicode_DecodeUTF8(m, aF+267472+ad, aG, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = L
	if L == aH {
		N = L
		goto l
	}
	if uint32(ae) < 5 {
		N = L
		goto l
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(d)+48))
	N = cl
l:
	if N != 0 {
		goto R
	}
	b = 0
	c = 1
	goto a
S:
	aK = m.G1
	aL = aK + 267472 + aI
	aM = m.Env.PyBytes_FromStringAndSize(m, aL, int32(18))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[43]))) = aM
	af = 1
	O = 0
	if aM == O {
		b = O
		c = af
		goto a
	}
	cn = m.G1
	aN = 18
	aO = m.Env.PyBytes_FromStringAndSize(m, aL+aN, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[44]))) = aO
	if aO == 0 {
		b = O
		c = af
		goto a
	}
	ag = 72
T:
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co+813988+ag)))
	cq = m.Env.PyObject_Hash(m, cp)
	a = m.M
	if cq == -1 {
		b = O
		c = af
		goto a
	}
	aP = ag + 4
	if aP != 204 {
		ag = aP
		goto T
	}
	cr = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	aQ = 1
	D = m.Env.PyTuple_Pack(m, aQ, d)
	a = m.M
	if D == 0 {
		goto U
	}
	aR = m.G1
	aS = Fn2933(m, 0, aR+683584, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[45]))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		aV = aS
		goto V
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[45])))
	aV = ct
V:
	if aV != 0 {
		goto m
	}
U:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto m
	}
	b = aQ
	c = 1
	goto a
R:
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(cm+813988+K+72))) = N
	aI = ad + aG
	aJ = ae + 1
	if aJ != 31 {
		K = K + 4
		ad = aI
		ae = aJ
		goto Q
	}
	goto S
m:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv != 0 {
		goto d
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[46])))
	if cx == 0 {
		goto X
	}
	ah = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[36])))
	cz = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[47])))
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[48])))
	cB = m.Env.PyObject_SetAttr(m, cy, cz, cA)
	a = m.M
	if cB < 0 {
		goto d
	}
X:
	ai = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ai == 0 {
		goto d
	}
	cC = m.G1
	cD = m.Env.PyDict_GetItemString(m, ai, cC+15376)
	a = m.M
	if cD != 0 {
		goto Y
	}
	aW = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[36])))
	cF = m.Env.PyDict_SetItemString(m, ai, aW+15376, cE)
	a = m.M
	if cF < 0 {
		goto d
	}
Y:
	u = m.G1
	aX = m.G10
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49]))) = aX
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[50]))) = aX
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[51]))) = u + 814180
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[52]))) = u + 814152
	cG = Fn2934(m)
	a = m.M
	if cG < 0 {
		goto d
	}
	cH = Fn2935(m)
	a = m.M
	if cH < 0 {
		goto d
	}
	aY = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[54])))
	o = Fn2936(m, cJ, d+48)
	a = m.M
	if o == 0 {
		goto d
	}
	aZ = 1
	cK = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[53])))
	v = Fn2937(m, o, a0)
	a = m.M
	if v == 0 {
		P = o
		Q = aZ
		goto e
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[37])))
	cN = m.Env.PyDict_SetItem(m, cM, a0, v)
	a = m.M
	if cN < 0 {
		g = o
		i = aZ
		j = v
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	a5 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cO
	e = 1
	cP = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[56])))
	p = Fn2936(m, cP, d+48)
	a = m.M
	if p != 0 {
		goto Z
	}
	b = e
	c = 2
	goto a
d:
	b2 = 1
	b = b2
	c = b2
	goto a
p:
	aj = 1
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b0 {
		b = aj
		c = T
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b1
	if b1 != 0 {
		b = aj
		c = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	b = aj
	c = T
	goto a
g:
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bY {
		goto q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bZ
	if bZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	if S != 0 {
		T = R
		U = S
		goto p
	}
	b = 1
	c = R
	goto a
b:
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto r
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if j != 0 {
		R = i
		I = j
		S = 0
		goto g
	}
	b = 1
	c = i
	goto a
e:
	g = P
	i = Q
	j = 0
	goto b
Z:
	a6 = 2
	cQ = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[55])))
	w = Fn2937(m, p, a7)
	a = m.M
	if w == 0 {
		P = p
		Q = a6
		goto e
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[37])))
	cT = m.Env.PyDict_SetItem(m, cS, a7, w)
	a = m.M
	if cT < 0 {
		g = p
		i = a6
		j = w
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a8 {
		goto s
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a9
	if a9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		goto t
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bb
	if bb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[55])))
	h = Fn2938(m, cV)
	a = m.M
	if h == 0 {
		b = e
		c = 4
		goto a
	}
	cW = m.G12
	if h == cW {
		goto u
	}
	cX = m.G11
	if h == cX {
		goto u
	}
	cY = m.G5
	if h != cY {
		goto aa
	}
u:
	cZ = m.G12
	be = base.B2i32(h == cZ)
ab:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto v
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if be == 0 {
		goto f
	}
	bh = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[58])))
	q = Fn2936(m, c1, d+48)
	a = m.M
	if q != 0 {
		goto ac
	}
	b = e
	c = 5
	goto a
aa:
	bc = 0
	bd = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bc <= bd {
		be = bd
		goto ab
	}
	g = h
	i = 4
	j = bc
	goto b
f:
	z = 9
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[53])))
	l = Fn2938(m, dd)
	a = m.M
	if l == 0 {
		b = e
		c = z
		goto a
	}
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto h
	}
	bv = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[59])))
	df = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[60])))
	dg = m.Env.PyDict_SetItem(m, f, de, df)
	a = m.M
	if dg < 0 {
		goto h
	}
	E = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[61])))
	di = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[62])))
	dj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[37])))
	dk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[63])))
	s = Fn2939(m, E+683552, dh, di, dj, dk)
	a = m.M
	if s == 0 {
		goto h
	}
	dl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = f
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
	if F == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = s
	A = Fn2940(m, l, d+52)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		goto w
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if A == 0 {
		b = e
		c = z
		goto a
	}
	bA = 0
	bB = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[37])))
	dn = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[61])))
	do = m.Env.PyDict_SetItem(m, dm, dn, A)
	a = m.M
	if bA <= do {
		goto ad
	}
	g = A
	i = 9
	j = bA
	goto b
ac:
	bi = 5
	c2 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[57])))
	x = Fn2937(m, q, bj)
	a = m.M
	if x == 0 {
		P = q
		Q = bi
		goto e
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[37])))
	c5 = m.Env.PyDict_SetItem(m, c4, bj, x)
	a = m.M
	if c5 < 0 {
		g = q
		i = bi
		j = x
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bk {
		goto y
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bl
	if bl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bm {
		goto z
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	if bn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	bo = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[65])))
	r = Fn2936(m, c7, d+48)
	a = m.M
	if r == 0 {
		b = e
		c = 6
		goto a
	}
	bp = 6
	c8 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[64])))
	y = Fn2937(m, r, bq)
	a = m.M
	if y == 0 {
		P = r
		Q = bp
		goto e
	}
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[37])))
	db = m.Env.PyDict_SetItem(m, da, bq, y)
	a = m.M
	if db < 0 {
		g = r
		i = bp
		j = y
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto A
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto f
h:
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto B
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if f == 0 {
		b = e
		c = z
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		b = e
		c = z
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		b = e
		c = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = e
	c = z
	goto a
ad:
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		goto C
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bD
	if bD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[53])))
	n = Fn2938(m, dq)
	a = m.M
	if n == 0 {
		b = e
		c = 16
		goto a
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		T = 16
		U = n
		goto p
	}
	bE = 16
	bF = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[59])))
	ds = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[66])))
	dt = m.Env.PyDict_SetItem(m, k, dr, ds)
	a = m.M
	if dt < 0 {
		R = bE
		I = k
		S = n
		goto g
	}
	G = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[67])))
	dv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[62])))
	dw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[37])))
	dx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[68])))
	t = Fn2939(m, G+683568, du, dv, dw, dx)
	a = m.M
	if t == 0 {
		R = bE
		I = k
		S = n
		goto g
	}
	dy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = k
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
	if H == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = t
	B = Fn2940(m, n, d+52)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bG {
		goto D
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bH
	if bH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto E
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	if B == 0 {
		b = e
		c = 16
		goto a
	}
	bK = 0
	bL = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[37])))
	dA = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[67])))
	dB = m.Env.PyDict_SetItem(m, dz, dA, B)
	a = m.M
	if !(bK <= dB) {
		g = B
		i = 16
		j = bK
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		goto F
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	if bN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		goto d
	}
	bO = 0
	bP = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[37])))
	dD = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[69])))
	dE = m.Env.PyDict_SetItem(m, dC, dD, C)
	a = m.M
	if !(bO <= dE) {
		g = C
		i = 1
		j = bO
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bQ {
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bR
	if bR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
K:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ != 0 {
		goto c
	}
	dK = m.G1
	dL = m.G3
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	m.Env.PyErr_SetString(m, dM, dK+15371)
	a = m.M
	goto c
M:
	b7 = 0
	goto N
}
func Fn3106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aL, c1, c, b, c2, c3, aM, c4, c5, c6, aN, c7, Z, c8, C, aO int32
	var aP, c9, da, db, aQ, aR, aa, aS, ab, dc, dd, aT, aU, aV, aW, ac int32
	var de, df, l, dg, dh, ad, ae, aX, aY, aZ, a0, a1, u, D, a2, af int32
	var a3, a4, a5, a6, a7, E, a8, di, dj, a9, ba, O, dk, bb, ag, d int32
	var p, q, dl, dm, bc, dn, ah, bd, ai, be, bf, aj, ak, bg, bh, do int32
	var dp, dq, bi, bj, bk, bl, dr, v, bm, P, bn, bo, bp, ds, al, dt int32
	var F, bq, br, du, dv, dw, bs, n, dx, dy, am, an, bt, bu, bv, bw int32
	var bx, by, G, w, dz, bz, j, bA, bB, bC, bD, x, bE, dA, dB, dC int32
	var dD, bF, bG, bH, bI, bJ, bK, ao, bL, bM, Q, bN, bO, dE, dF, dG int32
	var bP, ap, dH, bQ, dI, dJ, y, bR, bS, bT, bU, aq, bV, bW, bX, H int32
	var bY, bZ, dK, ar, dL, I, b0, b1, dM, dN, dO, b2, o, dP, dQ, as int32
	var at, b3, b4, b5, b6, J, z, b7, b8, dR, b9, ca, cb, cc, cd, ce int32
	var au, cf, cg, av, ch, r, dS, ci, aw, dT, cj, dU, dV, ck, cl, cm int32
	var ax, cn, dW, co, R, cp, cq, ay, cr, dX, cs, ct, cu, e, f, g int32
	var S, T, U, cv, cw, s, t, cx, cy, k, dY, cz, cA, dZ, h, d0 int32
	var i, d1, d2, d3, d4, cB, d5, cC, az, cD, aA, aB, cE, cF, aC, cG int32
	var d6, K, cH, aD, aE, cI, d7, cJ, aF, A, d8, d9, ea, V, aG, cK int32
	var aH, cL, eb, cM, aI, cN, ec, cO, L, aJ, ed, aK, W, cP, cQ, X int32
	var cR, cS, cT, ee, ef, B, N, cU, cV, eg, eh, cW, cX, cY, cZ, ei int32
	var Y, c0 int32
	aL = 0
	c1 = m.G0
	c = c1 - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aL
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto ad
	default:
		Y = aL
	}
j:
	m.G0 = c + 32
	return Y
k:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = ei
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3020(m, l0)
	a = m.M
	goto k
b:
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dY == 0 {
		goto g
	}
	cz = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+88))
	if cA != 0 {
		goto ae
	}
	h = 0
af:
	d0 = m.G27
	i = *(*int32)(unsafe.Add(a, uint32(d0)))
	if h == i {
		goto ag
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+84))
	if -1 < d2 {
		goto l
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if d3&64 == 0 {
		goto l
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(d4)+84))
	if -1 < cB {
		goto y
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if d5&64 == 0 {
		goto y
	}
	cC = 1
	if h == i {
		K = cC
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if az == 0 {
		goto ah
	}
	cD = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if 1 <= cD {
		goto ai
	}
	cH = 0
aj:
	aK = cH
z:
	if aK == 0 {
		goto c
	}
ag:
	Fn3108(m, cz, c+12, c+28, c+24)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W == 0 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if X == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = cT + 38495
	ee = m.G6
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	B = m.Env.PyObject_CallFunction(m, ef, cT+21106, c)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if B != 0 {
		goto ak
	}
	if N == 0 {
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cU {
		goto c
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cV
	if cV == 0 {
		cY = N
		goto A
	}
c:
	cZ = m.G1
	Fn3004(m, cZ+59613, k, cZ+2604)
	a = m.M
	goto g
h:
	if t == 0 {
		k = s
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cx {
		k = s
		goto b
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cy
	if cy != 0 {
		k = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = s
	goto b
B:
	cv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cv {
		s = S
		t = U
		goto h
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cw
	if cw != 0 {
		s = S
		t = U
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	s = S
	t = U
	goto h
a:
	if f == 0 {
		s = e
		t = g
		goto h
	}
	S = e
	T = f
	U = g
	goto B
C:
	e = 136
	f = d
	g = 0
	goto a
o:
	e = 145
	f = H
	g = 0
	goto a
D:
	e = 137
	f = ct
	g = cu
	goto a
al:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cr {
		cs = ay
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cr + 1
	dX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cs = dX
am:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn3031(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	Y = cs
	goto j
E:
	bZ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[70])))
	ar = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[71])))
	dL = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dK, ar, dL)
	a = m.M
	if I == 0 {
		goto an
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b0 {
		o = I
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b0 + 1
	o = I
F:
	dP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dQ = m.G22
	if dP == dQ {
		goto ao
	}
	J = o
	z = 0
	b7 = c + 16
	b8 = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	dR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dR
	b9 = 0
	ca = Fn2997(m, J, b7, b8, b9)
	a = m.M
	if z == b9 {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cb {
		goto p
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cc
	if cc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	cd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cd {
		goto G
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ce
	if ce != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	if ca == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ca
	cf = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cf {
		goto H
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cg
	if cg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
H:
	av = 0
	ch = 146
	r = m.Env.PyList_New(m, av)
	a = m.M
	if r == av {
		e = ch
		f = H
		g = av
		goto a
	}
	dS = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[72])))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(dT)+76))
	if cj == 0 {
		goto aq
	}
	dU = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, aw, ci, r)
	a = m.M
	ck = dU
ar:
	if 0 <= ck {
		goto as
	}
	e = ch
	f = H
	g = r
	goto a
q:
	c0 = 16
	q = ag
at:
	if p != 0 {
		goto au
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dm = m.G37
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dl != dm {
		goto av
	}
	if bc <= q {
		goto i
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(dn+q<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bd < 1073741824 {
		bf = bd
		aj = ah
		goto I
	}
	ak = ah
J:
	v = q + 1
	bm = ak
aw:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm
	if P == 0 {
		goto r
	}
	bn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bn {
		goto r
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bo
	if bo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
r:
	bp = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[70])))
	al = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[73])))
	dt = *(*int32)(unsafe.Add(a, uint32(al)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, ds, al, dt)
	a = m.M
	if F == 0 {
		goto ax
	}
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bq {
		n = F
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bq + 1
	n = F
K:
	dx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dy = m.G22
	if dx == dy {
		goto ay
	}
	bx = -2147483647
	by = c + c0
	G = n
	w = 0
az:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	dz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dz
	bz = 0
	j = Fn2997(m, G, by, bx, bz)
	a = m.M
	if w == bz {
		goto s
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto s
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	x = 0
	bE = 136
	if j == x {
		e = bE
		f = d
		g = x
		goto a
	}
	dA = m.G12
	if j == dA {
		goto M
	}
	dB = m.G11
	if j == dB {
		goto M
	}
	dC = m.G5
	if j != dC {
		goto aA
	}
M:
	dD = m.G12
	bG = base.B2i32(j == dD)
aB:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bG == 0 {
		goto aC
	}
	bK = Fn3107(m, l0, bJ, c+20)
	a = m.M
	if bK == 1 {
		goto aD
	}
	if bK != 0 {
		ct = d
		cu = x
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bL {
		goto O
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	q = v
	goto at
t:
	dg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dh = m.G22
	if dg == dh {
		goto aE
	}
	a1 = c + 16
	u = 0
	D = l
	a2 = -2147483648
aF:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	a3 = Fn2997(m, D, a1, a2, af)
	a = m.M
	if u == af {
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto u
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto P
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	if a3 != 0 {
		goto aG
	}
	k = 133
	goto b
v:
	de = *(*int32)(unsafe.Add(a, uint32(b)+28))
	df = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ag = df
	d = ac
	p = de
	goto q
aH:
	e = 139
	f = aS
	g = ab
	goto a
ad:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
	if l2 != 0 {
		ac = aV
		goto v
	}
	e = 149
	f = aV
	g = aW
	goto a
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU
	if l2 != 0 {
		ac = aT
		goto v
	}
	e = 147
	f = aT
	g = aU
	goto a
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	if l2 == ab {
		goto aH
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bX = dd
	H = aS
	bY = dc
	goto E
aa:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	if l2 == aa {
		ct = aR
		cu = aa
		goto D
	}
	ac = aR
	goto v
Z:
	c3 = m.G5
	if l2 == c3 {
		goto aI
	}
	aM = 114
	if l2 == 0 {
		k = aM
		goto b
	}
	c4 = m.G1
	c5 = m.G13
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	m.Env.PyErr_SetString(m, c6, c4+29677)
	a = m.M
	k = aM
	goto b
aI:
	aN = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[70])))
	Z = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[74])))
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, c7, Z, c8)
	a = m.M
	if C == 0 {
		goto aJ
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		l = C
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aO + 1
	l = C
	goto t
aJ:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto Q
	}
	c9 = m.G17
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, aP, da)
	a = m.M
	if db != 0 {
		goto aK
	}
	k = 133
	goto b
Q:
	aQ = Fn3007(m, Z)
	a = m.M
	if aQ != 0 {
		l = aQ
		goto t
	}
	k = 133
	goto b
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aE:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aX {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aX + 1
aL:
	aY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aY {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aY + 1
aM:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto R
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	a1 = c + 12
	u = ae
	D = ad
	a2 = 1
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	di = m.G37
	if a8 == di {
		goto aN
	}
	dj = m.G32
	if a8 != dj {
		goto aO
	}
aN:
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		ba = 0
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a9 + 1
	ba = 0
aP:
	ag = 0
	d = E
	p = ba
	goto q
aO:
	O = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if O == 0 {
		k = 135
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dk)+112))
	if bb != 0 {
		ag = -1
		d = O
		p = bb
		goto q
	}
	S = 135
	T = O
	U = 0
	goto B
aC:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dF = m.Env.PyObject_IsInstance(m, bJ, dE)
	a = m.M
	switch dF + 1 {
	case 0:
		e = 138
		f = d
		g = x
		goto a
	case 1:
		goto al
	default:
	}
	dG = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[72])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bQ == 0 {
		goto aQ
	}
	dI = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, ap, bP)
	a = m.M
	y = dI
aR:
	bR = 139
	if y == 0 {
		e = bR
		f = d
		g = x
		goto a
	}
	bS = Fn3107(m, l0, y, c+20)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bT {
		goto S
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bU
	if bU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	if bS == 1 {
		goto aS
	}
	if bS != 0 {
		e = bR
		f = d
		g = x
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	bX = v
	H = d
	bY = p
	goto E
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bN {
		goto w
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bO
	if bO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
i:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto U
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bl {
		goto g
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = bl + 1
	goto g
au:
	bg = m.T0[p].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bg != 0 {
		v = q
		bm = bg
		goto aw
	}
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto i
	}
	do = m.G27
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = Fn2999(m, bh, dp)
	a = m.M
	if dq != 0 {
		goto aT
	}
	e = 135
	f = d
	g = 0
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(aj))) = bf + 1
	ak = aj
	goto J
av:
	if bc <= q {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+c0+q<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < be {
		ak = ai
		goto J
	}
	bf = be
	aj = ai
	goto I
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
ax:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto aU
	}
	du = m.G17
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, br, dv)
	a = m.M
	if dw == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	bs = Fn3007(m, al)
	a = m.M
	if bs == 0 {
		goto C
	}
	n = bs
	goto K
ay:
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bt {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bt + 1
aV:
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bu {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bu + 1
aW:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto V
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	bx = 2
	by = c + 12
	G = am
	w = an
	goto az
aA:
	bF = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bF {
		bG = bF
		goto aB
	}
	e = bE
	f = d
	g = j
	goto a
aQ:
	dJ = m.Env.PyObject_GetAttr(m, ap, bP)
	a = m.M
	y = dJ
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn3031(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto k
an:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto aX
	}
	dM = m.G17
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_GivenExceptionMatches(m, b1, dN)
	a = m.M
	if dO == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b2 = Fn3007(m, ar)
	a = m.M
	if b2 == 0 {
		goto o
	}
	o = b2
	goto F
ao:
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	at = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b3 + 1
aY:
	b4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b4 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = b4 + 1
aZ:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	J = as
	z = at
	b7 = c + 12
	b8 = 2
	goto ap
aq:
	dV = m.Env.PyObject_SetAttr(m, aw, ci, r)
	a = m.M
	ck = dV
	goto ar
as:
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cl {
		goto X
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cm
	if cm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cn {
		co = ax
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cn + 1
	dW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	co = dW
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bX
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cp {
		goto x
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	if cq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	Y = co
	goto j
ae:
	dZ = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	h = dZ
	goto af
l:
	ed = m.Env.PyErr_GivenExceptionMatches(m, h, i)
	a = m.M
	aK = ed
	goto z
y:
	if cB&67108864 == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 1 <= aD {
		goto a1
	}
	aJ = 0
Y:
	aK = aJ
	goto z
d:
	cH = K
	goto aj
ah:
	aC = h
a2:
	if aC == 0 {
		goto a3
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	if cG != i {
		aC = cG
		goto a2
	}
	K = cC
	goto d
ai:
	aA = az + 16
	aB = cD + -1
a4:
	cE = *(*int32)(unsafe.Add(a, uint32(aA)))
	cF = base.B2i32(cE == i)
	if cE == i {
		K = cF
		goto d
	}
	if aB != 0 {
		aA = aA + 4
		aB = aB + -1
		goto a4
	}
	K = cF
	goto d
a3:
	d6 = m.G19
	K = base.B2i32(i == d6)
	goto d
a1:
	aE = i + 16
	cI = aD
a5:
	d7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if h == d7 {
		goto a6
	}
	cJ = cI + -1
	if cJ != 0 {
		aE = aE + 4
		cI = cJ
		goto a5
	}
	aF = 0
a7:
	A = *(*int32)(unsafe.Add(a, uint32(i+16+aF<<2)))
	d8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+84))
	if -1 < d9 {
		goto e
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if ea&64 == 0 {
		goto e
	}
	V = 1
	if h == A {
		L = V
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if aG == 0 {
		goto a8
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if cK < 1 {
		goto e
	}
	aH = aG + 16
	cL = cK
a9:
	eb = *(*int32)(unsafe.Add(a, uint32(aH)))
	if eb == A {
		L = V
		goto f
	}
	cM = cL + -1
	if cM == 0 {
		goto e
	}
	aH = aH + 4
	cL = cM
	goto a9
a6:
	aJ = 1
	goto Y
f:
	aJ = L
	goto Y
ba:
	L = 0
	goto f
e:
	cO = aF + 1
	if cO != aD {
		aF = cO
		goto a7
	}
	goto ba
a8:
	aI = h
bb:
	if aI == 0 {
		goto bc
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aI)+128))
	if cN != A {
		aI = cN
		goto bb
	}
	L = V
	goto f
bc:
	ec = m.G19
	if A == ec {
		L = V
		goto f
	}
	goto e
A:
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	goto c
ak:
	m.Env.PyException_SetCause(m, B, N)
	a = m.M
	eg = m.G6
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	m.Env.PyErr_SetObject(m, eh, B)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cW {
		goto c
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cX
	if cX != 0 {
		goto c
	}
	cY = B
	goto A
}
func Fn3765(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c7, c, b, c8, c9, a0, da, db, dc, s, a1, a2, dd, de, t, a3 int32
	var a4, df, dg, a5, a6, a7, Q, a8, a9, dh, az, ba, di, dj, bb, R int32
	var bc, bd, u, be, bf, dk, dl, e, bg, bh, bi, dm, dn, bj, bk, bl int32
	var S, aA, do, bm, bn, bo, bp, aB, dp, T, U, aC, V, bq, br, aD int32
	var dq, dr, bs, bt, ds, dt, du, aE, bu, dv, dw, bv, W, bw, bx, by int32
	var bz, dx, dy, dz, aF, bA, dA, dB, bB, X, bC, bD, bE, aG, dC, dD int32
	var dE, aH, bF, dF, dG, bG, Y, bH, bI, bJ, bK, bL, C, i, v, w int32
	var j, dH, dI, bM, dJ, aI, bN, aJ, bO, aK, bP, aL, bQ, bR, dK, dL int32
	var dM, x, bS, bT, dN, aM, bU, dO, dP, bV, Z, bW, bX, aN, d, l int32
	var aO, bY, dQ, dR, bZ, b0, aa, b1, dS, b2, aP, b3, b4, D, dT, dU int32
	var dV, dW, aQ, b5, b6, b7, dX, dY, dZ, ab, b8, aR, b9, ca, aS, cb int32
	var E, F, cc, cd, aT, f, ce, cf, d0, aU, n, G, cg, d1, d2, ch int32
	var ci, cj, ck, cl, H, I, ac, cm, cn, ad, co, cp, cq, d3, d4, d5 int32
	var cr, cs, ct, cu, aV, cv, aW, cw, d6, k, d7, d8, aX, aY, cx, cy int32
	var cz, cA, cB, J, y, cC, d9, cD, cE, cF, cG, cH, ae, cI, cJ, z int32
	var A, B, cK, cL, cM, cN, ea, cO, cP, eb, ec, ed, cQ, cR, cS, cT int32
	var cU, af, ag, cV, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var cW, cX, K, L, N, O, P, at, au, av, aw, ax, cY, cZ, o, p int32
	var q, r, c0, c1, c2, c3, c4, c5, g, aZ, ee, c6, ay, h int32
	_, _, _ = dW, dZ, ed
	c7 = m.G0
	c = c7 - 48
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c8 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 6:
		goto ab
	case 7:
		goto ac
	case 8:
		goto ad
	default:
		h = 0
	}
b:
	m.G0 = c + 48
	return h
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3655(m, l0)
	a = m.M
	h = ay
	goto b
a:
	aZ = 0
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ee == aZ {
		ay = aZ
		goto d
	}
	c6 = m.G1
	Fn3756(m)
	a = m.M
	Fn3641(m, c6+71311, g, c6+1694)
	a = m.M
	ay = aZ
	goto d
e:
	if r == 0 {
		goto k
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c0 {
		goto k
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c1
	if c1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	if q == 0 {
		goto l
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c2 {
		goto l
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c3
	if c3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	if p == 0 {
		g = o
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		g = o
		goto a
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c5
	if c5 != 0 {
		g = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = o
	goto a
x:
	cY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cY {
		o = au
		p = av
		q = aw
		r = ax
		goto e
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cZ
	if cZ != 0 {
		o = au
		p = av
		q = aw
		r = ax
		goto e
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	o = au
	p = av
	q = aw
	r = ax
	goto e
f:
	if K == 0 {
		o = L
		p = N
		q = O
		r = P
		goto e
	}
	at = K
	au = L
	av = N
	aw = O
	ax = P
	goto x
y:
	cW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cW {
		K = an
		L = ao
		N = aq
		O = ar
		P = as
		goto f
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cX
	if cX != 0 {
		K = an
		L = ao
		N = aq
		O = ar
		P = as
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	K = an
	L = ao
	N = aq
	O = ar
	P = as
	goto f
m:
	if aj == 0 {
		K = ah
		L = ai
		N = ak
		O = al
		P = am
		goto f
	}
	an = ah
	ao = ai
	ap = aj
	aq = ak
	ar = al
	as = am
	goto y
g:
	cV = 0
	ah = d
	ai = af
	aj = l
	ak = ag
	al = cV
	am = cV
	goto m
z:
	ah = 0
	ai = cQ
	aj = cR
	ak = cS
	al = cT
	am = cU
	goto m
A:
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		goto B
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	ea = Fn3755(m)
	a = m.M
	if ea != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cL
	cO = m.G1
	if n != 0 {
		goto af
	}
	cP = 21106
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cO + cP
	eb = m.G26
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, cO+41674, c+32)
	a = m.M
ae:
	cQ = aT
	cR = l
	cS = 0
	cT = 0
	cU = n
	goto z
c:
	cK = 0
	cQ = z
	cR = A
	cS = B
	cT = cK
	cU = cK
	goto z
C:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cw {
		k = aW
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cw + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = d6
ah:
	d7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d8 = m.G22
	if d7 == d8 {
		goto ai
	}
	cB = c + 44
	J = k
	y = 0
	cC = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d9
	cD = Fn3647(m, J, cB, cC)
	a = m.M
	if y == 0 {
		goto n
	}
	cE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cE {
		goto n
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cF
	if cF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	cG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
D:
	if cD != 0 {
		goto ak
	}
	z = 69
	A = aV
	B = 0
	goto c
al:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn3666(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	h = cr
	goto b
E:
	z = 68
	A = cs
	B = ct
	goto c
F:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dQ = m.G32
	if bY == dQ {
		goto am
	}
	dR = m.G37
	if bY != dR {
		goto an
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bZ != 2 {
		D = bZ
		goto G
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b1 {
		b2 = b0
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b1 + 1
	dS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b2 = dS
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if b3 <= 1073741823 {
		ca = b3
		aS = aP
		cb = aa
		goto H
	}
	E = aP
	F = aa
I:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		H = E
		I = F
		goto h
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd == 0 {
		cj = d
		ck = E
		cl = F
		goto J
	}
	H = E
	I = F
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	if ac == 0 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cm {
		goto o
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cn
	if cn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	if ad == 0 {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < co {
		goto p
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cp
	if cp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d3 = m.G5
	if cq == d3 {
		cu = aN
		aV = l
		cv = aO
		goto C
	}
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[77])))
	cr = m.Env.PyNumber_Add(m, cq, d5)
	a = m.M
	if cr != 0 {
		goto al
	}
	cs = l
	ct = 0
	goto E
i:
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bS {
		goto K
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bT
	if bT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	dN = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[78])))
	bU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bU {
		bV = aM
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bU + 1
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[78])))
	bV = dP
ap:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bW {
		goto q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bX
	if bX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	h = bV
	goto b
aq:
	bQ = m.T0[v].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if bQ != 0 {
		aN = C
		d = bQ
		l = i
		aO = v
		goto F
	}
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		x = i
		goto i
	}
	dK = m.G27
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = Fn3667(m, bR, dL)
	a = m.M
	if dM != 0 {
		goto ar
	}
	z = 66
	A = i
	B = 0
	goto c
L:
	dH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dI = m.G37
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dH != dI {
		goto as
	}
	if bM <= w {
		x = j
		goto i
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(dJ+w<<2)))
	bN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bN < 1073741824 {
		aK = aI
		bP = bN
		goto M
	}
	aL = aI
N:
	aN = w + 1
	d = aL
	l = j
	aO = 0
	goto F
j:
	if v != 0 {
		goto aq
	}
	w = C
	j = i
	goto L
ad:
	if l2 != 0 {
		goto at
	}
	g = 73
	goto a
ac:
	if l2 != 0 {
		goto au
	}
	g = 72
	goto a
ab:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	if l2 == aG {
		goto av
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	C = dD
	i = bE
	v = dC
	goto j
aa:
	by = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bz
	if l2 != 0 {
		goto aw
	}
	z = 70
	A = by
	B = bz
	goto c
Z:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bt
	if l2 != 0 {
		goto ax
	}
	z = 69
	A = bs
	B = bt
	goto c
Y:
	br = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD
	if l2 == aD {
		cs = br
		ct = aD
		goto E
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cu = dr
	aV = br
	cv = dq
	goto C
O:
	if 1073741823 < aC {
		C = T
		i = U
		v = V
		goto j
	}
	bq = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		C = T
		i = U
		v = V
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	C = T
	i = U
	v = V
	goto j
ay:
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	T = -1
	U = S
	aC = dp
	V = bm
	goto O
P:
	aB = 0
	an = bn
	ao = bo
	ap = bp
	aq = aB
	ar = aB
	as = aB
	goto y
X:
	if l2 != 0 {
		goto az
	}
	g = 65
	goto a
W:
	if l2 != 0 {
		goto aA
	}
	g = 64
	goto a
V:
	c9 = m.G5
	if l2 == c9 {
		goto aB
	}
	a0 = 62
	if l2 == 0 {
		g = a0
		goto a
	}
	da = m.G1
	db = m.G13
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	m.Env.PyErr_SetString(m, dc, da+29677)
	a = m.M
	g = a0
	goto a
aB:
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a1 + 1
aC:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a2
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	t = m.Env.PyObject_VectorcallMethod(m, de, c+40, int32(-2147483647), a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto Q
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	if t == 0 {
		g = 64
		goto a
	}
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[76])))
	a5 = m.Env.PyNumber_Add(m, t, dg)
	a = m.M
	if a5 == 0 {
		bn = 0
		bo = 64
		bp = t
		goto P
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		goto R
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	if a7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a8 {
		goto r
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a9
	if a9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	h = a5
	goto b
aA:
	dh = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[79])))
	ba = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ba {
		bb = az
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ba + 1
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[79])))
	bb = dj
aD:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bc {
		goto s
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	h = bb
	goto b
az:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = be + 1
aE:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bf
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	e = m.Env.PyObject_VectorcallMethod(m, dl, c+40, int32(-2147483647), bf)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto S
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	if e == 0 {
		g = 66
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dm = m.G37
	if bi == dm {
		goto aF
	}
	dn = m.G32
	if bi != dn {
		goto aG
	}
aF:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if bj <= 1073741823 {
		goto aH
	}
	w = 0
	j = e
	goto L
aG:
	S = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if S != 0 {
		goto aI
	}
	aA = 0
	at = e
	au = 66
	av = aA
	aw = aA
	ax = aA
	goto x
aH:
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	bl = 0
	T = bl
	U = e
	aC = bk
	V = bl
	goto O
aI:
	do = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(do)+112))
	if bm != 0 {
		goto ay
	}
	bn = e
	bo = 66
	bp = S
	goto P
ax:
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(b)+32))
	du = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[81])))
	bu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bu {
		bv = aE
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bu + 1
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[81])))
	bv = dw
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dt
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	h = bv
	goto b
aw:
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[82])))
	bA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bA {
		bB = aF
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bA + 1
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[82])))
	bB = dB
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dy
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bC {
		goto u
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bD
	if bD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	h = bB
	goto b
av:
	z = 71
	A = bE
	B = aG
	goto c
au:
	dE = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[83])))
	bF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bF {
		bG = aH
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bF + 1
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[83])))
	bG = dG
aL:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bH {
		goto v
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bI
	if bI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	h = bG
	goto b
at:
	bJ = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
		ay = bJ
		goto d
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK + 1
	ay = bL
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bP + 1
	aL = aK
	goto N
as:
	if bM <= w {
		x = j
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j+w<<2+16)))
	bO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bO {
		aL = aJ
		goto N
	}
	aK = aJ
	bP = bO
	goto M
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	x = i
	goto i
J:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	H = ck
	I = cl
	goto h
an:
	aT = 66
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto aM
	}
	af = aT
	ag = 0
	goto g
H:
	*(*int32)(unsafe.Add(a, uint32(aS))) = ca + 1
	E = aS
	F = cb
	goto I
aN:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b8 + 1
aO:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741824 <= b9 {
		E = aR
		F = ab
		goto I
	}
	ca = b9
	aS = aR
	cb = ab
	goto H
G:
	if D < 3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	dT = m.G1
	dU = m.G26
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, dT+104471, c)
	a = m.M
	af = 66
	ag = 0
	goto g
am:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b4 == 2 {
		goto aN
	}
	D = b4
	goto G
aP:
	aQ = 0
	b5 = 66
	if D < aQ {
		af = b5
		ag = aQ
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	b6 = m.G1
	if D != 0 {
		goto aQ
	}
	b7 = 21106
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b6 + b7
	dX = m.G26
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, b6+41674, c+16)
	a = m.M
	af = b5
	ag = aQ
	goto g
aQ:
	b7 = 104795
	goto aR
aM:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		goto T
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(d0)+112))
	n = m.T0[aU].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if n == 0 {
		cL = 0
		goto A
	}
	G = m.T0[aU].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if G == 0 {
		cL = 1
		goto A
	}
	cg = 0
	d1 = m.T0[aU].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	d2 = Fn3754(m, d1)
	a = m.M
	if d2 < cg {
		ah = cg
		ai = aT
		aj = l
		ak = f
		al = G
		am = n
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		H = G
		I = n
		goto h
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		H = G
		I = n
		goto h
	}
	cj = f
	ck = G
	cl = n
	goto J
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cx {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cx + 1
aS:
	cy = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cy {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cy + 1
aT:
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cz {
		goto U
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	cB = c + 40
	J = aX
	y = aY
	cC = 2
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cu
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ae == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cI {
		goto w
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cJ
	if cJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	h = cD
	goto b
af:
	cP = 104795
	goto ag
}
func Fn4063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, cs, b, ct, ai, aj, aI, cu, cv, B, N, cw, cx, cy, O, aJ int32
	var C, aK, l, aL, P, cz, cA, cB, aM, aN, aO, cC, cD, aP, aQ, Q int32
	var aR, cE, aS, aT, aU, e, ak, al, aV, y, c, f, cF, cG, aW, cH int32
	var am, aX, an, aY, ao, aZ, ap, a0, a1, cI, cJ, cK, a2, a3, cL, cM int32
	var cN, z, a4, cO, cP, a5, cQ, a6, a7, R, a8, a9, cR, aq, ba, cS int32
	var cT, d, ar, bb, bc, S, cU, cV, bd, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, T, be, c7, as, c8, H, bf, bg, c9, da, db, bh int32
	var w, dc, bi, dd, bj, de, df, D, I, bk, bl, at, g, bm, bn, au int32
	var dg, bo, bp, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, U, ds int32
	var av, V, bq, k, dt, du, aw, h, ax, dv, br, bs, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, W, dH, X, ay, bt, o, dI, dJ, bu int32
	var dK, dL, bv, bw, bx, by, bz, J, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, n, dM, dN, az, bJ, i, bK, bL, bM, aA, dO, bN, bO, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, Y, d0, aB, Z, bP, p, d1 int32
	var d2, bQ, aC, d3, d4, bR, bS, bT, bU, K, bV, bW, bX, bY, bZ, b0 int32
	var b1, j, b2, aa, b3, d5, d6, b4, aD, aE, aF, aG, b5, ab, ac, ad int32
	var ae, af, ag, q, r, s, x, E, F, G, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, t, u, v, cj, ck, cl, cm, cn, co int32
	var A, ah, cp, cq, cr, L int32
	var d7 int64
	_, _ = cy, cB
	aH = 0
	cs = m.G0
	b = cs - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH
	ct = m.G1
	d7 = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d7
	if l3 == aH {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto b
	}
	if ai == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 45131
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 104795
	cz = m.G13
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, P+104387, b)
	a = m.M
b:
	cr = m.G1
	Fn4018(m, cr+45101, 19, cr+1372)
	a = m.M
	L = 0
f:
	m.G0 = b + 80
	return L
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah == 0 {
		L = A
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cp {
		L = A
		goto f
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cq
	if cq != 0 {
		L = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	L = A
	goto f
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cC = m.G37
	if aO == cC {
		goto Z
	}
	cD = m.G32
	if aO != cD {
		goto aa
	}
Z:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		aQ = 0
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aP + 1
	aQ = 0
ab:
	aU = 0
	e = C
	ak = aQ
ac:
	al = b + 76
	aV = 0
	y = aU
	c = aV
	f = aV
u:
	if ak != 0 {
		goto ad
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cG = m.G37
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cF != cG {
		goto ae
	}
	if aW <= y {
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(cH+y<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(am)))
	if aX < 1073741824 {
		ao = am
		aZ = aX
		goto v
	}
	ap = am
w:
	d = ap
	ar = y + 1
af:
	if f == 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto i
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if cU&16 == 0 {
		goto ag
	}
	cV = m.G25
	if S != cV {
		goto ah
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		n = d
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bd + 1
	n = d
x:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	bJ = 25
	i = Fn4015(m, dN, al, -2147483647)
	a = m.M
	if i != 0 {
		goto ai
	}
	bK = n
	bL = az
	bM = bJ
aj:
	q = bK
	r = 0
	s = bL
	x = e
	E = c
	F = d
	G = bM
c:
	b6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b6 {
		goto y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if q == 0 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		goto j
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	if r == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ca {
		goto k
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cb
	if cb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	if s == 0 {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cc {
		goto l
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cd
	if cd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	ce = m.G1
	Fn4018(m, ce+45101, G, ce+1372)
	a = m.M
	t = 0
	u = E
	v = F
d:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if v == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cl {
		goto m
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cm
	if cm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	if u == 0 {
		A = t
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cn {
		A = t
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = co
	if co != 0 {
		A = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	A = t
	goto e
ak:
	if B == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
n:
	aK = 0
	l = m.Env.PyList_New(m, aK)
	a = m.M
	if l != 0 {
		goto Y
	}
	aL = m.G1
	Fn4018(m, aL+45101, 20, aL+1372)
	a = m.M
	A = aK
	goto e
s:
	if l2 != 1 {
		goto X
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aJ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	C = O
	goto n
t:
	cu = m.G1
	cv = Fn4064(m, l3, l1+l2<<2, b+56, b+52, l2, ai, cu+45131)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cv < 0 {
		goto ak
	}
	if l2 != 0 {
		C = B
		goto n
	}
	if B != 0 {
		C = B
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 45131
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 104795
	cw = m.G13
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, N+104387, b+32)
	a = m.M
	goto b
W:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aI {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	goto t
A:
	ci = m.G1
	Fn4018(m, ci+45101, cf, ci+1372)
	a = m.M
	t = 0
	u = cg
	v = ch
	goto d
h:
	q = ab
	r = ac
	s = 0
	x = ad
	E = ae
	F = af
	G = ag
	goto c
o:
	b5 = 0
	ab = b5
	ac = b5
	ad = aD
	ae = aE
	af = aF
	ag = aG
	goto h
aa:
	Q = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if Q == 0 {
		aR = 0
		cf = 21
		cg = aR
		ch = aR
		goto A
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cE)+112))
	if aS != 0 {
		aU = -1
		e = Q
		ak = aS
		goto ac
	}
	aT = 0
	aD = Q
	aE = aT
	aF = aT
	aG = 21
	goto o
B:
	b4 = 0
	ab = b4
	ac = b4
	ad = e
	ae = j
	af = d
	ag = 28
	goto h
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	cL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cL == 0 {
		goto an
	}
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[86])))
	z = m.Env.PyUnicode_Join(m, cN, l)
	a = m.M
	if z != 0 {
		goto ao
	}
	cf = 31
	cg = c
	ch = f
	goto A
ad:
	a0 = m.T0[ak].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if a0 != 0 {
		d = a0
		ar = y
		goto af
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto g
	}
	cI = m.G27
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = Fn4065(m, a1, cJ)
	a = m.M
	if cK != 0 {
		goto ap
	}
	aD = e
	aE = c
	aF = f
	aG = 21
	goto o
v:
	*(*int32)(unsafe.Add(a, uint32(ao))) = aZ + 1
	ap = ao
	goto w
ae:
	if aW <= y {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+16+y<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aY {
		ap = an
		goto w
	}
	ao = an
	aZ = aY
	goto v
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
an:
	cR = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[87])))
	ba = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ba {
		t = aq
		u = c
		v = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ba + 1
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[87])))
	t = cT
	u = c
	v = f
	goto d
ao:
	a4 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	a5 = 31
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a6 = 2
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	R = Fn4066(m, b+56, 3, cQ+a6, a7<<25>>(uint(a5)%32)+int32(uint32(a7)>>(uint(a6)%32))&7)
	a = m.M
	if R == 0 {
		aD = z
		aE = c
		aF = f
		aG = a5
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		t = R
		u = c
		v = f
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	if a9 != 0 {
		t = R
		u = c
		v = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = R
	u = c
	v = f
	goto d
a:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if b2 <= aa {
		goto D
	}
	if aa <= b2>>1 {
		goto D
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b3 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b3 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aa + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(d5+aa<<2))) = j
	y = ar
	c = j
	f = d
	goto u
E:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = b1
	goto a
ai:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dO = m.G25
	if aA != dO {
		goto ar
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if bN <= 1073741823 {
		goto as
	}
	p = i
p:
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aC = 25
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	d3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bS = 31
	bT = 2
	bU = 7
	K = Fn4066(m, b+56, 3, d3+d4+5, bR<<(uint(aC)%32)>>(uint(bS)%32)+int32(uint32(bR)>>(uint(bT)%32))&bU|(bQ<<(uint(aC)%32)>>(uint(bS)%32)+int32(uint32(bQ)>>(uint(bT)%32))&bU))
	a = m.M
	if K != 0 {
		goto at
	}
	q = n
	r = 0
	s = p
	x = e
	E = c
	F = d
	G = aC
	goto c
F:
	bI = 0
	ab = bI
	ac = bI
	ad = e
	ae = c
	af = d
	ag = bH
	goto h
ag:
	be = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[91])))
	as = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[92])))
	c8 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, c7, as, c8)
	a = m.M
	if H == 0 {
		goto au
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bf {
		w = H
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bf + 1
	w = H
G:
	dc = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[93])))
	dd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bj == 0 {
		goto av
	}
	de = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, w, bi)
	a = m.M
	D = de
aw:
	I = 27
	if D == 0 {
		bG = w
		goto H
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bk {
		goto I
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bl
	if bl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	g = Fn4015(m, D, al, -2147483647)
	a = m.M
	if g == at {
		bK = at
		bL = D
		bM = I
		goto aj
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto J
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dg = m.G25
	if au != dg {
		goto ax
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if bo <= 1073741823 {
		goto ay
	}
	k = g
q:
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	h = Fn4015(m, du, al, -2147483647)
	a = m.M
	if h != 0 {
		goto az
	}
	q = 0
	r = aw
	s = k
	x = e
	E = c
	F = d
	G = I
	goto c
ah:
	cW = m.G24
	if S != cW {
		goto aA
	}
	cX = m.G24
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+44))
	cZ = m.T0[cY].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	T = cZ
K:
	if T != 0 {
		n = T
		goto x
	}
	bH = 25
	goto F
aA:
	c0 = m.G23
	if S == c0 {
		c1 = m.G23
		c2 = *(*int32)(unsafe.Add(a, uint32(c1)+44))
		c3 = m.T0[c2].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		T = c3
		goto K
	}
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[94])))
	c6 = m.Env.PyObject_Format(m, d, c5)
	a = m.M
	T = c6
	goto K
L:
	bH = 27
	goto F
au:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aB
	}
	c9 = m.G17
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, bg, da)
	a = m.M
	if db == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bh = Fn4020(m, as)
	a = m.M
	if bh == 0 {
		goto L
	}
	w = bh
	goto G
av:
	df = m.Env.PyObject_GetAttr(m, w, bi)
	a = m.M
	D = df
	goto aw
H:
	ab = 0
	ac = bG
	ad = e
	ae = c
	af = d
	ag = I
	goto h
M:
	if 1073741823 < av {
		k = V
		goto q
	}
	bq = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		k = V
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = V
	goto q
ax:
	dh = m.G24
	if au != dh {
		goto aC
	}
	di = m.G24
	dj = *(*int32)(unsafe.Add(a, uint32(di)+44))
	dk = m.T0[dj].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	U = dk
N:
	if U == 0 {
		bG = g
		goto H
	}
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	av = ds
	V = U
	goto M
ay:
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	av = bp
	V = g
	goto M
aC:
	dl = m.G23
	if au == dl {
		dm = m.G23
		dn = *(*int32)(unsafe.Add(a, uint32(dm)+44))
		do = m.T0[dn].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		U = do
		goto N
	}
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[94])))
	dr = m.Env.PyObject_Format(m, g, dq)
	a = m.M
	U = dr
	goto N
az:
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dv = m.G25
	if ax != dv {
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if br <= 1073741823 {
		goto aE
	}
	o = h
r:
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	bu = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	dK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bw = 25
	bx = 31
	by = 2
	bz = 7
	J = Fn4066(m, b+56, 3, dK+dL+1, bv<<(uint(bw)%32)>>(uint(bx)%32)+int32(uint32(bv)>>(uint(by)%32))&bz|(bu<<(uint(bw)%32)>>(uint(bx)%32)+int32(uint32(bu)>>(uint(by)%32))&bz))
	a = m.M
	if J != 0 {
		goto aF
	}
	q = o
	r = aw
	s = k
	x = e
	E = c
	F = d
	G = I
	goto c
O:
	if 1073741823 < ay {
		o = X
		goto r
	}
	bt = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		o = X
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = X
	goto r
aD:
	dw = m.G24
	if ax != dw {
		goto aG
	}
	dx = m.G24
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+44))
	dz = m.T0[dy].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	W = dz
P:
	if W != 0 {
		goto aH
	}
	q = 0
	r = h
	s = k
	x = e
	E = c
	F = d
	G = I
	goto c
aE:
	bs = br + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	X = h
	ay = bs
	goto O
aG:
	dA = m.G23
	if ax == dA {
		dB = m.G23
		dC = *(*int32)(unsafe.Add(a, uint32(dB)+44))
		dD = m.T0[dC].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		W = dD
		goto P
	}
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[94])))
	dG = m.Env.PyObject_Format(m, h, dF)
	a = m.M
	W = dG
	goto P
aH:
	dH = *(*int32)(unsafe.Add(a, uint32(h)))
	X = W
	ay = dH
	goto O
aF:
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bA {
		goto Q
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	if bB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bC {
		goto R
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bD
	if bD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	if c == 0 {
		j = J
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		j = J
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		j = J
		goto a
	}
	b1 = J
	goto E
S:
	if 1073741823 < aB {
		p = Z
		goto p
	}
	bP = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	if bP != 0 {
		p = Z
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = Z
	goto p
ar:
	dP = m.G24
	if aA != dP {
		goto aI
	}
	dQ = m.G24
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+44))
	dS = m.T0[dR].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	Y = dS
T:
	if Y != 0 {
		goto aJ
	}
	q = n
	r = i
	s = az
	x = e
	E = c
	F = d
	G = bJ
	goto c
as:
	bO = bN + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bO
	aB = bO
	Z = i
	goto S
aI:
	dT = m.G23
	if aA == dT {
		dU = m.G23
		dV = *(*int32)(unsafe.Add(a, uint32(dU)+44))
		dW = m.T0[dV].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		Y = dW
		goto T
	}
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[94])))
	dZ = m.Env.PyObject_Format(m, i, dY)
	a = m.M
	Y = dZ
	goto T
aJ:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)))
	aB = d0
	Z = Y
	goto S
at:
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bV {
		goto U
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bW
	if bW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto V
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bY
	if bY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	if c == 0 {
		j = K
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		j = K
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		j = K
		goto a
	}
	b1 = K
	goto E
D:
	d6 = m.Env.PyList_Append(m, l, j)
	a = m.M
	if d6 != -1 {
		y = ar
		c = j
		f = d
		goto u
	}
	goto B
	goto B
}
func Fn4080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cn, b, aw, co, ax, X, Y, ay, Z, az, cp, cq, aA, L, aB, aa int32
	var cr, N, cs, ct, cu, O, aC, aD, P, aE, ab, ac, aF, Q, aG, c int32
	var R, aH, aI, cv, ad, cw, v, aJ, n, cx, aK, aL, aM, cy, cz, cA int32
	var S, aN, aO, aP, aQ, cB, cC, cD, aR, g, cE, cF, ae, af, aS, aT int32
	var aU, aV, aW, o, w, aX, aY, x, aZ, a0, a1, a2, a3, cG, ag, cH int32
	var y, a4, a5, cI, cJ, cK, a6, a7, h, cL, cM, ah, ai, a8, a9, ba int32
	var bb, bc, z, p, bd, f, be, bf, bg, bh, T, cN, cO, cP, cQ, bi int32
	var bj, bk, bl, cR, bm, cS, aj, cT, A, bn, bo, cU, cV, cW, bp, cX int32
	var ak, cY, B, bq, br, bs, cZ, c0, c1, al, c2, am, C, bt, bu, c3 int32
	var an, c4, D, bv, bw, c5, c6, c7, bx, by, bz, i, c8, c9, ao, ap int32
	var bA, bB, bC, bD, q, E, bE, bF, bG, bH, bI, bJ, bK, da, bL, bM int32
	var aq, U, bN, r, bO, db, ar, dc, F, bP, bQ, dd, de, df, bR, j int32
	var dg, dh, as, at, bS, bT, bU, bV, s, bW, G, bX, bY, bZ, b0, b1 int32
	var b2, k, di, dj, au, av, b3, b4, b5, b6, H, b7, t, b8, b9, ca int32
	var cb, cc, cd, d, e, ce, I, J, cf, cg, l, u, ch, ci, V, cj int32
	var ck, W, cl, cm, K int32
	var dk int64
	_, _, _ = cu, cx, cA
	cn = m.G0
	b = cn - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aw = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = co
	dk = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dk
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto g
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
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 45519
	cx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Y
	}
	aK = n + 4536
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	if l2 < 1 {
		goto aa
	}
	aL = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	if l2 < 1 {
		goto ac
	}
	aM = n + 21106
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	cy = m.G13
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, n+104387, b)
	a = m.M
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	aP = m.G1
	Fn4018(m, aP+45489, 72, aP+1372)
	a = m.M
	K = 0
c:
	m.G0 = b + 80
	return K
d:
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ch {
		goto z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ci
	if ci != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cj {
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ck
	if ck != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		K = l
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cl {
		K = l
		goto c
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cm
	if cm != 0 {
		K = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	K = l
	goto c
j:
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cf {
		l = I
		u = J
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cg
	if cg != 0 {
		l = I
		u = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	l = I
	u = J
	goto d
a:
	ce = m.G1
	Fn4018(m, ce+45489, d, ce+1372)
	a = m.M
	I = 0
	J = e
	goto j
k:
	cL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cM = m.G22
	if cL == cM {
		goto ae
	}
	bc = b + 68
	z = h
	p = 0
	bd = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	f = Fn4015(m, z, bc, bd)
	a = m.M
	if p == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	T = 76
	if f == 0 {
		d = T
		e = c
		goto a
	}
	cN = m.G12
	if f == cN {
		goto B
	}
	cO = m.G11
	if f == cO {
		goto B
	}
	cP = m.G5
	if f != cP {
		goto ag
	}
B:
	cQ = m.G12
	bj = base.B2i32(f == cQ)
ah:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	cR = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[91])))
	if bj == 0 {
		goto ai
	}
	cS = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[99])))
	cT = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bm, aj, cT)
	a = m.M
	if A == 0 {
		goto aj
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		k = A
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bn + 1
	k = A
D:
	di = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dj = m.G22
	if di == dj {
		goto ak
	}
	H = k
	b7 = b + 68
	t = 0
	b8 = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	b9 = Fn4015(m, H, b7, b8)
	a = m.M
	if t == 0 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto m
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cb
	if cb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	cc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cc {
		goto E
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cd
	if cd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	if b9 != 0 {
		I = b9
		J = c
		goto j
	}
	d = 77
	e = c
	goto a
n:
	a7 = m.G1
	Fn4018(m, a7+45489, 74, a7+1372)
	a = m.M
	l = 0
	u = c
	goto d
o:
	cE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cF = m.G22
	if cE == cF {
		goto am
	}
	aW = b + 68
	o = 0
	w = g
	aX = -2147483648
an:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	x = Fn4015(m, w, aW, aX)
	a = m.M
	if o == aY {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto F
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	if x == 0 {
		goto n
	}
	a3 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[91])))
	ag = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[100])))
	cH = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cG, ag, cH)
	a = m.M
	if y == 0 {
		goto ao
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		h = y
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a4 + 1
	h = y
	goto k
ap:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto aq
	}
	cB = m.G17
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aQ, cC)
	a = m.M
	if cD == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aR = Fn4020(m, ad)
	a = m.M
	if aR == 0 {
		goto n
	}
	g = aR
	goto o
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
ar:
	aI = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[91])))
	ad = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[98])))
	cw = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cv, ad, cw)
	a = m.M
	if v == 0 {
		goto ap
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		g = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ + 1
	g = v
	goto o
w:
	switch l2 + -1 {
	case 0:
		ab = 0
		goto G
	case 1:
		goto as
	default:
		goto X
	}
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aC {
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aD
	if aD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto b
x:
	cp = m.G1
	cq = Fn4064(m, l3, l1+l2<<2, b+64, b+56, l2, X, cp+45519)
	a = m.M
	if cq < 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA != 0 {
		aa = aA
		goto at
	}
	L = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aB {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aB + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	aa = L
at:
	if l2 != 0 {
		c = aa
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cr != 0 {
		c = aa
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 45519
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 104795
	cs = m.G13
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, N+104387, b+32)
	a = m.M
	goto g
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	goto x
W:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ay {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	goto y
G:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aF {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aF + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	if ab != 0 {
		c = ab
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aG {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	c = Q
	goto e
as:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aE {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aE + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	ab = P
	goto G
Y:
	aK = n + 5039
	goto Z
aa:
	aL = 1
	goto ab
ac:
	aM = n + 104795
	goto ad
am:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aS {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aS + 1
aA:
	aT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aT {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aT + 1
aB:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	aW = b + 64
	o = af
	w = ae
	aX = 1
	goto an
ao:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto I
	}
	cI = m.G17
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, a5, cJ)
	a = m.M
	if cK != 0 {
		goto aC
	}
	d = 76
	e = c
	goto a
I:
	a6 = Fn4020(m, ag)
	a = m.M
	if a6 != 0 {
		h = a6
		goto k
	}
	d = 76
	e = c
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ae:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a8 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a8 + 1
aD:
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a9 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a9 + 1
aE:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto J
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	bc = b + 64
	z = ah
	p = ai
	bd = 3
	goto af
f:
	bO = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[91])))
	ar = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[101])))
	dc = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, db, ar, dc)
	a = m.M
	if F == 0 {
		goto aF
	}
	bP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bP {
		j = F
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bP + 1
	j = F
K:
	dg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dh = m.G22
	if dg == dh {
		goto aG
	}
	s = 0
	bW = b + 68
	G = j
	bX = -2147483646
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bY = Fn4015(m, G, bW, bX)
	a = m.M
	if s == 0 {
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bZ {
		goto q
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	if b0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	b1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b1 {
		goto L
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b2
	if b2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	if bY == 0 {
		goto r
	}
	I = bY
	J = r
	goto j
M:
	if 1073741823 < aq {
		r = U
		goto f
	}
	bN = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		r = U
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = U
	goto f
s:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if bL <= 1073741823 {
		goto aI
	}
	r = c
	goto f
t:
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c9 = m.G22
	if c8 == c9 {
		goto aJ
	}
	q = 0
	E = i
	bE = b + 68
	bF = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	bG = Fn4015(m, E, bE, bF)
	a = m.M
	if q == 0 {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto u
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	if bG != 0 {
		goto aL
	}
	d = 79
	e = c
	goto a
aM:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		d = T
		e = c
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		d = T
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = T
	e = c
	goto a
ag:
	bi = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bi < 0 {
		goto aM
	}
	bj = bi
	goto ah
ai:
	cX = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[102])))
	cY = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, bm, ak, cY)
	a = m.M
	if B == 0 {
		goto aN
	}
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if bq < 1073741824 {
		goto aO
	}
	if c == B {
		goto v
	}
	goto s
aj:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto O
	}
	cU = m.G17
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_GivenExceptionMatches(m, bo, cV)
	a = m.M
	if cW != 0 {
		goto aP
	}
	d = 77
	e = c
	goto a
O:
	bp = Fn4020(m, aj)
	a = m.M
	if bp != 0 {
		k = bp
		goto D
	}
	d = 77
	e = c
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
v:
	bu = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[91])))
	an = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[103])))
	c4 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, c3, an, c4)
	a = m.M
	if D == 0 {
		goto aQ
	}
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		i = D
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bv + 1
	i = D
	goto t
P:
	if 1073741823 < am {
		goto Q
	}
	bt = am + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	if c != C {
		goto s
	}
	goto v
aN:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto R
	}
	cZ = m.G17
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, bs, c0)
	a = m.M
	if c1 != 0 {
		goto aR
	}
	d = 79
	e = c
	goto a
aO:
	br = bq + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = br
	am = br
	C = B
	goto P
R:
	al = Fn4020(m, ak)
	a = m.M
	if al != 0 {
		goto aS
	}
	d = 79
	e = c
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aS:
	c2 = *(*int32)(unsafe.Add(a, uint32(al)))
	am = c2
	C = al
	goto P
Q:
	if c != C {
		goto s
	}
	goto v
aQ:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto S
	}
	c5 = m.G17
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, bw, c6)
	a = m.M
	if c7 != 0 {
		goto aT
	}
	d = 79
	e = c
	goto a
S:
	bx = Fn4020(m, an)
	a = m.M
	if bx != 0 {
		i = bx
		goto t
	}
	d = 79
	e = c
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aJ:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bA {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bA + 1
aU:
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bB {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bB + 1
aV:
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto T
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	if bD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	q = ap
	E = ao
	bE = b + 64
	bF = 2
	goto aK
aL:
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = da
	U = bG
	goto M
aI:
	bM = bL + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	aq = bM
	U = c
	goto M
r:
	d = 80
	e = r
	goto a
aF:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto aW
	}
	dd = m.G17
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bQ, de)
	a = m.M
	if df == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bR = Fn4020(m, ar)
	a = m.M
	if bR == 0 {
		goto r
	}
	j = bR
	goto K
aG:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bS {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bS + 1
aX:
	bT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bT {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bT + 1
aY:
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	s = at
	bW = b + 64
	G = as
	bX = 3
	goto aH
ak:
	au = *(*int32)(unsafe.Add(a, uint32(k)+8))
	av = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b3 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b3 + 1
aZ:
	b4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b4 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b4 + 1
a0:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto V
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	H = au
	b7 = b + 64
	t = av
	b8 = 2
	goto al
}
func Fn4092(m *base.Module) int32 {
	a := m.M
	var aB, b, P, c, D, aC, aD, aE, aF, aG, Q, E, aH, aI, aJ, aK int32
	var aL, R, r, aM, aN, aO, aP, aQ, aR, S, s, aS, aT, aU, aV, aW int32
	var aX, T, t, aY, aZ, a0, a1, a2, a3, U, F, a4, a5, a6, a7, a8 int32
	var V, f, a9, ba, bb, bc, bd, be, bf, bg, W, h, bh, bi, bj, bk int32
	var bl, bm, bn, bo, X, g, bp, bq, br, bs, bt, bu, bv, bw, Y, j int32
	var bx, by, bz, bA, bB, bC, bD, Z, u, bE, bF, bG, bH, bI, bJ, aa int32
	var v, bK, bL, bM, bN, bO, bP, ab, k, bQ, bR, bS, bT, bU, bV, bW int32
	var ac, d, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, ad, e, b8 int32
	var b9, ca, cb, L, cc, cd, ce, cf, cg, ae, w, ch, ci, cj, ck, cl int32
	var cm, af, x, cn, co, cp, cq, cr, cs, ag, G, ct, cu, cv, cw, cx int32
	var ah, H, cy, cz, cA, cB, cC, ai, y, cD, cE, cF, cG, cH, cI, aj int32
	var l, cJ, cK, cL, cM, cN, cO, cP, ak, I, cQ, cR, cS, cT, cU, al int32
	var n, cV, cW, cX, cY, cZ, c0, c1, am, J, c2, c3, c4, c5, an, i int32
	var c6, c7, c8, c9, da, db, dc, dd, ao, z, de, df, dg, dh, di, dj int32
	var ap, A, dk, dl, dm, dn, do, dp, aq, B, dq, dr, ds, dt, du, dv int32
	var ar, C, dw, dx, dy, dz, dA, dB, as, o, dC, dD, dE, dF, dG, dH int32
	var dI, at, p, dJ, dK, dL, dM, dN, dO, dP, au, q, dQ, dR, dS, dT int32
	var dU, dV, dW, av, aw, ax, N, ay, O, az, aA, K int32
	var dX, dY, dZ, d0, d1 int64
	aB = m.G0
	b = aB - 176
	m.G0 = b
	P = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		K = P
		goto b
	}
	D = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[106])))
	aF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[107])))
	aG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[108])))
	Q = Fn4109(m, b+124, b+128, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[109]))) = Q
	if Q == 0 {
		goto a
	}
	E = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[106])))
	aK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[112])))
	aL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[113])))
	R = Fn4109(m, b+120, b+128, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[114]))) = R
	if R == 0 {
		goto a
	}
	r = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[118])))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[119])))
	S = Fn4109(m, b+116, b+128, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[120]))) = S
	if S == 0 {
		goto a
	}
	s = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[106])))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[123])))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[124])))
	T = Fn4109(m, b+112, b+128, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[125]))) = T
	if T == 0 {
		goto a
	}
	t = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[106])))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[128])))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[129])))
	U = Fn4109(m, b+108, b+128, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[130]))) = U
	if U == 0 {
		goto a
	}
	F = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[106])))
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[133])))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[134])))
	V = Fn4109(m, b+104, b+128, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[135]))) = V
	if V == 0 {
		goto a
	}
	f = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ba
	dX = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dX
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	W = Fn4109(m, b+100, b+128, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143]))) = W
	if W == 0 {
		goto a
	}
	h = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147])))
	X = Fn4109(m, b+96, b+128, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148]))) = X
	if X == 0 {
		goto a
	}
	g = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	dY = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dY
	br = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
	Y = Fn4109(m, b+92, b+128, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156]))) = Y
	if Y == 0 {
		goto a
	}
	j = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162])))
	Z = Fn4109(m, b+88, b+128, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[163]))) = Z
	if Z == 0 {
		goto a
	}
	u = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[106])))
	bI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[166])))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[167])))
	aa = Fn4109(m, b+84, b+128, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[168]))) = aa
	if aa == 0 {
		goto a
	}
	v = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[106])))
	bO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[170])))
	bP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[171])))
	ab = Fn4109(m, b+80, b+128, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[172]))) = ab
	if ab == 0 {
		goto a
	}
	k = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[175])))
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[176])))
	ac = Fn4109(m, b+76, b+128, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[177]))) = ac
	if ac == 0 {
		goto a
	}
	d = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b3
	dZ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dZ
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	ad = Fn4109(m, b+72, b+128, b6, b5, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186]))) = ad
	if ad == 0 {
		goto a
	}
	e = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cb
	d0 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d0
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = L
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	ae = Fn4109(m, b+68, b+128, ce, cf, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195]))) = ae
	if ae == 0 {
		goto a
	}
	w = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[106])))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[198])))
	cm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[199])))
	af = Fn4109(m, b+64, b+128, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[200]))) = af
	if af == 0 {
		goto a
	}
	x = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[106])))
	cr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[202])))
	cs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[203])))
	ag = Fn4109(m, b+60, b+128, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[204]))) = ag
	if ag == 0 {
		goto a
	}
	G = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[106])))
	cw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[206])))
	cx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[207])))
	ah = Fn4109(m, b+56, b+128, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[208]))) = ah
	if ah == 0 {
		goto a
	}
	H = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[106])))
	cB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[210])))
	cC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[211])))
	ai = Fn4109(m, b+52, b+128, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[212]))) = ai
	if ai == 0 {
		goto a
	}
	y = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[106])))
	cH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[216])))
	cI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[217])))
	aj = Fn4109(m, b+48, b+128, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[218]))) = aj
	if aj == 0 {
		goto a
	}
	l = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106])))
	cO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[161])))
	cP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[220])))
	ak = Fn4109(m, b+44, b+128, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[221]))) = ak
	if ak == 0 {
		goto a
	}
	I = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[106])))
	cT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[158])))
	cU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[223])))
	al = Fn4109(m, b+40, b+128, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[224]))) = al
	if al == 0 {
		goto a
	}
	n = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106])))
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[228])))
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[229])))
	am = Fn4109(m, b+36, b+128, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[230]))) = am
	if am == 0 {
		goto a
	}
	J = m.G1
	d1 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d1
	c2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[106])))
	c4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[233])))
	c5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[234])))
	an = Fn4109(m, b+32, b+128, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[235]))) = an
	if an == 0 {
		goto a
	}
	i = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = da
	db = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	dc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[241])))
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[242])))
	ao = Fn4109(m, b+28, b+128, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[243]))) = ao
	if ao == 0 {
		goto a
	}
	z = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = de
	df = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
	di = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[247])))
	dj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[248])))
	ap = Fn4109(m, b+24, b+128, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[249]))) = ap
	if ap == 0 {
		goto a
	}
	A = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[106])))
	do = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[252])))
	dp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[253])))
	aq = Fn4109(m, b+20, b+128, dn, do, dp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[254]))) = aq
	if aq == 0 {
		goto a
	}
	B = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[106])))
	du = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[256])))
	dv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[257])))
	ar = Fn4109(m, b+16, b+128, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[258]))) = ar
	if ar == 0 {
		goto a
	}
	C = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[106])))
	dA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[161])))
	dB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[261])))
	as = Fn4109(m, b+12, b+128, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[262]))) = as
	if as == 0 {
		goto a
	}
	o = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[106])))
	dH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[228])))
	dI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[265])))
	at = Fn4109(m, b+8, b+128, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[266]))) = at
	if at == 0 {
		goto a
	}
	p = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[106])))
	dO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[228])))
	dP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[268])))
	au = Fn4109(m, b+4, b+128, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[269]))) = au
	if au == 0 {
		goto a
	}
	q = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[106])))
	dV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[228])))
	dW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[271])))
	av = Fn4109(m, b, b+128, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[272]))) = av
	if av == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		K = 0
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	N = 0
	if ax == N {
		aA = N
		goto c
	}
	K = N
b:
	m.G0 = b + 176
	return K
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	K = aA
	goto b
a:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		K = P
		goto b
	}
	O = -1
	az = ay + O
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		K = O
		goto b
	}
	aA = O
	goto c
}
func Fn4191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cp, b, aP, cq, aQ, al, am, aR, an, cr, cs, aS, P, aT, ao, ct int32
	var Q, cu, cv, cw, R, aU, aV, ap, aW, S, aX, s, G, aq, e, aY int32
	var T, cx, cy, cz, U, aZ, a0, a1, g, a2, cA, cB, a3, a4, V, cC int32
	var a5, ar, a6, f, as, at, a7, r, q, k, cD, cE, a8, cF, au, a9 int32
	var av, ba, aw, bb, ax, bc, bd, cG, cH, cI, be, bf, bg, bh, x, c int32
	var bi, bj, bk, cJ, cK, H, I, bl, bm, ay, az, bn, bo, v, W, y int32
	var X, d, bp, bq, br, bs, bt, bu, u, bv, bw, Y, bx, cL, cM, cN int32
	var Z, cO, aa, cP, cQ, cR, cS, cT, cU, cV, cW, cX, aA, z, by, bz int32
	var bA, cY, cZ, c0, ab, bB, bC, bD, ac, aB, c1, c2, c3, bE, bF, c4 int32
	var c5, c6, h, A, c7, c8, bG, bH, bI, bJ, c9, J, aC, bK, bL, E int32
	var da, l, bM, bN, F, db, bO, aD, bP, dc, bQ, aE, bR, bS, dd, de int32
	var df, dg, K, aF, bT, bU, dh, bV, bW, bX, L, aG, bY, bZ, ad, di int32
	var b0, b1, dj, dk, dl, ae, dm, dn, b2, b3, do, N, aH, b4, b5, t int32
	var b6, b7, af, b8, dp, dq, n, o, j, p, i, b9, ca, cb, cc, aI int32
	var aJ, aK, cd, dr, aL, aM, aN, aO, ce, ag, ah, ai, cf, cg, B, C int32
	var D, ch, ci, cj, ck, w, aj, cl, cm, ak, cn, co, O int32
	var ds int64
	_, _ = cw, cz
	cp = m.G0
	b = cp - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aP = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cq
	ds = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ds
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto k
	}
	if al == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 4999
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 104795
	cx = m.G13
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, T+104387, b)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	a1 = m.G1
	Fn4108(m, a1+4973, 149, a1+1242)
	a = m.M
	O = 0
g:
	m.G0 = b + 96
	return O
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aj == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cl {
		goto m
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cm
	if cm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		O = w
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cn {
		O = w
		goto g
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = co
	if co != 0 {
		O = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	O = w
	goto g
S:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto T
	}
	aI = aq
	aJ = 159
	aK = 0
C:
	cd = m.G1
	Fn4108(m, cd+4973, aJ, cd+1242)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = aI
	aM = dr
	aN = 0
	aO = aK
U:
	if 1073741823 < aM {
		goto D
	}
	ce = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if g == 0 {
		B = aL
		C = aN
		D = aO
		goto n
	}
	ag = aL
	ah = aN
	ai = aO
V:
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cf {
		B = ag
		C = ah
		D = ai
		goto n
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cg
	if cg != 0 {
		B = ag
		C = ah
		D = ai
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	B = ag
	C = ah
	D = ai
n:
	if B == 0 {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ch {
		goto o
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ci
	if ci != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	if D == 0 {
		w = C
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cj {
		w = C
		goto e
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ck
	if ck != 0 {
		w = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = C
	goto e
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aq = 0
	e = m.Env.PyList_New(m, aq)
	a = m.M
	if e != 0 {
		goto S
	}
	aY = m.G1
	Fn4108(m, aY+4973, 158, aY+1242)
	a = m.M
	w = 0
	goto e
A:
	if l2 != 1 {
		goto R
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aW {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aW + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	S = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aX {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aX + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	s = S
	goto p
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aU {
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aV
	if aV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto f
B:
	an = 0
	cr = m.G1
	cs = Fn4159(m, l3, l1+l2<<2, b+80, an, b+64, l2, al, cr+4999, an)
	a = m.M
	if cs < an {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aS != 0 {
		ao = aS
		goto Y
	}
	P = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	ao = P
Y:
	if l2 != 0 {
		s = ao
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ct != 0 {
		s = ao
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 4999
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 104795
	cu = m.G13
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, Q+104387, b+32)
	a = m.M
	goto k
Q:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aR {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aR + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	goto B
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cA = m.G37
	if a2 == cA {
		goto ab
	}
	cB = m.G32
	if a2 != cB {
		goto ac
	}
ab:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		a4 = 0
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a3 + 1
	a4 = 0
ad:
	a6 = 0
	f = G
	as = a4
ae:
	at = b + 84
	a7 = 0
	r = a6
	q = a7
	k = a7
d:
	if as != 0 {
		goto af
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cE = m.G37
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cD != cE {
		goto ag
	}
	if a8 <= r {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(cF+r<<2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if a9 < 1073741824 {
		aw = au
		bb = a9
		goto E
	}
	ax = au
F:
	x = r + 1
	c = ax
ah:
	if q == 0 {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bk + 1
ai:
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cK = m.G22
	if cJ == cK {
		goto aj
	}
	v = 0
	W = -2147483647
	y = s
	X = at
r:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	d = Fn4101(m, y, X, W)
	a = m.M
	if v == 0 {
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto G
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	if d != 0 {
		goto ak
	}
	n = c
	o = k
	j = f
	p = 161
	i = 0
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto H
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if i == 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aI = n
	aJ = p
	aK = o
	goto C
ac:
	V = m.Env.PyObject_GetIter(m, G)
	a = m.M
	if V == 0 {
		aI = aq
		aJ = 160
		aK = 0
		goto C
	}
	cC = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cC)+112))
	if a5 != 0 {
		a6 = -1
		f = V
		as = a5
		goto ae
	}
	ar = 0
	n = ar
	o = ar
	j = V
	p = 160
	i = ar
	goto a
I:
	n = c
	o = d
	j = f
	p = 164
	i = u
	goto a
h:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if bg <= 1073741823 {
		goto al
	}
	ag = q
	ah = e
	ai = k
	goto V
af:
	bc = m.T0[as].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if bc != 0 {
		x = r
		c = bc
		goto ah
	}
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto h
	}
	cG = m.G27
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = Fn4179(m, bd, cH)
	a = m.M
	if cI != 0 {
		goto am
	}
	n = q
	o = k
	j = f
	p = 160
	i = 0
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bb + 1
	ax = aw
	goto F
ag:
	if a8 <= r {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+16+r<<2)))
	ba = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ba {
		ax = av
		goto F
	}
	aw = av
	bb = ba
	goto E
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
al:
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	aL = q
	aM = bh
	aN = e
	aO = k
	goto U
aj:
	H = *(*int32)(unsafe.Add(a, uint32(s)+8))
	I = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bl + 1
an:
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bm + 1
ao:
	ay = 2
	az = b + 80
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		v = I
		W = ay
		y = H
		X = az
		goto r
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		v = I
		W = ay
		y = H
		X = az
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	v = I
	W = ay
	y = H
	X = az
	goto r
ak:
	if k == 0 {
		goto u
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bu
	if bu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	u = 0
	bv = m.Env.PySequence_Contains(m, g, d)
	a = m.M
	if !(u <= bv) {
		n = c
		o = d
		j = f
		p = 162
		i = u
		goto a
	}
	if bv != 0 {
		goto ap
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bw <= Y {
		goto K
	}
	if Y <= bw>>1 {
		goto K
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bx + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Y + 1
	cL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(cL+Y<<2))) = d
ar:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b7 <= af {
		goto L
	}
	if af <= b7>>1 {
		goto L
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b8 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af + 1
	dp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dp+af<<2))) = c
	r = x
	q = c
	k = d
	goto d
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	cN = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[275])))
	if Z == 0 {
		goto at
	}
	cO = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[276])))
	switch aa + -128 {
	case 0:
		goto au
	case 1:
		aA = aa
		goto v
	case 2:
		goto av
	default:
	}
	if aa != 8 {
		aA = aa
		goto v
	}
	cP = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, g, d)
	a = m.M
	h = cP
c:
	A = 166
	if h == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+87)))
	if c8&1 == 0 {
		goto aw
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bH = int32(uint32(bG) >> 3)
	switch bH {
	case 0:
		l = bH
		goto w
	case 1:
		goto ax
	default:
	}
	c9 = m.Env.PyLong_AsSsize_t(m, h)
	a = m.M
	E = c9
i:
	if E != -1 {
		l = E
		goto w
	}
ay:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		l = -1
		goto w
	}
	n = c
	o = d
	j = f
	p = A
	i = h
	goto a
K:
	cM = m.Env.PyList_Append(m, g, d)
	a = m.M
	if cM != -1 {
		goto ar
	}
	n = c
	o = d
	j = f
	p = 163
	i = u
	goto a
M:
	n = c
	o = d
	j = f
	p = 166
	i = u
	goto a
au:
	c6 = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, g, b+76, 1)
	a = m.M
	h = c6
	goto c
x:
	bD = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[278])))
	if aB != c1 {
		goto az
	}
	bE = 24
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(ac+bE)))
	if bF == 0 {
		goto N
	}
	c4 = m.T0[bF].(func(*base.Module, int32, int32, int32, int32) int32)(m, ac, at, -2147483646, 0)
	a = m.M
	h = c4
	goto c
v:
	if aA&1 == 0 {
		goto x
	}
	z = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if z == 0 {
		goto M
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = by + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = d
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[275])))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[276]))))
	if cY&2 == 0 {
		goto aC
	}
	cZ = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, g, z, 0)
	a = m.M
	ab = cZ
aD:
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		h = ab
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bC
	if bC != 0 {
		h = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	h = ab
	goto c
at:
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[277])))
	if cS != 0 {
		goto x
	}
	cT = Fn4192(m)
	a = m.M
	if cT < 0 {
		goto M
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[275])))
	if cV == 0 {
		goto x
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[276])))
	aA = cX
	goto v
av:
	cQ = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, b+76, 1, 0)
	a = m.M
	h = cQ
	goto c
aC:
	c0 = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, g, z)
	a = m.M
	ab = c0
	goto aD
N:
	c5 = m.Env.PyObject_VectorcallDict(m, ac, at, int32(-2147483646), int32(0))
	a = m.M
	h = c5
	goto c
az:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+85)))
	if c2&8 == 0 {
		goto N
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	bE = c3
	goto aA
w:
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	db = m.G37
	if F != db {
		goto aE
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if -1 < l {
		aD = l
		goto aF
	}
	aD = bO + l
aF:
	if uint32(bO) <= uint32(aD) {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
aG:
	dc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bQ = dc + aD<<2
	aE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = c
	bR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bR {
		r = x
		q = c
		k = d
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bS
	if bS != 0 {
		r = x
		q = c
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	r = x
	q = c
	k = d
	goto d
aw:
	J = m.Env.PyNumber_Index(m, h)
	a = m.M
	if J == 0 {
		goto ay
	}
	aC = Fn4155(m, J)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		E = aC
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bL
	if bL != 0 {
		E = aC
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	E = aC
	goto i
ax:
	bI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bG&2 != 0 {
		goto aH
	}
	bJ = bI
aI:
	E = bJ
	goto i
aH:
	bJ = 0 - bI
	goto aI
b:
	b6 = 0
	if b6 <= t {
		r = x
		q = c
		k = d
		goto d
	}
	n = c
	o = d
	j = f
	p = A
	i = b6
	goto a
j:
	N = m.Env.PyLong_FromSsize_t(m, l)
	a = m.M
	if N == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	aH = m.Env.PyObject_SetItem(m, e, N, c)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b4 {
		t = aH
		goto b
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b5
	if b5 != 0 {
		t = aH
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	t = aH
	goto b
aE:
	dd = m.G10
	if F != dd {
		goto aJ
	}
	de = m.G10
	df = *(*int32)(unsafe.Add(a, uint32(de)+56))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+8))
	K = m.Env.PyLong_FromSsize_t(m, l)
	a = m.M
	if K == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	aF = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, e, K, c)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bT {
		t = aF
		goto b
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bU
	if bU != 0 {
		t = aF
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	t = aF
	goto b
aJ:
	dh = *(*int32)(unsafe.Add(a, uint32(F)+84))
	bV = dh & 96
	if bV == 32 {
		goto y
	}
	bW = *(*int32)(unsafe.Add(a, uint32(F)+56))
	if bW == 0 {
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if bX == 0 {
		goto y
	}
	L = m.Env.PyLong_FromSsize_t(m, l)
	a = m.M
	if L == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	aG = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, e, L, c)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bY {
		t = aG
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bZ
	if bZ != 0 {
		t = aG
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	t = aG
	goto b
y:
	ad = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if ad == 0 {
		goto P
	}
	di = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if di == 0 {
		goto P
	}
	if -1 < l {
		ae = l
		goto z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b0 == 0 {
		ae = l
		goto z
	}
	b1 = m.T0[b0].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if b1 < 0 {
		goto aK
	}
	ae = b1 + l
z:
	dm = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	dn = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, e, ae, c)
	a = m.M
	t = dn
	goto b
P:
	if bV != 32 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(F)+56))
	if b2 == 0 {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if b3 == 0 {
		goto j
	}
	do = Fn4193(m, e, b3, l, c)
	a = m.M
	t = do
	goto b
aK:
	dj = m.G36
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_ExceptionMatches(m, dk)
	a = m.M
	if dl == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	ae = l
	goto z
L:
	dq = m.Env.PyList_Append(m, e, c)
	a = m.M
	if dq != -1 {
		r = x
		q = c
		k = d
		goto d
	}
	goto I
	goto I
}
func Fn4230(m *base.Module) int32 {
	a := m.M
	var aE, b, O, c, P, K, aF, aG, aH, aI, Q, v, aJ, aK, aL, aM int32
	var aN, R, h, aO, aP, S, aQ, aR, aS, aT, aU, aV, T, i, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, U, n, a4, a5, a6, a7, a8, a9, V, d int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, W, w, bn int32
	var bo, bp, bq, br, X, x, bs, bt, bu, bv, bw, Y, y, bx, by, bz int32
	var bA, bB, Z, z, bC, bD, bE, bF, bG, aa, A, bH, bI, bJ, bK, bL int32
	var ab, B, bM, bN, bO, bP, bQ, ac, C, bR, bS, bT, bU, bV, ad, D int32
	var bW, bX, bY, bZ, b0, ae, E, b1, b2, b3, b4, b5, af, F, b6, b7 int32
	var b8, b9, ca, ag, G, cb, cc, cd, ce, cf, ah, H, cg, ch, ci, cj int32
	var ck, ai, o, cl, cm, cn, co, cp, cq, aj, p, cr, cs, ct, cu, cv int32
	var cw, ak, q, cx, cy, cz, cA, cB, cC, al, r, cD, cE, cF, cG, cH int32
	var cI, am, s, cJ, cK, cL, cM, cN, cO, an, t, cP, cQ, cR, cS, cT int32
	var cU, ao, u, cV, cW, cX, cY, cZ, c0, ap, k, c1, c2, c3, c4, c5 int32
	var c6, c7, aq, e, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int32
	var ar, j, dk, dl, dm, dn, do, dp, dq, as, f, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, at, l, dB, dC, dD, dE, dF, dG, au, g, dH int32
	var dI, dJ, av, dK, dL, aw, dM, dN, dO, dP, ax, I, dQ, dR, dS, dT int32
	var dU, ay, az, aA, L, aB, N, aC, aD, J int32
	var dV, dW, dX int64
	aE = m.G0
	b = aE - 176
	m.G0 = b
	O = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		J = O
		goto b
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	K = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[280])))
	aH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[281])))
	aI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[282])))
	Q = Fn4243(m, b+124, b+128, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[283]))) = Q
	if Q == P {
		goto a
	}
	v = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[280])))
	aM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[286])))
	aN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[287])))
	R = Fn4243(m, b+120, b+128, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[288]))) = R
	if R == 0 {
		goto a
	}
	h = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[280])))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[294])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[295])))
	T = Fn4243(m, b+116, b+128, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[296]))) = T
	if T == 0 {
		goto a
	}
	i = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[280])))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[302])))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[303])))
	U = Fn4243(m, b+112, b+128, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[304]))) = U
	if U == 0 {
		goto a
	}
	n = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[280])))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[308])))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[309])))
	V = Fn4243(m, b+108, b+128, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[310]))) = V
	if V == 0 {
		goto a
	}
	d = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[280])))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[320])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[321])))
	W = Fn4243(m, b+104, b+128, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[322]))) = W
	if W == 0 {
		goto a
	}
	w = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[280])))
	bq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[324])))
	br = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[325])))
	X = Fn4243(m, b+100, b+128, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[326]))) = X
	if X == 0 {
		goto a
	}
	x = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[280])))
	bv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[328])))
	bw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[329])))
	Y = Fn4243(m, b+96, b+128, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[330]))) = Y
	if Y == 0 {
		goto a
	}
	y = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[280])))
	bA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[332])))
	bB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[333])))
	Z = Fn4243(m, b+92, b+128, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[334]))) = Z
	if Z == 0 {
		goto a
	}
	z = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[280])))
	bF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[337])))
	bG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[338])))
	aa = Fn4243(m, b+88, b+128, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[339]))) = aa
	if aa == 0 {
		goto a
	}
	A = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[280])))
	bK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[341])))
	bL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[342])))
	ab = Fn4243(m, b+84, b+128, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[343]))) = ab
	if ab == 0 {
		goto a
	}
	B = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[280])))
	bP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[345])))
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[342])))
	ac = Fn4243(m, b+80, b+128, bO, bP, bQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[346]))) = ac
	if ac == 0 {
		goto a
	}
	C = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[280])))
	bU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[348])))
	bV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[349])))
	ad = Fn4243(m, b+76, b+128, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[350]))) = ad
	if ad == 0 {
		goto a
	}
	D = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[280])))
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[352])))
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[349])))
	ae = Fn4243(m, b+72, b+128, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[353]))) = ae
	if ae == 0 {
		goto a
	}
	E = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[280])))
	b4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[355])))
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[356])))
	af = Fn4243(m, b+68, b+128, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[357]))) = af
	if af == 0 {
		goto a
	}
	F = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[280])))
	b9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[359])))
	ca = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[356])))
	ag = Fn4243(m, b+64, b+128, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[360]))) = ag
	if ag == 0 {
		goto a
	}
	G = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[280])))
	ce = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[363])))
	cf = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[364])))
	ah = Fn4243(m, b+60, b+128, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[365]))) = ah
	if ah == 0 {
		goto a
	}
	H = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[280])))
	cj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[367])))
	ck = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[368])))
	ai = Fn4243(m, b+56, b+128, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[369]))) = ai
	if ai == 0 {
		goto a
	}
	o = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[280])))
	cp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[372])))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[373])))
	aj = Fn4243(m, b+52, b+128, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[374]))) = aj
	if aj == 0 {
		goto a
	}
	p = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[280])))
	cv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[377])))
	cw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[378])))
	ak = Fn4243(m, b+48, b+128, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[379]))) = ak
	if ak == 0 {
		goto a
	}
	q = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[280])))
	cB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[382])))
	cC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[383])))
	al = Fn4243(m, b+44, b+128, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[384]))) = al
	if al == 0 {
		goto a
	}
	r = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[280])))
	cH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[387])))
	cI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[388])))
	am = Fn4243(m, b+40, b+128, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[389]))) = am
	if am == 0 {
		goto a
	}
	s = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[280])))
	cN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[392])))
	cO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[393])))
	an = Fn4243(m, b+36, b+128, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[394]))) = an
	if an == 0 {
		goto a
	}
	t = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[280])))
	cT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[397])))
	cU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[398])))
	ao = Fn4243(m, b+32, b+128, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[399]))) = ao
	if ao == 0 {
		goto a
	}
	u = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[280])))
	cZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[402])))
	c0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[403])))
	ap = Fn4243(m, b+28, b+128, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[404]))) = ap
	if ap == 0 {
		goto a
	}
	k = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[280])))
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[409])))
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[410])))
	aq = Fn4243(m, b+24, b+128, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[411]))) = aq
	if aq == 0 {
		goto a
	}
	e = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = da
	db = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = de
	df = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[280])))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[418])))
	di = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[419])))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dj
	ar = Fn4243(m, b+20, b+128, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[421]))) = ar
	if ar == 0 {
		goto a
	}
	j = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dn
	dV = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[425])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = base.I64_rotl(dV, int64(32))
	do = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[280])))
	dp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[426])))
	dq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[427])))
	as = Fn4243(m, b+16, b+128, do, dp, dq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[428]))) = as
	if as == 0 {
		goto a
	}
	f = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dv
	dW = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dW
	dw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[280])))
	dy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[432])))
	dz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[433])))
	dA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dA
	at = Fn4243(m, b+12, b+128, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[435]))) = at
	if at == 0 {
		goto a
	}
	l = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dC
	dX = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dX
	dD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[280])))
	dF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[439])))
	dG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[440])))
	au = Fn4243(m, b+8, b+128, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[441]))) = au
	if au == 0 {
		goto a
	}
	g = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dJ
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = av
	dK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dL
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aw
	dM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[280])))
	dN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[446])))
	dO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[447])))
	dP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dP
	ax = Fn4243(m, b+4, b+128, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[449]))) = ax
	if ax == 0 {
		goto a
	}
	I = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[280])))
	dT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[451])))
	dU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[452])))
	ay = Fn4243(m, b, b+128, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[453]))) = ay
	if ay == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		J = 0
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	L = 0
	if aA == L {
		aD = L
		goto c
	}
	J = L
b:
	m.G0 = b + 176
	return J
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	J = aD
	goto b
a:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		J = O
		goto b
	}
	N = -1
	aC = aB + N
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		J = N
		goto b
	}
	aD = N
	goto c
}
func Fn4338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, cq, b, cr, ai, aj, aC, cs, ct, o, N, cu, cv, cw, O, aD int32
	var i, z, cx, cy, A, cz, ak, p, cA, aE, al, P, cB, cC, cD, aF int32
	var aG, aH, am, aI, cE, an, f, g, aJ, aK, cF, ao, cG, B, aL, aM int32
	var cH, cI, cJ, ap, j, cK, cL, Q, R, aN, aO, aP, aQ, C, v, aR int32
	var aS, w, aT, aU, aV, aW, aX, S, aY, aZ, a0, a1, a2, a3, T, a4 int32
	var a5, a6, U, a7, a8, aq, a9, cM, V, q, k, cN, ba, cO, cP, cQ int32
	var cR, cS, ar, bb, bc, as, cT, bd, at, be, cU, cV, au, bf, c, bg int32
	var bh, cW, av, cX, D, bi, bj, cY, cZ, c0, bk, d, bl, l, c1, c2 int32
	var bm, bn, r, c3, c4, c5, bo, bp, c6, c7, aw, ax, bq, br, bs, bt int32
	var E, x, bu, bv, bw, c8, c9, F, bx, by, bz, bA, bB, bC, G, bD int32
	var bE, bF, W, bG, s, t, u, H, X, bH, bI, bJ, bK, bL, bM, bN int32
	var h, ay, da, bO, bP, az, bQ, I, bR, aA, bS, J, bT, K, bU, bV int32
	var bW, Y, bX, bY, bZ, b0, b1, b2, y, Z, aa, db, dc, ab, b3, b4 int32
	var b5, b6, ac, b7, b8, n, b9, ad, ca, cb, cc, cd, ce, cf, ae, cg int32
	var ch, af, ci, cj, ag, ck, cl, cm, e, ah, cn, co, cp, L int32
	var dd int64
	_, _, _ = cw, cD, dc
	aB = 0
	cq = m.G0
	b = cq - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	cr = m.G1
	dd = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dd
	if l3 == aB {
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto c
	}
	if ai == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 43293
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 104795
	cB = m.G13
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, P+104387, b)
	a = m.M
c:
	cp = m.G1
	Fn4242(m, cp+43262, 70, cp+919)
	a = m.M
	L = 0
e:
	m.G0 = b + 112
	return L
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ah == 0 {
		L = e
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cn {
		L = e
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = co
	if co != 0 {
		L = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	L = e
	goto e
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = an
	if ad == 0 {
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ca {
		goto i
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cb
	if cb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ce {
		goto k
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	if cf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		goto l
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if af == 0 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ci {
		goto m
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cj
	if cj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ag == 0 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ck {
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cl
	if cl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
n:
	cm = m.G1
	Fn4242(m, cm+43262, n, cm+919)
	a = m.M
	e = 0
	goto b
f:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	if s == X {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto o
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if t == 0 {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bJ {
		goto p
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	if u == 0 {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	bN = *(*int32)(unsafe.Add(a, uint32(H)+92))
	h = *(*int32)(unsafe.Add(a, uint32(bN)))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(bN))) = ay
	if h == ay {
		goto W
	}
	da = m.G5
	if h != da {
		goto X
	}
W:
	if h == 0 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	if bP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	bS = 0
	J = bS
	bT = ay
	K = bS
Y:
	Fn4340(m, H, b+96, b+92, b+88)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto H
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	bW = *(*int32)(unsafe.Add(a, uint32(H)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bT
	if Y == 0 {
		goto s
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bX {
		goto s
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY
	if bY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	if K == 0 {
		goto t
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		goto t
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b0
	if b0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	if J == 0 {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto I
	}
	db = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if db == y {
		goto I
	}
	dc = m.Env.PyException_SetTraceback(m, aa, y)
	a = m.M
I:
	ab = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = aa
	if ab == 0 {
		goto v
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b3 {
		goto v
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b4
	if b4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if Z == 0 {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b6
	if b6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	ac = 75
	if y == 0 {
		n = ac
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		n = ac
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b8
	if b8 != 0 {
		n = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = ac
	goto a
g:
	bG = 0
	s = bG
	t = bG
	u = W
	goto f
x:
	W = 0
	goto g
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		e = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bF + 1
	e = i
	goto b
J:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[455])))
	ao = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[320])))
	cG = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cF, ao, cG)
	a = m.M
	if B == aJ {
		goto aa
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aL + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	j = B
ac:
	cK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cL = m.G22
	if cK == cL {
		goto ad
	}
	C = j
	v = 0
	aR = b + 68
	aS = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	w = Fn4239(m, C, aR, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	if v == 0 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto K
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	if w == 0 {
		goto af
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)+92))
	S = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = an
	if S == 0 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if g == 0 {
		e = w
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		e = w
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		e = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = w
	goto b
ag:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aH + 1
ah:
	am = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aI + 1
ai:
	cE = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	an = p
	f = am
	g = cE
	goto J
aj:
	if o == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	if aG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
B:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	cx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+87)))
	if cy&16 == z {
		goto Z
	}
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(A)+92))
	ak = cz
ak:
	p = *(*int32)(unsafe.Add(a, uint32(ak)))
	if p == 0 {
		goto al
	}
	cA = m.G5
	if p != cA {
		goto ag
	}
al:
	aE = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aE != 0 {
		ak = aE
		goto ak
	}
	al = 0
	an = al
	f = al
	g = al
	goto J
F:
	if l2 != 1 {
		goto V
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aD + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	i = O
	goto B
G:
	cs = m.G1
	ct = Fn4333(m, l3, l1+l2<<2, b+64, b+60, l2, ai, cs+43293)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ct < 0 {
		goto aj
	}
	if l2 != 0 {
		i = o
		goto B
	}
	if o != 0 {
		i = o
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 43293
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 104795
	cu = m.G13
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, N+104387, b+32)
	a = m.M
	goto c
U:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aC {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aC + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	goto G
d:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U == a6 {
		goto C
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
C:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+88))
	cM = m.G3
	V = 73
	if a9 == aq {
		n = V
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cM)))
	if q == k {
		goto D
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cN)+84))
	if ba&67108864 == 0 {
		goto ao
	}
	cO = Fn4339(m, q, k)
	a = m.M
	au = cO
L:
	if au == 0 {
		n = V
		goto a
	}
D:
	bf = m.G1
	Fn4242(m, bf+43262, 73, bf+919)
	a = m.M
	Fn4340(m, A, b+108, b+100, b+104)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 1
ap:
	bh = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[455])))
	av = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[456])))
	cX = *(*int32)(unsafe.Add(a, uint32(av)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cW, av, cX)
	a = m.M
	if D == 0 {
		goto aq
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		d = D
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bi + 1
	d = D
M:
	bl = 0
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto ar
	}
	s = d
	t = 0
	u = bl
	goto f
aa:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto as
	}
	cH = m.G17
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, aM, cI)
	a = m.M
	if cJ == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	ap = Fn4249(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	if ap == 0 {
		goto d
	}
	j = ap
	goto ac
ad:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aN {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN + 1
at:
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aO + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto N
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	C = R
	v = Q
	aR = b + 64
	aS = 2
	goto ae
af:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a4 {
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a5
	if a5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto d
ao:
	cP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+84))
	if -1 < cQ {
		goto h
	}
	if -1 < ba {
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if cR&1073741824 == 0 {
		goto h
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cS&64 == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if ar == 0 {
		goto av
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if bb < 1 {
		n = V
		goto a
	}
	bc = bb
	as = ar + 16
aw:
	cT = *(*int32)(unsafe.Add(a, uint32(as)))
	if cT == k {
		goto D
	}
	bd = bc + -1
	if bd == 0 {
		n = V
		goto a
	}
	bc = bd
	as = as + 4
	goto aw
h:
	cV = m.Env.PyErr_GivenExceptionMatches(m, q, k)
	a = m.M
	au = cV
	goto L
av:
	at = q
ax:
	if at == 0 {
		goto ay
	}
	be = *(*int32)(unsafe.Add(a, uint32(at)+128))
	if be != k {
		at = be
		goto ax
	}
	goto D
ay:
	cU = m.G19
	au = base.B2i32(k == cU)
	goto L
aq:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto az
	}
	cY = m.G17
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, bj, cZ)
	a = m.M
	if c0 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bk = Fn4249(m, av)
	a = m.M
	if bk == 0 {
		goto x
	}
	d = bk
	goto M
ar:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = m.G25
	if c1 != c2 {
		goto aA
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		r = c
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bm + 1
	r = c
O:
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[457])))
	c5 = m.Env.PyDict_SetItem(m, l, c4, r)
	a = m.M
	if 0 <= c5 {
		goto aB
	}
	s = d
	t = l
	u = r
	goto f
aA:
	bn = m.Env.PyObject_Str(m, c)
	a = m.M
	if bn == 0 {
		s = d
		t = l
		u = bl
		goto f
	}
	r = bn
	goto O
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto P
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c7 = m.G22
	if c6 == c7 {
		goto aC
	}
	E = d
	x = 0
	bu = b + 64 | 4
	bv = -2147483645
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	bw = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c9
	F = Fn4239(m, E, bu, bv)
	a = m.M
	if x == 0 {
		goto E
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		goto E
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto Q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bB {
		goto R
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bC
	if bC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	if F == 0 {
		goto x
	}
	G = 0
	Fn4275(m, F, G, G, c)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		W = G
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		W = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	W = G
	goto g
aC:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bq + 1
aE:
	br = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < br {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = br + 1
aF:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto S
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	E = aw
	x = ax
	bu = b + 64
	bv = 4
	goto aD
X:
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bQ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bQ + 1
aG:
	I = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if I != 0 {
		goto aH
	}
	aA = 0
T:
	J = aA
	bT = h
	K = az
	goto Y
aH:
	bR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bR {
		aA = I
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bR + 1
	aA = I
	goto T
}
func Fn5731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, b, aj, b4, J, ak, T, al, U, am, b5, b6, V, an, W, ao int32
	var K, b7, b8, b9, ca, cb, ap, X, Y, aq, cc, ar, as, Z, q, r int32
	var cd, ce, cf, cg, at, c, au, s, av, ch, ci, t, aw, ax, ay, az int32
	var cj, ck, aA, p, aB, aC, aD, aE, cl, cm, aF, aa, aG, aH, cn, co int32
	var aI, cp, aJ, cq, cr, h, cs, aK, ct, aL, cu, aM, cv, cw, i, aN int32
	var aO, cx, aP, cy, aQ, cz, cA, j, cB, aR, aS, cC, aT, cD, aU, cE int32
	var cF, aV, cG, cH, cI, cJ, aW, aX, L, aY, aZ, cK, a0, cL, a1, cM int32
	var e, cN, a2, cO, a3, cP, cQ, d, cR, w, cS, cT, ab, cU, cV, cW int32
	var a4, k, cX, cY, cZ, c0, c1, ac, a5, a6, c2, x, a7, a8, c3, a9 int32
	var c4, ad, c5, y, ba, bb, c6, c7, c8, bc, l, c9, da, ae, af, bd int32
	var be, bf, bg, z, bh, u, bi, bj, bk, bl, bm, bn, db, ag, dc, A int32
	var bo, bp, dd, de, df, bq, n, dg, dh, ah, ai, br, bs, bt, bu, B int32
	var bv, v, bw, bx, by, bz, bA, bB, bC, bD, C, D, E, bE, bF, N int32
	var bG, di, bH, bI, bJ, bK, bL, bM, f, g, bN, F, G, bO, bP, bQ int32
	var bR, bS, bT, o, O, bU, bV, P, bW, bX, H, Q, dj, dk, dl, R int32
	var bY, bZ, S, b0, b1, b2, I int32
	var dm int64
	_, _ = b9, dl
	b3 = m.G0
	b = b3 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	dm = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dm
	if l3 == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto c
	}
	if J == 0 {
		goto t
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto u
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 37075
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 21106
	b7 = m.G13
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, K+104387, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	b2 = m.G1
	Fn5516(m, b2+37035, 782, b2+2659)
	a = m.M
	I = 0
e:
	m.G0 = b + 80
	return I
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bY {
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bZ
	if bZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 37075
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 21106
	dj = m.G13
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, Q+104387, b+32)
	a = m.M
	goto c
S:
	H = q + 2
	goto b
T:
	H = q + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
U:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	av = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	t = m.Env.PyObject_VectorcallMethod(m, ci, b+64, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if t == 0 {
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
W:
	az = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aA = 0
	p = m.Env.PyObject_VectorcallMethod(m, ck, b+64, int32(-2147483646), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if p != 0 {
		goto X
	}
	f = aA
	g = 807
a:
	bN = m.G1
	Fn5516(m, bN+37035, g, bN+2659)
	a = m.M
	F = f
	G = 0
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		goto x
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bP
	if bP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if p == 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	if F == 0 {
		o = G
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bS {
		o = G
		goto g
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bT
	if bT != 0 {
		o = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	o = G
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bU {
		goto n
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bV
	if bV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		I = o
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		I = o
		goto e
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bX
	if bX != 0 {
		I = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	I = o
	goto e
y:
	ap = (2 - l2) & 3
	if ap == 0 {
		Z = l2
		goto Z
	}
	X = l2
	Y = b + 56 + l2<<2
	aq = ap
aa:
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cc == 0 {
		H = X
		goto b
	}
	ar = X + 1
	as = aq + -1
	if as != 0 {
		X = ar
		Y = Y + 4
		aq = as
		goto aa
	}
	Z = ar
Z:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = Z
	r = b + 56 + Z<<2
ab:
	cd = *(*int32)(unsafe.Add(a, uint32(r)))
	if cd == 0 {
		H = q
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ce != 0 {
		goto ac
	}
	H = q + 1
	goto b
P:
	ca = m.G1
	cb = Fn5653(m, l3, ak, b+64, b+56, l2, J, ca+37075)
	a = m.M
	if cb < 0 {
		goto c
	}
	goto y
t:
	if l2 != 2 {
		goto R
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto f
u:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < am {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	b5 = m.G1
	b6 = Fn5653(m, l3, ak, b+64, b+56, l2, J, b5+37075)
	a = m.M
	if b6 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto y
Q:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto u
ac:
	cf = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cf == 0 {
		goto S
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cg == 0 {
		goto T
	}
	at = q + 4
	if at != 2 {
		q = at
		r = r + 16
		goto ab
	}
	goto f
z:
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	f = bK
	g = bM
	goto a
A:
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	di = m.G5
	if 1073741823 < bG {
		f = di
		g = aK
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bH
	bI = m.G5
	bJ = 810
	if bH != 0 {
		f = bI
		g = bJ
		goto a
	}
	bK = bI
	bL = N
	bM = bJ
	goto z
o:
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bE {
		f = C
		g = E
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bF
	if bF != 0 {
		f = C
		g = E
		goto a
	}
	bK = C
	bL = D
	bM = E
	goto z
h:
	N = j
	goto A
p:
	f = e
	g = 812
	goto a
q:
	f = e
	g = 814
	goto a
V:
	bD = m.G1
	Fn5516(m, bD+37035, 806, bD+2659)
	a = m.M
	o = 0
	goto g
X:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
ah:
	aE = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aF = 0
	aa = m.Env.PyObject_VectorcallMethod(m, cm, b+64, int32(-2147483646), aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto B
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if aa == 0 {
		f = aF
		g = 808
		goto a
	}
	cn = m.G5
	if aa != cn {
		e = aa
		goto i
	}
	co = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[466])))
	cp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aJ == 0 {
		goto ai
	}
	cq = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, s, aI)
	a = m.M
	h = cq
aj:
	cs = m.G5
	aK = 810
	if h == 0 {
		f = cs
		g = aK
		goto a
	}
	ct = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[467])))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aM == 0 {
		goto ak
	}
	cv = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, h, aL)
	a = m.M
	i = cv
al:
	if i != 0 {
		goto am
	}
	N = h
	goto A
i:
	cN = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[468])))
	cO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if a3 == 0 {
		goto an
	}
	cP = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, s, a2)
	a = m.M
	d = cP
ao:
	if d != 0 {
		goto ap
	}
	f = e
	g = 811
	goto a
ai:
	cr = m.Env.PyObject_GetAttr(m, s, aI)
	a = m.M
	h = cr
	goto aj
ak:
	cw = m.Env.PyObject_GetAttr(m, h, aL)
	a = m.M
	i = cw
	goto al
am:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	cx = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[463])))
	cy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aQ == 0 {
		goto aq
	}
	cz = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, i, aP)
	a = m.M
	j = cz
ar:
	cB = m.G5
	if j != 0 {
		goto as
	}
	C = cB
	D = i
	E = 810
	goto o
aq:
	cA = m.Env.PyObject_GetAttr(m, i, aP)
	a = m.M
	j = cA
	goto ar
as:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	cC = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[469])))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cD)+64))
	if aU == 0 {
		goto at
	}
	cE = m.G1
	cF = m.Env.Py_EnterRecursiveCall(m, cE+8445)
	a = m.M
	if cF != 0 {
		goto h
	}
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, j, aT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aV != 0 {
		L = aV
		goto E
	}
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG != 0 {
		goto h
	}
	cH = m.G1
	cI = m.G18
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	m.Env.PyErr_SetString(m, cJ, cH+40250)
	a = m.M
	goto h
E:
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
	cK = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < a0 {
		e = L
		goto i
	}
	cL = m.G5
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = a1
	if a1 != 0 {
		e = L
		goto i
	}
	cM = m.G5
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	e = L
	goto i
at:
	aW = 0
	aX = m.Env.PyObject_Call(m, j, aT, aW)
	a = m.M
	if aX == aW {
		goto h
	}
	L = aX
	goto E
an:
	cQ = m.Env.PyObject_GetAttr(m, s, a2)
	a = m.M
	d = cQ
	goto ao
ap:
	cR = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[470])))
	cS = m.G5
	if w != cS {
		goto au
	}
	cT = m.G5
	if d != cT {
		goto j
	}
	x = 1
k:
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
	c3 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[471])))
	if x == 0 {
		goto av
	}
	c4 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[472])))
	c5 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, a9, ad, c5)
	a = m.M
	if y == 0 {
		goto aw
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		l = y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ba + 1
	l = y
H:
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	da = m.G22
	if c9 == da {
		goto ax
	}
	z = l
	bh = b + 64 | 4
	u = 0
	bi = -2147483645
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	bj = Fn5509(m, z, bh, bi)
	a = m.M
	if u == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto I
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	if bj == 0 {
		goto p
	}
	bC = bj
az:
	F = e
	G = bC
	goto Y
aA:
	c2 = m.Env.PyUnicode_Equal(m, d, w)
	a = m.M
	x = base.B2i32(c2 != 0)
	goto k
j:
	a4 = 811
	k = m.Env.PyObject_RichCompare(m, d, w, int32(2))
	a = m.M
	if k != 0 {
		goto aB
	}
	C = e
	D = d
	E = a4
	goto o
au:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cU = m.G23
	if ab == cU {
		goto j
	}
	cV = m.G24
	if ab != cV {
		goto aC
	}
	if d != w {
		goto j
	}
	x = 1
	goto k
aC:
	cW = m.G25
	if ab != cW {
		goto j
	}
	if d != w {
		goto aA
	}
	x = 1
	goto k
aB:
	cX = m.G12
	if k == cX {
		goto J
	}
	cY = m.G11
	if k == cY {
		goto J
	}
	cZ = m.G5
	if k != cZ {
		goto aD
	}
J:
	c0 = m.G12
	ac = base.B2i32(k == c0)
aE:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	if 0 <= ac {
		x = ac
		goto k
	}
	C = e
	D = d
	E = a4
	goto o
aD:
	c1 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	ac = c1
	goto aE
av:
	db = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[473])))
	dc = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, a9, ag, dc)
	a = m.M
	if A == 0 {
		goto aF
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		n = A
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo + 1
	n = A
L:
	dg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dh = m.G22
	if dg == dh {
		goto aG
	}
	B = n
	bv = b + 64 | 4
	v = 0
	bw = -2147483645
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	bx = Fn5509(m, B, bv, bw)
	a = m.M
	if v == 0 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto s
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	if bx == 0 {
		goto q
	}
	bC = bx
	goto az
aw:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto aI
	}
	c6 = m.G17
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bb, c7)
	a = m.M
	if c8 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bc = Fn5519(m, ad)
	a = m.M
	if bc == 0 {
		goto p
	}
	l = bc
	goto H
ax:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bd {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bd + 1
aJ:
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
aK:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto N
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	z = ae
	bh = b + 64
	u = af
	bi = 4
	goto ay
aF:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aL
	}
	dd = m.G17
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bp, de)
	a = m.M
	if df == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bq = Fn5519(m, ag)
	a = m.M
	if bq == 0 {
		goto q
	}
	n = bq
	goto L
aG:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < br {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = br + 1
aM:
	bs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bs {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bs + 1
aN:
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto O
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	B = ah
	bv = b + 64
	v = ai
	bw = 4
	goto aH
}
func Fn6991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, cr, b, cs, al, am, aI, ct, cu, u, U, cv, cw, cx, V, aJ int32
	var J, aK, aL, cy, an, cz, K, aM, W, cA, cB, cC, aN, aO, aP, cD int32
	var cE, cF, aQ, ao, aR, aS, v, L, q, c, aT, cG, aU, cH, aV, cI int32
	var cJ, j, aW, cK, cL, aX, aY, X, cM, aZ, e, ap, a0, a1, k, cN int32
	var cO, a2, C, cP, aq, a3, ar, a4, as, a5, cQ, at, Y, au, a6, cR int32
	var cS, cT, a7, a8, a9, ba, o, bb, bc, cU, bd, cV, cW, av, be, cX int32
	var cY, cZ, c0, aw, bf, d, bg, bh, bi, bj, bk, p, bl, c1, bm, c2 int32
	var c3, c4, c5, bn, c6, c7, bo, c8, c9, bp, bq, br, ax, r, bs, bt int32
	var da, db, ay, bu, bv, dc, D, az, aA, aB, bw, E, bx, aC, l, n int32
	var dd, Z, by, bz, bA, F, bB, bC, bD, de, aa, df, N, bE, bF, dg int32
	var dh, di, dj, dk, dl, bG, dm, bH, bI, bJ, bK, bL, bM, w, bN, bO int32
	var bP, bQ, bR, dn, ab, do, O, bS, bT, dp, dq, dr, ds, dt, du, bU int32
	var dv, bV, dw, dx, dy, dz, x, bW, bX, bY, bZ, dA, ac, P, Q, b0 int32
	var b1, b2, b3, b4, b5, G, H, y, b6, b7, dB, b8, dC, b9, dD, dE int32
	var s, dF, aD, dG, aE, ca, cb, ad, R, aF, cc, cd, f, g, h, i int32
	var ae, ce, cf, af, ag, ah, ai, cg, ch, I, t, S, aj, ci, cj, ck int32
	var cl, cm, aG, z, A, cn, co, B, ak, cp, cq, T int32
	var dH int64
	_, _, _, _, _, _ = cx, cC, c4, dl, du, dz
	aH = 0
	cr = m.G0
	b = cr - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	cs = m.G1
	dH = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dH
	if l3 == aH {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto b
	}
	if al == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 12749
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 104795
	cA = m.G13
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, W+104387, b+32)
	a = m.M
b:
	aS = m.G1
	Fn6807(m, aS+12720, 355, aS+839)
	a = m.M
	T = 0
g:
	m.G0 = b + 112
	return T
h:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ak == 0 {
		T = B
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cp {
		T = B
		goto g
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cq
	if cq != 0 {
		T = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	T = B
	goto g
d:
	cn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cn {
		B = A
		goto h
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = co
	if co != 0 {
		B = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	B = A
	goto h
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj == 0 {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ci {
		goto k
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cj
	if cj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
k:
	if t == 0 {
		goto l
	}
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ck {
		goto l
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cl
	if cl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	cm = m.G1
	Fn6807(m, cm+12720, S, cm+839)
	a = m.M
	aG = 0
	if I == aG {
		B = aG
		goto h
	}
	z = I
	A = aG
	goto d
A:
	L = 0
	q = 356
	c = m.Env.PyList_New(m, L)
	a = m.M
	if c != 0 {
		goto V
	}
	aT = 0
	f = aT
	g = L
	h = aT
	i = q
a:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		goto m
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ce {
		goto m
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cf
	if cf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
m:
	if f == 0 {
		I = g
		t = h
		S = i
		goto e
	}
	af = f
	ag = g
	ah = h
	ai = i
W:
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cg {
		I = ag
		t = ah
		S = ai
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ch
	if ch != 0 {
		I = ag
		t = ah
		S = ai
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	I = ag
	t = ah
	S = ai
	goto e
X:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto B
	}
	cD = m.G17
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aP, cE)
	a = m.M
	if cF != 0 {
		goto Y
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	aR = aQ
Z:
	I = 0
	t = aR
	S = 356
	goto e
aa:
	if u == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto b
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
n:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	aL = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[475])))
	an = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[476])))
	cz = *(*int32)(unsafe.Add(a, uint32(an)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, cy, an, cz)
	a = m.M
	if K == aK {
		goto X
	}
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aM {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aM + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	v = K
	goto A
y:
	if l2 != 1 {
		goto U
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aJ + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	J = V
	goto n
z:
	ct = m.G1
	cu = Fn6927(m, l3, l1+l2<<2, b+88, b+96, l2, al, ct+12749)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cu < 0 {
		goto aa
	}
	if l2 != 0 {
		J = u
		goto n
	}
	if u != 0 {
		J = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U + 12749
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U + 104795
	cv = m.G13
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, U+104387, b+64)
	a = m.M
	goto b
T:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aI {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aI + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	goto z
B:
	ao = Fn6810(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	if ao != 0 {
		v = ao
		goto A
	}
	aR = 0
	goto Z
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
V:
	cG = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[477])))
	cH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aV == 0 {
		goto ae
	}
	cI = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, J, aU)
	a = m.M
	j = cI
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	if j != 0 {
		goto ag
	}
	f = c
	g = L
	h = 0
	i = q
	goto a
ae:
	cJ = m.Env.PyObject_GetAttr(m, J, aU)
	a = m.M
	j = cJ
	goto af
ag:
	aW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cK = m.G37
	if aW == cK {
		goto ah
	}
	cL = m.G32
	if aW != cL {
		goto ai
	}
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aX + 1
aj:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	e = j
	ap = aY
ak:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	k = 0
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ap != 0 {
		goto am
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cO = m.G37
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cN != cO {
		goto an
	}
	if a2 <= C {
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(cP+C<<2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if a3 < 1073741824 {
		as = aq
		a5 = a3
		goto D
	}
	at = C
	Y = aq
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at + 1
	y = Y
ao:
	if k == 0 {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b6 {
		goto o
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	if b7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	dB = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[478])))
	dC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if b9 == 0 {
		goto ap
	}
	dD = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, y, b8)
	a = m.M
	s = dD
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	if s == 0 {
		R = y
		goto F
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dF <= aD {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD + 1
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dG+aD<<2))) = s
	ad = 0
p:
	if ad == 0 {
		k = y
		goto al
	}
	R = y
F:
	aF = 0
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cc {
		f = c
		g = aF
		h = e
		i = q
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cd
	if cd != 0 {
		f = c
		g = aF
		h = e
		i = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	f = c
	g = aF
	h = e
	i = q
	goto a
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = -1
	X = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if X == 0 {
		f = c
		g = L
		h = 0
		i = q
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cM)+112))
	if aZ == 0 {
		f = c
		g = L
		h = X
		i = q
		goto a
	}
	e = X
	ap = aZ
	goto ak
c:
	f = G
	g = 0
	h = H
	i = q
	goto a
as:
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
	cU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cU)+64))
	if bd == 0 {
		goto at
	}
	cV = m.G1
	cW = m.Env.Py_EnterRecursiveCall(m, cV+8445)
	a = m.M
	if cW == 0 {
		goto au
	}
	G = 0
	H = o
	goto c
av:
	if k != 0 {
		R = k
		goto F
	}
	G = c
	H = e
	goto c
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto H
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	if k == 0 {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto q
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	o = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if o != 0 {
		goto as
	}
	G = c
	H = 0
	goto c
am:
	au = m.T0[ap].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	if au != 0 {
		y = au
		goto ao
	}
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto i
	}
	cR = m.G27
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = Fn6831(m, a6, cS)
	a = m.M
	if cT == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(as))) = a5 + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	at = cQ
	Y = as
	goto E
an:
	if a2 <= C {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e+16+C<<2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a4 {
		at = C
		Y = ar
		goto E
	}
	as = ar
	a5 = a4
	goto D
I:
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
J:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto aw
	}
	f = bi
	g = d
	h = 0
	i = 357
	goto a
at:
	aw = 0
	bf = m.Env.PyObject_Call(m, v, o, aw)
	a = m.M
	if bf == aw {
		G = aw
		H = o
		goto c
	}
	d = bf
	goto I
au:
	av = 0
	be = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, v, o, av)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if be != 0 {
		d = be
		goto I
	}
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX != 0 {
		G = av
		H = o
		goto c
	}
	cY = m.G1
	cZ = m.G18
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	m.Env.PyErr_SetString(m, c0, cY+40250)
	a = m.M
	G = av
	H = o
	goto c
aw:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bl
	c1 = m.G5
	if d == c1 {
		bm = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bm + 14935
		c2 = m.G4
		c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
		c4 = m.Env.PyErr_Format(m, c3, bm+104551, b)
		a = m.M
		c5 = m.G5
		f = p
		g = c5
		h = bl
		i = 359
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = m.G10
	c7 = m.G1
	if bn == c6 {
		goto ax
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[479])))
	c8 = m.G38
	if bn != c8 {
		goto ay
	}
ax:
	c9 = m.Env.PyDict_Size(m, d)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		br = 1
		goto az
	}
	bq = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + bq
	br = bq
az:
	bw = br
	E = d
	bx = c9
aA:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	l = aC
	n = aC
L:
	dd = Fn6959(m, E, bx, b+100, b+108, b+104, bw)
	a = m.M
	switch dd + 1 {
	case 0:
		P = l
		Q = n
		b0 = 359
		goto aB
	case 1:
		goto aC
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto r
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == bA {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	bD = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[475])))
	aa = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[480])))
	df = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, de, aa, df)
	a = m.M
	if N == 0 {
		goto aD
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		w = N
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bE + 1
	w = N
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	bN = 360
	bO = m.Env.PyObject_HasAttrWithError(m, F, w)
	a = m.M
	if bO == -1 {
		ac = bN
		goto t
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if bO != 0 {
		goto aE
	}
	bR = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[475])))
	ab = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[481])))
	do = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dn, ab, do)
	a = m.M
	if O == 0 {
		goto aF
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bS {
		x = O
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bS + 1
	x = O
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	bW = m.Env.PyObject_HasAttrWithError(m, F, x)
	a = m.M
	if bW == -1 {
		ac = bN
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bX {
		goto P
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bZ
	if bW == bZ {
		l = Z
		n = F
		goto L
	}
aE:
	dA = m.Env.PyDict_SetItem(m, p, Z, F)
	a = m.M
	if dA == 0 {
		l = Z
		n = F
		goto L
	}
	ac = 358
t:
	P = Z
	Q = F
	b0 = ac
aB:
	if P == 0 {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	if Q == 0 {
		goto v
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b3 {
		goto v
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4
	if b4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	f = p
	g = d
	h = E
	i = b0
	goto a
Q:
	af = p
	ag = d
	ah = b5
	ai = 359
	goto W
ay:
	if bo == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	ax = 0
	r = m.Env.PyObject_VectorcallMethod(m, bo, b+88, int32(-2147483647), ax)
	a = m.M
	if r != 0 {
		goto aH
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	b5 = bs
	goto Q
w:
	bw = aA
	E = aB
	bx = 0
	goto aA
j:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	az = 0
	if D == az {
		b5 = az
		goto Q
	}
	aA = az
	aB = D
	goto w
aG:
	dc = m.Env.PyObject_GetIter(m, d)
	a = m.M
	D = dc
	goto j
aH:
	bt = *(*int32)(unsafe.Add(a, uint32(r)+4))
	da = m.G32
	if bt == da {
		aA = ax
		aB = r
		goto w
	}
	db = m.G37
	if bt == db {
		aA = ax
		aB = r
		goto w
	}
	ay = m.Env.PyObject_GetIter(m, r)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bu {
		D = ay
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bv
	if bv != 0 {
		D = ay
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	D = ay
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ac = 360
	goto t
R:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bV
	dw = m.G1
	dx = m.G14
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, dw+56908, b+16)
	a = m.M
	goto f
aC:
	bH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bH {
		goto S
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bI
	if bI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	if l == 0 {
		goto x
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		goto x
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if n == 0 {
		z = d
		A = p
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		z = d
		A = p
		goto d
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	if bM != 0 {
		z = d
		A = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	z = d
	A = p
	goto d
aD:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aI
	}
	dg = m.G17
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bF, dh)
	a = m.M
	if di == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[482])))
	dl = m.Env.PyObject_GetOptionalAttr(m, dk, aa, b+88)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bG != 0 {
		w = bG
		goto M
	}
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		bV = aa
		goto R
	}
	goto f
aF:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aJ
	}
	dp = m.G17
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bT, dq)
	a = m.M
	if dr == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[482])))
	du = m.Env.PyObject_GetOptionalAttr(m, dt, ab, b+88)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bU != 0 {
		x = bU
		goto O
	}
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv != 0 {
		goto f
	}
	bV = ab
	goto R
ap:
	dE = m.Env.PyObject_GetAttr(m, y, b8)
	a = m.M
	s = dE
	goto aq
ar:
	aE = m.Env.PyList_Append(m, c, s)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		ad = aE
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		ad = aE
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	ad = aE
	goto p
}
func Fn7209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cl, b, aP, cm, aq, ar, aQ, as, aR, cn, co, aS, cp, S, aT, at int32
	var cq, T, cr, cs, ct, U, aU, aV, V, aW, au, av, aX, cu, W, aY int32
	var c, X, aw, aZ, Y, cv, ax, q, cw, a0, ay, v, cx, a1, a2, a3 int32
	var cy, cz, cA, Z, a4, a5, a6, a7, az, a8, cB, w, x, y, a9, cC int32
	var cD, cE, cF, cG, cH, ba, bb, bc, bd, be, bf, d, aa, aA, z, cI int32
	var f, cJ, cK, aB, aC, bg, bh, bi, bj, A, bk, bl, ab, bm, cL, r int32
	var bn, J, bo, bp, bq, br, K, aD, bs, bt, B, C, bu, bv, bw, cM int32
	var cN, D, cO, aE, cP, bx, e, cQ, cR, cS, cT, cU, ac, by, bz, cV int32
	var cW, L, bA, cX, bB, cY, cZ, c0, c1, c2, aF, ad, g, bC, bD, E int32
	var bE, N, ae, bF, bG, bH, c3, c4, h, bI, aG, c5, bJ, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, af, s, ag, dh, di, F, bK, bL int32
	var bM, dj, dk, dl, G, aH, bN, bO, aI, aJ, bP, bQ, ah, O, ai, dm int32
	var t, bR, aj, H, bS, bT, bU, bV, bW, bX, bY, aK, aL, ak, bZ, b0 int32
	var aM, aN, aO, b1, b2, b3, i, j, k, l, al, b4, b5, P, n, o int32
	var p, am, b6, b7, an, b8, b9, ca, cb, cc, cd, ce, cf, cg, u, ao int32
	var ch, ci, ap, cj, ck, Q int32
	var dn int64
	var do, dp, dq, R, I, dr, ds float64
	_, _, _ = ct, cx, cA
	cl = m.G0
	b = cl - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aP = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm
	dn = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dn
	if l3 == 0 {
		goto z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto j
	}
	if aq == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 46835
	cx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Y
	}
	a1 = v + 4536
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	if l2 < 1 {
		goto aa
	}
	a2 = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	if l2 < 1 {
		goto ac
	}
	a3 = v + 21106
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	cy = m.G13
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, v+104387, b)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	a6 = m.G1
	Fn7028(m, a6+46817, 284, a6+1830)
	a = m.M
	Q = 0
e:
	m.G0 = b + 96
	return Q
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cC = m.G23
	if a9 != cC {
		goto ae
	}
	do = *(*float64)(unsafe.Add(a, uint32(X)+8))
	R = do
D:
	if base.F64_ne(R, float64(-1)) != 0 {
		goto E
	}
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto E
	}
	cF = m.G26
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = Fn7171(m, Y, cG)
	a = m.M
	if cH != 0 {
		goto af
	}
	B = 290
	C = 0
c:
	bu = B
	bv = C
	bw = 0
ag:
	Fn7173(m, Y, x, y, w)
	a = m.M
	i = bu
	j = bv
	k = 0
	l = bw
f:
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if al == 0 {
		P = i
		n = j
		o = k
		p = l
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b4 {
		P = i
		n = j
		o = k
		p = l
		goto g
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b5
	if b5 != 0 {
		P = i
		n = j
		o = k
		p = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	P = i
	n = j
	o = k
	p = l
g:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am == 0 {
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b6 {
		goto l
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b7
	if b7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an == 0 {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b8 {
		goto m
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = b9
	if b9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
m:
	if o == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		goto n
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if p == 0 {
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto o
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if n == 0 {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto p
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	if cf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	cg = m.G1
	Fn7028(m, cg+46817, P, cg+1830)
	a = m.M
	u = 0
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao == 0 {
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ch {
		goto r
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ci
	if ci != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		Q = u
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cj {
		Q = u
		goto e
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ck
	if ck != 0 {
		Q = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	Q = u
	goto e
ah:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a7 + 1
ai:
	az = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a8 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a8 + 1
aj:
	cB = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	w = cB
	x = az
	y = q
	goto C
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	aZ = b + 60
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	ax = cv
ak:
	q = *(*int32)(unsafe.Add(a, uint32(ax)))
	if q == 0 {
		goto al
	}
	cw = m.G5
	if q != cw {
		goto ah
	}
al:
	a0 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if a0 != 0 {
		ax = a0
		goto ak
	}
	ay = 0
	w = ay
	x = ay
	y = ay
	goto C
z:
	switch l2 + -1 {
	case 0:
		au = 0
		goto F
	case 1:
		goto am
	default:
		goto X
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
A:
	cn = m.G1
	co = Fn7161(m, l3, l1+l2<<2, b+56, b+72, l2, aq, cn+46835)
	a = m.M
	if co < 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aS != 0 {
		at = aS
		goto an
	}
	cp = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[485])))
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	at = S
an:
	if l2 != 0 {
		c = at
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cq != 0 {
		c = at
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 46835
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 104795
	cr = m.G13
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, T+104387, b+32)
	a = m.M
	goto j
B:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	goto A
W:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto B
F:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aX + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	if au != 0 {
		c = au
		goto h
	}
	cu = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[485])))
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aY {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aY + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	c = W
	goto h
am:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aW {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aW + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	au = V
	goto F
Y:
	a1 = v + 5039
	goto Z
aa:
	a2 = 1
	goto ab
ac:
	a3 = v + 104795
	goto ad
ae:
	cD = m.G24
	if a9 == cD {
		dp = m.Env.PyLong_AsDouble(m, X)
		a = m.M
		R = dp
		goto D
	}
	dq = Fn7210(m, X)
	a = m.M
	R = dq
	goto D
G:
	i = b1
	j = b2
	k = 0
	l = b3
	goto f
s:
	b1 = aN
	b2 = 0
	b3 = aO
	goto G
t:
	aN = aM
	aO = 0
	goto s
au:
	cM = m.G5
	cN = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[486])))
	if d == cM {
		goto H
	}
	cO = m.G5
	if D == cO {
		goto H
	}
	if D == d {
		goto b
	}
	I = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 15 < uint32(aE) {
		goto av
	}
	cP = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if base.F64_ge(I, base.F64_convert_i32_s(cP*(1-aE&3))) != 0 {
		goto b
	}
	g = 0
a:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto I
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if g == 0 {
		goto aw
	}
	E = m.Env.PyFloat_FromDouble(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	bE = 294
	if E == 0 {
		aM = bE
		goto t
	}
	N = m.Env.PyNumber_TrueDivide(m, E, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	ae = 0
	if N == ae {
		i = bE
		j = ae
		k = ae
		l = ae
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bF {
		u = N
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bG
	if bG != 0 {
		u = N
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = N
	goto q
af:
	aA = m.G1
	Fn7028(m, aA+46817, 290, aA+1830)
	a = m.M
	Fn7172(m, Y, b+92, b+88, b+84)
	a = m.M
	z = 292
	cI = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[487])))
	f = Fn7014(m, cI)
	a = m.M
	if f != 0 {
		goto ax
	}
	B = z
	C = 0
	goto c
E:
	if x == 0 {
		goto u
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if y == 0 {
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		goto v
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bd
	if bd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if w == 0 {
		goto w
	}
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	d = m.Env.PyFloat_FromDouble(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	aa = 293
	if d != 0 {
		goto au
	}
	aM = aa
	goto t
ax:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cK = m.G22
	if cJ == cK {
		goto ay
	}
	A = f
	bk = aZ
	bl = -2147483648
	ab = 0
az:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	bm = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cL
	r = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[489])))
	if r == 0 {
		bu = z
		bv = A
		bw = ab
		goto ag
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bn {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bn + 1
aA:
	J = m.Env.PyObject_Vectorcall(m, A, bk, bl, r)
	a = m.M
	Fn6994(m, ab)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	K = 0
	if J == K {
		B = z
		C = K
		goto c
	}
	aD = 0
	Fn7066(m, J, aD, aD, aD)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		B = z
		C = K
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		B = z
		C = K
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	B = z
	C = K
	goto c
ay:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bg {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bg + 1
aB:
	bh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bh {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bh + 1
aC:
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
	A = aB
	bk = b + 56
	bl = 1
	ab = aC
	goto az
aD:
	ak = 0
	Fn7066(m, H, ak, ak, ak)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bZ {
		goto M
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b0
	if b0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aN = ag
	aO = ak
	goto s
x:
	b1 = aK
	b2 = aL
	b3 = 0
	goto G
N:
	ad = 0
	if aF < ad {
		i = aa
		j = ad
		k = ad
		l = ad
		goto f
	}
	g = aF
	goto a
O:
	c1 = m.Env.PyObject_RichCompare(m, d, c, int32(1))
	a = m.M
	c2 = Fn7211(m, c1)
	a = m.M
	aF = c2
	goto N
b:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = m.G23
	if bB != cY {
		goto aE
	}
	dr = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ds = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_le(dr, ds) == 0 {
		goto aF
	}
	g = 1
	goto a
i:
	bA = 0
	if L < bA {
		aK = aa
		aL = bA
		goto x
	}
	if L != 0 {
		goto aG
	}
	g = 0
	goto a
H:
	cV = m.Env.PyObject_RichCompare(m, D, d, int32(1))
	a = m.M
	cW = Fn7211(m, cV)
	a = m.M
	L = cW
	goto i
av:
	if uint64(base.I64_reinterpret_f64(I)<<1) < 18437736874454810624 {
		goto aH
	}
	if base.F64_ge(I, float64(0)) != 0 {
		goto b
	}
	g = 0
	goto a
aH:
	bx = aE & 3
	if base.F64_ge(I, float64(0)) == 0 {
		goto aI
	}
	if 1 < uint32(bx) {
		goto b
	}
	if base.F64_lt(I, float64(1.073741824e+09)) != 0 {
		g = 0
		goto a
	}
aJ:
	e = m.Env.PyObject_RichCompare(m, D, d, int32(1))
	a = m.M
	if e == 0 {
		aM = aa
		goto t
	}
	cQ = m.G12
	if e == cQ {
		goto P
	}
	cR = m.G11
	if e == cR {
		goto P
	}
	cS = m.G5
	if e != cS {
		goto aK
	}
P:
	cT = m.G12
	ac = base.B2i32(e == cT)
aL:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		L = ac
		goto i
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		L = ac
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	L = ac
	goto i
aI:
	if bx == 0 {
		g = 0
		goto a
	}
	if base.F64_gt(I, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto aJ
aK:
	cU = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	ac = cU
	goto aL
aG:
	cX = m.G5
	if d == cX {
		goto O
	}
	goto b
aF:
	g = 0
	goto a
aE:
	cZ = m.G24
	if bB != cZ {
		goto O
	}
	c0 = Fn7212(m, d, c)
	a = m.M
	aF = c0
	goto N
aw:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[487])))
	h = Fn7014(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	if h == 0 {
		bI = 0
		P = 296
		n = bI
		o = bH
		p = bI
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = m.G25
	if aG != c5 {
		goto aM
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		s = c
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
	s = c
Q:
	ag = 296
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[490])))
	F = m.Env.PyUnicode_Concat(m, di, s)
	a = m.M
	if F != 0 {
		goto aN
	}
	bK = 0
	i = ag
	j = bK
	k = s
	l = bK
	goto f
aM:
	c6 = m.G24
	if aG != c6 {
		goto aO
	}
	c7 = m.G24
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+44))
	c9 = m.T0[c8].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	af = c9
R:
	if af != 0 {
		s = af
		goto Q
	}
	aN = 296
	aO = 0
	goto s
aO:
	da = m.G23
	if aG == da {
		db = m.G23
		dc = *(*int32)(unsafe.Add(a, uint32(db)+44))
		dd = m.T0[dc].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		af = dd
		goto R
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[491])))
	dg = m.Env.PyObject_Format(m, c, df)
	a = m.M
	af = dg
	goto R
aN:
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	dj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dk = m.G22
	if dj == dk {
		goto aP
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ah = -2147483648
	O = dl
	ai = aZ
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	dm = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[489])))
	if t == 0 {
		aK = ag
		aL = F
		goto x
	}
	bR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bR + 1
aQ:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	H = m.Env.PyObject_Vectorcall(m, aj, ai, ah, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	Fn6994(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bS {
		goto T
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bT
	if bT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	bW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bW {
		goto V
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bX
	if bX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bY
	if H != 0 {
		goto aD
	}
	aK = ag
	aL = bY
	goto x
aP:
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bN {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bN + 1
aR:
	bO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bO {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bO + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	aI = 1
	aJ = b + 56
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bP {
		ah = aI
		O = G
		ai = aJ
		goto y
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	if bQ != 0 {
		ah = aI
		O = G
		ai = aJ
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ah = aI
	O = G
	ai = aJ
	goto y
}
func Fn8506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, b7, d, b8, ai, aj, aG, ak, b9, ca, t, Q, cb, cc, cd, R int32
	var aH, c, ce, aI, cf, aJ, cg, S, ch, ci, cj, aK, aL, ck, T, aM int32
	var n, aN, cl, al, aO, cm, cn, aP, aQ, am, co, cp, an, aR, aS, u int32
	var cq, ao, aT, cr, cs, aU, ct, aV, cu, aW, cv, cw, U, H, cx, ap int32
	var aX, cy, cz, aY, b, aq, cA, aZ, cB, a0, cC, cD, f, cE, cF, cG int32
	var cH, a1, a2, a3, a4, a5, cI, a6, cJ, a7, cK, cL, C, a8, a9, cM int32
	var cN, V, cO, ba, cP, cQ, l, cR, bb, cS, bc, cT, cU, e, W, bd int32
	var be, bf, ar, cV, bg, bh, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, X, c7, Y, as, bi, k, bj, c8, c9, da, bk, at, bl, bm, g int32
	var db, au, bn, dc, dd, bo, bp, Z, bq, de, df, dg, br, dh, di, aa int32
	var h, dj, av, bs, dk, dl, bt, bu, ab, bv, dm, dn, bw, bx, by, bz int32
	var bA, do, bB, dp, bC, dq, dr, i, ds, dt, du, dv, bD, bE, bF, bG int32
	var dw, bH, dx, bI, dy, dz, ac, j, dA, aw, bJ, dB, dC, bK, bL, ad int32
	var bM, dD, dE, o, p, q, r, ae, ax, ay, az, aA, bN, bO, aB, bP int32
	var bQ, bR, bS, D, bT, bU, bV, I, J, K, L, N, bW, bX, v, w int32
	var x, y, bY, bZ, E, F, G, z, A, B, b0, b1, O, af, b2, aC int32
	var dF, aD, ag, aE, b3, s, ah, b4, b5, b6, P int32
	var dG int64
	_, _ = cd, cj
	aF = 0
	b7 = m.G0
	d = b7 - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aF
	b8 = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = dG
	if l3 == aF {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto b
	}
	if ai == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 79860
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S + 3037
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S + 104795
	ch = m.G13
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, S+104387, d)
	a = m.M
b:
	b6 = m.G1
	Fn8287(m, b6+79830, 1190, b6+1665)
	a = m.M
	P = 0
e:
	m.G0 = d + 80
	return P
p:
	if T != 0 {
		goto N
	}
	aM = m.G1
	Fn8287(m, aM+79830, 1191, aM+1665)
	a = m.M
O:
	s = 0
f:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if ah == 0 {
		P = s
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b4 {
		P = s
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b5
	if b5 != 0 {
		P = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	P = s
	goto e
P:
	ck = m.Env.PyObject_GetAttr(m, c, aI)
	a = m.M
	T = ck
	goto p
Q:
	if t == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
j:
	ce = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[493])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aJ == 0 {
		goto P
	}
	cg = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, c, aI)
	a = m.M
	T = cg
	goto p
n:
	if l2 != 1 {
		goto M
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aH {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aH + 1
R:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = R
	c = R
	goto j
o:
	ak = 0
	b9 = m.G1
	ca = Fn8405(m, l3, l1+l2<<2, d+64, ak, d+60, l2, ai, b9+79860, ak)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if ca < ak {
		goto Q
	}
	if l2 != 0 {
		c = t
		goto j
	}
	if t != 0 {
		c = t
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Q + 79860
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Q + 3037
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Q + 104795
	cb = m.G13
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, Q+104387, d+32)
	a = m.M
	goto b
L:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aG {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG + 1
S:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aj
	goto o
q:
	if 1073741823 < aD {
		s = ag
		goto f
	}
	b3 = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = b3
	if b3 != 0 {
		s = ag
		goto f
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	s = ag
	goto f
r:
	dF = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = dF
	ag = 0
	aE = aC
	goto q
N:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n != 0 {
		goto T
	}
	aN = 0
	o = T
	p = aN
	q = aN
	r = 1191
a:
	ae = o
	ax = p
	ay = q
	az = 0
	aA = r
U:
	bN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
s:
	aB = 0
	if ay == aB {
		v = aB
		w = ax
		x = az
		y = aA
		goto k
	}
	I = aB
	J = ax
	K = ay
	L = az
	N = aA
t:
	bW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bW {
		v = I
		w = J
		x = L
		y = N
		goto k
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bX
	if bX != 0 {
		v = I
		w = J
		x = L
		y = N
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	v = I
	w = J
	x = L
	y = N
k:
	if x == 0 {
		E = v
		F = w
		G = y
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bY {
		E = v
		F = w
		G = y
		goto g
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ
	if bZ != 0 {
		E = v
		F = w
		G = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	E = v
	F = w
	G = y
g:
	if E == 0 {
		O = F
		af = G
		goto l
	}
	z = E
	A = F
	B = G
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		O = A
		af = B
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		O = A
		af = B
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	O = A
	af = B
l:
	b2 = m.G1
	Fn8287(m, b2+79830, af, b2+1665)
	a = m.M
	if O != 0 {
		aC = O
		goto r
	}
	goto O
u:
	bV = 0
	I = bV
	J = bV
	K = n
	L = bU
	N = 1191
	goto t
c:
	bT = m.G1
	Fn8287(m, bT+79830, D, bT+1665)
	a = m.M
	aC = b
	goto r
i:
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	if bR <= 1073741823 {
		goto V
	}
	s = b
	goto f
v:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto i
T:
	cl = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[493])))
	aO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aO {
		aP = al
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aO + 1
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[493])))
	aP = cn
W:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
X:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = am
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = c
	an = m.Env.PyObject_VectorcallMethod(m, cp, d+64, int32(-2147483647), am)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if an == 0 {
		bU = am
		goto u
	}
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if u == 0 {
		o = an
		p = 0
		q = n
		r = 1191
		goto a
	}
	cq = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[495])))
	aT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aT {
		aU = ao
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aT + 1
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[495])))
	aU = cs
Y:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aU
	ct = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[496])))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aW == 0 {
		goto Z
	}
	cv = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, aV)
	a = m.M
	U = cv
aa:
	if U == 0 {
		bU = u
		goto u
	}
	H = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if H != 0 {
		goto ab
	}
	ae = U
	ax = 0
	ay = n
	az = u
	aA = 1191
	goto U
Z:
	cw = m.Env.PyObject_GetAttr(m, c, aV)
	a = m.M
	U = cw
	goto aa
ab:
	cx = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[496])))
	aX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aX {
		aY = ap
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aX + 1
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[496])))
	aY = cz
ac:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aY
	b = m.Env.PyList_New(m, int32(3))
	a = m.M
	if b == 0 {
		I = H
		J = 0
		K = n
		L = u
		N = 1191
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(aq))) = n
	cA = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[496])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a0 == 0 {
		goto ad
	}
	cC = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	f = cC
ae:
	if f != 0 {
		goto af
	}
	D = 1193
	goto c
ad:
	cD = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	f = cD
	goto ae
af:
	cE = m.G12
	if f == cE {
		goto x
	}
	cF = m.G11
	if f == cF {
		goto x
	}
	cG = m.G5
	if f != cG {
		goto ag
	}
x:
	cH = m.G12
	a3 = base.B2i32(f == cH)
ah:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if a3 != 0 {
		goto d
	}
	cI = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[497])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if a7 == 0 {
		goto ai
	}
	cK = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	C = cK
aj:
	if C != 0 {
		goto ak
	}
	D = 1194
	goto c
ag:
	a1 = 0
	a2 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if a1 <= a2 {
		a3 = a2
		goto ah
	}
	o = f
	p = b
	q = a1
	r = 1193
	goto a
d:
	do = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[498])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bC == 0 {
		goto al
	}
	dq = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, c, bB)
	a = m.M
	i = dq
am:
	if i != 0 {
		goto an
	}
	D = 1199
	goto c
ai:
	cL = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	C = cL
	goto aj
ak:
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto z
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	cM = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if C == cM {
		goto ao
	}
	cO = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[497])))
	if V == 0 {
		goto ap
	}
	cP = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	l = cP
aq:
	if l != 0 {
		goto ar
	}
	D = 1195
	goto c
A:
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto d
B:
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto d
	}
	bA = g
	goto A
ao:
	dg = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[499])))
	if V == 0 {
		goto as
	}
	dh = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	aa = dh
at:
	if aa != 0 {
		goto au
	}
	D = 1197
	goto c
ap:
	cQ = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	l = cQ
	goto aq
ar:
	cR = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[500])))
	cS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if bc == 0 {
		goto av
	}
	cT = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, l, bb)
	a = m.M
	e = cT
aw:
	W = 0
	bd = 1195
	if e == W {
		o = l
		p = b
		q = W
		r = bd
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cV = m.G25
	if ar != cV {
		goto ax
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if bg <= 1073741823 {
		goto ay
	}
	k = e
m:
	bj = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = c9
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = k
	da = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+16))
	at = Fn8468(m, d+64, 3, da+11, bk<<25>>31+int32(uint32(bk)>>2)&7)
	a = m.M
	if at == 0 {
		o = k
		p = b
		q = W
		r = bd
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto D
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g != 0 {
		goto az
	}
	z = at
	A = b
	B = 1195
	goto h
av:
	cU = m.Env.PyObject_GetAttr(m, l, bb)
	a = m.M
	e = cU
	goto aw
E:
	if 1073741823 < as {
		k = Y
		goto m
	}
	bi = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		k = Y
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = Y
	goto m
ax:
	cW = m.G24
	if ar != cW {
		goto aA
	}
	cX = m.G24
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+44))
	cZ = m.T0[cY].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	X = cZ
F:
	if X != 0 {
		goto aB
	}
	z = e
	A = b
	B = 1195
	goto h
ay:
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	Y = e
	as = bh
	goto E
aA:
	c0 = m.G23
	if ar == c0 {
		c1 = m.G23
		c2 = *(*int32)(unsafe.Add(a, uint32(c1)+44))
		c3 = m.T0[c2].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		X = c3
		goto F
	}
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[503])))
	c6 = m.Env.PyObject_Format(m, e, c5)
	a = m.M
	X = c6
	goto F
aB:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = X
	as = c7
	goto E
az:
	db = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[497])))
	bn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bn {
		bo = au
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bn + 1
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[497])))
	bo = dd
aC:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bp <= Z {
		goto G
	}
	if Z <= bp>>1 {
		goto G
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bq + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z + 1
	de = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(de+Z<<2))) = g
	goto B
G:
	df = m.Env.PyList_Append(m, b, g)
	a = m.M
	if df != -1 {
		goto B
	}
	o = g
	p = b
	q = W
	r = 1195
	goto a
as:
	di = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	aa = di
	goto at
au:
	h = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if h == 0 {
		o = aa
		p = b
		q = 0
		r = 1197
		goto a
	}
	dj = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[499])))
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bs {
		bt = av
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bs + 1
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[499])))
	bt = dl
aE:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bu <= ab {
		goto H
	}
	if ab <= bu>>1 {
		goto H
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bv + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab + 1
	dm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dm+ab<<2))) = h
aG:
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx == 0 {
		bA = h
		goto A
	}
	goto d
H:
	dn = m.Env.PyList_Append(m, b, h)
	a = m.M
	if dn != -1 {
		goto aG
	}
	z = h
	A = b
	B = 1197
	goto h
al:
	dr = m.Env.PyObject_GetAttr(m, c, bB)
	a = m.M
	i = dr
	goto am
an:
	ds = m.G12
	if i == ds {
		goto I
	}
	dt = m.G11
	if i == dt {
		goto I
	}
	du = m.G5
	if i != du {
		goto aH
	}
I:
	dv = m.G12
	bE = base.B2i32(i == dv)
aI:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto J
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	if bE == 0 {
		goto i
	}
	dw = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[504])))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bI == 0 {
		goto aJ
	}
	dy = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, bH)
	a = m.M
	ac = dy
aK:
	if ac != 0 {
		goto aL
	}
	D = 1200
	goto c
aH:
	bD = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bD {
		bE = bD
		goto aI
	}
	E = i
	F = b
	G = 1199
	goto g
aJ:
	dz = m.Env.PyObject_GetAttr(m, c, bH)
	a = m.M
	ac = dz
	goto aK
aL:
	j = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if j == 0 {
		z = ac
		A = b
		B = 1200
		goto h
	}
	dA = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[504])))
	bJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bJ {
		bK = aw
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bJ + 1
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[504])))
	bK = dC
aM:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bL <= ad {
		goto K
	}
	if ad <= bL>>1 {
		goto K
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bM + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad + 1
	dD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dD+ad<<2))) = j
	goto v
K:
	dE = m.Env.PyList_Append(m, b, j)
	a = m.M
	if dE != -1 {
		goto v
	}
	o = j
	p = b
	q = 0
	r = 1200
	goto a
V:
	bS = bR + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	aD = bS
	ag = b
	aE = b
	goto q
}
func Fn9422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, b, S, b7, E, aq, T, ar, U, as, V, at, W, au, b8, b9 int32
	var X, av, Y, aw, Z, ax, aa, ay, F, ca, cb, cc, cd, ce, az, aA int32
	var ab, aB, ac, cf, aC, aD, ad, n, o, cg, ch, ci, cj, aE, aF, ck int32
	var s, i, d, c, cl, cm, cn, aG, aH, e, aI, co, G, cp, cq, cr int32
	var aJ, cs, aK, aL, ct, cu, cv, cw, aM, aN, cx, aO, aP, cy, aQ, cz int32
	var aR, cA, aS, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, ae, cL, aT int32
	var cM, aU, aV, aW, cN, aX, aY, cO, cP, aZ, cQ, a0, a1, cR, cS, a2 int32
	var cT, a3, a4, p, t, cU, cV, a5, a6, cW, a7, cX, a8, cY, a9, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, g, f, ba, c9, da, db, bb int32
	var bc, bd, dc, j, be, dd, de, q, bf, bg, bh, bi, bj, bk, df, dg int32
	var dh, bl, bm, bn, di, dj, dk, dl, bo, bp, k, bq, l, br, bs, dm int32
	var bt, dn, do, dp, bu, bv, bw, bx, by, bz, u, v, w, bA, bB, x int32
	var y, af, ag, ah, ai, bC, bD, z, A, aj, bE, bF, bG, bH, bI, bJ int32
	var ak, B, r, dq, H, al, am, bK, an, bL, h, I, bM, bN, J, bO int32
	var bP, K, bQ, bR, L, bS, bT, C, N, dr, ds, dt, O, bU, bV, P int32
	var bW, bX, Q, bY, bZ, R, b0, b1, b2, D int32
	var b3, du, dv int64
	var dw, dx, b4, ao, dy, b5, ap, dz float64
	_, _, _, _ = cc, cJ, c7, dt
	b6 = m.G0
	b = b6 - 144
	m.G0 = b
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b3
	S = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b7
	du = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[506])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[507])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dv
	if l3 == 0 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto i
	}
	if E == 0 {
		goto C
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto T
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 45850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 21106
	ca = m.G13
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, F+104387, b+32)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if P == 0 {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		goto p
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bX
	if bX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if Q == 0 {
		goto q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		goto q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bZ
	if bZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	R = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if R == 0 {
		goto r
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b0 {
		goto r
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b1
	if b1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	b2 = m.G1
	Fn9234(m, b2+45831, 818, b2+2736)
	a = m.M
	D = 0
k:
	m.G0 = b + 144
	return D
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if O == 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bU {
		goto j
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bV
	if bV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto j
c:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N + 45850
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N + 21106
	dr = m.G13
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, N+104387, b+64)
	a = m.M
	goto i
W:
	C = o + 2
	goto c
X:
	C = o + 3
	goto c
l:
	ck = m.G12
	s = *(*int32)(unsafe.Add(a, uint32(b)+140))
	i = *(*int32)(unsafe.Add(a, uint32(b)+136))
	d = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ck == c {
		goto G
	}
	cl = m.G11
	if c == cl {
		goto G
	}
	cm = m.G5
	if c != cm {
		goto Y
	}
G:
	cn = m.G12
	aH = base.B2i32(c == cn)
Z:
	e = m.Env.PyDict_New(m)
	a = m.M
	if aH == 0 {
		goto aa
	}
	if e != 0 {
		goto ab
	}
	an = 820
H:
	bL = m.G1
	Fn9234(m, bL+45831, an, bL+2736)
	a = m.M
	h = 0
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if I == 0 {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bM {
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bN
	if bN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if J == 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bO {
		goto t
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bP
	if bP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	K = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if K == 0 {
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bQ {
		goto u
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bR
	if bR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	L = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if L == 0 {
		D = h
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		D = h
		goto k
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bT
	if bT != 0 {
		D = h
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	D = h
	goto k
I:
	az = 0
	aA = (az - l2) & 3
	if aA == az {
		ad = l2
		goto ac
	}
	ab = b + 128 + l2<<2
	aB = aA
	ac = l2
ad:
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cf == 0 {
		C = ac
		goto c
	}
	aC = ac + 1
	aD = aB + -1
	if aD != 0 {
		ab = ab + 4
		aB = aD
		ac = aC
		goto ad
	}
	ad = aC
ac:
	if uint32(l2+-1) < 3 {
		goto l
	}
	n = b + 128 + ad<<2
	o = ad
ae:
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	if cg == 0 {
		C = o
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ch != 0 {
		goto af
	}
	C = o + 1
	goto c
T:
	cd = m.G1
	ce = Fn9374(m, l3, aq, b+96, b+128, l2, E, cd+45850)
	a = m.M
	if ce < 0 {
		goto i
	}
	goto I
C:
	if l2 != 4 {
		goto V
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aa
	goto l
D:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	b8 = m.G1
	b9 = Fn9374(m, l3, aq, b+96, b+128, l2, E, b8+45850)
	a = m.M
	if b9 < 0 {
		goto i
	}
	if 3 < uint32(l2) {
		goto l
	}
	goto I
E:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	goto D
F:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	goto E
U:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	goto F
af:
	ci = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if ci == 0 {
		goto W
	}
	cj = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if cj == 0 {
		goto X
	}
	aE = 4
	aF = o + aE
	if aF != aE {
		n = n + 16
		o = aF
		goto ae
	}
	goto l
Y:
	aG = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aG {
		aH = aG
		goto Z
	}
	an = 819
	goto H
J:
	if 1073741823 < al {
		h = H
		goto d
	}
	bK = al + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bK
	if bK != 0 {
		h = H
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	h = H
	goto d
e:
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	H = B
	al = dq
	am = r
	goto J
K:
	if A == 0 {
		goto v
	}
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bF {
		goto v
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bG
	if bG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	if z == 0 {
		goto w
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bH {
		goto w
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bI
	if bI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	bJ = m.G1
	Fn9234(m, bJ+45831, bE, bJ+2736)
	a = m.M
	ak = 0
	if aj == ak {
		h = ak
		goto d
	}
	B = ak
	r = aj
	goto e
x:
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	z = af
	A = ag
	aj = ai
	bE = ah
	goto K
m:
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	x = 0
	if u == x {
		z = x
		A = v
		aj = x
		bE = w
		goto K
	}
	y = u
	af = x
	ag = v
	ah = w
	ai = x
	goto x
f:
	bz = 0
	u = bz
	v = bz
	w = 820
	goto m
g:
	di = m.G12
	if s == di {
		goto N
	}
	dj = m.G11
	if s == dj {
		goto N
	}
	dk = m.G5
	if s != dk {
		goto ao
	}
N:
	dl = m.G12
	bp = base.B2i32(s == dl)
ap:
	if bp == 0 {
		goto aq
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		goto O
	}
	bq = 823
	l = m.Env.PyList_New(m, int32(1))
	a = m.M
	if l != 0 {
		goto ar
	}
	br = 0
	y = k
	af = br
	ag = br
	ah = bq
	ai = e
	goto x
P:
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	goto g
aa:
	if e != 0 {
		goto as
	}
	an = 822
	goto H
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = m.G23
	if aI != co {
		goto at
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = m.G23
	if G != cp {
		goto au
	}
	dw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dx = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cq = m.Env.PyFloat_FromDouble(m, base.F64_add(dw, dx))
	a = m.M
	g = cq
a:
	if g == 0 {
		goto f
	}
	f = g
b:
	ba = 0
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[508])))
	db = m.Env.PyDict_SetItem(m, e, da, f)
	a = m.M
	if ba <= db {
		goto av
	}
	u = f
	v = ba
	w = 820
	goto m
aw:
	c8 = m.Env.PyNumber_Add(m, c, d)
	a = m.M
	g = c8
	goto a
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)+48))
	if a5 == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 == 0 {
		goto n
	}
	cW = m.G34
	a7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if cW != a7 {
		g = a7
		goto a
	}
	cX = m.G34
	a8 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < a8 {
		goto n
	}
	cY = m.G34
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = a9
	if a9 != 0 {
		goto n
	}
	cZ = m.G34
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 43
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c1
	c4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	c5 = m.G13
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, c4+104640, b+16)
	a = m.M
	goto f
z:
	dz = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cV = m.Env.PyFloat_FromDouble(m, base.F64_add(ap, dz))
	a = m.M
	g = cV
	goto a
ax:
	ap = base.F64_convert_i32_s(a3)
	goto z
ay:
	b5 = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(b5, float64(-1)) != 0 {
		ap = b5
		goto z
	}
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU != 0 {
		goto f
	}
	ap = float64(-1)
	goto z
h:
	*(*int32)(unsafe.Add(a, uint32(p))) = t + 1
	f = p
	goto b
at:
	cK = m.G24
	if aI != cK {
		goto aw
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cL = m.G24
	if ae != cL {
		goto az
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aT) {
		goto aA
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = cM * (1 - aT&3)
	if aU != 0 {
		goto aB
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if aV < 1073741824 {
		p = d
		t = aV
		goto h
	}
	f = d
	goto b
au:
	cr = m.G24
	if G != cr {
		goto aC
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aJ) {
		goto aD
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = cs * (1 - aJ&3)
	if aK != 0 {
		goto aE
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL < 1073741824 {
		p = c
		t = aL
		goto h
	}
	f = c
	goto b
aC:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if cv&1 == 0 {
		goto A
	}
	cw = m.G23
	aM = *(*int32)(unsafe.Add(a, uint32(cw)+48))
	if aM == 0 {
		goto A
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN == 0 {
		goto A
	}
	cx = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	g = cx
	goto a
B:
	dy = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cu = m.Env.PyFloat_FromDouble(m, base.F64_add(ao, dy))
	a = m.M
	g = cu
	goto a
aE:
	ao = base.F64_convert_i32_s(aK)
	goto B
aD:
	b4 = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(b4, float64(-1)) != 0 {
		ao = b4
		goto B
	}
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		ao = float64(-1)
		goto B
	}
	goto f
A:
	aO = *(*int32)(unsafe.Add(a, uint32(G)+48))
	if aO == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP == 0 {
		goto o
	}
	cy = m.G34
	aQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if cy != aQ {
		g = aQ
		goto a
	}
	cz = m.G34
	aR = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aR {
		goto o
	}
	cA = m.G34
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = aS
	if aS != 0 {
		goto o
	}
	cB = m.G34
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 43
	cC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cD
	cG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	cH = m.G13
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, cG+104640, b)
	a = m.M
	goto f
az:
	cS = m.G23
	if ae != cS {
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(a2) {
		goto ay
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = cT * (1 - a2&3)
	if a3 != 0 {
		goto ax
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= a4 {
		f = d
		goto b
	}
	p = d
	t = a4
	goto h
Q:
	cQ = m.G24
	a0 = *(*int32)(unsafe.Add(a, uint32(cQ)+48))
	if a0 == 0 {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 == 0 {
		goto y
	}
	cR = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	g = cR
	goto a
aA:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cP&1 == 0 {
		goto Q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ < 1073741824 {
		p = c
		t = aZ
		goto h
	}
	f = c
	goto b
aB:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aW) {
		goto Q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = cN * (1 - aW&3)
	if aX != 0 {
		goto aF
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY < 1073741824 {
		p = c
		t = aY
		goto h
	}
	f = c
	goto b
aF:
	cO = m.Env.PyLong_FromSsize_t(m, aX+aU)
	a = m.M
	g = cO
	goto a
av:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc == 0 {
		bn = f
		goto P
	}
	goto g
as:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bd + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	dc = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[509])))
	if j == 0 {
		bj = i
		goto aH
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = be + 1
aI:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[510])))
	q = m.Env.PyObject_VectorcallMethod(m, de, b+96, int32(-2147483647), j)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto R
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto S
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	if q != 0 {
		goto aJ
	}
	bj = 0
aH:
	u = 0
	v = bj
	w = 822
	goto m
aJ:
	bk = 0
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[508])))
	dh = m.Env.PyDict_SetItem(m, e, dg, q)
	a = m.M
	if !(bk <= dh) {
		u = q
		v = bk
		w = 822
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bl {
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	if bm != 0 {
		goto g
	}
	bn = q
	goto P
O:
	by = m.G1
	Fn9234(m, by+45831, 823, by+2736)
	a = m.M
	B = 0
	r = e
	goto e
ao:
	bo = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if bo < 0 {
		goto O
	}
	bp = bo
	goto ap
aq:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if bw <= 1073741823 {
		goto aK
	}
	h = e
	goto d
ar:
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bs + 1
aL:
	dm = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(dm))) = e
	bt = 0
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[511])))
	dp = m.Env.PyDict_SetItem(m, k, do, l)
	a = m.M
	if !(bt <= dp) {
		y = k
		af = l
		ag = bt
		ah = bq
		ai = e
		goto x
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		B = k
		r = e
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		B = k
		r = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	B = k
	r = e
	goto e
aK:
	bx = bw + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	H = e
	al = bx
	am = e
	goto J
}
