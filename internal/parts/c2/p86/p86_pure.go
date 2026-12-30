//go:build !arm64 && !amd64

package p86

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p85"
	"unsafe"
)

func Fn492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cv, b, aw, cw, K, ax, ad, ay, ae, az, af, cx, cy, ag, aA, ah int32
	var aB, L, cz, cA, cB, ai, cC, cD, aC, aj, ak, aD, cE, aE, aF, al int32
	var v, w, cF, cG, cH, cI, aG, o, cJ, am, p, aH, aI, cK, n, aJ int32
	var cL, cM, h, aK, aL, aM, aN, an, cN, aO, aP, q, cO, aQ, aR, cP int32
	var cQ, aS, d, cR, aT, aU, r, aV, aW, aX, N, cS, s, aY, cT, O int32
	var ao, aZ, a0, a1, a2, D, x, a3, a4, ap, c, a5, a6, a7, a8, a9 int32
	var ba, bb, E, cU, aq, t, cV, bc, ar, bd, as, be, cW, P, e, f int32
	var bf, cX, cY, Q, bg, bh, bi, bj, R, bk, bl, bm, bn, bo, bp, bq int32
	var cZ, br, c0, bs, c1, bt, y, z, A, B, c2, bu, c3, c4, c5, bv int32
	var c6, c7, c8, c9, g, bw, bx, by, bz, da, db, dc, dd, de, at, bA int32
	var bB, df, au, bC, S, bD, bE, bF, bG, F, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, T, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var dg, dh, b2, di, dj, dk, dl, C, b3, b4, b5, b6, dm, dn, av, b7 int32
	var b8, u, i, j, U, b9, ca, V, cb, cc, G, H, W, cd, ce, X int32
	var cf, cg, ch, k, l, ci, cj, ck, cl, Y, cm, cn, Z, co, cp, I int32
	var aa, do, dp, dq, ab, cq, cr, ac, cs, ct, cu, J int32
	var dr int64
	_, _ = cB, dq
	cv = m.G0
	b = cv - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aw = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cw
	dr = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dr
	if l3 == 0 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto E
	}
	ax = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto F
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 17931
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 21106
	cz = m.G13
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, L+104387, b)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ac == 0 {
		goto j
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cs {
		goto j
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ct
	if ct != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	cu = m.G1
	Fn225(m, cu+17918, 989, cu+2828)
	a = m.M
	J = 0
g:
	m.G0 = b + 96
	return J
e:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ab == 0 {
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cq {
		goto f
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cr
	if cr != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 17931
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 21106
	do = m.G13
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, aa+104387, b+32)
	a = m.M
	goto e
aa:
	I = v + 2
	goto b
ab:
	I = v + 3
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	p = m.Env.PyMemoryView_FromObject(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	if p != 0 {
		goto ac
	}
	G = 994
	H = am
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cd {
		goto k
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ce
	if ce != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if X == 0 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cf {
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cg
	if cg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	ch = m.G1
	Fn225(m, ch+17918, G, ch+2828)
	a = m.M
	k = 0
	l = H
c:
	if p == 0 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto m
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ck {
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cl
	if cl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Y == 0 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		goto o
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cn
	if cn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Z == 0 {
		J = k
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		J = k
		goto g
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cp
	if cp != 0 {
		J = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	J = k
	goto g
G:
	aC = (2 - l2) & 3
	if aC == 0 {
		al = l2
		goto ad
	}
	aj = l2
	ak = b + 64 + l2<<2
	aD = aC
ae:
	cE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cE == 0 {
		I = aj
		goto b
	}
	aE = aj + 1
	aF = aD + -1
	if aF != 0 {
		aj = aE
		ak = ak + 4
		aD = aF
		goto ae
	}
	al = aE
ad:
	if uint32(l2+1) < 3 {
		goto h
	}
	v = al
	w = b + 64 + al<<2
af:
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	if cF == 0 {
		I = v
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cG != 0 {
		goto ag
	}
	I = v + 1
	goto b
X:
	ai = 0
	cC = m.G1
	cD = Fn351(m, l3, ax, b+72, ai, b+64, l2, K, cC+17931, ai)
	a = m.M
	if cD < ai {
		goto e
	}
	goto G
E:
	if l2 != 2 {
		goto Z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aA + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aB + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	goto h
F:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < az {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = az + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	af = 0
	cx = m.G1
	cy = Fn351(m, l3, ax, b+72, af, b+64, l2, K, cx+17931, af)
	a = m.M
	if cy < af {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto G
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ay {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ay + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	goto F
ag:
	cH = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cH == 0 {
		goto aa
	}
	cI = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cI == 0 {
		goto ab
	}
	aG = v + 4
	if aG != 2 {
		v = aG
		w = w + 16
		goto af
	}
	goto h
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aH + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	aI = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cK
	n = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	if n == 0 {
		u = o
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ + 1
am:
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[4])))
	h = m.Env.PyObject_VectorcallMethod(m, cM, b+72, int32(-2147483647), n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto H
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto I
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	if h == an {
		u = an
		goto a
	}
	cN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[5])))
	q = m.Env.X_PyType_Lookup(m, aO, aP)
	a = m.M
	if q == 0 {
		goto an
	}
	cO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cO)+136))
	if aQ != 0 {
		goto ao
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		d = q
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aR + 1
	d = q
J:
	cR = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[6])))
	r = m.Env.X_PyType_Lookup(m, aT, aU)
	a = m.M
	if r == 0 {
		goto ap
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+136))
	if aW != 0 {
		goto aq
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aX + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	s = r
	aY = aV
as:
	cT = m.G22
	if aY == cT {
		goto at
	}
	D = s
	x = 0
	a3 = b + 76
	a4 = -2147483648
au:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	c = Fn236(m, D, a3, a4, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	if x == ap {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto p
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto K
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	if c == a9 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto L
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aq = cU
av:
	t = *(*int32)(unsafe.Add(a, uint32(aq)))
	if t == 0 {
		goto aw
	}
	cV = m.G5
	if t != cV {
		goto ax
	}
aw:
	bc = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bc != 0 {
		aq = bc
		goto av
	}
	ar = 0
	P = ar
	e = ar
	f = ar
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, cY, b+72, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto M
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	if Q == bi {
		goto aA
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = P
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	if R == bk {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bl {
		goto r
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bm
	if bm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	if e == 0 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto s
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if f == 0 {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	cZ = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[8])))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(c0)+64))
	if bs != 0 {
		goto aB
	}
	c1 = m.Env.PyObject_Call(m, d, br, int32(0))
	a = m.M
	C = c1
N:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto O
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if C != 0 {
		goto aC
	}
	i = 0
	j = c
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if U == 0 {
		goto u
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		goto u
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ca
	if ca != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	V = 995
	if i == 0 {
		G = V
		H = j
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		G = V
		H = j
		goto i
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		G = V
		H = j
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	G = V
	H = j
	goto i
a:
	i = u
	j = 0
	goto d
ao:
	aS = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, q, h, aO)
	a = m.M
	if aS != 0 {
		d = aS
		goto J
	}
	u = 0
	goto a
an:
	cP = m.G4
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	m.Env.PyErr_SetObject(m, cQ, aP)
	a = m.M
	u = 0
	goto a
q:
	av = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		u = av
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		u = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	u = av
	goto a
ap:
	dm = m.G4
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	m.Env.PyErr_SetObject(m, dn, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto q
aq:
	N = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, r, h, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	if N == 0 {
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	s = N
	aY = cS
	goto as
at:
	O = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aZ + 1
aD:
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a0 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto P
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	D = O
	x = ao
	a3 = b + 72
	a4 = 1
	goto au
ax:
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bd + 1
aF:
	as = *(*int32)(unsafe.Add(a, uint32(t)+4))
	be = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < be {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = be + 1
aG:
	cW = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	P = t
	e = as
	f = cW
	goto ay
aB:
	dg = m.G1
	dh = m.Env.Py_EnterRecursiveCall(m, dg+8445)
	a = m.M
	if dh != 0 {
		goto Q
	}
	b2 = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, d, br, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b2 != 0 {
		C = b2
		goto N
	}
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di != 0 {
		goto Q
	}
	dj = m.G1
	dk = m.G18
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	m.Env.PyErr_SetString(m, dl, dj+40250)
	a = m.M
Q:
	C = 0
	goto N
aA:
	bt = m.G1
	Fn225(m, bt+17918, 996, bt+2828)
	a = m.M
	Fn226(m, E, b+84, b+92, b+88)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if B == 0 {
		goto v
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(c2)+64))
	if bu != 0 {
		goto aH
	}
	c3 = m.Env.PyObject_Call(m, d, B, int32(0))
	a = m.M
	g = c3
R:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto S
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	by = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < by {
		goto T
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bz
	if bz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	if g == 0 {
		goto v
	}
	da = m.G12
	if g == da {
		goto U
	}
	db = m.G11
	if g == db {
		goto U
	}
	dc = m.G5
	if g != dc {
		goto aI
	}
U:
	dd = m.G12
	at = base.B2i32(g == dd)
aJ:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto V
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	if at < 0 {
		goto v
	}
	if at != 0 {
		goto aK
	}
	df = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn264(m, df, y, z, A)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
v:
	bC = *(*int32)(unsafe.Add(a, uint32(E)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = P
	if S == 0 {
		goto w
	}
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bD {
		goto w
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bE
	if bE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto x
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	F = 0
	if f == F {
		i = F
		j = c
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		i = F
		j = c
		goto d
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		i = F
		j = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = F
	j = c
	goto d
aK:
	if y == 0 {
		goto y
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bJ {
		goto y
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bK
	if bK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	if z == bL {
		goto z
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		goto z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	if A == bO {
		goto A
	}
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		goto A
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ
	if bQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	bR = *(*int32)(unsafe.Add(a, uint32(E)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = P
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bS
	if T == bS {
		goto B
	}
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bT {
		goto B
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bU
	if bU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		goto C
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	if bW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bX {
		goto D
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bY
	if bY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	bZ = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < b0 {
		k = bZ
		l = c
		goto c
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = b0 + 1
	k = b1
	l = c
	goto c
aH:
	c4 = m.G1
	c5 = m.Env.Py_EnterRecursiveCall(m, c4+8445)
	a = m.M
	if c5 != 0 {
		goto W
	}
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, d, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bv != 0 {
		g = bv
		goto R
	}
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 != 0 {
		goto W
	}
	c7 = m.G1
	c8 = m.G18
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	m.Env.PyErr_SetString(m, c9, c7+40250)
	a = m.M
W:
	g = 0
	goto R
aI:
	de = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	at = de
	goto aJ
aC:
	b5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b5 {
		k = Q
		l = c
		goto c
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b6
	if b6 != 0 {
		k = Q
		l = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	k = Q
	l = c
	goto c
}
func Fn823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, dM, b, dN, a6, a7, bz, a8, dO, dP, s, ar, dQ, dR, dS, as int32
	var bA, n, dT, bB, dU, bC, dV, at, dW, dX, dY, bD, bE, dZ, k, bF int32
	var d0, bG, d1, bH, d2, d3, c, L, bI, bJ, bK, d4, bL, d5, bM, d6 int32
	var d7, I, au, d8, d9, N, O, bN, bO, a9, ba, bP, bQ, t, av, o int32
	var aw, bR, e, bS, bT, bU, bV, bW, bX, bb, bY, ea, eb, bZ, b0, ax int32
	var b1, ec, b2, bc, b3, b4, P, ed, ee, ef, eg, bd, b5, b6, b7, eh int32
	var ei, ej, ay, b8, be, b9, ca, cb, bf, Q, R, cc, cd, h, ce, cf int32
	var ek, bg, u, S, cg, el, em, ch, ci, cj, ck, cl, cm, J, K, cn int32
	var f, co, cp, i, d, en, eo, ep, eq, cq, cr, cs, az, ct, er, es int32
	var et, bh, cu, cv, cw, cx, eu, ev, ew, ex, aA, cy, ey, ez, T, U int32
	var cz, cA, bi, bj, cB, cC, aB, v, p, aC, cD, g, cE, cF, cG, cH int32
	var cI, eA, eB, cJ, cK, aD, cL, eC, cM, bk, cN, cO, V, eD, eE, eF int32
	var eG, cP, cQ, cR, eH, eI, eJ, aE, cS, bl, cT, cU, bm, cV, W, X int32
	var cW, cX, j, cY, cZ, eK, bn, q, Y, eL, eM, c0, c1, c2, c3, c4 int32
	var w, x, c5, c6, c7, c8, c9, da, db, dc, dd, eN, de, df, eO, eP int32
	var eQ, aF, aG, dg, dh, di, eR, dj, dk, eS, eT, eU, bo, bp, bq, dl int32
	var aH, aI, aJ, aK, aL, dm, dn, Z, aa, ab, ac, do, aM, aN, aO, aP int32
	var ad, aQ, aR, dp, dq, aS, aT, aU, aV, aW, aX, br, bs, bt, bu, bv int32
	var bw, aY, aZ, a0, a1, a2, a3, dr, ds, y, z, A, B, C, dt, du int32
	var dv, dw, dx, dy, dz, ae, af, ag, ah, ai, a4, dA, bx, aj, ak, al int32
	var am, an, ao, dB, dC, D, E, F, G, H, dD, dE, dF, dG, dH, dI int32
	var l, r, a5, dJ, dK, dL, ap, aq int32
	var eV int64
	_, _, _, _, _, _, _, _ = dS, dY, eg, ej, eG, eJ, eQ, eU
	by = 0
	dM = m.G0
	b = dM - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = by
	dN = m.G1
	eV = *(*int64)(unsafe.Add(a, uint32(dN)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eV
	if l3 == by {
		goto u
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 < 0 {
		goto a
	}
	if a6 == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at + 17332
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at + 104795
	dW = m.G13
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, at+104387, b+96)
	a = m.M
a:
	dL = m.G1
	Fn702(m, dL+17304, 132, dL+1578)
	a = m.M
	ap = b
	aq = 0
b:
	m.G0 = ap + 160
	return aq
w:
	if k != 0 {
		goto ac
	}
	bF = m.G1
	Fn702(m, bF+17304, 139, bF+1578)
	a = m.M
	l = b
	r = 0
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+148))
	if a5 == 0 {
		ap = l
		aq = r
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dJ {
		ap = l
		aq = r
		goto b
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dK
	if dK != 0 {
		ap = l
		aq = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	ap = l
	aq = r
	goto b
ad:
	dZ = m.Env.PyObject_GetAttr(m, n, bB)
	a = m.M
	k = dZ
	goto w
ae:
	if s == 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
h:
	dT = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[10])))
	dU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bC == 0 {
		goto ad
	}
	dV = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, n, bB)
	a = m.M
	k = dV
	goto w
u:
	if l2 != 1 {
		goto ab
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bA + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as
	n = as
	goto h
v:
	a8 = 0
	dO = m.G1
	dP = Fn785(m, l3, l1+l2<<2, b+152, a8, b+148, l2, a6, dO+17332, a8)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dP < a8 {
		goto ae
	}
	if l2 != 0 {
		n = s
		goto h
	}
	if s != 0 {
		n = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar + 17332
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar + 104795
	dQ = m.G13
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, ar+104387, b+128)
	a = m.M
	goto a
aa:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bz {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bz + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a7
	goto v
ac:
	d0 = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[11])))
	d1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bH == 0 {
		goto ah
	}
	d2 = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, k, bG)
	a = m.M
	c = d2
ai:
	if c != 0 {
		goto aj
	}
	L = 0
	aM = L
	aN = L
	aO = L
	aP = L
	ad = k
	aQ = 139
	aR = L
x:
	dp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dp {
		goto y
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dq
	if dq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	aS = aM
	aT = aP
	aU = aN
	aV = aO
	aW = aQ
	aX = aR
i:
	br = aT
	bs = aU
	bt = aV
	bu = aS
	bv = aX
	bw = aW
ak:
	if bs == 0 {
		y = br
		z = bt
		A = bu
		B = bv
		C = bw
		goto j
	}
	aY = br
	aZ = bs
	a0 = bt
	a1 = bu
	a2 = bv
	a3 = bw
al:
	dr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dr {
		y = aY
		z = a0
		A = a1
		B = a2
		C = a3
		goto j
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ds
	if ds != 0 {
		y = aY
		z = a0
		A = a1
		B = a2
		C = a3
		goto j
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	y = aY
	z = a0
	A = a1
	B = a2
	C = a3
j:
	if y == 0 {
		ae = c
		af = b
		ag = z
		ah = A
		ai = B
		a4 = C
		goto k
	}
	dt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dt {
		ae = c
		af = b
		ag = z
		ah = A
		ai = B
		a4 = C
		goto k
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = du
	if du != 0 {
		ae = c
		af = b
		ag = z
		ah = A
		ai = B
		a4 = C
		goto k
	}
	dv = y
	dw = z
	dx = A
	dy = B
	dz = C
am:
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	ae = c
	af = b
	ag = dw
	ah = dx
	ai = dy
	a4 = dz
k:
	dA = m.G1
	Fn702(m, dA+17304, a4, dA+1578)
	a = m.M
	bx = 0
	if ae == bx {
		D = af
		E = ag
		F = ah
		G = ai
		H = bx
		goto l
	}
	aj = ae
	ak = af
	al = ag
	am = ah
	an = ai
	ao = bx
z:
	dB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dB {
		D = ak
		E = al
		F = am
		G = an
		H = ao
		goto l
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dC
	if dC != 0 {
		D = ak
		E = al
		F = am
		G = an
		H = ao
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	D = ak
	E = al
	F = am
	G = an
	H = ao
l:
	if E == 0 {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dD {
		goto m
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dE
	if dE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	if F == 0 {
		goto n
	}
	dF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dF {
		goto n
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dG
	if dG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	if G == 0 {
		l = D
		r = H
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dH {
		l = D
		r = H
		goto c
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dI
	if dI != 0 {
		l = D
		r = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	l = D
	r = H
	goto c
ah:
	d3 = m.Env.PyObject_GetAttr(m, k, bG)
	a = m.M
	c = d3
	goto ai
aj:
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		goto A
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bK + 1
an:
	d4 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[12])))
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bM == 0 {
		goto ao
	}
	d6 = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, n, bL)
	a = m.M
	I = d6
ap:
	if I != 0 {
		goto aq
	}
	au = 0
	aY = au
	aZ = c
	a0 = au
	a1 = au
	a2 = au
	a3 = 140
	goto al
ao:
	d7 = m.Env.PyObject_GetAttr(m, n, bL)
	a = m.M
	I = d7
	goto ap
aq:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = m.G22
	if d8 == d9 {
		goto ar
	}
	t = c
	av = b + 156
	o = 0
	aw = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o
	bR = 0
	e = Fn701(m, t, av, aw, bR)
	a = m.M
	if o == bR {
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bS {
		goto p
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	bU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bU {
		goto B
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bV
	if bV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto C
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	if e != 0 {
		goto as
	}
	bb = 0
	Z = bb
	aa = bb
	ab = bb
	ac = 140
d:
	do = m.G1
	Fn702(m, do+17304, ac, do+1578)
	a = m.M
	aj = c
	ak = b
	al = Z
	am = aa
	an = ab
	ao = 0
	goto z
ar:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bN + 1
at:
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bO + 1
au:
	a9 = 2
	ba = b + 152
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		t = N
		av = ba
		o = O
		aw = a9
		goto o
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		t = N
		av = ba
		o = O
		aw = a9
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = N
	av = ba
	o = O
	aw = a9
	goto o
as:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ea = m.G32
	if bY == ea {
		goto av
	}
	eb = m.G37
	if bY != eb {
		goto aw
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bZ != 2 {
		P = bZ
		goto D
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b1 {
		b2 = b0
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b1 + 1
	ec = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b2 = ec
ax:
	bc = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if b3 <= 1073741823 {
		ca = b3
		cb = ax
		bf = bc
		goto E
	}
	Q = ax
	R = bc
F:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		J = Q
		K = R
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd == 0 {
		ck = e
		cl = Q
		cm = R
		goto G
	}
	J = Q
	K = R
e:
	cn = 0
	f = m.Env.PyList_New(m, cn)
	a = m.M
	if f != 0 {
		goto ay
	}
	Z = J
	aa = K
	ab = cn
	ac = 141
	goto d
H:
	dm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dm {
		Z = aI
		aa = aJ
		ab = aK
		ac = aL
		goto d
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dn
	if dn == 0 {
		dv = aH
		dw = aI
		dx = aJ
		dy = aK
		dz = aL
		goto am
	}
	Z = aI
	aa = aJ
	ab = aK
	ac = aL
	goto d
q:
	dl = 0
	aH = e
	aI = dl
	aJ = dl
	aK = bp
	aL = bq
	goto H
I:
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		goto J
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	if di != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	eR = Fn788(m)
	a = m.M
	if eR != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dg
	dj = m.G1
	if u != 0 {
		goto aA
	}
	dk = 21106
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dj + dk
	eS = m.G26
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_Format(m, eT, dj+41674, b+80)
	a = m.M
az:
	bo = 0
	br = 0
	bs = u
	bt = bo
	bu = bo
	bv = bo
	bw = 140
	goto ak
G:
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	J = cl
	K = cm
	goto e
aC:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto K
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	ek = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(ek)+112))
	u = m.T0[bg].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if u != 0 {
		goto aD
	}
	dg = 0
	goto I
L:
	bp = 0
	bq = 140
	goto q
aw:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto aC
	}
	goto L
E:
	*(*int32)(unsafe.Add(a, uint32(bf))) = ca + 1
	Q = cb
	R = bf
	goto F
aE:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b8 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = b8 + 1
aF:
	be = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741824 <= b9 {
		Q = ay
		R = be
		goto F
	}
	ca = b9
	cb = ay
	bf = be
	goto E
D:
	if P < 3 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ed = m.G1
	ee = m.G26
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, ed+104471, b+48)
	a = m.M
	goto L
av:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b4 == 2 {
		goto aE
	}
	P = b4
	goto D
aG:
	bd = 0
	b5 = 140
	if P < bd {
		bp = bd
		bq = b5
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	b6 = m.G1
	if P != 0 {
		goto aH
	}
	b7 = 21106
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6 + b7
	eh = m.G26
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, b6+41674, b+64)
	a = m.M
	bp = bd
	bq = b5
	goto q
aH:
	b7 = 104795
	goto aI
aD:
	S = m.T0[bg].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if S == 0 {
		dg = 1
		goto I
	}
	cg = 0
	el = m.T0[bg].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	em = Fn786(m, el)
	a = m.M
	if !(cg <= em) {
		ch = 0
		aM = ch
		aN = u
		aO = cg
		aP = S
		ad = h
		aQ = 140
		aR = ch
		goto x
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ci {
		J = u
		K = S
		goto e
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	if cj != 0 {
		J = u
		K = S
		goto e
	}
	ck = h
	cl = u
	cm = S
	goto G
ay:
	co = J
	cp = K
aJ:
	i = co
	d = cp
M:
	en = m.G12
	if d == en {
		goto N
	}
	eo = m.G11
	if d == eo {
		goto N
	}
	ep = m.G5
	if d != ep {
		goto aK
	}
N:
	eq = m.G12
	cr = base.B2i32(d == eq)
aL:
	if cr == 0 {
		goto aM
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cs <= az {
		goto O
	}
	if az <= cs>>1 {
		goto O
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ct + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = az + 1
	er = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(er+az<<2))) = d
aO:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cy + 1
aP:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = m.G22
	if ey == ez {
		goto aQ
	}
	aB = -2147483647
	v = c
	p = 0
	aC = b + 156
r:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = p
	cD = 0
	g = Fn701(m, v, aC, aB, cD)
	a = m.M
	if p == cD {
		goto s
	}
	cE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cE {
		goto s
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cF
	if cF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	cG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cG {
		goto P
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cH
	if cH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	if g != 0 {
		goto aR
	}
	aG = 144
t:
	Z = i
	aa = d
	ab = f
	ac = aG
	goto d
f:
	aH = g
	aI = i
	aJ = d
	aK = f
	aL = aF
	goto H
aS:
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto Q
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	dc = 0
	dd = 144
	eN = Fn788(m)
	a = m.M
	if eN != 0 {
		aS = d
		aT = dc
		aU = q
		aV = i
		aW = dd
		aX = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c9
	de = m.G1
	if q != 0 {
		goto aT
	}
	df = 21106
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = de + df
	eO = m.G26
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, de+41674, b+32)
	a = m.M
	aS = d
	aT = dc
	aU = q
	aV = i
	aW = dd
	aX = f
	goto i
R:
	goto aS
aV:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	co = w
	cp = x
	goto aJ
aK:
	cq = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cq {
		cr = cq
		goto aL
	}
	aG = 142
	goto t
aM:
	et = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[13])))
	cu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+52))
	cw = *(*int32)(unsafe.Add(a, uint32(cu)+56))
	if cw == 0 {
		goto S
	}
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if cx == 0 {
		goto S
	}
	eu = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, f, bh)
	a = m.M
	aA = eu
T:
	if aA == 0 {
		goto aW
	}
	aj = c
	ak = b
	al = i
	am = d
	an = f
	ao = aA
	goto z
O:
	es = m.Env.PyList_Append(m, f, d)
	a = m.M
	if es != -1 {
		goto aO
	}
	aG = 143
	goto t
S:
	if cv == 0 {
		goto aX
	}
	ev = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	if ev != 0 {
		ew = Fn824(m, f, bh)
		a = m.M
		aA = ew
		goto T
	}
aX:
	ex = Fn825(m, f, bh)
	a = m.M
	aA = ex
	goto T
aW:
	aG = 145
	goto t
aQ:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cz {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cz + 1
aY:
	cA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cA {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cA + 1
aZ:
	bi = 2
	bj = b + 152
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		aB = bi
		v = T
		p = U
		aC = bj
		goto r
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	if cC != 0 {
		aB = bi
		v = T
		p = U
		aC = bj
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aB = bi
	v = T
	p = U
	aC = bj
	goto r
aR:
	cI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eA = m.G32
	if cI == eA {
		goto a0
	}
	eB = m.G37
	if cI != eB {
		goto a1
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cJ != 2 {
		V = cJ
		goto U
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cL {
		cM = cK
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cL + 1
	eC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cM = eC
a2:
	bk = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if cN <= 1073741823 {
		cU = aD
		bm = bk
		cV = cN
		goto V
	}
	W = aD
	X = bk
W:
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		w = W
		x = X
		goto g
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX == 0 {
		c2 = g
		c3 = W
		c4 = X
		goto X
	}
	w = W
	x = X
g:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c5 {
		goto Y
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c6
	if c6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c7 {
		i = w
		d = x
		goto M
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c8
	if c8 != 0 {
		i = w
		d = x
		goto M
	}
	goto aV
X:
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
	w = c3
	x = c4
	goto g
a1:
	j = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if j != 0 {
		goto a3
	}
	aF = 144
	goto f
V:
	*(*int32)(unsafe.Add(a, uint32(bm))) = cV + 1
	W = cU
	X = bm
	goto W
a4:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cS {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cS + 1
a5:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741824 <= cT {
		W = aE
		X = bl
		goto W
	}
	cU = aE
	bm = bl
	cV = cT
	goto V
U:
	if V < 3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eD = m.G1
	eE = m.G26
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, eD+104471, b)
	a = m.M
	aF = 144
	goto f
a0:
	cO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cO == 2 {
		goto a4
	}
	V = cO
	goto U
a6:
	cP = 144
	if V < 0 {
		aF = cP
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	cQ = m.G1
	if V != 0 {
		goto a7
	}
	cR = 21106
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cQ + cR
	eH = m.G26
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, cQ+41674, b+16)
	a = m.M
	aF = cP
	goto f
a7:
	cR = 104795
	goto a8
a3:
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cY {
		goto Z
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ
	if cZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	eK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(eK)+112))
	q = m.T0[bn].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if q == 0 {
		c9 = 0
		goto R
	}
	Y = m.T0[bn].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Y == 0 {
		c9 = 1
		goto R
	}
	eL = m.T0[bn].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	eM = Fn786(m, eL)
	a = m.M
	if !(0 <= eM) {
		aM = d
		aN = q
		aO = i
		aP = Y
		ad = j
		aQ = 144
		aR = f
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c0 {
		w = q
		x = Y
		goto g
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c1
	if c1 != 0 {
		w = q
		x = Y
		goto g
	}
	c2 = j
	c3 = q
	c4 = Y
	goto X
aT:
	df = 104795
	goto aU
aA:
	dk = 104795
	goto aB
y:
	aS = aM
	aT = aP
	aU = aN
	aV = aO
	aW = aQ
	aX = aR
	goto i
}
func Fn1141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, cu, b, cv, am, an, ay, cw, cx, w, X, cy, cz, cA, Y, az int32
	var q, ao, cB, aA, cC, aB, cD, Z, cE, cF, cG, aC, aD, cH, x, ap int32
	var i, aE, aF, aG, k, cI, aH, aI, y, cJ, aJ, aK, cK, cL, aL, d int32
	var cM, aM, aN, z, aO, aP, aQ, aa, cN, aR, A, cO, ab, aq, aS, aT int32
	var aU, aV, P, G, aW, aX, aY, c, aZ, a0, a1, a2, a3, a4, a5, ac int32
	var cP, ar, B, cQ, a6, as, a7, at, a8, cR, C, e, f, cS, a9, cT int32
	var ba, cU, cV, g, cW, cX, cY, cZ, bb, c0, c1, au, av, bc, bd, Q int32
	var R, be, bf, bg, bh, bi, c2, c3, j, bj, bk, c4, bl, c5, bm, c6 int32
	var c7, r, ad, c8, ae, bn, bo, bp, bq, br, bs, bt, bu, bv, c9, bw int32
	var da, bx, db, by, D, E, bz, bA, S, bB, l, H, I, J, dc, bC int32
	var dd, de, df, bD, dg, dh, di, dj, h, bE, bF, bG, bH, dk, dl, dm int32
	var dn, do, aw, bI, bJ, dp, af, F, bK, ag, bL, bM, bN, bO, ah, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, ai, b0, b1, b2, b3, b4 int32
	var b5, b6, dq, dr, b7, ds, dt, du, dv, K, b8, b9, ca, cb, cc, n int32
	var o, p, aj, cd, ce, s, t, u, v, ak, cf, cg, ch, ci, T, U int32
	var V, cj, ck, cl, cm, L, N, O, cn, co, cp, cq, al, cr, cs, ct int32
	var W int32
	var dw int64
	_, _ = cA, cG
	ax = 0
	cu = m.G0
	b = cu - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	cv = m.G1
	dw = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dw
	if l3 == ax {
		goto B
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto a
	}
	if am == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 34815
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 104795
	cE = m.G13
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, Z+104387, b)
	a = m.M
a:
	ct = m.G1
	Fn886(m, ct+34797, 1545, ct+2447)
	a = m.M
	W = 0
f:
	m.G0 = b + 80
	return W
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if x != 0 {
		goto ad
	}
	ap = 0
	s = ap
	t = ap
	u = ap
	v = 1546
g:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cf {
		goto j
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cg
	if cg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
j:
	if t == 0 {
		T = s
		U = u
		V = v
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		T = s
		U = u
		V = v
		goto h
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		T = s
		U = u
		V = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	T = s
	U = u
	V = v
h:
	cj = m.G1
	Fn886(m, cj+34797, V, cj+2447)
	a = m.M
	L = T
	N = 0
	O = U
E:
	if O == 0 {
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cn {
		goto k
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = co
	if co != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	if L == 0 {
		goto l
	}
	cp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cp {
		goto l
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cq
	if cq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al == 0 {
		W = N
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cr {
		W = N
		goto f
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cs
	if cs != 0 {
		W = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	W = N
	goto f
ae:
	cH = m.Env.PyObject_GetAttr(m, q, aA)
	a = m.M
	x = cH
	goto D
af:
	if w == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
m:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	cB = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[15])))
	cC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aB == ao {
		goto ae
	}
	cD = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, q, aA)
	a = m.M
	x = cD
	goto D
B:
	if l2 != 1 {
		goto ac
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	q = Y
	goto m
C:
	cw = m.G1
	cx = Fn978(m, l3, l1+l2<<2, b+56, b+52, l2, am, cw+34815)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cx < 0 {
		goto af
	}
	if l2 != 0 {
		q = w
		goto m
	}
	if w != 0 {
		q = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 34815
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 104795
	cy = m.G13
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, X+104387, b+32)
	a = m.M
	goto a
ab:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ay {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ay + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	goto C
b:
	ck = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cl {
		L = c
		N = ck
		O = i
		goto E
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = cl + 1
	L = c
	N = cm
	O = i
	goto E
ad:
	i = Fn896(m, x, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	if i != 0 {
		goto ai
	}
	Q = 0
	R = 1546
i:
	n = 0
	o = Q
	p = R
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		s = n
		t = o
		u = i
		v = p
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cd {
		s = n
		t = o
		u = i
		v = p
		goto g
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ce
	if ce != 0 {
		s = n
		t = o
		u = i
		v = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	s = n
	t = o
	u = i
	v = p
	goto g
F:
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	goto b
n:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto G
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if K != 0 {
		goto aj
	}
	n = c
	o = 0
	p = 1547
	goto c
ak:
	dq = m.G1
	dr = m.Env.Py_EnterRecursiveCall(m, dq+8445)
	a = m.M
	if dr != 0 {
		goto H
	}
	b7 = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, d, bw, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b7 != 0 {
		K = b7
		goto n
	}
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds != 0 {
		goto H
	}
	dt = m.G1
	du = m.G18
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	m.Env.PyErr_SetString(m, dv, dt+40250)
	a = m.M
H:
	K = 0
	goto n
d:
	bB = m.G1
	Fn886(m, bB+34797, S, bB+2447)
	a = m.M
	Fn887(m, ac, b+68, b+72, b+76)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	J = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if J == 0 {
		F = l
		goto o
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dc)+64))
	if bC != 0 {
		goto al
	}
	dd = m.Env.PyObject_Call(m, d, J, int32(0))
	a = m.M
	h = dd
I:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto J
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	if h == 0 {
		F = l
		goto o
	}
	dk = m.G12
	if h == dk {
		goto L
	}
	dl = m.G11
	if h == dl {
		goto L
	}
	dm = m.G5
	if h != dm {
		goto am
	}
L:
	dn = m.G12
	aw = base.B2i32(h == dn)
an:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	if aw < 0 {
		F = l
		goto o
	}
	if aw != 0 {
		goto ao
	}
	dp = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn925(m, dp, l, H, I)
	a = m.M
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	F = af
o:
	bK = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = C
	if ag == 0 {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bL {
		goto p
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bM
	if bM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	ah = 1547
	if e == 0 {
		n = c
		o = F
		p = ah
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		n = c
		o = F
		p = ah
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		n = c
		o = F
		p = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = c
	o = F
	p = ah
	goto c
e:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		S = E
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		S = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	S = E
	goto d
N:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto O
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if be != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
ap:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, c3, b+56, int32(-2147483647), bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto Q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if j != 0 {
		goto aq
	}
	S = 1549
	goto d
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto R
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	k = m.Env.PyMemoryView_FromObject(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	if k == 0 {
		T = aG
		U = i
		V = 1547
		goto h
	}
	cI = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[17])))
	y = m.Env.X_PyType_Lookup(m, aH, aI)
	a = m.M
	if y == 0 {
		goto ar
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cJ)+136))
	if aJ != 0 {
		goto as
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		d = y
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	d = y
S:
	cM = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[18])))
	z = m.Env.X_PyType_Lookup(m, aM, aN)
	a = m.M
	if z == 0 {
		goto at
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+136))
	if aP != 0 {
		goto au
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	aR = aO
	A = z
aw:
	cO = m.G22
	if aR == cO {
		goto ax
	}
	P = A
	G = 0
	aW = b + 60
	aX = -2147483648
ay:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	c = Fn895(m, P, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	if G == aY {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a1 {
		goto T
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a2
	if a2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	if c == a3 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto U
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	ar = cP
az:
	B = *(*int32)(unsafe.Add(a, uint32(ar)))
	if B == 0 {
		goto aA
	}
	cQ = m.G5
	if B != cQ {
		goto aB
	}
aA:
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if a6 != 0 {
		ar = a6
		goto az
	}
	as = 0
	C = as
	e = as
	f = as
aC:
	cS = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[19])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if ba == 0 {
		goto aD
	}
	cU = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	g = cU
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	if g != 0 {
		goto aF
	}
	S = 1548
	goto d
V:
	Q = 0
	R = 1547
	goto i
as:
	aL = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, y, k, aH)
	a = m.M
	if aL != 0 {
		d = aL
		goto S
	}
	goto V
ar:
	cK = m.G4
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	m.Env.PyErr_SetObject(m, cL, aI)
	a = m.M
	goto V
s:
	au = 1547
	av = 0
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		Q = av
		R = au
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		Q = av
		R = au
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Q = av
	R = au
	goto i
at:
	c0 = m.G4
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	m.Env.PyErr_SetObject(m, c1, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto s
au:
	aa = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, z, k, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	if aa == 0 {
		goto s
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aR = cN
	A = aa
	goto aw
ax:
	ab = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aS {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aS + 1
aG:
	aT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aT {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aT + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		goto W
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
W:
	P = ab
	G = aq
	aW = b + 56
	aX = 1
	goto ay
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a7 + 1
aI:
	at = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a8 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a8 + 1
aJ:
	cR = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	e = cR
	f = at
	goto aC
aD:
	cV = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	g = cV
	goto aE
aF:
	cW = m.G12
	if g == cW {
		goto X
	}
	cX = m.G11
	if g == cX {
		goto X
	}
	cY = m.G5
	if g != cY {
		goto aK
	}
X:
	cZ = m.G12
	be = base.B2i32(g == cZ)
	goto N
aK:
	bb = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bb {
		be = bb
		goto N
	}
	D = g
	E = 1548
	goto e
aL:
	if 1073741823 < ae {
		D = j
		E = ad
		goto e
	}
	by = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		D = j
		E = ad
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	D = j
	E = ad
	goto e
P:
	if f == 0 {
		goto t
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto t
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if C == 0 {
		goto u
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	if e == 0 {
		goto v
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto v
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	c9 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[20])))
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(da)+64))
	if bx != 0 {
		goto ak
	}
	db = m.Env.PyObject_Call(m, d, bw, int32(0))
	a = m.M
	K = db
	goto n
aq:
	c4 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[15])))
	c5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bm == 0 {
		goto aM
	}
	c6 = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, q, bl)
	a = m.M
	r = c6
aN:
	ad = 1549
	if r == 0 {
		D = j
		E = ad
		goto e
	}
	c8 = Fn1142(m, r, -1, j)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if c8 < 0 {
		goto aL
	}
	if 1073741823 < ae {
		goto Y
	}
	bn = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto Z
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto P
aM:
	c7 = m.Env.PyObject_GetAttr(m, q, bl)
	a = m.M
	r = c7
	goto aN
ao:
	if l == 0 {
		goto w
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto w
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	if H == bT {
		goto x
	}
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bU {
		goto x
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bV
	if bV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	if I == bW {
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto y
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = C
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b0
	if ai == b0 {
		goto z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b1 {
		goto z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b2
	if b2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto A
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	if b4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if e == 0 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto b
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 == 0 {
		cc = e
		goto F
	}
	goto b
al:
	de = m.G1
	df = m.Env.Py_EnterRecursiveCall(m, de+8445)
	a = m.M
	if df != 0 {
		goto aa
	}
	bD = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, d, J, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bD != 0 {
		h = bD
		goto I
	}
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg != 0 {
		goto aa
	}
	dh = m.G1
	di = m.G18
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	m.Env.PyErr_SetString(m, dj, dh+40250)
	a = m.M
aa:
	h = 0
	goto I
am:
	do = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aw = do
	goto an
aj:
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	if cb != 0 {
		goto b
	}
	cc = K
	goto F
}
func Fn1182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bC, b, bD, O, P, ad, bE, bF, i, G, bG, bH, bI, H, ae int32
	var d, af, bJ, Q, bK, y, ag, I, bL, bM, bN, ah, ai, aj, bO, bP int32
	var bQ, ak, g, al, am, bR, bS, an, z, ao, ap, bT, bU, R, S, aq int32
	var ar, as, at, A, au, r, av, bV, bW, c, aw, ax, ay, az, aA, aB int32
	var aC, bX, bY, aD, bZ, T, aE, aF, U, b0, b1, b2, b3, aG, aH, aI int32
	var b4, b5, b6, aJ, V, aK, aL, W, B, aM, aN, f, aO, aP, aQ, b7 int32
	var aR, C, aS, b8, b9, aT, aU, aV, aW, aX, aY, ca, aZ, cb, cc, cd int32
	var a0, e, a1, ce, X, cf, D, a2, a3, cg, ch, ci, a4, j, Y, a5 int32
	var a6, a7, a8, cj, ck, J, cl, cm, E, Z, a9, ba, cn, bb, co, bc int32
	var cp, cq, k, l, bd, be, cr, bf, cs, bg, ct, cu, n, cv, bh, bi int32
	var bj, bk, bl, bm, bn, o, bo, s, p, t, u, bp, bq, K, v, L int32
	var q, br, bs, bt, bu, bv, aa, bw, ab, w, x, bx, by, h, N, bz int32
	var bA, bB, F int32
	var cw int64
	_, _, _, _, _ = bI, bN, b3, b6, cd
	ac = 0
	bC = m.G0
	b = bC - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	bD = m.G1
	cw = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cw
	if l3 == ac {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto b
	}
	if O == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 4442
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 104795
	bL = m.G13
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, I+104387, b+48)
	a = m.M
b:
	bB = m.G1
	Fn886(m, bB+4424, 1791, bB+2447)
	a = m.M
	F = 0
g:
	m.G0 = b + 128
	return F
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		F = h
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		F = h
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	if bA != 0 {
		F = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	F = h
	goto g
h:
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		h = w
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		h = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = w
	goto c
p:
	bw = m.G1
	Fn886(m, bw+4424, bv, bw+2447)
	a = m.M
	ab = 0
	if aa == ab {
		h = ab
		goto c
	}
	w = ab
	x = aa
	goto h
i:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if q == 0 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	bv = K
	aa = L
	goto p
d:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto r
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if u == 0 {
		bv = s
		aa = t
		goto p
	}
	K = s
	v = u
	L = t
	q = 0
	goto i
e:
	a1 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[21])))
	X = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[26])))
	cf = *(*int32)(unsafe.Add(a, uint32(X)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, ce, X, cf)
	a = m.M
	if D == 0 {
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		j = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a2 + 1
	j = D
s:
	Y = 0
	a5 = Fn1106(m, e, j)
	a = m.M
	if Y <= a5 {
		goto M
	}
	s = 1793
	p = j
	t = e
	u = Y
	goto d
f:
	a0 = m.G1
	Fn886(m, a0+4424, 1792, a0+2447)
	a = m.M
	h = 0
	goto c
k:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
N:
	am = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	an = 0
	z = m.Env.PyObject_VectorcallMethod(m, bS, b+112, int32(-2147483646), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if z != 0 {
		goto O
	}
	K = 1792
	v = g
	L = 0
	q = an
	goto i
P:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto Q
	}
	bO = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, aj, bP)
	a = m.M
	if bQ == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ak = Fn899(m, Q)
	a = m.M
	if ak == 0 {
		goto f
	}
	g = ak
	goto k
R:
	if i == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
l:
	af = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[21])))
	Q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[22])))
	bK = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, Q, bK)
	a = m.M
	if y == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		g = y
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
	g = y
	goto k
n:
	if l2 != 1 {
		goto K
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	d = H
	goto l
o:
	bE = m.G1
	bF = Fn978(m, l3, l1+l2<<2, b+112, b+108, l2, O, bE+4442)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bF < 0 {
		goto R
	}
	if l2 != 0 {
		d = i
		goto l
	}
	if i != 0 {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G + 4442
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G + 104795
	bG = m.G13
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, G+104387, b+80)
	a = m.M
	goto b
J:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	goto o
O:
	bT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bU = m.G22
	if bT == bU {
		goto U
	}
	A = g
	au = b + 116
	r = 0
	av = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bW
	c = Fn895(m, A, au, av)
	a = m.M
	if r == 0 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto m
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	if c == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = m.G32
	if aC == bX {
		goto W
	}
	bY = m.G37
	if aC != bY {
		goto X
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aD != 1 {
		U = aD
		goto w
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	if aE <= 1073741823 {
		aL = aE
		W = T
		goto x
	}
	B = T
y:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		e = B
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN == 0 {
		aV = c
		aW = B
		goto z
	}
	e = B
	goto e
U:
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
Z:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto A
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	A = R
	au = b + 112
	r = S
	av = 3
	goto V
aa:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	ca = Fn1027(m)
	a = m.M
	if ca != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ + 21106
	cb = m.G26
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, aZ+41674, b+32)
	a = m.M
	goto f
z:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	e = aW
	goto e
ab:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b7)+112))
	C = m.T0[aR].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if C == 0 {
		goto aa
	}
	aS = 0
	b8 = m.T0[aR].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b9 = Fn1032(m, b8, 1)
	a = m.M
	if aS <= b9 {
		goto ac
	}
	K = 1792
	v = C
	L = aS
	q = f
	goto i
D:
	aO = 0
	s = 1792
	p = c
	t = aO
	u = aO
	goto d
X:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto ab
	}
	goto D
x:
	*(*int32)(unsafe.Add(a, uint32(W))) = aL + 1
	B = W
	goto y
ad:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741824 <= aK {
		B = V
		goto y
	}
	aL = aK
	W = V
	goto x
w:
	if U < 2 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	b0 = m.G1
	b1 = m.G26
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, b0+104471, b)
	a = m.M
	goto D
W:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aF == 1 {
		goto ad
	}
	U = aF
	goto w
ae:
	aG = 0
	if U < aG {
		aJ = aG
		goto af
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI + 21106
	b4 = m.G26
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, aI+41674, b+16)
	a = m.M
	aJ = aH
af:
	s = 1792
	p = c
	t = aJ
	u = 0
	goto d
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		e = C
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		e = C
		goto e
	}
	aV = f
	aW = C
	goto z
a:
	bo = m.G1
	Fn886(m, bo+4424, o, bo+2447)
	a = m.M
	w = 0
	x = e
	goto h
L:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto E
	}
	cg = m.G17
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, a3, ch)
	a = m.M
	if ci != 0 {
		goto ag
	}
	o = 1793
	goto a
E:
	a4 = Fn899(m, X)
	a = m.M
	if a4 != 0 {
		j = a4
		goto s
	}
	o = 1793
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
M:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if a5 == 0 {
		goto ah
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ck
	J = 1794
	cl = m.G26
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	E = Fn895(m, cm, b+116, -2147483647)
	a = m.M
	if E == a8 {
		o = J
		goto a
	}
	Z = 0
	Fn934(m, E, Z, Z, Z)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		o = J
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	if ba != 0 {
		o = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	o = J
	goto a
ah:
	cn = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[15])))
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if bc == 0 {
		goto ai
	}
	cp = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, d, bb)
	a = m.M
	k = cp
aj:
	if k != 0 {
		goto ak
	}
	o = 1795
	goto a
ai:
	cq = m.Env.PyObject_GetAttr(m, d, bb)
	a = m.M
	k = cq
	goto aj
ak:
	l = Fn896(m, k, -1, 1)
	a = m.M
	if l == 0 {
		s = 1795
		p = k
		t = e
		u = Y
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto G
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	cr = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[28])))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if bg == 0 {
		goto al
	}
	ct = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, d, bf)
	a = m.M
	n = ct
am:
	if n != 0 {
		goto an
	}
	K = 1795
	v = l
	L = e
	q = 0
	goto i
al:
	cu = m.Env.PyObject_GetAttr(m, d, bf)
	a = m.M
	n = cu
	goto am
an:
	cv = m.Env.PyObject_SetItem(m, n, e, l)
	a = m.M
	if !(0 <= cv) {
		s = 1795
		p = n
		t = e
		u = l
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto H
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	if bi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		w = bl
		x = e
		goto h
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	w = bn
	x = e
	goto h
}
func Fn2339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, c0, b, c1, an, ao, aO, c2, c3, v, W, c4, c5, c6, X, aP int32
	var ap, aQ, D, c7, aq, w, c8, aR, ar, Y, c9, da, db, aS, aT, aU int32
	var as, aV, dc, x, f, g, aW, dd, at, de, L, aX, aY, df, dg, dh int32
	var aZ, n, di, a0, dj, a1, dk, dl, r, Z, a2, dm, dn, au, av, a3 int32
	var a4, a5, a6, N, E, a7, a8, y, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, do, bj, dp, bk, dq, bl, bm, dr, d, ds, z, dt, k, du int32
	var dv, dw, O, aw, ax, bn, bo, ay, az, bp, aA, dx, aB, bq, dy, br int32
	var aC, bs, aD, aE, bt, bu, aF, bv, dz, h, aa, dA, dB, bw, ab, bx int32
	var by, bz, dC, bA, dD, bB, ac, bC, bD, bE, bF, dE, bG, dF, bH, dG int32
	var dH, bI, ad, bJ, bK, bL, bM, bN, bO, bP, dI, l, bQ, bR, aG, dJ int32
	var dK, i, bS, aH, bT, bU, bV, dL, dM, dN, bW, bX, bY, dO, ae, aI int32
	var bZ, c, P, dP, b0, b1, b2, b3, dQ, aJ, dR, Q, b4, b5, dS, dT int32
	var dU, b6, o, dV, dW, af, b7, b8, F, dX, dY, aK, aL, b9, ca, cb int32
	var cc, R, cd, ce, G, e, cf, cg, ch, ci, cj, ck, dZ, d0, d1, d2 int32
	var cl, cm, cn, A, co, d3, d4, ag, cp, cq, cr, s, d5, cs, d6, ct int32
	var d7, d8, t, cu, cv, cw, cx, d9, aM, ea, S, cy, cz, eb, ec, ed int32
	var cA, u, ee, cB, ef, cC, eg, eh, H, cD, cE, cF, cG, cH, cI, ei int32
	var ej, T, cJ, cK, cL, cM, ah, ai, U, aj, cN, cO, I, J, K, cP int32
	var cQ, ak, al, cR, B, C, cS, p, q, cT, cU, cV, cW, j, am, cX int32
	var cY, cZ, V int32
	var ek int64
	_, _ = c6, db
	aN = 0
	c0 = m.G0
	b = c0 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	c1 = m.G1
	ek = *(*int64)(unsafe.Add(a, uint32(c1)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ek
	if l3 == aN {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto c
	}
	if an == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 5701
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 104795
	c9 = m.G13
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, Y+104387, b)
	a = m.M
c:
	cZ = m.G1
	Fn2171(m, cZ+5674, 871, cZ+1602)
	a = m.M
	V = 0
g:
	m.G0 = b + 64
	return V
D:
	aW = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[30])))
	at = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[31])))
	de = *(*int32)(unsafe.Add(a, uint32(at)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dd, at, de)
	a = m.M
	if L == 0 {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aX {
		n = L
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aX + 1
	n = L
E:
	di = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[32])))
	dj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if a1 == 0 {
		goto af
	}
	dk = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, n, a0)
	a = m.M
	r = dk
ag:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if r == 0 {
		goto ah
	}
	if 1073741823 < Z {
		goto F
	}
	a2 = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	dm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dn = m.G22
	if dm == dn {
		goto ai
	}
	N = r
	E = 0
	a7 = aQ
	a8 = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	y = Fn2168(m, N, a7, a8)
	a = m.M
	if E == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
G:
	if y == 0 {
		goto d
	}
	if f == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if x == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	if g == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	do = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[33])))
	dp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bk == 0 {
		goto ak
	}
	dq = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, y, bj)
	a = m.M
	l = dq
al:
	bQ = 882
	if l != 0 {
		goto am
	}
	B = 0
	C = bQ
e:
	cS = m.G1
	Fn2171(m, cS+5674, C, cS+1602)
	a = m.M
	p = B
	q = 0
f:
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto H
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cU
	if cU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	if p == 0 {
		j = q
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cV {
		j = q
		goto b
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cW
	if cW != 0 {
		j = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am == 0 {
		V = j
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		V = j
		goto g
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cY
	if cY != 0 {
		V = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	V = j
	goto g
an:
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aU + 1
ao:
	as = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aV {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aV + 1
ap:
	dc = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = w
	f = as
	g = dc
	goto D
aq:
	if v == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
n:
	aQ = b + 60
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aq = c7
ar:
	w = *(*int32)(unsafe.Add(a, uint32(aq)))
	if w == 0 {
		goto as
	}
	c8 = m.G5
	if w != c8 {
		goto an
	}
as:
	aR = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if aR != 0 {
		aq = aR
		goto ar
	}
	ar = 0
	x = ar
	f = ar
	g = ar
	goto D
B:
	if l2 != 1 {
		goto ad
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aP {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aP + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	ap = X
	goto n
C:
	c2 = m.G1
	c3 = Fn2280(m, l3, l1+l2<<2, b+56, b+52, l2, an, c2+5701)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if c3 < 0 {
		goto aq
	}
	if l2 != 0 {
		ap = v
		goto n
	}
	if v != 0 {
		ap = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 5701
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 104795
	c4 = m.G13
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, W+104387, b+32)
	a = m.M
	goto c
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aO + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	goto C
ak:
	dI = m.Env.PyObject_GetAttr(m, y, bj)
	a = m.M
	l = dI
	goto al
d:
	bm = *(*int32)(unsafe.Add(a, uint32(D)+88))
	if bm != 0 {
		goto av
	}
	d = 0
aw:
	ds = m.G26
	z = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = m.G13
	if d == z {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(dt)))
	if d == k {
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+84))
	if -1 < dv {
		goto I
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if dw&64 == 0 {
		goto I
	}
	if z == 0 {
		goto ax
	}
	O = 1
	if d == z {
		h = O
		goto a
	}
	if d == k {
		h = O
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aw != 0 {
		goto ay
	}
	ax = d
az:
	if ax == 0 {
		goto aA
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ax)+128))
	if bn != z {
		ax = bn
		goto az
	}
	h = O
a:
	aa = h
p:
	bw = aa
aB:
	if bw == 0 {
		goto aC
	}
o:
	ab = *(*int32)(unsafe.Add(a, uint32(D)+88))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = bx
	if ab == bx {
		goto q
	}
	by = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < by {
		goto q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bz
	if bz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
q:
	dC = m.G11
	bA = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < bA {
		goto aD
	}
	dD = m.G11
	*(*int32)(unsafe.Add(a, uint32(dD))) = bA + 1
aD:
	bB = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = x
	if ac == 0 {
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bC {
		goto r
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bD
	if bD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	if f == 0 {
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
	dE = m.G11
	if g == 0 {
		j = dE
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	dF = m.G11
	if 1073741823 < bG {
		j = dF
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	dG = m.G11
	if bH != 0 {
		j = dG
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	dH = m.G11
	j = dH
	goto b
ae:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto aE
	}
	df = m.G17
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, aY, dg)
	a = m.M
	if dh == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	aZ = Fn2174(m, at)
	a = m.M
	if aZ == 0 {
		goto d
	}
	n = aZ
	goto E
af:
	dl = m.Env.PyObject_GetAttr(m, n, a0)
	a = m.M
	r = dl
	goto ag
ah:
	if 1073741823 < Z {
		goto d
	}
	bl = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
ai:
	au = *(*int32)(unsafe.Add(a, uint32(r)+8))
	av = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a3 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a3 + 1
aF:
	a4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a4 + 1
aG:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	N = au
	E = av
	a7 = b + 56
	a8 = 2
	goto aj
av:
	dr = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	d = dr
	goto aw
aC:
	bI = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = x
	if ad == 0 {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if g == 0 {
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto v
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	bP = m.G1
	Fn2171(m, bP+5674, 876, bP+1602)
	a = m.M
	j = 0
	goto b
I:
	dA = m.Env.PyErr_GivenExceptionMatches(m, d, z)
	a = m.M
	if dA != 0 {
		goto o
	}
	dB = m.Env.PyErr_GivenExceptionMatches(m, d, k)
	a = m.M
	bw = dB
	goto aB
ax:
	br = 1
	if d == k {
		h = br
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aC == 0 {
		goto aH
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if 1 <= bs {
		goto aI
	}
	aa = 0
	goto p
aA:
	dx = m.G19
	if z == dx {
		h = O
		goto a
	}
	aB = d
aJ:
	if aB == 0 {
		goto aK
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	if bq != k {
		aB = bq
		goto aJ
	}
	h = O
	goto a
ay:
	bo = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if !(1 <= bo) {
		aa = 0
		goto p
	}
	ay = aw + 16
	az = bo + -1
aL:
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = base.B2i32(bp == z) | base.B2i32(bp == k)
	if aA != 0 {
		h = aA
		goto a
	}
	if az != 0 {
		ay = ay + 4
		az = az + -1
		goto aL
	}
	h = aA
	goto a
aK:
	dy = m.G19
	aa = base.B2i32(k == dy)
	goto p
aH:
	aF = d
aM:
	if aF == 0 {
		goto aN
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aF)+128))
	if bv != k {
		aF = bv
		goto aM
	}
	h = br
	goto a
aI:
	aD = aC + 16
	aE = bs + -1
aO:
	bt = *(*int32)(unsafe.Add(a, uint32(aD)))
	bu = base.B2i32(bt == k)
	if bt == k {
		h = bu
		goto a
	}
	if aE != 0 {
		aD = aD + 4
		aE = aE + -1
		goto aO
	}
	h = bu
	goto a
aN:
	dz = m.G19
	h = base.B2i32(k == dz)
	goto a
am:
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bR + 1
aP:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	i = m.Env.PyObject_VectorcallMethod(m, dK, b+56, int32(-2147483647), aG)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto w
	}
	aH = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		bU = aH
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT
aQ:
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	if bV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if i == 0 {
		B = aG
		C = bQ
		goto e
	}
	dL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dM = m.G37
	if dL != dM {
		goto K
	}
	dN = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, i)
	a = m.M
	if dN == 0 {
		goto K
	}
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if bW <= 1073741823 {
		goto aR
	}
	c = i
x:
	P = 884
	dP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch dP + 1 {
	case 0:
		B = c
		C = P
		goto e
	default:
	case 2:
		goto aS
	}
	b0 = m.G11
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		p = c
		q = b0
		goto f
	}
	b2 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 + 1
	p = c
	q = b2
	goto f
h:
	cR = m.G1
	Fn2171(m, cR+5674, al, cR+1602)
	a = m.M
	p = ak
	q = 0
	goto f
i:
	cP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cP {
		ak = I
		al = K
		goto h
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cQ
	if cQ != 0 {
		ak = I
		al = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	ak = I
	al = K
	goto h
y:
	cN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cN {
		goto L
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cO
	if cO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
L:
	if ai == 0 {
		ak = ah
		al = aj
		goto h
	}
	I = ah
	J = ai
	K = aj
	goto i
M:
	ah = cK
	ai = 0
	U = cL
	aj = cM
	goto y
N:
	if 1073741823 < aI {
		c = ae
		goto x
	}
	bZ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	if bZ != 0 {
		c = ae
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = ae
	goto x
K:
	bY = m.Env.PySequence_List(m, i)
	a = m.M
	if bY != 0 {
		goto aT
	}
	cK = 0
	cL = i
	cM = 882
	goto M
aR:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	ae = i
	aI = bX
	goto N
aT:
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = bY
	aI = dO
	goto N
aS:
	b3 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[30])))
	aJ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[35])))
	dR = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aJ, dR)
	a = m.M
	if Q == 0 {
		goto aU
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b4 {
		o = Q
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4 + 1
	o = Q
O:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dV == 0 {
		goto aV
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(dW)))
	b7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b7 {
		F = af
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b7 + 1
	F = af
P:
	dX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dY = m.G22
	if dX == dY {
		goto aW
	}
	R = o
	cd = -2147483647
	ce = aQ
	G = 0
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	e = Fn2168(m, R, ce, cd)
	a = m.M
	if G == 0 {
		goto z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cf {
		goto z
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cg
	if cg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ch {
		goto Q
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ci
	if ci != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cj {
		goto R
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ck
	if ck != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	if e == 0 {
		B = c
		C = P
		goto e
	}
	dZ = m.G12
	if e == dZ {
		goto S
	}
	d0 = m.G11
	if e == d0 {
		goto S
	}
	d1 = m.G5
	if e != d1 {
		goto aY
	}
S:
	d2 = m.G12
	cn = base.B2i32(e == d2)
aZ:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if cn == 0 {
		goto a0
	}
	if 1073741823 < A {
		goto T
	}
	co = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d3 == 0 {
		goto a1
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d4)))
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cp {
		s = ag
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cp + 1
	s = ag
U:
	d5 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[36])))
	d6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if ct == 0 {
		goto a2
	}
	d7 = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, s, cs)
	a = m.M
	t = d7
a3:
	cu = 884
	if t == 0 {
		cK = c
		cL = s
		cM = cu
		goto M
	}
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto V
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	cx = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[30])))
	aM = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[37])))
	ea = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aM, ea)
	a = m.M
	if S == 0 {
		goto a4
	}
	cy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cy {
		u = S
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cy + 1
	u = S
W:
	ee = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[38])))
	ef = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if cC == 0 {
		goto a5
	}
	eg = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, u, cB)
	a = m.M
	H = eg
a6:
	if H == 0 {
		ah = c
		ai = t
		U = u
		aj = cu
		goto y
	}
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cD {
		goto X
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cE
	if cE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		goto Y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	cH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	ei = m.G11
	ej = m.G12
	if t == H {
		goto a7
	}
	T = ei
a8:
	cJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cJ {
		p = c
		q = T
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cJ + 1
	p = c
	q = T
	goto f
aU:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto a9
	}
	dS = m.G17
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, b5, dT)
	a = m.M
	if dU == 0 {
		B = c
		C = P
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	b6 = Fn2174(m, aJ)
	a = m.M
	if b6 == 0 {
		B = c
		C = P
		goto e
	}
	o = b6
	goto O
aV:
	b8 = Fn2303(m, c, 0)
	a = m.M
	if b8 != 0 {
		F = b8
		goto P
	}
	I = c
	J = o
	K = 884
	goto i
aW:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b9 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b9 + 1
ba:
	ca = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ca {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ca + 1
bb:
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cb {
		goto aa
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cc
	if cc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	R = aK
	cd = 2
	ce = b + 56
	G = aL
	goto aX
aY:
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cl <= cm {
		cn = cm
		goto aZ
	}
	ah = c
	ai = cl
	U = e
	aj = 884
	goto y
a1:
	cq = 0
	cr = Fn2303(m, c, cq)
	a = m.M
	if cr == cq {
		B = c
		C = P
		goto e
	}
	s = cr
	goto U
a0:
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	if A == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	p = c
	q = e
	goto f
a2:
	d8 = m.Env.PyObject_GetAttr(m, s, cs)
	a = m.M
	t = d8
	goto a3
a4:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto ab
	}
	eb = m.G17
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, cz, ec)
	a = m.M
	if ed != 0 {
		goto bc
	}
	I = c
	J = t
	K = 884
	goto i
ab:
	cA = Fn2174(m, aM)
	a = m.M
	if cA != 0 {
		u = cA
		goto W
	}
	I = c
	J = t
	K = 884
	goto i
bc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
a5:
	eh = m.Env.PyObject_GetAttr(m, u, cB)
	a = m.M
	H = eh
	goto a6
a7:
	T = ej
	goto a8
}
func Fn2803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, cF, b, aD, ak, al, aE, am, aF, an, aG, cG, cH, aH, cI, aI int32
	var cJ, aJ, P, cK, ao, cL, Q, aK, ap, aq, aL, ar, aM, cM, aN, cN int32
	var aO, x, cO, aP, aQ, cP, cQ, cR, i, aR, R, j, as, aS, cS, aT int32
	var aU, y, cT, cU, aV, aW, aX, aY, aZ, f, a0, a1, cV, at, cW, z int32
	var a2, a3, cX, cY, cZ, a4, k, c0, c1, au, av, a5, a6, a7, a8, a9 int32
	var A, v, ba, c, bb, bc, bd, be, c2, c3, c4, c5, bf, bg, bh, c6 int32
	var aw, c7, B, bi, bj, c8, c9, da, bk, db, dc, dd, de, bl, bm, ax int32
	var df, bn, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, S, l, bo int32
	var dr, ds, dt, bp, C, T, bq, du, dv, D, br, bs, bt, ay, bu, bv int32
	var bw, bx, by, q, bz, bA, bB, bC, U, bD, dw, bE, bF, r, dx, dy int32
	var bG, bH, bI, bJ, s, bK, dz, E, dA, dB, dC, dD, dE, bL, bM, bN int32
	var bO, bP, g, bQ, V, bR, dF, bS, bT, t, dG, F, bU, bV, bW, bX int32
	var bY, dH, bZ, b0, b1, b2, n, b3, b4, dI, G, dJ, dK, dL, dM, dN int32
	var h, H, b5, b6, b7, b8, b9, ca, cb, dO, dP, cc, cd, ce, dQ, W int32
	var az, cf, w, cg, ch, o, ci, cj, X, Y, Z, ck, cl, I, J, K int32
	var d, e, cm, dR, aA, aB, aa, cn, L, N, co, u, p, cp, cq, ab int32
	var cr, cs, ac, ct, cu, ad, cv, cw, cx, ae, dS, dT, dU, af, cy, cz int32
	var ag, cA, cB, ah, cC, cD, cE, O int32
	var dV, dW, aC, ai int64
	_, _, _, _, _, _ = cO, cR, cT, dx, dG, dU
	aj = 0
	cF = m.G0
	b = cF - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aD = m.G1
	dV = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dW
	if l3 == aj {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto i
	}
	if ak == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 17129
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21106
	cO = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto T
	}
	aP = x + 4536
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	if l2 < 2 {
		goto V
	}
	aQ = 3
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	cP = m.G13
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, x+104387, b)
	a = m.M
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ag == 0 {
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cA {
		goto j
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cB
	if cB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ah == 0 {
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cC {
		goto k
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cD
	if cD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	cE = m.G1
	Fn2460(m, cE+17078, 1115, cE+2690)
	a = m.M
	O = 0
d:
	m.G0 = b + 112
	return O
i:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cy {
		goto c
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cz
	if cz != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 17129
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 21106
	dS = m.G13
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, ae+104387, b+32)
	a = m.M
	goto i
b:
	aR = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[41])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+92))
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[42])))
	if aS < 1 {
		goto v
	}
	cS = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if cS != 12 {
		goto v
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[42]))) = aU
	y = *(*int32)(unsafe.Add(a, uint32(aT+805924+aU<<2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	cT = m.Env.PyObject_Init(m, y, R)
	a = m.M
	m.Env.PyObject_GC_Track(m, y)
	a = m.M
	f = y
X:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = as
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + 1
Y:
	a1 = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[43])))
	at = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[44])))
	cW = *(*int32)(unsafe.Add(a, uint32(at)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cV, at, cW)
	a = m.M
	if z == 0 {
		goto Z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		k = z
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a2 + 1
	k = z
w:
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c1 = m.G22
	if c0 == c1 {
		goto aa
	}
	a9 = b + 68
	A = k
	v = 0
	ba = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	c = Fn2447(m, A, a9, ba)
	a = m.M
	if v == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto x
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if c != 0 {
		goto ac
	}
	L = f
	N = 1116
e:
	co = m.G1
	Fn2460(m, co+17078, N, co+2690)
	a = m.M
	u = L
	p = 0
f:
	cp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cp {
		goto y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cq
	if cq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ab == 0 {
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		goto m
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ac == 0 {
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ct {
		goto n
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cu
	if cu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ad == 0 {
		O = p
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cv {
		O = p
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cw
	if cw != 0 {
		O = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	O = p
	goto d
q:
	switch l2 + -2 {
	case 0:
		ap = aj
		goto z
	case 1:
		goto ad
	default:
		goto S
	}
r:
	cG = m.G1
	cH = Fn2662(m, l3, l1+l2<<2, b+64, b+88, l2, ak, cG+17129)
	a = m.M
	if cH < 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aH != 0 {
		P = aH
		goto ae
	}
	cI = m.G11
	aI = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < aI {
		goto af
	}
	cJ = m.G11
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aI + 1
af:
	aJ = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	P = aJ
ae:
	if 1 < uint32(l2) {
		i = P
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if cK == 0 {
		cx = l2
		goto u
	}
	ao = l2 + 1
	if ao == 2 {
		i = P
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+88+ao<<2)))
	if cL == 0 {
		cx = ao
		goto u
	}
	i = P
	goto b
s:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aG {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aG + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	goto r
t:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aF {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aF + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	goto s
R:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aE {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aE + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	goto t
z:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aM + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	if ap != 0 {
		i = ap
		goto b
	}
	cM = m.G11
	aN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aN {
		goto al
	}
	cN = m.G11
	*(*int32)(unsafe.Add(a, uint32(cN))) = aN + 1
al:
	aO = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	i = aO
	goto b
ad:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	ap = Q
	goto z
T:
	aP = x + 5039
	goto U
V:
	aQ = 2
	goto W
v:
	cU = *(*int32)(unsafe.Add(a, uint32(R)+152))
	aV = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, R, 0)
	a = m.M
	if aV != 0 {
		f = aV
		goto X
	}
	aW = 1115
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		L = aX
		N = aW
		goto e
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	L = aZ
	N = aW
	goto e
Z:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto A
	}
	cX = m.G17
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, a3, cY)
	a = m.M
	if cZ != 0 {
		goto an
	}
	L = f
	N = 1116
	goto e
A:
	a4 = Fn2463(m, at)
	a = m.M
	if a4 != 0 {
		k = a4
		goto w
	}
	L = f
	N = 1116
	goto e
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
aa:
	au = *(*int32)(unsafe.Add(a, uint32(k)+8))
	av = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a5 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a5 + 1
ao:
	a6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a6 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a6 + 1
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	a9 = b + 64
	A = au
	v = av
	ba = 2
	goto ab
ac:
	c2 = m.G12
	if c == c2 {
		goto C
	}
	c3 = m.G11
	if c == c3 {
		goto C
	}
	c4 = m.G5
	if c != c4 {
		goto aq
	}
C:
	c5 = m.G12
	bg = base.B2i32(c == c5)
ar:
	if bg == 0 {
		goto as
	}
	bh = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[43])))
	aw = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[49])))
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, c6, aw, c7)
	a = m.M
	if B == 0 {
		goto at
	}
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		q = B
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bi + 1
	q = B
D:
	bz = m.Env.PyObject_IsInstance(m, j, q)
	a = m.M
	if bz != -1 {
		goto au
	}
	X = c
	Y = q
	Z = 1118
av:
	ck = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ck {
		d = X
		e = Z
		goto a
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cl
	if cl != 0 {
		d = X
		e = Z
		goto a
	}
	I = X
	J = Y
	K = Z
g:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = I
	e = K
a:
	cm = m.G1
	Fn2460(m, cm+17078, e, cm+2690)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = d
	aB = dR
	aa = 0
aw:
	if 1073741823 < aB {
		u = f
		p = aa
		goto f
	}
	cn = aB + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cn
	if cn != 0 {
		u = f
		p = aa
		goto f
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	u = f
	p = aa
	goto f
aq:
	bf = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bf {
		bg = bf
		goto ar
	}
	d = c
	e = 1117
	goto a
h:
	ci = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ci {
		u = f
		p = o
		goto f
	}
	cj = ci + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = cj
	aA = o
	aB = cj
	aa = o
	goto aw
as:
	db = m.G12
	if i == db {
		goto E
	}
	dc = m.G11
	if i == dc {
		goto E
	}
	dd = m.G5
	if i != dd {
		goto ax
	}
E:
	de = m.G12
	bm = base.B2i32(i == de)
ay:
	if bm != 0 {
		goto az
	}
	o = c
	goto h
at:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto F
	}
	c8 = m.G17
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, bj, c9)
	a = m.M
	if da != 0 {
		goto aA
	}
	d = c
	e = 1118
	goto a
F:
	bk = Fn2463(m, aw)
	a = m.M
	if bk != 0 {
		q = bk
		goto D
	}
	d = c
	e = 1118
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ax:
	bl = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bl {
		bm = bl
		goto ay
	}
	d = c
	e = 1125
	goto a
az:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+4))
	df = m.G25
	if ax != df {
		goto aB
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bn + 1
aC:
	l = j
aD:
	bo = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	dt = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+16))
	C = Fn2671(m, b+64, 3, dt+52, bp<<25>>31+int32(uint32(bp)>>2)&7)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if C == 0 {
		goto aE
	}
	if 1073741823 < T {
		goto G
	}
	bq = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	du = m.G13
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	D = Fn2447(m, dv, b+108, -2147483647)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	bt = 1126
	if D == 0 {
		d = c
		e = bt
		goto a
	}
	ay = 0
	Fn2495(m, D, ay, ay, ay)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		d = c
		e = bt
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	bw = 1126
	if bv == 0 {
		I = c
		J = D
		K = bw
		goto g
	}
	d = c
	e = bw
	goto a
aB:
	dg = m.G24
	if ax != dg {
		goto aF
	}
	dh = m.G24
	di = *(*int32)(unsafe.Add(a, uint32(dh)+44))
	dj = m.T0[di].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	S = dj
I:
	if S != 0 {
		l = S
		goto aD
	}
	d = c
	e = 1126
	goto a
aF:
	dk = m.G23
	if ax == dk {
		dl = m.G23
		dm = *(*int32)(unsafe.Add(a, uint32(dl)+44))
		dn = m.T0[dm].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		S = dn
		goto I
	}
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[45])))
	dq = m.Env.PyObject_Format(m, j, dp)
	a = m.M
	S = dq
	goto I
aE:
	if !(T <= 1073741823) {
		d = c
		e = 1126
		goto a
	}
	bx = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	by = 1126
	if bx != 0 {
		d = c
		e = by
		goto a
	}
	I = c
	J = l
	K = by
	goto g
au:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		goto J
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if bz == 0 {
		g = c
		goto aG
	}
	bC = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[50])))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[51])))
	if bD < 1 {
		goto K
	}
	dw = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if dw != 28 {
		goto K
	}
	bE = m.G1
	bF = bD + -1
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[51]))) = bF
	r = *(*int32)(unsafe.Add(a, uint32(bE+805924+bF<<2)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 0
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(r))) = aC
	dx = m.Env.PyObject_Init(m, r, U)
	a = m.M
	m.Env.PyObject_GC_Track(m, r)
	a = m.M
	s = r
aH:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bK + 1
aI:
	dz = m.G2
	E = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[53])))
	dB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[54])))
	dC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[55])))
	dD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[56])))
	dE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[57])))
	bL = Fn2805(m, dA, dz+1233, dB, s, dC, dD, dE)
	a = m.M
	if bL == 0 {
		F = s
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto M
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	g = bL
aG:
	bQ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[58])))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[59])))
	if bR < 1 {
		goto N
	}
	dF = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if dF != 32 {
		goto N
	}
	bS = m.G1
	bT = bR + -1
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[59]))) = bT
	t = *(*int32)(unsafe.Add(a, uint32(bS+805924+bT<<2)+uint32(_consts[60])))
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(t))) = ai
	dG = m.Env.PyObject_Init(m, t, V)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	n = t
aJ:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b3 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b4 + 1
aL:
	dI = m.G2
	G = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[53])))
	dK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[61])))
	dL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[55])))
	dM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[56])))
	dN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[57])))
	h = Fn2805(m, dJ, dI+1234, dK, n, dL, dM, dN)
	a = m.M
	if h != 0 {
		goto aM
	}
	H = n
O:
	b5 = 1124
	b6 = m.G1
	Fn2460(m, b6+26440, b5, b6+2690)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b7 {
		d = g
		e = b5
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b8
	b9 = 1124
	if b8 == 0 {
		I = g
		J = H
		K = b9
		goto g
	}
	d = g
	e = b9
	goto a
aM:
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ca {
		goto P
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	if cb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	dO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dP = m.G32
	if dO != dP {
		goto aN
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if cc <= 1073741823 {
		goto aO
	}
	w = h
p:
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		o = w
		goto h
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		o = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = w
	goto h
N:
	dH = *(*int32)(unsafe.Add(a, uint32(V)+152))
	bZ = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, V, 0)
	a = m.M
	if bZ != 0 {
		n = bZ
		goto aJ
	}
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		H = b0
		goto O
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 + 1
	H = b2
	goto O
o:
	bU = 1123
	bV = m.G1
	Fn2460(m, bV+26440, bU, bV+2690)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		d = c
		e = bU
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bX
	bY = 1123
	if bX == 0 {
		I = c
		J = F
		K = bY
		goto g
	}
	d = c
	e = bY
	goto a
K:
	dy = *(*int32)(unsafe.Add(a, uint32(U)+152))
	bG = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, U, 0)
	a = m.M
	if bG != 0 {
		s = bG
		goto aH
	}
	bH = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < bI {
		F = bH
		goto o
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI + 1
	F = bJ
	goto o
Q:
	if 1073741823 < az {
		w = W
		goto p
	}
	cf = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	if cf != 0 {
		w = W
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	w = W
	goto p
aN:
	ce = m.Env.PySequence_Tuple(m, h)
	a = m.M
	if ce != 0 {
		goto aP
	}
	X = g
	Y = h
	Z = 1124
	goto av
aO:
	cd = cc + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cd
	W = h
	az = cd
	goto Q
aP:
	dQ = *(*int32)(unsafe.Add(a, uint32(h)))
	W = ce
	az = dQ
	goto Q
}
func Fn3599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, cN, b, cO, am, an, aR, cP, cQ, E, U, cR, cS, cT, V, aS int32
	var J, y, W, cU, cV, cW, aT, aU, cX, aV, cY, aW, cZ, c0, h, ao int32
	var ap, aX, c1, c2, aY, aZ, a0, X, a1, c3, a2, c4, aq, Y, Z, aa int32
	var a3, f, ab, K, ar, i, j, z, k, c5, c6, a4, c7, as, a5, at int32
	var a6, a7, au, av, a8, a9, c8, c9, da, aw, ba, bb, bc, bd, be, bf int32
	var bg, bh, ac, c, bi, bj, bk, bl, db, ax, dc, L, bm, bn, dd, de int32
	var df, bo, F, bp, bq, br, bs, ad, bt, dg, dh, bu, bv, bw, d, di int32
	var bx, dj, dk, dl, by, dm, bz, dn, do, bA, dp, bB, bC, bD, bE, G int32
	var bF, dq, dr, ay, az, bG, bH, ds, ae, af, ag, aA, aB, g, bI, bJ int32
	var bK, bL, A, B, dt, du, aC, bM, dv, aD, aE, bN, dw, bO, dx, aF int32
	var dy, aG, bP, dz, aH, dA, dB, aI, bQ, bR, aJ, bS, aK, bT, bU, dC int32
	var dD, dE, ah, bV, bW, bX, bY, bZ, dF, dG, dH, e, dI, dJ, N, O int32
	var b0, P, b1, b2, b3, Q, dK, dL, dM, dN, dO, b4, b5, b6, dP, C int32
	var b7, b8, b9, dQ, aL, H, R, ca, dR, cb, cc, dS, dT, dU, ai, cd int32
	var ce, dV, dW, dX, dY, aM, cf, cg, dZ, d0, d1, aj, ch, ci, cj, ck int32
	var cl, l, n, cm, cn, co, cp, d2, cq, d3, d4, aN, aO, aP, I, cr int32
	var cs, o, p, q, r, s, t, ct, cu, cv, cw, cx, cy, u, v, w int32
	var x, cz, cA, cB, cC, cD, cE, cF, cG, ak, cH, cI, S, cJ, D, al int32
	var cK, cL, cM, T int32
	var d5 int64
	_, _, _, _, _, _, _ = cT, cW, dl, dP, dU, dY, d4
	aQ = 0
	cN = m.G0
	b = cN - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	cO = m.G1
	d5 = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d5
	if l3 == aQ {
		goto C
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto d
	}
	if am == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W + 59899
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W + 104795
	cU = m.G13
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, W+104387, b+80)
	a = m.M
d:
	cM = m.G1
	Fn3507(m, cM+59844, 91, cM+1196)
	a = m.M
	T = 0
j:
	m.G0 = b + 160
	return T
g:
	al = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if al == 0 {
		T = D
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cK {
		T = D
		goto j
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cL
	if cL != 0 {
		T = D
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	T = D
	goto j
h:
	cJ = m.G1
	Fn3507(m, cJ+59844, S, cJ+1196)
	a = m.M
	D = 0
	goto g
Y:
	cX = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[63])))
	cY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aW == 0 {
		goto Z
	}
	cZ = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, J, aV)
	a = m.M
	h = cZ
aa:
	ao = 0
	if h != 0 {
		goto ab
	}
	ap = 0
	u = ap
	v = ap
	w = ao
	x = ap
e:
	cz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cz {
		goto E
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cA
	if cA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	if v == 0 {
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cB {
		goto n
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cC
	if cC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	if x == 0 {
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto o
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	if cE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if w == 0 {
		goto p
	}
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cF {
		goto p
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cG
	if cG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	ak = 97
	if u == 0 {
		S = ak
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cH {
		S = ak
		goto h
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cI
	if cI != 0 {
		S = ak
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	S = ak
	goto h
ac:
	if E == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
q:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y != 0 {
		goto Y
	}
	S = 96
	goto h
C:
	if l2 != 1 {
		goto X
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aS {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aS + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	J = V
	goto q
D:
	cP = m.G1
	cQ = Fn3589(m, l3, l1+l2<<2, b+144, b+140, l2, am, cP+59899)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cQ < 0 {
		goto ac
	}
	if l2 != 0 {
		J = E
		goto q
	}
	if E != 0 {
		J = E
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U + 59899
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U + 104795
	cR = m.G13
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, U+104387, b+112)
	a = m.M
	goto d
W:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aR {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aR + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = an
	goto D
Z:
	c0 = m.Env.PyObject_GetAttr(m, J, aV)
	a = m.M
	h = c0
	goto aa
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c1 = m.G37
	if aX == c1 {
		goto af
	}
	c2 = m.G32
	if aX != c2 {
		goto ag
	}
af:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if aY <= 1073741823 {
		goto ah
	}
	f = h
	ab = 0
	K = 0
r:
	ar = 0
	i = ar
	j = ar
	z = ab
	k = ar
s:
	if K != 0 {
		goto ai
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c6 = m.G37
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c5 != c6 {
		goto aj
	}
	if a4 <= z {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c7+z<<2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if a5 < 1073741824 {
		a7 = a5
		au = as
		goto F
	}
	av = as
G:
	ac = z + 1
	c = av
ak:
	if k == 0 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto t
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bk
	bl = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[64])))
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[65])))
	dc = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, db, ax, dc)
	a = m.M
	if L == bk {
		goto al
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bm {
		F = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bm + 1
	F = L
H:
	bp = m.Env.PyObject_IsInstance(m, c, F)
	a = m.M
	if bp != -1 {
		goto am
	}
	bq = 0
	o = i
	p = j
	q = F
	r = bq
	s = bq
	t = c
f:
	if o == 0 {
		goto u
	}
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		goto u
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if t == 0 {
		goto v
	}
	cv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cv {
		goto v
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cw
	if cw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	if p == 0 {
		u = q
		v = r
		w = s
		x = f
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cx {
		u = q
		v = r
		w = s
		x = f
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cy
	if cy != 0 {
		u = q
		v = r
		w = s
		x = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	u = q
	v = r
	w = s
	x = f
	goto e
I:
	if 1073741823 < aq {
		f = Y
		ab = Z
		K = aa
		goto r
	}
	a3 = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		f = Y
		ab = Z
		K = aa
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = Y
	ab = Z
	K = aa
	goto r
ag:
	X = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if X != 0 {
		goto an
	}
	a1 = 0
	u = a1
	v = h
	w = ao
	x = a1
	goto e
ah:
	aZ = aY + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	a0 = 0
	aq = aZ
	Y = h
	Z = a0
	aa = a0
	goto I
an:
	c3 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(c3)+112))
	if a2 == 0 {
		u = 0
		v = h
		w = ao
		x = X
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = c4
	Y = X
	Z = -1
	aa = a2
	goto I
J:
	cs = 0
	o = i
	p = j
	q = cs
	r = cs
	s = cr
	t = c
	goto f
w:
	cr = 0
	goto J
b:
	o = A
	p = B
	q = 0
	r = g
	s = I
	t = c
	goto f
x:
	Fn3489(m, C)
	a = m.M
	Fn3489(m, aN)
	a = m.M
	Fn3489(m, aO)
	a = m.M
	Fn3489(m, aP)
	a = m.M
	I = 0
	goto b
K:
	aN = H
	aO = R
	aP = 0
	goto x
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	d3 = m.G1
	d4 = m.Env.PyErr_Format(m, b4, d3+104471, b+64)
	a = m.M
	I = Q
	goto b
ap:
	cq = 0
	o = l
	p = n
	q = cq
	r = g
	s = cq
	t = c
	goto f
k:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto L
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	if i == 0 {
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if k == 0 {
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto z
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if j == 0 {
		D = y
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		D = y
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		D = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	D = y
	goto g
ai:
	a8 = m.T0[K].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if a8 != 0 {
		ac = z
		c = a8
		goto ak
	}
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto k
	}
	c8 = m.G27
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = Fn3530(m, a9, c9)
	a = m.M
	if da != 0 {
		goto aq
	}
	aw = 0
	o = i
	p = j
	q = aw
	r = aw
	s = aw
	t = k
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(au))) = a7 + 1
	av = au
	goto G
aj:
	if a4 <= z {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+16+z<<2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a6 {
		av = at
		goto G
	}
	a7 = a6
	au = at
	goto F
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
al:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto ar
	}
	dd = m.G17
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bn, de)
	a = m.M
	if df == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	bo = Fn3509(m, ax)
	a = m.M
	if bo == 0 {
		goto w
	}
	F = bo
	goto H
am:
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if bp == 0 {
		goto as
	}
	if 1073741823 < ad {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
at:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	bu = m.Env.PyObject_VectorcallMethod(m, dh, b+144, int32(-2147483647), bt)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto N
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if bu == 0 {
		goto w
	}
	d = bu
O:
	di = m.G5
	if d != di {
		goto au
	}
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bx + 14935
	dj = m.G4
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, bx+104551, b)
	a = m.M
	by = 0
	dm = m.G5
	o = i
	p = j
	q = by
	r = by
	s = dm
	t = c
	goto f
as:
	if 1073741823 < ad {
		d = c
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
	d = c
	goto O
au:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dn = m.G10
	do = m.G1
	if bz == dn {
		goto av
	}
	bA = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[67])))
	dp = m.G38
	if bz != dp {
		goto aw
	}
av:
	bB = m.Env.PyDict_Size(m, d)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if bC <= 1073741823 {
		goto ax
	}
	ag = d
	aA = bB
	aB = 1
P:
	if ag != 0 {
		g = ag
		bI = aA
		bJ = aB
		goto Q
	}
	cr = d
	goto J
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		goto R
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	A = i
	B = j
ay:
	if bJ == 0 {
		goto az
	}
	dt = m.Env.PyDict_Size(m, g)
	a = m.M
	if bI != dt {
		goto aA
	}
	du = m.Env.PyDict_Next(m, g, b+152, b+144, b+156)
	a = m.M
	if du == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bM = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bM {
		aD = aC
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bM + 1
	dv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aD = dv
aB:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bN {
		l = aD
		n = aE
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bN + 1
	dw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	l = aD
	n = dw
c:
	if A == 0 {
		goto A
	}
	cm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cm {
		goto A
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cn
	if cn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	if B == 0 {
		goto B
	}
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < co {
		goto B
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cp
	if cp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	d2 = m.Env.PyDict_SetItem(m, y, l, n)
	a = m.M
	if d2 == 0 {
		A = l
		B = n
		goto ay
	}
	goto ap
S:
	g = G
	bI = 0
	bJ = 0
	goto Q
aw:
	if bA == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	bE = 0
	G = m.Env.PyObject_VectorcallMethod(m, bA, b+144, int32(-2147483647), bE)
	a = m.M
	if G != 0 {
		goto aD
	}
	o = i
	p = j
	q = bE
	r = 0
	s = d
	t = c
	goto f
ax:
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + bD
	ag = d
	aA = bB
	aB = bD
	goto P
l:
	ag = ae
	aA = af
	aB = 0
	goto P
aC:
	ds = m.Env.PyObject_GetIter(m, d)
	a = m.M
	ae = ds
	af = 0
	goto l
aD:
	bF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dq = m.G32
	if bF == dq {
		goto S
	}
	dr = m.G37
	if bF == dr {
		goto S
	}
	ay = m.Env.PyObject_GetIter(m, G)
	a = m.M
	az = 0
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		ae = ay
		af = az
		goto l
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		ae = ay
		af = az
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	ae = ay
	af = az
	goto l
m:
	dI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+87)))
	if dJ&4 == 0 {
		goto aE
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if N != 2 {
		goto aF
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b0 + 1
aG:
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b1 + 1
aH:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		l = O
		n = P
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		l = O
		n = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = O
	n = P
	goto c
aA:
	dF = m.G1
	dG = m.G6
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	m.Env.PyErr_SetString(m, dH, dF+38454)
	a = m.M
	I = 0
	goto b
a:
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		i = A
		j = B
		z = ac
		k = c
		goto s
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		i = A
		j = B
		z = ac
		k = c
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = A
	j = B
	z = ac
	k = c
	goto s
az:
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dx = m.G32
	if bO != dx {
		goto aI
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dy <= aF {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF + 1
	aG = *(*int32)(unsafe.Add(a, uint32(g+16+aF<<2)))
	bP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bP < 1073741824 {
		bR = bP
		aJ = aG
		goto T
	}
	e = aG
	goto m
aJ:
	bS = m.Env.PyIter_Next(m, g)
	a = m.M
	if bS != 0 {
		e = bS
		goto m
	}
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	if bT == 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if bU == 0 {
		goto a
	}
	dC = m.G27
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = Fn3530(m, bU, dD)
	a = m.M
	if dE != 0 {
		goto aK
	}
	I = 0
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bR + 1
	e = aJ
	goto m
aI:
	dz = m.G37
	if bO != dz {
		goto aJ
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dA <= aH {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aH + 1
	dB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(dB+aH<<2)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741824 <= bQ {
		e = aI
		goto m
	}
	bR = bQ
	aJ = aI
	goto T
aK:
	ah = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(aK)+88)) = bV
	if ah == bV {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bW {
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bX
	if bX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto a
aE:
	C = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if C != 0 {
		goto aL
	}
	b7 = 0
	aN = b7
	aO = b7
	aP = e
	goto x
aF:
	Q = 0
	if N < Q {
		I = Q
		goto b
	}
	dK = m.G5
	if e == dK {
		dL = m.G1
		dM = m.G13
		dN = *(*int32)(unsafe.Add(a, uint32(dM)))
		m.Env.PyErr_SetString(m, dN, dL+52642)
		a = m.M
		I = Q
		goto b
	}
	dO = m.G26
	b4 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1 < uint32(N) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	b5 = m.G1
	if N == 1 {
		goto aM
	}
	b6 = 21106
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b5 + b6
	dP = m.Env.PyErr_Format(m, b4, b5+41674, b+48)
	a = m.M
	I = Q
	goto b
aM:
	b6 = 104795
	goto aN
aL:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	dQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(dQ)+112))
	H = m.T0[aL].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if H != 0 {
		goto aO
	}
	ca = 0
aP:
	dR = Fn3600(m)
	a = m.M
	if dR != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ca
	cb = m.G1
	if H != 0 {
		goto aR
	}
	cc = 21106
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb + cc
	dS = m.G26
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, cb+41674, b+16)
	a = m.M
aQ:
	aN = H
	aO = 0
	aP = 0
	goto x
aT:
	ai = m.T0[aL].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if ai == 0 {
		goto aU
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cd {
		goto V
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ce
	if ce != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dV = m.G1
	dW = m.G26
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, dV+104471, b+32)
	a = m.M
	goto K
aO:
	R = m.T0[aL].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if R != 0 {
		goto aT
	}
	ca = 1
	goto aP
aR:
	cc = 104795
	goto aS
aU:
	aM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	if cf == 0 {
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if cg == 0 {
		goto i
	}
	dZ = m.G27
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = Fn3530(m, cg, d0)
	a = m.M
	if d1 == 0 {
		goto K
	}
	aj = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+88)) = ch
	if aj == ch {
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ci {
		goto i
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cj
	if cj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i:
	ck = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ck {
		l = H
		n = R
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cl
	if cl != 0 {
		l = H
		n = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	l = H
	n = R
	goto c
}
func Fn4825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c3, b, aU, c4, av, aw, aV, c5, c6, aW, c7, aX, c8, aY, ax, c9 int32
	var ah, da, db, dc, ai, aZ, a0, ay, a1, dd, a2, de, a3, n, df, a4 int32
	var f, dg, a5, dh, aj, di, dj, dk, ak, a6, a7, a8, dl, i, a9, ba int32
	var bb, bc, dm, dn, do, dp, dq, az, bd, dr, ds, k, be, bf, bg, al int32
	var bh, dt, bi, bj, o, du, dv, bk, bl, bm, bn, p, bo, dw, I, dx int32
	var dy, dz, dA, dB, c, bp, bq, br, bs, bt, dC, dD, bu, bv, am, bw int32
	var dE, aA, an, bx, dF, by, aB, bz, J, bA, bB, bC, bD, K, dG, dH int32
	var dI, dJ, aC, bE, bF, dK, dL, dM, ao, bG, ap, bH, aD, bI, aE, bJ int32
	var bK, bL, L, N, O, bM, bN, h, bO, bP, dN, dO, aq, q, bQ, dP int32
	var z, dQ, P, dR, dS, bR, bS, bT, bU, bV, bW, g, d, e, dT, dU int32
	var bX, dV, bY, dW, dX, j, dY, bZ, dZ, b0, d0, d1, A, b1, b2, b3 int32
	var b4, d2, Q, b5, b6, b7, b8, b9, d3, d4, aF, ca, cb, R, cc, cd int32
	var ce, d5, d6, d7, cf, cg, ch, ci, d8, d9, aG, cj, ck, S, cl, cm int32
	var cn, T, co, cp, cq, r, B, cr, aH, ar, aI, cs, ct, ea, eb, ec int32
	var ed, ee, U, aJ, aK, aL, cu, cv, V, aM, aN, aO, cw, cx, aP, W int32
	var aQ, cy, cz, s, cA, cB, cC, cD, as, cE, cF, cG, cH, X, Y, Z int32
	var aa, ab, cI, cJ, aR, cK, C, D, E, F, G, cL, cM, cN, cO, cP int32
	var cQ, cR, t, u, v, H, cS, aS, ac, ad, ae, af, cT, cU, w, x int32
	var y, cV, cW, cX, cY, l, at, cZ, c0, au, c1, c2, ag int32
	var ef, aT int64
	_, _, _, _, _, _, _ = dc, dk, dq, du, dJ, dM, ee
	c3 = m.G0
	b = c3 - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	aU = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c4
	ef = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ef
	if l3 == 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto h
	}
	if av == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj + 52143
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj + 104795
	di = m.G13
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, aj+104387, b+64)
	a = m.M
d:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ak == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
i:
	a8 = m.G1
	Fn4675(m, a8+52085, 167, a8+1805)
	a = m.M
	ag = 0
e:
	m.G0 = b + 144
	return ag
w:
	if i != 0 {
		goto U
	}
	a9 = m.G1
	Fn4675(m, a9+52085, 181, a9+1805)
	a = m.M
	l = 0
f:
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if at == 0 {
		goto j
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cZ {
		goto j
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c0
	if c0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if au == 0 {
		ag = l
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c1 {
		ag = l
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c2
	if c2 != 0 {
		ag = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ag = l
	goto e
V:
	dl = m.Env.PyObject_GetAttr(m, f, a4)
	a = m.M
	i = dl
	goto w
k:
	df = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[70])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if a5 == 0 {
		goto V
	}
	dh = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, f, a4)
	a = m.M
	i = dh
	goto w
u:
	if l2 != 1 {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a1 + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ay
	dd = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < a2 {
		goto X
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(de))) = a2 + 1
X:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a3
	n = a3
	goto k
h:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ai == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto d
v:
	c5 = m.G1
	c6 = Fn4803(m, l3, l1+l2<<2, b+120, b+136, l2, av, c5+52143)
	a = m.M
	if c6 < 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aW != 0 {
		ax = aW
		goto Y
	}
	c7 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < aX {
		goto Z
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = aX + 1
Z:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	ax = aY
Y:
	if l2 != 0 {
		n = ax
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c9 != 0 {
		n = ax
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah + 52143
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah + 104795
	da = m.G13
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, ah+104387, b+96)
	a = m.M
	goto h
S:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aV {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aV + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	goto v
U:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	if bb == 0 {
		goto ab
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if bc != 0 {
		goto ac
	}
ab:
	dm = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dm
	dn = m.G1
	do = m.G13
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, dn+52717, b)
	a = m.M
	aJ = 0
	aK = i
	aL = 181
x:
	cu = 0
	C = cu
	D = aJ
	E = aK
	F = cu
	G = aL
l:
	cL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cL {
		t = C
		u = D
		v = F
		H = G
		goto b
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cM
	if cM != 0 {
		t = C
		u = D
		v = F
		H = G
		goto b
	}
	cN = C
	cO = D
	cP = E
	cQ = F
	cR = G
ad:
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	t = cN
	u = cO
	v = cQ
	H = cR
b:
	cS = m.G1
	Fn4675(m, cS+52085, H, cS+1805)
	a = m.M
	aS = 0
	if u == aS {
		w = t
		x = v
		y = aS
		goto m
	}
	ac = t
	ad = u
	ae = v
	af = aS
y:
	cT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cT {
		w = ac
		x = ae
		y = af
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cU
	if cU != 0 {
		w = ac
		x = ae
		y = af
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	w = ac
	x = ae
	y = af
m:
	if x == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cV {
		goto n
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cW
	if cW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if w == 0 {
		l = y
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cX {
		l = y
		goto f
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cY
	if cY != 0 {
		l = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = y
	goto f
o:
	cK = 0
	C = cK
	D = cK
	E = aR
	F = bd
	G = az
	goto l
z:
	if Z == 0 {
		t = X
		u = Y
		v = aa
		H = ab
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cI {
		t = X
		u = Y
		v = aa
		H = ab
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cJ
	if cJ != 0 {
		t = X
		u = Y
		v = aa
		H = ab
		goto b
	}
	cN = X
	cO = Y
	cP = Z
	cQ = aa
	cR = ab
	goto ad
A:
	cG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cG {
		goto B
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cH
	if cH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
B:
	X = cB
	Y = cF
	Z = cC
	aa = cD
	ab = cE
	goto z
C:
	if W == 0 {
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto p
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	s = 0
	cA = 181
	if aQ == s {
		X = s
		Y = s
		Z = aP
		aa = s
		ab = cA
		goto z
	}
	cB = s
	cC = aP
	cD = s
	as = aQ
	cE = cA
	cF = s
	goto A
q:
	cw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cw {
		goto D
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cx
	if cx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	aP = aO
	W = aM
	aQ = aN
	goto C
r:
	cv = 0
	V = k
	aM = 0
	aN = cv
	aO = cv
	goto q
ac:
	az = 181
	bd = 0
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[71])))
	k = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, i, ds)
	a = m.M
	if k == bd {
		aR = i
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bg = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[72])))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[73])))
	if bh < 1 {
		goto F
	}
	dt = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if dt != 28 {
		goto F
	}
	bi = m.G1
	bj = bh + -1
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[73]))) = bj
	o = *(*int32)(unsafe.Add(a, uint32(bi+829108+bj<<2)+3268))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 0
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(o))) = aT
	du = m.Env.PyObject_Init(m, o, al)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	p = o
ae:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bo + 1
af:
	dw = m.G2
	I = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[74])))
	dy = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[75])))
	dz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[76])))
	dA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[77])))
	dB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[78])))
	c = Fn4820(m, dx, dw+2480, dy, p, dz, dA, dB)
	a = m.M
	if c == 0 {
		J = p
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = m.G32
	if bt == dC {
		goto ag
	}
	dD = m.G37
	if bt != dD {
		goto ah
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bu != 3 {
		K = bu
		goto I
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		aA = bv
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
	dE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = dE
ai:
	an = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bx {
		by = aA
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bx + 1
	dF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = dF
aj:
	aB = *(*int32)(unsafe.Add(a, uint32(by)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bz <= 1073741823 {
		aE = aB
		bJ = am
		bK = an
		bL = bz
		goto J
	}
	L = aB
	N = am
	O = an
K:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		g = L
		d = N
		e = O
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN == 0 {
		bT = L
		bU = N
		bV = c
		bW = O
		goto L
	}
	g = L
	d = N
	e = O
g:
	dT = m.G5
	if n != dT {
		goto ak
	}
	dU = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[70])))
	dV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bY == 0 {
		goto al
	}
	dW = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, f, bX)
	a = m.M
	j = dW
am:
	if j != 0 {
		goto an
	}
	B = 183
c:
	cr = m.G1
	Fn4675(m, cr+52085, B, cr+1805)
	a = m.M
	ac = g
	ad = d
	ae = e
	af = 0
	goto y
t:
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cs {
		goto M
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ct
	if ct != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	ea = Fn4685(m)
	a = m.M
	if ea != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH
	eb = m.G1
	ec = m.G26
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, eb+41674, b+48)
	a = m.M
ao:
	U = 0
	if q == U {
		aP = U
		W = ar
		aQ = U
		goto C
	}
	V = q
	aM = ar
	aN = U
	aO = U
	goto q
L:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	g = bT
	d = bU
	e = bW
	goto g
ah:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h == 0 {
		aR = c
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto N
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(dO)+112))
	q = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if q != 0 {
		goto ap
	}
	bQ = 0
	aH = dN + 21106
	ar = bQ
	aI = bQ
	goto t
J:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bL + 1
	L = aE
	N = bJ
	O = bK
	goto K
aq:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bG {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bG + 1
ar:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bH + 1
as:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741824 <= bI {
		L = aD
		N = ao
		O = ap
		goto K
	}
	aE = aD
	bJ = ao
	bK = ap
	bL = bI
	goto J
I:
	if K < 4 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	dG = m.G1
	dH = m.G26
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, dG+104471, b+16)
	a = m.M
	aR = c
	goto o
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bD == 3 {
		goto aq
	}
	K = bD
	goto I
s:
	bA = m.G1
	Fn4675(m, bA+27447, 181, bA+1805)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto r
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto r
F:
	dv = *(*int32)(unsafe.Add(a, uint32(al)+152))
	bk = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, al, 0)
	a = m.M
	if bk != 0 {
		p = bk
		goto ae
	}
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		J = bl
		goto s
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	J = bn
	goto s
at:
	aC = 0
	if K < aC {
		aJ = aC
		aK = c
		aL = az
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	bE = m.G1
	if K == 1 {
		goto au
	}
	bF = 21106
av:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bE + bF
	dK = m.G26
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, bE+41674, b+32)
	a = m.M
	aJ = aC
	aK = c
	aL = az
	goto x
au:
	bF = 104795
	goto av
ap:
	dP = m.G1
	z = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if z == 0 {
		aH = dP + 104795
		ar = 0
		aI = 1
		goto t
	}
	dQ = m.G1
	P = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if P == 0 {
		aH = dQ + 21106
		ar = z
		aI = 2
		goto t
	}
	dR = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dS = Fn4827(m, dR, 3)
	a = m.M
	if !(0 <= dS) {
		V = q
		aM = z
		aN = P
		aO = h
		goto q
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		g = P
		d = q
		e = z
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		g = P
		d = q
		e = z
		goto g
	}
	bT = P
	bU = q
	bV = h
	bW = z
	goto L
a:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = g
	ac = g
	ad = d
	ae = e
	af = r
	goto y
ak:
	d5 = m.G12
	if n == d5 {
		goto aw
	}
	d6 = m.G11
	if n != d6 {
		goto ax
	}
aw:
	d7 = m.G12
	cg = base.B2i32(n == d7)
ay:
	if cg == 0 {
		goto az
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ch + 1
aA:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ci
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	aG = m.Env.PyObject_VectorcallMethod(m, d9, b+120, int32(-2147483647), ci)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto O
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	if aG != 0 {
		goto aB
	}
	B = 188
	goto c
al:
	dX = m.Env.PyObject_GetAttr(m, f, bX)
	a = m.M
	j = dX
	goto am
an:
	dY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[80])))
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if b0 == 0 {
		goto aC
	}
	d0 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, j, bZ)
	a = m.M
	A = d0
aD:
	if A != 0 {
		goto aE
	}
	C = g
	D = d
	E = j
	F = e
	G = 183
	goto l
aC:
	d1 = m.Env.PyObject_GetAttr(m, j, bZ)
	a = m.M
	A = d1
	goto aD
aE:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto P
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	d2 = m.G5
	if A != d2 {
		goto aF
	}
	Q = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Q != 0 {
		goto aG
	}
	B = 184
	goto c
aF:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b8 + 1
aH:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b9
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	aF = m.Env.PyObject_VectorcallMethod(m, d4, b+120, int32(-2147483647), b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if aF != 0 {
		goto aI
	}
	B = 186
	goto c
aG:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = d
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b6 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b6 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = e
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		r = Q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b7 + 1
	r = Q
	goto a
aI:
	R = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if R == 0 {
		cB = g
		cC = 0
		cD = e
		as = aF
		cE = 186
		cF = d
		goto A
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = d
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cd + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = e
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ce {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ce + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = aF
	r = R
	goto a
ax:
	cf = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= cf {
		cg = cf
		goto ay
	}
	B = 187
	goto c
az:
	T = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if T != 0 {
		goto aO
	}
	B = 191
	goto c
aB:
	S = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if S == 0 {
		C = g
		D = d
		E = aG
		F = e
		G = 188
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cl + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = d
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = e
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cn + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = aG
	r = S
	goto a
aO:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = co + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = d
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cp + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = e
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cq {
		r = T
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cq + 1
	r = T
	goto a
}
func Fn4859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, cm, b, cn, ad, ae, az, co, cp, v, N, cq, cr, cs, O, aA int32
	var c, ct, aB, aC, aD, P, cu, cv, cw, aE, aF, Q, cx, af, w, cy int32
	var aG, ag, aH, ah, aI, cz, z, l, n, aJ, cA, aK, aL, cB, cC, i int32
	var aM, aN, cD, cE, cF, cG, aO, aP, aQ, aR, ai, aS, aT, cH, cI, cJ int32
	var cK, cL, cM, cN, o, aU, cO, cP, cQ, aV, aW, aj, cR, cS, cT, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, cU, ak, cV, E, a5, a6, cW, cX, cY int32
	var a7, al, a8, x, cZ, a9, c0, ba, c1, c2, k, bb, bc, am, c3, c4 int32
	var R, an, bd, be, bf, bg, bh, F, bi, bj, c5, c6, c7, S, bk, bl int32
	var ao, bm, bn, bo, bp, bq, p, c8, c9, da, db, br, bs, bt, bu, bv int32
	var bw, bx, by, ap, dc, dd, A, aq, de, df, G, bz, bA, H, bB, bC int32
	var bD, bE, T, U, bF, bG, j, q, bH, dg, y, u, dh, bI, di, dj int32
	var dk, dl, dm, ar, bJ, bK, as, dn, bL, at, bM, do, dp, au, V, dq int32
	var av, dr, I, bN, bO, ds, dt, du, bP, h, dv, bQ, dw, bR, aw, dx int32
	var dy, bS, dz, dA, dB, dC, bT, J, bU, bV, B, ax, bW, bX, d, e int32
	var bY, W, bZ, b0, b1, b2, b3, b4, b5, b6, b7, f, g, K, X, b8 int32
	var b9, r, s, C, Y, ca, cb, Z, cc, cd, ce, cf, cg, ch, ci, t int32
	var aa, cj, ck, cl, L int32
	var dD int64
	var dE, dF, dG, ab, dH, dI, dJ, ac, D float64
	_, _, _ = cs, cw, cL
	ay = 0
	cm = m.G0
	b = cm - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	cn = m.G1
	dD = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dD
	if l3 == ay {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P + 70835
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P + 104795
	cu = m.G13
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, P+104387, b+16)
	a = m.M
c:
	cl = m.G1
	Fn4675(m, cl+70784, 382, cl+1805)
	a = m.M
	L = 0
g:
	m.G0 = b + 96
	return L
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		L = t
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		L = t
		goto g
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		L = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	L = t
	goto g
W:
	Q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	af = cx
X:
	w = *(*int32)(unsafe.Add(a, uint32(af)))
	if w == 0 {
		goto Y
	}
	cy = m.G5
	if w != cy {
		goto Z
	}
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aG != 0 {
		af = aG
		goto X
	}
	ag = 0
	z = ag
	l = ag
	n = ag
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+87)))
	if cA&16 == 0 {
		aj = aJ
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
ab:
	aL = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	i = m.Env.PyObject_VectorcallMethod(m, cC, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if i != 0 {
		goto ac
	}
	j = 397
e:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	dg = m.G26
	if bH == q {
		d = q
		e = j
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	u = *(*int32)(unsafe.Add(a, uint32(dg)))
	if y == u {
		goto i
	}
	dh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dh)+84))
	if bI&67108864 == 0 {
		goto ad
	}
	di = Fn4817(m, y, u)
	a = m.M
	au = di
z:
	if au == 0 {
		d = q
		e = j
		goto a
	}
i:
	V = m.G1
	Fn4675(m, V+70784, j, V+1805)
	a = m.M
	Fn4814(m, Q, b+92, b+88, b+84)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[84])))
	av = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[85])))
	dr = *(*int32)(unsafe.Add(a, uint32(av)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dq, av, dr)
	a = m.M
	if I == 0 {
		goto ae
	}
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bN {
		h = I
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bN + 1
	h = I
A:
	dv = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[86])))
	dw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dw)+64))
	if bR == 0 {
		goto af
	}
	aw = 402
	dx = m.G1
	dy = m.Env.Py_EnterRecursiveCall(m, dx+8445)
	a = m.M
	if dy == 0 {
		goto ag
	}
	d = h
	e = aw
a:
	bY = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = z
	if W == 0 {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bZ {
		goto j
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b0
	if b0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b1 {
		goto k
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if n == 0 {
		f = d
		g = e
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		f = d
		g = e
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		f = d
		g = e
		goto b
	}
	b5 = n
	b6 = d
	b7 = e
ah:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	f = b6
	g = b7
b:
	K = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if X == K {
		r = K
		s = f
		C = g
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b8 {
		r = K
		s = f
		C = g
		goto f
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b9
	if b9 != 0 {
		r = K
		s = f
		C = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	r = K
	s = f
	C = g
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
l:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Z == 0 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cc {
		goto m
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cd
	if cd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto n
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if r == 0 {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		goto o
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ch
	if ch != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	ci = m.G1
	Fn4675(m, ci+70784, C, ci+1805)
	a = m.M
	t = 0
	goto d
ai:
	if v == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ct = m.G5
	if c != ct {
		goto W
	}
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		t = aB
		goto d
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	t = aD
	goto d
v:
	if l2 != 1 {
		goto V
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aA {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aA + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	c = O
	goto p
w:
	co = m.G1
	cp = Fn4803(m, l3, l1+l2<<2, b+72, b+68, l2, ad, co+70835)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cp < 0 {
		goto ai
	}
	if l2 != 0 {
		c = v
		goto p
	}
	if v != 0 {
		c = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 70835
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N + 104795
	cq = m.G13
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, N+104387, b+48)
	a = m.M
	goto c
U:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < az {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = az + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	goto w
Z:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 1
al:
	ah = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
am:
	cz = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	z = w
	l = ah
	n = cz
	goto aa
B:
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bF {
		j = U
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bG
	if bG != 0 {
		j = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	j = U
	goto e
q:
	if l == 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if z == 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto s
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if n == 0 {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[84])))
	ak = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[87])))
	cV = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cU, ak, cV)
	a = m.M
	if E == a3 {
		goto an
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a5 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	x = E
ap:
	cZ = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[88])))
	c0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if ba == 0 {
		goto aq
	}
	c1 = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, x, a9)
	a = m.M
	k = c1
ar:
	if k != 0 {
		goto as
	}
	f = 0
	g = 404
	goto b
x:
	cR = m.G23
	if aj != cR {
		goto at
	}
	dH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ac = dH
C:
	if base.F64_ne(ac, float64(-1)) != 0 {
		D = ac
		goto q
	}
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		D = float64(-1)
		goto q
	}
	j = 400
	goto e
ac:
	cD = m.G12
	if i == cD {
		goto D
	}
	cE = m.G11
	if i == cE {
		goto D
	}
	cF = m.G5
	if i != cF {
		goto au
	}
D:
	cG = m.G12
	aP = base.B2i32(i == cG)
av:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aP == 0 {
		aj = ai
		goto x
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	if aS == 0 {
		goto aw
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if aT != 0 {
		goto ax
	}
aw:
	cH = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	cI = m.G1
	cJ = m.G13
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, cI+52717, b)
	a = m.M
	j = 398
	goto e
au:
	aO = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aO {
		aP = aO
		goto av
	}
	T = i
	U = 397
	goto B
ax:
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[89])))
	o = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, cN)
	a = m.M
	if o == 0 {
		j = 398
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cO = m.G23
	if aU != cO {
		goto ay
	}
	dE = *(*float64)(unsafe.Add(a, uint32(o)+8))
	ab = dE
F:
	if base.F64_ne(ab, float64(-1)) != 0 {
		goto G
	}
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto G
	}
	T = o
	U = 398
	goto B
ay:
	cP = m.G24
	if aU == cP {
		dF = m.Env.PyLong_AsDouble(m, o)
		a = m.M
		ab = dF
		goto F
	}
	dG = Fn4852(m, o)
	a = m.M
	ab = dG
	goto F
G:
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aV {
		goto H
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aW
	if aW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	D = base.F64_div(ab, float64(100))
	goto q
at:
	cS = m.G24
	if aj == cS {
		dI = m.Env.PyLong_AsDouble(m, c)
		a = m.M
		ac = dI
		goto C
	}
	dJ = Fn4852(m, c)
	a = m.M
	ac = dJ
	goto C
an:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto I
	}
	cW = m.G17
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, a6, cX)
	a = m.M
	if cY != 0 {
		goto az
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	a8 = a7
aA:
	r = a8
	s = 0
	C = 404
	goto f
I:
	al = Fn4680(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	if al != 0 {
		x = al
		goto ap
	}
	a8 = 0
	goto aA
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aq:
	c2 = m.Env.PyObject_GetAttr(m, x, a9)
	a = m.M
	k = c2
	goto ar
as:
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto J
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	am = m.Env.PyFloat_FromDouble(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	if am == 0 {
		r = k
		s = 0
		C = 404
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c4 = m.G22
	if c3 == c4 {
		goto aB
	}
	bh = 0
	F = k
	bi = -2147483646
	bj = b + 76
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bh
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c6
	c7 = Fn4668(m, F, bj, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c7
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S == 0 {
		goto u
	}
	bk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bk {
		goto u
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bl
	if bl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto L
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	bq = 404
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p != 0 {
		goto aD
	}
	f = 0
	g = bq
	goto b
aB:
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	an = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bd {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bd + 1
aE:
	be = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < be {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = be + 1
aF:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto M
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	bh = R
	F = an
	bi = 3
	bj = b + 72
	goto aC
aD:
	c8 = m.G12
	if p == c8 {
		goto N
	}
	c9 = m.G11
	if p == c9 {
		goto N
	}
	da = m.G5
	if p != da {
		goto aG
	}
N:
	db = m.G12
	bt = base.B2i32(p == db)
aH:
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bu {
		goto O
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	if bt == 0 {
		goto aI
	}
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		t = bw
		goto d
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	t = by
	goto d
aG:
	br = 0
	bs = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if bs < br {
		f = br
		g = bq
		goto b
	}
	bt = bs
	goto aH
aI:
	if base.F64_ge(D, float64(0)) == 0 {
		goto P
	}
	if base.F64_le(D, float64(1)) == 0 {
		goto P
	}
	ap = m.Env.PyFloat_FromDouble(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	if ap != 0 {
		t = ap
		goto d
	}
	f = 0
	g = 407
	goto b
P:
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[85])))
	A = Fn4662(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	aq = 409
	if A == 0 {
		f = 0
		g = aq
		goto b
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[91])))
	G = Fn4714(m, A, df)
	a = m.M
	if G == 0 {
		f = 0
		g = aq
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto Q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	Fn4713(m, G, H, H, H)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		f = H
		g = aq
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bC
	bD = 409
	bE = 0
	if bC != 0 {
		f = bE
		g = bD
		goto b
	}
	b5 = G
	b6 = bE
	b7 = bD
	goto ah
ad:
	dj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+84))
	if -1 < dk {
		goto h
	}
	if -1 < bI {
		goto h
	}
	dl = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if dl&1073741824 == 0 {
		goto h
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if dm&64 == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)+172))
	if ar == 0 {
		goto aJ
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if bJ < 1 {
		d = q
		e = j
		goto a
	}
	bK = bJ
	as = ar + 16
aK:
	dn = *(*int32)(unsafe.Add(a, uint32(as)))
	if dn == u {
		goto i
	}
	bL = bK + -1
	if bL == 0 {
		d = q
		e = j
		goto a
	}
	bK = bL
	as = as + 4
	goto aK
h:
	dp = m.Env.PyErr_GivenExceptionMatches(m, y, u)
	a = m.M
	au = dp
	goto z
aJ:
	at = y
aL:
	if at == 0 {
		goto aM
	}
	bM = *(*int32)(unsafe.Add(a, uint32(at)+128))
	if bM != u {
		at = bM
		goto aL
	}
	goto i
aM:
	do = m.G19
	au = base.B2i32(u == do)
	goto z
ae:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto R
	}
	ds = m.G17
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bO, dt)
	a = m.M
	if du != 0 {
		goto aN
	}
	d = q
	e = 402
	goto a
R:
	bP = Fn4680(m, av)
	a = m.M
	if bP != 0 {
		h = bP
		goto A
	}
	d = q
	e = 402
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
S:
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto T
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	B = 0
	Fn4713(m, J, B, B, B)
	a = m.M
	ax = 402
	bW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bW {
		d = B
		e = ax
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bX
	if bX != 0 {
		d = B
		e = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = B
	e = ax
	goto a
af:
	bT = m.Env.PyObject_Call(m, h, bQ, int32(0))
	a = m.M
	if bT != 0 {
		J = bT
		goto S
	}
	d = h
	e = 402
	goto a
ag:
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, h, bQ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bS != 0 {
		J = bS
		goto S
	}
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz != 0 {
		d = h
		e = aw
		goto a
	}
	dA = m.G1
	dB = m.G18
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	m.Env.PyErr_SetString(m, dC, dA+40250)
	a = m.M
	d = h
	e = aw
	goto a
}
func Fn5249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, c9, b, da, ax, ay, a3, az, db, dc, A, ae, dd, de, df, af int32
	var a4, k, a5, dg, aA, dh, I, a6, di, ag, dj, dk, dl, a7, a8, a9 int32
	var ba, dm, dn, do, aB, dp, aC, J, bb, bc, bd, aD, be, dq, aE, dr int32
	var K, bf, bg, ds, dt, du, bh, l, dv, bi, dw, bj, dx, dy, h, aF int32
	var bk, bl, bm, dz, aG, dA, L, bn, bo, dB, dC, dD, bp, D, dE, dF int32
	var aH, aI, bq, br, bs, bt, N, E, bu, bv, bw, i, bx, by, bz, bA int32
	var bB, bC, bD, dG, aJ, dH, O, bE, bF, dI, dJ, dK, bG, n, dL, bH int32
	var dM, bI, dN, dO, e, bJ, aK, bK, bL, bM, dP, dQ, bN, bO, bP, ah int32
	var dR, bQ, dS, aL, ai, aj, ak, bR, c, al, P, o, p, dT, dU, bS int32
	var dV, aM, bT, aN, bU, bV, aO, aP, bW, bX, dW, dX, dY, bY, bZ, b0 int32
	var j, am, b1, b2, dZ, d0, d1, b3, d2, d3, B, b4, d4, b5, b6, b7 int32
	var b8, b9, d5, aQ, d6, Q, ca, cb, d7, d8, d9, cc, q, ea, eb, aR int32
	var aS, cd, ce, cf, cg, ch, F, R, ci, cj, ck, cl, cm, cn, co, cp int32
	var f, ec, r, cq, G, aT, d, cr, cs, ed, ee, ct, ef, eg, eh, ei int32
	var cu, cv, ej, ek, el, cw, em, en, g, cx, aU, cy, cz, eo, ep, H int32
	var cA, aV, cB, cC, cD, eq, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, u, v, w, x, s, y, cQ, cR, an, ao, ap, aq, ar, cS int32
	var cT, S, T, U, V, W, X, Y, Z, cU, cV, aa, ab, as, cW, cX int32
	var cY, aW, er, cZ, aX, c0, c1, aY, c2, aZ, a0, a1, at, au, av, c3 int32
	var c4, C, c5, z, t, aw, c6, c7, c8, ac, ad int32
	var es int64
	_, _, _ = df, dl, ei
	a2 = 0
	c9 = m.G0
	b = c9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	da = m.G1
	es = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = es
	if l3 == a2 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto c
	}
	if ax == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag + 709
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag + 104795
	dj = m.G13
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, ag+104387, b+16)
	a = m.M
c:
	c8 = m.G1
	Fn5078(m, c8+683, 993, c8+1639)
	a = m.M
	ac = 0
	ad = b
e:
	m.G0 = ad + 80
	return ac
d:
	aw = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if aw == 0 {
		ac = z
		ad = t
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c6 {
		ac = z
		ad = t
		goto e
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c7
	if c7 != 0 {
		ac = z
		ad = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ac = z
	ad = t
	goto e
a:
	c5 = m.G1
	Fn5078(m, c5+683, C, c5+1639)
	a = m.M
	z = 0
	t = b
	goto d
v:
	C = 998
	goto a
w:
	c3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c3 {
		z = at
		t = av
		goto d
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c4
	if c4 != 0 {
		z = at
		t = av
		goto d
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	z = at
	t = av
	goto d
x:
	if a0 == 0 {
		z = aZ
		t = a1
		goto d
	}
	at = aZ
	au = a0
	av = a1
	goto w
y:
	if 1073741823 < aX {
		goto z
	}
	c2 = aX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = c2
	if c2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
z:
	aZ = cZ
	a0 = c0
	a1 = c1
	goto x
A:
	er = *(*int32)(unsafe.Add(a, uint32(aW)))
	cZ = 0
	aX = er
	c0 = cX
	c1 = cY
	aY = aW
	goto y
f:
	cW = m.G1
	Fn5078(m, cW+683, as, cW+1639)
	a = m.M
	if ab == 0 {
		goto ai
	}
	cX = aa
	cY = b
	aW = ab
	goto A
i:
	cU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cU {
		aa = X
		ab = Y
		as = Z
		goto f
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cV
	if cV != 0 {
		aa = X
		ab = Y
		as = Z
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aa = X
	ab = Y
	as = Z
	goto f
g:
	if S == 0 {
		aa = T
		ab = U
		as = V
		goto f
	}
	W = S
	X = T
	Y = U
	Z = V
	goto i
B:
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cS {
		S = an
		T = ao
		U = aq
		V = ar
		goto g
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cT
	if cT != 0 {
		S = an
		T = ao
		U = aq
		V = ar
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	S = an
	T = ao
	U = aq
	V = ar
	goto g
b:
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cQ {
		goto C
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cR
	if cR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if w == 0 {
		S = u
		T = v
		U = x
		V = y
		goto g
	}
	an = u
	ao = v
	ap = w
	aq = x
	ar = y
	goto B
D:
	u = cL
	v = cM
	w = 0
	x = cN
	s = cO
	y = cP
	goto b
E:
	ec = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[93])))
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cq {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cq + 1
aj:
	G = cp
	aT = 16
ak:
	d = *(*int32)(unsafe.Add(a, uint32(r+aT)))
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cr + 1
al:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ed = m.G25
	if cs == ed {
		goto F
	}
	ee = m.G5
	if d == ee {
		goto F
	}
	ct = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ct + 21491
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ef
	eg = m.G13
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, ct+21069, b)
	a = m.M
	u = 0
	v = G
	w = d
	x = f
	s = r
	y = 1006
	goto b
j:
	b9 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[94])))
	aQ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[95])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aQ, d6)
	a = m.M
	if Q == 0 {
		goto am
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ca {
		q = Q
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ca + 1
	q = Q
G:
	ea = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eb = m.G22
	if ea == eb {
		goto an
	}
	ch = b + 76
	F = 0
	R = q
	ci = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	cj = 0
	ck = Fn5063(m, R, ch, ci, cj)
	a = m.M
	if F == cj {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cl {
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cm
	if cm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cn {
		goto H
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = co
	if co != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
H:
	if ck != 0 {
		cp = 0
		f = ck
		goto E
	}
	C = 1004
	goto a
l:
	be = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[94])))
	aE = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[96])))
	dr = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dq, aE, dr)
	a = m.M
	if K == 0 {
		goto ap
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bf {
		l = K
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bf + 1
	l = K
I:
	dv = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[97])))
	dw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if bj == 0 {
		goto aq
	}
	dx = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, l, bi)
	a = m.M
	h = dx
ar:
	if h != 0 {
		goto as
	}
	aF = 0
	an = aF
	ao = aF
	ap = l
	aq = aF
	ar = 1000
	goto B
J:
	bb = k + 4
	bc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 1073741823 < aC {
		goto K
	}
	bd = aC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bd
	if bd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	if bc == J {
		aD = bb
		goto l
	}
	goto j
at:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto au
	}
	dm = m.G17
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, ba, dn)
	a = m.M
	if do == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aB = Fn5081(m, aA)
	a = m.M
	if aB == 0 {
		goto v
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = dp
	J = aB
	goto J
av:
	a9 = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = a9
	aC = a9
	J = I
	goto J
aw:
	if A == 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a7 {
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a8
	if a8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
m:
	a5 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[94])))
	aA = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[96])))
	dh = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dg, aA, dh)
	a = m.M
	if I == 0 {
		goto at
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a6 < 1073741824 {
		goto av
	}
	di = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if di != I {
		goto j
	}
	aD = k + 4
	goto l
t:
	if l2 != 1 {
		goto ah
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a4 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	k = af
	goto m
u:
	az = 0
	db = m.G1
	dc = Fn5203(m, l3, l1+l2<<2, b+72, az, b+68, l2, ax, db+709, az)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dc < az {
		goto aw
	}
	if l2 != 0 {
		k = A
		goto m
	}
	if A != 0 {
		k = A
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae + 709
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae + 104795
	dd = m.G13
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, ae+104387, b+48)
	a = m.M
	goto c
ag:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a3 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	goto u
K:
	if bc != J {
		goto j
	}
	aD = bb
	goto l
ap:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto L
	}
	ds = m.G17
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bg, dt)
	a = m.M
	if du != 0 {
		goto az
	}
	C = 1000
	goto a
L:
	bh = Fn5081(m, aE)
	a = m.M
	if bh != 0 {
		l = bh
		goto I
	}
	C = 1000
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aq:
	dy = m.Env.PyObject_GetAttr(m, l, bi)
	a = m.M
	h = dy
	goto ar
as:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto M
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	bm = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[94])))
	aG = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[96])))
	dA = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dz, aG, dA)
	a = m.M
	if L == 0 {
		goto aA
	}
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		D = L
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bn + 1
	D = L
N:
	dE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dF = m.G22
	if dE == dF {
		goto aB
	}
	N = h
	E = 0
	bu = b + 76
	bv = -2147483647
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	bw = 0
	i = Fn5063(m, N, bu, bv, bw)
	a = m.M
	if E == bw {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto O
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		goto P
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	if bC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
P:
	if i != 0 {
		goto aD
	}
	C = 1000
	goto a
Q:
	b8 = 0
	W = h
	X = b8
	Y = b8
	Z = 1000
	goto i
aA:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto aE
	}
	dB = m.G17
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bo, dC)
	a = m.M
	if dD == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bp = Fn5081(m, aG)
	a = m.M
	if bp == 0 {
		goto Q
	}
	D = bp
	goto N
aB:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bq {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bq + 1
aF:
	br = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < br {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = br + 1
aG:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto R
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	N = aH
	E = aI
	bu = b + 72
	bv = 2
	goto aC
aD:
	bD = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[94])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[96])))
	dH = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dG, aJ, dH)
	a = m.M
	if O == 0 {
		goto aH
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		n = O
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bE + 1
	n = O
S:
	dL = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[98])))
	dM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bI == 0 {
		goto aI
	}
	dN = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, n, bH)
	a = m.M
	e = dN
aJ:
	bJ = 1001
	if e != 0 {
		goto aK
	}
	aK = 0
	u = aK
	v = aK
	w = aK
	x = i
	s = n
	y = bJ
	goto b
T:
	b7 = m.G1
	Fn5078(m, b7+683, 1001, b7+1639)
	a = m.M
	cX = 0
	cY = b
	aW = i
	goto A
aH:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aL
	}
	dI = m.G17
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bF, dJ)
	a = m.M
	if dK == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bG = Fn5081(m, aJ)
	a = m.M
	if bG == 0 {
		goto T
	}
	n = bG
	goto S
aI:
	dO = m.Env.PyObject_GetAttr(m, n, bH)
	a = m.M
	e = dO
	goto aJ
aK:
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bK {
		goto U
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	if bL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dP = m.G37
	if bM == dP {
		goto aM
	}
	dQ = m.G32
	if bM != dQ {
		goto aN
	}
aM:
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if bN <= 1073741823 {
		goto aO
	}
	c = e
	al = 0
	P = 0
o:
	o = 0
	p = al
p:
	if P != 0 {
		goto aP
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dU = m.G37
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dT != dU {
		goto aQ
	}
	if bS <= p {
		goto h
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(dV+p<<2)))
	bT = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bT < 1073741824 {
		bV = bT
		aO = aM
		goto V
	}
	aP = aM
W:
	j = aP
	am = p + 1
aR:
	if o == 0 {
		goto q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b1 {
		goto q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b2
	if b2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+87)))
	if d0&16 == 0 {
		goto X
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	b3 = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if b3 == 0 {
		goto X
	}
	d2 = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, k, j)
	a = m.M
	B = d2
aS:
	b4 = 0
	if B != 0 {
		goto aT
	}
	u = 0
	v = j
	w = b4
	x = i
	s = c
	y = 1002
	goto b
Y:
	if 1073741823 < aL {
		c = ai
		al = aj
		P = ak
		goto o
	}
	bR = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		c = ai
		al = aj
		P = ak
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = ai
	al = aj
	P = ak
	goto o
aN:
	ah = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if ah != 0 {
		goto aU
	}
	W = e
	X = 0
	Y = i
	Z = 1001
	goto i
aO:
	bO = bN + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	bP = 0
	aL = bO
	ai = e
	aj = bP
	ak = bP
	goto Y
aU:
	dR = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dR)+112))
	if bQ == 0 {
		cL = e
		cM = 0
		cN = i
		cO = ah
		cP = 1001
		goto D
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = dS
	ai = ah
	aj = -1
	ak = bQ
	goto Y
h:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto Z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	cp = o
	f = i
	goto E
aP:
	bW = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bW != 0 {
		j = bW
		am = p
		goto aR
	}
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto h
	}
	dW = m.G27
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = Fn5101(m, bX, dX)
	a = m.M
	if dY != 0 {
		goto aV
	}
	bY = 0
	u = bY
	v = o
	w = bY
	x = i
	s = c
	y = bJ
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(aO))) = bV + 1
	aP = aO
	goto W
aQ:
	if bS <= p {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+16+p<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bU {
		aP = aN
		goto W
	}
	bV = bU
	aO = aN
	goto V
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
X:
	d3 = m.Env.PyObject_GetAttr(m, k, j)
	a = m.M
	B = d3
	goto aS
aT:
	d4 = m.Env.PyObject_SetAttr(m, i, j, B)
	a = m.M
	if d4 == -1 {
		u = B
		v = j
		w = b4
		x = i
		s = c
		y = 1002
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b5 {
		o = j
		p = am
		goto p
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b6
	if b6 != 0 {
		o = j
		p = am
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	o = j
	p = am
	goto p
am:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto aa
	}
	d7 = m.G17
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, cb, d8)
	a = m.M
	if d9 != 0 {
		goto aW
	}
	C = 1004
	goto a
aa:
	cc = Fn5081(m, aQ)
	a = m.M
	if cc != 0 {
		q = cc
		goto G
	}
	C = 1004
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
an:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cd {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cd + 1
aX:
	ce = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ce {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ce + 1
aY:
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cf {
		goto ab
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cg
	if cg != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	ch = b + 72
	F = aS
	R = aR
	ci = 2
	goto ao
ac:
	cL = aU
	cM = d
	cN = f
	cO = r
	cP = cx
	goto D
aZ:
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cH {
		goto ad
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cI
	if cI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if cJ <= 1073741823 {
		goto a0
	}
	at = f
	au = d
	av = b
	goto w
F:
	if G == 0 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cu {
		goto r
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cv
	if cv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+87)))
	if ek&16 == 0 {
		goto ae
	}
	el = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if cw == 0 {
		goto ae
	}
	em = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	g = em
a1:
	cx = 1008
	aU = 0
	if g == aU {
		goto ac
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cy {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cy + 1
a2:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cz
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	H = m.Env.PyObject_VectorcallMethod(m, ep, b+72, int32(-2147483647), cz)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cA {
		goto s
	}
	aV = cA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		cC = aV
		goto a3
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto s
	}
	cC = cB
a3:
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cD
	if cD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if H == 0 {
		goto ac
	}
	eq = m.Env.PyObject_SetAttr(m, f, d, H)
	a = m.M
	if eq != -1 {
		goto a4
	}
	u = aU
	v = d
	w = H
	x = f
	s = r
	y = cx
	goto b
ae:
	en = m.Env.PyObject_GetAttr(m, f, d)
	a = m.M
	g = en
	goto a1
a4:
	cE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cE {
		goto af
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cF
	if cF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
af:
	cG = aT + 4
	if cG != 28 {
		G = d
		aT = cG
		goto ak
	}
	goto aZ
a0:
	cK = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cK
	cZ = f
	aX = cK
	c0 = d
	c1 = b
	aY = f
	goto y
ai:
	aZ = 0
	a0 = aa
	a1 = b
	goto x
}
func Fn5771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cQ, b, aT, cR, ag, aU, as, aV, at, aW, cS, cT, au, aX, av, aY int32
	var ah, cU, cV, cW, cX, cY, aZ, aw, ax, a0, cZ, a1, a2, ay, F, G int32
	var c0, c1, c2, c3, a3, c4, a4, z, v, c5, a5, c6, c7, o, az, c8 int32
	var L, c9, da, aA, db, dc, dd, a6, w, de, df, dg, dh, di, aB, a7 int32
	var a8, a9, dj, N, ba, bb, aC, aD, c, bc, bd, dk, dl, be, bf, bg int32
	var ai, dm, bh, d, aE, aj, bi, p, q, A, dn, do, bj, dp, aF, bk int32
	var aG, bl, bm, aH, aI, bn, bo, dq, dr, ds, bp, bq, x, dt, br, du int32
	var dv, dw, bs, aJ, r, bt, dx, bu, dy, aK, bv, bw, bx, dz, dA, dB int32
	var by, bz, bA, dC, aL, ak, bB, y, bC, dD, dE, dF, bD, bE, e, bF int32
	var bG, bH, bI, bJ, dG, dH, s, bK, bL, al, bM, bN, bO, dI, dJ, O int32
	var bP, dK, bQ, bR, f, bS, am, bT, dL, bU, bV, P, dM, dN, bW, bX int32
	var bY, bZ, B, b0, dO, Q, dP, dQ, dR, dS, dT, t, b1, b2, dU, dV int32
	var b3, dW, dX, dY, R, b4, b5, b6, b7, dZ, d0, aM, b8, u, b9, ca int32
	var d1, d2, d3, d4, cb, cc, cd, ce, cf, aN, d5, d6, S, cg, ch, T int32
	var U, V, ci, d7, d8, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, aO int32
	var n, g, h, i, j, k, l, ct, cu, cv, cw, cx, cy, W, X, Y int32
	var Z, aa, ab, ac, ad, cz, aP, aQ, aR, aS, H, I, J, K, cA, cB int32
	var C, D, E, cC, cD, cE, cF, an, cG, cH, ao, cI, cJ, ae, ap, d9 int32
	var ea, eb, aq, cK, cL, ar, cM, cN, cO, af int32
	var ec, cP int64
	_, _, _, _ = cW, dM, d0, eb
	cQ = m.G0
	b = cQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aT = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR
	ec = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ec
	if l3 == 0 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto d
	}
	if ag == 0 {
		goto z
	}
	aU = l1 + l2<<2
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto A
	case 2:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 20883
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 21106
	cU = m.G13
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, ah+104387, b)
	a = m.M
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar == 0 {
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cM {
		goto l
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cN
	if cN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	cO = m.G1
	Fn5516(m, cO+20843, 1431, cO+2659)
	a = m.M
	af = 0
f:
	m.G0 = b + 80
	return af
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq == 0 {
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cK {
		goto e
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cL
	if cL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 20883
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 21106
	d9 = m.G13
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, ap+104387, b+32)
	a = m.M
	goto d
ab:
	ae = F + 2
	goto b
ac:
	ae = F + 3
	goto b
g:
	c4 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[101])))
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a5 == 0 {
		goto ad
	}
	c6 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, v, a4)
	a = m.M
	o = c6
ae:
	if o != 0 {
		goto af
	}
	az = 0
	aa = az
	ab = az
	ac = 1442
	ad = az
h:
	cz = m.G1
	Fn5516(m, cz+20843, ac, cz+2659)
	a = m.M
	aP = aa
	aQ = ab
	aR = 0
	aS = ad
ag:
	if aS == 0 {
		C = aP
		D = aQ
		E = aR
		goto m
	}
	H = aP
	I = aQ
	J = aR
	K = aS
n:
	cA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cA {
		C = H
		D = I
		E = J
		goto m
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cB
	if cB != 0 {
		C = H
		D = I
		E = J
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	C = H
	D = I
	E = J
m:
	if D == 0 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	if C == 0 {
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cE {
		goto p
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cF
	if cF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if an == 0 {
		goto q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cG {
		goto q
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cH
	if cH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ao == 0 {
		af = E
		goto f
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cI {
		af = E
		goto f
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cJ
	if cJ != 0 {
		af = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	af = E
	goto f
B:
	aZ = (2 - l2) & 3
	if aZ == 0 {
		ay = l2
		goto ah
	}
	aw = l2
	ax = b + 72 + l2<<2
	a0 = aZ
ai:
	cZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cZ == 0 {
		ae = aw
		goto b
	}
	a1 = aw + 1
	a2 = a0 + -1
	if a2 != 0 {
		aw = a1
		ax = ax + 4
		a0 = a2
		goto ai
	}
	ay = a1
ah:
	if uint32(l2+1) < 3 {
		goto g
	}
	F = ay
	G = b + 72 + ay<<2
aj:
	c0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if c0 == 0 {
		ae = F
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if c1 != 0 {
		goto ak
	}
	ae = F + 1
	goto b
Y:
	cX = m.G1
	cY = Fn5653(m, l3, aU, b+56, b+72, l2, ag, cX+20883)
	a = m.M
	if cY < 0 {
		goto d
	}
	goto B
z:
	if l2 != 2 {
		goto aa
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aX {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aX + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aY {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aY + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	goto g
A:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aW + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	cS = m.G1
	cT = Fn5653(m, l3, aU, b+56, b+72, l2, ag, cS+20883)
	a = m.M
	if cT < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto B
Z:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aV {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aV + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	goto A
ak:
	c2 = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if c2 == 0 {
		goto ab
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if c3 == 0 {
		goto ac
	}
	a3 = F + 4
	if a3 != 2 {
		F = a3
		G = G + 16
		goto aj
	}
	goto g
ad:
	c7 = m.Env.PyObject_GetAttr(m, v, a4)
	a = m.M
	o = c7
	goto ae
af:
	c8 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[102])))
	c9 = m.G5
	if L != c9 {
		goto ap
	}
	da = m.G5
	if o != da {
		goto i
	}
	N = 1
j:
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if N != 0 {
		goto aq
	}
	aC = 0
	T = aC
	U = aC
	V = aC
r:
	ci = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ci {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ci + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	cj = m.Env.PyObject_VectorcallMethod(m, d8, b+56, int32(-2147483646), int32(0))
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ck {
		goto D
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cl
	if cl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	if cj == 0 {
		goto as
	}
	aP = T
	aQ = U
	aR = cj
	aS = V
	goto ag
c:
	aa = W
	ab = X
	ac = Y
	ad = Z
	goto h
a:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		goto E
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	if g == 0 {
		goto s
	}
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cv {
		goto s
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cw
	if cw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if l == 0 {
		W = h
		X = i
		Y = j
		Z = k
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cx {
		W = h
		X = i
		Y = j
		Z = k
		goto c
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cy
	if cy != 0 {
		W = h
		X = i
		Y = j
		Z = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	W = h
	X = i
	Y = j
	Z = k
	goto c
F:
	aO = 0
	n = cp
	g = aO
	h = aO
	i = cq
	j = cr
	k = cs
	l = aO
	goto a
G:
	cp = cm
	cq = 0
	cr = cn
	cs = co
	goto F
at:
	dj = m.Env.PyUnicode_Equal(m, o, L)
	a = m.M
	N = base.B2i32(dj != 0)
	goto j
i:
	a6 = 1442
	w = m.Env.PyObject_RichCompare(m, o, L, int32(2))
	a = m.M
	if w != 0 {
		goto au
	}
	cm = o
	cn = a6
	co = 0
	goto G
ap:
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	db = m.G23
	if aA == db {
		goto i
	}
	dc = m.G24
	if aA != dc {
		goto av
	}
	if o != L {
		goto i
	}
	N = 1
	goto j
av:
	dd = m.G25
	if aA != dd {
		goto i
	}
	if o != L {
		goto at
	}
	N = 1
	goto j
au:
	de = m.G12
	if w == de {
		goto H
	}
	df = m.G11
	if w == df {
		goto H
	}
	dg = m.G5
	if w != dg {
		goto aw
	}
H:
	dh = m.G12
	aB = base.B2i32(w == dh)
ax:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto I
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	a9 = 0
	if a9 <= aB {
		N = aB
		goto j
	}
	cp = o
	cq = a9
	cr = a6
	cs = 0
	goto F
aw:
	di = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	aB = di
	goto ax
aq:
	aD = 0
	c = m.Env.PyList_New(m, aD)
	a = m.M
	if c == 0 {
		bc = 0
		aa = bc
		ab = aD
		ac = 1443
		ad = bc
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dk = m.G37
	if bd == dk {
		goto ay
	}
	dl = m.G32
	if bd != dl {
		goto az
	}
ay:
	be = 0
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		d = z
		aE = be
		aj = be
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bf + 1
	bg = 0
	d = z
	aE = bg
	aj = bg
J:
	bi = 0
	p = bi
	q = bi
	A = aE
aA:
	if aj != 0 {
		goto aB
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	do = m.G37
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dn != do {
		goto aC
	}
	if bj <= A {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(dp+A<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bk < 1073741824 {
		bm = bk
		aH = aF
		goto K
	}
	aI = aF
L:
	e = aI
	bF = A + 1
aD:
	if q == 0 {
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto t
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bI + 1
aE:
	bJ = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	s = m.Env.PyObject_VectorcallMethod(m, dH, b+56, int32(-2147483646), int32(0))
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto M
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	al = 0
	if s != 0 {
		goto aF
	}
	n = d
	g = 0
	h = p
	i = e
	j = 1445
	k = c
	l = al
	goto a
az:
	ai = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if ai == 0 {
		aa = 0
		ab = aD
		ac = 1444
		ad = c
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dm)+112))
	if bh != 0 {
		d = ai
		aE = -1
		aj = bh
		goto J
	}
	cm = ai
	cn = 1444
	co = c
	goto G
u:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		T = S
		U = e
		V = c
		goto r
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		T = S
		U = e
		V = c
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	T = S
	U = e
	V = c
	goto r
aG:
	n = d
	g = aN
	h = f
	i = e
	j = 1460
	k = c
	l = 0
	goto a
aH:
	dz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dA = m.G37
	if dz != dA {
		goto N
	}
	dB = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, r)
	a = m.M
	if dB == 0 {
		goto N
	}
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if by <= 1073741823 {
		goto aI
	}
	y = r
v:
	bC = 0
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[104])))
	dF = m.Env.PyDict_SetItem(m, x, dE, y)
	a = m.M
	if bC <= dF {
		goto aJ
	}
	n = x
	g = y
	h = p
	i = q
	j = aK
	k = c
	l = bC
	goto a
O:
	n = bv
	g = bw
	h = p
	i = q
	j = bx
	k = c
	l = 0
	goto a
k:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto P
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x != 0 {
		goto aK
	}
	aa = p
	ab = q
	ac = 1463
	ad = c
	goto h
aB:
	bn = m.T0[aj].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bn != 0 {
		e = bn
		bF = A
		goto aD
	}
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto k
	}
	dq = m.G27
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = Fn5540(m, bo, dr)
	a = m.M
	if ds != 0 {
		goto aL
	}
	bv = d
	bw = 0
	bx = 1444
	goto O
K:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bm + 1
	aI = aH
	goto L
aC:
	if bj <= A {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16+A<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bl {
		aI = aG
		goto L
	}
	bm = bl
	aH = aG
	goto K
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aK:
	dt = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < br {
		goto aM
	}
	du = m.G10
	*(*int32)(unsafe.Add(a, uint32(du))) = br + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[106])))
	bs = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bs
	aJ = 0
	r = m.Env.PyObject_VectorcallMethod(m, dw, b+56, int32(-2147483646), aJ)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
		goto Q
	}
	dx = m.G10
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = bu
	if bu != 0 {
		goto Q
	}
	dy = m.G10
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
Q:
	aK = 1463
	if r != 0 {
		goto aH
	}
	bv = x
	bw = aJ
	bx = aK
	goto O
R:
	if 1073741823 < aL {
		y = ak
		goto v
	}
	bB = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bB
	if bB != 0 {
		y = ak
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	y = ak
	goto v
N:
	bA = m.Env.PySequence_List(m, r)
	a = m.M
	if bA != 0 {
		goto aN
	}
	n = x
	g = aJ
	h = p
	i = q
	j = aK
	k = c
	l = r
	goto a
aI:
	bz = by + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	aL = bz
	ak = r
	goto R
aN:
	dC = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = dC
	ak = bA
	goto R
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if !(bD <= 1073741823) {
		H = p
		I = q
		J = x
		K = c
		goto n
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bE
	if bE != 0 {
		H = p
		I = q
		J = x
		K = c
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	H = p
	I = q
	J = x
	K = c
	goto n
aF:
	if p == 0 {
		goto w
	}
	bM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bM {
		goto w
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bN
	if bN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	bO = m.G5
	if s == bO {
		S = bO
		goto u
	}
	dI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+87)))
	if dJ&2 == 0 {
		goto aO
	}
	f = s
x:
	bS = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[107])))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[108])))
	if bT < 1 {
		goto S
	}
	dL = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if dL != 16 {
		goto S
	}
	bU = m.G1
	bV = bT + -1
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[108]))) = bV
	P = *(*int32)(unsafe.Add(a, uint32(bU+838996+bV<<2)+uint32(_consts[109])))
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = cP
	*(*int64)(unsafe.Add(a, uint32(P))) = cP
	dM = m.Env.PyObject_Init(m, P, am)
	a = m.M
	m.Env.PyObject_GC_Track(m, P)
	a = m.M
	B = P
aP:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = f
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b0 + 1
aQ:
	dO = m.G2
	Q = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[110])))
	dQ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[111])))
	dR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[112])))
	dS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[113])))
	dT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[114])))
	t = Fn5656(m, dP, dO+2976, dQ, B, dR, dS, dT)
	a = m.M
	if t == 0 {
		R = B
		goto y
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(t)+60)))
	dV = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+60)) = uint8(dV)
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b3
	if dU == b3 {
		goto aR
	}
	dW = m.G1
	dX = m.G26
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	m.Env.PyErr_SetString(m, dY, dW+43162)
	a = m.M
	n = d
	g = t
	h = f
	i = e
	j = 1451
	k = c
	l = al
	goto a
aO:
	O = m.Env.PyList_New(m, int32(1))
	a = m.M
	if O == 0 {
		n = d
		g = 0
		h = s
		i = e
		j = 1450
		k = c
		l = al
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bP {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bP + 1
aS:
	dK = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(dK))) = s
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bQ {
		f = O
		goto x
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bR
	if bR != 0 {
		f = O
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = O
	goto x
aR:
	dZ = m.G5
	d0 = Fn5534(m, t, dZ, b+56)
	a = m.M
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+60)) = uint8(aM)
	b8 = 1451
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == aM {
		n = d
		g = t
		h = f
		i = e
		j = b8
		k = c
		l = aM
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	d1 = m.G12
	if u == d1 {
		goto V
	}
	d2 = m.G11
	if u == d2 {
		goto V
	}
	d3 = m.G5
	if u != d3 {
		goto aT
	}
V:
	d4 = m.G12
	cd = base.B2i32(u == d4)
aU:
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto W
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	if cd == 0 {
		S = f
		goto u
	}
	aN = 0
	d5 = m.Env.PyObject_Size(m, e)
	a = m.M
	switch d5 + 1 {
	case 0:
		n = d
		g = aN
		h = f
		i = e
		j = 1453
		k = c
		l = aN
		goto a
	default:
		S = f
		goto u
	case 2:
		goto aV
	}
y:
	b4 = 1451
	b5 = m.G1
	Fn5516(m, b5+26733, b4, b5+2659)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b6 {
		goto X
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	n = d
	g = 0
	h = f
	i = e
	j = b4
	k = c
	l = al
	goto a
S:
	dN = *(*int32)(unsafe.Add(a, uint32(am)+152))
	bW = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, am, 0)
	a = m.M
	if bW != 0 {
		B = bW
		goto aP
	}
	bX = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < bY {
		R = bX
		goto y
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY + 1
	R = bZ
	goto y
aT:
	cb = 0
	cc = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cb <= cc {
		cd = cc
		goto aU
	}
	n = d
	g = cb
	h = f
	i = e
	j = b8
	k = c
	l = u
	goto a
aV:
	d6 = m.Env.PyList_Extend(m, c, f)
	a = m.M
	if d6 != -1 {
		p = f
		q = e
		A = bF
		goto aA
	}
	goto aG
as:
	W = T
	X = U
	Y = 1465
	Z = V
	goto c
}
func Fn5798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cR, b, aY, cS, aj, aZ, aA, a0, aB, a1, cT, cU, aC, a2, aD, a3 int32
	var ak, cV, cW, cX, cY, cZ, a4, aE, aF, a5, c0, a6, a7, aG, u, v int32
	var c1, c2, c3, c4, a8, j, c, a9, d, ba, c5, c6, bb, c7, c8, c9 int32
	var g, aH, aI, bc, bd, da, db, be, bf, bg, al, dc, bh, dd, aJ, am int32
	var an, ao, bi, ap, e, E, n, h, de, df, bj, dg, aK, bk, aL, bl int32
	var aM, bm, aN, bn, bo, dh, di, dj, bp, bq, br, bs, dk, bt, dl, bu int32
	var dm, dn, i, bv, F, do, G, dp, dq, aO, dr, ds, dt, o, du, dv int32
	var dw, dx, dy, aP, bw, bx, by, bz, dz, H, bA, bB, bC, bD, bE, bF int32
	var I, bG, dA, dB, J, bH, bI, bJ, bK, aQ, dC, dD, w, bL, bM, bN int32
	var bO, dE, bP, bQ, bR, bS, dF, dG, bT, bU, bV, f, aq, bW, bX, bY int32
	var dH, dI, k, bZ, b0, b1, ar, dJ, dK, dL, dM, b2, b3, b4, b5, b6 int32
	var b7, dN, dO, b8, dP, dQ, dR, x, as, b9, dS, dT, p, ca, dU, dV int32
	var aR, cb, cc, cd, ce, l, cf, cg, ch, ci, cj, dW, aS, dX, dY, ck int32
	var cl, cm, aT, aU, aV, cn, co, cp, cq, K, L, N, O, P, Q, aW int32
	var cr, cs, y, z, A, B, C, aX, R, q, S, T, U, D, V, W int32
	var ct, cu, cv, cw, X, Y, Z, aa, ab, ac, cx, cy, r, s, at, au int32
	var t, cz, cA, cB, cC, cD, cE, ad, ae, cF, af, ag, cG, cH, av, cI int32
	var cJ, aw, cK, cL, ah, ax, dZ, d0, d1, ay, cM, cN, az, cO, cP, cQ int32
	var ai int32
	var d2 int64
	_, _ = cX, d1
	cR = m.G0
	b = cR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aY = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cS
	d2 = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d2
	if l3 == 0 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto c
	}
	if aj == 0 {
		goto z
	}
	aZ = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto A
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 62485
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 21106
	cV = m.G13
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, ak+104387, b)
	a = m.M
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 0 {
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cO {
		goto l
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cP
	if cP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
l:
	cQ = m.G1
	Fn5516(m, cQ+62445, 1948, cQ+2659)
	a = m.M
	ai = 0
e:
	m.G0 = b + 80
	return ai
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ay == 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cM {
		goto d
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cN
	if cN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 62485
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 21106
	dZ = m.G13
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, ax+104387, b+32)
	a = m.M
	goto c
ad:
	ah = u + 2
	goto a
ae:
	ah = u + 3
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a9 = 0
	d = m.Env.PyList_New(m, a9)
	a = m.M
	if d != 0 {
		goto af
	}
	ad = 0
	ae = 1957
g:
	cF = m.G1
	Fn5516(m, cF+62445, ae, cF+2659)
	a = m.M
	af = a9
	ag = ad
ag:
	if ag == 0 {
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cG {
		goto m
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cH
	if cH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if av == 0 {
		goto n
	}
	cI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cI {
		goto n
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cJ
	if cJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw == 0 {
		ai = af
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cK {
		ai = af
		goto e
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cL
	if cL != 0 {
		ai = af
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ai = af
	goto e
B:
	a4 = (2 - l2) & 3
	if a4 == 0 {
		aG = l2
		goto ah
	}
	aE = l2
	aF = b + 56 + l2<<2
	a5 = a4
ai:
	c0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if c0 == 0 {
		ah = aE
		goto a
	}
	a6 = aE + 1
	a7 = a5 + -1
	if a7 != 0 {
		aE = a6
		aF = aF + 4
		a5 = a7
		goto ai
	}
	aG = a6
ah:
	if uint32(l2+1) < 3 {
		goto f
	}
	u = aG
	v = b + 56 + aG<<2
aj:
	c1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if c1 == 0 {
		ah = u
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if c2 != 0 {
		goto ak
	}
	ah = u + 1
	goto a
aa:
	cY = m.G1
	cZ = Fn5653(m, l3, aZ, b+64, b+56, l2, aj, cY+62485)
	a = m.M
	if cZ < 0 {
		goto c
	}
	goto B
z:
	if l2 != 2 {
		goto ac
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a2 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a3 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	goto f
A:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a1 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a1 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	cT = m.G1
	cU = Fn5653(m, l3, aZ, b+64, b+56, l2, aj, cT+62485)
	a = m.M
	if cU < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto B
ab:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a0 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	goto A
ak:
	c3 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if c3 == 0 {
		goto ad
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if c4 == 0 {
		goto ae
	}
	a8 = u + 4
	if a8 != 2 {
		u = a8
		v = v + 16
		goto aj
	}
	goto f
af:
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c5 = m.G10
	c6 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[117])))
	if ba == c5 {
		goto ap
	}
	c7 = m.G38
	if ba != c7 {
		goto aq
	}
ap:
	c8 = Fn5674(m, j, bb)
	a = m.M
	g = c8
ar:
	aH = 1959
	aI = 0
	if g != 0 {
		goto as
	}
	bc = 0
	y = bc
	z = aI
	A = bc
	B = d
	C = aH
b:
	aX = 0
	R = aX
	q = y
	S = aX
	T = z
	U = A
	D = B
	V = C
	W = aX
o:
	ct = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ct {
		goto C
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cu
	if cu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	if q == 0 {
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cv {
		goto p
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cw
	if cw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if U == 0 {
		r = R
		s = S
		at = T
		au = V
		t = W
		goto q
	}
	X = R
	Y = S
	Z = T
	aa = U
	ab = V
	ac = W
D:
	cx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cx {
		r = X
		s = Y
		at = Z
		au = ab
		t = ac
		goto q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cy
	if cy != 0 {
		r = X
		s = Y
		at = Z
		au = ab
		t = ac
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	r = X
	s = Y
	at = Z
	au = ab
	t = ac
q:
	if t == 0 {
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cz {
		goto r
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cA
	if cA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if s == 0 {
		goto s
	}
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cB {
		goto s
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	if cC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if r == 0 {
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cD {
		goto t
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cE
	if cE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	ad = at
	ae = au
	goto g
aq:
	c9 = m.Env.PyObject_GetItem(m, j, bb)
	a = m.M
	g = c9
	goto ar
as:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	da = m.G37
	if bd == da {
		goto at
	}
	db = m.G32
	if bd != db {
		goto au
	}
at:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if be <= 1073741823 {
		goto av
	}
	ap = 0
	e = g
	E = 0
u:
	n = ap
	h = 0
v:
	if E != 0 {
		goto aw
	}
	de = *(*int32)(unsafe.Add(a, uint32(e)+4))
	df = m.G37
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if de != df {
		goto ax
	}
	if bj <= n {
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(dg+n<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bk < 1073741824 {
		aM = aK
		bm = bk
		goto E
	}
	aN = aK
F:
	f = aN
	aq = n + 1
ay:
	if h == 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, dI, b+64, int32(-2147483646), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto G
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	b1 = 1960
	ar = 0
	if k == ar {
		cm = b1
		goto H
	}
	dJ = m.G12
	if k == dJ {
		goto I
	}
	dK = m.G11
	if k == dK {
		goto I
	}
	dL = m.G5
	if k != dL {
		goto aA
	}
I:
	dM = m.G12
	b4 = base.B2i32(k == dM)
aB:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto J
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if b4 == 0 {
		n = aq
		h = f
		goto v
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dN = m.G10
	dO = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[119])))
	if b7 == dN {
		goto aC
	}
	dP = m.G38
	if b7 != dP {
		goto aD
	}
aC:
	dQ = Fn5674(m, f, b8)
	a = m.M
	x = dQ
aE:
	as = 1958
	if x == 0 {
		cm = as
		goto H
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b9 + 1
aF:
	dS = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dT = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[120])))
	if p == 0 {
		cn = ar
		co = x
		cp = c
		cq = as
		goto K
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ca {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ca + 1
aG:
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[121])))
	aR = m.Env.PyObject_VectorcallMethod(m, dV, b+64, int32(-2147483646), p)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto L
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cd {
		goto M
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ce
	if ce != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	if aR == 0 {
		aT = ar
		aU = x
		aV = as
		goto x
	}
	l = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if l != 0 {
		goto aH
	}
	cf = x
	cg = as
	ch = aR
aI:
	ci = 0
	K = f
	L = ci
	N = cf
	O = ci
	P = cg
	Q = ch
N:
	aW = 0
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cr {
		R = L
		q = N
		S = O
		T = aW
		U = e
		D = d
		V = P
		W = Q
		goto o
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cs
	if cs != 0 {
		R = L
		q = N
		S = O
		T = aW
		U = e
		D = d
		V = P
		W = Q
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	R = L
	q = N
	S = O
	T = aW
	U = e
	D = d
	V = P
	W = Q
	goto o
O:
	if 1073741823 < aJ {
		ap = am
		e = an
		E = ao
		goto u
	}
	bi = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		ap = am
		e = an
		E = ao
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ap = am
	e = an
	E = ao
	goto u
au:
	al = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if al != 0 {
		goto aJ
	}
	y = g
	z = aI
	A = 0
	B = d
	C = aH
	goto b
av:
	bf = be + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	bg = 0
	aJ = bf
	am = bg
	an = g
	ao = bg
	goto O
aJ:
	dc = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dc)+112))
	if bh == 0 {
		y = g
		z = aI
		A = al
		B = d
		C = aH
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = dd
	am = -1
	an = al
	ao = bh
	goto O
K:
	K = f
	L = cn
	N = co
	O = cp
	P = cq
	Q = 0
	goto N
x:
	cn = aT
	co = aU
	cp = 0
	cq = aV
	goto K
H:
	aT = ar
	aU = 0
	aV = cm
	goto x
P:
	aT = l
	aU = 0
	aV = 1957
	goto x
aK:
	do = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[122])))
	dp = m.G5
	if G != dp {
		goto aL
	}
	dq = m.G5
	if i != dq {
		goto i
	}
	H = 1
j:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto Q
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	if H == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
aM:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bD + 1
aN:
	bE = 0
	bF = 1963
	I = m.Env.PyList_New(m, bE)
	a = m.M
	if I != 0 {
		goto aO
	}
	X = bE
	Y = 0
	Z = d
	aa = c
	ab = bF
	ac = j
	goto D
aP:
	bv = 1959
	F = 0
	if h != 0 {
		K = h
		L = F
		N = F
		O = F
		P = bv
		Q = F
		goto N
	}
	y = F
	z = 0
	A = e
	B = d
	C = bv
	goto b
h:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto R
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	if h == 0 {
		goto y
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	dk = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[123])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bu == 0 {
		goto aQ
	}
	dm = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	i = dm
aR:
	if i != 0 {
		goto aK
	}
	ad = d
	ae = 1962
	goto g
aw:
	bn = m.T0[E].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bn != 0 {
		f = bn
		aq = n
		goto ay
	}
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto h
	}
	dh = m.G27
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = Fn5540(m, bo, di)
	a = m.M
	if dj == 0 {
		goto aP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
E:
	*(*int32)(unsafe.Add(a, uint32(aM))) = bm + 1
	aN = aM
	goto F
ax:
	if bj <= n {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e+16+n<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bl {
		aN = aL
		goto F
	}
	aM = aL
	bm = bl
	goto E
aQ:
	dn = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	i = dn
	goto aR
aS:
	dz = m.Env.PyUnicode_Equal(m, i, G)
	a = m.M
	H = base.B2i32(dz != 0)
	goto j
i:
	o = m.Env.PyObject_RichCompare(m, i, G, int32(2))
	a = m.M
	if o != 0 {
		goto aT
	}
	bz = 0
aU:
	y = bz
	z = d
	A = 0
	B = i
	C = 1962
	goto b
aL:
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dr = m.G23
	if aO == dr {
		goto i
	}
	ds = m.G24
	if aO != ds {
		goto aV
	}
	if i != G {
		goto i
	}
	H = 1
	goto j
aV:
	dt = m.G25
	if aO != dt {
		goto i
	}
	if i != G {
		goto aS
	}
	H = 1
	goto j
aT:
	du = m.G12
	if o == du {
		goto S
	}
	dv = m.G11
	if o == dv {
		goto S
	}
	dw = m.G5
	if o != dw {
		goto aW
	}
S:
	dx = m.G12
	aP = base.B2i32(o == dx)
aX:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bw {
		goto T
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bx
	if bx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	by = 0
	if by <= aP {
		H = aP
		goto j
	}
	bz = by
	goto aU
aW:
	dy = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aP = dy
	goto aX
k:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bT = m.Env.PyObject_VectorcallMethod(m, dG, b+64, int32(-2147483646), int32(0))
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if bT == 0 {
		goto aZ
	}
	af = bT
	ag = d
	goto ag
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	bG = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	J = m.Env.PyObject_VectorcallMethod(m, dB, b+64, int32(-2147483645), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto V
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bJ {
		goto W
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bK
	if bK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	if J == 0 {
		aQ = 0
		X = aQ
		Y = aQ
		Z = d
		aa = c
		ab = bF
		ac = aQ
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = m.Env.PyObject_VectorcallMethod(m, dD, b+64, int32(-2147483646), int32(0))
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto X
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		goto Y
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bO
	if bO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	if w == 0 {
		ad = d
		ae = 1963
		goto g
	}
	dE = m.Env.PyList_Extend(m, d, w)
	a = m.M
	if dE == -1 {
		bP = 0
		y = bP
		z = d
		A = bP
		B = w
		C = 1963
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto k
aZ:
	ad = d
	ae = 1964
	goto g
aH:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = x
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cj + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = f
	dW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dW <= aS {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aS + 1
	dX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dX+aS<<2))) = l
	n = aq
	h = f
	goto v
aA:
	b2 = 0
	b3 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if b3 < b2 {
		cf = k
		cg = b1
		ch = b2
		goto aI
	}
	b4 = b3
	goto aB
aD:
	dR = m.Env.PyObject_GetItem(m, f, b8)
	a = m.M
	x = dR
	goto aE
a1:
	dY = m.Env.PyList_Append(m, d, l)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cl
	if cl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	if dY == 0 {
		n = aq
		h = f
		goto v
	}
	goto P
	goto P
}
func Fn6573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, c4, b, a0, al, a1, ax, a2, ay, a3, az, a4, c5, c6, aA, a5 int32
	var aB, a6, aC, a7, am, c7, c8, c9, da, db, a8, a9, aD, aE, dc, aF int32
	var aG, H, I, dd, de, df, dg, ba, bb, an, aH, aI, bc, dh, bd, be int32
	var L, di, dj, bf, bg, bh, bi, bj, h, bk, bl, f, aJ, aK, bm, bn int32
	var dk, dl, dm, bo, dn, do, dp, bp, dq, dr, ds, N, bq, dt, du, dv int32
	var dw, w, O, j, br, bs, dx, dy, dz, bt, bu, dA, dB, dC, bv, P int32
	var dD, dE, dF, dG, c, Q, bw, dH, aL, dI, R, bx, by, dJ, dK, dL int32
	var bz, k, dM, bA, dN, bB, dO, dP, d, ao, bC, bD, i, aM, dQ, dR int32
	var dS, dT, dU, bE, dV, bF, dW, dX, bG, aN, bH, dY, bI, e, bJ, bK int32
	var g, bL, bM, bN, aO, dZ, d0, d1, d2, d3, bO, d4, bP, d5, d6, bQ int32
	var bR, d7, bS, bT, bU, d8, d9, ea, bV, l, bW, bX, n, bY, z, bZ int32
	var eb, ec, ed, ee, b0, b1, ef, eg, aP, aQ, b2, b3, b4, b5, x, A int32
	var b6, b7, eh, B, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, S, T, U, cs, ct, cu, cv, cw int32
	var aR, aS, aT, ap, aU, aV, aW, aX, cx, cy, aY, o, p, q, r, s int32
	var t, u, cz, cA, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var cB, cC, C, D, E, F, G, cD, cE, cF, cG, cH, cI, J, K, cJ int32
	var ah, ai, cK, cL, cM, cN, y, v, cO, cP, aq, cQ, cR, ar, cS, cT int32
	var as, cU, cV, aj, at, ei, ej, ek, au, cW, cX, av, cY, cZ, aw, c0 int32
	var c1, c2, ak int32
	var el, em, c3 int64
	_, _, _ = c9, di, ek
	aZ = 0
	c4 = m.G0
	b = c4 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a0 = m.G1
	el = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = el
	em = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = em
	if l3 == aZ {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto f
	}
	if al == 0 {
		goto y
	}
	a1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 21106
	c7 = m.G13
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, am+104387, b)
	a = m.M
g:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto m
	}
	cY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cY {
		goto m
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cZ
	if cZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		goto n
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c0 {
		goto n
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c1
	if c1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	c2 = m.G1
	Fn6406(m, c2+91736, 1768, c2+1553)
	a = m.M
	ak = 0
h:
	m.G0 = b + 96
	return ak
f:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cW {
		goto g
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cX
	if cX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 21106
	ei = m.G13
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, at+104387, b+32)
	a = m.M
	goto f
ad:
	aj = I + 2
	goto b
ae:
	aj = I + 3
	goto b
af:
	aj = l2 + aE
	goto b
i:
	bb = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[129])))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[130])))
	if bc < 1 {
		goto B
	}
	dh = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if dh != 16 {
		goto B
	}
	bd = m.G1
	be = bc + -1
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[130]))) = be
	L = *(*int32)(unsafe.Add(a, uint32(bd+849780+be<<2)+uint32(_consts[131])))
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = c3
	*(*int64)(unsafe.Add(a, uint32(L))) = c3
	di = m.Env.PyObject_Init(m, L, an)
	a = m.M
	m.Env.PyObject_GC_Track(m, L)
	a = m.M
	h = L
ag:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aI
	bk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bk {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bk + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aH
	bl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bl {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bl + 1
ai:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto aj
	}
	aJ = h
	aK = 1770
C:
	bm = m.G1
	Fn6406(m, bm+91736, aK, bm+1553)
	a = m.M
	y = aJ
	v = 0
c:
	cO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cO {
		goto D
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cP
	if cP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq == 0 {
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cQ {
		goto o
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cR
	if cR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
o:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ar == 0 {
		goto p
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cS {
		goto p
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cT
	if cT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
p:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		ak = v
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cU {
		ak = v
		goto h
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cV
	if cV != 0 {
		ak = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	ak = v
	goto h
E:
	a8 = 3
	a9 = l2 & a8
	if a9 == a8 {
		aG = l2
		goto ak
	}
	aD = b + 64 + l2<<2
	aE = 0
al:
	dc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dc == 0 {
		goto af
	}
	aF = aE + 1
	if a9^aF != 3 {
		aD = aD + 4
		aE = aF
		goto al
	}
	aG = l2 + aF
ak:
	if uint32(l2) < 3 {
		goto i
	}
	H = b + 64 + aG<<2
	I = aG
am:
	dd = *(*int32)(unsafe.Add(a, uint32(H)))
	if dd == 0 {
		aj = I
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if de != 0 {
		goto an
	}
	aj = I + 1
	goto b
aa:
	da = m.G1
	db = Fn6510(m, l3, a1, b+80, b+64, l2, al, da+91764)
	a = m.M
	if db < 0 {
		goto f
	}
	goto E
y:
	if l2 != 3 {
		goto ac
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a5 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a5 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a6 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a6 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a7 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a7 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	goto i
z:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a4 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a4 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	c5 = m.G1
	c6 = Fn6510(m, l3, a1, b+80, b+64, l2, al, c5+91764)
	a = m.M
	if c6 < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto E
A:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a3 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a3 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	goto z
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a2 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a2 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	goto A
an:
	df = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if df == 0 {
		goto ad
	}
	dg = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if dg == 0 {
		goto ae
	}
	ba = I + 4
	if ba != 3 {
		H = H + 16
		I = ba
		goto am
	}
	goto i
aj:
	bn = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[132])))
	dl = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[133])))
	dm = m.Env.PyDict_SetItem(m, f, dk, dl)
	a = m.M
	if dm < 0 {
		goto j
	}
	bo = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[134])))
	do = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[135])))
	dp = m.Env.PyDict_SetItem(m, f, dn, do)
	a = m.M
	if dp < 0 {
		goto j
	}
	bp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[136])))
	dr = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[137])))
	ds = m.Env.PyDict_SetItem(m, f, dq, dr)
	a = m.M
	if ds < 0 {
		goto j
	}
	N = m.G1
	bq = 0
	dt = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[138])))
	du = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[139])))
	dv = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[140])))
	dw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[141])))
	w = Fn6396(m, N+739420, bq, dt, h, du, dv, dw)
	a = m.M
	if w == bq {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = f
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = O + 1
	if O == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto au
	}
	J = 0
	K = 1780
d:
	cJ = m.G1
	Fn6406(m, cJ+91736, K, cJ+1553)
	a = m.M
	ah = 0
	ai = J
av:
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cK {
		goto F
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cL
	if cL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	if ai == 0 {
		y = h
		v = ah
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		y = h
		v = ah
		goto c
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		y = h
		v = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	y = h
	v = ah
	goto c
B:
	dj = *(*int32)(unsafe.Add(a, uint32(an)+152))
	bf = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, an, 0)
	a = m.M
	if bf != 0 {
		h = bf
		goto ag
	}
	bg = 1768
	bh = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bi {
		aJ = bh
		aK = bg
		goto C
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = bi + 1
	aJ = bj
	aK = bg
	goto C
k:
	if G == 0 {
		goto r
	}
	cD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cD {
		goto r
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cE
	if cE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	if E == 0 {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cF {
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cG
	if cG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	if D == 0 {
		J = C
		K = F
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cH {
		J = C
		K = F
		goto d
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cI
	if cI != 0 {
		J = C
		K = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	J = C
	K = F
	goto d
t:
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		C = ab
		D = ac
		E = ad
		F = ae
		G = ag
		goto k
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	if cC != 0 {
		C = ab
		D = ac
		E = ad
		F = ae
		G = ag
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	C = ab
	D = ac
	E = ad
	F = ae
	G = ag
	goto k
l:
	if Z == 0 {
		C = V
		D = W
		E = X
		F = Y
		G = aa
		goto k
	}
	ab = V
	ac = W
	ad = X
	ae = Y
	af = Z
	ag = aa
	goto t
a:
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cz {
		V = p
		W = q
		X = r
		Y = s
		Z = t
		aa = u
		goto l
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cA
	if cA != 0 {
		V = p
		W = q
		X = r
		Y = s
		Z = t
		aa = u
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	V = p
	W = q
	X = r
	Y = s
	Z = t
	aa = u
	goto l
G:
	cx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cx {
		goto H
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cy
	if cy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
H:
	aY = 0
	if aS == aY {
		V = aT
		W = aY
		X = aU
		Y = aV
		Z = aW
		aa = aX
		goto l
	}
	o = aS
	p = aT
	q = aY
	r = aU
	s = aV
	t = aW
	u = aX
	goto a
I:
	aR = 0
	aS = aR
	aT = cv
	ap = j
	aU = cw
	aV = 1780
	aW = aR
	aX = aR
	goto G
J:
	cv = cu
	cw = 0
	goto I
u:
	ct = 0
	o = i
	p = c
	q = aM
	r = ct
	s = 1803
	t = d
	u = ct
	goto a
e:
	cs = 0
	o = S
	p = c
	q = cs
	r = cs
	s = T
	t = d
	u = U
	goto a
v:
	J = c
	K = 1802
	goto d
K:
	o = n
	p = c
	q = 0
	r = l
	s = cq
	t = cr
	u = e
	goto a
aw:
	cp = 1802
	if x != 0 {
		aS = n
		aT = c
		ap = x
		aU = l
		aV = cp
		aW = A
		aX = e
		goto G
	}
	cq = cp
	cr = A
	goto K
j:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto L
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	co = m.G1
	Fn6406(m, co+91736, 1770, co+1553)
	a = m.M
	y = h
	v = 0
	goto c
au:
	br = 0
	bs = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[142])))
	dy = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[143])))
	dz = m.Env.PyDict_SetItem(m, j, dx, dy)
	a = m.M
	if dz < br {
		cu = br
		goto J
	}
	bt = 0
	bu = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[136])))
	dB = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[144])))
	dC = m.Env.PyDict_SetItem(m, j, dA, dB)
	a = m.M
	if dC < bt {
		cu = bt
		goto J
	}
	bv = 0
	P = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[145])))
	dE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[139])))
	dF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[140])))
	dG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[146])))
	c = Fn6396(m, P+739436, bv, dD, h, dE, dF, dG)
	a = m.M
	if c == 0 {
		cv = 0
		cw = bv
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = j
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
	if Q == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	bw = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[140])))
	aL = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[147])))
	dI = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dH, aL, dI)
	a = m.M
	if R == 0 {
		goto ax
	}
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		k = R
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bx + 1
	k = R
M:
	dM = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[148])))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bB == 0 {
		goto ay
	}
	dO = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, k, bA)
	a = m.M
	d = dO
az:
	if d != 0 {
		goto aA
	}
	ao = 0
	o = k
	p = c
	q = ao
	r = ao
	s = 1802
	t = ao
	u = ao
	goto a
ax:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aB
	}
	dJ = m.G17
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, by, dK)
	a = m.M
	if dL == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bz = Fn6409(m, aL)
	a = m.M
	if bz == 0 {
		goto v
	}
	k = bz
	goto M
ay:
	dP = m.Env.PyObject_GetAttr(m, k, bA)
	a = m.M
	d = dP
	goto az
aA:
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto aC
	}
	bL = 1803
	bM = 0
aD:
	bN = 0
	ab = c
	ac = bN
	ad = bN
	ae = bL
	af = d
	ag = bM
	goto t
O:
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto aE
	}
	ab = c
	ac = 0
	ad = l
	ae = 1805
	af = d
	ag = e
	goto t
aF:
	bV = m.Env.PyObject_Call(m, c, bO, g)
	a = m.M
	if bV == 0 {
		S = g
		T = aO
		U = e
		goto e
	}
	l = bV
	goto O
Q:
	d8 = m.G1
	d9 = m.G18
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	m.Env.PyErr_SetString(m, ea, d8+40250)
	a = m.M
	o = bS
	p = c
	q = aM
	r = 0
	s = bT
	t = d
	u = bU
	goto a
aG:
	aO = 1804
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[142])))
	d1 = m.G12
	d2 = m.Env.PyDict_SetItem(m, g, d0, d1)
	a = m.M
	if d2 < 0 {
		S = g
		T = aO
		U = e
		goto e
	}
	d3 = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[149])))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(d4)+64))
	if bP == 0 {
		goto aF
	}
	d5 = m.G1
	d6 = m.Env.Py_EnterRecursiveCall(m, d5+8445)
	a = m.M
	if d6 != 0 {
		S = g
		T = aO
		U = e
		goto e
	}
	bQ = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, c, bO, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bQ != 0 {
		l = bQ
		goto O
	}
	bR = 1804
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 != 0 {
		S = g
		T = bR
		U = e
		goto e
	}
	bS = g
	bT = bR
	bU = e
	goto Q
aC:
	aM = 0
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[142])))
	dS = m.G11
	dT = m.Env.PyDict_SetItem(m, i, dR, dS)
	a = m.M
	if dT < aM {
		goto u
	}
	dU = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[149])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dV)+64))
	if bF == 0 {
		goto aH
	}
	dW = m.G1
	dX = m.Env.Py_EnterRecursiveCall(m, dW+8445)
	a = m.M
	if dX != 0 {
		goto u
	}
	bG = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, c, bE, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bG != 0 {
		e = bG
		goto R
	}
	aN = 0
	bH = 1803
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == aN {
		bS = i
		bT = bH
		bU = aN
		goto Q
	}
	S = i
	T = bH
	U = aN
	goto e
R:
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
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto aG
	}
	bL = 1804
	bM = e
	goto aD
aH:
	bI = m.Env.PyObject_Call(m, c, bE, i)
	a = m.M
	if bI == 0 {
		goto u
	}
	e = bI
	goto R
aE:
	bY = 1805
	z = m.Env.PyList_New(m, int32(1))
	a = m.M
	if z == 0 {
		cq = bY
		cr = d
		goto K
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bZ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bZ + 1
aI:
	eb = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(eb))) = w
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[150])))
	ee = m.Env.PyDict_SetItem(m, n, ed, z)
	a = m.M
	if ee < 0 {
		o = n
		p = c
		q = z
		r = l
		s = bY
		t = d
		u = e
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eg = m.G22
	if ef == eg {
		goto aJ
	}
	x = 0
	A = d
	b6 = b + 80 | 4
	b7 = -2147483648
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	eh = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[151])))
	if B == 0 {
		goto aw
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b8 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b8 + 1
aL:
	b9 = m.Env.PyObject_Vectorcall(m, A, b6, b7, B)
	a = m.M
	if x == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cb
	if cb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		goto U
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto V
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cg {
		goto W
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ch
	if ch != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	ci = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ci {
		goto X
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cj
	if cj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ck {
		goto Y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cl
	if cl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	if b9 == 0 {
		goto v
	}
	ah = b9
	ai = c
	goto av
aJ:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b2 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b2 + 1
aM:
	b3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b3 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b3 + 1
aN:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto Z
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	x = aQ
	A = aP
	b6 = b + 80
	b7 = 1
	goto aK
}
func Fn7183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c3, b, aU, c4, av, aw, aV, c5, c6, aW, c7, aX, c8, aY, ax, c9 int32
	var ah, da, db, dc, ai, aZ, a0, ay, a1, dd, a2, de, a3, n, df, a4 int32
	var f, dg, a5, dh, aj, di, dj, dk, ak, a6, a7, a8, dl, i, a9, ba int32
	var bb, bc, dm, dn, do, dp, dq, az, bd, dr, ds, k, be, bf, bg, al int32
	var bh, dt, bi, bj, o, du, dv, bk, bl, bm, bn, p, bo, dw, I, dx int32
	var dy, dz, dA, dB, c, bp, bq, br, bs, bt, dC, dD, bu, bv, am, bw int32
	var dE, aA, an, bx, dF, by, aB, bz, J, bA, bB, bC, bD, K, dG, dH int32
	var dI, dJ, aC, bE, bF, dK, dL, dM, ao, bG, ap, bH, aD, bI, aE, bJ int32
	var bK, bL, L, N, O, bM, bN, h, bO, bP, dN, dO, aq, q, bQ, dP int32
	var z, dQ, P, dR, dS, bR, bS, bT, bU, bV, bW, g, d, e, dT, dU int32
	var bX, dV, bY, dW, dX, j, dY, bZ, dZ, b0, d0, d1, A, b1, b2, b3 int32
	var b4, d2, Q, b5, b6, b7, b8, b9, d3, d4, aF, ca, cb, R, cc, cd int32
	var ce, d5, d6, d7, cf, cg, ch, ci, d8, d9, aG, cj, ck, S, cl, cm int32
	var cn, T, co, cp, cq, r, B, cr, aH, ar, aI, cs, ct, ea, eb, ec int32
	var ed, ee, U, aJ, aK, aL, cu, cv, V, aM, aN, aO, cw, cx, aP, W int32
	var aQ, cy, cz, s, cA, cB, cC, cD, as, cE, cF, cG, cH, X, Y, Z int32
	var aa, ab, cI, cJ, aR, cK, C, D, E, F, G, cL, cM, cN, cO, cP int32
	var cQ, cR, t, u, v, H, cS, aS, ac, ad, ae, af, cT, cU, w, x int32
	var y, cV, cW, cX, cY, l, at, cZ, c0, au, c1, c2, ag int32
	var ef, aT int64
	_, _, _, _, _, _, _ = dc, dk, dq, du, dJ, dM, ee
	c3 = m.G0
	b = c3 - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	aU = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c4
	ef = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ef
	if l3 == 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto h
	}
	if av == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj + 52143
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj + 104795
	di = m.G13
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, aj+104387, b+64)
	a = m.M
d:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ak == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
i:
	a8 = m.G1
	Fn7028(m, a8+52119, 131, a8+1830)
	a = m.M
	ag = 0
e:
	m.G0 = b + 144
	return ag
w:
	if i != 0 {
		goto U
	}
	a9 = m.G1
	Fn7028(m, a9+52119, 141, a9+1830)
	a = m.M
	l = 0
f:
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if at == 0 {
		goto j
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cZ {
		goto j
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c0
	if c0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if au == 0 {
		ag = l
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c1 {
		ag = l
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c2
	if c2 != 0 {
		ag = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ag = l
	goto e
V:
	dl = m.Env.PyObject_GetAttr(m, f, a4)
	a = m.M
	i = dl
	goto w
k:
	df = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[154])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if a5 == 0 {
		goto V
	}
	dh = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, f, a4)
	a = m.M
	i = dh
	goto w
u:
	if l2 != 1 {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a1 + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ay
	dd = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < a2 {
		goto X
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(de))) = a2 + 1
X:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a3
	n = a3
	goto k
h:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ai == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto d
v:
	c5 = m.G1
	c6 = Fn7161(m, l3, l1+l2<<2, b+120, b+136, l2, av, c5+52143)
	a = m.M
	if c6 < 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aW != 0 {
		ax = aW
		goto Y
	}
	c7 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < aX {
		goto Z
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = aX + 1
Z:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	ax = aY
Y:
	if l2 != 0 {
		n = ax
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c9 != 0 {
		n = ax
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah + 52143
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah + 104795
	da = m.G13
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, ah+104387, b+96)
	a = m.M
	goto h
S:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aV {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aV + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	goto v
U:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	if bb == 0 {
		goto ab
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if bc != 0 {
		goto ac
	}
ab:
	dm = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dm
	dn = m.G1
	do = m.G13
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, dn+52717, b)
	a = m.M
	aJ = 0
	aK = i
	aL = 141
x:
	cu = 0
	C = cu
	D = aJ
	E = aK
	F = cu
	G = aL
l:
	cL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cL {
		t = C
		u = D
		v = F
		H = G
		goto b
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cM
	if cM != 0 {
		t = C
		u = D
		v = F
		H = G
		goto b
	}
	cN = C
	cO = D
	cP = E
	cQ = F
	cR = G
ad:
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	t = cN
	u = cO
	v = cQ
	H = cR
b:
	cS = m.G1
	Fn7028(m, cS+52119, H, cS+1830)
	a = m.M
	aS = 0
	if u == aS {
		w = t
		x = v
		y = aS
		goto m
	}
	ac = t
	ad = u
	ae = v
	af = aS
y:
	cT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cT {
		w = ac
		x = ae
		y = af
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cU
	if cU != 0 {
		w = ac
		x = ae
		y = af
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	w = ac
	x = ae
	y = af
m:
	if x == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cV {
		goto n
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cW
	if cW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if w == 0 {
		l = y
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cX {
		l = y
		goto f
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cY
	if cY != 0 {
		l = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = y
	goto f
o:
	cK = 0
	C = cK
	D = cK
	E = aR
	F = bd
	G = az
	goto l
z:
	if Z == 0 {
		t = X
		u = Y
		v = aa
		H = ab
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cI {
		t = X
		u = Y
		v = aa
		H = ab
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cJ
	if cJ != 0 {
		t = X
		u = Y
		v = aa
		H = ab
		goto b
	}
	cN = X
	cO = Y
	cP = Z
	cQ = aa
	cR = ab
	goto ad
A:
	cG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cG {
		goto B
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cH
	if cH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
B:
	X = cB
	Y = cF
	Z = cC
	aa = cD
	ab = cE
	goto z
C:
	if W == 0 {
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto p
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	s = 0
	cA = 141
	if aQ == s {
		X = s
		Y = s
		Z = aP
		aa = s
		ab = cA
		goto z
	}
	cB = s
	cC = aP
	cD = s
	as = aQ
	cE = cA
	cF = s
	goto A
q:
	cw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cw {
		goto D
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cx
	if cx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	aP = aO
	W = aM
	aQ = aN
	goto C
r:
	cv = 0
	V = k
	aM = 0
	aN = cv
	aO = cv
	goto q
ac:
	az = 141
	bd = 0
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[155])))
	k = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, i, ds)
	a = m.M
	if k == bd {
		aR = i
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bg = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[156])))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[157])))
	if bh < 1 {
		goto F
	}
	dt = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if dt != 28 {
		goto F
	}
	bi = m.G1
	bj = bh + -1
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[157]))) = bj
	o = *(*int32)(unsafe.Add(a, uint32(bi+856948+bj<<2)+3136))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 0
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(o))) = aT
	du = m.Env.PyObject_Init(m, o, al)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	p = o
ae:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bo + 1
af:
	dw = m.G2
	I = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[158])))
	dy = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[159])))
	dz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[160])))
	dA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[161])))
	dB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[162])))
	c = Fn7178(m, dx, dw+3882, dy, p, dz, dA, dB)
	a = m.M
	if c == 0 {
		J = p
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = m.G32
	if bt == dC {
		goto ag
	}
	dD = m.G37
	if bt != dD {
		goto ah
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bu != 3 {
		K = bu
		goto I
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		aA = bv
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
	dE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = dE
ai:
	an = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bx {
		by = aA
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bx + 1
	dF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = dF
aj:
	aB = *(*int32)(unsafe.Add(a, uint32(by)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bz <= 1073741823 {
		aE = aB
		bJ = am
		bK = an
		bL = bz
		goto J
	}
	L = aB
	N = am
	O = an
K:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		g = L
		d = N
		e = O
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN == 0 {
		bT = L
		bU = N
		bV = c
		bW = O
		goto L
	}
	g = L
	d = N
	e = O
g:
	dT = m.G5
	if n != dT {
		goto ak
	}
	dU = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[154])))
	dV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bY == 0 {
		goto al
	}
	dW = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, f, bX)
	a = m.M
	j = dW
am:
	if j != 0 {
		goto an
	}
	B = 143
c:
	cr = m.G1
	Fn7028(m, cr+52119, B, cr+1830)
	a = m.M
	ac = g
	ad = d
	ae = e
	af = 0
	goto y
t:
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cs {
		goto M
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ct
	if ct != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	ea = Fn7038(m)
	a = m.M
	if ea != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH
	eb = m.G1
	ec = m.G26
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, eb+41674, b+48)
	a = m.M
ao:
	U = 0
	if q == U {
		aP = U
		W = ar
		aQ = U
		goto C
	}
	V = q
	aM = ar
	aN = U
	aO = U
	goto q
L:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	g = bT
	d = bU
	e = bW
	goto g
ah:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h == 0 {
		aR = c
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto N
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(dO)+112))
	q = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if q != 0 {
		goto ap
	}
	bQ = 0
	aH = dN + 21106
	ar = bQ
	aI = bQ
	goto t
J:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bL + 1
	L = aE
	N = bJ
	O = bK
	goto K
aq:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bG {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bG + 1
ar:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bH + 1
as:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741824 <= bI {
		L = aD
		N = ao
		O = ap
		goto K
	}
	aE = aD
	bJ = ao
	bK = ap
	bL = bI
	goto J
I:
	if K < 4 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	dG = m.G1
	dH = m.G26
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, dG+104471, b+16)
	a = m.M
	aR = c
	goto o
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bD == 3 {
		goto aq
	}
	K = bD
	goto I
s:
	bA = m.G1
	Fn7028(m, bA+27489, 141, bA+1830)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto r
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto r
F:
	dv = *(*int32)(unsafe.Add(a, uint32(al)+152))
	bk = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, al, 0)
	a = m.M
	if bk != 0 {
		p = bk
		goto ae
	}
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		J = bl
		goto s
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	J = bn
	goto s
at:
	aC = 0
	if K < aC {
		aJ = aC
		aK = c
		aL = az
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	bE = m.G1
	if K == 1 {
		goto au
	}
	bF = 21106
av:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bE + bF
	dK = m.G26
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, bE+41674, b+32)
	a = m.M
	aJ = aC
	aK = c
	aL = az
	goto x
au:
	bF = 104795
	goto av
ap:
	dP = m.G1
	z = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if z == 0 {
		aH = dP + 104795
		ar = 0
		aI = 1
		goto t
	}
	dQ = m.G1
	P = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if P == 0 {
		aH = dQ + 21106
		ar = z
		aI = 2
		goto t
	}
	dR = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dS = Fn7185(m, dR, 3)
	a = m.M
	if !(0 <= dS) {
		V = q
		aM = z
		aN = P
		aO = h
		goto q
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		g = P
		d = q
		e = z
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		g = P
		d = q
		e = z
		goto g
	}
	bT = P
	bU = q
	bV = h
	bW = z
	goto L
a:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = g
	ac = g
	ad = d
	ae = e
	af = r
	goto y
ak:
	d5 = m.G12
	if n == d5 {
		goto aw
	}
	d6 = m.G11
	if n != d6 {
		goto ax
	}
aw:
	d7 = m.G12
	cg = base.B2i32(n == d7)
ay:
	if cg == 0 {
		goto az
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ch + 1
aA:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ci
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	aG = m.Env.PyObject_VectorcallMethod(m, d9, b+120, int32(-2147483647), ci)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto O
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	if aG != 0 {
		goto aB
	}
	B = 148
	goto c
al:
	dX = m.Env.PyObject_GetAttr(m, f, bX)
	a = m.M
	j = dX
	goto am
an:
	dY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[164])))
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if b0 == 0 {
		goto aC
	}
	d0 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, j, bZ)
	a = m.M
	A = d0
aD:
	if A != 0 {
		goto aE
	}
	C = g
	D = d
	E = j
	F = e
	G = 143
	goto l
aC:
	d1 = m.Env.PyObject_GetAttr(m, j, bZ)
	a = m.M
	A = d1
	goto aD
aE:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto P
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	d2 = m.G5
	if A != d2 {
		goto aF
	}
	Q = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Q != 0 {
		goto aG
	}
	B = 144
	goto c
aF:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b8 + 1
aH:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b9
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	aF = m.Env.PyObject_VectorcallMethod(m, d4, b+120, int32(-2147483647), b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if aF != 0 {
		goto aI
	}
	B = 146
	goto c
aG:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = d
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b6 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b6 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = e
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		r = Q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b7 + 1
	r = Q
	goto a
aI:
	R = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if R == 0 {
		cB = g
		cC = 0
		cD = e
		as = aF
		cE = 146
		cF = d
		goto A
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = d
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cd + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = e
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ce {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ce + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = aF
	r = R
	goto a
ax:
	cf = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= cf {
		cg = cf
		goto ay
	}
	B = 147
	goto c
az:
	T = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if T != 0 {
		goto aO
	}
	B = 151
	goto c
aB:
	S = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if S == 0 {
		C = g
		D = d
		E = aG
		F = e
		G = 148
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cl + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = d
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = e
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cn + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = aG
	r = S
	goto a
aO:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = co + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = d
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cp + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = e
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cq {
		r = T
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cq + 1
	r = T
	goto a
}
func Fn8111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, cu, b, aK, Y, aL, al, aM, am, aN, an, aO, cv, cw, ao, aP int32
	var ap, aQ, aq, aR, Z, cx, cy, cz, cA, cB, aS, aT, ar, as, cC, at int32
	var au, z, A, cD, cE, cF, cG, aU, aV, cH, av, g, cI, aw, cJ, E int32
	var aW, aX, cK, cL, cM, aY, j, cN, aZ, cO, a0, cP, cQ, B, ax, cR int32
	var cS, ay, az, a1, a2, a3, a4, F, C, a5, a6, a7, n, a8, a9, ba int32
	var bb, bc, bd, cT, be, cU, bf, cV, cW, h, bg, aa, bh, cX, cY, G int32
	var e, bi, aA, bj, bk, bl, cZ, c0, c1, c2, bm, bn, bo, bp, v, bq int32
	var c3, c4, c5, c6, aB, c7, br, bs, c8, aC, c9, w, D, aD, c, da int32
	var bt, db, bu, dc, dd, d, de, df, dg, dh, bv, bw, bx, di, by, dj int32
	var bz, dk, dl, i, dm, dn, do, dp, dq, bA, ab, dr, bB, k, ds, bC int32
	var dt, bD, du, dv, bE, dw, dx, dy, bF, ac, bG, bH, bI, bJ, dz, dA int32
	var bK, bL, bM, bN, bO, dB, o, aE, bP, bQ, H, I, J, K, bR, aF int32
	var l, f, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, bS int32
	var bT, bU, bV, bW, bX, dP, dQ, dR, bY, bZ, b0, b1, p, q, r, s int32
	var t, b2, aG, ad, aH, aI, b3, b4, b5, b6, x, L, N, y, O, P int32
	var Q, b7, b8, R, S, T, U, V, b9, ca, cb, cc, cd, ce, cf, cg int32
	var u, ae, ch, ci, af, cj, ck, ag, cl, cm, W, ah, dS, dT, dU, ai int32
	var cn, co, aj, cp, cq, ak, cr, cs, ct, X int32
	var dV, dW int64
	_, _ = cz, dU
	aJ = 0
	cu = m.G0
	b = cu - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aK = m.G1
	dV = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dW
	if l3 == aJ {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto f
	}
	if Y == 0 {
		goto x
	}
	aL = l1 + l2<<2
	switch l2 {
	case 0:
		goto V
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 8209
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 21106
	cx = m.G13
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, Z+104387, b)
	a = m.M
g:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aj == 0 {
		goto m
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cp {
		goto m
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cq
	if cq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cr {
		goto n
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cs
	if cs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	ct = m.G1
	Fn7978(m, ct+8182, 119, ct+1015)
	a = m.M
	X = 0
h:
	m.G0 = b + 96
	return X
f:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ai == 0 {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cn {
		goto g
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = co
	if co != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 8209
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 21106
	dS = m.G13
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, ah+104387, b+32)
	a = m.M
	goto f
Y:
	W = A + 2
	goto d
Z:
	W = A + 3
	goto d
aa:
	W = l2 + as
	goto d
i:
	aV = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	av = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cI = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[167])))
	aw = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[168])))
	cJ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cI, aw, cJ)
	a = m.M
	if E == 0 {
		goto ab
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		j = E
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aW + 1
	j = E
A:
	cN = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[169])))
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if a0 == 0 {
		goto ac
	}
	cP = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, g, aZ)
	a = m.M
	B = cP
ad:
	if B != 0 {
		goto ae
	}
	ax = 0
	aG = ax
	ad = j
	aH = ax
	aI = ax
	b3 = 120
af:
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b4 {
		goto B
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b5
	if b5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	b6 = m.G1
	Fn7978(m, b6+8182, b3, b6+1015)
	a = m.M
	x = 0
	if aI == x {
		R = aG
		S = x
		T = x
		U = aH
		V = x
		goto ag
	}
	L = aG
	N = aH
	y = aI
	O = x
	P = x
	Q = x
j:
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		goto C
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b8
	if b8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	R = L
	S = P
	T = Q
	U = N
	V = O
ag:
	if R == 0 {
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b9 {
		goto o
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ca
	if ca != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	if U == 0 {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		goto p
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cc
	if cc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	if S == 0 {
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cd {
		goto q
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ce
	if ce != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	if T == 0 {
		u = V
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		u = V
		goto k
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cg
	if cg != 0 {
		u = V
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	u = V
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae == 0 {
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ch {
		goto r
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ci
	if ci != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af == 0 {
		goto s
	}
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cj {
		goto s
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ck
	if ck != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
s:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		X = u
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cl {
		X = u
		goto h
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cm
	if cm != 0 {
		X = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	X = u
	goto h
D:
	aS = 3
	aT = l2 & aS
	if aT == aS {
		au = l2
		goto ah
	}
	ar = b + 80 + l2<<2
	as = 0
ai:
	cC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cC == 0 {
		goto aa
	}
	at = as + 1
	if aT^at != 3 {
		ar = ar + 4
		as = at
		goto ai
	}
	au = l2 + at
ah:
	if uint32(l2) < 3 {
		goto i
	}
	z = b + 80 + au<<2
	A = au
aj:
	cD = *(*int32)(unsafe.Add(a, uint32(z)))
	if cD == 0 {
		W = A
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if cE != 0 {
		goto ak
	}
	W = A + 1
	goto d
V:
	cA = m.G1
	cB = Fn8079(m, l3, aL, b+64, b+80, l2, Y, cA+8209)
	a = m.M
	if cB < 0 {
		goto f
	}
	goto D
x:
	if l2 != 3 {
		goto X
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aP {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aP + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aQ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aR + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	goto i
y:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aO {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aO + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	cv = m.G1
	cw = Fn8079(m, l3, aL, b+64, b+80, l2, Y, cv+8209)
	a = m.M
	if cw < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto D
z:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aN + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	goto y
W:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aM {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aM + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	goto z
ak:
	cF = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if cF == 0 {
		goto Y
	}
	cG = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if cG == 0 {
		goto Z
	}
	aU = A + 4
	if aU != 3 {
		z = z + 16
		A = aU
		goto aj
	}
	goto i
a:
	b2 = m.G1
	Fn7978(m, b2+8182, t, b2+1015)
	a = m.M
	L = p
	N = q
	y = n
	O = 0
	P = r
	Q = s
	goto j
E:
	b1 = 0
	p = bZ
	q = b1
	r = b1
	s = G
	t = b0
	goto a
F:
	bZ = 0
	b0 = bg
	goto E
e:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto ar
	}
	p = c
	q = d
	r = l
	s = G
	t = 128
	goto a
l:
	if I != 0 {
		aG = H
		ad = I
		aH = J
		aI = n
		b3 = K
		goto af
	}
	bR = m.G1
	Fn7978(m, bR+8182, K, bR+1015)
	a = m.M
	aF = 0
	L = H
	N = J
	y = n
	O = aF
	P = aF
	Q = aF
	goto j
G:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if bp != 0 {
		goto as
	}
	if 1073741823 < v {
		goto H
	}
	bq = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[170])))
	c5 = m.Env.PyObject_GetOptionalAttr(m, g, c4, b+64)
	a = m.M
	if c5 != 0 {
		goto at
	}
	c6 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < aB {
		bs = aB
		goto au
	}
	c7 = m.G5
	br = aB + 1
	*(*int32)(unsafe.Add(a, uint32(c7))) = br
	bs = br
au:
	c8 = m.G5
	w = c8
	D = bs
av:
	if 1073741823 < D {
		c = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
	if D == 1073741823 {
		c = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D
	if D == 0 {
		aD = w
		goto I
	}
	c = w
b:
	da = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[171])))
	db = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if bu == 0 {
		goto aw
	}
	dc = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, g, bt)
	a = m.M
	d = dc
ax:
	if d != 0 {
		goto ay
	}
	bZ = c
	b0 = 122
	goto E
t:
	bo = m.G1
	Fn7978(m, bo+8182, 120, bo+1015)
	a = m.M
	u = 0
	goto k
ab:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto az
	}
	cK = m.G17
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, aX, cL)
	a = m.M
	if cM == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	aY = Fn7981(m, aw)
	a = m.M
	if aY == 0 {
		goto t
	}
	j = aY
	goto A
ac:
	cQ = m.Env.PyObject_GetAttr(m, g, aZ)
	a = m.M
	B = cQ
	goto ad
ae:
	cR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cS = m.G22
	if cR == cS {
		goto aA
	}
	F = j
	C = 0
	a5 = b + 68
	a6 = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	a7 = 0
	n = Fn7984(m, F, a5, a6, a7)
	a = m.M
	if C == a7 {
		goto u
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto u
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto J
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto K
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	if n == 0 {
		goto t
	}
	cT = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[172])))
	cU = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if bf == 0 {
		goto aC
	}
	cV = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, av, be)
	a = m.M
	h = cV
aD:
	bg = 121
	if h != 0 {
		goto aE
	}
	aa = 0
	p = aa
	q = aa
	r = aa
	s = aa
	t = bg
	goto a
aA:
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a1 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a1 + 1
aF:
	a2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a2 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a2 + 1
aG:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto L
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	F = ay
	C = az
	a5 = b + 64
	a6 = 2
	goto aB
aC:
	cW = m.Env.PyObject_GetAttr(m, av, be)
	a = m.M
	h = cW
	goto aD
aE:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bh + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	G = 0
	e = m.Env.PyObject_VectorcallMethod(m, cY, b+64, int32(-2147483646), G)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto v
	}
	aA = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		bk = aA
		goto aI
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto v
	}
	bk = bj
aI:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if e == 0 {
		goto F
	}
	cZ = m.G12
	if e == cZ {
		goto M
	}
	c0 = m.G11
	if e == c0 {
		goto M
	}
	c1 = m.G5
	if e != c1 {
		goto aJ
	}
M:
	c2 = m.G12
	bp = base.B2i32(e == c2)
	goto G
aJ:
	bm = 0
	bn = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bm <= bn {
		bp = bn
		goto G
	}
	H = 0
	I = e
	J = bm
	K = 121
	goto l
I:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	c = aD
	goto b
as:
	if 1073741823 < v {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	if v == 1073741823 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		c = e
		goto b
	}
	aD = e
	goto I
at:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aC == 0 {
		goto F
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	w = aC
	D = c9
	goto av
aw:
	dd = m.Env.PyObject_GetAttr(m, g, bt)
	a = m.M
	d = dd
	goto ax
ay:
	de = m.G12
	if c == de {
		goto N
	}
	df = m.G11
	if c == df {
		goto N
	}
	dg = m.G5
	if c != dg {
		goto aK
	}
N:
	dh = m.G12
	bx = base.B2i32(c == dh)
aL:
	if bx == 0 {
		goto aM
	}
	di = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[174])))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bz == 0 {
		goto aN
	}
	dk = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	i = dk
aO:
	if i != 0 {
		goto aP
	}
	p = c
	q = d
	r = 0
	s = G
	t = 124
	goto a
aK:
	bv = 0
	bw = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bv <= bw {
		bx = bw
		goto aL
	}
	p = c
	q = d
	r = bv
	s = 0
	t = 123
	goto a
c:
	aE = 124
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bP {
		H = c
		I = o
		J = d
		K = aE
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	if bQ != 0 {
		H = c
		I = o
		J = d
		K = aE
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	H = c
	I = o
	J = d
	K = aE
	goto l
O:
	dB = *(*int32)(unsafe.Add(a, uint32(bO)))
	m.Env.PyErr_SetString(m, dB, bN)
	a = m.M
	o = bM
	goto c
aQ:
	bM = k
	bN = dw + 40250
	bO = dx
	goto O
aM:
	dz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dA = m.G25
	if dz != dA {
		goto aR
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bK + 1
aS:
	l = g
	goto e
aN:
	dl = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	i = dl
	goto aO
aP:
	dm = m.G1
	dn = m.G5
	do = m.G13
	if d == dn {
		bM = 0
		bN = dm + 49899
		bO = do
		goto O
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dq = m.G10
	if dp != dq {
		goto aT
	}
	bA = m.Env.PyDict_Copy(m, d)
	a = m.M
	if bA != 0 {
		k = bA
		goto P
	}
	o = 0
	goto c
P:
	ds = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[175])))
	dt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dt)+64))
	if bD == 0 {
		goto aU
	}
	du = m.G1
	dv = m.Env.Py_EnterRecursiveCall(m, du+8445)
	a = m.M
	if dv == 0 {
		goto aV
	}
	o = k
	goto c
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	dr = m.G10
	bB = Fn7984(m, dr, b+68, -2147483647, ab)
	a = m.M
	if bB == ab {
		o = ab
		goto c
	}
	k = bB
	goto P
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto R
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		l = ac
		goto e
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		l = ac
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = ac
	goto e
aU:
	bF = m.Env.PyObject_Call(m, i, bC, k)
	a = m.M
	if bF != 0 {
		ac = bF
		goto Q
	}
	o = k
	goto c
aV:
	bE = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, i, bC, k)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bE != 0 {
		ac = bE
		goto Q
	}
	dw = m.G1
	dx = m.G18
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto aQ
	}
	o = k
	goto c
aR:
	bL = m.Env.PyObject_Str(m, g)
	a = m.M
	if bL != 0 {
		l = bL
		goto e
	}
	p = c
	q = d
	r = 0
	s = G
	t = 126
	goto a
ar:
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[176])))
	dE = m.Env.PyDict_SetItem(m, f, dD, cH)
	a = m.M
	if dE < 0 {
		goto w
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[177])))
	dH = m.Env.PyDict_SetItem(m, f, dG, l)
	a = m.M
	if dH < 0 {
		goto w
	}
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[178])))
	dK = m.Env.PyDict_SetItem(m, f, dJ, n)
	a = m.M
	if dK < 0 {
		goto w
	}
	dL = m.G12
	if d == dL {
		goto S
	}
	dM = m.G11
	if d == dM {
		goto S
	}
	dN = m.G5
	if d != dN {
		goto aW
	}
S:
	dO = m.G12
	bX = base.B2i32(d == dO)
aX:
	if bX == 0 {
		goto T
	}
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[179])))
	dR = m.Env.PyDict_SetItem(m, f, dQ, d)
	a = m.M
	if 0 <= dR {
		goto T
	}
	p = c
	q = d
	r = l
	s = f
	t = 131
	goto a
w:
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto U
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bU
	if bU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	bV = m.G1
	Fn7978(m, bV+8182, 128, bV+1015)
	a = m.M
	bW = 0
	L = c
	N = d
	y = n
	O = bW
	P = l
	Q = bW
	goto j
aW:
	bS = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= bS {
		bX = bS
		goto aX
	}
	p = c
	q = d
	r = l
	s = f
	t = 130
	goto a
T:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bY + 1
aY:
	L = c
	N = d
	y = n
	O = f
	P = l
	Q = f
	goto j
}
func Fn8846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, cw, b, ah, ai, aj, aB, ak, cx, cy, aC, cz, aD, cA, aE, al int32
	var aF, cB, aG, cC, aH, am, aI, cD, aJ, cE, aK, an, aL, cF, aM, cG int32
	var aN, ao, cH, O, cI, cJ, cK, P, aO, aP, ap, aQ, cL, B, cM, aR int32
	var cN, aS, cO, cP, cQ, aT, cR, aU, aq, ar, e, as, at, f, aV, au int32
	var cS, p, Q, cT, cU, cV, R, aW, aX, S, aY, aZ, T, a0, a1, U int32
	var a2, a3, a4, a5, cW, cX, j, a6, a7, a8, a9, ba, bb, cY, cZ, c0 int32
	var bc, c1, bd, be, bf, bg, h, D, g, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, V, bh, bi, bj, bk, av, da, W, bl, bm, bn, i, db, C, bo int32
	var bp, bq, br, bs, dc, bt, bu, bv, dd, X, de, Y, df, dg, c, E int32
	var bw, bx, dh, di, d, by, bz, dj, dk, bA, dl, bB, dm, bC, bD, bE int32
	var dn, bF, bG, do, dp, bH, dq, bI, bJ, dr, bK, bL, ds, bM, dt, bN int32
	var du, bO, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, F, aw, dF, dG int32
	var dH, q, Z, bP, bQ, bR, bS, bT, G, bU, bV, ax, ay, aa, bW, r int32
	var bX, bY, bZ, b0, k, b1, dI, s, b2, dJ, dK, b3, b4, b5, b6, b7 int32
	var l, n, b8, b9, ca, cb, t, u, v, w, x, cc, cd, y, ab, H int32
	var I, ce, cf, cg, az, J, K, L, ch, ci, z, A, cj, ck, o, ac int32
	var cl, cm, ad, cn, co, ae, cp, cq, af, cr, cs, ag, ct, cu, N int32
	var cv, dL, dM, dN int64
	_, _, _ = cK, cV, dD
	aA = 0
	cw = m.G0
	b = cw - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cv
	ah = m.G1
	dL = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dN
	if l3 == aA {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto n
	}
	if ai == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q + 793
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q + 104795
	cT = m.G13
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, Q+104387, b+16)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if R == 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S == 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if T == 0 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a0 {
		goto q
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a1
	if a1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if U == 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a2 {
		goto r
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a3
	if a3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	a4 = m.G1
	Fn8637(m, a4+715, 650, a4+2181)
	a = m.M
	N = 0
h:
	m.G0 = b + 144
	return N
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cm
	if cm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
s:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cn {
		goto t
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = co
	if co != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
t:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cp {
		goto u
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cq
	if cq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	af = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if af == 0 {
		goto v
	}
	cr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cr {
		goto v
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cs
	if cs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
v:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ag == 0 {
		N = o
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ct {
		N = o
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cu
	if cu != 0 {
		N = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	N = o
	goto h
i:
	if A == 0 {
		o = z
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cj {
		o = z
		goto c
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ck
	if ck != 0 {
		o = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	o = z
	goto c
w:
	ch = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ch {
		z = J
		A = L
		goto i
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ci
	if ci != 0 {
		z = J
		A = L
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	z = J
	A = L
	goto i
j:
	if y == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	cg = m.G1
	Fn8637(m, cg+715, ab, cg+2181)
	a = m.M
	az = 0
	if H == az {
		z = az
		A = I
		goto i
	}
	J = az
	K = H
	L = I
	goto w
W:
	cY = m.G5
	cZ = m.G11
	c0 = m.G12
	bc = base.B2i32(e == c0) | (base.B2i32(e == cZ) | base.B2i32(e == cY))
	if bc != 1 {
		goto X
	}
	c1 = m.G12
	bf = base.B2i32(e == c1)
Y:
	if bf == 0 {
		goto Z
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bg + 1
	g = e
d:
	c2 = m.G5
	if g != c2 {
		goto aa
	}
	c3 = m.G1
	c4 = m.G13
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	m.Env.PyErr_SetString(m, c5, c3+49899)
	a = m.M
	c6 = m.G5
	bh = c6
ab:
	bi = 0
	t = bh
	u = j
	v = 671
	w = bi
	x = bi
k:
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		y = t
		ab = v
		H = w
		I = x
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		y = t
		ab = v
		H = w
		I = x
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	y = t
	ab = v
	H = w
	I = x
	goto j
D:
	bb = 0
	y = ba
	ab = 670
	H = bb
	I = bb
	goto j
ac:
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a5 + 1
ad:
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[183])))
	j = m.Env.PyObject_VectorcallMethod(m, cX, b+112, int32(-2147483647), p)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if j != 0 {
		goto W
	}
	ba = 0
	goto D
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aV + 1
ae:
	au = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	cS = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[184])))
	if p != 0 {
		goto ac
	}
	ba = f
	goto D
B:
	if l2 != 1 {
		goto V
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aQ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aQ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	cL = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(cL)))
	if B < 1073741824 {
		goto ag
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
ah:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cN
G:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cP
	cQ = m.G11
	aT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aT {
		goto ai
	}
	cR = m.G11
	*(*int32)(unsafe.Add(a, uint32(cR))) = aT + 1
ai:
	aU = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	aq = m.G5
	ar = aq
	e = aq
	as = aq
	at = aU
	goto y
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto g
C:
	ak = 0
	cx = m.G1
	cy = Fn8768(m, l3, l1+l2<<2, b+112, ak, b+80, l2, ai, cx+793, ak)
	a = m.M
	if cy < ak {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aC != 0 {
		al = aC
		goto aj
	}
	cz = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aD {
		goto ak
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aD + 1
ak:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	al = aE
aj:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aF != 0 {
		am = aF
		goto al
	}
	cB = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aG {
		goto am
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aG + 1
am:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	am = aH
al:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aI != 0 {
		an = aI
		goto an
	}
	cD = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aJ {
		goto ao
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aJ + 1
ao:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	an = aK
an:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aL != 0 {
		ao = aL
		goto ap
	}
	cF = m.G11
	aM = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aM {
		goto aq
	}
	cG = m.G11
	*(*int32)(unsafe.Add(a, uint32(cG))) = aM + 1
aq:
	aN = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	ao = aN
ap:
	if l2 != 0 {
		ar = al
		e = an
		as = am
		at = ao
		goto y
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cH != 0 {
		ar = al
		e = an
		as = am
		at = ao
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O + 793
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O + 104795
	cI = m.G13
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, O+104387, b+48)
	a = m.M
	goto n
U:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aB {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aB + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	goto C
as:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = B + 2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	if 1073741821 < B {
		goto G
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = B + 3
	goto G
ag:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	if B != 1073741823 {
		goto as
	}
	goto ah
H:
	cb = 0
	t = cb
	u = j
	v = b9
	w = ca
	x = cb
	goto k
X:
	bd = 0
	be = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bd <= be {
		bf = be
		goto Y
	}
	b9 = 671
	ca = bd
	goto H
Z:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		b9 = 671
		ca = 0
		goto H
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		g = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	if D == 1073741823 {
		g = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		g = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = h
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	db = m.G10
	C = m.Env.PyObject_VectorcallDict(m, db, b+116, int32(-2147483647), i)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	if C != 0 {
		goto at
	}
	bs = m.G1
	Fn8637(m, bs+715, 669, bs+2181)
	a = m.M
	o = 0
	goto c
K:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = bn
	goto b
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	da = m.G10
	W = Fn8623(m, da, b+116, -2147483647, av)
	a = m.M
	if W != 0 {
		goto av
	}
	t = g
	u = j
	v = 669
	w = av
	x = 0
	goto k
aw:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		i = V
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk == 0 {
		bn = V
		goto K
	}
	i = V
	goto b
aa:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c8 = m.G10
	if c7 != c8 {
		goto au
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c9 == 1 {
		i = g
		goto b
	}
	V = m.Env.PyDict_Copy(m, g)
	a = m.M
	if V != 0 {
		goto aw
	}
	bh = g
	goto ab
av:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		i = W
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		i = W
		goto b
	}
	bn = W
	goto K
at:
	if bc == 0 {
		goto ax
	}
	dc = m.G12
	bv = base.B2i32(e == dc)
ay:
	dd = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[185])))
	de = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if bv == 0 {
		goto az
	}
	if Y == 0 {
		goto aA
	}
	df = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, f, X)
	a = m.M
	c = df
aB:
	E = 676
	if c != 0 {
		goto aC
	}
	l = 0
	n = E
a:
	b8 = m.G1
	Fn8637(m, b8+715, n, b8+2181)
	a = m.M
	J = 0
	K = C
	L = l
	goto w
ax:
	bt = 0
	bu = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bt <= bu {
		bv = bu
		goto ay
	}
	l = bt
	n = 675
	goto a
e:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b1 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	dI = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[186])))
	if s == 0 {
		goto aE
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b2 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b2 + 1
aF:
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[187])))
	b3 = m.Env.PyObject_VectorcallMethod(m, dK, b+112, int32(-2147483645), s)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto L
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b6 {
		goto M
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b7
	if b7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	if b3 != 0 {
		J = b3
		K = C
		L = k
		goto w
	}
	l = k
	n = 680
	goto a
N:
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	k = b0
	goto e
f:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		k = r
		goto e
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		k = r
		goto e
	}
	bZ = d
	b0 = r
	goto N
O:
	if 1073741823 < ay {
		r = aa
		goto f
	}
	bW = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		r = aa
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = aa
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	ay = ax
	aa = c
	goto O
z:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto Q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	if bT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	G = 0
	if d == G {
		l = G
		n = E
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		l = G
		n = E
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		l = G
		n = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = G
	n = E
	goto a
az:
	if Y == 0 {
		goto aG
	}
	dG = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, f, X)
	a = m.M
	q = dG
aH:
	if q != 0 {
		goto aI
	}
	l = 0
	n = 678
	goto a
aA:
	dg = m.Env.PyObject_GetAttr(m, f, X)
	a = m.M
	c = dg
	goto aB
aC:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bw + 1
aJ:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	d = m.Env.PyObject_VectorcallMethod(m, di, b+112, int32(-2147483647), bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto R
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	if d == 0 {
		goto z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = m.G24
	if dj != dk {
		goto aK
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = m.G24
	if bA != dl {
		goto A
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bB) {
		goto aL
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = dm * (1 - bB&3)
	if bC != 0 {
		goto aM
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		aw = d
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bD + 1
	aw = d
S:
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = dF
	aa = aw
	goto O
l:
	if F == 0 {
		goto z
	}
	aw = F
	goto S
aK:
	dE = m.Env.PyNumber_Or(m, c, d)
	a = m.M
	F = dE
	goto l
A:
	bK = *(*int32)(unsafe.Add(a, uint32(bA)+48))
	if bK == 0 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+60))
	if bL == 0 {
		goto m
	}
	ds = m.G34
	bM = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if ds != bM {
		F = bM
		goto l
	}
	dt = m.G34
	bN = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < bN {
		goto m
	}
	du = m.G34
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = bO
	if bO != 0 {
		goto m
	}
	dv = m.G34
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 124
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dx
	dA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 112
	dB = m.G13
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, dA+104640, b)
	a = m.M
	goto z
T:
	dq = m.G24
	bI = *(*int32)(unsafe.Add(a, uint32(dq)+48))
	if bI == 0 {
		goto A
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+60))
	if bJ == 0 {
		goto A
	}
	dr = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	F = dr
	goto l
aL:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dp&1 == 0 {
		goto T
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if bH <= 1073741823 {
		goto aN
	}
	r = c
	goto f
aM:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bE) {
		goto T
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bF = dn * (1 - bE&3)
	if bF != 0 {
		goto aO
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG <= 1073741823 {
		goto aP
	}
	r = c
	goto f
aO:
	do = m.Env.PyLong_FromSsize_t(m, bF|bC)
	a = m.M
	F = do
	goto l
aP:
	ax = bG + 1
	goto P
aN:
	ax = bH + 1
	goto P
aG:
	dH = m.Env.PyObject_GetAttr(m, f, X)
	a = m.M
	q = dH
	goto aH
aI:
	Z = m.Env.PySet_New(m, q)
	a = m.M
	if Z == 0 {
		bP = 0
		t = bP
		u = q
		v = 678
		w = C
		x = bP
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bQ {
		k = Z
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bR
	if bR != 0 {
		k = Z
		goto e
	}
	bZ = q
	b0 = Z
	goto N
aE:
	t = 0
	u = f
	v = 680
	w = C
	x = k
	goto k
}
