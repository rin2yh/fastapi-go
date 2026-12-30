//go:build !arm64 && !amd64

package p66

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p65"
	"unsafe"
)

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
	Fn1633(m, dr+40344, J, dr+1515)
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
	am = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[0])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[1])))
	if c3 < 1 {
		goto C
	}
	eB = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if eB != 24 {
		goto C
	}
	c4 = m.G1
	c5 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[1]))) = c5
	I = *(*int32)(unsafe.Add(a, uint32(c4+901460+c5<<2)+1140))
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
	eF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[2])))
	eG = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[3])))
	eH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4])))
	eI = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[5])))
	eJ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[6])))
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
	cP = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[7])))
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
	Fn1633(m, ce+40292, 91, ce+1515)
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
	Fn1633(m, cb+32493, 91, cb+1515)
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
	d2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	d3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[8])))
	d4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	d5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	d6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[6])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[9])))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[10])))
	if bP < 1 {
		goto U
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if dU != 28 {
		goto U
	}
	bQ = m.G1
	bR = bP + -1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[10]))) = bR
	y = *(*int32)(unsafe.Add(a, uint32(bQ+901460+bR<<2)+1104))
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
	bi = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[11])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[12])))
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
	m.Env.PyErr_SetString(m, dz, dx+77816)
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
	dA = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[13])))
	at = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[14])))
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
	ev = m.Env.Py_EnterRecursiveCall(m, eu+19140)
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
	m.Env.PyErr_SetString(m, ez, ex+55227)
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
	Fn1633(m, dd+32493, aQ, dd+1515)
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
	Fn3437(m, eb+47362, g, eb+976)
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
	eu = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[15])))
	a9 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[16])))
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
	q = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[17])))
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
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[18])))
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
	m.Env.PyErr_SetString(m, ei, eg+77816)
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
	el = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[15])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[19])))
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
	fB = m.Env.PyErr_Format(m, fA, fy+59132, b+32)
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
	e3 = m.Env.PyErr_Format(m, e2, e0+122481, b)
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
	cP = 30144
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cO + cP
	e4 = m.G25
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, cO+59132, b+16)
	a = m.M
	aB = bn
	aC = d
	aD = cN
	goto c
a1:
	cP = 122975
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
		as = e7 + 30144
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
		as = e9 + 122975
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
		as = fa + 30144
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
		as = fb + 30144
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
		as = fc + 30144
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
	fi = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[15])))
	br = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[20])))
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
	Fn3437(m, dz+19043, S, dz+976)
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
	Fn3437(m, cb+19007, 950, cb+976)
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
	ea = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[15])))
	aT = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[21])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[22])))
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
	m.Env.PyErr_SetString(m, dG, dE+77816)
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
	dK = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[15])))
	aE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[23])))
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
	bm = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[22])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[24])))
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
	co = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[24])))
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
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[25])))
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
	e0 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[28])))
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
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[25])))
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
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[25])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	X = Fn6320(m, b+156, b+160, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37]))) = X
	if X == 0 {
		goto a
	}
	F = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[34])))
	ba = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[39])))
	bb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[40])))
	Y = Fn6320(m, b+152, b+160, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[41]))) = Y
	if Y == 0 {
		goto a
	}
	t = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bc
	fv = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fv
	bd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[34])))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[45])))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[46])))
	Z = Fn6320(m, b+148, b+160, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[47]))) = Z
	if Z == 0 {
		goto a
	}
	G = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[34])))
	bl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[49])))
	bm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[50])))
	aa = Fn6320(m, b+144, b+160, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[51]))) = aa
	if aa == 0 {
		goto a
	}
	z = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34])))
	br = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[54])))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[55])))
	ab = Fn6320(m, b+140, b+160, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[56]))) = ab
	if ab == 0 {
		goto a
	}
	d = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = by
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ac
	bz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	ad = Fn6320(m, b+136, b+160, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))) = ad
	if ad == 0 {
		goto a
	}
	H = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[34])))
	bK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[62])))
	bL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[72])))
	ae = Fn6320(m, b+132, b+160, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[73]))) = ae
	if ae == 0 {
		goto a
	}
	k = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
	bT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	af = Fn6320(m, b+128, b+160, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78]))) = af
	if af == 0 {
		goto a
	}
	l = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[76])))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	ag = Fn6320(m, b+124, b+160, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80]))) = ag
	if ag == 0 {
		goto a
	}
	e = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b9
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aj
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	ak = Fn6320(m, b+120, b+160, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89]))) = ak
	if ak == 0 {
		goto a
	}
	A = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ce
	al = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = al
	cf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[34])))
	ch = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[84])))
	ci = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[92])))
	am = Fn6320(m, b+116, b+160, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[93]))) = am
	if am == 0 {
		goto a
	}
	I = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[34])))
	cm = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[90])))
	cn = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[96])))
	an = Fn6320(m, b+112, b+160, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[97]))) = an
	if an == 0 {
		goto a
	}
	J = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[34])))
	cr = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[85])))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	ao = Fn6320(m, b+108, b+160, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[100]))) = ao
	if ao == 0 {
		goto a
	}
	K = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[34])))
	cw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[86])))
	cx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[102])))
	ap = Fn6320(m, b+104, b+160, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[103]))) = ap
	if ap == 0 {
		goto a
	}
	B = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[34])))
	cC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[105])))
	cD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[106])))
	aq = Fn6320(m, b+100, b+160, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[107]))) = aq
	if aq == 0 {
		goto a
	}
	f = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cG
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = as
	cH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	cO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	cP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	at = Fn6320(m, b+96, b+160, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119]))) = at
	if at == 0 {
		goto a
	}
	L = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[34])))
	cT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[111])))
	cU = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[122])))
	au = Fn6320(m, b+92, b+160, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[123]))) = au
	if au == 0 {
		goto a
	}
	N = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[34])))
	cY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[112])))
	cZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[125])))
	av = Fn6320(m, b+88, b+160, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[126]))) = av
	if av == 0 {
		goto a
	}
	O = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[34])))
	c3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[129])))
	c4 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[130])))
	aw = Fn6320(m, b+84, b+160, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[131]))) = aw
	if aw == 0 {
		goto a
	}
	n = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	db = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[134])))
	dc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[135])))
	ax = Fn6320(m, b+80, b+160, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[136]))) = ax
	if ax == 0 {
		goto a
	}
	o = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = de
	df = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	dj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	dk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	ay = Fn6320(m, b+76, b+160, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140]))) = ay
	if ay == 0 {
		goto a
	}
	u = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34])))
	dq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[143])))
	dr = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[144])))
	az = Fn6320(m, b+72, b+160, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[145]))) = az
	if az == 0 {
		goto a
	}
	P = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[34])))
	dv = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[147])))
	dw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[148])))
	aA = Fn6320(m, b+68, b+160, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[149]))) = aA
	if aA == 0 {
		goto a
	}
	p = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[34])))
	dD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153])))
	dE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[154])))
	aB = Fn6320(m, b+64, b+160, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155]))) = aB
	if aB == 0 {
		goto a
	}
	C = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[34])))
	dJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[143])))
	dK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[157])))
	aC = Fn6320(m, b+60, b+160, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[158]))) = aC
	if aC == 0 {
		goto a
	}
	D = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[34])))
	dP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[160])))
	dQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[161])))
	aD = Fn6320(m, b+56, b+160, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[162]))) = aD
	if aD == 0 {
		goto a
	}
	Q = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[34])))
	dU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[143])))
	dV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[164])))
	aE = Fn6320(m, b+52, b+160, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[165]))) = aE
	if aE == 0 {
		goto a
	}
	R = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[34])))
	dZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[167])))
	d0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[168])))
	aF = Fn6320(m, b+48, b+160, dY, dZ, d0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[169]))) = aF
	if aF == 0 {
		goto a
	}
	h = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	d9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	ea = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	aG = Fn6320(m, b+44, b+160, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[173]))) = aG
	if aG == 0 {
		goto a
	}
	v = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[34])))
	eg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[175])))
	eh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[176])))
	aH = Fn6320(m, b+40, b+160, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[177]))) = aH
	if aH == 0 {
		goto a
	}
	w = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = el
	em = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[34])))
	en = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[175])))
	eo = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[179])))
	aI = Fn6320(m, b+36, b+160, em, en, eo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[180]))) = aI
	if aI == 0 {
		goto a
	}
	x = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = er
	es = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = es
	et = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
	eu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[175])))
	ev = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[182])))
	aJ = Fn6320(m, b+32, b+160, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[183]))) = aJ
	if aJ == 0 {
		goto a
	}
	q = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[34])))
	eC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[185])))
	eD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[186])))
	aK = Fn6320(m, b+28, b+160, eB, eC, eD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[187]))) = aK
	if aK == 0 {
		goto a
	}
	r = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	eK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[185])))
	eL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[186])))
	aL = Fn6320(m, b+24, b+160, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[189]))) = aL
	if aL == 0 {
		goto a
	}
	i = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	eT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185])))
	eU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[191])))
	aM = Fn6320(m, b+20, b+160, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[192]))) = aM
	if aM == 0 {
		goto a
	}
	g = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eY
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aN
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e5
	aO = Fn6320(m, b+16, b+160, e2, e3, e4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198]))) = aO
	if aO == 0 {
		goto a
	}
	E = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[34])))
	fa = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[201])))
	fb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[202])))
	aP = Fn6320(m, b+12, b+160, e9, fa, fb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[203]))) = aP
	if aP == 0 {
		goto a
	}
	y = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[34])))
	fh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[147])))
	fi = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[206])))
	aQ = Fn6320(m, b+8, b+160, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[207]))) = aQ
	if aQ == 0 {
		goto a
	}
	s = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fj
	fw = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fw
	fk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
	fo = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[153])))
	fp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[209])))
	aR = Fn6320(m, b+4, b+160, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[210]))) = aR
	if aR == 0 {
		goto a
	}
	S = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[34])))
	ft = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[212])))
	fu = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[213])))
	aS = Fn6320(m, b, b+160, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[214]))) = aS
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
func Fn7674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, du, b, dv, aF, aG, aZ, dw, dx, E, ak, dy, dz, dA, al, a0 int32
	var c, dB, a1, dC, a2, dD, am, dE, dF, dG, a3, a4, dH, p, dI, dJ int32
	var dK, dL, a5, a6, a7, a8, a9, ba, dM, dN, S, T, bb, bc, U, bd int32
	var dO, be, dP, bf, dQ, dR, u, dS, bg, dT, bh, dU, dV, q, an, bi int32
	var bj, dW, dX, dY, dZ, bk, bl, bm, bn, bo, bp, d0, bq, d1, br, d2 int32
	var d3, v, bs, d4, bt, d5, bu, d6, d7, n, aH, bv, bw, bx, d8, d9 int32
	var F, by, ea, eb, i, bz, bA, bB, bC, bD, bE, aI, bF, bG, bH, bI int32
	var bJ, ec, ed, bK, bL, ao, bM, ee, bN, aJ, bO, bP, V, ef, eg, eh int32
	var ei, bQ, bR, bS, ej, ek, el, ap, bT, aK, bU, bV, aL, bW, W, X int32
	var bX, bY, o, bZ, b0, b1, em, aM, G, Y, b2, en, eo, b3, b4, b5 int32
	var b6, b7, k, j, ep, b8, eq, b9, er, es, w, et, ca, eu, cb, ev int32
	var ew, l, cc, cd, ex, ey, ce, aq, cf, ez, cg, eA, eB, eC, aN, ar int32
	var ch, ci, cj, ck, cl, cm, eD, eE, as, cn, co, cp, cq, g, h, eF int32
	var cr, eG, cs, eH, eI, x, eJ, ct, eK, cu, eL, eM, r, cv, cw, eN int32
	var eO, eP, eQ, cx, cy, cz, cA, eR, at, eS, au, eT, eU, y, eV, cB int32
	var eW, cC, eX, eY, s, cD, cE, cF, cG, eZ, e0, cH, cI, aO, cJ, cK int32
	var cL, e1, e2, z, e3, cM, e4, cN, e5, e6, t, cO, cP, e7, e8, e9 int32
	var fa, cQ, cR, cS, cT, cU, cV, fb, fc, Z, aP, cW, cX, cY, cZ, fd int32
	var aQ, fe, aa, c0, c1, ff, fg, fh, c2, L, aR, c3, c4, c5, c6, A int32
	var B, C, D, c7, c8, c9, da, db, dc, fi, dd, de, fj, fk, fl, aS int32
	var aT, aU, aV, aW, av, ab, aw, ax, ay, az, df, dg, N, O, P, Q int32
	var R, dh, di, H, I, J, K, aA, aB, aC, aD, dj, dk, ac, ad, ae int32
	var af, aX, dl, d, e, f, dm, ag, ah, ai, dn, do, dp, dq, aE, dr int32
	var ds, dt, aj int32
	var fm int64
	_, _, _, _, _ = dA, dG, ei, el, fl
	aY = 0
	du = m.G0
	b = du - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	dv = m.G1
	fm = *(*int64)(unsafe.Add(a, uint32(dv)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fm
	if l3 == aY {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto b
	}
	if aF == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am + 12503
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am + 122975
	dE = m.G10
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, am+122397, b+48)
	a = m.M
b:
	dt = m.G1
	Fn7555(m, dt+12456, 88, dt+695)
	a = m.M
	aj = 0
f:
	m.G0 = b + 112
	return aj
q:
	if p != 0 {
		goto ag
	}
	aX = 100
r:
	dl = 0
	d = aX
	e = dl
	f = dl
a:
	dm = m.G1
	Fn7555(m, dm+12456, d, dm+695)
	a = m.M
	ag = e
	ah = 0
	ai = f
ah:
	if ai == 0 {
		goto j
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dn {
		goto j
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = do
	if do != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
j:
	if ag == 0 {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dp {
		goto k
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dq
	if dq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aE == 0 {
		aj = ah
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dr {
		aj = ah
		goto f
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ds
	if ds != 0 {
		aj = ah
		goto f
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aj = ah
	goto f
ai:
	dH = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	p = dH
	goto q
aj:
	if E == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
l:
	dB = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[216])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if a2 == 0 {
		goto ai
	}
	dD = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	p = dD
	goto q
o:
	if l2 != 1 {
		goto af
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a0 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	c = al
	goto l
p:
	dw = m.G1
	dx = Fn7665(m, l3, l1+l2<<2, b+104, b+100, l2, aF, dw+12503)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dx < 0 {
		goto aj
	}
	if l2 != 0 {
		c = E
		goto l
	}
	if E != 0 {
		c = E
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak + 12503
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak + 122975
	dy = m.G10
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, ak+122397, b+80)
	a = m.M
	goto b
ae:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aZ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = aZ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	goto p
ag:
	dI = m.G31
	if p == dI {
		goto s
	}
	dJ = m.G30
	if p == dJ {
		goto s
	}
	dK = m.G5
	if p != dK {
		goto am
	}
s:
	dL = m.G31
	a7 = base.B2i32(p == dL)
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if a7 == 0 {
		goto ao
	}
	ba = 101
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[227])))
	S = Fn7547(m, dN)
	a = m.M
	if S == 0 {
		aX = ba
		goto r
	}
	T = 0
	Fn7589(m, S, T, T, T)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bb {
		d = ba
		e = T
		f = T
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bc
	U = 0
	bd = 101
	if bc == U {
		ac = bd
		ad = S
		ae = U
		af = U
		goto e
	}
	d = bd
	e = U
	f = U
	goto a
e:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	d = ac
	e = ae
	f = af
	goto a
u:
	dj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dj {
		d = aA
		e = aC
		f = aD
		goto a
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dk
	if dk != 0 {
		d = aA
		e = aC
		f = aD
		goto a
	}
	ac = aA
	ad = aB
	ae = aC
	af = aD
	goto e
c:
	if I == 0 {
		d = H
		e = J
		f = K
		goto a
	}
	aA = H
	aB = I
	aC = J
	aD = K
	goto u
g:
	dh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dh {
		H = N
		I = O
		J = Q
		K = R
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = di
	if di != 0 {
		H = N
		I = O
		J = Q
		K = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	H = N
	I = O
	J = Q
	K = R
	goto c
m:
	df = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < df {
		goto v
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dg
	if dg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if ax == 0 {
		H = av
		I = aw
		J = ay
		K = az
		goto c
	}
	N = av
	O = aw
	P = ax
	Q = ay
	R = az
	goto g
w:
	if aT == 0 {
		H = aS
		I = aU
		J = aV
		K = aW
		goto c
	}
	av = aS
	ab = aT
	aw = aU
	ax = 0
	ay = aV
	az = aW
	goto m
x:
	db = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < db {
		goto y
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dc
	if dc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	fi = Fn7676(m)
	a = m.M
	if fi != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = da
	dd = m.G1
	if G != 0 {
		goto aq
	}
	de = 30144
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dd + de
	fj = m.G25
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, dd+59132, b+32)
	a = m.M
ap:
	H = 105
	I = G
	J = 0
	K = 0
	goto c
z:
	d = c9
	e = k
	f = j
	goto a
d:
	c7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c7 {
		d = A
		e = C
		f = D
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c8
	if c8 == 0 {
		ac = A
		ad = B
		ae = C
		af = D
		goto e
	}
	d = A
	e = C
	f = D
	goto a
A:
	N = 106
	O = c6
	P = l
	Q = k
	R = j
	goto g
B:
	eF = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[217])))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if cs == 0 {
		goto as
	}
	eH = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, c, cr)
	a = m.M
	x = eH
at:
	if x != 0 {
		goto au
	}
	d = 109
	e = g
	f = h
	goto a
av:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ec = m.G21
	if bJ == ec {
		goto aw
	}
	ed = m.G20
	if bJ != ed {
		goto ax
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bK != 2 {
		V = bK
		goto C
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bM {
		bN = bL
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bM + 1
	ee = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bN = ee
ay:
	aJ = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bO <= 1073741823 {
		bV = bO
		aL = aJ
		bW = ao
		goto D
	}
	W = aJ
	X = ao
E:
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bX {
		k = W
		j = X
		goto h
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bY
	if bY == 0 {
		b5 = i
		b6 = W
		b7 = X
		goto F
	}
	k = W
	j = X
h:
	ep = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[217])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if b9 == 0 {
		goto az
	}
	er = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, b8)
	a = m.M
	w = er
aA:
	if w != 0 {
		goto aB
	}
	c9 = 106
	goto z
G:
	aS = bF
	aT = bG
	aU = bH
	aV = bI
	aW = 0
	goto w
am:
	a5 = 0
	a6 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if a5 <= a6 {
		a7 = a6
		goto an
	}
	bF = 100
	bG = p
	bH = a5
	bI = 0
	goto G
ao:
	dO = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[217])))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if bf == 0 {
		goto aC
	}
	dQ = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, c, be)
	a = m.M
	u = dQ
aD:
	if u != 0 {
		goto aE
	}
	aX = 103
	goto r
aC:
	dR = m.Env.PyObject_GetAttr(m, c, be)
	a = m.M
	u = dR
	goto aD
aE:
	dS = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[218])))
	dT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bh == 0 {
		goto aF
	}
	dU = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, u, bg)
	a = m.M
	q = dU
aG:
	if q != 0 {
		goto aH
	}
	an = 0
	av = 103
	ab = u
	aw = an
	ax = an
	ay = an
	az = an
	goto m
aF:
	dV = m.Env.PyObject_GetAttr(m, u, bg)
	a = m.M
	q = dV
	goto aG
aH:
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	dW = m.G31
	if q == dW {
		goto I
	}
	dX = m.G30
	if q == dX {
		goto I
	}
	dY = m.G5
	if q != dY {
		goto aI
	}
I:
	dZ = m.G31
	bm = base.B2i32(q == dZ)
aJ:
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if bm != 0 {
		goto aK
	}
	bp = 0
	g = bp
	h = bp
	goto B
aI:
	bk = 0
	bl = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if bk <= bl {
		bm = bl
		goto aJ
	}
	A = 103
	B = q
	C = bk
	D = 0
	goto d
aK:
	d0 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[217])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if br == 0 {
		goto aL
	}
	d2 = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	v = d2
aM:
	if v != 0 {
		goto aN
	}
	bs = 0
	d = 105
	e = bs
	f = bs
	goto a
aL:
	d3 = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	v = d3
	goto aM
aN:
	d4 = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[218])))
	d5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bu == 0 {
		goto aO
	}
	d6 = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, v, bt)
	a = m.M
	n = d6
aP:
	if n != 0 {
		goto aQ
	}
	aH = 0
	N = 105
	O = aH
	P = v
	Q = aH
	R = aH
	goto g
aO:
	d7 = m.Env.PyObject_GetAttr(m, v, bt)
	a = m.M
	n = d7
	goto aP
aQ:
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bx {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bx + 1
aR:
	d8 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	d9 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[219])))
	if F != 0 {
		goto aS
	}
	aI = n
aT:
	bF = 105
	bG = aI
	bH = aI
	bI = 0
	goto G
aS:
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = by + 1
aU:
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[220])))
	i = m.Env.PyObject_VectorcallMethod(m, eb, b+104, int32(-2147483647), F)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bz {
		goto L
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
	if bA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bB {
		goto M
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bC
	if bC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	if i != 0 {
		goto av
	}
	aI = 0
	goto aT
F:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	k = b6
	j = b7
	goto h
aV:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		goto O
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	if b1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	em = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(em)+112))
	G = m.T0[aM].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if G != 0 {
		goto aW
	}
	da = 0
	goto x
P:
	bZ = 0
	A = 105
	B = i
	C = bZ
	D = bZ
	goto d
ax:
	o = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if o != 0 {
		goto aV
	}
	goto P
D:
	*(*int32)(unsafe.Add(a, uint32(aL))) = bV + 1
	W = aL
	X = bW
	goto E
aX:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bT {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bT + 1
aY:
	aK = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741824 <= bU {
		W = aK
		X = ap
		goto E
	}
	bV = bU
	aL = aK
	bW = ap
	goto D
C:
	if V < 3 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ef = m.G1
	eg = m.G25
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, ef+122481, b)
	a = m.M
	goto P
aw:
	bP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bP == 2 {
		goto aX
	}
	V = bP
	goto C
aZ:
	bQ = 0
	if V < bQ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	bR = m.G1
	if V != 0 {
		goto a1
	}
	bS = 30144
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bR + bS
	ej = m.G25
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, bR+59132, b+16)
	a = m.M
a0:
	A = 105
	B = i
	C = bQ
	D = 0
	goto d
a1:
	bS = 122975
	goto a2
aW:
	Y = m.T0[aM].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if Y == 0 {
		da = 1
		goto x
	}
	b2 = 0
	en = m.T0[aM].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	eo = Fn7675(m, en)
	a = m.M
	if !(b2 <= eo) {
		av = 105
		ab = o
		aw = G
		ax = Y
		ay = 0
		az = b2
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		k = Y
		j = G
		goto h
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		k = Y
		j = G
		goto h
	}
	b5 = o
	b6 = Y
	b7 = G
	goto F
az:
	es = m.Env.PyObject_GetAttr(m, c, b8)
	a = m.M
	w = es
	goto aA
aB:
	et = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[221])))
	eu = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if cb == 0 {
		goto a3
	}
	ev = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, w, ca)
	a = m.M
	l = ev
a4:
	if l != 0 {
		goto a5
	}
	A = 106
	B = w
	C = k
	D = j
	goto d
a3:
	ew = m.Env.PyObject_GetAttr(m, w, ca)
	a = m.M
	l = ew
	goto a4
a5:
	cc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cc {
		goto Q
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cd
	if cd != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	ex = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ey = m.G20
	if ex != ey {
		goto a6
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ce <= aq {
		goto R
	}
	if aq <= ce>>1 {
		goto R
	}
	cf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cf {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cf + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aq + 1
	ez = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(ez+aq<<2))) = k
i:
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
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cl + 1
a8:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cm
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	as = m.Env.PyObject_VectorcallMethod(m, eE, b+104, int32(-2147483647), cm)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		goto T
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	if as != 0 {
		goto a9
	}
	c9 = 107
	goto z
a6:
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aN = 0
	ar = m.Env.PyObject_VectorcallMethod(m, eC, b+104, int32(-2147483646), aN)
	a = m.M
	if ar == aN {
		c6 = aN
		goto A
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ch {
		goto i
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ci
	if ci != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto i
R:
	cg = 0
	eA = m.Env.PyList_Append(m, l, k)
	a = m.M
	if cg <= eA {
		goto i
	}
	c6 = cg
	goto A
a9:
	cp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cp {
		goto U
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cq
	if cq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
U:
	g = k
	h = j
	goto B
as:
	eI = m.Env.PyObject_GetAttr(m, c, cr)
	a = m.M
	x = eI
	goto at
au:
	eJ = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[221])))
	eK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if cu == 0 {
		goto ba
	}
	eL = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, x, ct)
	a = m.M
	r = eL
bb:
	if r != 0 {
		goto bc
	}
	N = 109
	O = 0
	P = x
	Q = g
	R = h
	goto g
ba:
	eM = m.Env.PyObject_GetAttr(m, x, ct)
	a = m.M
	r = eM
	goto bb
bc:
	cv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cv {
		goto V
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cw
	if cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	eN = m.G31
	if r == eN {
		goto W
	}
	eO = m.G30
	if r == eO {
		goto W
	}
	eP = m.G5
	if r != eP {
		goto bd
	}
W:
	eQ = m.G31
	cy = base.B2i32(r == eQ)
be:
	cz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cz {
		goto X
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cA
	if cA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	eR = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[217])))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if cy == 0 {
		goto bf
	}
	if au == 0 {
		goto bg
	}
	eT = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	y = eT
bh:
	if y != 0 {
		goto bi
	}
	d = 110
	e = g
	f = h
	goto a
bd:
	cx = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= cx {
		cy = cx
		goto be
	}
	A = 109
	B = r
	C = g
	D = h
	goto d
bf:
	if au == 0 {
		goto bj
	}
	e1 = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	z = e1
bk:
	if z != 0 {
		goto bl
	}
	d = 111
	e = g
	f = h
	goto a
bg:
	eU = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	y = eU
	goto bh
bi:
	eV = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[221])))
	eW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if cC == 0 {
		goto bm
	}
	eX = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, y, cB)
	a = m.M
	s = eX
bn:
	if s != 0 {
		goto bo
	}
	aA = 110
	aB = y
	aC = g
	aD = h
	goto u
bm:
	eY = m.Env.PyObject_GetAttr(m, y, cB)
	a = m.M
	s = eY
	goto bn
bo:
	cD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cD {
		goto Y
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cE
	if cE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	cF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cF {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cF + 1
bp:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cG
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	cH = m.Env.PyObject_VectorcallMethod(m, e0, b+104, int32(-2147483647), cG)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cI {
		goto n
	}
	aO = cI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		cK = aO
		goto bq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cJ {
		goto n
	}
	cK = cJ
bq:
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cL
	if cL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if cH != 0 {
		ag = g
		ah = cH
		ai = h
		goto ah
	}
	d = 110
	e = g
	f = h
	goto a
bj:
	e2 = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	z = e2
	goto bk
bl:
	e3 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[224])))
	e4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if cN == 0 {
		goto br
	}
	e5 = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, z, cM)
	a = m.M
	t = e5
bs:
	if t != 0 {
		goto bt
	}
	A = 111
	B = z
	C = g
	D = h
	goto d
br:
	e6 = m.Env.PyObject_GetAttr(m, z, cM)
	a = m.M
	t = e6
	goto bs
bt:
	cO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cO {
		goto Z
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cP
	if cP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Z:
	e7 = m.G31
	if t == e7 {
		goto aa
	}
	e8 = m.G30
	if t == e8 {
		goto aa
	}
	e9 = m.G5
	if t != e9 {
		goto bu
	}
aa:
	fa = m.G31
	cS = base.B2i32(t == fa)
bv:
	cT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cT {
		goto ab
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cU
	if cU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	if cS != 0 {
		goto bw
	}
	cV = 112
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[229])))
	Z = Fn7547(m, fc)
	a = m.M
	if Z == 0 {
		d = cV
		e = g
		f = h
		goto a
	}
	aP = 0
	Fn7589(m, Z, aP, aP, aP)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cW {
		d = cV
		e = g
		f = h
		goto a
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cX
	cY = 112
	if cX == 0 {
		ac = cY
		ad = Z
		ae = g
		af = h
		goto e
	}
	d = cY
	e = g
	f = h
	goto a
bu:
	cQ = 0
	cR = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if cQ <= cR {
		cS = cR
		goto bv
	}
	aS = 111
	aT = t
	aU = cQ
	aV = g
	aW = h
	goto w
bw:
	cZ = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[225])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[226])))
	fe = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fd, aQ, fe)
	a = m.M
	if aa == 0 {
		goto bx
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c0 {
		L = aa
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = c0 + 1
	L = aa
ac:
	aR = 0
	Fn7589(m, L, aR, aR, aR)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if c3 <= 1073741823 {
		goto by
	}
	d = 114
	e = g
	f = h
	goto a
bx:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto ad
	}
	ff = m.G11
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, c1, fg)
	a = m.M
	if fh != 0 {
		goto bz
	}
	d = 114
	e = g
	f = h
	goto a
ad:
	c2 = Fn7558(m, aQ)
	a = m.M
	if c2 != 0 {
		L = c2
		goto ac
	}
	d = 114
	e = g
	f = h
	goto a
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
by:
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c4
	c5 = 114
	if c4 != 0 {
		d = c5
		e = g
		f = h
		goto a
	}
	ac = c5
	ad = L
	ae = g
	af = h
	goto e
aq:
	de = 122975
	goto ar
}
func Fn7689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, dX, b, dY, aW, aX, bq, dZ, d0, E, al, d1, d2, d3, am, br int32
	var c, d4, bs, d5, bt, d6, an, d7, d8, d9, bu, bv, ea, q, f, bw int32
	var eb, ec, ed, ee, bx, by, bz, bA, bB, bC, ef, bD, eg, bE, eh, ei int32
	var ej, ek, bF, aY, el, bG, em, bH, en, eo, y, ep, bI, eq, bJ, er int32
	var es, d, bK, bL, bM, et, eu, bN, aZ, ev, bO, bP, ew, ex, ey, ez int32
	var eA, eB, eC, eD, bQ, bR, eE, g, bS, bT, eF, bU, eG, bV, eH, eI int32
	var z, bW, eJ, bX, eK, bY, eL, eM, bZ, b0, b1, b2, b3, b4, b5, eN int32
	var b6, eO, b7, eP, eQ, A, b8, eR, b9, eS, ca, eT, eU, r, cb, cc int32
	var eV, cd, ce, eW, eX, eY, cf, eZ, cg, ao, ch, ci, cj, e0, ck, e1 int32
	var cl, e2, e3, B, e4, cm, e5, cn, e6, e7, s, a0, co, cp, cq, a1 int32
	var e8, e9, j, cr, a2, cs, ct, cu, cv, fa, fb, fc, a3, cw, cx, fd int32
	var a4, L, cy, a5, cz, t, a6, fe, a7, N, a8, cA, ff, u, cB, cC int32
	var cD, cE, cF, fg, fh, ap, cG, cH, cI, cJ, cK, fi, fj, cL, a9, cM int32
	var F, v, fk, cN, fl, cO, fm, fn, H, cP, cQ, fo, fp, cR, fq, cS int32
	var fr, fs, h, cT, ft, fu, cU, cV, cW, aq, fv, cX, fw, ar, ba, as int32
	var at, cY, e, O, au, x, C, fx, fy, cZ, fz, bb, c0, bc, c1, bd int32
	var c2, be, c3, c4, fA, fB, fC, c5, c6, fD, c7, fE, c8, fF, fG, fH int32
	var fI, c9, i, av, da, db, fJ, dc, fK, dd, fL, fM, D, bf, bg, fN int32
	var de, fO, df, fP, fQ, w, dg, dh, di, fR, fS, fT, aw, dj, bh, dk int32
	var dl, dm, dn, do, dp, dq, fU, fV, ax, dr, ds, dt, du, bi, dv, dw int32
	var ay, P, Q, R, dx, dy, dz, dA, dB, az, aA, aB, aC, aD, aE, bj int32
	var aF, bk, bl, bm, bn, bo, dC, dD, aG, aH, aI, aJ, aK, aL, dE, dF int32
	var S, T, U, V, W, aM, aN, aO, aP, aQ, aR, aS, dG, dH, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, dI, dJ, k, l, n, o int32
	var p, dK, aT, aU, dL, dM, dN, I, G, J, K, dO, dP, dQ, dR, aV int32
	var dS, dT, dU, aj, ak int32
	var fW, fX, fY, dV, dW int64
	var fZ, f0 float64
	_, _ = d3, d9
	bp = 0
	dX = m.G0
	b = dX - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	dY = m.G1
	fW = *(*int64)(unsafe.Add(a, uint32(dY)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fW
	if l3 == bp {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto b
	}
	if aW == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 73654
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 122975
	d7 = m.G10
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, an+122397, b)
	a = m.M
b:
	dU = m.G1
	Fn7555(m, dU+73530, 160, dU+695)
	a = m.M
	aj = b
	ak = 0
e:
	m.G0 = aj + 80
	return ak
y:
	f = 0
	if q != 0 {
		goto af
	}
	bw = 0
	k = bw
	l = b
	n = f
	o = 168
	p = bw
a:
	dK = m.G1
	Fn7555(m, dK+73530, o, dK+695)
	a = m.M
	I = k
	G = l
	J = n
	K = p
z:
	if K == 0 {
		goto j
	}
	dO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dO {
		goto j
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dP
	if dP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	if I == 0 {
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dQ {
		goto k
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dR
	if dR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	aV = *(*int32)(unsafe.Add(a, uint32(G)+60))
	if aV == 0 {
		aj = G
		ak = J
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dS {
		aj = G
		ak = J
		goto e
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dT
	if dT != 0 {
		aj = G
		ak = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	aj = G
	ak = J
	goto e
ag:
	ea = m.Env.PyObject_GetAttr(m, c, bs)
	a = m.M
	q = ea
	goto y
ah:
	if E == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
l:
	d4 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[216])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bt == 0 {
		goto ag
	}
	d6 = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, c, bs)
	a = m.M
	q = d6
	goto y
w:
	if l2 != 1 {
		goto ae
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < br {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = br + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	c = am
	goto l
x:
	dZ = m.G1
	d0 = Fn7665(m, l3, l1+l2<<2, b+64, b+60, l2, aW, dZ+73654)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if d0 < 0 {
		goto ah
	}
	if l2 != 0 {
		c = E
		goto l
	}
	if E != 0 {
		c = E
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al + 73654
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al + 122975
	d1 = m.G10
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, al+122397, b+32)
	a = m.M
	goto b
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bq {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bq + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	goto x
m:
	dL = m.G5
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < dM {
		I = aT
		G = b
		J = dL
		K = aU
		goto z
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = dM + 1
	I = aT
	G = b
	J = dN
	K = aU
	goto z
af:
	eb = m.G31
	if q == eb {
		goto A
	}
	ec = m.G30
	if q == ec {
		goto A
	}
	ed = m.G5
	if q != ed {
		goto ak
	}
A:
	ee = m.G31
	bz = base.B2i32(q == ee)
al:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		goto B
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	bC = 0
	if bz != 0 {
		aT = bC
		aU = bC
		goto m
	}
	ef = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[216])))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(eg)+76))
	if bE == 0 {
		goto am
	}
	eh = m.G31
	ei = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, c, bD, eh)
	a = m.M
	bF = ei
an:
	aY = 0
	if aY <= bF {
		goto ao
	}
	k = aY
	l = b
	n = f
	o = 169
	p = 0
	goto a
n:
	dI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dI {
		k = ad
		l = ae
		n = ag
		o = ah
		p = ai
		goto a
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dJ
	if dJ != 0 {
		k = ad
		l = ae
		n = ag
		o = ah
		p = ai
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	k = ad
	l = ae
	n = ag
	o = ah
	p = ai
	goto a
f:
	if Z == 0 {
		k = X
		l = Y
		n = aa
		o = ab
		p = ac
		goto a
	}
	ad = X
	ae = Y
	af = Z
	ag = aa
	ah = ab
	ai = ac
	goto n
C:
	dG = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dG {
		X = aM
		Y = aN
		Z = aO
		aa = aQ
		ab = aR
		ac = aS
		goto f
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dH
	if dH != 0 {
		X = aM
		Y = aN
		Z = aO
		aa = aQ
		ab = aR
		ac = aS
		goto f
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	X = aM
	Y = aN
	Z = aO
	aa = aQ
	ab = aR
	ac = aS
	goto f
g:
	if U == 0 {
		X = S
		Y = b
		Z = T
		aa = f
		ab = V
		ac = W
		goto f
	}
	aM = S
	aN = b
	aO = T
	aP = U
	aQ = f
	aR = V
	aS = W
	goto C
D:
	dE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dE {
		S = aG
		T = aH
		U = aJ
		V = aK
		W = aL
		goto g
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dF
	if dF != 0 {
		S = aG
		T = aH
		U = aJ
		V = aK
		W = aL
		goto g
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	S = aG
	T = aH
	U = aJ
	V = aK
	W = aL
	goto g
E:
	dC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dC {
		goto F
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dD
	if dD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
F:
	if bl == 0 {
		S = bj
		T = bk
		U = bm
		V = bn
		W = bo
		goto g
	}
	aG = bj
	aH = bk
	aI = bl
	aJ = bm
	aK = bn
	aL = bo
	goto D
h:
	bj = az
	aF = aA
	bk = aB
	bl = aC
	bm = 0
	bn = aD
	bo = aE
	goto E
G:
	dB = 0
	az = dx
	aA = dy
	aB = dB
	aC = dB
	aD = dz
	aE = dA
	goto h
c:
	dx = 0
	dy = P
	dz = Q
	dA = R
	goto G
ak:
	bx = 0
	by = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if bx <= by {
		bz = by
		goto al
	}
	P = q
	Q = 168
	R = bx
	goto c
am:
	ej = m.G31
	ek = m.Env.PyObject_SetAttr(m, c, bD, ej)
	a = m.M
	bF = ek
	goto an
ao:
	el = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[217])))
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bH == 0 {
		goto ap
	}
	en = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, c, bG)
	a = m.M
	y = en
aq:
	if y != 0 {
		goto ar
	}
	k = aY
	l = b
	n = f
	o = 170
	p = 0
	goto a
ap:
	eo = m.Env.PyObject_GetAttr(m, c, bG)
	a = m.M
	y = eo
	goto aq
ar:
	ep = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[230])))
	eq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bJ == 0 {
		goto as
	}
	er = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, y, bI)
	a = m.M
	d = er
at:
	if d != 0 {
		goto au
	}
	P = y
	Q = 170
	R = 0
	goto c
as:
	es = m.Env.PyObject_GetAttr(m, y, bI)
	a = m.M
	d = es
	goto at
au:
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	et = m.G36
	eu = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[231])))
	if bM != et {
		goto av
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aZ&1 == 0 {
		goto aw
	}
	ev = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	g = ev
d:
	if g != 0 {
		goto ax
	}
	dv = d
	dw = 170
ay:
	ay = 0
	aG = ay
	aH = ay
	aI = dv
	aJ = ay
	aK = dw
	aL = ay
	goto D
az:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bO != 0 {
		goto aA
	}
	bR = bQ
aB:
	eE = m.Env.PyLong_FromLong(m, bR+-1)
	a = m.M
	g = eE
	goto d
av:
	eB = m.G35
	if bM != eB {
		goto aC
	}
	fZ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	eC = m.Env.PyFloat_FromDouble(m, base.F64_add(fZ, float64(-1)))
	a = m.M
	g = eC
	goto d
aw:
	bO = aZ & 2
	bP = int32(uint32(aZ) >> 3)
	if bP == 1 {
		goto az
	}
	if bP != 2 {
		goto aD
	}
	fX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	fY = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	dV = fX<<30 | fY
	if bO != 0 {
		goto aE
	}
	dW = dV
aF:
	ew = m.Env.PyLong_FromLongLong(m, dW+-1)
	a = m.M
	g = ew
	goto d
aD:
	ex = m.G36
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+48))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	eA = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, d, bN)
	a = m.M
	g = eA
	goto d
aE:
	dW = 0 - dV
	goto aF
aC:
	eD = m.Env.PyNumber_InPlaceSubtract(m, d, bN)
	a = m.M
	g = eD
	goto d
aA:
	bR = 0 - bQ
	goto aB
ax:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto I
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	eF = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[217])))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if bV == 0 {
		goto aG
	}
	eH = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, c, bU)
	a = m.M
	z = eH
aH:
	bW = 170
	if z != 0 {
		goto aI
	}
	P = g
	Q = bW
	R = 0
	goto c
aG:
	eI = m.Env.PyObject_GetAttr(m, c, bU)
	a = m.M
	z = eI
	goto aH
aI:
	eJ = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[230])))
	eK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eK)+76))
	if bY == 0 {
		goto aJ
	}
	eL = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, z, bX, g)
	a = m.M
	bZ = eL
aK:
	b0 = 0
	if b0 <= bZ {
		goto aL
	}
	b1 = 0
	az = b1
	aA = g
	aB = b1
	aC = z
	aD = bW
	aE = b0
	goto h
aJ:
	eM = m.Env.PyObject_SetAttr(m, z, bX, g)
	a = m.M
	bZ = eM
	goto aK
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		goto J
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b4 {
		goto K
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b5
	if b5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	eN = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[217])))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if b7 == 0 {
		goto aM
	}
	eP = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, c, b6)
	a = m.M
	A = eP
aN:
	if A != 0 {
		goto aO
	}
	b8 = 0
	k = b8
	l = b
	n = f
	o = 171
	p = b8
	goto a
aM:
	eQ = m.Env.PyObject_GetAttr(m, c, b6)
	a = m.M
	A = eQ
	goto aN
aO:
	eR = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[230])))
	eS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if ca == 0 {
		goto aP
	}
	eT = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, A, b9)
	a = m.M
	r = eT
aQ:
	if r != 0 {
		goto aR
	}
	dv = A
	dw = 171
	goto ay
aP:
	eU = m.Env.PyObject_GetAttr(m, A, b9)
	a = m.M
	r = eU
	goto aQ
aR:
	cb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cb {
		goto L
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cc
	if cc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	eV = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[232])))
	if r != cd {
		goto aS
	}
	ao = 1
o:
	ch = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ch {
		goto M
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ci
	if ci != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	if ao != 0 {
		goto aT
	}
	cj = 0
	F = cj
	v = cj
aU:
	fk = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[233])))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fl)+72))
	if cO == 0 {
		goto aV
	}
	fm = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, c, cN)
	a = m.M
	H = fm
aW:
	if H != 0 {
		goto aX
	}
	k = F
	l = b
	n = f
	o = 176
	p = v
	goto a
aS:
	ce = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eW = m.G36
	if ce == eW {
		eX = *(*int32)(unsafe.Add(a, uint32(r)+8))
		ao = eX & 1
		goto o
	}
	eY = m.G35
	if ce == eY {
		f0 = *(*float64)(unsafe.Add(a, uint32(r)+8))
		ao = base.F64_eq(f0, float64(0))
		goto o
	}
	cf = 0
	eZ = m.Env.PyObject_RichCompare(m, r, cd, int32(2))
	a = m.M
	cg = Fn7690(m, eZ)
	a = m.M
	if cf <= cg {
		ao = cg
		goto o
	}
	P = r
	Q = 171
	R = cf
	goto c
aT:
	e0 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[217])))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if cl == 0 {
		goto aY
	}
	e2 = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, c, ck)
	a = m.M
	B = e2
aZ:
	if B != 0 {
		goto a0
	}
	cv = 0
a1:
	k = cv
	l = b
	n = f
	o = 172
	p = 0
	goto a
aY:
	e3 = m.Env.PyObject_GetAttr(m, c, ck)
	a = m.M
	B = e3
	goto aZ
a2:
	fa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fb = m.G20
	if fa != fb {
		goto N
	}
	fc = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, j)
	a = m.M
	if fc == 0 {
		goto N
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a3 <= 1073741823 {
		goto a3
	}
	t = j
	a6 = a3
O:
	fe = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 1 <= fe {
		goto a4
	}
	cL = 0
	a9 = a6
a5:
	if 1073741823 < a9 {
		goto P
	}
	cM = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cM
	if cM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	F = cL
	v = t
	goto aU
a0:
	e4 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[218])))
	e5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if cn == 0 {
		goto a6
	}
	e6 = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, B, cm)
	a = m.M
	s = e6
a7:
	if s != 0 {
		goto a8
	}
	a0 = 0
	aM = a0
	aN = b
	aO = a0
	aP = B
	aQ = f
	aR = 172
	aS = a0
	goto C
a6:
	e7 = m.Env.PyObject_GetAttr(m, B, cm)
	a = m.M
	s = e7
	goto a7
a8:
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < co {
		goto Q
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cp
	if cp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	cq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cq {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cq + 1
a9:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	j = m.Env.PyObject_VectorcallMethod(m, e9, b+64, int32(-2147483647), a1)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cr {
		goto p
	}
	a2 = cr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		ct = a2
		goto ba
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cs {
		goto p
	}
	ct = cs
ba:
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cu
	if cu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if j != 0 {
		goto a2
	}
	cv = a1
	goto a1
R:
	if 1073741823 < a4 {
		goto S
	}
	cy = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cy
	if cy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	a5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a5 {
		t = L
		a6 = a5
		goto O
	}
	cz = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = cz
	t = L
	a6 = cz
	goto O
N:
	cx = m.Env.PySequence_List(m, j)
	a = m.M
	if cx != 0 {
		goto bb
	}
	P = j
	Q = 172
	R = 0
	goto c
a3:
	cw = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cw
	a4 = cw
	L = j
	goto R
bb:
	fd = *(*int32)(unsafe.Add(a, uint32(j)))
	a4 = fd
	L = cx
	goto R
a4:
	a7 = 0
	N = a7
	a8 = a7
	cA = a7
bc:
	ff = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = *(*int32)(unsafe.Add(a, uint32(ff+a8)))
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cB {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cB + 1
bd:
	if N == 0 {
		goto q
	}
	cC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cC {
		goto q
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cD
	if cD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cE {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cE + 1
be:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cF
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	ap = m.Env.PyObject_VectorcallMethod(m, fh, b+64, int32(-2147483647), cF)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cG {
		goto T
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cH
	if cH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	if ap != 0 {
		goto bf
	}
	ad = u
	ae = b
	af = t
	ag = f
	ah = 174
	ai = t
	goto n
bg:
	fj = *(*int32)(unsafe.Add(a, uint32(t)))
	cL = u
	a9 = fj
	goto a5
bf:
	cI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cI {
		goto U
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cJ
	if cJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
U:
	cK = cA + 1
	fi = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if cK < fi {
		N = u
		a8 = a8 + 4
		cA = cK
		goto bc
	}
	goto bg
aV:
	fn = m.Env.PyObject_GetAttr(m, c, cN)
	a = m.M
	H = fn
	goto aW
aX:
	cP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cP {
		goto V
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cQ
	if cQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	fo = m.G5
	if H == fo {
		aT = F
		aU = v
		goto m
	}
	fp = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[233])))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cS == 0 {
		goto bh
	}
	fr = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, c, cR)
	a = m.M
	h = fr
bi:
	if h != 0 {
		goto bj
	}
	k = F
	l = b
	n = f
	o = 177
	p = v
	goto a
bh:
	fs = m.Env.PyObject_GetAttr(m, c, cR)
	a = m.M
	h = fs
	goto bi
bj:
	cT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ft = m.G20
	if cT == ft {
		goto bk
	}
	fu = m.G21
	if cT != fu {
		goto bl
	}
bk:
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	if cU <= 1073741823 {
		goto bm
	}
	e = h
	O = 0
	au = 0
r:
	x = F
	C = au
s:
	if O != 0 {
		goto bn
	}
	fx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fy = m.G20
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fx != fy {
		goto bo
	}
	if cZ <= C {
		goto i
	}
	fz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(fz+C<<2)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if c0 < 1073741824 {
		bd = bb
		c2 = c0
		goto W
	}
	be = bb
X:
	i = be
	av = C + 1
bp:
	if x == 0 {
		goto t
	}
	da = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < da {
		goto t
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = db
	if db != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	fJ = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[217])))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if dd == 0 {
		goto bq
	}
	fL = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	D = fL
br:
	bf = 178
	bg = 0
	if D == bg {
		bi = bf
		goto u
	}
	fN = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[235])))
	fO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	df = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if df == 0 {
		goto bs
	}
	fP = m.T0[df].(func(*base.Module, int32, int32) int32)(m, D, de)
	a = m.M
	w = fP
bt:
	if w != 0 {
		goto bu
	}
	bj = i
	aF = e
	bk = 0
	bl = bg
	bm = D
	bn = bf
	bo = v
	goto E
Y:
	if 1073741823 < ba {
		e = ar
		O = as
		au = at
		goto r
	}
	cY = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cY
	if cY != 0 {
		e = ar
		O = as
		au = at
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = ar
	O = as
	au = at
	goto r
bl:
	aq = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aq != 0 {
		goto bv
	}
	ad = F
	ae = b
	af = h
	ag = f
	ah = 177
	ai = v
	goto n
bm:
	cV = cU + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cV
	cW = 0
	ar = h
	ba = cV
	as = cW
	at = cW
	goto Y
bv:
	fv = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(fv)+112))
	if cX == 0 {
		az = F
		aA = aq
		aB = h
		aC = 0
		aD = 177
		aE = v
		goto h
	}
	fw = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = aq
	ba = fw
	as = cX
	at = -1
	goto Y
bw:
	az = i
	aA = e
	aB = 0
	aC = bg
	aD = bi
	aE = v
	goto h
i:
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c5 {
		goto Z
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c6
	if c6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	fD = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[233])))
	fE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fE)+76))
	if c8 == 0 {
		goto bx
	}
	fF = m.G5
	fG = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, c, c7, fF)
	a = m.M
	c9 = fG
by:
	if 0 <= c9 {
		aT = x
		aU = v
		goto m
	}
	k = x
	l = b
	n = f
	o = 181
	p = v
	goto a
bn:
	c3 = m.T0[O].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if c3 != 0 {
		i = c3
		av = C
		goto bp
	}
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto i
	}
	fA = m.G22
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = Fn7590(m, c4, fB)
	a = m.M
	if fC != 0 {
		goto bz
	}
	dx = x
	dy = e
	dz = 177
	dA = v
	goto G
W:
	*(*int32)(unsafe.Add(a, uint32(bd))) = c2 + 1
	be = bd
	goto X
bo:
	if cZ <= C {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e+16+C<<2)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < c1 {
		be = bc
		goto X
	}
	bd = bc
	c2 = c1
	goto W
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bx:
	fH = m.G5
	fI = m.Env.PyObject_SetAttr(m, c, c7, fH)
	a = m.M
	c9 = fI
	goto by
bq:
	fM = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	D = fM
	goto br
u:
	goto bw
bs:
	fQ = m.Env.PyObject_GetAttr(m, D, de)
	a = m.M
	w = fQ
	goto bt
bu:
	dg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dg {
		goto aa
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dh
	if dh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	di = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < di {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = di + 1
bA:
	fR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	aw = m.Env.PyObject_VectorcallMethod(m, fT, b+64, int32(-2147483645), int32(0))
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dj {
		goto v
	}
	bh = dj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		dl = bh
		goto bB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dk {
		goto v
	}
	dl = dk
bB:
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dm
	if dm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if aw == 0 {
		bi = bf
		goto u
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dn {
		goto ab
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = do
	if do != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ab:
	dp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dp {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dp + 1
bC:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dq
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ax = m.Env.PyObject_VectorcallMethod(m, fV, b+64, int32(-2147483647), dq)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto ac
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ac:
	if ax == 0 {
		bi = 179
		goto u
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dt {
		x = i
		C = av
		goto s
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = du
	if du != 0 {
		x = i
		C = av
		goto s
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	x = i
	C = av
	goto s
}
func Fn9456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aG, cC, c, d, cD, cE, aH, cF, cG, cH, r, cI, cJ, cK, cL, aI int32
	var aJ, aK, aa, cM, cN, H, cO, cP, s, ab, aL, aM, t, cQ, cR, cS int32
	var cT, aN, aO, ac, cU, cV, I, cW, cX, u, ad, aP, aQ, cY, v, aR int32
	var aS, cZ, c0, c1, c2, aT, ae, af, c3, c4, J, c5, c6, w, ag, aU int32
	var aV, x, c7, c8, c9, da, aW, aX, ah, db, dc, K, dd, de, y, ai int32
	var aY, aZ, df, dg, aj, dh, di, L, dj, dk, z, ak, a0, a1, dl, dm int32
	var al, dn, do, N, dp, dq, A, am, a2, a3, k, an, a4, dr, a5, ds int32
	var a6, a7, a8, ao, a9, dt, j, du, dv, ap, aq, ba, bb, bc, bd, l int32
	var B, be, bf, ar, bg, bh, bi, bj, bk, dw, bl, dx, dy, dz, bm, as int32
	var dA, bn, dB, dC, f, dD, dE, dF, dG, bo, bp, bq, br, dH, bs, dI int32
	var O, dJ, dK, dL, bt, n, dM, dN, bu, P, Q, bv, bw, bx, by, at int32
	var bz, bA, o, bB, dO, dP, dQ, dR, R, bC, bD, bE, bF, dS, bG, au int32
	var dT, bH, dU, dV, g, av, dW, C, dX, dY, aw, ax, bI, bJ, bK, bL int32
	var p, D, bM, bN, dZ, d0, d1, d2, d3, E, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, d4, S, bX, bY, ay, d5, bZ, az, d6, b0, d7, d8, e int32
	var T, d9, ea, eb, ec, b1, b2, b3, b4, ed, ee, b5, ef, aA, eg, F int32
	var b6, b7, eh, ei, ej, b8, b9, ca, h, ek, cb, el, cc, em, en, i int32
	var U, cd, eo, ep, aB, aC, ce, cf, cg, ch, G, q, ci, cj, eq, er int32
	var es, et, ck, V, cl, cm, cn, co, cp, cq, W, aD, cr, eu, cs, aE int32
	var ct, ev, cu, X, cv, cw, aF, cx, Y, Z, cy, cz, b, ew, cA, ex int32
	var cB int32
	var ey float64
	var ez, eA int64
	aG = 0
	cC = m.G0
	c = cC - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aG
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cD {
	case 0:
		goto K
	case 1:
		goto L
	default:
		cB = aG
	}
M:
	m.G0 = c + 48
	return cB
j:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cB = ex
	goto M
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8975(m, l0)
	a = m.M
	goto j
a:
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ew == 0 {
		goto b
	}
	cA = m.G1
	Fn9279(m)
	a = m.M
	Fn8947(m, cA+91886, b, cA+918)
	a = m.M
	goto b
k:
	cy = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cy {
		b = Z
		goto a
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cz
	if cz != 0 {
		b = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	b = Z
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ay
	d5 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[238])))
	az = *(*int32)(unsafe.Add(a, uint32(d)+48))
	d6 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if b0 == 0 {
		goto N
	}
	d7 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, az, bZ)
	a = m.M
	e = d7
O:
	T = 1825
	if e == 0 {
		b = T
		goto a
	}
	d9 = m.G31
	if e == d9 {
		goto l
	}
	ea = m.G30
	if e == ea {
		goto l
	}
	eb = m.G5
	if e != eb {
		goto P
	}
l:
	ec = m.G31
	b2 = base.B2i32(e == ec)
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if b2 == 0 {
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ee = m.G5
	if ed == ee {
		goto c
	}
	b5 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[240])))
	aA = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[241])))
	eg = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aA, eg)
	a = m.M
	if F == 0 {
		goto R
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b6 {
		h = F
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = b6 + 1
	h = F
n:
	ek = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[242])))
	el = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if cc == 0 {
		goto S
	}
	em = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, h, cb)
	a = m.M
	i = em
T:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto U
	}
	if 1073741823 < U {
		goto o
	}
	cd = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cd
	if cd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	eo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ep = m.G43
	if eo == ep {
		goto V
	}
	G = i
	q = 0
	ci = c | 4
	cj = -2147483645
W:
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	eq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = er
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = et
	ck = 0
	V = Fn8957(m, G, ci, cj, ck)
	a = m.M
	if q == ck {
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cl {
		goto f
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cm
	if cm != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	cn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cn {
		goto p
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = co
	if co != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	if V != 0 {
		goto X
	}
	b = 1826
	goto a
q:
	if aK == 0 {
		goto Y
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cN
	H = 1802
	cO = m.G25
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	s = Fn8957(m, cP, c+4, -2147483647, aa)
	a = m.M
	if s == aa {
		b = H
		goto a
	}
	ab = 0
	Fn8996(m, s, ab, ab, ab)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		b = H
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		b = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = H
	goto a
L:
	if l2 != 0 {
		goto Z
	}
	b = 1822
	goto a
K:
	cE = m.G5
	if l2 == cE {
		goto aa
	}
	aH = 1795
	if l2 == 0 {
		b = aH
		goto a
	}
	cF = m.G1
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	m.Env.PyErr_SetString(m, cH, cF+77816)
	a = m.M
	b = aH
	goto a
aa:
	r = *(*int32)(unsafe.Add(a, uint32(d)+76))
	cI = m.G31
	if r == cI {
		goto r
	}
	cJ = m.G30
	if r == cJ {
		goto r
	}
	cK = m.G5
	if r != cK {
		goto ab
	}
r:
	cL = m.G31
	aK = base.B2i32(r == cL)
	goto q
ab:
	aI = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= aI {
		aK = aI
		goto q
	}
	b = 1801
	goto a
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aJ {
		ay = l2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aJ + 1
	ay = l2
	goto e
Y:
	t = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cQ = m.G31
	if t == cQ {
		goto s
	}
	cR = m.G30
	if t == cR {
		goto s
	}
	cS = m.G5
	if t != cS {
		goto ac
	}
s:
	cT = m.G31
	aO = base.B2i32(t == cT)
ad:
	if aO == 0 {
		goto ae
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cV
	I = 1804
	cW = m.G25
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	u = Fn8957(m, cX, c+4, -2147483647, ac)
	a = m.M
	if u == ac {
		b = I
		goto a
	}
	ad = 0
	Fn8996(m, u, ad, ad, ad)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		b = I
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		b = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	b = I
	goto a
ac:
	aN = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= aN {
		aO = aN
		goto ad
	}
	b = 1803
	goto a
ae:
	cY = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[237])))
	if v == aR {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cZ = m.G36
	if aS != cZ {
		goto af
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ae = (c0 ^ -1) & 1
u:
	if ae == 0 {
		goto t
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c4
	J = 1806
	c5 = m.G25
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	w = Fn8957(m, c6, c+4, -2147483647, af)
	a = m.M
	if w == af {
		b = J
		goto a
	}
	ag = 0
	Fn8996(m, w, ag, ag, ag)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		b = J
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		b = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	b = J
	goto a
t:
	x = *(*int32)(unsafe.Add(a, uint32(d)+68))
	c7 = m.G31
	if x == c7 {
		goto v
	}
	c8 = m.G30
	if x == c8 {
		goto v
	}
	c9 = m.G5
	if x != c9 {
		goto ag
	}
v:
	da = m.G31
	aX = base.B2i32(x == da)
ah:
	if aX == 0 {
		goto ai
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dc
	K = 1808
	dd = m.G25
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	y = Fn8957(m, de, c+4, -2147483647, ah)
	a = m.M
	if y == ah {
		b = K
		goto a
	}
	ai = 0
	Fn8996(m, y, ai, ai, ai)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		b = K
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		b = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	b = K
	goto a
af:
	c1 = m.G35
	if aS == c1 {
		ey = *(*float64)(unsafe.Add(a, uint32(v)+8))
		ae = base.F64_ne(ey, float64(0))
		goto u
	}
	c2 = m.Env.PyObject_RichCompare(m, v, aR, int32(3))
	a = m.M
	aT = Fn9258(m, c2)
	a = m.M
	if 0 <= aT {
		ae = aT
		goto u
	}
	b = 1805
	goto a
ag:
	aW = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if 0 <= aW {
		aX = aW
		goto ah
	}
	b = 1807
	goto a
ai:
	df = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dg = m.G5
	if df == dg {
		goto aj
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = di
	L = 1810
	dj = m.G25
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	z = Fn8957(m, dk, c+4, -2147483647, aj)
	a = m.M
	if z == aj {
		b = L
		goto a
	}
	ak = 0
	Fn8996(m, z, ak, ak, ak)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		b = L
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		b = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	b = L
	goto a
aj:
	dl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dm = m.G5
	if dl == dm {
		goto ak
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = do
	N = 1812
	dp = m.G25
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	A = Fn8957(m, dq, c+4, -2147483647, al)
	a = m.M
	if A == al {
		b = N
		goto a
	}
	am = 0
	Fn8996(m, A, am, am, am)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		b = N
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		b = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	b = N
	goto a
ak:
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k == 0 {
		b = 1814
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a4 {
		a5 = an
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a4 + 1
	dr = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a5 = dr
al:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = a5
	ds = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a6 = m.Env.PyNumber_Add(m, k, ds)
	a = m.M
	if a6 == 0 {
		Y = k
		Z = 1814
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a6
	ao = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a9 {
		j = ao
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a9 + 1
	dt = *(*int32)(unsafe.Add(a, uint32(d)+44))
	j = dt
am:
	du = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dv = m.G43
	if du == dv {
		goto an
	}
	l = 0
	B = j
	be = c + 4
	bf = -2147483648
ao:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	bg = Fn8957(m, B, be, bf, ar)
	a = m.M
	if l == ar {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto x
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	if bg != 0 {
		goto ap
	}
	b = 1815
	goto a
an:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ba {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ba + 1
aq:
	bb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bb {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bb + 1
ar:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	l = aq
	B = ap
	be = c
	bf = 1
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bg
	dw = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < bl {
		goto as
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = bl + 1
as:
	dy = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dy
	dz = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[238])))
	as = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dA = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bn == 0 {
		goto at
	}
	dB = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, as, bm)
	a = m.M
	f = dB
au:
	if f != 0 {
		goto av
	}
	b = 1817
	goto a
at:
	dC = m.Env.PyObject_GetAttr(m, as, bm)
	a = m.M
	f = dC
	goto au
av:
	dD = m.G31
	if f == dD {
		goto z
	}
	dE = m.G30
	if f == dE {
		goto z
	}
	dF = m.G5
	if f != dF {
		goto aw
	}
z:
	dG = m.G31
	bp = base.B2i32(f == dG)
ax:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto A
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if bp == 0 {
		goto d
	}
	dH = m.G1
	bs = 1820
	dI = *(*int32)(unsafe.Add(a, uint32(d)+36))
	O = m.Env.PyObject_Repr(m, dI)
	a = m.M
	if O == 0 {
		b = bs
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[250])))
	dK = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dL = m.G17
	if dK == dL {
		n = O
		goto ay
	}
	bt = Fn9299(m, O, dJ)
	a = m.M
	if bt == 0 {
		b = bs
		goto a
	}
	n = bt
ay:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[251])))
	bu = m.Env.PyUnicode_Concat(m, dN, n)
	a = m.M
	if bu != 0 {
		goto az
	}
	P = n
	Q = 1820
aA:
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bv {
		b = Q
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bw
	if bw != 0 {
		b = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	b = Q
	goto a
d:
	dS = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[239])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dT = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bH == 0 {
		goto aB
	}
	dU = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, au, bG)
	a = m.M
	g = dU
aC:
	av = 1822
	if g == 0 {
		b = av
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	C = m.Env.PyDict_Copy(m, dW)
	a = m.M
	if C != 0 {
		goto aD
	}
	Y = g
	Z = 1824
	goto k
az:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bx {
		goto B
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = by
	if by != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bu
	bz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bz {
		goto C
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bA
	if bA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
C:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bB + 1
aE:
	dO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dP
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dO
	ez = *(*int64)(unsafe.Add(a, uint32(d)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ez
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	R = m.Env.PyObject_VectorcallMethod(m, dR, c, int32(-2147483643), int32(0))
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bC {
		goto D
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bD
	if bD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	if R != 0 {
		goto aF
	}
	b = 1821
	goto a
aw:
	bo = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bo {
		bp = bo
		goto ax
	}
	P = f
	Q = 1817
	goto aA
aF:
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
aB:
	dV = m.Env.PyObject_GetAttr(m, au, bG)
	a = m.M
	g = dV
	goto aC
aD:
	dX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dY = m.G43
	if dX == dY {
		goto aG
	}
	p = 0
	D = g
	bM = c | 4
	bN = -2147483641
aH:
	dZ = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dZ
	eA = *(*int64)(unsafe.Add(a, uint32(d)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eA
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d0
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d3
	E = m.Env.PyObject_VectorcallDict(m, D, bM, bN, C)
	a = m.M
	if p == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bQ {
		goto E
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bR
	if bR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bS {
		goto F
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	if E == 0 {
		b = av
		goto a
	}
	bU = Fn9287(m, l0, E, c+44)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bV {
		goto G
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bW
	if bW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	if bU == 1 {
		goto aI
	}
	if bU != 0 {
		b = av
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	ay = d4
	goto e
aG:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bI {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bI + 1
aJ:
	bJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bJ {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bJ + 1
aK:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	p = ax
	D = aw
	bM = c
	bN = 8
	goto aH
aI:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		goto i
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bY
	if bY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
N:
	d8 = m.Env.PyObject_GetAttr(m, az, bZ)
	a = m.M
	e = d8
	goto O
U:
	aF = 1826
	if 1073741823 < U {
		b = aF
		goto a
	}
	cx = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	if cx != 0 {
		b = aF
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = aF
	goto a
c:
	W = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if W != 0 {
		goto aL
	}
	b = 1827
	goto a
aM:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		b = T
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		b = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = T
	goto a
P:
	b1 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if b1 < 0 {
		goto aM
	}
	b2 = b1
	goto Q
R:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto I
	}
	eh = m.G11
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, b7, ei)
	a = m.M
	if ej != 0 {
		goto aN
	}
	b = 1826
	goto a
I:
	b8 = Fn8967(m, aA)
	a = m.M
	if b8 != 0 {
		h = b8
		goto n
	}
	b = 1826
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
S:
	en = m.Env.PyObject_GetAttr(m, h, cb)
	a = m.M
	i = en
	goto T
V:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ce {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ce + 1
aO:
	cf = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cf {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cf + 1
aP:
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
	G = aB
	q = aC
	ci = c
	cj = 4
	goto W
X:
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cp {
		goto c
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cq
	if cq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto c
aL:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cr = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cr {
		cs = aD
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cr + 1
	eu = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cs = eu
aQ:
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = cs
	aE = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ct = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ct {
		cu = aE
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ct + 1
	ev = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cu = ev
aR:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = cu
	X = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = W
	if X == 0 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cv {
		goto b
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cw
	if cw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto b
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
	eX = *(*int64)(unsafe.Add(a, uint32(cY)+uint32(_consts[253])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X + 73654
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X + 122975
	c7 = m.G10
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, X+122397, b+16)
	a = m.M
c:
	cW = m.G1
	Fn9575(m, cW+72947, 99, cW+1036)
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
	Fn9575(m, cR+72947, D, cR+1036)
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
	aB = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[254])))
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
	c0 = Fn9685(m, l3, l1+l2<<2, b+80, ak, b+76, l2, ai, cZ+73654, ak)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V + 73654
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V + 122975
	c1 = m.G10
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, V+122397, b+48)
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
	aN = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[254])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[255])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aU + 26310
	dq = m.G4
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, aU+122618, b)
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
	aW = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[256])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[257])))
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
	co = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[257])))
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
	bi = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[258])))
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
	bm = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[259])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[258])))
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
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[260])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[257])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[261])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[262])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[258])))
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
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[263])))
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
	bP = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[264])))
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
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[265])))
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
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[266])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[267])))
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
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[268])))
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
func Fn9993(m *base.Module) int32 {
	a := m.M
	var a8, b, ad, c, B, a9, ba, bb, bc, bd, ae, d, be, bf, bg, bh int32
	var bi, bj, bk, bl, af, C, bm, bn, bo, bp, bq, ag, g, br, bs, ah int32
	var bt, bu, bv, bw, ai, o, bx, by, bz, bA, bB, bC, aj, e, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, ak, h, bL, bM, bN, bO, bP, bQ, bR, al int32
	var D, bS, bT, bU, bV, bW, am, p, bX, bY, bZ, b0, b1, b2, an, E int32
	var b3, b4, b5, b6, b7, ao, q, b8, b9, ca, cb, cc, cd, ap, r, ce int32
	var cf, cg, ch, ci, cj, aq, F, ck, cl, cm, cn, co, ar, as, Z, cp int32
	var cq, cr, cs, at, G, ct, cu, cv, cw, cx, au, H, cy, cz, cA, cB int32
	var cC, av, aw, aa, cD, cE, cF, cG, ax, I, cH, cI, cJ, cK, cL, ay int32
	var J, cM, cN, cO, cP, cQ, az, K, cR, cS, cT, cU, cV, aA, i, cW int32
	var cX, cY, cZ, c0, c1, c2, aB, L, c3, c4, c5, c6, c7, aC, N, c8 int32
	var c9, da, db, dc, aD, s, dd, de, df, dg, dh, di, aE, O, dj, dk int32
	var dl, dm, dn, aF, j, do, dp, dq, dr, ds, dt, du, aG, P, dv, dw int32
	var dx, dy, dz, aH, t, dA, dB, dC, dD, dE, dF, aI, Q, dG, dH, dI int32
	var dJ, dK, aJ, u, dL, dM, dN, dO, dP, dQ, aK, k, dR, dS, dT, dU int32
	var dV, dW, dX, aL, v, dY, dZ, d0, d1, d2, d3, aM, f, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, aN, R, ec, ed, ee, ef, eg, aO, w, eh, ei int32
	var ej, ek, el, em, aP, l, en, eo, ep, eq, er, es, et, aQ, x, eu int32
	var aR, ev, ew, ex, ey, aS, S, ez, eA, eB, eC, eD, aT, y, eE, eF int32
	var eG, eH, eI, eJ, aU, z, eK, eL, eM, eN, eO, eP, aV, T, eQ, eR int32
	var eS, eT, eU, aW, A, eV, eW, eX, eY, eZ, e0, aX, n, e1, e2, e3 int32
	var e4, e5, e6, e7, aY, U, e8, e9, fa, fb, fc, aZ, V, fd, fe, ff int32
	var fg, fh, a0, W, fi, fj, fk, fl, fm, a1, X, fn, fo, fp, fq, fr int32
	var a2, a3, a4, ab, a5, ac, a6, a7, Y int32
	a8 = m.G0
	b = a8 - 208
	m.G0 = b
	ad = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		Y = ad
		goto b
	}
	B = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[271])))
	bc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[272])))
	bd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[273])))
	ae = Fn10023(m, b+188, b+192, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[274]))) = ae
	if ae == 0 {
		goto a
	}
	d = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[271])))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[279])))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	af = Fn10023(m, b+184, b+192, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[280]))) = af
	if af == 0 {
		goto a
	}
	C = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[271])))
	bp = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[283])))
	bq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[284])))
	ag = Fn10023(m, b+180, b+192, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[285]))) = ag
	if ag == 0 {
		goto a
	}
	g = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bs
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ah
	bt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[271])))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[288])))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[273])))
	ai = Fn10023(m, b+176, b+192, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[289]))) = ai
	if ai == 0 {
		goto a
	}
	o = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[271])))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[291])))
	bC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[273])))
	aj = Fn10023(m, b+172, b+192, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[292]))) = aj
	if aj == 0 {
		goto a
	}
	e = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[271])))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[291])))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[273])))
	ak = Fn10023(m, b+168, b+192, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296]))) = ak
	if ak == 0 {
		goto a
	}
	h = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[271])))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[300])))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[273])))
	al = Fn10023(m, b+164, b+192, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[301]))) = al
	if al == 0 {
		goto a
	}
	D = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[271])))
	bV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[283])))
	bW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[303])))
	am = Fn10023(m, b+160, b+192, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[304]))) = am
	if am == 0 {
		goto a
	}
	p = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[271])))
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[288])))
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[273])))
	an = Fn10023(m, b+156, b+192, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[306]))) = an
	if an == 0 {
		goto a
	}
	E = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[271])))
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[272])))
	b7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[273])))
	ao = Fn10023(m, b+152, b+192, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[308]))) = ao
	if ao == 0 {
		goto a
	}
	q = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[271])))
	cc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[279])))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[273])))
	ap = Fn10023(m, b+148, b+192, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[311]))) = ap
	if ap == 0 {
		goto a
	}
	r = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[271])))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[291])))
	cj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[273])))
	aq = Fn10023(m, b+144, b+192, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[314]))) = aq
	if aq == 0 {
		goto a
	}
	F = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[271])))
	cn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[316])))
	co = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[273])))
	ar = Fn10023(m, b+140, b+192, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[317]))) = ar
	if ar == 0 {
		goto a
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = as
	Z = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[271])))
	cr = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[319])))
	cs = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[320])))
	at = Fn10023(m, b+136, b+192, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[321]))) = at
	if at == as {
		goto a
	}
	G = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[271])))
	cw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[323])))
	cx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[273])))
	au = Fn10023(m, b+132, b+192, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[324]))) = au
	if au == 0 {
		goto a
	}
	H = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[271])))
	cB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[326])))
	cC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[273])))
	av = Fn10023(m, b+128, b+192, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[327]))) = av
	if av == 0 {
		goto a
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aw
	aa = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[271])))
	cF = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[319])))
	cG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[329])))
	ax = Fn10023(m, b+124, b+192, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[330]))) = ax
	if ax == aw {
		goto a
	}
	I = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[271])))
	cK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[332])))
	cL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[273])))
	ay = Fn10023(m, b+120, b+192, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[333]))) = ay
	if ay == 0 {
		goto a
	}
	J = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[271])))
	cP = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[335])))
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[273])))
	az = Fn10023(m, b+116, b+192, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[336]))) = az
	if az == 0 {
		goto a
	}
	K = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[271])))
	cU = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[338])))
	cV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[339])))
	aA = Fn10023(m, b+112, b+192, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[340]))) = aA
	if aA == 0 {
		goto a
	}
	i = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[271])))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[344])))
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[345])))
	aB = Fn10023(m, b+108, b+192, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[346]))) = aB
	if aB == 0 {
		goto a
	}
	L = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[271])))
	c6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[348])))
	c7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[349])))
	aC = Fn10023(m, b+104, b+192, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[350]))) = aC
	if aC == 0 {
		goto a
	}
	N = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[271])))
	db = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[352])))
	dc = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[353])))
	aD = Fn10023(m, b+100, b+192, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[354]))) = aD
	if aD == 0 {
		goto a
	}
	s = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = de
	df = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[271])))
	dh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[356])))
	di = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[357])))
	aE = Fn10023(m, b+96, b+192, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[358]))) = aE
	if aE == 0 {
		goto a
	}
	O = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[271])))
	dm = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[338])))
	dn = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[360])))
	aF = Fn10023(m, b+92, b+192, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[361]))) = aF
	if aF == 0 {
		goto a
	}
	j = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[271])))
	dt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[344])))
	du = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[363])))
	aG = Fn10023(m, b+88, b+192, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[364]))) = aG
	if aG == 0 {
		goto a
	}
	P = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[271])))
	dy = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[366])))
	dz = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[349])))
	aH = Fn10023(m, b+84, b+192, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[367]))) = aH
	if aH == 0 {
		goto a
	}
	t = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[271])))
	dE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[369])))
	dF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[370])))
	aI = Fn10023(m, b+80, b+192, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[371]))) = aI
	if aI == 0 {
		goto a
	}
	Q = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[271])))
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[373])))
	dK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[374])))
	aJ = Fn10023(m, b+76, b+192, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[375]))) = aJ
	if aJ == 0 {
		goto a
	}
	u = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[271])))
	dP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[338])))
	dQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[378])))
	aK = Fn10023(m, b+72, b+192, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[379]))) = aK
	if aK == 0 {
		goto a
	}
	k = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[271])))
	dW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[344])))
	dX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[381])))
	aL = Fn10023(m, b+68, b+192, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[382]))) = aL
	if aL == 0 {
		goto a
	}
	v = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[271])))
	d2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[385])))
	d3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[386])))
	aM = Fn10023(m, b+64, b+192, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[387]))) = aM
	if aM == 0 {
		goto a
	}
	f = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[271])))
	ea = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[390])))
	eb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[391])))
	aN = Fn10023(m, b+60, b+192, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[392]))) = aN
	if aN == 0 {
		goto a
	}
	R = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[271])))
	ef = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[394])))
	eg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[395])))
	aO = Fn10023(m, b+56, b+192, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[396]))) = aO
	if aO == 0 {
		goto a
	}
	w = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[271])))
	el = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[338])))
	em = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[399])))
	aP = Fn10023(m, b+52, b+192, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[400]))) = aP
	if aP == 0 {
		goto a
	}
	l = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[271])))
	es = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[344])))
	et = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[402])))
	aQ = Fn10023(m, b+48, b+192, er, es, et, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[403]))) = aQ
	if aQ == 0 {
		goto a
	}
	x = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eu
	aR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aR
	ev = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[271])))
	ex = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[348])))
	ey = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[405])))
	aS = Fn10023(m, b+44, b+192, ew, ex, ey, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[406]))) = aS
	if aS == 0 {
		goto a
	}
	S = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[271])))
	eC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[352])))
	eD = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[408])))
	aT = Fn10023(m, b+40, b+192, eB, eC, eD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[409]))) = aT
	if aT == 0 {
		goto a
	}
	y = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[271])))
	eI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[411])))
	eJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[412])))
	aU = Fn10023(m, b+36, b+192, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[413]))) = aU
	if aU == 0 {
		goto a
	}
	z = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[271])))
	eO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[338])))
	eP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[415])))
	aV = Fn10023(m, b+32, b+192, eN, eO, eP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[416]))) = aV
	if aV == 0 {
		goto a
	}
	T = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[271])))
	eT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[352])))
	eU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[418])))
	aW = Fn10023(m, b+28, b+192, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[419]))) = aW
	if aW == 0 {
		goto a
	}
	A = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[271])))
	eZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[338])))
	e0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[422])))
	aX = Fn10023(m, b+24, b+192, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[423]))) = aX
	if aX == 0 {
		goto a
	}
	n = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[271])))
	e6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[344])))
	e7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[425])))
	aY = Fn10023(m, b+20, b+192, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[426]))) = aY
	if aY == 0 {
		goto a
	}
	U = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[271])))
	fb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[428])))
	fc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[429])))
	aZ = Fn10023(m, b+16, b+192, fa, fb, fc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[430]))) = aZ
	if aZ == 0 {
		goto a
	}
	V = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[271])))
	fg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[420])))
	fh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[432])))
	a0 = Fn10023(m, b+12, b+192, ff, fg, fh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[433]))) = a0
	if a0 == 0 {
		goto a
	}
	W = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[271])))
	fl = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[435])))
	fm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[436])))
	a1 = Fn10023(m, b+8, b+192, fk, fl, fm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[437]))) = a1
	if a1 == 0 {
		goto a
	}
	X = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[271])))
	fq = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[439])))
	fr = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[440])))
	a2 = Fn10023(m, b+4, b+192, fp, fq, fr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[441]))) = a2
	if a2 == 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		Y = 0
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	ab = 0
	if a4 == ab {
		a7 = ab
		goto c
	}
	Y = ab
b:
	m.G0 = b + 208
	return Y
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Y = a7
	goto b
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		Y = ad
		goto b
	}
	ac = -1
	a6 = a5 + ac
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		Y = ac
		goto b
	}
	a7 = ac
	goto c
}
func Fn10349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, dl, b, dm, aa, am, aU, dn, do, an, aV, ao, ap, aq, ar, aW int32
	var as, aX, at, dp, aY, aZ, a0, au, a1, av, a2, a3, dq, N, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, ab, bc, ac, dr, ds, dt, c, bd, be, du int32
	var aw, dv, O, bf, bg, dw, dx, dy, bh, j, dz, bi, dA, bj, dB, dC int32
	var k, bk, bl, dD, dE, ax, ay, bm, bn, bo, bp, F, P, bq, br, bs int32
	var dF, bt, bu, bv, bw, d, bx, dG, by, dH, bz, dI, dJ, v, bA, bB int32
	var dK, bC, dL, az, dM, Q, bD, bE, dN, dO, dP, aA, R, dQ, bF, bG int32
	var w, dR, bH, bI, dS, dT, bJ, e, dU, bK, bL, x, aB, bM, bN, aC int32
	var dV, t, aD, dW, aE, aF, bO, bP, bQ, bR, S, bS, G, bT, bU, ad int32
	var bV, bW, bX, bY, bZ, b0, aG, b1, b2, y, dX, aH, z, dY, b3, aI int32
	var b4, aJ, b5, dZ, A, B, C, d0, b6, d1, b7, d2, d3, H, b8, b9 int32
	var d4, d5, ca, d6, cb, d7, d8, cc, cd, ce, cf, cg, ch, ci, d9, cj int32
	var ea, ck, eb, ec, ed, cl, ee, ef, eg, eh, I, cm, cn, co, cp, ei int32
	var ej, aK, aL, cq, cr, cs, ct, g, cu, aM, cv, ek, f, cw, h, cx int32
	var cy, cz, cA, T, cB, cC, cD, cE, i, u, l, cF, cG, U, n, cH int32
	var cI, cJ, cK, el, em, en, eo, ep, aN, cL, cM, eq, aO, ae, af, er int32
	var cN, es, cO, et, eu, J, cP, cQ, cR, ev, ag, ew, ex, ey, cS, cT int32
	var cU, V, ez, eA, W, aP, cV, cW, K, eB, eC, X, cX, cY, cZ, c0 int32
	var D, E, c1, c2, c3, c4, c5, c6, o, p, q, r, ah, c7, c8, c9 int32
	var da, db, dc, Y, L, dd, aQ, eD, aR, ai, aS, de, s, aj, df, dg int32
	var ak, eE, eF, eG, dh, eH, eI, eJ, al, di, dj, dk, Z int32
	var eK int64
	_, _, _ = dt, eG, eJ
	aT = 0
	dl = m.G0
	b = dl - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	dm = m.G1
	eK = *(*int64)(unsafe.Add(a, uint32(dm)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eK
	if l3 == aT {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 42840
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 122975
	dr = m.G10
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, ac+122397, b)
	a = m.M
g:
	dk = m.G1
	Fn10310(m, dk+42809, 12, dk+1283)
	a = m.M
	Z = 0
h:
	m.G0 = b + 96
	return Z
b:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al == 0 {
		goto g
	}
	di = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < di {
		goto g
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dj
	if dj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto g
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	dh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dh + 42840
	eH = m.G10
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, dh+122931, b+64)
	a = m.M
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 42840
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak + 122975
	eE = m.G10
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, ak+122397, b+32)
	a = m.M
	goto b
i:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	be = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[443])))
	aw = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[444])))
	dv = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, du, aw, dv)
	a = m.M
	if O == bd {
		goto af
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bf {
		j = O
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bf + 1
	j = O
y:
	dz = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[445])))
	dA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bj == 0 {
		goto ag
	}
	dB = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, j, bi)
	a = m.M
	k = dB
ah:
	if k != 0 {
		goto ai
	}
	c4 = j
	c5 = 13
aj:
	c6 = 0
	o = c4
	p = c5
	q = c6
	r = c6
c:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ah == 0 {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c7 {
		goto k
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c8
	if c8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	if o == 0 {
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c9 {
		goto l
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = da
	if da != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if r == 0 {
		Y = p
		L = q
		goto j
	}
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		Y = p
		L = q
		goto j
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dc
	if dc != 0 {
		Y = p
		L = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	Y = p
	L = q
j:
	dd = m.G1
	Fn10310(m, dd+42809, Y, dd+1283)
	a = m.M
	if L != 0 {
		aQ = L
		goto z
	}
	s = 0
d:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		Z = s
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < df {
		Z = s
		goto h
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dg
	if dg != 0 {
		Z = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	Z = s
	goto h
v:
	if l2 != 1 {
		goto ad
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bc {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bc + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	c = ab
	goto i
w:
	dn = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+87)))
	if do&4 == 0 {
		goto al
	}
	an = l2 << 2
	aV = l1 + an
	ao = b + 80 + an
	ap = 0
am:
	aq = ap << 2
	ar = *(*int32)(unsafe.Add(a, uint32(l3+16+aq)))
	aW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if aW == 0 {
		goto an
	}
	as = ao + 4
	aX = aW
	at = b + 76 + an
ao:
	dp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if dp == ar {
		goto ap
	}
	aY = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if aZ != 0 {
		as = as + aY
		aX = aZ
		at = at + aY
		goto ao
	}
an:
	a0 = Fn10350(m, ar, b+80, ao, b+92)
	a = m.M
	if a0 != 1 {
		goto aq
	}
	au = *(*int32)(unsafe.Add(a, uint32(aV+aq)))
	a1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a1 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a1 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
as:
	a3 = ap + 1
	if a3 != aa {
		ap = a3
		goto am
	}
at:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < l2 {
		c = N
		goto i
	}
	a4 = (1 - l2) & 7
	if a4 == 0 {
		a9 = l2
		goto au
	}
	a5 = l2
	a6 = a4
av:
	if N == 0 {
		goto x
	}
	a7 = a5 + 1
	a8 = a6 + -1
	if a8 != 0 {
		a5 = a7
		a6 = a8
		goto av
	}
	a9 = a7
au:
	if uint32(l2+6) < 7 {
		c = N
		goto i
	}
	ba = a9 + -1
aw:
	if N == 0 {
		goto x
	}
	bb = ba + 8
	if bb != 0 {
		ba = bb
		goto aw
	}
	c = N
	goto i
ac:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aU {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aU + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	goto w
aq:
	if a0 != -1 {
		goto ae
	}
	goto b
al:
	dq = Fn10351(m, l3, b+80, b+76, l2, aa)
	a = m.M
	if dq < 0 {
		goto b
	}
	goto at
ap:
	av = *(*int32)(unsafe.Add(a, uint32(aV+aq)))
	a2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a2 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a2 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(at))) = av
	goto as
A:
	if 1073741823 < aR {
		s = ai
		goto d
	}
	de = aR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = de
	if de != 0 {
		s = ai
		goto d
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	s = ai
	goto d
z:
	eD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = eD
	ai = 0
	aS = aQ
	goto A
B:
	c4 = 0
	c5 = 13
	goto aj
af:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto az
	}
	dw = m.G11
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bg, dx)
	a = m.M
	if dy == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bh = Fn10311(m, aw)
	a = m.M
	if bh == 0 {
		goto B
	}
	j = bh
	goto y
ag:
	dC = m.Env.PyObject_GetAttr(m, j, bi)
	a = m.M
	k = dC
	goto ah
ai:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	dD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dE = m.G43
	if dD == dE {
		goto aA
	}
	F = 0
	P = k
	bq = b + 84
	br = -2147483648
aB:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	dF = Fn10306(m, P, bq, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dF
	if F == bs {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto m
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bv {
		goto D
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bw
	if bw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
D:
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if d != 0 {
		goto aC
	}
	bx = m.G1
	Fn10310(m, bx+42809, 13, bx+1283)
	a = m.M
	s = 0
	goto d
aA:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bm {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bm + 1
aD:
	bn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bn {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bn + 1
aE:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	F = ay
	P = ax
	bq = b + 80
	br = 1
	goto aB
aC:
	dG = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[446])))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bz == 0 {
		goto aF
	}
	dI = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	v = dI
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	if v != 0 {
		goto aH
	}
	c2 = 15
aI:
	c3 = m.G1
	Fn10310(m, c3+42809, c2, c3+1283)
	a = m.M
	aQ = d
	goto z
aF:
	dJ = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	v = dJ
	goto aG
aH:
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bA {
		goto F
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bB
	if bB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dK = m.G5
	if v != dK {
		goto e
	}
	bC = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[443])))
	az = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[447])))
	dM = *(*int32)(unsafe.Add(a, uint32(az)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dL, az, dM)
	a = m.M
	if Q == 0 {
		goto aJ
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bD {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	R = Q
aL:
	dQ = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[448])))
	w = m.Env.X_PyType_Lookup(m, bF, bG)
	a = m.M
	if w == 0 {
		goto aM
	}
	dR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dR)+136))
	if bH != 0 {
		goto aN
	}
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bI {
		e = w
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bI + 1
	e = w
G:
	dU = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[449])))
	x = m.Env.X_PyType_Lookup(m, bK, bL)
	a = m.M
	if x == 0 {
		goto aO
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aB)+136))
	if bM != 0 {
		goto aP
	}
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bN {
		t = x
		aD = aB
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bN + 1
	t = x
	aD = aB
H:
	dW = m.G43
	if aD == dW {
		goto aQ
	}
	S = t
	bS = -2147483648
	G = 0
	bT = b + 84
aR:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	ad = Fn10306(m, S, bT, bS)
	a = m.M
	if G == bU {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bV {
		goto n
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bW
	if bW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		goto I
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bY
	if bY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	if ad == 0 {
		goto o
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bZ {
		goto J
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b0
	if b0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
J:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b1 {
		goto K
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = b2
	if b2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
K:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aH = dX
aS:
	z = *(*int32)(unsafe.Add(a, uint32(aH)))
	if z == 0 {
		goto aT
	}
	dY = m.G5
	if z != dY {
		goto aU
	}
aT:
	b3 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if b3 != 0 {
		aH = b3
		goto aS
	}
	aI = 0
	A = aI
	B = aI
	C = aI
aV:
	d0 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[446])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if b7 == 0 {
		goto aW
	}
	d2 = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, c, b6)
	a = m.M
	H = d2
aX:
	if H != 0 {
		goto aY
	}
	cs = 17
aZ:
	ct = m.G1
	Fn10310(m, ct+42809, cs, ct+1283)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(y)+88))
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = cu
	if g != 0 {
		goto a0
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	cv = *(*int32)(unsafe.Add(a, uint32(y)+92))
	ek = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aM
	i = aM
	u = cu
	l = ek
f:
	if l == 0 {
		goto p
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cF {
		goto p
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cG
	if cG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	U = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if U == 0 {
		ae = i
		af = g
		goto q
	}
	n = Fn10348(m, e, U)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cH {
		goto L
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cI
	if cI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	cJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cJ {
		goto M
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cK
	if cK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
M:
	if n == 0 {
		ae = i
		af = g
		goto q
	}
	el = m.G31
	if n == el {
		goto N
	}
	em = m.G30
	if n == em {
		goto N
	}
	en = m.G5
	if n != en {
		goto a1
	}
N:
	eo = m.G31
	aN = base.B2i32(n == eo)
a2:
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cL {
		goto O
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cM
	if cM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	if aN < 0 {
		ae = i
		af = g
		goto q
	}
	if aN != 0 {
		goto a3
	}
	eq = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10352(m, eq, u, g, i)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	ae = aO
	af = aO
q:
	Fn10353(m, y, C, B, A)
	a = m.M
	o = ae
	p = 16
	q = d
	r = af
	goto c
P:
	c2 = 16
	goto aI
r:
	c1 = 0
	o = c1
	p = 16
	q = d
	r = c1
	goto c
a:
	o = D
	p = E
	q = d
	r = 0
	goto c
e:
	er = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[446])))
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if cO == 0 {
		goto a4
	}
	et = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, c, cN)
	a = m.M
	J = et
a5:
	cP = 0
	if J != 0 {
		goto a6
	}
	o = cP
	p = 19
	q = d
	r = 0
	goto c
aJ:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto Q
	}
	dN = m.G11
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bE, dO)
	a = m.M
	if dP != 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto P
Q:
	aA = Fn10311(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aA
	if aA == 0 {
		goto P
	}
	R = aA
	goto aL
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aN:
	bJ = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, w, R, bF)
	a = m.M
	if bJ == 0 {
		goto r
	}
	e = bJ
	goto G
aM:
	dS = m.G4
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	m.Env.PyErr_SetObject(m, dT, bG)
	a = m.M
	goto r
o:
	aK = 16
	aL = 0
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		D = aL
		E = aK
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cr
	if cr != 0 {
		D = aL
		E = aK
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	D = aL
	E = aK
	goto a
aO:
	ei = m.G4
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	m.Env.PyErr_SetObject(m, ej, bL)
	a = m.M
	goto o
aP:
	aC = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, x, R, bK)
	a = m.M
	if aC == 0 {
		goto o
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	t = aC
	aD = dV
	goto H
aQ:
	aE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bO {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bO + 1
a8:
	bP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bP {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bP + 1
a9:
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bQ {
		goto R
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bR
	if bR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	S = aE
	bS = 1
	G = aF
	bT = b + 80
	goto aR
aU:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b4 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = b4 + 1
ba:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b5 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b5 + 1
bb:
	dZ = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = dZ
	B = z
	C = aJ
	goto aV
aW:
	d3 = m.Env.PyObject_GetAttr(m, c, b6)
	a = m.M
	H = d3
	goto aX
aY:
	b8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b8 {
		goto S
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b9
	if b9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	d4 = m.G5
	if H != d4 {
		goto bc
	}
	d5 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[446])))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(d6)+76))
	if cb == 0 {
		goto bd
	}
	d7 = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, c, ca, d)
	a = m.M
	cc = d7
be:
	if !(0 <= cc) {
		cs = 18
		goto aZ
	}
bc:
	if C == 0 {
		goto s
	}
	cd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cd {
		goto s
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ce
	if ce != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	if B == 0 {
		goto t
	}
	cf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cf {
		goto t
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cg
	if cg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if A == 0 {
		goto u
	}
	ch = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ch {
		goto u
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ci
	if ci != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	d9 = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[450])))
	ea = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(ea)+64))
	if ck != 0 {
		goto bf
	}
	eb = m.Env.PyObject_Call(m, e, cj, int32(0))
	a = m.M
	I = eb
T:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto U
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	if cn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if I == 0 {
		goto r
	}
	co = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < co {
		goto e
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cp
	if cp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto e
bd:
	d8 = m.Env.PyObject_SetAttr(m, c, ca, d)
	a = m.M
	cc = d8
	goto be
bf:
	ec = m.G1
	ed = m.Env.Py_EnterRecursiveCall(m, ec+19140)
	a = m.M
	if ed != 0 {
		goto V
	}
	cl = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, e, cj, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cl != 0 {
		I = cl
		goto T
	}
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee != 0 {
		goto V
	}
	ef = m.G1
	eg = m.G12
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	m.Env.PyErr_SetString(m, eh, ef+55227)
	a = m.M
V:
	I = 0
	goto T
a0:
	f = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cw {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cw + 1
bg:
	h = m.Env.PyException_GetTraceback(m, g)
	a = m.M
	if h == 0 {
		goto W
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cx {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cx + 1
W:
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cy {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cy + 1
bh:
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cz + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	cA = *(*int32)(unsafe.Add(a, uint32(y)+92))
	T = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = g
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cB {
		goto X
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cC
	if cC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	if h == 0 {
		i = 0
		u = f
		l = T
		goto f
	}
bj:
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cD {
		i = h
		u = f
		l = T
		goto f
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		i = h
		u = f
		l = T
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = h
	u = f
	l = T
	goto f
X:
	if h != 0 {
		goto bj
	}
	i = 0
	u = f
	l = T
	goto f
a3:
	Fn10298(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	Fn10298(m, g)
	a = m.M
	Fn10298(m, i)
	a = m.M
	Fn10353(m, y, C, B, A)
	a = m.M
	goto e
a1:
	ep = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aN = ep
	goto a2
a4:
	eu = m.Env.PyObject_GetAttr(m, c, cN)
	a = m.M
	J = eu
	goto a5
a6:
	cQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cQ {
		goto Y
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cR
	if cR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	if d == J {
		goto bk
	}
	ev = m.G1
	ag = m.Env.PyObject_Repr(m, c)
	a = m.M
	if ag != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
bm:
	Y = 20
	L = d
	goto j
Z:
	V = 20
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[451])))
	W = Fn10355(m, b+92, eA)
	a = m.M
	if W == 0 {
		D = cP
		E = V
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cV = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cV {
		goto aa
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cW
	if cW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aa:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	eB = m.G6
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	X = Fn10306(m, eC, b+84, -2147483647)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cX {
		goto ab
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cY
	if cY != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ab:
	if X == 0 {
		D = K
		E = V
		goto a
	}
	Fn10356(m, X)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cZ {
		D = K
		E = V
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c0
	if c0 != 0 {
		D = K
		E = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	o = K
	p = V
	q = d
	r = 0
	goto c
bk:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if cT <= 1073741823 {
		goto bn
	}
	s = d
	goto d
bl:
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[452])))
	ex = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ey = m.G17
	if ex == ey {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
		goto Z
	}
	cS = Fn10354(m, ag, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cS
	if cS == 0 {
		goto bm
	}
	goto Z
bn:
	cU = cT + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	aR = cU
	ai = d
	aS = d
	goto A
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
	e4 = *(*int64)(unsafe.Add(a, uint32(dU)+uint32(_consts[453])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 81559
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 122975
	d2 = m.G10
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, W+122397, b)
	a = m.M
c:
	dS = m.G1
	Fn11106(m, dS+81530, 561, dS+2201)
	a = m.M
	T = 0
k:
	m.G0 = b + 96
	return T
W:
	d6 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[454])))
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
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[455])))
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
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[456])))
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
	Fn11106(m, dM+81530, x, dM+2201)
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
	dW = Fn11177(m, l3, l1+l2<<2, b+64, b+60, l2, ax, dV+81559)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 81559
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 122975
	dX = m.G10
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, U+122397, b+32)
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
	ef = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[457])))
	aE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[458])))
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
	Fn11106(m, b4+81530, 563, b4+2201)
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
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[459])))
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
	eB = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[457])))
	aR = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[460])))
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
	co = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[461])))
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
	Fn11106(m, cO+81530, 563, cO+2201)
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
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[456])))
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
	fk = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[464])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 14268
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 30144
	d8 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ag
	}
	bB = P + 6181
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
	eb = m.Env.PyErr_Format(m, ea, P+122397, b)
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
	Fn12830(m, dJ+14261, 21, dJ+762)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 14268
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 30144
	fh = m.G10
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, aH+122397, b+32)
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
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[465])))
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
	Fn12830(m, dg+14261, h, dg+762)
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
	dV = Fn12873(m, l3, l1+l2<<2, b+64, b+96, l2, aO, dU+14268)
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
	Z = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[465])))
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
	af = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[465])))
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
	bB = P + 7131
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
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[466])))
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
	bT = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[467])))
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
	G = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[468])))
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
	cG = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[467])))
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
	I = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[468])))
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
	fo = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[464])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 14357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 30144
	ec = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ag
	}
	bB = P + 6181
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
	ef = m.Env.PyErr_Format(m, ee, P+122397, b)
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
	Fn12830(m, dN+14350, 74, dN+762)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 14357
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 30144
	fl = m.G10
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, aH+122397, b+32)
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
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[465])))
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
	Fn12830(m, dk+14350, h, dk+762)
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
	dZ = Fn12873(m, l3, l1+l2<<2, b+64, b+96, l2, aO, dY+14357)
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
	Z = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[465])))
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
	af = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[465])))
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
	bB = P + 7131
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
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[466])))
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
	bT = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[467])))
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
	C = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[468])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[467])))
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
	G = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[468])))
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
