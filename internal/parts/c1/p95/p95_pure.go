//go:build !arm64 && !amd64

package p95

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p94"
	"unsafe"
)

func Fn507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, cX, b, u, al, am, aN, an, aO, ao, aP, ap, cY, cZ, c0, c1 int32
	var aq, aQ, c2, c3, aR, c4, c5, c6, c7, ar, aS, aT, c8, B, aU, as int32
	var aV, c9, aW, da, aX, at, aY, db, aZ, dc, a0, au, a1, dd, a2, de int32
	var a3, av, a4, df, a5, dg, a6, aw, dh, C, di, dj, dk, D, a7, a8 int32
	var ax, a9, E, ba, bb, ay, bc, dl, bd, dm, az, be, dn, do, bf, dp int32
	var dq, dr, ds, aA, bg, bh, dt, F, bi, aB, bj, du, bk, dv, bl, aC int32
	var bm, dw, bn, dx, bo, aD, bp, dy, bq, dz, br, aE, bs, dA, bt, dB int32
	var bu, v, G, H, I, w, dC, dD, dE, dF, dG, dH, dI, o, dJ, bv int32
	var bw, bx, dK, dL, dM, J, by, bz, K, bA, bB, L, bC, bD, N, bE int32
	var bF, O, bG, bH, P, bI, bJ, Q, bK, bL, R, bM, bN, bO, dN, bP int32
	var dO, aF, dP, x, bQ, bR, dQ, dR, dS, bS, d, dT, dU, aG, aH, bT int32
	var bU, bV, bW, c, e, bX, bY, dV, i, bZ, j, b0, b1, b2, b3, b4 int32
	var b5, b6, dW, aI, dX, y, b7, b8, dY, dZ, d0, b9, f, d1, d2, aJ int32
	var aK, ca, cb, cc, cd, k, g, ce, cf, d3, l, cg, S, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, T, U, cs, ct, cu, p, q, r int32
	var n, cv, cw, V, W, X, cx, cy, z, Y, cz, aL, cA, s, t, cB int32
	var cC, cD, d4, d5, aM, Z, cE, h, aa, cF, cG, ab, cH, cI, ac, cJ int32
	var cK, ad, cL, cM, ae, cN, cO, af, cP, cQ, ag, cR, cS, ah, cT, cU int32
	var ai, cV, cW, A int32
	var aj, d6, d7, d8, d9, ea int64
	_, _, _ = dk, dJ, dM
	ak = 0
	cX = m.G0
	b = cX - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ak
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	u = m.G1
	d6 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ea
	if l3 == ak {
		goto C
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto i
	}
	if al == 0 {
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
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 24552
	dJ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Y
	}
	bv = o + 7868
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	if l2 < 1 {
		goto aa
	}
	bw = 3
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bw
	if l2 < 1 {
		goto ac
	}
	bx = o + 29282
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bx
	dK = m.G16
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, o+106922, b)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if J == 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		goto j
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if K == 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		goto k
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bB
	if bB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if L == 0 {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		goto l
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bD
	if bD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if N == 0 {
		goto m
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		goto m
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bF
	if bF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if O == 0 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bG {
		goto n
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bH
	if bH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if P == 0 {
		goto o
	}
	bI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bI {
		goto o
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bJ
	if bJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Q == 0 {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bK {
		goto p
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	if bL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	R = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if R == 0 {
		goto q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		goto q
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
q:
	bO = m.G1
	Fn277(m, bO+24548, 908, bO+2009)
	a = m.M
	A = 0
d:
	m.G0 = b + 160
	return A
a:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aa == 0 {
		goto r
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cF {
		goto r
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cG
	if cG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ab == 0 {
		goto s
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cH {
		goto s
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cI
	if cI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ac == 0 {
		goto t
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		goto t
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	if cK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
t:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ad == 0 {
		goto u
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cL {
		goto u
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cM
	if cM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ae == 0 {
		goto v
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cN {
		goto v
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cO
	if cO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
v:
	af = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if af == 0 {
		goto w
	}
	cP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ag == 0 {
		goto x
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cR {
		goto x
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cS
	if cS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
x:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ah == 0 {
		goto y
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto y
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
y:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ai == 0 {
		A = h
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cV {
		A = h
		goto d
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cW
	if cW != 0 {
		A = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	A = h
	goto d
e:
	cE = m.G1
	Fn277(m, cE+24548, Z, cE+2009)
	a = m.M
	h = 0
	goto a
G:
	d4 = m.G12
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aM = 0
	Fn265(m, d5, aM, aM, aM)
	a = m.M
	Z = cD
	goto e
H:
	bP = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[9])))
	aF = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[10])))
	dP = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aF, dP)
	a = m.M
	if x == 0 {
		goto ae
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		d = x
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ + 1
	d = x
I:
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dU = m.G32
	if dT == dU {
		goto af
	}
	c = 0
	e = d
	bX = b + 64 | 4
	bY = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dV = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[11])))
	if i == 0 {
		goto ah
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ + 1
ai:
	j = m.Env.PyObject_Vectorcall(m, e, bX, bY, i)
	a = m.M
	if c == 0 {
		goto z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto z
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto J
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto K
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if j != 0 {
		goto aj
	}
	Z = 916
	goto e
ak:
	dN = m.G5
	if v != dN {
		goto H
	}
	cD = 914
	goto G
f:
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dH = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[8])))
	if dH == 0 {
		goto H
	}
	dI = m.G5
	if w != dI {
		goto ak
	}
	cD = 913
	goto G
C:
	switch l2 + -1 {
	case 0:
		bb = ak
		goto L
	case 1:
		goto M
	case 2:
		goto al
	default:
		goto X
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
D:
	ap = 0
	cY = m.G1
	cZ = Fn411(m, l3, l1+l2<<2, b+64, ap, b+112, l2, al, cY+24552, ap)
	a = m.M
	if cZ < ap {
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c0 != 0 {
		goto am
	}
	c1 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[5])))
	aQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aQ + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
am:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c2 != 0 {
		goto ao
	}
	c3 = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aR {
		goto ap
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = aR + 1
ap:
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c5
ao:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c6 != 0 {
		goto aq
	}
	c7 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[6])))
	aS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aS + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
aq:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aT != 0 {
		as = aT
		goto as
	}
	c8 = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[7])))
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aU + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	as = B
as:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aV != 0 {
		at = aV
		goto au
	}
	c9 = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < aW {
		goto av
	}
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(da))) = aW + 1
av:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX
	at = aX
au:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aY != 0 {
		au = aY
		goto aw
	}
	db = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aZ {
		goto ax
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aZ + 1
ax:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	au = a0
aw:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a1 != 0 {
		av = a1
		goto ay
	}
	dd = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < a2 {
		goto az
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(de))) = a2 + 1
az:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a3
	av = a3
ay:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a4 != 0 {
		aw = a4
		goto aA
	}
	df = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < a5 {
		goto aB
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = a5 + 1
aB:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a6
	aw = a6
aA:
	if l2 != 0 {
		v = av
		G = as
		H = at
		I = au
		w = aw
		goto f
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dh != 0 {
		v = av
		G = as
		H = at
		I = au
		w = aw
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 24552
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 107542
	di = m.G16
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, C+106922, b+32)
	a = m.M
	goto i
E:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aP + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	goto D
F:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aO {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aO + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	goto E
W:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aN {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aN + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	goto F
L:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bc {
		bd = bb
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bc + 1
	dl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bd = dl
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	if bd != 0 {
		goto aG
	}
	dm = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[5])))
	be = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < be {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = be + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
aG:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dn != 0 {
		goto aI
	}
	do = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < bf {
		goto aJ
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = bf + 1
aJ:
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dq
aI:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dr != 0 {
		goto aK
	}
	ds = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[6])))
	bg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bg {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bg + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
aK:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bh != 0 {
		aB = bh
		goto aM
	}
	dt = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[7])))
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bi + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	aB = F
aM:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bj != 0 {
		aC = bj
		goto aO
	}
	du = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bk {
		goto aP
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bk + 1
aP:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl
	aC = bl
aO:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bm != 0 {
		aD = bm
		goto aQ
	}
	dw = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < bn {
		goto aR
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = bn + 1
aR:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bo
	aD = bo
aQ:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bp != 0 {
		aE = bp
		goto aS
	}
	dy = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < bq {
		goto aT
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = bq + 1
aT:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = br
	aE = br
aS:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bs != 0 {
		v = aE
		G = aB
		H = aC
		I = aD
		w = bs
		goto f
	}
	dA = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < bt {
		goto aU
	}
	dB = m.G5
	*(*int32)(unsafe.Add(a, uint32(dB))) = bt + 1
aU:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bu
	v = aE
	G = aB
	H = aC
	I = aD
	w = bu
	goto f
M:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ba + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	bb = E
	goto L
al:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a9 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a9 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	goto M
Y:
	bv = o + 8549
	goto Z
aa:
	bw = 1
	goto ab
ac:
	bx = o + 107542
	goto ad
ae:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto N
	}
	dQ = m.G20
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bR, dR)
	a = m.M
	if dS != 0 {
		goto aX
	}
	Z = 916
	goto e
N:
	bS = Fn278(m, aF)
	a = m.M
	if bS != 0 {
		d = bS
		goto I
	}
	Z = 916
	goto e
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
af:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bT {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bT + 1
aY:
	bU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bU {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bU + 1
aZ:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	c = aH
	e = aG
	bX = b + 64
	bY = 2
	goto ag
g:
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cB {
		h = t
		goto a
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	if cC != 0 {
		h = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = t
	goto a
A:
	cA = m.G1
	Fn277(m, cA+24548, 922, cA+2009)
	a = m.M
	s = j
	t = 0
	goto g
h:
	cz = m.G1
	Fn277(m, cz+24548, Y, cz+2009)
	a = m.M
	aL = 0
	if z == aL {
		h = aL
		goto a
	}
	s = z
	t = aL
	goto g
P:
	cx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cx {
		z = V
		Y = X
		goto h
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cy
	if cy != 0 {
		z = V
		Y = X
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	z = V
	Y = X
	goto h
b:
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cv {
		goto Q
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cw
	if cw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	if q == 0 {
		z = p
		Y = r
		goto h
	}
	V = p
	W = q
	X = r
	goto P
a0:
	cu = 922
	if g == 0 {
		V = j
		W = k
		X = cu
		goto P
	}
	p = j
	q = k
	r = cu
	n = g
	goto b
ah:
	T = 916
	U = 0
	if c != 0 {
		goto a1
	}
	p = 0
	q = U
	r = T
	n = e
	goto b
aj:
	b6 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[9])))
	aI = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[12])))
	dX = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, dW, aI, dX)
	a = m.M
	if y == 0 {
		goto a2
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		f = y
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b7 + 1
	f = y
R:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d2 = m.G32
	if d1 == d2 {
		goto a3
	}
	k = f
	g = 0
	ce = b + 64 | 4
	cf = -2147483645
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d3 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[13])))
	if l == 0 {
		goto a0
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cg {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cg + 1
a5:
	S = m.Env.PyObject_Vectorcall(m, k, ce, cf, l)
	a = m.M
	if g == 0 {
		goto B
	}
	ch = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ch {
		goto B
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ci
	if ci != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto S
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		goto T
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	if S == 0 {
		goto A
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto U
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
U:
	cp = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < cq {
		s = j
		t = cp
		goto g
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = cq + 1
	s = j
	t = cr
	goto g
a2:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto a6
	}
	dY = m.G20
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, b8, dZ)
	a = m.M
	if d0 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	b9 = Fn278(m, aI)
	a = m.M
	if b9 == 0 {
		goto A
	}
	f = b9
	goto R
a3:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ca {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ca + 1
a7:
	cb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cb {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cb + 1
a8:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto V
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	k = aJ
	g = aK
	ce = b + 64
	cf = 4
	goto a4
a1:
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(cs <= 1073741823) {
		p = 0
		q = U
		r = T
		n = e
		goto b
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		p = 0
		q = U
		r = T
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = 0
	q = U
	r = T
	n = e
	goto b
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 29282
	d6 = m.G16
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, am+106922, b+32)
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
	d9 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[15])))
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
	H = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[16])))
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
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[17])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 29282
	dd = m.G16
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, U+106922, b)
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
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[18])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[19])))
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
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[20])))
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
	w = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[21])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[22])))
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
	m.Env.PyErr_SetString(m, dU, dS+53211)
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
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[23])))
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
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[24])))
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
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[25])))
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
func Fn3351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, dC, b, dD, aB, aC, a2, dE, dF, u, an, dG, dH, dI, ao, a3 int32
	var c, a4, a5, dJ, aD, dK, V, a6, ap, dL, dM, dN, a7, a8, a9, dO int32
	var dP, dQ, ba, v, bb, bc, bd, be, bf, bg, bh, dR, aE, dS, W, bi int32
	var bj, dT, dU, dV, bk, N, dW, dX, d, bl, bm, bn, bo, bp, bq, dY int32
	var dZ, br, bs, aq, bt, d0, bu, aF, bv, bw, X, d1, d2, d3, d4, bx int32
	var by, bz, d5, d6, d7, ar, bA, aG, bB, aH, bC, bD, Y, Z, bE, bF int32
	var p, bG, bH, bI, d8, aI, w, aa, bJ, d9, ea, bK, bL, bM, bN, bO int32
	var x, g, eb, bP, bQ, bR, bS, bT, ec, aJ, ed, ab, bU, bV, ee, ef int32
	var eg, eh, ei, bW, O, ej, ek, f, bX, bY, bZ, b0, el, em, en, eo int32
	var ep, b1, b2, eq, b3, y, b4, b5, b6, er, aK, as, b7, aL, b8, b9 int32
	var ca, aM, cb, h, cc, es, aN, et, ac, cd, ce, eu, ev, ew, ex, ey int32
	var cf, z, cg, ez, ch, ci, eA, eB, cj, eC, ck, eD, eE, e, eF, q int32
	var eG, eH, eI, aO, cl, eJ, eK, aP, cm, cn, aQ, eL, eM, eN, eO, eP int32
	var co, ad, aR, cp, cq, eQ, eR, eS, eT, eU, cr, ae, aS, cs, ct, eV int32
	var cu, cv, cw, eW, cx, af, aT, cy, cz, cA, cB, eX, cC, cD, eY, eZ int32
	var i, e0, P, cE, cF, cG, cH, at, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var e1, cQ, cR, e2, e3, e4, cS, aU, cT, cU, cV, cW, cX, au, cY, cZ int32
	var c0, c1, c2, c3, c4, aV, aW, aX, aY, aZ, av, aw, ax, ay, az, c5 int32
	var c6, A, B, C, D, c7, c8, j, r, s, c9, e5, a0, e6, ag, da int32
	var db, e7, e8, e9, dc, E, dd, F, G, H, I, J, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, k, l, n, o, ds, Q int32
	var R, S, T, ah, ai, aj, ak, dt, du, U, K, L, t, dv, dw, dx int32
	var dy, aA, dz, dA, dB, al, am int32
	var fa int64
	_, _, _, _, _ = dI, dN, d4, d7, e4
	a1 = 0
	dC = m.G0
	b = dC - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	dD = m.G1
	fa = *(*int64)(unsafe.Add(a, uint32(dD)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fa
	if l3 == a1 {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto c
	}
	if aB == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap + 39255
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap + 107542
	dL = m.G16
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, ap+106922, b+48)
	a = m.M
c:
	dB = m.G1
	Fn3230(m, dB+39235, 39, dB+1058)
	a = m.M
	al = 0
	am = b
f:
	m.G0 = am + 112
	return al
g:
	if K == 0 {
		goto l
	}
	dv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dv {
		goto l
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dw
	if dw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	dx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dx {
		goto u
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dy
	if dy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(t)+100))
	if aA == 0 {
		al = L
		am = t
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dz {
		al = L
		am = t
		goto f
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dA
	if dA != 0 {
		al = L
		am = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	al = L
	am = t
	goto f
m:
	dt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dt {
		U = ah
		K = ai
		L = aj
		t = b
		goto g
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = du
	if du != 0 {
		U = ah
		K = ai
		L = aj
		t = b
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	U = ah
	K = ai
	L = aj
	t = b
	goto g
d:
	if T == 0 {
		U = Q
		K = R
		L = S
		t = b
		goto g
	}
	ah = Q
	ai = R
	aj = S
	ak = T
	goto m
a:
	ds = m.G1
	Fn3230(m, ds+39235, o, ds+1058)
	a = m.M
	Q = k
	R = l
	S = 0
	T = n
	goto d
v:
	dr = 0
	k = c
	l = dr
	n = dr
	o = 40
	goto a
n:
	bb = m.Env.PyObject_IsInstance(m, c, v)
	a = m.M
	if bb != -1 {
		goto aj
	}
	bc = 0
	F = c
	G = bc
	H = v
	I = bc
	J = 40
h:
	de = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < de {
		k = F
		l = G
		n = I
		o = J
		goto a
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = df
	if df == 0 {
		dm = F
		dn = G
		do = H
		dp = I
		dq = J
		goto w
	}
	k = F
	l = G
	n = I
	o = J
	goto a
ak:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto al
	}
	dO = m.G20
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, a9, dP)
	a = m.M
	if dQ == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	ba = Fn3233(m, aD)
	a = m.M
	if ba == 0 {
		goto v
	}
	v = ba
	goto n
am:
	if u == 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a8
	if a8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a4 + 1
an:
	a5 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[27])))
	aD = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[28])))
	dK = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, aD, dK)
	a = m.M
	if V == 0 {
		goto ak
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a6 {
		v = V
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a6 + 1
	v = V
	goto n
s:
	if l2 != 1 {
		goto ai
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a3 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a3 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	c = ao
	goto o
t:
	dE = m.G1
	dF = Fn3343(m, l3, l1+l2<<2, b+104, b+100, l2, aB, dE+39255)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dF < 0 {
		goto am
	}
	if l2 != 0 {
		c = u
		goto o
	}
	if u != 0 {
		c = u
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an + 39255
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an + 107542
	dG = m.G16
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, an+106922, b+80)
	a = m.M
	goto c
ah:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a2 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a2 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	goto t
w:
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	k = dm
	l = dn
	n = dp
	o = dq
	goto a
aq:
	dg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dg {
		goto x
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dh
	if dh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	if dd == 0 {
		goto ar
	}
	di = *(*int32)(unsafe.Add(a, uint32(j)))
	if di <= 1073741823 {
		goto as
	}
	Q = j
	R = r
	S = j
	T = s
	goto d
aj:
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bd {
		goto y
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = be
	if be != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if bb != 0 {
		goto at
	}
	bf = 0
	j = c
	r = bf
	s = bf
au:
	c9 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[27])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[29])))
	e6 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, e5, a0, e6)
	a = m.M
	if ag == 0 {
		goto av
	}
	da = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < da {
		E = ag
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = da + 1
	E = ag
z:
	dd = m.Env.PyObject_IsInstance(m, j, E)
	a = m.M
	if dd != -1 {
		goto aq
	}
	F = j
	G = r
	H = E
	I = s
	J = 50
	goto h
at:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 1
aw:
	bh = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[27])))
	aE = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[29])))
	dS = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aE, dS)
	a = m.M
	if W == 0 {
		goto ax
	}
	bi = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bi {
		N = W
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bi + 1
	N = W
A:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	d = m.Env.PyObject_VectorcallMethod(m, dX, b+104, int32(-2147483646), int32(0))
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bn {
		goto C
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
C:
	if d != 0 {
		goto ay
	}
	bp = 0
	k = c
	l = bp
	n = bp
	o = 43
	goto a
i:
	if B == 0 {
		k = c
		l = A
		n = C
		o = D
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c7 {
		k = c
		l = A
		n = C
		o = D
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c8
	if c8 != 0 {
		k = c
		l = A
		n = C
		o = D
		goto a
	}
	dm = c
	dn = A
	do = B
	dp = C
	dq = D
	goto w
D:
	c5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c5 {
		A = av
		B = aw
		C = ax
		D = ay
		goto i
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c6
	if c6 != 0 {
		A = av
		B = aw
		C = ax
		D = ay
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	A = av
	B = aw
	C = ax
	D = ay
	goto i
E:
	if aZ == 0 {
		A = aV
		B = aW
		C = aX
		D = aY
		goto i
	}
	av = aV
	aw = aW
	ax = aX
	ay = aY
	az = aZ
	goto D
F:
	c3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c3 {
		goto G
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c4
	if c4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
G:
	aV = c2
	aW = c1
	aX = cZ
	aY = c0
	aZ = cY
	goto E
H:
	au = cT
	cY = cU
	cZ = 0
	c0 = cV
	c1 = cW
	c2 = cX
	goto F
I:
	aU = 0
	cT = c
	cU = aU
	cV = 43
	cW = aU
	cX = aU
	goto H
ax:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto az
	}
	dT = m.G20
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, bj, dU)
	a = m.M
	if dV == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bk = Fn3233(m, aE)
	a = m.M
	if bk == 0 {
		goto I
	}
	N = bk
	goto A
ay:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dY = m.G13
	if bq == dY {
		goto aA
	}
	dZ = m.G11
	if bq != dZ {
		goto aB
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if br != 2 {
		X = br
		goto J
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bt {
		bu = bs
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bt + 1
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bu = d0
aC:
	aF = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bv <= 1073741823 {
		aH = aF
		bC = bv
		bD = aq
		goto K
	}
	Y = aF
	Z = aq
L:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		x = Y
		g = Z
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF == 0 {
		bM = Y
		bN = d
		bO = Z
		goto M
	}
	x = Y
	g = Z
j:
	eb = m.G5
	if x == eb {
		goto aD
	}
	bP = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if bQ <= 1073741823 {
		goto aE
	}
	ah = c
	ai = x
	aj = bP
	ak = g
	goto m
N:
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cO {
		goto O
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cP
	if cP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	e1 = Fn3355(m)
	a = m.M
	if e1 != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cN
	cQ = m.G1
	if w != 0 {
		goto aG
	}
	cR = 29282
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cQ + cR
	e2 = m.G34
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, cQ+55781, b+32)
	a = m.M
aF:
	cS = 0
	aV = cS
	aW = 0
	aX = cS
	aY = 43
	aZ = w
	goto E
M:
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	x = bM
	g = bO
	goto j
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto P
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(d8)+112))
	w = m.T0[aI].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if w != 0 {
		goto aJ
	}
	cN = 0
	goto N
Q:
	bG = 0
	F = c
	G = bG
	H = d
	I = bG
	J = 43
	goto h
aB:
	p = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if p != 0 {
		goto aI
	}
	goto Q
K:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bC + 1
	Y = aH
	Z = bD
	goto L
aK:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bA + 1
aL:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741824 <= bB {
		Y = aG
		Z = ar
		goto L
	}
	aH = aG
	bC = bB
	bD = ar
	goto K
J:
	if X < 3 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	d1 = m.G1
	d2 = m.G34
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, d1+107006, b)
	a = m.M
	goto Q
aA:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bw == 2 {
		goto aK
	}
	X = bw
	goto J
aM:
	bx = 0
	if X < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	by = m.G1
	if X != 0 {
		goto aO
	}
	bz = 29282
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by + bz
	d5 = m.G34
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, by+55781, b+16)
	a = m.M
aN:
	F = c
	G = 0
	H = d
	I = bx
	J = 43
	goto h
aO:
	bz = 107542
	goto aP
aJ:
	aa = m.T0[aI].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if aa == 0 {
		cN = 1
		goto N
	}
	bJ = 0
	d9 = m.T0[aI].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	ea = Fn3352(m, d9)
	a = m.M
	if !(bJ <= ea) {
		cT = aa
		cU = w
		cV = 43
		cW = p
		cX = bJ
		goto H
	}
	bK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bK {
		x = aa
		g = w
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bL
	if bL != 0 {
		x = aa
		g = w
		goto j
	}
	bM = aa
	bN = p
	bO = w
	goto M
aD:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
aQ:
	bT = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[27])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[31])))
	ed = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aJ, ed)
	a = m.M
	if ab == 0 {
		goto aR
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bU {
		O = ab
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bU + 1
	O = ab
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	f = m.Env.PyObject_VectorcallMethod(m, ek, b+104, int32(-2147483646), int32(0))
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto S
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	if bY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bZ {
		goto T
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b0
	if b0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
T:
	el = m.G5
	if f != 0 {
		goto aS
	}
	k = c
	l = el
	n = g
	o = 47
	goto a
aE:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	ah = c
	ai = x
	aj = bR
	ak = g
	goto m
U:
	av = cM
	aw = 0
	ax = g
	ay = 47
	az = c
	goto D
aR:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto aT
	}
	ee = m.G20
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.G5
	eh = m.Env.PyErr_GivenExceptionMatches(m, bV, ef)
	a = m.M
	if eh == 0 {
		cM = eg
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	ei = m.G5
	bW = Fn3233(m, aJ)
	a = m.M
	if bW == 0 {
		cM = ei
		goto U
	}
	O = bW
	goto R
aS:
	em = m.G26
	if f == em {
		goto V
	}
	en = m.G14
	if f == en {
		goto V
	}
	eo = m.G5
	if f != eo {
		goto aU
	}
V:
	ep = m.G26
	b3 = base.B2i32(f == ep)
aV:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if b3 != 0 {
		goto aW
	}
	if 1073741823 < y {
		goto W
	}
	b4 = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	if b4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b5 <= 1073741823 {
		goto aX
	}
	aL = c
X:
	b8 = 1
	b9 = aL
aY:
	ca = c
	aM = b8
	cb = b9
Y:
	switch aM {
	case 0:
		goto aZ
	default:
	}
	h = cb
Z:
	cc = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[27])))
	aN = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[28])))
	et = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, es, aN, et)
	a = m.M
	if ac == 0 {
		goto a0
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cd {
		z = ac
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cd + 1
	z = ac
aa:
	cg = m.Env.PyObject_IsInstance(m, h, z)
	a = m.M
	ez = m.G5
	if cg != -1 {
		goto a1
	}
	cI = ez
	cJ = z
	cK = 48
a2:
	F = h
	G = cI
	H = cJ
	I = g
	J = cK
	goto h
aU:
	b1 = 0
	b2 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	eq = m.G5
	if b1 <= b2 {
		b3 = b2
		goto aV
	}
	au = f
	cY = b1
	cZ = g
	c0 = 47
	c1 = 0
	c2 = eq
	goto F
ab:
	if 1073741823 < aK {
		aL = as
		goto X
	}
	b7 = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		aL = as
		goto X
	}
	b8 = 0
	b9 = as
	goto aY
aW:
	if 1073741823 < y {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	if y == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = er
	as = f
	goto ab
aX:
	b6 = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	aK = b6
	as = c
	goto ab
ac:
	k = h
	l = cL
	n = g
	o = 48
	goto a
a3:
	cI = at
	cJ = e
	cK = 49
	goto a2
aZ:
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	aM = 1
	goto Y
k:
	goto a3
a4:
	ca = h
	aM = 0
	cb = P
	goto Y
a0:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto a5
	}
	eu = m.G20
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.G5
	ex = m.Env.PyErr_GivenExceptionMatches(m, ce, ev)
	a = m.M
	if ex == 0 {
		cL = ew
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	ey = m.G5
	cf = Fn3233(m, aN)
	a = m.M
	if cf == 0 {
		cL = ey
		goto ac
	}
	z = cf
	goto aa
a1:
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ch {
		goto ad
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ci
	if ci != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	eA = m.G5
	if cg == 0 {
		j = h
		r = eA
		s = g
		goto au
	}
	eB = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[33])))
	eC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if ck == 0 {
		goto a6
	}
	eD = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, h, cj)
	a = m.M
	e = eD
a7:
	eF = m.G5
	if e != 0 {
		goto a8
	}
	k = h
	l = eF
	n = g
	o = 49
	goto a
a6:
	eE = m.Env.PyObject_GetAttr(m, h, cj)
	a = m.M
	e = eE
	goto a7
a8:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eG = m.G11
	if q != eG {
		goto a9
	}
	eH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eH == 0 {
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(eI)))
	cl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if cl < 1073741824 {
		cn = cl
		aQ = aO
		goto ae
	}
	P = aO
q:
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cE {
		goto af
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cF
	if cF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		h = P
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cH
	if cH != 0 {
		h = P
		goto Z
	}
	goto a4
b:
	e0 = m.G5
	if i == 0 {
		at = e0
		goto k
	}
	P = i
	goto q
e:
	eZ = Fn3354(m, e, 0)
	a = m.M
	i = eZ
	goto b
ba:
	eL = m.G9
	if q != eL {
		goto bb
	}
	eM = m.G9
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+56))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	eP = m.G5
	co = 0
	ad = m.Env.PyLong_FromSsize_t(m, co)
	a = m.M
	if ad == co {
		at = eP
		goto k
	}
	aR = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		i = aR
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		i = aR
		goto b
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	i = aR
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cn + 1
	P = aQ
	goto q
a9:
	eJ = m.G13
	if q != eJ {
		goto ba
	}
	eK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eK == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741824 <= cm {
		P = aP
		goto q
	}
	cn = cm
	aQ = aP
	goto ae
bb:
	eQ = m.G10
	if q != eQ {
		goto bc
	}
	eR = m.G10
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+56))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	eU = m.G5
	cr = 0
	ae = m.Env.PyLong_FromSsize_t(m, cr)
	a = m.M
	if ae == cr {
		at = eU
		goto k
	}
	aS = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cs {
		i = aS
		goto b
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ct
	if ct != 0 {
		i = aS
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	i = aS
	goto b
bc:
	eV = *(*int32)(unsafe.Add(a, uint32(q)+84))
	cu = eV & 96
	if cu == 32 {
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if cv == 0 {
		goto r
	}
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	if cw == 0 {
		goto r
	}
	eW = m.G5
	cx = 0
	af = m.Env.PyLong_FromSsize_t(m, cx)
	a = m.M
	if af == cx {
		at = eW
		goto k
	}
	aT = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, e, af)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cy {
		i = aT
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cz
	if cz != 0 {
		i = aT
		goto b
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	i = aT
	goto b
r:
	cA = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if cA == 0 {
		goto bd
	}
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	if cB != 0 {
		eX = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, e, 0)
		a = m.M
		i = eX
		goto b
	}
bd:
	if cu != 32 {
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if cC == 0 {
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if cD == 0 {
		goto e
	}
	eY = Fn3353(m, e, cD, 0)
	a = m.M
	i = eY
	goto b
aG:
	cR = 107542
	goto aH
av:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto ag
	}
	e7 = m.G20
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_GivenExceptionMatches(m, db, e8)
	a = m.M
	if e9 != 0 {
		goto be
	}
	k = j
	l = r
	n = s
	o = 50
	goto a
ag:
	dc = Fn3233(m, a0)
	a = m.M
	if dc != 0 {
		E = dc
		goto z
	}
	k = j
	l = r
	n = s
	o = 50
	goto a
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
ar:
	dj = m.G5
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < dk {
		Q = j
		R = r
		S = dj
		T = s
		goto d
	}
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(dl))) = dk + 1
	Q = j
	R = r
	S = dl
	T = s
	goto d
as:
	*(*int32)(unsafe.Add(a, uint32(j))) = di + 1
	Q = j
	R = r
	S = j
	T = s
	goto d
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
	cH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cH
	ed = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O + 28328
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O + 107542
	cO = m.G16
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, O+106922, b+16)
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
	Fn3552(m, av+28309, 250, av+3459)
	a = m.M
	L = 0
f:
	m.G0 = b + 112
	return L
T:
	aw = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[37])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[38])))
	if ax < 1 {
		goto n
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if c2 != 12 {
		goto n
	}
	ay = m.G1
	az = ax + -1
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[38]))) = az
	B = *(*int32)(unsafe.Add(a, uint32(ay+937652+az<<2)+1820))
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
	c5 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[39])))
	af = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[40])))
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
	da = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[39])))
	ag = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[41])))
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
	Fn3552(m, cx+28309, e, cx+3459)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq + 28328
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cY
	cZ = m.G16
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, aq+97034, b+48)
	a = m.M
	goto d
Q:
	cR = m.G1
	cS = Fn3650(m, l3, ao, b+96, b+88, l2, N, cR+28328)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P + 28328
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P + 107542
	cU = m.G16
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, P+106922, b+64)
	a = m.M
	goto d
m:
	if l2 != 1 {
		goto S
	}
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 28328
	cK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cK
	cL = m.G16
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, ae+97034, b)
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
	cJ = Fn3650(m, l3, ao, b+96, b+88, l2, N, cI+28328)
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
	dw = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[39])))
	aj = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[42])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[43])))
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
	be = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[44])))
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
	V = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[45])))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[46])))
	if bx < 1 {
		goto K
	}
	dD = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if dD != 20 {
		goto K
	}
	by = m.G1
	bz = bx + -1
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[46]))) = bz
	z = *(*int32)(unsafe.Add(a, uint32(by+937652+bz<<2)+1892))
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
	dH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[47])))
	dI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[48])))
	dJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[49])))
	dK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[50])))
	dL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[51])))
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
	m.Env.PyErr_SetString(m, dQ, dO+58378)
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
	Fn3552(m, bM+35151, bL, bM+3459)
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
	b1 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[52])))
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
	X = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[53])))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[54])))
	if b4 < 1 {
		goto N
	}
	dX = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if dX != 20 {
		goto N
	}
	b5 = m.G1
	b6 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[54]))) = b6
	A = *(*int32)(unsafe.Add(a, uint32(b5+937652+b6<<2)+1856))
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
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[47])))
	d2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[55])))
	d3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[49])))
	d4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[50])))
	d5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[51])))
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
	m.Env.PyErr_SetString(m, ea, d8+58378)
	a = m.M
	goto z
l:
	ci = 260
	cj = m.G1
	Fn3552(m, cj+35151, ci, cj+3459)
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
func Fn3693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, c2, b, c3, aq, ar, aN, c4, c5, v, ac, c6, c7, c8, ad, aO int32
	var c, aP, aQ, c9, da, aR, h, aS, aT, ae, db, dc, dd, aU, aV, de int32
	var L, df, dg, as, dh, di, dj, aW, q, dk, dl, dm, dn, do, at, aX int32
	var aY, aZ, dp, N, a0, a1, au, dq, dr, a2, ds, a3, dt, a4, du, dv int32
	var i, dw, a5, dx, a6, av, dy, dz, aw, a7, dA, dB, dC, dD, a8, a9 int32
	var af, ba, bb, bc, bd, be, bf, dE, dF, ax, d, bg, bh, O, ag, dG int32
	var dH, dI, dJ, dK, bi, bj, bk, ay, bl, ah, bm, dL, az, dM, P, bn int32
	var bo, dN, dO, dP, bp, r, dQ, dR, aA, aB, bq, br, bs, bt, bu, B int32
	var Q, bv, bw, ai, bx, by, bz, bA, bB, bC, dS, f, bD, aC, w, bE int32
	var C, bF, e, bG, bH, dT, dU, bI, dV, dW, dX, dY, bJ, bK, bL, bM int32
	var bN, R, S, dZ, d0, j, bO, bP, bQ, bR, T, bS, d1, d2, bT, bU int32
	var bV, aj, d3, bW, d4, ak, al, aD, am, bX, an, g, U, l, k, d5 int32
	var d6, bY, d7, aE, bZ, aF, b0, aG, b1, aH, b2, b3, d8, d9, ea, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, V, u, cc, cd, eb, ec, ce, ed, aI int32
	var ee, W, cf, cg, ef, eg, eh, ch, s, ei, ej, aJ, aK, ci, cj, ck int32
	var cl, X, D, cm, cn, co, ao, cp, cq, cr, cs, ct, cu, cv, cw, E int32
	var F, G, cx, cy, Y, Z, aa, aL, cz, cA, cB, cC, cD, cE, cF, x int32
	var y, n, z, t, A, o, p, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, H, I, J, K, cT, cU, cV, cW, cX, cY, ap, cZ int32
	var c0, c1, ab int32
	var ek int64
	_, _, _ = c8, dd, dY
	aM = 0
	c2 = m.G0
	b = c2 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	c3 = m.G1
	ek = *(*int64)(unsafe.Add(a, uint32(c3)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ek
	if l3 == aM {
		goto A
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto b
	}
	if aq == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae + 14719
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae + 107542
	db = m.G16
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, ae+106922, b+16)
	a = m.M
b:
	c1 = m.G1
	Fn3552(m, c1+14700, 417, c1+3459)
	a = m.M
	ab = 0
f:
	m.G0 = b + 96
	return ab
l:
	if K == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	if H == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cV {
		goto n
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cW
	if cW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	if J == 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cX {
		goto o
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cY
	if cY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		ab = I
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cZ {
		ab = I
		goto f
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c0
	if c0 != 0 {
		ab = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ab = I
	goto f
C:
	cS = m.G1
	Fn3552(m, cS+14700, cQ, cS+3459)
	a = m.M
	H = cO
	I = 0
	J = cP
	K = cR
	goto l
a:
	cG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if p == 0 {
		goto p
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cI {
		goto p
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	if cJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if o == 0 {
		goto q
	}
	cK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cK {
		goto q
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cL
	if cL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if n == 0 {
		goto r
	}
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cM {
		goto r
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cN
	if cN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	cO = y
	cP = z
	cQ = A
	cR = x
	goto C
E:
	cF = 0
	x = cz
	y = cA
	n = cF
	z = cB
	t = cC
	A = cD
	o = cF
	p = cE
	goto a
d:
	aL = 0
	cz = Y
	cA = aL
	cB = aL
	cC = Z
	cD = aa
	cE = aL
	goto E
F:
	Y = 0
	Z = cx
	aa = cy
	goto d
c:
	cO = E
	cP = F
	cQ = G
	cR = 0
	goto C
ag:
	de = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[57])))
	df = m.G5
	if L != df {
		goto ah
	}
	dg = m.G5
	if h != dg {
		goto g
	}
	N = 1
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto G
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if N == 0 {
		goto e
	}
	au = 0
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[58])))
	a2 = m.Env.PySequence_Contains(m, c, dr)
	a = m.M
	if au <= a2 {
		goto ai
	}
	E = 0
	F = au
	G = 422
	goto c
aj:
	if v == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
s:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + 1
ak:
	aQ = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aR = 0
	h = m.Env.PyObject_VectorcallMethod(m, da, b+80, int32(-2147483646), aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto H
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	if h != 0 {
		goto ag
	}
	E = 0
	F = aR
	G = 421
	goto c
A:
	if l2 != 1 {
		goto af
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	c = ad
	goto s
B:
	c4 = m.G1
	c5 = Fn3650(m, l3, l1+l2<<2, b+80, b+76, l2, aq, c4+14719)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if c5 < 0 {
		goto aj
	}
	if l2 != 0 {
		c = v
		goto s
	}
	if v != 0 {
		c = v
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 14719
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 107542
	c6 = m.G16
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, ac+106922, b+48)
	a = m.M
	goto b
ae:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aN {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aN + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto B
an:
	dp = m.Env.PyUnicode_Equal(m, h, L)
	a = m.M
	N = base.B2i32(dp != 0)
	goto h
g:
	aW = 421
	q = m.Env.PyObject_RichCompare(m, h, L, int32(2))
	a = m.M
	if q == 0 {
		cx = h
		cy = aW
		goto F
	}
	dk = m.G26
	if q == dk {
		goto I
	}
	dl = m.G14
	if q == dl {
		goto I
	}
	dm = m.G5
	if q != dm {
		goto ao
	}
I:
	dn = m.G26
	at = base.B2i32(q == dn)
ap:
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto J
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	aZ = 0
	if aZ <= at {
		N = at
		goto h
	}
	Y = aZ
	Z = h
	aa = aW
	goto d
ah:
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dh = m.G25
	if as == dh {
		goto g
	}
	di = m.G27
	if as != di {
		goto aq
	}
	if h != L {
		goto g
	}
	N = 1
	goto h
aq:
	dj = m.G33
	if as != dj {
		goto g
	}
	if h != L {
		goto an
	}
	N = 1
	goto h
ao:
	do = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	at = do
	goto ap
e:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
ar:
	bf = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	ax = 0
	d = m.Env.PyObject_VectorcallMethod(m, dF, b+80, int32(-2147483646), ax)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto K
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if d != 0 {
		goto as
	}
	E = ax
	F = 0
	G = 425
	goto c
ai:
	if a2 != 0 {
		goto e
	}
	ds = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[62])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if a4 == 0 {
		goto at
	}
	du = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	i = du
au:
	if i != 0 {
		goto av
	}
	E = 0
	F = au
	G = 424
	goto c
at:
	dv = m.Env.PyObject_GetAttr(m, c, a3)
	a = m.M
	i = dv
	goto au
av:
	dw = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[63])))
	dx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dx)+64))
	if a6 == 0 {
		goto aw
	}
	av = 424
	dy = m.G1
	dz = m.Env.Py_EnterRecursiveCall(m, dy+14230)
	a = m.M
	if dz != 0 {
		cx = i
		cy = av
		goto F
	}
	aw = 0
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, i, a5, aw)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a7 != 0 {
		af = a7
		goto L
	}
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA != 0 {
		Y = aw
		Z = i
		aa = av
		goto d
	}
	dB = m.G1
	dC = m.G24
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+53211)
	a = m.M
	Y = aw
	Z = i
	aa = av
	goto d
L:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto M
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	bc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bc {
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bd
	if bd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto e
aw:
	a8 = 0
	a9 = m.Env.PyObject_Call(m, i, a5, a8)
	a = m.M
	if a9 != 0 {
		af = a9
		goto L
	}
	Y = a8
	Z = i
	aa = 424
	goto d
as:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto t
	}
	ag = O + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if O == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 2
	if 1073741821 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		goto ax
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+84))
	bk = ag
	ay = dH
ay:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		ah = ay
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ah = ay
u:
	if ah&536870912 == 0 {
		goto i
	}
	bm = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[39])))
	az = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[64])))
	dM = *(*int32)(unsafe.Add(a, uint32(az)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dL, az, dM)
	a = m.M
	if P == 0 {
		goto az
	}
	bn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bn {
		r = P
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bn + 1
	r = P
N:
	dQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dR = m.G32
	if dQ == dR {
		goto aA
	}
	bu = b + 84
	B = 0
	Q = r
	bv = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	bw = 0
	ai = Fn3548(m, Q, bu, bv, bw)
	a = m.M
	if B == bw {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bx {
		goto v
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = by
	if by != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bz {
		goto O
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bA
	if bA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	if ai != 0 {
		goto aC
	}
	E = 0
	F = d
	G = 426
	goto c
ax:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dK)+84))
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		ah = bi
		goto u
	}
	bk = bj
	ay = bi
	goto ay
t:
	dI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+84))
	ah = dJ
	goto u
P:
	E = ax
	F = d
	G = 426
	goto c
i:
	dS = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[65])))
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bD + 1
aD:
	aC = 0
	w = aC
	bE = aC
	C = aC
	bF = 1
aE:
	e = *(*int32)(unsafe.Add(a, uint32(f+16+bE<<2)))
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bG + 1
aF:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dT = m.G33
	if bH == dT {
		goto Q
	}
	dU = m.G5
	if e == dU {
		goto Q
	}
	bI = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bI + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dV
	dW = m.G16
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, bI+29047, b)
	a = m.M
	bJ = 0
	x = C
	y = w
	n = bJ
	z = d
	t = f
	A = 427
	o = e
	p = bJ
	goto a
az:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto aG
	}
	dN = m.G20
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bo, dO)
	a = m.M
	if dP == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bp = Fn3555(m, az)
	a = m.M
	if bp == 0 {
		goto P
	}
	r = bp
	goto N
aA:
	aA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bq {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bq + 1
aH:
	br = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < br {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = br + 1
aI:
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		goto R
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	bu = b + 80
	B = aB
	Q = aA
	bv = 2
	goto aB
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto i
S:
	x = e
	y = u
	n = g
	z = d
	t = f
	A = cv
	o = 0
	p = cw
	goto a
aJ:
	cv = 430
	cw = T
	goto S
Q:
	if C == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 1
aK:
	bN = 0
	R = 428
	S = m.Env.PyList_New(m, bN)
	a = m.M
	if S == 0 {
		x = e
		y = w
		n = bN
		z = d
		t = f
		A = R
		o = 0
		p = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	j = m.Env.PyObject_VectorcallMethod(m, d0, b+80, int32(-2147483645), int32(0))
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto T
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	bQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bQ {
		goto U
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bR
	if bR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
U:
	T = 0
	if j == 0 {
		cz = e
		cA = w
		cB = d
		cC = f
		cD = R
		cE = T
		goto E
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d1 = m.G11
	if bS == d1 {
		goto aL
	}
	d2 = m.G13
	if bS != d2 {
		goto aM
	}
aL:
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if bT <= 1073741823 {
		goto aN
	}
	an = 0
	g = j
	U = 0
x:
	l = an
	k = w
j:
	if U != 0 {
		goto aO
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d6 = m.G11
	bY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d5 != d6 {
		goto aP
	}
	if bY <= l {
		goto k
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(d7+l<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bZ < 1073741824 {
		aG = aE
		b1 = bZ
		goto V
	}
	aH = aE
W:
	V = l + 1
	u = aH
aQ:
	if k == 0 {
		goto y
	}
	cc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cc {
		goto y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cd
	if cd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	eb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+87)))
	if ec&32 == 0 {
		l = V
		k = u
		goto j
	}
	ce = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[39])))
	aI = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[64])))
	ee = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ed, aI, ee)
	a = m.M
	if W == 0 {
		goto aR
	}
	cf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cf {
		s = W
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cf + 1
	s = W
X:
	ei = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ej = m.G32
	if ei == ej {
		goto aS
	}
	X = s
	D = 0
	cm = -2147483647
	cn = b + 84
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	co = 0
	ao = Fn3548(m, X, cn, cm, co)
	a = m.M
	if D == co {
		goto z
	}
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cp {
		goto z
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cq
	if cq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		goto Y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cs
	if cs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Y:
	if ao != 0 {
		goto aU
	}
	cv = 430
	cw = 0
	goto S
Z:
	if 1073741823 < aD {
		an = ak
		g = al
		U = am
		goto x
	}
	bX = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	if bX != 0 {
		an = ak
		g = al
		U = am
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	an = ak
	g = al
	U = am
	goto x
aM:
	aj = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if aj != 0 {
		goto aV
	}
	x = e
	y = w
	n = 0
	z = d
	t = f
	A = R
	o = j
	p = T
	goto a
aN:
	bU = bT + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	bV = 0
	ak = bV
	al = j
	aD = bU
	am = bV
	goto Z
aV:
	d3 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(d3)+112))
	if bW == 0 {
		x = e
		y = w
		n = aj
		z = d
		t = f
		A = R
		o = j
		p = T
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = -1
	al = aj
	aD = d4
	am = bW
	goto Z
k:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto aa
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	b6 = 1
	if bF&b6 != 0 {
		w = k
		bE = b6
		C = e
		bF = 0
		goto aE
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto ab
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ab:
	b9 = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ca {
		H = k
		I = b9
		J = d
		K = e
		goto l
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = ca + 1
	H = k
	I = cb
	J = d
	K = e
	goto l
aO:
	b2 = m.T0[U].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if b2 != 0 {
		V = l
		u = b2
		goto aQ
	}
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto k
	}
	d8 = m.G15
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = Fn3576(m, b3, d9)
	a = m.M
	if ea != 0 {
		goto aW
	}
	x = e
	y = k
	n = g
	z = d
	t = f
	A = R
	o = 0
	p = T
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(aG))) = b1 + 1
	aH = aG
	goto W
aP:
	if bY <= l {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+16+l<<2)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b0 {
		aH = aF
		goto W
	}
	aG = aF
	b1 = b0
	goto V
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ac:
	goto aJ
aR:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aX
	}
	ef = m.G20
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, cg, eg)
	a = m.M
	if eh == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	ch = Fn3555(m, aI)
	a = m.M
	if ch == 0 {
		goto ac
	}
	s = ch
	goto X
aS:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ci {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ci + 1
aY:
	cj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cj {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cj + 1
aZ:
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	X = aJ
	D = aK
	cm = 2
	cn = b + 80
	goto aT
aU:
	ct = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ct {
		l = V
		k = u
		goto j
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cu
	if cu != 0 {
		l = V
		k = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	l = V
	k = u
	goto j
}
func Fn4950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, c6, b, c7, ar, as, aR, c8, c9, w, aa, da, db, dc, ab, aS int32
	var k, dd, aT, de, aU, df, ac, dg, dh, di, aV, aW, dj, l, aX, dk int32
	var aY, dl, aZ, dm, dn, e, at, a0, a1, a2, do, a3, dp, a4, dq, dr int32
	var c, a5, ds, au, dt, I, a6, a7, du, dv, dw, a8, n, dx, a9, dy int32
	var ba, dz, dA, f, av, bb, bc, bd, dB, aw, dC, J, be, bf, dD, dE int32
	var dF, bg, o, dG, bh, dH, bi, dI, dJ, g, bj, bk, bl, dK, ax, dL int32
	var K, bm, bn, dM, dN, dO, bo, p, dP, bp, dQ, bq, dR, dS, q, br int32
	var bs, dT, dU, dV, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, dW, ay, dX, L, bK, bL, dY, dZ, d0, bM, r int32
	var d1, d2, az, aA, bN, bO, bP, bQ, bR, D, N, bS, bT, ad, bU, bV int32
	var bW, bX, bY, bZ, d, b0, d3, aB, d4, O, b1, b2, d5, d6, d7, b3 int32
	var h, b4, d8, aC, d9, P, b5, b6, ea, eb, ec, b7, E, ed, ee, aD int32
	var aE, b8, b9, ca, cb, Q, cc, F, cd, ce, i, cf, cg, ch, ci, cj int32
	var ck, ae, ef, eg, eh, ei, cl, cm, cn, co, cp, cq, ej, aF, ek, R int32
	var cr, cs, el, em, en, ct, s, eo, ep, aG, aH, cu, cv, cw, cx, S int32
	var cy, G, cz, cA, j, cB, cC, cD, cE, eq, er, es, et, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, t, u, cS, af, ag, H int32
	var ah, ai, cT, cU, aI, aJ, aK, aL, aM, x, y, z, A, B, cV, cW int32
	var T, U, V, W, aj, ak, al, am, cX, cY, X, an, C, cZ, c0, c1 int32
	var aN, Y, ao, eu, aO, aP, ap, c2, v, aq, c3, c4, c5, Z int32
	var ev int64
	_, _ = dc, di
	aQ = 0
	c6 = m.G0
	b = c6 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	c7 = m.G1
	ev = *(*int64)(unsafe.Add(a, uint32(c7)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ev
	if l3 == aQ {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto b
	}
	if ar == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 53744
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 107542
	dg = m.G16
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, ac+106922, b)
	a = m.M
b:
	c5 = m.G1
	Fn4659(m, c5+53717, 218, c5+1823)
	a = m.M
	Z = 0
d:
	m.G0 = b + 80
	return Z
s:
	if l != 0 {
		goto aj
	}
	aX = m.G1
	Fn4659(m, aX+53717, 219, aX+1823)
	a = m.M
	v = 0
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 0 {
		Z = v
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c3 {
		Z = v
		goto d
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c4
	if c4 != 0 {
		Z = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	Z = v
	goto d
ak:
	dj = m.Env.PyObject_GetAttr(m, k, aT)
	a = m.M
	l = dj
	goto s
al:
	if w == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
g:
	dd = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[67])))
	de = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if aU == 0 {
		goto ak
	}
	df = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, k, aT)
	a = m.M
	l = df
	goto s
q:
	if l2 != 1 {
		goto ai
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aS {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aS + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	k = ab
	goto g
r:
	c8 = m.G1
	c9 = Fn4926(m, l3, l1+l2<<2, b+64, b+60, l2, ar, c8+53744)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if c9 < 0 {
		goto al
	}
	if l2 != 0 {
		k = w
		goto g
	}
	if w != 0 {
		k = w
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 53744
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 107542
	da = m.G16
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, aa+106922, b+32)
	a = m.M
	goto b
ah:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	goto r
aj:
	dk = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[68])))
	dl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if aZ == 0 {
		goto ao
	}
	dm = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, l, aY)
	a = m.M
	e = dm
ap:
	at = 0
	if e != 0 {
		goto aq
	}
	a0 = 0
	af = a0
	ag = a0
	H = l
	ah = at
	ai = 219
h:
	cT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cT {
		goto t
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cU
	if cU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	aI = af
	aJ = ag
	aK = e
	aL = ai
	aM = ah
ar:
	if aJ == 0 {
		T = aI
		U = aK
		V = aL
		W = aM
		goto i
	}
	x = aI
	y = aJ
	z = aK
	A = aL
	B = aM
e:
	cV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cV {
		T = x
		U = z
		V = A
		W = B
		goto i
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cW
	if cW != 0 {
		T = x
		U = z
		V = A
		W = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	T = x
	U = z
	V = A
	W = B
i:
	if T == 0 {
		X = U
		an = V
		C = W
		goto j
	}
	aj = T
	ak = U
	al = V
	am = W
as:
	cX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cX {
		X = ak
		an = al
		C = am
		goto j
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cY
	if cY != 0 {
		X = ak
		an = al
		C = am
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	X = ak
	an = al
	C = am
j:
	if C == 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c0
	if c0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	c1 = m.G1
	Fn4659(m, c1+53717, an, c1+1823)
	a = m.M
	aN = 0
	if X == aN {
		v = aN
		goto c
	}
	Y = X
	ao = aN
l:
	eu = *(*int32)(unsafe.Add(a, uint32(Y)))
	aO = eu
	aP = Y
	ap = ao
at:
	if 1073741823 < aO {
		v = ap
		goto c
	}
	c2 = aO + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = c2
	if c2 != 0 {
		v = ap
		goto c
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	v = ap
	goto c
ao:
	dn = m.Env.PyObject_GetAttr(m, l, aY)
	a = m.M
	e = dn
	goto ap
aq:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	do = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[67])))
	dp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if a4 == 0 {
		goto au
	}
	dq = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, k, a3)
	a = m.M
	c = dq
av:
	if c != 0 {
		goto aw
	}
	t = 220
	u = e
a:
	cS = m.G1
	Fn4659(m, cS+53717, t, cS+1823)
	a = m.M
	Y = u
	ao = 0
	goto l
au:
	dr = m.Env.PyObject_GetAttr(m, k, a3)
	a = m.M
	c = dr
	goto av
aw:
	a5 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[69])))
	au = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[70])))
	dt = *(*int32)(unsafe.Add(a, uint32(au)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, ds, au, dt)
	a = m.M
	if I == 0 {
		goto ax
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		n = I
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a6 + 1
	n = I
v:
	dx = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[71])))
	dy = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if ba == 0 {
		goto ay
	}
	dz = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, n, a9)
	a = m.M
	f = dz
az:
	av = 220
	if f != 0 {
		goto aA
	}
	af = 0
	ag = c
	H = n
	ah = at
	ai = av
	goto h
w:
	cR = 0
	x = cR
	y = c
	z = e
	A = 220
	B = cR
	goto e
ax:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aB
	}
	du = m.G20
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, a7, dv)
	a = m.M
	if dw == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	a8 = Fn4666(m, au)
	a = m.M
	if a8 == 0 {
		goto w
	}
	n = a8
	goto v
ay:
	dA = m.Env.PyObject_GetAttr(m, n, a9)
	a = m.M
	f = dA
	goto az
aA:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto x
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	bd = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[69])))
	aw = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[70])))
	dC = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dB, aw, dC)
	a = m.M
	if J == 0 {
		goto aC
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		o = J
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = be + 1
	o = J
y:
	dG = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[72])))
	dH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bi == 0 {
		goto aD
	}
	dI = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, o, bh)
	a = m.M
	g = dI
aE:
	if g == 0 {
		af = f
		ag = c
		H = o
		ah = at
		ai = av
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto z
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	bl = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[69])))
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[70])))
	dL = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dK, ax, dL)
	a = m.M
	if K == 0 {
		goto aF
	}
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bm {
		p = K
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bm + 1
	p = K
A:
	dP = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[73])))
	dQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bq == 0 {
		goto aG
	}
	dR = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, p, bp)
	a = m.M
	q = dR
aH:
	if q != 0 {
		goto aI
	}
	af = f
	ag = c
	H = p
	ah = g
	ai = av
	goto h
B:
	x = f
	y = c
	z = e
	A = 220
	B = 0
	goto e
aC:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aJ
	}
	dD = m.G20
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bf, dE)
	a = m.M
	if dF == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bg = Fn4666(m, aw)
	a = m.M
	if bg == 0 {
		goto B
	}
	o = bg
	goto y
aD:
	dJ = m.Env.PyObject_GetAttr(m, o, bh)
	a = m.M
	g = dJ
	goto aE
aF:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto C
	}
	dM = m.G20
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_GivenExceptionMatches(m, bn, dN)
	a = m.M
	if dO != 0 {
		goto aK
	}
	x = f
	y = c
	z = e
	A = 220
	B = g
	goto e
C:
	bo = Fn4666(m, ax)
	a = m.M
	if bo != 0 {
		p = bo
		goto A
	}
	x = f
	y = c
	z = e
	A = 220
	B = g
	goto e
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
aG:
	dS = m.Env.PyObject_GetAttr(m, p, bp)
	a = m.M
	q = dS
	goto aH
aI:
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto D
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	dT = m.Env.PyObject_IsInstance(m, c, f)
	a = m.M
	if dT != 0 {
		goto E
	}
	dU = m.Env.PyObject_IsInstance(m, c, g)
	a = m.M
	if dU != 0 {
		goto E
	}
	dV = m.Env.PyObject_IsInstance(m, c, q)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		goto F
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto G
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto H
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto I
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if dV != 0 {
		goto f
	}
	d = e
m:
	b0 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[69])))
	aB = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[74])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aB, d4)
	a = m.M
	if O == 0 {
		goto aL
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b1 {
		h = O
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b1 + 1
	h = O
J:
	b4 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[69])))
	aC = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[75])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aC, d9)
	a = m.M
	if P == 0 {
		goto aM
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b5 {
		E = P
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b5 + 1
	E = P
K:
	ed = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ee = m.G32
	if ed == ee {
		goto aN
	}
	Q = h
	cc = b + 68
	F = 0
	cd = -2147483646
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	ce = 0
	i = Fn4655(m, Q, cc, cd, ce)
	a = m.M
	if F == ce {
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cf {
		goto n
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cg
	if cg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	ch = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ch {
		goto L
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ci
	if ci != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	cj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cj {
		goto M
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ck
	if ck != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	ae = 222
	if i != 0 {
		goto aP
	}
	t = ae
	u = d
	goto a
f:
	bJ = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[69])))
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[76])))
	dX = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dW, ay, dX)
	a = m.M
	if L == 0 {
		goto aQ
	}
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bK {
		r = L
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bK + 1
	r = L
N:
	d1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d2 = m.G32
	if d1 == d2 {
		goto aR
	}
	bR = b + 68
	D = 0
	N = r
	bS = -2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	bT = 0
	ad = Fn4655(m, N, bR, bS, bT)
	a = m.M
	if D == bT {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bU {
		goto o
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bV
	if bV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	bW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bW {
		goto O
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bX
	if bX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	if ad != 0 {
		goto aT
	}
	t = 221
	u = e
	goto a
E:
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto P
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto Q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		goto R
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
aQ:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto S
	}
	dY = m.G20
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, bL, dZ)
	a = m.M
	if d0 != 0 {
		goto aU
	}
	t = 221
	u = e
	goto a
S:
	bM = Fn4666(m, ay)
	a = m.M
	if bM != 0 {
		r = bM
		goto N
	}
	t = 221
	u = e
	goto a
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aR:
	az = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bN {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bN + 1
aV:
	bO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bO {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bO + 1
aW:
	bP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bP {
		goto T
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bQ
	if bQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	bR = b + 64
	D = aA
	N = az
	bS = 2
	goto aS
aT:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		d = ad
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ != 0 {
		d = ad
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = ad
	goto m
U:
	t = 222
	u = d
	goto a
aL:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aX
	}
	d5 = m.G20
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, b2, d6)
	a = m.M
	if d7 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b3 = Fn4666(m, aB)
	a = m.M
	if b3 == 0 {
		goto U
	}
	h = b3
	goto J
V:
	aj = h
	ak = d
	al = 222
	am = 0
	goto as
aM:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto aY
	}
	ea = m.G20
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, b6, eb)
	a = m.M
	if ec == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	b7 = Fn4666(m, aC)
	a = m.M
	if b7 == 0 {
		goto V
	}
	E = b7
	goto K
aN:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b8 + 1
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b9 + 1
a0:
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ca {
		goto W
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cb
	if cb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	Q = aD
	cc = b + 64
	F = aE
	cd = 3
	goto aO
aP:
	ef = m.G26
	if i == ef {
		goto X
	}
	eg = m.G14
	if i == eg {
		goto X
	}
	eh = m.G5
	if i != eh {
		goto a1
	}
X:
	ei = m.G26
	cn = base.B2i32(i == ei)
a2:
	co = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	if cn == 0 {
		goto Z
	}
	cq = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[69])))
	aF = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[77])))
	ek = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ej, aF, ek)
	a = m.M
	if R == 0 {
		goto a3
	}
	cr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cr {
		s = R
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cr + 1
	s = R
aa:
	eo = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ep = m.G32
	if eo == ep {
		goto a4
	}
	S = s
	cy = b + 68
	G = 0
	cz = -2147483647
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	cA = 0
	j = Fn4655(m, S, cy, cz, cA)
	a = m.M
	if G == cA {
		goto p
	}
	cB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cB {
		goto p
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cC
	if cC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	cD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cD {
		goto ab
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cE
	if cE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	if j != 0 {
		goto a6
	}
	t = ae
	u = d
	goto a
Z:
	cO = m.G5
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if cP <= 1073741823 {
		goto a7
	}
	Y = d
	ao = cO
	goto l
ac:
	aI = cM
	aJ = cN
	aK = d
	aL = 222
	aM = 0
	goto ar
a1:
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if cm < cl {
		cM = cl
		cN = i
		goto ac
	}
	cn = cm
	goto a2
a3:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto ad
	}
	el = m.G20
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, cs, em)
	a = m.M
	if en != 0 {
		goto a8
	}
	t = ae
	u = d
	goto a
ad:
	ct = Fn4666(m, aF)
	a = m.M
	if ct != 0 {
		s = ct
		goto aa
	}
	t = ae
	u = d
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
a4:
	aG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cu {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cu + 1
a9:
	cv = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cv {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cv + 1
ba:
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cw {
		goto ae
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cx
	if cx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	S = aG
	cy = b + 64
	G = aH
	cz = 2
	goto a5
a6:
	eq = m.G26
	if j == eq {
		goto af
	}
	er = m.G14
	if j == er {
		goto af
	}
	es = m.G5
	if j != es {
		goto bb
	}
af:
	et = m.G26
	cH = base.B2i32(j == et)
bc:
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		goto ag
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	if cH != 0 {
		goto Z
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		v = d
		goto c
	}
	cL = cK + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	aO = cL
	aP = d
	ap = d
	goto at
bb:
	cF = 0
	cG = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if cG < cF {
		cM = cF
		cN = j
		goto ac
	}
	cH = cG
	goto bc
a7:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cP + 1
	Y = d
	ao = cQ
	goto l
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
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[78])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[79])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[80])))
	if F == aU {
		goto N
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[79])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[81])))
	if F == aX {
		aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn6283(m, aY, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		h = ae
		goto g
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[82])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[78])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[78])))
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
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[80])))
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
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[79])))
	if e == B {
		C = Fn6272(m, l0, b+4)
		a = m.M
		c = C
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[81])))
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
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[83])))
	if e == H {
		I = Fn6293(m, l0, b)
		a = m.M
		d = I
		j = 0
		goto c
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[84])))
	if e == K {
		L = Fn6294(m, l0, b)
		a = m.M
		d = L
		j = 0
		goto c
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[85])))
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
	m.Env.PyErr_SetString(m, E, C+16658)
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
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[86])))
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
func Fn6806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bh, b, bi, c, q, r, P, s, Q, t, R, u, bj, bk, bl int32
	var bm, S, bn, bo, bp, v, T, bq, br, U, bs, bt, bu, bv, V, bw int32
	var bx, by, bz, W, bA, bB, bC, bD, X, bE, bF, bG, bH, Y, bI, bJ int32
	var bK, bL, w, Z, bM, bN, aa, bO, bP, bQ, bR, ab, bS, bT, bU, bV int32
	var ac, bW, bX, bY, bZ, ad, b0, b1, b2, b3, ae, b4, b5, b6, b7, af int32
	var b8, b9, ca, cb, ag, cc, cd, ce, cf, ah, cg, ch, ci, cj, ai, ck int32
	var cl, cm, cn, aj, co, cp, cq, cr, ak, cs, ct, cu, cv, al, cw, cx int32
	var cy, x, am, cz, cA, an, cB, cC, cD, cE, ao, cF, cG, cH, cI, ap int32
	var cJ, cK, cL, y, aq, ar, j, as, g, at, cM, au, cN, av, h, aw int32
	var cO, ax, cP, ay, i, cQ, z, cR, A, cS, B, az, C, aA, D, aB int32
	var cT, cU, aC, cV, cW, cX, E, aD, cY, cZ, aE, c0, c1, c2, c3, aF int32
	var c4, c5, c6, c7, aG, c8, c9, da, db, aH, dc, dd, de, df, aI, dg int32
	var dh, di, dj, F, aJ, dk, dl, aK, dm, dn, do, dp, aL, dq, dr, ds int32
	var dt, aM, du, dv, dw, dx, aN, dy, dz, dA, dB, aO, dC, dD, dE, dF int32
	var aP, dG, dH, dI, dJ, aQ, dK, dL, dM, dN, aR, dO, dP, dQ, dR, aS int32
	var dS, dT, dU, dV, aT, dW, dX, dY, dZ, aU, d0, d1, d2, d3, aV, d4 int32
	var d5, d6, G, aW, d7, d8, aX, d9, ea, eb, ec, aY, ed, ee, ef, eg int32
	var aZ, eh, ei, ej, H, a0, a1, k, a2, I, a3, ek, a4, el, a5, J int32
	var a6, em, a7, en, a8, l, eo, ep, eq, d, e, f, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, K, n, a9, ba, bb, L, o int32
	var eU, eV, eW, N, p, bc, bd, be, bf, bg int32
	_, _ = eq, eW
	O = 0
	bh = m.G0
	b = bh - 320
	m.G0 = b
	base.MemoryFill(m, b+192, O, int32(124))
	bi = m.G1
	base.MemoryCopy(m, b+64, bi+818816, int32(128))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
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
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 63672
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	eo = m.G16
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, l+106922, b)
	a = m.M
b:
	N = 0
l:
	p = *(*int32)(unsafe.Add(a, uint32(b+192+N)))
	if p == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto c
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	be = N + 4
	if be != 124 {
		N = be
		goto l
	}
	bf = m.G1
	Fn6255(m, bf+63656, 1085, bf+2714)
	a = m.M
	bg = 0
m:
	m.G0 = b + 320
	return bg
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 63672
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29282
	eU = m.G16
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, o+106922, b+32)
	a = m.M
	goto b
a:
	er = *(*int32)(unsafe.Add(a, uint32(b)+192))
	es = *(*int32)(unsafe.Add(a, uint32(b)+196))
	et = *(*int32)(unsafe.Add(a, uint32(b)+200))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+204))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+224))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+228))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+240))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+252))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+260))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+268))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+272))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+280))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+288))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+300))
	eT = Fn6807(m, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, e, d, f)
	a = m.M
	K = 0
n:
	n = *(*int32)(unsafe.Add(a, uint32(b+192+K)))
	if n == 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	bb = K + 4
	if bb != 124 {
		K = bb
		goto n
	}
	bg = eT
	goto m
f:
	if l2 != 3 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < az {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = az + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aA {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aA + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aB + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = D
	cT = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cT != 0 {
		goto r
	}
	cU = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < aC {
		goto s
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = aC + 1
s:
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cW
r:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cX != 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = E
t:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cY != 0 {
		goto v
	}
	cZ = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < aE {
		goto w
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = aE + 1
w:
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c1
v:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if c2 != 0 {
		goto x
	}
	c3 = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aF {
		goto y
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = aF + 1
y:
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c5
x:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if c6 != 0 {
		goto z
	}
	c7 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < aG {
		goto A
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = aG + 1
A:
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c9
z:
	da = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if da != 0 {
		goto B
	}
	db = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aH {
		goto C
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aH + 1
C:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dd
B:
	de = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if de != 0 {
		goto D
	}
	df = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aI {
		goto E
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aI + 1
E:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dh
D:
	di = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if di != 0 {
		goto F
	}
	dj = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[87])))
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aJ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aJ + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = F
F:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dk != 0 {
		goto H
	}
	dl = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < aK {
		goto I
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = aK + 1
I:
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dn
H:
	do = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if do != 0 {
		goto J
	}
	dp = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < aL {
		goto K
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = aL + 1
K:
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dr
J:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if ds != 0 {
		goto L
	}
	dt = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < aM {
		goto M
	}
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(du))) = aM + 1
M:
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dv
L:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dw != 0 {
		goto N
	}
	dx = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < aN {
		goto O
	}
	dy = m.G5
	*(*int32)(unsafe.Add(a, uint32(dy))) = aN + 1
O:
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dz
N:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dA != 0 {
		goto P
	}
	dB = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < aO {
		goto Q
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = aO + 1
Q:
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dD
P:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dE != 0 {
		goto R
	}
	dF = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < aP {
		goto S
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(dG))) = aP + 1
S:
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dH
R:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dI != 0 {
		goto T
	}
	dJ = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < aQ {
		goto U
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = aQ + 1
U:
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dL
T:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dM != 0 {
		goto V
	}
	dN = m.G26
	aR = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < aR {
		goto W
	}
	dO = m.G26
	*(*int32)(unsafe.Add(a, uint32(dO))) = aR + 1
W:
	dP = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dP
V:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dQ != 0 {
		goto X
	}
	dR = m.G14
	aS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < aS {
		goto Y
	}
	dS = m.G14
	*(*int32)(unsafe.Add(a, uint32(dS))) = aS + 1
Y:
	dT = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dT
X:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if dU != 0 {
		goto Z
	}
	dV = m.G14
	aT = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < aT {
		goto aa
	}
	dW = m.G14
	*(*int32)(unsafe.Add(a, uint32(dW))) = aT + 1
aa:
	dX = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dX
Z:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dY != 0 {
		goto ab
	}
	dZ = m.G14
	aU = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < aU {
		goto ac
	}
	d0 = m.G14
	*(*int32)(unsafe.Add(a, uint32(d0))) = aU + 1
ac:
	d1 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d1
ab:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if d2 != 0 {
		goto ad
	}
	d3 = m.G26
	aV = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < aV {
		goto ae
	}
	d4 = m.G26
	*(*int32)(unsafe.Add(a, uint32(d4))) = aV + 1
ae:
	d5 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d5
ad:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if d6 != 0 {
		goto af
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aW {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aW + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = G
af:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if d7 != 0 {
		goto ah
	}
	d8 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < aX {
		goto ai
	}
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d9))) = aX + 1
ai:
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ea
ah:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if eb != 0 {
		goto aj
	}
	ec = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < aY {
		goto ak
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = aY + 1
ak:
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ee
aj:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if ef != 0 {
		goto al
	}
	eg = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < aZ {
		goto am
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = aZ + 1
am:
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ei
al:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ej != 0 {
		goto an
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a0 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = H
an:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if a1 != 0 {
		I = a1
		goto ap
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a2 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = k
	I = k
ap:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if a3 != 0 {
		J = a3
		goto ar
	}
	ek = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < a4 {
		goto as
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = a4 + 1
as:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a5
	J = a5
ar:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if a6 != 0 {
		d = J
		e = I
		f = a6
		goto a
	}
	em = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < a7 {
		goto at
	}
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(en))) = a7 + 1
at:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a8
	d = J
	e = I
	f = a8
	goto a
g:
	u = 0
	bj = m.G1
	bk = Fn6687(m, l3, l1+l2<<2, b+64, u, b+192, l2, q, bj+63672, u)
	a = m.M
	if bk < u {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bl != 0 {
		goto au
	}
	bm = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < S {
		goto av
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = S + 1
av:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bo
au:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bp != 0 {
		goto aw
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = T + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = v
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bq != 0 {
		goto ay
	}
	br = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < U {
		goto az
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = U + 1
az:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bt
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bu != 0 {
		goto aA
	}
	bv = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < V {
		goto aB
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = V + 1
aB:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bx
aA:
	by = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if by != 0 {
		goto aC
	}
	bz = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < W {
		goto aD
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = W + 1
aD:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bB
aC:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bC != 0 {
		goto aE
	}
	bD = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < X {
		goto aF
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = X + 1
aF:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bF
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bG != 0 {
		goto aG
	}
	bH = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < Y {
		goto aH
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = Y + 1
aH:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bJ
aG:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bK != 0 {
		goto aI
	}
	bL = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[87])))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Z {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Z + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = w
aI:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bM != 0 {
		goto aK
	}
	bN = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aa {
		goto aL
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aa + 1
aL:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bP
aK:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bQ != 0 {
		goto aM
	}
	bR = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ab {
		goto aN
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = ab + 1
aN:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bT
aM:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bU != 0 {
		goto aO
	}
	bV = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ac {
		goto aP
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = ac + 1
aP:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bX
aO:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bY != 0 {
		goto aQ
	}
	bZ = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ad {
		goto aR
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = ad + 1
aR:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b1
aQ:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if b2 != 0 {
		goto aS
	}
	b3 = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ae {
		goto aT
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ae + 1
aT:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b5
aS:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if b6 != 0 {
		goto aU
	}
	b7 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < af {
		goto aV
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = af + 1
aV:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b9
aU:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if ca != 0 {
		goto aW
	}
	cb = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ag {
		goto aX
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = ag + 1
aX:
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cd
aW:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if ce != 0 {
		goto aY
	}
	cf = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ah {
		goto aZ
	}
	cg = m.G26
	*(*int32)(unsafe.Add(a, uint32(cg))) = ah + 1
aZ:
	ch = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ch
aY:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if ci != 0 {
		goto a0
	}
	cj = m.G14
	ai = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ai {
		goto a1
	}
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(ck))) = ai + 1
a1:
	cl = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cl
a0:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cm != 0 {
		goto a2
	}
	cn = m.G14
	aj = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aj {
		goto a3
	}
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(co))) = aj + 1
a3:
	cp = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cp
a2:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cq != 0 {
		goto a4
	}
	cr = m.G14
	ak = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ak {
		goto a5
	}
	cs = m.G14
	*(*int32)(unsafe.Add(a, uint32(cs))) = ak + 1
a5:
	ct = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ct
a4:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cu != 0 {
		goto a6
	}
	cv = m.G26
	al = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < al {
		goto a7
	}
	cw = m.G26
	*(*int32)(unsafe.Add(a, uint32(cw))) = al + 1
a7:
	cx = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cx
a6:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cy != 0 {
		goto a8
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < am {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = am + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = x
a8:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cz != 0 {
		goto ba
	}
	cA = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < an {
		goto bb
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = an + 1
bb:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cC
ba:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cD != 0 {
		goto bc
	}
	cE = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ao {
		goto bd
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = ao + 1
bd:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cG
bc:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cH != 0 {
		goto be
	}
	cI = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ap {
		goto bf
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ap + 1
bf:
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cK
be:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cL != 0 {
		goto bg
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aq {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aq + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = y
bg:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if ar != 0 {
		g = ar
		goto bi
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = as + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	g = j
bi:
	at = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if at != 0 {
		h = at
		goto bk
	}
	cM = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < au {
		goto bl
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = au + 1
bl:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = av
	h = av
bk:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if aw != 0 {
		i = aw
		goto bm
	}
	cO = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ax {
		goto bn
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = ax + 1
bn:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ay
	i = ay
bm:
	if 2 < uint32(l2) {
		d = h
		e = g
		f = i
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b+192+l2<<2)))
	if cQ != 0 {
		goto bo
	}
	L = l2
	goto d
h:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < R {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = R + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = t
	goto g
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Q {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Q + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = s
	goto h
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < P {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = P + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = r
	goto i
bo:
	z = l2 + 1
	if z == 3 {
		d = h
		e = g
		f = i
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b+192+z<<2)))
	if cR == 0 {
		L = z
		goto d
	}
	A = l2 + 2
	if A == 3 {
		d = h
		e = g
		f = i
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b+192+A<<2)))
	if cS == 0 {
		L = A
		goto d
	}
	d = h
	e = g
	f = i
	goto a
}
func Fn6919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, dc, b, aW, au, av, aX, aw, dd, de, aY, df, aZ, dg, a0, ax int32
	var a1, dh, a2, di, a3, ay, dj, X, dk, dl, dm, Y, a4, a5, az, a6 int32
	var dn, Z, do, a7, dp, aA, g, aa, d, a8, y, ab, dq, dr, ds, ac int32
	var a9, ba, ad, bb, bc, bd, dt, be, du, bf, dv, dw, bg, aB, bh, bi int32
	var dx, dy, dz, dA, bj, bk, bl, k, J, e, dB, dC, dD, bm, bn, bo int32
	var dE, aC, ae, bp, l, dF, bq, dG, br, dH, dI, bs, bt, bu, dJ, bv int32
	var dK, bw, dL, dM, bx, by, dN, aD, dO, K, bz, bA, dP, dQ, dR, bB int32
	var h, bC, dS, aE, dT, L, bD, bE, dU, dV, dW, bF, n, dX, bG, dY int32
	var bH, dZ, d0, u, bI, d1, d2, aF, aG, bJ, bK, bL, bM, v, z, bN int32
	var bO, bP, d3, A, bQ, c, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, d4, d5, b2, b3, af, b4, d6, aH, ag, b5, d7, b6, aI, b7, b8 int32
	var N, d8, d9, ea, eb, b9, ca, cb, ec, ed, ee, ah, cc, ai, cd, aJ int32
	var ce, cf, cg, aK, ch, O, P, Q, ci, cj, f, ck, cl, ef, eg, aj int32
	var B, cm, eh, F, ei, R, ej, ek, cn, co, cp, cq, cr, cs, j, i int32
	var w, el, ct, em, cu, en, eo, cv, cw, cx, cy, ep, cz, eq, cA, er int32
	var es, cB, cC, cD, cE, cF, cG, cH, aL, aM, ak, cI, cJ, cK, cL, et int32
	var eu, ev, ew, ex, cM, S, C, cN, cO, cP, aN, cQ, cR, aO, al, aP int32
	var aQ, aR, aS, cS, cT, o, p, q, r, s, cU, cV, G, H, x, I int32
	var cW, cX, aT, am, an, ao, ap, cY, cZ, aq, T, D, c0, c1, c2, aU int32
	var U, V, c3, c4, E, c5, t, ar, c6, c7, as, c8, c9, at, da, db int32
	var W int32
	var ey, ez int64
	_, _, _, _, _ = dm, ds, eb, ee, ex
	aV = 0
	dc = m.G0
	b = dc - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	aW = m.G1
	ey = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ez
	if l3 == aV {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto j
	}
	if au == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab + 107542
	dq = m.G16
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, ab+106922, b+48)
	a = m.M
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ac == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ad == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	bd = m.G1
	Fn6255(m, bd+85243, 2480, bd+2714)
	a = m.M
	W = 0
f:
	m.G0 = b + 144
	return W
b:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar == 0 {
		goto m
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c6 {
		goto m
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c7
	if c7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if as == 0 {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c8 {
		goto n
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c9
	if c9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
n:
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at == 0 {
		W = t
		goto f
	}
	da = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < da {
		W = t
		goto f
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = db
	if db != 0 {
		W = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	W = t
	goto f
a:
	c5 = m.G1
	Fn6255(m, c5+85243, E, c5+2714)
	a = m.M
	t = a8
	goto b
Z:
	dt = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[90])))
	du = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(du)+76))
	if bf == 0 {
		goto aa
	}
	dv = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, d, be, y)
	a = m.M
	bg = dv
ab:
	aB = 0
	if aB <= bg {
		goto ac
	}
	cQ = y
	cR = 2486
ad:
	aO = 0
	al = cQ
	aP = cR
	aQ = aO
	aR = aO
	aS = aO
ae:
	cS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cS {
		goto x
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cT
	if cT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	if aQ == 0 {
		G = aP
		H = aR
		x = aS
		I = aB
		goto g
	}
	o = aP
	p = aQ
	q = aR
	r = aS
	s = aB
c:
	cU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cU {
		G = o
		H = q
		x = r
		I = s
		goto g
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cV
	if cV != 0 {
		G = o
		H = q
		x = r
		I = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	G = o
	H = q
	x = r
	I = s
g:
	if x == 0 {
		goto o
	}
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto o
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	if cX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	aT = 0
	if H == aT {
		aq = G
		T = aT
		D = I
		goto p
	}
	am = G
	an = aT
	ao = H
	ap = I
af:
	cY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cY {
		aq = am
		T = an
		D = ap
		goto p
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cZ
	if cZ != 0 {
		aq = am
		T = an
		D = ap
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aq = am
	T = an
	D = ap
p:
	if D == 0 {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c0 {
		goto q
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c1
	if c1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	c2 = m.G1
	Fn6255(m, c2+85243, aq, c2+2714)
	a = m.M
	aU = 0
	if T == aU {
		t = aU
		goto b
	}
	U = T
	V = aU
y:
	c3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c3 {
		t = V
		goto b
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c4
	if c4 != 0 {
		t = V
		goto b
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	t = V
	goto b
r:
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a8 = 0
	y = m.Env.PyList_New(m, a8)
	a = m.M
	if y != 0 {
		goto Z
	}
	E = 2486
	goto a
v:
	if l2 != 1 {
		goto Y
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a6 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a6 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	dn = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(dn)))
	if Z < 1073741824 {
		goto ah
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = do
z:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	g = aA
	aa = aA
	goto r
j:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Y == 0 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a4 {
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a5
	if a5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto e
w:
	aw = 0
	dd = m.G1
	de = Fn6687(m, l3, l1+l2<<2, b+128, aw, b+112, l2, au, dd+87399, aw)
	a = m.M
	if de < aw {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aY != 0 {
		ax = aY
		goto ai
	}
	df = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aZ {
		goto aj
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aZ + 1
aj:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	ax = a0
ai:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a1 != 0 {
		ay = a1
		goto ak
	}
	dh = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < a2 {
		goto al
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = a2 + 1
al:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	ay = a3
ak:
	if l2 != 0 {
		g = ax
		aa = ay
		goto r
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dj != 0 {
		g = ax
		aa = ay
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X + 107542
	dk = m.G16
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, X+106922, b+80)
	a = m.M
	goto j
X:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aX + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	goto w
ah:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	if Z == 1073741823 {
		goto z
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = Z + 2
	goto z
aa:
	dw = m.Env.PyObject_SetAttr(m, d, be, y)
	a = m.M
	bg = dw
	goto ab
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bh {
		goto A
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	if bi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	dx = m.G26
	if g == dx {
		goto B
	}
	dy = m.G14
	if g == dy {
		goto B
	}
	dz = m.G5
	if g != dz {
		goto an
	}
B:
	dA = m.G26
	bk = base.B2i32(g == dA)
ao:
	if bk == 0 {
		goto ap
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bl + 1
	e = g
d:
	dB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dC = m.G11
	if dB != dC {
		goto C
	}
	dD = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, e)
	a = m.M
	if dD == 0 {
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if bm <= 1073741823 {
		goto aq
	}
	l = e
s:
	dF = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[91])))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dG)+76))
	if br == 0 {
		goto ar
	}
	dH = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, d, bq, l)
	a = m.M
	bs = dH
as:
	if 0 <= bs {
		goto at
	}
	S = 2487
	C = l
h:
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cN {
		goto D
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	cP = m.G1
	Fn6255(m, cP+85243, S, cP+2714)
	a = m.M
	t = 0
	goto b
an:
	bj = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bj {
		bk = bj
		goto ao
	}
	E = 2487
	goto a
ap:
	k = m.Env.PyList_New(m, int32(0))
	a = m.M
	if k == 0 {
		E = 2487
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		e = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	if J == 1073741823 {
		e = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		e = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = k
	goto d
E:
	if 1073741823 < aC {
		l = ae
		goto s
	}
	bp = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		l = ae
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = ae
	goto s
C:
	bo = m.Env.PySequence_List(m, e)
	a = m.M
	if bo != 0 {
		goto au
	}
	cQ = e
	cR = 2487
	goto ad
aq:
	bn = bm + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	aC = bn
	ae = e
	goto E
au:
	dE = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = dE
	ae = bo
	goto E
ar:
	dI = m.Env.PyObject_SetAttr(m, d, bq, l)
	a = m.M
	bs = dI
	goto as
F:
	aN = 0
	o = 2495
	p = h
	q = aN
	r = aN
	s = aN
	goto c
at:
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bt {
		goto G
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bu
	if bu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	dJ = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[92])))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dK)+76))
	if bw == 0 {
		goto av
	}
	dL = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, d, bv, aa)
	a = m.M
	bx = dL
aw:
	if 0 <= bx {
		goto ax
	}
	E = 2488
	goto a
av:
	dM = m.Env.PyObject_SetAttr(m, d, bv, aa)
	a = m.M
	bx = dM
	goto aw
ax:
	by = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[93])))
	aD = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[94])))
	dO = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dN, aD, dO)
	a = m.M
	if K == 0 {
		goto ay
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		h = K
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bz + 1
	h = K
H:
	bC = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[93])))
	aE = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[95])))
	dT = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aE, dT)
	a = m.M
	if L == 0 {
		goto az
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		n = L
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bD + 1
	n = L
I:
	dX = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[91])))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bH == 0 {
		goto aA
	}
	dZ = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, d, bG)
	a = m.M
	u = dZ
aB:
	if u != 0 {
		goto aC
	}
	bI = 0
	o = 2496
	p = h
	q = bI
	r = n
	s = bI
	goto c
ay:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto J
	}
	dP = m.G20
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bA, dQ)
	a = m.M
	if dR != 0 {
		goto aD
	}
	E = 2493
	goto a
J:
	bB = Fn6258(m, aD)
	a = m.M
	if bB != 0 {
		h = bB
		goto H
	}
	E = 2493
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
az:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aE
	}
	dU = m.G20
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bE, dV)
	a = m.M
	if dW == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bF = Fn6258(m, aE)
	a = m.M
	if bF == 0 {
		goto F
	}
	n = bF
	goto I
aA:
	d0 = m.Env.PyObject_GetAttr(m, d, bG)
	a = m.M
	u = d0
	goto aB
aC:
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d2 = m.G32
	if d1 == d2 {
		goto aF
	}
	v = 0
	z = h
	bN = b + 128 | 4
	bO = -2147483648
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = n
	bP = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d3
	A = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[97])))
	if A == 0 {
		goto aH
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ + 1
aI:
	c = m.Env.PyObject_Vectorcall(m, z, bN, bO, A)
	a = m.M
	if v == 0 {
		goto t
	}
	bR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bR {
		goto t
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bS
	if bS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bV {
		goto L
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bW
	if bW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	bX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bX {
		goto M
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bY
	if bY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bZ {
		goto N
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b0
	if b0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	if c != 0 {
		goto aJ
	}
	E = 2493
	goto a
aF:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bJ {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bJ + 1
aK:
	bK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bK {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bK + 1
aL:
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto O
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	v = aG
	z = aF
	bN = b + 128
	bO = 1
	goto aG
u:
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cI {
		goto P
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	if cJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	cK = 2490
	cL = 0
	et = Fn6738(m)
	a = m.M
	if et != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	eu = m.G1
	ev = m.G34
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, eu+55781, b+32)
	a = m.M
aM:
	cM = 0
	if B != 0 {
		o = cK
		p = B
		q = cM
		r = cL
		s = ak
		goto c
	}
	G = cK
	H = cM
	x = cL
	I = ak
	goto g
aH:
	cH = 2493
	if v != 0 {
		al = v
		aP = cH
		aQ = z
		aR = u
		aS = n
		goto ae
	}
	o = cH
	p = z
	q = u
	r = n
	s = 0
	goto c
aJ:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = m.G13
	if b1 == d4 {
		goto aN
	}
	d5 = m.G11
	if b1 != d5 {
		goto aO
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b2 != 3 {
		N = b2
		goto Q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b4 {
		aH = b3
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b4 + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = d6
aP:
	ag = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b5 {
		b6 = aH
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = b5 + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b6 = d7
aQ:
	aI = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if b7 <= 1073741823 {
		cf = b7
		cg = af
		aK = aI
		ch = ag
		goto R
	}
	O = af
	P = aI
	Q = ag
S:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		j = O
		i = P
		w = Q
		goto i
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj == 0 {
		cp = O
		cq = c
		cr = P
		cs = Q
		goto T
	}
	j = O
	i = P
	w = Q
i:
	el = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[98])))
	em = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(em)+76))
	if cu == 0 {
		goto aR
	}
	en = m.T0[cu].(func(*base.Module, int32, int32, int32) int32)(m, d, ct, j)
	a = m.M
	cv = en
aS:
	cw = 0
	if cw <= cv {
		goto aT
	}
	o = 2490
	p = j
	q = i
	r = cw
	s = w
	goto c
T:
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	j = cp
	i = cr
	w = cs
	goto i
aO:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto aU
	}
	S = 2490
	C = c
	goto h
R:
	*(*int32)(unsafe.Add(a, uint32(aK))) = cf + 1
	O = cg
	P = aK
	Q = ch
	goto S
aV:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cc {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cc + 1
aW:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cd {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cd + 1
aX:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741824 <= ce {
		O = ah
		P = aJ
		Q = ai
		goto S
	}
	cf = ce
	cg = ah
	aK = aJ
	ch = ai
	goto R
Q:
	if N < 4 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	d8 = m.G1
	d9 = m.G34
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, d8+107006, b)
	a = m.M
	S = 2490
	C = c
	goto h
aN:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b8 == 3 {
		goto aV
	}
	N = b8
	goto Q
aY:
	b9 = 2490
	if N < 0 {
		S = b9
		C = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	ca = m.G1
	if N == 1 {
		goto aZ
	}
	cb = 29282
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ca + cb
	ec = m.G34
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, ca+55781, b+16)
	a = m.M
	S = b9
	C = c
	goto h
aZ:
	cb = 107542
	goto a0
aU:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto U
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(eg)+112))
	B = m.T0[aj].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if B == 0 {
		cm = 0
		aL = ef + 29282
		aM = cm
		ak = cm
		goto u
	}
	eh = m.G1
	F = m.T0[aj].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if F == 0 {
		aL = eh + 107542
		aM = 1
		ak = 0
		goto u
	}
	ei = m.G1
	R = m.T0[aj].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if R == 0 {
		aL = ei + 29282
		aM = 2
		ak = F
		goto u
	}
	ej = m.T0[aj].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ek = Fn6741(m, ej, 3)
	a = m.M
	if !(0 <= ek) {
		o = 2490
		p = B
		q = R
		r = f
		s = F
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		j = B
		i = R
		w = F
		goto i
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co != 0 {
		j = B
		i = R
		w = F
		goto i
	}
	cp = B
	cq = f
	cr = R
	cs = F
	goto T
aR:
	eo = m.Env.PyObject_SetAttr(m, d, ct, j)
	a = m.M
	cv = eo
	goto aS
aT:
	cx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cx {
		goto V
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cy
	if cy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	ep = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[99])))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(eq)+76))
	if cA == 0 {
		goto a1
	}
	er = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, d, cz, i)
	a = m.M
	cB = er
a2:
	if 0 <= cB {
		goto a3
	}
	am = 2492
	an = w
	ao = i
	ap = 0
	goto af
a1:
	es = m.Env.PyObject_SetAttr(m, d, cz, i)
	a = m.M
	cB = es
	goto a2
a3:
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cC {
		goto W
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cD
	if cD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	cE = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if !(cF <= 1073741823) {
		U = w
		V = cE
		goto y
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = cF + 1
	U = w
	V = cG
	goto y
}
func Fn9085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fN = *(*int64)(unsafe.Add(a, uint32(es)+uint32(_consts[100])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au + 59183
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au + 107542
	ey = m.G16
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, au+106922, b+48)
	a = m.M
a:
	eq = m.G1
	Fn8894(m, eq+59173, 188, eq+1770)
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
	Fn8894(m, ef+59173, W, ef+1770)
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
	eB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[101])))
	bc = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[102])))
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
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[103])))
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
	eu = Fn9055(m, l3, l1+l2<<2, b+104, bb, b+100, l2, a9, et+59183, bb)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as + 59183
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as + 107542
	ev = m.G16
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, as+106922, b+80)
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
	bN = Fn8892(m, bc)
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
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[104])))
	i = Fn8882(m, eW, b+108, -2147483647)
	a = m.M
	if i != 0 {
		goto aK
	}
	dm = bj
	dn = 194
	goto S
aL:
	aB = 0
	Fn8927(m, ab, aB, aB, aB)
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
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eS
	b7 = 193
	eT = m.G34
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	ab = Fn8882(m, eU, b+108, -2147483647)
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
	eP = Fn8918(m, b1, eO)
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
	eX = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[101])))
	bk = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[102])))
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
	cf = Fn8892(m, bk)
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
		e4 = Fn9086(m, q, i)
		a = m.M
		g = e4
		goto W
	}
aR:
	e5 = Fn9087(m, q, i)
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
	c7 = Fn9089(m, c, l)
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
	fy = Fn9090(m)
	a = m.M
	if fy != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dc
	df = m.G1
	if y != 0 {
		goto a4
	}
	dg = 29282
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = df + dg
	fz = m.G34
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, df+55781, b+32)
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
	ff = Fn8918(m, cA, fe)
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
	fm = m.Env.PyErr_Format(m, fl, fj+107006, b)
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
	cM = 29282
be:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cL + cM
	fn = m.G34
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, cL+55781, b+16)
	a = m.M
	aK = bs
	goto i
bd:
	cM = 107542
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
	fs = Fn9088(m, fr, 2)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[106])))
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
	dg = 107542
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
func Fn9552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, cV, b, d, aM, aN, f, aO, aP, cW, aj, ak, aQ, aR, aS, cX int32
	var cY, h, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, T, a3, U, cZ int32
	var c0, c1, c, al, a4, c2, am, c3, I, a5, a6, c4, c5, c6, a7, an int32
	var J, ao, a8, a9, ba, c7, c8, V, c9, da, bb, db, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, K, bc, bd, dm, ap, dn, L, be, bf, do int32
	var dp, dq, bg, i, dr, ds, W, aq, bh, bi, bj, bk, bl, N, bm, bn int32
	var dt, X, bo, bp, ar, bq, br, bs, q, bt, l, du, bu, dv, dw, bv int32
	var dx, dy, dz, dA, bw, as, Y, bx, by, bz, bA, D, dB, at, r, dC int32
	var bB, au, bC, av, bD, dD, Z, s, t, bE, dE, aw, dF, O, bF, bG int32
	var dG, dH, dI, bH, j, dJ, bI, dK, bJ, dL, dM, e, bK, bL, bM, u int32
	var bN, bO, k, bP, bQ, n, dN, bR, dO, dP, bS, dQ, dR, dS, dT, bT int32
	var P, bU, bV, bW, bX, bY, bZ, b0, aa, b1, b2, b3, b4, b5, b6, ax int32
	var v, w, x, Q, dU, dV, dW, ay, ab, dX, o, dY, dZ, az, aA, b7 int32
	var b8, b9, ca, R, aB, cb, cc, y, cd, ce, aC, E, cf, cg, ch, ci int32
	var cj, aD, ck, cl, aE, cm, cn, aF, co, cp, aG, aH, aI, aJ, aK, cq int32
	var S, d0, d1, F, cr, cs, ct, cu, d2, d3, cv, cw, cx, z, A, B int32
	var ac, cy, cz, ad, ae, G, H, aL, af, cA, cB, cC, cD, ag, cE, cF int32
	var cG, cH, cI, g, ah, cJ, cK, cL, cM, cN, cO, cP, ai, d4, d5, d6 int32
	var cQ, cR, cS, cT, cU, C int32
	var d7 int64
	_, _ = c1, d6
	p = 0
	cV = m.G0
	b = cV - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == p {
		C = p
		goto c
	}
	aM = 1
	if aM < l2 {
		goto ac
	}
	aN = aM
ad:
	f = m.Env.PyTuple_FromArray(m, l1+4, aN+-1)
	a = m.M
	if f != 0 {
		goto ae
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		C = p
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP == 0 {
		cP = p
		goto q
	}
	C = p
c:
	m.G0 = b + 80
	return C
b:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cQ {
		goto r
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cR
	if cR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cS {
		goto s
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cT
	if cT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	cU = m.G1
	Fn9488(m, cU+5395, 170, cU+3069)
	a = m.M
	C = p
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 5403
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 107542
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, ai+106922, b+32)
	a = m.M
	goto b
q:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	C = cP
	goto c
ae:
	cW = m.G1
	d7 = *(*int64)(unsafe.Add(a, uint32(cW)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d7
	if l3 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto b
	}
	if aj == 0 {
		goto u
	}
	if l2 == 0 {
		goto af
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aQ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aQ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
af:
	aR = 1
	if l2 < aR {
		goto ah
	}
	aS = aR
ai:
	cX = m.G1
	cY = Fn9540(m, l3, l1+l2<<2, b+56, d, b+52, aS, aj, cX+5403, 1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cY < 0 {
		goto aj
	}
	if 0 < l2 {
		c = h
		goto g
	}
	aT = (1 - l2) & 7
	if aT == 0 {
		aY = l2
		goto ak
	}
	aU = l2
	aV = aT
al:
	if h == 0 {
		goto t
	}
	aW = aU + 1
	aX = aV + -1
	if aX != 0 {
		aU = aW
		aV = aX
		goto al
	}
	aY = aW
ak:
	if uint32(l2+6) < 7 {
		c = h
		goto g
	}
	aZ = aY + -1
am:
	if h == 0 {
		goto t
	}
	a0 = aZ + 8
	if a0 != 0 {
		aZ = a0
		goto am
	}
	c = h
g:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	a4 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[108])))
	am = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[109])))
	c3 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, c2, am, c3)
	a = m.M
	if I == al {
		goto an
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a5 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a5 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	J = I
ap:
	ao = 0
	a8 = m.Env.PySequence_Contains(m, J, c)
	a = m.M
	if ao <= a8 {
		goto aq
	}
	z = 0
	A = ao
	B = 174
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		goto h
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cz
	if cz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
h:
	G = z
	H = A
	aL = B
v:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cA {
		goto i
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cB
	if cB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
i:
	if G == 0 {
		goto j
	}
	cC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cC {
		goto j
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cD
	if cD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ag == 0 {
		goto k
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cE {
		goto k
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cF
	if cF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	if H == 0 {
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cG {
		goto l
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cH
	if cH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	cI = m.G1
	Fn9488(m, cI+5395, aL, cI+3069)
	a = m.M
	g = 0
a:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah == 0 {
		goto m
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cJ {
		goto m
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cK
	if cK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto w
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		C = g
		goto c
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		C = g
		goto c
	}
	cP = g
	goto q
ac:
	aN = l2
	goto ad
u:
	if l2 < 1 {
		goto ar
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a3 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a3 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	c = T
	goto g
ah:
	aS = l2
	goto ai
aj:
	if h == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 5403
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 107542
	cZ = m.G16
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, U+106922, b)
	a = m.M
	goto b
f:
	G = ad
	H = 0
	aL = ae
	goto v
an:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto x
	}
	c4 = m.G20
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, a6, c5)
	a = m.M
	if c6 != 0 {
		goto at
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a7
	ad = a7
	ae = 174
	goto f
x:
	an = Fn9497(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	if an != 0 {
		J = an
		goto ap
	}
	ad = 0
	ae = 174
	goto f
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
aq:
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		goto y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	if a8 != 1 {
		goto au
	}
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[110])))
	if c8 == 0 {
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if c9&16 != 0 {
		goto z
	}
	da = m.G33
	if V != da {
		goto av
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bb + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	S = c
ax:
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[111])))
	F = m.Env.PyUnicode_Concat(m, d1, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	cr = 176
	if F != 0 {
		goto ay
	}
	z = 0
	A = ao
	B = cr
	goto d
A:
	cq = 0
	z = cq
	A = cq
	B = 178
	goto d
au:
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(D)+92))
	at = dB
az:
	r = *(*int32)(unsafe.Add(a, uint32(at)))
	if r == 0 {
		goto aA
	}
	dC = m.G5
	if r != dC {
		goto aB
	}
aA:
	bB = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bB != 0 {
		at = bB
		goto az
	}
	au = 0
	Z = au
	s = au
	t = au
aC:
	bE = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[108])))
	aw = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[112])))
	dF = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aw, dF)
	a = m.M
	if O == 0 {
		goto aD
	}
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		j = O
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bF + 1
	j = O
B:
	dJ = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[113])))
	dK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bJ == 0 {
		goto aE
	}
	dL = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, j, bI)
	a = m.M
	e = dL
aF:
	if e != 0 {
		goto aG
	}
	bK = 0
	v = j
	w = bK
	x = bK
e:
	Fn9475(m, v)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	Fn9475(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	Fn9475(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	dU = m.G34
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = Fn9487(m, D, dV)
	a = m.M
	if dW != 0 {
		goto aH
	}
	aG = Q
	aH = 180
C:
	aI = 0
	aJ = aG
	aK = aH
D:
	Fn9490(m, D, s, Z, t)
	a = m.M
	z = aI
	A = aJ
	B = aK
	goto d
z:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	bd = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[108])))
	ap = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[114])))
	dn = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dm, ap, dn)
	a = m.M
	if L == bc {
		goto aI
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < be {
		i = L
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = be + 1
	i = L
E:
	dr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ds = m.G32
	if dr == ds {
		goto aJ
	}
	bl = 0
	N = i
	bm = -2147483647
	bn = b + 60
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	dt = Fn9486(m, N, bn, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dt
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	bs = 178
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q != 0 {
		goto aL
	}
	z = 0
	A = ar
	B = bs
	goto d
av:
	db = m.G27
	if V != db {
		goto aM
	}
	dc = m.G27
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+44))
	de = m.T0[dd].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = de
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	if K != 0 {
		S = K
		goto ax
	}
	ad = 0
	ae = 176
	goto f
aM:
	df = m.G25
	if V == df {
		dg = m.G25
		dh = *(*int32)(unsafe.Add(a, uint32(dg)+44))
		di = m.T0[dh].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		K = di
		goto G
	}
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[115])))
	dl = m.Env.PyObject_Format(m, c, dk)
	a = m.M
	K = dl
	goto G
aI:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aN
	}
	do = m.G20
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, bf, dp)
	a = m.M
	if dq == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bg = Fn9497(m, ap)
	a = m.M
	if bg == 0 {
		goto A
	}
	i = bg
	goto E
aJ:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bh {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bh + 1
aO:
	bi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bi {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bi + 1
aP:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bl = W
	N = aq
	bm = 2
	bn = b + 56
	goto aK
aL:
	bt = 0
	l = m.Env.PyDict_Copy(m, d)
	a = m.M
	if l == bt {
		z = bt
		A = ar
		B = bs
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(du)+64))
	if bu == 0 {
		goto aQ
	}
	dv = m.G1
	dw = m.Env.Py_EnterRecursiveCall(m, dv+14230)
	a = m.M
	if dw != 0 {
		goto I
	}
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, q, f, l)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bv != 0 {
		Y = bv
		goto J
	}
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto I
	}
	dy = m.G1
	dz = m.G24
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+53211)
	a = m.M
I:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	G = l
	H = bw
	aL = 178
	goto v
J:
	bx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		g = Y
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		g = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = Y
	goto a
aQ:
	as = m.Env.PyObject_Call(m, q, f, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	if as != 0 {
		Y = as
		goto J
	}
	ad = l
	ae = 178
	goto f
aB:
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bC + 1
aR:
	av = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bD {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bD + 1
aS:
	dD = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	Z = r
	s = av
	t = dD
	goto aC
L:
	ax = 0
	v = ax
	w = ax
	x = ax
	goto e
aD:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto aT
	}
	dG = m.G20
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bG, dH)
	a = m.M
	if dI == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bH = Fn9497(m, aw)
	a = m.M
	if bH == 0 {
		goto L
	}
	j = bH
	goto B
aE:
	dM = m.Env.PyObject_GetAttr(m, j, bI)
	a = m.M
	e = dM
	goto aF
aG:
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		goto M
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	u = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if u == 0 {
		bN = 0
		v = bN
		w = e
		x = bN
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bO + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = c
	k = m.Env.PyNumber_Add(m, u, f)
	a = m.M
	if k == 0 {
		v = u
		w = e
		x = 0
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
N:
	n = m.Env.PyDict_Copy(m, d)
	a = m.M
	if n == 0 {
		v = 0
		w = e
		x = k
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dN)+64))
	if bR == 0 {
		goto aV
	}
	dO = m.G1
	dP = m.Env.Py_EnterRecursiveCall(m, dO+14230)
	a = m.M
	if dP != 0 {
		goto O
	}
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, e, k, n)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bS != 0 {
		P = bS
		goto P
	}
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ != 0 {
		goto O
	}
	dR = m.G1
	dS = m.G24
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	m.Env.PyErr_SetString(m, dT, dR+53211)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	v = n
	w = e
	x = k
	goto e
P:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = Z
	if aa == 0 {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b1 {
		goto o
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b2
	if b2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b3 {
		goto p
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b4
	if b4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if t == 0 {
		g = P
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b5 {
		g = P
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b6
	if b6 != 0 {
		g = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	g = P
	goto a
aV:
	bT = m.Env.PyObject_Call(m, e, k, n)
	a = m.M
	if bT == 0 {
		v = n
		w = e
		x = k
		goto e
	}
	P = bT
	goto P
aH:
	ay = m.G1
	Fn9488(m, ay+5395, 180, ay+3069)
	a = m.M
	Fn9489(m, D, b+68, b+76, b+72)
	a = m.M
	ab = 186
	dX = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[114])))
	o = Fn9482(m, dX)
	a = m.M
	if o == 0 {
		aG = Q
		aH = ab
		goto C
	}
	dY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dZ = m.G32
	if dY == dZ {
		goto aW
	}
	R = o
	aB = 0
	cb = -2147483647
	cc = b + 60
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	y = Fn9486(m, R, cc, cb)
	a = m.M
	Fn9475(m, aB)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cd {
		goto T
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ce
	if ce != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
T:
	aC = 0
	if y == aC {
		aG = aC
		aH = ab
		goto C
	}
	E = m.Env.PyDict_Copy(m, d)
	a = m.M
	if E == 0 {
		aI = y
		aJ = aC
		aK = ab
		goto D
	}
	cf = Fn9551(m, y, f, E)
	a = m.M
	if cf != 0 {
		goto aY
	}
	aI = y
	aJ = E
	aK = ab
	goto D
aW:
	az = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b7 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b7 + 1
aZ:
	b8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b8 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b8 + 1
a0:
	b9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	R = az
	aB = aA
	cb = 2
	cc = b + 56
	goto aX
aY:
	cg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cg {
		goto V
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ch
	if ch != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	ci = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ci {
		goto W
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cj
	if cj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ck = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
X:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cm = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cm {
		goto Y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cn
	if cn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	co = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < co {
		goto Z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cp
	if cp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Z:
	Fn9490(m, D, s, Z, t)
	a = m.M
	g = cf
	goto a
ay:
	cs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cs {
		goto aa
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ct
	if ct != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cu
	d2 = m.G12
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	Fn9541(m, d3, F)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cv {
		goto ab
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cw
	if cw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cx
	z = cx
	A = cu
	B = cr
	goto d
}
func Fn10183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c6, b, aY, c7, ac, aZ, at, a0, au, a1, av, c8, c9, aw, a2, ax int32
	var a3, ad, da, db, dc, ay, dd, de, a4, az, aA, a5, df, a6, a7, aB int32
	var y, z, dg, dh, di, dj, a8, I, a9, k, ba, h, bb, dk, bc, dl int32
	var aC, dm, J, bd, be, dn, do, dp, dq, dr, bf, aD, ds, bg, dt, bh int32
	var du, d, l, bi, bj, dv, aE, dw, K, bk, bl, dx, dy, dz, bm, i int32
	var bn, dA, dB, A, aF, bo, bp, bq, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var br, bs, dK, B, C, bt, bu, dL, dM, c, bv, bw, bx, by, bz, bA int32
	var bB, bC, D, bD, dN, aG, dO, L, bE, bF, dP, dQ, dR, bG, r, bH int32
	var bI, bJ, bK, bL, bM, aH, dS, dT, o, dU, dV, N, O, bN, bO, aI int32
	var aJ, bP, bQ, P, s, ae, af, dW, dX, Q, bR, bS, aK, bT, bU, bV int32
	var bW, aL, dY, dZ, bX, d0, d1, bY, d2, d3, bZ, b0, b1, b2, ag, b3 int32
	var b4, d4, d5, d6, aM, b5, E, b6, b7, b8, d7, d8, j, aN, d9, b9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, ah, ca, cb, cc, cd int32
	var ce, n, cf, el, em, en, cg, R, ch, ci, eo, ep, S, T, cj, ck int32
	var aO, aP, cl, cm, ai, t, U, aj, V, cn, co, cp, cq, cr, aQ, cs int32
	var ct, cu, cv, cw, cx, cy, W, X, Y, Z, cz, cA, ak, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, F, G, p, H, cK, cL, u, v, w, cM int32
	var cN, aR, aS, aT, cO, e, f, g, cP, eq, aU, aV, aW, aX, cQ, al int32
	var am, an, cR, cS, q, x, cT, cU, ao, cV, cW, ap, cX, cY, aa, aq int32
	var er, es, et, ar, cZ, c0, as, c1, c2, c3, ab int32
	var eu, ev, ew, c4, c5 int64
	var ex float64
	_, _ = dc, et
	c6 = m.G0
	b = c6 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aY = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c7
	eu = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eu
	if l3 == 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto f
	}
	if ac == 0 {
		goto u
	}
	aZ = l1 + l2<<2
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto v
	case 2:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 19968
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 29282
	da = m.G16
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, ad+106922, b)
	a = m.M
g:
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as == 0 {
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c1 {
		goto l
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c2
	if c2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
l:
	c3 = m.G1
	Fn10062(m, c3+19956, 224, c3+1036)
	a = m.M
	ab = 0
h:
	m.G0 = b + 96
	return ab
f:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ar == 0 {
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cZ {
		goto g
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c0
	if c0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 19968
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 29282
	er = m.G16
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_Format(m, es, aq+106922, b+32)
	a = m.M
	goto f
ab:
	aa = y + 2
	goto b
ac:
	aa = y + 3
	goto b
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a9 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a9 + 1
ad:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ba = 0
	h = m.Env.PyList_New(m, ba)
	a = m.M
	if h != 0 {
		goto ae
	}
	bb = m.G1
	Fn10062(m, bb+19956, 230, bb+1036)
	a = m.M
	q = ba
	x = I
j:
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cT {
		goto w
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cU
	if cU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ao == 0 {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cV {
		goto m
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cW
	if cW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
m:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ap == 0 {
		ab = q
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cX {
		ab = q
		goto h
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cY
	if cY != 0 {
		ab = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ab = q
	goto h
x:
	a4 = (2 - l2) & 3
	if a4 == 0 {
		aB = l2
		goto af
	}
	az = l2
	aA = b + 64 + l2<<2
	a5 = a4
ag:
	df = *(*int32)(unsafe.Add(a, uint32(aA)))
	if df == 0 {
		aa = az
		goto b
	}
	a6 = az + 1
	a7 = a5 + -1
	if a7 != 0 {
		az = a6
		aA = aA + 4
		a5 = a7
		goto ag
	}
	aB = a6
af:
	if uint32(l2+1) < 3 {
		goto i
	}
	y = aB
	z = b + 64 + aB<<2
ah:
	dg = *(*int32)(unsafe.Add(a, uint32(z)))
	if dg == 0 {
		aa = y
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if dh != 0 {
		goto ai
	}
	aa = y + 1
	goto b
Y:
	ay = 0
	dd = m.G1
	de = Fn10163(m, l3, aZ, b+80, ay, b+64, l2, ac, dd+19968, ay)
	a = m.M
	if de < ay {
		goto f
	}
	goto x
u:
	if l2 != 2 {
		goto aa
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a2 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a2 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a3 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a3 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	goto i
v:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a1 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	av = 0
	c8 = m.G1
	c9 = Fn10163(m, l3, aZ, b+80, av, b+64, l2, ac, c8+19968, av)
	a = m.M
	if c9 < av {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto x
Z:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a0 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	goto v
ai:
	di = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if di == 0 {
		goto ab
	}
	dj = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if dj == 0 {
		goto ac
	}
	a8 = y + 4
	if a8 != 2 {
		y = a8
		z = z + 16
		goto ah
	}
	goto i
ae:
	dk = m.G5
	if I != dk {
		d = I
		goto an
	}
	bc = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[118])))
	aC = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[119])))
	dm = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dl, aC, dm)
	a = m.M
	if J == 0 {
		goto ao
	}
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		aD = J
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bd + 1
	aD = J
y:
	ds = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < bg {
		goto z
	}
	dt = m.G5
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = bh
	if bh != 0 {
		goto z
	}
	du = m.G5
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
z:
	d = aD
an:
	l = 0
ap:
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bi + 1
aq:
	bj = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[118])))
	aE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[120])))
	dw = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dv, aE, dw)
	a = m.M
	if K == 0 {
		goto ar
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		i = K
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bk + 1
	i = K
A:
	bn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dA = m.G27
	dB = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[121])))
	if bn != dA {
		goto as
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aF&1 == 0 {
		goto at
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		C = A
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo + 1
	C = A
B:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto C
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	c = m.Env.PyObject_VectorcallMethod(m, dM, b+80, int32(-2147483646), int32(0))
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bv {
		goto D
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bw
	if bw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto E
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	if c != 0 {
		goto au
	}
	e = l
	f = 234
	g = d
a:
	cP = m.G1
	Fn10062(m, cP+19956, f, cP+1036)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = 0
	aV = e
	aW = eq
	aX = g
av:
	if 1073741823 < aW {
		goto F
	}
	cQ = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if aV == 0 {
		q = aU
		x = aX
		goto j
	}
	al = aU
	am = aV
	an = aX
aw:
	cR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cR {
		q = al
		x = an
		goto j
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cS
	if cS != 0 {
		q = al
		x = an
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	q = al
	x = an
	goto j
G:
	e = 0
	f = 232
	g = cO
	goto a
ao:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto ax
	}
	dn = m.G20
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.G5
	dq = m.Env.PyErr_GivenExceptionMatches(m, be, do)
	a = m.M
	if dq == 0 {
		cO = dp
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	dr = m.G5
	bf = Fn10065(m, aC)
	a = m.M
	if bf == 0 {
		cO = dr
		goto G
	}
	aD = bf
	goto y
n:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	e = aS
	f = aT
	g = d
	goto a
c:
	cM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cM {
		e = v
		f = w
		g = d
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	if cN != 0 {
		e = v
		f = w
		g = d
		goto a
	}
	aR = u
	aS = v
	aT = w
	goto n
d:
	if p == 0 {
		goto o
	}
	cK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cK {
		goto o
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cL
	if cL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if F == 0 {
		e = G
		f = H
		g = d
		goto a
	}
	u = F
	v = G
	w = H
	goto c
H:
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	F = cF
	G = cH
	p = cI
	H = cJ
	goto d
I:
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	if cB <= 1073741823 {
		goto ay
	}
	F = 0
	G = l
	p = ak
	H = 234
	goto d
J:
	ak = 0
	goto I
p:
	cz = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cz {
		F = W
		G = c
		p = Y
		H = Z
		goto d
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cA
	if cA == 0 {
		cF = W
		cG = X
		cH = c
		cI = Y
		cJ = Z
		goto H
	}
	F = W
	G = c
	p = Y
	H = Z
	goto d
K:
	W = cw
	X = D
	Y = cx
	Z = cy
	goto p
L:
	cv = 0
	cw = cv
	cx = cv
	cy = 235
	goto K
q:
	cf = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = el
	em = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	en = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	R = Fn10166(m, b+80, 3, en+22, cg<<25>>31+int32(uint32(cg)>>2)&7)
	a = m.M
	if R != 0 {
		goto az
	}
	W = 0
	X = j
	Y = n
	Z = 241
	goto p
k:
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if cd <= 1073741823 {
		goto aA
	}
	al = h
	am = c
	an = d
	goto aw
M:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto k
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto k
aB:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[125])))
	j = Fn10043(m, d8)
	a = m.M
	if j != 0 {
		goto aC
	}
	e = c
	f = 241
	g = d
	goto a
ar:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aD
	}
	dx = m.G20
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bl, dy)
	a = m.M
	if dz == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bm = Fn10065(m, aE)
	a = m.M
	if bm == 0 {
		goto J
	}
	i = bm
	goto A
e:
	if B == 0 {
		ak = i
		goto I
	}
	C = B
	goto B
aE:
	br = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bp != 0 {
		goto aF
	}
	bs = br
aG:
	dK = m.Env.PyLong_FromLong(m, bs+1)
	a = m.M
	B = dK
	goto e
as:
	dH = m.G25
	if bn != dH {
		goto aH
	}
	ex = *(*float64)(unsafe.Add(a, uint32(i)+8))
	dI = m.Env.PyFloat_FromDouble(m, base.F64_add(ex, float64(1)))
	a = m.M
	B = dI
	goto e
at:
	bp = aF & 2
	bq = int32(uint32(aF) >> 3)
	if bq == 1 {
		goto aE
	}
	if bq != 2 {
		goto aI
	}
	ev = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	ew = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	c4 = ev<<30 | ew
	if bp != 0 {
		goto aJ
	}
	c5 = c4
aK:
	dC = m.Env.PyLong_FromLongLong(m, c5+1)
	a = m.M
	B = dC
	goto e
aI:
	dD = m.G27
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+48))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, i, A)
	a = m.M
	B = dG
	goto e
aJ:
	c5 = 0 - c4
	goto aK
aH:
	dJ = m.Env.PyNumber_Add(m, i, A)
	a = m.M
	B = dJ
	goto e
aF:
	bs = 0 - br
	goto aG
au:
	if l == 0 {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	bB = 235
	bC = m.Env.PyObject_Size(m, c)
	a = m.M
	if bC == -1 {
		e = c
		f = bB
		g = d
		goto a
	}
	D = m.Env.PyLong_FromSsize_t(m, bC)
	a = m.M
	if D == 0 {
		e = c
		f = bB
		g = d
		goto a
	}
	bD = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[118])))
	aG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[120])))
	dO = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dN, aG, dO)
	a = m.M
	if L == 0 {
		goto aL
	}
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bE {
		r = L
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bE + 1
	r = L
N:
	bH = 0
	bI = Fn10184(m, D, r)
	a = m.M
	if bH <= bI {
		goto aM
	}
	cw = r
	cx = bH
	cy = 235
	goto K
aL:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aN
	}
	dP = m.G20
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bF, dQ)
	a = m.M
	if dR == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bG = Fn10065(m, aG)
	a = m.M
	if bG == 0 {
		goto L
	}
	r = bG
	goto N
aM:
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bJ {
		goto O
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bK
	if bK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bL {
		goto P
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bM
	if bM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	if bI == 0 {
		goto aO
	}
	aH = 236
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[126])))
	o = Fn10043(m, dT)
	a = m.M
	if o == 0 {
		e = c
		f = aH
		g = d
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dV = m.G32
	if dU == dV {
		goto aP
	}
	P = 0
	s = o
	ae = -2147483647
	af = b + 84
s:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dX
	Q = Fn10046(m, s, af, ae, 0)
	a = m.M
	Fn10029(m, P)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	if Q == 0 {
		e = c
		f = aH
		g = d
		goto a
	}
	aK = 0
	Fn10099(m, Q, aK, aK, aK)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bT {
		e = c
		f = aH
		g = d
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU
	bV = 236
	if bU == 0 {
		aR = Q
		aS = c
		aT = bV
		goto n
	}
	e = c
	f = bV
	g = d
	goto a
aO:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
aQ:
	aL = 237
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[128])))
	bX = Fn10185(m, c, dZ)
	a = m.M
	if 0 <= bX {
		goto aR
	}
	u = c
	v = c
	w = aL
	goto c
aP:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	O = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bN + 1
aS:
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bO + 1
aT:
	aI = 2
	aJ = b + 80
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		P = O
		s = N
		ae = aI
		af = aJ
		goto s
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		P = O
		s = N
		ae = aI
		af = aJ
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	P = O
	s = N
	ae = aI
	af = aJ
	goto s
aR:
	if bX != 0 {
		goto M
	}
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[129])))
	bY = Fn10185(m, c, d1)
	a = m.M
	if !(0 <= bY) {
		u = c
		v = c
		w = aL
		goto c
	}
	if bY != 0 {
		goto M
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[130])))
	bZ = Fn10185(m, c, d3)
	a = m.M
	if !(0 <= bZ) {
		u = c
		v = c
		w = aL
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto R
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if bZ != 0 {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if b2 <= ag {
		goto S
	}
	if ag <= b2>>1 {
		goto S
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
aU:
	b4 = ag + 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b4
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(d4+ag<<2))) = c
	aM = b4
aV:
	b5 = 240
	if aM == -1 {
		e = c
		f = b5
		g = d
		goto a
	}
	E = m.Env.PyLong_FromSsize_t(m, aM)
	a = m.M
	if E == 0 {
		e = c
		f = b5
		g = d
		goto a
	}
	b6 = Fn10184(m, E, d)
	a = m.M
	if 0 <= b6 {
		goto aW
	}
	u = E
	v = c
	w = 240
	goto c
S:
	d5 = m.Env.PyList_Append(m, h, c)
	a = m.M
	if d5 == -1 {
		e = c
		f = 239
		g = d
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = d6
	goto aV
aW:
	b7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	if b6 == 0 {
		l = c
		goto ap
	}
	goto aB
aC:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d9 = m.G33
	if aN != d9 {
		goto aX
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		n = d
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b9 + 1
	n = d
	goto q
aX:
	ea = m.G27
	if aN != ea {
		goto aY
	}
	eb = m.G27
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+44))
	ed = m.T0[ec].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ah = ed
U:
	if ah != 0 {
		n = ah
		goto q
	}
	ca = 0
	W = ca
	X = j
	Y = ca
	Z = 241
	goto p
aY:
	ee = m.G25
	if aN == ee {
		ef = m.G25
		eg = *(*int32)(unsafe.Add(a, uint32(ef)+44))
		eh = m.T0[eg].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		ah = eh
		goto U
	}
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[131])))
	ek = m.Env.PyObject_Format(m, d, ej)
	a = m.M
	ah = ek
	goto U
aA:
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	aU = h
	aV = c
	aW = ce
	aX = d
	goto av
az:
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto V
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	eo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ep = m.G32
	if eo == ep {
		goto aZ
	}
	ai = -2147483647
	t = j
	U = 0
	aj = b + 76
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	V = Fn10046(m, t, aj, ai, 0)
	a = m.M
	Fn10029(m, U)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cn {
		goto W
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = co
	if co != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		goto X
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cq
	if cq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	cr = 241
	if V == 0 {
		e = c
		f = cr
		g = d
		goto a
	}
	aQ = 0
	Fn10099(m, V, aQ, aQ, aQ)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cs {
		e = c
		f = cr
		g = d
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ct
	cu = 241
	if ct == 0 {
		aR = V
		aS = c
		aT = cu
		goto n
	}
	e = c
	f = cu
	g = d
	goto a
aZ:
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cj {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cj + 1
a0:
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ck + 1
a1:
	aO = 2
	aP = b + 72
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		ai = aO
		t = S
		U = T
		aj = aP
		goto t
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		ai = aO
		t = S
		U = T
		aj = aP
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ai = aO
	t = S
	U = T
	aj = aP
	goto t
ay:
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cC
	cD = 234
	cE = 0
	if cC != 0 {
		F = cE
		G = l
		p = ak
		H = cD
		goto d
	}
	cF = cE
	cG = k
	cH = l
	cI = ak
	cJ = cD
	goto H
}
func Fn10229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, c8, c, c9, aD, aE, a3, aF, da, db, s, an, dc, dd, de, ao int32
	var a4, p, df, a5, dg, a6, dh, ap, di, dj, dk, a7, a8, dl, aq, aG int32
	var dm, a9, dn, aH, do, R, ba, bb, dp, dq, dr, ds, dt, bc, aI, du int32
	var bd, dv, be, dw, d, dx, aJ, bf, dy, dz, bg, e, q, dA, bh, dB int32
	var bi, dC, dD, k, bj, bk, bl, dE, aK, dF, S, bm, bn, dG, dH, dI int32
	var bo, j, bp, dJ, dK, B, aL, bq, br, bs, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, bt, bu, dT, C, D, bv, bw, dU, dV, b, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, t, bH, dW, aM, dX, T, bI, bJ, dY, dZ int32
	var d0, bK, u, bL, bM, bN, bO, bP, bQ, aN, d1, d2, r, d3, d4, U int32
	var V, bR, bS, aO, aP, bT, bU, v, W, ar, as, d5, d6, X, bV, bW int32
	var aQ, bX, bY, bZ, d7, d8, d9, ea, b0, b1, b2, b3, aR, eb, ec, b4 int32
	var b5, ed, ee, b6, b7, ef, eg, b8, b9, ca, cb, eh, ei, E, aS, cc int32
	var cd, ce, ej, ek, el, em, en, eo, ep, eq, cf, cg, ch, ci, cj, ck int32
	var cl, er, F, l, cm, cn, co, es, et, n, aT, eu, cp, ev, ew, ex int32
	var ey, ez, eA, eB, eC, eD, eE, eF, at, cq, o, cr, eG, eH, eI, cs int32
	var Y, ct, cu, eJ, eK, Z, aa, cv, cw, aU, aV, cx, cy, w, ab, au int32
	var av, ac, cz, cA, cB, cC, cD, aW, cE, cF, cG, cH, G, ad, ae, af int32
	var ag, cI, cJ, aX, cK, cL, aw, ax, ay, az, aA, aB, cM, cN, ah, ai int32
	var aj, ak, al, H, I, J, K, L, cO, cP, x, y, z, A, cQ, cR int32
	var aY, aZ, a0, a1, cS, cT, f, g, h, i, cU, N, O, P, Q, cV int32
	var cW, cX, cY, cZ, c0, aC, c1, c2, c3, am int32
	var eL, eM, eN, c4, c5, eO, eP, c6, c7 int64
	var eQ, eR float64
	_, _ = de, dk
	a2 = 0
	c8 = m.G0
	c = c8 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a2
	c9 = m.G1
	eL = *(*int64)(unsafe.Add(a, uint32(c9)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eL
	if l3 == a2 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto b
	}
	if aD == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 42220
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap + 107542
	di = m.G16
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, ap+106922, c)
	a = m.M
b:
	c3 = m.G1
	Fn10062(m, c3+42195, 577, c3+1036)
	a = m.M
	am = 0
f:
	m.G0 = c + 80
	return am
v:
	if aq != 0 {
		goto aa
	}
	aG = 0
	f = aG
	g = aG
	h = aG
	i = 580
a:
	cU = m.G1
	Fn10062(m, cU+42195, i, cU+1036)
	a = m.M
	N = f
	O = g
	P = h
	Q = 0
w:
	if P == 0 {
		goto k
	}
	cV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cV {
		goto k
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cW
	if cW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	if O == 0 {
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cX {
		goto l
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cY
	if cY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	if N == 0 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cZ {
		goto m
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c0
	if c0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aC == 0 {
		am = Q
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c1 {
		am = Q
		goto f
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c2
	if c2 != 0 {
		am = Q
		goto f
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	am = Q
	goto f
ab:
	dl = m.Env.PyObject_GetAttr(m, p, a5)
	a = m.M
	aq = dl
	goto v
ac:
	if s == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
n:
	df = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[133])))
	dg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if a6 == 0 {
		goto ab
	}
	dh = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, p, a5)
	a = m.M
	aq = dh
	goto v
t:
	if l2 != 1 {
		goto Z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a4 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a4 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ao
	p = ao
	goto n
u:
	aF = 0
	da = m.G1
	db = Fn10163(m, l3, l1+l2<<2, c+64, aF, c+52, l2, aD, da+42220, aF)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if db < aF {
		goto ac
	}
	if l2 != 0 {
		p = s
		goto n
	}
	if s != 0 {
		p = s
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = an + 42220
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = an + 107542
	dc = m.G16
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, an+106922, c+32)
	a = m.M
	goto b
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a3 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a3 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aE
	goto u
aa:
	dm = m.G5
	if aq != dm {
		d = aq
		goto af
	}
	a9 = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[118])))
	aH = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[119])))
	do = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dn, aH, do)
	a = m.M
	if R == 0 {
		goto ag
	}
	ba = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ba {
		aI = R
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ba + 1
	aI = R
x:
	du = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bd {
		goto y
	}
	dv = m.G5
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = be
	if be != 0 {
		goto y
	}
	dw = m.G5
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
y:
	d = aI
af:
	dx = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[134])))
	bf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bf {
		bg = aJ
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bf + 1
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[134])))
	bg = dz
ah:
	e = bg
	q = 0
ai:
	dA = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[135])))
	dB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bi == 0 {
		goto aj
	}
	dC = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, p, bh)
	a = m.M
	k = dC
ak:
	bj = 585
	if k != 0 {
		goto al
	}
	f = q
	g = e
	h = d
	i = bj
	goto a
z:
	cT = 0
	f = cT
	g = cT
	h = cS
	i = 582
	goto a
ag:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto am
	}
	dp = m.G20
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.G5
	ds = m.Env.PyErr_GivenExceptionMatches(m, bb, dq)
	a = m.M
	if ds == 0 {
		cS = dr
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	dt = m.G5
	bc = Fn10065(m, aH)
	a = m.M
	if bc == 0 {
		cS = dt
		goto z
	}
	aI = bc
	goto x
o:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	f = aZ
	g = a0
	h = d
	i = a1
	goto a
g:
	if x == 0 {
		f = y
		g = z
		h = d
		i = A
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cQ {
		f = y
		g = z
		h = d
		i = A
		goto a
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cR
	if cR != 0 {
		f = y
		g = z
		h = d
		i = A
		goto a
	}
	aY = x
	aZ = y
	a0 = z
	a1 = A
	goto o
h:
	cO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cO {
		x = H
		y = J
		z = K
		A = L
		goto g
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cP
	if cP != 0 {
		x = H
		y = J
		z = K
		A = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	x = H
	y = J
	z = K
	A = L
	goto g
i:
	if ai == 0 {
		x = ah
		y = aj
		z = ak
		A = al
		goto g
	}
	H = ah
	I = ai
	J = aj
	K = ak
	L = al
	goto h
A:
	cM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cM {
		ah = aw
		ai = ax
		aj = ay
		ak = az
		al = aA
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cN
	if cN != 0 {
		ah = aw
		ai = ax
		aj = ay
		ak = az
		al = aA
		goto i
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ah = aw
	ai = ax
	aj = ay
	ak = az
	al = aA
	goto i
B:
	aw = cK
	ax = k
	ay = q
	az = e
	aA = cL
	aB = k
	goto A
C:
	cK = 0
	cL = 585
	goto B
j:
	cI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cI {
		goto D
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cJ
	if cJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	aX = 0
	if ag == aX {
		ah = aX
		ai = ad
		aj = b
		ak = ae
		al = af
		goto i
	}
	aw = aX
	ax = ad
	ay = b
	az = ae
	aA = af
	aB = ag
	goto A
E:
	cH = 0
	G = t
	ad = cH
	ae = e
	af = 586
	ag = cH
	goto j
an:
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[125])))
	n = Fn10043(m, et)
	a = m.M
	if n != 0 {
		goto ao
	}
	f = b
	g = l
	h = d
	i = 600
	goto a
aj:
	dD = m.Env.PyObject_GetAttr(m, p, bh)
	a = m.M
	k = dD
	goto ak
al:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bk + 1
ap:
	bl = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[118])))
	aK = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[120])))
	dF = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aK, dF)
	a = m.M
	if S == 0 {
		goto aq
	}
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bm {
		j = S
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bm + 1
	j = S
F:
	bp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dJ = m.G27
	dK = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[121])))
	if bp != dJ {
		goto ar
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aL&1 == 0 {
		goto as
	}
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bq {
		D = B
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bq + 1
	D = B
G:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		goto H
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = D
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = k
	b = m.Env.PyObject_VectorcallMethod(m, dV, c+64, int32(-2147483646), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto I
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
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
	if b != 0 {
		goto at
	}
	f = q
	g = e
	h = d
	i = bj
	goto a
aq:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto au
	}
	dG = m.G20
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bn, dH)
	a = m.M
	if dI == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	bo = Fn10065(m, aK)
	a = m.M
	if bo == 0 {
		goto C
	}
	j = bo
	goto F
c:
	if C != 0 {
		D = C
		goto G
	}
	cK = j
	cL = 585
	goto B
av:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if br != 0 {
		goto aw
	}
	bu = bt
ax:
	dT = m.Env.PyLong_FromLong(m, bu+1)
	a = m.M
	C = dT
	goto c
ar:
	dQ = m.G25
	if bp != dQ {
		goto ay
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(j)+8))
	dR = m.Env.PyFloat_FromDouble(m, base.F64_add(eQ, float64(1)))
	a = m.M
	C = dR
	goto c
as:
	br = aL & 2
	bs = int32(uint32(aL) >> 3)
	if bs == 1 {
		goto av
	}
	if bs != 2 {
		goto az
	}
	eM = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	eN = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	c4 = eM<<30 | eN
	if br != 0 {
		goto aA
	}
	c5 = c4
aB:
	dL = m.Env.PyLong_FromLongLong(m, c5+1)
	a = m.M
	C = dL
	goto c
az:
	dM = m.G27
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+48))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, j, B)
	a = m.M
	C = dP
	goto c
aA:
	c5 = 0 - c4
	goto aB
ay:
	dS = m.Env.PyNumber_Add(m, j, B)
	a = m.M
	C = dS
	goto c
aw:
	bu = 0 - bt
	goto ax
at:
	if q == 0 {
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		goto p
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	bF = 586
	bG = m.Env.PyObject_Size(m, b)
	a = m.M
	if bG == -1 {
		f = b
		g = e
		h = d
		i = bF
		goto a
	}
	t = m.Env.PyLong_FromSsize_t(m, bG)
	a = m.M
	if t == 0 {
		f = b
		g = e
		h = d
		i = bF
		goto a
	}
	bH = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[118])))
	aM = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[120])))
	dX = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dW, aM, dX)
	a = m.M
	if T == 0 {
		goto aC
	}
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bI {
		u = T
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bI + 1
	u = T
L:
	bL = 0
	bM = Fn10184(m, t, u)
	a = m.M
	if bL <= bM {
		goto aD
	}
	G = t
	ad = u
	ae = e
	af = 586
	ag = bL
	goto j
aC:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto aE
	}
	dY = m.G20
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, bJ, dZ)
	a = m.M
	if d0 == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bK = Fn10065(m, aM)
	a = m.M
	if bK == 0 {
		goto E
	}
	u = bK
	goto L
aD:
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		goto M
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bO
	if bO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
N:
	if bM == 0 {
		goto aF
	}
	aN = 587
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[126])))
	r = Fn10043(m, d2)
	a = m.M
	if r == 0 {
		f = b
		g = e
		h = d
		i = aN
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d4 = m.G32
	if d3 == d4 {
		goto aG
	}
	v = r
	W = 0
	ar = -2147483647
	as = c + 68
q:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = W
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d6
	X = Fn10046(m, v, as, ar, 0)
	a = m.M
	Fn10029(m, W)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	if X == 0 {
		f = b
		g = e
		h = d
		i = aN
		goto a
	}
	aQ = 0
	Fn10099(m, X, aQ, aQ, aQ)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bX {
		f = b
		g = e
		h = d
		i = aN
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	bZ = 587
	if bY != 0 {
		f = b
		g = e
		h = d
		i = bZ
		goto a
	}
	aY = X
	aZ = b
	a0 = e
	a1 = bZ
	goto o
aF:
	d7 = m.G26
	if b == d7 {
		goto P
	}
	d8 = m.G14
	if b == d8 {
		goto P
	}
	d9 = m.G5
	if b != d9 {
		goto aH
	}
P:
	ea = m.G26
	b1 = base.B2i32(b == ea)
aI:
	if b1 == 0 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b2 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b2 + 1
aJ:
	b3 = 0
	aR = 592
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[128])))
	b4 = Fn10185(m, b, ec)
	a = m.M
	if b3 <= b4 {
		goto aK
	}
	H = b3
	I = b
	J = b
	K = e
	L = aR
	goto h
aG:
	U = *(*int32)(unsafe.Add(a, uint32(r)+8))
	V = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bR {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bR + 1
aL:
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bS {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bS + 1
aM:
	aO = 2
	aP = c + 64
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bT {
		v = U
		W = V
		ar = aO
		as = aP
		goto q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bU
	if bU != 0 {
		v = U
		W = V
		ar = aO
		as = aP
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	v = U
	W = V
	ar = aO
	as = aP
	goto q
aH:
	b0 = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= b0 {
		b1 = b0
		goto aI
	}
	f = b
	g = e
	h = d
	i = 588
	goto a
r:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto Q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	if cn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	co = Fn10184(m, l, d)
	a = m.M
	if 0 <= co {
		goto aN
	}
	f = b
	g = l
	h = d
	i = 599
	goto a
e:
	if F != 0 {
		l = F
		goto r
	}
	f = b
	g = e
	h = d
	i = 598
	goto a
aO:
	ck = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cd != 0 {
		goto aP
	}
	cl = ck
aQ:
	er = m.Env.PyLong_FromLong(m, cl+1)
	a = m.M
	F = er
	goto e
d:
	ch = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ci {
		N = b
		O = e
		P = d
		Q = ch
		goto w
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = ci + 1
	N = b
	O = e
	P = d
	Q = cj
	goto w
aK:
	if b4 != 0 {
		goto R
	}
	b5 = 0
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[129])))
	b6 = Fn10185(m, b, ee)
	a = m.M
	if b5 <= b6 {
		goto aR
	}
	H = b5
	I = b
	J = b
	K = e
	L = aR
	goto h
R:
	cf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cf {
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cg
	if cg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto d
aR:
	if b6 != 0 {
		goto R
	}
	b7 = 0
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[130])))
	b8 = Fn10185(m, b, eg)
	a = m.M
	if !(b7 <= b8) {
		H = b7
		I = b
		J = b
		K = e
		L = aR
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b9 {
		goto S
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ca
	if ca != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
S:
	if b8 != 0 {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eh = m.G27
	ei = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[121])))
	if cb != eh {
		goto aS
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aS&1 == 0 {
		goto aT
	}
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cc {
		l = E
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cc + 1
	l = E
	goto r
aS:
	eo = m.G25
	if cb != eo {
		goto aU
	}
	eR = *(*float64)(unsafe.Add(a, uint32(e)+8))
	ep = m.Env.PyFloat_FromDouble(m, base.F64_add(eR, float64(1)))
	a = m.M
	F = ep
	goto e
aT:
	cd = aS & 2
	ce = int32(uint32(aS) >> 3)
	if ce == 1 {
		goto aO
	}
	if ce != 2 {
		goto aV
	}
	eO = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	eP = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	c6 = eO<<30 | eP
	if cd != 0 {
		goto aW
	}
	c7 = c6
aX:
	ej = m.Env.PyLong_FromLongLong(m, c7+1)
	a = m.M
	F = ej
	goto e
aV:
	ek = m.G27
	el = *(*int32)(unsafe.Add(a, uint32(ek)+48))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.T0[em].(func(*base.Module, int32, int32) int32)(m, e, E)
	a = m.M
	F = en
	goto e
aW:
	c7 = 0 - c6
	goto aX
aU:
	eq = m.Env.PyNumber_InPlaceAdd(m, e, E)
	a = m.M
	F = eq
	goto e
aP:
	cl = 0 - ck
	goto aQ
aN:
	if co == 0 {
		e = l
		q = b
		goto ai
	}
	goto an
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eu = m.G33
	if aT != eu {
		goto aY
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cp {
		o = d
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cp + 1
	o = d
T:
	cr = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eH
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = o
	eI = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Y = Fn10166(m, c+64, 3, eI+23, cs<<25>>31+int32(uint32(cs)>>2)&7)
	a = m.M
	if Y != 0 {
		goto aZ
	}
	G = n
	ad = 0
	ae = l
	af = 600
	ag = o
	goto j
aY:
	ev = m.G27
	if aT != ev {
		goto a0
	}
	ew = m.G27
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+44))
	ey = m.T0[ex].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	at = ey
U:
	if at != 0 {
		o = at
		goto T
	}
	cq = 0
	G = n
	ad = cq
	ae = l
	af = 600
	ag = cq
	goto j
a0:
	ez = m.G25
	if aT == ez {
		eA = m.G25
		eB = *(*int32)(unsafe.Add(a, uint32(eA)+44))
		eC = m.T0[eB].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		at = eC
		goto U
	}
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[131])))
	eF = m.Env.PyObject_Format(m, d, eE)
	a = m.M
	at = eF
	goto U
aZ:
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	eJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eK = m.G32
	if eJ == eK {
		goto a1
	}
	w = n
	ab = 0
	au = -2147483647
	av = c + 60
s:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Y
	ac = Fn10046(m, w, av, au, 0)
	a = m.M
	Fn10029(m, ab)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cz {
		goto W
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cA
	if cA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
W:
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cB {
		goto X
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cC
	if cC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	cD = 600
	if ac != 0 {
		goto a2
	}
	f = b
	g = l
	h = d
	i = cD
	goto a
a1:
	Z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cv + 1
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw + 1
a4:
	aU = 2
	aV = c + 56
	cx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cx {
		w = Z
		ab = aa
		au = aU
		av = aV
		goto s
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cy
	if cy != 0 {
		w = Z
		ab = aa
		au = aU
		av = aV
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	w = Z
	ab = aa
	au = aU
	av = aV
	goto s
a2:
	aW = 0
	Fn10099(m, ac, aW, aW, aW)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if !(cE <= 1073741823) {
		f = b
		g = l
		h = d
		i = cD
		goto a
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cF
	cG = 600
	if cF == 0 {
		aY = ac
		aZ = b
		a0 = l
		a1 = cG
		goto o
	}
	f = b
	g = l
	h = d
	i = cG
	goto a
}
func Fn12198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cu, b, aG, cv, P, aH, aa, aI, ab, aJ, cw, cx, ac, aK, ad, aL int32
	var Q, cy, cz, cA, cB, cC, aM, ae, af, aN, cD, aO, aP, ag, p, q int32
	var cE, cF, cG, cH, aQ, cI, c, cJ, cK, cL, aR, aS, aT, cM, cN, R int32
	var cO, cP, w, ah, aU, aV, aW, aX, cQ, cR, j, aY, aZ, a0, cS, cT int32
	var cU, cV, a1, a2, a3, a4, a5, a6, cW, cX, k, a7, a8, cY, cZ, c0 int32
	var c1, a9, ba, bb, bc, bd, c2, ai, be, c3, c4, l, c5, bf, c6, c7 int32
	var c8, c9, r, aj, da, db, x, bg, bh, ak, bi, bj, bk, bl, dc, al int32
	var bm, dd, de, n, df, bn, dg, dh, di, dj, s, am, dk, dl, y, bo int32
	var bp, an, bq, br, bs, dm, bt, dn, do, dp, dq, z, ao, bu, bv, dr int32
	var bw, ds, dt, du, dv, dw, bx, dx, by, dy, A, dz, bz, bA, d, dA int32
	var bB, ap, dB, dC, dD, dE, B, aq, bC, bD, dF, bE, dG, dH, dI, dJ int32
	var dK, bF, dL, bG, dM, C, dN, bH, D, bI, bJ, dO, ar, bK, dP, dQ int32
	var o, dR, bL, dS, dT, dU, dV, t, as, dW, dX, E, bM, bN, at, bO int32
	var bP, bQ, au, av, aw, bR, dY, bS, dZ, d0, ax, d1, d2, bT, d3, bU int32
	var d4, d5, d6, d7, e, d8, d9, u, ea, F, ay, bV, az, bW, bX, bY int32
	var bZ, G, b0, aA, aB, aC, eb, ec, aD, b1, ed, b2, ee, ef, H, b3 int32
	var S, b4, I, eg, eh, J, ei, ej, K, b5, b6, aE, b7, b8, v, b9 int32
	var ek, ca, cb, aF, T, cc, f, g, cd, L, ce, cf, U, cg, ch, ci int32
	var cj, i, ck, h, V, cl, cm, W, cn, co, N, X, el, em, en, Y int32
	var cp, cq, Z, cr, cs, ct, O int32
	var eo int64
	_, _ = cA, en
	cu = m.G0
	b = cu - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aG = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	eo = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eo
	if l3 == 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
		goto s
	}
	aH = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto t
	case 2:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 12614
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 29282
	cy = m.G16
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, Q+106922, b)
	a = m.M
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cr {
		goto p
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cs
	if cs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
p:
	ct = m.G1
	Fn11831(m, ct+12596, 1205, ct+1278)
	a = m.M
	O = 0
h:
	m.G0 = b + 80
	return O
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cp {
		goto g
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cq
	if cq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 12614
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 29282
	el = m.G16
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, X+106922, b+32)
	a = m.M
	goto f
V:
	N = p + 2
	goto d
W:
	N = p + 3
	goto d
i:
	cI = m.G26
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cI == c {
		goto u
	}
	cJ = m.G14
	if c == cJ {
		goto u
	}
	cK = m.G5
	if c != cK {
		goto X
	}
u:
	cL = m.G26
	aS = base.B2i32(c == cL)
Y:
	if aS != 0 {
		goto Z
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	R = 1220
	cO = m.G34
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	w = Fn11824(m, cP, b+68, -2147483647)
	a = m.M
	if w == aT {
		i = R
		goto b
	}
	ah = 0
	Fn11865(m, w, ah, ah, ah)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		i = R
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		i = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	i = R
b:
	ck = m.G1
	Fn11831(m, ck+12596, i, ck+1278)
	a = m.M
	h = 0
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		O = h
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cn {
		O = h
		goto h
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = co
	if co != 0 {
		O = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	O = h
	goto h
v:
	aM = (2 - l2) & 3
	if aM == 0 {
		ag = l2
		goto aa
	}
	ae = l2
	af = b + 56 + l2<<2
	aN = aM
ab:
	cD = *(*int32)(unsafe.Add(a, uint32(af)))
	if cD == 0 {
		N = ae
		goto d
	}
	aO = ae + 1
	aP = aN + -1
	if aP != 0 {
		ae = aO
		af = af + 4
		aN = aP
		goto ab
	}
	ag = aO
aa:
	if uint32(l2+1) < 3 {
		goto i
	}
	p = ag
	q = b + 56 + ag<<2
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(q)))
	if cE == 0 {
		N = p
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cF != 0 {
		goto ad
	}
	N = p + 1
	goto d
S:
	cB = m.G1
	cC = Fn12017(m, l3, aH, b+64, b+56, l2, P, cB+12614)
	a = m.M
	if cC < 0 {
		goto f
	}
	goto v
s:
	if l2 != 2 {
		goto U
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aK + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aL {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aL + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	goto i
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	cw = m.G1
	cx = Fn12017(m, l3, aH, b+64, b+56, l2, P, cw+12614)
	a = m.M
	if cx < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto v
T:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aI {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto t
ad:
	cG = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cG == 0 {
		goto V
	}
	cH = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cH == 0 {
		goto W
	}
	aQ = p + 4
	if aQ != 2 {
		p = aQ
		q = q + 16
		goto ac
	}
	goto i
X:
	aR = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aR {
		aS = aR
		goto Y
	}
	i = 1219
	goto b
Z:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
ai:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, cR, b+64, int32(-2147483647), aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	a0 = 1222
	if j == 0 {
		i = a0
		goto b
	}
	cS = m.G26
	if j == cS {
		goto x
	}
	cT = m.G14
	if j == cT {
		goto x
	}
	cU = m.G5
	if j != cU {
		goto aj
	}
x:
	cV = m.G26
	a2 = base.B2i32(j == cV)
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if a2 == 0 {
		goto al
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 1
am:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, cX, b+64, int32(-2147483647), a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if k == 0 {
		i = a0
		goto b
	}
	cY = m.G26
	if k == cY {
		goto A
	}
	cZ = m.G14
	if k == cZ {
		goto A
	}
	c0 = m.G5
	if k != c0 {
		goto an
	}
A:
	c1 = m.G26
	bb = base.B2i32(k == c1)
ao:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if bb != 0 {
		goto ap
	}
al:
	c2 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[143])))
	be = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < be {
		l = ai
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = be + 1
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[143])))
	l = c4
aq:
	c5 = m.G5
	if l == c5 {
		goto ar
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(bf)+84))
	c7 = m.G33
	if bf == c7 {
		goto C
	}
	if c6&268435456 == 0 {
		goto C
	}
ar:
	c8 = m.Env.PyNumber_Remainder(m, l, c)
	a = m.M
	r = c8
as:
	aj = 1224
	if r == 0 {
		f = l
		g = aj
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	da = m.G34
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	x = Fn11824(m, db, b+68, -2147483647)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if x == 0 {
		f = l
		g = aj
		goto a
	}
	ak = 0
	Fn11865(m, x, ak, ak, ak)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		f = l
		g = aj
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	bk = 1224
	if bj != 0 {
		f = l
		g = bk
		goto a
	}
	au = l
	av = bk
	aw = x
E:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	f = au
	g = av
a:
	cd = m.G1
	Fn11831(m, cd+12596, g, cd+1278)
	a = m.M
	L = 0
	if f == L {
		h = L
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		h = L
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		h = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = L
	goto c
F:
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		goto G
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ci
	if ci != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	cj = m.G1
	Fn11831(m, cj+12596, cg, cj+1278)
	a = m.M
	h = 0
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bR = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dY
	bS = b + 68
	dZ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[145])))
	d0 = m.G27
	ax = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	if dZ != ax {
		goto at
	}
	bT = 24
au:
	d3 = m.G27
	bU = *(*int32)(unsafe.Add(a, uint32(d3+bT)))
	if bU == 0 {
		goto H
	}
	d4 = m.G27
	d5 = m.T0[bU].(func(*base.Module, int32, int32, int32, int32) int32)(m, d4, bS, -2147483646, 0)
	a = m.M
	e = d5
av:
	if e != 0 {
		goto aw
	}
	i = 1236
	goto b
ap:
	bl = m.Env.PyObject_Size(m, c)
	a = m.M
	if bl != -1 {
		goto ax
	}
	i = 1227
	goto b
I:
	U = ba
	cg = 1222
	goto F
aj:
	a1 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if a1 < 0 {
		ba = j
		goto I
	}
	a2 = a1
	goto ak
an:
	a9 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= a9 {
		bb = a9
		goto ao
	}
	ba = k
	goto I
C:
	c9 = m.Env.PyUnicode_Format(m, l, c)
	a = m.M
	r = c9
	goto as
ax:
	if bl < 4 {
		goto ay
	}
	dc = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[146])))
	bm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bm {
		n = al
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bm + 1
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[146])))
	n = de
az:
	df = m.G5
	if n == df {
		goto aA
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(bn)+84))
	dh = m.G33
	if bn == dh {
		goto J
	}
	if dg&268435456 == 0 {
		goto J
	}
aA:
	di = m.Env.PyNumber_Remainder(m, n, c)
	a = m.M
	s = di
aB:
	am = 1229
	if s == 0 {
		f = n
		g = am
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	dk = m.G34
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	y = Fn11824(m, dl, b+68, -2147483647)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	if y == 0 {
		f = n
		g = am
		goto a
	}
	an = 0
	Fn11865(m, y, an, an, an)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bq {
		f = n
		g = am
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = br
	bs = 1229
	if br == 0 {
		au = n
		av = bs
		aw = y
		goto E
	}
	f = n
	g = bs
	goto a
ay:
	dm = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[147])))
	if c == bt {
		goto j
	}
	dn = m.G5
	if c == dn {
		goto k
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = m.G33
	if do != dp {
		goto aC
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dq != 1 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = z & 32
	bu = int32(uint32(z)>>2) & 7
	if bu == 1 {
		goto aD
	}
	if bu != 2 {
		goto aE
	}
	if ao == 0 {
		goto aF
	}
	if z&64 != 0 {
		goto aG
	}
	bv = 28
aH:
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(c+bv))))
	A = dr
l:
	if A != 48 {
		goto k
	}
	goto j
J:
	dj = m.Env.PyUnicode_Format(m, n, c)
	a = m.M
	s = dj
	goto aB
k:
	bA = 0
	d = Fn12113(m, c, bA, bA)
	a = m.M
	if d != 0 {
		goto aI
	}
	i = 1232
	goto b
aC:
	dz = m.Env.PyObject_RichCompare(m, c, bt, int32(3))
	a = m.M
	bz = Fn12046(m, dz)
	a = m.M
	if 0 <= bz {
		goto aJ
	}
	i = 1232
	goto b
aE:
	if ao == 0 {
		goto aK
	}
	if z&64 != 0 {
		goto aL
	}
	bx = 28
aM:
	by = c + bx
aN:
	dy = *(*int32)(unsafe.Add(a, uint32(by)))
	A = dy
	goto l
aF:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(dv))))
	A = dw
	goto l
aD:
	if ao == 0 {
		goto aO
	}
	if z&64 != 0 {
		goto aP
	}
	bw = 28
aQ:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(c+bw))))
	A = ds
	goto l
aG:
	bv = 20
	goto aH
aO:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	A = du
	goto l
aP:
	bw = 20
	goto aQ
aK:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	by = dx
	goto aN
aL:
	bx = 20
	goto aM
aJ:
	if bz == 0 {
		goto j
	}
	goto k
aI:
	dA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[147])))
	if d == bB {
		goto L
	}
	ap = 0
	dB = m.G5
	if d == dB {
		D = ap
		goto m
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dD = m.G33
	if dC != dD {
		goto aR
	}
	dE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dE != 1 {
		D = ap
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = B & 32
	bC = int32(uint32(B)>>2) & 7
	if bC == 1 {
		goto aS
	}
	if bC != 2 {
		goto aT
	}
	if aq == 0 {
		goto aU
	}
	if B&64 != 0 {
		goto aV
	}
	bD = 28
aW:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(d+bD))))
	C = dF
n:
	if C == 48 {
		goto L
	}
	D = ap
m:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if D == 0 {
		goto j
	}
	dO = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[148])))
	bK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bK {
		o = ar
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bK + 1
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[148])))
	o = dQ
aX:
	dR = m.G5
	if o == dR {
		goto aY
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(bL)+84))
	dT = m.G33
	if bL == dT {
		goto N
	}
	if dS&268435456 == 0 {
		goto N
	}
aY:
	dU = m.Env.PyNumber_Remainder(m, o, c)
	a = m.M
	t = dU
aZ:
	as = 1234
	if t == 0 {
		f = o
		g = as
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	dW = m.G34
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	E = Fn11824(m, dX, b+68, -2147483647)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	if E == 0 {
		f = o
		g = as
		goto a
	}
	at = 0
	Fn11865(m, E, at, at, at)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		f = o
		g = as
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bP
	bQ = 1234
	if bP != 0 {
		f = o
		g = bQ
		goto a
	}
	au = o
	av = bQ
	aw = E
	goto E
L:
	D = 1
	goto m
aR:
	dN = m.Env.PyObject_RichCompare(m, d, bB, int32(2))
	a = m.M
	bH = Fn12046(m, dN)
	a = m.M
	if 0 <= bH {
		D = bH
		goto m
	}
	U = d
	cg = 1232
	goto F
aT:
	if aq == 0 {
		goto a0
	}
	if B&64 != 0 {
		goto a1
	}
	bF = 28
a2:
	bG = d + bF
a3:
	dM = *(*int32)(unsafe.Add(a, uint32(bG)))
	C = dM
	goto n
aU:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(dJ))))
	C = dK
	goto n
aS:
	if aq == 0 {
		goto a4
	}
	if B&64 != 0 {
		goto a5
	}
	bE = 28
a6:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(d+bE))))
	C = dG
	goto n
aV:
	bD = 20
	goto aW
a4:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	C = dI
	goto n
a5:
	bE = 20
	goto a6
a0:
	dL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bG = dL
	goto a3
a1:
	bF = 20
	goto a2
N:
	dV = m.Env.PyUnicode_Format(m, o, c)
	a = m.M
	t = dV
	goto aZ
H:
	d6 = m.G27
	d7 = m.Env.PyObject_VectorcallDict(m, d6, bS, int32(-2147483646), int32(0))
	a = m.M
	e = d7
	goto av
at:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+85)))
	if d1&8 == 0 {
		goto H
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	bT = d2
	goto au
aw:
	d8 = m.G5
	d9 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[149])))
	if e == d8 {
		goto P
	}
	ea = m.G5
	if u == ea {
		goto P
	}
	if e == u {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if F != ay {
		goto a7
	}
	G = int32(uint32(F) >> 3)
a8:
	if G == 0 {
		goto o
	}
	if G == 1 {
		goto a9
	}
	b0 = G<<2 + 8
	aA = e + b0
	aB = G
	aC = u + b0
ba:
	eb = *(*int32)(unsafe.Add(a, uint32(aA)))
	ec = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = eb - ec
	if uint32(aB) < 2 {
		H = aD
		goto Q
	}
	b1 = -4
	if aD == 0 {
		aA = aA + b1
		aB = aB + -1
		aC = aC + b1
		goto ba
	}
	H = aD
Q:
	if H == 0 {
		goto o
	}
	if F&2 != 0 {
		goto bb
	}
	b3 = H
bc:
	S = b3
r:
	b4 = base.B2i32(0 < S)
bd:
	if b4 == 0 {
		goto o
	}
	I = 1238
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[150])))
	J = m.Env.PyUnicode_Format(m, eh, e)
	a = m.M
	if J == 0 {
		v = I
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	ei = m.G34
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	K = Fn11824(m, ej, b+68, -2147483647)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto R
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
R:
	if K == 0 {
		v = I
		goto e
	}
	aE = 0
	Fn11865(m, K, aE, aE, aE)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b7 {
		v = I
		goto e
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b8
	if b8 != 0 {
		v = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	v = I
e:
	b9 = m.G1
	Fn11831(m, b9+12596, v, b9+1278)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = ek
	T = 0
be:
	if 1073741823 < aF {
		h = T
		goto c
	}
	cc = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		h = T
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = T
	goto c
o:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if ca <= 1073741823 {
		goto bf
	}
	h = e
	goto c
a9:
	ee = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(u)+12))
	H = ee - ef
	goto Q
P:
	ed = m.Env.PyObject_RichCompare(m, e, u, int32(4))
	a = m.M
	b2 = Fn12046(m, ed)
	a = m.M
	if b2 < 0 {
		v = 1237
		goto e
	}
	b4 = b2
	goto bd
a7:
	bV = 3
	az = F & bV
	bW = ay & bV
	if !(uint32(az) <= uint32(bW)) {
		S = -1
		goto r
	}
	if !(uint32(bW) <= uint32(az)) {
		S = 1
		goto r
	}
	bX = 3
	bY = int32(uint32(F) >> (uint(bX) % 32))
	bZ = (bY - int32(uint32(ay)>>(uint(bX)%32))) * (1 - az)
	if bZ != 0 {
		S = bZ
		goto r
	}
	G = bY
	goto a8
bb:
	b3 = 0 - H
	goto bc
bf:
	cb = ca + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	aF = cb
	T = e
	goto be
}
func Fn12241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b7, b, b8, aa, ab, av, b9, ca, n, O, cb, cc, cd, P, aw int32
	var g, ax, ay, ce, cf, c, az, aA, Q, cg, ch, ci, aB, aC, aD, cj int32
	var ck, aE, aF, R, aG, cl, ac, S, aH, cm, aI, ad, aJ, aK, v, cn int32
	var co, cp, cq, aL, aM, cr, cs, ct, T, aN, U, aO, ae, aP, aQ, af int32
	var aR, aS, w, x, y, aT, aU, e, aV, aW, cu, cv, V, j, aX, cw int32
	var s, cx, z, cy, cz, aY, aZ, a0, a1, a2, a3, f, d, h, cA, cB int32
	var cC, cD, a4, a5, cE, a6, cF, a7, cG, a8, cH, cI, cJ, cK, cL, cM int32
	var a9, ba, cN, cO, bb, bc, cP, ag, cQ, A, bd, be, cR, cS, cT, bf int32
	var i, cU, ah, cV, bg, cW, cX, cY, cZ, t, bh, c0, c1, ai, aj, bi int32
	var bj, bk, bl, u, B, bm, bn, C, bo, bp, bq, br, bs, bt, ak, bu int32
	var bv, k, W, D, E, bw, bx, by, al, am, X, bz, bA, c2, c3, c4 int32
	var c5, c6, F, bB, bC, bD, bE, bF, an, ao, ap, bG, o, bH, bI, bJ int32
	var Y, bK, bL, bM, bN, bO, aq, ar, G, as, H, bP, bQ, bR, bS, bT int32
	var bU, at, I, J, K, L, bV, bW, p, q, r, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, l, Z, b5, b6, N int32
	var c7 int64
	_, _, _, _, _ = cd, ci, cq, ct, c6
	au = 0
	b7 = m.G0
	b = b7 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	b8 = m.G1
	c7 = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c7
	if l3 == au {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto a
	}
	if aa == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 76903
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q + 107542
	cg = m.G16
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, Q+106922, b+48)
	a = m.M
a:
	b3 = m.G1
	Fn11831(m, b3+76885, 1895, b3+1278)
	a = m.M
	N = 0
c:
	m.G0 = b + 112
	return N
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z == 0 {
		N = l
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		N = l
		goto c
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b6
	if b6 != 0 {
		N = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	N = l
	goto c
d:
	b4 = m.G1
	Fn11831(m, b4+76885, 1908, b4+1278)
	a = m.M
	l = 0
	goto b
R:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = m.G13
	if aD == cj {
		goto S
	}
	ck = m.G11
	if aD != ck {
		goto T
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aE != 3 {
		v = aE
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aG {
		ac = aF
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aG + 1
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = cl
U:
	S = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aH {
		aI = ac
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aH + 1
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = cm
V:
	ad = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aJ <= 1073741823 {
		aQ = S
		af = ad
		aR = R
		aS = aJ
		goto t
	}
	w = S
	x = ad
	y = R
u:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		f = w
		d = x
		h = y
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU == 0 {
		a0 = w
		a1 = c
		a2 = x
		a3 = y
		goto v
	}
	f = w
	d = x
	h = y
e:
	cA = m.G26
	if f == cA {
		goto w
	}
	cB = m.G14
	if f == cB {
		goto w
	}
	cC = m.G5
	if f != cC {
		goto W
	}
w:
	cD = m.G26
	a5 = base.B2i32(f == cD)
X:
	if a5 != 0 {
		goto Y
	}
	cE = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < a6 {
		goto Z
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = a6 + 1
Z:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	cG = m.G5
	if 1073741823 < a7 {
		k = cG
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	cH = m.G5
	if a8 != 0 {
		k = cH
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cI = m.G5
	k = cI
h:
	W = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if W != 0 {
		goto aa
	}
	D = k
	E = 1913
f:
	bw = m.G1
	Fn11831(m, bw+76885, E, bw+1278)
	a = m.M
	I = f
	J = D
	K = 0
	L = h
x:
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bV {
		p = I
		q = J
		r = K
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bW
	if bW != 0 {
		p = I
		q = J
		r = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	p = I
	q = J
	r = K
i:
	if p == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if q == 0 {
		l = r
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		l = r
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		l = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = r
	goto b
ab:
	if n == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
k:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
ac:
	ay = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	c = m.Env.PyObject_VectorcallMethod(m, cf, b+104, int32(-2147483646), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if c != 0 {
		goto R
	}
	goto d
q:
	if l2 != 1 {
		goto Q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	g = P
	goto k
r:
	b9 = m.G1
	ca = Fn12017(m, l3, l1+l2<<2, b+104, b+100, l2, aa, b9+76903)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ca < 0 {
		goto ab
	}
	if l2 != 0 {
		g = n
		goto k
	}
	if n != 0 {
		g = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O + 76903
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O + 107542
	cb = m.G16
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, O+106922, b+80)
	a = m.M
	goto a
P:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	goto r
g:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
z:
	if H == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	if G == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	bU = m.G1
	Fn11831(m, bU+76885, bP, bU+1278)
	a = m.M
	at = 0
	if as == at {
		p = aq
		q = ar
		r = at
		goto i
	}
	I = aq
	J = ar
	K = at
	L = as
	goto x
A:
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bN {
		goto B
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bO
	if bO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
B:
	aq = bM
	ar = bI
	G = bH
	as = bJ
	H = bK
	bP = bL
	goto z
C:
	bG = 1908
	o = 0
	if ao == o {
		aq = o
		ar = o
		G = an
		as = o
		H = ap
		bP = bG
		goto z
	}
	bH = an
	bI = o
	bJ = o
	Y = ao
	bK = ap
	bL = bG
	bM = o
	goto A
D:
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto E
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	an = bD
	ao = bC
	ap = bB
	goto C
n:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto F
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	c2 = Fn12092(m)
	a = m.M
	if c2 != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	c3 = m.G1
	c4 = m.G34
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, c3+55781, b+32)
	a = m.M
af:
	F = 0
	if j == F {
		an = F
		ao = X
		ap = F
		goto C
	}
	bB = F
	bC = X
	bD = F
	goto D
v:
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	f = a0
	d = a2
	h = a3
	goto e
T:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto G
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(cv)+112))
	j = m.T0[V].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j != 0 {
		goto ag
	}
	aX = 0
	al = cu + 29282
	am = aX
	X = aX
	goto n
t:
	*(*int32)(unsafe.Add(a, uint32(af))) = aS + 1
	w = aQ
	x = af
	y = aR
	goto u
ah:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aN + 1
ai:
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aO {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aO + 1
aj:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741824 <= aP {
		w = U
		x = ae
		y = T
		goto u
	}
	aQ = U
	af = ae
	aR = T
	aS = aP
	goto t
s:
	if v < 4 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	cn = m.G1
	co = m.G34
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, cn+107006, b)
	a = m.M
	goto g
S:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aK == 3 {
		goto ah
	}
	v = aK
	goto s
ak:
	if v < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	aL = m.G1
	if v == 1 {
		goto al
	}
	aM = 29282
am:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + aM
	cr = m.G34
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, aL+55781, b+16)
	a = m.M
	goto g
al:
	aM = 107542
	goto am
ag:
	cw = m.G1
	s = m.T0[V].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if s == 0 {
		al = cw + 107542
		am = 1
		X = 0
		goto n
	}
	cx = m.G1
	z = m.T0[V].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if z == 0 {
		al = cx + 29282
		am = 2
		X = s
		goto n
	}
	cy = m.T0[V].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cz = Fn12093(m, cy, 3)
	a = m.M
	if !(0 <= cz) {
		bB = z
		bC = s
		bD = e
		goto D
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		f = s
		d = z
		h = j
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		f = s
		d = z
		h = j
		goto e
	}
	a0 = s
	a1 = e
	a2 = z
	a3 = j
	goto v
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bx + 1
an:
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = h
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = by + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = k
	I = f
	J = k
	K = W
	L = h
	goto x
W:
	a4 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= a4 {
		a5 = a4
		goto X
	}
	D = d
	E = 1909
	goto f
Y:
	cJ = m.G26
	if d == cJ {
		goto H
	}
	cK = m.G14
	if d == cK {
		goto H
	}
	cL = m.G5
	if d != cL {
		goto ap
	}
H:
	cM = m.G26
	ba = base.B2i32(d == cM)
aq:
	if ba == 0 {
		goto ar
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[152])))
	bb = m.Env.PySequence_Contains(m, d, cO)
	a = m.M
	if bb < 0 {
		goto I
	}
	if bb != 1 {
		k = d
		goto h
	}
ar:
	bc = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[154])))
	ag = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[155])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ag, cQ)
	a = m.M
	if A == 0 {
		goto as
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		i = A
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bd + 1
	i = A
J:
	cU = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[156])))
	cV = m.G5
	if ah == cV {
		goto at
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(bg)+84))
	cX = m.G33
	if bg == cX {
		goto K
	}
	if cW&268435456 == 0 {
		goto K
	}
at:
	cY = m.Env.PyNumber_Remainder(m, ah, g)
	a = m.M
	t = cY
au:
	if t != 0 {
		goto av
	}
	bh = 0
	bH = bh
	bI = d
	bJ = h
	Y = i
	bK = bh
	bL = 1912
	bM = f
	goto A
I:
	D = d
	E = 1911
	goto f
ap:
	a9 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if a9 < 0 {
		goto I
	}
	ba = a9
	goto aq
L:
	D = d
	E = 1912
	goto f
as:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto aw
	}
	cR = m.G20
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, be, cS)
	a = m.M
	if cT == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	bf = Fn11838(m, ag)
	a = m.M
	if bf == 0 {
		goto L
	}
	i = bf
	goto J
K:
	cZ = m.Env.PyUnicode_Format(m, ah, g)
	a = m.M
	t = cZ
	goto au
av:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c1 = m.G32
	if c0 == c1 {
		goto ax
	}
	u = 0
	B = i
	bm = b + 108
	bn = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	C = Fn11824(m, B, bm, bn)
	a = m.M
	if u == 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bp
	if bp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto M
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		goto N
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bt
	if bt != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	if C == 0 {
		goto p
	}
	ak = 0
	Fn11865(m, C, ak, ak, ak)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto p
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	D = d
	E = 1912
	goto f
ax:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bi {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bi + 1
az:
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bj {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bj + 1
aA:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto O
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	u = aj
	B = ai
	bm = b + 104
	bn = 2
	goto ay
}
