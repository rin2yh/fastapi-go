//go:build !arm64 && !amd64

package p68

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p67"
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 24532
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
	bx = o + 29262
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bx
	dK = m.G16
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, o+106450, b)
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
	Fn277(m, bO+24528, 908, bO+2009)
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
	Fn277(m, cE+24528, Z, cE+2009)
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
	cZ = Fn411(m, l3, l1+l2<<2, b+64, ap, b+112, l2, al, cY+24532, ap)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 24532
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 107070
	di = m.G16
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, C+106450, b+32)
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
	bx = o + 107070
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
	Fn277(m, cA+24528, 922, cA+2009)
	a = m.M
	s = j
	t = 0
	goto g
h:
	cz = m.G1
	Fn277(m, cz+24528, Y, cz+2009)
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
func Fn3774(m *base.Module) int32 {
	a := m.M
	var aL, b, P, d, r, aM, aN, aO, aP, aQ, aR, aS, aT, Q, y, aU int32
	var aV, aW, aX, aY, aZ, a0, R, F, a1, a2, a3, a4, S, A, a5, a6 int32
	var a7, a8, a9, ba, T, s, bb, bc, bd, be, bf, bg, bh, bi, U, G int32
	var bj, bk, bl, bm, V, H, bn, bo, bp, bq, W, I, br, bs, bt, bu int32
	var X, J, bv, bw, bx, by, Y, K, bz, bA, bB, bC, Z, c, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, aa, q, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, ab, D, cu, cv, cw, cx, cy, ac, t, cz, ad int32
	var ae, af, ag, cA, cB, cC, ah, e, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, ai, u, c7, c8, c9, da, db, dc, dd, de int32
	var aj, v, df, dg, dh, di, dj, dk, dl, dm, ak, f, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, dL, dM, al, dN, dO, dP, am, w, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, an, x, dY, dZ, d0, d1, ao, d2, d3, d4, ap, p int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var aq, g, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, ar, h, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, as, i, fd, fe, ff, fg int32
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, fB, fC, fD, at, j, fE, fF, fG, fH, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, au, k, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge int32
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv int32
	var gw, av, l, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, aw, n int32
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int32
	var he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, ax, o, hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH int32
	var hI, hJ, hK, hL, hM, hN, hO, hP, ay, z, hQ, hR, hS, az, hT, hU int32
	var hV, aA, E, hW, hX, hY, hZ, h0, aB, B, h1, h2, aC, h3, h4, h5 int32
	var aD, C, h6, h7, aE, h8, h9, ia, aF, aG, aH, N, aI, O, aJ, aK int32
	var L int32
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir int64
	var is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int64
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS int64
	aL = m.G0
	b = aL - 432
	m.G0 = b
	P = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		L = P
		goto b
	}
	r = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aQ
	ib = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ib
	aR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[20])))
	aS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[21])))
	aT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22])))
	Q = Fn3812(m, b+264, b+272, aR, aS, aT, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[23]))) = Q
	if Q == 0 {
		goto a
	}
	y = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aX
	ic = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ic
	aY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[20])))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[27])))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
	R = Fn3812(m, b+256, b+272, aY, aZ, a0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[29]))) = R
	if R == 0 {
		goto a
	}
	F = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a1
	id = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = id
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[31])))
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[32])))
	S = Fn3812(m, b+248, b+272, a2, a3, a4, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[33]))) = S
	if S == 0 {
		goto a
	}
	A = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a7
	ie = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ie
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[20])))
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[35])))
	ba = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[36])))
	T = Fn3812(m, b+240, b+272, a8, a9, ba, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[37]))) = T
	if T == 0 {
		goto a
	}
	s = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bf
	ig = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ig
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[20])))
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[44])))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[45])))
	U = Fn3812(m, b+232, b+272, bg, bh, bi, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[46]))) = U
	if U == 0 {
		goto a
	}
	G = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bj
	ih = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ih
	bk = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[20])))
	bl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[49])))
	bm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[50])))
	V = Fn3812(m, b+224, b+272, bk, bl, bm, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[51]))) = V
	if V == 0 {
		goto a
	}
	H = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bn
	ii = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ii
	bo = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[20])))
	bp = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[49])))
	bq = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[53])))
	W = Fn3812(m, b+216, b+272, bo, bp, bq, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[54]))) = W
	if W == 0 {
		goto a
	}
	I = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = br
	ij = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ij
	bs = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[20])))
	bt = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[49])))
	bu = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[56])))
	X = Fn3812(m, b+208, b+272, bs, bt, bu, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[57]))) = X
	if X == 0 {
		goto a
	}
	J = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bv
	ik = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ik
	bw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[20])))
	bx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[49])))
	by = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[59])))
	Y = Fn3812(m, b+200, b+272, bw, bx, by, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[60]))) = Y
	if Y == 0 {
		goto a
	}
	K = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bz
	il = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = il
	bA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[20])))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[49])))
	bC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[62])))
	Z = Fn3812(m, b+192, b+272, bA, bB, bC, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[63]))) = Z
	if Z == 0 {
		goto a
	}
	c = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bT
	im = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = base.I64_rotl(im, int64(32))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = b0
	in = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = in
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	io = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = io
	aa = Fn3812(m, b+184, b+272, cf, ce, cd, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))) = aa
	if aa == 0 {
		goto a
	}
	q = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cq
	ip = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ip
	cr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[20])))
	cs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[110])))
	ct = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[111])))
	ab = Fn3812(m, b+176, b+272, cr, cs, ct, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[112]))) = ab
	if ab == 0 {
		goto a
	}
	D = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cv
	iq = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iq
	cw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[20])))
	cx = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[21])))
	cy = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[115])))
	ac = Fn3812(m, b+168, b+272, cw, cx, cy, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[116]))) = ac
	if ac == 0 {
		goto a
	}
	t = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cz
	ad = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ag
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[20])))
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[117])))
	cC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[118])))
	ir = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ir
	ah = Fn3812(m, b+160, b+272, cA, cB, cC, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[120]))) = ah
	if ah == 0 {
		goto a
	}
	e = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	is = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = is
	ai = Fn3812(m, b+152, b+272, c6, c5, c4, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141]))) = ai
	if ai == 0 {
		goto a
	}
	u = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = da
	db = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = db
	it = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = it
	dc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[20])))
	dd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[144])))
	de = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[145])))
	aj = Fn3812(m, b+144, b+272, dc, dd, de, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[146]))) = aj
	if aj == 0 {
		goto a
	}
	v = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dj
	iu = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iu
	dk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[20])))
	dl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[151])))
	dm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[152])))
	ak = Fn3812(m, b+136, b+272, dk, dl, dm, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[153]))) = ak
	if ak == 0 {
		goto a
	}
	f = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dM
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = al
	dN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	dO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	dP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	iv = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iv
	am = Fn3812(m, b+128, b+272, dN, dO, dP, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157]))) = am
	if am == 0 {
		goto a
	}
	w = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dU
	iw = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iw
	dV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[20])))
	dW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[159])))
	dX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[160])))
	an = Fn3812(m, b+120, b+272, dV, dW, dX, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[161]))) = an
	if an == 0 {
		goto a
	}
	x = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d1
	ao = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ao
	ix = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ix
	d2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[20])))
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[163])))
	d4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[164])))
	ap = Fn3812(m, b+112, b+272, d2, d3, d4, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[165]))) = ap
	if ap == 0 {
		goto a
	}
	p = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eh
	iy = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iy
	ei = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[20])))
	ej = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[169])))
	ek = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[170])))
	aq = Fn3812(m, b+104, b+272, ei, ej, ek, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[171]))) = aq
	if aq == 0 {
		goto a
	}
	g = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = el
	em = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = em
	en = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = er
	es = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = es
	et = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eA
	iz = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iz
	eB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	eK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	eL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	iA = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iA
	ar = Fn3812(m, b+96, b+272, eL, eK, eJ, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175]))) = ar
	if ar == 0 {
		goto a
	}
	h = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e1
	iB = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iB
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	fb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	fc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	iC = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iC
	as = Fn3812(m, b+88, b+272, fc, fb, fa, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179]))) = as
	if as == 0 {
		goto a
	}
	i = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fs
	iD = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iD
	ft = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[180])))
	fC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[181])))
	fD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	iE = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iE
	at = Fn3812(m, b+80, b+272, fD, fC, fB, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[183]))) = at
	if at == 0 {
		goto a
	}
	j = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fT
	iF = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iF
	fU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	f3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	f4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	iG = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iG
	au = Fn3812(m, b+72, b+272, f4, f3, f2, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187]))) = au
	if au == 0 {
		goto a
	}
	k = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gk
	iH = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iH
	gl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[188])))
	gv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189])))
	gw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	iI = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iI
	av = Fn3812(m, b+64, b+272, gw, gv, gu, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[191]))) = av
	if av == 0 {
		goto a
	}
	l = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gM
	iJ = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iJ
	gN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[192])))
	gW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[193])))
	gX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20])))
	iK = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iK
	aw = Fn3812(m, b+56, b+272, gX, gW, gV, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[195]))) = aw
	if aw == 0 {
		goto a
	}
	n = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hd
	iL = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iL
	he = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[196])))
	hn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[197])))
	ho = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[20])))
	iM = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iM
	ax = Fn3812(m, b+48, b+272, ho, hn, hm, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[199]))) = ax
	if ax == 0 {
		goto a
	}
	o = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hE
	iN = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iN
	hF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[200])))
	hO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[201])))
	hP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20])))
	iO = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iO
	ay = Fn3812(m, b+40, b+272, hP, hO, hN, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[203]))) = ay
	if ay == 0 {
		goto a
	}
	z = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hS
	az = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = az
	iP = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iP
	hT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20])))
	hU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[205])))
	hV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[206])))
	aA = Fn3812(m, b+32, b+272, hT, hU, hV, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[207]))) = aA
	if aA == 0 {
		goto a
	}
	E = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hX
	iQ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iQ
	hY = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[20])))
	hZ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[210])))
	h0 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[211])))
	aB = Fn3812(m, b+24, b+272, hY, hZ, h0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[212]))) = aB
	if aB == 0 {
		goto a
	}
	B = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h2
	aC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aC
	iR = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iR
	h3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[20])))
	h4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[78])))
	h5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[215])))
	aD = Fn3812(m, b+16, b+272, h3, h4, h5, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[216]))) = aD
	if aD == 0 {
		goto a
	}
	C = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h7
	aE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aE
	iS = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iS
	h8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20])))
	h9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[219])))
	ia = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[220])))
	aF = Fn3812(m, b+8, b+272, h8, h9, ia, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[221]))) = aF
	if aF == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		L = 0
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	N = 0
	if aH == N {
		aK = N
		goto c
	}
	L = N
b:
	m.G0 = b + 432
	return L
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	L = aK
	goto b
a:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		L = P
		goto b
	}
	O = -1
	aJ = aI + O
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		L = O
		goto b
	}
	aK = O
	goto c
}
func Fn8374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, eZ, b, c, e0, e1, bj, e2, e3, e4, e5, aT, u, e6, bk, Q int32
	var bl, ac, bm, e7, bn, aU, aV, e8, j, bo, e9, fa, fb, bp, h, bq int32
	var fc, fd, fe, C, br, ff, fg, fh, fi, fj, fk, bs, bt, fl, fm, ad int32
	var fn, bu, fo, bv, fp, fq, D, fr, fs, ft, bw, bx, fu, fv, ae, fw int32
	var by, fx, bz, fy, fz, E, fA, fB, bA, fC, fD, K, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, aW, bL, bM, af, bN, bO, bP, fE, fF, R int32
	var bQ, bR, ag, bS, bT, ah, bU, bV, aX, fG, fH, fI, fJ, bW, bX, bY int32
	var bZ, b0, ai, b1, b2, b3, b4, fK, aj, F, v, fL, b5, fM, fN, fO int32
	var fP, fQ, aY, b6, b7, aZ, fR, b8, a0, b9, fS, fT, a1, ca, a2, cb int32
	var fU, fV, G, cc, a3, fW, fX, k, cd, ce, ak, fY, fZ, f0, f1, cf int32
	var cg, ch, ci, cj, f2, f3, H, ck, al, f4, f5, l, cl, cm, f6, f7 int32
	var f8, f9, cn, co, cp, cq, cr, ga, cs, gb, a4, gc, ct, gd, ge, d int32
	var am, a5, gf, cu, cv, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var an, gs, ao, a6, cw, i, I, a7, gt, cx, gu, gv, gw, gx, gy, gz int32
	var gA, gB, gC, gD, gE, gF, S, w, gG, gH, cy, gI, gJ, a8, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, ap, cJ, cK, a9, cL, cM, cN, aq int32
	var cO, cP, cQ, ar, cR, cS, cT, as, cU, cV, cW, at, gK, cX, au, av int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, gL, gM, gN, gO, c6, c7, n, J int32
	var o, L, aw, c8, c9, da, db, dc, p, ba, gP, dd, de, bb, df, T int32
	var dg, bc, dh, U, V, di, bd, dj, dk, dl, dm, ax, dn, do, dp, dq int32
	var dr, ds, N, ay, az, gQ, gR, aA, dt, du, dv, dw, dx, dy, be, W int32
	var x, dz, aB, gS, aC, aD, dA, dB, dC, dD, dE, dF, e, aE, aF, dG int32
	var dH, dI, aG, dJ, dK, dL, aH, dM, dN, dO, q, bf, gT, dP, dQ, dR int32
	var bg, dS, X, dT, bh, dU, r, bi, s, gU, gV, y, dV, dW, gW, gX int32
	var Y, dX, dY, dZ, d0, gY, gZ, z, d1, d2, g0, g1, Z, d3, d4, d5 int32
	var d6, d7, aI, d8, d9, ea, eb, ec, ed, ee, O, aJ, aK, g2, g3, aL int32
	var ef, eg, eh, ei, ej, ek, el, em, g4, g5, g6, g7, P, en, aM, eo int32
	var ep, eq, er, es, et, aN, eu, ev, aO, ew, ex, aP, ey, ez, eA, g8 int32
	var A, eB, g9, ha, hb, eC, eD, hc, hd, aa, eE, eF, eG, eH, he, B int32
	var eI, hf, hg, hh, eJ, eK, hi, hj, ab, eL, eM, eN, eO, eP, eQ, hk int32
	var f, g, aQ, eR, eS, aR, eT, eU, aS, eV, eW, hl, eX, hm, eY int32
	_, _, _, _, _, _, _, _ = fb, fJ, gO, gR, g3, g7, hb, hh
	t = 0
	eZ = m.G0
	b = eZ - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch e0 {
	case 0:
		goto aM
	case 1:
		goto aN
	default:
		eY = t
	}
aO:
	m.G0 = b + 160
	return eY
aa:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+156))
	eY = hm
	goto aO
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8171(m, l0)
	a = m.M
	goto aa
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aQ == 0 {
		goto j
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eR {
		goto j
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eS
	if eS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
j:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aR == 0 {
		goto k
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eT {
		goto k
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eU
	if eU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
k:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aS == 0 {
		goto l
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eV {
		goto l
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eW
	if eW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
l:
	hl = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if hl == 0 {
		goto g
	}
	eX = m.G1
	Fn8354(m)
	a = m.M
	Fn8160(m, eX+50396, g, eX+1010)
	a = m.M
	goto g
c:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(g8)+24))
	if A != 0 {
		goto aP
	}
	eB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eB + 4489
	g9 = m.G17
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, eB+67446, b+32)
	a = m.M
	f = l1
	g = 217
	goto a
ab:
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	goto c
d:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ai == b0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
m:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	fK = m.G20
	aj = 212
	if b4 == b3 {
		W = l1
		x = aj
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	v = *(*int32)(unsafe.Add(a, uint32(fK)))
	if F == v {
		goto n
	}
	fL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(fL)+84))
	if b5&67108864 == 0 {
		goto aQ
	}
	fM = Fn8338(m, F, v)
	a = m.M
	a1 = fM
ac:
	if a1 == 0 {
		W = l1
		x = aj
		goto h
	}
n:
	ca = m.G1
	Fn8160(m, ca+50364, 212, ca+1010)
	a = m.M
	Fn8339(m, l1, b+140, b+132, b+136)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cb = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cb {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cb + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a2
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(fV)+16))
	if G != 0 {
		goto aS
	}
	c5 = fU + 4667
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c5
	gL = m.G1
	gM = m.G17
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_Format(m, gN, gL+67446, b+16)
	a = m.M
	c6 = 214
	c7 = 0
aU:
	n = 0
	J = c6
	o = c7
e:
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	if o == aw {
		goto o
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c8 {
		goto o
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c9
	if c9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if n == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < da {
		goto p
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = db
	if db != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	dc = *(*int32)(unsafe.Add(a, uint32(L)+92))
	p = *(*int32)(unsafe.Add(a, uint32(dc)))
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(dc))) = ba
	if p == ba {
		goto aV
	}
	gP = m.G5
	if p != gP {
		goto aW
	}
aV:
	if p == 0 {
		goto q
	}
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dd {
		goto q
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = de
	if de != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	dh = 0
	U = dh
	V = dh
	di = ba
aX:
	Fn8339(m, L, b+128, b+124, b+120)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dj {
		goto ad
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dk
	if dk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ad:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(L)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = di
	if ax == dl {
		goto r
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dn {
		goto r
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = do
	if do != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
r:
	if V == 0 {
		goto s
	}
	dp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dp {
		goto s
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dq
	if dq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	if U == 0 {
		goto t
	}
	dr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dr {
		goto t
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ds
	if ds != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+128))
	az = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if az == 0 {
		goto ae
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if gQ == N {
		goto ae
	}
	gR = m.Env.PyException_SetTraceback(m, az, N)
	a = m.M
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(L)+88))
	*(*int32)(unsafe.Add(a, uint32(L)+88)) = az
	if aA == 0 {
		goto u
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dt {
		goto u
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = du
	if du != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
u:
	if ay == 0 {
		goto v
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dv {
		goto v
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dw
	if dw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
v:
	if N == 0 {
		goto w
	}
	dx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dx {
		goto w
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dy
	if dy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	W = L
	x = J
h:
	dz = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(dz)))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(dz))) = gS
	aC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aB == 0 {
		goto x
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dA {
		goto x
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dB
	if dB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
x:
	if aD == 0 {
		goto y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dC {
		goto y
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dD
	if dD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
y:
	if aC == 0 {
		goto z
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dE {
		goto z
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dF
	if dF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
z:
	e = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aF == aE {
		goto A
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dG {
		goto A
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dH
	if dH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
A:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dI
	aG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aG == dI {
		goto B
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dJ {
		goto B
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dK
	if dK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
B:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dL
	aH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aH == dL {
		goto C
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dM {
		goto C
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dN
	if dN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
C:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+92))
	q = *(*int32)(unsafe.Add(a, uint32(dO)))
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(dO))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	if q == bf {
		goto aY
	}
	gT = m.G5
	if q != gT {
		goto aZ
	}
aY:
	dP = 0
	if q == dP {
		goto D
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dQ {
		goto D
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dR
	if dR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	dU = 0
	r = dU
	bi = dP
	s = dU
a0:
	Fn8339(m, e, b+144, b+148, b+152)
	a = m.M
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(gV)+24))
	if y != 0 {
		goto a1
	}
	el = gU + 4489
	em = 217
a2:
	*(*int32)(unsafe.Add(a, uint32(b))) = el
	g4 = m.G1
	g5 = m.G17
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, g4+67446, b)
	a = m.M
	P = em
af:
	en = *(*int32)(unsafe.Add(a, uint32(e)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(en))) = bi
	if aM == 0 {
		goto E
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eo {
		goto E
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ep
	if ep != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
E:
	if s == 0 {
		goto F
	}
	eq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eq {
		goto F
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = er
	if er != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	if r == 0 {
		goto G
	}
	es = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < es {
		goto G
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = et
	if et != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aN == 0 {
		goto H
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eu {
		goto H
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ev
	if ev != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aO == 0 {
		goto I
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ew {
		goto I
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ex
	if ex != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
I:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aP == 0 {
		f = e
		g = P
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ey {
		f = e
		g = P
		goto a
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ez
	if ez != 0 {
		f = e
		g = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	f = e
	g = P
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bW {
		goto ag
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	if bX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	if h == 0 {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	fG = m.G1
	fH = m.G17
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, fG+67446, b+80)
	a = m.M
	goto b
ah:
	if R == 0 {
		goto K
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bQ {
		goto K
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bR
	if bR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
K:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ag == 0 {
		goto L
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bS {
		goto L
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bT
	if bT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
L:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ah == 0 {
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bU {
		goto c
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bV
	if bV != 0 {
		goto c
	}
	eA = ah
	goto ab
M:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto d
aN:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fE
	if l2 != 0 {
		R = bP
		goto ah
	}
	goto M
aM:
	e1 = m.G5
	if l2 == e1 {
		goto a3
	}
	bj = 209
	if l2 == 0 {
		f = l1
		g = bj
		goto a
	}
	e2 = m.G1
	e3 = m.G16
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	m.Env.PyErr_SetString(m, e4, e2+68036)
	a = m.M
	f = l1
	g = bj
	goto a
a3:
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aT = e5
a4:
	u = *(*int32)(unsafe.Add(a, uint32(aT)))
	if u == 0 {
		goto a5
	}
	e6 = m.G5
	if u != e6 {
		goto a6
	}
a5:
	bk = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if bk != 0 {
		aT = bk
		goto a4
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Q
	bn = Q
	aU = Q
	aV = Q
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(e8)+28))
	if j != 0 {
		goto a8
	}
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo + 59187
	e9 = m.G17
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_Format(m, fa, bo+67446, b+64)
	a = m.M
	goto M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bl {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bl + 1
a9:
	ac = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ac
	bm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bm {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bm + 1
ba:
	e7 = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	bn = u
	aU = ac
	aV = e7
	goto a7
a8:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bp + 1
bb:
	h = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	if h == 0 {
		goto b
	}
	bq = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[222])))
	fd = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[223])))
	fe = m.Env.PyDict_SetItem(m, h, fc, fd)
	a = m.M
	if fe < 0 {
		goto b
	}
	C = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	if C == 0 {
		goto b
	}
	br = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[224])))
	fg = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[225])))
	fh = m.Env.PyDict_SetItem(m, C, ff, fg)
	a = m.M
	if fh < 0 {
		goto b
	}
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[226])))
	fk = m.Env.PyDict_SetItem(m, h, fj, C)
	a = m.M
	if fk < 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto ai
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(fm)+28))
	if ad == 0 {
		aX = fl + 59187
		goto J
	}
	fn = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[227])))
	fo = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if bv == 0 {
		goto bc
	}
	fp = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, ad, bu)
	a = m.M
	D = fp
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	if D == 0 {
		goto b
	}
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[227])))
	ft = m.Env.PyDict_SetItem(m, h, fs, D)
	a = m.M
	if ft < 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bw {
		goto aj
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bx
	if bx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(fv)+16))
	if ae != 0 {
		goto be
	}
	aX = fu + 4667
	goto J
bc:
	fq = m.Env.PyObject_GetAttr(m, ad, bu)
	a = m.M
	D = fq
	goto bd
be:
	fw = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[228])))
	fx = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if bz == 0 {
		goto bf
	}
	fy = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, ae, by)
	a = m.M
	E = fy
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	if E == 0 {
		goto b
	}
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(fB)+32))
	if bA != 0 {
		goto bh
	}
	aX = fA + 75299
	goto J
bf:
	fz = m.Env.PyObject_GetAttr(m, ae, by)
	a = m.M
	E = fz
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	K = m.Env.PyObject_VectorcallMethod(m, fD, b+96, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto ak
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		goto al
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bF {
		goto am
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bG
	if bG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bH
	if K == bH {
		goto M
	}
	bI = Fn8353(m, l0, K, b+156)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		goto an
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bK
	if bK != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if bI == 1 {
		goto bi
	}
	if bI != 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bL {
		goto ao
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = bM
	if bM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	R = aU
	goto ah
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aU
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bN {
		goto N
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bO
	if bO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto aa
aQ:
	fN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+84))
	if -1 < fO {
		goto i
	}
	if -1 < b5 {
		goto i
	}
	fP = *(*int32)(unsafe.Add(a, uint32(F)+84))
	if fP&1073741824 == 0 {
		goto i
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if fQ&64 == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)+172))
	if aY == 0 {
		goto bj
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if b6 < 1 {
		W = l1
		x = aj
		goto h
	}
	b7 = b6
	aZ = aY + 16
bk:
	fR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if fR == v {
		goto n
	}
	b8 = b7 + -1
	if b8 == 0 {
		W = l1
		x = aj
		goto h
	}
	b7 = b8
	aZ = aZ + 4
	goto bk
i:
	fT = m.Env.PyErr_GivenExceptionMatches(m, F, v)
	a = m.M
	a1 = fT
	goto ac
bj:
	a0 = F
bl:
	if a0 == 0 {
		goto bm
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a0)+128))
	if b9 != v {
		a0 = b9
		goto bl
	}
	goto n
bm:
	fS = m.G23
	a1 = base.B2i32(v == fS)
	goto ac
aS:
	cc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cc {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cc + 1
bn:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	k = m.Env.PyObject_VectorcallMethod(m, fX, b+96, int32(-2147483647), a3)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cd {
		goto ap
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ce
	if ce != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	ak = 214
	if k == 0 {
		c6 = ak
		c7 = a3
		goto aU
	}
	fY = m.G26
	if k == fY {
		goto aq
	}
	fZ = m.G14
	if k == fZ {
		goto aq
	}
	f0 = m.G5
	if k != f0 {
		goto bo
	}
aq:
	f1 = m.G26
	ch = base.B2i32(k == f1)
bp:
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ci {
		goto ar
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cj
	if cj != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	if ch == 0 {
		goto f
	}
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f3)+24))
	if H != 0 {
		goto bq
	}
	c5 = f2 + 4489
	goto aT
bo:
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cg < cf {
		n = k
		J = ak
		o = cf
		goto e
	}
	ch = cg
	goto bp
as:
	n = al
	J = c4
	o = 0
	goto e
f:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cL {
		goto at
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = cM
	if cM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
at:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cN
	aq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aq == cN {
		goto O
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cO {
		goto O
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cP
	if cP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
O:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cQ
	ar = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ar == cQ {
		goto P
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cR {
		goto P
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cS
	if cS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
P:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cT
	as = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if as == cT {
		goto Q
	}
	cU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cU {
		goto Q
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cV
	if cV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Q:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	at = *(*int32)(unsafe.Add(a, uint32(cW)))
	gK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(cW))) = gK
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cX
	au = *(*int32)(unsafe.Add(a, uint32(b)+144))
	av = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if at == cX {
		goto R
	}
	cY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cY {
		goto R
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cZ
	if cZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
R:
	if av == 0 {
		goto S
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c0 {
		goto S
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c1
	if c1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
S:
	if au == 0 {
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c2 {
		goto c
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c3
	if c3 == 0 {
		eA = au
		goto ab
	}
	goto c
bq:
	ck = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ck {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ck + 1
br:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	l = m.Env.PyObject_VectorcallMethod(m, f5, b+96, int32(-2147483647), al)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cl {
		goto au
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	if cm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
au:
	if l == 0 {
		c4 = ak
		goto as
	}
	f6 = m.G26
	if l == f6 {
		goto av
	}
	f7 = m.G14
	if l == f7 {
		goto av
	}
	f8 = m.G5
	if l != f8 {
		goto bs
	}
av:
	f9 = m.G26
	cp = base.B2i32(l == f9)
bt:
	cq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cq {
		goto aw
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cr
	if cr != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aw:
	if cp != 0 {
		goto f
	}
	ga = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[232])))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if ct == 0 {
		goto bu
	}
	gd = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, a4, cs)
	a = m.M
	d = gd
bv:
	am = 215
	if d == 0 {
		c4 = am
		goto as
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gf = m.G33
	if a5 != gf {
		goto bw
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if cu <= 1073741823 {
		goto bx
	}
	i = d
T:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gt = m.G33
	if a7 != gt {
		goto by
	}
	cx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cx {
		w = I
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cx + 1
	gu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = gu
U:
	if S == 0 {
		n = al
		J = am
		o = i
		goto e
	}
	w = S
bz:
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gH
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	cy = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	gI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a8 = 2
	cz = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cA = 25
	cB = 31
	cC = 7
	cD = Fn8378(m, b+96, gI+gJ+a8, cz<<(uint(cA)%32)>>(uint(cB)%32)+int32(uint32(cz)>>(uint(a8)%32))&cC|(cy<<(uint(cA)%32)>>(uint(cB)%32)+int32(uint32(cy)>>(uint(a8)%32))&cC))
	a = m.M
	if cD != 0 {
		goto bA
	}
	n = w
	J = am
	o = i
	goto e
bs:
	cn = 0
	co = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cn <= co {
		cp = co
		goto bt
	}
	n = l
	J = ak
	o = cn
	goto e
bu:
	ge = m.Env.PyObject_GetAttr(m, a4, cs)
	a = m.M
	d = ge
	goto bv
ax:
	if 1073741823 < a6 {
		i = ao
		goto T
	}
	cw = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw != 0 {
		i = ao
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = ao
	goto T
bw:
	gg = m.G27
	if a5 != gg {
		goto bB
	}
	gh = m.G27
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+44))
	gj = m.T0[gi].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	an = gj
ay:
	if an != 0 {
		goto bC
	}
	n = d
	J = am
	o = 0
	goto e
bx:
	cv = cu + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	ao = d
	a6 = cv
	goto ax
bB:
	gk = m.G25
	if a5 == gk {
		gl = m.G25
		gm = *(*int32)(unsafe.Add(a, uint32(gl)+44))
		gn = m.T0[gm].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		an = gn
		goto ay
	}
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[234])))
	gr = m.Env.PyObject_Format(m, d, gq)
	a = m.M
	an = gr
	goto ay
bC:
	gs = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = an
	a6 = gs
	goto ax
by:
	gv = m.G27
	if a7 == gv {
		gw = m.G27
		gx = *(*int32)(unsafe.Add(a, uint32(gw)+44))
		gy = m.T0[gx].(func(*base.Module, int32) int32)(m, I)
		a = m.M
		S = gy
		goto U
	}
	gz = m.G25
	if a7 == gz {
		gA = m.G25
		gB = *(*int32)(unsafe.Add(a, uint32(gA)+44))
		gC = m.T0[gB].(func(*base.Module, int32) int32)(m, I)
		a = m.M
		S = gC
		goto U
	}
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[234])))
	gF = m.Env.PyObject_Format(m, I, gE)
	a = m.M
	S = gF
	goto U
bA:
	cE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cE {
		goto az
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cF
	if cF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	cG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cG {
		goto aA
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cH
	if cH != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = cD
	if ap == 0 {
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cJ {
		goto f
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cK
	if cK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto f
aW:
	bb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	df = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < df {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = df + 1
bD:
	T = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if T != 0 {
		goto bE
	}
	bc = 0
aB:
	U = bc
	V = bb
	di = p
	goto aX
bE:
	dg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dg {
		bc = T
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dg + 1
	bc = T
	goto aB
aZ:
	bg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dS {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dS + 1
bF:
	X = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if X != 0 {
		goto bG
	}
	bh = 0
aC:
	r = bh
	bi = q
	s = bg
	goto a0
bG:
	dT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dT {
		bh = X
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dT + 1
	bh = X
	goto aC
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	dV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dV {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dV + 1
bH:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dW
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	Y = m.Env.PyObject_VectorcallMethod(m, gX, b+88, int32(-2147483647), dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	dX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dX {
		goto aD
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dY
	if dY != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if Y == 0 {
		P = 217
		goto af
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dZ {
		goto aE
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d0
	if d0 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(gZ)+8))
	if z == 0 {
		el = gY + 78662
		em = 218
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	d1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d1 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d1 + 1
bI:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d2
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	Z = m.Env.PyObject_VectorcallMethod(m, g1, b+88, int32(-2147483647), d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	d3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d3 {
		goto aF
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d4
	if d4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if Z == 0 {
		P = 218
		goto af
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d5 {
		goto aG
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d6
	if d6 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aG:
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = bi
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d8
	if aI == d8 {
		goto V
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d9 {
		goto V
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ea
	if ea != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
V:
	if s == 0 {
		goto W
	}
	eb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eb {
		goto W
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ec
	if ec != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	if r == 0 {
		goto X
	}
	ed = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ed {
		goto X
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ee
	if ee != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	O = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aK == 0 {
		goto aH
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if g2 == O {
		goto aH
	}
	g3 = m.Env.PyException_SetTraceback(m, aK, O)
	a = m.M
aH:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = aK
	if aL == 0 {
		goto Y
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ef {
		goto Y
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eg
	if eg != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
Y:
	if aJ == 0 {
		goto Z
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eh {
		goto Z
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ei
	if ei != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Z:
	if O == 0 {
		f = e
		g = x
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ej {
		f = e
		g = x
		goto a
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ek
	if ek != 0 {
		f = e
		g = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	f = e
	g = x
	goto a
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	eC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eC {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eC + 1
bJ:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eD
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	aa = m.Env.PyObject_VectorcallMethod(m, hd, b+88, int32(-2147483647), eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	eE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eE {
		goto aI
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eF
	if eF != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if aa == 0 {
		f = l1
		g = 217
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eG {
		goto aJ
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eH
	if eH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(he)+8))
	if B == 0 {
		eI = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = eI + 78662
		hf = m.G17
		hg = *(*int32)(unsafe.Add(a, uint32(hf)))
		hh = m.Env.PyErr_Format(m, hg, eI+67446, b+48)
		a = m.M
		f = l1
		g = 218
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	eJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eJ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = eJ + 1
bK:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eK
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	ab = m.Env.PyObject_VectorcallMethod(m, hj, b+88, int32(-2147483647), eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ab
	eL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eL {
		goto aK
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eM
	if eM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if ab == 0 {
		f = l1
		g = 218
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eN {
		goto aL
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eO
	if eO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aL:
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < eQ {
		goto g
	}
	hk = m.G5
	*(*int32)(unsafe.Add(a, uint32(hk))) = eQ + 1
	goto g
}
func Fn8424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, ga, b, ag, b3, ah, gb, bj, J, gc, b4, bk, b5, bl, b6, gd int32
	var K, e, g, b7, ge, bm, gf, ai, b8, b9, gg, gh, gi, ca, bn, L int32
	var gj, cb, gk, cc, gl, gm, k, cd, ce, cf, gn, gp, V, aj, cg, ch int32
	var bo, bp, ci, cj, aM, y, N, aN, gq, gr, ck, f, cl, cm, cn, co int32
	var aO, bq, cp, gs, br, gt, ak, cq, cr, gu, gv, gw, cs, c, ct, gx int32
	var bs, gy, al, cu, cv, gz, gA, gB, cw, h, cx, gC, bt, gD, am, cy int32
	var cz, gE, gF, gG, cA, s, gH, cB, gI, cC, gJ, gK, i, cD, cE, cF int32
	var cG, cH, gL, gM, gN, gO, gP, gQ, gR, an, gS, gT, ao, ap, cI, cJ int32
	var bu, bv, cK, cL, aP, z, O, aQ, cM, aq, cN, cO, cP, cQ, cR, cS int32
	var gU, gV, ar, as, cT, cU, bw, bx, cV, cW, aR, aS, A, P, cX, l int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, gW, gX, by, c7, bz, c8, c9 int32
	var da, gY, gZ, g0, aT, bA, db, dc, dd, de, df, at, dg, dh, di, g1 int32
	var aU, dj, dk, bB, dl, dm, dn, do, au, dp, dq, g2, g3, g4, dr, ds int32
	var dt, du, g5, bC, g6, av, dv, dw, g7, g8, g9, dx, bD, B, Q, bE int32
	var dy, ha, hb, hc, hd, he, hf, W, aw, dz, dA, bF, bG, dB, dC, aV int32
	var C, R, aW, dD, hg, hh, dE, ax, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, bH, ay, az, dW, dX, dY, dZ int32
	var aX, d0, d1, D, E, bI, bJ, bK, bL, t, X, Y, aY, d2, d3, d4 int32
	var d5, d6, Z, aa, aZ, d7, d8, d9, a0, ea, eb, ec, ed, hi, S, F int32
	var hj, ee, hk, hl, hm, hn, ho, bM, ef, bN, eg, hp, eh, bO, ei, hq int32
	var hr, bP, ej, u, ek, el, hs, bQ, ht, aA, em, en, hu, hv, hw, eo int32
	var d, bR, j, bS, ep, hx, bT, hy, aB, eq, er, hz, hA, hB, es, v int32
	var hC, et, hD, eu, hE, hF, w, ev, ew, hG, hH, aC, aD, ex, ey, bU int32
	var bV, ez, eA, a1, G, T, a2, eB, ab, eC, eD, eE, eF, eG, eH, hI int32
	var hJ, ac, eI, eJ, eK, hK, hL, hM, eL, eM, hN, hO, aE, aF, eN, eO int32
	var bW, bX, eP, eQ, a3, H, U, a4, eR, hP, hQ, eS, a5, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, a6, e3, e4, e5, a7, e6, e7, e8, a8 int32
	var e9, fa, fb, a9, fc, fd, fe, ff, fg, fh, fi, fj, aG, n, o, p int32
	var q, r, aH, ba, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, x int32
	var bY, hR, fv, fw, bZ, fx, aI, fy, b0, fz, aJ, fA, aK, fB, fC, fD int32
	var bb, fE, fF, fG, fH, fI, fJ, ad, bc, bd, hS, hT, be, fK, fL, fM int32
	var fN, fO, fP, b1, aL, fQ, bf, fR, fS, fT, fU, fV, fW, bg, fX, fY int32
	var bh, fZ, f0, bi, f1, f2, f3, f4, I, f5, f6, f7, ae, b2, f8, f9 int32
	_, _ = gP, hT
	af = 0
	ga = m.G0
	b = ga - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	ag = b + 20
	b3 = b + 16 | 4
	ah = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	bj = gb
aS:
	J = *(*int32)(unsafe.Add(a, uint32(bj)))
	if J == 0 {
		goto aT
	}
	gc = m.G5
	if J != gc {
		goto aU
	}
aT:
	b4 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if b4 != 0 {
		bj = b4
		goto aS
	}
	bk = 0
	K = bk
	e = bk
	g = bk
aV:
	b7 = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[236])))
	bm = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[237])))
	gf = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, ge, bm, gf)
	a = m.M
	if ai == 0 {
		goto aW
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b8 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b8 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	L = ai
aY:
	gj = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[238])))
	gk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if cc == 0 {
		goto aZ
	}
	gl = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, L, cb)
	a = m.M
	k = gl
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	cd = 452
	if k != 0 {
		goto a1
	}
	bK = 0
	bL = cd
af:
	t = 0
	X = bK
	Y = bL
d:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aY == 0 {
		goto g
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < d2 {
		goto g
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = d3
	if d3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
g:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d4
	if t == d4 {
		goto h
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d5 {
		goto h
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d6
	if d6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	Z = X
	aa = Y
a2:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aZ == 0 {
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < d7 {
		goto i
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d8
	if d8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
i:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d9
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a0 == d9 {
		goto j
	}
	ea = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ea {
		goto j
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eb
	if eb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
j:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	hi = m.G20
	if ed == ec {
		aL = aa
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	F = *(*int32)(unsafe.Add(a, uint32(hi)))
	if S == F {
		goto k
	}
	hj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(hj)+84))
	if ee&67108864 == 0 {
		goto a3
	}
	hk = Fn8338(m, S, F)
	a = m.M
	bP = hk
ag:
	if bP == 0 {
		aL = aa
		goto e
	}
k:
	ej = m.G1
	Fn8160(m, ej+75758, aa, ej+1010)
	a = m.M
	Fn8339(m, ah, b+60, b+56, b+52)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ek + 1
a4:
	el = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[236])))
	bQ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[239])))
	ht = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hs, bQ, ht)
	a = m.M
	if aA == 0 {
		goto a5
	}
	em = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < em {
		d = aA
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = em + 1
	d = aA
ah:
	bR = 0
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto a6
	}
	bS = 0
	n = bS
	o = bS
	p = bR
	q = d
	r = bS
c:
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ba
	if r == ba {
		goto l
	}
	fk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fk {
		goto l
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fl
	if fl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	fm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fm {
		goto m
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fn
	if fn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if p == 0 {
		goto n
	}
	fo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fo {
		goto n
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fp
	if fp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if n == 0 {
		goto o
	}
	fq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fq {
		goto o
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fr
	if fr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if q == 0 {
		goto p
	}
	fs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fs {
		goto p
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ft
	if ft != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	fu = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	x = *(*int32)(unsafe.Add(a, uint32(fu)))
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(fu))) = bY
	if x == bY {
		goto a7
	}
	hR = m.G5
	if x != hR {
		goto a8
	}
a7:
	if x == 0 {
		goto q
	}
	fv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fv {
		goto q
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fw
	if fw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	fz = 0
	aJ = fz
	fA = bY
	aK = fz
a9:
	Fn8339(m, aH, b+48, b+44, b+40)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fB {
		goto ai
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fC
	if fC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	fD = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fA
	if bb == 0 {
		goto r
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fE {
		goto r
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fF
	if fF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
r:
	if aK == 0 {
		goto s
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fG {
		goto s
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fH
	if fH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
s:
	if aJ == 0 {
		goto t
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fI {
		goto t
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fJ
	if fJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bd == 0 {
		goto aj
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	if hS == ad {
		goto aj
	}
	hT = m.Env.PyException_SetTraceback(m, bd, ad)
	a = m.M
aj:
	be = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	*(*int32)(unsafe.Add(a, uint32(aH)+88)) = bd
	if be == 0 {
		goto u
	}
	fK = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fK {
		goto u
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fL
	if fL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
u:
	if bc == 0 {
		goto v
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fM {
		goto v
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fN
	if fN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
v:
	if ad == 0 {
		goto w
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fO {
		goto w
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fP
	if fP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1
	aL = 456
e:
	fQ = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = K
	if bf == 0 {
		goto x
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fR {
		goto x
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fS
	if fS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	fT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fT {
		goto y
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fU
	if fU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if g == 0 {
		goto z
	}
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fV {
		goto z
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fW
	if fW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bg == 0 {
		goto A
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fX {
		goto A
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fY
	if fY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
A:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bh == 0 {
		goto B
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fZ {
		goto B
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f0
	if f0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
B:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bi == 0 {
		goto C
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < f1 {
		goto C
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f2
	if f2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
C:
	f3 = m.G1
	Fn8160(m, f3+75758, aL, f3+1010)
	a = m.M
	ae = Z
	b2 = 0
ak:
	if ae == 0 {
		goto D
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f8 {
		goto D
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f9
	if f9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
D:
	m.G0 = b + 64
	return b2
aU:
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = b5 + 1
ba:
	bl = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b6 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b6 + 1
bb:
	gd = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	K = J
	e = bl
	g = gd
	goto aV
a:
	f5 = m.G5
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < f6 {
		ae = I
		b2 = f5
		goto ak
	}
	f7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f7))) = f6 + 1
	ae = I
	b2 = f7
	goto ak
al:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	I = f4
	goto a
aW:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto am
	}
	gg = m.G20
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_GivenExceptionMatches(m, b9, gh)
	a = m.M
	if gi != 0 {
		goto bc
	}
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca
	bK = ca
	bL = 452
	goto af
am:
	bn = Fn8163(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bn
	if bn != 0 {
		L = bn
		goto aY
	}
	bK = 0
	bL = 452
	goto af
bc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
aZ:
	gm = m.Env.PyObject_GetAttr(m, L, cb)
	a = m.M
	k = gm
	goto a0
a1:
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		goto an
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	gn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gp = m.G32
	if gn == gp {
		goto bd
	}
	aM = ag
	y = 0
	N = k
	aN = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gr
	ck = 0
	f = Fn8153(m, N, aM, aN, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	if y == ck {
		goto F
	}
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cl {
		goto F
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cm
	if cm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	cn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cn {
		goto ao
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = co
	if co != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ao:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	if f == aO {
		t = aO
		X = aO
		Y = cd
		goto d
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	cp = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[236])))
	br = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[241])))
	gt = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gs, br, gt)
	a = m.M
	if ak == bq {
		goto be
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cq {
		c = ak
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cq + 1
	c = ak
ap:
	ct = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[236])))
	bs = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[242])))
	gy = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gx, bs, gy)
	a = m.M
	if al == 0 {
		goto bf
	}
	cu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cu {
		h = al
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cu + 1
	h = al
aq:
	cx = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[236])))
	bt = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[243])))
	gD = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bt, gD)
	a = m.M
	if am == 0 {
		goto bg
	}
	cy = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cy {
		s = am
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cy + 1
	s = am
ar:
	gH = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[244])))
	gI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cC == 0 {
		goto bh
	}
	gJ = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, s, cB)
	a = m.M
	i = gJ
bi:
	if i != 0 {
		goto bj
	}
	ay = s
	az = 0
bk:
	dW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dW {
		goto as
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dX
	if dX != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	if ay == 0 {
		goto G
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dY {
		goto G
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dZ
	if dZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
G:
	aX = 453
	if az == 0 {
		D = c
		E = aX
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d0 {
		D = c
		E = aX
		goto b
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d1
	if d1 != 0 {
		D = c
		E = aX
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	D = c
	E = aX
b:
	t = D
	X = f
	Y = E
	goto d
bd:
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cg {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cg + 1
bl:
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ch {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ch + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	bo = 2
	bp = b + 16
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ci {
		aM = bp
		y = aj
		N = V
		aN = bo
		goto E
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cj
	if cj != 0 {
		aM = bp
		y = aj
		N = V
		aN = bo
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aM = bp
	y = aj
	N = V
	aN = bo
	goto E
H:
	t = 0
	X = f
	Y = bJ
	goto d
at:
	bJ = 453
	goto H
be:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bn
	}
	gu = m.G20
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, cr, gv)
	a = m.M
	if gw == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	cs = Fn8163(m, br)
	a = m.M
	if cs == 0 {
		goto at
	}
	c = cs
	goto ap
I:
	t = bI
	X = f
	Y = 453
	goto d
bf:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto bo
	}
	gz = m.G20
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_GivenExceptionMatches(m, cv, gA)
	a = m.M
	if gB == 0 {
		bI = c
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cw = Fn8163(m, bs)
	a = m.M
	if cw == 0 {
		bI = c
		goto I
	}
	h = cw
	goto aq
J:
	ay = 0
	az = bH
	goto bk
K:
	bH = 0
	goto J
bg:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto bp
	}
	gE = m.G20
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, cz, gF)
	a = m.M
	if gG == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	cA = Fn8163(m, bt)
	a = m.M
	if cA == 0 {
		goto K
	}
	s = cA
	goto ar
bh:
	gK = m.Env.PyObject_GetAttr(m, s, cB)
	a = m.M
	i = gK
	goto bi
bj:
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cD {
		goto au
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
au:
	cF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+56))
	if cG == 0 {
		goto bq
	}
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if cH != 0 {
		goto br
	}
bq:
	gL = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gL
	gM = m.G1
	gN = m.G16
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_Format(m, gO, gM+71406, b)
	a = m.M
	bH = i
	goto J
br:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[245])))
	an = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, f, gR)
	a = m.M
	if an == 0 {
		bH = i
		goto J
	}
	gS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gT = m.G32
	if gS == gT {
		goto bs
	}
	aP = ag
	z = 0
	O = i
	aQ = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	cM = 0
	aq = Fn8153(m, O, aP, aQ, cM)
	a = m.M
	if z == cM {
		goto M
	}
	cN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cN {
		goto M
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cO
	if cO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
M:
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cP {
		goto av
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cQ
	if cQ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
av:
	cR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cR {
		goto aw
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cS
	if cS != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aw:
	if aq == 0 {
		goto K
	}
	gU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gV = m.G32
	if gU == gV {
		goto bt
	}
	aR = ag
	aS = -2147483647
	A = 0
	P = h
N:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	cX = 0
	l = Fn8153(m, P, aR, aS, cX)
	a = m.M
	if A == cX {
		goto O
	}
	cY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cY {
		goto O
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cZ
	if cZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	c0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c0 {
		goto ax
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c1
	if c1 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ax:
	c2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c2 {
		goto ay
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c3
	if c3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ay:
	c4 = 453
	if l == 0 {
		D = c
		E = c4
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c5 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c5 + 1
bu:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c6
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	by = m.Env.PyObject_VectorcallMethod(m, gX, b+16, int32(-2147483647), c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = by
	c7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c7 {
		goto P
	}
	bz = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		c9 = bz
		goto bv
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c8 {
		goto P
	}
	c9 = c8
bv:
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = da
	if da != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	if by == 0 {
		D = c
		E = c4
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gZ = m.G32
	if gY == gZ {
		goto bw
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	df = ag
	at = c
	dg = g0
	dh = -2147483647
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dg
	di = 0
	g1 = Fn8153(m, at, df, dh, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aU == di {
		goto Q
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dj {
		goto Q
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dk
	if dk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dl = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dl {
		goto az
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dm
	if dm != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dn {
		goto aA
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = do
	if do != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aA:
	au = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au != 0 {
		goto by
	}
	Z = f
	aa = 453
	goto a2
bs:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cI {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cI + 1
bz:
	cJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cJ {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cJ + 1
bA:
	bu = 2
	bv = b + 16
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		aP = bv
		z = ap
		O = ao
		aQ = bu
		goto L
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		aP = bv
		z = ap
		O = ao
		aQ = bu
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aP = bv
	z = ap
	O = ao
	aQ = bu
	goto L
bt:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cT {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cT + 1
bB:
	cU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cU {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cU + 1
bC:
	bw = 2
	bx = b + 16
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cV {
		aR = bx
		aS = bw
		A = as
		P = ar
		goto N
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cW
	if cW != 0 {
		aR = bx
		aS = bw
		A = as
		P = ar
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aR = bx
	aS = bw
	A = as
	P = ar
	goto N
bw:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	db = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < db {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = db + 1
bD:
	dc = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dc {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dc + 1
bE:
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto aB
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	df = b + 16
	at = bA
	dg = aT
	dh = 2
	goto bx
by:
	dp = 0
	dq = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[236])))
	g3 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[247])))
	g4 = m.Env.PyDict_SetItem(m, g2, g3, au)
	a = m.M
	if g4 < dp {
		bI = dp
		goto I
	}
	dr = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dr {
		goto aC
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ds
	if ds != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aC:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dt
	du = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[236])))
	bC = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[239])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, g5, bC, g6)
	a = m.M
	if av == dt {
		goto bF
	}
	dv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dv {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dv + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	B = av
bH:
	Q = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	bE = 454
	if Q == 0 {
		bJ = bE
		goto H
	}
	dy = 0
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[248])))
	hc = m.G5
	hd = m.Env.PyDict_SetItem(m, Q, hb, hc)
	a = m.M
	if hd < dy {
		D = dy
		E = bE
		goto b
	}
	he = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hf = m.G32
	if he == hf {
		goto bI
	}
	aV = b3
	C = 0
	R = B
	aW = -2147483645
R:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	dD = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hh
	dE = 0
	ax = Fn8153(m, R, aV, aW, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	if C == dE {
		goto S
	}
	dF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dF {
		goto S
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dG
	if dG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	dH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dH {
		goto aD
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dI
	if dI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aD:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dK {
		goto aE
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dL
	if dL != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aE:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dM
	if ax == dM {
		D = dJ
		E = bE
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dN {
		goto aF
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dO
	if dO != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aF:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dP
	if e == dP {
		goto T
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		goto T
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dR
	if dR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	if K == 0 {
		goto U
	}
	dS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dS {
		goto U
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dT
	if dT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
U:
	if g == 0 {
		I = f
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dU {
		I = f
		goto a
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dV
	if dV != 0 {
		I = f
		goto a
	}
	f4 = f
	goto al
bF:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto aG
	}
	g7 = m.G20
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_GivenExceptionMatches(m, dw, g8)
	a = m.M
	if g9 != 0 {
		goto bJ
	}
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dx
	t = dx
	X = f
	Y = 454
	goto d
aG:
	bD = Fn8163(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	if bD != 0 {
		B = bD
		goto bH
	}
	bJ = 454
	goto H
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
bI:
	W = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dz {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dz + 1
bK:
	dA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dA {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dA + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	bF = 4
	bG = b + 16
	dB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dB {
		aV = bG
		C = aw
		R = W
		aW = bF
		goto R
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dC
	if dC != 0 {
		aV = bG
		C = aw
		R = W
		aW = bF
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	aV = bG
	C = aw
	R = W
	aW = bF
	goto R
a3:
	hl = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+84))
	if -1 < hm {
		goto f
	}
	if -1 < ee {
		goto f
	}
	hn = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if hn&1073741824 == 0 {
		goto f
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if ho&64 == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)+172))
	if bM == 0 {
		goto bM
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if ef < 1 {
		aL = aa
		goto e
	}
	bN = bM + 16
	eg = ef
bN:
	hp = *(*int32)(unsafe.Add(a, uint32(bN)))
	if hp == F {
		goto k
	}
	eh = eg + -1
	if eh == 0 {
		aL = aa
		goto e
	}
	bN = bN + 4
	eg = eh
	goto bN
f:
	hr = m.Env.PyErr_GivenExceptionMatches(m, S, F)
	a = m.M
	bP = hr
	goto ag
bM:
	bO = S
bO:
	if bO == 0 {
		goto bP
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bO)+128))
	if ei != F {
		bO = ei
		goto bO
	}
	goto k
bP:
	hq = m.G23
	bP = base.B2i32(F == hq)
	goto ag
V:
	aG = 0
	n = aG
	o = aG
	p = aG
	q = aG
	r = aG
	goto c
a5:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto bQ
	}
	hu = m.G20
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_GivenExceptionMatches(m, en, hv)
	a = m.M
	if hw == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	eo = Fn8163(m, bQ)
	a = m.M
	if eo == 0 {
		goto V
	}
	d = eo
	goto ah
a6:
	ep = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[236])))
	bT = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[251])))
	hy = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, hx, bT, hy)
	a = m.M
	if aB == 0 {
		goto bR
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eq {
		v = aB
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = eq + 1
	v = aB
aH:
	hC = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[252])))
	hD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if eu == 0 {
		goto bS
	}
	hE = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, v, et)
	a = m.M
	w = hE
bT:
	if w != 0 {
		goto bU
	}
	n = v
	o = 0
	p = bR
	q = d
	r = j
	goto c
aI:
	fj = 0
	n = fj
	o = fj
	p = bR
	q = d
	r = j
	goto c
bR:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto bV
	}
	hz = m.G20
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, er, hA)
	a = m.M
	if hB == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	es = Fn8163(m, bT)
	a = m.M
	if es == 0 {
		goto aI
	}
	v = es
	goto aH
bS:
	hF = m.Env.PyObject_GetAttr(m, v, et)
	a = m.M
	w = hF
	goto bT
bU:
	ev = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ev {
		goto aJ
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ew
	if ew != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	hG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hH = m.G32
	if hG == hH {
		goto bW
	}
	a1 = ag
	G = 0
	T = w
	a2 = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	eB = 0
	ab = Fn8153(m, T, a1, a2, eB)
	a = m.M
	if G == eB {
		goto X
	}
	eC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eC {
		goto X
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eD
	if eD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
X:
	eE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eE {
		goto aK
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eF
	if eF != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aK:
	eG = 0
	if ab != 0 {
		goto bX
	}
	eH = 0
	n = eG
	o = eH
	p = eH
	q = d
	r = j
	goto c
bW:
	aC = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ex {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ex + 1
bY:
	ey = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ey {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ey + 1
bZ:
	bU = 2
	bV = b + 16
	ez = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ez {
		a1 = bV
		G = aD
		T = aC
		a2 = bU
		goto W
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eA
	if eA != 0 {
		a1 = bV
		G = aD
		T = aC
		a2 = bU
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	a1 = bV
	G = aD
	T = aC
	a2 = bU
	goto W
bX:
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[253])))
	ac = m.Env.PyUnicode_Join(m, hJ, ab)
	a = m.M
	if ac == 0 {
		n = eG
		o = ab
		p = 0
		q = d
		r = j
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eI {
		goto aL
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eJ
	if eJ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aL:
	eK = 0
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[248])))
	hM = m.Env.PyDict_SetItem(m, j, hL, ac)
	a = m.M
	if !(eK <= hM) {
		n = eK
		o = 0
		p = ac
		q = d
		r = j
		goto c
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eL {
		goto aM
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eM
	if eM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aM:
	hN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hO = m.G32
	if hN == hO {
		goto b0
	}
	a3 = b3
	H = 0
	U = d
	a4 = -2147483645
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	eR = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hQ
	eS = 0
	a5 = Fn8153(m, U, a3, a4, eS)
	a = m.M
	if H == eS {
		goto Z
	}
	eT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eT {
		goto Z
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eU
	if eU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	eV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eV {
		goto aN
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eW
	if eW != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aN:
	eX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eX {
		goto aO
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eY
	if eY != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aO:
	if a5 == 0 {
		goto V
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eZ {
		goto aP
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = e0
	if e0 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aP:
	e1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e1 {
		goto aQ
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e2
	if e2 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aQ:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a6 == 0 {
		goto aa
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < e3 {
		goto aa
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = e4
	if e4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aa:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e5
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a7 == e5 {
		goto ab
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e6 {
		goto ab
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e7
	if e7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ab:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e8
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a8 == e8 {
		goto ac
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e9 {
		goto ac
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fa
	if fa != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ac:
	fb = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = K
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fc
	if a9 == fc {
		goto ad
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fd {
		goto ad
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fe
	if fe != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ad:
	if e == 0 {
		goto ae
	}
	ff = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ff {
		goto ae
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fg
	if fg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	if g == 0 {
		I = Z
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fh {
		I = Z
		goto a
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fi
	if fi == 0 {
		f4 = Z
		goto al
	}
	I = Z
	goto a
b0:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eN {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = eN + 1
b1:
	eO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eO {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eO + 1
b2:
	bW = 4
	bX = b + 16
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		a3 = bX
		H = aF
		U = aE
		a4 = bW
		goto Y
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eQ
	if eQ != 0 {
		a3 = bX
		H = aF
		U = aE
		a4 = bW
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a3 = bX
	H = aF
	U = aE
	a4 = bW
	goto Y
a8:
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fx {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fx + 1
b3:
	aI = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if aI != 0 {
		goto b4
	}
	b0 = 0
aR:
	aJ = b0
	fA = x
	aK = bZ
	goto a9
b4:
	fy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fy {
		b0 = aI
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fy + 1
	b0 = aI
	goto aR
}
func Fn9427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cn, gI, j, k, co, gJ, gK, cp, gL, gM, gN, ae, gO, gP, cq, gQ int32
	var cr, gR, gS, gT, gU, aW, gV, bs, af, gW, cs, bt, ct, bu, cu, gX int32
	var ay, S, T, gY, ag, cv, gZ, g0, g1, cw, g2, g3, g4, U, cx, cy int32
	var cz, g5, g6, cA, cB, bv, cC, aX, az, g7, cD, bw, bx, by, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, g8, g9, cQ, cR, cS, cT int32
	var cU, cV, cW, d, f, b, c, bz, ha, hb, g, h, i, e, aY, cX int32
	var ah, hc, hd, cY, he, bA, cZ, bB, c0, c1, bC, bD, c2, c3, hf, hg int32
	var hh, c4, c5, c6, c7, c8, c9, da, db, l, aA, dc, hi, hj, dd, de int32
	var aZ, df, hk, bE, a0, dg, hl, dh, bF, di, dj, aB, hm, hn, ho, hp int32
	var bG, dk, dl, dm, hq, hr, hs, a1, dn, a2, do, bH, dp, bI, dq, dr int32
	var ds, aC, aD, aE, dt, du, bJ, w, dv, dw, ht, dx, hu, a3, at, hv int32
	var au, hw, aF, dy, hx, hy, dz, dA, dB, dC, dD, dE, aG, aH, aI, a4 int32
	var dF, dG, a5, dH, dI, a6, dJ, dK, hz, bK, ai, hA, dL, bL, dM, bM int32
	var dN, hB, aj, x, y, C, dO, hC, dP, dQ, hD, hE, hF, hG, ak, dR int32
	var hH, hI, z, dS, dT, dU, dV, hJ, hK, hL, hM, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, bN, hN, al, V, hO, eb int32
	var hP, hQ, hR, hS, hT, bO, ec, bP, ed, hU, ee, bQ, ef, hV, hW, bR int32
	var eg, eh, a7, ei, ej, ek, a8, el, em, en, eo, ep, eq, er, a9, es int32
	var et, eu, ev, aJ, ba, ew, ex, ey, hX, hY, am, ez, hZ, h0, h1, eA int32
	var h2, h3, h4, av, eB, eC, eD, bb, eE, eF, eG, h5, D, eH, h6, h7 int32
	var h8, eI, h9, eJ, eK, ia, ib, ic, bc, id, eL, ie, eM, ig, ih, aw int32
	var eN, eO, ii, ij, ik, eP, eQ, eR, eS, eT, bS, eU, eV, eW, aK, eX int32
	var il, im, in, io, eY, ip, iq, W, ir, is, aL, aM, eZ, e0, bT, bU int32
	var e1, e2, X, bd, an, be, it, iu, A, e3, e4, e5, e6, e7, iv, iw int32
	var ix, iy, e8, e9, fa, fb, fc, iz, bV, iA, bf, fd, iB, iC, iD, fe int32
	var iE, iF, Y, iG, iH, aN, aO, ff, fg, bW, bX, fh, fi, Z, E, bg int32
	var bh, iI, iJ, iK, ao, fj, aP, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var ft, fu, fv, bi, fw, fx, bY, fy, fz, bZ, fA, iL, fB, iM, ap, iN int32
	var iO, aQ, fC, bj, fD, iP, fE, iQ, iR, iS, b0, bk, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, n, o, p, q, r, s, t, u, v int32
	var fQ, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, fR, cc, cd, ce int32
	var fS, fT, iT, iU, iV, iW, iX, fU, bl, bm, fV, fW, fX, fY, fZ, cf int32
	var iY, aR, bn, aq, aa, iZ, f0, i0, i1, i2, i3, i4, cg, f1, f2, ch int32
	var i5, f3, ci, f4, i6, i7, cj, f5, f6, bo, f7, f8, f9, bp, ga, gb int32
	var gc, gd, ge, gf, gg, gh, gi, ab, F, gj, gk, i8, aS, aT, aU, G int32
	var B, H, I, J, K, ax, L, N, O, P, Q, R, gl, bq, gm, gn int32
	var gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE int32
	var ac, ar, ad, as, i9, gF, aV, br, ck, ja, cl, cm int32
	var gG, gH int64
	_, _, _, _, _, _, _, _, _, _ = g1, hp, hs, hF, h1, h8, ic, in, iD, iX
	cn = 0
	gI = m.G0
	j = gI - 176
	m.G0 = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+172)) = cn
	co = j + 164
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gJ {
	case 0:
		goto aO
	case 1:
		goto aP
	case 2:
		goto aQ
	default:
		cl = j
		cm = cn
	}
V:
	m.G0 = cl + 176
	return cm
W:
	ja = *(*int32)(unsafe.Add(a, uint32(ck)+172))
	cl = ck
	cm = ja
	goto V
i:
	*(*int32)(unsafe.Add(a, uint32(aV)+56)) = -1
	Fn9210(m, aV)
	a = m.M
	ck = br
	goto W
b:
	i9 = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	if i9 == 0 {
		aV = ac
		br = ad
		goto i
	}
	gF = m.G1
	Fn9367(m)
	a = m.M
	Fn9199(m, gF+46382, as, gF+3054)
	a = m.M
	aV = ac
	br = ad
	goto i
d:
	gl = *(*int32)(unsafe.Add(a, uint32(B)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = ax
	if bq == 0 {
		goto q
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gm {
		goto q
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gn
	if gn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
q:
	if L == 0 {
		goto r
	}
	gp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gp {
		goto r
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gq
	if gq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	if N == 0 {
		goto s
	}
	gr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gr {
		goto s
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gs
	if gs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
s:
	if O == 0 {
		goto t
	}
	gt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gt {
		goto t
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gu
	if gu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
t:
	if J == 0 {
		goto u
	}
	gv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gv {
		goto u
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gw
	if gw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	if R == 0 {
		goto v
	}
	gx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gx {
		goto v
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gy
	if gy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	if Q == 0 {
		goto w
	}
	gz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gz {
		goto w
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gA
	if gA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	if H == 0 {
		goto x
	}
	gB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gB {
		goto x
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gC
	if gC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	if P == 0 {
		ac = G
		ar = B
		ad = I
		as = K
		goto b
	}
	gD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gD {
		ac = G
		ar = B
		ad = I
		as = K
		goto b
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gE
	if gE != 0 {
		ac = G
		ar = B
		ad = I
		as = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ac = G
	ar = B
	ad = I
	as = K
	goto b
f:
	aU = 0
	G = l0
	B = l1
	H = aU
	I = j
	J = aU
	K = aS
	ax = ay
	L = S
	N = T
	O = aU
	P = aT
	Q = aU
	R = aU
	goto d
c:
	gj = m.G5
	*(*int32)(unsafe.Add(a, uint32(F)+172)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < gk {
		aV = ab
		br = F
		goto i
	}
	i8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i8))) = gk + 1
	aV = ab
	br = F
	goto i
X:
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
	ab = gg
	F = gh
	goto c
Y:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	iY = m.G71
	aR = 0
	bn = 498
	if cf == aR {
		aS = bn
		aT = aR
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(iY)))
	if aq != aa {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	bo = cf
aS:
	f7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < f7 {
		goto y
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = f8
	if f8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
y:
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bp = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = ay
	if bp == 0 {
		goto z
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ga {
		goto z
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gb
	if gb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
z:
	if S == 0 {
		goto A
	}
	gc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gc {
		goto A
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gd
	if gd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if T == 0 {
		ab = l0
		F = j
		goto c
	}
	ge = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ge {
		ab = l0
		F = j
		goto c
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gf
	if gf != 0 {
		ab = l0
		F = j
		goto c
	}
	gg = l0
	gh = j
	gi = T
	goto X
Z:
	fZ = 0
	G = d
	B = f
	H = fV
	I = b
	J = fW
	K = fX
	ax = g
	L = h
	N = i
	O = e
	P = fY
	Q = fZ
	R = fZ
	goto d
j:
	fV = 0
	fW = l
	fX = bl
	fY = bm
	goto Z
B:
	fS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fS {
		goto aa
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fT
	if fT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	iT = Fn9366(m)
	a = m.M
	if iT != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cc
	iU = m.G1
	iV = m.G34
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, iU+55352, b+144)
	a = m.M
aT:
	fU = 0
	G = d
	B = f
	H = fU
	I = b
	J = fU
	K = bJ
	ax = g
	L = h
	N = i
	O = e
	P = 0
	Q = ce
	R = at
	goto d
C:
	fR = 0
	G = b1
	B = b2
	H = b3
	I = b4
	J = fR
	K = b5
	ax = b6
	L = b7
	N = b8
	O = b9
	P = ca
	Q = cb
	R = fR
	goto d
a:
	fQ = 0
	b1 = n
	b2 = o
	b3 = fQ
	b4 = p
	b5 = q
	b6 = r
	b7 = s
	b8 = t
	b9 = u
	ca = v
	cb = fQ
	goto C
ab:
	n = d
	o = f
	p = b
	q = fP
	r = g
	s = h
	t = i
	u = e
	v = 0
	goto a
ac:
	n = fI
	o = fJ
	p = fK
	q = 516
	r = fL
	s = fM
	t = fN
	u = fO
	v = 0
	goto a
ad:
	d = l0
	f = l1
	b = j
	c = k
	bz = cQ
	ha = co
	hb = co
	g = cR
	h = cS
	i = cT
	e = cU
	aY = cV
	cX = cW
ae:
	switch bz {
	case 0:
		goto aU
	default:
	}
	iM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if iM == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iN = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	iO = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if iN != iO {
		goto aV
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if fC <= bj {
		goto af
	}
	if bj <= fC>>1 {
		goto af
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fD {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fD + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bj + 1
	iP = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(iP+bj<<2))) = aQ
g:
	bz = 0
	goto ae
ag:
	g8 = *(*int32)(unsafe.Add(a, uint32(k)+68))
	g9 = *(*int32)(unsafe.Add(a, uint32(k)+64))
	cQ = 1
	cR = cM
	cS = cN
	cT = cO
	cU = cP
	cV = g8
	cW = g9
	goto ad
aQ:
	cI = *(*int32)(unsafe.Add(a, uint32(k)+52))
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+48))
	gH = 0
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = gH
	cK = *(*int32)(unsafe.Add(a, uint32(k)+60))
	cL = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = gH
	if l2 != 0 {
		cM = cL
		cN = cI
		cO = cK
		cP = cJ
		goto ag
	}
	n = l0
	o = l1
	p = j
	q = 520
	r = cL
	s = cI
	t = cK
	u = cJ
	v = 0
	goto a
aP:
	cE = *(*int32)(unsafe.Add(a, uint32(k)+52))
	cF = *(*int32)(unsafe.Add(a, uint32(k)+48))
	gG = 0
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = gG
	cG = *(*int32)(unsafe.Add(a, uint32(k)+60))
	cH = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = gG
	if l2 == 0 {
		fI = l0
		fJ = l1
		fK = j
		fL = cH
		fM = cE
		fN = cG
		fO = cF
		goto ac
	}
	cM = cH
	cN = cE
	cO = cG
	cP = cF
	goto ag
aO:
	gK = m.G5
	if l2 == gK {
		goto aX
	}
	cp = 495
	if l2 == 0 {
		ac = l0
		ar = l1
		ad = j
		as = cp
		goto b
	}
	gL = m.G1
	gM = m.G16
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	m.Env.PyErr_SetString(m, gN, gL+38840)
	a = m.M
	ac = l0
	ar = l1
	ad = j
	as = cp
	goto b
aX:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+44))
	gO = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	gP = m.G11
	if gO != gP {
		goto aY
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if cq <= gQ>>1 {
		goto aZ
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = cr
	gR = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(gR+cr<<2)))
	aW = gS
ah:
	if aW != 0 {
		goto a0
	}
	ac = l0
	ar = l1
	ad = j
	as = 496
	goto b
aY:
	gU = Fn9412(m, ae)
	a = m.M
	aW = gU
	goto ah
aZ:
	gT = Fn9411(m, ae)
	a = m.M
	aW = gT
	goto ah
a0:
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = aW
	gV = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bs = gV
a1:
	af = *(*int32)(unsafe.Add(a, uint32(bs)))
	if af == 0 {
		goto a2
	}
	gW = m.G5
	if af != gW {
		goto a3
	}
a2:
	cs = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if cs != 0 {
		bs = cs
		goto a1
	}
	bt = 0
	ay = bt
	S = bt
	T = bt
a4:
	gY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(gY)+28))
	if ag != 0 {
		goto a5
	}
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(j))) = cv + 59187
	gZ = m.G17
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, cv+67446, j)
	a = m.M
	goto Y
a3:
	ct = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ct {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ct + 1
a6:
	bu = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cu {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cu + 1
a7:
	gX = m.Env.PyException_GetTraceback(m, af)
	a = m.M
	ay = af
	S = bu
	T = gX
	goto a4
a5:
	cw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cw {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cw + 1
a8:
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+164)) = g2
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = ag
	U = m.Env.PyObject_VectorcallMethod(m, g4, j+160, int32(-2147483646), int32(0))
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cx {
		goto ai
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cy
	if cy != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ai:
	if U == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = U
	cz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g5 = m.G11
	if cz == g5 {
		goto a9
	}
	g6 = m.G13
	if cz != g6 {
		goto ba
	}
a9:
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if cA <= 1073741823 {
		goto bb
	}
	bw = U
	bx = 0
	by = 0
aj:
	cQ = 0
	cR = ay
	cS = S
	cT = T
	cU = bw
	cV = bx
	cW = by
	goto ad
ba:
	bv = 0
	cC = 502
	aX = m.Env.PyObject_GetIter(m, U)
	a = m.M
	if aX == bv {
		aS = cC
		aT = bv
		goto f
	}
	az = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(g7)+112))
	if cD == az {
		G = l0
		B = l1
		H = az
		I = j
		J = az
		K = cC
		ax = ay
		L = S
		N = T
		O = aX
		P = bv
		Q = az
		R = az
		goto d
	}
	bw = aX
	bx = cD
	by = -1
	goto aj
bb:
	*(*int32)(unsafe.Add(a, uint32(U))) = cA + 1
	cB = 0
	bw = U
	bx = cB
	by = cB
	goto aj
bc:
	n = d
	o = f
	p = b
	q = 522
	r = g
	s = h
	t = i
	u = e
	v = fH
	goto a
aU:
	ah = cX
bd:
	if aY != 0 {
		goto be
	}
	hc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hd = m.G11
	cY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hc != hd {
		goto bf
	}
	if cY <= ah {
		goto k
	}
	he = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(he+ah<<2)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if cZ < 1073741824 {
		c1 = cZ
		bC = bA
		goto ak
	}
	bD = bA
al:
	l = bD
	aA = ah + 1
bg:
	dc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hi = m.G13
	if dc == hi {
		goto bh
	}
	hj = m.G11
	if dc != hj {
		goto bi
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dd != 3 {
		aB = dd
		goto am
	}
	de = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < df {
		bE = de
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = df + 1
	hk = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bE = hk
bj:
	a0 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dg {
		dh = bE
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dg + 1
	hl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dh = hl
bk:
	bF = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	di = *(*int32)(unsafe.Add(a, uint32(bF)))
	if di <= 1073741823 {
		bI = bF
		dq = di
		dr = aZ
		ds = a0
		goto an
	}
	aC = bF
	aD = aZ
	aE = a0
ao:
	dt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dt {
		aG = aC
		aH = aD
		aI = aE
		goto l
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = du
	if du == 0 {
		dB = aC
		dC = l
		dD = aD
		dE = aE
		goto ap
	}
	aG = aC
	aH = aD
	aI = aE
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aH
	if a4 == 0 {
		goto D
	}
	dF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dF {
		goto D
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dG
	if dG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI
	if a5 == 0 {
		goto E
	}
	dH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dH {
		goto E
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dI
	if dI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aG
	if a6 == 0 {
		goto F
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dJ {
		goto F
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dK
	if dK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	hz = *(*int32)(unsafe.Add(a, uint32(f)+92))
	bK = hz
bl:
	ai = *(*int32)(unsafe.Add(a, uint32(bK)))
	if ai == 0 {
		goto bm
	}
	hA = m.G5
	if ai != hA {
		goto bn
	}
bm:
	dL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if dL != 0 {
		bK = dL
		goto bl
	}
	bL = 0
	aj = bL
	x = bL
	y = bL
bo:
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dO {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dO + 1
bp:
	hC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(hC)+12))
	if dP != 0 {
		goto bq
	}
	dQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dQ + 22486
	hD = m.G17
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_Format(m, hE, dQ+67446, b+96)
	a = m.M
br:
	d8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d8 {
		goto h
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d9
	if d9 != 0 {
		goto h
	}
	ea = C
bs:
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
h:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+88))
	hN = m.G71
	if bN == 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	V = *(*int32)(unsafe.Add(a, uint32(hN)))
	if al != V {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = 0
	a7 = bN
bu:
	ei = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ei {
		goto G
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ej
	if ej != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
G:
	ek = *(*int32)(unsafe.Add(a, uint32(f)+92))
	a8 = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = aj
	if a8 == 0 {
		goto H
	}
	el = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < el {
		goto H
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = em
	if em != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
H:
	if x == 0 {
		goto I
	}
	en = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < en {
		goto I
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eo
	if eo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	if y == 0 {
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ep {
		goto e
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eq
	if eq == 0 {
		goto aq
	}
e:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if hX != 0 {
		goto bv
	}
	hY = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	if hY != 0 {
		ah = aA
		goto bd
	}
bv:
	am = *(*int32)(unsafe.Add(a, uint32(ey)+28))
	if am != 0 {
		goto bw
	}
	ez = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ez + 59187
	hZ = m.G17
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_Format(m, h0, ez+67446, b+16)
	a = m.M
	n = d
	o = f
	p = b
	q = 511
	r = g
	s = h
	t = i
	u = e
	v = 0
	goto a
k:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto ar
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c5
	if c5 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	if h == 0 {
		goto J
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c6 {
		goto J
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c7
	if c7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if g == 0 {
		goto K
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c8 {
		goto K
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c9
	if c9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	if i == 0 {
		ab = d
		F = b
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < da {
		ab = d
		F = b
		goto c
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = db
	if db == 0 {
		gg = d
		gh = b
		gi = i
		goto X
	}
	ab = d
	F = b
	goto c
be:
	c2 = m.T0[aY].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if c2 != 0 {
		l = c2
		aA = ah
		goto bg
	}
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto k
	}
	hf = m.G15
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = Fn9223(m, c3, hg)
	a = m.M
	if hh != 0 {
		goto bx
	}
	n = d
	o = f
	p = b
	q = 502
	r = g
	s = h
	t = i
	u = e
	v = 0
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(bC))) = c1 + 1
	bD = bC
	goto al
bf:
	if cY <= ah {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e+16+ah<<2)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < c0 {
		bD = bB
		goto al
	}
	c1 = c0
	bC = bB
	goto ak
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ap:
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	aG = dB
	aH = dD
	aI = dE
	goto l
bi:
	bJ = 502
	w = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if w != 0 {
		goto by
	}
	bl = bJ
	bm = 0
	goto j
an:
	*(*int32)(unsafe.Add(a, uint32(bI))) = dq + 1
	aC = bI
	aD = dr
	aE = ds
	goto ao
bz:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dn {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dn + 1
bA:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	do = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < do {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = do + 1
bB:
	bH = *(*int32)(unsafe.Add(a, uint32(l)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741824 <= dp {
		aC = bH
		aD = a1
		aE = a2
		goto ao
	}
	bI = bH
	dq = dp
	dr = a1
	ds = a2
	goto an
am:
	if aB < 4 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 3
	hm = m.G1
	hn = m.G34
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_Format(m, ho, hm+106534, b+112)
	a = m.M
	bl = 502
	bm = 0
	goto j
bh:
	dj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dj == 3 {
		goto bz
	}
	aB = dj
	goto am
bC:
	bG = 0
	dk = 502
	if aB < bG {
		bl = dk
		bm = bG
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aB
	dl = m.G1
	if aB == 1 {
		goto bD
	}
	dm = 29262
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl + dm
	hq = m.G34
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, dl+55352, b+128)
	a = m.M
	bl = dk
	bm = bG
	goto j
bD:
	dm = 107070
	goto bE
by:
	dv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dv {
		goto as
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dw
	if dw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	ht = m.G1
	dx = 0
	hu = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(hu)+112))
	at = m.T0[a3].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if at == 0 {
		cc = ht + 29262
		cd = 0
		ce = dx
		goto B
	}
	hv = m.G1
	au = m.T0[a3].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if au == 0 {
		cc = hv + 107070
		cd = 1
		ce = dx
		goto B
	}
	hw = m.G1
	aF = m.T0[a3].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aF == 0 {
		cc = hw + 29262
		cd = 2
		ce = au
		goto B
	}
	dy = 0
	hx = m.T0[a3].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	hy = Fn9363(m, hx, 3)
	a = m.M
	if !(dy <= hy) {
		G = d
		B = f
		H = aF
		I = b
		J = dy
		K = bJ
		ax = g
		L = h
		N = i
		O = e
		P = w
		Q = au
		R = at
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dz {
		aG = aF
		aH = at
		aI = au
		goto l
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dA
	if dA != 0 {
		aG = aF
		aH = at
		aI = au
		goto l
	}
	dB = aF
	dC = w
	dD = at
	dE = au
	goto ap
bn:
	dM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dM {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dM + 1
bF:
	bM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dN {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dN + 1
bG:
	hB = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	aj = ai
	x = bM
	y = hB
	goto bo
aq:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = C
	hG = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[255])))
	if ak == 0 {
		goto br
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dR {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dR + 1
bH:
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[256])))
	z = m.Env.PyObject_VectorcallMethod(m, hI, b+160, int32(-2147483647), ak)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dS {
		goto at
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dT
	if dT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
at:
	dU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dU {
		goto au
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dV
	if dV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
au:
	if z == 0 {
		goto h
	}
	hJ = m.G26
	if z == hJ {
		goto av
	}
	hK = m.G14
	if z == hK {
		goto av
	}
	hL = m.G5
	if z != hL {
		goto bI
	}
av:
	hM = m.G26
	dX = base.B2i32(z == hM)
bJ:
	dY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dY {
		goto aw
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dZ
	if dZ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aw:
	if dX == 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
bK:
	if x == 0 {
		goto L
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d0 {
		goto L
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d1
	if d1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
	if aj == 0 {
		goto M
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d2 {
		goto M
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d3
	if d3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
M:
	if y == 0 {
		goto e
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d4 {
		goto e
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d5
	if d5 != 0 {
		goto e
	}
	goto aq
bL:
	d6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d6 {
		goto h
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d7
	if d7 != 0 {
		goto h
	}
	ea = z
	goto bs
bI:
	dW = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if dW < 0 {
		goto bL
	}
	dX = dW
	goto bJ
m:
	er = *(*int32)(unsafe.Add(a, uint32(f)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(er))) = aj
	if a9 == 0 {
		goto N
	}
	es = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < es {
		goto N
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = et
	if et != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
N:
	if x == 0 {
		goto O
	}
	eu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eu {
		goto O
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ev
	if ev != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	aJ = 0
	ba = 505
	if y == aJ {
		n = d
		o = f
		p = b
		q = ba
		r = g
		s = h
		t = i
		u = e
		v = aJ
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ew {
		n = d
		o = f
		p = b
		q = ba
		r = g
		s = h
		t = i
		u = e
		v = aJ
		goto a
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ex
	if ex != 0 {
		n = d
		o = f
		p = b
		q = ba
		r = g
		s = h
		t = i
		u = e
		v = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = d
	o = f
	p = b
	q = ba
	r = g
	s = h
	t = i
	u = e
	v = aJ
	goto a
bt:
	hO = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(hO)+84))
	if eb&67108864 == 0 {
		goto bM
	}
	hP = Fn9359(m, al, V)
	a = m.M
	bR = hP
ax:
	if bR == 0 {
		goto m
	}
ay:
	eg = *(*int32)(unsafe.Add(a, uint32(f)+88))
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = eh
	if eg == eh {
		goto G
	}
	a7 = eg
	goto bu
bM:
	hQ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+84))
	if -1 < hR {
		goto n
	}
	if -1 < eb {
		goto n
	}
	hS = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if hS&1073741824 == 0 {
		goto n
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if hT&64 == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(al)+172))
	if bO == 0 {
		goto bN
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if ec < 1 {
		goto m
	}
	bP = bO + 16
	ed = ec
bO:
	hU = *(*int32)(unsafe.Add(a, uint32(bP)))
	if hU == V {
		goto ay
	}
	ee = ed + -1
	if ee == 0 {
		goto m
	}
	bP = bP + 4
	ed = ee
	goto bO
n:
	hW = m.Env.PyErr_GivenExceptionMatches(m, al, V)
	a = m.M
	bR = hW
	goto ax
bN:
	bQ = al
bP:
	if bQ == 0 {
		goto bQ
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bQ)+128))
	if ef != V {
		bQ = ef
		goto bP
	}
	goto ay
bQ:
	hV = m.G23
	bR = base.B2i32(V == hV)
	goto ax
bw:
	eA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eA {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = eA + 1
bR:
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h2
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = am
	av = 0
	eB = m.Env.PyObject_VectorcallMethod(m, h4, b+160, int32(-2147483646), av)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eC {
		goto az
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eD
	if eD != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
az:
	if eB == 0 {
		n = d
		o = f
		p = b
		q = 511
		r = g
		s = h
		t = i
		u = e
		v = av
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eB
	if bb == 0 {
		goto P
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eE {
		goto P
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eF
	if eF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
P:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	if h5 == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(eG)+28))
	if D != 0 {
		goto bS
	}
	eH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eH + 59187
	h6 = m.G17
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, eH+67446, b+64)
	a = m.M
	n = d
	o = f
	p = b
	q = 513
	r = g
	s = h
	t = i
	u = e
	v = av
	goto a
o:
	eW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(eW)+16))
	if aK != 0 {
		goto bT
	}
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eX + 57760
	il = m.G17
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, eX+67446, b+32)
	a = m.M
	n = d
	o = f
	p = b
	q = 514
	r = g
	s = h
	t = i
	u = e
	v = av
	goto a
bS:
	eI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eI {
		bc = D
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eI + 1
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(h9)+28))
	if eJ != 0 {
		bc = eJ
		goto aA
	}
	eK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eK + 59187
	ia = m.G17
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, eK+67446, b+80)
	a = m.M
	eO = 513
bU:
	b1 = d
	b2 = f
	b3 = 0
	b4 = b
	b5 = eO
	b6 = g
	b7 = h
	b8 = i
	b9 = e
	ca = av
	cb = D
	goto C
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	ii = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ii
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = D
	eP = m.Env.PyObject_VectorcallMethod(m, ik, b+160, int32(-2147483645), int32(0))
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eQ {
		goto aB
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eR
	if eR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aB:
	eS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eS {
		goto aC
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eT
	if eT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aC:
	if eP == 0 {
		fP = eN
		goto ab
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eP
	eU = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eU {
		goto o
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = eV
	if eV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto o
aA:
	id = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[259])))
	ie = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ie)+72))
	if eM == 0 {
		goto bW
	}
	ig = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, bc, eL)
	a = m.M
	aw = ig
bX:
	eN = 513
	if aw != 0 {
		goto bV
	}
	eO = eN
	goto bU
bW:
	ih = m.Env.PyObject_GetAttr(m, bc, eL)
	a = m.M
	aw = ih
	goto bX
bT:
	io = m.G5
	if aK == io {
		bV = eW
		goto bY
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eY {
		W = aK
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eY + 1
	ip = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+16))
	W = iq
bZ:
	ir = *(*int32)(unsafe.Add(a, uint32(W)+4))
	is = m.G32
	if ir == is {
		goto b0
	}
	X = 0
	bd = ha
	an = W
	be = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = X
	it = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iu
	A = Fn9192(m, an, bd, be)
	a = m.M
	if X == 0 {
		goto R
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e3 {
		goto R
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e4
	if e4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
R:
	e5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e5 {
		goto aD
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e6
	if e6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aD:
	e7 = 514
	if A == 0 {
		fP = e7
		goto ab
	}
	iv = m.G26
	if A == iv {
		goto aE
	}
	iw = m.G14
	if A == iw {
		goto aE
	}
	ix = m.G5
	if A != ix {
		goto b1
	}
aE:
	iy = m.G26
	fa = base.B2i32(A == iy)
b2:
	fb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fb {
		goto aF
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fc
	if fc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aF:
	if fa == 0 {
		goto aG
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bV = iz
bY:
	iA = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if iA == 0 {
		goto b3
	}
	bf = *(*int32)(unsafe.Add(a, uint32(bV)+20))
	if bf != 0 {
		goto b4
	}
	fd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fd + 7323
	iB = m.G17
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, fd+67446, b+48)
	a = m.M
	n = d
	o = f
	p = b
	q = 516
	r = g
	s = h
	t = i
	u = e
	v = av
	goto a
b3:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fA = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fA {
		fB = bZ
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fA + 1
	iL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fB = iL
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	Fn9221(m, d+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 2
	cl = b
	cm = fB
	goto V
aG:
	bz = 1
	cX = aA
	goto ae
b4:
	fe = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fe {
		Y = bf
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = fe + 1
	iE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+20))
	Y = iF
b6:
	iG = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	iH = m.G32
	if iG == iH {
		goto b7
	}
	Z = Y
	E = 0
	bg = -2147483647
	bh = hb
S:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = E
	iI = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iJ
	iK = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[260])))
	if ao == 0 {
		fr = Z
		fs = E
		goto b8
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fj {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = fj + 1
b9:
	aP = m.Env.PyObject_Vectorcall(m, Z, bh, bg, ao)
	a = m.M
	if E == 0 {
		goto T
	}
	fk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fk {
		goto T
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fl
	if fl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	fm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fm {
		goto aH
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fn
	if fn != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aH:
	fo = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fo {
		goto aI
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fp
	if fp != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aI:
	if aP != 0 {
		goto ca
	}
	fq = 0
	fr = fq
	fs = fq
b8:
	b1 = d
	b2 = f
	b3 = fr
	b4 = b
	b5 = 516
	b6 = g
	b7 = h
	b8 = i
	b9 = e
	ca = 0
	cb = fs
	goto C
cb:
	fV = e8
	fW = A
	fX = e7
	fY = 0
	goto Z
b0:
	aL = *(*int32)(unsafe.Add(a, uint32(W)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(W)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eZ {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = eZ + 1
cc:
	e0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = e0 + 1
cd:
	bT = 3
	bU = b + 160
	e1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e1 {
		X = aM
		bd = bU
		an = aL
		be = bT
		goto Q
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e2
	if e2 != 0 {
		X = aM
		bd = bU
		an = aL
		be = bT
		goto Q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	X = aM
	bd = bU
	an = aL
	be = bT
	goto Q
b1:
	e8 = 0
	e9 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if e9 < e8 {
		goto cb
	}
	fa = e9
	goto b2
b7:
	aN = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ff {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ff + 1
ce:
	fg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fg {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fg + 1
cf:
	bW = 2
	bX = b + 160
	fh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fh {
		Z = aN
		E = aO
		bg = bW
		bh = bX
		goto S
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fi
	if fi != 0 {
		Z = aN
		E = aO
		bg = bW
		bh = bX
		goto S
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	Z = aN
	E = aO
	bg = bW
	bh = bX
	goto S
ca:
	ft = Fn9365(m, d, aP, b+172)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fu {
		goto aJ
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fv
	if fv != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aJ:
	if ft == 1 {
		goto cg
	}
	if ft != 0 {
		fI = d
		fJ = f
		fK = b
		fL = g
		fM = h
		fN = i
		fO = e
		goto ac
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fy = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fy {
		goto aK
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = fz
	if fz != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto aG
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aA
	bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bi == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	fw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fw {
		goto U
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fx
	if fx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 1
	ck = b
	goto W
aL:
	goto bc
aV:
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ap
	b0 = 0
	bk = m.Env.PyObject_VectorcallMethod(m, iS, b+160, int32(-2147483646), b0)
	a = m.M
	if bk == b0 {
		fH = b0
		goto aL
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fF {
		goto g
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fG
	if fG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto g
af:
	fE = 0
	iQ = m.Env.PyList_Append(m, ap, aQ)
	a = m.M
	if fE <= iQ {
		goto g
	}
	fH = fE
	goto aL
aR:
	iZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(iZ)+84))
	if f0&67108864 == 0 {
		goto ch
	}
	i0 = Fn9359(m, aq, aa)
	a = m.M
	cj = i0
aM:
	if cj == 0 {
		aS = bn
		aT = aR
		goto f
	}
aN:
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = f6
	if f5 == f6 {
		goto y
	}
	bo = f5
	goto aS
ch:
	i1 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+84))
	if -1 < i2 {
		goto p
	}
	if -1 < f0 {
		goto p
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if i3&1073741824 == 0 {
		goto p
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if i4&64 == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aq)+172))
	if cg == 0 {
		goto ci
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if f1 < 1 {
		aS = bn
		aT = aR
		goto f
	}
	f2 = f1
	ch = cg + 16
cj:
	i5 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if i5 == aa {
		goto aN
	}
	f3 = f2 + -1
	if f3 == 0 {
		aS = bn
		aT = aR
		goto f
	}
	f2 = f3
	ch = ch + 4
	goto cj
p:
	i7 = m.Env.PyErr_GivenExceptionMatches(m, aq, aa)
	a = m.M
	cj = i7
	goto aM
ci:
	ci = aq
ck:
	if ci == 0 {
		goto cl
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ci)+128))
	if f4 != aa {
		ci = f4
		goto ck
	}
	goto aN
cl:
	i6 = m.G23
	cj = base.B2i32(aa == i6)
	goto aM
}
func Fn9884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b0, fy, b, fz, a9, ba, b1, fA, fB, G, aS, fC, fD, fE, aT, b2 int32
	var n, aU, b3, fF, fG, b4, c, b5, b6, aV, fH, fI, fJ, b7, b8, b9 int32
	var ca, am, k, fK, cb, bb, fL, fM, fN, fO, an, bc, cc, cd, fP, ce int32
	var fQ, fR, fS, fT, fU, cf, fV, cg, fW, ao, ch, fX, ci, ap, cj, ck int32
	var cl, H, fY, cm, cn, co, cp, cq, cr, bd, aW, cs, fZ, f0, f1, f2 int32
	var ct, f3, be, f4, f5, s, cu, cv, f6, f7, cw, aq, cx, bf, cy, cz int32
	var cA, cB, f8, cC, f9, ga, bg, gb, gc, cD, gd, cE, ge, gf, gg, gh int32
	var bh, cF, cG, cH, gi, gj, gk, gl, gm, cI, gn, gp, t, cJ, cK, gq int32
	var gr, cL, q, cM, bi, cN, cO, cP, gs, gt, cQ, cR, cS, gu, bj, aX int32
	var cT, d, cU, gv, bk, gw, ar, cV, cW, gx, gy, gz, cX, I, bl, cY int32
	var cZ, c0, c1, gA, bm, gB, as, c2, c3, gC, gD, gE, c4, u, c5, c6 int32
	var c7, c8, gF, gG, gH, gI, X, c9, da, gJ, gK, Y, gL, at, bn, db int32
	var bo, dc, dd, de, df, au, dg, bp, bq, br, gM, gN, bs, dh, gO, di int32
	var dj, gP, bt, gQ, av, dk, dl, gR, gS, gT, dm, gU, gV, J, bu, dn int32
	var do, dp, dq, gW, bv, gX, aw, dr, ds, gY, gZ, g0, dt, v, du, dv int32
	var dw, dx, g1, g2, g3, g4, Z, dy, dz, aa, bw, aY, dA, bx, g5, by int32
	var ax, dB, ay, dC, dD, g6, K, dE, dF, dG, g7, bz, g8, az, dH, dI int32
	var g9, ha, hb, dJ, L, dK, dL, dM, dN, dO, dP, dQ, dR, hc, bA, hd int32
	var aA, dS, dT, he, hf, hg, dU, l, dV, bB, hh, aZ, aB, dW, aC, dX int32
	var aD, dY, dZ, hi, E, d0, d1, d2, d3, d4, d5, hj, hk, hl, hm, e int32
	var d6, d7, d8, d9, ea, bC, hn, bD, a0, aE, eb, aF, ec, ed, ho, f int32
	var ee, ef, eg, hp, a1, hq, hr, hs, eh, ht, ei, ej, hu, hv, hw, hx int32
	var ek, el, hy, em, en, hz, eo, hA, ep, hB, eq, hC, hD, hE, hF, hG int32
	var hH, hI, hJ, hK, hL, bE, hM, er, hN, es, et, eu, hO, ev, ew, hP int32
	var hQ, ex, hR, ey, ez, hS, hT, eA, hU, eB, eC, eD, hV, hW, eE, eF int32
	var hX, eG, hY, eH, hZ, eI, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int32
	var w, a2, ia, ib, ic, eJ, id, ie, ig, ih, ii, ij, ik, il, im, in int32
	var io, ip, iq, ir, is, B, C, D, a3, a4, bF, eK, F, eL, eM, eN int32
	var aG, eO, a5, eP, it, iu, ab, iv, aH, bG, eQ, bH, eR, eS, eT, eU int32
	var aI, eV, bI, bJ, bK, iw, ix, bL, eW, iy, eX, iz, iA, aJ, eY, a6 int32
	var eZ, iB, iC, ac, iD, aK, bM, e0, bN, e1, e2, e3, e4, aL, e5, bO int32
	var bP, bQ, iE, iF, bR, e6, iG, e7, iH, iI, aM, e8, a7, e9, iJ, bS int32
	var fa, iK, iL, iM, iN, ad, fb, fc, fd, fe, iO, bT, ff, iP, iQ, fg int32
	var iR, fh, ae, aN, aO, aP, fi, fj, N, af, ag, ah, fk, fl, O, P int32
	var Q, R, S, fm, fn, x, y, z, A, g, h, i, j, fo, T, U int32
	var V, W, ai, aj, ak, al, fp, fq, bU, bV, bW, bX, r, p, o, fr int32
	var fs, a8, ft, fu, fv, aQ, aR int32
	var iS int64
	var iT, iU, fw, bY, iV, fx, bZ, iW float64
	_, _, _, _, _, _, _, _, _ = fE, fJ, f3, gm, hK, h8, ii, in, is
	b0 = 0
	fy = m.G0
	b = fy - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b0
	fz = m.G1
	iS = *(*int64)(unsafe.Add(a, uint32(fz)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iS
	if l3 == b0 {
		goto M
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 < 0 {
		goto f
	}
	if a9 == 0 {
		goto M
	}
	switch l2 {
	case 0:
		goto N
	case 1:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV + 59197
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV + 107070
	fH = m.G16
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, aV+106450, b+112)
	a = m.M
f:
	fv = m.G1
	Fn9839(m, fv+59192, 91, fv+3278)
	a = m.M
	aQ = 0
	aR = b
n:
	m.G0 = aR + 192
	return aQ
c:
	fr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fr {
		goto O
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fs
	if fs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if a8 == 0 {
		aQ = p
		aR = o
		goto n
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ft {
		aQ = p
		aR = o
		goto n
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fu
	if fu != 0 {
		aQ = p
		aR = o
		goto n
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aQ = p
	aR = o
	goto n
x:
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	r = bV
	p = bW
	o = bX
	goto c
o:
	fp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fp {
		r = aj
		p = ak
		o = al
		goto c
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fq
	if fq != 0 {
		r = aj
		p = ak
		o = al
		goto c
	}
	bU = ai
	bV = aj
	bW = ak
	bX = al
	goto x
g:
	if T == 0 {
		r = U
		p = V
		o = W
		goto c
	}
	ai = T
	aj = U
	ak = V
	al = W
	goto o
a:
	fo = m.G1
	Fn9839(m, fo+59192, j, fo+3278)
	a = m.M
	T = g
	U = h
	V = 0
	W = i
	goto g
aV:
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b9 {
		goto P
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ca
	if ca != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	am = 0
	k = Fn9885(m, c, am, am)
	a = m.M
	if k != 0 {
		goto aW
	}
	g = am
	h = c
	i = b
	j = 93
	goto a
aX:
	if G == 0 {
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		goto f
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto f
y:
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aU + 1
	if aU == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aU + 2
Q:
	b3 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = n
	b4 = 0
	c = m.Env.PyObject_VectorcallMethod(m, fG, b+176, int32(-2147483646), b4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b5 {
		goto R
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	if b6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	if c != 0 {
		goto aV
	}
	g = b4
	h = n
	i = b
	j = 92
	goto a
M:
	if l2 != 1 {
		goto aU
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b2 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b2 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aT
	n = aT
	goto y
N:
	fA = m.G1
	fB = Fn9879(m, l3, l1+l2<<2, b+176, b+172, l2, a9, fA+59197)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fB < 0 {
		goto aX
	}
	if l2 != 0 {
		n = G
		goto y
	}
	if G != 0 {
		n = G
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS + 59197
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aS + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS + 107070
	fC = m.G16
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, aS+106450, b+144)
	a = m.M
	goto f
aT:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < b1 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = b1 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ba
	goto N
aW:
	fK = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[265])))
	if k == cb {
		goto S
	}
	bb = 0
	fL = m.G5
	if k == fL {
		ap = bb
		goto p
	}
	fM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fN = m.G33
	if fM != fN {
		goto a0
	}
	fO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fO != 1 {
		ap = bb
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bc = an & 32
	cc = int32(uint32(an)>>2) & 7
	if cc == 1 {
		goto a1
	}
	if cc != 2 {
		goto a2
	}
	if bc == 0 {
		goto a3
	}
	if an&64 != 0 {
		goto a4
	}
	cd = 28
a5:
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(k+cd))))
	ao = fP
q:
	if ao == 35 {
		goto S
	}
	ap = bb
p:
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	if ap == 0 {
		goto a6
	}
	cl = 0
	H = Fn9885(m, c, 1, cl)
	a = m.M
	if H != 0 {
		goto a7
	}
	g = cl
	h = c
	i = b
	j = 95
	goto a
b:
	g = z
	h = x
	i = y
	j = A
	goto a
U:
	x = c
	y = b
	z = d
	A = 99
	goto b
V:
	x = c
	y = b
	z = d
	A = 100
	goto b
z:
	x = c
	y = b
	z = d
	A = 101
	goto b
W:
	x = c
	y = b
	z = d
	A = 105
	goto b
i:
	fm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fm {
		x = O
		y = P
		z = Q
		A = R
		goto b
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fn
	if fn != 0 {
		x = O
		y = P
		z = Q
		A = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	x = O
	y = P
	z = Q
	A = R
	goto b
j:
	fk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fk {
		goto X
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fl
	if fl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	if ah == 0 {
		x = c
		y = b
		z = af
		A = ag
		goto b
	}
	O = c
	P = b
	Q = af
	R = ag
	S = ah
	goto i
r:
	fi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fi {
		goto Y
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fj
	if fj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Y:
	if aN == 0 {
		x = c
		y = b
		z = aO
		A = aP
		goto b
	}
	N = aN
	af = aO
	ag = aP
	ah = 0
	goto j
s:
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[266])))
	ad = Fn9837(m, iN)
	a = m.M
	if ad != 0 {
		goto a8
	}
	x = c
	y = b
	z = d
	A = 103
	goto b
k:
	iJ = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[267])))
	fa = *(*int32)(unsafe.Add(a, uint32(bS)))
	if fa <= 1073741823 {
		goto a9
	}
	T = d
	U = c
	V = bS
	W = b
	goto g
Z:
	iB = m.G5
	iC = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[268])))
	if d == iB {
		goto aa
	}
	iD = m.G5
	if ac == iD {
		goto aa
	}
	if d == ac {
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if aK != bM {
		goto ba
	}
	aL = int32(uint32(aK) >> 3)
bb:
	if aL == 0 {
		goto s
	}
	if aL == 1 {
		goto bc
	}
	e5 = aL<<2 + 8
	bO = d + e5
	bP = aL
	bQ = ac + e5
bd:
	iE = *(*int32)(unsafe.Add(a, uint32(bO)))
	iF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = iE - iF
	if uint32(bP) < 2 {
		aM = bR
		goto ab
	}
	e6 = -4
	if bR == 0 {
		bO = bO + e6
		bP = bP + -1
		bQ = bQ + e6
		goto bd
	}
	aM = bR
ab:
	if aM == 0 {
		goto s
	}
	if aK&2 != 0 {
		goto be
	}
	e8 = aM
bf:
	a7 = e8
A:
	e9 = base.B2i32(0 < a7)
bg:
	if e9 == 0 {
		goto s
	}
	goto k
t:
	it = m.G5
	iu = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[269])))
	if d == it {
		goto ac
	}
	iv = m.G5
	if ab == iv {
		goto ac
	}
	if d == ab {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if aH != bG {
		goto bh
	}
	aI = int32(uint32(aH) >> 3)
bi:
	if aI == 0 {
		goto k
	}
	if aI == 1 {
		goto bj
	}
	eV = aI<<2 + 8
	bI = d + eV
	bJ = aI
	bK = ab + eV
bk:
	iw = *(*int32)(unsafe.Add(a, uint32(bI)))
	ix = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = iw - ix
	if uint32(bJ) < 2 {
		aJ = bL
		goto ad
	}
	eW = -4
	if bL == 0 {
		bI = bI + eW
		bJ = bJ + -1
		bK = bK + eW
		goto bk
	}
	aJ = bL
ad:
	if aJ == 0 {
		goto k
	}
	if aH&2 != 0 {
		goto bl
	}
	eY = aJ
bm:
	a6 = eY
B:
	eZ = base.B2i32(a6 < 1)
bn:
	if eZ != 0 {
		goto k
	}
	goto Z
ae:
	if eP == 0 {
		goto Z
	}
	goto t
u:
	eP = base.B2i32(a5 < 1)
	goto ae
C:
	if aG == 0 {
		goto t
	}
	if at&2 != 0 {
		goto bo
	}
	eO = aG
bp:
	a5 = eO
	goto u
af:
	g = 0
	h = c
	i = b
	j = 109
	goto a
ag:
	eN = 0
	N = K
	af = eN
	ag = 112
	ah = eN
	goto j
ah:
	g = 0
	h = c
	i = b
	j = 113
	goto a
h:
	eL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eL {
		r = c
		p = F
		o = b
		goto c
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eM
	if eM == 0 {
		bU = f
		bV = c
		bW = F
		bX = b
		goto x
	}
	r = c
	p = F
	o = b
	goto c
ai:
	if 1073741823 < bF {
		F = a4
		goto h
	}
	eK = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eK
	if eK != 0 {
		F = a4
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	F = a4
	goto h
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	a4 = e
	bF = a3
	goto ai
l:
	N = f
	af = 0
	ag = 113
	ah = e
	goto j
d:
	ae = B
	aN = 0
	aO = C
	aP = D
	goto r
S:
	ap = 1
	goto p
a0:
	ch = 0
	fX = m.Env.PyObject_RichCompare(m, k, cb, int32(2))
	a = m.M
	ci = Fn9886(m, fX)
	a = m.M
	if ch <= ci {
		ap = ci
		goto p
	}
	B = k
	C = ch
	D = 93
	goto d
a2:
	if bc == 0 {
		goto bq
	}
	if an&64 != 0 {
		goto br
	}
	cf = 28
bs:
	cg = k + cf
bt:
	fW = *(*int32)(unsafe.Add(a, uint32(cg)))
	ao = fW
	goto q
a3:
	fT = *(*int32)(unsafe.Add(a, uint32(k)+28))
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(fT))))
	ao = fU
	goto q
a1:
	if bc == 0 {
		goto bu
	}
	if an&64 != 0 {
		goto bv
	}
	ce = 28
bw:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(k+ce))))
	ao = fQ
	goto q
a4:
	cd = 20
	goto a5
bu:
	fR = *(*int32)(unsafe.Add(a, uint32(k)+28))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	ao = fS
	goto q
bv:
	ce = 20
	goto bw
bq:
	fV = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cg = fV
	goto bt
br:
	cf = 20
	goto bs
E:
	bu = 0
	dn = m.Env.PySequence_Contains(m, J, c)
	a = m.M
	if bu <= dn {
		goto bx
	}
	B = J
	C = bu
	D = 108
	goto d
by:
	gU = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = gU - gV
	goto C
bz:
	B = H
	C = cn
	D = 95
	goto d
a6:
	dj = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[270])))
	bt = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[271])))
	gQ = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gP, bt, gQ)
	a = m.M
	if av == 0 {
		goto bA
	}
	dk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dk {
		J = av
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dk + 1
	J = av
	goto E
a7:
	fY = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[272])))
	if H != cm {
		goto bB
	}
	cp = 0
bC:
	cq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cq {
		goto aj
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cr
	if cr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(bd)+56))
	if cp != 0 {
		goto bD
	}
	if aW == 0 {
		goto bE
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if cs != 0 {
		goto bF
	}
bE:
	fZ = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fZ
	f0 = m.G1
	f1 = m.G16
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	ct = 96
	f3 = m.Env.PyErr_Format(m, f2, f0+71406, b+ct)
	a = m.M
	g = 0
	h = c
	i = b
	j = ct
	goto a
bB:
	cn = 0
	co = m.Env.PyUnicode_Contains(m, cm, H)
	a = m.M
	if co < cn {
		goto bz
	}
	cp = base.B2i32(co != 1)
	goto bC
m:
	cU = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[270])))
	bk = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[273])))
	gw = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gv, bk, gw)
	a = m.M
	if ar == 0 {
		goto bG
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cV {
		I = ar
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cV + 1
	I = ar
ak:
	bl = 0
	cY = m.Env.PySequence_Contains(m, I, d)
	a = m.M
	if bl <= cY {
		goto bH
	}
	N = I
	af = d
	ag = 99
	ah = bl
	goto j
bD:
	if aW == 0 {
		goto bI
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if cH != 0 {
		goto bJ
	}
bI:
	gi = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gi
	gj = m.G1
	gk = m.G16
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, gj+71406, b+80)
	a = m.M
	g = 0
	h = c
	i = b
	j = 98
	goto a
bF:
	be = 96
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[274])))
	s = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, c, f5)
	a = m.M
	if s == 0 {
		g = 0
		h = c
		i = b
		j = be
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cu {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cu + 1
bK:
	cv = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = s
	cw = 0
	aq = m.Env.PyObject_VectorcallMethod(m, f7, b+176, int32(-2147483646), cw)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cx {
		goto F
	}
	bf = cx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		cz = bf
		goto bL
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cy {
		goto F
	}
	cz = cy
bL:
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cA
	if cA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	if aq == 0 {
		g = cw
		h = c
		i = b
		j = be
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	cB = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f8
	cC = b + 180
	f9 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[278])))
	ga = m.G27
	bg = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	if f9 != bg {
		goto bM
	}
	cD = 24
bN:
	gd = m.G27
	cE = *(*int32)(unsafe.Add(a, uint32(gd+cD)))
	if cE == 0 {
		goto al
	}
	ge = m.G27
	gf = m.T0[cE].(func(*base.Module, int32, int32, int32, int32) int32)(m, ge, cC, -2147483646, 0)
	a = m.M
	bh = gf
bO:
	cF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cF {
		goto am
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cG
	if cG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
am:
	if bh != 0 {
		d = bh
		goto m
	}
	g = 0
	h = c
	i = b
	j = be
	goto a
al:
	gg = m.G27
	gh = m.Env.PyObject_VectorcallDict(m, gg, cC, int32(-2147483646), int32(0))
	a = m.M
	bh = gh
	goto bO
bM:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+85)))
	if gb&8 == 0 {
		goto al
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bg)+28))
	cD = gc
	goto bN
bJ:
	cI = 98
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[279])))
	t = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, c, gp)
	a = m.M
	if t == 0 {
		g = 0
		h = c
		i = b
		j = cI
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cJ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cJ + 1
bP:
	cK = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = t
	cL = 0
	q = m.Env.PyObject_VectorcallMethod(m, gr, b+176, int32(-2147483646), cL)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cM {
		goto G
	}
	bi = cM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bi
	if bi != 0 {
		cO = bi
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cN {
		goto G
	}
	cO = cN
bQ:
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cP
	if cP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	if q == 0 {
		g = cL
		h = c
		i = b
		j = cI
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gt = m.G27
	if gs != gt {
		goto bR
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if cQ <= 1073741823 {
		goto bS
	}
	d = q
	goto m
an:
	if 1073741823 < bj {
		d = aX
		goto m
	}
	cT = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cT
	if cT != 0 {
		d = aX
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = aX
	goto m
bR:
	cS = m.Env.PyNumber_Long(m, q)
	a = m.M
	if cS != 0 {
		goto bT
	}
	B = q
	C = 0
	D = 98
	goto d
bS:
	cR = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = cR
	bj = cR
	aX = q
	goto an
bT:
	gu = *(*int32)(unsafe.Add(a, uint32(q)))
	bj = gu
	aX = cS
	goto an
bG:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bU
	}
	gx = m.G20
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_GivenExceptionMatches(m, cW, gy)
	a = m.M
	if gz == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	cX = Fn9845(m, bk)
	a = m.M
	if cX == 0 {
		goto U
	}
	I = cX
	goto ak
bH:
	cZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cZ {
		goto ao
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c0
	if c0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	if cY != 1 {
		goto bV
	}
	c1 = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[270])))
	bm = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[273])))
	gB = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, gA, bm, gB)
	a = m.M
	if as == 0 {
		goto bW
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c2 {
		u = as
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = c2 + 1
	u = as
ap:
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+52))
	c7 = *(*int32)(unsafe.Add(a, uint32(c5)+56))
	if c7 == 0 {
		goto aq
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if c8 == 0 {
		goto aq
	}
	gF = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, u, d)
	a = m.M
	X = gF
ar:
	if X != 0 {
		goto bX
	}
	N = u
	af = d
	ag = 100
	ah = bl
	goto j
bV:
	gJ = m.G5
	gK = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[280])))
	if d == gJ {
		goto as
	}
	gL = m.G5
	if Y == gL {
		goto as
	}
	if Y == d {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if at != bn {
		goto bY
	}
	au = int32(uint32(at) >> 3)
bZ:
	if au == 0 {
		goto t
	}
	if au == 1 {
		goto by
	}
	dg = au<<2 + 8
	bp = Y + dg
	bq = au
	br = d + dg
b0:
	gM = *(*int32)(unsafe.Add(a, uint32(bp)))
	gN = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = gM - gN
	if uint32(bq) < 2 {
		aG = bs
		goto C
	}
	dh = -4
	if bs == 0 {
		bp = bp + dh
		bq = bq + -1
		br = br + dh
		goto b0
	}
	aG = bs
	goto C
bW:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto b1
	}
	gC = m.G20
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, c3, gD)
	a = m.M
	if gE == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	c4 = Fn9845(m, bm)
	a = m.M
	if c4 == 0 {
		goto V
	}
	u = c4
	goto ap
aq:
	if c6 == 0 {
		goto b2
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	if gG != 0 {
		gH = Fn9887(m, u, d)
		a = m.M
		X = gH
		goto ar
	}
b2:
	gI = Fn9888(m, u, d)
	a = m.M
	X = gI
	goto ar
bX:
	c9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(c9 <= 1073741823) {
		ai = d
		aj = c
		ak = X
		al = b
		goto o
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = da
	if da != 0 {
		ai = d
		aj = c
		ak = X
		al = b
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	ai = d
	aj = c
	ak = X
	al = b
	goto o
as:
	gO = m.Env.PyObject_RichCompare(m, Y, d, int32(1))
	a = m.M
	di = Fn9886(m, gO)
	a = m.M
	if 0 <= di {
		eP = di
		goto ae
	}
	goto z
bY:
	db = 3
	bo = at & db
	dc = bn & db
	if !(uint32(bo) <= uint32(dc)) {
		a5 = -1
		goto u
	}
	if !(uint32(dc) <= uint32(bo)) {
		a5 = 1
		goto u
	}
	dd = 3
	de = int32(uint32(at) >> (uint(dd) % 32))
	df = (de - int32(uint32(bn)>>(uint(dd)%32))) * (1 - bo)
	if df != 0 {
		a5 = df
		goto u
	}
	au = de
	goto bZ
bA:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto at
	}
	gR = m.G20
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_GivenExceptionMatches(m, dl, gS)
	a = m.M
	if gT != 0 {
		goto b3
	}
	g = am
	h = c
	i = b
	j = 108
	goto a
at:
	dm = Fn9845(m, bt)
	a = m.M
	if dm != 0 {
		J = dm
		goto E
	}
	g = am
	h = c
	i = b
	j = 108
	goto a
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bx:
	do = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < do {
		goto au
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dp
	if dp != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	if dn != 1 {
		goto b4
	}
	dq = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[270])))
	bv = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[271])))
	gX = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, gW, bv, gX)
	a = m.M
	if aw == 0 {
		goto b5
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dr {
		v = aw
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dr + 1
	v = aw
av:
	du = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+52))
	dw = *(*int32)(unsafe.Add(a, uint32(du)+56))
	if dw == 0 {
		goto aw
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	if dx == 0 {
		goto aw
	}
	g1 = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, v, c)
	a = m.M
	Z = g1
ax:
	if Z != 0 {
		goto b6
	}
	B = v
	C = bu
	D = 109
	goto d
b4:
	aa = 0
	bw = m.Env.PyObject_Size(m, c)
	a = m.M
	if bw != -1 {
		goto b7
	}
	g = aa
	h = c
	i = b
	j = 111
	goto a
b5:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto b8
	}
	gY = m.G20
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_GivenExceptionMatches(m, ds, gZ)
	a = m.M
	if g0 == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	dt = Fn9845(m, bv)
	a = m.M
	if dt == 0 {
		goto af
	}
	v = dt
	goto av
aw:
	if dv == 0 {
		goto b9
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	if g2 != 0 {
		g3 = Fn9887(m, v, c)
		a = m.M
		Z = g3
		goto ax
	}
b9:
	g4 = Fn9888(m, v, c)
	a = m.M
	Z = g4
	goto ax
b6:
	dy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dy {
		r = c
		p = Z
		o = b
		goto c
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dz
	if dz == 0 {
		bU = v
		bV = c
		bW = Z
		bX = b
		goto x
	}
	r = c
	p = Z
	o = b
	goto c
b7:
	if bw < 3 {
		goto ay
	}
	aY = bw + 1
ca:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dA)+56))
	if bx == 0 {
		goto az
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if g5 == 0 {
		goto az
	}
	by = 112
	ax = m.Env.PyLong_FromSsize_t(m, aY+-2)
	a = m.M
	if ax == 0 {
		g = aa
		h = c
		i = b
		j = by
		goto a
	}
	dB = m.G5
	ay = m.Env.PySlice_New(m, dB, ax, dB)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dC {
		goto aA
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dD
	if dD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aA:
	if ay == 0 {
		g = aa
		h = c
		i = b
		j = by
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	K = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dE {
		goto aB
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dF
	if dF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	if K == 0 {
		g = aa
		h = c
		i = b
		j = by
		goto a
	}
	dG = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[270])))
	bz = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[271])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, g7, bz, g8)
	a = m.M
	if az == 0 {
		goto cb
	}
	dH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dH {
		L = az
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dH + 1
	L = az
aC:
	dK = 0
	dL = m.Env.PySequence_Contains(m, L, K)
	a = m.M
	if dK <= dL {
		goto cc
	}
	ae = L
	aN = K
	aO = dK
	aP = 112
	goto r
aD:
	io = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = io
	ip = m.G1
	iq = m.G16
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_Format(m, ir, ip+71406, b+16)
	a = m.M
	B = l
	C = 0
	D = 113
	goto d
az:
	ij = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ij
	ik = m.G1
	il = m.G16
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, ik+71406, b)
	a = m.M
	g = aa
	h = c
	i = b
	j = 112
	goto a
aE:
	id = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = id
	ie = m.G1
	ig = m.G16
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, ie+71406, b+32)
	a = m.M
	O = c
	P = b
	Q = 0
	R = 113
	S = e
	goto i
ay:
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[281])))
	eJ = m.Env.PyNumber_Add(m, ic, c)
	a = m.M
	if eJ != 0 {
		r = c
		p = eJ
		o = b
		goto c
	}
	g = aa
	h = c
	i = b
	j = 115
	goto a
cd:
	dR = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[270])))
	bA = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[271])))
	hd = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bA, hd)
	a = m.M
	if aA == 0 {
		goto ce
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dS {
		l = aA
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dS + 1
	l = aA
aF:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dV)+56))
	if bB == 0 {
		goto aD
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if hh == 0 {
		goto aD
	}
	aZ = 113
	aB = 0
	dW = aY + -2
	aC = m.Env.PyLong_FromSsize_t(m, dW)
	a = m.M
	if aC == aB {
		B = l
		C = aB
		D = aZ
		goto d
	}
	dX = m.G5
	aD = m.Env.PySlice_New(m, dX, aC, dX)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dY {
		goto aG
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dZ
	if dZ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aG:
	if aD == 0 {
		B = l
		C = aB
		D = aZ
		goto d
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	E = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d0 {
		goto aH
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d1
	if d1 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aH:
	if E == 0 {
		B = l
		C = aB
		D = aZ
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+52))
	d4 = *(*int32)(unsafe.Add(a, uint32(d2)+56))
	if d4 == 0 {
		goto aI
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	if d5 == 0 {
		goto aI
	}
	hj = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, l, E)
	a = m.M
	e = hj
aJ:
	if e == 0 {
		ae = l
		aN = E
		aO = aB
		aP = aZ
		goto r
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d6 {
		goto aK
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d7
	if d7 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aK:
	d8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d8 {
		goto aL
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d9
	if d9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aL:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(ea)+56))
	if bC == 0 {
		goto aE
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if hn == 0 {
		goto aE
	}
	bD = 113
	a0 = 0
	aE = m.Env.PyLong_FromSsize_t(m, dW)
	a = m.M
	if aE == a0 {
		O = c
		P = b
		Q = a0
		R = bD
		S = e
		goto i
	}
	eb = m.G5
	aF = m.Env.PySlice_New(m, aE, eb, eb)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ec {
		goto aM
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ed
	if ed != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aM:
	if aF == 0 {
		O = c
		P = b
		Q = a0
		R = bD
		S = e
		goto i
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	f = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ee {
		goto aN
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ef
	if ef != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aN:
	if f == 0 {
		O = c
		P = b
		Q = a0
		R = bD
		S = e
		goto i
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hp = m.G25
	if eg != hp {
		goto cf
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hq = m.G25
	if a1 != hq {
		goto cg
	}
	iT = *(*float64)(unsafe.Add(a, uint32(f)+8))
	iU = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hr = m.Env.PyFloat_FromDouble(m, base.F64_add(iT, iU))
	a = m.M
	w = hr
e:
	if w == 0 {
		goto l
	}
	a2 = w
H:
	ia = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = a2
	bF = ia
	goto ai
cb:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto ch
	}
	g9 = m.G20
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_GivenExceptionMatches(m, dI, ha)
	a = m.M
	if hb == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	dJ = Fn9845(m, bz)
	a = m.M
	if dJ == 0 {
		goto ag
	}
	L = dJ
	goto aC
cc:
	dM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dM {
		goto aO
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dN
	if dN != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aO:
	dO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dO {
		goto aP
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dP
	if dP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aP:
	if dL == 1 {
		goto cd
	}
	dQ = aY + -1
	if dQ < 4 {
		goto ay
	}
	aY = dQ
	goto ca
ce:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto ci
	}
	he = m.G20
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, dT, hf)
	a = m.M
	if hg == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	dU = Fn9845(m, bA)
	a = m.M
	if dU == 0 {
		goto ah
	}
	l = dU
	goto aF
aI:
	if d3 == 0 {
		goto cj
	}
	hk = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	if hk != 0 {
		hl = Fn9887(m, l, E)
		a = m.M
		e = hl
		goto aJ
	}
cj:
	hm = Fn9888(m, l, E)
	a = m.M
	e = hm
	goto aJ
cf:
	hL = m.G27
	if eg != hL {
		goto ck
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hM = m.G27
	if bE != hM {
		goto cl
	}
	er = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(er) {
		goto cm
	}
	hN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	es = hN * (1 - er&3)
	if es != 0 {
		goto cn
	}
	et = *(*int32)(unsafe.Add(a, uint32(f)))
	if et < 1073741824 {
		eD = et
		goto aQ
	}
	a2 = f
	goto H
cg:
	hs = m.G27
	if a1 != hs {
		goto co
	}
	eh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(eh) {
		goto cp
	}
	ht = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ei = ht * (1 - eh&3)
	if ei != 0 {
		goto cq
	}
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	if ej <= 1073741823 {
		goto cr
	}
	F = e
	goto h
co:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+87)))
	if hw&1 == 0 {
		goto I
	}
	hx = m.G25
	ek = *(*int32)(unsafe.Add(a, uint32(hx)+48))
	if ek == 0 {
		goto I
	}
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	if el == 0 {
		goto I
	}
	hy = m.T0[el].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	w = hy
	goto e
J:
	iV = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hv = m.Env.PyFloat_FromDouble(m, base.F64_add(bY, iV))
	a = m.M
	w = hv
	goto e
cq:
	bY = base.F64_convert_i32_s(ei)
	goto J
cp:
	fw = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	if base.F64_ne(fw, float64(-1)) != 0 {
		bY = fw
		goto J
	}
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		bY = float64(-1)
		goto J
	}
	goto l
cr:
	a3 = ej + 1
	goto D
I:
	em = *(*int32)(unsafe.Add(a, uint32(a1)+48))
	if em == 0 {
		goto v
	}
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	if en == 0 {
		goto v
	}
	hz = m.G39
	eo = m.T0[en].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	if hz != eo {
		w = eo
		goto e
	}
	hA = m.G39
	ep = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < ep {
		goto v
	}
	hB = m.G39
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = eq
	if eq != 0 {
		goto v
	}
	hC = m.G39
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 43
	hD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hE
	hH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 176
	hI = m.G16
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, hH+106850, b+48)
	a = m.M
	goto l
ck:
	h9 = m.Env.PyNumber_Add(m, e, f)
	a = m.M
	w = h9
	goto e
K:
	eE = *(*int32)(unsafe.Add(a, uint32(bE)+48))
	if eE == 0 {
		goto w
	}
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	if eF == 0 {
		goto w
	}
	hX = m.G39
	eG = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	if hX != eG {
		w = eG
		goto e
	}
	hY = m.G39
	eH = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < eH {
		goto w
	}
	hZ = m.G39
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = eI
	if eI != 0 {
		goto w
	}
	h0 = m.G39
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 43
	h1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h2
	h5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 176
	h6 = m.G16
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, h5+106850, b+64)
	a = m.M
	goto l
L:
	iW = *(*float64)(unsafe.Add(a, uint32(f)+8))
	hW = m.Env.PyFloat_FromDouble(m, base.F64_add(bZ, iW))
	a = m.M
	w = hW
	goto e
cs:
	bZ = base.F64_convert_i32_s(eB)
	goto L
ct:
	fx = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(fx, float64(-1)) != 0 {
		bZ = fx
		goto L
	}
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV != 0 {
		goto l
	}
	bZ = float64(-1)
	goto L
aQ:
	*(*int32)(unsafe.Add(a, uint32(f))) = eD + 1
	a2 = f
	goto H
cl:
	hT = m.G25
	if bE != hT {
		goto K
	}
	eA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(eA) {
		goto ct
	}
	hU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eB = hU * (1 - eA&3)
	if eB != 0 {
		goto cs
	}
	eC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= eC {
		a2 = f
		goto H
	}
	eD = eC
	goto aQ
aR:
	hR = m.G27
	ey = *(*int32)(unsafe.Add(a, uint32(hR)+48))
	if ey == 0 {
		goto K
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	if ez == 0 {
		goto K
	}
	hS = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	w = hS
	goto e
cm:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if hQ&1 == 0 {
		goto aR
	}
	ex = *(*int32)(unsafe.Add(a, uint32(e)))
	if ex <= 1073741823 {
		goto cu
	}
	F = e
	goto h
cn:
	eu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(eu) {
		goto aR
	}
	hO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ev = hO * (1 - eu&3)
	if ev != 0 {
		goto cv
	}
	ew = *(*int32)(unsafe.Add(a, uint32(e)))
	if ew <= 1073741823 {
		goto cw
	}
	F = e
	goto h
cv:
	hP = m.Env.PyLong_FromSsize_t(m, ev+es)
	a = m.M
	w = hP
	goto e
cw:
	a3 = ew + 1
	goto D
cu:
	a3 = ex + 1
	goto D
bo:
	eO = 0 - aG
	goto bp
bj:
	iz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iA = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	aJ = iz - iA
	goto ad
ac:
	iy = m.Env.PyObject_RichCompare(m, d, ab, int32(1))
	a = m.M
	eX = Fn9886(m, iy)
	a = m.M
	if eX < 0 {
		goto z
	}
	eZ = eX
	goto bn
bh:
	eQ = 3
	bH = aH & eQ
	eR = bG & eQ
	if !(uint32(bH) <= uint32(eR)) {
		a6 = -1
		goto B
	}
	if !(uint32(eR) <= uint32(bH)) {
		a6 = 1
		goto B
	}
	eS = 3
	eT = int32(uint32(aH) >> (uint(eS) % 32))
	eU = (eT - int32(uint32(bG)>>(uint(eS)%32))) * (1 - bH)
	if eU != 0 {
		a6 = eU
		goto B
	}
	aI = eT
	goto bi
bl:
	eY = 0 - aJ
	goto bm
bc:
	iH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iI = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	aM = iH - iI
	goto ab
aa:
	iG = m.Env.PyObject_RichCompare(m, d, ac, int32(4))
	a = m.M
	e7 = Fn9886(m, iG)
	a = m.M
	if e7 < 0 {
		goto z
	}
	e9 = e7
	goto bg
ba:
	e0 = 3
	bN = aK & e0
	e1 = bM & e0
	if !(uint32(bN) <= uint32(e1)) {
		a7 = -1
		goto A
	}
	if !(uint32(e1) <= uint32(bN)) {
		a7 = 1
		goto A
	}
	e2 = 3
	e3 = int32(uint32(aK) >> (uint(e2) % 32))
	e4 = (e3 - int32(uint32(bM)>>(uint(e2)%32))) * (1 - bN)
	if e4 != 0 {
		a7 = e4
		goto A
	}
	aL = e3
	goto bb
be:
	e8 = 0 - aM
	goto bf
a9:
	*(*int32)(unsafe.Add(a, uint32(bS))) = fa + 1
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[267])))
	T = d
	U = c
	V = iL
	W = b
	goto g
a8:
	fb = 0
	fc = m.Env.PySequence_Contains(m, ad, d)
	a = m.M
	if !(fb <= fc) {
		ae = ad
		aN = fb
		aO = d
		aP = 103
		goto r
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fd {
		goto aS
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fe
	if fe != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aS:
	if fc != 1 {
		goto cx
	}
	iO = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[282])))
	ff = *(*int32)(unsafe.Add(a, uint32(bT)))
	if ff <= 1073741823 {
		goto cy
	}
	T = d
	U = c
	V = bT
	W = b
	goto g
cx:
	fg = Fn9889(m, d)
	a = m.M
	if fg != -1 {
		goto cz
	}
	iR = m.Env.PyErr_Occurred(m)
	a = m.M
	if iR != 0 {
		goto W
	}
cz:
	fh = m.Env.PyUnicode_FromOrdinal(m, fg)
	a = m.M
	if fh == 0 {
		goto W
	}
	T = d
	U = c
	V = fh
	W = b
	goto g
cy:
	*(*int32)(unsafe.Add(a, uint32(bT))) = ff + 1
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[282])))
	T = d
	U = c
	V = iQ
	W = b
	goto g
}
func Fn10265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fj, b, ay, fk, az, bQ, a3, bR, a4, bS, a5, bT, a6, bU, a7, bV int32
	var a8, bW, a9, fl, fm, ba, bX, bb, bY, bc, bZ, bd, b0, be, b1, bf int32
	var b2, aA, fn, fo, fp, bg, fq, fr, b3, bh, b4, bi, fs, b5, b6, bj int32
	var N, O, ft, fu, fv, fw, b7, i, r, fx, b8, c, g, b9, ca, cb int32
	var cc, aB, cd, fy, ce, cf, G, fz, fA, cg, ch, ci, cj, H, ck, fB int32
	var ai, fC, fD, fE, fF, fG, s, cl, cm, fH, fI, cn, aj, aC, co, bk int32
	var cp, cq, cr, bl, bm, bn, aD, cs, d, e, bo, fJ, fK, ct, cu, cv int32
	var fL, fM, fN, aE, fO, fP, cw, cx, cy, fQ, fR, fS, fT, cz, fU, cA int32
	var fV, fW, A, ak, fX, fY, aF, bp, cB, cC, cD, cE, al, P, cF, cG int32
	var am, cH, cI, cJ, cK, cL, cM, bq, cN, cO, br, fZ, f0, cP, cQ, f1 int32
	var f2, cR, f3, cS, f4, cT, cU, cV, f5, f6, cW, j, cX, cY, f7, f8 int32
	var cZ, f9, ga, c0, gb, c1, gc, gd, I, c2, ge, gf, c3, gg, gh, c4 int32
	var gi, gj, c5, c6, c7, gk, bs, gl, c8, gm, gn, gp, gq, Q, c9, gr int32
	var gs, aG, gt, gu, an, da, db, gv, gw, dc, dd, gx, de, gy, gz, df int32
	var gA, dg, gB, gC, dh, gD, di, gE, gF, B, ao, bt, gG, gH, gI, dj int32
	var gJ, dk, gK, gL, gM, gN, bu, dl, gO, gP, gQ, gR, gS, gT, gU, gV int32
	var bv, gW, gX, dm, aH, dn, do, dp, gY, gZ, dq, dr, ds, dt, g0, g1 int32
	var du, g2, E, dv, g3, dw, g4, g5, aI, dx, dy, dz, dA, bw, g6, dB int32
	var g7, dC, dD, g8, dE, g9, dF, ha, dG, dH, dI, bx, by, bz, h, f int32
	var dJ, hb, dK, hc, hd, he, dL, hf, hg, dM, hh, dN, dO, dP, dQ, J int32
	var dR, dS, hi, hj, bA, bB, dT, dU, hk, aJ, aK, ap, bC, bD, bE, bF int32
	var dV, R, S, dW, dX, dY, K, dZ, d0, bG, t, u, hl, bH, d1, d2 int32
	var bI, d3, d4, d5, hm, hn, aq, d6, d7, d8, d9, ea, eb, ho, hp, bJ int32
	var hq, hr, C, ec, hs, ht, T, ar, ed, ee, bK, bL, ef, eg, L, aL int32
	var as, aM, hu, hv, eh, ei, ej, ek, bM, el, em, at, en, hw, F, eo int32
	var hx, hy, aN, ep, eq, er, es, et, eu, ev, ew, ex, bN, v, w, x int32
	var y, z, k, l, n, o, p, q, ey, U, V, D, W, X, Y, Z int32
	var aa, ab, aO, ez, eA, aP, eB, eC, eD, eE, eF, ac, ad, ae, af, ag int32
	var au, av, ah, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var eT, aQ, eU, eV, aR, eW, eX, aS, eY, eZ, aT, e0, e1, aU, e2, e3 int32
	var aV, e4, e5, aw, aW, hz, hA, hB, aX, e6, e7, aY, e8, e9, aZ, fa int32
	var fb, a0, fc, fd, a1, fe, ff, a2, fg, fh, fi, ax int32
	var bO, hC, hD, hE, bP int64
	_, _, _, _ = fp, fz, he, hB
	fj = m.G0
	b = fj - 160
	m.G0 = b
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	ay = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fk
	hC = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hE
	if l3 == 0 {
		goto M
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto g
	}
	if az == 0 {
		goto M
	}
	bQ = l1 + l2<<2
	switch l2 {
	case 0:
		goto az
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	case 5:
		goto R
	case 6:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA + 8373
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA + 29262
	fn = m.G16
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, aA+106450, b+16)
	a = m.M
h:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aY == 0 {
		goto l
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e8 {
		goto l
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e9
	if e9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aZ == 0 {
		goto m
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fa {
		goto m
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fb
	if fb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a0 == 0 {
		goto n
	}
	fc = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fc {
		goto n
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fd
	if fd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a1 == 0 {
		goto o
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fe {
		goto o
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ff
	if ff != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a2 == 0 {
		goto p
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fg {
		goto p
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fh
	if fh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
p:
	fi = m.G1
	Fn10023(m, fi+8346, 1400, fi+1036)
	a = m.M
	ax = 0
i:
	m.G0 = b + 160
	return ax
g:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aX == 0 {
		goto h
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e6 {
		goto h
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e7
	if e7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 6
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW + 8373
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW + 29262
	hz = m.G16
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, aW+106450, b+48)
	a = m.M
	goto g
aC:
	aw = O + 2
	goto e
aD:
	aw = O + 3
	goto e
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+132))
	r = *(*int32)(unsafe.Add(a, uint32(b)+128))
	fx = *(*int32)(unsafe.Add(a, uint32(b)+120))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ca + 1
aE:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cb + 1
aF:
	cc = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[287])))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[288])))
	if cd < 1 {
		goto S
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if fy != 28 {
		goto S
	}
	ce = m.G1
	cf = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[288]))) = cf
	G = *(*int32)(unsafe.Add(a, uint32(ce+1010020+cf<<2)+2852))
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = 0
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = bP
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(G))) = bP
	fz = m.Env.PyObject_Init(m, G, aB)
	a = m.M
	m.Env.PyObject_GC_Track(m, G)
	a = m.M
	H = G
aG:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = r
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ck {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ck + 1
aH:
	fB = m.G2
	ai = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[289])))
	fD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[290])))
	fE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[291])))
	fF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[292])))
	fG = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[293])))
	s = Fn10233(m, fC, fB+5693, fD, H, fE, fF, fG)
	a = m.M
	if s == 0 {
		aj = H
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cl {
		goto T
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	if cm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	fH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fI = m.G45
	if fH != fI {
		goto aI
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if cn <= 1073741823 {
		goto aJ
	}
	d = s
r:
	e = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	if e != 0 {
		goto aK
	}
	dW = d
	dX = 0
	dY = 1403
aL:
	v = 0
	w = dW
	x = dX
	y = dY
	z = i
b:
	k = 0
	l = v
	n = w
	o = x
	p = y
	q = z
a:
	ey = 0
	U = k
	V = l
	D = ey
	W = n
	X = o
	Y = g
	Z = p
	aa = q
	ab = ey
f:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aO == 0 {
		goto s
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ez {
		goto s
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eA
	if eA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
s:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aP == 0 {
		goto t
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eB {
		goto t
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eC
	if eC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
t:
	if D == 0 {
		goto u
	}
	eD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eD {
		goto u
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eE
	if eE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	eF = m.G1
	Fn10023(m, eF+8346, Z, eF+1036)
	a = m.M
	ac = U
	ad = V
	ae = 0
	af = W
	ag = X
	au = Y
	av = aa
	ah = ab
U:
	if af == 0 {
		goto v
	}
	eG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eG {
		goto v
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eH
	if eH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
v:
	if ag == 0 {
		goto w
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eI {
		goto w
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eJ
	if eJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
w:
	if ad == 0 {
		goto x
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eK {
		goto x
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eL
	if eL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	if ac == 0 {
		goto y
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eM {
		goto y
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eN
	if eN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if ah == 0 {
		goto z
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eO {
		goto z
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eP
	if eP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
z:
	eQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eQ {
		goto V
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eR
	if eR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
V:
	eS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eS {
		goto W
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eT
	if eT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aQ == 0 {
		goto A
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eU {
		goto A
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eV
	if eV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
A:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aR == 0 {
		goto B
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eW {
		goto B
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eX
	if eX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
B:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aS == 0 {
		goto C
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eY {
		goto C
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eZ
	if eZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
C:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aT == 0 {
		goto D
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e0 {
		goto D
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e1
	if e1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
D:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aU == 0 {
		goto E
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e2 {
		goto E
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e3
	if e3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
E:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aV == 0 {
		ax = ae
		goto i
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e4 {
		ax = ae
		goto i
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e5
	if e5 != 0 {
		ax = ae
		goto i
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	ax = ae
	goto i
X:
	b3 = (2 - l2) & 3
	if b3 == 0 {
		bj = l2
		goto aM
	}
	bh = b + 112 + l2<<2
	b4 = b3
	bi = l2
aN:
	fs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if fs == 0 {
		aw = bi
		goto e
	}
	b5 = bi + 1
	b6 = b4 + -1
	if b6 != 0 {
		bh = bh + 4
		b4 = b6
		bi = b5
		goto aN
	}
	bj = b5
aM:
	if uint32(l2+-3) < 3 {
		goto j
	}
	N = b + 112 + bj<<2
	O = bj
aO:
	ft = *(*int32)(unsafe.Add(a, uint32(N)))
	if ft == 0 {
		aw = O
		goto e
	}
	fu = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if fu != 0 {
		goto aP
	}
	aw = O + 1
	goto e
az:
	bg = 0
	fq = m.G1
	fr = Fn10124(m, l3, bQ, b+80, bg, b+112, l2, az, fq+8373, bg)
	a = m.M
	if fr < bg {
		goto g
	}
	goto X
M:
	if l2 != 6 {
		goto aB
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bX {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bX + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bY {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bY + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bZ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bZ + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b0 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b1 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b1 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b2 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b2 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	goto j
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bW {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bW + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	a9 = 0
	fl = m.G1
	fm = Fn10124(m, l3, bQ, b+80, a9, b+112, l2, az, fl+8373, a9)
	a = m.M
	if fm < a9 {
		goto g
	}
	if 5 < uint32(l2) {
		goto j
	}
	goto X
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bV {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bV + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	goto N
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bU {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bU + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a6
	goto O
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bT {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bT + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	goto P
R:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bS {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bS + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	goto Q
aA:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bR {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bR + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a3
	goto R
aP:
	fv = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if fv == 0 {
		goto aC
	}
	fw = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if fw == 0 {
		goto aD
	}
	b7 = O + 4
	if b7 != 6 {
		N = N + 16
		O = b7
		goto aO
	}
	goto j
F:
	v = bN
	w = d
	x = e
	y = 1409
	z = i
	goto b
Y:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	t = bG
	u = bG
a2:
	hl = Fn10006(m, K, d0, b+148, b+152, b+156, dZ)
	a = m.M
	switch hl + 1 {
	case 0:
		U = t
		V = h
		D = K
		W = d
		X = e
		Y = g
		Z = 1438
		aa = f
		ab = u
		goto f
	case 1:
		goto a3
	default:
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if t == 0 {
		goto G
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d1 {
		goto G
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d2
	if d2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if u == 0 {
		goto H
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d3 {
		goto H
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d4
	if d4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d5 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d5 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, hn, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aq
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d6 {
		goto Z
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d7
	if d7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if aq != 0 {
		goto a5
	}
	U = bH
	V = h
	D = K
	W = d
	X = e
	Y = g
	Z = 1439
	aa = f
	ab = bI
	goto f
aa:
	K = J
	dZ = dQ
	d0 = 0
	goto Y
d:
	dW = R
	dX = 0
	dY = S
	goto aL
a6:
	bE = 1402
	bF = 0
	if 1073741823 < bm {
		R = bF
		S = bE
		goto d
	}
	dV = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dV
	if dV != 0 {
		R = bF
		S = bE
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	R = bF
	S = bE
	goto d
ab:
	if 1073741823 < bn {
		d = aD
		goto r
	}
	cs = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cs
	if cs != 0 {
		d = aD
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = aD
	goto r
aI:
	bl = m.Env.PyFrozenSet_New(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if bl == 0 {
		goto a6
	}
	bn = bm
	aD = bl
	goto ab
aJ:
	cr = cn + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = cr
	bn = cr
	aD = s
	goto ab
q:
	aC = 1402
	co = m.G1
	Fn10023(m, co+33966, aC, co+1036)
	a = m.M
	bk = 0
	cp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cp {
		R = bk
		S = aC
		goto d
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cq
	if cq != 0 {
		R = bk
		S = aC
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	R = bk
	S = aC
	goto d
S:
	fA = *(*int32)(unsafe.Add(a, uint32(aB)+152))
	cg = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, aB, 0)
	a = m.M
	if cg != 0 {
		H = cg
		goto aG
	}
	ch = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ci {
		aj = ch
		goto q
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = ci + 1
	aj = cj
	goto q
aK:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bo
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[295])))
	ct = m.Env.PySequence_Contains(m, d, fK)
	a = m.M
	if !(bo <= ct) {
		v = bo
		w = d
		x = e
		y = 1404
		z = i
		goto b
	}
	if ct != 1 {
		goto a7
	}
	cu = 0
	cv = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[296])))
	fM = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[297])))
	fN = m.Env.PyDict_SetItem(m, e, fL, fM)
	a = m.M
	if !(cu <= fN) {
		v = cu
		w = d
		x = e
		y = 1405
		z = i
		goto b
	}
a7:
	aE = 0
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[298])))
	cw = m.Env.PySequence_Contains(m, d, fP)
	a = m.M
	if !(aE <= cw) {
		v = aE
		w = d
		x = e
		y = 1406
		z = i
		goto b
	}
	if cw != 1 {
		goto a8
	}
	cx = 0
	cy = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[299])))
	fR = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[297])))
	fS = m.Env.PyDict_SetItem(m, e, fQ, fR)
	a = m.M
	if !(cx <= fS) {
		k = cx
		l = 0
		n = d
		o = e
		p = 1407
		q = i
		goto a
	}
a8:
	fT = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[300])))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fU)+72))
	if cA == 0 {
		goto a9
	}
	fV = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	A = fV
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = A
	if A == 0 {
		bN = aE
		goto F
	}
	ak = m.Env.PyDict_Copy(m, e)
	a = m.M
	if ak == 0 {
		bN = aE
		goto F
	}
	fX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fY = m.G32
	if fX == fY {
		goto bb
	}
	al = A
	P = 0
	cF = b + 84
	cG = -2147483646
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	am = m.Env.PyObject_VectorcallDict(m, al, cF, cG, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = am
	if P == 0 {
		goto I
	}
	cH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cH {
		goto I
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cI
	if cI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
I:
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cJ {
		goto ac
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cK
	if cK != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cL {
		goto ad
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cM
	if cM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ad:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bq
	if am == bq {
		bN = bq
		goto F
	}
	cN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cN {
		goto ae
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cO
	if cO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ae:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = br
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[301])))
	cP = m.Env.PySequence_Contains(m, d, f0)
	a = m.M
	if br <= cP {
		goto bd
	}
	v = br
	w = d
	x = e
	y = 1418
	z = i
	goto b
a9:
	fW = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	A = fW
	goto ba
bb:
	aF = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cB {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cB + 1
be:
	cC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cC {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cC + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cD {
		goto af
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cE
	if cE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	al = aF
	P = bp
	cF = b + 80
	cG = 3
	goto bc
bd:
	if cP != 0 {
		goto bg
	}
	cQ = 0
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[302])))
	cR = m.Env.PySequence_Contains(m, d, f2)
	a = m.M
	if cQ <= cR {
		goto bh
	}
	v = cQ
	w = d
	x = e
	y = 1422
	z = i
	goto b
c:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dJ
	hb = m.G5
	if r != hb {
		goto bi
	}
	dK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dK + 21344
	hc = m.G4
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_Format(m, hd, dK+106710, b)
	a = m.M
	k = dJ
	l = h
	n = d
	o = e
	p = 1438
	q = f
	goto a
J:
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	h = bx
	f = bz
	goto c
bg:
	g8 = m.G14
	dE = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < dE {
		goto bj
	}
	g9 = m.G14
	*(*int32)(unsafe.Add(a, uint32(g9))) = dE + 1
bj:
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	ha = m.G14
	if dF <= 1073741823 {
		goto bk
	}
	h = 0
	f = ha
	goto c
bh:
	if cR != 0 {
		h = 0
		f = i
		goto c
	}
	f3 = m.G14
	cS = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < cS {
		goto bl
	}
	f4 = m.G14
	*(*int32)(unsafe.Add(a, uint32(f4))) = cS + 1
bl:
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto ag
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cV {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cV + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cW = 0
	j = m.Env.PyObject_VectorcallMethod(m, f6, b+80, int32(-2147483645), cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto ah
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	if cY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	f7 = m.G14
	if j == 0 {
		k = cW
		l = 0
		n = d
		o = e
		p = 1426
		q = f7
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	f8 = m.G5
	if j != f8 {
		goto bn
	}
	cZ = m.G5
	f9 = m.G14
	if g == cZ {
		h = cZ
		f = f9
		goto c
	}
	ga = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[304])))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if c1 == 0 {
		goto bo
	}
	gc = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, c, c0)
	a = m.M
	I = gc
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
	c2 = 1429
	ge = m.G5
	gf = m.G14
	if I == 0 {
		v = ge
		w = d
		x = e
		y = c2
		z = gf
		goto b
	}
	c3 = 0
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[305])))
	c4 = Fn10153(m, I, gh)
	a = m.M
	gi = m.G5
	gj = m.G14
	if c4 < c3 {
		k = c3
		l = gi
		n = d
		o = e
		p = c2
		q = gj
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c5 {
		goto ai
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c6
	if c6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c7
	if c4 == c7 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gk = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[306])))
	gl = m.G5
	if bs == gl {
		goto bq
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(c8)+84))
	gn = m.G33
	if c8 == gn {
		goto aj
	}
	if gm&268435456 == 0 {
		goto aj
	}
bq:
	gp = m.Env.PyNumber_Remainder(m, bs, g)
	a = m.M
	Q = gp
br:
	c9 = 1430
	gr = m.G5
	gs = m.G14
	if Q == 0 {
		v = gr
		w = d
		x = e
		y = c9
		z = gs
		goto b
	}
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	an = Fn10007(m, gu, b+84, -2147483647, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = an
	da = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < da {
		goto ak
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = db
	if db != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ak:
	gv = m.G5
	gw = m.G14
	if an == 0 {
		k = aG
		l = gv
		n = d
		o = e
		p = c9
		q = gw
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dc {
		goto K
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dd
	if dd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
K:
	gx = m.G26
	de = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < de {
		goto bs
	}
	gy = m.G26
	*(*int32)(unsafe.Add(a, uint32(gy))) = de + 1
bs:
	gz = m.G14
	df = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < df {
		goto al
	}
	gA = m.G14
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = dg
	if dg != 0 {
		goto al
	}
	gB = m.G14
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
al:
	gC = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[294])))
	gD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if di == 0 {
		goto bt
	}
	gE = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	B = gE
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = B
	ao = 1432
	bt = 0
	gG = m.G5
	gH = m.G26
	if B == bt {
		k = bt
		l = gG
		n = d
		o = e
		p = ao
		q = gH
		goto a
	}
	gI = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[308])))
	gJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gJ)+64))
	if dk == 0 {
		goto bv
	}
	gK = m.G1
	gL = m.G5
	gM = m.G26
	gN = m.Env.Py_EnterRecursiveCall(m, gK+14230)
	a = m.M
	if gN != 0 {
		k = bt
		l = gL
		n = d
		o = e
		p = ao
		q = gM
		goto a
	}
	bu = 0
	dl = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, B, dj, bu)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dl != 0 {
		aH = dl
		goto am
	}
	gO = m.G5
	gP = m.G26
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ != 0 {
		k = bu
		l = gO
		n = d
		o = e
		p = ao
		q = gP
		goto a
	}
	gR = m.G1
	gS = m.G24
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	m.Env.PyErr_SetString(m, gT, gR+53042)
	a = m.M
	gU = m.G5
	gV = m.G26
	k = bu
	l = gU
	n = d
	o = e
	p = ao
	q = gV
	goto a
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dt + 1
bw:
	g0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g1 = m.G33
	if g0 != g1 {
		goto bx
	}
	du = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < du {
		E = j
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = du + 1
	E = j
an:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = E
	dv = 1434
	g3 = m.G14
	if E == 0 {
		v = j
		w = d
		x = e
		y = dv
		z = g3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	dw = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aI = m.Env.PyObject_VectorcallMethod(m, g5, b+80, int32(-2147483645), int32(0))
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dx {
		goto ao
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dy
	if dy != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dz {
		goto ap
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dA
	if dA != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bw
	g6 = m.G14
	if aI == bw {
		k = bw
		l = j
		n = d
		o = e
		p = dv
		q = g6
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aI)))
	g7 = m.G14
	if 1073741823 < dB {
		h = j
		f = g7
		goto c
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dC
	dD = m.G14
	if dC == 0 {
		bx = j
		by = aI
		bz = dD
		goto J
	}
	h = j
	f = dD
	goto c
bo:
	gd = m.Env.PyObject_GetAttr(m, c, c0)
	a = m.M
	I = gd
	goto bp
aj:
	gq = m.Env.PyUnicode_Format(m, bs, g)
	a = m.M
	Q = gq
	goto br
bt:
	gF = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	B = gF
	goto bu
am:
	dn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dn {
		goto aq
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = do
	if do != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(aH)))
	gY = m.G26
	gZ = m.G5
	if 1073741823 < dp {
		h = gZ
		f = gY
		goto c
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dq
	dr = m.G26
	ds = m.G5
	if dq == 0 {
		bx = ds
		by = aH
		bz = dr
		goto J
	}
	h = ds
	f = dr
	goto c
bv:
	bv = 0
	gW = m.G5
	gX = m.G26
	dm = m.Env.PyObject_Call(m, B, dj, bv)
	a = m.M
	if dm == bv {
		k = bv
		l = gW
		n = d
		o = e
		p = ao
		q = gX
		goto a
	}
	aH = dm
	goto am
bx:
	g2 = m.Env.PyObject_Str(m, j)
	a = m.M
	E = g2
	goto an
bk:
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dG
	dH = m.G14
	dI = 0
	if dG != 0 {
		h = dI
		f = dH
		goto c
	}
	bx = dI
	by = i
	bz = dH
	goto J
bi:
	dL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hf = m.G9
	hg = m.G1
	if dL == hf {
		goto by
	}
	dM = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[310])))
	hh = m.G10
	if dL != hh {
		goto bz
	}
by:
	dN = m.Env.PyDict_Size(m, r)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dO {
		ap = r
		bC = 1
		bD = dN
		goto ar
	}
	dP = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = dO + dP
	ap = r
	bC = dP
	bD = dN
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ap
	if ap != 0 {
		K = ap
		dZ = bC
		d0 = bD
		goto Y
	}
	v = h
	w = d
	x = e
	y = 1438
	z = f
	goto b
bz:
	if dM == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	dQ = 0
	J = m.Env.PyObject_VectorcallMethod(m, dM, b+80, int32(-2147483647), dQ)
	a = m.M
	if J != 0 {
		goto bB
	}
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dR
	k = dR
	l = h
	n = d
	o = e
	p = 1438
	q = f
	goto a
k:
	ap = aJ
	bC = 0
	bD = aK
	goto ar
bA:
	hk = m.Env.PyObject_GetIter(m, r)
	a = m.M
	aJ = hk
	aK = 0
	goto k
bB:
	dS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hi = m.G13
	if dS == hi {
		goto aa
	}
	hj = m.G11
	if dS == hj {
		goto aa
	}
	bA = m.Env.PyObject_GetIter(m, J)
	a = m.M
	bB = 0
	dT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dT {
		aJ = bA
		aK = bB
		goto k
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dU
	if dU != 0 {
		aJ = bA
		aK = bB
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aJ = bA
	aK = bB
	goto k
a3:
	ea = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ea {
		goto as
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eb
	if eb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
as:
	ho = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+87)))
	if hp&16 == 0 {
		at = g
		goto bC
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bJ
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[311])))
	C = Fn10004(m, hr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = C
	ec = 1443
	if C == bJ {
		U = t
		V = h
		D = bJ
		W = d
		X = e
		Y = g
		Z = ec
		aa = f
		ab = u
		goto f
	}
	hs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ht = m.G32
	if hs == ht {
		goto bD
	}
	L = C
	aL = -2147483646
	as = 0
	aM = b + 84
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hv
	eh = 0
	ei = Fn10007(m, L, aM, aL, eh)
	a = m.M
	Fn9990(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eh
	ej = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ej {
		goto at
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ek
	if ek != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
at:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bM
	if ei == bM {
		U = t
		V = h
		D = bM
		W = d
		X = e
		Y = g
		Z = ec
		aa = f
		ab = u
		goto f
	}
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < el {
		goto au
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = em
	if em != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	at = ei
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < en {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = en + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	hw = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	if F == 0 {
		goto bF
	}
	eo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eo {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eo + 1
bG:
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[314])))
	aN = m.Env.PyObject_VectorcallMethod(m, hy, b+80, int32(-2147483646), F)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ep {
		goto av
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eq
	if eq != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < er {
		goto aw
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = es
	if es != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if aN != 0 {
		goto bH
	}
bF:
	U = t
	V = h
	D = 0
	W = d
	X = e
	Y = at
	Z = 1444
	aa = f
	ab = u
	goto f
a5:
	d8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d8 {
		goto ax
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d9
	if d9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	t = bH
	u = bI
	goto a2
bD:
	T = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ed {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ed + 1
bI:
	ee = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ee {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ee + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	bK = 3
	bL = b + 80
	ef = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ef {
		L = T
		aL = bK
		as = ar
		aM = bL
		goto L
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eg
	if eg != 0 {
		L = T
		aL = bK
		as = ar
		aM = bL
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	L = T
	aL = bK
	as = ar
	aM = bL
	goto L
bH:
	et = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < et {
		goto ay
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eu
	if eu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ay:
	ev = m.G5
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < ew {
		ac = t
		ad = h
		ae = ev
		af = d
		ag = e
		au = at
		av = f
		ah = u
		goto U
	}
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(ex))) = ew + 1
	ac = t
	ad = h
	ae = ex
	af = d
	ag = e
	au = at
	av = f
	ah = u
	goto U
}
func Fn12185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, gC, b, cg, bw, bx, ch, by, ci, bz, cj, gD, gE, ck, gF, cl int32
	var gG, cm, aU, gH, bA, gI, aV, cn, bB, bC, co, bD, cp, gJ, cq, gK int32
	var cr, am, gL, cs, ct, gM, gN, gO, E, cu, aW, gP, c, cv, gQ, cw int32
	var cx, an, gR, gS, cy, cz, cA, cB, cC, F, cD, gT, gU, f, cE, cF int32
	var bE, bF, cG, cH, gV, gW, cI, cJ, aX, cK, gX, cL, bG, cM, cN, ao int32
	var gY, gZ, g0, g1, bH, cO, bI, cP, cQ, g2, g3, g4, bJ, aY, cR, bK int32
	var cS, cT, cU, bL, ap, aq, cV, cW, h, aZ, cX, cY, g5, bM, J, ar int32
	var g6, g7, cZ, c0, c1, c2, c3, as, e, c4, g8, bN, g9, at, c5, c6 int32
	var ha, hb, hc, c7, G, hd, he, bO, bP, c8, c9, da, db, dc, au, aa int32
	var dd, hf, R, de, df, dg, dh, hg, di, hh, dj, hi, hj, dk, dl, dm int32
	var dn, do, dp, hk, hl, dq, g, dr, ds, dt, hm, hn, du, dv, a0, dw int32
	var ho, dx, bQ, dy, dz, av, hp, hq, hr, hs, bR, dA, dB, dC, dD, ht int32
	var hu, hv, dE, a1, dF, bS, dG, dH, bT, dI, aw, ax, dJ, dK, i, bU int32
	var dL, dM, hw, bV, K, ay, hx, hy, dN, dO, dP, dQ, dR, t, v, hz int32
	var dS, hA, dT, hB, hC, dU, dV, dW, dX, hD, dY, hE, dZ, hF, hG, d0 int32
	var d1, d2, d3, d4, hH, d5, hI, d6, hJ, hK, j, hL, hM, d7, d8, d9 int32
	var bW, hN, bX, a2, ea, d, hO, eb, hP, ec, hQ, hR, k, hS, hT, ed int32
	var ee, ef, eg, hU, a3, bY, eh, L, a4, H, ei, ej, hV, hW, ek, hX int32
	var a5, bZ, el, em, en, eo, ep, az, eq, b0, b1, b2, hY, hZ, b3, er int32
	var a6, h0, h1, b4, b5, es, et, h2, h3, h4, h5, eu, ev, h6, b6, h7 int32
	var ew, h8, h9, ia, ib, ab, ic, id, aA, ex, ey, b7, ez, eA, ie, ig int32
	var u, ih, eB, ii, eC, ij, ik, l, eD, il, im, eE, eF, eG, in, a7 int32
	var b8, eH, N, aB, eI, eJ, io, ip, b9, ca, eK, eL, eM, eN, aC, cb int32
	var eO, eP, S, eQ, eR, eS, eT, iq, eU, ir, eV, is, it, eW, eX, eY int32
	var eZ, iu, e0, iv, e1, iw, ix, I, iy, e2, iz, e3, iA, iB, T, e4 int32
	var e5, iC, iD, ac, e6, e7, e8, e9, fa, fb, fc, fd, iE, a8, iF, fe int32
	var iG, iH, O, iI, ff, iJ, fg, iK, iL, fh, fi, fj, fk, iM, fl, iN int32
	var iO, P, iP, fm, iQ, fn, iR, iS, U, fo, fp, fq, fr, fs, ft, aD int32
	var iT, iU, iV, iW, V, iX, fu, iY, fv, iZ, i0, fw, fx, fy, fz, fA int32
	var fB, fC, fD, n, o, p, q, r, s, a9, ba, bb, bc, bd, be, bf int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, i1, fN, w, x, fO, fP, fQ int32
	var fR, cc, fS, i2, fT, fU, fV, fW, fX, fY, fZ, i3, i4, i5, bg, bh int32
	var bi, bj, aE, aF, aG, aH, aI, f0, f1, bk, f2, f3, f4, f5, f6, f7 int32
	var f8, ad, ae, af, ag, ah, ai, y, z, A, B, C, D, f9, ga, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, gb, gc, W, bl, bm, bn, gd int32
	var ge, cd, ce, gf, gg, cf, aj, ak, al, gh, gi, X, Y, gj, gk, Q int32
	var Z, gl, gm, bo, gn, gp, bp, gq, gr, bq, gs, gt, gu, br, i6, i7 int32
	var i8, bs, gv, gw, bt, gx, gy, bu, gz, gA, gB, aT int32
	var i9, ja int64
	_, _, _, _, _, _, _, _, _ = gL, gO, gR, g1, g4, hs, hv, i5, i8
	bv = 0
	gC = m.G0
	b = gC - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	cg = m.G1
	i9 = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ja
	if l3 == bv {
		goto H
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bw < 0 {
		goto o
	}
	if bw == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 29262
	gL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aP
	}
	cs = am + 7868
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	if l2 < 2 {
		goto aR
	}
	ct = 3
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	gM = m.G16
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_Format(m, gN, am+106450, b)
	a = m.M
f:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bt == 0 {
		goto p
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gx {
		goto p
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gy
	if gy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
p:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bu == 0 {
		goto q
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gz {
		goto q
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gA
	if gA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
q:
	gB = m.G1
	Fn11792(m, gB+85521, 1499, gB+1278)
	a = m.M
	aT = 0
g:
	m.G0 = b + 176
	return aT
o:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bs == 0 {
		goto f
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gv {
		goto f
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gw
	if gw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = br + 29262
	i6 = m.G16
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, br+106450, b+112)
	a = m.M
	goto o
e:
	cu = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[317])))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[318])))
	if cv < 1 {
		goto M
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if gQ != 12 {
		goto M
	}
	cw = m.G1
	cx = cv + -1
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[318]))) = cx
	an = *(*int32)(unsafe.Add(a, uint32(cw+1024580+cx<<2)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(an))) = 0
	gR = m.Env.PyObject_Init(m, an, aW)
	a = m.M
	m.Env.PyObject_GC_Track(m, an)
	a = m.M
	F = an
aT:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gP
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	f = m.Env.PyObject_VectorcallMethod(m, gU, b+144, int32(-2147483646), int32(0))
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto N
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	if cF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if f != 0 {
		goto aV
	}
	bE = 1534
	bF = F
O:
	cG = m.G1
	Fn11792(m, cG+85521, bE, cG+1278)
	a = m.M
	Q = 0
	Z = bF
h:
	gl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gl {
		goto P
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gm
	if gm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
P:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bo == 0 {
		goto r
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gn {
		goto r
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gp
	if gp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
r:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bp == 0 {
		goto s
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gq {
		goto s
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gr
	if gr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
s:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bq == 0 {
		aT = Q
		goto g
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gs {
		aT = Q
		goto g
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gt
	if gt != 0 {
		aT = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aT = Q
	goto g
H:
	switch l2 + -2 {
	case 0:
		bB = bv
		goto Q
	case 1:
		goto aW
	default:
		goto aO
	}
I:
	gD = m.G1
	gE = Fn11978(m, l3, l1+l2<<2, b+144, b+160, l2, bw, gD+86927)
	a = m.M
	if gE < 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ck != 0 {
		aU = ck
		goto aX
	}
	gF = m.G26
	cl = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < cl {
		goto aY
	}
	gG = m.G26
	*(*int32)(unsafe.Add(a, uint32(gG))) = cl + 1
aY:
	cm = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cm
	aU = cm
aX:
	if 1 < uint32(l2) {
		E = aU
		goto e
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if gH == 0 {
		gu = l2
		goto L
	}
	bA = l2 + 1
	if bA == 2 {
		E = aU
		goto e
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b+160+bA<<2)))
	if gI == 0 {
		gu = bA
		goto L
	}
	E = aU
	goto e
J:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cj {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cj + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bz
	goto I
K:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ci {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ci + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = by
	goto J
aN:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ch {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ch + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bx
	goto K
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < co {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = co + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cp + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bD
	if bB != 0 {
		E = bB
		goto e
	}
	gJ = m.G26
	cq = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < cq {
		goto a4
	}
	gK = m.G26
	*(*int32)(unsafe.Add(a, uint32(gK))) = cq + 1
a4:
	cr = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cr
	E = cr
	goto e
aW:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cn {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cn + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aV
	bB = aV
	goto Q
aP:
	cs = am + 8549
	goto aQ
aR:
	ct = 2
	goto aS
aV:
	cH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gV = m.G13
	if cH == gV {
		goto a6
	}
	gW = m.G11
	if cH != gW {
		goto a7
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cI != 2 {
		ao = cI
		goto R
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cK {
		cL = cJ
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cK + 1
	gX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cL = gX
a8:
	bG = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if cM <= 1073741823 {
		cT = cM
		cU = aX
		bL = bG
		goto S
	}
	ap = aX
	aq = bG
T:
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cV {
		as = ap
		e = aq
		goto i
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cW
	if cW == 0 {
		c1 = f
		c2 = ap
		c3 = aq
		goto U
	}
	as = ap
	e = aq
i:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = as
	c4 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[321])))
	bN = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[322])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, g8, bN, g9)
	a = m.M
	if at == 0 {
		goto a9
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c5 {
		G = at
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = c5 + 1
	G = at
V:
	hd = *(*int32)(unsafe.Add(a, uint32(G)+4))
	he = m.G32
	if hd == he {
		goto ba
	}
	dc = b + 148
	au = G
	aa = 0
	dd = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	hf = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hf
	R = Fn11785(m, au, dc, dd)
	a = m.M
	if aa == 0 {
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < de {
		goto t
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = df
	if df != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	dg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dg {
		goto W
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dh
	if dh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
W:
	if R == 0 {
		goto u
	}
	hg = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[323])))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(hh)+76))
	if dj == 0 {
		goto bc
	}
	hi = m.T0[dj].(func(*base.Module, int32, int32, int32) int32)(m, c, di, R)
	a = m.M
	dk = hi
bd:
	dl = 0
	if dl <= dk {
		goto be
	}
	dm = 0
	n = R
	o = dm
	p = dm
	q = dl
	r = e
	s = 1536
a:
	a9 = n
	ba = o
	bb = 0
	bc = p
	bd = q
	be = r
	bf = s
bf:
	fE = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fE {
		ad = ba
		ae = bb
		af = bc
		ag = bd
		ah = be
		ai = bf
		goto j
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fF
	if fF == 0 {
		f2 = a9
		f3 = ba
		f4 = bb
		f5 = bc
		f6 = bd
		f7 = be
		f8 = bf
		goto X
	}
	ad = ba
	ae = bb
	af = bc
	ag = bd
	ah = be
	ai = bf
j:
	if af == 0 {
		aJ = ad
		aK = ae
		aL = ag
		aM = ah
		aN = ai
		goto v
	}
	y = ad
	z = ae
	A = af
	B = ag
	C = ah
	D = ai
c:
	f9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f9 {
		aJ = y
		aK = z
		aL = B
		aM = C
		aN = D
		goto v
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ga
	if ga != 0 {
		aJ = y
		aK = z
		aL = B
		aM = C
		aN = D
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aJ = y
	aK = z
	aL = B
	aM = C
	aN = D
v:
	if aK == 0 {
		W = aJ
		bl = aL
		bm = aM
		bn = aN
		goto w
	}
	aO = aJ
	aP = aK
	aQ = aL
	aR = aM
	aS = aN
Y:
	gb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gb {
		W = aO
		bl = aQ
		bm = aR
		bn = aS
		goto w
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gc
	if gc != 0 {
		W = aO
		bl = aQ
		bm = aR
		bn = aS
		goto w
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	W = aO
	bl = aQ
	bm = aR
	bn = aS
w:
	if W == 0 {
		goto x
	}
	gd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gd {
		goto x
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ge
	if ge != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	cd = bl
	ce = bm
	gf = bn
bg:
	gg = m.G1
	Fn11792(m, gg+85521, gf, gg+1278)
	a = m.M
	cf = 0
	if ce == cf {
		X = cf
		Y = cd
		goto y
	}
	aj = cf
	ak = cd
	al = ce
z:
	gh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gh {
		X = aj
		Y = ak
		goto y
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gi
	if gi != 0 {
		X = aj
		Y = ak
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	X = aj
	Y = ak
y:
	if Y == 0 {
		Q = X
		Z = F
		goto h
	}
	gj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gj {
		Q = X
		Z = F
		goto h
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gk
	if gk != 0 {
		Q = X
		Z = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	Q = X
	Z = F
	goto h
M:
	gS = *(*int32)(unsafe.Add(a, uint32(aW)+152))
	cy = m.T0[gS].(func(*base.Module, int32, int32) int32)(m, aW, 0)
	a = m.M
	if cy != 0 {
		F = cy
		goto aT
	}
	cz = 1499
	cA = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < cB {
		bE = cz
		bF = cA
		goto O
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB + 1
	bE = cz
	bF = cC
	goto O
X:
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
	ad = f3
	ae = f4
	af = f5
	ag = f6
	ah = f7
	ai = f8
	goto j
A:
	f0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if f0 <= 1073741823 {
		goto bh
	}
	ad = 0
	ae = aF
	af = aG
	ag = 0
	ah = aH
	ai = aI
	goto j
B:
	bj = 0
	if bg == bj {
		cd = bj
		ce = bh
		gf = bi
		goto bg
	}
	aE = bg
	aF = bj
	aG = bj
	aH = bh
	aI = bi
	goto A
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fT
	fY = m.G1
	if fV != 0 {
		goto bi
	}
	fZ = 107070
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fY + fZ
	i3 = m.G34
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_Format(m, i4, fY+55352, b+64)
	a = m.M
	bg = fU
	bh = fW
	bi = fX
	goto B
aa:
	fQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fQ {
		goto ab
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fR
	if fR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cc = 0
	fS = 1534
	i2 = Fn12053(m)
	a = m.M
	if i2 == cc {
		goto bk
	}
	bg = J
	bh = cc
	bi = fS
	goto B
b:
	fO = m.G1
	Fn11792(m, fO+85521, w, fO+1278)
	a = m.M
	aj = 0
	ak = x
	al = e
	goto z
ac:
	w = fN
	x = 0
	goto b
u:
	fN = 1536
	goto ac
ad:
	fK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fK {
		goto ae
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fL
	if fL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	fM = 1537
	i1 = Fn12053(m)
	a = m.M
	if i1 == 0 {
		goto bl
	}
	bg = K
	bh = e
	bi = fM
	goto B
af:
	aE = fI
	aF = fG
	aG = fH
	aH = e
	aI = 1537
	goto A
ag:
	w = 1543
	x = d
	goto b
U:
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	as = c2
	e = c3
	goto i
bm:
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cX {
		goto ah
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cY
	if cY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(g5)+112))
	J = m.T0[bM].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if J != 0 {
		goto bn
	}
	fP = 0
	goto aa
ai:
	aZ = 0
	n = f
	o = aZ
	p = aZ
	q = aZ
	r = aZ
	s = 1534
	goto a
a7:
	h = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if h != 0 {
		goto bm
	}
	goto ai
S:
	*(*int32)(unsafe.Add(a, uint32(bL))) = cT + 1
	ap = cU
	aq = bL
	goto T
bo:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cR {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cR + 1
bp:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741824 <= cS {
		ap = aY
		aq = bK
		goto T
	}
	cT = cS
	cU = aY
	bL = bK
	goto S
R:
	if ao < 3 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	gY = m.G1
	gZ = m.G34
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, gY+106534, b+80)
	a = m.M
	goto ai
a6:
	cN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cN == 2 {
		goto bo
	}
	ao = cN
	goto R
bq:
	bH = 0
	cO = 1534
	if !(bH <= ao) {
		bI = 0
		n = f
		o = bI
		p = bI
		q = bI
		r = bH
		s = cO
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	cP = m.G1
	if ao == 1 {
		goto br
	}
	cQ = 29262
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cP + cQ
	g2 = m.G34
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, cP+55352, b+96)
	a = m.M
	bJ = 0
	n = f
	o = bJ
	p = bJ
	q = bJ
	r = bH
	s = cO
	goto a
br:
	cQ = 107070
	goto bs
bn:
	ar = m.T0[bM].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if ar == 0 {
		fP = 1
		goto aa
	}
	g6 = m.T0[bM].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	g7 = Fn12054(m, g6, 2)
	a = m.M
	if !(0 <= g7) {
		aE = J
		aF = h
		aG = ar
		aH = 0
		aI = 1534
		goto A
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cZ {
		as = J
		e = ar
		goto i
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c0
	if c0 != 0 {
		as = J
		e = ar
		goto i
	}
	c1 = h
	c2 = J
	c3 = ar
	goto U
a9:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bt
	}
	ha = m.G20
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_GivenExceptionMatches(m, c6, hb)
	a = m.M
	if hc == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	c7 = Fn11799(m, bN)
	a = m.M
	if c7 == 0 {
		goto u
	}
	G = c7
	goto V
ba:
	bO = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < c8 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = c8 + 1
bu:
	c9 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < c9 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = c9 + 1
bv:
	da = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < da {
		goto aj
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = db
	if db != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aj:
	dc = b + 144
	au = bO
	aa = bP
	dd = 2
	goto bb
bc:
	hj = m.Env.PyObject_SetAttr(m, c, di, R)
	a = m.M
	dk = hj
	goto bd
be:
	dn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dn {
		goto ak
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = do
	if do != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ak:
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dp + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	dq = 0
	g = m.Env.PyObject_VectorcallMethod(m, hl, b+144, int32(-2147483646), dq)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto al
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	if ds != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if g == 0 {
		w = 1537
		x = dq
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hm = m.G13
	if dt == hm {
		goto bx
	}
	hn = m.G11
	if dt != hn {
		goto by
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if du != 2 {
		av = du
		goto am
	}
	dv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dw {
		dx = dv
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dw + 1
	ho = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dx = ho
bz:
	bQ = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if dy <= 1073741823 {
		dH = dy
		bT = bQ
		dI = a0
		goto an
	}
	aw = bQ
	ax = a0
ao:
	dJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dJ {
		t = aw
		v = ax
		goto k
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dK
	if dK == 0 {
		dP = g
		dQ = aw
		dR = ax
		goto ap
	}
	t = aw
	v = ax
k:
	hz = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[325])))
	hA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hA)+76))
	if dT == 0 {
		goto bA
	}
	hB = m.T0[dT].(func(*base.Module, int32, int32, int32) int32)(m, c, dS, v)
	a = m.M
	dU = hB
bB:
	dV = 0
	if dU < dV {
		fG = dV
		fH = t
		fI = v
		goto af
	}
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dW {
		goto aq
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dX
	if dX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aq:
	hD = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[326])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(hE)+76))
	if dZ == 0 {
		goto bC
	}
	hF = m.T0[dZ].(func(*base.Module, int32, int32, int32) int32)(m, c, dY, t)
	a = m.M
	d0 = hF
bD:
	d1 = 0
	if d1 <= d0 {
		goto bE
	}
	d2 = 0
	y = d2
	z = d2
	A = t
	B = d1
	C = e
	D = 1537
	goto c
ap:
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	t = dQ
	v = dR
	goto k
bF:
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dL {
		goto ar
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dM
	if dM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	hw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(hw)+112))
	K = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if K != 0 {
		goto bG
	}
	fJ = 0
	goto ad
as:
	bU = 0
	n = g
	o = bU
	p = bU
	q = bU
	r = e
	s = 1537
	goto a
by:
	i = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if i != 0 {
		goto bF
	}
	goto as
an:
	*(*int32)(unsafe.Add(a, uint32(bT))) = dH + 1
	aw = bT
	ax = dI
	goto ao
bH:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dF {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dF + 1
bI:
	bS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dG = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741824 <= dG {
		aw = bS
		ax = a1
		goto ao
	}
	dH = dG
	bT = bS
	dI = a1
	goto an
am:
	if av < 3 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	hp = m.G1
	hq = m.G34
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, hp+106534, b+32)
	a = m.M
	goto as
bx:
	dz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dz == 2 {
		goto bH
	}
	av = dz
	goto am
bJ:
	bR = 0
	dA = 1537
	if !(bR <= av) {
		dB = 0
		n = g
		o = dB
		p = dB
		q = bR
		r = e
		s = dA
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	dC = m.G1
	if av == 1 {
		goto bK
	}
	dD = 29262
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dC + dD
	ht = m.G34
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, dC+55352, b+48)
	a = m.M
	dE = 0
	n = g
	o = dE
	p = dE
	q = bR
	r = e
	s = dA
	goto a
bK:
	dD = 107070
	goto bL
bG:
	ay = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ay == 0 {
		fJ = 1
		goto ad
	}
	hx = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	hy = Fn12054(m, hx, 2)
	a = m.M
	if hy < 0 {
		fG = i
		fH = ay
		fI = K
		goto af
	}
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		t = ay
		v = K
		goto k
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		t = ay
		v = K
		goto k
	}
	dP = i
	dQ = ay
	dR = K
	goto ap
bA:
	hC = m.Env.PyObject_SetAttr(m, c, dS, v)
	a = m.M
	dU = hC
	goto bB
bC:
	hG = m.Env.PyObject_SetAttr(m, c, dY, t)
	a = m.M
	d0 = hG
	goto bD
bE:
	d3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d3 {
		goto at
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d4
	if d4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
at:
	hH = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[323])))
	hI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if d6 == 0 {
		goto bM
	}
	hJ = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, d5)
	a = m.M
	j = hJ
bN:
	if j != 0 {
		goto bO
	}
	fN = 1538
	goto ac
bM:
	hK = m.Env.PyObject_GetAttr(m, c, d5)
	a = m.M
	j = hK
	goto bN
bO:
	hL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hM = m.G27
	if hL != hM {
		goto bP
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d7 <= 1073741823 {
		goto bQ
	}
	d = j
C:
	hO = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[325])))
	hP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if ec == 0 {
		goto bR
	}
	hQ = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, c, eb)
	a = m.M
	k = hQ
bS:
	if k != 0 {
		goto bT
	}
	w = 1539
	x = d
	goto b
au:
	if 1073741823 < bX {
		d = a2
		goto C
	}
	ea = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ea
	if ea != 0 {
		d = a2
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = a2
	goto C
bP:
	d9 = m.Env.PyNumber_Long(m, j)
	a = m.M
	if d9 != 0 {
		goto bU
	}
	bW = 0
	n = j
	o = bW
	p = bW
	q = bW
	r = e
	s = 1538
	goto a
bQ:
	d8 = d7 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = d8
	bX = d8
	a2 = j
	goto au
bU:
	hN = *(*int32)(unsafe.Add(a, uint32(j)))
	bX = hN
	a2 = d9
	goto au
bR:
	hR = m.Env.PyObject_GetAttr(m, c, eb)
	a = m.M
	k = hR
	goto bS
bT:
	hS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hT = m.G27
	if hS != hT {
		goto bV
	}
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if ed <= 1073741823 {
		goto bW
	}
	L = k
D:
	a4 = 0
	H = Fn12186(m, d, L)
	a = m.M
	if H != 0 {
		goto bX
	}
	n = L
	o = 0
	p = a4
	q = d
	r = e
	s = 1539
	goto a
av:
	if 1073741823 < bY {
		L = a3
		goto D
	}
	eh = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eh
	if eh != 0 {
		L = a3
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	L = a3
	goto D
bV:
	ef = m.Env.PyNumber_Long(m, k)
	a = m.M
	if ef != 0 {
		goto bY
	}
	eg = 0
	y = eg
	z = eg
	A = k
	B = d
	C = e
	D = 1539
	goto c
bW:
	ee = ed + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ee
	a3 = k
	bY = ee
	goto av
bY:
	hU = *(*int32)(unsafe.Add(a, uint32(k)))
	a3 = ef
	bY = hU
	goto av
bX:
	ei = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ei {
		goto aw
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ej
	if ej != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	hV = m.G5
	if H != hV {
		goto bZ
	}
	hW = m.G5
	if d == hW {
		goto E
	}
	b5 = 1
ax:
	es = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < es {
		goto ay
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = et
	if et != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ay:
	if b5 == 0 {
		goto l
	}
	h2 = m.G26
	if E == h2 {
		goto az
	}
	h3 = m.G14
	if E == h3 {
		goto az
	}
	h4 = m.G5
	if E != h4 {
		goto b0
	}
az:
	h5 = m.G26
	ev = base.B2i32(E == h5)
b1:
	if ev == 0 {
		goto b2
	}
	h6 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[327])))
	h7 = m.G5
	if b6 == h7 {
		goto b3
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(ew)+84))
	h9 = m.G33
	if ew == h9 {
		goto aA
	}
	if h8&268435456 == 0 {
		goto aA
	}
b3:
	ia = m.Env.PyNumber_Remainder(m, b6, c)
	a = m.M
	ab = ia
b4:
	if ab == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	ic = m.G34
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	aA = Fn11785(m, id, b+148, -2147483647)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ex {
		goto aB
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ey
	if ey != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aB:
	if aA == 0 {
		goto m
	}
	b7 = 0
	Fn11826(m, aA, b7, b7, b7)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ez {
		goto m
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eA
	if eA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
m:
	w = 1541
	x = d
	goto b
F:
	b5 = base.B2i32(b4 != 0)
	goto ax
b5:
	h0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = h0 - h1
	goto F
n:
	b5 = a6
	goto ax
E:
	a6 = 0
	goto n
bZ:
	ek = 1
	hX = m.G5
	if d == hX {
		a6 = ek
		goto n
	}
	if H == d {
		goto E
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a5 != bZ {
		goto b6
	}
	az = int32(uint32(a5) >> 3)
b7:
	if az == 0 {
		goto E
	}
	if az == 1 {
		goto b5
	}
	eq = az<<2 + 8
	b0 = H + eq
	b1 = d + eq
	b2 = az
b8:
	hY = *(*int32)(unsafe.Add(a, uint32(b0)))
	hZ = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = hY - hZ
	if uint32(b2) < 2 {
		b4 = b3
		goto F
	}
	er = -4
	if b3 == 0 {
		b0 = b0 + er
		b1 = b1 + er
		b2 = b2 + -1
		goto b8
	}
	b4 = b3
	goto F
b6:
	el = 3
	em = a5 & el
	if em != bZ&el {
		a6 = ek
		goto n
	}
	en = 1
	eo = 3
	ep = int32(uint32(a5) >> (uint(eo) % 32))
	if base.B2i32(ep-int32(uint32(bZ)>>(uint(eo)%32)) != 0)&base.B2i32(em != en) != 0 {
		a6 = en
		goto n
	}
	az = ep
	goto b7
l:
	iu = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[326])))
	iv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if e1 == 0 {
		goto b9
	}
	iw = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, c, e0)
	a = m.M
	I = iw
ca:
	if I != 0 {
		goto cb
	}
	w = 1546
	x = d
	goto b
b0:
	eu = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= eu {
		ev = eu
		goto b1
	}
	w = 1540
	x = d
	goto b
b2:
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[322])))
	u = Fn11787(m, ig)
	a = m.M
	if u == 0 {
		goto ag
	}
	ih = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[325])))
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if eC == 0 {
		goto cc
	}
	ij = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, c, eB)
	a = m.M
	l = ij
cd:
	eD = 1544
	if l != 0 {
		goto ce
	}
	n = u
	o = 0
	p = a4
	q = d
	r = e
	s = eD
	goto a
aA:
	ib = m.Env.PyUnicode_Format(m, b6, c)
	a = m.M
	ab = ib
	goto b4
cc:
	ik = m.Env.PyObject_GetAttr(m, c, eB)
	a = m.M
	l = ik
	goto cd
ce:
	il = *(*int32)(unsafe.Add(a, uint32(l)+4))
	im = m.G27
	if il != im {
		goto cf
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l)))
	if eE <= 1073741823 {
		goto cg
	}
	N = l
G:
	aB = Fn12186(m, d, N)
	a = m.M
	if aB != 0 {
		goto ch
	}
	n = u
	o = N
	p = a4
	q = d
	r = e
	s = 1543
	goto a
aC:
	if 1073741823 < b8 {
		N = a7
		goto G
	}
	eH = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eH
	if eH != 0 {
		N = a7
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	N = a7
	goto G
cf:
	eG = m.Env.PyNumber_Long(m, l)
	a = m.M
	if eG != 0 {
		goto ci
	}
	a9 = u
	ba = 0
	bb = l
	bc = a4
	bd = d
	be = e
	bf = eD
	goto bf
cg:
	eF = eE + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = eF
	a7 = l
	b8 = eF
	goto aC
ci:
	in = *(*int32)(unsafe.Add(a, uint32(l)))
	a7 = eG
	b8 = in
	goto aC
ch:
	eI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eI {
		goto aD
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eJ
	if eJ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aD:
	io = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ip = m.G32
	if io == ip {
		goto cj
	}
	aC = u
	cb = 0
	eO = b + 148
	eP = -2147483647
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aB
	S = Fn11785(m, aC, eO, eP)
	a = m.M
	Fn11751(m, cb)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eQ {
		goto aE
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eR
	if eR != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aE:
	eS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eS {
		goto aF
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eT
	if eT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aF:
	if S == 0 {
		goto ag
	}
	iq = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[323])))
	ir = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(ir)+76))
	if eV == 0 {
		goto cl
	}
	is = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, c, eU, S)
	a = m.M
	eW = is
cm:
	eX = 0
	if eX <= eW {
		goto cn
	}
	y = eX
	z = 0
	A = S
	B = d
	C = e
	D = 1543
	goto c
cj:
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < eK {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = eK + 1
co:
	eL = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eL {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = eL + 1
cp:
	eM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eM {
		goto aG
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eN
	if eN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aG:
	aC = b9
	cb = ca
	eO = b + 144
	eP = 2
	goto ck
cl:
	it = m.Env.PyObject_SetAttr(m, c, eU, S)
	a = m.M
	eW = it
	goto cm
cn:
	eY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eY {
		goto l
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eZ
	if eZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto l
b9:
	ix = m.Env.PyObject_GetAttr(m, c, e0)
	a = m.M
	I = ix
	goto ca
cb:
	iy = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[328])))
	iz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if e3 == 0 {
		goto cq
	}
	iA = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, c, e2)
	a = m.M
	T = iA
cr:
	if T != 0 {
		goto cs
	}
	e4 = 0
	y = e4
	z = e4
	A = I
	B = d
	C = e
	D = 1546
	goto c
cq:
	iB = m.Env.PyObject_GetAttr(m, c, e2)
	a = m.M
	T = iB
	goto cr
cs:
	e5 = 0
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[329])))
	ac = Fn11790(m, T, iD, e5)
	a = m.M
	if ac == 0 {
		n = T
		o = e5
		p = I
		q = d
		r = e
		s = 1546
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e6 {
		goto aH
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e7
	if e7 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aH:
	e8 = 0
	e9 = Fn12021(m, I, ac)
	a = m.M
	if !(e8 <= e9) {
		y = e8
		z = ac
		A = I
		B = d
		C = e
		D = 1546
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fa {
		goto aI
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fb
	if fb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aI:
	fc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fc {
		goto aJ
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fd
	if fd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aJ:
	iE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if e9 == 0 {
		goto ct
	}
	iF = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[330])))
	if a8 == 0 {
		goto cu
	}
	iG = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, fe)
	a = m.M
	O = iG
cv:
	if O != 0 {
		goto cw
	}
	w = 1547
	x = d
	goto b
d:
	fB = m.G5
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if fC <= 1073741823 {
		goto cx
	}
	aj = fB
	ak = d
	al = e
	goto z
aK:
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
	goto d
ct:
	iM = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[326])))
	if a8 == 0 {
		goto cy
	}
	iN = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, fl)
	a = m.M
	P = iN
cz:
	if P != 0 {
		goto cA
	}
	w = 1548
	x = d
	goto b
cu:
	iH = m.Env.PyObject_GetAttr(m, c, fe)
	a = m.M
	O = iH
	goto cv
cw:
	iI = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[331])))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(iJ)+76))
	if fg == 0 {
		goto cB
	}
	iK = m.T0[fg].(func(*base.Module, int32, int32, int32) int32)(m, c, ff, O)
	a = m.M
	fh = iK
cC:
	fi = 0
	if fi <= fh {
		goto cD
	}
	aO = fi
	aP = O
	aQ = d
	aR = e
	aS = 1547
	goto Y
cB:
	iL = m.Env.PyObject_SetAttr(m, c, ff, O)
	a = m.M
	fh = iL
	goto cC
cD:
	fj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fj {
		goto d
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fk
	if fk == 0 {
		fA = O
		goto aK
	}
	goto d
cy:
	iO = m.Env.PyObject_GetAttr(m, c, fl)
	a = m.M
	P = iO
	goto cz
cA:
	iP = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[328])))
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if fn == 0 {
		goto cE
	}
	iR = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, c, fm)
	a = m.M
	U = iR
cF:
	if U != 0 {
		goto cG
	}
	aO = 0
	aP = P
	aQ = d
	aR = e
	aS = 1548
	goto Y
cE:
	iS = m.Env.PyObject_GetAttr(m, c, fm)
	a = m.M
	U = iS
	goto cF
cG:
	fo = 0
	fp = Fn12021(m, P, U)
	a = m.M
	if !(fo <= fp) {
		y = fo
		z = P
		A = U
		B = d
		C = e
		D = 1548
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fq {
		goto aL
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fr
	if fr != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aL:
	fs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fs {
		goto aM
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ft
	if ft != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	if fp == 0 {
		goto d
	}
	aD = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[332])))
	iU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[333])))
	iV = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[321])))
	iW = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[334])))
	V = Fn11784(m, aD+901064, 0, iT, F, iU, iV, iW)
	a = m.M
	if V == 0 {
		w = 1549
		x = d
		goto b
	}
	iX = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[331])))
	iY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(iY)+76))
	if fv == 0 {
		goto cH
	}
	iZ = m.T0[fv].(func(*base.Module, int32, int32, int32) int32)(m, c, fu, V)
	a = m.M
	fw = iZ
cI:
	fx = 0
	if fx <= fw {
		goto cJ
	}
	y = fx
	z = 0
	A = V
	B = d
	C = e
	D = 1549
	goto c
cH:
	i0 = m.Env.PyObject_SetAttr(m, c, fu, V)
	a = m.M
	fw = i0
	goto cI
cJ:
	fy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fy {
		goto d
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fz
	if fz != 0 {
		goto d
	}
	fA = V
	goto aK
cx:
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = fC + 1
	aj = fD
	ak = d
	al = e
	goto z
bl:
	fT = fJ
	fU = K
	fV = base.B2i32(K == 0)
	fW = e
	fX = fM
	goto Z
bk:
	fT = fP
	fU = J
	fV = base.B2i32(J == 0)
	fW = cc
	fX = fS
	goto Z
bi:
	fZ = 29262
	goto bj
bh:
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = f1
	bk = 0
	if f1 != 0 {
		ad = bk
		ae = aF
		af = aG
		ag = bk
		ah = aH
		ai = aI
		goto j
	}
	f2 = aE
	f3 = bk
	f4 = aF
	f5 = aG
	f6 = bk
	f7 = aH
	f8 = aI
	goto X
}
func Fn12240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, gC, b, cg, bw, bx, ch, by, ci, bz, cj, gD, gE, ck, gF, cl int32
	var gG, cm, aU, gH, bA, gI, aV, cn, bB, bC, co, bD, cp, gJ, cq, gK int32
	var cr, am, gL, cs, ct, gM, gN, gO, E, cu, aW, gP, c, cv, gQ, cw int32
	var cx, an, gR, gS, cy, cz, cA, cB, cC, F, cD, gT, gU, f, cE, cF int32
	var bE, bF, cG, cH, gV, gW, cI, cJ, aX, cK, gX, cL, bG, cM, cN, ao int32
	var gY, gZ, g0, g1, bH, cO, bI, cP, cQ, g2, g3, g4, bJ, aY, cR, bK int32
	var cS, cT, cU, bL, ap, aq, cV, cW, h, aZ, cX, cY, g5, bM, J, ar int32
	var g6, g7, cZ, c0, c1, c2, c3, as, e, c4, g8, bN, g9, at, c5, c6 int32
	var ha, hb, hc, c7, G, hd, he, bO, bP, c8, c9, da, db, dc, au, aa int32
	var dd, hf, R, de, df, dg, dh, hg, di, hh, dj, hi, hj, dk, dl, dm int32
	var dn, do, dp, hk, hl, dq, g, dr, ds, dt, hm, hn, du, dv, a0, dw int32
	var ho, dx, bQ, dy, dz, av, hp, hq, hr, hs, bR, dA, dB, dC, dD, ht int32
	var hu, hv, dE, a1, dF, bS, dG, dH, bT, dI, aw, ax, dJ, dK, i, bU int32
	var dL, dM, hw, bV, K, ay, hx, hy, dN, dO, dP, dQ, dR, t, v, hz int32
	var dS, hA, dT, hB, hC, dU, dV, dW, dX, hD, dY, hE, dZ, hF, hG, d0 int32
	var d1, d2, d3, d4, hH, d5, hI, d6, hJ, hK, j, hL, hM, d7, d8, d9 int32
	var bW, hN, bX, a2, ea, d, hO, eb, hP, ec, hQ, hR, k, hS, hT, ed int32
	var ee, ef, eg, hU, a3, bY, eh, L, a4, H, ei, ej, hV, hW, ek, hX int32
	var a5, bZ, el, em, en, eo, ep, az, eq, b0, b1, b2, hY, hZ, b3, er int32
	var a6, h0, h1, b4, b5, es, et, h2, h3, h4, h5, eu, ev, h6, b6, h7 int32
	var ew, h8, h9, ia, ib, ab, ic, id, aA, ex, ey, b7, ez, eA, ie, ig int32
	var u, ih, eB, ii, eC, ij, ik, l, eD, il, im, eE, eF, eG, in, a7 int32
	var b8, eH, N, aB, eI, eJ, io, ip, b9, ca, eK, eL, eM, eN, aC, cb int32
	var eO, eP, S, eQ, eR, eS, eT, iq, eU, ir, eV, is, it, eW, eX, eY int32
	var eZ, iu, e0, iv, e1, iw, ix, I, iy, e2, iz, e3, iA, iB, T, e4 int32
	var e5, iC, iD, ac, e6, e7, e8, e9, fa, fb, fc, fd, iE, a8, iF, fe int32
	var iG, iH, O, iI, ff, iJ, fg, iK, iL, fh, fi, fj, fk, iM, fl, iN int32
	var iO, P, iP, fm, iQ, fn, iR, iS, U, fo, fp, fq, fr, fs, ft, aD int32
	var iT, iU, iV, iW, V, iX, fu, iY, fv, iZ, i0, fw, fx, fy, fz, fA int32
	var fB, fC, fD, n, o, p, q, r, s, a9, ba, bb, bc, bd, be, bf int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, i1, fN, w, x, fO, fP, fQ int32
	var fR, cc, fS, i2, fT, fU, fV, fW, fX, fY, fZ, i3, i4, i5, bg, bh int32
	var bi, bj, aE, aF, aG, aH, aI, f0, f1, bk, f2, f3, f4, f5, f6, f7 int32
	var f8, ad, ae, af, ag, ah, ai, y, z, A, B, C, D, f9, ga, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, gb, gc, W, bl, bm, bn, gd int32
	var ge, cd, ce, gf, gg, cf, aj, ak, al, gh, gi, X, Y, gj, gk, Q int32
	var Z, gl, gm, bo, gn, gp, bp, gq, gr, bq, gs, gt, gu, br, i6, i7 int32
	var i8, bs, gv, gw, bt, gx, gy, bu, gz, gA, gB, aT int32
	var i9, ja int64
	_, _, _, _, _, _, _, _, _ = gL, gO, gR, g1, g4, hs, hv, i5, i8
	bv = 0
	gC = m.G0
	b = gC - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	cg = m.G1
	i9 = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ja
	if l3 == bv {
		goto H
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bw < 0 {
		goto o
	}
	if bw == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 29262
	gL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aP
	}
	cs = am + 7868
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	if l2 < 2 {
		goto aR
	}
	ct = 3
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	gM = m.G16
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_Format(m, gN, am+106450, b)
	a = m.M
f:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bt == 0 {
		goto p
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gx {
		goto p
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gy
	if gy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
p:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bu == 0 {
		goto q
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gz {
		goto q
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gA
	if gA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
q:
	gB = m.G1
	Fn11792(m, gB+85490, 2298, gB+1278)
	a = m.M
	aT = 0
g:
	m.G0 = b + 176
	return aT
o:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bs == 0 {
		goto f
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gv {
		goto f
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gw
	if gw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = br + 29262
	i6 = m.G16
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, br+106450, b+112)
	a = m.M
	goto o
e:
	cu = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[335])))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[336])))
	if cv < 1 {
		goto M
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if gQ != 12 {
		goto M
	}
	cw = m.G1
	cx = cv + -1
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[336]))) = cx
	an = *(*int32)(unsafe.Add(a, uint32(cw+1024580+cx<<2)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(an))) = 0
	gR = m.Env.PyObject_Init(m, an, aW)
	a = m.M
	m.Env.PyObject_GC_Track(m, an)
	a = m.M
	F = an
aT:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gP
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	f = m.Env.PyObject_VectorcallMethod(m, gU, b+144, int32(-2147483646), int32(0))
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto N
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	if cF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if f != 0 {
		goto aV
	}
	bE = 2329
	bF = F
O:
	cG = m.G1
	Fn11792(m, cG+85490, bE, cG+1278)
	a = m.M
	Q = 0
	Z = bF
h:
	gl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gl {
		goto P
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gm
	if gm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
P:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bo == 0 {
		goto r
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gn {
		goto r
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gp
	if gp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
r:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bp == 0 {
		goto s
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gq {
		goto s
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gr
	if gr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
s:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bq == 0 {
		aT = Q
		goto g
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gs {
		aT = Q
		goto g
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gt
	if gt != 0 {
		aT = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aT = Q
	goto g
H:
	switch l2 + -2 {
	case 0:
		bB = bv
		goto Q
	case 1:
		goto aW
	default:
		goto aO
	}
I:
	gD = m.G1
	gE = Fn11978(m, l3, l1+l2<<2, b+144, b+160, l2, bw, gD+86927)
	a = m.M
	if gE < 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ck != 0 {
		aU = ck
		goto aX
	}
	gF = m.G26
	cl = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < cl {
		goto aY
	}
	gG = m.G26
	*(*int32)(unsafe.Add(a, uint32(gG))) = cl + 1
aY:
	cm = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cm
	aU = cm
aX:
	if 1 < uint32(l2) {
		E = aU
		goto e
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if gH == 0 {
		gu = l2
		goto L
	}
	bA = l2 + 1
	if bA == 2 {
		E = aU
		goto e
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b+160+bA<<2)))
	if gI == 0 {
		gu = bA
		goto L
	}
	E = aU
	goto e
J:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cj {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cj + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bz
	goto I
K:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ci {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ci + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = by
	goto J
aN:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ch {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ch + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bx
	goto K
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < co {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = co + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cp + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bD
	if bB != 0 {
		E = bB
		goto e
	}
	gJ = m.G26
	cq = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < cq {
		goto a4
	}
	gK = m.G26
	*(*int32)(unsafe.Add(a, uint32(gK))) = cq + 1
a4:
	cr = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cr
	E = cr
	goto e
aW:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cn {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cn + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aV
	bB = aV
	goto Q
aP:
	cs = am + 8549
	goto aQ
aR:
	ct = 2
	goto aS
aV:
	cH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gV = m.G13
	if cH == gV {
		goto a6
	}
	gW = m.G11
	if cH != gW {
		goto a7
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cI != 2 {
		ao = cI
		goto R
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cK {
		cL = cJ
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cK + 1
	gX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cL = gX
a8:
	bG = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if cM <= 1073741823 {
		cT = cM
		cU = aX
		bL = bG
		goto S
	}
	ap = aX
	aq = bG
T:
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cV {
		as = ap
		e = aq
		goto i
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cW
	if cW == 0 {
		c1 = f
		c2 = ap
		c3 = aq
		goto U
	}
	as = ap
	e = aq
i:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = as
	c4 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[321])))
	bN = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[338])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, g8, bN, g9)
	a = m.M
	if at == 0 {
		goto a9
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c5 {
		G = at
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = c5 + 1
	G = at
V:
	hd = *(*int32)(unsafe.Add(a, uint32(G)+4))
	he = m.G32
	if hd == he {
		goto ba
	}
	dc = b + 148
	au = G
	aa = 0
	dd = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	hf = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hf
	R = Fn11785(m, au, dc, dd)
	a = m.M
	if aa == 0 {
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < de {
		goto t
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = df
	if df != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	dg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dg {
		goto W
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dh
	if dh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
W:
	if R == 0 {
		goto u
	}
	hg = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[323])))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(hh)+76))
	if dj == 0 {
		goto bc
	}
	hi = m.T0[dj].(func(*base.Module, int32, int32, int32) int32)(m, c, di, R)
	a = m.M
	dk = hi
bd:
	dl = 0
	if dl <= dk {
		goto be
	}
	dm = 0
	n = R
	o = dm
	p = dm
	q = dl
	r = e
	s = 2331
a:
	a9 = n
	ba = o
	bb = 0
	bc = p
	bd = q
	be = r
	bf = s
bf:
	fE = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fE {
		ad = ba
		ae = bb
		af = bc
		ag = bd
		ah = be
		ai = bf
		goto j
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fF
	if fF == 0 {
		f2 = a9
		f3 = ba
		f4 = bb
		f5 = bc
		f6 = bd
		f7 = be
		f8 = bf
		goto X
	}
	ad = ba
	ae = bb
	af = bc
	ag = bd
	ah = be
	ai = bf
j:
	if af == 0 {
		aJ = ad
		aK = ae
		aL = ag
		aM = ah
		aN = ai
		goto v
	}
	y = ad
	z = ae
	A = af
	B = ag
	C = ah
	D = ai
c:
	f9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f9 {
		aJ = y
		aK = z
		aL = B
		aM = C
		aN = D
		goto v
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ga
	if ga != 0 {
		aJ = y
		aK = z
		aL = B
		aM = C
		aN = D
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aJ = y
	aK = z
	aL = B
	aM = C
	aN = D
v:
	if aK == 0 {
		W = aJ
		bl = aL
		bm = aM
		bn = aN
		goto w
	}
	aO = aJ
	aP = aK
	aQ = aL
	aR = aM
	aS = aN
Y:
	gb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gb {
		W = aO
		bl = aQ
		bm = aR
		bn = aS
		goto w
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gc
	if gc != 0 {
		W = aO
		bl = aQ
		bm = aR
		bn = aS
		goto w
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	W = aO
	bl = aQ
	bm = aR
	bn = aS
w:
	if W == 0 {
		goto x
	}
	gd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gd {
		goto x
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ge
	if ge != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	cd = bl
	ce = bm
	gf = bn
bg:
	gg = m.G1
	Fn11792(m, gg+85490, gf, gg+1278)
	a = m.M
	cf = 0
	if ce == cf {
		X = cf
		Y = cd
		goto y
	}
	aj = cf
	ak = cd
	al = ce
z:
	gh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gh {
		X = aj
		Y = ak
		goto y
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gi
	if gi != 0 {
		X = aj
		Y = ak
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	X = aj
	Y = ak
y:
	if Y == 0 {
		Q = X
		Z = F
		goto h
	}
	gj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gj {
		Q = X
		Z = F
		goto h
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gk
	if gk != 0 {
		Q = X
		Z = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	Q = X
	Z = F
	goto h
M:
	gS = *(*int32)(unsafe.Add(a, uint32(aW)+152))
	cy = m.T0[gS].(func(*base.Module, int32, int32) int32)(m, aW, 0)
	a = m.M
	if cy != 0 {
		F = cy
		goto aT
	}
	cz = 2298
	cA = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < cB {
		bE = cz
		bF = cA
		goto O
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB + 1
	bE = cz
	bF = cC
	goto O
X:
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
	ad = f3
	ae = f4
	af = f5
	ag = f6
	ah = f7
	ai = f8
	goto j
A:
	f0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if f0 <= 1073741823 {
		goto bh
	}
	ad = 0
	ae = aF
	af = aG
	ag = 0
	ah = aH
	ai = aI
	goto j
B:
	bj = 0
	if bg == bj {
		cd = bj
		ce = bh
		gf = bi
		goto bg
	}
	aE = bg
	aF = bj
	aG = bj
	aH = bh
	aI = bi
	goto A
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fT
	fY = m.G1
	if fV != 0 {
		goto bi
	}
	fZ = 107070
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fY + fZ
	i3 = m.G34
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_Format(m, i4, fY+55352, b+64)
	a = m.M
	bg = fU
	bh = fW
	bi = fX
	goto B
aa:
	fQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fQ {
		goto ab
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fR
	if fR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cc = 0
	fS = 2329
	i2 = Fn12053(m)
	a = m.M
	if i2 == cc {
		goto bk
	}
	bg = J
	bh = cc
	bi = fS
	goto B
b:
	fO = m.G1
	Fn11792(m, fO+85490, w, fO+1278)
	a = m.M
	aj = 0
	ak = x
	al = e
	goto z
ac:
	w = fN
	x = 0
	goto b
u:
	fN = 2331
	goto ac
ad:
	fK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fK {
		goto ae
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fL
	if fL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	fM = 2332
	i1 = Fn12053(m)
	a = m.M
	if i1 == 0 {
		goto bl
	}
	bg = K
	bh = e
	bi = fM
	goto B
af:
	aE = fI
	aF = fG
	aG = fH
	aH = e
	aI = 2332
	goto A
ag:
	w = 2338
	x = d
	goto b
U:
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	as = c2
	e = c3
	goto i
bm:
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cX {
		goto ah
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cY
	if cY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(g5)+112))
	J = m.T0[bM].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if J != 0 {
		goto bn
	}
	fP = 0
	goto aa
ai:
	aZ = 0
	n = f
	o = aZ
	p = aZ
	q = aZ
	r = aZ
	s = 2329
	goto a
a7:
	h = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if h != 0 {
		goto bm
	}
	goto ai
S:
	*(*int32)(unsafe.Add(a, uint32(bL))) = cT + 1
	ap = cU
	aq = bL
	goto T
bo:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cR {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cR + 1
bp:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741824 <= cS {
		ap = aY
		aq = bK
		goto T
	}
	cT = cS
	cU = aY
	bL = bK
	goto S
R:
	if ao < 3 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	gY = m.G1
	gZ = m.G34
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, gY+106534, b+80)
	a = m.M
	goto ai
a6:
	cN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cN == 2 {
		goto bo
	}
	ao = cN
	goto R
bq:
	bH = 0
	cO = 2329
	if !(bH <= ao) {
		bI = 0
		n = f
		o = bI
		p = bI
		q = bI
		r = bH
		s = cO
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	cP = m.G1
	if ao == 1 {
		goto br
	}
	cQ = 29262
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cP + cQ
	g2 = m.G34
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, cP+55352, b+96)
	a = m.M
	bJ = 0
	n = f
	o = bJ
	p = bJ
	q = bJ
	r = bH
	s = cO
	goto a
br:
	cQ = 107070
	goto bs
bn:
	ar = m.T0[bM].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if ar == 0 {
		fP = 1
		goto aa
	}
	g6 = m.T0[bM].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	g7 = Fn12054(m, g6, 2)
	a = m.M
	if !(0 <= g7) {
		aE = J
		aF = h
		aG = ar
		aH = 0
		aI = 2329
		goto A
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cZ {
		as = J
		e = ar
		goto i
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c0
	if c0 != 0 {
		as = J
		e = ar
		goto i
	}
	c1 = h
	c2 = J
	c3 = ar
	goto U
a9:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bt
	}
	ha = m.G20
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_GivenExceptionMatches(m, c6, hb)
	a = m.M
	if hc == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	c7 = Fn11799(m, bN)
	a = m.M
	if c7 == 0 {
		goto u
	}
	G = c7
	goto V
ba:
	bO = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < c8 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = c8 + 1
bu:
	c9 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < c9 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = c9 + 1
bv:
	da = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < da {
		goto aj
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = db
	if db != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aj:
	dc = b + 144
	au = bO
	aa = bP
	dd = 2
	goto bb
bc:
	hj = m.Env.PyObject_SetAttr(m, c, di, R)
	a = m.M
	dk = hj
	goto bd
be:
	dn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dn {
		goto ak
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = do
	if do != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ak:
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dp + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	dq = 0
	g = m.Env.PyObject_VectorcallMethod(m, hl, b+144, int32(-2147483646), dq)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto al
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	if ds != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if g == 0 {
		w = 2332
		x = dq
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hm = m.G13
	if dt == hm {
		goto bx
	}
	hn = m.G11
	if dt != hn {
		goto by
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if du != 2 {
		av = du
		goto am
	}
	dv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dw {
		dx = dv
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dw + 1
	ho = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dx = ho
bz:
	bQ = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if dy <= 1073741823 {
		dH = dy
		bT = bQ
		dI = a0
		goto an
	}
	aw = bQ
	ax = a0
ao:
	dJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dJ {
		t = aw
		v = ax
		goto k
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dK
	if dK == 0 {
		dP = g
		dQ = aw
		dR = ax
		goto ap
	}
	t = aw
	v = ax
k:
	hz = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[325])))
	hA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hA)+76))
	if dT == 0 {
		goto bA
	}
	hB = m.T0[dT].(func(*base.Module, int32, int32, int32) int32)(m, c, dS, v)
	a = m.M
	dU = hB
bB:
	dV = 0
	if dU < dV {
		fG = dV
		fH = t
		fI = v
		goto af
	}
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dW {
		goto aq
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dX
	if dX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aq:
	hD = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[326])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(hE)+76))
	if dZ == 0 {
		goto bC
	}
	hF = m.T0[dZ].(func(*base.Module, int32, int32, int32) int32)(m, c, dY, t)
	a = m.M
	d0 = hF
bD:
	d1 = 0
	if d1 <= d0 {
		goto bE
	}
	d2 = 0
	y = d2
	z = d2
	A = t
	B = d1
	C = e
	D = 2332
	goto c
ap:
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	t = dQ
	v = dR
	goto k
bF:
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dL {
		goto ar
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dM
	if dM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	hw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(hw)+112))
	K = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if K != 0 {
		goto bG
	}
	fJ = 0
	goto ad
as:
	bU = 0
	n = g
	o = bU
	p = bU
	q = bU
	r = e
	s = 2332
	goto a
by:
	i = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if i != 0 {
		goto bF
	}
	goto as
an:
	*(*int32)(unsafe.Add(a, uint32(bT))) = dH + 1
	aw = bT
	ax = dI
	goto ao
bH:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dF {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dF + 1
bI:
	bS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dG = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741824 <= dG {
		aw = bS
		ax = a1
		goto ao
	}
	dH = dG
	bT = bS
	dI = a1
	goto an
am:
	if av < 3 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	hp = m.G1
	hq = m.G34
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, hp+106534, b+32)
	a = m.M
	goto as
bx:
	dz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dz == 2 {
		goto bH
	}
	av = dz
	goto am
bJ:
	bR = 0
	dA = 2332
	if !(bR <= av) {
		dB = 0
		n = g
		o = dB
		p = dB
		q = bR
		r = e
		s = dA
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	dC = m.G1
	if av == 1 {
		goto bK
	}
	dD = 29262
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dC + dD
	ht = m.G34
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, dC+55352, b+48)
	a = m.M
	dE = 0
	n = g
	o = dE
	p = dE
	q = bR
	r = e
	s = dA
	goto a
bK:
	dD = 107070
	goto bL
bG:
	ay = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ay == 0 {
		fJ = 1
		goto ad
	}
	hx = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	hy = Fn12054(m, hx, 2)
	a = m.M
	if hy < 0 {
		fG = i
		fH = ay
		fI = K
		goto af
	}
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		t = ay
		v = K
		goto k
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		t = ay
		v = K
		goto k
	}
	dP = i
	dQ = ay
	dR = K
	goto ap
bA:
	hC = m.Env.PyObject_SetAttr(m, c, dS, v)
	a = m.M
	dU = hC
	goto bB
bC:
	hG = m.Env.PyObject_SetAttr(m, c, dY, t)
	a = m.M
	d0 = hG
	goto bD
bE:
	d3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d3 {
		goto at
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d4
	if d4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
at:
	hH = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[323])))
	hI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if d6 == 0 {
		goto bM
	}
	hJ = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, d5)
	a = m.M
	j = hJ
bN:
	if j != 0 {
		goto bO
	}
	fN = 2333
	goto ac
bM:
	hK = m.Env.PyObject_GetAttr(m, c, d5)
	a = m.M
	j = hK
	goto bN
bO:
	hL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hM = m.G27
	if hL != hM {
		goto bP
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d7 <= 1073741823 {
		goto bQ
	}
	d = j
C:
	hO = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[325])))
	hP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if ec == 0 {
		goto bR
	}
	hQ = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, c, eb)
	a = m.M
	k = hQ
bS:
	if k != 0 {
		goto bT
	}
	w = 2334
	x = d
	goto b
au:
	if 1073741823 < bX {
		d = a2
		goto C
	}
	ea = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ea
	if ea != 0 {
		d = a2
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = a2
	goto C
bP:
	d9 = m.Env.PyNumber_Long(m, j)
	a = m.M
	if d9 != 0 {
		goto bU
	}
	bW = 0
	n = j
	o = bW
	p = bW
	q = bW
	r = e
	s = 2333
	goto a
bQ:
	d8 = d7 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = d8
	bX = d8
	a2 = j
	goto au
bU:
	hN = *(*int32)(unsafe.Add(a, uint32(j)))
	bX = hN
	a2 = d9
	goto au
bR:
	hR = m.Env.PyObject_GetAttr(m, c, eb)
	a = m.M
	k = hR
	goto bS
bT:
	hS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hT = m.G27
	if hS != hT {
		goto bV
	}
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if ed <= 1073741823 {
		goto bW
	}
	L = k
D:
	a4 = 0
	H = Fn12186(m, d, L)
	a = m.M
	if H != 0 {
		goto bX
	}
	n = L
	o = 0
	p = a4
	q = d
	r = e
	s = 2334
	goto a
av:
	if 1073741823 < bY {
		L = a3
		goto D
	}
	eh = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eh
	if eh != 0 {
		L = a3
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	L = a3
	goto D
bV:
	ef = m.Env.PyNumber_Long(m, k)
	a = m.M
	if ef != 0 {
		goto bY
	}
	eg = 0
	y = eg
	z = eg
	A = k
	B = d
	C = e
	D = 2334
	goto c
bW:
	ee = ed + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ee
	a3 = k
	bY = ee
	goto av
bY:
	hU = *(*int32)(unsafe.Add(a, uint32(k)))
	a3 = ef
	bY = hU
	goto av
bX:
	ei = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ei {
		goto aw
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ej
	if ej != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	hV = m.G5
	if H != hV {
		goto bZ
	}
	hW = m.G5
	if d == hW {
		goto E
	}
	b5 = 1
ax:
	es = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < es {
		goto ay
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = et
	if et != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ay:
	if b5 == 0 {
		goto l
	}
	h2 = m.G26
	if E == h2 {
		goto az
	}
	h3 = m.G14
	if E == h3 {
		goto az
	}
	h4 = m.G5
	if E != h4 {
		goto b0
	}
az:
	h5 = m.G26
	ev = base.B2i32(E == h5)
b1:
	if ev == 0 {
		goto b2
	}
	h6 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[327])))
	h7 = m.G5
	if b6 == h7 {
		goto b3
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(ew)+84))
	h9 = m.G33
	if ew == h9 {
		goto aA
	}
	if h8&268435456 == 0 {
		goto aA
	}
b3:
	ia = m.Env.PyNumber_Remainder(m, b6, c)
	a = m.M
	ab = ia
b4:
	if ab == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	ic = m.G34
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	aA = Fn11785(m, id, b+148, -2147483647)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ex {
		goto aB
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ey
	if ey != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aB:
	if aA == 0 {
		goto m
	}
	b7 = 0
	Fn11826(m, aA, b7, b7, b7)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ez {
		goto m
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eA
	if eA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
m:
	w = 2336
	x = d
	goto b
F:
	b5 = base.B2i32(b4 != 0)
	goto ax
b5:
	h0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = h0 - h1
	goto F
n:
	b5 = a6
	goto ax
E:
	a6 = 0
	goto n
bZ:
	ek = 1
	hX = m.G5
	if d == hX {
		a6 = ek
		goto n
	}
	if H == d {
		goto E
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a5 != bZ {
		goto b6
	}
	az = int32(uint32(a5) >> 3)
b7:
	if az == 0 {
		goto E
	}
	if az == 1 {
		goto b5
	}
	eq = az<<2 + 8
	b0 = H + eq
	b1 = d + eq
	b2 = az
b8:
	hY = *(*int32)(unsafe.Add(a, uint32(b0)))
	hZ = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = hY - hZ
	if uint32(b2) < 2 {
		b4 = b3
		goto F
	}
	er = -4
	if b3 == 0 {
		b0 = b0 + er
		b1 = b1 + er
		b2 = b2 + -1
		goto b8
	}
	b4 = b3
	goto F
b6:
	el = 3
	em = a5 & el
	if em != bZ&el {
		a6 = ek
		goto n
	}
	en = 1
	eo = 3
	ep = int32(uint32(a5) >> (uint(eo) % 32))
	if base.B2i32(ep-int32(uint32(bZ)>>(uint(eo)%32)) != 0)&base.B2i32(em != en) != 0 {
		a6 = en
		goto n
	}
	az = ep
	goto b7
l:
	iu = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[326])))
	iv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if e1 == 0 {
		goto b9
	}
	iw = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, c, e0)
	a = m.M
	I = iw
ca:
	if I != 0 {
		goto cb
	}
	w = 2341
	x = d
	goto b
b0:
	eu = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= eu {
		ev = eu
		goto b1
	}
	w = 2335
	x = d
	goto b
b2:
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[338])))
	u = Fn11787(m, ig)
	a = m.M
	if u == 0 {
		goto ag
	}
	ih = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[325])))
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if eC == 0 {
		goto cc
	}
	ij = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, c, eB)
	a = m.M
	l = ij
cd:
	eD = 2339
	if l != 0 {
		goto ce
	}
	n = u
	o = 0
	p = a4
	q = d
	r = e
	s = eD
	goto a
aA:
	ib = m.Env.PyUnicode_Format(m, b6, c)
	a = m.M
	ab = ib
	goto b4
cc:
	ik = m.Env.PyObject_GetAttr(m, c, eB)
	a = m.M
	l = ik
	goto cd
ce:
	il = *(*int32)(unsafe.Add(a, uint32(l)+4))
	im = m.G27
	if il != im {
		goto cf
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l)))
	if eE <= 1073741823 {
		goto cg
	}
	N = l
G:
	aB = Fn12186(m, d, N)
	a = m.M
	if aB != 0 {
		goto ch
	}
	n = u
	o = N
	p = a4
	q = d
	r = e
	s = 2338
	goto a
aC:
	if 1073741823 < b8 {
		N = a7
		goto G
	}
	eH = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eH
	if eH != 0 {
		N = a7
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	N = a7
	goto G
cf:
	eG = m.Env.PyNumber_Long(m, l)
	a = m.M
	if eG != 0 {
		goto ci
	}
	a9 = u
	ba = 0
	bb = l
	bc = a4
	bd = d
	be = e
	bf = eD
	goto bf
cg:
	eF = eE + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = eF
	a7 = l
	b8 = eF
	goto aC
ci:
	in = *(*int32)(unsafe.Add(a, uint32(l)))
	a7 = eG
	b8 = in
	goto aC
ch:
	eI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eI {
		goto aD
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eJ
	if eJ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aD:
	io = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ip = m.G32
	if io == ip {
		goto cj
	}
	aC = u
	cb = 0
	eO = b + 148
	eP = -2147483647
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aB
	S = Fn11785(m, aC, eO, eP)
	a = m.M
	Fn11751(m, cb)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eQ {
		goto aE
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eR
	if eR != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aE:
	eS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eS {
		goto aF
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eT
	if eT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aF:
	if S == 0 {
		goto ag
	}
	iq = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[323])))
	ir = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(ir)+76))
	if eV == 0 {
		goto cl
	}
	is = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, c, eU, S)
	a = m.M
	eW = is
cm:
	eX = 0
	if eX <= eW {
		goto cn
	}
	y = eX
	z = 0
	A = S
	B = d
	C = e
	D = 2338
	goto c
cj:
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < eK {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = eK + 1
co:
	eL = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eL {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = eL + 1
cp:
	eM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eM {
		goto aG
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eN
	if eN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aG:
	aC = b9
	cb = ca
	eO = b + 144
	eP = 2
	goto ck
cl:
	it = m.Env.PyObject_SetAttr(m, c, eU, S)
	a = m.M
	eW = it
	goto cm
cn:
	eY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eY {
		goto l
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eZ
	if eZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto l
b9:
	ix = m.Env.PyObject_GetAttr(m, c, e0)
	a = m.M
	I = ix
	goto ca
cb:
	iy = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[328])))
	iz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if e3 == 0 {
		goto cq
	}
	iA = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, c, e2)
	a = m.M
	T = iA
cr:
	if T != 0 {
		goto cs
	}
	e4 = 0
	y = e4
	z = e4
	A = I
	B = d
	C = e
	D = 2341
	goto c
cq:
	iB = m.Env.PyObject_GetAttr(m, c, e2)
	a = m.M
	T = iB
	goto cr
cs:
	e5 = 0
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[329])))
	ac = Fn11790(m, T, iD, e5)
	a = m.M
	if ac == 0 {
		n = T
		o = e5
		p = I
		q = d
		r = e
		s = 2341
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e6 {
		goto aH
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e7
	if e7 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aH:
	e8 = 0
	e9 = Fn12021(m, I, ac)
	a = m.M
	if !(e8 <= e9) {
		y = e8
		z = ac
		A = I
		B = d
		C = e
		D = 2341
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fa {
		goto aI
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fb
	if fb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aI:
	fc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fc {
		goto aJ
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fd
	if fd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aJ:
	iE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if e9 == 0 {
		goto ct
	}
	iF = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[330])))
	if a8 == 0 {
		goto cu
	}
	iG = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, fe)
	a = m.M
	O = iG
cv:
	if O != 0 {
		goto cw
	}
	w = 2342
	x = d
	goto b
d:
	fB = m.G5
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if fC <= 1073741823 {
		goto cx
	}
	aj = fB
	ak = d
	al = e
	goto z
aK:
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
	goto d
ct:
	iM = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[326])))
	if a8 == 0 {
		goto cy
	}
	iN = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, fl)
	a = m.M
	P = iN
cz:
	if P != 0 {
		goto cA
	}
	w = 2343
	x = d
	goto b
cu:
	iH = m.Env.PyObject_GetAttr(m, c, fe)
	a = m.M
	O = iH
	goto cv
cw:
	iI = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[331])))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(iJ)+76))
	if fg == 0 {
		goto cB
	}
	iK = m.T0[fg].(func(*base.Module, int32, int32, int32) int32)(m, c, ff, O)
	a = m.M
	fh = iK
cC:
	fi = 0
	if fi <= fh {
		goto cD
	}
	aO = fi
	aP = O
	aQ = d
	aR = e
	aS = 2342
	goto Y
cB:
	iL = m.Env.PyObject_SetAttr(m, c, ff, O)
	a = m.M
	fh = iL
	goto cC
cD:
	fj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fj {
		goto d
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fk
	if fk == 0 {
		fA = O
		goto aK
	}
	goto d
cy:
	iO = m.Env.PyObject_GetAttr(m, c, fl)
	a = m.M
	P = iO
	goto cz
cA:
	iP = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[328])))
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if fn == 0 {
		goto cE
	}
	iR = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, c, fm)
	a = m.M
	U = iR
cF:
	if U != 0 {
		goto cG
	}
	aO = 0
	aP = P
	aQ = d
	aR = e
	aS = 2343
	goto Y
cE:
	iS = m.Env.PyObject_GetAttr(m, c, fm)
	a = m.M
	U = iS
	goto cF
cG:
	fo = 0
	fp = Fn12021(m, P, U)
	a = m.M
	if !(fo <= fp) {
		y = fo
		z = P
		A = U
		B = d
		C = e
		D = 2343
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fq {
		goto aL
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fr
	if fr != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aL:
	fs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fs {
		goto aM
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ft
	if ft != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	if fp == 0 {
		goto d
	}
	aD = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[339])))
	iU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[333])))
	iV = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[321])))
	iW = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[340])))
	V = Fn11784(m, aD+901200, 0, iT, F, iU, iV, iW)
	a = m.M
	if V == 0 {
		w = 2344
		x = d
		goto b
	}
	iX = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[331])))
	iY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(iY)+76))
	if fv == 0 {
		goto cH
	}
	iZ = m.T0[fv].(func(*base.Module, int32, int32, int32) int32)(m, c, fu, V)
	a = m.M
	fw = iZ
cI:
	fx = 0
	if fx <= fw {
		goto cJ
	}
	y = fx
	z = 0
	A = V
	B = d
	C = e
	D = 2344
	goto c
cH:
	i0 = m.Env.PyObject_SetAttr(m, c, fu, V)
	a = m.M
	fw = i0
	goto cI
cJ:
	fy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fy {
		goto d
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fz
	if fz != 0 {
		goto d
	}
	fA = V
	goto aK
cx:
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = fC + 1
	aj = fD
	ak = d
	al = e
	goto z
bl:
	fT = fJ
	fU = K
	fV = base.B2i32(K == 0)
	fW = e
	fX = fM
	goto Z
bk:
	fT = fP
	fU = J
	fV = base.B2i32(J == 0)
	fW = cc
	fX = fS
	goto Z
bi:
	fZ = 29262
	goto bj
bh:
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = f1
	bk = 0
	if f1 != 0 {
		ad = bk
		ae = aF
		af = aG
		ag = bk
		ah = aH
		ai = aI
		goto j
	}
	f2 = aE
	f3 = bk
	f4 = aF
	f5 = aG
	f6 = bk
	f7 = aH
	f8 = aI
	goto X
}
