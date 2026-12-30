//go:build !arm64 && !amd64

package p91

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p90"
	"unsafe"
)

func Fn3692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, db, b, dc, aj, ak, aQ, al, dd, de, t, S, df, dg, dh, T int32
	var aR, d, di, aS, dj, aT, dk, U, dl, dm, dn, aU, aV, do, k, dp int32
	var dq, dr, ds, aW, aX, aY, aZ, a0, q, dt, am, u, du, a1, an, a2 int32
	var ao, a3, dv, V, f, g, dw, a4, dx, a5, dy, dz, l, a6, a7, dA int32
	var dB, G, a8, ap, a9, ba, bb, bc, W, bd, be, bf, bg, bh, bi, H int32
	var dC, v, r, dD, bj, dE, dF, dG, dH, dI, aq, bk, bl, ar, dJ, bm int32
	var as, bn, dK, dL, at, dM, X, bo, Y, bp, bq, dN, br, dO, bs, Z int32
	var bt, bu, bv, bw, dP, bx, dQ, by, dR, bz, aa, bA, bB, bC, bD, bE int32
	var bF, bG, bH, dS, bI, dT, bJ, dU, dV, w, bK, dW, au, dX, I, bL int32
	var bM, dY, dZ, d0, bN, D, bO, bP, bQ, bR, bS, bT, bU, E, d1, av int32
	var x, d2, bV, aw, bW, ax, bX, d3, y, h, i, ay, bY, az, d4, d5 int32
	var z, bZ, d6, d7, A, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var d8, aA, d9, J, cb, cc, cd, ea, e, eb, B, ec, n, ed, ee, ef int32
	var K, aB, aC, ce, cf, aD, aE, cg, aF, eg, aG, ch, eh, ci, aH, cj int32
	var aI, aJ, ck, cl, aK, cm, ei, j, ab, ej, ek, cn, ac, co, cp, cq int32
	var el, cr, em, cs, ad, ct, cu, cv, cw, en, cx, eo, cy, ep, cz, ae int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, eq, er, es, cJ, o, et, cK int32
	var eu, cL, ev, ew, F, ex, ey, L, N, cM, cN, aL, aM, cO, cP, af int32
	var s, C, ag, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, p, c1 int32
	var c2, ez, aN, O, ah, c3, c4, c5, aO, P, Q, c6, c7, c, ai, c8 int32
	var c9, da, R int32
	var eA int64
	_, _ = dh, dn
	aP = 0
	db = m.G0
	b = db - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	dc = m.G1
	eA = *(*int64)(unsafe.Add(a, uint32(dc)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eA
	if l3 == aP {
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto d
	}
	if aj == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 52670
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 125320
	dl = m.G15
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, U+124861, b)
	a = m.M
d:
	da = m.G1
	Fn3457(m, da+52632, 710, da+4472)
	a = m.M
	R = 0
e:
	m.G0 = b + 64
	return R
I:
	if k != 0 {
		goto ad
	}
	p = 712
c:
	c1 = m.G1
	Fn3457(m, c1+52632, p, c1+4472)
	a = m.M
	c = 0
a:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ai == 0 {
		R = c
		goto e
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c8 {
		R = c
		goto e
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c9
	if c9 != 0 {
		R = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	R = c
	goto e
ae:
	do = m.Env.PyObject_GetAttr(m, d, aS)
	a = m.M
	k = do
	goto I
af:
	if t == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
i:
	di = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[1])))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if aT == 0 {
		goto ae
	}
	dk = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, d, aS)
	a = m.M
	k = dk
	goto I
G:
	if l2 != 1 {
		goto ac
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aR {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aR + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	d = T
	goto i
H:
	al = 0
	dd = m.G1
	de = Fn3584(m, l3, l1+l2<<2, b+56, al, b+52, l2, aj, dd+52670, al)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if de < al {
		goto af
	}
	if l2 != 0 {
		d = t
		goto i
	}
	if t != 0 {
		d = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 52670
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 125320
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, S+124861, b+32)
	a = m.M
	goto d
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aQ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aQ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	goto H
j:
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c6 {
		c = P
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c7
	if c7 != 0 {
		c = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	c = P
	goto a
k:
	c3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c3 {
		goto J
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c4
	if c4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	c5 = m.G1
	Fn3457(m, c5+52632, aN, c5+4472)
	a = m.M
	aO = 0
	if ah == aO {
		c = aO
		goto a
	}
	P = aO
	Q = ah
	goto j
K:
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
	ez = m.G17
	c = ez
	goto a
ad:
	dp = m.G18
	if k == dp {
		goto L
	}
	dq = m.G17
	if k == dq {
		goto L
	}
	dr = m.G5
	if k != dr {
		goto ai
	}
L:
	ds = m.G18
	aY = base.B2i32(k == ds)
aj:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto M
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	if aY == 0 {
		goto ak
	}
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(q)+92))
	am = dt
al:
	u = *(*int32)(unsafe.Add(a, uint32(am)))
	if u == 0 {
		goto am
	}
	du = m.G5
	if u != du {
		goto an
	}
am:
	a1 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if a1 != 0 {
		am = a1
		goto al
	}
	an = 0
	V = an
	f = an
	g = an
ao:
	dw = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[1])))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if a5 == 0 {
		goto ap
	}
	dy = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, d, a4)
	a = m.M
	l = dy
aq:
	if l == 0 {
		goto N
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a6 + 1
ar:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	G = m.Env.PyObject_VectorcallMethod(m, dB, b+56, int32(-2147483647), a7)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto l
	}
	ap = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		ba = ap
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9
as:
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if G == 0 {
		goto N
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = V
	if W == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	if g == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if f == 0 {
		c = G
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		c = G
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		c = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = G
	goto a
ai:
	aW = 0
	aX = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if aW <= aX {
		aY = aX
		goto aj
	}
	aN = 712
	O = k
	ah = aW
	goto k
O:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	p = cZ
	goto c
ak:
	dS = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[3])))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bJ == 0 {
		goto at
	}
	dU = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, d, bI)
	a = m.M
	w = dU
au:
	if w != 0 {
		goto av
	}
	p = 717
	goto c
an:
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a2 + 1
aw:
	ao = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a3 + 1
ax:
	dv = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	V = u
	f = dv
	g = ao
	goto ao
ap:
	dz = m.Env.PyObject_GetAttr(m, d, a4)
	a = m.M
	l = dz
	goto aq
N:
	H = *(*int32)(unsafe.Add(a, uint32(q)+88))
	dC = m.G42
	if H == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(H)+4))
	r = *(*int32)(unsafe.Add(a, uint32(dC)))
	if v != r {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = 0
	Y = H
az:
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	dN = m.G17
	br = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < br {
		goto aA
	}
	dO = m.G17
	*(*int32)(unsafe.Add(a, uint32(dO))) = br + 1
aA:
	bs = *(*int32)(unsafe.Add(a, uint32(q)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = V
	if Z == 0 {
		goto p
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bt {
		goto p
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
p:
	if g == 0 {
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	dP = m.G17
	if f == 0 {
		c = dP
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	dQ = m.G17
	if 1073741823 < bx {
		c = dQ
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	dR = m.G17
	if by != 0 {
		c = dR
		goto a
	}
	c2 = f
	goto K
f:
	bz = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = V
	if aa == 0 {
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bA {
		goto r
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bB
	if bB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	if g == 0 {
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto s
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	bE = 714
	if f == 0 {
		p = bE
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		p = bE
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	bH = 714
	if bG != 0 {
		p = bH
		goto c
	}
	cZ = bH
	c0 = f
	goto O
ay:
	dD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dD)+84))
	if bj&67108864 == 0 {
		goto aB
	}
	dE = Fn3474(m, v, r)
	a = m.M
	at = dE
P:
	if at == 0 {
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(q)+88))
	X = dM
Q:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = bo
	if X == bo {
		goto o
	}
	Y = X
	goto az
aB:
	dF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+84))
	if -1 < dG {
		goto g
	}
	if -1 < bj {
		goto g
	}
	dH = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if dH&1073741824 == 0 {
		goto g
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if dI&64 == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if aq == 0 {
		goto aC
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if bk < 1 {
		goto f
	}
	bl = bk
	ar = aq + 16
aD:
	dJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dJ == r {
		X = H
		goto Q
	}
	bm = bl + -1
	if bm == 0 {
		goto f
	}
	bl = bm
	ar = ar + 4
	goto aD
g:
	dL = m.Env.PyErr_GivenExceptionMatches(m, v, r)
	a = m.M
	at = dL
	goto P
aC:
	as = v
aE:
	if as == 0 {
		goto aF
	}
	bn = *(*int32)(unsafe.Add(a, uint32(as)+128))
	if bn != r {
		as = bn
		goto aE
	}
	X = H
	goto Q
aF:
	dK = m.G24
	at = base.B2i32(r == dK)
	goto P
at:
	dV = m.Env.PyObject_GetAttr(m, d, bI)
	a = m.M
	w = dV
	goto au
av:
	bK = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[4])))
	au = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[5])))
	dX = *(*int32)(unsafe.Add(a, uint32(au)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dW, au, dX)
	a = m.M
	if I == 0 {
		goto aG
	}
	bL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bL {
		D = I
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bL + 1
	D = I
R:
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bO {
		goto S
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bQ {
		goto T
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bR
	if bR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	if w != D {
		goto aH
	}
	bS = m.G17
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < bT {
		c = bS
		goto a
	}
	bU = m.G17
	*(*int32)(unsafe.Add(a, uint32(bU))) = bT + 1
	c = bU
	goto a
U:
	aN = 717
	O = w
	ah = 0
	goto k
aG:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aI
	}
	dY = m.G22
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, bM, dZ)
	a = m.M
	if d0 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bN = Fn3476(m, au)
	a = m.M
	if bN == 0 {
		goto U
	}
	D = bN
	goto R
aH:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(E)+92))
	av = d1
aJ:
	x = *(*int32)(unsafe.Add(a, uint32(av)))
	if x == 0 {
		goto aK
	}
	d2 = m.G5
	if x != d2 {
		goto aL
	}
aK:
	bV = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bV != 0 {
		av = bV
		goto aJ
	}
	aw = 0
	y = aw
	h = aw
	i = aw
aM:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		az = ay
		goto aN
	}
	bY = ay + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	az = bY
aN:
	d4 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	d5 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[6])))
	if z == 0 {
		goto aO
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bZ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bZ + 1
aP:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[7])))
	A = m.Env.PyObject_VectorcallMethod(m, d7, b+56, int32(-2147483647), z)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto V
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b2 {
		goto W
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b3
	if b3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	if A == 0 {
		goto h
	}
	if i == 0 {
		goto t
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b4 {
		goto t
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b5
	if b5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if y == 0 {
		goto u
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b6 {
		goto u
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b7
	if b7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	if h == 0 {
		goto v
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		goto v
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	ca = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[4])))
	aA = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[8])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aA, d9)
	a = m.M
	if J == 0 {
		goto aQ
	}
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		o = J
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cb + 1
	o = J
X:
	et = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[9])))
	eu = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if cL == 0 {
		goto aR
	}
	ev = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, A, cK)
	a = m.M
	F = ev
aS:
	if F != 0 {
		goto aT
	}
	aN = 723
	O = o
	ah = A
	goto k
aL:
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bW {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bW + 1
aU:
	ax = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bX {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bX + 1
aV:
	d3 = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	y = x
	h = d3
	i = ax
	goto aM
w:
	cY = m.G1
	Fn3457(m, cY+52632, 723, cY+4472)
	a = m.M
	P = 0
	Q = A
	goto j
aQ:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto aW
	}
	eq = m.G22
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_GivenExceptionMatches(m, cI, er)
	a = m.M
	if es == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	cJ = Fn3476(m, aA)
	a = m.M
	if cJ == 0 {
		goto w
	}
	o = cJ
	goto X
h:
	cd = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if cd != 0 {
		goto aX
	}
	e = 0
aY:
	eb = m.G42
	B = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = m.G9
	if e == B {
		goto x
	}
	n = *(*int32)(unsafe.Add(a, uint32(ec)))
	if e == n {
		goto x
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+84))
	if -1 < ee {
		goto Y
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ef&64 == 0 {
		goto Y
	}
	if B == 0 {
		goto aZ
	}
	K = 1
	if e == B {
		j = K
		goto b
	}
	if e == n {
		j = K
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aB != 0 {
		goto a0
	}
	aC = e
a1:
	if aC == 0 {
		goto a2
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	if ce != B {
		aC = ce
		goto a1
	}
	j = K
b:
	ab = j
y:
	cn = ab
a3:
	if cn == 0 {
		goto a4
	}
x:
	ac = *(*int32)(unsafe.Add(a, uint32(E)+88))
	co = 0
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = co
	if ac == co {
		goto z
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto z
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	el = m.G17
	cr = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < cr {
		goto a5
	}
	em = m.G17
	*(*int32)(unsafe.Add(a, uint32(em))) = cr + 1
a5:
	cs = *(*int32)(unsafe.Add(a, uint32(E)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = y
	if ad == 0 {
		goto A
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ct {
		goto A
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cu
	if cu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
A:
	if i == 0 {
		goto B
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cv {
		goto B
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	if cw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	en = m.G17
	if h == 0 {
		c = en
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	eo = m.G17
	if 1073741823 < cx {
		c = eo
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	ep = m.G17
	if cy == 0 {
		c2 = h
		goto K
	}
	c = ep
	goto a
aO:
	if 1073741823 < az {
		goto h
	}
	cc = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto h
aX:
	ea = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	e = ea
	goto aY
a4:
	cz = *(*int32)(unsafe.Add(a, uint32(E)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = y
	if ae == 0 {
		goto C
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cA {
		goto C
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cB
	if cB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cC {
		goto D
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cD
	if cD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	cE = 720
	if h == 0 {
		p = cE
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		p = cE
		goto c
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	cH = 720
	if cG == 0 {
		cZ = cH
		c0 = h
		goto O
	}
	p = cH
	goto c
Y:
	ej = m.Env.PyErr_GivenExceptionMatches(m, e, B)
	a = m.M
	if ej != 0 {
		goto x
	}
	ek = m.Env.PyErr_GivenExceptionMatches(m, e, n)
	a = m.M
	cn = ek
	goto a3
aZ:
	ci = 1
	if e == n {
		j = ci
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aH == 0 {
		goto a6
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if 1 <= cj {
		goto a7
	}
	ab = 0
	goto y
a2:
	eg = m.G24
	if B == eg {
		j = K
		goto b
	}
	aG = e
a8:
	if aG == 0 {
		goto a9
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if ch != n {
		aG = ch
		goto a8
	}
	j = K
	goto b
a0:
	cf = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if !(1 <= cf) {
		ab = 0
		goto y
	}
	aD = aB + 16
	aE = cf + -1
ba:
	cg = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = base.B2i32(cg == B) | base.B2i32(cg == n)
	if aF != 0 {
		j = aF
		goto b
	}
	if aE != 0 {
		aD = aD + 4
		aE = aE + -1
		goto ba
	}
	j = aF
	goto b
a9:
	eh = m.G24
	ab = base.B2i32(n == eh)
	goto y
a6:
	aK = e
bb:
	if aK == 0 {
		goto bc
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aK)+128))
	if cm != n {
		aK = cm
		goto bb
	}
	j = ci
	goto b
a7:
	aI = aH + 16
	aJ = cj + -1
bd:
	ck = *(*int32)(unsafe.Add(a, uint32(aI)))
	cl = base.B2i32(ck == n)
	if ck == n {
		j = cl
		goto b
	}
	if aJ != 0 {
		aI = aI + 4
		aJ = aJ + -1
		goto bd
	}
	j = cl
	goto b
bc:
	ei = m.G24
	j = base.B2i32(n == ei)
	goto b
aR:
	ew = m.Env.PyObject_GetAttr(m, A, cK)
	a = m.M
	F = ew
	goto aS
aT:
	ex = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ey = m.G12
	if ex == ey {
		goto be
	}
	af = -2147483647
	s = 0
	C = o
	ag = b + 60
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	cQ = 0
	cR = Fn3468(m, C, ag, af, cQ)
	a = m.M
	if s == cQ {
		goto F
	}
	cS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cS {
		goto F
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cT
	if cT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	cU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cU {
		goto Z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cV
	if cV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Z:
	cW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cW {
		goto aa
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cX
	if cX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	if cR != 0 {
		P = cR
		Q = A
		goto j
	}
	goto w
be:
	L = *(*int32)(unsafe.Add(a, uint32(o)+8))
	N = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cM {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cM + 1
bf:
	cN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cN {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cN + 1
bg:
	aL = 2
	aM = b + 56
	cO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cO {
		af = aL
		s = N
		C = L
		ag = aM
		goto E
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cP
	if cP != 0 {
		af = aL
		s = N
		C = L
		ag = aM
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	af = aL
	s = N
	C = L
	ag = aM
	goto E
}
func Fn3721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, b, aJ, cC, T, aK, ar, aL, as, aM, at, cD, cE, au, aN, av int32
	var aO, U, cF, cG, cH, aw, cI, cJ, aP, ax, ay, aQ, cK, aR, aS, az int32
	var B, C, cL, cM, cN, cO, aT, n, e, aU, aV, cP, cQ, f, aW, aX int32
	var aY, cR, aZ, L, cS, aA, r, cT, a0, aB, a1, aC, a2, cU, s, g int32
	var h, a3, a4, cV, cW, t, a5, a6, cX, a7, a8, a9, ba, bb, bc, bd int32
	var be, cY, bf, cZ, V, W, u, o, c0, bg, c1, c2, c3, c4, c5, aD int32
	var c6, bh, bi, aE, c7, bj, aF, bk, c8, c9, aG, da, bl, db, dc, i int32
	var bm, bn, dd, bo, bp, bq, de, df, N, br, aH, bs, bt, bu, dg, X int32
	var bv, bw, bx, Y, by, bz, bA, Z, bB, bC, bD, aa, bE, bF, bG, bH int32
	var bI, bJ, bK, D, E, bL, ab, bM, bN, bO, bP, bQ, bR, bS, bT, c int32
	var dh, bU, di, bV, dj, dk, v, dl, dm, bW, dn, bX, do, dp, p, dq int32
	var dr, d, bY, bZ, b0, b1, ds, dt, du, dv, dw, b2, b3, w, b4, dx int32
	var b5, dy, b6, dz, dA, q, dB, dC, b7, dD, b8, dE, dF, x, dG, j int32
	var dH, b9, ca, cb, cc, O, P, cd, ce, F, G, H, I, cf, ac, ad int32
	var ae, af, ag, cg, ch, y, k, J, K, ah, ci, cj, ai, ck, cl, cm int32
	var cn, dI, aI, aj, ak, al, co, cp, z, A, l, cq, cr, am, cs, ct int32
	var an, cu, cv, Q, ao, dJ, dK, dL, ap, cw, cx, aq, cy, cz, cA, R int32
	var S int32
	var dM int64
	_, _ = cH, dL
	cB = m.G0
	b = cB - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aJ = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cC
	dM = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dM
	if l3 == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto f
	}
	if T == 0 {
		goto F
	}
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto G
	case 2:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 65376
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 27635
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, U+124861, b)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cy {
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cz
	if cz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
m:
	cA = m.G1
	Fn3457(m, cA+65363, 950, cA+4472)
	a = m.M
	R = 0
	S = b
h:
	m.G0 = S + 96
	return R
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cw {
		goto g
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cx
	if cx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 65376
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 27635
	dJ = m.G15
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ao+124861, b+32)
	a = m.M
	goto f
V:
	Q = B + 2
	goto b
W:
	Q = B + 3
	goto b
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aU + 1
X:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	f = m.Env.PyObject_VectorcallMethod(m, cQ, b+56, int32(-2147483647), aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto H
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	cR = m.G1
	if f != 0 {
		goto Y
	}
	F = 0
	G = aY
	H = 954
	I = cR + 4472
j:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cf == 0 {
		y = F
		k = G
		J = H
		K = I
		goto c
	}
	ac = cf
	ad = F
	ae = G
	af = H
	ag = I
Z:
	cg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cg {
		y = ad
		k = ae
		J = af
		K = ag
		goto c
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ch
	if ch != 0 {
		y = ad
		k = ae
		J = af
		K = ag
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	y = ad
	k = ae
	J = af
	K = ag
c:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ah == 0 {
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ci {
		goto n
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cj
	if cj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ai == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ck {
		goto o
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cl
	if cl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	if k == 0 {
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto p
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	dI = m.G1
	Fn3457(m, dI+65363, J, K)
	a = m.M
	aI = 0
	if f == aI {
		z = y
		A = aI
		l = b
		goto q
	}
	aj = y
	ak = aI
	al = b
aa:
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < co {
		z = aj
		A = ak
		l = al
		goto q
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	if cp != 0 {
		z = aj
		A = ak
		l = al
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	z = aj
	A = ak
	l = al
q:
	if z == 0 {
		goto r
	}
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cq {
		goto r
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cr
	if cr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if am == 0 {
		goto s
	}
	cs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cs {
		goto s
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ct
	if ct != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(l)+76))
	if an == 0 {
		R = A
		S = l
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cu {
		R = A
		S = l
		goto h
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cv
	if cv != 0 {
		R = A
		S = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	R = A
	S = l
	goto h
I:
	aP = (2 - l2) & 3
	if aP == 0 {
		az = l2
		goto ab
	}
	ax = l2
	ay = b + 72 + l2<<2
	aQ = aP
ac:
	cK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cK == 0 {
		Q = ax
		goto b
	}
	aR = ax + 1
	aS = aQ + -1
	if aS != 0 {
		ax = aR
		ay = ay + 4
		aQ = aS
		goto ac
	}
	az = aR
ab:
	if uint32(l2+1) < 3 {
		goto i
	}
	B = az
	C = b + 72 + az<<2
ad:
	cL = *(*int32)(unsafe.Add(a, uint32(C)))
	if cL == 0 {
		Q = B
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if cM != 0 {
		goto ae
	}
	Q = B + 1
	goto b
S:
	aw = 0
	cI = m.G1
	cJ = Fn3584(m, l3, aK, b+56, aw, b+72, l2, T, cI+65376, aw)
	a = m.M
	if cJ < aw {
		goto f
	}
	goto I
F:
	if l2 != 2 {
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aN {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aN + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aO {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aO + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	goto i
G:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aM + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	at = 0
	cD = m.G1
	cE = Fn3584(m, l3, aK, b+56, at, b+72, l2, T, cD+65376, at)
	a = m.M
	if cE < at {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto I
T:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aL {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aL + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto G
ae:
	cN = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if cN == 0 {
		goto V
	}
	cO = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if cO == 0 {
		goto W
	}
	aT = B + 4
	if aT != 2 {
		B = aT
		C = C + 16
		goto ad
	}
	goto i
Y:
	if f != 0 {
		goto aj
	}
	aZ = 954
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(L)+92))
	aA = cS
al:
	r = *(*int32)(unsafe.Add(a, uint32(aA)))
	if r == 0 {
		goto am
	}
	cT = m.G5
	if r != cT {
		goto an
	}
am:
	a0 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if a0 != 0 {
		aA = a0
		goto al
	}
	aB = 0
	s = aB
	g = aB
	h = aB
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a3 + 1
ap:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	t = m.Env.PyObject_VectorcallMethod(m, cW, b+56, int32(-2147483647), a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	cX = m.G1
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	if t == a7 {
		goto aq
	}
	if g == 0 {
		goto t
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if s == 0 {
		goto u
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if h == 0 {
		c = t
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		c = t
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		c = t
		goto a
	}
	bT = t
ar:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = bT
a:
	dh = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[13])))
	di = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bV == 0 {
		goto as
	}
	dj = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, f, bU)
	a = m.M
	v = dj
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	dl = m.G1
	if v != 0 {
		goto au
	}
	cd = 959
	ce = dl + 4472
av:
	F = c
	G = 0
	H = cd
	I = ce
	goto j
aj:
	aZ = 0
	goto ak
an:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a1 + 1
aw:
	aC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a2 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a2 + 1
ax:
	cU = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	s = r
	g = aC
	h = cU
	goto ao
aq:
	be = 956
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cY = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(L)+88))
	cZ = m.G4
	if bf != 0 {
		goto ay
	}
	D = be
	E = cY + 4472
d:
	bL = *(*int32)(unsafe.Add(a, uint32(L)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = s
	if ab == 0 {
		goto v
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bM {
		goto v
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bN
	if bN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if g == 0 {
		goto w
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto w
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	bQ = 0
	if h == bQ {
		goto x
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		goto x
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	F = 0
	G = bQ
	H = D
	I = E
	goto j
ay:
	if t != 0 {
		goto az
	}
	V = 956
aA:
	if t != 0 {
		goto aB
	}
	W = cX + 4472
aC:
	u = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	o = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if u == o {
		goto k
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(c0)+84))
	if bg&67108864 == 0 {
		goto aD
	}
	c1 = Fn3474(m, u, o)
	a = m.M
	aG = c1
K:
	if aG != 0 {
		goto k
	}
	D = V
	E = W
	goto d
az:
	V = aZ
	goto aA
aB:
	W = 0
	goto aC
k:
	da = m.G1
	Fn3457(m, da+65363, V, W)
	a = m.M
	Fn3458(m, L, b+92, b+88, b+84)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bl + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	i = m.Env.PyObject_VectorcallMethod(m, dc, b+56, int32(-2147483646), int32(0))
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto L
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	dd = m.G1
	bo = 958
	if i != 0 {
		goto aF
	}
	D = bo
	E = dd + 4472
	goto d
aD:
	c2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+84))
	if -1 < c3 {
		goto l
	}
	if -1 < bg {
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if c4&1073741824 == 0 {
		goto l
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if c5&64 == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if aD == 0 {
		goto aG
	}
	c6 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if 1 <= bh {
		goto aH
	}
	D = be
	E = c6 + 4472
	goto d
l:
	c9 = m.Env.PyErr_GivenExceptionMatches(m, u, o)
	a = m.M
	aG = c9
	goto K
aG:
	aF = u
aI:
	if aF == 0 {
		goto aJ
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aF)+128))
	if bk == o {
		goto k
	}
	aF = bk
	goto aI
aH:
	bi = bh
	aE = aD + 16
aK:
	c7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if c7 == o {
		goto k
	}
	bj = bi + -1
	if bj != 0 {
		bi = bj
		aE = aE + 4
		goto aK
	}
	D = V
	E = W
	goto d
aJ:
	c8 = m.G24
	aG = base.B2i32(o == c8)
	goto K
aF:
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bp + 1
aL:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	N = m.Env.PyObject_VectorcallMethod(m, df, b+56, int32(-2147483647), bq)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto y
	}
	aH = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		bt = aH
		goto aM
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto y
	}
	bt = bs
aM:
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	dg = m.G1
	if N == 0 {
		D = bo
		E = dg + 4472
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if X == 0 {
		goto z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bv {
		goto z
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bw
	if bw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y == bx {
		goto A
	}
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < by {
		goto A
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bz
	if bz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Z == bA {
		goto B
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bB {
		goto B
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bC
	if bC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	bD = *(*int32)(unsafe.Add(a, uint32(L)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = s
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	if aa == bE {
		goto C
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bF {
		goto C
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bG
	if bG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
C:
	if g == 0 {
		goto D
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bH {
		goto D
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	if bI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if h == 0 {
		c = N
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		c = N
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK == 0 {
		bT = N
		goto ar
	}
	c = N
	goto a
as:
	dk = m.Env.PyObject_GetAttr(m, f, bU)
	a = m.M
	v = dk
	goto at
au:
	dm = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[13])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bX == 0 {
		goto aN
	}
	do = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, c, bW)
	a = m.M
	p = do
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	dq = m.G1
	if p != 0 {
		goto aP
	}
	y = c
	k = 0
	J = 959
	K = dq + 4472
	goto c
aN:
	dp = m.Env.PyObject_GetAttr(m, c, bW)
	a = m.M
	p = dp
	goto aO
aP:
	dr = m.G1
	d = Fn3620(m, v, p)
	a = m.M
	if d == 0 {
		ac = p
		ad = c
		ae = 0
		af = 959
		ag = dr + 4472
		goto Z
	}
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ds = m.G18
	if d == ds {
		goto O
	}
	dt = m.G17
	if d == dt {
		goto O
	}
	du = m.G5
	if d != du {
		goto aQ
	}
O:
	dv = m.G18
	b3 = base.B2i32(d == dv)
aR:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if b3 == 0 {
		goto aS
	}
	if 1073741823 < w {
		goto P
	}
	b4 = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	dx = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[15])))
	dy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if b6 == 0 {
		goto aT
	}
	dz = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, f, b5)
	a = m.M
	q = dz
aU:
	dB = m.G1
	if q != 0 {
		goto aV
	}
	cd = 960
	ce = dB + 4472
	goto av
aQ:
	dw = m.G1
	b2 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= b2 {
		b3 = b2
		goto aR
	}
	F = c
	G = d
	H = 959
	I = dw + 4472
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aj = c
	ak = P
	al = b
	goto aa
aV:
	dC = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[15])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if b8 == 0 {
		goto aW
	}
	dE = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, c, b7)
	a = m.M
	x = dE
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	dG = m.G1
	if x != 0 {
		goto aY
	}
	y = c
	k = q
	J = 960
	K = dG + 4472
	goto c
aS:
	if 1073741823 < w {
		P = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	if w == 1073741823 {
		P = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		P = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	P = d
	goto e
aT:
	dA = m.Env.PyObject_GetAttr(m, f, b5)
	a = m.M
	q = dA
	goto aU
aW:
	dF = m.Env.PyObject_GetAttr(m, c, b7)
	a = m.M
	x = dF
	goto aX
aY:
	j = Fn3620(m, q, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	dH = m.G1
	if j == 0 {
		F = c
		G = q
		H = 960
		I = dH + 4472
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cb {
		goto R
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cc
	if cc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if O < 1073741824 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	P = j
	goto e
aZ:
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	if O == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto E
}
func Fn4081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, b, a2, dc, ak, a3, aE, a4, aF, a5, aG, dd, de, aH, a6, aI int32
	var a7, al, df, dg, dh, aJ, di, dj, a8, aK, aL, a9, dk, ba, bb, aM int32
	var J, K, dl, dm, dn, do, bc, dp, bd, dq, i, dr, be, ds, dt, f int32
	var bf, bg, du, dv, g, bh, aN, bi, bj, bk, dw, R, dx, dy, dz, aO int32
	var dA, dB, dC, dD, dE, dF, dG, dH, bl, bm, bn, aP, c, bo, bp, bq int32
	var dI, aQ, dJ, S, br, bs, dK, dL, dM, bt, h, dN, bu, dO, bv, dP int32
	var dQ, j, bw, bx, by, dR, bz, dS, bA, dT, dU, s, bB, bC, dV, dW int32
	var aR, aS, bD, bE, bF, bG, t, bH, x, bI, dX, dY, y, bJ, d, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, aT, bT, dZ, bU, d0, bV, d1, d2 int32
	var k, bW, bX, d3, bY, d4, bZ, d5, d6, z, b0, b1, d7, A, b2, d8 int32
	var d9, e, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ea, aU, eb int32
	var T, ce, cf, ec, ed, ee, cg, l, ef, eg, aV, aW, ch, ci, cj, ck int32
	var U, L, cl, cm, cn, V, co, cp, cq, cr, eh, ei, W, X, cs, ct int32
	var aX, aY, cu, cv, u, B, am, an, cw, Y, cx, cy, cz, cA, cB, cC int32
	var cD, cE, ej, ek, el, Z, cF, cG, cH, cI, cJ, cK, cL, cM, ao, ap int32
	var aq, ar, as, aZ, cN, cO, aa, ab, ac, ad, ae, n, o, p, v, q int32
	var r, cP, cQ, cR, cS, N, O, P, Q, a0, at, au, av, aw, ax, cT int32
	var cU, af, ag, ay, ah, cV, a1, C, D, E, F, cW, cX, G, H, I int32
	var cY, cZ, c0, c1, w, az, c2, c3, aA, c4, c5, ai, aB, em, en, eo int32
	var aC, c6, c7, aD, c8, c9, da, aj int32
	var ep int64
	_, _ = dh, eo
	db = m.G0
	b = db - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	a2 = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dc
	ep = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ep
	if l3 == 0 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto c
	}
	if ak == 0 {
		goto x
	}
	a3 = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto y
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 54341
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 27635
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, al+124861, b)
	a = m.M
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD == 0 {
		goto m
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c8 {
		goto m
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c9
	if c9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
m:
	da = m.G1
	Fn3936(m, da+54313, 264, da+2454)
	a = m.M
	aj = 0
e:
	m.G0 = b + 80
	return aj
c:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC == 0 {
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c6 {
		goto d
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c7
	if c7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 54341
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 27635
	em = m.G15
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, aB+124861, b+32)
	a = m.M
	goto c
Z:
	ai = J + 2
	goto a
aa:
	ai = J + 3
	goto a
f:
	dp = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[18])))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if be == 0 {
		goto ab
	}
	ds = m.T0[be].(func(*base.Module, int32, int32) int32)(m, i, bd)
	a = m.M
	f = ds
ac:
	if f == 0 {
		goto z
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bf + 1
ad:
	bg = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	g = m.Env.PyObject_VectorcallMethod(m, dv, b+64, int32(-2147483646), int32(0))
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto n
	}
	aN = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		bj = aN
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi
ae:
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if g == 0 {
		goto z
	}
	dw = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[19])))
	dx = m.G5
	if R != dx {
		goto af
	}
	dy = m.G5
	dz = m.G18
	if g != dy {
		goto g
	}
	c = dz
h:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto A
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	bq = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[21])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[22])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aQ, dJ)
	a = m.M
	if S == 0 {
		goto ag
	}
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		h = S
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = br + 1
	h = S
B:
	dN = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[18])))
	dO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bv == 0 {
		goto ah
	}
	dP = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, i, bu)
	a = m.M
	j = dP
ai:
	bw = 270
	bx = 0
	if j != 0 {
		goto aj
	}
	by = 0
	n = by
	o = by
	p = bx
	v = h
	q = bw
	r = c
b:
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cP {
		goto C
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cQ
	if cQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if n == 0 {
		N = o
		O = p
		P = q
		Q = r
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cR {
		N = o
		O = p
		P = q
		Q = r
		goto i
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cS
	if cS != 0 {
		N = o
		O = p
		P = q
		Q = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	N = o
	O = p
	P = q
	Q = r
i:
	a0 = 0
	if N == a0 {
		af = a0
		ag = O
		ay = P
		ah = Q
		goto o
	}
	at = a0
	au = N
	av = O
	aw = P
	ax = Q
ak:
	cT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cT {
		af = at
		ag = av
		ay = aw
		ah = ax
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cU
	if cU != 0 {
		af = at
		ag = av
		ay = aw
		ah = ax
		goto o
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	af = at
	ag = av
	ay = aw
	ah = ax
o:
	cV = m.G1
	Fn3936(m, cV+54313, ay, cV+2454)
	a = m.M
	a1 = 0
	if ah == a1 {
		G = a1
		H = af
		I = ag
		goto p
	}
	C = a1
	D = af
	E = ag
	F = ah
j:
	cW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cW {
		G = C
		H = D
		I = E
		goto p
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cX
	if cX != 0 {
		G = C
		H = D
		I = E
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	G = C
	H = D
	I = E
p:
	if I == 0 {
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cY {
		goto q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cZ
	if cZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	if H == 0 {
		w = G
		goto k
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c0 {
		w = G
		goto k
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c1
	if c1 != 0 {
		w = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	w = G
k:
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if az == 0 {
		goto r
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c2 {
		goto r
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c3
	if c3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
r:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA == 0 {
		aj = w
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c4 {
		aj = w
		goto e
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c5
	if c5 != 0 {
		aj = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	aj = w
	goto e
D:
	a8 = (2 - l2) & 3
	if a8 == 0 {
		aM = l2
		goto al
	}
	aK = l2
	aL = b + 56 + l2<<2
	a9 = a8
am:
	dk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if dk == 0 {
		ai = aK
		goto a
	}
	ba = aK + 1
	bb = a9 + -1
	if bb != 0 {
		aK = ba
		aL = aL + 4
		a9 = bb
		goto am
	}
	aM = ba
al:
	if uint32(l2+1) < 3 {
		goto f
	}
	J = aM
	K = b + 56 + aM<<2
an:
	dl = *(*int32)(unsafe.Add(a, uint32(K)))
	if dl == 0 {
		ai = J
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if dm != 0 {
		goto ao
	}
	ai = J + 1
	goto a
W:
	aJ = 0
	di = m.G1
	dj = Fn4020(m, l3, a3, b+64, aJ, b+56, l2, ak, di+54341, aJ)
	a = m.M
	if dj < aJ {
		goto c
	}
	goto D
x:
	if l2 != 2 {
		goto Y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a6 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a6 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a7 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a7 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	goto f
y:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a5 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a5 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = 0
	dd = m.G1
	de = Fn4020(m, l3, a3, b+64, aG, b+56, l2, ak, dd+54341, aG)
	a = m.M
	if de < aG {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto D
X:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a4 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a4 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	goto y
ao:
	dn = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if dn == 0 {
		goto Z
	}
	do = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if do == 0 {
		goto aa
	}
	bc = J + 4
	if bc != 2 {
		J = bc
		K = K + 16
		goto an
	}
	goto f
ab:
	dt = m.Env.PyObject_GetAttr(m, i, bd)
	a = m.M
	f = dt
	goto ac
l:
	if ac == 0 {
		N = aa
		O = ab
		P = ad
		Q = ae
		goto i
	}
	n = 0
	o = aa
	p = ab
	v = ac
	q = ad
	r = ae
	goto b
E:
	aZ = 0
	cN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cN {
		aa = ap
		ab = aZ
		ac = aq
		ad = ar
		ae = as
		goto l
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cO
	if cO != 0 {
		aa = ap
		ab = aZ
		ac = aq
		ad = ar
		ae = as
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aa = ap
	ab = aZ
	ac = aq
	ad = ar
	ae = as
	goto l
g:
	bn = m.Env.PyObject_RichCompare(m, g, R, int32(2))
	a = m.M
	if bn != 0 {
		c = bn
		goto h
	}
	aP = 0
	ao = g
	ap = aP
	aq = aP
	ar = 269
	as = aP
	goto E
z:
	bm = m.G1
	Fn3936(m, bm+54313, 269, bm+2454)
	a = m.M
	w = 0
	goto k
af:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dA = m.G10
	if aO == dA {
		goto g
	}
	dB = m.G26
	if aO != dB {
		goto at
	}
	dC = m.G18
	if g == R {
		c = dC
		goto h
	}
	goto g
at:
	dD = m.G27
	if aO != dD {
		goto g
	}
	dE = m.G18
	if g == R {
		c = dE
		goto h
	}
	dF = m.G17
	dG = m.G18
	dH = m.Env.PyUnicode_Equal(m, g, R)
	a = m.M
	if dH != 0 {
		goto au
	}
	bl = dF
av:
	c = bl
	goto h
au:
	bl = dG
	goto av
F:
	cM = m.G1
	Fn3936(m, cM+54313, cJ, cM+2454)
	a = m.M
	C = 0
	D = cK
	E = cL
	F = c
	goto j
G:
	cI = 0
	cJ = 270
	cK = cI
	cL = cI
	goto F
ag:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aw
	}
	dK = m.G22
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bs, dL)
	a = m.M
	if dM == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	bt = Fn3943(m, aQ)
	a = m.M
	if bt == 0 {
		goto G
	}
	h = bt
	goto B
ah:
	dQ = m.Env.PyObject_GetAttr(m, i, bu)
	a = m.M
	j = dQ
	goto ai
aj:
	dR = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[23])))
	dS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bA == 0 {
		goto ax
	}
	dT = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, j, bz)
	a = m.M
	s = dT
ay:
	if s != 0 {
		goto az
	}
	n = j
	o = 0
	p = bx
	v = h
	q = bw
	r = c
	goto b
ax:
	dU = m.Env.PyObject_GetAttr(m, j, bz)
	a = m.M
	s = dU
	goto ay
az:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto H
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	dV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dW = m.G12
	if dV == dW {
		goto aA
	}
	t = 0
	bH = b + 64 | 4
	x = h
	bI = -2147483646
aB:
	dX = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	dY = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[24])))
	if y == 0 {
		goto aC
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bJ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ + 1
aD:
	d = m.Env.PyObject_Vectorcall(m, x, bH, bI, y)
	a = m.M
	if t == 0 {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bK {
		goto s
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bL
	if bL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bM {
		goto I
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	if bN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto K
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	if d != 0 {
		goto aE
	}
	bS = m.G1
	Fn3936(m, bS+54313, 270, bS+2454)
	a = m.M
	aT = 0
	C = aT
	D = aT
	E = aT
	F = c
	goto j
aA:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bD {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bD + 1
aF:
	bE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bE {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bE + 1
aG:
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	t = aS
	bH = b + 64
	x = aR
	bI = 3
	goto aB
t:
	at = e
	au = e
	av = d
	aw = 272
	ax = c
	goto ak
aC:
	cG = 270
	if t != 0 {
		ao = t
		ap = s
		aq = x
		ar = cG
		as = c
		goto E
	}
	cH = 0
	n = cH
	o = s
	p = cH
	v = x
	q = cG
	r = c
	goto b
aE:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bT + 1
aH:
	dZ = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[18])))
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bV == 0 {
		goto aI
	}
	d1 = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, i, bU)
	a = m.M
	k = d1
aJ:
	bW = 271
	bX = 0
	if k != 0 {
		goto aK
	}
	n = 0
	o = bX
	p = d
	v = d
	q = bW
	r = c
	goto b
aI:
	d2 = m.Env.PyObject_GetAttr(m, i, bU)
	a = m.M
	k = d2
	goto aJ
aK:
	d3 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[25])))
	d4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bZ == 0 {
		goto aL
	}
	d5 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, k, bY)
	a = m.M
	z = d5
aM:
	if z != 0 {
		goto aN
	}
	n = k
	o = bX
	p = d
	v = d
	q = bW
	r = c
	goto b
aL:
	d6 = m.Env.PyObject_GetAttr(m, k, bY)
	a = m.M
	z = d6
	goto aM
aN:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b0 {
		goto M
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	d7 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[26])))
	if A != 0 {
		goto aO
	}
	ca = z
	cb = d
aP:
	aa = ca
	ab = d
	ac = cb
	ad = 271
	ae = c
	goto l
aQ:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cc + 1
aR:
	cd = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[21])))
	aU = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[27])))
	eb = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ea, aU, eb)
	a = m.M
	if T == 0 {
		goto aS
	}
	ce = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ce {
		l = T
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ce + 1
	l = T
N:
	ef = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eg = m.G12
	if ef == eg {
		goto aT
	}
	U = l
	L = 0
	cl = b + 68
	cm = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	cn = 0
	V = Fn3935(m, U, cl, cm, cn)
	a = m.M
	if L == cn {
		goto u
	}
	co = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < co {
		goto u
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cp
	if cp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cq {
		goto O
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cr
	if cr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	if V == 0 {
		goto t
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ei = m.G12
	if eh == ei {
		goto aV
	}
	u = 0
	B = e
	am = b + 68
	an = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	cw = 0
	Y = Fn3935(m, B, am, an, cw)
	a = m.M
	if u == cw {
		goto w
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cx {
		goto w
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cy
	if cy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	cz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cz {
		goto P
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cA
	if cA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
P:
	cB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cB {
		goto Q
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cC
	if cC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	if Y != 0 {
		goto aW
	}
	cJ = 272
	cK = e
	cL = d
	goto F
aO:
	b2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b2 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = b2 + 1
aX:
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[28])))
	e = m.Env.PyObject_VectorcallMethod(m, d9, b+64, int32(-2147483646), A)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	b5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	b7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	if e != 0 {
		goto aQ
	}
	b9 = 0
	ca = b9
	cb = b9
	goto aP
aS:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto aY
	}
	ec = m.G22
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, cf, ed)
	a = m.M
	if ee == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cg = Fn3943(m, aU)
	a = m.M
	if cg == 0 {
		goto t
	}
	l = cg
	goto N
aT:
	aV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ch {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ch + 1
aZ:
	ci = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ci {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ci + 1
a0:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto U
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	U = aV
	L = aW
	cl = b + 64
	cm = 2
	goto aU
aV:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cs {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cs + 1
a1:
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ct {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ct + 1
a2:
	aX = 2
	aY = b + 64
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cu {
		u = X
		B = W
		am = aY
		an = aX
		goto v
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cv
	if cv != 0 {
		u = X
		B = W
		am = aY
		an = aX
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = X
	B = W
	am = aY
	an = aX
	goto v
aW:
	cD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cD {
		goto V
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE
	if cE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	ej = m.G5
	ek = m.G18
	el = m.G17
	if Y == ej {
		goto a3
	}
	Z = ek
a4:
	cF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if !(cF <= 1073741823) {
		C = Z
		D = e
		E = d
		F = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cF + 1
	C = Z
	D = e
	E = d
	F = c
	goto j
a3:
	Z = el
	goto a4
}
func Fn5003(m *base.Module) int32 {
	a := m.M
	var aI, b, Q, c, h, aJ, aK, aL, R, aM, aN, aO, aP, aQ, aR, S int32
	var T, L, aS, aT, aU, aV, U, V, N, aW, aX, aY, aZ, W, G, a0 int32
	var a1, a2, a3, a4, X, t, a5, a6, a7, a8, a9, ba, bb, Y, k, bc int32
	var bd, be, bf, bg, bh, bi, bj, Z, A, bk, bl, bm, bn, bo, aa, u int32
	var bp, bq, br, bs, bt, bu, bv, ab, B, bw, bx, by, bz, bA, bB, ac int32
	var f, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, ad, v, bN, bO int32
	var bP, bQ, bR, bS, bT, ae, H, bU, bV, bW, bX, bY, af, C, bZ, b0 int32
	var b1, b2, b3, b4, ag, l, b5, ah, b6, b7, b8, b9, ca, cb, ai, n int32
	var cc, cd, ce, cf, cg, ch, ci, aj, w, cj, ck, cl, cm, cn, co, cp int32
	var ak, d, cq, cr, cs, al, ct, cu, cv, cw, cx, cy, cz, D, E, cA int32
	var cB, cC, cD, am, o, cE, cF, cG, cH, cI, cJ, cK, cL, an, p, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, ao, e, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, ap, i, c5, c6, c7, c8, c9, da, db, dc, dd, aq int32
	var g, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, ar, q, dp, dq int32
	var dr, ds, dt, du, dv, dw, as, r, dx, dy, dz, dA, dB, dC, dD, dE int32
	var at, F, dF, dG, dH, dI, dJ, dK, au, x, dL, dM, dN, dO, dP, dQ int32
	var dR, av, I, dS, dT, dU, dV, dW, aw, y, dX, dY, dZ, d0, d1, d2 int32
	var d3, ax, s, d4, d5, d6, d7, d8, d9, ea, eb, ay, j, ec, ed, ee int32
	var ef, eg, eh, ei, ej, ek, az, z, el, em, aA, en, eo, ep, eq, aB int32
	var J, er, es, et, eu, ev, aC, aD, aE, O, aF, P, aG, aH, K int32
	var ew, ex, ey, ez int64
	aI = m.G0
	b = aI - 240
	m.G0 = b
	Q = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		K = Q
		goto b
	}
	h = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aL
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	S = Fn5021(m, b+124, b+128, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39]))) = S
	if S == 0 {
		goto a
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	L = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[36])))
	aU = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[41])))
	aV = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[42])))
	U = Fn5021(m, b+120, b+128, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[43]))) = U
	if U == T {
		goto a
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = V
	N = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[36])))
	aY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[45])))
	aZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[46])))
	W = Fn5021(m, b+116, b+128, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[47]))) = W
	if W == V {
		goto a
	}
	G = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[36])))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[50])))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[51])))
	X = Fn5021(m, b+112, b+128, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[52]))) = X
	if X == 0 {
		goto a
	}
	t = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[36])))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[57])))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[58])))
	Y = Fn5021(m, b+108, b+128, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[59]))) = Y
	if Y == 0 {
		goto a
	}
	k = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36])))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
	Z = Fn5021(m, b+104, b+128, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[66]))) = Z
	if Z == 0 {
		goto a
	}
	A = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bk
	ew = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = ew
	bl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[36])))
	bn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[69])))
	bo = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[70])))
	aa = Fn5021(m, b+100, b+128, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[71]))) = aa
	if aa == 0 {
		goto a
	}
	u = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[36])))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[74])))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[75])))
	ab = Fn5021(m, b+96, b+128, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[76]))) = ab
	if ab == 0 {
		goto a
	}
	B = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[36])))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[78])))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[79])))
	ac = Fn5021(m, b+92, b+128, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[80]))) = ac
	if ac == 0 {
		goto a
	}
	f = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bM
	ad = Fn5021(m, b+88, b+128, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89]))) = ad
	if ad == 0 {
		goto a
	}
	v = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[36])))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[92])))
	bT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[93])))
	ae = Fn5021(m, b+84, b+128, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[94]))) = ae
	if ae == 0 {
		goto a
	}
	H = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[36])))
	bX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[97])))
	bY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[98])))
	af = Fn5021(m, b+80, b+128, bW, bX, bY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99]))) = af
	if af == 0 {
		goto a
	}
	C = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[36])))
	b3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[102])))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[103])))
	ag = Fn5021(m, b+76, b+128, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[104]))) = ag
	if ag == 0 {
		goto a
	}
	l = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b5
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	ca = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[107])))
	cb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[108])))
	ai = Fn5021(m, b+72, b+128, b9, ca, cb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109]))) = ai
	if ai == 0 {
		goto a
	}
	n = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ce
	ex = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = ex
	cf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[36])))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[112])))
	aj = Fn5021(m, b+68, b+128, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[113]))) = aj
	if aj == 0 {
		goto a
	}
	w = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[36])))
	co = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[115])))
	cp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[116])))
	ak = Fn5021(m, b+64, b+128, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[117]))) = ak
	if ak == 0 {
		goto a
	}
	d = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	ey = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ey
	cs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cs
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = al
	ct = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cz
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = E
	cA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cD
	am = Fn5021(m, b+60, b+128, cC, cB, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130]))) = am
	if am == 0 {
		goto a
	}
	o = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36])))
	cK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	cL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	an = Fn5021(m, b+56, b+128, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137]))) = an
	if an == 0 {
		goto a
	}
	p = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	cS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[141])))
	cT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[142])))
	ao = Fn5021(m, b+52, b+128, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[143]))) = ao
	if ao == 0 {
		goto a
	}
	e = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cY
	ez = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = ez
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c4
	ap = Fn5021(m, b+48, b+128, c3, c2, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150]))) = ap
	if ap == 0 {
		goto a
	}
	i = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = da
	db = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	dc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	aq = Fn5021(m, b+44, b+128, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159]))) = aq
	if aq == 0 {
		goto a
	}
	g = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = de
	df = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[36])))
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165])))
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = do
	ar = Fn5021(m, b+40, b+128, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167]))) = ar
	if ar == 0 {
		goto a
	}
	q = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[36])))
	dv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[169])))
	dw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[170])))
	as = Fn5021(m, b+36, b+128, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[171]))) = as
	if as == 0 {
		goto a
	}
	r = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[36])))
	dD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[173])))
	dE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[174])))
	at = Fn5021(m, b+32, b+128, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[175]))) = at
	if at == 0 {
		goto a
	}
	F = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[36])))
	dJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[177])))
	dK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[178])))
	au = Fn5021(m, b+28, b+128, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[179]))) = au
	if au == 0 {
		goto a
	}
	x = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[36])))
	dQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[182])))
	dR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[183])))
	av = Fn5021(m, b+24, b+128, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[184]))) = av
	if av == 0 {
		goto a
	}
	I = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[36])))
	dV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[186])))
	dW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[187])))
	aw = Fn5021(m, b+20, b+128, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[188]))) = aw
	if aw == 0 {
		goto a
	}
	y = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[36])))
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[190])))
	d3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[191])))
	ax = Fn5021(m, b+16, b+128, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[192]))) = ax
	if ax == 0 {
		goto a
	}
	s = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[36])))
	ea = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[197])))
	eb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[198])))
	ay = Fn5021(m, b+12, b+128, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[199]))) = ay
	if ay == 0 {
		goto a
	}
	j = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	ej = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[206])))
	ek = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[207])))
	az = Fn5021(m, b+8, b+128, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[208]))) = az
	if az == 0 {
		goto a
	}
	z = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = el
	em = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = em
	aA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	en = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[36])))
	ep = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[211])))
	eq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[212])))
	aB = Fn5021(m, b+4, b+128, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[213]))) = aB
	if aB == 0 {
		goto a
	}
	J = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = er
	es = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b))) = es
	et = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[36])))
	eu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[215])))
	ev = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[216])))
	aC = Fn5021(m, b, b+128, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[217]))) = aC
	if aC == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		K = 0
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	O = 0
	if aE == O {
		aH = O
		goto c
	}
	K = O
b:
	m.G0 = b + 240
	return K
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	K = aH
	goto b
a:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		K = Q
		goto b
	}
	P = -1
	aG = aF + P
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		K = P
		goto b
	}
	aH = P
	goto c
}
func Fn7245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, cV, b, am, an, cW, cX, cY, aN, cZ, aO, c0, aP, w, ao, aQ int32
	var ap, aR, O, aS, c1, c2, c3, c4, c5, z, aT, aU, aq, c6, c7, c8 int32
	var c9, ar, aV, da, as, db, A, aW, aX, dc, dd, de, aY, f, df, dg int32
	var P, at, aZ, a0, a1, a2, B, a3, a4, a5, c, Q, a6, a7, R, a8 int32
	var a9, dh, di, dj, dk, ba, S, dl, dm, dn, bb, bc, x, bd, do, be int32
	var dp, dq, dr, bf, ds, dt, bg, du, bh, bi, bj, bk, o, bl, bm, dv int32
	var dw, au, av, bn, bo, dx, T, U, C, aw, ax, g, bp, bq, ay, p int32
	var q, dy, az, br, bs, aA, bt, bu, aB, bv, dz, aC, dA, D, bw, bx int32
	var dB, dC, dD, by, h, dE, dF, V, aD, bz, bA, bB, bC, E, bD, bE int32
	var bF, dG, W, bG, bH, bI, bJ, F, dH, bK, bL, bM, bN, bO, bP, d int32
	var bQ, dI, aE, dJ, G, bR, bS, dK, dL, dM, bT, aF, n, bU, aG, dN int32
	var dO, e, bV, bW, bX, bY, dP, dQ, dR, aH, bZ, b0, aI, dS, aJ, H int32
	var b1, dT, dU, X, aK, b2, b3, b4, b5, I, r, b6, b7, dV, dW, s int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, Y, J, K, cj, ck int32
	var cl, cm, t, cn, co, cp, i, j, k, Z, cq, cr, L, cs, ct, u int32
	var l, y, aa, cu, cv, cw, cx, cy, aL, ab, ac, cz, cA, v, ad, cB int32
	var cC, ae, cD, cE, af, cF, cG, ag, cH, cI, ah, cJ, cK, ai, cL, cM int32
	var aj, cN, cO, ak, cP, cQ, al, cR, cS, cT, N int32
	var cU, dX, dY, dZ int64
	_, _, _, _ = c5, c9, dn, dr
	aM = 0
	cV = m.G0
	b = cV - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cU
	am = m.G1
	dX = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dZ
	if l3 == aM {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto a
	}
	if an == 0 {
		goto B
	}
	if l2 != 0 {
		goto C
	}
	cW = m.G1
	cX = Fn7221(m, l3, l1+l2<<2, b+80, b+112, 0, an, cW+61321)
	a = m.M
	if -1 < cX {
		goto ae
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	z = cY
af:
	if z == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ai == 0 {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cL {
		goto i
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cM
	if cM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aj == 0 {
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cN {
		goto j
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cO
	if cO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
j:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ak == 0 {
		goto k
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cP {
		goto k
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cQ
	if cQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if al == 0 {
		goto l
	}
	cR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cR {
		goto l
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cS
	if cS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	cT = m.G1
	Fn7181(m, cT+61291, 168, cT+3466)
	a = m.M
	N = 0
e:
	m.G0 = b + 144
	return N
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	ae = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ae == 0 {
		goto n
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cD {
		goto n
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cE
	if cE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if af == 0 {
		goto o
	}
	cF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cF {
		goto o
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cG
	if cG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ag == 0 {
		goto p
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cH {
		goto p
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cI
	if cI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ah == 0 {
		N = v
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cJ {
		N = v
		goto e
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cK
	if cK != 0 {
		N = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	N = v
	goto e
D:
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cz {
		v = ac
		goto f
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cA
	if cA != 0 {
		v = ac
		goto f
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	v = ac
	goto f
b:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aa == 0 {
		goto q
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cu {
		goto q
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cv
	if cv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	if l == 0 {
		goto r
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto r
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	cy = m.G1
	Fn7181(m, cy+61291, y, cy+3466)
	a = m.M
	aL = 0
	if u == aL {
		v = aL
		goto f
	}
	ab = u
	ac = aL
	goto D
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Z == 0 {
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto s
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	L = 0
	if i == L {
		u = j
		l = L
		y = k
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		u = j
		l = L
		y = k
		goto b
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ct
	if ct != 0 {
		u = j
		l = L
		y = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	u = j
	l = L
	y = k
	goto b
E:
	cp = 0
	i = cp
	j = cp
	k = 188
	goto c
F:
	if bb == 0 {
		d = c
		goto G
	}
	bc = 191
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		i = R
		j = c
		k = bc
		goto c
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bd
	do = m.G5
	if c != do {
		goto ag
	}
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be + 20102
	dp = m.G4
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, be+125025, b+64)
	a = m.M
	t = bd
d:
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cn {
		goto H
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = co
	if co != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	i = t
	j = c
	k = bc
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S + 61321
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S + 27635
	dl = m.G15
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, S+124861, b+16)
	a = m.M
	goto a
ah:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	aV = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[221])))
	as = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[222])))
	db = *(*int32)(unsafe.Add(a, uint32(as)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, da, as, db)
	a = m.M
	if A == ar {
		goto ai
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		f = A
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
	f = A
I:
	df = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dg = m.G12
	if df == dg {
		goto aj
	}
	B = f
	a3 = 0
	a4 = b + 80 | 4
	a5 = -2147483644
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	c = Fn7180(m, B, a4, a5)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Q == 0 {
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a6 {
		goto t
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a7
	if a7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	if c != 0 {
		goto al
	}
	i = R
	j = 0
	k = 188
	goto c
B:
	if l2 != 0 {
		goto C
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 61321
	c6 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c6
	c7 = m.G15
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, aq+109862, b)
	a = m.M
	goto a
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aN != 0 {
		w = aN
		goto am
	}
	cZ = m.G17
	aO = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < aO {
		goto an
	}
	c0 = m.G17
	*(*int32)(unsafe.Add(a, uint32(c0))) = aO + 1
an:
	aP = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aP
	w = aP
am:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao != 0 {
		goto ao
	}
	O = b + 80
u:
	aS = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(O)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS + 61321
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c2
	c3 = m.G15
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, aS+109862, b+48)
	a = m.M
	z = ao
	goto af
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aQ == 0 {
		O = b + 80 | 4
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ap == 0 {
		O = b + 80 | 8
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aR != 0 {
		goto ah
	}
	O = b + 80 | 12
	goto u
ai:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto ap
	}
	dc = m.G22
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, aX, dd)
	a = m.M
	if de == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aY = Fn7183(m, as)
	a = m.M
	if aY == 0 {
		goto E
	}
	f = aY
	goto I
aj:
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aZ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aZ + 1
aq:
	a0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a0 + 1
ar:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto K
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	B = at
	a3 = P
	a4 = b + 80
	a5 = 5
	goto ak
al:
	dh = m.G18
	if w == dh {
		goto L
	}
	di = m.G17
	if w == di {
		goto L
	}
	dj = m.G5
	if w != dj {
		goto as
	}
L:
	dk = m.G18
	bb = base.B2i32(w == dk)
	goto F
as:
	ba = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= ba {
		bb = ba
		goto F
	}
	i = 0
	j = c
	k = 190
	goto c
M:
	if K == 0 {
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cj {
		goto v
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ck
	if ck != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	if J == 0 {
		t = g
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cl {
		t = g
		goto d
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cm
	if cm != 0 {
		t = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	t = g
	goto d
g:
	J = aA
	K = az
	goto M
G:
	bQ = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[221])))
	aE = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[224])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aE, dJ)
	a = m.M
	if G == 0 {
		goto at
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bR + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	n = G
av:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bU + 1
aw:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	e = m.Env.PyObject_VectorcallMethod(m, dO, b+80, int32(-2147483647), aG)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bX
	bY = 193
	if e == bX {
		u = d
		l = aG
		y = bY
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dQ = m.G14
	if dP != dQ {
		goto O
	}
	dR = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, e)
	a = m.M
	if dR == 0 {
		goto O
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		b0 = aH
		goto ax
	}
	bZ = aH + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	b0 = bZ
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	aJ = b0
	H = e
ay:
	if 1073741823 < aJ {
		goto P
	}
	b1 = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	dT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dU = m.G12
	if dT == dU {
		goto az
	}
	I = n
	r = 0
	b6 = b + 84
	b7 = -2147483648
aA:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	dW = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[226])))
	if s == 0 {
		Y = r
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b8 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b8 + 1
aB:
	b9 = m.Env.PyObject_Vectorcall(m, I, b6, b7, s)
	a = m.M
	if r == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cb
	if cb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	cc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cc {
		goto Q
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cd
	if cd != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto R
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ci
	if b9 != 0 {
		ab = d
		ac = b9
		goto D
	}
	Y = ci
w:
	i = Y
	j = d
	k = 193
	goto c
ag:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = m.G16
	dt = m.G1
	if bf == ds {
		goto aC
	}
	bg = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[227])))
	du = m.G35
	if bf != du {
		goto aD
	}
aC:
	bh = m.Env.PyDict_Size(m, c)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if bi <= 1073741823 {
		goto aE
	}
	C = c
	aw = 1
	ax = bh
T:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	if C != 0 {
		g = C
		bp = aw
		bq = ax
		goto U
	}
	t = 0
	goto d
U:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ay
	p = ay
	q = ay
aF:
	dy = Fn7234(m, g, bq, b+136, b+140, b+132, bp)
	a = m.M
	switch dy + 1 {
	case 0:
		J = p
		K = q
		goto M
	case 1:
		goto aG
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if q == 0 {
		goto y
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p == 0 {
		goto z
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto z
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	bv = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[221])))
	aC = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[228])))
	dA = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dz, aC, dA)
	a = m.M
	if D == aB {
		goto aH
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bw {
		h = D
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bw + 1
	h = D
V:
	dE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dF = m.G12
	if dE == dF {
		goto aI
	}
	E = h
	bD = 0
	bE = -2147483646
	bF = b + 84
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD
	dG = Fn7180(m, E, bF, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dG
	W = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if W == 0 {
		goto A
	}
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto A
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bH
	if bH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bI {
		goto W
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bJ
	if bJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	F = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if F == 0 {
		goto g
	}
	dH = m.Env.PyDict_SetItem(m, x, az, F)
	a = m.M
	if dH != 0 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bK {
		goto X
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bL
	if bL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	p = aA
	q = az
	goto aF
Y:
	g = o
	bp = bk
	bq = 0
	goto U
aD:
	if bg == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bk = 0
	o = m.Env.PyObject_VectorcallMethod(m, bg, b+80, int32(-2147483647), bk)
	a = m.M
	if o != 0 {
		goto aL
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl
	t = bl
	goto d
aE:
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + bj
	C = c
	aw = bj
	ax = bh
	goto T
h:
	C = T
	aw = 0
	ax = U
	goto T
aK:
	dx = m.Env.PyObject_GetIter(m, c)
	a = m.M
	T = dx
	U = 0
	goto h
aL:
	bm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dv = m.G13
	if bm == dv {
		goto Y
	}
	dw = m.G14
	if bm == dw {
		goto Y
	}
	au = m.Env.PyObject_GetIter(m, o)
	a = m.M
	av = 0
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		T = au
		U = av
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		T = au
		U = av
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	T = au
	U = av
	goto h
aG:
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		goto Z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	if bN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	Fn7168(m, q)
	a = m.M
	Fn7168(m, p)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto aa
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	d = x
	goto G
aH:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto aM
	}
	dB = m.G22
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bx, dC)
	a = m.M
	if dD == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	by = Fn7183(m, aC)
	a = m.M
	if by == 0 {
		goto g
	}
	h = by
	goto V
aI:
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bz {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bz + 1
aN:
	bA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bA {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bA + 1
aO:
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto ab
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	E = aD
	bD = V
	bE = 3
	bF = b + 80
	goto aJ
at:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto ac
	}
	dK = m.G22
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bS, dL)
	a = m.M
	if dM != 0 {
		goto aP
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bT
	Y = bT
	goto w
ac:
	aF = Fn7183(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	if aF == 0 {
		Y = R
		goto w
	}
	n = aF
	goto av
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
O:
	aI = m.Env.PySequence_List(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	if aI == 0 {
		u = d
		l = e
		y = bY
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = dS
	H = aI
	goto ay
az:
	X = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b2 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b2 + 1
aQ:
	b3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b3 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b3 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	b4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b4 {
		goto ad
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	I = X
	r = aK
	b6 = b + 80
	b7 = 1
	goto aA
}
func Fn8059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cA, b, aD, cB, af, ag, aE, cC, cD, aF, cE, aG, cF, aH, ah, cG int32
	var P, cH, cI, cJ, Q, aI, aJ, ai, aK, cK, aL, cL, aM, s, c, j int32
	var cM, aN, cN, aO, cO, R, cP, cQ, cR, S, aP, aQ, aR, cS, k, aS int32
	var aT, cT, aU, cU, aV, cV, cW, t, T, aW, aX, aY, cX, aZ, cY, aj int32
	var cZ, H, a0, a1, c0, c1, c2, ak, al, a2, a3, am, c3, c4, an, a4 int32
	var a5, a6, ao, a7, o, h, a8, ap, c5, z, c6, a9, c7, ba, c8, c9 int32
	var da, bb, bc, bd, be, db, dc, dd, de, df, dg, dh, p, bf, bg, bh int32
	var aq, di, dj, A, bi, bj, dk, dl, U, ar, bk, bl, bm, bn, I, B int32
	var bo, bp, d, bq, br, bs, bt, bu, bv, bw, bx, dm, C, dn, as, u int32
	var do, by, at, bz, au, bA, dp, V, v, w, bB, dq, av, dr, J, bC int32
	var bD, ds, dt, du, bE, aw, bF, l, bG, bH, bI, bJ, dv, dw, dx, dy int32
	var q, bK, bL, bM, W, ax, bN, bO, bP, bQ, bR, bS, ay, X, dz, dA int32
	var dB, dC, bT, i, bU, dD, dE, dF, dG, bV, bW, bX, bY, dH, dI, bZ int32
	var b0, b1, b2, b3, az, b4, b5, aA, b6, b7, b8, b9, ca, dJ, dK, Y int32
	var dL, dM, K, cb, cc, cd, D, Z, ce, cf, dN, dO, dP, dQ, dR, dS int32
	var E, cg, ch, L, N, aa, ci, cj, ck, cl, cm, e, f, g, ab, cn int32
	var co, n, F, G, ac, cp, cq, cr, cs, ct, aB, aC, x, y, cu, cv int32
	var r, ad, cw, cx, ae, cy, cz, O int32
	var dT int64
	_, _ = cJ, cR
	cA = m.G0
	b = cA - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aD = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
	dT = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dT
	if l3 == 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto h
	}
	if af == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 71583
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 125320
	cP = m.G15
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, R+124861, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	aR = m.G1
	Fn7921(m, aR+71529, 113, aR+2740)
	a = m.M
	O = 0
e:
	m.G0 = b + 112
	return O
s:
	aS = 0
	aT = 127
	if k != 0 {
		goto V
	}
	e = aS
	f = 0
	g = aT
a:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ab == 0 {
		n = e
		F = f
		G = g
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cn {
		n = e
		F = f
		G = g
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = co
	if co != 0 {
		n = e
		F = f
		G = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	n = e
	F = f
	G = g
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac == 0 {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto j
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		goto k
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cs
	if cs != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	ct = m.G1
	Fn7921(m, ct+71529, G, ct+2740)
	a = m.M
	aB = 0
	aC = F
W:
	if aC == 0 {
		r = aB
		goto f
	}
	x = aB
	y = aC
g:
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cu {
		r = x
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cv
	if cv != 0 {
		r = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = x
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ad == 0 {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cw {
		goto l
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cx
	if cx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae == 0 {
		O = r
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cy {
		O = r
		goto e
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cz
	if cz != 0 {
		O = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	O = r
	goto e
X:
	cS = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	k = cS
	goto s
m:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	cM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[231])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aO == j {
		goto X
	}
	cO = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	k = cO
	goto s
q:
	if l2 != 1 {
		goto U
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aK {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	cK = m.G17
	aL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < aL {
		goto Z
	}
	cL = m.G17
	*(*int32)(unsafe.Add(a, uint32(cL))) = aL + 1
Z:
	aM = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	s = aM
	goto m
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Q == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
r:
	cC = m.G1
	cD = Fn8050(m, l3, l1+l2<<2, b+64, b+56, l2, af, cC+71583)
	a = m.M
	if cD < 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF != 0 {
		ah = aF
		goto aa
	}
	cE = m.G17
	aG = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aG {
		goto ab
	}
	cF = m.G17
	*(*int32)(unsafe.Add(a, uint32(cF))) = aG + 1
ab:
	aH = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	ah = aH
aa:
	if l2 != 0 {
		s = ah
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cG != 0 {
		s = ah
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 71583
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 125320
	cH = m.G15
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, P+124861, b+32)
	a = m.M
	goto h
T:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aE {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aE + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	goto r
V:
	cT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[232])))
	cU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if aV == 0 {
		goto ad
	}
	cV = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, k, aU)
	a = m.M
	t = cV
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if t == 0 {
		goto af
	}
	if 1073741823 < T {
		goto t
	}
	aW = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto u
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cX = m.G5
	if t != cX {
		goto ag
	}
	aZ = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[233])))
	aj = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[234])))
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cY, aj, cZ)
	a = m.M
	if H == 0 {
		goto ah
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a0 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	o = H
aj:
	h = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	a8 = 0
	ap = 128
	if h != 0 {
		goto ak
	}
	e = a8
	f = 0
	g = ap
	goto a
ad:
	cW = m.Env.PyObject_GetAttr(m, k, aU)
	a = m.M
	t = cW
	goto ae
v:
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	e = 0
	f = cl
	g = cm
	goto a
af:
	if T <= 1073741823 {
		goto al
	}
	e = aS
	f = 0
	g = aT
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
am:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	an = m.Env.PyObject_VectorcallMethod(m, c4, b+64, int32(-2147483647), am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto w
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if an != 0 {
		r = an
		goto f
	}
	e = am
	f = 0
	g = 137
	goto a
ah:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto x
	}
	c0 = m.G22
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, a1, c1)
	a = m.M
	if c2 != 0 {
		goto an
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	n = ak
	F = ak
	G = 128
	goto b
x:
	al = Fn7926(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	if al != 0 {
		o = al
		goto aj
	}
	a2 = 0
	n = a2
	F = a2
	G = 128
	goto b
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
al:
	a6 = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	ao = 0
	a7 = 127
	if a6 != 0 {
		e = ao
		f = ao
		g = a7
		goto a
	}
	ck = k
	cl = ao
	cm = a7
	goto v
ak:
	c5 = m.G26
	z = *(*int32)(unsafe.Add(a, uint32(c5)))
	if z < 1073741824 {
		goto ao
	}
	c6 = m.G26
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c6
ap:
	c7 = m.G26
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = c7
y:
	c9 = m.G26
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = c9
	da = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(da)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+52))
	bd = *(*int32)(unsafe.Add(a, uint32(bb)+56))
	if bd == 0 {
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if be == 0 {
		goto z
	}
	db = m.G13
	dc = m.T0[be].(func(*base.Module, int32, int32) int32)(m, db, h)
	a = m.M
	p = dc
A:
	if p != 0 {
		goto aq
	}
	e = a8
	f = 0
	g = ap
	goto a
ar:
	ba = m.G26
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ba
	*(*int32)(unsafe.Add(a, uint32(ba))) = z + 2
	if 1073741821 < z {
		goto y
	}
	c8 = m.G26
	*(*int32)(unsafe.Add(a, uint32(c8))) = z + 3
	goto y
ao:
	a9 = m.G26
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(a9))) = z + 1
	if z != 1073741823 {
		goto ar
	}
	goto ap
z:
	if bc == 0 {
		goto as
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if dd != 0 {
		de = m.G13
		df = Fn7924(m, de, h)
		a = m.M
		p = df
		goto A
	}
as:
	dg = m.G13
	dh = Fn7925(m, dg, h)
	a = m.M
	p = dh
	goto A
aq:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto B
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
at:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	A = m.Env.PyObject_VectorcallMethod(m, dj, b+64, int32(-2147483647), aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto C
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if A == 0 {
		e = p
		f = aq
		g = ap
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dl = m.G12
	if dk == dl {
		goto au
	}
	I = o
	B = 0
	bo = b + 68
	bp = -2147483646
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	d = Fn7914(m, I, bo, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if B == 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto D
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	bu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		goto F
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	if bx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if d != 0 {
		goto aw
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	L = dm
	N = 128
ax:
	aa = 0
	if L == aa {
		e = aa
		f = d
		g = N
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ci {
		e = aa
		f = d
		g = N
		goto a
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cj
	if cj != 0 {
		e = aa
		f = d
		g = N
		goto a
	}
	ck = L
	cl = d
	cm = N
	goto v
au:
	U = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bk {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bk + 1
ay:
	bl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bl {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bl + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	I = U
	B = ar
	bo = b + 64
	bp = 3
	goto av
aw:
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(C)+92))
	as = dn
aA:
	u = *(*int32)(unsafe.Add(a, uint32(as)))
	if u == 0 {
		goto aB
	}
	do = m.G5
	if u != do {
		goto aC
	}
aB:
	by = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if by != 0 {
		as = by
		goto aA
	}
	at = 0
	V = at
	v = at
	w = at
aD:
	bB = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[233])))
	av = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[237])))
	dr = *(*int32)(unsafe.Add(a, uint32(av)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dq, av, dr)
	a = m.M
	if J == 0 {
		goto aE
	}
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bC + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	l = J
aG:
	bG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+52))
	bI = *(*int32)(unsafe.Add(a, uint32(bG)+56))
	if bI == 0 {
		goto H
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if bJ == 0 {
		goto H
	}
	dv = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, l, d)
	a = m.M
	q = dv
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	if q != 0 {
		goto aH
	}
	ay = l
J:
	Fn7887(m, ay)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	dz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn7887(m, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	dA = m.G36
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = Fn8060(m, C, dB)
	a = m.M
	if dC != 0 {
		goto aI
	}
	cg = X
	ch = 130
aJ:
	Fn8062(m, C, v, V, w)
	a = m.M
	L = cg
	N = ch
	goto ax
aC:
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bz {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bz + 1
aK:
	au = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bA + 1
aL:
	dp = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	V = u
	v = au
	w = dp
	goto aD
aE:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto K
	}
	ds = m.G22
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bD, dt)
	a = m.M
	if du != 0 {
		goto aM
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
	ay = bE
	goto J
K:
	aw = Fn7926(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	bF = 0
	if aw == bF {
		ay = bF
		goto J
	}
	l = aw
	goto aG
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
H:
	if bH == 0 {
		goto aN
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	if dw != 0 {
		dx = Fn7924(m, l, d)
		a = m.M
		q = dx
		goto I
	}
aN:
	dy = Fn7925(m, l, d)
	a = m.M
	q = dy
	goto I
aH:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto L
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bM = *(*int32)(unsafe.Add(a, uint32(C)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = V
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	if W == ax {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	if v == 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	if bQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	if w == 0 {
		x = q
		y = d
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		x = q
		y = d
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		x = q
		y = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = q
	y = d
	goto g
aI:
	bT = m.G1
	Fn7921(m, bT+71529, 130, bT+2740)
	a = m.M
	Fn8061(m, C, b+104, b+108, b+100)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bU + 1
aO:
	dD = m.G18
	if s == dD {
		goto M
	}
	dE = m.G17
	if s == dE {
		goto M
	}
	dF = m.G5
	if s != dF {
		goto aP
	}
M:
	dG = m.G18
	bW = base.B2i32(s == dG)
aQ:
	if bW == 0 {
		goto aR
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bX + 1
aS:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bZ = m.Env.PyObject_VectorcallMethod(m, dI, b+64, int32(-2147483647), bY)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if bZ != 0 {
		goto aT
	}
	D = 133
c:
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn8063(m, Z, b+84, b+80, b+76)
	a = m.M
	Fn8061(m, Z, b+96, b+92, b+88)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto O
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn8062(m, Z, dN, dO, dP)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn7949(m, Z, dQ, dR, dS)
	a = m.M
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	cg = i
	ch = D
	goto aJ
aP:
	bV = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= bV {
		bW = bV
		goto aQ
	}
	D = 132
	goto c
aR:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ca
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dK
	Y = 135
	dL = m.G9
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	K = Fn7914(m, dM, b+68, -2147483647)
	a = m.M
	if K == ca {
		D = Y
		goto c
	}
	cb = 0
	Fn7959(m, K, cb, cb, i)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cc {
		D = Y
		goto c
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cd
	if cd != 0 {
		D = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	D = Y
	goto c
aT:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto P
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b4 {
		goto Q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = b5
	if b5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b6 {
		goto R
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = b7
	if b7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto S
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Fn8062(m, C, v, V, w)
	a = m.M
	aB = bZ
	aC = d
	goto W
}
func Fn8513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, ca, b, cb, c, d, cc, cd, aI, i, j, aJ, aK, k, l, aL int32
	var ce, aM, aN, aO, cf, cg, n, aP, o, aQ, ch, aR, aS, ci, cj, ck int32
	var p, aT, cl, q, aU, cm, r, aV, cn, s, aW, co, t, aX, cp, u int32
	var aY, cq, v, aZ, cr, w, a0, cs, x, a1, ct, y, a2, cu, z, a3 int32
	var cv, A, a4, cw, B, a5, cx, C, a6, cy, D, a7, cz, E, a8, cA int32
	var F, a9, cB, G, ba, cC, H, bb, cD, I, bc, cE, J, bd, cF, K int32
	var be, cG, L, bf, cH, N, bg, cI, O, bh, cJ, P, bi, cK, Q, bj int32
	var cL, R, bk, cM, S, bl, cN, T, bm, cO, U, bn, cP, V, bo, cQ int32
	var W, bp, cR, X, bq, e, br, cS, Y, bs, cT, Z, bt, cU, aa, bu int32
	var cV, ab, bv, cW, ac, bw, cX, ad, bx, cY, ae, by, cZ, af, bz, c0 int32
	var ag, bA, c1, ah, bB, c2, ai, bC, c3, aj, bD, c4, ak, bE, c5, al int32
	var bF, c6, am, bG, c7, an, bH, c8, ao, bI, c9, ap, bJ, da, aq, bK int32
	var db, ar, bL, dc, as, bM, dd, at, bN, de, au, bO, df, av, bP, dg int32
	var aw, bQ, dh, ax, bR, di, ay, bS, dj, az, bT, dk, aA, bU, dl, aB int32
	var bV, dm, aC, bW, dn, aD, bX, do, aE, bY, bZ, f, dp, dq, dr, b0 int32
	var aF, g, b1, b2, b3, b4, ds, b5, dt, aG, h, b6, b7, du, b8, b9 int32
	_ = dr
	aH = 0
	ca = m.G0
	b = ca - 320
	m.G0 = b
	base.MemoryFill(m, b+176, aH, int32(136))
	cb = m.G1
	base.MemoryCopy(m, b+32, cb+893600, int32(140))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aH {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+87)))
	if cd&4 == 0 {
		goto j
	}
	aI = l1 + l2<<2
	i = 0
k:
	j = i << 2
	aJ = *(*int32)(unsafe.Add(a, uint32(l3+16+j)))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aK == 0 {
		goto l
	}
	k = b + 176
	l = b + 32 | 4
	aL = aK
m:
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ce == aJ {
		goto n
	}
	aM = 4
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if aN != 0 {
		k = k + aM
		l = l + aM
		aL = aN
		goto m
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	aO = b + 32
	cf = m.G1
	cg = Fn8453(m, aJ, aO, aO, b+316, cf+70634)
	a = m.M
	switch cg + 1 {
	case 0:
		goto a
	default:
	case 2:
		goto o
	}
g:
	aR = i + 1
	if aR != d {
		i = aR
		goto k
	}
p:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ck != 0 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aT + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = p
q:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cl != 0 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aU + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = q
s:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cm != 0 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aV + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = r
u:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cn != 0 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aW + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = s
w:
	co = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if co != 0 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aX + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = t
y:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cp != 0 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aY + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = u
A:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cq != 0 {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
C:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cr != 0 {
		goto E
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a0 + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = w
E:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cs != 0 {
		goto G
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a1 + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
G:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if ct != 0 {
		goto I
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a2 + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = y
I:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cu != 0 {
		goto K
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a3 + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = z
K:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cv != 0 {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a4 + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = A
M:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cw != 0 {
		goto O
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a5 + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = B
O:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cx != 0 {
		goto Q
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a6 + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = C
Q:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cy != 0 {
		goto S
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+64))
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a7 + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = D
S:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cz != 0 {
		goto U
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+68))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = E
U:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cA != 0 {
		goto W
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+72))
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a9 + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = F
W:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cB != 0 {
		goto Y
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ba {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ba + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = G
Y:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cC != 0 {
		goto aa
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bb + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = H
aa:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cD != 0 {
		goto ac
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bc + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = I
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cE != 0 {
		goto ae
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bd + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = J
ae:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cF != 0 {
		goto ag
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+92))
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = be + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = K
ag:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cG != 0 {
		goto ai
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bf + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = L
ai:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cH != 0 {
		goto ak
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bg {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bg + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = N
ak:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cI != 0 {
		goto am
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bh {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bh + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = O
am:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cJ != 0 {
		goto ao
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bi {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bi + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = P
ao:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cK != 0 {
		goto aq
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bj {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bj + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = Q
aq:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cL != 0 {
		goto as
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bk {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bk + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = R
as:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cM != 0 {
		goto au
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bl {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bl + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = S
au:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cN != 0 {
		goto aw
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bm {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bm + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = T
aw:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cO != 0 {
		goto ay
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bn {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bn + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = U
ay:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cP != 0 {
		goto aA
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bo {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bo + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = V
aA:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cQ != 0 {
		goto aC
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bp {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bp + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = W
aC:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cR != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bq + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = X
b:
	ds = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < b5 {
		goto aF
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(dt))) = b5 + 1
aF:
	aG = 0
aG:
	h = *(*int32)(unsafe.Add(a, uint32(b+176+aG)))
	if h == 0 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b6 {
		goto c
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b7
	if b7 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	du = m.G5
	b8 = aG + 4
	if b8 != 136 {
		aG = b8
		goto aG
	}
	b9 = du
aH:
	m.G0 = b + 320
	return b9
h:
	aF = b0
aI:
	g = *(*int32)(unsafe.Add(a, uint32(b+176+aF)))
	if g == 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	b3 = aF + 4
	if b3 != 136 {
		aF = b3
		goto aI
	}
	b4 = m.G1
	Fn8325(m, b4+70593, 1288, b4+2515)
	a = m.M
	b9 = 0
	goto aH
a:
	b0 = 0
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 70634
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 27635
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, f+124861, b)
	a = m.M
	b0 = bZ
	goto h
e:
	if l2 != 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if br < 1073741824 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e
i:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bs {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bs + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Y
aL:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cT != 0 {
		goto aM
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bt {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bt + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Z
aM:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cU != 0 {
		goto aO
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bu + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aa
aO:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cV != 0 {
		goto aQ
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bv {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bv + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ab
aQ:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cW != 0 {
		goto aS
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bw {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bw + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ac
aS:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cX != 0 {
		goto aU
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bx {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bx + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ad
aU:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cY != 0 {
		goto aW
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+36))
	by = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < by {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = by + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ae
aW:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cZ != 0 {
		goto aY
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bz {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bz + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = af
aY:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c0 != 0 {
		goto a0
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bA {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bA + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ag
a0:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if c1 != 0 {
		goto a2
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bB {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bB + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ah
a2:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if c2 != 0 {
		goto a4
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bC {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bC + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ai
a4:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if c3 != 0 {
		goto a6
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bD {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bD + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aj
a6:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if c4 != 0 {
		goto a8
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bE {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bE + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ak
a8:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if c5 != 0 {
		goto ba
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bF {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bF + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = al
ba:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if c6 != 0 {
		goto bc
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bG {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bG + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = am
bc:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if c7 != 0 {
		goto be
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bH {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bH + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = an
be:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c8 != 0 {
		goto bg
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bI {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bI + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ao
bg:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if c9 != 0 {
		goto bi
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bJ {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bJ + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ap
bi:
	da = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if da != 0 {
		goto bk
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bK {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bK + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aq
bk:
	db = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if db != 0 {
		goto bm
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bL {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bL + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ar
bm:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dc != 0 {
		goto bo
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bM {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bM + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = as
bo:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dd != 0 {
		goto bq
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bN {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bN + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = at
bq:
	de = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if de != 0 {
		goto bs
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bO + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = au
bs:
	df = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if df != 0 {
		goto bu
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bP {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bP + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = av
bu:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dg != 0 {
		goto bw
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bQ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bQ + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aw
bw:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dh != 0 {
		goto by
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bR {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bR + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ax
by:
	di = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if di != 0 {
		goto bA
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bS {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bS + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ay
bA:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dj != 0 {
		goto bC
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bT {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bT + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = az
bC:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if dk != 0 {
		goto bE
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bU = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bU {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bU + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aA
bE:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if dl != 0 {
		goto bG
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bV {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bV + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aB
bG:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dm != 0 {
		goto bI
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bW {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bW + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aC
bI:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dn != 0 {
		goto bK
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bX {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bX + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aD
bK:
	do = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if do != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bY {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bY + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aE
	goto b
j:
	aS = 0
	ci = m.G1
	cj = Fn8455(m, l3, b+32, b+176, aS, d, ci+70634, 1)
	a = m.M
	if cj < aS {
		goto a
	}
	goto p
o:
	o = *(*int32)(unsafe.Add(a, uint32(aI+j)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ + 1
bN:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b+176+ch<<2))) = o
	goto g
n:
	n = *(*int32)(unsafe.Add(a, uint32(aI+j)))
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aP + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	goto g
aJ:
	*(*int32)(unsafe.Add(a, uint32(e))) = br + 1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e
	cS = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cS != 0 {
		goto aL
	}
	goto i
	goto i
}
func Fn8533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, cr, c, cs, ag, ah, at, ai, ct, cu, J, X, cv, cw, cx, Y int32
	var au, b, aj, av, cy, d, cz, aw, ax, cA, Z, cB, cC, cD, ay, az int32
	var cE, E, A, cF, aA, cG, aB, cH, cI, e, cJ, aC, cK, aD, cL, cM int32
	var f, H, cN, aE, cO, aF, cP, cQ, g, I, cR, aG, cS, aH, cT, cU int32
	var u, K, cV, aI, cW, aJ, cX, cY, w, P, cZ, aK, c0, aL, c1, c2 int32
	var x, T, c3, aM, c4, aN, c5, c6, y, aa, c7, aO, c8, aP, c9, da int32
	var z, ak, db, aQ, dc, aR, dd, de, Q, aS, df, dg, aT, aU, dh, ab int32
	var di, ac, dj, dk, B, aV, al, dl, dm, aW, aX, am, aY, aZ, a0, a1 int32
	var dn, do, an, C, dp, a2, dq, a3, dr, ds, R, dt, du, a4, a5, dv int32
	var ad, dw, ae, dx, dy, D, a6, a7, a8, dz, dA, a9, ba, ao, bb, bc int32
	var bd, be, dB, dC, ap, L, dD, bf, dE, bg, dF, dG, N, dH, dI, aq int32
	var ar, bh, bi, bj, bk, S, F, bl, bm, dJ, O, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, G int32
	var h, v, i, j, k, l, n, o, p, q, r, s, t, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, U, cn, V, af, co, cp, cq, W int32
	var dK int64
	_, _ = cx, cD
	as = 0
	cr = m.G0
	c = cr - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = as
	cs = m.G1
	dK = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dK
	if l3 == as {
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto b
	}
	if ag == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 86607
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z + 125320
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, Z+124861, c)
	a = m.M
b:
	cq = m.G1
	Fn8325(m, cq+86531, 1760, cq+2515)
	a = m.M
	W = 0
c:
	m.G0 = c + 128
	return W
x:
	A = 0
	if E != 0 {
		goto U
	}
	bW = 1762
V:
	G = 0
	h = G
	v = d
	i = G
	j = G
	k = A
	l = bW
	n = G
	o = G
	p = G
	q = G
	r = G
	s = G
	t = G
a:
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bX {
		goto y
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if E == 0 {
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bZ {
		goto e
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b0
	if b0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
e:
	if j == 0 {
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto f
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	if n == 0 {
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto g
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if t == 0 {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b5 {
		goto h
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b6
	if b6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if s == 0 {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b7 {
		goto i
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b8
	if b8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if r == 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto j
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cb {
		goto k
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cc
	if cc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cd {
		goto l
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ce
	if ce != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cf {
		goto m
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	if cg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if i == 0 {
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ch {
		goto n
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ci
	if ci != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cj {
		goto o
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if k == 0 {
		U = l
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		U = l
		goto d
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		U = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	U = l
d:
	cn = m.G1
	Fn8325(m, cn+86531, U, cn+2515)
	a = m.M
	V = 0
W:
	af = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if af == 0 {
		W = V
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < co {
		W = V
		goto c
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cp
	if cp != 0 {
		W = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	W = V
	goto c
X:
	cE = m.Env.PyObject_GetAttr(m, b, aw)
	a = m.M
	E = cE
	goto x
Y:
	if J == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto b
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < av {
		d = aj
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = av + 1
	cy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = cy
Z:
	cz = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[240])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if ax == 0 {
		goto X
	}
	cA = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, b, aw)
	a = m.M
	E = cA
	goto x
v:
	if l2 != 1 {
		goto T
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Y
	b = Y
	goto p
w:
	ai = 0
	ct = m.G1
	cu = Fn8451(m, l3, l1+l2<<2, c+64, ai, c+60, l2, ag, ct+86607, ai)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if cu < ai {
		goto Y
	}
	if l2 != 0 {
		b = J
		goto p
	}
	if J != 0 {
		b = J
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X + 86607
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = X + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X + 125320
	cv = m.G15
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, X+124861, c+32)
	a = m.M
	goto b
S:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = at + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ah
	goto w
U:
	cF = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[241])))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if aB == 0 {
		goto ac
	}
	cH = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, b, aA)
	a = m.M
	e = cH
ad:
	if e != 0 {
		goto ae
	}
	bW = 1763
	goto V
ac:
	cI = m.Env.PyObject_GetAttr(m, b, aA)
	a = m.M
	e = cI
	goto ad
ae:
	cJ = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[242])))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if aD == 0 {
		goto af
	}
	cL = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, b, aC)
	a = m.M
	f = cL
ag:
	if f != 0 {
		goto ah
	}
	H = 0
	h = H
	v = d
	i = H
	j = e
	k = A
	l = 1764
	n = H
	o = H
	p = H
	q = H
	r = H
	s = H
	t = H
	goto a
af:
	cM = m.Env.PyObject_GetAttr(m, b, aC)
	a = m.M
	f = cM
	goto ag
ah:
	cN = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[243])))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if aF == 0 {
		goto ai
	}
	cP = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, b, aE)
	a = m.M
	g = cP
aj:
	if g != 0 {
		goto ak
	}
	I = 0
	h = I
	v = d
	i = I
	j = e
	k = A
	l = 1765
	n = f
	o = I
	p = I
	q = I
	r = I
	s = I
	t = I
	goto a
ai:
	cQ = m.Env.PyObject_GetAttr(m, b, aE)
	a = m.M
	g = cQ
	goto aj
ak:
	cR = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[244])))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if aH == 0 {
		goto al
	}
	cT = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, b, aG)
	a = m.M
	u = cT
am:
	if u != 0 {
		goto an
	}
	K = 0
	h = K
	v = d
	i = K
	j = e
	k = A
	l = 1766
	n = f
	o = K
	p = K
	q = K
	r = K
	s = K
	t = g
	goto a
al:
	cU = m.Env.PyObject_GetAttr(m, b, aG)
	a = m.M
	u = cU
	goto am
an:
	cV = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[245])))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if aJ == 0 {
		goto ao
	}
	cX = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, b, aI)
	a = m.M
	w = cX
ap:
	if w != 0 {
		goto aq
	}
	P = 0
	h = P
	v = d
	i = P
	j = e
	k = A
	l = 1767
	n = f
	o = P
	p = P
	q = P
	r = P
	s = u
	t = g
	goto a
ao:
	cY = m.Env.PyObject_GetAttr(m, b, aI)
	a = m.M
	w = cY
	goto ap
aq:
	cZ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[246])))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if aL == 0 {
		goto ar
	}
	c1 = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, b, aK)
	a = m.M
	x = c1
as:
	if x != 0 {
		goto at
	}
	T = 0
	h = T
	v = d
	i = T
	j = e
	k = A
	l = 1768
	n = f
	o = T
	p = T
	q = T
	r = w
	s = u
	t = g
	goto a
ar:
	c2 = m.Env.PyObject_GetAttr(m, b, aK)
	a = m.M
	x = c2
	goto as
at:
	c3 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[247])))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if aN == 0 {
		goto au
	}
	c5 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, b, aM)
	a = m.M
	y = c5
av:
	if y != 0 {
		goto aw
	}
	aa = 0
	h = aa
	v = d
	i = aa
	j = e
	k = A
	l = 1769
	n = f
	o = aa
	p = aa
	q = x
	r = w
	s = u
	t = g
	goto a
au:
	c6 = m.Env.PyObject_GetAttr(m, b, aM)
	a = m.M
	y = c6
	goto av
aw:
	c7 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[248])))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if aP == 0 {
		goto ax
	}
	c9 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, b, aO)
	a = m.M
	z = c9
ay:
	if z != 0 {
		goto az
	}
	ak = 0
	h = ak
	v = d
	i = ak
	j = e
	k = A
	l = 1770
	n = f
	o = ak
	p = y
	q = x
	r = w
	s = u
	t = g
	goto a
ax:
	da = m.Env.PyObject_GetAttr(m, b, aO)
	a = m.M
	z = da
	goto ay
az:
	db = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[249])))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if aR == 0 {
		goto aA
	}
	dd = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, b, aQ)
	a = m.M
	Q = dd
aB:
	aS = 1771
	if Q == 0 {
		goto q
	}
	df = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+84))
	aT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	dh = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[249])))
	di = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if dg&33554432 == 0 {
		goto aC
	}
	if ac == 0 {
		goto aD
	}
	dj = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, b, ab)
	a = m.M
	B = dj
aE:
	if B == 0 {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aV + 1
aF:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = al
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	aW = m.Env.PyObject_VectorcallMethod(m, dm, c+64, int32(-2147483647), al)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto r
	}
	am = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = am
	if am != 0 {
		aZ = am
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto r
	}
	aZ = aY
aG:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if aW != 0 {
		C = aW
		goto A
	}
	a1 = 0
	h = al
	v = d
	i = a1
	j = e
	k = a1
	l = aS
	n = f
	o = z
	p = y
	q = x
	r = w
	s = u
	t = g
	goto a
aA:
	de = m.Env.PyObject_GetAttr(m, b, aQ)
	a = m.M
	Q = de
	goto aB
q:
	bV = 0
	h = bV
	v = d
	i = bV
	j = e
	k = A
	l = aS
	n = f
	o = z
	p = y
	q = x
	r = w
	s = u
	t = g
	goto a
A:
	dp = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[251])))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if a3 == 0 {
		goto aH
	}
	dr = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, b, a2)
	a = m.M
	R = dr
aI:
	if R != 0 {
		goto aJ
	}
	h = 0
	v = d
	i = C
	j = e
	k = A
	l = 1773
	n = f
	o = z
	p = y
	q = x
	r = w
	s = u
	t = g
	goto a
aC:
	if ac == 0 {
		goto aK
	}
	dn = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, b, ab)
	a = m.M
	an = dn
aL:
	if an == 0 {
		goto q
	}
	C = an
	goto A
aD:
	dk = m.Env.PyObject_GetAttr(m, b, ab)
	a = m.M
	B = dk
	goto aE
aK:
	do = m.Env.PyObject_GetAttr(m, b, ab)
	a = m.M
	an = do
	goto aL
aH:
	ds = m.Env.PyObject_GetAttr(m, b, a2)
	a = m.M
	R = ds
	goto aI
aJ:
	dt = *(*int32)(unsafe.Add(a, uint32(R)+4))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+84))
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	dv = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[251])))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if du&536870912 == 0 {
		goto aM
	}
	if ae == 0 {
		goto aN
	}
	dx = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, b, ad)
	a = m.M
	D = dx
aO:
	a6 = 1772
	if D != 0 {
		goto aP
	}
	h = 0
	v = d
	i = C
	j = e
	k = A
	l = a6
	n = f
	o = z
	p = y
	q = x
	r = w
	s = u
	t = g
	goto a
C:
	dD = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[252])))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bg == 0 {
		goto aQ
	}
	dF = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, b, bf)
	a = m.M
	N = dF
aR:
	if N != 0 {
		goto aS
	}
	h = L
	v = d
	i = C
	j = e
	k = A
	l = 1775
	n = f
	o = z
	p = y
	q = x
	r = w
	s = u
	t = g
	goto a
aM:
	if ae == 0 {
		goto aT
	}
	dB = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, b, ad)
	a = m.M
	ap = dB
aU:
	if ap != 0 {
		L = ap
		goto C
	}
	h = 0
	v = d
	i = C
	j = e
	k = A
	l = 1774
	n = f
	o = z
	p = y
	q = x
	r = w
	s = u
	t = g
	goto a
aN:
	dy = m.Env.PyObject_GetAttr(m, b, ad)
	a = m.M
	D = dy
	goto aO
aP:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a7 + 1
aV:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a8
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = D
	a9 = m.Env.PyObject_VectorcallMethod(m, dA, c+64, int32(-2147483647), a8)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto s
	}
	ao = ba + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ao
	if ao != 0 {
		bc = ao
		goto aW
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto s
	}
	bc = bb
aW:
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	if a9 != 0 {
		L = a9
		goto C
	}
	be = 0
	h = be
	v = d
	i = C
	j = e
	k = be
	l = a6
	n = f
	o = z
	p = y
	q = x
	r = w
	s = u
	t = g
	goto a
aT:
	dC = m.Env.PyObject_GetAttr(m, b, ad)
	a = m.M
	ap = dC
	goto aU
aQ:
	dG = m.Env.PyObject_GetAttr(m, b, bf)
	a = m.M
	N = dG
	goto aR
aS:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dI = m.G12
	if dH == dI {
		goto aX
	}
	S = d
	F = 0
	bl = -2147483648
	bm = c + 64 | 4
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = F
	dJ = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[253])))
	if O == 0 {
		goto aZ
	}
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bn {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bn + 1
a0:
	bo = m.Env.PyObject_Vectorcall(m, S, bm, bl, O)
	a = m.M
	if F == 0 {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto D
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto E
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto F
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		goto G
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		goto K
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bG
	if bG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	bL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	bP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	bR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	if bo != 0 {
		V = bo
		goto W
	}
	U = 1761
	goto d
aX:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bh {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bh + 1
a1:
	bi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bi {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bi + 1
a2:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto R
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	S = aq
	F = ar
	bl = 1
	bm = c + 64
	goto aY
aZ:
	if F == 0 {
		goto u
	}
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		goto u
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bU
	if bU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	h = L
	v = S
	i = C
	j = e
	k = N
	l = 1761
	n = f
	o = z
	p = y
	q = x
	r = w
	s = u
	t = g
	goto a
}
func Fn8708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, cS, b, cT, ak, al, aE, cU, cV, t, ad, cW, cX, cY, ae, aF int32
	var c, n, aG, aH, cZ, am, c0, F, aI, af, c1, c2, c3, aJ, aK, aL int32
	var c4, c5, c6, aM, f, c7, aN, c8, aO, c9, da, g, aP, aQ, db, dc int32
	var an, ao, aR, aS, aT, aU, aV, G, y, aW, d, aX, aY, aZ, a0, a1 int32
	var dd, de, df, dg, a2, a3, a4, a5, ap, dh, di, o, dj, dk, aq, ar int32
	var a6, a7, a8, a9, ba, z, bb, ag, as, dl, dm, u, bc, H, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, dn, at, do, I, bm, bn, dp, dq, dr int32
	var bo, h, ds, bp, dt, bq, du, dv, i, br, bs, dw, dx, au, av, bt int32
	var bu, bv, bw, J, bx, A, by, p, bz, bA, bB, bC, bD, bE, bF, dy int32
	var aw, dz, K, bG, bH, dA, dB, dC, bI, j, dD, bJ, dE, bK, dF, dG int32
	var e, bL, bM, bN, dH, bO, dI, dJ, dK, dL, bP, dM, dN, dO, dP, bQ int32
	var dQ, dR, dS, dT, bR, dU, dV, dW, dX, dY, ax, ay, bS, bT, bU, bV int32
	var bW, B, bX, v, dZ, d0, d1, d2, d3, w, bY, L, bZ, b0, b1, b2 int32
	var b3, b4, b5, d4, az, d5, N, b6, b7, d6, d7, d8, b8, k, d9, b9 int32
	var ea, ca, eb, ec, l, cb, cc, ed, ee, aA, aB, cd, ce, cf, cg, C int32
	var O, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, q, P int32
	var Q, R, S, T, cu, cv, cw, cx, cy, U, V, W, X, cz, cA, cB int32
	var cC, cD, cE, cF, cG, Y, D, E, r, cH, cI, cJ, aC, Z, aa, ab int32
	var cK, cL, ah, ai, cM, x, s, cN, cO, aj, cP, cQ, cR, ac int32
	var ef int64
	_, _, _, _, _, _ = cY, c3, dK, dO, dS, dW
	aD = 0
	cS = m.G0
	b = cS - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	cT = m.G1
	ef = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ef
	if l3 == aD {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto b
	}
	if ak == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af + 74009
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af + 125320
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, af+124861, b+64)
	a = m.M
b:
	cR = m.G1
	Fn8573(m, cR+73884, 503, cR+1635)
	a = m.M
	ac = 0
d:
	m.G0 = b + 160
	return ac
c:
	cN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cN {
		goto u
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cO
	if cO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aj == 0 {
		ac = s
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cP {
		ac = s
		goto d
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cQ
	if cQ != 0 {
		ac = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	ac = s
	goto d
e:
	cM = m.G1
	Fn8573(m, cM+73884, ai, cM+1635)
	a = m.M
	x = ah
	s = 0
	goto c
v:
	ah = c
	ai = 506
	goto e
h:
	c7 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[257])))
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if aO == 0 {
		goto Y
	}
	c9 = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, f, aN)
	a = m.M
	g = c9
Z:
	if g != 0 {
		goto aa
	}
	U = 506
	V = c
	W = f
	X = 0
w:
	cz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cz {
		Y = U
		D = V
		E = 0
		r = X
		goto f
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cA
	cB = 0
	if cA != 0 {
		Y = U
		D = V
		E = cB
		r = X
		goto f
	}
	cC = U
	cD = V
	cE = W
	cF = cB
	cG = X
ab:
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	Y = cC
	D = cD
	E = cF
	r = cG
f:
	if r == 0 {
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cH {
		goto i
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cI
	if cI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	cJ = m.G1
	Fn8573(m, cJ+73884, Y, cJ+1635)
	a = m.M
	aC = 0
	if E == aC {
		x = D
		s = aC
		goto c
	}
	Z = D
	aa = aC
	ab = E
x:
	cK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cK {
		x = Z
		s = aa
		goto c
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cL
	if cL != 0 {
		x = Z
		s = aa
		goto c
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	x = Z
	s = aa
	goto c
ac:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto ad
	}
	c4 = m.G22
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, aL, c5)
	a = m.M
	if c6 == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aM = Fn8576(m, am)
	a = m.M
	if aM == 0 {
		goto v
	}
	f = aM
	goto h
ae:
	if t == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
af:
	aH = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[255])))
	am = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[256])))
	c0 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, am, c0)
	a = m.M
	if F == 0 {
		goto ac
	}
	aI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aI {
		f = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aI + 1
	f = F
	goto h
s:
	if l2 != 1 {
		goto X
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	c = ae
	goto j
t:
	cU = m.G1
	cV = Fn8678(m, l3, l1+l2<<2, b+128, b+124, l2, ak, cU+74009)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cV < 0 {
		goto ae
	}
	if l2 != 0 {
		c = t
		goto j
	}
	if t != 0 {
		c = t
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad + 74009
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad + 125320
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, ad+124861, b+96)
	a = m.M
	goto b
W:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	goto t
Y:
	da = m.Env.PyObject_GetAttr(m, f, aN)
	a = m.M
	g = da
	goto Z
k:
	ah = c
	ai = 513
	goto e
l:
	ah = p
	ai = 515
	goto e
aa:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	db = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dc = m.G12
	if db == dc {
		goto ai
	}
	aV = b + 132
	G = g
	y = 0
	aW = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	d = Fn8566(m, G, aV, aW)
	a = m.M
	if y == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	a1 = 506
	if d == 0 {
		q = a1
		goto a
	}
	dd = m.G18
	if d == dd {
		goto A
	}
	de = m.G17
	if d == de {
		goto A
	}
	df = m.G5
	if d != df {
		goto ak
	}
A:
	dg = m.G18
	a3 = base.B2i32(d == dg)
al:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if a3 == 0 {
		goto am
	}
	ap = 507
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[258])))
	o = Fn8560(m, di)
	a = m.M
	if o == 0 {
		q = ap
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dk = m.G12
	if dj == dk {
		goto an
	}
	ba = b + 132
	z = o
	bb = -2147483647
	ag = 0
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ag
	as = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dm
	u = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[261])))
	if u == 0 {
		goto ap
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bc + 1
aq:
	H = m.Env.PyObject_Vectorcall(m, z, ba, bb, u)
	a = m.M
	Fn8546(m, ag)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto D
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	if H == 0 {
		q = ap
		goto a
	}
	bh = 0
	Fn8608(m, H, bh, bh)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		q = ap
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	bk = 507
	if bj == 0 {
		cs = H
		ct = bk
		goto E
	}
	q = bk
a:
	ah = c
	ai = q
	goto e
ai:
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aS {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aS + 1
as:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto F
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	aV = b + 128
	G = an
	y = ao
	aW = 2
	goto aj
G:
	U = cw
	V = p
	W = cx
	X = cy
	goto w
g:
	cw = 516
	cx = e
	cy = 0
	goto G
at:
	cw = 515
	cx = B
	cy = v
	goto G
n:
	cu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cu {
		Y = P
		D = Q
		E = S
		r = T
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cv
	if cv == 0 {
		cC = P
		cD = Q
		cE = R
		cF = S
		cG = T
		goto ab
	}
	Y = P
	D = Q
	E = S
	r = T
	goto f
ap:
	P = 507
	Q = c
	R = z
	S = 0
	T = ag
	goto n
E:
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	q = ct
	goto a
au:
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cp {
		q = a1
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	cr = 506
	if cq != 0 {
		q = cr
		goto a
	}
	cs = d
	ct = cr
	goto E
ak:
	a2 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if a2 < 0 {
		goto au
	}
	a3 = a2
	goto al
am:
	bl = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[255])))
	at = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[256])))
	do = *(*int32)(unsafe.Add(a, uint32(at)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dn, at, do)
	a = m.M
	if I == 0 {
		goto av
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		h = I
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bm + 1
	h = I
H:
	ds = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[262])))
	dt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bq == 0 {
		goto aw
	}
	du = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, h, bp)
	a = m.M
	i = du
ax:
	if i != 0 {
		goto ay
	}
	U = 513
	V = c
	W = h
	X = 0
	goto w
an:
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a6 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a6 + 1
az:
	a7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a7 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a7 + 1
aA:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto I
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	ba = b + 128
	z = aq
	bb = 2
	ag = ar
	goto ao
av:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aB
	}
	dp = m.G22
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bn, dq)
	a = m.M
	if dr == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bo = Fn8576(m, at)
	a = m.M
	if bo == 0 {
		goto k
	}
	h = bo
	goto H
aw:
	dv = m.Env.PyObject_GetAttr(m, h, bp)
	a = m.M
	i = dv
	goto ax
ay:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	dw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dx = m.G12
	if dw == dx {
		goto aC
	}
	J = i
	bx = b + 132
	A = 0
	by = -2147483647
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	p = Fn8566(m, J, bx, by)
	a = m.M
	if A == 0 {
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto o
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	if p == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	bF = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[255])))
	aw = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[256])))
	dz = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aw, dz)
	a = m.M
	if K == 0 {
		goto aE
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		j = K
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bG + 1
	j = K
M:
	dD = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[263])))
	dE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bK == 0 {
		goto aF
	}
	dF = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, j, bJ)
	a = m.M
	e = dF
aG:
	if e != 0 {
		goto aH
	}
	bL = 0
	P = 515
	Q = p
	R = j
	S = bL
	T = bL
	goto n
aC:
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bt {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bt + 1
aI:
	bu = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bu {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bu + 1
aJ:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto N
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	J = au
	bx = b + 128
	A = av
	by = 2
	goto aD
aE:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aK
	}
	dA = m.G22
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, bH, dB)
	a = m.M
	if dC == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bI = Fn8576(m, aw)
	a = m.M
	if bI == 0 {
		goto l
	}
	j = bI
	goto M
aF:
	dG = m.Env.PyObject_GetAttr(m, j, bJ)
	a = m.M
	e = dG
	goto aG
aH:
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	dH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if dH == 0 {
		bO = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bO + 27009
		dI = m.G11
		dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
		dK = m.Env.PyErr_Format(m, dJ, bO+62705, b)
		a = m.M
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if dL == 0 {
		bP = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = bP + 66999
		dM = m.G11
		dN = *(*int32)(unsafe.Add(a, uint32(dM)))
		dO = m.Env.PyErr_Format(m, dN, bP+62705, b+16)
		a = m.M
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dP == 0 {
		bQ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = bQ + 26400
		dQ = m.G11
		dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
		dS = m.Env.PyErr_Format(m, dR, bQ+62705, b+32)
		a = m.M
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if dT == 0 {
		bR = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = bR + 61530
		dU = m.G11
		dV = *(*int32)(unsafe.Add(a, uint32(dU)))
		dW = m.Env.PyErr_Format(m, dV, bR+62705, b+48)
		a = m.M
		goto g
	}
	dX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dY = m.G12
	if dX == dY {
		goto aL
	}
	bW = b + 128 | 4
	B = e
	bX = -2147483648
	v = 0
aM:
	dZ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d2
	d3 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[264])))
	if w == 0 {
		goto at
	}
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bY {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bY + 1
aN:
	L = m.Env.PyObject_Vectorcall(m, B, bW, bX, w)
	a = m.M
	if v == 0 {
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bZ {
		goto p
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b0
	if b0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	b1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b1 {
		goto P
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b2
	if b2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	if L == 0 {
		goto l
	}
	b5 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[255])))
	az = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[256])))
	d5 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, d4, az, d5)
	a = m.M
	if N == 0 {
		goto aO
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b6 {
		k = N
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b6 + 1
	k = N
R:
	d9 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[265])))
	ea = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if ca == 0 {
		goto aP
	}
	eb = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, k, b9)
	a = m.M
	l = eb
aQ:
	if l != 0 {
		goto aR
	}
	P = 518
	Q = p
	R = k
	S = L
	T = 0
	goto n
aL:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bS {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bS + 1
aS:
	bT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bT {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bT + 1
aT:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto S
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	bW = b + 128
	B = ax
	bX = 1
	v = ay
	goto aM
q:
	co = m.G1
	Fn8573(m, co+73884, 518, co+1635)
	a = m.M
	Z = p
	aa = 0
	ab = L
	goto x
aO:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aU
	}
	d6 = m.G22
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, b7, d7)
	a = m.M
	if d8 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	b8 = Fn8576(m, az)
	a = m.M
	if b8 == 0 {
		goto q
	}
	k = b8
	goto R
aP:
	ec = m.Env.PyObject_GetAttr(m, k, b9)
	a = m.M
	l = ec
	goto aQ
aR:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	ed = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ee = m.G12
	if ed == ee {
		goto aV
	}
	C = 0
	O = l
	ch = b + 132
	ci = -2147483646
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	cj = Fn8566(m, O, ch, ci)
	a = m.M
	if C == 0 {
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ck {
		goto r
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cl
	if cl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	cm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cm {
		goto U
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cn
	if cn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
U:
	if cj != 0 {
		Z = p
		aa = cj
		ab = L
		goto x
	}
	goto q
aV:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cd {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cd + 1
aX:
	ce = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ce {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ce + 1
aY:
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	C = aB
	O = aA
	ch = b + 128
	ci = 3
	goto aW
}
func Fn9129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bP, b, bQ, L, N, ad, bR, bS, o, G, bT, bU, bV, H, ae int32
	var f, af, ag, bW, bX, c, ah, ai, aj, I, bY, bZ, b0, ak, al, O int32
	var am, an, b1, b2, b3, b4, ao, b5, P, ap, aq, ar, b6, b7, as, b8 int32
	var b9, ca, e, cb, w, cc, cd, Q, ce, cf, cg, at, k, ch, ci, cj int32
	var ck, cl, R, au, av, cm, x, aw, ax, ay, az, cn, co, h, aA, aB int32
	var cp, cq, cr, cs, aC, aD, aE, aF, aG, ct, S, cu, y, aH, aI, cv int32
	var cw, cx, aJ, aK, cy, T, cz, z, aL, aM, cA, cB, cC, aN, i, cD int32
	var aO, cE, aP, cF, cG, l, J, aQ, cH, cI, U, V, aR, aS, aT, aU int32
	var aV, A, s, aW, j, aX, aY, aZ, a0, cJ, cK, cL, cM, a1, W, a2 int32
	var a3, a4, a5, a6, cN, X, cO, B, a7, a8, cP, cQ, cR, a9, ba, bb int32
	var bc, g, bd, cS, cT, be, cU, cV, cW, t, cX, cY, Y, Z, bf, bg int32
	var bh, bi, bj, C, u, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var n, cZ, c0, aa, ab, bv, bw, bx, by, bz, D, v, bA, c1, c2, bB int32
	var bC, bD, bE, bF, d, bG, p, E, bH, bI, bJ, q, bK, bL, r, K int32
	var bM, bN, bO, F int32
	var c3 int64
	_, _ = bV, b0
	ac = 0
	bP = m.G0
	b = bP - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	bQ = m.G1
	c3 = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c3
	if l3 == ac {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 58619
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 125320
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, I+124861, b)
	a = m.M
b:
	bO = m.G1
	Fn8765(m, bO+58598, 3250, bO+3787)
	a = m.M
	F = 0
d:
	m.G0 = b + 80
	return F
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		F = r
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bM {
		F = r
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bN
	if bN != 0 {
		F = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	F = r
	goto d
U:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		an = O
		goto V
	}
	am = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	an = am
V:
	b1 = m.G18
	if c == b1 {
		goto q
	}
	b2 = m.G17
	if c == b2 {
		goto q
	}
	b3 = m.G5
	if c != b3 {
		goto W
	}
q:
	b4 = m.G18
	P = an
	ap = base.B2i32(c != b4)
X:
	if 1073741823 < P {
		goto r
	}
	aq = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if ap != 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G16
	b7 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[274])))
	if ar == b6 {
		goto Y
	}
	b8 = m.G35
	if ar != b8 {
		goto Z
	}
Y:
	b9 = Fn8924(m, c, as)
	a = m.M
	e = b9
aa:
	if e != 0 {
		goto ab
	}
	d = 3257
a:
	bG = m.G1
	Fn8765(m, bG+58598, d, bG+3787)
	a = m.M
s:
	q = 0
f:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		r = q
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		r = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = q
	goto e
ac:
	if o == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
j:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
ad:
	ag = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	c = m.Env.PyObject_VectorcallMethod(m, bX, b+64, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if c != 0 {
		goto U
	}
	aj = m.G1
	Fn8765(m, aj+58598, 3256, aj+3787)
	a = m.M
	r = 0
	goto e
o:
	if l2 != 1 {
		goto T
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	f = H
	goto j
p:
	bR = m.G1
	bS = Fn8903(m, l3, l1+l2<<2, b+64, b+60, l2, L, bR+58619)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bS < 0 {
		goto ac
	}
	if l2 != 0 {
		f = o
		goto j
	}
	if o != 0 {
		f = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 58619
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 125320
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, G+124861, b+32)
	a = m.M
	goto b
S:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto p
c:
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bH {
		goto u
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	bJ = m.G1
	Fn8765(m, bJ+58598, E, bJ+3787)
	a = m.M
	goto s
W:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if !(0 <= ao) {
		p = c
		E = 3256
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	P = b5
	ap = base.B2i32(ao == 0)
	goto X
k:
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c0 = m.G12
	if cZ == c0 {
		goto ag
	}
	bz = b + 68
	D = n
	v = 0
	bA = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c2
	bB = Fn8758(m, D, bz, bA)
	a = m.M
	if v == 0 {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto l
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bE {
		goto v
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bF
	if bF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	if bB != 0 {
		q = bB
		goto f
	}
	d = 3260
	goto a
i:
	aK = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[269])))
	T = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[270])))
	cz = *(*int32)(unsafe.Add(a, uint32(T)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cy, T, cz)
	a = m.M
	if z == 0 {
		goto ai
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		i = z
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aL + 1
	i = z
w:
	cD = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[271])))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aP == 0 {
		goto aj
	}
	cF = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, i, aO)
	a = m.M
	l = cF
ak:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if l == 0 {
		goto al
	}
	if 1073741823 < J {
		goto x
	}
	aQ = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	cH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cI = m.G12
	if cH == cI {
		goto am
	}
	aV = b + 68
	A = l
	s = 0
	aW = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	j = Fn8758(m, A, aV, aW)
	a = m.M
	if s == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto y
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	if j != 0 {
		goto ao
	}
	d = 3261
	goto a
Z:
	ca = m.Env.PyObject_GetItem(m, c, as)
	a = m.M
	e = ca
	goto aa
ab:
	cb = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[276])))
	cc = m.G5
	if w != cc {
		goto ap
	}
	cd = m.G5
	if e != cd {
		goto g
	}
	x = 1
h:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if x == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
aq:
	az = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, co, b+64, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if h != 0 {
		goto ar
	}
	d = 3258
	goto a
as:
	cm = m.Env.PyUnicode_Equal(m, e, w)
	a = m.M
	x = base.B2i32(cm != 0)
	goto h
g:
	at = 3257
	k = m.Env.PyObject_RichCompare(m, e, w, int32(2))
	a = m.M
	if k == 0 {
		p = e
		E = at
		goto c
	}
	ch = m.G18
	if k == ch {
		goto B
	}
	ci = m.G17
	if k == ci {
		goto B
	}
	cj = m.G5
	if k != cj {
		goto at
	}
B:
	ck = m.G18
	R = base.B2i32(k == ck)
au:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto C
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if R < 0 {
		p = e
		E = at
		goto c
	}
	x = R
	goto h
ap:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ce = m.G10
	if Q == ce {
		goto g
	}
	cf = m.G26
	if Q != cf {
		goto av
	}
	if e != w {
		goto g
	}
	x = 1
	goto h
av:
	cg = m.G27
	if Q != cg {
		goto g
	}
	if e != w {
		goto as
	}
	x = 1
	goto h
at:
	cl = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	R = cl
	goto au
ar:
	cp = m.G18
	if h == cp {
		goto D
	}
	cq = m.G17
	if h == cq {
		goto D
	}
	cr = m.G5
	if h != cr {
		goto aw
	}
D:
	cs = m.G18
	aD = base.B2i32(h == cs)
ax:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto E
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if aD != 0 {
		goto i
	}
	aG = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[269])))
	S = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[278])))
	cu = *(*int32)(unsafe.Add(a, uint32(S)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ct, S, cu)
	a = m.M
	if y == 0 {
		goto ay
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		n = y
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aH + 1
	n = y
	goto k
aw:
	aC = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aC {
		aD = aC
		goto ax
	}
	p = h
	E = 3258
	goto c
ay:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto F
	}
	cv = m.G22
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aI, cw)
	a = m.M
	if cx != 0 {
		goto az
	}
	d = 3260
	goto a
F:
	aJ = Fn8768(m, S)
	a = m.M
	if aJ != 0 {
		n = aJ
		goto k
	}
	d = 3260
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ai:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto G
	}
	cA = m.G22
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, aM, cB)
	a = m.M
	if cC != 0 {
		goto aA
	}
	d = 3261
	goto a
G:
	aN = Fn8768(m, T)
	a = m.M
	if aN != 0 {
		i = aN
		goto w
	}
	d = 3261
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aj:
	cG = m.Env.PyObject_GetAttr(m, i, aO)
	a = m.M
	l = cG
	goto ak
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		goto I
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	if a5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if a3 == 0 {
		goto aB
	}
	a6 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[269])))
	X = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[272])))
	cO = *(*int32)(unsafe.Add(a, uint32(X)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cN, X, cO)
	a = m.M
	if B == 0 {
		goto aC
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		g = B
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a7 + 1
	g = B
J:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cS = m.G16
	cT = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[273])))
	if bd == cS {
		goto aD
	}
	cU = m.G35
	if bd != cU {
		goto aE
	}
aD:
	cV = Fn8924(m, f, be)
	a = m.M
	t = cV
aF:
	if t == 0 {
		goto aG
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cY = m.G12
	if cX == cY {
		goto aH
	}
	bj = b + 68
	C = g
	u = 0
	bk = -2147483647
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	bl = Fn8758(m, C, bj, bk)
	a = m.M
	if u == 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto n
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto L
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	if bl != 0 {
		q = bl
		goto f
	}
	d = 3262
	goto a
al:
	W = 3261
	if 1073741823 < J {
		d = W
		goto a
	}
	a2 = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		d = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = W
	goto a
am:
	U = *(*int32)(unsafe.Add(a, uint32(l)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aR {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aR + 1
aJ:
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aS {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aS + 1
aK:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto M
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	aV = b + 64
	A = U
	s = V
	aW = 2
	goto an
ao:
	cJ = m.G18
	if j == cJ {
		goto N
	}
	cK = m.G17
	if j == cK {
		goto N
	}
	cL = m.G5
	if j != cL {
		goto aL
	}
N:
	cM = m.G18
	a3 = base.B2i32(j == cM)
	goto H
aL:
	a1 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= a1 {
		a3 = a1
		goto H
	}
	p = j
	E = 3261
	goto c
aB:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		q = ba
		goto f
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	q = bc
	goto f
aC:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto O
	}
	cP = m.G22
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, a8, cQ)
	a = m.M
	if cR != 0 {
		goto aM
	}
	d = 3262
	goto a
O:
	a9 = Fn8768(m, X)
	a = m.M
	if a9 != 0 {
		g = a9
		goto J
	}
	d = 3262
	goto a
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aE:
	cW = m.Env.PyObject_GetItem(m, f, be)
	a = m.M
	t = cW
	goto aF
aG:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto P
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	bu = m.G1
	Fn8765(m, bu+58598, 3262, bu+3787)
	a = m.M
	goto s
aH:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bf {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf + 1
aN:
	bg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bg {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bg + 1
aO:
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto Q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	bj = b + 64
	C = Y
	u = Z
	bk = 2
	goto aI
ag:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bv {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bv + 1
aP:
	bw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bw {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bw + 1
aQ:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bx {
		goto R
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = by
	if by != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	bz = b + 64
	D = aa
	v = ab
	bA = 3
	goto ah
}
func Fn9768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, b, Q, dc, ag, aE, dd, de, q, df, aF, dg, aG, ah, aH, dh int32
	var aI, di, aJ, ai, aK, dj, aL, dk, aM, aj, aN, dl, aO, dm, aP, ak int32
	var aQ, dn, aR, do, aS, al, aT, dp, aU, dq, aV, dr, c, ds, aW, dt int32
	var aX, du, aY, dv, aZ, dw, a0, dx, l, R, dy, dz, dA, a1, a2, S int32
	var a3, a4, T, a5, a6, U, a7, a8, V, a9, ba, W, bb, bc, bd, X int32
	var Y, am, an, ao, ap, be, dB, aq, dC, E, bf, bg, dD, dE, dF, bh int32
	var d, dG, bi, dH, ar, dI, F, bj, bk, dJ, dK, dL, bl, f, dM, dN int32
	var as, at, bm, bn, bo, bp, G, bq, r, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, g, bA, dO, au, dP, H, bB, bC, dQ, dR, dS, bD, h, dT int32
	var bE, dU, bF, dV, dW, i, bG, bH, bI, dX, dY, av, aw, bJ, bK, bL int32
	var bM, s, n, bN, bO, dZ, o, bP, t, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, d0, b0, d1, ax, d2, I, b1, b2, d3, d4, d5, b3, j int32
	var d6, b4, d7, b5, d8, d9, k, b6, ay, b7, b8, ea, eb, az, aA, b9 int32
	var ca, cb, cc, cd, J, ce, u, cf, cg, ch, ci, cj, ck, cl, cm, Z int32
	var cn, e, co, ec, cp, ed, ee, cq, cr, cs, ct, ef, eg, eh, ei, v int32
	var aB, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, aC, K, L, N, O int32
	var cE, cF, cG, cH, cI, cJ, w, x, y, z, A, B, C, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, D, cY, p, aa, cZ int32
	var c0, ab, c1, c2, ac, c3, c4, ad, c5, c6, ae, c7, c8, af, c9, da int32
	var P int32
	var aD, ej, ek, el int64
	_ = dA
	db = m.G0
	b = db - 96
	m.G0 = b
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	Q = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dc
	ej = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = el
	if l3 == 0 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag <= -1 {
		goto a
	}
	if ag == 0 {
		goto z
	}
	if l2 != 0 {
		goto A
	}
	aE = 0
	dd = m.G1
	de = Fn9762(m, l3, l1+l2<<2, b+32, b+64, aE, ag, dd+7587)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if de < aE {
		goto Z
	}
	if q != 0 {
		ah = q
		goto aa
	}
	df = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aF {
		goto ab
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aF + 1
ab:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	ah = aG
aa:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aH != 0 {
		ai = aH
		goto ac
	}
	dh = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < aI {
		goto ad
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = aI + 1
ad:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	ai = aJ
ac:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aK != 0 {
		aj = aK
		goto ae
	}
	dj = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < aL {
		goto af
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = aL + 1
af:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	aj = aM
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aN != 0 {
		ak = aN
		goto ag
	}
	dl = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < aO {
		goto ah
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = aO + 1
ah:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	ak = aP
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aQ != 0 {
		al = aQ
		goto ai
	}
	dn = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < aR {
		goto aj
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = aR + 1
aj:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	al = aS
ai:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aT != 0 {
		X = aT
		Y = ah
		am = ai
		an = aj
		ao = ak
		ap = al
		goto B
	}
	dp = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < aU {
		goto ak
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = aU + 1
ak:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	X = aV
	Y = ah
	am = ai
	an = aj
	ao = ak
	ap = al
B:
	be = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[283])))
	aq = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[284])))
	dC = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dB, aq, dC)
	a = m.M
	if E == 0 {
		goto al
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		d = E
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bf + 1
	d = E
C:
	dG = m.G5
	if Y == dG {
		goto am
	}
	bi = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[283])))
	ar = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[285])))
	dI = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dH, ar, dI)
	a = m.M
	if F == 0 {
		goto an
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		f = F
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bj + 1
	f = F
D:
	dM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dN = m.G12
	if dM == dN {
		goto ao
	}
	G = f
	bq = -2147483647
	r = 0
	br = b + 36
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	bs = Fn9643(m, G, br, bq)
	a = m.M
	if r == 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto E
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	if bs == 0 {
		goto f
	}
	g = bs
F:
	bA = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[283])))
	au = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[286])))
	dP = *(*int32)(unsafe.Add(a, uint32(au)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dO, au, dP)
	a = m.M
	if H == 0 {
		goto aq
	}
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bB {
		h = H
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bB + 1
	h = H
G:
	dT = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[287])))
	dU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bF == 0 {
		goto ar
	}
	dV = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, h, bE)
	a = m.M
	i = dV
as:
	bG = 239
	if i != 0 {
		goto at
	}
	K = h
	L = 0
	N = bG
	O = g
c:
	cE = K
	cF = L
	cG = N
	cH = 0
	cI = O
au:
	cJ = 0
	w = cJ
	x = cE
	y = cJ
	z = cF
	A = cG
	B = cH
	C = cI
H:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto I
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if C == 0 {
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cM {
		goto g
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cN
	if cN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	if z == 0 {
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cO {
		goto h
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cP
	if cP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	if x == 0 {
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cQ {
		goto i
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cR
	if cR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	if B == 0 {
		goto j
	}
	cS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cS {
		goto j
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cT
	if cT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cU {
		goto k
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cV
	if cV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	if y == 0 {
		D = A
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cW {
		D = A
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cX
	if cX != 0 {
		D = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	D = A
b:
	cY = m.G1
	Fn9657(m, cY+7572, D, cY+2429)
	a = m.M
	p = 0
l:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aa == 0 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cZ {
		goto m
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c0
	if c0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
m:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto n
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c1 {
		goto n
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c2
	if c2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto o
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c3 {
		goto o
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c4
	if c4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		goto p
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c5 {
		goto p
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c6
	if c6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae == 0 {
		goto q
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c7 {
		goto q
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c8
	if c8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af == 0 {
		P = p
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c9 {
		P = p
		goto d
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = da
	if da != 0 {
		P = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	P = p
d:
	m.G0 = b + 96
	return P
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
r:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a5 {
		goto s
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a6
	if a6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		goto t
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a7 {
		goto t
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a8
	if a8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if V == 0 {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ba
	if ba != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if W == 0 {
		goto v
	}
	bb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bb {
		goto v
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bc
	if bc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	bd = m.G1
	Fn9657(m, bd+7572, 157, bd+2429)
	a = m.M
	P = 0
	goto d
Z:
	if q == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 7587
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 27635
	dy = m.G15
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, R+124861, b)
	a = m.M
	goto a
z:
	if l2 != 0 {
		goto A
	}
	dr = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(dr)))
	if c < 1073741824 {
		goto av
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ds
aw:
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dt
ax:
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = du
ay:
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dv
az:
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dw
J:
	l = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	X = l
	Y = l
	am = l
	an = l
	ao = l
	ap = l
	goto B
aA:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	if c == 1073741819 {
		goto J
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = c + 6
	goto J
aB:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	if c < 1073741820 {
		goto aA
	}
	goto az
aC:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	if c != 1073741821 {
		goto aB
	}
	goto ay
aD:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	if c < 1073741822 {
		goto aC
	}
	goto ax
av:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	if c != 1073741823 {
		goto aD
	}
	goto aw
al:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto K
	}
	dD = m.G22
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bg, dE)
	a = m.M
	if dF != 0 {
		goto aE
	}
	D = 236
	goto b
K:
	bh = Fn9660(m, aq)
	a = m.M
	if bh != 0 {
		d = bh
		goto C
	}
	D = 236
	goto b
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
f:
	aC = 0
	K = aC
	L = aC
	N = 238
	O = aC
	goto c
am:
	bx = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < by {
		g = bx
		goto F
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = by + 1
	g = bz
	goto F
an:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto aF
	}
	dJ = m.G22
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bk, dK)
	a = m.M
	if dL == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bl = Fn9660(m, ar)
	a = m.M
	if bl == 0 {
		goto f
	}
	f = bl
	goto D
ao:
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bm {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bm + 1
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bn {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bn + 1
aH:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto L
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	G = as
	bq = 2
	r = at
	br = b + 32
	goto ap
M:
	cD = 0
	K = cD
	L = cD
	N = 239
	O = g
	goto c
aq:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto aI
	}
	dQ = m.G22
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bC, dR)
	a = m.M
	if dS == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bD = Fn9660(m, au)
	a = m.M
	if bD == 0 {
		goto M
	}
	h = bD
	goto G
ar:
	dW = m.Env.PyObject_GetAttr(m, h, bE)
	a = m.M
	i = dW
	goto as
at:
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	dX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dY = m.G12
	if dX == dY {
		goto aJ
	}
	s = i
	n = 0
	bN = b + 32 | 4
	bO = -2147483648
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	dZ = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[288])))
	if o == 0 {
		bX = s
		bY = n
		goto aL
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bP + 1
aM:
	t = m.Env.PyObject_Vectorcall(m, s, bN, bO, o)
	a = m.M
	if n == 0 {
		goto w
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto w
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	if bR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bU {
		goto P
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bV
	if bV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	if t != 0 {
		goto aN
	}
	bW = 0
	bX = bW
	bY = bW
aL:
	bZ = 0
	cy = bX
	cz = bZ
	cA = bZ
	cB = bG
	cC = bY
aO:
	w = cy
	x = cz
	y = 0
	z = cA
	A = cB
	B = cC
	C = g
	goto H
aJ:
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bJ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bJ + 1
aP:
	bK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bK {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bK + 1
aQ:
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bL {
		goto Q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	if bM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	s = av
	n = aw
	bN = b + 32
	bO = 1
	goto aK
aN:
	d0 = m.G5
	if X == d0 {
		goto aR
	}
	b0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[283])))
	ax = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[286])))
	d2 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, d1, ax, d2)
	a = m.M
	if I == 0 {
		goto aS
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b1 {
		j = I
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b1 + 1
	j = I
R:
	d6 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[289])))
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if b5 == 0 {
		goto aT
	}
	d8 = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, j, b4)
	a = m.M
	k = d8
aU:
	b6 = 240
	if k != 0 {
		goto aV
	}
	ay = 0
	w = ay
	x = ay
	y = j
	z = t
	A = b6
	B = ay
	C = g
	goto H
S:
	K = 0
	L = t
	N = 240
	O = g
	goto c
x:
	cn = 236
	e = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if e != 0 {
		goto aW
	}
	co = 0
	cy = Z
	cz = co
	cA = t
	cB = cn
	cC = co
	goto aO
aR:
	ck = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cl {
		Z = ck
		goto x
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = cl + 1
	Z = cm
	goto x
aS:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aX
	}
	d3 = m.G22
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, b2, d4)
	a = m.M
	if d5 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b3 = Fn9660(m, ax)
	a = m.M
	if b3 == 0 {
		goto S
	}
	j = b3
	goto R
aT:
	d9 = m.Env.PyObject_GetAttr(m, j, b4)
	a = m.M
	k = d9
	goto aU
aV:
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	ea = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eb = m.G12
	if ea == eb {
		goto aY
	}
	cd = b + 36
	J = k
	ce = -2147483647
	u = 0
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	cf = Fn9643(m, J, cd, ce)
	a = m.M
	if u == 0 {
		goto y
	}
	cg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cg {
		goto y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ch
	if ch != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	ci = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
U:
	if cf != 0 {
		Z = cf
		goto x
	}
	K = 0
	L = t
	N = b6
	O = g
	goto c
aY:
	az = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b9 + 1
a0:
	ca = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ca {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ca + 1
a1:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cb {
		goto V
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	cd = b + 32
	J = az
	ce = 2
	u = aA
	goto aZ
aW:
	ec = m.G26
	cp = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < cp {
		goto a2
	}
	ed = m.G26
	*(*int32)(unsafe.Add(a, uint32(ed))) = cp + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	ee = m.G26
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ee
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+52))
	cs = *(*int32)(unsafe.Add(a, uint32(cq)+56))
	if cs == 0 {
		goto W
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if ct == 0 {
		goto W
	}
	ef = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	v = ef
X:
	if v != 0 {
		goto a3
	}
	aB = 0
	cE = e
	cF = aB
	cG = cn
	cH = aB
	cI = aB
	goto au
W:
	if cr == 0 {
		goto a4
	}
	eg = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	if eg != 0 {
		eh = Fn9665(m, d, e)
		a = m.M
		v = eh
		goto X
	}
a4:
	ei = Fn9666(m, d, e)
	a = m.M
	v = ei
	goto X
a3:
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		goto Y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	if cv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		p = v
		goto l
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cx
	if cx != 0 {
		p = v
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = v
	goto l
}
func Fn10033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, c4, b, f, c5, aI, aJ, a6, c6, c7, z, ak, c8, c9, da, al int32
	var a7, n, O, db, dc, dd, de, a8, df, dg, am, dh, di, dj, a9, ba int32
	var k, bb, bc, aK, dk, dl, bd, be, bf, bg, bh, P, e, A, bi, l int32
	var dm, bj, dn, bk, do, dp, g, Q, bl, dq, dr, bm, bn, an, ds, bo int32
	var G, aL, bp, bq, h, dt, du, br, H, dv, aM, bs, aN, bt, aO, bu int32
	var dw, aP, aQ, bv, bw, bx, dx, dy, dz, aR, by, bz, bA, bB, bC, R int32
	var I, bD, bE, bF, dA, aS, dB, S, bG, bH, dC, dD, dE, bI, B, dF int32
	var bJ, bK, bL, J, K, aT, c, d, bM, dG, bN, dH, dI, dJ, bO, dK int32
	var dL, bP, dM, bQ, bR, bS, bT, C, bU, bV, dN, dO, aU, aV, bW, bX int32
	var dP, ao, ap, T, aW, aX, o, bY, bZ, b0, i, j, dQ, U, b1, b2 int32
	var b3, D, b4, b5, b6, dR, aq, dS, V, b7, b8, dT, dU, dV, dW, dX int32
	var dY, b9, dZ, d0, d1, d2, d3, ca, cb, cc, cd, ce, cf, cg, d4, aY int32
	var d5, W, ch, ci, d6, d7, d8, cj, aZ, p, d9, ck, ea, cl, eb, ec int32
	var q, r, a0, ed, ee, ef, eg, eh, ei, cm, cn, co, ej, ek, L, X int32
	var cp, cq, a1, a2, cr, cs, s, E, ar, as, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, at, t, cD, el, cE, cF, Y, Z, cG, cH, cI, cJ int32
	var F, cK, cL, a3, a4, a5, au, av, aw, cM, cN, ax, ay, u, v, w int32
	var x, cO, az, aA, aB, aC, aD, cP, cQ, aa, N, ab, ac, y, ad, aE int32
	var cR, cS, cT, cU, cV, ae, af, aF, aG, ag, cW, cX, cY, cZ, aH, c0 int32
	var c1, c2, c3, ah, ai int32
	var em int64
	_, _, _, _, _ = da, dj, dJ, dY, d3
	aj = 0
	c4 = m.G0
	b = c4 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == aj {
		ah = b
		ai = aj
		goto h
	}
	c5 = m.G1
	em = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = em
	if l3 == 0 {
		goto D
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto c
	}
	if aI == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 64877
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 125320
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, am+124861, b+32)
	a = m.M
c:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	bh = m.G1
	Fn9941(m, bh+64849, 58, bh+2356)
	a = m.M
	ah = b
	ai = aj
h:
	m.G0 = ah + 112
	return ai
G:
	if ag == 0 {
		goto k
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cW {
		goto k
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cX
	if cX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	if ae == 0 {
		goto l
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cY {
		goto l
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cZ
	if cZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	aH = *(*int32)(unsafe.Add(a, uint32(af)+84))
	if aH == 0 {
		goto m
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c0 {
		goto m
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c1
	if c1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	c2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c2 {
		ah = af
		ai = aF
		goto h
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c3
	if c3 != 0 {
		ah = af
		ai = aF
		goto h
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ah = af
	ai = aF
	goto h
e:
	aE = *(*int32)(unsafe.Add(a, uint32(N)+104))
	if aE == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
n:
	if y == 0 {
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cU
	if cU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	cV = m.G1
	Fn9941(m, cV+64849, ad, cV+2356)
	a = m.M
	ae = aa
	af = N
	aF = 0
	aG = ab
	ag = ac
	goto G
H:
	cP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cP {
		aa = aA
		N = b
		ab = f
		ac = aB
		y = aC
		ad = aD
		goto e
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cQ
	if cQ != 0 {
		aa = aA
		N = b
		ab = f
		ac = aB
		y = aC
		ad = aD
		goto e
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aa = aA
	N = b
	ab = f
	ac = aB
	y = aC
	ad = aD
	goto e
a:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cO == 0 {
		aa = u
		N = b
		ab = f
		ac = v
		y = w
		ad = x
		goto e
	}
	az = cO
	aA = u
	aB = v
	aC = w
	aD = x
	goto H
i:
	u = 0
	v = ay
	w = O
	x = ax
	goto a
I:
	cM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cM {
		ax = av
		ay = aw
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cN
	if cN != 0 {
		ax = av
		ay = aw
		goto i
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ax = av
	ay = aw
	goto i
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if P != 0 {
		goto ah
	}
	if 1073741823 < A {
		goto J
	}
	bi = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto ai
	}
	J = 0
	K = 66
g:
	Fn9929(m, J)
	a = m.M
	a3 = l
	a4 = K
	a5 = 0
aj:
	if a3 == 0 {
		ax = a4
		ay = a5
		goto i
	}
	au = a3
	av = a4
	aw = a5
	goto I
ak:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k != 0 {
		goto al
	}
	bb = 0
	u = bb
	v = bb
	w = O
	x = 66
	goto a
am:
	if z == 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
p:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[291])))
	dd = m.Env.PyObject_GetOptionalAttr(m, n, dc, b+88)
	a = m.M
	if dd != 0 {
		goto ak
	}
	de = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < a8 {
		goto an
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = a8 + 1
an:
	dg = m.G5
	P = 0
	e = dg
	goto f
D:
	if l2 != 1 {
		goto ag
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a7 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a7 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	n = al
	goto p
E:
	c6 = m.G1
	c7 = Fn10018(m, l3, l1+l2<<2, b+88, f, b+84, l2, aI, c6+64877, 1)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if c7 < 0 {
		goto am
	}
	if l2 != 0 {
		n = z
		goto p
	}
	if z != 0 {
		n = z
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak + 64877
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak + 125320
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, ak+124861, b+64)
	a = m.M
	goto c
af:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a6 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a6 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	goto E
al:
	bc = m.G18
	aK = base.B2i32(k == bc)
	if k == bc {
		P = aK
		e = k
		goto f
	}
	dk = m.G17
	if k == dk {
		P = aK
		e = k
		goto f
	}
	dl = m.G5
	if k == dl {
		P = aK
		e = k
		goto f
	}
	bd = 0
	be = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bd <= be {
		P = be
		e = k
		goto f
	}
	au = k
	av = 66
	aw = bd
	goto I
b:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto aq
	}
	u = 0
	v = c
	w = O
	x = 69
	goto a
K:
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	c = aT
	goto b
ai:
	dm = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[292])))
	dn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bk == 0 {
		goto ar
	}
	do = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, n, bj)
	a = m.M
	g = do
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	Q = 67
	if g != 0 {
		goto at
	}
	J = 0
	K = Q
	goto g
ah:
	if 1073741823 < A {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	if A == 1073741823 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A == 0 {
		aT = e
		goto K
	}
	c = e
	goto b
ar:
	dp = m.Env.PyObject_GetAttr(m, n, bj)
	a = m.M
	g = dp
	goto as
at:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dq = m.G14
	if bl == dq {
		goto au
	}
	dr = m.G13
	if bl != dr {
		goto av
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bm + 1
aw:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	G = g
	aL = bn
ax:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto L
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	h = 0
q:
	if aL != 0 {
		goto ay
	}
	dt = *(*int32)(unsafe.Add(a, uint32(G)+4))
	du = m.G14
	br = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dt != du {
		goto az
	}
	if br <= H {
		goto M
	}
	dv = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(dv+H<<2)))
	bs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bs < 1073741824 {
		aO = aM
		bu = bs
		goto N
	}
	aP = aM
	aQ = H
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ + 1
	I = aP
aA:
	if h == 0 {
		goto r
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		goto r
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	bF = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[293])))
	aS = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[294])))
	dB = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dA, aS, dB)
	a = m.M
	if S == 0 {
		goto aB
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		B = S
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bG + 1
	B = S
P:
	dF = m.Env.PyDict_SetItem(m, l, I, B)
	a = m.M
	if dF != 0 {
		bL = B
		goto Q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		h = I
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bK
	if bK != 0 {
		h = I
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	h = I
	goto q
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = -1
	an = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	if an == 0 {
		J = 0
		K = Q
		goto g
	}
	ds = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ds)+112))
	if bo != 0 {
		G = an
		aL = bo
		goto ax
	}
	J = 0
	K = Q
	goto g
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	J = I
	K = Q
	goto g
s:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	by = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < by {
		goto R
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = bz
	if bz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
R:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	if h == bA {
		goto t
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto t
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		c = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
	if R == 1073741823 {
		c = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		c = l
		goto b
	}
	aT = l
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto s
ay:
	bv = m.T0[aL].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if bv != 0 {
		I = bv
		goto aA
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == bw {
		goto s
	}
	dx = m.G25
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = Fn9962(m, bx, dy)
	a = m.M
	if dz != 0 {
		goto aD
	}
	J = h
	K = Q
	goto g
N:
	*(*int32)(unsafe.Add(a, uint32(aO))) = bu + 1
	dw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aP = aO
	aQ = dw
	goto O
az:
	if br <= H {
		goto M
	}
	aN = *(*int32)(unsafe.Add(a, uint32(G+16+H<<2)))
	bt = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bt {
		aP = aN
		aQ = H
		goto O
	}
	aO = aN
	bu = bt
	goto N
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
Q:
	goto aC
aB:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aE
	}
	dC = m.G22
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bH, dD)
	a = m.M
	if dE == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bI = Fn9943(m, aS)
	a = m.M
	if bI != 0 {
		B = bI
		goto P
	}
aF:
	bL = 0
	goto Q
aq:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bM
	dG = m.G5
	if c != dG {
		goto aG
	}
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bN + 20102
	dH = m.G4
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, bN+125025, b)
	a = m.M
	F = bM
d:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto S
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	a3 = F
	a4 = 70
	a5 = c
	goto aj
aG:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dK = m.G16
	dL = m.G1
	if bO == dK {
		goto aH
	}
	bP = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[295])))
	dM = m.G35
	if bO != dM {
		goto aI
	}
aH:
	bQ = m.Env.PyDict_Size(m, c)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if bR <= 1073741823 {
		goto aJ
	}
	T = c
	aW = 1
	aX = bQ
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	if T != 0 {
		o = T
		bY = aW
		bZ = aX
		goto U
	}
	F = 0
	goto d
U:
	b0 = 0
	i = b0
	j = b0
u:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dQ = Fn10027(m, o, bZ, b+100, b+104, b+108, bY)
	a = m.M
	switch dQ + 1 {
	case 0:
		Y = i
		Z = j
		goto V
	case 1:
		goto aK
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if i == 0 {
		goto v
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto v
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b3
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == b3 {
		goto w
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto w
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	b6 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[293])))
	aq = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[296])))
	dS = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aq, dS)
	a = m.M
	if V == 0 {
		goto aL
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b7 {
		at = V
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b7 + 1
	at = V
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	t = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	if t == 0 {
		goto x
	}
	cD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cD {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cD + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	el = m.Env.PyDict_SetItem(m, d, U, t)
	a = m.M
	if el != 0 {
		goto x
	}
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cE {
		i = U
		j = D
		goto u
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cF
	if cF != 0 {
		i = U
		j = D
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = U
	j = D
	goto u
X:
	o = C
	bY = bT
	bZ = 0
	goto U
aI:
	if bP == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bT = 0
	C = m.Env.PyObject_VectorcallMethod(m, bP, b+88, int32(-2147483647), bT)
	a = m.M
	if C != 0 {
		goto aO
	}
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bU
	F = bU
	goto d
aJ:
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + bS
	T = c
	aW = bS
	aX = bQ
	goto T
j:
	T = ao
	aW = 0
	aX = ap
	goto T
aN:
	dP = m.Env.PyObject_GetIter(m, c)
	a = m.M
	ao = dP
	ap = 0
	goto j
aO:
	bV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dN = m.G13
	if bV == dN {
		goto X
	}
	dO = m.G14
	if bV == dO {
		goto X
	}
	aU = m.Env.PyObject_GetIter(m, C)
	a = m.M
	aV = 0
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		ao = aU
		ap = aV
		goto j
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		ao = aU
		ap = aV
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ao = aU
	ap = aV
	goto j
V:
	if Y == 0 {
		goto y
	}
	cG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cG {
		goto y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cH
	if cH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	if Z == 0 {
		F = o
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cI {
		F = o
		goto d
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cJ
	if cJ != 0 {
		F = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	F = o
	goto d
x:
	Y = U
	Z = D
	goto V
aK:
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	if i == 0 {
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cc {
		goto z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cd
	if cd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if j == 0 {
		goto A
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		goto A
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cf
	if cf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	cg = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[293])))
	aY = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[297])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aY, d5)
	a = m.M
	if W == 0 {
		goto aP
	}
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ch + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	p = W
aR:
	d9 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[298])))
	ea = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if cl == 0 {
		goto aS
	}
	eb = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, n, ck)
	a = m.M
	q = eb
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	if q != 0 {
		goto aU
	}
	aa = d
	N = b
	ab = f
	ac = c
	y = 0
	ad = 72
	goto e
aL:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto aV
	}
	dT = m.G22
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, b8, dU)
	a = m.M
	if dV == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[299])))
	dY = m.Env.PyObject_GetOptionalAttr(m, dX, aq, b+88)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b9 != 0 {
		at = b9
		goto W
	}
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	d0 = m.G1
	d1 = m.G11
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, d0+71504, b+16)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto x
aP:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto aa
	}
	d6 = m.G22
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, ci, d7)
	a = m.M
	if d8 != 0 {
		goto aW
	}
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cj
	u = d
	v = c
	w = cj
	x = 72
	goto a
aa:
	aZ = Fn9943(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	if aZ != 0 {
		p = aZ
		goto aR
	}
	u = d
	v = c
	w = 0
	x = 72
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aS:
	ec = m.Env.PyObject_GetAttr(m, n, ck)
	a = m.M
	q = ec
	goto aT
aU:
	r = m.Env.PyDict_Copy(m, f)
	a = m.M
	if r == 0 {
		az = q
		aA = d
		aB = c
		aC = 0
		aD = 72
		goto H
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	ee = m.G35
	if a0 == ee {
		goto ab
	}
	if ed&536870912 != 0 {
		goto ab
	}
	ef = m.G35
	eg = m.Env.PyType_IsSubtype(m, a0, ef)
	a = m.M
	if eg == 0 {
		goto aX
	}
ab:
	eh = Fn10028(m, r, d)
	a = m.M
	cm = eh
aY:
	cn = 0
	co = 72
	if cm < cn {
		u = d
		v = c
		w = r
		x = co
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ek = m.G12
	if ej == ek {
		goto aZ
	}
	s = cn
	E = p
	ar = -2147483647
	as = b + 92
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	ct = m.Env.PyObject_VectorcallDict(m, E, as, ar, r)
	a = m.M
	if s == 0 {
		goto C
	}
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cu {
		goto C
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cv
	if cv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		goto ac
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cy {
		goto ad
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cz
	if cz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	cA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cA {
		goto ae
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cB
	if cB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cC
	if ct != 0 {
		ae = d
		af = b
		aF = ct
		aG = f
		ag = c
		goto G
	}
	u = d
	v = c
	w = cC
	x = co
	goto a
aX:
	ei = Fn10029(m, r, d)
	a = m.M
	cm = ei
	goto aY
aZ:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	X = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cp {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cp + 1
a0:
	cq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cq {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cq + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	a1 = 2
	a2 = b + 88
	cr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cr {
		s = X
		E = L
		ar = a1
		as = a2
		goto B
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cs
	if cs != 0 {
		s = X
		E = L
		ar = a1
		as = a2
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	s = X
	E = L
	ar = a1
	as = a2
	goto B
}
func Fn10212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, dj, b, dk, aQ, aR, bh, dl, dm, H, ai, dn, do, dp, aj, bi int32
	var k, aS, h, ak, dq, dr, ds, bj, bk, bl, dt, bm, du, dv, dw, bn int32
	var dx, dy, bo, dz, bp, bq, br, bs, I, bt, bu, dA, dB, aT, aU, bv int32
	var bw, dC, al, am, R, aV, aW, q, bx, by, J, f, bz, d, e, bA int32
	var bB, r, s, o, t, dD, aX, bC, bD, bE, an, bF, bG, bH, dE, aY int32
	var dF, S, bI, bJ, dG, dH, dI, bK, aZ, bL, bM, bN, bO, T, dJ, dK int32
	var bP, dL, bQ, a0, c, bR, bS, bT, bU, bV, dM, dN, dO, dP, bW, bX int32
	var bY, dQ, dR, bZ, b0, ao, b1, dS, b2, a1, b3, b4, U, dT, dU, dV int32
	var dW, a2, b5, b6, b7, dX, dY, dZ, V, b8, a3, b9, ap, i, d0, a4 int32
	var P, ca, d1, d2, cb, cc, g, cd, ce, cf, l, cg, ch, ci, d3, d4 int32
	var cj, ck, cl, aq, cm, d5, cn, a5, a6, ar, K, p, L, d6, d7, co int32
	var d8, a7, cp, a8, cq, a9, cr, as, ba, cs, d9, ea, eb, ct, cu, n int32
	var cv, cw, cx, cy, cz, ec, ed, ee, W, ef, eg, cA, cB, eh, ei, j int32
	var bb, ej, ek, cC, at, cD, el, em, en, eo, cE, au, cF, cG, cH, cI int32
	var N, cJ, cK, ep, eq, cL, cM, cN, er, X, Y, Z, aa, cO, cP, cQ int32
	var cR, es, cS, cT, et, eu, ev, bc, bd, be, u, v, w, x, y, z int32
	var av, aw, ax, ay, az, aA, aB, aC, cU, cV, cW, aD, aE, Q, ab, ac int32
	var ad, ae, aF, af, ag, O, aG, cX, cY, aH, cZ, c0, c1, c2, c3, ew int32
	var aI, aJ, aK, bf, aL, aM, aN, aO, c4, A, B, C, D, E, F, G int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, aP, dh, di, ah int32
	var ex int64
	_, _, _, _, _, _ = dp, ds, dw, dW, dZ, ev
	bg = 0
	dj = m.G0
	b = dj - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bg
	dk = m.G1
	ex = *(*int64)(unsafe.Add(a, uint32(dk)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ex
	if l3 == bg {
		goto G
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto b
	}
	if aQ == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak + 17386
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak + 125320
	dq = m.G15
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, ak+124861, b+80)
	a = m.M
b:
	cW = m.G1
	Fn10060(m, cW+17357, 195, cW+1596)
	a = m.M
	ah = 0
g:
	m.G0 = b + 160
	return ah
c:
	if B == 0 {
		goto o
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c5 {
		goto o
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c6
	if c6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	if D == 0 {
		goto p
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c7 {
		goto p
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c8
	if c8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	if E == 0 {
		goto q
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c9 {
		goto q
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = da
	if da != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	if F == 0 {
		goto r
	}
	db = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < db {
		goto r
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dc
	if dc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	if G == 0 {
		goto s
	}
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dd {
		goto s
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = de
	if de != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if A == 0 {
		goto t
	}
	df = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < df {
		goto t
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dg
	if dg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aP == 0 {
		ah = C
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dh {
		ah = C
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = di
	if di != 0 {
		ah = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	ah = C
	goto g
I:
	if 1073741823 < bf {
		A = aI
		B = aJ
		C = aK
		D = aL
		E = aM
		F = aN
		G = aO
		goto c
	}
	c4 = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c4
	if c4 != 0 {
		A = aI
		B = aJ
		C = aK
		D = aL
		E = aM
		F = aN
		G = aO
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	A = aI
	B = aJ
	C = aK
	D = aL
	E = aM
	F = aN
	G = aO
	goto c
h:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aG == 0 {
		goto u
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cX {
		goto u
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cY
	if cY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
u:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aH == 0 {
		goto v
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cZ {
		goto v
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c0
	if c0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
v:
	if O == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c1 {
		goto w
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c2
	if c2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	c3 = m.G1
	Fn10060(m, c3+17357, aF, c3+1596)
	a = m.M
	if h != 0 {
		goto ab
	}
	A = ab
	B = ac
	C = 0
	D = ad
	E = ae
	F = af
	G = ag
	goto c
i:
	Q = 0
	ab = Q
	ac = aD
	ad = Q
	ae = Q
	aF = aE
	af = Q
	ag = Q
	O = Q
	goto h
ac:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bl
	dt = m.G5
	if k != dt {
		goto ad
	}
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bm + 20102
	du = m.G4
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, bm+125025, b)
	a = m.M
	aD = bl
	aE = 197
	goto i
ae:
	if H == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto b
x:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto ac
	}
	aD = aS
	aE = 196
	goto i
G:
	if l2 != 1 {
		goto aa
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bi {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bi + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aj
	k = aj
	goto x
H:
	dl = m.G1
	dm = Fn10181(m, l3, l1+l2<<2, b+152, b+136, l2, aQ, dl+17386)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dm < 0 {
		goto ae
	}
	if l2 != 0 {
		k = H
		goto x
	}
	if H != 0 {
		k = H
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai + 17386
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai + 125320
	dn = m.G15
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, ai+124861, b+112)
	a = m.M
	goto b
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bh {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bh + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aR
	goto H
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dx = m.G16
	dy = m.G1
	if bn == dx {
		goto ah
	}
	bo = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[301])))
	dz = m.G35
	if bn != dz {
		goto ai
	}
ah:
	bp = m.Env.PyDict_Size(m, k)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		R = k
		aV = bp
		aW = 1
		goto J
	}
	br = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bq + br
	R = k
	aV = bp
	aW = br
J:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
	if R != 0 {
		q = R
		bx = aV
		by = aW
		goto K
	}
	aD = 0
	aE = 197
	goto i
K:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = J
	f = J
	bz = J
	d = J
	e = J
	bA = J
	bB = J
aj:
	r = bB
	s = bA
	o = bz
ak:
	t = 0
	dD = Fn10213(m, q, bx, b+148, b+144, b+140, by)
	a = m.M
	switch dD + 1 {
	case 0:
		av = f
		aw = r
		ax = s
		ay = o
		az = 197
		aA = e
		aB = d
		aC = t
		goto al
	case 1:
		goto am
	default:
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if r == 0 {
		goto y
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto y
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bE
	an = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if s == bE {
		goto z
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto z
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bG
	if bG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	bH = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[302])))
	aY = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[303])))
	dF = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aY, dF)
	a = m.M
	if S == 0 {
		goto an
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bI + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	T = S
ap:
	dJ = m.Env.PyObject_GetOptionalAttr(m, an, T, b+152)
	a = m.M
	if dJ != 0 {
		goto aq
	}
	dK = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bP {
		goto ar
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = bP + 1
ar:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bQ
	c = bQ
as:
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bR {
		goto L
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bS
	if bS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
L:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bT
	if o == bT {
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bU {
		goto A
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bV
	if bV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	dM = m.G18
	if c == dM {
		goto M
	}
	dN = m.G17
	if c == dN {
		goto M
	}
	dO = m.G5
	if c != dO {
		goto at
	}
M:
	dP = m.G18
	bX = base.B2i32(c == dP)
au:
	if bX == 0 {
		r = aX
		s = an
		o = c
		goto ak
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = m.G13
	if bY == dQ {
		goto av
	}
	dR = m.G14
	if bY != dR {
		goto aw
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bZ != 2 {
		U = bZ
		goto N
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b1 {
		b2 = b0
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = b1 + 1
	dS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b2 = dS
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ao
	a1 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b3 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	g = ao
d:
	if e == 0 {
		goto B
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto B
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cf
	l = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d == cf {
		goto C
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto C
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d3 = m.G14
	if ci == d3 {
		goto az
	}
	d4 = m.G13
	if ci != d4 {
		goto aA
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	cj = 0
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ck {
		a5 = g
		a6 = cj
		ar = cj
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ck + 1
	cl = 0
	a5 = g
	a6 = cl
	ar = cl
O:
	K = f
	p = a5
	L = a6
aB:
	if ar != 0 {
		goto aC
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d7 = m.G14
	co = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if d6 != d7 {
		goto aD
	}
	if co <= L {
		goto j
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(d8+L<<2)))
	cp = *(*int32)(unsafe.Add(a, uint32(a7)))
	if cp < 1073741824 {
		a9 = a7
		cr = cp
		goto P
	}
	as = a7
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = as
	n = as
	cv = L + 1
aE:
	if K == 0 {
		goto D
	}
	cw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cw {
		goto D
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cx
	if cx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
	cz = m.Env.PyDict_Contains(m, h, n)
	a = m.M
	if cy <= cz {
		goto aF
	}
	Y = n
	Z = 202
	aa = 0
k:
	u = Y
	v = c
	w = Z
	x = g
	y = l
	z = aa
a:
	av = u
	aw = aX
	ax = an
	ay = v
	az = w
	aA = x
	aB = y
	aC = z
al:
	cU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cU {
		ab = av
		ac = aw
		ad = ax
		ae = ay
		aF = az
		af = aA
		ag = aB
		O = aC
		goto h
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cV
	if cV != 0 {
		ab = av
		ac = aw
		ad = ax
		ae = ay
		aF = az
		af = aA
		ag = aB
		O = aC
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ab = av
	ac = aw
	ad = ax
	ae = ay
	aF = az
	af = aA
	ag = aB
	O = aC
	goto h
R:
	q = I
	bx = 0
	by = bs
	goto K
ai:
	if bo == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	bs = 0
	I = m.Env.PyObject_VectorcallMethod(m, bo, b+152, int32(-2147483647), bs)
	a = m.M
	if I != 0 {
		goto aH
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bt
	aD = bt
	aE = 197
	goto i
l:
	R = al
	aV = am
	aW = 0
	goto J
aG:
	dC = m.Env.PyObject_GetIter(m, k)
	a = m.M
	al = dC
	am = 0
	goto l
aH:
	bu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dA = m.G13
	if bu == dA {
		goto R
	}
	dB = m.G14
	if bu == dB {
		goto R
	}
	aT = m.Env.PyObject_GetIter(m, I)
	a = m.M
	aU = 0
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		al = aT
		am = aU
		goto l
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		al = aT
		am = aU
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	al = aT
	am = aU
	goto l
E:
	u = f
	v = o
	w = 198
	x = e
	y = d
	z = be
	goto a
F:
	u = f
	v = c
	w = bc
	x = e
	y = d
	z = bd
	goto a
S:
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cP {
		goto T
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cQ
	if cQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	cR = 0
	es = Fn10215(m)
	a = m.M
	if es != 0 {
		bc = ap
		bd = cR
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cO
	cS = m.G1
	if P != 0 {
		goto aI
	}
	cT = 27635
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS + cT
	et = m.G9
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, cS+53039, b+64)
	a = m.M
	u = f
	v = c
	w = ap
	x = e
	y = d
	z = cR
	goto a
aK:
	Y = n
	Z = X
	aa = 0
	goto k
am:
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		goto U
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bM
	if bM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if bN <= 1073741823 {
		goto aL
	}
	A = f
	B = r
	C = h
	D = s
	E = o
	F = e
	G = d
	goto c
an:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto V
	}
	dG = m.G22
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bJ, dH)
	a = m.M
	if dI != 0 {
		goto aM
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bK
	be = bK
	goto E
V:
	aZ = Fn10063(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ
	if aZ != 0 {
		T = aZ
		goto ap
	}
	be = t
	goto E
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aL:
	bO = bN + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bO
	aI = f
	aJ = r
	aK = h
	bf = bO
	aL = s
	aM = o
	aN = e
	aO = d
	goto I
aq:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a0
	if a0 == 0 {
		be = t
		goto E
	}
	c = a0
	goto as
at:
	bW = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bW {
		bX = bW
		goto au
	}
	u = f
	v = c
	w = 199
	x = e
	y = d
	z = 0
	goto a
aw:
	ap = 200
	i = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if i == 0 {
		bc = ap
		bd = t
		goto F
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(d0)+112))
	P = m.T0[a4].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	if P != 0 {
		goto aN
	}
	cO = 0
	goto S
aO:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b8 + 1
aP:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a3
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b9 {
		g = V
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b9 + 1
	g = V
	goto d
N:
	if U < 3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dT = m.G1
	dU = m.G9
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, dT+124945, b+32)
	a = m.M
	u = f
	v = c
	w = 200
	x = e
	y = d
	z = t
	goto a
av:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b4 == 2 {
		goto aO
	}
	U = b4
	goto N
aQ:
	a2 = 0
	b5 = 200
	if U < a2 {
		bc = b5
		bd = a2
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	b6 = m.G1
	if U == 1 {
		goto aR
	}
	b7 = 27635
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b6 + b7
	dX = m.G9
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, b6+53039, b+48)
	a = m.M
	u = f
	v = c
	w = b5
	x = e
	y = d
	z = a2
	goto a
aR:
	b7 = 125320
	goto aS
aN:
	ca = m.T0[a4].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ca
	if ca == 0 {
		cO = 1
		goto S
	}
	d1 = m.T0[a4].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	d2 = Fn10214(m, d1)
	a = m.M
	if !(0 <= d2) {
		u = f
		v = c
		w = ap
		x = e
		y = d
		z = i
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		g = P
		goto d
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		g = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = P
	goto d
aA:
	aq = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	cm = 201
	if aq == 0 {
		Y = f
		Z = cm
		aa = t
		goto k
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(d5)+112))
	if cn == 0 {
		Y = f
		Z = cm
		aa = t
		goto k
	}
	a5 = aq
	a6 = -1
	ar = cn
	goto O
j:
	ct = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ct {
		goto W
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cu
	if cu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	f = K
	bz = c
	d = l
	e = g
	bA = an
	bB = aX
	goto aj
aC:
	ba = m.T0[ar].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ba
	if ba != 0 {
		n = ba
		cv = L
		goto aE
	}
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto j
	}
	d9 = m.G25
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = Fn10084(m, cs, ea)
	a = m.M
	if eb != 0 {
		goto aT
	}
	Y = K
	Z = 201
	aa = t
	goto k
P:
	*(*int32)(unsafe.Add(a, uint32(a9))) = cr + 1
	as = a9
	goto Q
aD:
	if co <= L {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p+L<<2+16)))
	cq = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cq {
		as = a8
		goto Q
	}
	a9 = a8
	cr = cq
	goto P
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
aF:
	if cz != 1 {
		goto aU
	}
	ec = m.Env.PyDict_GetItemRef(m, h, n, b+152)
	a = m.M
	if ec != 0 {
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+87)))
	if ee&4 == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	W = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	if W == 0 {
		goto e
	}
	ef = m.G36
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	m.Env.PyErr_SetObject(m, eg, W)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cA {
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cB
	if cB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	bb = 203
	if j == 0 {
		X = bb
		goto f
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ek = m.G14
	if ej != ek {
		goto aW
	}
	cC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cC <= at {
		goto X
	}
	if at <= cC>>1 {
		goto X
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cD {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cD + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = at + 1
	el = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(el+at<<2))) = l
m:
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		goto n
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI == 0 {
		cN = j
		goto Y
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(b)+140))
	K = n
	p = er
	L = cv
	goto aB
f:
	goto aK
Y:
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	goto n
aU:
	N = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = N
	cJ = 205
	if N == 0 {
		X = cJ
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cK {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cK + 1
aY:
	ep = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(ep))) = l
	eq = m.Env.PyDict_SetItem(m, h, n, N)
	a = m.M
	if eq < 0 {
		X = cJ
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cL {
		goto n
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cM
	if cM != 0 {
		goto n
	}
	cN = N
	goto Y
aV:
	eh = m.G36
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	m.Env.PyErr_SetObject(m, ei, n)
	a = m.M
	goto e
aW:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	cE = 0
	au = m.Env.PyObject_VectorcallMethod(m, eo, b+152, int32(-2147483646), cE)
	a = m.M
	if au == cE {
		X = bb
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cF {
		goto m
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cG
	if cG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto m
X:
	em = m.Env.PyList_Append(m, j, l)
	a = m.M
	if 0 <= em {
		goto m
	}
	X = bb
	goto f
aI:
	cT = 125320
	goto aJ
ab:
	ew = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = ab
	aJ = ac
	aK = 0
	bf = ew
	aL = ad
	aM = ae
	aN = af
	aO = ag
	goto I
}
func Fn11195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, b, av, cC, N, aw, X, ax, Y, ay, Z, cD, cE, aa, az, ab int32
	var aA, O, cF, cG, cH, ac, cI, cJ, aB, ad, ae, aC, cK, aD, aE, af int32
	var s, t, cL, cM, cN, cO, aF, aG, c, cP, ag, cQ, A, aH, aI, cR int32
	var cS, cT, aJ, f, cU, aK, cV, aL, cW, cX, h, aM, cY, ah, cZ, B int32
	var aN, aO, c0, c1, c2, aP, u, c3, c4, ai, aj, aQ, aR, aS, aT, C int32
	var aU, v, aV, i, aW, aX, aY, aZ, a0, a1, a2, a3, c5, c6, c7, c8 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, c9, ak, be, da, db, bf int32
	var bg, dc, dd, j, bh, bi, de, df, dg, dh, bj, bk, bl, bm, di, bn int32
	var dj, al, dk, D, bo, bp, dl, dm, dn, bq, e, br, do, am, dp, E int32
	var bs, bt, dq, dr, ds, bu, k, dt, bv, du, bw, dv, dw, w, dx, dy int32
	var an, ao, bx, by, bz, bA, x, F, bB, bC, G, bD, bE, bF, bG, bH int32
	var bI, dz, dA, ap, aq, bJ, bK, bL, bM, y, bN, bO, H, l, bP, bQ int32
	var bR, bS, bT, bU, ar, dB, dC, dD, dE, bV, bW, bX, bY, dF, bZ, dG int32
	var b0, dH, dI, g, dJ, dK, dL, dM, b1, b2, b3, b4, dN, b5, dO, b6 int32
	var dP, dQ, r, b7, z, b8, b9, n, ca, cb, dR, dS, dT, dU, cc, cd int32
	var ce, cf, dV, dW, as, cg, dX, dY, P, I, Q, ch, ci, cj, ck, cl int32
	var cm, J, cn, R, dZ, co, d0, d1, o, p, cp, cq, at, au, d, cr int32
	var q, S, cs, ct, T, cu, cv, K, U, d2, d3, d4, V, cw, cx, W int32
	var cy, cz, cA, L int32
	var d5 int64
	_, _ = cH, d4
	cB = m.G0
	b = cB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	av = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	d5 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d5
	if l3 == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto q
	}
	aw = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto r
	case 2:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 5537
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 27635
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, O+124861, b)
	a = m.M
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto j
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
j:
	cA = m.G1
	Fn11051(m, cA+5494, 231, cA+2158)
	a = m.M
	L = 0
g:
	m.G0 = b + 80
	return L
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cw {
		goto f
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cx
	if cx != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 5537
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 27635
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, U+124861, b+32)
	a = m.M
	goto e
af:
	K = s + 2
	goto c
ag:
	K = s + 3
	goto c
h:
	aG = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cP = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[307])))
	ag = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[308])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ag, cQ)
	a = m.M
	if A == 0 {
		goto ah
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		f = A
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aH + 1
	f = A
s:
	cU = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[309])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aL == 0 {
		goto ai
	}
	cW = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	h = cW
aj:
	if h == 0 {
		goto k
	}
	aM = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[307])))
	ah = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[310])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cY, ah, cZ)
	a = m.M
	if B == 0 {
		goto ak
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		u = B
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aN + 1
	u = B
t:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c4 = m.G12
	if c3 == c4 {
		goto al
	}
	C = f
	aU = b + 68
	v = 0
	aV = -2147483646
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	i = Fn11039(m, C, aU, aV)
	a = m.M
	if v == 0 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		goto l
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aX
	if aX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto v
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto w
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if i != 0 {
		goto an
	}
	d = 235
a:
	cr = m.G1
	Fn11051(m, cr+5494, d, cr+2158)
	a = m.M
	q = 0
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S == 0 {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cs {
		goto m
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ct
	if ct != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		L = q
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cu {
		L = q
		goto g
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cv
	if cv != 0 {
		L = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	L = q
	goto g
x:
	aB = (2 - l2) & 3
	if aB == 0 {
		af = l2
		goto ao
	}
	ad = l2
	ae = b + 56 + l2<<2
	aC = aB
ap:
	cK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cK == 0 {
		K = ad
		goto c
	}
	aD = ad + 1
	aE = aC + -1
	if aE != 0 {
		ad = aD
		ae = ae + 4
		aC = aE
		goto ap
	}
	af = aD
ao:
	if uint32(l2+1) < 3 {
		goto h
	}
	s = af
	t = b + 56 + af<<2
aq:
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	if cL == 0 {
		K = s
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if cM != 0 {
		goto ar
	}
	K = s + 1
	goto c
ac:
	ac = 0
	cI = m.G1
	cJ = Fn11157(m, l3, aw, b+64, ac, b+56, l2, N, cI+5537, ac)
	a = m.M
	if cJ < ac {
		goto e
	}
	goto x
q:
	if l2 != 2 {
		goto ae
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < az {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = az + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aA {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	goto h
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ay {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = 0
	cD = m.G1
	cE = Fn11157(m, l3, aw, b+64, Z, b+56, l2, N, cD+5537, Z)
	a = m.M
	if cE < Z {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto x
ad:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	goto r
ar:
	cN = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if cN == 0 {
		goto af
	}
	cO = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cO == 0 {
		goto ag
	}
	aF = s + 4
	if aF != 2 {
		s = aF
		t = t + 16
		goto aq
	}
	goto h
ah:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto y
	}
	cR = m.G22
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, aI, cS)
	a = m.M
	if cT != 0 {
		goto aw
	}
	d = 235
	goto a
y:
	aJ = Fn11054(m, ag)
	a = m.M
	if aJ != 0 {
		f = aJ
		goto s
	}
	d = 235
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ai:
	cX = m.Env.PyObject_GetAttr(m, c, aK)
	a = m.M
	h = cX
	goto aj
n:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	d = at
	goto a
b:
	cp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cp {
		d = o
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cq
	if cq != 0 {
		d = o
		goto a
	}
	at = o
	au = p
	goto n
z:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto A
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if bb == 0 {
		goto ax
	}
	c9 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[311])))
	be = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < be {
		q = ak
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = be + 1
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[311])))
	q = db
	goto d
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	a7 = 235
	if h == 0 {
		d = a7
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		d = a7
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	ba = 235
	if a9 != 0 {
		d = ba
		goto a
	}
	at = ba
	au = h
	goto n
ak:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto ay
	}
	c0 = m.G22
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, aO, c1)
	a = m.M
	if c2 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	aP = Fn11054(m, ah)
	a = m.M
	if aP == 0 {
		goto k
	}
	u = aP
	goto t
al:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aQ + 1
az:
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR + 1
aA:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	C = ai
	aU = b + 64
	v = aj
	aV = 3
	goto am
an:
	c5 = m.G18
	if i == c5 {
		goto D
	}
	c6 = m.G17
	if i == c6 {
		goto D
	}
	c7 = m.G5
	if i != c7 {
		goto aB
	}
D:
	c8 = m.G18
	bb = base.B2i32(i == c8)
	goto z
aB:
	a4 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= a4 {
		bb = a4
		goto z
	}
	o = 235
	p = i
	goto b
ax:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
aC:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, dd, b+64, int32(-2147483647), bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto E
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if j == 0 {
		d = 238
		goto a
	}
	de = m.G18
	if j == de {
		goto F
	}
	df = m.G17
	if j == df {
		goto F
	}
	dg = m.G5
	if j != dg {
		goto aD
	}
F:
	dh = m.G18
	bk = base.B2i32(j == dh)
aE:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	di = m.G17
	if bk != 0 {
		J = di
		goto H
	}
	bn = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[307])))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[313])))
	dk = *(*int32)(unsafe.Add(a, uint32(al)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dj, al, dk)
	a = m.M
	if D == 0 {
		goto aF
	}
	bo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bo {
		e = D
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bo + 1
	e = D
I:
	br = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[307])))
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[314])))
	dp = *(*int32)(unsafe.Add(a, uint32(am)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, do, am, dp)
	a = m.M
	if E == 0 {
		goto aG
	}
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		k = E
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bs + 1
	k = E
J:
	dt = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[315])))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bw == 0 {
		goto aH
	}
	dv = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	w = dv
aI:
	if w == 0 {
		I = k
		Q = e
		goto K
	}
	dx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dy = m.G12
	if dx == dy {
		goto aJ
	}
	x = 0
	F = k
	bB = b + 68
	bC = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	G = Fn11039(m, F, bB, bC)
	a = m.M
	if x == 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		goto o
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	if G == 0 {
		P = e
		goto i
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dA = m.G12
	if dz == dA {
		goto aL
	}
	y = 0
	bN = -2147483647
	bO = b + 68
	H = e
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	l = Fn11039(m, H, bO, bN)
	a = m.M
	if y == 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bQ
	if bQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		goto N
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bS
	if bS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bT {
		goto O
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bU
	if bU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	ar = 240
	if l == 0 {
		d = ar
		goto a
	}
	dB = m.G18
	if l == dB {
		goto P
	}
	dC = m.G17
	if l == dC {
		goto P
	}
	dD = m.G5
	if l != dD {
		goto aN
	}
P:
	dE = m.G18
	bW = base.B2i32(l == dE)
aO:
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if bW == 0 {
		goto R
	}
	dF = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[316])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if b0 == 0 {
		goto aP
	}
	dH = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	g = dH
aQ:
	if g == 0 {
		d = ar
		goto a
	}
	dJ = m.G18
	if g == dJ {
		goto S
	}
	dK = m.G17
	if g == dK {
		goto S
	}
	dL = m.G5
	if g != dL {
		goto aR
	}
S:
	dM = m.G18
	b2 = base.B2i32(g == dM)
aS:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b3 {
		goto T
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
	if b4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	if b2 == 0 {
		goto R
	}
	dN = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[316])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if b6 == 0 {
		goto aT
	}
	dP = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	r = dP
aU:
	if r == 0 {
		d = ar
		goto a
	}
	b7 = 240
	z = Fn11196(m, r)
	a = m.M
	if z == 0 {
		o = b7
		p = r
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	n = Fn11197(m, z)
	a = m.M
	if n == 0 {
		P = z
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	dR = m.G18
	if n == dR {
		goto W
	}
	dS = m.G17
	if n == dS {
		goto W
	}
	dT = m.G5
	if n != dT {
		goto aV
	}
W:
	dU = m.G18
	cd = base.B2i32(n == dU)
aW:
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto X
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	if cf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	dV = m.G18
	if cd != 0 {
		J = dV
		goto H
	}
R:
	dW = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[311])))
	cg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cg {
		q = as
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cg + 1
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[311])))
	q = dY
	goto d
aD:
	bj = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bj {
		bk = bj
		goto aE
	}
	o = 238
	p = j
	goto b
H:
	cn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cn {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cn + 1
aX:
	R = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if R != 0 {
		goto aY
	}
	o = 245
	p = J
	goto b
aF:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto Y
	}
	dl = m.G22
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, bp, dm)
	a = m.M
	if dn != 0 {
		goto aZ
	}
	d = 240
	goto a
Y:
	bq = Fn11054(m, al)
	a = m.M
	if bq != 0 {
		e = bq
		goto I
	}
	d = 240
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
K:
	ch = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ch {
		goto Z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ci
	if ci != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	cj = 240
	if I == 0 {
		d = cj
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ck {
		d = cj
		goto a
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cl
	cm = 240
	if cl == 0 {
		at = cm
		au = I
		goto n
	}
	d = cm
	goto a
i:
	I = 0
	Q = P
	goto K
aG:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto a0
	}
	dq = m.G22
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, bt, dr)
	a = m.M
	if ds == 0 {
		P = e
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	bu = Fn11054(m, am)
	a = m.M
	if bu == 0 {
		P = e
		goto i
	}
	k = bu
	goto J
aH:
	dw = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	w = dw
	goto aI
aJ:
	an = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bx {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bx + 1
a1:
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < by {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = by + 1
a2:
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		goto aa
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bA
	if bA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	x = ao
	F = an
	bB = b + 64
	bC = 2
	goto aK
aL:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bJ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bJ + 1
a3:
	bK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bK {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bK + 1
a4:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto ab
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	y = aq
	bN = 2
	bO = b + 64
	H = ap
	goto aM
aN:
	bV = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bV {
		bW = bV
		goto aO
	}
	o = 240
	p = l
	goto b
aP:
	dI = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	g = dI
	goto aQ
aR:
	b1 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= b1 {
		b2 = b1
		goto aS
	}
	o = 240
	p = g
	goto b
aT:
	dQ = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	r = dQ
	goto aU
aV:
	cc = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cc < 0 {
		o = b7
		p = n
		goto b
	}
	cd = cc
	goto aW
aY:
	dZ = m.G18
	co = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < co {
		goto a5
	}
	d0 = m.G18
	*(*int32)(unsafe.Add(a, uint32(d0))) = co + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = J
	d1 = m.G18
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = d1
	q = R
	goto d
}
func Fn11681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, dG, b, dH, aI, aJ, bi, aK, dI, dJ, w, ah, dK, dL, dM, ai int32
	var bj, I, bk, aj, bl, dN, bm, bn, J, dO, ak, dP, dQ, dR, bo, bp int32
	var dS, bq, br, bs, bt, bu, bv, i, bw, d, aL, aM, bx, by, dT, dU int32
	var dV, dW, K, dX, bz, aN, dY, bA, dZ, d0, n, al, am, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, bB, bC, eg, bD int32
	var aO, eh, bE, ei, ej, p, bF, an, bG, ek, bH, bI, x, el, em, bJ int32
	var bK, bL, bM, s, bN, bO, en, L, eo, ep, eq, er, es, j, bP, bQ int32
	var bR, bS, o, N, bT, bU, bV, bW, bX, et, eu, bY, bZ, b0, ao, ap int32
	var ev, b1, aP, aq, l, b2, q, g, h, ew, ex, b3, ey, aQ, b4, aR int32
	var b5, b6, aS, aT, b7, b8, ez, eA, eB, b9, ca, cb, cc, cd, ce, cf int32
	var c, ar, cg, eC, eD, ch, ci, as, cj, eE, ck, aU, cl, cm, O, eF int32
	var eG, eH, eI, aV, cn, co, eJ, eK, eL, at, cp, aW, cq, aX, cr, cs int32
	var P, Q, ct, cu, k, cv, cw, eM, aY, t, R, cx, eN, eO, cy, cz int32
	var cA, cB, cC, e, f, cD, cE, cF, cG, cH, eP, eQ, u, cI, cJ, cK int32
	var cL, cM, cN, cO, r, cP, aZ, cQ, cR, eR, a0, eS, eT, cS, cT, a1 int32
	var cU, cV, cW, a2, eU, cX, cY, eV, eW, eX, y, z, cZ, a3, a4, a5 int32
	var a6, au, H, av, aw, ax, ay, c0, c1, c2, S, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, az, aA, aB, aC, aD, df, dg, dh, di int32
	var dj, dk, a7, a8, a9, ba, aE, bb, bc, bd, be, bf, dl, dm, T, U int32
	var V, W, X, Y, Z, aa, dn, do, ab, A, aF, B, C, D, ac, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, bg, ad, ae, af, dy, dz, E, F int32
	var dA, dB, v, G, dC, dD, aG, dE, dF, ag int32
	var eY, aH int64
	_, _, _, _, _, _, _, _ = dM, dO, dR, ef, el, eI, eL, eX
	bh = 0
	dG = m.G0
	b = dG - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bh
	dH = m.G1
	eY = *(*int64)(unsafe.Add(a, uint32(dH)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eY
	if l3 == bh {
		goto y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto b
	}
	if aI == 0 {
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
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak + 96723
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak + 125320
	dP = m.G15
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, ak+124861, b+64)
	a = m.M
b:
	bv = m.G1
	Fn11546(m, bv+96596, 180, bv+2541)
	a = m.M
	ag = 0
d:
	m.G0 = b + 144
	return ag
c:
	dC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dC {
		goto A
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dD
	if dD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aG == 0 {
		ag = v
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dE {
		ag = v
		goto d
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dF
	if dF != 0 {
		ag = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ag = v
	goto d
ac:
	by = 0
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[318])))
	dV = m.G18
	dW = m.Env.PyDict_SetItem(m, d, dU, dV)
	a = m.M
	if by <= dW {
		goto ad
	}
	K = 0
	T = K
	U = by
	V = 182
	W = K
	X = K
	Y = K
	Z = d
	aa = K
B:
	dn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dn {
		ab = T
		A = U
		aF = V
		B = W
		C = X
		D = Y
		ac = aa
		goto g
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = do
	if do != 0 {
		ab = T
		A = U
		aF = V
		B = W
		C = X
		D = Y
		ac = aa
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	ab = T
	A = U
	aF = V
	B = W
	C = X
	D = Y
	ac = aa
g:
	if A == 0 {
		goto h
	}
	dp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dp {
		goto h
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dq
	if dq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	if B == 0 {
		goto i
	}
	dr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dr {
		goto i
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ds
	if ds != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	if C == 0 {
		goto j
	}
	dt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dt {
		goto j
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = du
	if du != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	if D == 0 {
		goto k
	}
	dv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dv {
		goto k
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dw
	if dw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	dx = m.G1
	Fn11546(m, dx+96596, aF, dx+2541)
	a = m.M
	bg = 0
	if ab == bg {
		E = bg
		F = ac
		goto l
	}
	ad = ab
	ae = bg
	af = ac
C:
	dy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dy {
		E = ae
		F = af
		goto l
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dz
	if dz != 0 {
		E = ae
		F = af
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	E = ae
	F = af
l:
	if F == 0 {
		v = E
		G = i
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dA {
		v = E
		G = i
		goto c
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dB
	if dB != 0 {
		v = E
		G = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = E
	G = i
	goto c
m:
	bx = m.G1
	Fn11546(m, bx+96596, aL, bx+2541)
	a = m.M
	v = 0
	G = aM
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = I
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bw + 1
ae:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto ac
	}
	aL = 182
	aM = i
	goto m
E:
	dS = *(*int32)(unsafe.Add(a, uint32(aj)+152))
	bq = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, aj, 0)
	a = m.M
	if bq != 0 {
		i = bq
		goto D
	}
	br = 180
	bs = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
		aL = br
		aM = bs
		goto m
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt + 1
	aL = br
	aM = bu
	goto m
af:
	if w == 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto b
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
n:
	bk = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[319])))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[320])))
	if bl < 1 {
		goto E
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if dN != 12 {
		goto E
	}
	bm = m.G1
	bn = bl + -1
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[320]))) = bn
	J = *(*int32)(unsafe.Add(a, uint32(bm+1063716+bn<<2)+2464))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(J))) = 0
	dO = m.Env.PyObject_Init(m, J, aj)
	a = m.M
	m.Env.PyObject_GC_Track(m, J)
	a = m.M
	i = J
	goto D
y:
	if l2 != 1 {
		goto ab
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bj {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bj + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ai
	I = ai
	goto n
z:
	aK = 0
	dI = m.G1
	dJ = Fn11665(m, l3, l1+l2<<2, b+128, aK, b+140, l2, aI, dI+96723, aK)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dJ < aK {
		goto af
	}
	if l2 != 0 {
		I = w
		goto n
	}
	if w != 0 {
		I = w
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah + 96723
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah + 125320
	dK = m.G15
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, ah+124861, b+96)
	a = m.M
	goto b
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bi {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bi + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	goto z
ad:
	dX = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[321])))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bA == 0 {
		goto ai
	}
	dZ = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, aN, bz)
	a = m.M
	n = dZ
aj:
	al = 183
	am = 0
	if n != 0 {
		goto ak
	}
	db = am
	dc = al
	dd = d
	de = 0
al:
	az = db
	aA = dc
	aB = dd
	aC = 0
	aD = de
o:
	df = az
	dg = aA
	dh = aB
	di = 0
	dj = aC
	dk = aD
am:
	a7 = 0
	a8 = df
	a9 = a7
	ba = dg
	aE = dh
	bb = a7
	bc = a7
	bd = di
	be = dj
	bf = dk
an:
	dl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dl {
		goto F
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dm
	if dm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
F:
	if be == 0 {
		ab = a8
		A = a9
		aF = ba
		B = bb
		C = bc
		D = bd
		ac = bf
		goto g
	}
	T = a8
	U = a9
	V = ba
	W = bb
	X = bc
	Y = bd
	Z = be
	aa = bf
	goto B
ai:
	d0 = m.Env.PyObject_GetAttr(m, aN, bz)
	a = m.M
	n = d0
	goto aj
ak:
	d1 = m.G5
	if n == d1 {
		d2 = m.G1
		d3 = m.G15
		d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
		m.Env.PyErr_SetString(m, d4, d2+62604)
		a = m.M
		d5 = m.G5
		az = am
		aA = al
		aB = d
		aC = d5
		aD = 0
		goto o
	}
	d6 = m.Env.PyDict_Update(m, d, n)
	a = m.M
	if -1 < d6 {
		goto ao
	}
	d7 = m.G4
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_ExceptionMatches(m, d8)
	a = m.M
	if d9 != 0 {
		goto ap
	}
	az = am
	aA = al
	aB = d
	aC = n
	aD = 0
	goto o
ao:
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		goto G
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	if bC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	eg = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[322])))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if bE == 0 {
		goto aq
	}
	ei = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, aO, bD)
	a = m.M
	p = ei
ar:
	if p != 0 {
		goto as
	}
	c8 = 186
	c9 = 0
at:
	da = m.G1
	Fn11546(m, da+96596, c8, da+2541)
	a = m.M
	ad = d
	ae = 0
	af = c9
	goto C
ap:
	ea = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = eb
	ec = m.G1
	ed = m.G15
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, ec+55495, b)
	a = m.M
	az = am
	aA = al
	aB = d
	aC = n
	aD = 0
	goto o
aq:
	ej = m.Env.PyObject_GetAttr(m, aO, bD)
	a = m.M
	p = ej
	goto ar
as:
	bF = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[323])))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[324])))
	if bG < 1 {
		goto H
	}
	ek = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if ek != 32 {
		goto H
	}
	bH = m.G1
	bI = bG + -1
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[324]))) = bI
	x = *(*int32)(unsafe.Add(a, uint32(bH+1063716+bI<<2)+2500))
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = aH
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(x))) = aH
	el = m.Env.PyObject_Init(m, x, an)
	a = m.M
	m.Env.PyObject_GC_Track(m, x)
	a = m.M
	s = x
au:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bN + 1
av:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bO + 1
aw:
	en = m.G2
	L = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[325])))
	ep = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[326])))
	eq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[327])))
	er = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[328])))
	es = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[329])))
	j = Fn11683(m, eo, en+6359, ep, s, eq, er, es)
	a = m.M
	if j == 0 {
		N = s
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bP {
		goto I
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bQ
	if bQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bR {
		goto J
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	o = m.Env.PyList_New(m, int32(0))
	a = m.M
	if o != 0 {
		goto ax
	}
	c8 = 187
	c9 = j
	goto at
q:
	db = d
	dc = bT
	dd = p
	de = 0
	goto al
ax:
	bX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	et = m.G14
	if bX == et {
		goto ay
	}
	eu = m.G13
	if bX != eu {
		goto az
	}
ay:
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bZ {
		aP = bY
		aq = bY
		l = j
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bZ + 1
	b0 = 0
	aP = b0
	aq = b0
	l = j
K:
	b2 = 0
	q = aP
	g = b2
	h = b2
r:
	if aq != 0 {
		goto aA
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ex = m.G14
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ew != ex {
		goto aB
	}
	if b3 <= q {
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ey+q<<2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if b4 < 1073741824 {
		b6 = b4
		aS = aQ
		goto L
	}
	aT = aQ
M:
	c = aT
	ar = q + 1
aC:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eC = m.G13
	if cg == eC {
		goto aD
	}
	eD = m.G14
	if cg != eD {
		goto aE
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ch != 2 {
		O = ch
		goto N
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cj {
		ck = ci
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cj + 1
	eE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ck = eE
aF:
	aU = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(aU)))
	if cl <= 1073741823 {
		aX = aU
		cr = as
		cs = cl
		goto O
	}
	P = aU
	Q = as
P:
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ct {
		e = P
		f = Q
		goto f
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cu
	if cu == 0 {
		cA = P
		cB = Q
		cC = c
		goto Q
	}
	e = P
	f = Q
f:
	if h == 0 {
		goto s
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cD {
		goto s
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if g == 0 {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cF {
		goto t
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	if cG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	cH = m.Env.PyDict_GetItemWithError(m, d, f)
	a = m.M
	if cH != 0 {
		u = cH
		goto R
	}
	eP = m.G5
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ == 0 {
		u = eP
		goto R
	}
	cP = 0
aG:
	aZ = 0
	au = e
	H = f
	av = aZ
	aw = aZ
	ax = aZ
	ay = cP
u:
	c0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c0 {
		goto S
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c1
	if c1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	c2 = av
	S = au
	c3 = aw
	c4 = ax
	c5 = ay
aH:
	if S == 0 {
		goto v
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c6 {
		goto v
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c7
	if c7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	a8 = d
	a9 = c2
	ba = 187
	aE = l
	bb = c3
	bc = c4
	bd = c5
	be = o
	bf = j
	goto an
p:
	bT = 186
	bU = m.G1
	Fn11546(m, bU+35388, bT, bU+2541)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto q
H:
	em = *(*int32)(unsafe.Add(a, uint32(an)+152))
	bJ = m.T0[em].(func(*base.Module, int32, int32) int32)(m, an, 0)
	a = m.M
	if bJ != 0 {
		s = bJ
		goto au
	}
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < bL {
		N = bK
		goto p
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL + 1
	N = bM
	goto p
az:
	ao = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if ao == 0 {
		ap = 0
		T = d
		U = ap
		V = 187
		W = ap
		X = ap
		Y = ap
		Z = o
		aa = j
		goto B
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ev)+112))
	if b1 != 0 {
		aP = -1
		aq = b1
		l = ao
		goto K
	}
	df = d
	dg = 187
	dh = ao
	di = 0
	dj = o
	dk = j
	goto am
T:
	if h == 0 {
		c2 = a3
		S = g
		c3 = a4
		c4 = a5
		c5 = a6
		goto aH
	}
	au = g
	H = h
	av = a3
	aw = a4
	ax = a5
	ay = a6
	goto u
a:
	cZ = 0
	a3 = y
	a4 = z
	a5 = cZ
	a6 = cZ
	goto T
aI:
	cV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cV {
		goto U
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cW
	if cW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	a2 = 0
	eU = Fn11686(m)
	a = m.M
	if eU == a2 {
		goto aJ
	}
	y = a2
	z = t
	goto a
e:
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	if h == 0 {
		goto w
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if g == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	ad = d
	ae = o
	af = j
	goto C
aA:
	b7 = m.T0[aq].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if b7 != 0 {
		c = b7
		ar = q
		goto aC
	}
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto e
	}
	ez = m.G25
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = Fn11570(m, b8, eA)
	a = m.M
	if eB != 0 {
		goto aK
	}
	b9 = 0
	y = b9
	z = b9
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(aS))) = b6 + 1
	aT = aS
	goto M
aB:
	if b3 <= q {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l+16+q<<2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b5 {
		aT = aR
		goto M
	}
	b6 = b5
	aS = aR
	goto L
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
W:
	goto aI
Q:
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	e = cA
	f = cB
	goto f
aE:
	k = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if k != 0 {
		goto aL
	}
	y = c
	z = 0
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(aX))) = cs + 1
	P = aX
	Q = cr
	goto P
aM:
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cp {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cp + 1
aN:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741824 <= cq {
		P = aW
		Q = at
		goto P
	}
	aX = aW
	cr = at
	cs = cq
	goto O
N:
	if O < 3 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	eF = m.G1
	eG = m.G9
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, eF+124945, b+16)
	a = m.M
	y = c
	z = 0
	goto a
aD:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cm == 2 {
		goto aM
	}
	O = cm
	goto N
aO:
	aV = 0
	if O < aV {
		y = c
		z = aV
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	cn = m.G1
	if O == 1 {
		goto aP
	}
	co = 27635
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cn + co
	eJ = m.G9
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, cn+53039, b+32)
	a = m.M
	y = c
	z = aV
	goto a
aP:
	co = 125320
	goto aQ
aL:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		goto X
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	if cw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	eM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(eM)+112))
	t = m.T0[aY].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if t == 0 {
		cU = 0
		goto W
	}
	R = m.T0[aY].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if R == 0 {
		cU = 1
		goto W
	}
	cx = 0
	eN = m.T0[aY].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	eO = Fn11684(m, eN)
	a = m.M
	if !(cx <= eO) {
		a3 = cx
		a4 = t
		a5 = R
		a6 = k
		goto T
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cy {
		e = R
		f = t
		goto f
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cz
	if cz != 0 {
		e = R
		f = t
		goto f
	}
	cA = R
	cB = t
	cC = k
	goto Q
aR:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cQ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cQ + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = f
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cR {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cR + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = e
	eR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if eR <= a0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a0 + 1
	eS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(eS+a0<<2))) = r
	q = ar
	g = e
	h = f
	goto r
R:
	cI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cI {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cI + 1
aV:
	cJ = 0
	cK = Fn11685(m, e, u)
	a = m.M
	if !(cJ <= cK) {
		cL = 0
		au = e
		H = f
		av = u
		aw = cL
		ax = cL
		ay = cJ
		goto u
	}
	cM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cM {
		goto Y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	if cN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Y:
	if cK == 0 {
		q = ar
		g = e
		h = f
		goto r
	}
	cO = 0
	r = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if r != 0 {
		goto aR
	}
	cP = cO
	goto aG
aU:
	eT = m.Env.PyList_Append(m, o, r)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cS {
		goto Z
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cT
	if cT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	a1 = 0
	if eT == a1 {
		q = ar
		g = e
		h = f
		goto r
	}
	au = e
	H = f
	av = r
	aw = a1
	ax = a1
	ay = cO
	goto u
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cU
	cX = m.G1
	if t != 0 {
		goto aW
	}
	cY = 27635
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cX + cY
	eV = m.G9
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, cX+53039, b+48)
	a = m.M
	y = a2
	z = t
	goto a
aW:
	cY = 125320
	goto aX
}
