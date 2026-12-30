//go:build !arm64 && !amd64

package p84

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p83"
	"unsafe"
)

func Fn745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dB, b, bi, dC, Z, bj, aD, bk, aE, bl, aF, dD, dE, aG, bm, aH int32
	var bn, aa, dF, dG, dH, aI, dI, dJ, bo, aJ, aK, bp, dK, bq, br, aL int32
	var E, F, dL, dM, dN, dO, bs, bt, aM, o, dP, aN, w, dQ, bu, aO int32
	var bv, aP, bw, dR, ab, e, f, bx, by, dS, aQ, dT, N, bz, bA, dU int32
	var dV, dW, aR, p, dX, dY, G, H, bB, bC, aS, aT, bD, bE, q, x int32
	var ac, ad, bF, I, bG, bH, bI, bJ, bK, ae, bL, bM, bN, bO, bP, bQ int32
	var af, bR, bS, bT, ag, bU, bV, aU, O, dZ, y, r, d0, bW, d1, d2 int32
	var d3, d4, d5, aV, bX, aW, bY, d6, bZ, aX, b0, d7, d8, aY, d9, ah int32
	var b1, ai, b2, b3, b4, aj, b5, b6, b7, b8, b9, ca, P, ea, aZ, z int32
	var eb, cb, a0, cc, ak, cd, ce, cf, cg, a1, ch, ci, cj, a2, ck, cl int32
	var a3, cm, ec, a4, i, j, cn, co, ed, a5, ee, Q, cp, cq, ef, eg int32
	var eh, a6, s, ei, ej, J, K, cr, cs, a7, a8, ct, cu, t, A, al int32
	var am, cv, L, cw, cx, cy, cz, cA, an, cB, cC, cD, cE, cF, cG, ao int32
	var cH, cI, k, ap, cJ, cK, cL, cM, ek, aq, B, u, el, cN, em, en int32
	var eo, ep, eq, a9, cO, ba, cP, er, cQ, bb, cR, es, et, bc, ar, eu int32
	var bd, ev, R, cS, cT, ew, ex, ey, cU, l, ez, cV, eA, cW, eB, eC int32
	var n, S, cX, cY, eD, eE, T, U, cZ, c0, be, bf, c1, c2, v, C int32
	var as, at, bg, V, c3, c4, c5, c6, W, bh, c7, c8, c, d, c9, au int32
	var da, db, dc, dd, de, df, dg, dh, di, h, D, av, dj, dk, aw, dl int32
	var dm, ax, dn, do, dp, dq, dr, g, ay, ds, dt, az, du, dv, X, aA int32
	var eF, eG, eH, aB, dw, dx, aC, dy, dz, dA, Y int32
	var eI int64
	_, _ = dH, eH
	dB = m.G0
	b = dB - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bi = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dC
	eI = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eI
	if l3 == 0 {
		goto O
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto g
	}
	if Z == 0 {
		goto O
	}
	bj = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto P
	case 2:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 21920
	dF = m.G12
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, aa+104287, b)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC == 0 {
		goto n
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dy {
		goto n
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dz
	if dz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
n:
	dA = m.G1
	Fn543(m, dA+52316, 643, dA+1637)
	a = m.M
	Y = 0
i:
	m.G0 = b + 96
	return Y
g:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dw {
		goto h
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dx
	if dx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 21920
	eF = m.G12
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, aA+104287, b+32)
	a = m.M
	goto g
ae:
	X = E + 2
	goto f
af:
	X = E + 3
	goto f
j:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aM = b + 60
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(o)+92))
	aN = dP
ag:
	w = *(*int32)(unsafe.Add(a, uint32(aN)))
	if w == 0 {
		goto ah
	}
	dQ = m.G5
	if w != dQ {
		goto ai
	}
ah:
	bu = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if bu != 0 {
		aN = bu
		goto ag
	}
	aO = 0
	ab = aO
	e = aO
	f = aO
aj:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bx
	by = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[2])))
	aQ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[3])))
	dT = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aQ, dT)
	a = m.M
	if N == bx {
		goto ak
	}
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bz + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	p = N
am:
	dX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dY = m.G21
	if dX == dY {
		goto an
	}
	q = 0
	x = p
	ac = aM
	ad = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	bF = 0
	I = Fn539(m, x, ac, ad, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	if q == bF {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bI {
		goto Q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bJ
	if bJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	if I == 0 {
		goto ao
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ab
	if ae == 0 {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bL {
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bM
	if bM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
q:
	if f == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if e == 0 {
		g = I
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		g = I
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		g = I
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = I
b:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay == 0 {
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ds {
		goto s
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dt
	if dt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az == 0 {
		Y = g
		goto i
	}
	du = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < du {
		Y = g
		goto i
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dv
	if dv != 0 {
		Y = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	Y = g
	goto i
R:
	bo = (2 - l2) & 3
	if bo == 0 {
		aL = l2
		goto ap
	}
	aJ = l2
	aK = b + 72 + l2<<2
	bp = bo
aq:
	dK = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dK == 0 {
		X = aJ
		goto f
	}
	bq = aJ + 1
	br = bp + -1
	if br != 0 {
		aJ = bq
		aK = aK + 4
		bp = br
		goto aq
	}
	aL = bq
ap:
	if uint32(l2+1) < 3 {
		goto j
	}
	E = aL
	F = b + 72 + aL<<2
ar:
	dL = *(*int32)(unsafe.Add(a, uint32(F)))
	if dL == 0 {
		X = E
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if dM != 0 {
		goto as
	}
	X = E + 1
	goto f
ab:
	aI = 0
	dI = m.G1
	dJ = Fn672(m, l3, bj, b+56, aI, b+72, l2, Z, dI+52982, aI)
	a = m.M
	if dJ < aI {
		goto g
	}
	goto R
O:
	if l2 != 2 {
		goto ad
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bm {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bm + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bn {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bn + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	goto j
P:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bl {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bl + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = 0
	dD = m.G1
	dE = Fn672(m, l3, bj, b+56, aF, b+72, l2, Z, dD+52982, aF)
	a = m.M
	if dE < aF {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto R
ac:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bk {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bk + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	goto P
as:
	dN = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if dN == 0 {
		goto ae
	}
	dO = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if dO == 0 {
		goto af
	}
	bs = E + 4
	if bs != 2 {
		E = bs
		F = F + 16
		goto ar
	}
	goto j
ai:
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bv + 1
ax:
	aP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bw + 1
ay:
	dR = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	ab = w
	e = dR
	f = aP
	goto aj
d:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == bT {
		goto t
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bU {
		goto t
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bV
	if bV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	O = *(*int32)(unsafe.Add(a, uint32(o)+88))
	dZ = m.G22
	if O == aU {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(O)+4))
	r = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if y != r {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = 0
	ai = O
aA:
	b2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b2 {
		goto u
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b3
	if b3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
u:
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ab
	if aj == 0 {
		goto v
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b5 {
		goto v
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b6
	if b6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto x
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(P)+92))
	aZ = ea
aB:
	z = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if z == 0 {
		goto aC
	}
	eb = m.G5
	if z != eb {
		goto aD
	}
aC:
	cb = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if cb != 0 {
		aZ = cb
		goto aB
	}
	a0 = 0
	a4 = a0
	i = a0
	j = a0
aE:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn
	co = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[2])))
	a5 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[4])))
	ee = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, ed, a5, ee)
	a = m.M
	if Q == cn {
		goto aF
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cp {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cp + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	s = Q
aH:
	ei = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ej = m.G21
	if ei == ej {
		goto aI
	}
	t = 0
	A = s
	al = -2147483647
	am = aM
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	cv = 0
	L = Fn539(m, A, am, al, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	if t == cv {
		goto z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cw {
		goto z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cx
	if cx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cy {
		goto S
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cz
	if cz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	if L == 0 {
		goto aJ
	}
	cA = *(*int32)(unsafe.Add(a, uint32(P)+92))
	an = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = a4
	if an == 0 {
		goto A
	}
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cB {
		goto A
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cC
	if cC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
A:
	if j == 0 {
		goto B
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		goto B
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if i == 0 {
		g = L
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cF {
		g = L
		goto b
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cG
	if cG != 0 {
		g = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = L
	goto b
ak:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aK
	}
	dU = m.G16
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bA, dV)
	a = m.M
	if dW == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aR = Fn546(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	if aR == 0 {
		goto d
	}
	p = aR
	goto am
an:
	G = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bB + 1
aL:
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bC + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	aS = 2
	aT = b + 56
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		q = G
		x = H
		ac = aT
		ad = aS
		goto o
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		q = G
		x = H
		ac = aT
		ad = aS
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = G
	x = H
	ac = aT
	ad = aS
	goto o
ao:
	af = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if af == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bR {
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bS
	if bS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto d
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if av == 0 {
		goto C
	}
	dj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dj {
		goto C
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dk
	if dk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
C:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw == 0 {
		goto D
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dl {
		goto D
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dm
	if dm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
D:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == 0 {
		goto E
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dn {
		goto E
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = do
	if do != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
E:
	if h == 0 {
		goto F
	}
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	dr = m.G1
	Fn543(m, dr+52316, D, dr+1637)
	a = m.M
	g = 0
	goto b
T:
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	h = dh
	D = di
	goto c
aD:
	cl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cl {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cl + 1
aN:
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cm {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cm + 1
aO:
	ec = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	a4 = z
	i = ec
	j = a3
	goto aE
k:
	cc = *(*int32)(unsafe.Add(a, uint32(o)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ab
	if ak == 0 {
		goto G
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cd {
		goto G
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ce
	if ce != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	if f == 0 {
		goto H
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto H
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cg
	if cg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	a1 = 0
	ch = 646
	if e == a1 {
		h = a1
		D = ch
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		h = a1
		D = ch
		goto c
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	a2 = 0
	ck = 646
	if cj == a2 {
		dg = e
		dh = a2
		di = ck
		goto T
	}
	h = a2
	D = ck
	goto c
az:
	d0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(d0)+84))
	if bW&67108864 == 0 {
		goto aP
	}
	d1 = Fn730(m, y, r)
	a = m.M
	aY = d1
U:
	if aY == 0 {
		goto k
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+88))
	ah = d9
V:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = b1
	if ah == b1 {
		goto u
	}
	ai = ah
	goto aA
aP:
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+84))
	if -1 < d3 {
		goto l
	}
	if -1 < bW {
		goto l
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if d4&1073741824 == 0 {
		goto l
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if d5&64 == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)+172))
	if aV == 0 {
		goto aQ
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if bX < 1 {
		goto k
	}
	aW = aV + 16
	bY = bX
aR:
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if d6 == r {
		ah = O
		goto V
	}
	bZ = bY + -1
	if bZ == 0 {
		goto k
	}
	aW = aW + 4
	bY = bZ
	goto aR
l:
	d8 = m.Env.PyErr_GivenExceptionMatches(m, y, r)
	a = m.M
	aY = d8
	goto U
aQ:
	aX = y
aS:
	if aX == 0 {
		goto aT
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aX)+128))
	if b0 != r {
		aX = b0
		goto aS
	}
	ah = O
	goto V
aT:
	d7 = m.G18
	aY = base.B2i32(r == d7)
	goto U
e:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == k {
		goto I
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cJ {
		goto I
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cK
	if cK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
I:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(P)+88))
	ek = m.G22
	aq = 651
	if cM == cL {
		c = k
		d = aq
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ek)))
	if B == u {
		goto J
	}
	el = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(el)+84))
	if cN&67108864 == 0 {
		goto aU
	}
	em = Fn730(m, B, u)
	a = m.M
	bc = em
W:
	if bc == 0 {
		c = k
		d = aq
		goto a
	}
J:
	ar = m.G1
	Fn543(m, ar+52316, 651, ar+1637)
	a = m.M
	Fn700(m, P, b+92, b+88, b+84)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[2])))
	bd = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[5])))
	ev = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eu, bd, ev)
	a = m.M
	if R == 0 {
		goto aV
	}
	cS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cS {
		l = R
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cS + 1
	l = R
X:
	ez = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[6])))
	eA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if cW == 0 {
		goto aW
	}
	eB = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, l, cV)
	a = m.M
	n = eB
aX:
	S = 653
	if n != 0 {
		goto aY
	}
	c = l
	d = S
a:
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+92))
	au = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = a4
	if au == 0 {
		goto K
	}
	da = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < da {
		goto K
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = db
	if db != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
K:
	if j == 0 {
		goto L
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dc {
		goto L
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dd
	if dd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if i == 0 {
		h = c
		D = d
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < de {
		h = c
		D = d
		goto c
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = df
	if df != 0 {
		h = c
		D = d
		goto c
	}
	dg = i
	dh = c
	di = d
	goto T
aF:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto aZ
	}
	ef = m.G16
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, cq, eg)
	a = m.M
	if eh == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	a6 = Fn546(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	if a6 == 0 {
		goto e
	}
	s = a6
	goto aH
aI:
	J = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cr {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cr + 1
a0:
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cs {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cs + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	a7 = 2
	a8 = b + 56
	ct = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ct {
		t = J
		A = K
		al = a7
		am = a8
		goto y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cu
	if cu != 0 {
		t = J
		A = K
		al = a7
		am = a8
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	t = J
	A = K
	al = a7
	am = a8
	goto y
aJ:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ao == 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cH {
		goto e
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cI
	if cI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto e
aU:
	en = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+84))
	if -1 < eo {
		goto m
	}
	if -1 < cN {
		goto m
	}
	ep = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if ep&1073741824 == 0 {
		goto m
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if eq&64 == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if a9 == 0 {
		goto a2
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if cO < 1 {
		c = k
		d = aq
		goto a
	}
	ba = a9 + 16
	cP = cO
a3:
	er = *(*int32)(unsafe.Add(a, uint32(ba)))
	if er == u {
		goto J
	}
	cQ = cP + -1
	if cQ == 0 {
		c = k
		d = aq
		goto a
	}
	ba = ba + 4
	cP = cQ
	goto a3
m:
	et = m.Env.PyErr_GivenExceptionMatches(m, B, u)
	a = m.M
	bc = et
	goto W
a2:
	bb = B
a4:
	if bb == 0 {
		goto a5
	}
	cR = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if cR != u {
		bb = cR
		goto a4
	}
	goto J
a5:
	es = m.G18
	bc = base.B2i32(u == es)
	goto W
aV:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto Y
	}
	ew = m.G16
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, cT, ex)
	a = m.M
	if ey != 0 {
		goto a6
	}
	c = k
	d = 653
	goto a
Y:
	cU = Fn546(m, bd)
	a = m.M
	if cU != 0 {
		l = cU
		goto X
	}
	c = k
	d = 653
	goto a
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aW:
	eC = m.Env.PyObject_GetAttr(m, l, cV)
	a = m.M
	n = eC
	goto aX
aY:
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cX {
		goto Z
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cY
	if cY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	eD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eE = m.G21
	if eD == eE {
		goto a7
	}
	v = 0
	C = n
	as = -2147483648
	at = aM
M:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	V = Fn539(m, C, at, as, bg)
	a = m.M
	if v == bg {
		goto N
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto N
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c4
	if c4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	c5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c5 {
		goto aa
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c6
	if c6 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	W = 0
	if V == W {
		c = W
		d = S
		goto a
	}
	bh = 0
	Fn578(m, V, bh, bh, bh)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c7 {
		c = W
		d = S
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c8
	if c8 != 0 {
		c = W
		d = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	c = W
	d = S
	goto a
a7:
	T = *(*int32)(unsafe.Add(a, uint32(n)+8))
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cZ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cZ + 1
a8:
	c0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = c0 + 1
a9:
	be = 1
	bf = b + 56
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		v = U
		C = T
		as = be
		at = bf
		goto M
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		v = U
		C = T
		as = be
		at = bf
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	v = U
	C = T
	as = be
	at = bf
	goto M
}
func Fn749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dB, b, bi, dC, Z, bj, aD, bk, aE, bl, aF, dD, dE, aG, bm, aH int32
	var bn, aa, dF, dG, dH, aI, dI, dJ, bo, aJ, aK, bp, dK, bq, br, aL int32
	var E, F, dL, dM, dN, dO, bs, bt, aM, o, dP, aN, w, dQ, bu, aO int32
	var bv, aP, bw, dR, ab, e, f, bx, by, dS, aQ, dT, N, bz, bA, dU int32
	var dV, dW, aR, p, dX, dY, G, H, bB, bC, aS, aT, bD, bE, q, x int32
	var ac, ad, bF, I, bG, bH, bI, bJ, bK, ae, bL, bM, bN, bO, bP, bQ int32
	var af, bR, bS, bT, ag, bU, bV, aU, O, dZ, y, r, d0, bW, d1, d2 int32
	var d3, d4, d5, aV, bX, aW, bY, d6, bZ, aX, b0, d7, d8, aY, d9, ah int32
	var b1, ai, b2, b3, b4, aj, b5, b6, b7, b8, b9, ca, P, ea, aZ, z int32
	var eb, cb, a0, cc, ak, cd, ce, cf, cg, a1, ch, ci, cj, a2, ck, cl int32
	var a3, cm, ec, a4, i, j, cn, co, ed, a5, ee, Q, cp, cq, ef, eg int32
	var eh, a6, s, ei, ej, J, K, cr, cs, a7, a8, ct, cu, t, A, al int32
	var am, cv, L, cw, cx, cy, cz, cA, an, cB, cC, cD, cE, cF, cG, ao int32
	var cH, cI, k, ap, cJ, cK, cL, cM, ek, aq, B, u, el, cN, em, en int32
	var eo, ep, eq, a9, cO, ba, cP, er, cQ, bb, cR, es, et, bc, ar, eu int32
	var bd, ev, R, cS, cT, ew, ex, ey, cU, l, ez, cV, eA, cW, eB, eC int32
	var n, S, cX, cY, eD, eE, T, U, cZ, c0, be, bf, c1, c2, v, C int32
	var as, at, bg, V, c3, c4, c5, c6, W, bh, c7, c8, c, d, c9, au int32
	var da, db, dc, dd, de, df, dg, dh, di, h, D, av, dj, dk, aw, dl int32
	var dm, ax, dn, do, dp, dq, dr, g, ay, ds, dt, az, du, dv, X, aA int32
	var eF, eG, eH, aB, dw, dx, aC, dy, dz, dA, Y int32
	var eI int64
	_, _ = dH, eH
	dB = m.G0
	b = dB - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bi = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dC
	eI = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eI
	if l3 == 0 {
		goto O
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto g
	}
	if Z == 0 {
		goto O
	}
	bj = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto P
	case 2:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 21920
	dF = m.G12
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, aa+104287, b)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC == 0 {
		goto n
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dy {
		goto n
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dz
	if dz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
n:
	dA = m.G1
	Fn543(m, dA+52945, 667, dA+1637)
	a = m.M
	Y = 0
i:
	m.G0 = b + 96
	return Y
g:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dw {
		goto h
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dx
	if dx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 21920
	eF = m.G12
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, aA+104287, b+32)
	a = m.M
	goto g
ae:
	X = E + 2
	goto f
af:
	X = E + 3
	goto f
j:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aM = b + 60
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(o)+92))
	aN = dP
ag:
	w = *(*int32)(unsafe.Add(a, uint32(aN)))
	if w == 0 {
		goto ah
	}
	dQ = m.G5
	if w != dQ {
		goto ai
	}
ah:
	bu = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if bu != 0 {
		aN = bu
		goto ag
	}
	aO = 0
	ab = aO
	e = aO
	f = aO
aj:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bx
	by = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[2])))
	aQ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[7])))
	dT = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aQ, dT)
	a = m.M
	if N == bx {
		goto ak
	}
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bz + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	p = N
am:
	dX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dY = m.G21
	if dX == dY {
		goto an
	}
	q = 0
	x = p
	ac = aM
	ad = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	bF = 0
	I = Fn539(m, x, ac, ad, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	if q == bF {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bI {
		goto Q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bJ
	if bJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	if I == 0 {
		goto ao
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ab
	if ae == 0 {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bL {
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bM
	if bM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
q:
	if f == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if e == 0 {
		g = I
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		g = I
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		g = I
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = I
b:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay == 0 {
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ds {
		goto s
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dt
	if dt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az == 0 {
		Y = g
		goto i
	}
	du = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < du {
		Y = g
		goto i
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dv
	if dv != 0 {
		Y = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	Y = g
	goto i
R:
	bo = (2 - l2) & 3
	if bo == 0 {
		aL = l2
		goto ap
	}
	aJ = l2
	aK = b + 72 + l2<<2
	bp = bo
aq:
	dK = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dK == 0 {
		X = aJ
		goto f
	}
	bq = aJ + 1
	br = bp + -1
	if br != 0 {
		aJ = bq
		aK = aK + 4
		bp = br
		goto aq
	}
	aL = bq
ap:
	if uint32(l2+1) < 3 {
		goto j
	}
	E = aL
	F = b + 72 + aL<<2
ar:
	dL = *(*int32)(unsafe.Add(a, uint32(F)))
	if dL == 0 {
		X = E
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if dM != 0 {
		goto as
	}
	X = E + 1
	goto f
ab:
	aI = 0
	dI = m.G1
	dJ = Fn672(m, l3, bj, b+56, aI, b+72, l2, Z, dI+52982, aI)
	a = m.M
	if dJ < aI {
		goto g
	}
	goto R
O:
	if l2 != 2 {
		goto ad
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bm {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bm + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bn {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bn + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	goto j
P:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bl {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bl + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = 0
	dD = m.G1
	dE = Fn672(m, l3, bj, b+56, aF, b+72, l2, Z, dD+52982, aF)
	a = m.M
	if dE < aF {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto R
ac:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bk {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bk + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	goto P
as:
	dN = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if dN == 0 {
		goto ae
	}
	dO = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if dO == 0 {
		goto af
	}
	bs = E + 4
	if bs != 2 {
		E = bs
		F = F + 16
		goto ar
	}
	goto j
ai:
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bv + 1
ax:
	aP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bw + 1
ay:
	dR = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	ab = w
	e = dR
	f = aP
	goto aj
d:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == bT {
		goto t
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bU {
		goto t
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bV
	if bV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	O = *(*int32)(unsafe.Add(a, uint32(o)+88))
	dZ = m.G22
	if O == aU {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(O)+4))
	r = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if y != r {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = 0
	ai = O
aA:
	b2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b2 {
		goto u
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b3
	if b3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
u:
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ab
	if aj == 0 {
		goto v
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b5 {
		goto v
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b6
	if b6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto x
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(P)+92))
	aZ = ea
aB:
	z = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if z == 0 {
		goto aC
	}
	eb = m.G5
	if z != eb {
		goto aD
	}
aC:
	cb = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if cb != 0 {
		aZ = cb
		goto aB
	}
	a0 = 0
	a4 = a0
	i = a0
	j = a0
aE:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn
	co = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[2])))
	a5 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[8])))
	ee = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, ed, a5, ee)
	a = m.M
	if Q == cn {
		goto aF
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cp {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cp + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	s = Q
aH:
	ei = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ej = m.G21
	if ei == ej {
		goto aI
	}
	t = 0
	A = s
	al = -2147483647
	am = aM
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	cv = 0
	L = Fn539(m, A, am, al, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	if t == cv {
		goto z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cw {
		goto z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cx
	if cx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cy {
		goto S
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cz
	if cz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	if L == 0 {
		goto aJ
	}
	cA = *(*int32)(unsafe.Add(a, uint32(P)+92))
	an = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = a4
	if an == 0 {
		goto A
	}
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cB {
		goto A
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cC
	if cC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
A:
	if j == 0 {
		goto B
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		goto B
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if i == 0 {
		g = L
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cF {
		g = L
		goto b
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cG
	if cG != 0 {
		g = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = L
	goto b
ak:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aK
	}
	dU = m.G16
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bA, dV)
	a = m.M
	if dW == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aR = Fn546(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	if aR == 0 {
		goto d
	}
	p = aR
	goto am
an:
	G = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bB + 1
aL:
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bC + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	aS = 2
	aT = b + 56
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		q = G
		x = H
		ac = aT
		ad = aS
		goto o
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		q = G
		x = H
		ac = aT
		ad = aS
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = G
	x = H
	ac = aT
	ad = aS
	goto o
ao:
	af = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if af == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bR {
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bS
	if bS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto d
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if av == 0 {
		goto C
	}
	dj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dj {
		goto C
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dk
	if dk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
C:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw == 0 {
		goto D
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dl {
		goto D
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dm
	if dm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
D:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == 0 {
		goto E
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dn {
		goto E
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = do
	if do != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
E:
	if h == 0 {
		goto F
	}
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	dr = m.G1
	Fn543(m, dr+52945, D, dr+1637)
	a = m.M
	g = 0
	goto b
T:
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	h = dh
	D = di
	goto c
aD:
	cl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cl {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cl + 1
aN:
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cm {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cm + 1
aO:
	ec = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	a4 = z
	i = ec
	j = a3
	goto aE
k:
	cc = *(*int32)(unsafe.Add(a, uint32(o)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ab
	if ak == 0 {
		goto G
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cd {
		goto G
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ce
	if ce != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	if f == 0 {
		goto H
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto H
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cg
	if cg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	a1 = 0
	ch = 670
	if e == a1 {
		h = a1
		D = ch
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		h = a1
		D = ch
		goto c
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	a2 = 0
	ck = 670
	if cj == a2 {
		dg = e
		dh = a2
		di = ck
		goto T
	}
	h = a2
	D = ck
	goto c
az:
	d0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(d0)+84))
	if bW&67108864 == 0 {
		goto aP
	}
	d1 = Fn730(m, y, r)
	a = m.M
	aY = d1
U:
	if aY == 0 {
		goto k
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+88))
	ah = d9
V:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = b1
	if ah == b1 {
		goto u
	}
	ai = ah
	goto aA
aP:
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+84))
	if -1 < d3 {
		goto l
	}
	if -1 < bW {
		goto l
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if d4&1073741824 == 0 {
		goto l
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if d5&64 == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)+172))
	if aV == 0 {
		goto aQ
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if bX < 1 {
		goto k
	}
	aW = aV + 16
	bY = bX
aR:
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if d6 == r {
		ah = O
		goto V
	}
	bZ = bY + -1
	if bZ == 0 {
		goto k
	}
	aW = aW + 4
	bY = bZ
	goto aR
l:
	d8 = m.Env.PyErr_GivenExceptionMatches(m, y, r)
	a = m.M
	aY = d8
	goto U
aQ:
	aX = y
aS:
	if aX == 0 {
		goto aT
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aX)+128))
	if b0 != r {
		aX = b0
		goto aS
	}
	ah = O
	goto V
aT:
	d7 = m.G18
	aY = base.B2i32(r == d7)
	goto U
e:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == k {
		goto I
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cJ {
		goto I
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cK
	if cK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
I:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(P)+88))
	ek = m.G22
	aq = 675
	if cM == cL {
		c = k
		d = aq
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ek)))
	if B == u {
		goto J
	}
	el = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(el)+84))
	if cN&67108864 == 0 {
		goto aU
	}
	em = Fn730(m, B, u)
	a = m.M
	bc = em
W:
	if bc == 0 {
		c = k
		d = aq
		goto a
	}
J:
	ar = m.G1
	Fn543(m, ar+52945, 675, ar+1637)
	a = m.M
	Fn700(m, P, b+92, b+88, b+84)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[2])))
	bd = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[5])))
	ev = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eu, bd, ev)
	a = m.M
	if R == 0 {
		goto aV
	}
	cS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cS {
		l = R
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cS + 1
	l = R
X:
	ez = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[9])))
	eA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if cW == 0 {
		goto aW
	}
	eB = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, l, cV)
	a = m.M
	n = eB
aX:
	S = 677
	if n != 0 {
		goto aY
	}
	c = l
	d = S
a:
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+92))
	au = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = a4
	if au == 0 {
		goto K
	}
	da = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < da {
		goto K
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = db
	if db != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
K:
	if j == 0 {
		goto L
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dc {
		goto L
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dd
	if dd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if i == 0 {
		h = c
		D = d
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < de {
		h = c
		D = d
		goto c
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = df
	if df != 0 {
		h = c
		D = d
		goto c
	}
	dg = i
	dh = c
	di = d
	goto T
aF:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto aZ
	}
	ef = m.G16
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, cq, eg)
	a = m.M
	if eh == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	a6 = Fn546(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	if a6 == 0 {
		goto e
	}
	s = a6
	goto aH
aI:
	J = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cr {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cr + 1
a0:
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cs {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cs + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	a7 = 2
	a8 = b + 56
	ct = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ct {
		t = J
		A = K
		al = a7
		am = a8
		goto y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cu
	if cu != 0 {
		t = J
		A = K
		al = a7
		am = a8
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	t = J
	A = K
	al = a7
	am = a8
	goto y
aJ:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ao == 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cH {
		goto e
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cI
	if cI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto e
aU:
	en = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+84))
	if -1 < eo {
		goto m
	}
	if -1 < cN {
		goto m
	}
	ep = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if ep&1073741824 == 0 {
		goto m
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if eq&64 == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if a9 == 0 {
		goto a2
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if cO < 1 {
		c = k
		d = aq
		goto a
	}
	ba = a9 + 16
	cP = cO
a3:
	er = *(*int32)(unsafe.Add(a, uint32(ba)))
	if er == u {
		goto J
	}
	cQ = cP + -1
	if cQ == 0 {
		c = k
		d = aq
		goto a
	}
	ba = ba + 4
	cP = cQ
	goto a3
m:
	et = m.Env.PyErr_GivenExceptionMatches(m, B, u)
	a = m.M
	bc = et
	goto W
a2:
	bb = B
a4:
	if bb == 0 {
		goto a5
	}
	cR = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if cR != u {
		bb = cR
		goto a4
	}
	goto J
a5:
	es = m.G18
	bc = base.B2i32(u == es)
	goto W
aV:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto Y
	}
	ew = m.G16
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, cT, ex)
	a = m.M
	if ey != 0 {
		goto a6
	}
	c = k
	d = 677
	goto a
Y:
	cU = Fn546(m, bd)
	a = m.M
	if cU != 0 {
		l = cU
		goto X
	}
	c = k
	d = 677
	goto a
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aW:
	eC = m.Env.PyObject_GetAttr(m, l, cV)
	a = m.M
	n = eC
	goto aX
aY:
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cX {
		goto Z
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cY
	if cY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	eD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eE = m.G21
	if eD == eE {
		goto a7
	}
	v = 0
	C = n
	as = -2147483648
	at = aM
M:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	V = Fn539(m, C, at, as, bg)
	a = m.M
	if v == bg {
		goto N
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto N
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c4
	if c4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	c5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c5 {
		goto aa
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c6
	if c6 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	W = 0
	if V == W {
		c = W
		d = S
		goto a
	}
	bh = 0
	Fn578(m, V, bh, bh, bh)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c7 {
		c = W
		d = S
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c8
	if c8 != 0 {
		c = W
		d = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	c = W
	d = S
	goto a
a7:
	T = *(*int32)(unsafe.Add(a, uint32(n)+8))
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cZ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cZ + 1
a8:
	c0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = c0 + 1
a9:
	be = 1
	bf = b + 56
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		v = U
		C = T
		as = be
		at = bf
		goto M
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		v = U
		C = T
		as = be
		at = bf
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	v = U
	C = T
	as = be
	at = bf
	goto M
}
func Fn753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dB, b, bi, dC, Z, bj, aD, bk, aE, bl, aF, dD, dE, aG, bm, aH int32
	var bn, aa, dF, dG, dH, aI, dI, dJ, bo, aJ, aK, bp, dK, bq, br, aL int32
	var E, F, dL, dM, dN, dO, bs, bt, aM, o, dP, aN, w, dQ, bu, aO int32
	var bv, aP, bw, dR, ab, e, f, bx, by, dS, aQ, dT, N, bz, bA, dU int32
	var dV, dW, aR, p, dX, dY, G, H, bB, bC, aS, aT, bD, bE, q, x int32
	var ac, ad, bF, I, bG, bH, bI, bJ, bK, ae, bL, bM, bN, bO, bP, bQ int32
	var af, bR, bS, bT, ag, bU, bV, aU, O, dZ, y, r, d0, bW, d1, d2 int32
	var d3, d4, d5, aV, bX, aW, bY, d6, bZ, aX, b0, d7, d8, aY, d9, ah int32
	var b1, ai, b2, b3, b4, aj, b5, b6, b7, b8, b9, ca, P, ea, aZ, z int32
	var eb, cb, a0, cc, ak, cd, ce, cf, cg, a1, ch, ci, cj, a2, ck, cl int32
	var a3, cm, ec, a4, i, j, cn, co, ed, a5, ee, Q, cp, cq, ef, eg int32
	var eh, a6, s, ei, ej, J, K, cr, cs, a7, a8, ct, cu, t, A, al int32
	var am, cv, L, cw, cx, cy, cz, cA, an, cB, cC, cD, cE, cF, cG, ao int32
	var cH, cI, k, ap, cJ, cK, cL, cM, ek, aq, B, u, el, cN, em, en int32
	var eo, ep, eq, a9, cO, ba, cP, er, cQ, bb, cR, es, et, bc, ar, eu int32
	var bd, ev, R, cS, cT, ew, ex, ey, cU, l, ez, cV, eA, cW, eB, eC int32
	var n, S, cX, cY, eD, eE, T, U, cZ, c0, be, bf, c1, c2, v, C int32
	var as, at, bg, V, c3, c4, c5, c6, W, bh, c7, c8, c, d, c9, au int32
	var da, db, dc, dd, de, df, dg, dh, di, h, D, av, dj, dk, aw, dl int32
	var dm, ax, dn, do, dp, dq, dr, g, ay, ds, dt, az, du, dv, X, aA int32
	var eF, eG, eH, aB, dw, dx, aC, dy, dz, dA, Y int32
	var eI int64
	_, _ = dH, eH
	dB = m.G0
	b = dB - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bi = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dC
	eI = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eI
	if l3 == 0 {
		goto O
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto g
	}
	if Z == 0 {
		goto O
	}
	bj = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto P
	case 2:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 21920
	dF = m.G12
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, aa+104287, b)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC == 0 {
		goto n
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dy {
		goto n
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dz
	if dz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
n:
	dA = m.G1
	Fn543(m, dA+52714, 689, dA+1637)
	a = m.M
	Y = 0
i:
	m.G0 = b + 96
	return Y
g:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dw {
		goto h
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dx
	if dx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 21920
	eF = m.G12
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, aA+104287, b+32)
	a = m.M
	goto g
ae:
	X = E + 2
	goto f
af:
	X = E + 3
	goto f
j:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aM = b + 60
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(o)+92))
	aN = dP
ag:
	w = *(*int32)(unsafe.Add(a, uint32(aN)))
	if w == 0 {
		goto ah
	}
	dQ = m.G5
	if w != dQ {
		goto ai
	}
ah:
	bu = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if bu != 0 {
		aN = bu
		goto ag
	}
	aO = 0
	ab = aO
	e = aO
	f = aO
aj:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bx
	by = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[2])))
	aQ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[10])))
	dT = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aQ, dT)
	a = m.M
	if N == bx {
		goto ak
	}
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bz + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	p = N
am:
	dX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dY = m.G21
	if dX == dY {
		goto an
	}
	q = 0
	x = p
	ac = aM
	ad = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	bF = 0
	I = Fn539(m, x, ac, ad, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	if q == bF {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bI {
		goto Q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bJ
	if bJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	if I == 0 {
		goto ao
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ab
	if ae == 0 {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bL {
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bM
	if bM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
q:
	if f == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if e == 0 {
		g = I
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		g = I
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		g = I
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = I
b:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay == 0 {
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ds {
		goto s
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dt
	if dt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az == 0 {
		Y = g
		goto i
	}
	du = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < du {
		Y = g
		goto i
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dv
	if dv != 0 {
		Y = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	Y = g
	goto i
R:
	bo = (2 - l2) & 3
	if bo == 0 {
		aL = l2
		goto ap
	}
	aJ = l2
	aK = b + 72 + l2<<2
	bp = bo
aq:
	dK = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dK == 0 {
		X = aJ
		goto f
	}
	bq = aJ + 1
	br = bp + -1
	if br != 0 {
		aJ = bq
		aK = aK + 4
		bp = br
		goto aq
	}
	aL = bq
ap:
	if uint32(l2+1) < 3 {
		goto j
	}
	E = aL
	F = b + 72 + aL<<2
ar:
	dL = *(*int32)(unsafe.Add(a, uint32(F)))
	if dL == 0 {
		X = E
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if dM != 0 {
		goto as
	}
	X = E + 1
	goto f
ab:
	aI = 0
	dI = m.G1
	dJ = Fn672(m, l3, bj, b+56, aI, b+72, l2, Z, dI+52982, aI)
	a = m.M
	if dJ < aI {
		goto g
	}
	goto R
O:
	if l2 != 2 {
		goto ad
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bm {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bm + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bn {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bn + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	goto j
P:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bl {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bl + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = 0
	dD = m.G1
	dE = Fn672(m, l3, bj, b+56, aF, b+72, l2, Z, dD+52982, aF)
	a = m.M
	if dE < aF {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto R
ac:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bk {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bk + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	goto P
as:
	dN = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if dN == 0 {
		goto ae
	}
	dO = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if dO == 0 {
		goto af
	}
	bs = E + 4
	if bs != 2 {
		E = bs
		F = F + 16
		goto ar
	}
	goto j
ai:
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bv + 1
ax:
	aP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bw + 1
ay:
	dR = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	ab = w
	e = dR
	f = aP
	goto aj
d:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == bT {
		goto t
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bU {
		goto t
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bV
	if bV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	O = *(*int32)(unsafe.Add(a, uint32(o)+88))
	dZ = m.G22
	if O == aU {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(O)+4))
	r = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if y != r {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = 0
	ai = O
aA:
	b2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b2 {
		goto u
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b3
	if b3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
u:
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ab
	if aj == 0 {
		goto v
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b5 {
		goto v
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b6
	if b6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto x
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(P)+92))
	aZ = ea
aB:
	z = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if z == 0 {
		goto aC
	}
	eb = m.G5
	if z != eb {
		goto aD
	}
aC:
	cb = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if cb != 0 {
		aZ = cb
		goto aB
	}
	a0 = 0
	a4 = a0
	i = a0
	j = a0
aE:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn
	co = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[2])))
	a5 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[11])))
	ee = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, ed, a5, ee)
	a = m.M
	if Q == cn {
		goto aF
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cp {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cp + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	s = Q
aH:
	ei = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ej = m.G21
	if ei == ej {
		goto aI
	}
	t = 0
	A = s
	al = -2147483647
	am = aM
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	cv = 0
	L = Fn539(m, A, am, al, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	if t == cv {
		goto z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cw {
		goto z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cx
	if cx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cy {
		goto S
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cz
	if cz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	if L == 0 {
		goto aJ
	}
	cA = *(*int32)(unsafe.Add(a, uint32(P)+92))
	an = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = a4
	if an == 0 {
		goto A
	}
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cB {
		goto A
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cC
	if cC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
A:
	if j == 0 {
		goto B
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		goto B
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if i == 0 {
		g = L
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cF {
		g = L
		goto b
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cG
	if cG != 0 {
		g = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = L
	goto b
ak:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aK
	}
	dU = m.G16
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bA, dV)
	a = m.M
	if dW == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aR = Fn546(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	if aR == 0 {
		goto d
	}
	p = aR
	goto am
an:
	G = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bB + 1
aL:
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bC + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	aS = 2
	aT = b + 56
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		q = G
		x = H
		ac = aT
		ad = aS
		goto o
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		q = G
		x = H
		ac = aT
		ad = aS
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = G
	x = H
	ac = aT
	ad = aS
	goto o
ao:
	af = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if af == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bR {
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bS
	if bS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto d
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if av == 0 {
		goto C
	}
	dj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dj {
		goto C
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dk
	if dk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
C:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw == 0 {
		goto D
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dl {
		goto D
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dm
	if dm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
D:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == 0 {
		goto E
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dn {
		goto E
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = do
	if do != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
E:
	if h == 0 {
		goto F
	}
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	dr = m.G1
	Fn543(m, dr+52714, D, dr+1637)
	a = m.M
	g = 0
	goto b
T:
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	h = dh
	D = di
	goto c
aD:
	cl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cl {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cl + 1
aN:
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cm {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cm + 1
aO:
	ec = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	a4 = z
	i = ec
	j = a3
	goto aE
k:
	cc = *(*int32)(unsafe.Add(a, uint32(o)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ab
	if ak == 0 {
		goto G
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cd {
		goto G
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ce
	if ce != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	if f == 0 {
		goto H
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto H
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cg
	if cg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	a1 = 0
	ch = 694
	if e == a1 {
		h = a1
		D = ch
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		h = a1
		D = ch
		goto c
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	a2 = 0
	ck = 694
	if cj == a2 {
		dg = e
		dh = a2
		di = ck
		goto T
	}
	h = a2
	D = ck
	goto c
az:
	d0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(d0)+84))
	if bW&67108864 == 0 {
		goto aP
	}
	d1 = Fn730(m, y, r)
	a = m.M
	aY = d1
U:
	if aY == 0 {
		goto k
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+88))
	ah = d9
V:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = b1
	if ah == b1 {
		goto u
	}
	ai = ah
	goto aA
aP:
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+84))
	if -1 < d3 {
		goto l
	}
	if -1 < bW {
		goto l
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if d4&1073741824 == 0 {
		goto l
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if d5&64 == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)+172))
	if aV == 0 {
		goto aQ
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if bX < 1 {
		goto k
	}
	aW = aV + 16
	bY = bX
aR:
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if d6 == r {
		ah = O
		goto V
	}
	bZ = bY + -1
	if bZ == 0 {
		goto k
	}
	aW = aW + 4
	bY = bZ
	goto aR
l:
	d8 = m.Env.PyErr_GivenExceptionMatches(m, y, r)
	a = m.M
	aY = d8
	goto U
aQ:
	aX = y
aS:
	if aX == 0 {
		goto aT
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aX)+128))
	if b0 != r {
		aX = b0
		goto aS
	}
	ah = O
	goto V
aT:
	d7 = m.G18
	aY = base.B2i32(r == d7)
	goto U
e:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == k {
		goto I
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cJ {
		goto I
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cK
	if cK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
I:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(P)+88))
	ek = m.G22
	aq = 699
	if cM == cL {
		c = k
		d = aq
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ek)))
	if B == u {
		goto J
	}
	el = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(el)+84))
	if cN&67108864 == 0 {
		goto aU
	}
	em = Fn730(m, B, u)
	a = m.M
	bc = em
W:
	if bc == 0 {
		c = k
		d = aq
		goto a
	}
J:
	ar = m.G1
	Fn543(m, ar+52714, 699, ar+1637)
	a = m.M
	Fn700(m, P, b+92, b+88, b+84)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[2])))
	bd = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[5])))
	ev = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eu, bd, ev)
	a = m.M
	if R == 0 {
		goto aV
	}
	cS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cS {
		l = R
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cS + 1
	l = R
X:
	ez = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[12])))
	eA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if cW == 0 {
		goto aW
	}
	eB = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, l, cV)
	a = m.M
	n = eB
aX:
	S = 701
	if n != 0 {
		goto aY
	}
	c = l
	d = S
a:
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+92))
	au = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = a4
	if au == 0 {
		goto K
	}
	da = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < da {
		goto K
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = db
	if db != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
K:
	if j == 0 {
		goto L
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dc {
		goto L
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dd
	if dd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if i == 0 {
		h = c
		D = d
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < de {
		h = c
		D = d
		goto c
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = df
	if df != 0 {
		h = c
		D = d
		goto c
	}
	dg = i
	dh = c
	di = d
	goto T
aF:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto aZ
	}
	ef = m.G16
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, cq, eg)
	a = m.M
	if eh == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	a6 = Fn546(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	if a6 == 0 {
		goto e
	}
	s = a6
	goto aH
aI:
	J = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cr {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cr + 1
a0:
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cs {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cs + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	a7 = 2
	a8 = b + 56
	ct = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ct {
		t = J
		A = K
		al = a7
		am = a8
		goto y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cu
	if cu != 0 {
		t = J
		A = K
		al = a7
		am = a8
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	t = J
	A = K
	al = a7
	am = a8
	goto y
aJ:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ao == 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cH {
		goto e
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cI
	if cI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto e
aU:
	en = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+84))
	if -1 < eo {
		goto m
	}
	if -1 < cN {
		goto m
	}
	ep = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if ep&1073741824 == 0 {
		goto m
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if eq&64 == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if a9 == 0 {
		goto a2
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if cO < 1 {
		c = k
		d = aq
		goto a
	}
	ba = a9 + 16
	cP = cO
a3:
	er = *(*int32)(unsafe.Add(a, uint32(ba)))
	if er == u {
		goto J
	}
	cQ = cP + -1
	if cQ == 0 {
		c = k
		d = aq
		goto a
	}
	ba = ba + 4
	cP = cQ
	goto a3
m:
	et = m.Env.PyErr_GivenExceptionMatches(m, B, u)
	a = m.M
	bc = et
	goto W
a2:
	bb = B
a4:
	if bb == 0 {
		goto a5
	}
	cR = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if cR != u {
		bb = cR
		goto a4
	}
	goto J
a5:
	es = m.G18
	bc = base.B2i32(u == es)
	goto W
aV:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto Y
	}
	ew = m.G16
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, cT, ex)
	a = m.M
	if ey != 0 {
		goto a6
	}
	c = k
	d = 701
	goto a
Y:
	cU = Fn546(m, bd)
	a = m.M
	if cU != 0 {
		l = cU
		goto X
	}
	c = k
	d = 701
	goto a
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aW:
	eC = m.Env.PyObject_GetAttr(m, l, cV)
	a = m.M
	n = eC
	goto aX
aY:
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cX {
		goto Z
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cY
	if cY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	eD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eE = m.G21
	if eD == eE {
		goto a7
	}
	v = 0
	C = n
	as = -2147483648
	at = aM
M:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	V = Fn539(m, C, at, as, bg)
	a = m.M
	if v == bg {
		goto N
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto N
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c4
	if c4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	c5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c5 {
		goto aa
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c6
	if c6 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	W = 0
	if V == W {
		c = W
		d = S
		goto a
	}
	bh = 0
	Fn578(m, V, bh, bh, bh)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c7 {
		c = W
		d = S
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c8
	if c8 != 0 {
		c = W
		d = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	c = W
	d = S
	goto a
a7:
	T = *(*int32)(unsafe.Add(a, uint32(n)+8))
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cZ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cZ + 1
a8:
	c0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = c0 + 1
a9:
	be = 1
	bf = b + 56
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		v = U
		C = T
		as = be
		at = bf
		goto M
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		v = U
		C = T
		as = be
		at = bf
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	v = U
	C = T
	as = be
	at = bf
	goto M
}
func Fn1026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, do, b, dp, as, at, aS, dq, dr, E, aj, ds, dt, du, ak, aT int32
	var F, d, aU, al, dv, dw, dx, aV, aW, aX, x, aY, dy, dz, aZ, a0 int32
	var am, dA, a1, T, h, au, an, av, i, e, f, dB, dC, a2, J, dD int32
	var aw, a3, ax, a4, a5, ay, dE, az, aA, a6, a7, dF, dG, dH, a8, a9 int32
	var ba, G, bb, dI, bc, r, s, dJ, dK, aB, bd, dL, ao, aC, be, dM int32
	var ap, bf, bg, bh, bi, dN, bj, bk, bl, bm, bn, bo, dO, dP, dQ, U int32
	var V, bp, bq, br, bs, bt, c, bu, bv, bw, dR, aD, dS, W, bx, by int32
	var dT, dU, dV, bz, t, dW, bA, dX, bB, dY, dZ, K, bC, d0, d1, aE int32
	var aF, bD, bE, bF, bG, bH, X, L, bI, g, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, d2, aG, d3, Y, bX, bY, d4, d5 int32
	var d6, bZ, u, d7, d8, aH, aI, b0, b1, b2, b3, Z, N, b4, b5, aq int32
	var b6, b7, b8, b9, ca, cb, cc, d9, O, cd, ea, eb, ec, ed, y, ce int32
	var cf, cg, ee, aJ, ef, aa, ch, ci, eg, eh, ei, cj, v, ej, ek, aK int32
	var aL, ck, cl, cm, cn, P, ab, co, cp, Q, cq, cr, cs, ct, cu, cv int32
	var el, cw, cx, cy, em, aM, en, ac, cz, cA, eo, ep, eq, cB, w, er int32
	var es, aN, aO, cC, cD, cE, cF, ad, R, cG, cH, S, cI, cJ, cK, cL int32
	var cM, cN, et, cO, cP, cQ, eu, cR, cS, cT, cU, aP, aQ, H, I, cV int32
	var cW, cX, j, k, q, l, n, o, p, cY, cZ, c0, c1, c2, c3, ae int32
	var af, ag, ah, c4, c5, c6, c7, c8, c9, da, z, A, B, C, db, dc int32
	var dd, de, df, dg, dh, di, dj, dk, D, ar, dl, dm, dn, ai int32
	var ev int64
	_, _ = du, dx
	aR = 0
	do = m.G0
	b = do - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	dp = m.G1
	ev = *(*int64)(unsafe.Add(a, uint32(dp)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ev
	if l3 == aR {
		goto B
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto c
	}
	if as == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 35737
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 104833
	dv = m.G12
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, al+104287, b)
	a = m.M
c:
	dn = m.G1
	Fn868(m, dn+35718, 322, dn+2649)
	a = m.M
	ai = 0
f:
	m.G0 = b + 80
	return ai
d:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar == 0 {
		ai = D
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dl {
		ai = D
		goto f
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dm
	if dm != 0 {
		ai = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	ai = D
	goto f
ai:
	aX = 0
	x = m.Env.PySet_New(m, aX)
	a = m.M
	if x != 0 {
		goto aj
	}
	c5 = 333
ak:
	c6 = m.G1
	Fn868(m, c6+35718, c5, c6+2649)
	a = m.M
	c7 = 0
	c8 = aX
	c9 = c7
	da = c7
al:
	z = 0
	A = c8
	B = c9
	C = da
g:
	db = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < db {
		goto D
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dc
	if dc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if x == 0 {
		goto j
	}
	dd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dd {
		goto j
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = de
	if de != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if A == 0 {
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < df {
		goto k
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dg
	if dg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	if B == 0 {
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dh {
		goto l
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = di
	if di != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	if C == 0 {
		D = z
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dj {
		D = z
		goto d
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dk
	if dk != 0 {
		D = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	D = z
	goto d
am:
	if E == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
m:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto ai
	}
	aU = m.G1
	Fn868(m, aU+35718, 332, aU+2649)
	a = m.M
	D = 0
	goto d
B:
	if l2 != 1 {
		goto ah
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aT {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	F = ak
	goto m
C:
	dq = m.G1
	dr = Fn1009(m, l3, l1+l2<<2, b+64, b+60, l2, as, dq+35737)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dr < 0 {
		goto am
	}
	if l2 != 0 {
		F = E
		goto m
	}
	if E != 0 {
		F = E
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 35737
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 104833
	ds = m.G12
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, aj+104287, b+32)
	a = m.M
	goto c
ag:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aS + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	goto C
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dy = m.G32
	if aY == dy {
		goto ap
	}
	dz = m.G31
	if aY != dz {
		goto aq
	}
ap:
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aZ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ + 1
ar:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	h = F
	au = a0
as:
	an = b + 68
	av = 0
	i = av
	e = av
	f = av
e:
	if au != 0 {
		goto at
	}
	dB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dC = m.G32
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dB != dC {
		goto au
	}
	if a2 <= J {
		goto h
	}
	dD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(dD+J<<2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if a3 < 1073741824 {
		a5 = a3
		ay = aw
		goto E
	}
	az = J
	aA = aw
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az + 1
	c = aA
av:
	if i == 0 {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	bw = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[14])))
	aD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[15])))
	dS = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aD, dS)
	a = m.M
	if W == 0 {
		goto aw
	}
	bx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bx {
		t = W
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bx + 1
	t = W
G:
	dW = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[16])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bB == 0 {
		goto ax
	}
	dY = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	K = dY
ay:
	bC = 335
	if K != 0 {
		goto az
	}
	j = t
	k = 0
	q = h
	l = c
	n = bC
	o = e
	p = f
a:
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cY {
		goto H
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if k == 0 {
		goto o
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c0 {
		goto o
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c1
	if c1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if j == 0 {
		ae = l
		af = n
		ag = o
		ah = p
		goto i
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c2 {
		ae = l
		af = n
		ag = o
		ah = p
		goto i
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c3
	if c3 != 0 {
		ae = l
		af = n
		ag = o
		ah = p
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ae = l
	af = n
	ag = o
	ah = p
i:
	c4 = m.G1
	Fn868(m, c4+35718, af, c4+2649)
	a = m.M
	c8 = ae
	c9 = ag
	da = ah
	goto al
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	am = m.Env.PyObject_GetIter(m, F)
	a = m.M
	if am == 0 {
		c5 = 334
		goto ak
	}
	dA = *(*int32)(unsafe.Add(a, uint32(am)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(dA)+112))
	if a1 != 0 {
		h = am
		au = a1
		goto as
	}
	T = 0
	j = T
	k = T
	q = am
	l = T
	n = 334
	o = T
	p = T
	goto a
I:
	j = cV
	k = 0
	q = h
	l = c
	n = cW
	o = cX
	p = f
	goto a
J:
	cV = 0
	cW = 335
	cX = e
	goto I
b:
	j = H
	k = 0
	q = h
	l = c
	n = I
	o = g
	p = f
	goto a
K:
	j = 0
	k = bP
	q = h
	l = c
	n = 337
	o = g
	p = f
	goto a
p:
	j = aP
	k = 0
	q = h
	l = c
	n = aQ
	o = g
	p = y
	goto a
L:
	aP = O
	aQ = 342
	goto p
M:
	aP = 0
	aQ = cU
	goto p
N:
	j = cR
	k = cS
	q = h
	l = c
	n = cT
	o = g
	p = y
	goto a
O:
	aP = 0
	aQ = 343
	goto p
aA:
	H = cQ
	I = 345
	goto b
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto P
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G != 0 {
		goto aB
	}
	ae = i
	af = 346
	ag = e
	ah = f
	goto i
at:
	a6 = m.T0[au].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if a6 != 0 {
		c = a6
		goto av
	}
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto h
	}
	dF = m.G23
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = Fn893(m, a7, dG)
	a = m.M
	if dH != 0 {
		goto aC
	}
	a8 = 0
	j = a8
	k = a8
	q = h
	l = i
	n = 334
	o = e
	p = f
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(ay))) = a5 + 1
	dE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	az = dE
	aA = ay
	goto F
au:
	if a2 <= J {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h+16+J<<2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a4 {
		az = J
		aA = ax
		goto F
	}
	a5 = a4
	ay = ax
	goto E
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aB:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	dI = m.Env.PyDict_Size(m, d)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bc + 1
aD:
	r = 0
	s = bb
aE:
	dJ = m.Env.PyDict_Size(m, d)
	a = m.M
	if dI != dJ {
		goto aF
	}
	dK = m.Env.PyDict_Next(m, d, b+72, b+64, b+76)
	a = m.M
	if dK == 0 {
		goto aG
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bd {
		ao = aB
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bd + 1
	dL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ao = dL
aH:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	be = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < be {
		ap = aC
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = be + 1
	dM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ap = dM
aI:
	if r == 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	if bg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if s == 0 {
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bh {
		goto r
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	if bi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	dN = m.Env.PyDict_SetItem(m, G, ap, ao)
	a = m.M
	if dN == 0 {
		r = ao
		s = ap
		goto aE
	}
	U = ao
	V = ap
aJ:
	if U == 0 {
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	br = 0
	if V == br {
		goto t
	}
	bs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	j = br
	k = d
	q = G
	l = i
	n = 346
	o = e
	p = f
	goto a
aF:
	dO = m.G1
	dP = m.G6
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	m.Env.PyErr_SetString(m, dQ, dO+39568)
	a = m.M
	U = r
	V = s
	goto aJ
aG:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto Q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if r == 0 {
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bl {
		goto u
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bm
	if bm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if s == 0 {
		z = G
		A = i
		B = e
		C = f
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		z = G
		A = i
		B = e
		C = f
		goto g
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		z = G
		A = i
		B = e
		C = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	z = G
	A = i
	B = e
	C = f
	goto g
aw:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aK
	}
	dT = m.G16
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, by, dU)
	a = m.M
	if dV == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bz = Fn871(m, aD)
	a = m.M
	if bz == 0 {
		goto J
	}
	t = bz
	goto G
ax:
	dZ = m.Env.PyObject_GetAttr(m, c, bA)
	a = m.M
	K = dZ
	goto ay
az:
	d0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d1 = m.G21
	if d0 == d1 {
		goto aL
	}
	bH = -2147483647
	X = t
	L = 0
	bI = an
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	g = Fn878(m, X, bI, bH)
	a = m.M
	if L == 0 {
		goto v
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bJ {
		goto v
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bK
	if bK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		goto R
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bM
	if bM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	bN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bN {
		goto S
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bO
	if bO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
S:
	bP = 0
	if g != 0 {
		goto aN
	}
	j = 0
	k = bP
	q = h
	l = c
	n = bC
	o = e
	p = f
	goto a
aL:
	aE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bD {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bD + 1
aO:
	bE = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bE {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bE + 1
aP:
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bF {
		goto T
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bG
	if bG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	bH = 2
	X = aE
	L = aF
	bI = b + 64
	goto aM
aN:
	if e == 0 {
		goto w
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto w
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	bS = m.Env.PySet_Contains(m, x, g)
	a = m.M
	if -1 < bS {
		bV = bS
		goto U
	}
	bT = 0
	bU = Fn1010(m, x, g)
	a = m.M
	if bT <= bU {
		bV = bU
		goto U
	}
	H = bT
	I = 336
	goto b
U:
	if bV != 1 {
		goto aQ
	}
	bW = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[14])))
	aG = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[17])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, d2, aG, d3)
	a = m.M
	if Y == 0 {
		goto aR
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bX {
		u = Y
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bX + 1
	u = Y
V:
	d7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d8 = m.G21
	if d7 == d8 {
		goto aS
	}
	Z = u
	N = 0
	b4 = -2147483647
	b5 = an
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	aq = Fn878(m, Z, b5, b4)
	a = m.M
	if N == 0 {
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b6 {
		goto x
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b7
	if b7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b8 {
		goto W
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b9
	if b9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	if aq != 0 {
		goto aU
	}
	H = 0
	I = 337
	goto b
aQ:
	O = 0
	cd = m.Env.PyDict_Contains(m, d, g)
	a = m.M
	if O <= cd {
		goto aV
	}
	H = O
	I = 339
	goto b
aR:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto aW
	}
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bY, d5)
	a = m.M
	if d6 == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bZ = Fn871(m, aG)
	a = m.M
	if bZ == 0 {
		goto K
	}
	u = bZ
	goto V
aS:
	aH = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b0 + 1
aX:
	b1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b1 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b1 + 1
aY:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b2 {
		goto X
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b3
	if b3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	Z = aH
	N = aI
	b4 = 2
	b5 = b + 64
	goto aT
aU:
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	cc = 0
	d9 = m.Env.PyDict_SetItem(m, d, aq, c)
	a = m.M
	if cc <= d9 {
		i = c
		e = aq
		goto e
	}
	cV = cc
	cW = 338
	cX = aq
	goto I
aV:
	if cd != 1 {
		goto aZ
	}
	ea = m.Env.PySet_Add(m, x, g)
	a = m.M
	if ea != -1 {
		goto a0
	}
	H = O
	I = 340
	goto b
aZ:
	cQ = 0
	eu = m.Env.PyDict_SetItem(m, d, g, c)
	a = m.M
	if cQ <= eu {
		i = c
		e = g
		goto e
	}
	goto aA
a0:
	eb = m.Env.PyDict_Pop(m, d, g, b+64)
	a = m.M
	if eb == 0 {
		ec = m.G34
		ed = *(*int32)(unsafe.Add(a, uint32(ec)))
		m.Env.PyErr_SetObject(m, ed, g)
		a = m.M
		H = O
		I = 341
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		H = O
		I = 341
		goto b
	}
	if f == 0 {
		goto y
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	cg = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[14])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[17])))
	ef = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aJ, ef)
	a = m.M
	if aa == 0 {
		goto a1
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ch {
		v = aa
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ch + 1
	v = aa
Z:
	ej = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ek = m.G21
	if ej == ek {
		goto a2
	}
	P = 0
	ab = v
	co = -2147483647
	cp = an
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = Fn878(m, ab, cp, co)
	a = m.M
	if P == 0 {
		goto z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cq {
		goto z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cr
	if cr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cs {
		goto aa
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ct
	if ct != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aa:
	cu = 342
	if Q == 0 {
		cU = cu
		goto M
	}
	cv = 0
	el = m.Env.PyDict_SetItem(m, d, Q, y)
	a = m.M
	if el < cv {
		cR = cv
		cS = Q
		cT = cu
		goto N
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cw {
		goto ab
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx
	if cx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	cy = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[14])))
	aM = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[17])))
	en = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, em, aM, en)
	a = m.M
	if ac == 0 {
		goto a4
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cz {
		w = ac
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cz + 1
	w = ac
ac:
	er = *(*int32)(unsafe.Add(a, uint32(w)+4))
	es = m.G21
	if er == es {
		goto a5
	}
	ad = w
	R = 0
	cG = -2147483647
	cH = an
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = Fn878(m, ad, cH, cG)
	a = m.M
	if R == 0 {
		goto A
	}
	cI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cI {
		goto A
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cJ
	if cJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
A:
	cK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cK {
		goto ad
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cL
	if cL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ad:
	cM = 343
	if S == 0 {
		cU = cM
		goto M
	}
	cN = 0
	et = m.Env.PyDict_SetItem(m, d, S, c)
	a = m.M
	if et < cN {
		cR = cN
		cS = S
		cT = cM
		goto N
	}
	cO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cO {
		i = c
		e = g
		f = y
		goto e
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cP
	if cP != 0 {
		i = c
		e = g
		f = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	i = c
	e = g
	f = y
	goto e
a1:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto a7
	}
	eg = m.G16
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, ci, eh)
	a = m.M
	if ei == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	cj = Fn871(m, aJ)
	a = m.M
	if cj == 0 {
		goto L
	}
	v = cj
	goto Z
a2:
	aK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ck {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ck + 1
a8:
	cl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cl {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cl + 1
a9:
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cm {
		goto ae
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cn
	if cn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	P = aL
	ab = aK
	co = 2
	cp = b + 64
	goto a3
a4:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto ba
	}
	eo = m.G16
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, cA, ep)
	a = m.M
	if eq == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cB = Fn871(m, aM)
	a = m.M
	if cB == 0 {
		goto O
	}
	w = cB
	goto ac
a5:
	aN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cC {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cC + 1
bb:
	cD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cD {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cD + 1
bc:
	cE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cE {
		goto af
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cF
	if cF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
af:
	ad = aN
	R = aO
	cG = 2
	cH = b + 64
	goto a6
}
func Fn2058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, ac, a5, r, ad, A, ae, B, af, C, a6, a7, D, ag, E int32
	var ah, s, a8, a9, ba, F, bb, bc, ai, G, H, aj, bd, ak, al, I int32
	var h, i, be, bf, bg, bh, am, bi, an, j, ao, ap, bj, bk, c, bl int32
	var k, t, bm, bn, bo, aq, d, f, bp, bq, br, e, ar, as, J, bs int32
	var bt, bu, at, bv, bw, au, av, aw, ax, ay, l, az, aA, aB, aC, bx int32
	var by, K, L, aD, aE, aF, aG, aH, N, aI, n, o, aJ, aK, aL, aM int32
	var aN, O, aO, aP, aQ, P, Q, R, aR, S, T, U, V, W, X, Y int32
	var Z, aa, ab, aS, u, aT, aU, g, v, aV, aW, w, aX, aY, p, x int32
	var bz, bA, bB, y, aZ, a0, z, a1, a2, a3, q int32
	var bC int64
	_, _ = ba, bB
	a4 = m.G0
	b = a4 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	bC = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto j
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto k
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 21400
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21920
	a8 = m.G12
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+104287, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	a3 = m.G1
	Fn1817(m, a3+21382, 750, a3+1609)
	a = m.M
	q = 0
d:
	m.G0 = b + 112
	return q
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 21400
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21920
	bz = m.G12
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, x+104287, b+32)
	a = m.M
	goto b
A:
	p = h + 2
	goto a
B:
	p = h + 3
	goto a
e:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	an = *(*int32)(unsafe.Add(a, uint32(b)+64))
	j = m.Env.PySet_New(m, an)
	a = m.M
	if j == 0 {
		goto C
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ap != -1 {
		goto D
	}
	P = 753
l:
	Q = 0
	R = P
m:
	T = 0
	U = ao
	V = Q
	W = R
n:
	X = T
	Y = 0
	Z = U
	aa = V
	ab = W
o:
	Fn1787(m, aa)
	a = m.M
	Fn1787(m, X)
	a = m.M
	Fn1787(m, Z)
	a = m.M
	Fn1787(m, Y)
	a = m.M
	aS = m.G1
	Fn1817(m, aS+21382, ab, aS+1609)
	a = m.M
	u = 0
E:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		g = u
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		g = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = u
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		q = g
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		q = g
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	if aY != 0 {
		q = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = g
	goto d
p:
	ai = (2 - l2) & 3
	if ai == 0 {
		I = l2
		goto F
	}
	G = l2
	H = b + 64 + l2<<2
	aj = ai
G:
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if bd == 0 {
		p = G
		goto a
	}
	ak = G + 1
	al = aj + -1
	if al != 0 {
		G = ak
		H = H + 4
		aj = al
		goto G
	}
	I = ak
F:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = I
	i = b + 64 + I<<2
H:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if be == 0 {
		p = h
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bf != 0 {
		goto I
	}
	p = h + 1
	goto a
x:
	F = 0
	bb = m.G1
	bc = Fn1956(m, l3, ad, b+80, F, b+64, l2, r, bb+21400, F)
	a = m.M
	if bc < F {
		goto b
	}
	goto p
j:
	if l2 != 2 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ag {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ah {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ah + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	goto e
k:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = af + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	C = 0
	a6 = m.G1
	a7 = Fn1956(m, l3, ad, b+80, C, b+64, l2, r, a6+21400, C)
	a = m.M
	if a7 < C {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto k
I:
	bg = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bg == 0 {
		goto A
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bh == 0 {
		goto B
	}
	am = h + 4
	if am != 2 {
		h = am
		i = i + 16
		goto H
	}
	goto e
q:
	T = d
	U = f
	V = c
	W = k
	goto n
f:
	S = 0
	X = S
	Y = S
	Z = S
	aa = aN
	ab = 754
	goto o
C:
	aR = m.G1
	Fn1817(m, aR+21382, 752, aR+1609)
	a = m.M
	g = 0
	goto h
D:
	if ap < 2 {
		goto N
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[20])))
	c = Fn1807(m, bk)
	a = m.M
	if c == 0 {
		P = 754
		goto l
	}
	bl = m.G1
	k = 755
	t = m.Env.PyObject_Repr(m, bi)
	a = m.M
	if t == 0 {
		Q = c
		R = k
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[21])))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bo = m.G27
	if bn == bo {
		d = t
		goto O
	}
	aq = Fn2013(m, t, bm)
	a = m.M
	if aq == 0 {
		Q = c
		R = k
		goto m
	}
	d = aq
O:
	f = m.Env.PySequence_List(m, an)
	a = m.M
	if f == 0 {
		T = d
		U = ao
		V = c
		W = k
		goto n
	}
	bp = m.Env.PyList_Sort(m, f)
	a = m.M
	if bp < 0 {
		goto q
	}
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[22])))
	e = m.Env.PyUnicode_Join(m, br, f)
	a = m.M
	if e == 0 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	J = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = *(*int32)(unsafe.Add(a, uint32(e)+16))
	av = 25
	aw = 31
	ax = 2
	ay = 7
	l = Fn1960(m, b+80, 5, bv+bw+50, au<<(uint(av)%32)>>(uint(aw)%32)+int32(uint32(au)>>(uint(ax)%32))&ay|(at<<(uint(av)%32)>>(uint(aw)%32)+int32(uint32(at)>>(uint(ax)%32))&ay))
	a = m.M
	if l != 0 {
		goto P
	}
	X = d
	Y = e
	Z = 0
	aa = c
	ab = k
	goto o
N:
	aQ = m.Env.PySet_Pop(m, j)
	a = m.M
	if aQ != 0 {
		u = aQ
		goto E
	}
	P = 757
	goto l
P:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G21
	if bx == by {
		goto Q
	}
	aH = b + 76
	N = 0
	aI = -2147483647
	n = c
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	o = Fn1810(m, n, aH, aI, 0)
	a = m.M
	Fn1787(m, N)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	aN = 0
	if o == aN {
		goto f
	}
	O = 0
	Fn1853(m, o, O, O, O)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
Q:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aD {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aD + 1
S:
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aE {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aE + 1
T:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aH = b + 72
	N = L
	aI = 2
	n = K
	goto R
}
func Fn2062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d9, b, bE, ea, ao, bF, aO, bG, aP, bH, aQ, eb, ec, aR, bI, aS int32
	var bJ, ap, ed, ee, ef, aT, eg, eh, bK, aU, aV, bL, ei, bM, bN, aW int32
	var C, D, ej, ek, el, em, bO, bP, en, bQ, c, bR, bS, eo, aX, ep int32
	var R, bT, bU, eq, er, es, bV, n, et, eu, aY, aZ, bW, bX, bY, bZ int32
	var E, S, b0, b1, b2, f, b3, b4, b5, b6, a0, aq, b7, ev, ew, b8 int32
	var b9, ca, ar, ex, cb, ey, as, a1, at, au, cc, av, e, T, cd, s int32
	var i, ez, eA, ce, eB, a2, cf, a3, cg, ch, a4, a5, ci, cj, eC, eD int32
	var eE, ck, cl, cm, cn, j, co, cp, eF, a6, eG, cq, a7, eH, eI, a8 int32
	var cr, eJ, eK, eL, eM, cs, ct, d, cu, cv, cw, eN, eO, cx, cy, aw int32
	var cz, eP, cA, a9, cB, cC, U, eQ, eR, eS, eT, ba, cD, cE, cF, eU int32
	var eV, eW, ax, cG, bb, cH, bc, cI, cJ, V, W, cK, cL, g, cM, cN int32
	var eX, bd, t, X, cO, eY, eZ, cP, cQ, cR, cS, cT, h, k, cU, e0 int32
	var be, e1, Y, cV, cW, e2, e3, e4, cX, o, e5, e6, Z, aa, cY, cZ int32
	var bf, bg, c0, c1, ay, q, u, az, c2, bh, c3, c4, c5, c6, aA, c7 int32
	var c8, c9, da, e7, db, dc, e8, e9, fa, bi, bj, dd, aB, aC, aD, de int32
	var df, dg, dh, di, v, dj, dk, dl, fb, bk, fc, ab, dm, dn, fd, fe int32
	var ff, do, p, fg, fh, bl, bm, dp, dq, dr, ds, dt, ac, F, du, dv int32
	var w, dw, dx, dy, dz, fi, bn, fj, bo, dA, dB, aE, ad, x, dC, dD int32
	var bp, bq, br, bs, bt, bu, dE, dF, dG, dH, dI, G, H, I, J, dJ int32
	var K, L, N, O, P, Q, dK, dL, y, ae, af, ag, ah, dM, dN, ai int32
	var bv, bw, bx, aj, by, bz, dO, dP, bA, bB, bC, ak, dQ, dR, dS, dT int32
	var bD, aF, aG, aH, aI, dU, dV, z, A, B, dW, dX, dY, dZ, r, l int32
	var aJ, d0, d1, aK, d2, d3, al, aL, fk, fl, fm, aM, d4, d5, aN, d6 int32
	var d7, d8, am, an int32
	var fn int64
	_, _, _, _, _ = ef, eT, eW, fa, fm
	d9 = m.G0
	b = d9 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bE = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ea
	fn = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fn
	if l3 == 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto c
	}
	if ao == 0 {
		goto C
	}
	bF = l1 + l2<<2
	switch l2 {
	case 0:
		goto ak
	case 1:
		goto D
	case 2:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap + 18357
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap + 21920
	ed = m.G12
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, ap+104287, b+48)
	a = m.M
d:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aN == 0 {
		goto l
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d6 {
		goto l
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d7
	if d7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
l:
	d8 = m.G1
	Fn1817(m, d8+18339, 801, d8+1609)
	a = m.M
	am = 0
	an = b
e:
	m.G0 = an + 128
	return am
c:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aM == 0 {
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d4 {
		goto d
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d5
	if d5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL + 18357
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL + 21920
	fk = m.G12
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, aL+104287, b+80)
	a = m.M
	goto c
an:
	al = C + 2
	goto b
ao:
	al = C + 3
	goto b
f:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	en = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bQ = 0
	c = m.Env.PyList_New(m, bQ)
	a = m.M
	if c != 0 {
		goto ap
	}
	bR = m.G1
	Fn1817(m, bR+18339, 804, bR+1609)
	a = m.M
	r = bQ
	l = b
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+104))
	if aJ == 0 {
		goto m
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d0 {
		goto m
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d1
	if d1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
m:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+108))
	if aK == 0 {
		am = r
		an = l
		goto e
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d2 {
		am = r
		an = l
		goto e
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d3
	if d3 != 0 {
		am = r
		an = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	am = r
	an = l
	goto e
E:
	bK = (2 - l2) & 3
	if bK == 0 {
		aW = l2
		goto aq
	}
	aU = l2
	aV = b + 104 + l2<<2
	bL = bK
ar:
	ei = *(*int32)(unsafe.Add(a, uint32(aV)))
	if ei == 0 {
		al = aU
		goto b
	}
	bM = aU + 1
	bN = bL + -1
	if bN != 0 {
		aU = bM
		aV = aV + 4
		bL = bN
		goto ar
	}
	aW = bM
aq:
	if uint32(l2+1) < 3 {
		goto f
	}
	C = aW
	D = b + 104 + aW<<2
as:
	ej = *(*int32)(unsafe.Add(a, uint32(D)))
	if ej == 0 {
		al = C
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if ek != 0 {
		goto at
	}
	al = C + 1
	goto b
ak:
	aT = 0
	eg = m.G1
	eh = Fn1956(m, l3, bF, b+112, aT, b+104, l2, ao, eg+18357, aT)
	a = m.M
	if eh < aT {
		goto c
	}
	goto E
C:
	if l2 != 2 {
		goto am
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bI {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bI + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bJ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bJ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	goto f
D:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bH + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = 0
	eb = m.G1
	ec = Fn1956(m, l3, bF, b+112, aQ, b+104, l2, ao, eb+18357, aQ)
	a = m.M
	if ec < aQ {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto E
al:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bG {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bG + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	goto D
at:
	el = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if el == 0 {
		goto an
	}
	em = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if em == 0 {
		goto ao
	}
	bO = C + 4
	if bO != 2 {
		C = bO
		D = D + 16
		goto as
	}
	goto f
ap:
	bS = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[28])))
	aX = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[29])))
	ep = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eo, aX, ep)
	a = m.M
	if R == 0 {
		goto ay
	}
	bT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bT {
		n = R
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bT + 1
	n = R
F:
	et = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eu = m.G21
	if et == eu {
		goto az
	}
	E = 0
	S = n
	b0 = b + 116
	b1 = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	b2 = 0
	f = Fn1810(m, S, b0, b1, b2)
	a = m.M
	if E == b2 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b5 {
		goto G
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b6
	if b6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
G:
	a0 = 804
	aq = 0
	if f == aq {
		dH = aq
		dI = a0
		goto H
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ev = m.G32
	if b7 == ev {
		goto aB
	}
	ew = m.G31
	if b7 != ew {
		goto aC
	}
aB:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b8 <= 1073741823 {
		goto aD
	}
	av = 0
	e = f
	T = 0
o:
	cd = b + 116
	s = av
	i = 0
aE:
	if T != 0 {
		goto aF
	}
	ez = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eA = m.G32
	ce = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ez != eA {
		goto aG
	}
	if ce <= s {
		goto h
	}
	eB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(eB+s<<2)))
	cf = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cf < 1073741824 {
		ch = cf
		a4 = a2
		goto I
	}
	a5 = a2
J:
	di = s + 1
	v = a5
aH:
	if i == 0 {
		goto p
	}
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dj {
		goto p
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	dl = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[28])))
	bk = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[30])))
	fc = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fb, bk, fc)
	a = m.M
	if ab == 0 {
		goto aI
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dm {
		p = ab
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dm + 1
	p = ab
K:
	fg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fh = m.G21
	if fg == fh {
		goto aJ
	}
	dt = -2147483646
	ac = p
	F = 0
	du = cd
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	dv = 0
	w = Fn1810(m, ac, du, dt, dv)
	a = m.M
	if F == dv {
		goto q
	}
	dw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dw {
		goto q
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dx
	if dx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	dy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dy {
		goto L
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dz
	if dz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
L:
	if w != 0 {
		goto aL
	}
	ad = 0
	x = v
i:
	dC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dC {
		goto M
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dD
	if dD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	bp = ad
	bq = c
	br = 0
	bs = e
	bt = 804
aM:
	bu = 0
	if bq == bu {
		y = bp
		ae = br
		af = bs
		ag = bu
		ah = bt
		goto r
	}
	K = bp
	L = bq
	N = br
	O = bs
	P = bu
	Q = bt
s:
	dK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dK {
		y = K
		ae = N
		af = O
		ag = P
		ah = Q
		goto r
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dL
	if dL != 0 {
		y = K
		ae = N
		af = O
		ag = P
		ah = Q
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	y = K
	ae = N
	af = O
	ag = P
	ah = Q
r:
	if y == 0 {
		goto t
	}
	dM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dM {
		goto t
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dN
	if dN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	ai = 0
	if af == ai {
		bA = ai
		bB = ai
		bC = ae
		ak = ag
		dQ = ah
		goto aN
	}
	bv = ai
	bw = ai
	bx = ae
	aj = af
	by = ag
	bz = ah
N:
	dO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dO {
		goto O
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dP
	if dP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
O:
	bA = bv
	bB = bw
	bC = bx
	ak = by
	dQ = bz
aN:
	if ak == 0 {
		goto u
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dR {
		goto u
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dS
	if dS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	dT = m.G1
	Fn1817(m, dT+18339, dQ, dT+1609)
	a = m.M
	bD = 0
	if bC == bD {
		z = bD
		A = bA
		B = bB
		goto v
	}
	aF = bD
	aG = bA
	aH = bB
	aI = bC
aO:
	dU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dU {
		z = aF
		A = aG
		B = aH
		goto v
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dV
	if dV != 0 {
		z = aF
		A = aG
		B = aH
		goto v
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	z = aF
	A = aG
	B = aH
v:
	if B == 0 {
		goto w
	}
	dW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dW {
		goto w
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dX
	if dX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if A == 0 {
		r = z
		l = b
		goto g
	}
	dY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dY {
		r = z
		l = b
		goto g
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dZ
	if dZ != 0 {
		r = z
		l = b
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = z
	l = b
	goto g
a:
	dJ = 0
	K = G
	L = H
	N = I
	O = dJ
	P = dJ
	Q = J
	goto s
H:
	G = 0
	H = c
	I = dH
	J = dI
	goto a
P:
	dH = 0
	dI = 804
	goto H
ay:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto aP
	}
	eq = m.G16
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_GivenExceptionMatches(m, bU, er)
	a = m.M
	if es == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bV = Fn1820(m, aX)
	a = m.M
	if bV == 0 {
		goto P
	}
	n = bV
	goto F
az:
	aY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bW {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bW + 1
aQ:
	bX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bX {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bX + 1
aR:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	E = aZ
	S = aY
	b0 = b + 112
	b1 = 2
	goto aA
R:
	K = dE
	L = c
	N = dF
	O = dG
	P = 0
	Q = a0
	goto s
S:
	if 1073741823 < a1 {
		av = as
		e = at
		T = au
		goto o
	}
	cc = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		av = as
		e = at
		T = au
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	av = as
	e = at
	T = au
	goto o
aC:
	ar = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if ar != 0 {
		goto aS
	}
	G = f
	H = c
	I = aq
	J = a0
	goto a
aD:
	b9 = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	ca = 0
	as = ca
	a1 = b9
	at = f
	au = ca
	goto S
aS:
	ex = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ex)+112))
	if cb == 0 {
		dE = f
		dF = aq
		dG = ar
		goto R
	}
	ey = *(*int32)(unsafe.Add(a, uint32(f)))
	as = -1
	a1 = ey
	at = ar
	au = cb
	goto S
aT:
	ad = w
	x = v
	goto i
T:
	aF = df
	aG = dg
	aH = dh
	aI = c
	goto aO
j:
	de = m.G1
	Fn1817(m, de+18339, aD, de+1609)
	a = m.M
	df = 0
	dg = aB
	dh = aC
	goto T
aU:
	eF = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[31])))
	eG = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eG)+64))
	if cq == 0 {
		goto aV
	}
	a7 = 806
	eH = m.G1
	eI = m.Env.Py_EnterRecursiveCall(m, eH+11065)
	a = m.M
	if eI == 0 {
		goto aW
	}
	G = 0
	H = j
	I = c
	J = a7
	goto a
aX:
	cp = 0
	if i != 0 {
		ad = cp
		x = i
		goto i
	}
	dE = cp
	dF = 0
	dG = e
	goto R
h:
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		goto U
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if i == 0 {
		goto x
	}
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cm {
		goto x
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	if cn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	j = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if j != 0 {
		goto aU
	}
	co = 0
	aB = co
	aC = co
	aD = 806
	goto j
aF:
	ci = m.T0[T].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if ci != 0 {
		di = s
		v = ci
		goto aH
	}
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto h
	}
	eC = m.G23
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = Fn1842(m, cj, eD)
	a = m.M
	if eE == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
I:
	*(*int32)(unsafe.Add(a, uint32(a4))) = ch + 1
	a5 = a4
	goto J
aG:
	if ce <= s {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e+16+s<<2)))
	cg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cg {
		a5 = a3
		goto J
	}
	ch = cg
	a4 = a3
	goto I
V:
	cu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cu {
		goto W
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cv
	if cv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eN = m.G31
	if cw == eN {
		goto aY
	}
	eO = m.G32
	if cw != eO {
		goto aZ
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cx != 2 {
		U = cx
		goto X
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cz {
		cA = cy
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cz + 1
	eP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cA = eP
a0:
	a9 = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cB <= 1073741823 {
		bc = a9
		cI = aw
		cJ = cB
		goto Y
	}
	V = a9
	W = aw
Z:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		h = V
		k = W
		goto k
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL == 0 {
		cR = V
		cS = W
		cT = d
		goto aa
	}
	h = V
	k = W
k:
	cU = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[28])))
	be = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[32])))
	e1 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, e0, be, e1)
	a = m.M
	if Y == 0 {
		goto a1
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cV {
		o = Y
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cV + 1
	o = Y
ab:
	e5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e6 = m.G21
	if e5 == e6 {
		goto a2
	}
	ay = -2147483646
	q = 0
	u = o
	az = cd
y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	c2 = 0
	bh = Fn1810(m, u, az, ay, c2)
	a = m.M
	if q == c2 {
		goto z
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c3 {
		goto z
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c4
	if c4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	c5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c5 {
		goto ac
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c6
	if c6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	if bh != 0 {
		goto a3
	}
	aB = h
	aC = k
	aD = 807
	goto j
aV:
	cs = 0
	ct = m.Env.PyObject_Call(m, a6, j, cs)
	a = m.M
	if ct != 0 {
		d = ct
		goto V
	}
	G = cs
	H = j
	I = c
	J = 806
	goto a
aW:
	a8 = 0
	cr = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, a6, j, a8)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cr != 0 {
		d = cr
		goto V
	}
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ != 0 {
		G = a8
		H = j
		I = c
		J = a7
		goto a
	}
	eK = m.G1
	eL = m.G19
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	m.Env.PyErr_SetString(m, eM, eK+43629)
	a = m.M
	G = a8
	H = j
	I = c
	J = a7
	goto a
A:
	dd = 0
	bv = dd
	bw = bi
	bx = c
	aj = d
	by = dd
	bz = bj
	goto N
ad:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c9 {
		goto ae
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = da
	if da != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ae:
	e7 = Fn1963(m)
	a = m.M
	if e7 != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c8
	db = m.G1
	if t != 0 {
		goto a5
	}
	dc = 21920
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = db + dc
	e8 = m.G22
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, db+45284, b+32)
	a = m.M
a4:
	bp = 0
	bq = t
	br = c
	bs = 0
	bt = 806
	goto aM
aa:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	h = cR
	k = cS
	goto k
a7:
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto af
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if cN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	eX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(eX)+112))
	t = m.T0[bd].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if t != 0 {
		goto a8
	}
	c8 = 0
	goto ad
ag:
	bi = 0
	bj = 806
	goto A
aZ:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto a7
	}
	goto ag
Y:
	*(*int32)(unsafe.Add(a, uint32(bc))) = cJ + 1
	V = bc
	W = cI
	goto Z
a9:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cG {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cG + 1
ba:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741824 <= cH {
		V = bb
		W = ax
		goto Z
	}
	bc = bb
	cI = ax
	cJ = cH
	goto Y
X:
	if U < 3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eQ = m.G1
	eR = m.G22
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, eQ+104371, b)
	a = m.M
	goto ag
aY:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cC == 2 {
		goto a9
	}
	U = cC
	goto X
bb:
	ba = 0
	cD = 806
	if U < ba {
		bi = ba
		bj = cD
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	cE = m.G1
	if U == 1 {
		goto bc
	}
	cF = 21920
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cE + cF
	eU = m.G22
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, cE+45284, b+16)
	a = m.M
	bi = ba
	bj = cD
	goto A
bc:
	cF = 104833
	goto bd
a8:
	X = m.T0[bd].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if X == 0 {
		c8 = 1
		goto ad
	}
	cO = 0
	eY = m.T0[bd].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	eZ = Fn1957(m, eY)
	a = m.M
	if !(cO <= eZ) {
		K = X
		L = t
		N = c
		O = cO
		P = g
		Q = 806
		goto s
	}
	cP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cP {
		h = X
		k = t
		goto k
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cQ
	if cQ != 0 {
		h = X
		k = t
		goto k
	}
	cR = X
	cS = t
	cT = g
	goto aa
a1:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto ah
	}
	e2 = m.G16
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, cW, e3)
	a = m.M
	if e4 != 0 {
		goto be
	}
	aB = h
	aC = k
	aD = 807
	goto j
ah:
	cX = Fn1820(m, be)
	a = m.M
	if cX != 0 {
		o = cX
		goto ab
	}
	aB = h
	aC = k
	aD = 807
	goto j
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
a2:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cY {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cY + 1
bf:
	cZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cZ {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cZ + 1
bg:
	bf = 3
	bg = b + 112
	c0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c0 {
		ay = bf
		q = aa
		u = Z
		az = bg
		goto y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c1
	if c1 != 0 {
		ay = bf
		q = aa
		u = Z
		az = bg
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	ay = bf
	q = aa
	u = Z
	az = bg
	goto y
a3:
	aA = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aA == 0 {
		bv = h
		bw = k
		bx = c
		aj = bh
		by = 0
		bz = 807
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = bh
	c7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c7 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c7 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = h
	df = aA
	dg = h
	dh = k
	goto T
a5:
	dc = 104833
	goto a6
aI:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto ai
	}
	fd = m.G16
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, dn, fe)
	a = m.M
	if ff != 0 {
		goto bi
	}
	ad = 0
	x = v
	goto i
ai:
	do = Fn1820(m, bk)
	a = m.M
	if do != 0 {
		p = do
		goto K
	}
	ad = 0
	x = v
	goto i
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
aJ:
	bl = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dp {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dp + 1
bj:
	dq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dq {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dq + 1
bk:
	dr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dr {
		goto aj
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ds
	if ds != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	dt = 3
	ac = bl
	F = bm
	du = b + 112
	goto aK
aL:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fi <= bn {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bn + 1
	fj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fj+bn<<2))) = w
	aE = 0
B:
	if aE == 0 {
		s = di
		i = v
		goto aE
	}
	goto aT
bl:
	bo = m.Env.PyList_Append(m, c, w)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dA {
		aE = bo
		goto B
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dB
	if dB != 0 {
		aE = bo
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	aE = bo
	goto B
}
func Fn2432(m *base.Module, l0 int32) int32 {
	a := m.M
	var cs, d, ct, aG, cu, cv, cw, aH, aI, R, ad, aJ, aK, aL, aM, aN int32
	var aO, ae, cx, cy, cz, cA, af, aP, ag, aQ, cB, aR, ah, cC, aS, cD int32
	var aT, aU, aV, aW, aX, aY, aZ, ai, f, D, a0, a1, aj, cE, cF, x int32
	var S, v, cG, cH, a2, a3, cI, a4, a5, ak, E, cJ, cK, al, T, am int32
	var an, U, V, ao, W, ap, aq, cL, cM, a6, a7, X, cN, Y, a8, a9 int32
	var cO, ba, bb, cP, y, bc, cQ, bd, cR, be, cS, bf, cT, bg, cU, bh int32
	var bi, bj, ar, Z, aa, cV, cW, cX, bk, cY, bl, cZ, bm, c0, bn, c1 int32
	var c2, bo, F, bp, bq, br, bs, c3, c4, bt, c5, c6, as, c7, bu, c8 int32
	var c9, da, at, db, dc, dd, de, au, df, dg, bv, dh, di, dj, dk, dl int32
	var dm, z, dn, do, dp, ab, A, bw, bx, dq, dr, ds, by, bz, bA, dt int32
	var av, du, w, bB, dv, dw, B, bC, dx, dy, dz, bD, bE, bF, bG, aw int32
	var dA, dB, dC, dD, ax, dE, dF, dG, dH, ay, dI, dJ, dK, dL, l, bH int32
	var bI, dM, dN, dO, G, dP, dQ, dR, dS, q, dT, H, bJ, dU, dV, dW int32
	var bK, bL, n, bM, bN, dX, dY, dZ, I, d0, d1, d2, d3, r, d4, J int32
	var bO, bP, d5, d6, d7, bQ, bR, o, bS, bT, d8, d9, ea, K, eb, ec int32
	var ed, ee, s, ef, L, bU, eg, eh, ei, bV, bW, p, bX, bY, ej, ek int32
	var el, N, em, en, eo, ep, t, eq, O, bZ, b0, er, es, et, b1, b2 int32
	var i, b3, az, b4, eu, ev, ew, b5, ex, ey, ez, P, eA, eB, eC, eD int32
	var u, eE, Q, b6, eF, eG, eH, b7, b8, C, b9, eI, eJ, eK, ca, cb int32
	var e, g, h, cc, cd, j, k, ce, cf, cg, aA, aB, ch, ci, eL, eM int32
	var eN, aC, aD, cj, ck, cl, cm, b, c, eO, cn, eP, eQ, aE, co, ac int32
	var eR, cp, cq, eS, eT, eU, eV, eW, eX, cr, aF int32
	_, _, _, _, _, _ = cB, dT, d4, ef, eq, eE
	cs = m.G0
	d = cs - 256
	m.G0 = d
	ct = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[33])))
	if aG == 0 {
		goto B
	}
	if aG != l0 {
		goto C
	}
	aF = 0
l:
	m.G0 = d + 256
	return aF
B:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aH {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aH + 1
D:
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[33]))) = l0
	R = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[34]))) = R
	ad = 0
	if R != 0 {
		goto E
	}
	b = ad
	c = 1
a:
	eO = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[33])))
	if cn == 0 {
		goto F
	}
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[34])))
	if b^1|base.B2i32(eQ == 0) != 0 {
		ac = cn
		goto G
	}
	aE = m.G1
	Fn2442(m, aE+40523, c, aE+2094)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[33])))
	if co == 0 {
		goto d
	}
	ac = co
G:
	eR = m.G1
	*(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[33]))) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto d
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
d:
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[33])))
	if eX != 0 {
		goto H
	}
	cr = -1
I:
	aF = cr
	goto l
C:
	cu = m.G1
	cv = m.G6
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	m.Env.PyErr_SetString(m, cw, cu+101807)
	a = m.M
	aF = -1
	goto l
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aJ {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aJ + 1
J:
	aK = m.G1
	aL = m.Env.PyImport_AddModuleRef(m, aK+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[35]))) = aL
	if aL == 0 {
		b = ad
		c = 1
		goto a
	}
	aM = m.G1
	aN = m.Env.PyImport_AddModuleRef(m, aM+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[36]))) = aN
	if aN == 0 {
		b = ad
		c = 1
		goto a
	}
	aO = 0
	ae = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[33])))
	cy = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[35])))
	cz = m.Env.PyObject_SetAttrString(m, cx, ae+84169, cy)
	a = m.M
	if !(aO <= cz) {
		b = aO
		c = 1
		goto a
	}
	cA = m.G7
	af = *(*int32)(unsafe.Add(a, uint32(cA)))
	if af&-65536 == 51314688 {
		goto K
	}
	aP = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(af) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(af)>>(uint(aP)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ag + 40528
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ag + 46433
	aQ = d + 48
	cB = m.Env.PyOS_snprintf(m, aQ, int32(200), ag+68343, d+aP)
	a = m.M
	aR = 1
	ah = 0
	cC = m.Env.PyErr_WarnEx(m, ah, aQ, aR)
	a = m.M
	if cC < ah {
		b = ah
		c = aR
		goto a
	}
K:
	aS = 0
	cD = m.G1
	aT = m.Env.PyTuple_New(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[37]))) = aT
	if aT == 0 {
		b = aS
		c = 1
		goto a
	}
	aU = 0
	aV = m.G1
	aW = m.Env.PyBytes_FromStringAndSize(m, aV+104833, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[38]))) = aW
	if aW == 0 {
		b = aU
		c = 1
		goto a
	}
	aX = 0
	aY = m.G1
	aZ = m.Env.PyUnicode_FromStringAndSize(m, aY+104833, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[39]))) = aZ
	if aZ == 0 {
		b = aX
		c = 1
		goto a
	}
	ai = 0
	f = m.Env.PyBytes_FromStringAndSize(m, ai, int32(1741))
	a = m.M
	if f == ai {
		b = ai
		c = 1
		goto a
	}
	D = f + 16
	a0 = 0
	a1 = a0
	aj = a0
L:
	cE = m.G1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE+190144+aj))))
	x = a1
	S = cF | 65280
	v = aj + 1
M:
	if S&1 == 0 {
		goto N
	}
	cG = m.G1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG+190144+v))))
	*(*uint8)(unsafe.Add(a, uint32(D+x))) = uint8(cH)
	a2 = 1
	U = x + a2
	V = v + a2
O:
	if 1741 <= uint32(U) {
		goto P
	}
	if S&512 == 0 {
		a1 = U
		aj = V
		goto L
	}
	x = U
	S = int32(uint32(S) >> 1)
	v = V
	goto M
P:
	if V != 1379 {
		goto Q
	}
	ao = 0
	W = ao
	ap = ao
	aq = ao
R:
	cL = m.G1
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL+189680+W))))
	a6 = cM & 127
	a7 = 0
	X = m.Env.PyUnicode_DecodeUTF8(m, D+ap, a6, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = X
	if X == a7 {
		Y = X
		goto m
	}
	if uint32(aq) < 28 {
		Y = X
		goto m
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	Y = cN
m:
	if Y != 0 {
		goto S
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	b = 0
	c = 1
	goto a
N:
	a3 = v + 2
	cI = m.G1
	a4 = cI + 190144 + v
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	ak = a5 & 255
	E = int32(*(*uint8)(unsafe.Add(a, uint32(a4+1))))
	if a5 <= -1 {
		goto T
	}
	al = a3
	T = E
	am = ak
o:
	an = T + 3
	if an == 0 {
		goto U
	}
	base.MemoryCopy(m, D+x, D+(x-(am+T))+-3, an)
U:
	U = an + x
	V = al
	goto O
T:
	if !(base.I32_extend8_s(E) < 0) {
		al = a3
		T = E & 31
		am = E<<2&384 + ak
		goto o
	}
	cJ = m.G1
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+190144+v+2))))
	al = v + 3
	T = cK
	am = E<<7&16256 + ak
	goto o
p:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = cl
	c = cm
	goto a
Q:
	eL = m.G1
	eM = m.G6
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	m.Env.PyErr_SetString(m, eN, eL+67512)
	a = m.M
	aC = 0
	aD = 1
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		b = aC
		c = aD
		goto a
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		b = aC
		c = aD
		goto a
	}
	cl = aC
	cm = aD
	goto p
V:
	cP = m.G1
	y = D + ba
	bc = m.Env.PyBytes_FromStringAndSize(m, y, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[40]))) = bc
	if bc == 0 {
		goto f
	}
	cQ = m.G1
	bd = m.Env.PyBytes_FromStringAndSize(m, y+2, int32(242))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[41]))) = bd
	if bd == 0 {
		goto f
	}
	cR = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, y+244, int32(28))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[42]))) = be
	if be == 0 {
		goto f
	}
	cS = m.G1
	bf = m.Env.PyBytes_FromStringAndSize(m, y+272, int32(40))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[43]))) = bf
	if bf == 0 {
		goto f
	}
	cT = m.G1
	bg = m.Env.PyBytes_FromStringAndSize(m, y+312, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[44]))) = bg
	if bg == 0 {
		goto f
	}
	cU = m.G1
	bh = m.Env.PyBytes_FromStringAndSize(m, y+327, int32(104))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[45]))) = bh
	if bh == 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	ar = 128
W:
	Z = 0
	aa = 1
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV+893588+ar)))
	cX = m.Env.PyObject_Hash(m, cW)
	a = m.M
	if cX == -1 {
		b = Z
		c = aa
		goto a
	}
	bk = ar + 4
	if bk != 612 {
		ar = bk
		goto W
	}
	cY = m.G1
	bl = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[46]))) = bl
	if bl == 0 {
		b = Z
		c = aa
		goto a
	}
	cZ = m.G1
	bm = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[47]))) = bm
	if bm == 0 {
		b = Z
		c = aa
		goto a
	}
	c0 = m.G1
	bn = m.Env.PyLong_FromLong(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[48]))) = bn
	if bn == 0 {
		b = Z
		c = aa
		goto a
	}
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 != 0 {
		goto b
	}
	c2 = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = c2
	bo = 1
	F = m.Env.PyTuple_Pack(m, bo, d)
	a = m.M
	if F == 0 {
		goto X
	}
	bp = m.G1
	bq = Fn2433(m, 0, bp+713200, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[49]))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < br {
		bt = bq
		goto Y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bs
	if bs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Z:
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[49])))
	bt = c4
Y:
	if bt != 0 {
		goto r
	}
X:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto r
	}
	b = 1
	c = bo
	goto a
S:
	cO = m.G1
	*(*int32)(unsafe.Add(a, uint32(cO+893588+W+128))) = Y
	ba = ap + a6
	bb = aq + 1
	if bb != 115 {
		W = W + 4
		ap = ba
		aq = bb
		goto R
	}
	goto V
f:
	aA = 0
	aB = 1
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		b = aA
		c = aB
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci == 0 {
		cl = aA
		cm = aB
		goto p
	}
	b = aA
	c = aB
	goto a
b:
	cg = 1
	b = cg
	c = cg
	goto a
r:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 != 0 {
		goto b
	}
	as = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[49])))
	bu = Fn2433(m, c7, as+713288, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[50]))) = bu
	if bu != 0 {
		goto aa
	}
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 != 0 {
		goto b
	}
aa:
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[51])))
	if da == 0 {
		goto ab
	}
	at = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[33])))
	dc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[52])))
	dd = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[53])))
	de = m.Env.PyObject_SetAttr(m, db, dc, dd)
	a = m.M
	if de < 0 {
		goto b
	}
ab:
	au = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if au == 0 {
		goto b
	}
	df = m.G1
	dg = m.Env.PyDict_GetItemString(m, au, df+40528)
	a = m.M
	if dg != 0 {
		goto ac
	}
	bv = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[33])))
	di = m.Env.PyDict_SetItemString(m, au, bv+40528, dh)
	a = m.M
	if di < 0 {
		goto b
	}
ac:
	dj = Fn2434(m)
	a = m.M
	if dj < 0 {
		goto b
	}
	dk = Fn2435(m)
	a = m.M
	if dk < 0 {
		goto b
	}
	dl = Fn2436(m)
	a = m.M
	if dl < 0 {
		goto b
	}
	dm = Fn2437(m)
	a = m.M
	if dm < 0 {
		goto b
	}
	z = 1
	dn = Fn2438(m)
	a = m.M
	if !(0 <= dn) {
		b = z
		c = 1
		goto a
	}
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[54])))
	ab = 0
	A = Fn2439(m, dp, ab, ab, ab, ab)
	a = m.M
	if A == 0 {
		b = z
		c = 5
		goto a
	}
	bw = 0
	bx = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[34])))
	dr = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[54])))
	ds = m.Env.PyDict_SetItem(m, dq, dr, A)
	a = m.M
	if bw <= ds {
		goto ad
	}
	e = A
	g = 5
	h = bw
c:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if h == 0 {
		b = z
		c = g
		goto a
	}
	j = g
	k = h
e:
	ce = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ce {
		b = z
		c = j
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cf
	if cf != 0 {
		b = z
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = z
	c = j
	goto a
ad:
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < by {
		goto t
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bz
	if bz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	bA = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dt
	av = 0
	du = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[56])))
	w = Fn2439(m, du, d+48, 1, av, av)
	a = m.M
	if w == 0 {
		b = 1
		c = 7
		goto a
	}
	bB = 7
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[55])))
	B = Fn2440(m, w, dw)
	a = m.M
	if B == 0 {
		e = w
		g = bB
		h = av
		goto c
	}
	bC = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[34])))
	dy = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[57])))
	dz = m.Env.PyDict_SetItem(m, dx, dy, B)
	a = m.M
	if !(0 <= dz) {
		e = w
		g = bB
		h = B
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bD {
		goto u
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bE
	if bE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto v
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	aw = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[34])))
	dB = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[58])))
	dC = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[59])))
	dD = m.Env.PyDict_SetItem(m, dA, dB, dC)
	a = m.M
	if !(0 <= dD) {
		b = 1
		c = 9
		goto a
	}
	ax = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[34])))
	dF = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[60])))
	dG = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[61])))
	dH = m.Env.PyDict_SetItem(m, dE, dF, dG)
	a = m.M
	if !(0 <= dH) {
		b = 1
		c = 11
		goto a
	}
	ay = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[34])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[62])))
	dK = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[63])))
	dL = m.Env.PyDict_SetItem(m, dI, dJ, dK)
	a = m.M
	if !(0 <= dL) {
		b = 1
		c = 22
		goto a
	}
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		b = 1
		c = 25
		goto a
	}
	bH = 25
	bI = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[64])))
	dN = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[65])))
	dO = m.Env.PyDict_SetItem(m, l, dM, dN)
	a = m.M
	if !(0 <= dO) {
		e = l
		g = bH
		h = 0
		goto c
	}
	G = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[66])))
	dQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[67])))
	dR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[34])))
	dS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[68])))
	q = Fn2441(m, G+713120, dP, dQ, dR, dS)
	a = m.M
	if q == 0 {
		e = l
		g = bH
		h = 0
		goto c
	}
	dT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = l
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H + 1
	if H == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	bJ = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[34])))
	dV = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[66])))
	dW = m.Env.PyDict_SetItem(m, dU, dV, q)
	a = m.M
	if !(0 <= dW) {
		j = 25
		k = q
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bL
	if bL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		b = 1
		c = 33
		goto a
	}
	bM = 33
	bN = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[64])))
	dY = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[65])))
	dZ = m.Env.PyDict_SetItem(m, n, dX, dY)
	a = m.M
	if dZ < 0 {
		j = bM
		k = n
		goto e
	}
	I = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[69])))
	d1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[67])))
	d2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[34])))
	d3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[70])))
	r = Fn2441(m, I+713136, d0, d1, d2, d3)
	a = m.M
	if r == 0 {
		j = bM
		k = n
		goto e
	}
	d4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = n
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
	if J == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	bO = 0
	bP = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[34])))
	d6 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[69])))
	d7 = m.Env.PyDict_SetItem(m, d5, d6, r)
	a = m.M
	if !(bO <= d7) {
		e = r
		g = 33
		h = bO
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bQ {
		goto x
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bR
	if bR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		b = 1
		c = 77
		goto a
	}
	bS = 77
	bT = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[64])))
	d9 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[71])))
	ea = m.Env.PyDict_SetItem(m, o, d8, d9)
	a = m.M
	if !(0 <= ea) {
		e = o
		g = bS
		h = 0
		goto c
	}
	K = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[72])))
	ec = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[67])))
	ed = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[34])))
	ee = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[73])))
	s = Fn2441(m, K+713152, eb, ec, ed, ee)
	a = m.M
	if s == 0 {
		e = o
		g = bS
		h = 0
		goto c
	}
	ef = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = o
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
	if L == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	bU = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[34])))
	eh = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[72])))
	ei = m.Env.PyDict_SetItem(m, eg, eh, s)
	a = m.M
	if !(0 <= ei) {
		j = 77
		k = s
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bV {
		goto y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bW
	if bW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		b = 1
		c = 82
		goto a
	}
	bX = 82
	bY = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[64])))
	ek = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[74])))
	el = m.Env.PyDict_SetItem(m, p, ej, ek)
	a = m.M
	if el < 0 {
		j = bX
		k = p
		goto e
	}
	N = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[75])))
	en = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[67])))
	eo = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[34])))
	ep = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[76])))
	t = Fn2441(m, N+713168, em, en, eo, ep)
	a = m.M
	if t == 0 {
		j = bX
		k = p
		goto e
	}
	eq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = p
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	if O == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	bZ = 0
	b0 = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[34])))
	es = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[75])))
	et = m.Env.PyDict_SetItem(m, er, es, t)
	a = m.M
	if !(bZ <= et) {
		e = t
		g = 82
		h = bZ
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b1 {
		goto z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b2
	if b2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		b = 1
		c = 101
		goto a
	}
	b3 = 0
	az = 101
	b4 = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[77])))
	ev = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[65])))
	ew = m.Env.PyDict_SetItem(m, i, eu, ev)
	a = m.M
	if ew < b3 {
		e = i
		g = az
		h = b3
		goto c
	}
	b5 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[64])))
	ey = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[78])))
	ez = m.Env.PyDict_SetItem(m, i, ex, ey)
	a = m.M
	if !(0 <= ez) {
		e = i
		g = az
		h = 0
		goto c
	}
	P = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[79])))
	eB = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[67])))
	eC = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[34])))
	eD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[80])))
	u = Fn2441(m, P+713184, eA, eB, eC, eD)
	a = m.M
	if u == 0 {
		e = i
		g = az
		h = 0
		goto c
	}
	eE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = i
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
	if Q == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	b6 = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[34])))
	eG = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[79])))
	eH = m.Env.PyDict_SetItem(m, eF, eG, u)
	a = m.M
	if !(0 <= eH) {
		j = 101
		k = u
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b7 {
		goto A
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b8
	if b8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		goto b
	}
	b9 = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[34])))
	eJ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[81])))
	eK = m.Env.PyDict_SetItem(m, eI, eJ, C)
	a = m.M
	if !(0 <= eK) {
		j = 1
		k = C
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ca {
		goto d
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cb
	if cb != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
F:
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS != 0 {
		goto d
	}
	eT = m.G1
	eU = m.G3
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	m.Env.PyErr_SetString(m, eV, eT+40523)
	a = m.M
	goto d
H:
	cr = 0
	goto I
}
func Fn3424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cZ, b, au, c0, ac, ad, av, ae, aw, c1, c2, ax, c3, R, ay, af int32
	var c4, S, c5, c6, c7, T, az, aA, U, aB, ag, ah, aC, c8, V, aD int32
	var r, c9, aE, c, da, aF, db, s, dc, aG, aH, aI, dd, de, df, W int32
	var aJ, aK, aL, dg, aM, aN, aO, dh, di, X, aP, aQ, aR, aS, aT, dj int32
	var ai, dk, D, aU, aV, dl, dm, dn, aW, h, do, aX, dp, aY, dq, dr int32
	var i, aZ, a0, ds, dt, aj, ak, a1, a2, a3, a4, a5, E, t, a6, a7 int32
	var n, a8, a9, ba, bb, du, bc, dv, bd, dw, dx, be, bf, bg, bh, dy int32
	var al, dz, F, bi, bj, dA, dB, dC, bk, j, dD, bl, dE, bm, dF, dG int32
	var f, bn, bo, dH, bp, dI, bq, dJ, dK, u, dL, dM, am, an, br, bs int32
	var bt, bu, bv, G, v, bw, o, bx, by, bz, bA, bB, bC, dN, bD, dO int32
	var bE, dP, dQ, bF, bG, bH, bI, dR, ao, dS, H, bJ, bK, dT, dU, dV int32
	var bL, k, dW, bM, dX, bN, dY, dZ, e, bO, bP, d0, bQ, d1, bR, d2 int32
	var d3, w, d4, d5, ap, aq, bS, bT, bU, bV, I, x, bW, bX, p, bY int32
	var bZ, b0, b1, b2, b3, d6, b4, d7, b5, d8, d9, b6, b7, b8, b9, ea int32
	var ar, eb, J, ca, cb, ec, ed, ee, cc, cd, ce, cf, l, ef, cg, eg int32
	var ch, eh, ei, g, ci, cj, ej, ck, ek, cl, el, em, y, en, eo, as int32
	var at, cm, cn, co, cp, cq, K, z, cr, q, cs, ct, cu, cv, cw, cx int32
	var ep, cy, eq, cz, er, es, cA, cB, cC, cD, cE, cF, et, cG, eu, ev int32
	var cH, ew, cI, ex, cJ, ey, ez, eA, eB, cK, cL, cM, cN, L, N, cO int32
	var cP, A, B, cQ, cR, O, P, cS, cT, Y, Z, d, cU, C, aa, cV int32
	var cW, ab, cX, cY, Q int32
	var eC int64
	_, _, _ = c7, dc, df
	cZ = m.G0
	b = cZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	au = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c0
	eC = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eC
	if l3 == 0 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto e
	}
	if ac == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 80351
	dc = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aa
	}
	aG = s + 5130
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	if l2 < 1 {
		goto ac
	}
	aH = 2
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	if l2 < 1 {
		goto ae
	}
	aI = s + 21920
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	dd = m.G12
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, s+104287, b)
	a = m.M
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
f:
	aL = m.G1
	Fn3370(m, aL+77933, 46, aL+2398)
	a = m.M
	Q = 0
c:
	m.G0 = b + 80
	return Q
r:
	aN = 0
	if aN <= aM {
		goto ag
	}
	d = 47
a:
	cU = m.G1
	Fn3370(m, cU+77933, d, cU+2398)
	a = m.M
	C = aN
s:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cV {
		goto g
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cW
	if cW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		Q = C
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cX {
		Q = C
		goto c
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cY
	if cY != 0 {
		Q = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	Q = C
	goto c
ah:
	dg = m.Env.PyObject_SetAttr(m, c, aE, r)
	a = m.M
	aM = dg
	goto r
d:
	c9 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[85])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(da)+76))
	if aF == 0 {
		goto ah
	}
	db = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, c, aE, r)
	a = m.M
	aM = db
	goto r
o:
	switch l2 + -1 {
	case 0:
		ag = 0
		goto t
	case 1:
		goto ai
	default:
		goto Z
	}
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto b
p:
	c1 = m.G1
	c2 = Fn3425(m, l3, l1+l2<<2, b+56, b+72, l2, ac, c1+80351)
	a = m.M
	if c2 < 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax != 0 {
		af = ax
		goto aj
	}
	c3 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[84])))
	ay = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ay {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ay + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	af = R
aj:
	if l2 != 0 {
		r = af
		goto d
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if c4 != 0 {
		r = af
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 104833
	c5 = m.G12
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, S+104287, b+32)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aw {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aw + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	goto p
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < av {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = av + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	goto q
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	if ag != 0 {
		r = ag
		goto d
	}
	c8 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[84])))
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aD {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aD + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	r = V
	goto d
ai:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	ag = U
	goto t
aa:
	aG = s + 5883
	goto ab
ac:
	aH = 1
	goto ad
ae:
	aI = s + 104833
	goto af
ag:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	X = m.Env.PyObject_VectorcallMethod(m, di, b+56, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if X == 0 {
		d = 48
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aR {
		goto v
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	aT = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[87])))
	ai = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[88])))
	dk = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dj, ai, dk)
	a = m.M
	if D == 0 {
		goto ar
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		h = D
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aU + 1
	h = D
w:
	do = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[89])))
	dp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if aY == 0 {
		goto as
	}
	dq = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, h, aX)
	a = m.M
	i = dq
at:
	if i != 0 {
		goto au
	}
	O = 54
	P = h
x:
	cS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cS {
		d = O
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cT
	if cT != 0 {
		d = O
		goto a
	}
	Y = O
	Z = P
h:
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	d = Y
	goto a
ar:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto y
	}
	dl = m.G16
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, aV, dm)
	a = m.M
	if dn != 0 {
		goto av
	}
	d = 54
	goto a
y:
	aW = Fn3389(m, ai)
	a = m.M
	if aW != 0 {
		h = aW
		goto w
	}
	d = 54
	goto a
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
as:
	dr = m.Env.PyObject_GetAttr(m, h, aX)
	a = m.M
	i = dr
	goto at
au:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	ds = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dt = m.G21
	if ds == dt {
		goto aw
	}
	a5 = b + 60
	E = i
	t = 0
	a6 = -2147483648
ax:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	n = Fn3384(m, E, a5, a6)
	a = m.M
	if t == a7 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto A
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
A:
	if n != 0 {
		goto ay
	}
	d = 54
	goto a
aw:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a1 + 1
az:
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a2 + 1
aA:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto B
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	a5 = b + 56
	E = aj
	t = ak
	a6 = 1
	goto ax
ay:
	du = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[90])))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dv)+76))
	if bd == 0 {
		goto aB
	}
	dw = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, c, bc, n)
	a = m.M
	be = dw
aC:
	if 0 <= be {
		goto aD
	}
	A = 54
	B = n
j:
	cQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cQ {
		d = A
		goto a
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cR
	if cR == 0 {
		Y = A
		Z = B
		goto h
	}
	d = A
	goto a
aB:
	dx = m.Env.PyObject_SetAttr(m, c, bc, n)
	a = m.M
	be = dx
	goto aC
aD:
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	bh = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[87])))
	al = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[88])))
	dz = *(*int32)(unsafe.Add(a, uint32(al)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dy, al, dz)
	a = m.M
	if F == 0 {
		goto aE
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		j = F
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bi + 1
	j = F
D:
	dD = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[91])))
	dE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bm == 0 {
		goto aF
	}
	dF = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, j, bl)
	a = m.M
	f = dF
aG:
	if f != 0 {
		goto aH
	}
	L = 58
	N = j
E:
	cO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cO {
		d = L
		goto a
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cP
	if cP == 0 {
		Y = L
		Z = N
		goto h
	}
	d = L
	goto a
aE:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto F
	}
	dA = m.G16
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, bj, dB)
	a = m.M
	if dC != 0 {
		goto aI
	}
	d = 58
	goto a
F:
	bk = Fn3389(m, al)
	a = m.M
	if bk != 0 {
		j = bk
		goto D
	}
	d = 58
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aF:
	dG = m.Env.PyObject_GetAttr(m, j, bl)
	a = m.M
	f = dG
	goto aG
aH:
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto G
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	dH = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[90])))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bq == 0 {
		goto aJ
	}
	dJ = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	u = dJ
aK:
	if u != 0 {
		goto aL
	}
	O = 58
	P = f
	goto x
aJ:
	dK = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	u = dK
	goto aK
aL:
	dL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dM = m.G21
	if dL == dM {
		goto aM
	}
	bv = b + 60
	G = f
	v = 0
	bw = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	o = Fn3384(m, G, bv, bw)
	a = m.M
	if v == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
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
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	if o != 0 {
		goto aO
	}
	d = 58
	goto a
aM:
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	br = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < br {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = br + 1
aP:
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bs {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bs + 1
aQ:
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		goto J
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	bv = b + 56
	G = am
	v = an
	bw = 2
	goto aN
aO:
	dN = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[92])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dO)+76))
	if bE == 0 {
		goto aR
	}
	dP = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, c, bD, o)
	a = m.M
	bF = dP
aS:
	if 0 <= bF {
		goto aT
	}
	A = 58
	B = o
	goto j
aR:
	dQ = m.Env.PyObject_SetAttr(m, c, bD, o)
	a = m.M
	bF = dQ
	goto aS
aT:
	bG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bI = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[87])))
	ao = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[88])))
	dS = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dR, ao, dS)
	a = m.M
	if H == 0 {
		goto aU
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bJ {
		k = H
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ + 1
	k = H
L:
	dW = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[91])))
	dX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bN == 0 {
		goto aV
	}
	dY = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, k, bM)
	a = m.M
	e = dY
aW:
	if e != 0 {
		goto aX
	}
	L = 62
	N = k
	goto E
aU:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto M
	}
	dT = m.G16
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, bK, dU)
	a = m.M
	if dV != 0 {
		goto aY
	}
	d = 62
	goto a
M:
	bL = Fn3389(m, ao)
	a = m.M
	if bL != 0 {
		k = bL
		goto L
	}
	d = 62
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aV:
	dZ = m.Env.PyObject_GetAttr(m, k, bM)
	a = m.M
	e = dZ
	goto aW
aX:
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto N
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	d0 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[90])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bR == 0 {
		goto aZ
	}
	d2 = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	w = d2
a0:
	if w == 0 {
		goto a1
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d5 = m.G21
	if d4 == d5 {
		goto a2
	}
	I = e
	x = 0
	bW = b + 60
	bX = -2147483647
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	p = Fn3384(m, I, bW, bX)
	a = m.M
	if x == 0 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bY {
		goto l
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ
	if bZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	b0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b0 {
		goto O
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b1
	if b1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	b2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b2 {
		goto P
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b3
	if b3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	if p != 0 {
		goto a4
	}
	d = 62
	goto a
aZ:
	d3 = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	w = d3
	goto a0
m:
	ef = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[91])))
	eg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if ch == 0 {
		goto a5
	}
	eh = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, l, cg)
	a = m.M
	g = eh
a6:
	if g != 0 {
		goto a7
	}
	L = 66
	N = l
	goto E
a1:
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if cd <= 1073741823 {
		goto a8
	}
	d = 62
	goto a
a2:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bS {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bS + 1
a9:
	bT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bT {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bT + 1
ba:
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
	I = ap
	x = aq
	bW = b + 56
	bX = 2
	goto a3
a4:
	d6 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[93])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(d7)+76))
	if b5 == 0 {
		goto bb
	}
	d8 = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, c, b4, p)
	a = m.M
	b6 = d8
bc:
	if 0 <= b6 {
		goto bd
	}
	A = 62
	B = p
	goto j
bb:
	d9 = m.Env.PyObject_SetAttr(m, c, b4, p)
	a = m.M
	b6 = d9
	goto bc
bd:
	b7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b7 {
		goto R
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	b9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[87])))
	ar = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[88])))
	eb = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, ea, ar, eb)
	a = m.M
	if J == 0 {
		goto be
	}
	ca = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ca {
		l = J
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ca + 1
	l = J
	goto m
be:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto S
	}
	ec = m.G16
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, cb, ed)
	a = m.M
	if ee != 0 {
		goto bf
	}
	d = 66
	goto a
S:
	cc = Fn3389(m, ar)
	a = m.M
	if cc != 0 {
		l = cc
		goto m
	}
	d = 66
	goto a
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
a8:
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	cf = 62
	if ce != 0 {
		d = cf
		goto a
	}
	Y = cf
	Z = e
	goto h
a5:
	ei = m.Env.PyObject_GetAttr(m, l, cg)
	a = m.M
	g = ei
	goto a6
a7:
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ci {
		goto T
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cj
	if cj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	ej = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[90])))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if cl == 0 {
		goto bg
	}
	el = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, c, ck)
	a = m.M
	y = el
bh:
	if y != 0 {
		goto bi
	}
	O = 66
	P = g
	goto x
bg:
	em = m.Env.PyObject_GetAttr(m, c, ck)
	a = m.M
	y = em
	goto bh
bi:
	en = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eo = m.G21
	if en == eo {
		goto bj
	}
	cq = b + 60
	K = g
	z = 0
	cr = -2147483647
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	q = Fn3384(m, K, cq, cr)
	a = m.M
	if z == 0 {
		goto n
	}
	cs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cs {
		goto n
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ct
	if ct != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cu {
		goto U
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cv
	if cv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	cw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cw {
		goto V
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cx
	if cx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
V:
	if q != 0 {
		goto bl
	}
	d = 66
	goto a
bj:
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cm {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cm + 1
bm:
	cn = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cn {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cn + 1
bn:
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < co {
		goto W
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cp
	if cp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	cq = b + 56
	K = as
	z = at
	cr = 2
	goto bk
bl:
	ep = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[94])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(eq)+76))
	if cz == 0 {
		goto bo
	}
	er = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, c, cy, q)
	a = m.M
	cA = er
bp:
	if 0 <= cA {
		goto bq
	}
	A = 66
	B = q
	goto j
bo:
	es = m.Env.PyObject_SetAttr(m, c, cy, q)
	a = m.M
	cA = es
	goto bp
bq:
	cB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cB {
		goto X
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	if cC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[84])))
	cF = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[95])))
	et = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(et)+76))
	if cG == 0 {
		goto br
	}
	eu = m.T0[cG].(func(*base.Module, int32, int32, int32) int32)(m, c, cF, cE)
	a = m.M
	cH = eu
bs:
	if 0 <= cH {
		goto bt
	}
	d = 67
	goto a
br:
	ev = m.Env.PyObject_SetAttr(m, c, cF, cE)
	a = m.M
	cH = ev
	goto bs
bt:
	ew = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[96])))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(ex)+76))
	if cJ == 0 {
		goto bu
	}
	ey = m.G10
	ez = m.T0[cJ].(func(*base.Module, int32, int32, int32) int32)(m, c, cI, ey)
	a = m.M
	cK = ez
bv:
	if 0 <= cK {
		goto bw
	}
	d = 70
	goto a
bu:
	eA = m.G10
	eB = m.Env.PyObject_SetAttr(m, c, cI, eA)
	a = m.M
	cK = eB
	goto bv
bw:
	cL = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < cM {
		C = cL
		goto s
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = cM + 1
	C = cN
	goto s
}
func Fn4131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, b, au, de, av, aw, aQ, ax, aR, ay, aS, az, aT, df, dg, aU int32
	var dh, aV, di, aW, J, dj, aA, dk, aB, dl, af, aX, aC, aD, aY, aE int32
	var aZ, aF, a0, dm, a1, dn, a2, K, do, a3, a4, dp, dq, dr, x, ds int32
	var aG, d, h, dt, du, dv, a5, a6, a7, dw, aH, dx, L, a8, a9, dy int32
	var dz, dA, ba, i, bb, dB, aI, dC, N, bc, bd, dD, dE, dF, be, s int32
	var y, bf, bg, bh, bi, z, bj, bk, bl, f, bm, bn, dG, dH, dI, dJ int32
	var bo, bp, bq, br, bs, bt, dK, aJ, dL, O, bu, bv, dM, dN, dO, bw int32
	var g, bx, dP, dQ, by, P, bz, bA, bB, bC, bD, bE, dR, dS, aK, aL int32
	var bF, bG, bH, bI, Q, A, bJ, bK, bL, c, bM, bN, bO, bP, bQ, bR int32
	var dT, bS, dU, bT, dV, dW, j, dX, bU, dY, bV, dZ, d0, t, bW, bX int32
	var bY, bZ, b0, b1, d1, u, b2, d2, b3, d3, b4, d4, d5, B, d6, d7 int32
	var k, b5, b6, b7, b8, b9, d8, d9, ca, ea, eb, ec, ed, cb, ee, ef int32
	var R, cc, cd, ag, ce, cf, eg, cg, eh, ch, ei, ej, l, ek, ci, el int32
	var cj, em, en, v, ck, cl, eo, cm, cn, co, cp, cq, cr, w, cs, ep int32
	var C, ct, eq, er, n, cu, cv, S, cw, es, et, cx, eu, ev, T, cy int32
	var cz, cA, cB, e, cC, cD, ew, ex, ey, ez, cE, cF, cG, ah, ai, U int32
	var aj, cH, cI, cJ, cK, cL, cM, D, E, F, G, H, cN, cO, V, W int32
	var X, Y, Z, aa, ab, ac, cP, cQ, o, p, q, cR, cS, I, ad, cT int32
	var aM, eA, ak, aN, aO, cU, r, al, cV, cW, am, cX, cY, an, cZ, c0 int32
	var ao, c1, c2, aP, ap, eB, eC, eD, aq, c3, c4, ar, c5, c6, as, c7 int32
	var c8, at, c9, da, db, ae int32
	var dc, eE, eF int64
	_, _, _, _, _ = do, dr, ed, ez, eD
	dd = m.G0
	b = dd - 144
	m.G0 = b
	dc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dc
	au = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = de
	eE = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eF
	if l3 == 0 {
		goto t
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto i
	}
	if av == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 31589
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 21920
	do = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto ai
	}
	a3 = K + 5130
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	if l2 < 3 {
		goto ak
	}
	a4 = 4
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	dp = m.G12
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, K+104287, b)
	a = m.M
d:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ar == 0 {
		goto j
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c5 {
		goto j
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c6
	if c6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as == 0 {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c7 {
		goto k
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c8
	if c8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
k:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c9 {
		goto l
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = da
	if da != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	db = m.G1
	Fn4053(m, db+31561, 238, db+1180)
	a = m.M
	ae = 0
e:
	m.G0 = b + 144
	return ae
i:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aq == 0 {
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c3 {
		goto d
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c4
	if c4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap + 31589
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap + 21920
	eB = m.G12
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, ap+104287, b+64)
	a = m.M
	goto i
b:
	ds = m.G9
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ds == h {
		goto y
	}
	dt = m.G10
	if h == dt {
		goto y
	}
	du = m.G5
	if h != du {
		goto am
	}
y:
	dv = m.G9
	a6 = base.B2i32(h == dv)
an:
	if a6 == 0 {
		goto z
	}
	a7 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[102])))
	aH = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[103])))
	dx = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dw, aH, dx)
	a = m.M
	if L == 0 {
		goto ao
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a8 {
		i = L
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a8 + 1
	i = L
A:
	bb = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[102])))
	aI = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[104])))
	dC = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dB, aI, dC)
	a = m.M
	if N == 0 {
		goto ap
	}
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bc {
		s = N
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bc + 1
	s = N
B:
	y = Fn4132(m, i, s)
	a = m.M
	if y != 0 {
		goto aq
	}
	ah = s
	ai = 0
	U = i
	aj = 239
C:
	cH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cH {
		goto D
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cI
	if cI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	if ah == 0 {
		I = ai
		ad = aj
		goto f
	}
	cJ = ah
	cK = ai
	cL = aj
ar:
	cM = 0
	D = cJ
	E = cM
	F = cK
	G = cL
	H = cM
n:
	cN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cN {
		V = E
		W = F
		X = G
		Y = H
		goto o
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cO
	if cO != 0 {
		V = E
		W = F
		X = G
		Y = H
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	V = E
	W = F
	X = G
	Y = H
o:
	if V == 0 {
		o = W
		p = X
		q = Y
		goto g
	}
	Z = V
	aa = W
	ab = X
	ac = Y
E:
	cP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cP {
		o = aa
		p = ab
		q = ac
		goto g
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cQ
	if cQ != 0 {
		o = aa
		p = ab
		q = ac
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	o = aa
	p = ab
	q = ac
g:
	if q == 0 {
		I = o
		ad = p
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cR {
		I = o
		ad = p
		goto f
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cS
	if cS != 0 {
		I = o
		ad = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	I = o
	ad = p
f:
	cT = m.G1
	Fn4053(m, cT+31561, ad, cT+1180)
	a = m.M
	if I != 0 {
		aM = I
		goto F
	}
as:
	r = 0
h:
	al = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if al == 0 {
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cV {
		goto p
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cW
	if cW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
p:
	am = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if am == 0 {
		goto q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		goto q
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cY
	if cY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
q:
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if an == 0 {
		goto r
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cZ {
		goto r
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c0
	if c0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
r:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ao == 0 {
		ae = r
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c1 {
		ae = r
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c2
	if c2 != 0 {
		ae = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	ae = r
	goto e
t:
	switch l2 + -3 {
	case 0:
		aC = 0
		goto G
	case 1:
		goto at
	default:
		goto ah
	}
u:
	df = m.G1
	dg = Fn4093(m, l3, l1+l2<<2, b+112, b+96, l2, av, df+31589)
	a = m.M
	if dg < 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aU != 0 {
		J = aU
		goto au
	}
	dh = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < aV {
		goto av
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = aV + 1
av:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	J = aW
au:
	if 2 < uint32(l2) {
		x = J
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if dj != 0 {
		goto aw
	}
	aP = l2
	goto m
v:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aT {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aT + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	goto u
w:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aS {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aS + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	goto v
x:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aR {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aR + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	goto w
ag:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aQ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aQ + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	goto x
aw:
	aA = l2 + 1
	if aA == 3 {
		x = J
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b+96+aA<<2)))
	if dk == 0 {
		aP = aA
		goto m
	}
	aB = l2 + 2
	if aB == 3 {
		x = J
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b+96+aB<<2)))
	if dl == 0 {
		aP = aB
		goto m
	}
	x = J
	goto b
G:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aY {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = aY + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aZ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = aZ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a0 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	if aC != 0 {
		x = aC
		goto b
	}
	dm = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < a1 {
		goto aE
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = a1 + 1
aE:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	x = a2
	goto b
at:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aX {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aX + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	aC = af
	goto G
ai:
	a3 = K + 5883
	goto aj
ak:
	a4 = 3
	goto al
H:
	if 1073741823 < aN {
		r = ak
		goto h
	}
	cU = aN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cU
	if cU != 0 {
		r = ak
		goto h
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	r = ak
	goto h
F:
	eA = *(*int32)(unsafe.Add(a, uint32(aM)))
	ak = 0
	aN = eA
	aO = aM
	goto H
I:
	cG = 0
	ah = cG
	ai = cG
	U = cE
	aj = cF
	goto C
aG:
	cD = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cD + 22063
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ew
	ex = m.G12
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, cD+21685, b+32)
	a = m.M
	cE = n
	cF = 240
	goto I
a:
	cC = m.G1
	Fn4053(m, cC+31561, e, cC+1180)
	a = m.M
	goto as
am:
	a5 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= a5 {
		a6 = a5
		goto an
	}
	e = 239
	goto a
z:
	ep = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[100])))
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ct {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ct + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	n = m.Env.PyObject_VectorcallMethod(m, er, b+112, int32(-2147483646), int32(0))
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cu {
		goto J
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cv
	if cv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	S = 240
	if n == 0 {
		e = S
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	es = m.G27
	if cw == es {
		goto aI
	}
	et = m.G5
	if n != et {
		goto aG
	}
aI:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	eu = m.G22
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	T = Fn4046(m, ev, b+116, -2147483647, cx)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cy {
		goto K
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cz
	if cz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	if T == 0 {
		e = S
		goto a
	}
	Fn4097(m, T, 0)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cA {
		e = S
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cB
	if cB != 0 {
		e = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	e = S
	goto a
ao:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto L
	}
	dy = m.G16
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, a9, dz)
	a = m.M
	if dA != 0 {
		goto aJ
	}
	e = 239
	goto a
L:
	ba = Fn4059(m, aH)
	a = m.M
	if ba != 0 {
		i = ba
		goto A
	}
	e = 239
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
M:
	cE = i
	cF = 239
	goto I
ap:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto aK
	}
	dD = m.G16
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bd, dE)
	a = m.M
	if dF == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	be = Fn4059(m, aI)
	a = m.M
	if be == 0 {
		goto M
	}
	s = be
	goto B
aq:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto N
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bh {
		goto O
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	if bi != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	z = m.Env.PyNumber_Invert(m, y)
	a = m.M
	if z == 0 {
		bj = 0
		Z = y
		aa = bj
		ab = 239
		ac = bj
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto P
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	f = Fn4133(m, h, z)
	a = m.M
	if f != 0 {
		goto aL
	}
	bB = z
	bC = 0
	bD = 239
aM:
	bE = 0
	D = bB
	E = bC
	F = bE
	G = bD
	H = bE
	goto n
aN:
	dR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dS = m.G21
	if dR == dS {
		goto aO
	}
	Q = g
	A = 0
	bJ = b + 112 | 4
	bK = -2147483644
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	bL = 0
	c = Fn4046(m, Q, bJ, bK, bL)
	a = m.M
	if A == bL {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bM {
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bN
	if bN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto Q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bP
	if bP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Q:
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bQ {
		goto R
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bR
	if bR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	if c != 0 {
		goto aQ
	}
	e = 242
	goto a
aL:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto S
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	dG = m.G9
	if f == dG {
		goto T
	}
	dH = m.G10
	if f == dH {
		goto T
	}
	dI = m.G5
	if f != dI {
		goto aR
	}
T:
	dJ = m.G9
	bq = base.B2i32(f == dJ)
aS:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto U
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	if bq != 0 {
		goto z
	}
	bt = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[102])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[105])))
	dL = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dK, aJ, dL)
	a = m.M
	if O == 0 {
		goto aT
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		g = O
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bu + 1
	g = O
V:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bx + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	by = 0
	P = m.Env.PyObject_VectorcallMethod(m, dQ, b+112, int32(-2147483646), by)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto W
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if P != 0 {
		goto aN
	}
	bB = g
	bC = by
	bD = 242
	goto aM
aR:
	bo = 0
	bp = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bo <= bp {
		bq = bp
		goto aS
	}
	V = f
	W = 0
	X = 239
	Y = bo
	goto o
aT:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto X
	}
	dM = m.G16
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_GivenExceptionMatches(m, bv, dN)
	a = m.M
	if dO != 0 {
		goto aV
	}
	e = 242
	goto a
X:
	bw = Fn4059(m, aJ)
	a = m.M
	if bw != 0 {
		g = bw
		goto V
	}
	e = 242
	goto a
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
aO:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bF {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bF + 1
aW:
	bG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bG {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bG + 1
aX:
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bH {
		goto Y
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	if bI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	Q = aK
	A = aL
	bJ = b + 112
	bK = 5
	goto aP
aQ:
	dT = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[107])))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bT == 0 {
		goto aY
	}
	dV = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	j = dV
aZ:
	if j != 0 {
		goto a0
	}
	w = 244
c:
	cs = m.G1
	Fn4053(m, cs+31561, w, cs+1180)
	a = m.M
	aM = c
	goto F
aY:
	dW = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	j = dW
	goto aZ
a0:
	dX = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[108])))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bV == 0 {
		goto a1
	}
	dZ = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, d, bU)
	a = m.M
	t = dZ
a2:
	bW = 0
	if t != 0 {
		goto a3
	}
	Z = j
	aa = c
	ab = 244
	ac = bW
	goto E
a1:
	d0 = m.Env.PyObject_GetAttr(m, d, bU)
	a = m.M
	t = d0
	goto a2
a3:
	bX = m.Env.PySequence_Contains(m, t, j)
	a = m.M
	if !(0 <= bX) {
		D = t
		E = j
		F = c
		G = 244
		H = bW
		goto n
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bY {
		goto Z
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bZ
	if bZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto aa
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b1
	if b1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	if bX != 1 {
		goto a4
	}
	d1 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[109])))
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b2 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b2 + 1
a5:
	d2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[107])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if b4 == 0 {
		goto a6
	}
	d4 = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	B = d4
a7:
	if B != 0 {
		goto a8
	}
	ah = 0
	ai = c
	U = u
	aj = 246
	goto C
a4:
	eg = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[108])))
	eh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if ch == 0 {
		goto a9
	}
	ei = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, d, cg)
	a = m.M
	l = ei
ba:
	if l != 0 {
		goto bb
	}
	w = 248
	goto c
a6:
	d5 = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	B = d5
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	k = m.Env.PyObject_VectorcallMethod(m, d7, b+112, int32(-2147483645), int32(0))
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b5 {
		goto ab
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b6
	if b6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b7 {
		goto ac
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b8
	if b8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	if k == 0 {
		w = 246
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d8 = m.G27
	if b9 == d8 {
		goto bc
	}
	d9 = m.G5
	if k != d9 {
		ca = m.G1
		ea = *(*int32)(unsafe.Add(a, uint32(b9)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = ca + 22063
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = ea
		eb = m.G12
		ec = *(*int32)(unsafe.Add(a, uint32(eb)))
		ed = m.Env.PyErr_Format(m, ec, ca+21685, b+48)
		a = m.M
		o = c
		p = 246
		q = k
		goto g
	}
bc:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	ee = m.G34
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	R = Fn4046(m, ef, b+116, -2147483647, cb)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cc {
		goto ad
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cd
	if cd != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	ag = 245
	if R == 0 {
		w = ag
		goto c
	}
	Fn4097(m, R, 0)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ce {
		w = ag
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cf
	if cf != 0 {
		w = ag
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	w = ag
	goto c
a9:
	ej = m.Env.PyObject_GetAttr(m, d, cg)
	a = m.M
	l = ej
	goto ba
bb:
	ek = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[107])))
	el = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if cj == 0 {
		goto bd
	}
	em = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, c, ci)
	a = m.M
	v = em
be:
	ck = 248
	if v == 0 {
		cJ = l
		cK = c
		cL = ck
		goto ar
	}
	cl = 0
	eo = m.Env.PyObject_SetItem(m, l, v, c)
	a = m.M
	if eo < cl {
		D = l
		E = cl
		F = c
		G = ck
		H = v
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cm {
		goto ae
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	if cn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	co = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < co {
		goto af
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cp
	if cp != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if cq <= 1073741823 {
		goto bf
	}
	r = c
	goto h
bd:
	en = m.Env.PyObject_GetAttr(m, c, ci)
	a = m.M
	v = en
	goto be
bf:
	cr = cq + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	ak = c
	aN = cr
	aO = c
	goto H
}
func Fn6066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dJ, b, bk, dK, ap, bl, aK, bm, aL, bn, aM, dL, dM, aN, bo, aO int32
	var bp, aq, dN, dO, dP, aP, dQ, dR, bq, aQ, aR, br, dS, bs, bt, aS int32
	var J, K, dT, dU, dV, dW, bu, l, bv, e, dX, dY, bw, dZ, aT, d0 int32
	var S, bx, by, d1, d2, d3, bz, n, d4, d5, aU, aV, bA, bB, bC, bD int32
	var T, bE, L, bF, bG, ar, bH, bI, bJ, bK, bL, bM, c, d6, bN, d7 int32
	var bO, d8, d9, g, ea, eb, ec, ed, bP, bQ, aW, bR, bS, bT, h, U int32
	var j, ee, ef, bU, eg, eh, ei, ej, bV, ek, el, bW, em, en, eo, bX int32
	var bY, o, aX, ep, eq, bZ, er, es, et, eu, b0, ev, ew, b1, ex, ey int32
	var ez, b2, b3, eA, b4, eB, b5, eC, eD, u, b6, b7, b8, b9, ca, p int32
	var cb, cc, cd, ce, eE, cf, eF, cg, eG, eH, q, ch, ci, cj, ck, eI int32
	var eJ, eK, eL, N, cl, cm, cn, co, cp, cq, eM, cr, eN, cs, eO, eP int32
	var aY, k, eQ, ct, eR, cu, eS, eT, d, cv, cw, eU, eV, eW, eX, cx int32
	var cy, cz, v, cA, eY, cB, eZ, cC, e0, e1, r, aZ, V, a0, f, e2 int32
	var cD, e3, cE, e4, e5, i, cF, cG, cH, e6, e7, cI, w, cJ, a1, cK int32
	var cL, cM, e8, e9, cN, cO, x, W, cP, cQ, cR, cS, cT, cU, fa, a2 int32
	var fb, X, cV, cW, fc, fd, fe, cX, s, ff, fg, a3, a4, cY, cZ, c0 int32
	var c1, O, c2, y, c3, fh, z, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, de, a5, a6, a7, a8, a9, ba, bb, df, dg, as, at, au, dh, bc int32
	var bd, be, bf, bg, di, dj, bh, Y, Z, aa, bi, A, B, C, D, E int32
	var F, G, dk, dl, ab, ac, ad, ae, af, ag, av, aw, ax, ay, az, aA int32
	var dm, dn, t, P, Q, ah, R, do, dp, dq, bj, ai, aj, ak, al, dr int32
	var ds, H, aB, I, dt, du, dv, dw, aC, aD, dx, aE, am, dy, dz, aF int32
	var dA, dB, aG, dC, dD, an, aH, fi, fj, fk, aI, dE, dF, aJ, dG, dH int32
	var dI, ao int32
	var fl int64
	_, _ = dP, fk
	dJ = m.G0
	b = dJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bk = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dK
	fl = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fl
	if l3 == 0 {
		goto A
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto f
	}
	if ap == 0 {
		goto A
	}
	bl = l1 + l2<<2
	switch l2 {
	case 0:
		goto af
	case 1:
		goto B
	case 2:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 42639
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 21920
	dN = m.G12
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, aq+104287, b)
	a = m.M
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aJ == 0 {
		goto n
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dG {
		goto n
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dH
	if dH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
n:
	dI = m.G1
	Fn5898(m, dI+42606, 213, dI+1745)
	a = m.M
	ao = 0
h:
	m.G0 = b + 80
	return ao
f:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aI == 0 {
		goto g
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dE {
		goto g
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dF
	if dF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 42639
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 21920
	fi = m.G12
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, aH+104287, b+32)
	a = m.M
	goto f
ai:
	an = J + 2
	goto b
aj:
	an = J + 3
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bv + 1
ak:
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+87)))
	if dY&16 != 0 {
		goto al
	}
	c = l
o:
	d6 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[112])))
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bO == 0 {
		goto am
	}
	d8 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, e, bN)
	a = m.M
	g = d8
an:
	if g != 0 {
		goto ao
	}
	aC = 216
	aD = c
p:
	dx = m.G1
	Fn5898(m, dx+42606, aC, dx+1745)
	a = m.M
	aE = aD
	am = 0
ap:
	dy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dy {
		goto C
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dz
	if dz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
C:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aF == 0 {
		goto q
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dA {
		goto q
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dB
	if dB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
q:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aG == 0 {
		ao = am
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dC {
		ao = am
		goto h
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dD
	if dD != 0 {
		ao = am
		goto h
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ao = am
	goto h
D:
	bq = (2 - l2) & 3
	if bq == 0 {
		aS = l2
		goto aq
	}
	aQ = l2
	aR = b + 56 + l2<<2
	br = bq
ar:
	dS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if dS == 0 {
		an = aQ
		goto b
	}
	bs = aQ + 1
	bt = br + -1
	if bt != 0 {
		aQ = bs
		aR = aR + 4
		br = bt
		goto ar
	}
	aS = bs
aq:
	if uint32(l2+1) < 3 {
		goto i
	}
	J = aS
	K = b + 56 + aS<<2
as:
	dT = *(*int32)(unsafe.Add(a, uint32(K)))
	if dT == 0 {
		an = J
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if dU != 0 {
		goto at
	}
	an = J + 1
	goto b
af:
	aP = 0
	dQ = m.G1
	dR = Fn6017(m, l3, bl, b+64, aP, b+56, l2, ap, dQ+42639, aP)
	a = m.M
	if dR < aP {
		goto f
	}
	goto D
A:
	if l2 != 2 {
		goto ah
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bo {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bo + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bp {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bp + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	goto i
B:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bn {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bn + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = 0
	dL = m.G1
	dM = Fn6017(m, l3, bl, b+64, aM, b+56, l2, ap, dL+42639, aM)
	a = m.M
	if dM < aM {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto D
ag:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bm {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bm + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	goto B
at:
	dV = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if dV == 0 {
		goto ai
	}
	dW = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if dW == 0 {
		goto aj
	}
	bu = J + 4
	if bu != 2 {
		J = bu
		K = K + 16
		goto as
	}
	goto i
r:
	aC = 215
	aD = l
	goto p
al:
	bw = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[113])))
	aT = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[114])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aT, d0)
	a = m.M
	if S == 0 {
		goto ay
	}
	bx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bx {
		n = S
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bx + 1
	n = S
E:
	d4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d5 = m.G21
	if d4 == d5 {
		goto az
	}
	T = n
	bE = b + 68
	L = 0
	bF = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	bG = 0
	ar = Fn5893(m, T, bE, bF, bG)
	a = m.M
	if L == bG {
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto s
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bJ {
		goto F
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bK
	if bK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	if ar == 0 {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		c = ar
		goto o
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		c = ar
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = ar
	goto o
ay:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aB
	}
	d1 = m.G16
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, by, d2)
	a = m.M
	if d3 == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bz = Fn5901(m, aT)
	a = m.M
	if bz == 0 {
		goto r
	}
	n = bz
	goto E
az:
	aU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bA {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bA + 1
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bB {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bB + 1
aD:
	bC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	T = aU
	bE = b + 64
	L = aV
	bF = 2
	goto aA
am:
	d9 = m.Env.PyObject_GetAttr(m, e, bN)
	a = m.M
	g = d9
	goto an
ao:
	ea = m.G9
	if g == ea {
		goto H
	}
	eb = m.G10
	if g == eb {
		goto H
	}
	ec = m.G5
	if g != ec {
		goto aE
	}
H:
	ed = m.G9
	bR = base.B2i32(g == ed)
aF:
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bS {
		goto I
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bT
	if bT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if bR == 0 {
		goto aG
	}
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto aH
	}
	aC = 218
	aD = c
	goto p
j:
	if I == 0 {
		goto t
	}
	dt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dt {
		goto t
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = du
	if du != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	if H == 0 {
		goto u
	}
	dv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dv {
		goto u
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dw
	if dw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	aE = c
	am = aB
	goto ap
v:
	dr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dr {
		H = aj
		aB = ak
		I = al
		goto j
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ds
	if ds != 0 {
		H = aj
		aB = ak
		I = al
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	H = aj
	aB = ak
	I = al
	goto j
c:
	if t == 0 {
		goto w
	}
	do = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < do {
		goto w
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dp
	if dp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	dq = m.G1
	Fn5898(m, dq+42606, ah, dq+1745)
	a = m.M
	bj = 0
	if P == bj {
		H = Q
		aB = bj
		I = R
		goto j
	}
	ai = P
	aj = Q
	ak = bj
	al = R
	goto v
J:
	dm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dm {
		t = av
		P = aw
		Q = ax
		ah = ay
		R = aA
		goto c
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dn
	if dn != 0 {
		t = av
		P = aw
		Q = ax
		ah = ay
		R = aA
		goto c
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	t = av
	P = aw
	Q = ax
	ah = ay
	R = aA
	goto c
k:
	if af == 0 {
		t = ab
		P = ac
		Q = ad
		ah = ae
		R = ag
		goto c
	}
	av = ab
	aw = ac
	ax = ad
	ay = ae
	az = af
	aA = ag
	goto J
d:
	dk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dk {
		ab = A
		ac = C
		ad = D
		ae = E
		af = F
		ag = G
		goto k
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dl
	if dl != 0 {
		ab = A
		ac = C
		ad = D
		ae = E
		af = F
		ag = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ab = A
	ac = C
	ad = D
	ae = E
	af = F
	ag = G
	goto k
e:
	bi = 0
	A = Y
	B = h
	C = Z
	D = bi
	E = aa
	F = bi
	G = bi
	goto d
K:
	bh = 0
	A = o
	B = h
	C = dj
	D = bh
	E = 219
	F = bh
	G = bh
	goto d
x:
	di = 0
	A = di
	B = bc
	C = bd
	D = be
	E = bf
	F = di
	G = bg
	goto d
l:
	dh = m.G1
	Fn5898(m, dh+42606, au, dh+1745)
	a = m.M
	ai = k
	aj = as
	ak = 0
	al = at
	goto v
L:
	as = df
	at = f
	au = dg
	goto l
M:
	df = W
	dg = 226
	goto L
aI:
	ai = k
	aj = W
	ak = c5
	al = f
	goto v
N:
	bb = 0
	if a5 == bb {
		ab = bb
		ac = a6
		ad = a7
		ae = a8
		af = a9
		ag = ba
		goto k
	}
	A = bb
	B = a5
	C = a6
	D = a7
	E = a8
	F = a9
	G = ba
	goto d
aE:
	bP = 0
	bQ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bP <= bQ {
		bR = bQ
		goto aF
	}
	aW = 0
	a5 = g
	a6 = aW
	a7 = aW
	a8 = 216
	a9 = bP
	ba = aW
	goto N
m:
	eQ = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[115])))
	eR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if cu == 0 {
		goto aJ
	}
	eS = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, e, ct)
	a = m.M
	d = eS
aK:
	cv = 224
	if d != 0 {
		goto aL
	}
	cw = 0
	as = cw
	at = cw
	au = cv
	goto l
aG:
	eM = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[116])))
	eN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if cs == 0 {
		goto aM
	}
	eO = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, c, cr)
	a = m.M
	aY = eO
aN:
	if aY != 0 {
		k = aY
		goto m
	}
	aC = 222
	aD = c
	goto p
aH:
	U = 218
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto aO
	}
	b8 = 0
	b9 = U
aP:
	ca = 0
	bc = h
	bd = b8
	be = ca
	bf = b9
	bg = ca
	goto x
aQ:
	p = Fn6022(m, h, u)
	a = m.M
	if p == 0 {
		Y = u
		Z = b7
		aa = b6
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cb {
		goto O
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cc
	if cc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	cd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cd {
		goto P
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ce
	if ce != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	eE = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[117])))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if cg == 0 {
		goto aR
	}
	eG = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, c, cf)
	a = m.M
	q = eG
aS:
	if q != 0 {
		goto aT
	}
	cl = 0
aU:
	cm = 0
	av = cl
	aw = cm
	ax = 0
	ay = 220
	az = p
	aA = cm
	goto J
aO:
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[118])))
	bU = 0
	eg = m.G9
	eh = m.Env.PyDict_SetItem(m, j, eg, ef)
	a = m.M
	if eh < bU {
		Y = j
		Z = bU
		aa = U
		goto e
	}
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[119])))
	bV = 0
	ek = m.G10
	el = m.Env.PyDict_SetItem(m, j, ek, ej)
	a = m.M
	if el < bV {
		Y = j
		Z = bV
		aa = U
		goto e
	}
	bW = 0
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[119])))
	eo = m.Env.PyDict_SetItem(m, h, en, j)
	a = m.M
	if eo < bW {
		Y = j
		Z = bW
		aa = U
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		aX = 0
		bc = h
		bd = aX
		be = aX
		bf = 219
		bg = aX
		goto x
	}
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[120])))
	bZ = 0
	er = m.G9
	es = m.Env.PyDict_SetItem(m, o, er, eq)
	a = m.M
	if es < bZ {
		dj = bZ
		goto K
	}
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[121])))
	b0 = 0
	ev = m.G10
	ew = m.Env.PyDict_SetItem(m, o, ev, eu)
	a = m.M
	if ew < b0 {
		dj = b0
		goto K
	}
	b1 = 0
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[122])))
	ez = m.Env.PyDict_SetItem(m, h, ey, o)
	a = m.M
	if ez < b1 {
		Y = o
		Z = b1
		aa = U
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b2 {
		goto R
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b3
	if b3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	eA = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[112])))
	eB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if b5 == 0 {
		goto aV
	}
	eC = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, e, b4)
	a = m.M
	u = eC
aW:
	b6 = 220
	b7 = 0
	if u != 0 {
		goto aQ
	}
	b8 = b7
	b9 = b6
	goto aP
aV:
	eD = m.Env.PyObject_GetAttr(m, e, b4)
	a = m.M
	u = eD
	goto aW
aR:
	eH = m.Env.PyObject_GetAttr(m, c, cf)
	a = m.M
	q = eH
	goto aS
aX:
	cn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cn {
		goto S
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = co
	if co != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	cp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cp {
		k = N
		goto m
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cq
	if cq != 0 {
		k = N
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = N
	goto m
aT:
	ch = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+52))
	cj = *(*int32)(unsafe.Add(a, uint32(ch)+56))
	if cj == 0 {
		goto T
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if ck == 0 {
		goto T
	}
	eI = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, p, q)
	a = m.M
	N = eI
U:
	if N != 0 {
		goto aX
	}
	cl = q
	goto aU
T:
	if ci == 0 {
		goto aY
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	if eJ != 0 {
		eK = Fn5906(m, p, q)
		a = m.M
		N = eK
		goto U
	}
aY:
	eL = Fn5907(m, p, q)
	a = m.M
	N = eL
	goto U
aM:
	eP = m.Env.PyObject_GetAttr(m, c, cr)
	a = m.M
	aY = eP
	goto aN
aJ:
	eT = m.Env.PyObject_GetAttr(m, e, ct)
	a = m.M
	d = eT
	goto aK
aL:
	eU = m.G9
	if d == eU {
		goto V
	}
	eV = m.G10
	if d == eV {
		goto V
	}
	eW = m.G5
	if d != eW {
		goto aZ
	}
V:
	eX = m.G9
	cz = base.B2i32(d == eX)
a0:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if cz != 0 {
		goto a1
	}
	if 1073741823 < v {
		goto W
	}
	cA = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cA
	if cA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	eY = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[123])))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if cC == 0 {
		goto a2
	}
	e0 = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, c, cB)
	a = m.M
	r = e0
a3:
	aZ = 0
	if r == aZ {
		as = aZ
		at = aZ
		au = cv
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		f = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V + 1
	if V == 1073741823 {
		f = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V == 0 {
		a0 = r
		goto X
	}
	f = r
a:
	e2 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[124])))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cE == 0 {
		goto a4
	}
	e4 = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, c, cD)
	a = m.M
	i = e4
a5:
	cF = 225
	if i != 0 {
		goto a6
	}
	as = 0
	at = f
	au = cF
	goto l
aZ:
	cx = 0
	cy = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cx <= cy {
		cz = cy
		goto a0
	}
	t = d
	P = k
	Q = cx
	ah = 224
	R = 0
	goto c
X:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	f = a0
	goto a
a1:
	if 1073741823 < v {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	if v == 1073741823 {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		f = d
		goto a
	}
	a0 = d
	goto X
a2:
	e1 = m.Env.PyObject_GetAttr(m, c, cB)
	a = m.M
	r = e1
	goto a3
a4:
	e5 = m.Env.PyObject_GetAttr(m, c, cD)
	a = m.M
	i = e5
	goto a5
a6:
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cG {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cG + 1
a7:
	cH = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cI = 0
	w = m.Env.PyObject_VectorcallMethod(m, e7, b+64, int32(-2147483646), cI)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cJ {
		goto y
	}
	a1 = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		cL = a1
		goto a8
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		goto y
	}
	cL = cK
a8:
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cM
	if cM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if w == 0 {
		df = cI
		dg = cF
		goto L
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e9 = m.G27
	if e8 != e9 {
		goto a9
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cN {
		x = e
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cN + 1
	x = e
Y:
	W = m.Env.PyNumber_Add(m, w, x)
	a = m.M
	if W != 0 {
		goto ba
	}
	cP = 0
	A = cP
	B = w
	C = k
	D = cP
	E = 225
	F = x
	G = f
	goto d
a9:
	cO = m.Env.PyObject_Str(m, e)
	a = m.M
	if cO != 0 {
		x = cO
		goto Y
	}
	bc = w
	bd = k
	be = 0
	bf = 225
	bg = f
	goto x
ba:
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cQ {
		goto Z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cR
	if cR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Z:
	cS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cS {
		goto aa
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cT
	if cT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	cU = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[113])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[114])))
	fb = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fa, a2, fb)
	a = m.M
	if X == 0 {
		goto bb
	}
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cV {
		s = X
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cV + 1
	s = X
ab:
	ff = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fg = m.G21
	if ff == fg {
		goto bc
	}
	O = s
	c2 = b + 64 | 4
	y = 0
	c3 = -2147483648
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	fh = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[127])))
	if z == 0 {
		dd = O
		de = y
		goto be
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c4 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = c4 + 1
bf:
	c5 = m.Env.PyObject_Vectorcall(m, O, c2, c3, z)
	a = m.M
	if y == 0 {
		goto z
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c6 {
		goto z
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c7
	if c7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	c8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c8 {
		goto ac
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c9
	if c9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ac:
	da = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < da {
		goto ad
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = db
	if db != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ad:
	if c5 != 0 {
		goto aI
	}
	dc = 0
	dd = dc
	de = dc
be:
	a5 = dd
	a6 = k
	a7 = W
	a8 = 226
	a9 = de
	ba = f
	goto N
bb:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bg
	}
	fc = m.G16
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, cW, fd)
	a = m.M
	if fe == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cX = Fn5901(m, a2)
	a = m.M
	if cX == 0 {
		goto M
	}
	s = cX
	goto ab
bc:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cY {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cY + 1
bh:
	cZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cZ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cZ + 1
bi:
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c0 {
		goto ae
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c1
	if c1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	O = a3
	c2 = b + 64
	y = a4
	c3 = 1
	goto bd
}
func Fn6385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, dd, b, de, as, at, aN, df, dg, u, ag, dh, di, dj, ah, aO int32
	var c, dk, aP, dl, aQ, dm, ai, dn, do, dp, aR, aS, dq, e, aT, dr int32
	var ds, D, au, aU, aV, aW, dt, du, dv, dw, dx, dy, dz, dA, aX, aY int32
	var dB, E, aZ, s, a0, a1, dC, a2, dD, a3, dE, dF, a4, av, a5, a6 int32
	var dG, a7, dH, a8, dI, dJ, t, dK, a9, dL, ba, dM, dN, v, bb, bc int32
	var bd, be, bf, bg, L, dO, dP, i, dQ, bh, dR, bi, dS, dT, f, bj int32
	var aw, dU, bk, bl, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, aj int32
	var d6, ak, ax, bm, o, bn, d7, d8, d9, bo, N, bp, bq, ea, eb, ay int32
	var az, br, bs, bt, bu, bv, O, aA, bw, P, bx, by, bz, bA, aB, bB int32
	var bC, bD, ec, aC, ed, Q, bE, bF, ee, ef, eg, bG, j, eh, bH, ei int32
	var bI, ej, ek, k, bJ, bK, bL, el, em, bM, R, bN, aD, bO, bP, bQ int32
	var en, eo, aE, aF, bR, bS, bT, bU, S, F, bV, bW, h, bX, bY, bZ int32
	var b0, b1, b2, b3, ep, aG, eq, T, b4, b5, er, es, et, b6, l, eu int32
	var b7, ev, b8, ew, ex, n, b9, ca, cb, ey, ez, cc, U, cd, aH, ce int32
	var cf, cg, eA, eB, aI, aJ, ch, ci, cj, ck, G, V, cl, cm, p, cn int32
	var co, cp, cq, cr, cs, eC, ct, eD, cu, eE, eF, d, aK, g, cv, cw int32
	var eG, eH, cx, al, cy, eI, eJ, eK, eL, cz, am, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, q, cM, an, ao, cN, cO, cP, W, X int32
	var Y, cQ, cR, w, ap, cS, cT, cU, cV, cW, cX, cY, H, Z, aa, ab int32
	var ac, cZ, c0, x, y, z, A, c1, c2, ad, ae, aq, c3, aL, I, J int32
	var K, c4, c5, B, C, c6, c7, r, ar, c8, c9, da, af int32
	var eM, eN, eO, db, dc int64
	var eP float64
	_, _ = dj, dp
	aM = 0
	dd = m.G0
	b = dd - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	de = m.G1
	eM = *(*int64)(unsafe.Add(a, uint32(de)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eM
	if l3 == aM {
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto b
	}
	if as == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 65812
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 104833
	dn = m.G12
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, ai+104287, b)
	a = m.M
b:
	da = m.G1
	Fn6260(m, da+65719, 109, da+1307)
	a = m.M
	af = 0
g:
	m.G0 = b + 80
	return af
y:
	if e != 0 {
		goto ac
	}
	q = 110
a:
	cM = m.G1
	Fn6260(m, cM+65719, q, cM+1307)
	a = m.M
	r = 0
c:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ar == 0 {
		af = r
		goto g
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c8 {
		af = r
		goto g
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c9
	if c9 != 0 {
		af = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	af = r
	goto g
ad:
	dq = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	e = dq
	goto y
ae:
	if u == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
m:
	dk = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[129])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if aQ == 0 {
		goto ad
	}
	dm = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	e = dm
	goto y
w:
	if l2 != 1 {
		goto ab
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aO {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aO + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	c = ah
	goto m
x:
	df = m.G1
	dg = Fn6365(m, l3, l1+l2<<2, b+64, b+52, l2, as, df+65812)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dg < 0 {
		goto ae
	}
	if l2 != 0 {
		c = u
		goto m
	}
	if u != 0 {
		c = u
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 65812
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 104833
	dh = m.G12
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, ag+104287, b+32)
	a = m.M
	goto b
aa:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aN {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aN + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	goto x
h:
	if C == 0 {
		r = B
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c6 {
		r = B
		goto c
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c7
	if c7 != 0 {
		r = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	r = B
	goto c
i:
	c4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c4 {
		B = I
		C = J
		goto h
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c5
	if c5 != 0 {
		B = I
		C = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	B = I
	C = J
	goto h
j:
	c3 = m.G1
	Fn6260(m, c3+65719, aq, c3+1307)
	a = m.M
	aL = 0
	if ae == aL {
		B = aL
		C = ad
		goto h
	}
	I = aL
	J = ad
	K = ae
	goto i
d:
	c1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c1 {
		ad = y
		ae = z
		aq = A
		goto j
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c2
	if c2 != 0 {
		ad = y
		ae = z
		aq = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ad = y
	ae = z
	aq = A
	goto j
k:
	cZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cZ {
		goto z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c0
	if c0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	if Z == 0 {
		ad = aa
		ae = ab
		aq = ac
		goto j
	}
	x = Z
	y = aa
	z = ab
	A = ac
	goto d
A:
	H = cV
	Z = cW
	aa = cX
	ab = 0
	ac = cY
	goto k
l:
	if w == 0 {
		goto n
	}
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cS {
		goto n
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cT
	if cT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	cU = m.G1
	Fn6260(m, cU+65719, ap, cU+1307)
	a = m.M
	r = 0
	goto c
o:
	cQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cQ {
		w = X
		ap = Y
		goto l
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cR
	if cR != 0 {
		w = X
		ap = Y
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	w = X
	ap = Y
	goto l
p:
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cN {
		goto B
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cO
	if cO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	cP = 112
	if an == 0 {
		w = ao
		ap = cP
		goto l
	}
	W = an
	X = ao
	Y = cP
	goto o
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dr = m.G28
	ds = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[130])))
	if aT != dr {
		goto ah
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if au&1 == 0 {
		goto ai
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		s = D
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aU + 1
	s = D
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto D
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	dC = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[129])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(dD)+76))
	if a3 == 0 {
		goto aj
	}
	dE = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, c, a2, s)
	a = m.M
	a4 = dE
ak:
	av = 0
	if av <= a4 {
		goto al
	}
	x = s
	y = av
	z = 0
	A = 110
	goto d
e:
	if E != 0 {
		s = E
		goto C
	}
	aZ = 0
	cV = e
	cW = aZ
	cX = aZ
	cY = 110
	goto A
am:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aV != 0 {
		goto an
	}
	aY = aX
ao:
	dB = m.Env.PyLong_FromLong(m, aY+1)
	a = m.M
	E = dB
	goto e
ah:
	dy = m.G29
	if aT != dy {
		goto ap
	}
	eP = *(*float64)(unsafe.Add(a, uint32(e)+8))
	dz = m.Env.PyFloat_FromDouble(m, base.F64_add(eP, float64(1)))
	a = m.M
	E = dz
	goto e
ai:
	aV = au & 2
	aW = int32(uint32(au) >> 3)
	if aW == 1 {
		goto am
	}
	if aW != 2 {
		goto aq
	}
	eN = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	eO = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	db = eN<<30 | eO
	if aV != 0 {
		goto ar
	}
	dc = db
as:
	dt = m.Env.PyLong_FromLongLong(m, dc+1)
	a = m.M
	E = dt
	goto e
aq:
	du = m.G28
	dv = *(*int32)(unsafe.Add(a, uint32(du)+48))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	E = dx
	goto e
ar:
	dc = 0 - db
	goto as
ap:
	dA = m.Env.PyNumber_InPlaceAdd(m, e, D)
	a = m.M
	E = dA
	goto e
an:
	aY = 0 - aX
	goto ao
aj:
	dF = m.Env.PyObject_SetAttr(m, c, a2, s)
	a = m.M
	a4 = dF
	goto ak
al:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	dG = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[129])))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if a8 == 0 {
		goto at
	}
	dI = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, a7)
	a = m.M
	t = dI
au:
	if t != 0 {
		goto av
	}
	q = 111
	goto a
at:
	dJ = m.Env.PyObject_GetAttr(m, c, a7)
	a = m.M
	t = dJ
	goto au
av:
	dK = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[131])))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if ba == 0 {
		goto aw
	}
	dM = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	v = dM
ax:
	if v != 0 {
		goto ay
	}
	x = t
	y = av
	z = 0
	A = 111
	goto d
aw:
	dN = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	v = dN
	goto ax
ay:
	bb = 0
	bc = Fn6376(m, t, v)
	a = m.M
	if !(bb <= bc) {
		cV = v
		cW = t
		cX = bb
		cY = 111
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	if bc == 0 {
		goto az
	}
	L = 112
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[137])))
	i = Fn6256(m, dP)
	a = m.M
	if i == 0 {
		q = L
		goto a
	}
	dQ = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[131])))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if bi == 0 {
		goto aA
	}
	dS = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, c, bh)
	a = m.M
	f = dS
aB:
	bj = 0
	if f != 0 {
		goto aC
	}
	an = 0
	ao = bj
	goto p
az:
	bD = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[132])))
	aC = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[133])))
	ed = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aC, ed)
	a = m.M
	if Q == 0 {
		goto aD
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bE {
		j = Q
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bE + 1
	j = Q
H:
	eh = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[134])))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bI == 0 {
		goto aE
	}
	ej = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, bH)
	a = m.M
	k = ej
aF:
	bJ = 113
	if k != 0 {
		goto aG
	}
	W = j
	X = 0
	Y = bJ
	goto o
aA:
	dT = m.Env.PyObject_GetAttr(m, c, bh)
	a = m.M
	f = dT
	goto aB
aC:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dU = m.G27
	if aw != dU {
		goto aH
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if bk <= 1073741823 {
		goto aI
	}
	o = f
q:
	bn = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	N = Fn6378(m, b+64, d9+46, bo<<25>>31+int32(uint32(bo)>>2)&7)
	a = m.M
	if N != 0 {
		goto aJ
	}
	an = 0
	ao = o
	goto p
I:
	if 1073741823 < ax {
		o = ak
		goto q
	}
	bm = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		o = ak
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = ak
	goto q
aH:
	dV = m.G28
	if aw != dV {
		goto aK
	}
	dW = m.G28
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+44))
	dY = m.T0[dX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aj = dY
J:
	if aj == 0 {
		an = f
		ao = bj
		goto p
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = aj
	ax = d6
	goto I
aI:
	bl = bk + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	ak = f
	ax = bl
	goto I
aK:
	dZ = m.G29
	if aw == dZ {
		d0 = m.G29
		d1 = *(*int32)(unsafe.Add(a, uint32(d0)+44))
		d2 = m.T0[d1].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aj = d2
		goto J
	}
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[140])))
	d5 = m.Env.PyObject_Format(m, f, d4)
	a = m.M
	aj = d5
	goto J
aJ:
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	ea = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eb = m.G21
	if ea == eb {
		goto aL
	}
	bv = b + 60
	O = i
	aA = 0
	bw = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	P = Fn6267(m, O, bv, bw)
	a = m.M
	Fn6246(m, aA)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bx {
		goto L
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	if by != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	if P == 0 {
		q = L
		goto a
	}
	aB = 0
	Fn6301(m, P, aB, aB, aB)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		q = L
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		q = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	q = L
	goto a
aL:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	br = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < br {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = br + 1
aN:
	bs = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bs {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bs + 1
aO:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto N
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	bv = b + 56
	O = ay
	aA = az
	bw = 2
	goto aM
aD:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto O
	}
	ee = m.G16
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, bF, ef)
	a = m.M
	if eg != 0 {
		goto aP
	}
	q = 113
	goto a
O:
	bG = Fn6271(m, aC)
	a = m.M
	if bG != 0 {
		j = bG
		goto H
	}
	q = 113
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aE:
	ek = m.Env.PyObject_GetAttr(m, c, bH)
	a = m.M
	k = ek
	goto aF
aG:
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bK + 1
aQ:
	bL = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = el
	em = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	bM = 0
	R = m.Env.PyObject_VectorcallMethod(m, em, b+64, int32(-2147483646), bM)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto r
	}
	aD = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		bP = aD
		goto aR
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO
aR:
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if R == 0 {
		W = j
		X = bM
		Y = bJ
		goto o
	}
	en = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eo = m.G21
	if en == eo {
		goto aS
	}
	S = j
	F = 0
	bV = b + 68
	bW = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	h = Fn6267(m, S, bV, bW)
	a = m.M
	if F == 0 {
		goto s
	}
	bX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bX {
		goto s
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bY
	if bY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bZ {
		goto P
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b0
	if b0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	b1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	if h != 0 {
		goto aU
	}
	q = 113
	goto a
aS:
	aE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bR {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bR + 1
aV:
	bS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bS {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bS + 1
aW:
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bT {
		goto R
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	S = aE
	F = aF
	bV = b + 64
	bW = 2
	goto aT
aU:
	b3 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[132])))
	aG = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[133])))
	eq = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ep, aG, eq)
	a = m.M
	if T == 0 {
		goto aX
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b4 {
		l = T
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b4 + 1
	l = T
S:
	eu = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[141])))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if b8 == 0 {
		goto aY
	}
	ew = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, c, b7)
	a = m.M
	n = ew
aZ:
	b9 = 114
	if n != 0 {
		goto a0
	}
	x = l
	y = 0
	z = h
	A = b9
	goto d
T:
	cL = m.G1
	Fn6260(m, cL+65719, cJ, cL+1307)
	a = m.M
	I = 0
	J = cK
	K = h
	goto i
t:
	cJ = 114
	cK = 0
	goto T
aX:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto a1
	}
	er = m.G16
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_GivenExceptionMatches(m, b5, es)
	a = m.M
	if et == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	b6 = Fn6271(m, aG)
	a = m.M
	if b6 == 0 {
		goto t
	}
	l = b6
	goto S
aY:
	ex = m.Env.PyObject_GetAttr(m, c, b7)
	a = m.M
	n = ex
	goto aZ
a0:
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ca {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ca + 1
a2:
	cb = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	cc = 0
	U = m.Env.PyObject_VectorcallMethod(m, ez, b+64, int32(-2147483646), cc)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cd {
		goto u
	}
	aH = cd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		cf = aH
		goto a3
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto u
	}
	cf = ce
a3:
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if U == 0 {
		x = l
		y = cc
		z = h
		A = b9
		goto d
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eB = m.G21
	if eA == eB {
		goto a4
	}
	G = 0
	V = l
	cl = b + 68
	cm = -2147483647
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	p = Fn6267(m, V, cl, cm)
	a = m.M
	if G == 0 {
		goto v
	}
	cn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cn {
		goto v
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = co
	if co != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	cp = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cp {
		goto U
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cq
	if cq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
U:
	cr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cr {
		goto V
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cs
	if cs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
V:
	if p == 0 {
		goto t
	}
	eC = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[142])))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if cu == 0 {
		goto a6
	}
	eE = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	d = eE
a7:
	if d != 0 {
		goto a8
	}
	cJ = 115
	cK = p
	goto T
a4:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ch {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ch + 1
a9:
	ci = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ci {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ci + 1
ba:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto W
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	G = aJ
	V = aI
	cl = b + 64
	cm = 2
	goto a5
a6:
	eF = m.Env.PyObject_GetAttr(m, c, ct)
	a = m.M
	d = eF
	goto a7
a8:
	aK = 115
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		H = d
		Z = 0
		aa = p
		ab = h
		ac = aK
		goto k
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cv {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cv + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cw {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cw + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	eG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eH = m.G32
	if eG != eH {
		goto bd
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cx <= al {
		goto X
	}
	if al <= cx>>1 {
		goto X
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cy {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cy + 1
be:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al + 1
	eI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(eI+al<<2))) = g
f:
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cC {
		goto Y
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cD
	if cD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto Z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	cG = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < cH {
		I = cG
		J = p
		K = h
		goto i
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = cH + 1
	I = cI
	J = p
	K = h
	goto i
bd:
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	cz = 0
	am = m.Env.PyObject_VectorcallMethod(m, eL, b+64, int32(-2147483646), cz)
	a = m.M
	if am == cz {
		H = d
		Z = g
		aa = p
		ab = h
		ac = aK
		goto k
	}
	cA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cA {
		goto f
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cB
	if cB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto f
X:
	eJ = m.Env.PyList_Append(m, d, g)
	a = m.M
	if eJ < 0 {
		H = d
		Z = g
		aa = p
		ab = h
		ac = aK
		goto k
	}
	goto f
	goto f
}
func Fn10238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dp, b, a2, dq, aE, aF, a3, aG, a4, aH, dr, ds, a5, dt, ad, a6 int32
	var aI, du, ae, dv, dw, dx, af, a7, a8, ag, a9, aJ, aK, ba, dy, ah int32
	var bb, n, y, bc, bd, ai, dz, dA, s, be, bf, dB, bg, P, dC, bh int32
	var bi, bj, dD, dE, dF, aj, bk, bl, bm, dG, dH, dI, dJ, bn, bo, bp int32
	var bq, br, bs, bt, dK, bu, dL, dM, X, bv, dN, bw, bx, dO, by, bz int32
	var Y, dP, bA, dQ, bB, dR, dS, Q, dT, dU, dV, dW, bC, aL, o, f int32
	var c, e, z, A, dX, dY, dZ, bD, bE, bF, d0, bG, d1, bH, d, bI int32
	var bJ, G, d2, aM, H, d3, bK, aN, bL, aO, bM, d4, I, t, q, bN int32
	var bO, d5, d6, R, bP, bQ, ak, d7, al, bR, bS, bT, d8, d9, bU, aP int32
	var ea, bV, bW, eb, ec, ed, ee, ef, eg, eh, ei, ej, Z, ek, bX, J int32
	var B, el, bY, em, en, eo, ep, eq, aQ, er, bZ, aR, b0, es, b1, aS int32
	var b2, et, eu, aT, ev, am, b3, an, b4, b5, b6, ao, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ew, x, ex, C, D, ci, ap, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, aU, p, K int32
	var ey, aV, L, ez, cy, aW, cz, aX, cA, eA, N, u, r, cB, eB, eC int32
	var S, cC, cD, v, eD, w, cE, cF, cG, cH, cI, cJ, cK, cL, aa, eE int32
	var O, E, eF, cM, eG, eH, eI, eJ, eK, aY, cN, aZ, cO, eL, cP, a0 int32
	var cQ, eM, eN, a1, eO, aq, cR, ar, cS, cT, cU, as, cV, cW, cX, cY int32
	var cZ, c0, c1, at, c2, c3, c4, c5, c6, c7, eP, c8, c9, eQ, da, db int32
	var au, av, aw, ax, ay, az, aA, aB, dc, g, h, i, j, k, l, eR int32
	var T, U, F, V, W, dd, de, df, dg, dh, di, aC, dj, dk, aD, dl int32
	var dm, ab, ac int32
	var eS, eT, eU, dn, do int64
	var eV float64
	_, _, _ = dx, dC, dF
	dp = m.G0
	b = dp - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	a2 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dq
	eS = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eS
	if l3 == 0 {
		goto K
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE < 0 {
		goto m
	}
	if aE == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 3069
	dC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto af
	}
	bh = P + 5130
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	if l2 < 1 {
		goto ah
	}
	bi = 2
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	if l2 < 1 {
		goto aj
	}
	bj = P + 21920
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj
	dD = m.G12
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, P+104287, b)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
n:
	bm = m.G1
	Fn10080(m, bm+3049, 403, bm+2360)
	a = m.M
	ab = 0
	ac = b
g:
	m.G0 = ac + 80
	return ab
o:
	if W == 0 {
		goto p
	}
	dd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dd {
		goto p
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = de
	if de != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	if T == 0 {
		goto q
	}
	df = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < df {
		goto q
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dg
	if dg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	if V == 0 {
		goto r
	}
	dh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dh {
		goto r
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = di
	if di != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
r:
	aC = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if aC == 0 {
		goto s
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dj {
		goto s
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dk
	if dk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
s:
	aD = *(*int32)(unsafe.Add(a, uint32(F)+76))
	if aD == 0 {
		ab = U
		ac = F
		goto g
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dl {
		ab = U
		ac = F
		goto g
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dm
	if dm != 0 {
		ab = U
		ac = F
		goto g
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ab = U
	ac = F
	goto g
a:
	eR = m.G1
	Fn10080(m, eR+3049, k, l)
	a = m.M
	T = g
	U = 0
	F = h
	V = i
	W = j
	goto o
al:
	dG = m.G9
	if s == dG {
		goto N
	}
	dH = m.G10
	if s == dH {
		goto N
	}
	dI = m.G5
	if s != dI {
		goto am
	}
N:
	dJ = m.G9
	bp = base.B2i32(s == dJ)
an:
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto O
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	if bp != 0 {
		goto ao
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bs
	bt = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dK
	bu = 414
	dL = m.G6
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	X = Fn10092(m, dM, b+60, -2147483647)
	a = m.M
	if X != 0 {
		goto ap
	}
	g = 0
	h = b
	i = n
	j = bs
	k = bu
	l = bt + 2360
	goto a
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bc + 1
aq:
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bd + 1
ar:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	s = m.Env.PyObject_VectorcallMethod(m, dA, b+56, int32(-2147483647), ai)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < be {
		goto P
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bf
	if bf != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	dB = m.G1
	bg = 413
	if s != 0 {
		goto al
	}
	g = ai
	h = b
	i = n
	j = 0
	k = bg
	l = dB + 2360
	goto a
K:
	switch l2 + -1 {
	case 0:
		aJ = 0
		goto Q
	case 1:
		goto as
	default:
		goto ae
	}
m:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a7 {
		goto f
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = a8
	if a8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto f
L:
	aH = 0
	dr = m.G1
	ds = Fn10172(m, l3, l1+l2<<2, b+56, aH, b+72, l2, aE, dr+3069, aH)
	a = m.M
	if ds < aH {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a5 != 0 {
		aI = a5
		goto at
	}
	dt = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[148])))
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a6 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a6 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	aI = ad
at:
	if l2 != 0 {
		n = aI
		goto h
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if du != 0 {
		n = aI
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 3069
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 104833
	dv = m.G12
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, ae+104287, b+32)
	a = m.M
	goto m
M:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < a4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = a4 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	goto L
ad:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a3 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	goto M
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ba {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ba + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	if aJ != 0 {
		n = aJ
		goto h
	}
	dy = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[148])))
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bb {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bb + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	n = ah
	goto h
as:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a9 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a9 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	aJ = ag
	goto Q
af:
	bh = P + 5883
	goto ag
ah:
	bi = 1
	goto ai
aj:
	bj = P + 104833
	goto ak
R:
	g = o
	h = f
	i = c
	j = e
	k = 416
	l = dc
	goto a
i:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	g = av
	h = aw
	i = ax
	j = az
	k = aA
	l = aB
	goto a
aA:
	eP = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if c8 <= 1073741823 {
		goto aB
	}
	g = 0
	h = b
	i = n
	j = bn
	k = bg
	l = eP + 2360
	goto a
am:
	bn = 0
	bo = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if bo < bn {
		goto aA
	}
	bp = bo
	goto an
ao:
	dP = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[149])))
	dQ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bB == 0 {
		goto aC
	}
	dR = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, y, bA)
	a = m.M
	Q = dR
aD:
	dT = m.G1
	if Q != 0 {
		goto aE
	}
	g = ai
	h = b
	i = n
	j = 0
	k = 415
	l = dT + 2360
	goto a
ap:
	bv = 0
	Fn10206(m, X, bv)
	a = m.M
	dN = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(X)))
	if !(bw <= 1073741823) {
		g = 0
		h = b
		i = n
		j = bv
		k = bu
		l = dN + 2360
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bx
	dO = m.G1
	by = dO + 2360
	bz = 414
	Y = 0
	if bx == Y {
		av = Y
		aw = b
		ax = n
		ay = X
		az = Y
		aA = bz
		aB = by
		goto i
	}
	g = Y
	h = b
	i = n
	j = Y
	k = bz
	l = by
	goto a
aC:
	dS = m.Env.PyObject_GetAttr(m, y, bA)
	a = m.M
	Q = dS
	goto aD
aE:
	dU = m.G5
	dV = m.G10
	dW = m.G9
	bC = base.B2i32(Q == dW)
	aL = 0
	o = aL
	f = b
	c = n
	e = Q
	z = aL
	A = aL
	dX = bC
	dY = bC | (base.B2i32(Q == dV) | base.B2i32(Q == dU))
b:
	if dY != 0 {
		bE = dX
		goto S
	}
	dZ = m.G1
	bD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bD {
		bE = bD
		goto S
	}
	dc = dZ + 2360
	goto R
S:
	if bE == 0 {
		goto T
	}
	bF = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[150])))
	bG = Fn10239(m, c, d0)
	a = m.M
	if 0 <= bG {
		goto aF
	}
	dc = bF + 2360
	goto R
d:
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(K)+92))
	aV = ey
aG:
	L = *(*int32)(unsafe.Add(a, uint32(aV)))
	if L == 0 {
		goto aH
	}
	ez = m.G5
	if L != ez {
		goto aI
	}
aH:
	cy = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if cy != 0 {
		aV = cy
		goto aG
	}
	aW = 0
	N = aW
	u = aW
	r = aW
aJ:
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cB {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cB + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = d
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = e
	S = m.Env.PyObject_VectorcallMethod(m, eC, f+56, int32(-2147483646), int32(0))
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto U
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cD
	if cD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if S != 0 {
		goto aL
	}
	v = 429
aM:
	eD = m.G1
	if S != 0 {
		goto aN
	}
	w = eD + 2360
aO:
	if S == 0 {
		goto aP
	}
	cE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cE {
		goto V
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cF
	if cF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
V:
	if r == 0 {
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cG {
		goto t
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cH
	if cH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if N == 0 {
		goto u
	}
	cI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cI {
		goto u
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cJ
	if cJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	if u == 0 {
		o = d
		c = p
		z = v
		A = w
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cK {
		o = d
		c = p
		z = v
		A = w
		goto b
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cL
	if cL != 0 {
		o = d
		c = p
		z = v
		A = w
		goto b
	}
aQ:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = d
	c = p
	z = v
	A = w
	goto b
v:
	p = aU
	goto d
W:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	aU = cx
	goto v
aR:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto X
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if cq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	if q == 0 {
		goto w
	}
	cr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cr {
		goto w
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cs
	if cs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	if I == 0 {
		goto x
	}
	ct = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ct {
		goto x
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cu
	if cu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	if t == 0 {
		aU = x
		goto v
	}
	cv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cv {
		aU = x
		goto v
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cw
	if cw != 0 {
		p = x
		goto d
	}
	cx = x
	goto W
e:
	ci = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = I
	if ap == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
y:
	if q == 0 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	if t == 0 {
		g = d
		h = f
		i = c
		j = e
		k = C
		l = D
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		g = d
		h = f
		i = c
		j = e
		k = C
		l = D
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = co
	if co == 0 {
		av = d
		aw = f
		ax = c
		ay = t
		az = e
		aA = C
		aB = D
		goto i
	}
	g = d
	h = f
	i = c
	j = e
	k = C
	l = D
	goto a
c:
	ex = m.G1
	if x != 0 {
		goto aR
	}
	C = 427
	D = ex + 2360
	goto e
aS:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bV != 0 {
		goto aT
	}
	ch = cg
aU:
	ew = m.Env.PyLong_FromLong(m, ch+-1)
	a = m.M
	x = ew
	goto c
T:
	cd = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ce <= 1073741823 {
		goto aV
	}
	T = o
	U = cd
	F = f
	V = c
	W = e
	goto o
aF:
	if bG == 0 {
		goto T
	}
	d1 = m.G1
	bH = 0
	d = Fn10192(m, e, bH, bH)
	a = m.M
	if d == 0 {
		g = o
		h = f
		i = c
		j = e
		k = 417
		l = d1 + 2360
		goto a
	}
	if o == 0 {
		goto A
	}
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto A
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aM = d2
aW:
	H = *(*int32)(unsafe.Add(a, uint32(aM)))
	if H == 0 {
		goto aX
	}
	d3 = m.G5
	if H != d3 {
		goto aY
	}
aX:
	bK = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if bK != 0 {
		aM = bK
		goto aW
	}
	aN = 0
	I = aN
	t = aN
	q = aN
aZ:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bN + 1
a0:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = bO
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = d
	R = m.Env.PyObject_VectorcallMethod(m, d6, f+56, int32(-2147483647), bO)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto Y
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	if R != 0 {
		goto a1
	}
	ak = 419
a2:
	d7 = m.G1
	if R != 0 {
		goto a3
	}
	al = d7 + 2360
a4:
	if R == 0 {
		goto a5
	}
	bR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bR {
		goto Z
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bS
	if bS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Z:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d8 = m.G28
	d9 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[148])))
	if bT != d8 {
		goto a6
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aP&1 == 0 {
		goto a7
	}
	ea = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	x = ea
	goto c
aY:
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bL {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bL + 1
a8:
	aO = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bM {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bM + 1
a9:
	d4 = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	I = H
	t = d4
	q = aO
	goto aZ
a1:
	ak = z
	goto a2
a3:
	al = A
	goto a4
a5:
	ej = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(G)+88))
	ek = m.G6
	bX = 419
	if Z != 0 {
		goto ba
	}
	C = bX
	D = ej + 2360
	goto e
a6:
	eg = m.G29
	if bT != eg {
		goto bb
	}
	eV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eh = m.Env.PyFloat_FromDouble(m, base.F64_add(eV, float64(-1)))
	a = m.M
	x = eh
	goto c
a7:
	bV = aP & 2
	bW = int32(uint32(aP) >> 3)
	if bW == 1 {
		goto aS
	}
	if bW != 2 {
		goto bc
	}
	eT = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	eU = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	dn = eT<<30 | eU
	if bV != 0 {
		goto bd
	}
	do = dn
be:
	eb = m.Env.PyLong_FromLongLong(m, do+-1)
	a = m.M
	x = eb
	goto c
bc:
	ec = m.G28
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+48))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	ef = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, c, bU)
	a = m.M
	x = ef
	goto c
bd:
	do = 0 - dn
	goto be
bb:
	ei = m.Env.PyNumber_InPlaceSubtract(m, c, bU)
	a = m.M
	x = ei
	goto c
ba:
	J = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ek)))
	if J != B {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = 0
	an = Z
bg:
	b4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b4 {
		goto B
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = b5
	if b5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
B:
	b6 = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = I
	if ao == 0 {
		goto C
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b7 {
		goto C
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b8
	if b8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
C:
	if q == 0 {
		goto D
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b9 {
		goto D
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ca
	if ca != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	if t == 0 {
		p = c
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cb {
		p = c
		goto d
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cc
	if cc != 0 {
		p = c
		goto d
	}
	cx = c
	goto W
bf:
	el = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(el)+84))
	if bY&67108864 == 0 {
		goto bh
	}
	em = Fn10097(m, J, B)
	a = m.M
	aT = em
aa:
	if aT != 0 {
		goto bi
	}
	C = ak
	D = al
	goto e
E:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = b3
	if am == b3 {
		goto B
	}
	an = am
	goto bg
bh:
	en = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+84))
	if -1 < eo {
		goto j
	}
	if -1 < bY {
		goto j
	}
	ep = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if ep&1073741824 == 0 {
		goto j
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(B)+87)))
	if eq&64 == 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if aQ == 0 {
		goto bj
	}
	er = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if 1 <= bZ {
		goto bk
	}
	C = bX
	D = er + 2360
	goto e
j:
	eu = m.Env.PyErr_GivenExceptionMatches(m, J, B)
	a = m.M
	aT = eu
	goto aa
bj:
	aS = J
bl:
	if aS == 0 {
		goto bm
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if b2 != B {
		aS = b2
		goto bl
	}
	am = Z
	goto E
bk:
	aR = aQ + 16
	b0 = bZ
bn:
	es = *(*int32)(unsafe.Add(a, uint32(aR)))
	if es == B {
		am = Z
		goto E
	}
	b1 = b0 + -1
	if b1 != 0 {
		aR = aR + 4
		b0 = b1
		goto bn
	}
	C = ak
	D = al
	goto e
bm:
	et = m.G18
	aT = base.B2i32(B == et)
	goto aa
bi:
	ev = *(*int32)(unsafe.Add(a, uint32(G)+88))
	am = ev
	goto E
aV:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce + 1
	T = o
	U = cf
	F = f
	V = c
	W = e
	goto o
aT:
	ch = 0 - cg
	goto aU
aI:
	cz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cz {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cz + 1
bo:
	aX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cA {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cA + 1
bp:
	eA = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	N = L
	u = eA
	r = aX
	goto aJ
aL:
	v = ak
	goto aM
aN:
	w = al
	goto aO
aP:
	aa = *(*int32)(unsafe.Add(a, uint32(K)+88))
	eE = m.G22
	if aa == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	E = *(*int32)(unsafe.Add(a, uint32(eE)))
	if O != E {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = 0
	ar = aa
br:
	cS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cS {
		goto F
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cT
	if cT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
F:
	cU = *(*int32)(unsafe.Add(a, uint32(K)+92))
	as = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = N
	if as == 0 {
		goto G
	}
	cV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cV {
		goto G
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cW
	if cW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
G:
	if r == 0 {
		goto H
	}
	cX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cX {
		goto H
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cY
	if cY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if u == 0 {
		o = d
		c = p
		z = v
		A = w
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cZ {
		o = d
		c = p
		z = v
		A = w
		goto b
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c0
	if c0 != 0 {
		o = d
		c = p
		z = v
		A = w
		goto b
	}
	goto aQ
k:
	c1 = *(*int32)(unsafe.Add(a, uint32(K)+92))
	at = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = N
	if at == 0 {
		goto I
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c2 {
		goto I
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c3
	if c3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
I:
	if r == 0 {
		goto J
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c4 {
		goto J
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c5
	if c5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	if u == 0 {
		g = d
		h = f
		i = p
		j = e
		k = v
		l = w
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		g = d
		h = f
		i = p
		j = e
		k = v
		l = w
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 == 0 {
		av = d
		aw = f
		ax = p
		ay = u
		az = e
		aA = v
		aB = w
		goto i
	}
	g = d
	h = f
	i = p
	j = e
	k = v
	l = w
	goto a
bq:
	eF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(eF)+84))
	if cM&67108864 == 0 {
		goto bs
	}
	eG = Fn10097(m, O, E)
	a = m.M
	a1 = eG
ab:
	if a1 == 0 {
		goto k
	}
	eO = *(*int32)(unsafe.Add(a, uint32(K)+88))
	aq = eO
ac:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = cR
	if aq == cR {
		goto F
	}
	ar = aq
	goto br
bs:
	eH = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+84))
	if -1 < eI {
		goto l
	}
	if -1 < cM {
		goto l
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if eJ&1073741824 == 0 {
		goto l
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if eK&64 == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(O)+172))
	if aY == 0 {
		goto bt
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if cN < 1 {
		goto k
	}
	aZ = aY + 16
	cO = cN
bu:
	eL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if eL == E {
		aq = aa
		goto ac
	}
	cP = cO + -1
	if cP == 0 {
		goto k
	}
	aZ = aZ + 4
	cO = cP
	goto bu
l:
	eN = m.Env.PyErr_GivenExceptionMatches(m, O, E)
	a = m.M
	a1 = eN
	goto ab
bt:
	a0 = O
bv:
	if a0 == 0 {
		goto bw
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(a0)+128))
	if cQ != E {
		a0 = cQ
		goto bv
	}
	aq = aa
	goto ac
bw:
	eM = m.G18
	a1 = base.B2i32(E == eM)
	goto ab
aB:
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c9
	eQ = m.G1
	da = eQ + 2360
	db = 413
	au = 0
	if c9 != 0 {
		g = au
		h = b
		i = n
		j = au
		k = db
		l = da
		goto a
	}
	av = au
	aw = b
	ax = n
	ay = s
	az = au
	aA = db
	aB = da
	goto i
}
func Fn10322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dD, c, dE, a3, dF, a4, dG, dH, u, a5, dI, dJ, k, dK, dL, dM int32
	var dN, dO, aD, a6, a7, a8, a9, ba, bb, bc, bd, dP, aE, dQ, ab, be int32
	var dR, bf, bg, dS, dT, dU, aF, dV, ac, aG, bh, dW, dX, bi, dY, aH int32
	var dZ, ad, bj, bk, d0, d1, d2, bl, l, d3, bm, d4, bn, d5, d6, H int32
	var bo, bp, bq, br, d7, bs, d8, aI, d9, ae, bt, bu, ea, eb, ec, bv int32
	var n, ed, bw, ee, bx, ef, eg, af, by, bz, eh, bA, ei, bB, ej, ek int32
	var I, bC, bD, el, em, bE, en, bF, eo, ep, o, eq, bG, er, bH, es int32
	var et, al, bI, bJ, eu, bK, bL, aJ, bM, bN, bO, bP, b, ev, bQ, ew int32
	var bR, ex, ey, J, am, bS, bT, ez, eA, bU, eB, bV, eC, eD, p, eE int32
	var bW, eF, bX, eG, eH, ag, bY, bZ, b0, b1, b2, b3, b4, eI, aK, eJ int32
	var ah, b5, b6, eK, eL, eM, b7, q, eN, eO, aL, aM, b8, b9, ca, cb int32
	var ai, cc, cd, K, ce, cf, cg, ch, ci, cj, d, aN, eP, ck, eQ, eR int32
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, an, r, cl, e1, e2, e3, cm int32
	var L, cn, co, e4, aO, e5, x, cp, e6, e7, ao, cq, cr, cs, ct, cu int32
	var cv, cw, cx, e8, aP, e9, aj, cy, cz, fa, fb, fc, cA, h, fd, cB int32
	var fe, cC, ff, fg, j, cD, fh, cE, fi, cF, fj, fk, s, cG, cH, fl int32
	var cI, fm, cJ, fn, fo, v, fp, fq, aQ, aR, cK, cL, cM, cN, w, y int32
	var cO, cP, fr, z, cQ, ap, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, fs, ft, aq, c7, c8, c9, da, db, dc, dd int32
	var de, df, dg, dh, di, dj, dk, aS, ar, aT, aU, aV, aW, aX, aY, aZ int32
	var dl, dm, N, O, P, Q, R, S, T, dn, do, U, V, W, X, Y int32
	var Z, as, at, au, av, aw, ax, dp, dq, A, B, C, D, E, dr, ds int32
	var dt, du, e, f, g, dv, a0, ay, ak, az, fu, a1, aA, a2, aB, dw int32
	var F, G, dx, dy, aa, aC, dz, dA, dB, t, dC, i int32
	dD = m.G0
	c = dD - 32
	m.G0 = c
	dE = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[153])))
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if a4 == 0 {
		goto ah
	}
	dG = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, l1, a3)
	a = m.M
	u = dG
ai:
	if u != 0 {
		goto aj
	}
	t = 1414
c:
	dC = m.G1
	Fn10080(m, dC+44647, t, dC+2360)
	a = m.M
	i = 0
b:
	m.G0 = c + 32
	return i
ah:
	dH = m.Env.PyObject_GetAttr(m, l1, a3)
	a = m.M
	u = dH
	goto ai
aj:
	a5 = 1414
	dI = m.G64
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	k = m.Env.PyObject_RichCompare(m, u, dJ, int32(2))
	a = m.M
	if k == 0 {
		aa = u
		aC = a5
		goto e
	}
	dK = m.G9
	if k == dK {
		goto q
	}
	dL = m.G10
	if k == dL {
		goto q
	}
	dM = m.G5
	if k != dM {
		goto ak
	}
q:
	dN = m.G9
	aD = base.B2i32(k == dN)
al:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		goto r
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	if a7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if aD < 0 {
		aa = u
		aC = a5
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a8 {
		goto s
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a9
	if a9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if aD == 0 {
		goto am
	}
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		i = ba
		goto b
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	i = bc
	goto b
e:
	dz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dz {
		goto t
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dA
	if dA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	dB = m.G1
	Fn10080(m, dB+44647, aC, dB+2360)
	a = m.M
	i = 0
	goto b
ak:
	dO = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aD = dO
	goto al
am:
	bd = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[154])))
	aE = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[155])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, dP, aE, dQ)
	a = m.M
	if ab == 0 {
		goto an
	}
	be = *(*int32)(unsafe.Add(a, uint32(ab)))
	if be < 1073741824 {
		goto ao
	}
	dR = m.G5
	if ab != dR {
		goto l
	}
m:
	eh = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[156])))
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bB == 0 {
		goto ap
	}
	ej = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, l1, bA)
	a = m.M
	I = ej
aq:
	if I != 0 {
		goto ar
	}
	t = 1420
	goto c
f:
	if G == 0 {
		i = F
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dx {
		i = F
		goto b
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dy
	if dy != 0 {
		i = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = F
	goto b
u:
	if 1073741823 < a1 {
		F = aA
		G = aB
		goto f
	}
	dw = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dw
	if dw != 0 {
		F = aA
		G = aB
		goto f
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	F = aA
	G = aB
	goto f
g:
	fu = *(*int32)(unsafe.Add(a, uint32(ak)))
	a1 = fu
	aA = ay
	a2 = ak
	aB = az
	goto u
a:
	dv = m.G1
	Fn10080(m, dv+44647, g, dv+2360)
	a = m.M
	a0 = 0
	if e == a0 {
		F = a0
		G = f
		goto f
	}
	ay = a0
	ak = e
	az = f
	goto g
h:
	if E == 0 {
		goto n
	}
	dr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dr {
		goto n
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ds
	if ds != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if B == 0 {
		e = A
		f = C
		g = D
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dt {
		e = A
		f = C
		g = D
		goto a
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = du
	if du != 0 {
		e = A
		f = C
		g = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	e = A
	f = C
	g = D
	goto a
v:
	dp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dp {
		A = as
		B = at
		C = au
		D = aw
		E = ax
		goto h
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dq
	if dq != 0 {
		A = as
		B = at
		C = au
		D = aw
		E = ax
		goto h
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	A = as
	B = at
	C = au
	D = aw
	E = ax
	goto h
d:
	if X == 0 {
		A = U
		B = V
		C = W
		D = Y
		E = Z
		goto h
	}
	as = U
	at = V
	au = W
	av = X
	aw = Y
	ax = Z
	goto v
i:
	dn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dn {
		U = N
		V = O
		W = P
		X = Q
		Y = R
		Z = S
		goto d
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = do
	if do != 0 {
		U = N
		V = O
		W = P
		X = Q
		Y = R
		Z = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	U = N
	V = O
	W = P
	X = Q
	Y = R
	Z = S
	goto d
w:
	dl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dl {
		goto x
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dm
	if dm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
x:
	if aZ == 0 {
		U = aT
		V = aU
		W = aV
		X = aW
		Y = aX
		Z = aY
		goto d
	}
	N = aT
	O = aU
	P = aV
	Q = aW
	R = aX
	S = aY
	T = aZ
	goto i
y:
	aS = 0
	ar = dg
	aT = dh
	aU = di
	aV = dj
	aW = aS
	aX = dk
	aY = aS
	aZ = aS
	goto w
j:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eP = m.G27
	if aN != eP {
		goto as
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		r = d
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ck + 1
	r = d
z:
	cl = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	e3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(r)+16))
	L = Fn10190(m, c+20, 3, e3+21, cm<<25>>31+int32(uint32(cm)>>2)&7)
	a = m.M
	if L != 0 {
		goto at
	}
	dg = r
	dh = b
	di = 0
	dj = d
	dk = 1434
	goto y
au:
	b4 = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[154])))
	aK = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[159])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, eI, aK, eJ)
	a = m.M
	if ah == 0 {
		goto av
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b5 {
		q = ah
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b5 + 1
	q = ah
A:
	eN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eO = m.G21
	if eN == eO {
		goto aw
	}
	ai = q
	cc = -2147483648
	cd = c + 4
	K = 0
ax:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	cf = Fn10092(m, ai, cd, cc)
	a = m.M
	if K == ce {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cg {
		goto o
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ch
	if ch != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	ci = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ci {
		goto B
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cj
	if cj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	if cf != 0 {
		d = cf
		goto j
	}
	e = b
	f = 0
	g = 1433
	goto a
ay:
	b2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b2 {
		d = ag
		goto j
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b3
	if b3 != 0 {
		d = ag
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = ag
	goto j
C:
	b1 = 0
	dg = bY
	dh = bZ
	di = b1
	dj = b1
	dk = b0
	goto y
k:
	ev = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[156])))
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if bR == 0 {
		goto az
	}
	ex = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, l1, bQ)
	a = m.M
	J = ex
aA:
	am = 0
	if J != 0 {
		goto aB
	}
	e = b
	f = am
	g = 1430
	goto a
l:
	bi = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[154])))
	aH = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[155])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, dY, aH, dZ)
	a = m.M
	if ad == 0 {
		goto aC
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bj {
		l = ad
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bj + 1
	l = ad
D:
	d3 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[160])))
	d4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bn == 0 {
		goto aD
	}
	d5 = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, l, bm)
	a = m.M
	H = d5
aE:
	if H != 0 {
		goto aF
	}
	aa = l
	aC = 1418
	goto e
E:
	if 1073741823 < aG {
		goto F
	}
	bh = aG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	dW = m.G5
	if ac == dW {
		goto m
	}
	goto l
an:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto G
	}
	dS = m.G16
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bg, dT)
	a = m.M
	if dU != 0 {
		goto aG
	}
	t = 1418
	goto c
ao:
	bf = be + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bf
	ac = ab
	aG = bf
	goto E
G:
	aF = Fn10099(m, aE)
	a = m.M
	if aF != 0 {
		goto aH
	}
	t = 1418
	goto c
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aH:
	dV = *(*int32)(unsafe.Add(a, uint32(aF)))
	ac = aF
	aG = dV
	goto E
F:
	dX = m.G5
	if ac == dX {
		goto m
	}
	goto l
aC:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto H
	}
	d0 = m.G16
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, bk, d1)
	a = m.M
	if d2 != 0 {
		goto aI
	}
	t = 1418
	goto c
H:
	bl = Fn10099(m, aH)
	a = m.M
	if bl != 0 {
		l = bl
		goto D
	}
	t = 1418
	goto c
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aD:
	d6 = m.Env.PyObject_GetAttr(m, l, bm)
	a = m.M
	H = d6
	goto aE
aF:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
J:
	d7 = m.G5
	if H == d7 {
		goto m
	}
	bs = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[154])))
	aI = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[155])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aI, d9)
	a = m.M
	if ae == 0 {
		goto aJ
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bt {
		n = ae
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bt + 1
	n = ae
K:
	ed = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[160])))
	ee = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if bx == 0 {
		goto aK
	}
	ef = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, n, bw)
	a = m.M
	af = ef
aL:
	if af != 0 {
		goto aM
	}
	bY = n
	bZ = 0
	b0 = 1419
	goto C
aJ:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto L
	}
	ea = m.G16
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, bu, eb)
	a = m.M
	if ec != 0 {
		goto aN
	}
	t = 1419
	goto c
L:
	bv = Fn10099(m, aI)
	a = m.M
	if bv != 0 {
		n = bv
		goto K
	}
	t = 1419
	goto c
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aK:
	eg = m.Env.PyObject_GetAttr(m, n, bw)
	a = m.M
	af = eg
	goto aL
aM:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		b = af
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		b = af
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	b = af
	goto k
ap:
	ek = m.Env.PyObject_GetAttr(m, l1, bA)
	a = m.M
	I = ek
	goto aq
ar:
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		goto M
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
M:
	el = m.G5
	if I == el {
		goto aO
	}
	em = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[156])))
	en = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if bF == 0 {
		goto aP
	}
	eo = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, l1, bE)
	a = m.M
	o = eo
aQ:
	if o != 0 {
		goto aR
	}
	t = 1421
	goto c
aO:
	bN = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < bO {
		i = bN
		goto b
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO + 1
	i = bP
	goto b
aP:
	ep = m.Env.PyObject_GetAttr(m, l1, bE)
	a = m.M
	o = ep
	goto aQ
aR:
	eq = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[161])))
	er = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bH == 0 {
		goto aS
	}
	es = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, o, bG)
	a = m.M
	al = es
aT:
	if al != 0 {
		goto aU
	}
	aa = o
	aC = 1421
	goto e
aS:
	et = m.Env.PyObject_GetAttr(m, o, bG)
	a = m.M
	al = et
	goto aT
aU:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	eu = m.G5
	if al != eu {
		b = al
		goto k
	}
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < bL {
		i = bK
		goto b
	}
	aJ = m.G5
	bM = bL + 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bM
	a1 = bM
	aA = aJ
	a2 = aJ
	aB = 0
	goto u
az:
	ey = m.Env.PyObject_GetAttr(m, l1, bQ)
	a = m.M
	J = ey
	goto aA
aB:
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
O:
	ez = m.G5
	if J == ez {
		goto au
	}
	eA = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[156])))
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if bV == 0 {
		goto aV
	}
	eC = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, l1, bU)
	a = m.M
	p = eC
aW:
	if p != 0 {
		goto aX
	}
	e = b
	f = am
	g = 1431
	goto a
aV:
	eD = m.Env.PyObject_GetAttr(m, l1, bU)
	a = m.M
	p = eD
	goto aW
aX:
	eE = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[162])))
	eF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if bX == 0 {
		goto aY
	}
	eG = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, p, bW)
	a = m.M
	ag = eG
aZ:
	if ag != 0 {
		goto ay
	}
	bY = p
	bZ = b
	b0 = 1431
	goto C
aY:
	eH = m.Env.PyObject_GetAttr(m, p, bW)
	a = m.M
	ag = eH
	goto aZ
av:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto P
	}
	eK = m.G16
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, b6, eL)
	a = m.M
	if eM != 0 {
		goto a0
	}
	e = b
	f = am
	g = 1433
	goto a
P:
	b7 = Fn10099(m, aK)
	a = m.M
	if b7 != 0 {
		q = b7
		goto A
	}
	e = b
	f = am
	g = 1433
	goto a
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aw:
	aL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b8 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b8 + 1
a1:
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b9 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b9 + 1
a2:
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto Q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	ai = aL
	cc = 1
	cd = c
	K = aM
	goto ax
as:
	eQ = m.G28
	if aN != eQ {
		goto a3
	}
	eR = m.G28
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+44))
	eT = m.T0[eS].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	an = eT
R:
	if an != 0 {
		r = an
		goto z
	}
	e = b
	f = d
	g = 1434
	goto a
a3:
	eU = m.G29
	if aN == eU {
		eV = m.G29
		eW = *(*int32)(unsafe.Add(a, uint32(eV)+44))
		eX = m.T0[eW].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		an = eX
		goto R
	}
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[163])))
	e0 = m.Env.PyObject_Format(m, d, eZ)
	a = m.M
	an = e0
	goto R
at:
	cn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cn {
		goto S
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = co
	if co != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	e4 = m.G9
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	e5 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[164])))
	if x == aO {
		cu = L
		goto a4
	}
	cp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cp {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cp + 1
a5:
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[165])))
	ao = m.Env.PyObject_Vectorcall(m, e7, c|4, int32(-2147483647), x)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cq {
		goto T
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cr
	if cr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	cs = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cs {
		goto U
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ct
	if ct != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	if ao != 0 {
		goto a6
	}
	cu = 0
a4:
	U = b
	V = aO
	W = d
	X = cu
	Y = 1434
	Z = 0
	goto d
a6:
	cv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cv {
		goto V
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cw
	if cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
V:
	cx = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[154])))
	aP = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[166])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, e8, aP, e9)
	a = m.M
	if aj == 0 {
		goto a7
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cy {
		h = aj
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cy + 1
	h = aj
W:
	fd = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[153])))
	fe = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cC == 0 {
		goto a8
	}
	ff = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, l1, cB)
	a = m.M
	j = ff
a9:
	if j != 0 {
		goto ba
	}
	cD = 0
	as = b
	at = cD
	au = d
	av = h
	aw = 1436
	ax = cD
	goto v
a7:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto X
	}
	fa = m.G16
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, cz, fb)
	a = m.M
	if fc != 0 {
		goto bb
	}
	e = b
	f = d
	g = 1436
	goto a
X:
	cA = Fn10099(m, aP)
	a = m.M
	if cA != 0 {
		h = cA
		goto W
	}
	e = b
	f = d
	g = 1436
	goto a
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
a8:
	fg = m.Env.PyObject_GetAttr(m, l1, cB)
	a = m.M
	j = fg
	goto a9
ba:
	fh = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[167])))
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if cF == 0 {
		goto bc
	}
	fj = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, l1, cE)
	a = m.M
	s = fj
bd:
	cG = 1436
	if s != 0 {
		goto be
	}
	cH = 0
	N = b
	O = cH
	P = d
	Q = h
	R = cG
	S = cH
	T = j
	goto i
bc:
	fk = m.Env.PyObject_GetAttr(m, l1, cE)
	a = m.M
	s = fk
	goto bd
be:
	fl = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[168])))
	fm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if cJ == 0 {
		goto bf
	}
	fn = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, l1, cI)
	a = m.M
	v = fn
bg:
	if v != 0 {
		goto bh
	}
	N = b
	O = 0
	P = d
	Q = h
	R = cG
	S = s
	T = j
	goto i
bf:
	fo = m.Env.PyObject_GetAttr(m, l1, cI)
	a = m.M
	v = fo
	goto bg
bh:
	fp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fq = m.G21
	if fp == fq {
		goto bi
	}
	w = 0
	y = h
	cO = c | 4
	cP = -2147483645
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	fr = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[169])))
	if z == 0 {
		goto bk
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cQ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cQ + 1
bl:
	ap = m.Env.PyObject_Vectorcall(m, y, cO, cP, z)
	a = m.M
	if w == 0 {
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cR {
		goto p
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cS
	if cS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	cT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cT {
		goto Y
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cU
	if cU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cV {
		goto Z
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cW
	if cW != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	cX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cX {
		goto aa
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cY
	if cY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	cZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cZ {
		goto ab
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c0
	if c0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ab:
	c1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c1 {
		goto ac
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c2
	if c2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	if ap != 0 {
		goto bm
	}
	e = b
	f = d
	g = 1436
	goto a
bi:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cK {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cK + 1
bn:
	cL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cL {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cL + 1
bo:
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cM {
		goto ad
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cN
	if cN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	w = aR
	y = aQ
	cO = c
	cP = 4
	goto bj
bk:
	df = 1436
	if w == 0 {
		N = b
		O = v
		P = d
		Q = y
		R = df
		S = s
		T = j
		goto i
	}
	ar = w
	aT = b
	aU = v
	aV = d
	aW = y
	aX = df
	aY = s
	aZ = j
	goto w
bm:
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c3 {
		goto ae
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c4
	if c4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ae:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c5 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c5 + 1
bp:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c6
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	aq = m.Env.PyObject_VectorcallMethod(m, ft, c, int32(-2147483647), c6)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c7 {
		goto af
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c8
	if c8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
af:
	if aq == 0 {
		c9 = m.G1
		Fn10080(m, c9+44647, 1438, c9+2360)
		a = m.M
		ay = 0
		ak = b
		az = d
		goto g
	}
	da = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < da {
		goto ag
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = db
	if db != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ag:
	dc = m.G5
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < dd {
		ay = dc
		ak = b
		az = d
		goto g
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(de))) = dd + 1
	ay = de
	ak = b
	az = d
	goto g
}
func Fn12374(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, cV, b, cW, aP, cX, cY, cZ, aQ, aR, ab, p, aS, aT, aU, aV int32
	var aW, aX, ao, c0, c1, c2, c3, ap, aY, aq, aZ, c4, ar, c5, as, c6 int32
	var a0, at, a1, a2, au, a3, a4, av, ac, aw, ax, a5, c7, a6, a7, ad int32
	var c8, ae, c9, a8, a9, ba, bb, bc, ay, da, bd, az, af, db, dc, dd int32
	var be, de, bf, Q, bg, bh, bi, bj, df, dg, bk, dh, di, dj, dk, bl int32
	var aA, dl, dm, dn, do, bm, aB, dp, dq, bn, bo, dr, ds, h, aC, bp int32
	var dt, aD, du, H, dv, dw, dx, dy, dz, dA, q, bq, br, dB, dC, dD int32
	var bs, bt, bu, aE, dE, bv, dF, dG, i, dH, bw, I, bx, by, dI, dJ int32
	var dK, bz, bA, bB, bC, bD, aF, dL, ag, dM, dN, j, dO, bE, J, bF int32
	var bG, dP, dQ, dR, bH, bI, aG, bJ, bK, R, bL, dS, dT, aH, K, dU int32
	var bM, L, dV, dW, dX, aI, N, bN, dY, bO, dZ, d0, d1, d2, d3, bP int32
	var bQ, bR, bS, ah, d4, d5, d6, S, d7, aJ, d8, d9, r, ea, bT, O int32
	var eb, ec, ed, bU, bV, bW, bX, ee, bY, ef, eg, eh, ei, ej, ek, el int32
	var k, em, bZ, en, b0, eo, ep, s, b1, b2, aK, b3, eq, er, es, b4 int32
	var b5, et, eu, l, ev, b6, ew, b7, ex, ey, t, b8, b9, aL, ca, ez int32
	var eA, eB, cb, cc, eC, eD, n, eE, cd, eF, ce, eG, eH, u, cf, cg int32
	var aM, ch, eI, eJ, eK, ci, cj, ck, T, eL, eM, eN, eO, v, eP, cl int32
	var cm, eQ, eR, eS, cn, co, U, eT, eU, eV, eW, w, eX, cp, cq, eY int32
	var eZ, e0, cr, cs, P, ct, cu, cv, cw, e1, e2, e3, cx, cy, V, W int32
	var cz, cA, ai, aj, ak, e4, e5, e6, cB, cC, cD, cE, X, Y, Z, x int32
	var cF, cG, y, cH, aa, z, A, c, d, e, B, C, D, E, al, cI int32
	var cJ, F, f, g, G, am, cK, cL, cM, cN, cO, cP, e7, cQ, e8, e9 int32
	var aN, cR, an, fa, cS, cT, fb, fc, fd, fe, ff, fg, cU, aO int32
	_, _, _ = c4, eP, eX
	o = 0
	cV = m.G0
	b = cV - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	cW = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[171])))
	if aP == o {
		goto N
	}
	if aP == l0 {
		aO = o
		goto m
	}
	cX = m.G1
	cY = m.G6
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	m.Env.PyErr_SetString(m, cZ, cX+101479)
	a = m.M
	aO = -1
m:
	m.G0 = b + 272
	return aO
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aQ {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aQ + 1
O:
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[171]))) = l0
	ab = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[172]))) = ab
	p = 1
	if ab == 0 {
		aa = p
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aS {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aS + 1
P:
	aT = m.G1
	aU = m.Env.PyImport_AddModuleRef(m, aT+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[173]))) = aU
	if aU == 0 {
		aa = p
		goto f
	}
	aV = m.G1
	aW = m.Env.PyImport_AddModuleRef(m, aV+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[174]))) = aW
	if aW == 0 {
		aa = p
		goto f
	}
	aX = 0
	ao = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[171])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[173])))
	c2 = m.Env.PyObject_SetAttrString(m, c0, ao+84169, c1)
	a = m.M
	if c2 < aX {
		z = aX
		A = p
		goto d
	}
	c3 = m.G7
	ap = *(*int32)(unsafe.Add(a, uint32(c3)))
	if ap&-65536 == 51314688 {
		goto n
	}
	aY = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(ap) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(ap)>>(uint(aY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq + 36574
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq + 46433
	aZ = b + 64
	c4 = m.Env.PyOS_snprintf(m, aZ, int32(200), aq+68343, b+aY)
	a = m.M
	ar = 0
	c5 = m.Env.PyErr_WarnEx(m, ar, aZ, int32(1))
	a = m.M
	if ar <= c5 {
		goto n
	}
	z = ar
	A = 1
d:
	c = z
	d = 0
	e = A
a:
	B = c
	C = d
	D = 0
	E = e
i:
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al == 0 {
		F = B
		f = C
		g = D
		G = E
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cI {
		F = B
		f = C
		g = D
		G = E
		goto e
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cJ
	if cJ != 0 {
		F = B
		f = C
		g = D
		G = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	F = B
	f = C
	g = D
	G = E
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if am == 0 {
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cK {
		goto j
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cL
	if cL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		goto k
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cN
	if cN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		goto l
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cP
	if cP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	e7 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[171])))
	if cQ == 0 {
		goto Q
	}
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[172])))
	if F^1|base.B2i32(e9 == 0) != 0 {
		an = cQ
		goto R
	}
	aN = m.G1
	Fn12383(m, aN+36569, G, aN+2714)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[171])))
	if cR == 0 {
		goto b
	}
	an = cR
R:
	fa = m.G1
	*(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[171]))) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cS {
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cT
	if cT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b:
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[171])))
	if fg != 0 {
		goto S
	}
	cU = -1
T:
	aO = cU
	goto m
f:
	z = 0
	A = aa
	goto d
n:
	as = 0
	c6 = m.G1
	a0 = m.Env.PyTuple_New(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[175]))) = a0
	if a0 == as {
		z = as
		A = p
		goto d
	}
	at = 0
	a1 = m.G1
	a2 = m.Env.PyBytes_FromStringAndSize(m, a1+104833, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[176]))) = a2
	if a2 == at {
		z = at
		A = p
		goto d
	}
	au = 0
	a3 = m.G1
	a4 = m.Env.PyUnicode_FromStringAndSize(m, a3+104833, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[177]))) = a4
	if a4 == au {
		z = au
		A = p
		goto d
	}
	av = 0
	ac = av
	aw = av
	ax = av
U:
	a5 = m.G1
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+670256+ac))))
	a6 = c7 & 31
	a7 = 0
	ad = m.Env.PyUnicode_DecodeUTF8(m, a5+670416+aw, a6, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	if ad == a7 {
		ae = ad
		goto o
	}
	if uint32(ax) < 7 {
		ae = ad
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ae = c8
o:
	if ae != 0 {
		goto V
	}
	z = 0
	A = 1
	goto d
W:
	ba = m.G1
	bb = ba + 670416 + a8
	bc = m.Env.PyBytes_FromStringAndSize(m, bb, int32(36))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[178]))) = bc
	ay = 1
	if bc == 0 {
		aa = ay
		goto f
	}
	da = m.G1
	bd = m.Env.PyBytes_FromStringAndSize(m, bb+36, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[179]))) = bd
	if bd == 0 {
		aa = ay
		goto f
	}
	az = 92
X:
	af = 0
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db+983956+az)))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		goto Y
	}
	be = az + 4
	if be == 248 {
		goto Z
	}
	az = be
	goto X
V:
	c9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c9+983956+ac+92))) = ae
	a8 = aw + a6
	a9 = ax + 1
	if a9 != 37 {
		ac = ac + 4
		aw = a8
		ax = a9
		goto U
	}
	goto W
Z:
	de = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = de
	bf = 1
	Q = m.Env.PyTuple_Pack(m, bf, b)
	a = m.M
	if Q == 0 {
		goto aa
	}
	bg = m.G1
	bh = Fn12375(m, 0, bg+867552, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[180]))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bi {
		bk = bh
		goto ab
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bj
	if bj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[180])))
	bk = dg
ab:
	if bk != 0 {
		goto p
	}
aa:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto p
	}
	c = bf
	d = af
	e = 1
	goto a
Y:
	c = 0
	d = af
	e = ay
	goto a
p:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di != 0 {
		y = af
		goto c
	}
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[181])))
	if dk == 0 {
		goto q
	}
	bl = 0
	aA = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[171])))
	dm = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[182])))
	dn = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[183])))
	do = m.Env.PyObject_SetAttr(m, dl, dm, dn)
	a = m.M
	if bl <= do {
		goto q
	}
	bm = 1
	B = bm
	C = 0
	D = bl
	E = bm
	goto i
c:
	cH = 1
	c = cH
	d = y
	e = cH
	goto a
q:
	aB = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aB == 0 {
		y = af
		goto c
	}
	dp = m.G1
	dq = m.Env.PyDict_GetItemString(m, aB, dp+36574)
	a = m.M
	if dq != 0 {
		goto ad
	}
	bn = 0
	bo = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[171])))
	ds = m.Env.PyDict_SetItemString(m, aB, bo+36574, dr)
	a = m.M
	if ds < bn {
		y = bn
		goto c
	}
ad:
	h = m.G1
	aC = m.G11
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184]))) = aC
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185]))) = aC
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186]))) = aC
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187]))) = h + 984188
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188]))) = h + 984176
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189]))) = h + 984168
	bp = 0
	dt = Fn12376(m)
	a = m.M
	if dt < bp {
		y = bp
		goto c
	}
	aD = 0
	du = Fn12377(m)
	a = m.M
	if du < aD {
		y = aD
		goto c
	}
	H = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dA
	q = Fn12378(m, b+64, 6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	if q == 0 {
		y = aD
		goto c
	}
	bq = 0
	br = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[172])))
	dC = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[196])))
	dD = m.Env.PyDict_SetItem(m, dB, dC, q)
	a = m.M
	if bq <= dD {
		goto ae
	}
	X = bq
	Y = 0
	Z = 1
	x = q
g:
	cF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cF {
		goto r
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cG
	if cG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	B = 1
	C = X
	D = Y
	E = Z
	goto i
ae:
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto s
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bu
	aE = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dE
	bv = 1
	dF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[198])))
	dG = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[199])))
	i = Fn12379(m, dF, b+64, dG, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	if i == 0 {
		c = bv
		d = bu
		e = 10
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	dH = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[197])))
	I = Fn12380(m, i, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	bx = 10
	if I == 0 {
		cC = bx
		cD = i
		goto t
	}
	by = 0
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[172])))
	dK = m.Env.PyDict_SetItem(m, dJ, bw, I)
	a = m.M
	if by <= dK {
		goto af
	}
	X = by
	Y = 0
	Z = bx
	x = i
	goto g
t:
	cE = 0
	X = cE
	Y = cE
	Z = cC
	x = cD
	goto g
af:
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		goto u
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto v
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	if bD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aF = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dL
	ag = 1
	dM = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[200])))
	dN = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[201])))
	j = Fn12379(m, dM, b+64, dN, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	if j == 0 {
		c = ag
		d = bB
		e = 11
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	dO = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[194])))
	J = Fn12380(m, j, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	bF = 11
	if J == 0 {
		cC = bF
		cD = j
		goto t
	}
	bG = 0
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[172])))
	dR = m.Env.PyDict_SetItem(m, dQ, bE, J)
	a = m.M
	if !(bG <= dR) {
		X = bG
		Y = 0
		Z = bF
		x = j
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto w
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto x
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn12381(m, R, b+60, b+48, b+44)
	a = m.M
	bL = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[202])))
	aH = 0
	K = Fn12379(m, dT, b+64, aH, aH)
	a = m.M
	if K == aH {
		aI = aG
		goto y
	}
	dU = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[190])))
	L = Fn12380(m, K, bM)
	a = m.M
	if L == 0 {
		aI = aG
		goto y
	}
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[172])))
	dX = m.Env.PyDict_SetItem(m, dW, bM, L)
	a = m.M
	if 0 <= dX {
		goto ag
	}
	aI = L
y:
	Fn12373(m, K)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	Fn12373(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	bN = *(*int32)(unsafe.Add(a, uint32(R)+88))
	if bN == N {
		bO = N
		goto ah
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = dY
ah:
	dZ = m.G4
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.G3
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = Fn12382(m, bO, d2, d0)
	a = m.M
	if d3 != 0 {
		goto ai
	}
	cA = 14
aj:
	ai = N
	aj = 0
	ak = cA
z:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12385(m, R, e4, e5, e6)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cB == 0 {
		B = ag
		C = ai
		D = aj
		E = ak
		goto i
	}
	X = ai
	Y = aj
	Z = ak
	x = cB
	goto g
A:
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[197])))
	k = Fn12386(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if k != 0 {
		goto ak
	}
	c = ag
	d = 0
	e = 21
	goto a
ai:
	S = m.G1
	Fn12383(m, S+36574, 14, S+2714)
	a = m.M
	Fn12384(m, R, b+56, b+52, b+40)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d7
	aJ = 19
	d8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[202])))
	d9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[203])))
	r = Fn12379(m, d8, b+64, d9, 1)
	a = m.M
	if r == 0 {
		cA = aJ
		goto aj
	}
	ea = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[190])))
	O = Fn12380(m, r, bT)
	a = m.M
	if O == 0 {
		ai = N
		aj = r
		ak = aJ
		goto z
	}
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[172])))
	ed = m.Env.PyDict_SetItem(m, ec, bT, O)
	a = m.M
	if 0 <= ed {
		goto al
	}
	ai = O
	aj = r
	ak = aJ
	goto z
ag:
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bP {
		goto B
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bQ
	if bQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bR {
		goto C
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bS
	if bS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
C:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn12373(m, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn12373(m, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12373(m, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	goto A
al:
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bU {
		goto D
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bV
	if bV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto E
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn12373(m, ee)
	a = m.M
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bY
	ef = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn12373(m, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bY
	eg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn12373(m, eg)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12385(m, R, eh, ei, ej)
	a = m.M
	goto A
ak:
	em = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[191])))
	en = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if b0 == 0 {
		goto am
	}
	eo = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, k, bZ)
	a = m.M
	s = eo
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	if s != 0 {
		goto ao
	}
	V = 1
	W = 21
h:
	cz = 0
	F = V
	f = cz
	g = cz
	G = W
	goto e
am:
	ep = m.Env.PyObject_GetAttr(m, k, bZ)
	a = m.M
	s = ep
	goto an
ao:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto F
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	if b2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK
	b3 = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[172])))
	er = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[191])))
	es = m.Env.PyDict_SetItem(m, eq, er, s)
	a = m.M
	if !(aK <= es) {
		c = 1
		d = aK
		e = 21
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b4 {
		goto G
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[197])))
	l = Fn12386(m, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	if l == 0 {
		V = 1
		W = 22
		goto h
	}
	ev = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[192])))
	ew = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if b7 == 0 {
		goto ap
	}
	ex = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, l, b6)
	a = m.M
	t = ex
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	if t != 0 {
		goto ar
	}
	c = 1
	d = 0
	e = 22
	goto a
ap:
	ey = m.Env.PyObject_GetAttr(m, l, b6)
	a = m.M
	t = ey
	goto aq
ar:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto H
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	ca = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[172])))
	eA = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[192])))
	eB = m.Env.PyDict_SetItem(m, ez, eA, t)
	a = m.M
	if !(aL <= eB) {
		F = 1
		f = 0
		g = aL
		G = 22
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cb {
		goto I
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cc
	if cc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[197])))
	n = Fn12386(m, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if n != 0 {
		goto as
	}
	ci = 0
at:
	c = 1
	d = ci
	e = 23
	goto a
au:
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cj {
		goto J
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ck
	if ck != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	T = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[204])))
	eM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[205])))
	eN = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[172])))
	eO = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[206])))
	v = Fn12387(m, T+867520, eL, eM, eN, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	if v != 0 {
		goto av
	}
	V = 1
	W = 26
	goto h
as:
	eE = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[195])))
	eF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if ce == 0 {
		goto aw
	}
	eG = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, n, cd)
	a = m.M
	u = eG
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	if u != 0 {
		goto ay
	}
	V = 1
	W = 23
	goto h
aw:
	eH = m.Env.PyObject_GetAttr(m, n, cd)
	a = m.M
	u = eH
	goto ax
ay:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		goto K
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aM
	ch = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[172])))
	eJ = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[195])))
	eK = m.Env.PyDict_SetItem(m, eI, eJ, u)
	a = m.M
	if aM <= eK {
		goto au
	}
	ci = aM
	goto at
av:
	eP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	cl = 0
	cm = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[172])))
	eR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[204])))
	eS = m.Env.PyDict_SetItem(m, eQ, eR, v)
	a = m.M
	if !(cl <= eS) {
		c = 1
		d = cl
		e = 26
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cn {
		goto L
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = co
	if co != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	U = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[207])))
	eU = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[205])))
	eV = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[172])))
	eW = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[208])))
	w = Fn12387(m, U+867536, eT, eU, eV, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	if w == 0 {
		V = 1
		W = 33
		goto h
	}
	eX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	cp = 0
	cq = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[172])))
	eZ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[207])))
	e0 = m.Env.PyDict_SetItem(m, eY, eZ, w)
	a = m.M
	if !(cp <= e0) {
		c = 1
		d = cp
		e = 33
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cr {
		goto M
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cs
	if cs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	P = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	if P == 0 {
		ct = 1
		cu = 0
		F = ct
		f = cu
		g = cu
		G = ct
		goto e
	}
	cv = 0
	cw = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[172])))
	e2 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[209])))
	e3 = m.Env.PyDict_SetItem(m, e1, e2, P)
	a = m.M
	if e3 < cv {
		y = cv
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cx {
		goto b
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cy
	if cy != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto b
Q:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb != 0 {
		goto b
	}
	fc = m.G1
	fd = m.G3
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	m.Env.PyErr_SetString(m, fe, fc+36569)
	a = m.M
	goto b
S:
	cU = 0
	goto T
}
