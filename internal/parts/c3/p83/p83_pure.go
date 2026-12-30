//go:build !arm64 && !amd64

package p83

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p82"
	"unsafe"
)

func Fn833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 21592
	dF = m.G15
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, aa+102398, b)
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
	Fn632(m, dA+50872, 643, dA+1605)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 21592
	eF = m.G15
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, aA+102398, b+32)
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
	dY = m.G28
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
	I = Fn628(m, x, ac, ad, bF)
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
	dJ = Fn760(m, l3, bj, b+56, aI, b+72, l2, Z, dI+51538, aI)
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
	dE = Fn760(m, l3, bj, b+56, aF, b+72, l2, Z, dD+51538, aF)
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
	dZ = m.G35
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
	ej = m.G28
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
	L = Fn628(m, A, am, al, cv)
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
	dU = m.G17
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bA, dV)
	a = m.M
	if dW == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aR = Fn635(m, aQ)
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
	Fn632(m, dr+50872, D, dr+1605)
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
	d1 = Fn818(m, y, r)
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
	d7 = m.G20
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
	ek = m.G35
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
	em = Fn818(m, B, u)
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
	Fn632(m, ar+50872, 651, ar+1605)
	a = m.M
	Fn788(m, P, b+92, b+88, b+84)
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
	ef = m.G17
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, cq, eg)
	a = m.M
	if eh == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	a6 = Fn635(m, a5)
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
	es = m.G20
	bc = base.B2i32(u == es)
	goto W
aV:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto Y
	}
	ew = m.G17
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
	cU = Fn635(m, bd)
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
	eE = m.G28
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
	V = Fn628(m, C, at, as, bg)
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
	Fn667(m, V, bh, bh, bh)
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
func Fn837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 21592
	dF = m.G15
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, aa+102398, b)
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
	Fn632(m, dA+51501, 667, dA+1605)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 21592
	eF = m.G15
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, aA+102398, b+32)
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
	dY = m.G28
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
	I = Fn628(m, x, ac, ad, bF)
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
	dJ = Fn760(m, l3, bj, b+56, aI, b+72, l2, Z, dI+51538, aI)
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
	dE = Fn760(m, l3, bj, b+56, aF, b+72, l2, Z, dD+51538, aF)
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
	dZ = m.G35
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
	ej = m.G28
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
	L = Fn628(m, A, am, al, cv)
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
	dU = m.G17
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bA, dV)
	a = m.M
	if dW == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aR = Fn635(m, aQ)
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
	Fn632(m, dr+51501, D, dr+1605)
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
	d1 = Fn818(m, y, r)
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
	d7 = m.G20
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
	ek = m.G35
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
	em = Fn818(m, B, u)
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
	Fn632(m, ar+51501, 675, ar+1605)
	a = m.M
	Fn788(m, P, b+92, b+88, b+84)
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
	ef = m.G17
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, cq, eg)
	a = m.M
	if eh == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	a6 = Fn635(m, a5)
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
	es = m.G20
	bc = base.B2i32(u == es)
	goto W
aV:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto Y
	}
	ew = m.G17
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
	cU = Fn635(m, bd)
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
	eE = m.G28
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
	V = Fn628(m, C, at, as, bg)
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
	Fn667(m, V, bh, bh, bh)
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
func Fn841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 21592
	dF = m.G15
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, aa+102398, b)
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
	Fn632(m, dA+51270, 689, dA+1605)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 21592
	eF = m.G15
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, aA+102398, b+32)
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
	dY = m.G28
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
	I = Fn628(m, x, ac, ad, bF)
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
	dJ = Fn760(m, l3, bj, b+56, aI, b+72, l2, Z, dI+51538, aI)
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
	dE = Fn760(m, l3, bj, b+56, aF, b+72, l2, Z, dD+51538, aF)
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
	dZ = m.G35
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
	ej = m.G28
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
	L = Fn628(m, A, am, al, cv)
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
	dU = m.G17
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bA, dV)
	a = m.M
	if dW == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aR = Fn635(m, aQ)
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
	Fn632(m, dr+51270, D, dr+1605)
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
	d1 = Fn818(m, y, r)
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
	d7 = m.G20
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
	ek = m.G35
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
	em = Fn818(m, B, u)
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
	Fn632(m, ar+51270, 699, ar+1605)
	a = m.M
	Fn788(m, P, b+92, b+88, b+84)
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
	ef = m.G17
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, cq, eg)
	a = m.M
	if eh == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	a6 = Fn635(m, a5)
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
	es = m.G20
	bc = base.B2i32(u == es)
	goto W
aV:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto Y
	}
	ew = m.G17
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
	cU = Fn635(m, bd)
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
	eE = m.G28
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
	V = Fn628(m, C, at, as, bg)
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
	Fn667(m, V, bh, bh, bh)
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
func Fn1113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 35235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 102944
	dv = m.G15
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, al+102398, b)
	a = m.M
c:
	dn = m.G1
	Fn956(m, dn+35216, 322, dn+2608)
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
	Fn956(m, c6+35216, c5, c6+2608)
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
	Fn956(m, aU+35216, 332, aU+2608)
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
	dr = Fn1096(m, l3, l1+l2<<2, b+64, b+60, l2, as, dq+35235)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 35235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 102944
	ds = m.G15
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, aj+102398, b+32)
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
	dy = m.G12
	if aY == dy {
		goto ap
	}
	dz = m.G29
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
	dC = m.G12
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
	Fn956(m, c4+35216, af, c4+2608)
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
	dF = m.G30
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = Fn981(m, a7, dG)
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
	m.Env.PyErr_SetString(m, dQ, dO+38869)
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
	dT = m.G17
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, by, dU)
	a = m.M
	if dV == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bz = Fn959(m, aD)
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
	d1 = m.G28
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
	g = Fn966(m, X, bI, bH)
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
	bU = Fn1097(m, x, g)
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
	d8 = m.G28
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
	aq = Fn966(m, Z, b5, b4)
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
	d4 = m.G17
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bY, d5)
	a = m.M
	if d6 == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bZ = Fn959(m, aG)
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
		ec = m.G31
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
	ek = m.G28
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
	Q = Fn966(m, ab, cp, co)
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
	es = m.G28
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
	S = Fn966(m, ad, cH, cG)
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
	eg = m.G17
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, ci, eh)
	a = m.M
	if ei == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	cj = Fn959(m, aJ)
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
	eo = m.G17
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, cA, ep)
	a = m.M
	if eq == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cB = Fn959(m, aM)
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
func Fn2146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ea = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ea
	fn = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[19])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap + 18035
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap + 21592
	ed = m.G15
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, ap+102398, b+48)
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
	Fn1902(m, d8+18017, 801, d8+1577)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL + 18035
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL + 21592
	fk = m.G15
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, aL+102398, b+80)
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
	Fn1902(m, bR+18017, 804, bR+1577)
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
	eh = Fn2040(m, l3, bF, b+112, aT, b+104, l2, ao, eg+18035, aT)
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
	ec = Fn2040(m, l3, bF, b+112, aQ, b+104, l2, ao, eb+18035, aQ)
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
	eo = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[20])))
	aX = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[21])))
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
	eu = m.G28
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
	f = Fn1895(m, S, b0, b1, b2)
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
	ev = m.G12
	if b7 == ev {
		goto aB
	}
	ew = m.G29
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
	eA = m.G12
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
	fb = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[20])))
	bk = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[22])))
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
	fh = m.G28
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
	w = Fn1895(m, ac, du, dt, dv)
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
	Fn1902(m, dT+18017, dQ, dT+1577)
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
	eq = m.G17
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_GivenExceptionMatches(m, bU, er)
	a = m.M
	if es == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bV = Fn1905(m, aX)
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
	Fn1902(m, de+18017, aD, de+1577)
	a = m.M
	df = 0
	dg = aB
	dh = aC
	goto T
aU:
	eF = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[23])))
	eG = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eG)+64))
	if cq == 0 {
		goto aV
	}
	a7 = 806
	eH = m.G1
	eI = m.Env.Py_EnterRecursiveCall(m, eH+10679)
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
	eC = m.G30
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = Fn1927(m, cj, eD)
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
	eN = m.G29
	if cw == eN {
		goto aY
	}
	eO = m.G12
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
	e0 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[20])))
	be = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[24])))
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
	e6 = m.G28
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
	bh = Fn1895(m, u, az, ay, c2)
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
	eL = m.G16
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	m.Env.PyErr_SetString(m, eM, eK+42561)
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
	e7 = Fn2047(m)
	a = m.M
	if e7 != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c8
	db = m.G1
	if t != 0 {
		goto a5
	}
	dc = 21592
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = db + dc
	e8 = m.G35
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, db+44210, b+32)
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
	eR = m.G35
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, eQ+102482, b)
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
	cF = 21592
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cE + cF
	eU = m.G35
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, cE+44210, b+16)
	a = m.M
	bi = ba
	bj = cD
	goto A
bc:
	cF = 102944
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
	eZ = Fn2041(m, eY)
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
	e2 = m.G17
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
	cX = Fn1905(m, be)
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
	dc = 102944
	goto a6
aI:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto ai
	}
	fd = m.G17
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
	do = Fn1905(m, bk)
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
func Fn3503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c0 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c0
	eC = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[26])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 78734
	dc = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aa
	}
	aG = s + 4913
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
	aI = s + 21592
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	dd = m.G15
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, s+102398, b)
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
	Fn3449(m, aL+76424, 46, aL+2393)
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
	Fn3449(m, cU+76424, d, cU+2393)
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
	aE = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[28])))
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
	c2 = Fn3504(m, l3, l1+l2<<2, b+56, b+72, l2, ac, c1+78734)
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
	R = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[27])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 102944
	c5 = m.G15
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, S+102398, b+32)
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
	V = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[27])))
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
	aG = s + 5666
	goto ab
ac:
	aH = 1
	goto ad
ae:
	aI = s + 102944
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
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[29])))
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
	dj = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[30])))
	ai = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[31])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[32])))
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
	dl = m.G17
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, aV, dm)
	a = m.M
	if dn != 0 {
		goto av
	}
	d = 54
	goto a
y:
	aW = Fn3468(m, ai)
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
	dt = m.G28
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
	n = Fn3463(m, E, a5, a6)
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
	bc = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[33])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[30])))
	al = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[31])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[34])))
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
	dA = m.G17
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, bj, dB)
	a = m.M
	if dC != 0 {
		goto aI
	}
	d = 58
	goto a
F:
	bk = Fn3468(m, al)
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
	bp = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[33])))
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
	dM = m.G28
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
	o = Fn3463(m, G, bv, bw)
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
	bD = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[35])))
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
	dR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[30])))
	ao = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[31])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[34])))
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
	dT = m.G17
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, bK, dU)
	a = m.M
	if dV != 0 {
		goto aY
	}
	d = 62
	goto a
M:
	bL = Fn3468(m, ao)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[33])))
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
	d5 = m.G28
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
	p = Fn3463(m, I, bW, bX)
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
	cg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[34])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[36])))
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
	ea = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[30])))
	ar = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[31])))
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
	ec = m.G17
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, cb, ed)
	a = m.M
	if ee != 0 {
		goto bf
	}
	d = 66
	goto a
S:
	cc = Fn3468(m, ar)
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
	ck = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[33])))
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
	eo = m.G28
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
	q = Fn3463(m, K, cq, cr)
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
	cy = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[37])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[27])))
	cF = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[38])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[39])))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(ex)+76))
	if cJ == 0 {
		goto bu
	}
	ey = m.G24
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
	eA = m.G24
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
func Fn3826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, d6, b, bA, bB, aV, aW, bC, aX, bD, aY, bE, d7, bF, d8, bG int32
	var aq, bH, ar, d9, aZ, ea, as, bI, a0, a1, bJ, a2, bK, at, bL, S int32
	var eb, bM, bN, ec, ed, ee, j, ef, bO, au, a3, eg, bP, eh, ei, c int32
	var bQ, bR, bS, ej, ek, G, el, em, d, T, bT, bU, bV, en, eo, U int32
	var V, bW, bX, a4, a5, bY, bZ, B, q, av, aw, ep, eq, ax, b0, b1 int32
	var b2, b3, a6, b4, b5, b6, er, a7, es, W, b7, b8, et, eu, ev, b9 int32
	var i, ca, ew, ex, X, Y, cb, cc, a8, a9, cd, ce, ay, C, r, az int32
	var cf, H, cg, ch, ci, cj, ck, cl, Z, cm, cn, co, cp, cq, ey, ez int32
	var ba, bb, cr, cs, ct, cu, aa, I, cv, cw, cx, cy, cz, cA, cB, cC int32
	var cD, bc, cE, e, J, cF, f, cG, cH, cI, eA, eB, ab, ac, cJ, cK int32
	var bd, be, cL, cM, aA, D, s, aB, cN, aC, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, g, cW, cX, eC, eD, ad, ae, cY, cZ, bf, bg, c0, c1, aD int32
	var E, t, aE, c2, aF, c3, c4, c5, c6, c7, c8, c9, da, db, eE, bh int32
	var eF, af, dc, dd, eG, eH, eI, de, h, bi, ag, eJ, eK, ah, ai, df int32
	var dg, bj, bk, dh, di, aG, u, F, aH, K, dj, dk, dl, dm, dn, do int32
	var aI, dp, aJ, aj, ak, al, am, an, ao, dq, dr, ds, dt, bl, du, dv int32
	var dw, dx, dy, dz, dA, bm, dB, dC, dD, aK, aL, aM, dE, bn, dF, L int32
	var bo, bp, bq, br, bs, bt, v, w, x, y, z, dG, bu, bv, bw, bx int32
	var by, bz, N, O, P, Q, R, dH, k, l, n, o, p, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, A, aN, dS, dT, aO, dU, dV, aP, dW int32
	var dX, dY, aQ, eL, eM, eN, aR, dZ, d0, aS, d1, d2, aT, d3, d4, d5 int32
	var ap int32
	var eO, eP int64
	_, _, _ = eb, ee, eN
	aU = 0
	d6 = m.G0
	b = d6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bA = m.G1
	eO = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eP
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aU {
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto h
	}
	if aV == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 13673
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 21592
	eb = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aj
	}
	bM = S + 4913
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	if l2 < 2 {
		goto al
	}
	bN = 3
am:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bN
	ec = m.G15
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, S+102398, b)
	a = m.M
e:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aS == 0 {
		goto i
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d1 {
		goto i
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d2
	if d2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
i:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aT == 0 {
		goto j
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d3 {
		goto j
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d4
	if d4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
j:
	d5 = m.G1
	Fn3701(m, d5+13659, 254, d5+2189)
	a = m.M
	ap = 0
f:
	m.G0 = b + 96
	return ap
h:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aR == 0 {
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dZ {
		goto e
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d0
	if d0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ + 13673
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ + 21592
	eL = m.G15
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, aQ+102398, b+32)
	a = m.M
	goto h
b:
	ef = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[42])))
	au = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eg = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bP == 0 {
		goto an
	}
	eh = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, a3, bO)
	a = m.M
	c = eh
ao:
	if c == 0 {
		goto ap
	}
	bQ = 0
	bR = Fn3820(m, au, j)
	a = m.M
	if bQ <= bR {
		goto aq
	}
	bu = 261
J:
	bv = 0
	bw = bv
	bx = bv
	by = bu
	bz = bv
K:
	N = 0
	O = bw
	P = bx
	Q = by
	R = bz
c:
	dH = m.G1
	Fn3701(m, dH+13659, Q, dH+2189)
	a = m.M
	k = N
	l = O
	n = P
	o = bQ
	p = R
d:
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dI {
		goto L
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dJ
	if dJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if k == 0 {
		goto k
	}
	dK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dK {
		goto k
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dL
	if dL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dM {
		goto l
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dN
	if dN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if n == 0 {
		goto m
	}
	dO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dO {
		goto m
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dP
	if dP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if l == 0 {
		A = o
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dQ {
		A = o
		goto g
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dR
	if dR != 0 {
		A = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	A = o
g:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aN == 0 {
		goto n
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dS {
		goto n
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dT
	if dT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aO == 0 {
		goto o
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dU {
		goto o
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dV
	if dV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aP == 0 {
		ap = A
		goto f
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dW {
		ap = A
		goto f
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dX
	if dX != 0 {
		ap = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	ap = A
	goto f
E:
	switch l2 + -2 {
	case 0:
		a0 = aU
		goto M
	case 1:
		goto ar
	default:
		goto ai
	}
F:
	d7 = m.G1
	bF = 0
	d8 = Fn3786(m, l3, l1+l2<<2, b+64, b+80, l2, aV, d7+13673, bF)
	a = m.M
	if d8 < bF {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bG != 0 {
		ar = bG
		goto as
	}
	aq = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bH {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bH + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = aq
as:
	if 1 < uint32(l2) {
		j = ar
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if d9 == 0 {
		dY = l2
		goto I
	}
	aZ = l2 + 1
	if aZ == 2 {
		j = ar
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b+80+aZ<<2)))
	if ea == 0 {
		dY = aZ
		goto I
	}
	j = ar
	goto b
G:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bE + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	goto F
H:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bD + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	goto G
ah:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bC {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bC + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	goto H
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bJ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bJ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bK {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bK + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	if a0 != 0 {
		j = a0
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bL + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	j = at
	goto b
ar:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bI {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bI + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	a0 = as
	goto M
aj:
	bM = S + 5666
	goto ak
al:
	bN = 2
	goto am
an:
	ei = m.Env.PyObject_GetAttr(m, a3, bO)
	a = m.M
	c = ei
	goto ao
a:
	dG = m.G1
	Fn3701(m, dG+13659, w, dG+2189)
	a = m.M
	k = v
	l = x
	n = y
	o = 0
	p = z
	goto d
p:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	v = bo
	w = bq
	x = br
	y = bs
	z = bt
	goto a
N:
	dE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dE <= 1073741823 {
		goto aB
	}
	bn = 0
	v = bn
	w = aL
	x = bn
	y = bn
	z = aM
	goto a
O:
	dD = 0
	N = d
	O = dB
	P = dD
	Q = dC
	R = dD
	goto c
q:
	dB = bm
	dC = 266
	goto O
r:
	N = 0
	O = g
	P = f
	Q = 272
	R = e
	goto c
ap:
	dA = m.G1
	Fn3701(m, dA+13659, 260, dA+2189)
	a = m.M
	A = 0
	goto g
aq:
	if bR == 0 {
		goto aC
	}
	bS = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[44])))
	G = Fn3683(m, ek, b+64, 1)
	a = m.M
	if G != 0 {
		goto aD
	}
	bu = 262
	goto J
aE:
	dw = *(*int32)(unsafe.Add(a, uint32(h)))
	if dw <= 1073741823 {
		goto aF
	}
	v = 0
	w = 272
	x = g
	y = f
	z = e
	goto a
aG:
	bl = 0
	du = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < du {
		k = bl
		l = g
		n = f
		o = aI
		p = e
		goto d
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dv
	if dv != 0 {
		k = bl
		l = g
		n = f
		o = aI
		p = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	k = bl
	l = g
	n = f
	o = aI
	p = e
	goto d
P:
	dq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dq {
		goto Q
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dr
	if dr != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Q:
	if ak == 0 {
		v = aj
		w = al
		x = am
		y = an
		z = ao
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ds {
		v = aj
		w = al
		x = am
		y = an
		z = ao
		goto a
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dt
	if dt == 0 {
		bo = aj
		bp = ak
		bq = al
		br = am
		bs = an
		bt = ao
		goto p
	}
	v = aj
	w = al
	x = am
	y = an
	z = ao
	goto a
aC:
	e = m.Env.PyNumber_Remainder(m, j, au)
	a = m.M
	if e != 0 {
		goto aH
	}
	bu = 267
	goto J
aD:
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[43])))
	d = Fn3684(m, G, em)
	a = m.M
	if d == 0 {
		aK = G
		aL = 262
		aM = 0
		goto N
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
	if T == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto R
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bV + 1
aI:
	en = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eo = m.G28
	if en == eo {
		goto aJ
	}
	B = d
	q = 0
	av = b + 68
	aw = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eq
	ax = Fn3687(m, B, av, aw)
	a = m.M
	if q == 0 {
		goto u
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b0 {
		goto u
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	if b1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	b2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b2 {
		goto S
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b3
	if b3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	a6 = 0
	if ax != 0 {
		goto aK
	}
	dB = a6
	dC = 263
	goto O
aJ:
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bW {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bW + 1
aL:
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bX + 1
aM:
	a4 = 2
	a5 = b + 64
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		B = U
		q = V
		av = a5
		aw = a4
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		B = U
		q = V
		av = a5
		aw = a4
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	B = U
	q = V
	av = a5
	aw = a4
	goto t
aK:
	b4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
T:
	b6 = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[46])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[47])))
	es = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, er, a7, es)
	a = m.M
	if W == 0 {
		goto aN
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b7 {
		i = W
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b7 + 1
	i = W
U:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ca + 1
aO:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = m.G28
	if ew == ex {
		goto aP
	}
	ay = b + 68
	C = c
	r = 0
	az = -2147483648
v:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	H = Fn3687(m, C, ay, az)
	a = m.M
	if r == cf {
		goto w
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		goto w
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ch
	if ch != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ci {
		goto V
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cj
	if cj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	if H != 0 {
		goto aQ
	}
	ck = 0
	cm = ck
	cn = ck
aR:
	co = 0
	aJ = i
	aj = d
	ak = cm
	al = 266
	am = cn
	an = co
	ao = co
	goto P
aN:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto aS
	}
	et = m.G17
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_GivenExceptionMatches(m, b8, eu)
	a = m.M
	if ev == 0 {
		bm = a6
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	b9 = Fn3704(m, a7)
	a = m.M
	if b9 == 0 {
		bm = a6
		goto q
	}
	i = b9
	goto U
aP:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cb {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb + 1
aT:
	cc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cc {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cc + 1
aU:
	a8 = 1
	a9 = b + 64
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		ay = a9
		C = X
		r = Y
		az = a8
		goto v
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		ay = a9
		C = X
		r = Y
		az = a8
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ay = a9
	C = X
	r = Y
	az = a8
	goto v
aV:
	cp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cp {
		goto W
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cq
	if cq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
W:
	ey = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ez = m.G28
	if ey == ez {
		goto aW
	}
	aa = i
	I = 0
	cv = b + 68
	cw = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	cx = Fn3687(m, aa, cv, cw)
	a = m.M
	if I == 0 {
		goto x
	}
	cy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cy {
		goto x
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cz
	if cz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	cA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cA {
		goto X
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cB
	if cB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
X:
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cC {
		goto Y
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD
	if cD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Y:
	bc = 0
	if cx == bc {
		bm = bc
		goto q
	}
	cE = 0
	k = d
	l = bc
	n = cE
	o = cx
	p = cE
	goto d
aQ:
	cl = 0
	Z = Fn3827(m, H, au, cl)
	a = m.M
	if Z != 0 {
		goto aV
	}
	cm = H
	cn = cl
	goto aR
aW:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cr {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cr + 1
aY:
	cs = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cs {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cs + 1
aZ:
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ct {
		goto Z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cu
	if cu != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	aa = ba
	I = bb
	cv = b + 64
	cw = 2
	goto aX
aH:
	J = Fn3828(m, j, e)
	a = m.M
	if J == 0 {
		cF = 0
		bw = cF
		bx = cF
		by = 268
		bz = e
		goto K
	}
	f = m.Env.PyNumber_TrueDivide(m, J, j)
	a = m.M
	if f == 0 {
		aK = J
		aL = 268
		aM = e
		goto N
	}
	cG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cG {
		goto aa
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cH
	if cH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aa:
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cI + 1
a0:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = m.G28
	if eA == eB {
		goto a1
	}
	aA = b + 68
	D = c
	s = 0
	aB = -2147483648
y:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aC = Fn3687(m, D, aA, aB)
	a = m.M
	if s == cN {
		goto z
	}
	cO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cO {
		goto z
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cP
	if cP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	cQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cQ {
		goto ab
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cR
	if cR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	if aC != 0 {
		goto a2
	}
	bw = 0
	bx = f
	by = 269
	bz = e
	goto K
a1:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cJ + 1
a3:
	cK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cK {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cK + 1
a4:
	bd = 1
	be = b + 64
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		aA = be
		D = ab
		s = ac
		aB = bd
		goto y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cM
	if cM != 0 {
		aA = be
		D = ab
		s = ac
		aB = bd
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aA = be
	D = ab
	s = ac
	aB = bd
	goto y
a2:
	cS = 0
	cT = 270
	cU = Fn3820(m, aC, f)
	a = m.M
	if !(cS <= cU) {
		N = cS
		O = aC
		P = f
		Q = cT
		R = e
		goto c
	}
	cV = b + 68
	g = aC
	cW = cU
a5:
	if cW == 0 {
		goto a6
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cX + 1
a7:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eD = m.G28
	if eC == eD {
		goto a8
	}
	aD = -2147483648
	E = c
	t = 0
	aE = cV
A:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	aF = Fn3687(m, E, aE, aD)
	a = m.M
	if t == c2 {
		goto B
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c3 {
		goto B
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c4
	if c4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	c5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c5 {
		goto ac
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c6
	if c6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ac:
	if aF != 0 {
		goto a9
	}
	N = 0
	O = g
	P = f
	Q = 271
	R = e
	goto c
a6:
	db = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[46])))
	bh = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[47])))
	eF = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eE, bh, eF)
	a = m.M
	if af == 0 {
		goto ba
	}
	dc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dc {
		h = af
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dc + 1
	h = af
ad:
	bi = 0
	ag = Fn3827(m, g, j, bi)
	a = m.M
	if ag == bi {
		goto aE
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eK = m.G28
	if eJ == eK {
		goto bb
	}
	aG = -2147483647
	u = bi
	F = h
	aH = cV
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	K = Fn3687(m, F, aH, aG)
	a = m.M
	if u == 0 {
		goto D
	}
	dj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dj {
		goto D
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dk
	if dk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	dl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dl {
		goto ae
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dm
	if dm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ae:
	dn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dn {
		goto af
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = do
	if do != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
af:
	if K == 0 {
		goto r
	}
	aI = m.Env.PyNumber_Remainder(m, K, au)
	a = m.M
	if aI != 0 {
		goto aG
	}
	dp = 0
	aJ = K
	aj = dp
	ak = dp
	al = 272
	am = g
	an = f
	ao = e
	goto P
bc:
	N = c9
	O = aF
	P = f
	Q = cT
	R = e
	goto c
a8:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cY {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cY + 1
bd:
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cZ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cZ + 1
be:
	bf = 1
	bg = b + 64
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c0 {
		aD = bf
		E = ad
		t = ae
		aE = bg
		goto A
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c1
	if c1 != 0 {
		aD = bf
		E = ad
		t = ae
		aE = bg
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aD = bf
	E = ad
	t = ae
	aE = bg
	goto A
a9:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c7 {
		goto ag
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c8
	if c8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	c9 = 0
	da = Fn3820(m, aF, f)
	a = m.M
	if c9 <= da {
		g = aF
		cW = da
		goto a5
	}
	goto bc
ba:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bf
	}
	eG = m.G17
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_GivenExceptionMatches(m, dd, eH)
	a = m.M
	if eI == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	de = Fn3704(m, bh)
	a = m.M
	if de == 0 {
		goto r
	}
	h = de
	goto ad
bb:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	df = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < df {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = df + 1
bg:
	dg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dg {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dg + 1
bh:
	bj = 2
	bk = b + 64
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		aG = bj
		u = ai
		F = ah
		aH = bk
		goto C
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	if di != 0 {
		aG = bj
		u = ai
		F = ah
		aH = bk
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aG = bj
	u = ai
	F = ah
	aH = bk
	goto C
aF:
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dx
	dy = 0
	dz = 272
	if dx != 0 {
		v = dy
		w = dz
		x = g
		y = f
		z = e
		goto a
	}
	bo = dy
	bp = h
	bq = dz
	br = g
	bs = f
	bt = e
	goto p
aB:
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dF
	L = 0
	if dF != 0 {
		v = L
		w = aL
		x = L
		y = L
		z = aM
		goto a
	}
	bo = L
	bp = aK
	bq = aL
	br = L
	bs = L
	bt = aM
	goto p
}
func Fn4209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	de = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = de
	eE = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[50])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 31122
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 21592
	do = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto ai
	}
	a3 = K + 4913
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	if l2 < 3 {
		goto ak
	}
	a4 = 4
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, K+102398, b)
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
	Fn4131(m, db+31094, 238, db+1148)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap + 31122
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap + 21592
	eB = m.G15
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, ap+102398, b+64)
	a = m.M
	goto i
b:
	ds = m.G23
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ds == h {
		goto y
	}
	dt = m.G24
	if h == dt {
		goto y
	}
	du = m.G5
	if h != du {
		goto am
	}
y:
	dv = m.G23
	a6 = base.B2i32(h == dv)
an:
	if a6 == 0 {
		goto z
	}
	a7 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[53])))
	aH = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[54])))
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
	dB = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[53])))
	aI = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[55])))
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
	y = Fn4210(m, i, s)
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
	Fn4131(m, cT+31094, ad, cT+1148)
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
	dg = Fn4171(m, l3, l1+l2<<2, b+112, b+96, l2, av, df+31122)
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
	a3 = K + 5666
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cD + 21735
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ew
	ex = m.G15
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, cD+21363, b+32)
	a = m.M
	cE = n
	cF = 240
	goto I
a:
	cC = m.G1
	Fn4131(m, cC+31094, e, cC+1148)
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
	C = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[51])))
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ct {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ct + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[52])))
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
	es = m.G11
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
	eu = m.G35
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	T = Fn4124(m, ev, b+116, -2147483647, cx)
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
	Fn4175(m, T, 0)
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
	dy = m.G17
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, a9, dz)
	a = m.M
	if dA != 0 {
		goto aJ
	}
	e = 239
	goto a
L:
	ba = Fn4137(m, aH)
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
	dD = m.G17
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bd, dE)
	a = m.M
	if dF == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	be = Fn4137(m, aI)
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
	f = Fn4211(m, h, z)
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
	dS = m.G28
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
	c = Fn4124(m, Q, bJ, bK, bL)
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
	dG = m.G23
	if f == dG {
		goto T
	}
	dH = m.G24
	if f == dH {
		goto T
	}
	dI = m.G5
	if f != dI {
		goto aR
	}
T:
	dJ = m.G23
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
	dK = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[53])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[56])))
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
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[57])))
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
	dM = m.G17
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_GivenExceptionMatches(m, bv, dN)
	a = m.M
	if dO != 0 {
		goto aV
	}
	e = 242
	goto a
X:
	bw = Fn4137(m, aJ)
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
	bS = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[58])))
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
	Fn4131(m, cs+31094, w, cs+1148)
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
	bU = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[59])))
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
	u = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[60])))
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b2 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b2 + 1
a5:
	d2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[58])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[59])))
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
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[52])))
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
	d8 = m.G11
	if b9 == d8 {
		goto bc
	}
	d9 = m.G5
	if k != d9 {
		ca = m.G1
		ea = *(*int32)(unsafe.Add(a, uint32(b9)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = ca + 21735
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = ea
		eb = m.G15
		ec = *(*int32)(unsafe.Add(a, uint32(eb)))
		ed = m.Env.PyErr_Format(m, ec, ca+21363, b+48)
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
	ee = m.G31
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	R = Fn4124(m, ef, b+116, -2147483647, cb)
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
	Fn4175(m, R, 0)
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
	ci = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[58])))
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
func Fn5957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dK = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dK
	fl = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[62])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 41781
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 21592
	dN = m.G15
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, aq+102398, b)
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
	Fn5790(m, dI+41748, 213, dI+1713)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 41781
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 21592
	fi = m.G15
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, aH+102398, b+32)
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
	bN = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[63])))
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
	Fn5790(m, dx+41748, aC, dx+1713)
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
	dR = Fn5908(m, l3, bl, b+64, aP, b+56, l2, ap, dQ+41781, aP)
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
	dM = Fn5908(m, l3, bl, b+64, aM, b+56, l2, ap, dL+41781, aM)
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
	dZ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[64])))
	aT = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[65])))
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
	d5 = m.G28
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
	ar = Fn5785(m, T, bE, bF, bG)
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
	d1 = m.G17
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, by, d2)
	a = m.M
	if d3 == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bz = Fn5793(m, aT)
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
	ea = m.G23
	if g == ea {
		goto H
	}
	eb = m.G24
	if g == eb {
		goto H
	}
	ec = m.G5
	if g != ec {
		goto aE
	}
H:
	ed = m.G23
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
	Fn5790(m, dq+41748, ah, dq+1713)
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
	Fn5790(m, dh+41748, au, dh+1713)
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
	ct = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[66])))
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
	cr = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[67])))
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
	p = Fn5913(m, h, u)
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
	cf = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[68])))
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
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[69])))
	bU = 0
	eg = m.G23
	eh = m.Env.PyDict_SetItem(m, j, eg, ef)
	a = m.M
	if eh < bU {
		Y = j
		Z = bU
		aa = U
		goto e
	}
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[70])))
	bV = 0
	ek = m.G24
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
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[70])))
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
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[71])))
	bZ = 0
	er = m.G23
	es = m.Env.PyDict_SetItem(m, o, er, eq)
	a = m.M
	if es < bZ {
		dj = bZ
		goto K
	}
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[72])))
	b0 = 0
	ev = m.G24
	ew = m.Env.PyDict_SetItem(m, o, ev, eu)
	a = m.M
	if ew < b0 {
		dj = b0
		goto K
	}
	b1 = 0
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[73])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[63])))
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
		eK = Fn5798(m, p, q)
		a = m.M
		N = eK
		goto U
	}
aY:
	eL = Fn5799(m, p, q)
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
	eU = m.G23
	if d == eU {
		goto V
	}
	eV = m.G24
	if d == eV {
		goto V
	}
	eW = m.G5
	if d != eW {
		goto aZ
	}
V:
	eX = m.G23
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
	cB = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[74])))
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
	cD = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[75])))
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
	e6 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[77])))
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
	e9 = m.G11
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
	fa = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[64])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[65])))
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
	fg = m.G28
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
	z = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[78])))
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
	fc = m.G17
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, cW, fd)
	a = m.M
	if fe == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cX = Fn5793(m, a2)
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
func Fn6275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eM = *(*int64)(unsafe.Add(a, uint32(de)+uint32(_consts[79])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 64337
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 102944
	dn = m.G15
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, ai+102398, b)
	a = m.M
b:
	da = m.G1
	Fn6151(m, da+64244, 109, da+1275)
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
	Fn6151(m, cM+64244, q, cM+1275)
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
	aP = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[80])))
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
	dg = Fn6255(m, l3, l1+l2<<2, b+64, b+52, l2, as, df+64337)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 64337
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 102944
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, ag+102398, b+32)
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
	Fn6151(m, c3+64244, aq, c3+1275)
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
	Fn6151(m, cU+64244, ap, cU+1275)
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
	dr = m.G25
	ds = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[81])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[80])))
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
	dy = m.G22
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
	du = m.G25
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
	a7 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[80])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[82])))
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
	bc = Fn6266(m, t, v)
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
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[88])))
	i = Fn6147(m, dP)
	a = m.M
	if i == 0 {
		q = L
		goto a
	}
	dQ = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[82])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[83])))
	aC = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[84])))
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
	bH = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[85])))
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
	dU = m.G11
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
	d7 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	N = Fn6268(m, b+64, d9+46, bo<<25>>31+int32(uint32(bo)>>2)&7)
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
	dV = m.G25
	if aw != dV {
		goto aK
	}
	dW = m.G25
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
	dZ = m.G22
	if aw == dZ {
		d0 = m.G22
		d1 = *(*int32)(unsafe.Add(a, uint32(d0)+44))
		d2 = m.T0[d1].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aj = d2
		goto J
	}
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[91])))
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
	eb = m.G28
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
	P = Fn6158(m, O, bv, bw)
	a = m.M
	Fn6137(m, aA)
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
	Fn6192(m, P, aB, aB, aB)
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
	ee = m.G17
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, bF, ef)
	a = m.M
	if eg != 0 {
		goto aP
	}
	q = 113
	goto a
O:
	bG = Fn6162(m, aC)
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
	el = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = el
	em = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[87])))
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
	eo = m.G28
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
	h = Fn6158(m, S, bV, bW)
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
	ep = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[83])))
	aG = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[84])))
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
	b7 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[92])))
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
	Fn6151(m, cL+64244, cJ, cL+1275)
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
	er = m.G17
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_GivenExceptionMatches(m, b5, es)
	a = m.M
	if et == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	b6 = Fn6162(m, aG)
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
	ey = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[87])))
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
	eB = m.G28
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
	p = Fn6158(m, V, cl, cm)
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
	ct = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[93])))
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
	eH = m.G12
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
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[94])))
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
func Fn6843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, L, aI, q, N, A, O, B, P, aJ, aK, C, Q, D, R int32
	var r, aL, aM, aN, aO, aP, S, E, F, T, aQ, U, V, G, g, h int32
	var aR, aS, aT, aU, W, X, k, aV, H, aW, l, Y, Z, aX, aY, aZ int32
	var aa, d, a0, ab, a1, ac, a2, a3, c, s, ad, a4, ae, a5, af, a6 int32
	var a7, i, a8, a9, I, J, ag, ah, ai, aj, n, ak, j, al, ba, e int32
	var am, an, ao, ap, aq, ar, bb, bc, t, u, as, at, au, av, aw, K int32
	var ax, f, v, ay, az, w, aA, aB, o, x, bd, be, bf, y, aC, aD int32
	var z, aE, aF, aG, p int32
	var bg int64
	_, _ = aN, bf
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	L = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	bg = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	if l3 == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto l
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 4475
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21592
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, r+102398, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aG = m.G1
	Fn6706(m, aG+4425, 246, aG+1201)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 4475
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21592
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, x+102398, b+32)
	a = m.M
	goto c
w:
	o = g + 2
	goto b
x:
	o = g + 3
	goto b
f:
	X = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aV = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[97])))
	H = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[98])))
	aW = *(*int32)(unsafe.Add(a, uint32(H)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aV, H, aW)
	a = m.M
	if l == 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		d = l
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
	d = l
n:
	a0 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[99])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if ac == 0 {
		goto z
	}
	a2 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, d, ab)
	a = m.M
	c = a2
A:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto B
	}
	if 1073741823 < s {
		goto o
	}
	ad = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	a4 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[100])))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if af == 0 {
		goto C
	}
	a6 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, k, ae)
	a = m.M
	i = a6
D:
	if i == 0 {
		goto E
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G28
	if a8 == a9 {
		goto F
	}
	n = c
	ak = b + 64 | 4
	j = 0
	al = -2147483645
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	ba = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	e = Fn6733(m, n, ak, al)
	a = m.M
	if j == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if e == 0 {
		goto a
	}
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[101])))
	t = m.Env.PyUnicode_Join(m, bc, e)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if t == 0 {
		goto H
	}
	if 1073741823 < u {
		f = t
		goto i
	}
	as = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		f = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = t
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		p = f
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		p = f
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = f
	goto e
r:
	S = (2 - l2) & 3
	if S == 0 {
		G = l2
		goto I
	}
	E = l2
	F = b + 56 + l2<<2
	T = S
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if aQ == 0 {
		o = E
		goto b
	}
	U = E + 1
	V = T + -1
	if V != 0 {
		E = U
		F = F + 4
		T = V
		goto J
	}
	G = U
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = G
	h = b + 56 + G<<2
K:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if aR == 0 {
		o = g
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aS != 0 {
		goto L
	}
	o = g + 1
	goto b
t:
	aO = m.G1
	aP = Fn6815(m, l3, N, b+64, b+56, l2, q, aO+4475)
	a = m.M
	if aP < 0 {
		goto c
	}
	goto r
l:
	if l2 != 2 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto f
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aJ = m.G1
	aK = Fn6815(m, l3, N, b+64, b+56, l2, q, aJ+4475)
	a = m.M
	if aK < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
u:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto m
L:
	aT = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aT == 0 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aU == 0 {
		goto x
	}
	W = g + 4
	if W != 2 {
		g = W
		h = h + 16
		goto K
	}
	goto f
a:
	ax = m.G1
	Fn6706(m, ax+4425, 247, ax+1201)
	a = m.M
	f = 0
	goto i
y:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto Q
	}
	aX = m.G17
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, Z, aY)
	a = m.M
	if aZ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	aa = Fn6749(m, H)
	a = m.M
	if aa == 0 {
		goto a
	}
	d = aa
	goto n
z:
	a3 = m.Env.PyObject_GetAttr(m, d, ab)
	a = m.M
	c = a3
	goto A
k:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto a
E:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto a
	}
	K = c
	goto k
B:
	if 1073741823 < s {
		goto a
	}
	au = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au == 0 {
		K = d
		goto k
	}
	goto a
C:
	a7 = m.Env.PyObject_GetAttr(m, k, ae)
	a = m.M
	i = a7
	goto D
F:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
R:
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
S:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	n = I
	ak = b + 64
	j = J
	al = 4
	goto G
H:
	if 1073741823 < u {
		goto a
	}
	at = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at == 0 {
		K = e
		goto k
	}
	goto a
	goto a
}
func Fn9475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dw, b, az, aW, dx, aX, ac, aY, d, dy, aA, dz, H, aZ, a0, dA int32
	var dB, dC, a1, n, dD, a2, dE, dF, dG, dH, a3, dI, dJ, dK, dL, a4 int32
	var dM, dN, dO, dP, a5, dQ, dR, dS, dT, a6, dU, dV, dW, dX, dY, ad int32
	var aB, a7, a8, a9, ba, bb, I, bc, bd, dZ, d0, d1, d2, ae, be, bf int32
	var bg, bh, bi, c, bj, bk, d3, d4, bl, bm, aC, bn, d5, bo, af, bp int32
	var bq, J, d6, d7, d8, d9, aD, br, bs, bt, bu, ea, eb, ec, bv, ag int32
	var bw, K, bx, L, N, by, i, bz, aE, bA, bB, aF, ed, aG, B, O int32
	var bC, bD, bE, aH, ee, bF, bG, ef, eg, eh, bH, ei, ej, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, P, l, Q, bR, ah, bS, bT, bU, ai, ek int32
	var aI, z, el, bV, aJ, bW, aK, bX, em, C, q, r, bY, bZ, en, aL int32
	var eo, R, b0, b1, ep, eq, er, b2, s, es, b3, et, b4, eu, ev, o int32
	var b5, b6, ew, ex, aj, ak, b7, b8, b9, ca, D, S, cb, cc, T, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, aM, cr, ey int32
	var U, al, cs, ct, p, cu, am, cv, cw, cx, cy, cz, an, cA, cB, v int32
	var cC, ez, ao, A, w, eA, cD, eB, eC, eD, eE, eF, aN, cE, aO, cF int32
	var eG, cG, aP, cH, eH, eI, aQ, ap, eJ, aR, eK, V, cI, cJ, eL, eM int32
	var eN, cK, t, eO, cL, eP, cM, eQ, eR, u, cN, cO, cP, eS, eT, aS int32
	var aT, cQ, cR, cS, cT, E, W, cU, cV, eU, aq, cW, cX, cY, cZ, c0 int32
	var c1, c2, F, ar, as, eV, eW, at, c3, c4, c5, c6, c7, c8, au, j int32
	var k, c9, av, da, db, dc, dd, X, de, df, aU, dg, aV, e, f, g int32
	var h, aw, dh, di, x, Y, Z, y, ax, dj, dk, dl, dm, ay, dn, do int32
	var dp, dq, dr, aa, G, ds, dt, du, dv, ab int32
	var eX int64
	_, _, _, _, _, _, _, _, _ = dG, dK, dO, dS, dW, d9, ec, eh, eW
	dw = m.G0
	b = dw - 176
	m.G0 = b
	if l2 == 0 {
		goto F
	}
	az = 0
	aW = m.Env.PyDict_Size(m, l2)
	a = m.M
	if aW < az {
		ab = az
		goto d
	}
	if aW == 0 {
		goto F
	}
	dx = m.G1
	Fn9415(m, dx+32273, l2)
	a = m.M
	ab = az
d:
	m.G0 = b + 176
	return ab
F:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aX {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aX + 1
ad:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ac
	aY = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dy = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[102])))
	aA = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[103])))
	dz = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aA, dz)
	a = m.M
	if H == ac {
		goto ae
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		n = H
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ + 1
	n = H
G:
	dD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dD != 0 {
		goto af
	}
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 30548
	dE = m.G18
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, a2+55644, b)
	a = m.M
e:
	dg = 0
	e = n
	f = dg
	g = 745
	h = dg
a:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aw == 0 {
		x = e
		Y = f
		Z = g
		y = h
		goto f
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dh {
		x = e
		Y = f
		Z = g
		y = h
		goto f
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = di
	if di != 0 {
		x = e
		Y = f
		Z = g
		y = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	x = e
	Y = f
	Z = g
	y = h
f:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ax == 0 {
		goto i
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dj {
		goto i
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dk
	if dk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
i:
	if x == 0 {
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dl {
		goto j
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dm
	if dm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ay == 0 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dn {
		goto k
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = do
	if do != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	dp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dp {
		goto l
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dq
	if dq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	dr = m.G1
	Fn9284(m, dr+32250, Z, dr+2460)
	a = m.M
	aa = 0
	G = Y
H:
	if G == 0 {
		goto m
	}
	ds = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ds {
		goto m
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dt
	if dt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	du = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < du {
		ab = aa
		goto d
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = dv
	if dv != 0 {
		ab = aa
		goto d
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	ab = aa
	goto d
n:
	aV = 0
	e = aV
	f = aV
	g = 745
	h = aV
	goto a
ae:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto ag
	}
	dA = m.G17
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, a0, dB)
	a = m.M
	if dC == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	a1 = Fn9297(m, aA)
	a = m.M
	if a1 == 0 {
		goto n
	}
	n = a1
	goto G
af:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dH == 0 {
		a3 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3 + 3568
		dI = m.G18
		dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
		dK = m.Env.PyErr_Format(m, dJ, a3+55644, b+16)
		a = m.M
		goto e
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if dL == 0 {
		a4 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 3545
		dM = m.G18
		dN = *(*int32)(unsafe.Add(a, uint32(dM)))
		dO = m.Env.PyErr_Format(m, dN, a4+55644, b+32)
		a = m.M
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if dP == 0 {
		a5 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5 + 17556
		dQ = m.G18
		dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
		dS = m.Env.PyErr_Format(m, dR, a5+55644, b+48)
		a = m.M
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if dT == 0 {
		a6 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6 + 54824
		dU = m.G18
		dV = *(*int32)(unsafe.Add(a, uint32(dU)))
		dW = m.Env.PyErr_Format(m, dV, a6+55644, b+64)
		a = m.M
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dY = m.G28
	if dX == dY {
		goto ah
	}
	bb = 0
	I = n
	bc = b + 128 | 4
	bd = -2147483643
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bb
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d0
	eX = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dZ
	d2 = Fn9278(m, I, bc, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d2
	ae = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ae == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto aj
	}
	bj = 0
	x = bj
	Y = bg
	Z = 745
	y = bj
	goto f
ah:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ad
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a7 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a7 + 1
ak:
	a8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a8 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a8 + 1
al:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	bb = ad
	I = aB
	bc = b + 128
	bd = 6
	goto ai
aj:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d3 = m.G29
	if bk == d3 {
		goto am
	}
	d4 = m.G12
	if bk != d4 {
		goto an
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bl != 2 {
		J = bl
		goto K
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bn {
		bo = bm
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bn + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bo = d5
ao:
	af = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bp {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bp + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = af
	L = aC
	N = af
L:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by <= 1073741823 {
		goto aq
	}
	P = L
	l = N
	Q = b + 172
g:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = bR
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	if ah == bR {
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bS {
		goto p
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bT
	if bT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	bU = b + 132
	ai = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	aI = ek
ar:
	z = *(*int32)(unsafe.Add(a, uint32(aI)))
	if z == 0 {
		goto as
	}
	el = m.G5
	if z != el {
		goto at
	}
as:
	bV = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bV != 0 {
		aI = bV
		goto ar
	}
	aJ = 0
	C = aJ
	q = aJ
	r = aJ
au:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bY
	bZ = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[102])))
	aL = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[104])))
	eo = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, en, aL, eo)
	a = m.M
	if R == bY {
		goto av
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b0 {
		s = R
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b0 + 1
	s = R
M:
	es = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[105])))
	et = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if b4 == 0 {
		goto aw
	}
	eu = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, s, b3)
	a = m.M
	o = eu
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o
	if o == 0 {
		p = s
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b5 {
		goto N
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b6
	if b6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	ew = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ex = m.G28
	if ew == ex {
		goto ay
	}
	D = 0
	S = o
	cb = bU
	cc = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	T = Fn9278(m, S, cb, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	if D == 0 {
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cd {
		goto q
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ce
	if ce != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cf {
		goto O
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cg
	if cg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
O:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ch
	if T == ch {
		goto aA
	}
	ci = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ci {
		goto P
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cj
	if cj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
P:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ck
	if q == ck {
		goto r
	}
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cl {
		goto r
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cm
	if cm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if C == 0 {
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cn {
		goto s
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = co
	if co != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	if r == 0 {
		goto t
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto t
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cr {
		aa = aM
		G = l
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cr + 1
	ey = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = ey
	G = l
	goto H
u:
	e = B
	f = 0
	g = bz
	h = aU
	goto a
Q:
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	P = bO
	l = bP
	Q = bQ
	goto g
aq:
	bL = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	bM = b + 172
	if bL != 0 {
		P = L
		l = N
		Q = bM
		goto g
	}
	bN = c
	bO = L
	bP = N
	bQ = bM
	goto Q
an:
	i = m.Env.PyObject_GetIter(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = i
	bz = 745
	if i != 0 {
		goto aB
	}
	aE = 0
	e = aE
	f = aE
	g = bz
	h = aE
	goto a
aC:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bw {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bw + 1
aD:
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = K
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		L = ag
		N = K
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bx + 1
	L = ag
	N = K
	goto L
K:
	if J < 3 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	d6 = m.G1
	d7 = m.G35
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, d6+102482, b+80)
	a = m.M
	goto n
am:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bq == 2 {
		goto aC
	}
	J = bq
	goto K
aE:
	aD = 0
	br = 745
	if !(aD <= J) {
		bs = 0
		e = bs
		f = bs
		g = br
		h = aD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	bt = m.G1
	if J == 1 {
		goto aF
	}
	bu = 21592
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt + bu
	ea = m.G35
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, bt+44210, b+96)
	a = m.M
	bv = 0
	e = bv
	f = bv
	g = br
	h = aD
	goto a
aF:
	bu = 102944
	goto aG
aB:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto R
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aF
	ed = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ed)+112))
	B = m.T0[aG].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if B == aF {
		bC = aF
		goto aH
	}
	O = m.T0[aG].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = O
	if O != 0 {
		goto aI
	}
	bC = 1
aH:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto S
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aH
	ee = Fn9451(m)
	a = m.M
	if ee != 0 {
		aU = aH
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	bF = m.G1
	if B != 0 {
		goto aJ
	}
	bG = 21592
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bF + bG
	ef = m.G35
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, bF+44210, b+112)
	a = m.M
	aU = aH
	goto u
aI:
	bH = 0
	ei = m.T0[aG].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ej = Fn9450(m, ei, 2)
	a = m.M
	if ej < bH {
		aU = bH
		goto u
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if bI <= 1073741823 {
		goto aL
	}
	P = B
	l = O
	Q = b + 164
	goto g
aJ:
	bG = 102944
	goto aK
aL:
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	bK = b + 164
	if bJ == 0 {
		bN = i
		bO = B
		bP = O
		bQ = bK
		goto Q
	}
	P = B
	l = O
	Q = bK
	goto g
at:
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bW {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bW + 1
aM:
	aK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bX {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bX + 1
aN:
	em = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	C = z
	q = aK
	r = em
	goto au
c:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cu
	am = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if am == cu {
		goto v
	}
	cv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cv {
		goto v
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cw
	if cw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cx
	if p == cx {
		goto w
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		goto w
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cz
	if cz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	an = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if an == 0 {
		goto x
	}
	cA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cA {
		goto x
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cB
	if cB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
x:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = v
	cC = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	ez = m.G66
	ao = 747
	if cC == v {
		j = ao
		k = v
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	w = *(*int32)(unsafe.Add(a, uint32(ez)))
	if A == w {
		goto y
	}
	eA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(eA)+84))
	if cD&67108864 == 0 {
		goto aO
	}
	eB = Fn9302(m, A, w)
	a = m.M
	aQ = eB
T:
	if aQ == 0 {
		j = ao
		k = v
		goto b
	}
y:
	ap = m.G1
	Fn9284(m, ap+32250, 747, ap+2460)
	a = m.M
	Fn9285(m, ai, b+172, b+164, b+168)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[102])))
	aR = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[104])))
	eK = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, aR, eK)
	a = m.M
	if V == 0 {
		goto aP
	}
	cI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cI {
		t = V
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cI + 1
	t = V
U:
	eO = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[106])))
	eP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if cM == 0 {
		goto aQ
	}
	eQ = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, t, cL)
	a = m.M
	u = eQ
aR:
	cN = 749
	if u != 0 {
		goto aS
	}
	j = cN
	k = t
b:
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	av = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = C
	if av == 0 {
		goto z
	}
	da = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < da {
		goto z
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = db
	if db != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
z:
	if q == 0 {
		goto A
	}
	dc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dc {
		goto A
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dd
	if dd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	X = 0
	if r == X {
		e = X
		f = l
		g = j
		h = k
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < de {
		e = X
		f = l
		g = j
		h = k
		goto a
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = df
	if df != 0 {
		e = X
		f = l
		g = j
		h = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = X
	f = l
	g = j
	h = k
	goto a
av:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto V
	}
	ep = m.G17
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, b1, eq)
	a = m.M
	if er != 0 {
		goto aT
	}
	p = 0
	goto c
V:
	b2 = Fn9297(m, aL)
	a = m.M
	if b2 != 0 {
		s = b2
		goto M
	}
	p = 0
	goto c
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aw:
	ev = m.Env.PyObject_GetAttr(m, s, b3)
	a = m.M
	o = ev
	goto ax
ay:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b7 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b7 + 1
aU:
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b8 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b8 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ak
	b9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b9 {
		goto W
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ca
	if ca != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	D = aj
	S = ak
	cb = b + 128
	cc = 2
	goto az
aA:
	U = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if al == U {
		p = U
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cs {
		p = U
		goto c
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ct
	if ct != 0 {
		p = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	p = U
	goto c
aO:
	eC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+84))
	if -1 < eD {
		goto h
	}
	if -1 < cD {
		goto h
	}
	eE = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if eE&1073741824 == 0 {
		goto h
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if eF&64 == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)+172))
	if aN == 0 {
		goto aW
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if cE < 1 {
		j = ao
		k = v
		goto b
	}
	aO = aN + 16
	cF = cE
aX:
	eG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if eG == w {
		goto y
	}
	cG = cF + -1
	if cG == 0 {
		j = ao
		k = v
		goto b
	}
	aO = aO + 4
	cF = cG
	goto aX
h:
	eI = m.Env.PyErr_GivenExceptionMatches(m, A, w)
	a = m.M
	aQ = eI
	goto T
aW:
	aP = A
aY:
	if aP == 0 {
		goto aZ
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	if cH != w {
		aP = cH
		goto aY
	}
	goto y
aZ:
	eH = m.G20
	aQ = base.B2i32(w == eH)
	goto T
aP:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto X
	}
	eL = m.G17
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, cJ, eM)
	a = m.M
	if eN != 0 {
		goto a0
	}
	j = 749
	k = v
	goto b
X:
	cK = Fn9297(m, aR)
	a = m.M
	if cK != 0 {
		t = cK
		goto U
	}
	j = 749
	k = v
	goto b
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
aQ:
	eR = m.Env.PyObject_GetAttr(m, t, cL)
	a = m.M
	u = eR
	goto aR
aS:
	cO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cO {
		goto Y
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cP
	if cP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	eS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eT = m.G28
	if eS == eT {
		goto a1
	}
	E = 0
	W = u
	cU = -2147483647
	cV = bU
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	eU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eU
	aq = Fn9278(m, W, cV, cU)
	a = m.M
	if E == 0 {
		goto B
	}
	cW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cW {
		goto B
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cX
	if cX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cY {
		goto Z
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cZ
	if cZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Z:
	if aq != 0 {
		goto a3
	}
	j = cN
	k = 0
	goto b
a1:
	aS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cQ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cQ + 1
a4:
	cR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cR {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cR + 1
a5:
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cS {
		goto aa
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cT
	if cT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	E = aT
	W = aS
	cU = 2
	cV = b + 128
	goto a2
a3:
	c0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c0 {
		goto ab
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c1
	if c1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ab:
	c2 = m.Env.PyThreadState_Get(m)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+172))
	as = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if as == 0 {
		goto ac
	}
	eV = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if eV == F {
		goto ac
	}
	eW = m.Env.PyException_SetTraceback(m, as, F)
	a = m.M
ac:
	at = *(*int32)(unsafe.Add(a, uint32(c2)+88))
	*(*int32)(unsafe.Add(a, uint32(c2)+88)) = as
	if at == 0 {
		goto C
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c3 {
		goto C
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c4
	if c4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
C:
	if ar == 0 {
		goto D
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c5 {
		goto D
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c6
	if c6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
D:
	if F == 0 {
		goto E
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c7 {
		goto E
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c8
	if c8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = au
	j = 750
	k = au
	goto b
}
func Fn9868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dq = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dq
	eS = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[108])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 3028
	dC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto af
	}
	bh = P + 4913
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
	bj = P + 21592
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj
	dD = m.G15
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, P+102398, b)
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
	Fn9710(m, bm+3008, 403, bm+2355)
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
	Fn9710(m, eR+3008, k, l)
	a = m.M
	T = g
	U = 0
	F = h
	V = i
	W = j
	goto o
al:
	dG = m.G23
	if s == dG {
		goto N
	}
	dH = m.G24
	if s == dH {
		goto N
	}
	dI = m.G5
	if s != dI {
		goto am
	}
N:
	dJ = m.G23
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
	dK = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dK
	bu = 414
	dL = m.G6
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	X = Fn9722(m, dM, b+60, -2147483647)
	a = m.M
	if X != 0 {
		goto ap
	}
	g = 0
	h = b
	i = n
	j = bs
	k = bu
	l = bt + 2355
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
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[110])))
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
	l = dB + 2355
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
	ds = Fn9802(m, l3, l1+l2<<2, b+56, aH, b+72, l2, aE, dr+3028, aH)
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
	ad = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[111])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 3028
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 102944
	dv = m.G15
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, ae+102398, b+32)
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
	ah = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[111])))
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
	bh = P + 5666
	goto ag
ah:
	bi = 1
	goto ai
aj:
	bj = P + 102944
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
	l = eP + 2355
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
	bA = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[112])))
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
	l = dT + 2355
	goto a
ap:
	bv = 0
	Fn9836(m, X, bv)
	a = m.M
	dN = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(X)))
	if !(bw <= 1073741823) {
		g = 0
		h = b
		i = n
		j = bv
		k = bu
		l = dN + 2355
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bx
	dO = m.G1
	by = dO + 2355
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
	dV = m.G24
	dW = m.G23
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
	dc = dZ + 2355
	goto R
S:
	if bE == 0 {
		goto T
	}
	bF = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[113])))
	bG = Fn9869(m, c, d0)
	a = m.M
	if 0 <= bG {
		goto aF
	}
	dc = bF + 2355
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
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[114])))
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
	w = eD + 2355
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
	D = ex + 2355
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
	d = Fn9822(m, e, bH, bH)
	a = m.M
	if d == 0 {
		g = o
		h = f
		i = c
		j = e
		k = 417
		l = d1 + 2355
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
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[115])))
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
	al = d7 + 2355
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
	d8 = m.G25
	d9 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[111])))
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
	D = ej + 2355
	goto e
a6:
	eg = m.G22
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
	ec = m.G25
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
	em = Fn9727(m, J, B)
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
	D = er + 2355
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
	et = m.G20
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
	eE = m.G35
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
	eG = Fn9727(m, O, E)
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
	eM = m.G20
	a1 = base.B2i32(E == eM)
	goto ab
aB:
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c9
	eQ = m.G1
	da = eQ + 2355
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
func Fn9952(m *base.Module, l0 int32, l1 int32) int32 {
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
	a3 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[116])))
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
	Fn9710(m, dC+43579, t, dC+2355)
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
	dK = m.G23
	if k == dK {
		goto q
	}
	dL = m.G24
	if k == dL {
		goto q
	}
	dM = m.G5
	if k != dM {
		goto ak
	}
q:
	dN = m.G23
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
	Fn9710(m, dB+43579, aC, dB+2355)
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
	dP = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[117])))
	aE = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[118])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[119])))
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
	Fn9710(m, dv+43579, g, dv+2355)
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
	eP = m.G11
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
	e1 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	e3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(r)+16))
	L = Fn9820(m, c+20, 3, e3+21, cm<<25>>31+int32(uint32(cm)>>2)&7)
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
	eI = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[117])))
	aK = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[122])))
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
	eO = m.G28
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
	cf = Fn9722(m, ai, cd, cc)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[119])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[117])))
	aH = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[118])))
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
	bm = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[123])))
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
	dS = m.G17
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
	aF = Fn9729(m, aE)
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
	d0 = m.G17
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, bk, d1)
	a = m.M
	if d2 != 0 {
		goto aI
	}
	t = 1418
	goto c
H:
	bl = Fn9729(m, aH)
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
	d8 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[117])))
	aI = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[118])))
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
	bw = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[123])))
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
	ea = m.G17
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, bu, eb)
	a = m.M
	if ec != 0 {
		goto aN
	}
	t = 1419
	goto c
L:
	bv = Fn9729(m, aI)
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
	bE = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[119])))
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
	bG = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[124])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[119])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[125])))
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
	eK = m.G17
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
	b7 = Fn9729(m, aK)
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
	eQ = m.G25
	if aN != eQ {
		goto a3
	}
	eR = m.G25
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
	eU = m.G22
	if aN == eU {
		eV = m.G22
		eW = *(*int32)(unsafe.Add(a, uint32(eV)+44))
		eX = m.T0[eW].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		an = eX
		goto R
	}
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[126])))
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
	e4 = m.G23
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	e5 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[127])))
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
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[128])))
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
	e8 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[117])))
	aP = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[129])))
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
	cB = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[116])))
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
	fa = m.G17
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
	cA = Fn9729(m, aP)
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
	cE = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[130])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[131])))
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
	fq = m.G28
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
	z = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[132])))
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
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[133])))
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
		Fn9710(m, c9+43579, 1438, c9+2355)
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
