//go:build !arm64 && !amd64

package p85

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p84"
	"unsafe"
)

func Fn316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	b = 0
a:
	return b
}
func Fn459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 41395
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 104795
	dl = m.G13
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, U+104387, b)
	a = m.M
d:
	da = m.G1
	Fn225(m, da+41357, 710, da+2828)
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
	Fn225(m, c1+41357, p, c1+2828)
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
	de = Fn351(m, l3, l1+l2<<2, b+56, al, b+52, l2, aj, dd+41395, al)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 41395
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 104795
	df = m.G13
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, S+104387, b+32)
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
	Fn225(m, c5+41357, aN, c5+2828)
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
	ez = m.G11
	c = ez
	goto a
ad:
	dp = m.G12
	if k == dp {
		goto L
	}
	dq = m.G11
	if k == dq {
		goto L
	}
	dr = m.G5
	if k != dr {
		goto ai
	}
L:
	ds = m.G12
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
	dC = m.G41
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
	dN = m.G11
	br = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < br {
		goto aA
	}
	dO = m.G11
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
	dP = m.G11
	if f == 0 {
		c = dP
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	dQ = m.G11
	if 1073741823 < bx {
		c = dQ
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	dR = m.G11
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
	dE = Fn242(m, v, r)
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
	dK = m.G19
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
	bS = m.G11
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < bT {
		c = bS
		goto a
	}
	bU = m.G11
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
	dY = m.G17
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, bM, dZ)
	a = m.M
	if d0 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bN = Fn244(m, au)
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
	d4 = m.G11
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
	Fn225(m, cY+41357, 723, cY+2828)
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
	eq = m.G17
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_GivenExceptionMatches(m, cI, er)
	a = m.M
	if es == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	cJ = Fn244(m, aA)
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
	eb = m.G41
	B = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = m.G26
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
	el = m.G11
	cr = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < cr {
		goto a5
	}
	em = m.G11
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
	en = m.G11
	if h == 0 {
		c = en
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	eo = m.G11
	if 1073741823 < cx {
		c = eo
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	ep = m.G11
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
	eg = m.G19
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
	eh = m.G19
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
	ei = m.G19
	j = base.B2i32(n == ei)
	goto b
aR:
	ew = m.Env.PyObject_GetAttr(m, A, cK)
	a = m.M
	F = ew
	goto aS
aT:
	ex = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ey = m.G22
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
	cR = Fn236(m, C, ag, af, cQ)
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
func Fn488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 52240
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 21106
	cF = m.G13
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, U+104387, b)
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
	Fn225(m, cA+52227, 950, cA+2828)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 52240
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 21106
	dJ = m.G13
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ao+104387, b+32)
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
	I = cR + 2828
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
	Fn225(m, dI+52227, J, K)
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
	cJ = Fn351(m, l3, aK, b+56, aw, b+72, l2, T, cI+52240, aw)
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
	cE = Fn351(m, l3, aK, b+56, at, b+72, l2, T, cD+52240, at)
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
	ce = dl + 2828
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
	E = cY + 2828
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
	W = cX + 2828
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
	c1 = Fn242(m, u, o)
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
	Fn225(m, da+52227, V, W)
	a = m.M
	Fn226(m, L, b+92, b+88, b+84)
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
	E = dd + 2828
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
	E = c6 + 2828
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
	c8 = m.G19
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
		E = dg + 2828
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
	K = dq + 2828
	goto c
aN:
	dp = m.Env.PyObject_GetAttr(m, c, bW)
	a = m.M
	p = dp
	goto aO
aP:
	dr = m.G1
	d = Fn387(m, v, p)
	a = m.M
	if d == 0 {
		ac = p
		ad = c
		ae = 0
		af = 959
		ag = dr + 2828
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
	ds = m.G12
	if d == ds {
		goto O
	}
	dt = m.G11
	if d == dt {
		goto O
	}
	du = m.G5
	if d != du {
		goto aQ
	}
O:
	dv = m.G12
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
	ce = dB + 2828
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
	I = dw + 2828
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
	K = dG + 2828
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
	j = Fn387(m, q, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	dH = m.G1
	if j == 0 {
		F = c
		G = q
		H = 960
		I = dH + 2828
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
func Fn846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 42969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 21106
	df = m.G13
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, al+104387, b)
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
	Fn702(m, da+42941, 264, da+1578)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 42969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 21106
	em = m.G13
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, aB+104387, b+32)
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
	dz = m.G12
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
	Fn702(m, cV+42941, ay, cV+1578)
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
	dj = Fn785(m, l3, a3, b+64, aJ, b+56, l2, ak, di+42969, aJ)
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
	de = Fn785(m, l3, a3, b+64, aG, b+56, l2, ak, dd+42969, aG)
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
	Fn702(m, bm+42941, 269, bm+1578)
	a = m.M
	w = 0
	goto k
af:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dA = m.G23
	if aO == dA {
		goto g
	}
	dB = m.G24
	if aO != dB {
		goto at
	}
	dC = m.G12
	if g == R {
		c = dC
		goto h
	}
	goto g
at:
	dD = m.G25
	if aO != dD {
		goto g
	}
	dE = m.G12
	if g == R {
		c = dE
		goto h
	}
	dF = m.G11
	dG = m.G12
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
	Fn702(m, cM+42941, cJ, cM+1578)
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
	dK = m.G17
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bs, dL)
	a = m.M
	if dM == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	bt = Fn709(m, aQ)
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
	dW = m.G22
	if dV == dW {
		goto aA
	}
	t = 0
	bH = b + 64 | 4
	x = h
	bI = -2147483646
aB:
	dX = m.G12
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
	Fn702(m, bS+42941, 270, bS+1578)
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
	eg = m.G22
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
	V = Fn701(m, U, cl, cm, cn)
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
	ei = m.G22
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
	Y = Fn701(m, B, am, an, cw)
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
	ec = m.G17
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, cf, ed)
	a = m.M
	if ee == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cg = Fn709(m, aU)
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
	ek = m.G12
	el = m.G11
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
func Fn1074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cS, b, aQ, cT, L, aR, af, aS, ag, aT, cU, cV, ah, aU, ai, aV int32
	var N, cW, cX, cY, cZ, c0, aW, aj, ak, aX, c1, aY, aZ, al, r, s int32
	var c2, c3, c4, c5, a0, am, c, a1, c6, c7, c8, a2, c9, a3, da, db int32
	var i, an, a4, dc, dd, a5, a6, a7, a8, de, df, ao, ap, a9, O, dg int32
	var dh, j, di, dj, h, dk, ba, dl, bb, dm, aq, ar, as, A, dn, d int32
	var at, do, bc, dp, bd, dq, dr, k, be, bf, au, bg, av, bh, bi, bj int32
	var bk, ds, aw, dt, B, bl, bm, du, dv, dw, bn, e, bo, dx, ax, dy int32
	var C, bp, bq, dz, dA, dB, br, f, dC, dD, ay, az, bs, bt, bu, bv int32
	var bw, t, D, bx, dE, dF, u, by, bz, bA, bB, aA, aB, E, bC, bD int32
	var bE, bF, F, dG, dH, bG, P, bH, bI, bJ, bK, bL, bM, bN, bO, dI int32
	var aC, dJ, Q, bP, bQ, dK, dL, dM, aD, bR, bS, dN, aE, dO, G, bT int32
	var bU, dP, dQ, dR, bV, g, dS, dT, aF, aG, bW, bX, bY, bZ, b0, H int32
	var v, b1, dU, dV, w, b2, b3, b4, b5, R, aH, S, x, b6, b7, b8 int32
	var b9, ca, I, cb, cc, dW, dX, T, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co, aI, aJ, aK, U, V, W, cp, cq, cr, cs, ct, aL int32
	var aM, aN, aO, aP, l, X, n, o, Y, p, q, Z, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, y, z, cH, cI, aa, cJ, cK int32
	var ab, cL, cM, J, ac, dY, dZ, d0, ad, cN, cO, ae, cP, cQ, cR, K int32
	var d1 int64
	_, _ = cY, d0
	cS = m.G0
	b = cS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aQ = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cT
	d1 = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d1
	if l3 == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto z
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto A
	case 2:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 35968
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 21106
	cW = m.G13
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, N+104387, b)
	a = m.M
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae == 0 {
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cP {
		goto i
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cQ
	if cQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
i:
	cR = m.G1
	Fn886(m, cR+35952, 886, cR+2447)
	a = m.M
	K = 0
d:
	m.G0 = b + 80
	return K
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ad == 0 {
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cN {
		goto c
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO
	if cO != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 35968
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 21106
	dY = m.G13
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, ac+104387, b+32)
	a = m.M
	goto b
ah:
	J = r + 2
	goto a
ai:
	J = r + 3
	goto a
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[31])))
	if c7 == a1 {
		goto B
	}
	c8 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[32])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if a3 == 0 {
		goto aj
	}
	da = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, a2)
	a = m.M
	i = da
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	an = 889
	if i == 0 {
		aq = an
		goto j
	}
	a4 = 0
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[33])))
	a5 = Fn1057(m, i, dd)
	a = m.M
	if a5 < a4 {
		ar = a4
		as = an
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8
	if a5 != 0 {
		goto B
	}
	de = m.G52
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	ao = 0
	Fn934(m, df, ao, ao, ao)
	a = m.M
	ar = a8
	as = an
C:
	A = 0
	l = A
	X = A
	n = A
	o = ar
	Y = as
	p = A
	q = A
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cu {
		goto l
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cv
	if cv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	if n == 0 {
		goto m
	}
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cw {
		goto m
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cx
	if cx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if o == 0 {
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		goto n
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cz
	if cz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if l == 0 {
		goto o
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cA {
		goto o
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cB
	if cB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if p == 0 {
		goto p
	}
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cC {
		goto p
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cD
	if cD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if q == 0 {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cE {
		goto q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cF
	if cF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	cG = m.G1
	Fn886(m, cG+35952, Y, cG+2447)
	a = m.M
	y = 0
	z = X
E:
	if z == 0 {
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cH {
		goto r
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cI
	if cI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa == 0 {
		goto s
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cJ {
		goto s
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cK
	if cK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		K = y
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cL {
		K = y
		goto d
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cM
	if cM != 0 {
		K = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	K = y
	goto d
F:
	aW = (2 - l2) & 3
	if aW == 0 {
		al = l2
		goto al
	}
	aj = l2
	ak = b + 56 + l2<<2
	aX = aW
am:
	c1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if c1 == 0 {
		J = aj
		goto a
	}
	aY = aj + 1
	aZ = aX + -1
	if aZ != 0 {
		aj = aY
		ak = ak + 4
		aX = aZ
		goto am
	}
	al = aY
al:
	if uint32(l2+1) < 3 {
		goto e
	}
	r = al
	s = b + 56 + al<<2
an:
	c2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if c2 == 0 {
		J = r
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if c3 != 0 {
		goto ao
	}
	J = r + 1
	goto a
ae:
	cZ = m.G1
	c0 = Fn978(m, l3, aR, b+64, b+56, l2, L, cZ+35968)
	a = m.M
	if c0 < 0 {
		goto b
	}
	goto F
z:
	if l2 != 2 {
		goto ag
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aU {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aU + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aV {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aV + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	goto e
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aT + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	cU = m.G1
	cV = Fn978(m, l3, aR, b+64, b+56, l2, L, cU+35968)
	a = m.M
	if cV < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto F
af:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aS {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aS + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto A
ao:
	c4 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if c4 == 0 {
		goto ah
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if c5 == 0 {
		goto ai
	}
	a0 = r + 4
	if a0 != 2 {
		r = a0
		s = s + 16
		goto an
	}
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	at = 891
	if d == 0 {
		U = at
		goto f
	}
	do = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[34])))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bd == 0 {
		goto at
	}
	dq = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, d, bc)
	a = m.M
	k = dq
au:
	if k == 0 {
		U = at
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	bg = Fn996(m, h, k)
	a = m.M
	if au <= bg {
		goto av
	}
	av = 0
	l = av
	X = h
	n = k
	o = av
	Y = at
	p = av
	q = au
	goto k
aw:
	dn = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	d = dn
	goto G
j:
	ar = 0
	as = aq
	goto C
B:
	ap = 890
	a9 = m.Env.PyObject_Size(m, am)
	a = m.M
	if a9 == -1 {
		aq = ap
		goto j
	}
	O = m.Env.PyLong_FromSsize_t(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	if O == 0 {
		aq = ap
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dh = m.G24
	if dg == dh {
		h = O
		goto ax
	}
	j = 0
	di = Fn1070(m, b+76)
	a = m.M
	if di < j {
		l = j
		X = j
		n = j
		o = j
		Y = ap
		p = j
		q = j
		goto k
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = dj
ax:
	dk = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[35])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bb == 0 {
		goto aw
	}
	dm = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	d = dm
	goto G
aj:
	db = m.Env.PyObject_GetAttr(m, c, a2)
	a = m.M
	i = db
	goto ak
t:
	l = aL
	X = h
	n = 0
	o = aM
	Y = aN
	p = aO
	q = aP
	goto k
I:
	aL = cq
	aM = cr
	aN = cs
	aO = ct
	aP = 0
	goto t
g:
	cp = 0
	cq = cp
	cr = V
	cs = W
	ct = cp
	goto I
J:
	V = 0
	W = 892
	goto g
K:
	V = e
	W = 892
	goto g
f:
	V = 0
	W = U
	goto g
at:
	dr = m.Env.PyObject_GetAttr(m, d, bc)
	a = m.M
	k = dr
	goto au
av:
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto L
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	if bg == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bj + 1
az:
	bk = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[36])))
	aw = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[37])))
	dt = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aw, dt)
	a = m.M
	if B == 0 {
		goto aA
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bl {
		e = B
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bl + 1
	e = B
M:
	bo = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[36])))
	ax = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[38])))
	dy = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dx, ax, dy)
	a = m.M
	if C == 0 {
		goto aB
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		f = C
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bp + 1
	f = C
N:
	dC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dD = m.G22
	if dC == dD {
		goto aC
	}
	bw = b + 68
	t = 0
	D = f
	bx = -2147483646
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dF
	u = Fn895(m, D, bw, bx)
	a = m.M
	if t == 0 {
		goto u
	}
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto u
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bA {
		goto O
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	aA = 892
	if u == 0 {
		V = e
		W = aA
		goto g
	}
	aB = 0
	E = Fn997(m, e, u, aB)
	a = m.M
	if E == aB {
		cq = u
		cr = e
		cs = aA
		ct = aB
		goto I
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bC {
		goto P
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	if bD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[40])))
	bG = 0
	P = m.Env.PyObject_VectorcallMethod(m, dH, b+64, int32(-2147483645), bG)
	a = m.M
	if F == bG {
		goto v
	}
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bH {
		goto v
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bI
	if bI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		goto R
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	if bK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	if P == 0 {
		U = aA
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		goto h
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bM
	if bM == 0 {
		cj = P
		goto S
	}
h:
	ck = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cl {
		y = ck
		z = h
		goto E
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = cl + 1
	y = cm
	z = h
	goto E
w:
	aL = aI
	aM = aJ
	aN = aK
	aO = 0
	aP = c
	goto t
T:
	co = 0
	aI = co
	aJ = co
	aK = cn
	goto w
x:
	cn = 894
	goto T
S:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	goto h
ay:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN + 1
aE:
	bO = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[36])))
	aC = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[37])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aC, dJ)
	a = m.M
	if Q == 0 {
		goto aF
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bP + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
aH:
	bS = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[36])))
	aE = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[38])))
	dO = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dN, aE, dO)
	a = m.M
	if G == 0 {
		goto aI
	}
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		g = G
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bT + 1
	g = G
U:
	dS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dT = m.G22
	if dS == dT {
		goto aJ
	}
	b0 = b + 68
	H = g
	v = 0
	b1 = -2147483646
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dV
	w = Fn895(m, H, b0, b1)
	a = m.M
	if v == 0 {
		goto y
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b2 {
		goto y
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b3
	if b3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	b4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b4 {
		goto V
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b5
	if b5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	R = 894
	if w == 0 {
		cn = R
		goto T
	}
	aH = 0
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	x = Fn997(m, S, w, aH)
	a = m.M
	if x == aH {
		aI = w
		aJ = aH
		aK = R
		goto w
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b6 {
		goto W
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b7
	if b7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
W:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b9 {
		goto X
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ca
	if ca != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	I = Fn997(m, x, am, 0)
	a = m.M
	if I != 0 {
		goto aL
	}
	aL = 0
	aM = b8
	aN = R
	aO = x
	aP = c
	goto t
aA:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aM
	}
	du = m.G17
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bm, dv)
	a = m.M
	if dw == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bn = Fn899(m, aw)
	a = m.M
	if bn == 0 {
		goto J
	}
	e = bn
	goto M
aB:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aN
	}
	dz = m.G17
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, bq, dA)
	a = m.M
	if dB == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	br = Fn899(m, ax)
	a = m.M
	if br == 0 {
		goto K
	}
	f = br
	goto N
aC:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bs {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bs + 1
aO:
	bt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bt {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bt + 1
aP:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto Y
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	bw = b + 64
	t = az
	D = ay
	bx = 3
	goto aD
aF:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto Z
	}
	dK = m.G17
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bQ, dL)
	a = m.M
	if dM != 0 {
		goto aQ
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	aI = aD
	aJ = aD
	aK = 894
	goto w
Z:
	bR = Fn899(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bR
	if bR == 0 {
		goto x
	}
	goto aH
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aI:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto aR
	}
	dP = m.G17
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bU, dQ)
	a = m.M
	if dR == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bV = Fn899(m, aE)
	a = m.M
	if bV == 0 {
		goto x
	}
	g = bV
	goto U
aJ:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bW {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bW + 1
aS:
	bX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bX {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bX + 1
aT:
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto aa
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	b0 = b + 64
	H = aF
	v = aG
	b1 = 3
	goto aK
aL:
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cb {
		goto ab
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cc
	if cc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	T = m.Env.PyObject_VectorcallMethod(m, dX, b+64, int32(-2147483646), int32(0))
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto ac
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	cf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cf {
		goto ad
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cg
	if cg != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	if T == 0 {
		U = R
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ch {
		goto h
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ci
	if ci != 0 {
		goto h
	}
	cj = T
	goto S
}
func Fn1765(m *base.Module) int32 {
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
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aL
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	S = Fn1783(m, b+124, b+128, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52]))) = S
	if S == 0 {
		goto a
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	L = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[49])))
	aU = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[54])))
	aV = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[55])))
	U = Fn1783(m, b+120, b+128, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[56]))) = U
	if U == T {
		goto a
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = V
	N = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[49])))
	aY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[58])))
	aZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[59])))
	W = Fn1783(m, b+116, b+128, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[60]))) = W
	if W == V {
		goto a
	}
	G = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[49])))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[63])))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[64])))
	X = Fn1783(m, b+112, b+128, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[65]))) = X
	if X == 0 {
		goto a
	}
	t = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[49])))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[70])))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[71])))
	Y = Fn1783(m, b+108, b+128, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[72]))) = Y
	if Y == 0 {
		goto a
	}
	k = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78])))
	Z = Fn1783(m, b+104, b+128, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[79]))) = Z
	if Z == 0 {
		goto a
	}
	A = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bk
	ew = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = ew
	bl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[49])))
	bn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[82])))
	bo = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	aa = Fn1783(m, b+100, b+128, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[84]))) = aa
	if aa == 0 {
		goto a
	}
	u = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49])))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[87])))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[88])))
	ab = Fn1783(m, b+96, b+128, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[89]))) = ab
	if ab == 0 {
		goto a
	}
	B = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[49])))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[91])))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[92])))
	ac = Fn1783(m, b+92, b+128, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[93]))) = ac
	if ac == 0 {
		goto a
	}
	f = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bM
	ad = Fn1783(m, b+88, b+128, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102]))) = ad
	if ad == 0 {
		goto a
	}
	v = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[49])))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[105])))
	bT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[106])))
	ae = Fn1783(m, b+84, b+128, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[107]))) = ae
	if ae == 0 {
		goto a
	}
	H = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[49])))
	bX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[110])))
	bY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[111])))
	af = Fn1783(m, b+80, b+128, bW, bX, bY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[112]))) = af
	if af == 0 {
		goto a
	}
	C = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[49])))
	b3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[115])))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[116])))
	ag = Fn1783(m, b+76, b+128, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[117]))) = ag
	if ag == 0 {
		goto a
	}
	l = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b5
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[49])))
	ca = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[120])))
	cb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[121])))
	ai = Fn1783(m, b+72, b+128, b9, ca, cb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[122]))) = ai
	if ai == 0 {
		goto a
	}
	n = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ce
	ex = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = ex
	cf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[49])))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	aj = Fn1783(m, b+68, b+128, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126]))) = aj
	if aj == 0 {
		goto a
	}
	w = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[49])))
	co = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[128])))
	cp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[129])))
	ak = Fn1783(m, b+64, b+128, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[130]))) = ak
	if ak == 0 {
		goto a
	}
	d = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	ey = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ey
	cs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cs
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = al
	ct = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cz
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cD
	am = Fn1783(m, b+60, b+128, cC, cB, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143]))) = am
	if am == 0 {
		goto a
	}
	o = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[49])))
	cK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148])))
	cL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
	an = Fn1783(m, b+56, b+128, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150]))) = an
	if an == 0 {
		goto a
	}
	p = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	cS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[154])))
	cT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	ao = Fn1783(m, b+52, b+128, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156]))) = ao
	if ao == 0 {
		goto a
	}
	e = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cY
	ez = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = ez
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c4
	ap = Fn1783(m, b+48, b+128, c3, c2, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163]))) = ap
	if ap == 0 {
		goto a
	}
	i = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = da
	db = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	dc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171])))
	aq = Fn1783(m, b+44, b+128, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[172]))) = aq
	if aq == 0 {
		goto a
	}
	g = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = de
	df = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = do
	ar = Fn1783(m, b+40, b+128, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180]))) = ar
	if ar == 0 {
		goto a
	}
	q = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[49])))
	dv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[182])))
	dw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[183])))
	as = Fn1783(m, b+36, b+128, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[184]))) = as
	if as == 0 {
		goto a
	}
	r = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49])))
	dD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[186])))
	dE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[187])))
	at = Fn1783(m, b+32, b+128, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[188]))) = at
	if at == 0 {
		goto a
	}
	F = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[49])))
	dJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[190])))
	dK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[191])))
	au = Fn1783(m, b+28, b+128, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[192]))) = au
	if au == 0 {
		goto a
	}
	x = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[49])))
	dQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[195])))
	dR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[196])))
	av = Fn1783(m, b+24, b+128, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[197]))) = av
	if av == 0 {
		goto a
	}
	I = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[49])))
	dV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[199])))
	dW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[200])))
	aw = Fn1783(m, b+20, b+128, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[201]))) = aw
	if aw == 0 {
		goto a
	}
	y = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[49])))
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[203])))
	d3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[204])))
	ax = Fn1783(m, b+16, b+128, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[205]))) = ax
	if ax == 0 {
		goto a
	}
	s = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[49])))
	ea = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[210])))
	eb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[211])))
	ay = Fn1783(m, b+12, b+128, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[212]))) = ay
	if ay == 0 {
		goto a
	}
	j = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	ej = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[219])))
	ek = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[220])))
	az = Fn1783(m, b+8, b+128, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[221]))) = az
	if az == 0 {
		goto a
	}
	z = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = el
	em = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = em
	aA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	en = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[49])))
	ep = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[224])))
	eq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[225])))
	aB = Fn1783(m, b+4, b+128, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[226]))) = aB
	if aB == 0 {
		goto a
	}
	J = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = er
	es = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b))) = es
	et = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[49])))
	eu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[228])))
	ev = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[229])))
	aC = Fn1783(m, b, b+128, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[230]))) = aC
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
func Fn3404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, cu, b, aD, N, aE, ae, aF, af, aG, ag, aH, ah, cv, cw, ai int32
	var aI, aj, aJ, ak, aK, O, cx, cy, cz, al, cA, cB, aL, aM, am, an int32
	var cC, ao, ap, w, x, cD, cE, cF, cG, aN, i, p, aO, aP, cH, cI int32
	var cJ, d, aQ, aR, cK, cL, cM, cN, aS, aT, aU, aV, cO, aq, cP, B int32
	var aW, aX, cQ, cR, cS, aY, o, aZ, P, a0, a1, cT, ar, cU, C, a2 int32
	var a3, cV, cW, cX, a4, as, a5, l, cY, a6, cZ, a7, c0, c1, f, at int32
	var a8, a9, au, c2, ba, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var Q, bb, g, de, bc, df, bd, dg, dh, n, R, di, be, dj, bf, dk int32
	var dl, e, bg, bh, av, dm, bi, bj, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, S, dy, T, aw, bk, j, ax, dz, dA, dB, bl, dC, dD int32
	var bm, bn, bo, bp, bq, y, br, bs, bt, bu, dE, dF, ay, az, bv, bw int32
	var bx, by, bz, bA, k, z, bB, dG, q, bC, U, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, r, dH, dI, dJ, bN, bO, bP, V, aA, dK, dL int32
	var dM, bQ, bR, dN, dO, h, bS, bT, bU, bV, dP, dQ, bW, bX, aB, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, A, D, E, F, b6, b7, G, H, I int32
	var J, b8, b9, s, t, u, ca, cb, cc, cd, c, ce, W, cf, cg, v int32
	var X, ch, ci, Y, cj, ck, Z, cl, cm, K, aa, dR, dS, dT, ab, cn int32
	var co, ac, cp, cq, ad, cr, cs, ct, L int32
	var dU, dV int64
	_, _ = cz, dT
	aC = 0
	cu = m.G0
	b = cu - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aD = m.G1
	dU = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dV
	if l3 == aC {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto d
	}
	if N == 0 {
		goto t
	}
	aE = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 83996
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 21106
	cx = m.G13
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, O+104387, b)
	a = m.M
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto h
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
h:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cr {
		goto i
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cs
	if cs != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	ct = m.G1
	Fn3304(m, ct+83937, 62, ct+2006)
	a = m.M
	L = 0
f:
	m.G0 = b + 112
	return L
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab == 0 {
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cn {
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = co
	if co != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 83996
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 21106
	dR = m.G13
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, aa+104387, b+32)
	a = m.M
	goto d
X:
	K = x + 2
	goto c
Y:
	K = x + 3
	goto c
Z:
	K = l2 + an
	goto c
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aO + 1
aa:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	d = m.Env.PyObject_VectorcallMethod(m, cJ, b+80, int32(-2147483645), int32(0))
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if d == 0 {
		goto ab
	}
	cK = m.G12
	if d == cK {
		goto x
	}
	cL = m.G11
	if d == cL {
		goto x
	}
	cM = m.G5
	if d != cM {
		goto ac
	}
x:
	cN = m.G12
	aU = base.B2i32(d == cN)
ad:
	if aU == 0 {
		goto b
	}
	if aP == d {
		goto b
	}
	aV = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[234])))
	aq = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[235])))
	cP = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cO, aq, cP)
	a = m.M
	if B == 0 {
		goto ae
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		o = B
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aW + 1
	o = B
y:
	aZ = m.Env.PyObject_IsInstance(m, d, o)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if aZ == -1 {
		goto af
	}
	if 1073741823 < P {
		goto z
	}
	a0 = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if aZ == 0 {
		goto b
	}
	a1 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[234])))
	ar = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[236])))
	cU = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cT, ar, cU)
	a = m.M
	if C == 0 {
		goto ag
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		l = C
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a2 + 1
	l = C
A:
	cY = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[237])))
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if a7 == 0 {
		goto ah
	}
	c0 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, l, a6)
	a = m.M
	f = c0
ai:
	at = 0
	if f != 0 {
		goto aj
	}
	b4 = l
	b5 = 65
ak:
	A = b4
	D = 0
	E = b5
	F = at
j:
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b6 {
		goto B
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b7
	if b7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	if f == 0 {
		s = D
		t = E
		u = F
		goto k
	}
	G = D
	H = E
	I = f
	J = F
C:
	b8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b8 {
		s = G
		t = H
		u = J
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b9
	if b9 != 0 {
		s = G
		t = H
		u = J
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	s = G
	t = H
	u = J
k:
	if s == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	if u == 0 {
		c = t
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		c = t
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = t
a:
	ce = m.G1
	Fn3304(m, ce+83937, c, ce+2006)
	a = m.M
	W = 0
al:
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		v = W
		goto m
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cg
	if cg != 0 {
		v = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = W
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto n
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cj {
		goto o
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ck
	if ck != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		L = v
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		L = v
		goto f
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cm
	if cm != 0 {
		L = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	L = v
	goto f
D:
	aL = 3
	aM = l2 & aL
	if aM == aL {
		ap = l2
		goto am
	}
	am = b + 56 + l2<<2
	an = 0
an:
	cC = *(*int32)(unsafe.Add(a, uint32(am)))
	if cC == 0 {
		goto Z
	}
	ao = an + 1
	if aM^ao != 3 {
		am = am + 4
		an = ao
		goto an
	}
	ap = l2 + ao
am:
	if uint32(l2) < 3 {
		goto g
	}
	w = b + 56 + ap<<2
	x = ap
ao:
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if cD == 0 {
		K = x
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cE != 0 {
		goto ap
	}
	K = x + 1
	goto c
U:
	al = 0
	cA = m.G1
	cB = Fn3405(m, l3, aE, b+80, al, b+56, l2, N, cA+83996, al)
	a = m.M
	if cB < al {
		goto d
	}
	goto D
t:
	if l2 != 3 {
		goto W
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aI {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aI + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aJ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aJ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	goto g
u:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = 0
	cv = m.G1
	cw = Fn3405(m, l3, aE, b+80, ah, b+56, l2, N, cv+83996, ah)
	a = m.M
	if cw < ah {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto D
v:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aG {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto u
V:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	goto v
ap:
	cF = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cF == 0 {
		goto X
	}
	cG = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cG == 0 {
		goto Y
	}
	aN = x + 4
	if aN != 3 {
		w = w + 16
		x = aN
		goto ao
	}
	goto g
ab:
	aT = m.G1
	Fn3304(m, aT+83937, 63, aT+2006)
	a = m.M
	v = 0
	goto m
ac:
	aS = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aS {
		aU = aS
		goto ad
	}
	c = 64
	goto a
aw:
	b1 = 0
	if k == b1 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b2 {
		goto p
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b3
	if b3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	G = b1
	H = 65
	I = z
	J = y
	goto C
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto ax
	}
	dH = m.G1
	dI = m.G6
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	m.Env.PyErr_SetString(m, dJ, dH+40175)
	a = m.M
	c = 70
	goto a
ae:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto E
	}
	cQ = m.G17
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, aX, cR)
	a = m.M
	if cS != 0 {
		goto ay
	}
	c = 64
	goto a
E:
	aY = Fn3307(m, aq)
	a = m.M
	if aY != 0 {
		o = aY
		goto y
	}
	c = 64
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
af:
	as = 64
	if 1073741823 < P {
		c = as
		goto a
	}
	a5 = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a5
	if a5 != 0 {
		c = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = as
	goto a
ag:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto F
	}
	cV = m.G17
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, a3, cW)
	a = m.M
	if cX != 0 {
		goto az
	}
	c = 65
	goto a
F:
	a4 = Fn3307(m, ar)
	a = m.M
	if a4 != 0 {
		l = a4
		goto A
	}
	c = 65
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ah:
	c1 = m.Env.PyObject_GetAttr(m, l, a6)
	a = m.M
	f = c1
	goto ai
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	au = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c2 = m.G25
	if au != c2 {
		goto aA
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		g = i
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ba + 1
	g = i
H:
	de = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[238])))
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bd == 0 {
		goto aB
	}
	dg = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, d, bc)
	a = m.M
	n = dg
aC:
	R = 66
	if n == 0 {
		b4 = g
		b5 = R
		goto ak
	}
	di = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[239])))
	dj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bf == 0 {
		goto aD
	}
	dk = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, n, be)
	a = m.M
	e = dk
aE:
	if e == 0 {
		A = g
		D = n
		E = R
		F = at
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dm = m.G25
	if av != dm {
		goto aF
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if bi <= 1073741823 {
		goto aG
	}
	j = e
q:
	ax = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	bl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	dC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bn = 25
	bo = 31
	bp = 2
	bq = 7
	y = Fn3406(m, b+80, 5, dC+dD+46, bm<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bm)>>(uint(bp)%32))&bq|(bl<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bl)>>(uint(bp)%32))&bq))
	a = m.M
	if y == 0 {
		A = g
		D = j
		E = R
		F = at
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	dE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dF = m.G22
	if dE == dF {
		goto aH
	}
	bz = b + 72
	bA = -2147483647
	k = 0
	z = f
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bB = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dG
	q = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[244])))
	if q == 0 {
		goto aw
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bC + 1
aJ:
	U = m.Env.PyObject_Vectorcall(m, z, bz, bA, q)
	a = m.M
	if k == 0 {
		goto r
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bD {
		goto r
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bE
	if bE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	if U != 0 {
		goto aK
	}
	c = 65
	goto a
aA:
	c3 = m.G24
	if au != c3 {
		goto aL
	}
	c4 = m.G24
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+44))
	c6 = m.T0[c5].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	Q = c6
O:
	if Q != 0 {
		g = Q
		goto H
	}
	bb = 0
	G = bb
	H = 66
	I = f
	J = bb
	goto C
aL:
	c7 = m.G23
	if au == c7 {
		c8 = m.G23
		c9 = *(*int32)(unsafe.Add(a, uint32(c8)+44))
		da = m.T0[c9].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		Q = da
		goto O
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[245])))
	dd = m.Env.PyObject_Format(m, i, dc)
	a = m.M
	Q = dd
	goto O
aB:
	dh = m.Env.PyObject_GetAttr(m, d, bc)
	a = m.M
	n = dh
	goto aC
aD:
	dl = m.Env.PyObject_GetAttr(m, n, be)
	a = m.M
	e = dl
	goto aE
P:
	if 1073741823 < aw {
		j = T
		goto q
	}
	bk = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		j = T
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = T
	goto q
aF:
	dn = m.G24
	if av != dn {
		goto aM
	}
	do = m.G24
	dp = *(*int32)(unsafe.Add(a, uint32(do)+44))
	dq = m.T0[dp].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	S = dq
Q:
	if S != 0 {
		goto aN
	}
	A = g
	D = 0
	E = R
	F = e
	goto j
aG:
	bj = bi + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	T = e
	aw = bj
	goto P
aM:
	dr = m.G23
	if av == dr {
		ds = m.G23
		dt = *(*int32)(unsafe.Add(a, uint32(ds)+44))
		du = m.T0[dt].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		S = du
		goto Q
	}
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[245])))
	dx = m.Env.PyObject_Format(m, e, dw)
	a = m.M
	S = dx
	goto Q
aN:
	dy = *(*int32)(unsafe.Add(a, uint32(e)))
	T = S
	aw = dy
	goto P
aH:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bv + 1
aO:
	bw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bw {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bw + 1
aP:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto R
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	bz = b + 68
	bA = 2
	k = az
	z = ay
	goto aI
aK:
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		goto b
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bM
	if bM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto b
ax:
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bN {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bN + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	bO = b + 72
	bP = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[246])))
	aA = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[247])))
	if aA != dK {
		goto aR
	}
	bQ = 24
aS:
	bR = *(*int32)(unsafe.Add(a, uint32(V+bQ)))
	if bR == 0 {
		goto S
	}
	dN = m.T0[bR].(func(*base.Module, int32, int32, int32, int32) int32)(m, V, bO, -2147483646, 0)
	a = m.M
	h = dN
aT:
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bS {
		goto T
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bT
	if bT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	bU = 70
	if h == 0 {
		c = bU
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bV + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bW = m.Env.PyObject_VectorcallMethod(m, dQ, b+68, int32(-2147483645), int32(0))
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		goto s
	}
	aB = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		bZ = aB
		goto aV
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		goto s
	}
	bZ = bY
aV:
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b0
	if b0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if bW == 0 {
		c = bU
		goto a
	}
	W = bW
	goto al
S:
	dO = m.Env.PyObject_VectorcallDict(m, V, bO, int32(-2147483646), int32(0))
	a = m.M
	h = dO
	goto aT
aR:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+85)))
	if dL&8 == 0 {
		goto S
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	bQ = dM
	goto aS
}
func Fn4079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cI, b, aW, cJ, Y, aX, ax, aY, ay, aZ, cK, cL, az, a0, aA, a1 int32
	var Z, cM, cN, cO, cP, cQ, a2, aB, aC, a3, cR, a4, a5, aD, B, C int32
	var cS, cT, cU, cV, a6, cW, aa, ab, a7, a8, a9, aE, i, ba, cX, aF int32
	var cY, K, bb, bc, cZ, c0, c1, bd, j, be, bf, c2, c3, D, aG, c4 int32
	var bg, c5, bh, c6, c7, E, bi, c8, c9, aH, aI, bj, bk, bl, bm, bn int32
	var L, F, bo, aJ, bp, bq, br, bs, bt, bu, bv, bw, da, db, aK, bx int32
	var dc, dd, ac, de, by, df, bz, dg, c, aL, dh, bA, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, ad, k, dt, bB, du, bC, dv, dw, f int32
	var aM, dx, bD, bE, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, ae int32
	var bF, bG, dJ, aN, af, bH, d, dK, dL, o, g, bI, aO, dM, bJ, bK int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, ag, dY, ah, aP, bL int32
	var e, bM, dZ, aQ, d0, N, bN, bO, d1, d2, d3, bP, l, bQ, d4, aR int32
	var d5, O, bR, bS, d6, d7, d8, bT, p, aS, G, bU, bV, h, bW, bX int32
	var bY, bZ, aT, d9, b0, b1, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, ai, b2, el, aU, aj, b3, n, b4, em, en, b5, eo, ep, eq, er int32
	var P, b6, ak, al, am, b7, b8, an, aV, q, r, s, t, ao, ap, H int32
	var aq, ar, b9, ca, cb, cc, cd, Q, R, S, T, U, V, ce, cf, u int32
	var v, w, x, y, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, I, J, cu, z, A, cv, cw, cx, cy, as, cz, cA, at, cB int32
	var cC, W, au, es, et, eu, av, cD, cE, aw, cF, cG, cH, X int32
	var ev int64
	_, _ = cO, eu
	cI = m.G0
	b = cI - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aW = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cJ
	ev = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ev
	if l3 == 0 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto d
	}
	if Y == 0 {
		goto w
	}
	aX = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto x
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 45568
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 21106
	cM = m.G13
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, Z+104387, b)
	a = m.M
e:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw == 0 {
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cF {
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cG
	if cG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
i:
	cH = m.G1
	Fn4018(m, cH+45538, 57, cH+1372)
	a = m.M
	X = 0
f:
	m.G0 = b + 96
	return X
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if av == 0 {
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cD {
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cE
	if cE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 45568
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 21106
	es = m.G13
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, au+104387, b+32)
	a = m.M
	goto d
ad:
	W = B + 2
	goto b
ae:
	W = B + 3
	goto b
g:
	cW = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cW == ab {
		goto af
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if a7 < 1073741824 {
		a9 = a7
		aE = ab
		goto y
	}
	i = ab
z:
	ba = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[251])))
	aF = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[252])))
	cY = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, cX, aF, cY)
	a = m.M
	if K == 0 {
		goto ag
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		j = K
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bb + 1
	j = K
A:
	be = 62
	bf = 0
	c2 = m.G5
	c3 = m.G25
	D = m.Env.PyNumber_Or(m, c3, c2)
	a = m.M
	if D != 0 {
		goto ah
	}
	aG = 0
	Q = bf
	R = aG
	S = j
	T = aG
	U = be
	V = aG
B:
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		u = Q
		v = R
		w = T
		x = U
		y = V
		goto j
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		u = Q
		v = R
		w = T
		x = U
		y = V
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	u = Q
	v = R
	w = T
	x = U
	y = V
j:
	if v == 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cg {
		goto k
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ch
	if ch != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ci {
		goto l
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cj
	if cj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if w == 0 {
		I = u
		J = x
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ck {
		I = u
		J = x
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	if cl != 0 {
		I = u
		J = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	I = u
	J = x
c:
	cu = m.G1
	Fn4018(m, cu+45538, J, cu+1372)
	a = m.M
	z = I
	A = 0
m:
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cv {
		goto C
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	if cw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if z == 0 {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cx {
		goto n
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cy
	if cy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if as == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cz {
		goto o
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cA
	if cA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
o:
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if at == 0 {
		X = A
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cB {
		X = A
		goto f
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cC
	if cC != 0 {
		X = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	X = A
	goto f
D:
	a2 = (2 - l2) & 3
	if a2 == 0 {
		aD = l2
		goto ai
	}
	aB = l2
	aC = b + 56 + l2<<2
	a3 = a2
aj:
	cR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if cR == 0 {
		W = aB
		goto b
	}
	a4 = aB + 1
	a5 = a3 + -1
	if a5 != 0 {
		aB = a4
		aC = aC + 4
		a3 = a5
		goto aj
	}
	aD = a4
ai:
	if uint32(l2+1) < 3 {
		goto g
	}
	B = aD
	C = b + 56 + aD<<2
ak:
	cS = *(*int32)(unsafe.Add(a, uint32(C)))
	if cS == 0 {
		W = B
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if cT != 0 {
		goto al
	}
	W = B + 1
	goto b
aa:
	cP = m.G1
	cQ = Fn4064(m, l3, aX, b+64, b+56, l2, Y, cP+45568)
	a = m.M
	if cQ < 0 {
		goto d
	}
	goto D
w:
	if l2 != 2 {
		goto ac
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a0 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a1 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a1 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	goto g
x:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aZ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aZ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	cK = m.G1
	cL = Fn4064(m, l3, aX, b+64, b+56, l2, Y, cK+45568)
	a = m.M
	if cL < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto D
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aY {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aY + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	goto x
al:
	cU = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if cU == 0 {
		goto ad
	}
	cV = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if cV == 0 {
		goto ae
	}
	a6 = B + 4
	if a6 != 2 {
		B = a6
		C = C + 16
		goto ak
	}
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(aE))) = a9 + 1
	i = aE
	goto z
af:
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a8 {
		i = aa
		goto z
	}
	a9 = a8
	aE = aa
	goto y
p:
	I = 0
	J = 62
	goto c
ag:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aq
	}
	cZ = m.G17
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, bc, c0)
	a = m.M
	if c1 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	bd = Fn4020(m, aF)
	a = m.M
	if bd == 0 {
		goto p
	}
	j = bd
	goto A
ar:
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto E
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto F
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto G
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cr
	if cr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	cs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cs {
		z = c
		A = an
		goto m
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ct
	if ct != 0 {
		z = c
		A = an
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	z = c
	A = an
	goto m
ah:
	c4 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[253])))
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bh == 0 {
		goto as
	}
	c6 = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, i, bg)
	a = m.M
	E = c6
at:
	if E != 0 {
		goto au
	}
	bi = 0
	Q = bf
	R = D
	S = j
	T = bi
	U = be
	V = bi
	goto B
as:
	c7 = m.Env.PyObject_GetAttr(m, i, bg)
	a = m.M
	E = c7
	goto at
au:
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c9 = m.G22
	if c8 == c9 {
		goto av
	}
	bn = b + 68
	L = j
	F = 0
	bo = -2147483646
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	aJ = Fn4015(m, L, bn, bo)
	a = m.M
	if F == 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	if aJ == 0 {
		goto p
	}
	da = m.G5
	if aJ != da {
		c = aJ
		goto r
	}
	db = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[254])))
	bx = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bx {
		ac = aK
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bx + 1
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[254])))
	ac = dd
ax:
	de = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < by {
		c = ac
		goto r
	}
	df = m.G5
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = bz
	if bz != 0 {
		c = ac
		goto r
	}
	dg = m.G5
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	c = ac
r:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = m.G25
	if aL != dh {
		goto ay
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		k = c
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
	k = c
K:
	dt = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[255])))
	du = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bC == 0 {
		goto az
	}
	dv = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, i, bB)
	a = m.M
	f = dv
aA:
	if f != 0 {
		goto aB
	}
	bF = 0
aC:
	bG = 0
	q = 0
	r = bF
	s = bG
	t = bG
a:
	ao = q
	ap = r
	H = 0
	aq = s
	ar = t
L:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b9 {
		goto M
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ca
	if ca != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	if H == 0 {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cb {
		goto s
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cc
	if cc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	cd = 66
	if ap == 0 {
		u = c
		v = ao
		w = aq
		x = cd
		y = ar
		goto j
	}
	Q = c
	R = ao
	S = ap
	T = aq
	U = cd
	V = ar
	goto B
av:
	aH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bj {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bj + 1
aD:
	bk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bk {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bk + 1
aE:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	bn = b + 64
	L = aH
	F = aI
	bo = 3
	goto aw
ay:
	di = m.G24
	if aL != di {
		goto aF
	}
	dj = m.G24
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+44))
	dl = m.T0[dk].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ad = dl
O:
	if ad != 0 {
		k = ad
		goto K
	}
	I = c
	J = 66
	goto c
aF:
	dm = m.G23
	if aL == dm {
		dn = m.G23
		do = *(*int32)(unsafe.Add(a, uint32(dn)+44))
		dp = m.T0[do].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ad = dp
		goto O
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[256])))
	ds = m.Env.PyObject_Format(m, c, dr)
	a = m.M
	ad = ds
	goto O
az:
	dw = m.Env.PyObject_GetAttr(m, i, bB)
	a = m.M
	f = dw
	goto aA
h:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	g = Fn4015(m, dL, b+68, -2147483647)
	a = m.M
	if g != 0 {
		goto aG
	}
	bI = 0
	q = bI
	r = bI
	s = o
	t = d
	goto a
P:
	if 1073741823 < aN {
		d = af
		goto h
	}
	bH = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		d = af
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = af
	goto h
aH:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = dJ
	af = ae
	goto P
aB:
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dx = m.G25
	if aM != dx {
		goto aI
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if bD <= 1073741823 {
		goto aJ
	}
	d = f
	goto h
aI:
	dy = m.G24
	if aM != dy {
		goto aK
	}
	dz = m.G24
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+44))
	dB = m.T0[dA].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ae = dB
Q:
	if ae != 0 {
		goto aH
	}
	bF = f
	goto aC
aJ:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	aN = bE
	af = f
	goto P
aK:
	dC = m.G23
	if aM == dC {
		dD = m.G23
		dE = *(*int32)(unsafe.Add(a, uint32(dD)+44))
		dF = m.T0[dE].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ae = dF
		goto Q
	}
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[256])))
	dI = m.Env.PyObject_Format(m, f, dH)
	a = m.M
	ae = dI
	goto Q
aG:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dM = m.G25
	if aO != dM {
		goto aL
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if bJ <= 1073741823 {
		goto aM
	}
	e = g
t:
	bM = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[251])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[258])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aQ, d0)
	a = m.M
	if N == 0 {
		goto aN
	}
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bN {
		l = N
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bN + 1
	l = N
R:
	bQ = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[251])))
	aR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[259])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aR, d5)
	a = m.M
	if O == 0 {
		goto aO
	}
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bR {
		p = O
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bR + 1
	p = O
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	G = Fn4015(m, p, b+68, -2147483647)
	a = m.M
	if G == aS {
		ao = e
		ap = l
		H = p
		aq = aS
		ar = d
		goto L
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		goto T
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	if bV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	h = Fn4015(m, l, b+68, -2147483647)
	a = m.M
	if h != 0 {
		goto aP
	}
	q = e
	r = l
	s = G
	t = d
	goto a
U:
	if 1073741823 < aP {
		e = ah
		goto t
	}
	bL = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		e = ah
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = ah
	goto t
aL:
	dN = m.G24
	if aO != dN {
		goto aQ
	}
	dO = m.G24
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+44))
	dQ = m.T0[dP].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ag = dQ
V:
	if ag != 0 {
		goto aR
	}
	q = 0
	r = g
	s = o
	t = d
	goto a
aM:
	bK = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	ah = g
	aP = bK
	goto U
aQ:
	dR = m.G23
	if aO == dR {
		dS = m.G23
		dT = *(*int32)(unsafe.Add(a, uint32(dS)+44))
		dU = m.T0[dT].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ag = dU
		goto V
	}
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[256])))
	dX = m.Env.PyObject_Format(m, g, dW)
	a = m.M
	ag = dX
	goto V
aR:
	dY = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = ag
	aP = dY
	goto U
u:
	q = e
	r = 0
	s = aV
	t = d
	goto a
aN:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aS
	}
	d1 = m.G17
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bO, d2)
	a = m.M
	if d3 == 0 {
		aV = o
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bP = Fn4020(m, aQ)
	a = m.M
	if bP == 0 {
		aV = o
		goto u
	}
	l = bP
	goto R
aO:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto aT
	}
	d6 = m.G17
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, bS, d7)
	a = m.M
	if d8 == 0 {
		q = e
		r = l
		s = o
		t = d
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bT = Fn4020(m, aR)
	a = m.M
	if bT == 0 {
		q = e
		r = l
		s = o
		t = d
		goto a
	}
	p = bT
	goto S
aP:
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		goto W
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bX
	if bX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	bY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bY {
		goto X
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bZ
	if bZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
X:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d9 = m.G25
	if aT != d9 {
		goto aU
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b0 <= 1073741823 {
		goto aV
	}
	n = h
v:
	b4 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = em
	en = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	eo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	er = *(*int32)(unsafe.Add(a, uint32(n)+8))
	P = 2
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = 25
	al = 31
	am = 7
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	an = Fn4066(m, b+64, 6, eo+ep+eq+er+P, b6<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(b6)>>(uint(P)%32))&am|(b5<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(b5)>>(uint(P)%32))&am)|(b7<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(b7)>>(uint(P)%32))&am)|(b8<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(b8)>>(uint(P)%32))&am))
	a = m.M
	if an != 0 {
		goto ar
	}
	aV = n
	goto u
Y:
	if 1073741823 < aU {
		n = aj
		goto v
	}
	b3 = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b3
	if b3 != 0 {
		n = aj
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = aj
	goto v
aU:
	ea = m.G24
	if aT != ea {
		goto aW
	}
	eb = m.G24
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+44))
	ed = m.T0[ec].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ai = ed
Z:
	if ai != 0 {
		goto aX
	}
	b2 = 0
	ao = e
	ap = b2
	H = h
	aq = b2
	ar = d
	goto L
aV:
	b1 = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	aU = b1
	aj = h
	goto Y
aW:
	ee = m.G23
	if aT == ee {
		ef = m.G23
		eg = *(*int32)(unsafe.Add(a, uint32(ef)+44))
		eh = m.T0[eg].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		ai = eh
		goto Z
	}
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[256])))
	ek = m.Env.PyObject_Format(m, h, ej)
	a = m.M
	ai = ek
	goto Z
aX:
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = el
	aj = ai
	goto Y
}
func Fn5285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dK = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[262])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 71633
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z + 104795
	cB = m.G13
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, Z+104387, c)
	a = m.M
b:
	cq = m.G1
	Fn5078(m, cq+71557, 1760, cq+1639)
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
	Fn5078(m, cn+71557, U, cn+1639)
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
	aw = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[263])))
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
	cu = Fn5203(m, l3, l1+l2<<2, c+64, ai, c+60, l2, ag, ct+71633, ai)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X + 71633
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = X + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X + 104795
	cv = m.G13
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, X+104387, c+32)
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
	aA = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[264])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[265])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[266])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[267])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[268])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[269])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[270])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[271])))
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
	aQ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[272])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[272])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[273])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[274])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[274])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[275])))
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
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[273])))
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
	dI = m.G22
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
	O = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[276])))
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
func Fn5459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ef = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[277])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af + 58639
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af + 104795
	c1 = m.G13
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, af+104387, b+64)
	a = m.M
b:
	cR = m.G1
	Fn5325(m, cR+58514, 503, cR+878)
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
	Fn5325(m, cM+58514, ai, cM+878)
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
	aN = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[280])))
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
	Fn5325(m, cJ+58514, Y, cJ+878)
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
	c4 = m.G17
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, aL, c5)
	a = m.M
	if c6 == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aM = Fn5328(m, am)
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
	cZ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[278])))
	am = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[279])))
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
	cV = Fn5429(m, l3, l1+l2<<2, b+128, b+124, l2, ak, cU+58639)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad + 58639
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad + 104795
	cW = m.G13
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, ad+104387, b+96)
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
	dc = m.G22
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
	d = Fn5318(m, G, aV, aW)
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
	dd = m.G12
	if d == dd {
		goto A
	}
	de = m.G11
	if d == de {
		goto A
	}
	df = m.G5
	if d != df {
		goto ak
	}
A:
	dg = m.G12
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
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[281])))
	o = Fn5312(m, di)
	a = m.M
	if o == 0 {
		q = ap
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dk = m.G22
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
	dl = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dm
	u = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[284])))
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
	Fn5298(m, ag)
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
	Fn5360(m, H, bh, bh)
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
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[278])))
	at = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[279])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[285])))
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
	dp = m.G17
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bn, dq)
	a = m.M
	if dr == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bo = Fn5328(m, at)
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
	dx = m.G22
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
	p = Fn5318(m, J, bx, by)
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
	dy = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[278])))
	aw = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[279])))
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
	bJ = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[286])))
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
	dA = m.G17
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, bH, dB)
	a = m.M
	if dC == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bI = Fn5328(m, aw)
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
		*(*int32)(unsafe.Add(a, uint32(b))) = bO + 20680
		dI = m.G14
		dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
		dK = m.Env.PyErr_Format(m, dJ, bO+50000, b)
		a = m.M
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if dL == 0 {
		bP = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = bP + 53263
		dM = m.G14
		dN = *(*int32)(unsafe.Add(a, uint32(dM)))
		dO = m.Env.PyErr_Format(m, dN, bP+50000, b+16)
		a = m.M
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dP == 0 {
		bQ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = bQ + 20337
		dQ = m.G14
		dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
		dS = m.Env.PyErr_Format(m, dR, bQ+50000, b+32)
		a = m.M
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if dT == 0 {
		bR = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = bR + 48981
		dU = m.G14
		dV = *(*int32)(unsafe.Add(a, uint32(dU)))
		dW = m.Env.PyErr_Format(m, dV, bR+50000, b+48)
		a = m.M
		goto g
	}
	dX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dY = m.G22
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
	w = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[287])))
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
	d4 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[278])))
	az = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[279])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[288])))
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
	Fn5325(m, co+58514, 518, co+878)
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
	d6 = m.G17
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, b7, d7)
	a = m.M
	if d8 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	b8 = Fn5328(m, az)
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
	ee = m.G22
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
	cj = Fn5318(m, O, ch, ci)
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
func Fn5826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cD, b, aC, cE, J, aD, ai, aE, aj, aF, cF, cG, ak, aG, al, aH int32
	var K, cH, cI, cJ, cK, cL, aI, am, an, aJ, cM, aK, aL, ao, x, y int32
	var cN, cO, cP, cQ, aM, l, g, ap, z, cR, aq, q, cS, aN, ar, aO int32
	var as, aP, cT, L, d, e, cU, aQ, cV, aR, cW, cX, h, aS, aT, aU int32
	var aV, cY, cZ, c0, c1, c, N, aW, c2, aX, c3, aY, c4, c5, n, aZ int32
	var a0, a1, c6, O, c7, a2, c8, c9, o, F, a3, a4, P, a5, da, a6 int32
	var db, dc, f, a7, a8, dd, de, df, G, a9, at, ba, bb, bc, bd, be int32
	var Q, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, au, bp, bq, br, bs int32
	var bt, A, B, R, S, bu, bv, bw, r, i, C, T, bx, by, bz, bA int32
	var dg, s, p, dh, bB, di, dj, dk, dl, dm, av, bC, aw, bD, dn, bE int32
	var ax, bF, do, dp, ay, bG, bH, bI, dq, dr, j, bJ, bK, bL, ds, dt int32
	var du, dv, bM, bN, bO, bP, dw, bQ, dx, az, bR, bS, aA, bT, bU, aB int32
	var bV, bW, bX, U, bY, bZ, b0, b1, b2, dy, b3, dz, b4, dA, dB, b5 int32
	var D, V, W, dC, dD, X, b6, b7, b8, b9, ca, cb, Y, t, k, cc int32
	var Z, cd, ce, cf, cg, ch, ci, aa, cj, ck, ab, cl, cm, ac, cn, co int32
	var cp, cq, cr, E, u, v, cs, ct, w, ad, cu, cv, ae, cw, cx, H int32
	var af, dE, dF, dG, ag, cy, cz, ah, cA, cB, cC, I int32
	var dH int64
	_, _, _ = cJ, dD, dG
	cD = m.G0
	b = cD - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aC = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cE
	dH = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dH
	if l3 == 0 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto e
	}
	if J == 0 {
		goto F
	}
	aD = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto G
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 14106
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 21106
	cH = m.G13
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, K+104387, b)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == 0 {
		goto l
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cA {
		goto l
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cB
	if cB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	cC = m.G1
	Fn5516(m, cC+14066, 2529, cC+2659)
	a = m.M
	I = 0
g:
	m.G0 = b + 96
	return I
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag == 0 {
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cy {
		goto f
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cz
	if cz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 14106
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 21106
	dE = m.G13
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, af+104387, b+32)
	a = m.M
	goto e
ac:
	H = x + 2
	goto b
ad:
	H = x + 3
	goto b
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aq = cR
ae:
	q = *(*int32)(unsafe.Add(a, uint32(aq)))
	if q == 0 {
		goto af
	}
	cS = m.G5
	if q != cS {
		goto ag
	}
af:
	aN = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if aN != 0 {
		aq = aN
		goto ae
	}
	ar = 0
	L = ar
	d = ar
	e = ar
ah:
	cU = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[291])))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aR == 0 {
		goto ai
	}
	cW = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, g, aQ)
	a = m.M
	h = cW
aj:
	if h != 0 {
		goto ak
	}
	A = 0
	B = 2531
c:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	r = A
	i = B
d:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if T == C {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bx {
		goto m
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = by
	if by != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(z)+88))
	dg = m.G51
	if bA == bz {
		t = i
		k = C
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	p = *(*int32)(unsafe.Add(a, uint32(dg)))
	if s == p {
		goto n
	}
	dh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dh)+84))
	if bB&67108864 == 0 {
		goto al
	}
	di = Fn5692(m, s, p)
	a = m.M
	ay = di
H:
	if ay == 0 {
		t = i
		k = C
		goto a
	}
n:
	bG = m.G1
	Fn5516(m, bG+14066, i, bG+2659)
	a = m.M
	Fn5668(m, z, b+92, b+84, b+88)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bH + 1
am:
	bI = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	j = m.Env.PyObject_VectorcallMethod(m, dr, b+72, int32(-2147483646), int32(0))
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		goto I
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	bL = 2536
	if j != 0 {
		goto an
	}
	t = bL
	k = 0
a:
	cc = *(*int32)(unsafe.Add(a, uint32(z)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = L
	if Z == 0 {
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cd {
		goto o
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ce
	if ce != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	if d == 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		goto p
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cg
	if cg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if e == 0 {
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto q
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	if ci != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto r
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		goto r
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ab == 0 {
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cm
	if cm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac == 0 {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cn {
		goto t
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = co
	if co != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
t:
	if k == 0 {
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cp {
		goto u
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cq
	if cq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	cr = m.G1
	Fn5516(m, cr+14066, t, cr+2659)
	a = m.M
	E = 0
i:
	if r == 0 {
		w = E
		goto v
	}
	u = r
	v = E
j:
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		w = v
		goto v
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		w = v
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	w = v
v:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto w
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cu {
		goto w
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cv
	if cv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		I = w
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cw {
		I = w
		goto g
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cx
	if cx != 0 {
		I = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	I = w
	goto g
J:
	aI = (2 - l2) & 3
	if aI == 0 {
		ao = l2
		goto ao
	}
	am = l2
	an = b + 64 + l2<<2
	aJ = aI
ap:
	cM = *(*int32)(unsafe.Add(a, uint32(an)))
	if cM == 0 {
		H = am
		goto b
	}
	aK = am + 1
	aL = aJ + -1
	if aL != 0 {
		am = aK
		an = an + 4
		aJ = aL
		goto ap
	}
	ao = aK
ao:
	if uint32(l2+1) < 3 {
		goto h
	}
	x = ao
	y = b + 64 + ao<<2
aq:
	cN = *(*int32)(unsafe.Add(a, uint32(y)))
	if cN == 0 {
		H = x
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if cO != 0 {
		goto ar
	}
	H = x + 1
	goto b
Z:
	cK = m.G1
	cL = Fn5653(m, l3, aD, b+72, b+64, l2, J, cK+14106)
	a = m.M
	if cL < 0 {
		goto e
	}
	goto J
F:
	if l2 != 2 {
		goto ab
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aG {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aG + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aH {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aH + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	goto h
G:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	cF = m.G1
	cG = Fn5653(m, l3, aD, b+72, b+64, l2, J, cF+14106)
	a = m.M
	if cG < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto J
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aE {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aE + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	goto G
ar:
	cP = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if cP == 0 {
		goto ac
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if cQ == 0 {
		goto ad
	}
	aM = x + 4
	if aM != 2 {
		x = aM
		y = y + 16
		goto aq
	}
	goto h
ag:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aO + 1
aw:
	as = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aP {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aP + 1
ax:
	cT = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	L = q
	d = as
	e = cT
	goto ah
ai:
	cX = m.Env.PyObject_GetAttr(m, g, aQ)
	a = m.M
	h = cX
	goto aj
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	r = c
	i = bw
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bu {
		r = c
		i = S
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bv
	if bv != 0 {
		r = c
		i = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	r = c
	i = S
	goto d
ak:
	aS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+52))
	aU = *(*int32)(unsafe.Add(a, uint32(aS)+56))
	if aU == 0 {
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if aV == 0 {
		goto M
	}
	cY = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, h, l)
	a = m.M
	c = cY
N:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
		goto ay
	}
	if 1073741823 < N {
		goto O
	}
	aW = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	c2 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[294])))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if aY == 0 {
		goto az
	}
	c4 = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, g, aX)
	a = m.M
	n = c4
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	if n != 0 {
		goto aB
	}
	bw = 2532
	goto K
M:
	if aT == 0 {
		goto aC
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if cZ != 0 {
		c0 = Fn5520(m, h, l)
		a = m.M
		c = c0
		goto N
	}
aC:
	c1 = Fn5521(m, h, l)
	a = m.M
	c = c1
	goto N
P:
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	A = br
	B = bt
	goto c
aD:
	bp = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	bq = 2533
	if bp != 0 {
		A = c
		B = bq
		goto c
	}
	br = c
	bs = F
	bt = bq
	goto P
aE:
	bn = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	bo = 2531
	au = 0
	if bn == au {
		br = au
		bs = h
		bt = bo
		goto P
	}
	A = au
	B = bo
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	r = c
	i = bm
	goto d
ay:
	if N <= 1073741823 {
		goto aE
	}
	bm = 2531
	goto Q
az:
	c5 = m.Env.PyObject_GetAttr(m, g, aX)
	a = m.M
	n = c5
	goto aA
aB:
	aZ = m.Env.PySequence_Contains(m, n, c)
	a = m.M
	if !(0 <= aZ) {
		R = n
		S = 2532
		goto L
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto R
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if aZ != 1 {
		goto aF
	}
	c7 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[294])))
	if O == 0 {
		goto aG
	}
	c8 = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, a2)
	a = m.M
	o = c8
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	if o != 0 {
		goto aI
	}
	bw = 2533
	goto K
aF:
	da = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[295])))
	if O == 0 {
		goto aJ
	}
	db = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, a6)
	a = m.M
	f = db
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	a7 = 2534
	if f == 0 {
		A = c
		B = a7
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a8 + 1
aL:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	G = m.Env.PyObject_VectorcallMethod(m, df, b+72, int32(-2147483645), int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a9 < 1073741824 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
x:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	if G == bd {
		A = c
		B = a7
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(z)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = L
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	if Q == bf {
		goto y
	}
	bg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bg {
		goto y
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh
	if bh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	if d == 0 {
		goto z
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto z
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if e == 0 {
		u = c
		v = G
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		u = c
		v = G
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		u = c
		v = G
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = c
	v = G
	goto j
aG:
	c9 = m.Env.PyObject_GetAttr(m, g, a2)
	a = m.M
	o = c9
	goto aH
aI:
	F = Fn5504(m, o, c)
	a = m.M
	if F == 0 {
		R = o
		S = 2533
		goto L
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto S
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	Fn5551(m, F, P, P, P)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a5 <= 1073741823 {
		goto aD
	}
	bm = 2533
	goto Q
aJ:
	dc = m.Env.PyObject_GetAttr(m, g, a6)
	a = m.M
	f = dc
	goto aK
aM:
	at = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bb = at
aO:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto x
aN:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto x
	}
	bb = ba
	goto aO
al:
	dj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+84))
	if -1 < dk {
		goto k
	}
	if -1 < bB {
		goto k
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if dl&1073741824 == 0 {
		goto k
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dm&64 == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if av == 0 {
		goto aP
	}
	bC = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if bC < 1 {
		t = i
		k = C
		goto a
	}
	aw = av + 16
	bD = bC
aQ:
	dn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dn == p {
		goto n
	}
	bE = bD + -1
	if bE == 0 {
		t = i
		k = C
		goto a
	}
	aw = aw + 4
	bD = bE
	goto aQ
k:
	dp = m.Env.PyErr_GivenExceptionMatches(m, s, p)
	a = m.M
	ay = dp
	goto H
aP:
	ax = s
aR:
	if ax == 0 {
		goto aS
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ax)+128))
	if bF != p {
		ax = bF
		goto aR
	}
	goto n
aS:
	do = m.G19
	ay = base.B2i32(p == do)
	goto H
an:
	ds = m.G12
	if j == ds {
		goto T
	}
	dt = m.G11
	if j == dt {
		goto T
	}
	du = m.G5
	if j != du {
		goto aT
	}
T:
	dv = m.G12
	bN = base.B2i32(j == dv)
aU:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto U
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	if bN == 0 {
		goto aV
	}
	dw = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < bQ {
		goto aW
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = bQ + 1
aW:
	az = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bR {
		goto V
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bS
	if bS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bT {
		goto W
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = bU
	if bU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bV {
		goto X
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bW
	if bW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
X:
	bX = *(*int32)(unsafe.Add(a, uint32(z)+92))
	U = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = L
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bY
	if U == bY {
		goto A
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bZ {
		goto A
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b0
	if b0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	if d == 0 {
		goto B
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto B
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	dy = m.G5
	if e == 0 {
		E = dy
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	dz = m.G5
	if 1073741823 < b3 {
		E = dz
		goto i
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	dA = m.G5
	if b4 != 0 {
		E = dA
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	dB = m.G5
	E = dB
	goto i
aT:
	bM = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bM < 0 {
		t = bL
		k = j
		goto a
	}
	bN = bM
	goto aU
aV:
	b5 = m.Env.PyThreadState_Get(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if W == 0 {
		goto Y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if dC == D {
		goto Y
	}
	dD = m.Env.PyException_SetTraceback(m, W, D)
	a = m.M
Y:
	X = *(*int32)(unsafe.Add(a, uint32(b5)+88))
	*(*int32)(unsafe.Add(a, uint32(b5)+88)) = W
	if X == 0 {
		goto C
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b6 {
		goto C
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b7
	if b7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
C:
	if V == 0 {
		goto D
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto D
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	if D == 0 {
		goto E
	}
	ca = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ca {
		goto E
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cb
	if cb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	t = 2538
	k = Y
	goto a
}
func Fn6516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dc = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dc
	ej = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[300])))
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
	de = Fn6510(m, l3, l1+l2<<2, b+32, b+64, aE, ag, dd+5483)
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
	dB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[301])))
	aq = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[302])))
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
	dH = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[301])))
	ar = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[303])))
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
	dN = m.G22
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
	bs = Fn6392(m, G, br, bq)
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
	dO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[301])))
	au = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[304])))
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
	bE = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[305])))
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
	Fn6406(m, cY+5468, D, cY+1553)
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
	Fn6406(m, bd+5468, 157, bd+1553)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 5483
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 21106
	dy = m.G13
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, R+104387, b)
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
	dD = m.G17
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bg, dE)
	a = m.M
	if dF != 0 {
		goto aE
	}
	D = 236
	goto b
K:
	bh = Fn6409(m, aq)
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
	dJ = m.G17
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bk, dK)
	a = m.M
	if dL == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bl = Fn6409(m, ar)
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
	dQ = m.G17
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bC, dR)
	a = m.M
	if dS == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bD = Fn6409(m, au)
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
	dY = m.G22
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
	o = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[306])))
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
	d1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[301])))
	ax = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[304])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[307])))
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
	d3 = m.G17
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, b2, d4)
	a = m.M
	if d5 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b3 = Fn6409(m, ax)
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
	eb = m.G22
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
	cf = Fn6392(m, J, cd, ce)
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
	ec = m.G24
	cp = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < cp {
		goto a2
	}
	ed = m.G24
	*(*int32)(unsafe.Add(a, uint32(ed))) = cp + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	ee = m.G24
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
		eh = Fn6414(m, d, e)
		a = m.M
		v = eh
		goto X
	}
a4:
	ei = Fn6415(m, d, e)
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
func Fn7938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	d5 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[309])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 3716
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 21106
	cF = m.G13
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, O+104387, b)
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
	Fn7795(m, cA+3673, 231, cA+1337)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 3716
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 21106
	d2 = m.G13
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, U+104387, b+32)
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
	cP = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[310])))
	ag = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[311])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[312])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[310])))
	ah = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[313])))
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
	c4 = m.G22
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
	i = Fn7783(m, C, aU, aV)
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
	Fn7795(m, cr+3673, d, cr+1337)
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
	cJ = Fn7900(m, l3, aw, b+64, ac, b+56, l2, N, cI+3716, ac)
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
	cE = Fn7900(m, l3, aw, b+64, Z, b+56, l2, N, cD+3716, Z)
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
	cR = m.G17
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, aI, cS)
	a = m.M
	if cT != 0 {
		goto aw
	}
	d = 235
	goto a
y:
	aJ = Fn7798(m, ag)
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
	ak = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[314])))
	be = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < be {
		q = ak
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = be + 1
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[314])))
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
	c0 = m.G17
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, aO, c1)
	a = m.M
	if c2 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	aP = Fn7798(m, ah)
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
	c5 = m.G12
	if i == c5 {
		goto D
	}
	c6 = m.G11
	if i == c6 {
		goto D
	}
	c7 = m.G5
	if i != c7 {
		goto aB
	}
D:
	c8 = m.G12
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
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[315])))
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
	de = m.G12
	if j == de {
		goto F
	}
	df = m.G11
	if j == df {
		goto F
	}
	dg = m.G5
	if j != dg {
		goto aD
	}
F:
	dh = m.G12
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
	di = m.G11
	if bk != 0 {
		J = di
		goto H
	}
	bn = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[310])))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[316])))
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
	do = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[310])))
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[317])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[318])))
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
	dy = m.G22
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
	G = Fn7783(m, F, bB, bC)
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
	dA = m.G22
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
	l = Fn7783(m, H, bO, bN)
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
	dB = m.G12
	if l == dB {
		goto P
	}
	dC = m.G11
	if l == dC {
		goto P
	}
	dD = m.G5
	if l != dD {
		goto aN
	}
P:
	dE = m.G12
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
	bZ = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[319])))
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
	dJ = m.G12
	if g == dJ {
		goto S
	}
	dK = m.G11
	if g == dK {
		goto S
	}
	dL = m.G5
	if g != dL {
		goto aR
	}
S:
	dM = m.G12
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
	b5 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[319])))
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
	z = Fn7939(m, r)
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
	n = Fn7940(m, z)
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
	dR = m.G12
	if n == dR {
		goto W
	}
	dS = m.G11
	if n == dS {
		goto W
	}
	dT = m.G5
	if n != dT {
		goto aV
	}
W:
	dU = m.G12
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
	dV = m.G12
	if cd != 0 {
		J = dV
		goto H
	}
R:
	dW = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[314])))
	cg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cg {
		q = as
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cg + 1
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[314])))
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
	dl = m.G17
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, bp, dm)
	a = m.M
	if dn != 0 {
		goto aZ
	}
	d = 240
	goto a
Y:
	bq = Fn7798(m, al)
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
	dq = m.G17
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
	bu = Fn7798(m, am)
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
	dZ = m.G12
	co = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < co {
		goto a5
	}
	d0 = m.G12
	*(*int32)(unsafe.Add(a, uint32(d0))) = co + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = J
	d1 = m.G12
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = d1
	q = R
	goto d
}
func Fn8421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eY = *(*int64)(unsafe.Add(a, uint32(dH)+uint32(_consts[320])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak + 79860
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak + 104795
	dP = m.G13
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, ak+104387, b+64)
	a = m.M
b:
	bv = m.G1
	Fn8287(m, bv+79692, 180, bv+1665)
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
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[321])))
	dV = m.G12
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
	Fn8287(m, dx+79692, aF, dx+1665)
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
	Fn8287(m, bx+79692, aL, bx+1665)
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
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[322])))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[323])))
	if bl < 1 {
		goto E
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if dN != 12 {
		goto E
	}
	bm = m.G1
	bn = bl + -1
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[323]))) = bn
	J = *(*int32)(unsafe.Add(a, uint32(bm+869588+bn<<2)+2464))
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
	dJ = Fn8405(m, l3, l1+l2<<2, b+128, aK, b+140, l2, aI, dI+79860, aK)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah + 79860
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah + 104795
	dK = m.G13
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, ah+104387, b+96)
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
	bz = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[324])))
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
		d3 = m.G13
		d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
		m.Env.PyErr_SetString(m, d4, d2+49899)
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
	bD = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[325])))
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
	Fn8287(m, da+79692, c8, da+1665)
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
	ed = m.G13
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, ec+43708, b)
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
	an = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[326])))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[327])))
	if bG < 1 {
		goto H
	}
	ek = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if ek != 32 {
		goto H
	}
	bH = m.G1
	bI = bG + -1
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[327]))) = bI
	x = *(*int32)(unsafe.Add(a, uint32(bH+869588+bI<<2)+2500))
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
	eo = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[328])))
	ep = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[329])))
	eq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[330])))
	er = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[331])))
	es = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[332])))
	j = Fn8423(m, eo, en+4536, ep, s, eq, er, es)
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
	et = m.G37
	if bX == et {
		goto ay
	}
	eu = m.G32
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
	ex = m.G37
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
	eC = m.G32
	if cg == eC {
		goto aD
	}
	eD = m.G37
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
	Fn8287(m, bU+28496, bT, bU+1665)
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
	eU = Fn8426(m)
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
	ez = m.G27
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = Fn8311(m, b8, eA)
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
	eG = m.G26
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, eF+104471, b+16)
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
	co = 21106
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cn + co
	eJ = m.G26
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, cn+41674, b+32)
	a = m.M
	y = c
	z = aV
	goto a
aP:
	co = 104795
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
	eO = Fn8424(m, eN)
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
	cK = Fn8425(m, e, u)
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
	cY = 21106
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cX + cY
	eV = m.G26
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, cX+41674, b+48)
	a = m.M
	y = a2
	z = t
	goto a
aW:
	cY = 104795
	goto aX
}
func Fn8831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, dZ, b, d0, aR, aS, by, aT, d1, d2, x, aq, d3, d4, d5, ar int32
	var bz, S, bA, as, bB, d6, bC, bD, V, d7, at, d8, d9, ea, bE, bF int32
	var aU, eb, bG, bH, bI, bJ, bK, bL, e, bM, ec, au, ed, bN, ee, bO int32
	var ef, eg, o, bP, av, bQ, eh, bR, bS, y, ei, ej, bT, bU, bV, bW int32
	var r, bX, bY, ek, W, el, em, en, eo, ep, c, bZ, b0, b1, b2, f int32
	var X, b3, b4, b5, b6, eq, b7, aV, er, b8, es, et, z, b9, eu, ev int32
	var ew, ca, cb, ex, cc, aW, ey, cd, ez, eA, A, ce, eB, eC, eD, cf int32
	var cg, k, ch, eE, eF, ci, cj, ck, cl, aw, eG, cm, cn, co, g, aX int32
	var ax, h, cp, i, p, j, eH, eI, cq, eJ, aY, cr, aZ, cs, ct, a0 int32
	var a1, cu, cv, eK, eL, eM, cw, cx, cy, cz, cA, cB, cC, cD, eN, eO int32
	var eP, cE, cF, d, Y, cG, eQ, eR, cH, cI, ay, cJ, eS, cK, a2, cL int32
	var cM, Z, eT, eU, eV, eW, a3, cN, cO, eX, eY, eZ, az, cP, a4, cQ int32
	var a5, cR, cS, aa, ab, cT, cU, n, cV, cW, e0, a6, s, ac, cX, e1 int32
	var e2, cY, cZ, c0, c1, c2, l, q, c3, c4, c5, c6, c7, e3, a7, e4 int32
	var ad, c8, c9, da, e5, e6, e7, a8, e8, a9, ae, db, e9, aA, dc, dd int32
	var de, df, fa, dg, dh, fb, fc, fd, B, C, di, ba, bb, bc, bd, aB int32
	var aC, aD, aE, aF, aG, dj, dk, D, E, F, G, H, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, dz, dA, dB, dC, dD, bp, bq, br, bs, bt, bu int32
	var bv, af, ag, ah, ai, T, aj, ak, al, am, dE, dF, bw, an, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, dG, dH, I, J, K, L, N, O, P, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, t, u, v, dS, w, U, Q int32
	var R, dT, dU, dV, dW, aP, dX, dY, ao, ap int32
	var fe, aQ int64
	_, _, _, _, _, _, _ = d5, d7, ea, ei, eW, eZ, fd
	bx = 0
	dZ = m.G0
	b = dZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx
	d0 = m.G1
	fe = *(*int64)(unsafe.Add(a, uint32(d0)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fe
	if l3 == bx {
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto c
	}
	if aR == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at + 87233
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at + 104795
	d8 = m.G13
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, at+104387, b+48)
	a = m.M
c:
	bL = m.G1
	Fn8637(m, bL+87206, 430, bL+2181)
	a = m.M
	ao = b
	ap = 0
d:
	m.G0 = ao + 128
	return ap
e:
	if Q == 0 {
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dT {
		goto k
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dU
	if dU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	dV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dV {
		goto D
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dW
	if dW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	aP = *(*int32)(unsafe.Add(a, uint32(w)+124))
	if aP == 0 {
		ao = w
		ap = R
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dX {
		ao = w
		ap = R
		goto d
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dY
	if dY != 0 {
		ao = w
		ap = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	ao = w
	ap = R
	goto d
a:
	dS = m.G1
	Fn8637(m, dS+87206, v, dS+2181)
	a = m.M
	w = b
	U = t
	Q = u
	R = 0
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		au = S
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bM + 1
	ec = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = ec
ag:
	ed = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[334])))
	ee = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if bO == 0 {
		goto ah
	}
	ef = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, au, bN)
	a = m.M
	o = ef
ai:
	if o != 0 {
		goto aj
	}
	t = e
	u = 0
	v = 431
	goto a
F:
	aU = 0
	eb = *(*int32)(unsafe.Add(a, uint32(as)+152))
	bG = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, as, aU)
	a = m.M
	if bG != 0 {
		e = bG
		goto E
	}
	bH = 430
	bI = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
		t = bI
		u = aU
		v = bH
		goto a
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ + 1
	t = bK
	u = aU
	v = bH
	goto a
ak:
	if x == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bE {
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bF
	if bF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
l:
	bA = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[335])))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[336])))
	if bB < 1 {
		goto F
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if d6 != 12 {
		goto F
	}
	bC = m.G1
	bD = bB + -1
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[336]))) = bD
	V = *(*int32)(unsafe.Add(a, uint32(bC+873060+bD<<2)+2880))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(V))) = 0
	d7 = m.Env.PyObject_Init(m, V, as)
	a = m.M
	m.Env.PyObject_GC_Track(m, V)
	a = m.M
	e = V
	goto E
B:
	if l2 != 1 {
		goto af
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bz {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bz + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	S = ar
	goto l
C:
	aT = 0
	d1 = m.G1
	d2 = Fn8768(m, l3, l1+l2<<2, b+112, aT, b+124, l2, aR, d1+87233, aT)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if d2 < aT {
		goto ak
	}
	if l2 != 0 {
		S = x
		goto l
	}
	if x != 0 {
		S = x
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq + 87233
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq + 104795
	d3 = m.G13
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, aq+104387, b+80)
	a = m.M
	goto c
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < by {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = by + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aS
	goto C
ah:
	eg = m.Env.PyObject_GetAttr(m, au, bN)
	a = m.M
	o = eg
	goto ai
aj:
	bP = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[337])))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[338])))
	if bQ < 1 {
		goto G
	}
	eh = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if eh != 32 {
		goto G
	}
	bR = m.G1
	bS = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[338]))) = bS
	y = *(*int32)(unsafe.Add(a, uint32(bR+873060+bS<<2)+2916))
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = aQ
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(y))) = aQ
	ei = m.Env.PyObject_Init(m, y, av)
	a = m.M
	m.Env.PyObject_GC_Track(m, y)
	a = m.M
	r = y
an:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bX {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bX + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bY + 1
ap:
	ek = m.G2
	W = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[339])))
	em = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[340])))
	en = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[341])))
	eo = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[342])))
	ep = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[343])))
	c = Fn8804(m, el, ek+4721, em, r, en, eo, ep)
	a = m.M
	if c == 0 {
		X = r
		goto m
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		goto H
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b1 {
		goto I
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b2
	if b2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto aq
	}
	t = e
	u = c
	v = 433
	goto a
f:
	if I == 0 {
		goto n
	}
	dI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dI {
		goto n
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dJ
	if dJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	if P == 0 {
		goto o
	}
	dK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dK {
		goto o
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dL
	if dL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	if N == 0 {
		goto p
	}
	dM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dM {
		goto p
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	if dN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	if O == 0 {
		goto q
	}
	dO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dO {
		goto q
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dP
	if dP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	if J == 0 {
		t = e
		u = K
		v = L
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dQ {
		t = e
		u = K
		v = L
		goto a
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dR
	if dR != 0 {
		t = e
		u = K
		v = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	t = e
	u = K
	v = L
	goto a
J:
	dG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dG {
		I = aH
		J = aI
		K = aJ
		L = aK
		N = aM
		O = aN
		P = aO
		goto f
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dH
	if dH != 0 {
		I = aH
		J = aI
		K = aJ
		L = aK
		N = aM
		O = aN
		P = aO
		goto f
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	I = aH
	J = aI
	K = aJ
	L = aK
	N = aM
	O = aN
	P = aO
	goto f
r:
	an = 0
	aH = an
	aI = an
	aJ = c
	aK = bw
	aL = f
	aM = an
	aN = an
	aO = an
	goto J
g:
	dE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dE {
		goto K
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dF
	if dF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
K:
	if aj == 0 {
		I = af
		J = ag
		K = ah
		L = ai
		N = ak
		O = al
		P = am
		goto f
	}
	aH = af
	aI = ag
	aJ = ah
	aK = ai
	aL = aj
	aM = ak
	aN = al
	aO = am
	goto J
s:
	bv = 0
	af = bp
	ag = bq
	ah = br
	ai = bs
	T = bt
	aj = bu
	ak = bv
	al = bv
	am = bv
	goto g
L:
	bp = dz
	bq = 0
	br = dA
	bs = dB
	bt = dC
	bu = dD
	goto s
t:
	dz = bn
	dA = c
	dB = 433
	dC = bo
	dD = f
	goto L
u:
	af = bl
	ag = bm
	ah = bh
	ai = bi
	T = bk
	aj = bj
	ak = bg
	al = be
	am = bf
	goto g
M:
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	be = dq
	bf = dr
	bg = ds
	bh = dt
	bi = du
	bj = dv
	bk = dw
	bl = dx
	bm = dy
	goto u
v:
	cp = 0
	i = cp
	p = aX
	j = cp
h:
	if ax != 0 {
		goto ar
	}
	eH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eI = m.G37
	cq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eH != eI {
		goto as
	}
	if cq <= p {
		goto i
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(eJ+p<<2)))
	cr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cr < 1073741824 {
		ct = cr
		a0 = aY
		goto N
	}
	a1 = aY
O:
	d = a1
	Y = p + 1
at:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eQ = m.G32
	if cG == eQ {
		goto au
	}
	eR = m.G37
	if cG != eR {
		goto av
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cH != 2 {
		Z = cH
		goto P
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cJ {
		cK = cI
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cJ + 1
	eS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cK = eS
aw:
	a2 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cL <= 1073741823 {
		a5 = a2
		cR = ay
		cS = cL
		goto Q
	}
	aa = a2
	ab = ay
R:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		l = aa
		q = ab
		goto j
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU == 0 {
		c0 = aa
		c1 = d
		c2 = ab
		goto S
	}
	l = aa
	q = ab
j:
	if j == 0 {
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c3 {
		goto w
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c4
	if c4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c5 {
		goto x
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c6
	if c6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	c7 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[344])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[345])))
	e4 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, e3, a7, e4)
	a = m.M
	if ad == 0 {
		goto ax
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if c8 < 1073741824 {
		goto ay
	}
	if l == ad {
		i = l
		p = Y
		j = q
		goto h
	}
T:
	e9 = m.Env.PyDict_SetItem(m, k, q, l)
	a = m.M
	if e9 == 0 {
		i = l
		p = Y
		j = q
		goto h
	}
U:
	aA = 0
	aB = l
	aC = aA
	aD = aA
	aE = q
	aF = aA
	aG = aA
az:
	dj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dj {
		D = aB
		E = aC
		F = aD
		G = aF
		H = aG
		goto y
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dk
	if dk != 0 {
		D = aB
		E = aC
		F = aD
		G = aF
		H = aG
		goto y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	D = aB
	E = aC
	F = aD
	G = aF
	H = aG
y:
	dl = 435
	if D == 0 {
		be = E
		bf = F
		bg = G
		bh = c
		bi = dl
		bj = f
		bk = k
		bl = h
		bm = H
		goto u
	}
	dm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dm {
		be = E
		bf = F
		bg = G
		bh = c
		bi = dl
		bj = f
		bk = k
		bl = h
		bm = H
		goto u
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dn
	do = 435
	if dn != 0 {
		af = h
		ag = H
		ah = c
		ai = do
		T = k
		aj = f
		ak = G
		al = E
		am = F
		goto g
	}
	dp = D
	dq = E
	dr = F
	ds = G
	dt = c
	du = do
	dv = f
	dw = k
	dx = h
	dy = H
	goto M
aA:
	cn = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	co = 431
	g = 0
	if cn != 0 {
		af = g
		ag = g
		ah = g
		ai = co
		T = o
		aj = g
		ak = g
		al = g
		am = g
		goto g
	}
	dp = X
	dq = g
	dr = g
	ds = g
	dt = g
	du = co
	dv = g
	dw = o
	dx = g
	dy = g
	goto M
aq:
	eq = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[346])))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	er = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if b8 == 0 {
		goto aB
	}
	es = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, aV, b7)
	a = m.M
	z = es
aC:
	if z != 0 {
		goto aD
	}
	bw = 433
	goto r
m:
	b3 = 431
	b4 = m.G1
	Fn8637(m, b4+29010, b3, b4+2181)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if b5 <= 1073741823 {
		goto aA
	}
	b6 = 0
	dz = b6
	dA = 0
	dB = b3
	dC = o
	dD = b6
	goto L
G:
	ej = *(*int32)(unsafe.Add(a, uint32(av)+152))
	bT = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, av, 0)
	a = m.M
	if bT != 0 {
		r = bT
		goto an
	}
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		X = bU
		goto m
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	X = bW
	goto m
aB:
	et = m.Env.PyObject_GetAttr(m, aV, b7)
	a = m.M
	z = et
	goto aC
aD:
	b9 = 0
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[346])))
	ew = m.Env.PyDict_SetItem(m, f, ev, z)
	a = m.M
	if ew < b9 {
		bn = b9
		bo = z
		goto t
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
	ex = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[347])))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if cd == 0 {
		goto aE
	}
	ez = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, aW, cc)
	a = m.M
	A = ez
aF:
	if A != 0 {
		goto aG
	}
	bw = 434
	goto r
aE:
	eA = m.Env.PyObject_GetAttr(m, aW, cc)
	a = m.M
	A = eA
	goto aF
aG:
	ce = 0
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[347])))
	eD = m.Env.PyDict_SetItem(m, f, eC, A)
	a = m.M
	if eD < ce {
		bn = ce
		bo = A
		goto t
	}
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cf {
		goto W
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cg
	if cg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
W:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		bw = 435
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = m.G37
	if ch == eE {
		goto aH
	}
	eF = m.G32
	if ch != eF {
		goto aI
	}
aH:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		aX = ci
		ax = ci
		h = c
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
	ck = 0
	aX = ck
	ax = ck
	h = c
	goto v
aI:
	cl = 0
	aw = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aw == 0 {
		bp = 0
		bq = cl
		br = c
		bs = 435
		bt = k
		bu = f
		goto s
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(eG)+112))
	if cm != 0 {
		aX = -1
		ax = cm
		h = aw
		goto v
	}
	bp = aw
	bq = cl
	br = c
	bs = 435
	bt = k
	bu = f
	goto s
X:
	if j == 0 {
		D = i
		E = ba
		F = bb
		G = bc
		H = bd
		goto y
	}
	aB = i
	aC = ba
	aD = bb
	aE = j
	aF = bc
	aG = bd
	goto az
b:
	di = 0
	ba = di
	bb = B
	bc = C
	bd = di
	goto X
Y:
	dd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dd {
		goto Z
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = de
	if de != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	df = 0
	fa = Fn8791(m)
	a = m.M
	if fa != 0 {
		B = df
		C = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dc
	dg = m.G1
	if s != 0 {
		goto aJ
	}
	dh = 21106
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dg + dh
	fb = m.G26
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, dg+41674, b+32)
	a = m.M
	B = df
	C = s
	goto b
i:
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cx {
		goto aa
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	if j == 0 {
		goto z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto z
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	if cA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if i == 0 {
		goto A
	}
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cB {
		goto A
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	if cC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	cD = 0
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[348])))
	eP = m.Env.PyDict_SetItem(m, f, eO, k)
	a = m.M
	if eP < cD {
		bn = cD
		bo = k
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cE {
		w = b
		U = e
		Q = c
		R = f
		goto e
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cF
	if cF != 0 {
		w = b
		U = e
		Q = c
		R = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	w = b
	U = e
	Q = c
	R = f
	goto e
ar:
	cu = m.T0[ax].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if cu != 0 {
		d = cu
		Y = p
		goto at
	}
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto i
	}
	eK = m.G27
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = Fn8661(m, cv, eL)
	a = m.M
	if eM != 0 {
		goto aL
	}
	cw = 0
	B = cw
	C = cw
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(a0))) = ct + 1
	a1 = a0
	goto O
as:
	if cq <= p {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h+16+p<<2)))
	cs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cs {
		a1 = aZ
		goto O
	}
	ct = cs
	a0 = aZ
	goto N
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
S:
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	l = c0
	q = c2
	goto j
av:
	n = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if n != 0 {
		goto aM
	}
	B = d
	C = 0
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(a5))) = cS + 1
	aa = a5
	ab = cR
	goto R
aN:
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cP {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cP + 1
aO:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741824 <= cQ {
		aa = a4
		ab = az
		goto R
	}
	a5 = a4
	cR = az
	cS = cQ
	goto Q
P:
	if Z < 3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eT = m.G1
	eU = m.G26
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, eT+104471, b)
	a = m.M
	B = d
	C = 0
	goto b
au:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cM == 2 {
		goto aN
	}
	Z = cM
	goto P
aP:
	a3 = 0
	if Z < a3 {
		B = d
		C = a3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	cN = m.G1
	if Z == 1 {
		goto aQ
	}
	cO = 21106
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cN + cO
	eX = m.G26
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, cN+41674, b+16)
	a = m.M
	B = d
	C = a3
	goto b
aQ:
	cO = 104795
	goto aR
aM:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		goto ab
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cW
	if cW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	e0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(e0)+112))
	s = m.T0[a6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if s == 0 {
		dc = 0
		goto Y
	}
	ac = m.T0[a6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ac == 0 {
		dc = 1
		goto Y
	}
	cX = 0
	e1 = m.T0[a6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	e2 = Fn8792(m, e1, 2)
	a = m.M
	if e2 < cX {
		ba = ac
		bb = cX
		bc = s
		bd = n
		goto X
	}
	cY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cY {
		l = ac
		q = s
		goto j
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cZ
	if cZ != 0 {
		l = ac
		q = s
		goto j
	}
	c0 = ac
	c1 = n
	c2 = s
	goto S
ac:
	if 1073741823 < a9 {
		goto ad
	}
	db = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = db
	if db != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	if l == ae {
		i = l
		p = Y
		j = q
		goto h
	}
	goto T
ax:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto aS
	}
	e5 = m.G17
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, da, e6)
	a = m.M
	if e7 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	a8 = Fn8640(m, a7)
	a = m.M
	if a8 == 0 {
		goto U
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = e8
	ae = a8
	goto ac
ay:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c9
	a9 = c9
	ae = ad
	goto ac
ad:
	if l == ae {
		i = l
		p = Y
		j = q
		goto h
	}
	goto T
aJ:
	dh = 104795
	goto aK
}
func Fn8835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cF, b, v, cG, ae, af, aG, ag, cH, cI, aH, cJ, aI, cK, aJ, ah int32
	var aK, cL, aL, cM, aM, ai, aN, cN, aO, cO, aP, aj, aQ, cP, aR, cQ int32
	var aS, ak, aT, cR, aU, cS, aV, al, aW, cT, aX, cU, aY, am, aZ, cV int32
	var a0, cW, a1, an, cX, F, cY, cZ, c0, G, a2, a3, ao, a4, c1, H int32
	var c2, a5, c3, c4, c5, a6, c6, c7, c8, a7, c9, da, db, n, dc, a8 int32
	var dd, a9, de, w, ap, h, c, aq, ar, as, at, au, f, ba, df, I int32
	var dg, dh, di, J, bb, bc, K, bd, be, L, bf, bg, N, bh, bi, O int32
	var bj, bk, P, bl, bm, Q, bn, bo, bp, bq, dj, av, dk, x, br, bs int32
	var dl, dm, dn, aw, k, do, bt, dp, bu, dq, dr, d, bv, bw, bx, ds int32
	var by, dt, bz, du, dv, g, dw, bA, dx, bB, dy, dz, e, bC, bD, ax int32
	var dA, bE, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, R, bF, bG int32
	var dM, dN, y, ay, bH, bI, dO, dP, az, aA, bJ, bK, bL, bM, o, z int32
	var bN, bO, dQ, dR, bP, S, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, l, aB, b1, aC, dS, dT, A, b2, dU, b3, dV, dW, B, b4, b5 int32
	var aD, b6, b7, b8, b9, dX, ca, cb, cc, cd, ce, cf, aE, aF, p, q int32
	var r, T, cg, ch, s, t, C, u, ci, cj, ck, cl, i, j, cm, D int32
	var U, cn, co, V, cp, cq, W, cr, cs, X, ct, cu, Y, cv, cw, Z int32
	var cx, cy, aa, cz, cA, ab, cB, cC, ac, cD, cE, E int32
	var ad, dY, dZ, d0, d1 int64
	_, _ = c0, di
	cF = m.G0
	b = cF - 160
	m.G0 = b
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	v = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cG
	dY = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d1
	if l3 == 0 {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto f
	}
	if ae == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 8351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 104795
	dg = m.G13
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, I+104387, b)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if J == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	if bc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if K == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if L == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if N == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if O == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if P == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Q == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bo
	if bo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	bp = m.G1
	Fn8637(m, bp+8292, 450, bp+2181)
	a = m.M
	E = 0
d:
	m.G0 = b + 160
	return E
B:
	cn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cn {
		goto C
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = co
	if co != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
C:
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if V == 0 {
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cp {
		goto n
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cq
	if cq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if W == 0 {
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cr {
		goto o
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cs
	if cs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if X == 0 {
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ct {
		goto p
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cu
	if cu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Y == 0 {
		goto q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		goto q
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if Z == 0 {
		goto r
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cx {
		goto r
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cy
	if cy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aa == 0 {
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cz {
		goto s
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA
	if cA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ab == 0 {
		goto t
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cB {
		goto t
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cC
	if cC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
t:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ac == 0 {
		E = D
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cD {
		E = D
		goto d
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cE
	if cE != 0 {
		E = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	E = D
	goto d
a:
	cm = m.G1
	Fn8637(m, cm+8292, j, cm+2181)
	a = m.M
	D = 0
	U = i
	goto B
D:
	i = l
	j = 473
	goto a
u:
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ci {
		goto E
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cj
	if cj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	if s == 0 {
		i = t
		j = u
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		i = t
		j = u
		goto a
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		i = t
		j = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = t
	j = u
	goto a
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if T == 0 {
		goto v
	}
	cg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cg {
		goto v
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ch
	if ch != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	if q == 0 {
		i = p
		j = r
		goto a
	}
	s = 0
	t = p
	C = q
	u = r
	goto u
e:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		aC = aB
		goto W
	}
	b1 = aB + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	aC = b1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	dS = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	dT = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = A
	if A == 0 {
		goto X
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b2 {
		b3 = A
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = b2 + 1
	dU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	b3 = dU
Y:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[355])))
	B = m.Env.PyObject_VectorcallMethod(m, dW, b+64, int32(-2147483647), b3)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto F
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	b6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b6 {
		goto G
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = b7
	if b7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
G:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b8
	if B == b8 {
		goto D
	}
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	dX = m.G10
	ca = Fn8623(m, dX, b+68, -2147483647, b9)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cb {
		goto H
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cc
	if cc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	if ca == 0 {
		goto Z
	}
	D = ca
	U = l
	goto B
aa:
	bq = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[344])))
	av = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[356])))
	dk = *(*int32)(unsafe.Add(a, uint32(av)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, dj, av, dk)
	a = m.M
	if x == 0 {
		goto ab
	}
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < br {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = br + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = x
	k = x
ad:
	do = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[357])))
	dp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bu == 0 {
		goto ae
	}
	dq = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, k, bt)
	a = m.M
	d = dq
af:
	bv = 466
	if d != 0 {
		goto ag
	}
	p = c
	q = 0
	r = bv
	goto b
w:
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
ah:
	df = m.G5
	if h != df {
		goto aa
	}
	l = c
	goto e
z:
	if l2 != 1 {
		goto V
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a4 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a4 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	c1 = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(c1)))
	if H < 1073741824 {
		goto aj
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c2
I:
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c4
	c5 = m.G11
	a6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < a6 {
		goto ak
	}
	c6 = m.G11
	*(*int32)(unsafe.Add(a, uint32(c6))) = a6 + 1
ak:
	c7 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c7
	c8 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < a7 {
		goto al
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = a7 + 1
al:
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = da
	db = m.G11
	n = *(*int32)(unsafe.Add(a, uint32(db)))
	if n < 1073741824 {
		goto am
	}
	dc = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dc
an:
	dd = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dd
J:
	w = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
	ap = m.G5
	h = ap
	c = w
	aq = ap
	ar = ap
	as = w
	at = w
	au = w
	goto w
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
A:
	ag = 0
	cH = m.G1
	cI = Fn8768(m, l3, l1+l2<<2, b+64, ag, b+112, l2, ae, cH+8351, ag)
	a = m.M
	if cI < ag {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aH != 0 {
		ah = aH
		goto ao
	}
	cJ = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aI {
		goto ap
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aI + 1
ap:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	ah = aJ
ao:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aK != 0 {
		ai = aK
		goto aq
	}
	cL = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aL {
		goto ar
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aL + 1
ar:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	ai = aM
aq:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aN != 0 {
		aj = aN
		goto as
	}
	cN = m.G11
	aO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aO {
		goto at
	}
	cO = m.G11
	*(*int32)(unsafe.Add(a, uint32(cO))) = aO + 1
at:
	aP = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	aj = aP
as:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aQ != 0 {
		ak = aQ
		goto au
	}
	cP = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aR {
		goto av
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aR + 1
av:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aS
	ak = aS
au:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aT != 0 {
		al = aT
		goto aw
	}
	cR = m.G11
	aU = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aU {
		goto ax
	}
	cS = m.G11
	*(*int32)(unsafe.Add(a, uint32(cS))) = aU + 1
ax:
	aV = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	al = aV
aw:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aW != 0 {
		am = aW
		goto ay
	}
	cT = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aX {
		goto az
	}
	cU = m.G11
	*(*int32)(unsafe.Add(a, uint32(cU))) = aX + 1
az:
	aY = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aY
	am = aY
ay:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aZ != 0 {
		an = aZ
		goto aA
	}
	cV = m.G11
	a0 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < a0 {
		goto aB
	}
	cW = m.G11
	*(*int32)(unsafe.Add(a, uint32(cW))) = a0 + 1
aB:
	a1 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	an = a1
aA:
	if l2 != 0 {
		h = ak
		c = al
		aq = ah
		ar = ai
		as = aj
		at = am
		au = an
		goto w
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cX != 0 {
		h = ak
		c = al
		aq = ah
		ar = ai
		as = aj
		at = am
		au = an
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 8351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 104795
	cY = m.G13
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, F+104387, b+32)
	a = m.M
	goto f
U:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aG {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	goto A
aj:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	if H == 1073741823 {
		goto I
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = H + 2
	goto I
aD:
	a9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(a9))) = n + 2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a9
	if 1073741821 < n {
		goto J
	}
	de = m.G11
	*(*int32)(unsafe.Add(a, uint32(de))) = n + 3
	goto J
am:
	a8 = m.G11
	*(*int32)(unsafe.Add(a, uint32(a8))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	if n != 1073741823 {
		goto aD
	}
	goto an
ab:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto K
	}
	dl = m.G17
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, bs, dm)
	a = m.M
	if dn != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	i = c
	j = 466
	goto a
K:
	aw = Fn8640(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aw
	if aw != 0 {
		k = aw
		goto ad
	}
	i = c
	j = 466
	goto a
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ae:
	dr = m.Env.PyObject_GetAttr(m, k, bt)
	a = m.M
	d = dr
	goto af
ag:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	ds = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[358])))
	dt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bz == 0 {
		goto aF
	}
	du = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, f, by)
	a = m.M
	g = du
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	if g != 0 {
		goto aH
	}
	s = 0
	t = c
	C = d
	u = 467
	goto u
aF:
	dv = m.Env.PyObject_GetAttr(m, f, by)
	a = m.M
	g = dv
	goto aG
aH:
	dw = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[359])))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bB == 0 {
		goto aI
	}
	dy = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, g, bA)
	a = m.M
	e = dy
aJ:
	if e != 0 {
		goto aK
	}
	p = c
	q = d
	r = 467
	goto b
aI:
	dz = m.Env.PyObject_GetAttr(m, g, bA)
	a = m.M
	e = dz
	goto aJ
aK:
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto M
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dA = m.G25
	if ax != dA {
		goto aL
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bE + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
aN:
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto N
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[360])))
	y = Fn8769(m, b+156, dN)
	a = m.M
	if y != 0 {
		goto aO
	}
	p = c
	q = d
	r = 467
	goto b
aL:
	dB = m.G24
	if ax != dB {
		goto aP
	}
	dC = m.G24
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+44))
	dE = m.T0[dD].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	R = dE
O:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = R
	if R != 0 {
		goto aN
	}
	s = e
	t = c
	C = d
	u = 467
	goto u
aP:
	dF = m.G23
	if ax == dF {
		dG = m.G23
		dH = *(*int32)(unsafe.Add(a, uint32(dG)+44))
		dI = m.T0[dH].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		R = dI
		goto O
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[361])))
	dL = m.Env.PyObject_Format(m, e, dK)
	a = m.M
	R = dL
	goto O
aO:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bH {
		goto P
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bI
	if bI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dP = m.G22
	if dO == dP {
		goto aQ
	}
	o = 0
	z = d
	bN = b + 68
	bO = -2147483646
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	dQ = m.G62
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dR
	bP = 0
	S = Fn8623(m, z, bN, bO, bP)
	a = m.M
	if o == bP {
		goto x
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto x
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto Q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bU {
		goto R
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	if S != 0 {
		goto aS
	}
	p = c
	q = 0
	r = bv
	goto b
aQ:
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bJ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bJ + 1
aT:
	bK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bK {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bK + 1
aU:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	o = aA
	z = az
	bN = b + 64
	bO = 3
	goto aR
aS:
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
T:
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bY + 1
aV:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		l = h
		goto e
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = h
	goto e
y:
	p = l
	q = aE
	r = aF
	goto b
X:
	if 1073741823 < aC {
		goto D
	}
	cd = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	ce = 0
	cf = 473
	if cd != 0 {
		aE = ce
		aF = cf
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aE = ce
	aF = cf
	goto y
Z:
	aE = 0
	aF = 472
	goto y
}
