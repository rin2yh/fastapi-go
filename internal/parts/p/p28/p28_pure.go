//go:build !arm64 && !amd64

package p28

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p27"
	"math"
	"unsafe"
)

func Fn716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var co, b, d, f, ax, A, B, ay, az, aA, e, cp, g, C, cq, D int32
	var cr, c, cs, ct, cu, cv, cw, cx, cy, cz, aa, aB, aC, aD, ab, aE int32
	var ac, E, ad, s, aF, w, t, aG, aH, ae, af, ag, ah, ai, aI, aJ int32
	var h, aK, cA, aL, aM, cB, cC, aN, cD, aO, cE, aP, cF, cG, cH, cI int32
	var cJ, aQ, aj, aR, aS, cK, cL, aT, F, G, aU, aV, aW, aX, aY, aZ int32
	var H, I, a0, a1, a2, a3, a4, cM, cN, a5, cO, cP, a6, j, cQ, cR int32
	var u, cS, J, ak, al, a7, i, a8, cT, a9, ba, cU, cV, bb, cW, bc int32
	var cX, bd, cY, cZ, c0, c1, c2, be, am, bf, bg, c3, c4, bh, K, L int32
	var bi, bj, bk, bl, bm, bn, N, O, bo, bp, bq, br, bs, bt, bu, bv int32
	var P, k, v, c5, c6, an, c7, Q, c8, n, ao, bw, c9, bx, ap, da int32
	var db, dc, dd, de, x, df, l, o, by, p, y, dg, aq, dh, R, di int32
	var q, ar, bz, dj, bA, as, dk, dl, dm, dn, do, z, dp, dq, dr, bB int32
	var bC, ds, bD, dt, bE, du, bF, dv, dw, dx, dy, dz, bG, at, bH, bI int32
	var dA, S, T, bJ, bK, bL, bM, bN, au, av, bO, r, bP, dB, dC, dD int32
	var bQ, dE, bR, dF, bS, dG, dH, dI, dJ, dK, bT, aw, bU, bV, dL, bW int32
	var bX, U, V, bY, bZ, b0, b1, b2, b3, b4, b5, dM, b6, W, X, b7 int32
	var b8, b9, ca, cb, cc, Y, cd, ce, cf, cg, ch, ci, cj int32
	var Z, ck, cl, dN, dO, dP, dQ, dR, cm, cn, dS, dT, dU, dV, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int64
	var ee, ef, eg, eh, ei, ej int64
	co = m.G0
	b = co - 112
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ax + 1
M:
	A = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if B == 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741824 <= ay {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ay + 1
q:
	if A == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = az + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cp != aA {
		goto N
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(g) <= uint32(e) {
		goto O
	}
	C = 0
	cq = m.G1
	D = cq + 492992
	cr = m.G0
	c = cr - 32
	m.G0 = c
	if uint32(e) < uint32(C) {
		goto P
	}
	if uint32(e) < uint32(g) {
		goto Q
	}
	cs = m.G2
	Z = base.I64_extend_i32_u(cs+32) << 32
	if uint32(C) <= uint32(g) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Z | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z | base.I64_extend_i32_u(c+8)
	ct = m.G1
	Fn217(m, ct+1206, c+16, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 112
	return
a:
	Fn411(m, b+8)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto b
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if cj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
s:
	if u != 0 {
		goto S
	}
	l = 0
h:
	if uint32(f) <= uint32(l) {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+l<<2+16)))
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = by + 1
T:
	p = m.Env.Malloc(m, int32(39))
	a = m.M
	if p == 0 {
		goto U
	}
	y = m.G1
	d6 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(p)+31)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(p))) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 167503724544
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -4294967257
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if dg == 0 {
		goto V
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	dh = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if aq != dh {
		goto t
	}
	R = l3 + 144
	di = m.G0
	q = di - 16
	m.G0 = q
	ar = 4
	bz = *(*int32)(unsafe.Add(a, uint32(R)))
	dj = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bA = bz << 1
	if uint32(ar) < uint32(bA) {
		goto W
	}
	as = ar
X:
	Fn259(m, q+ar, bz, dj, as, 4, 36)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dk != 1 {
		goto Y
	}
	dl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, dl, dm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	cO = m.G1
	cP = m.G0
	a6 = 32
	j = cP - a6
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	cQ = m.G2
	cn = base.I64_extend_i32_u(cQ+a6) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cn | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cn | base.I64_extend_i32_u(j+12)
	cR = m.G1
	Fn217(m, cR+1375, j+16, cO+492976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	if f == e {
		u = f
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	cM = m.G2
	cm = base.I64_extend_i32_u(cM+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cm | base.I64_extend_i32_u(b+4)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cm | base.I64_extend_i32_u(b+100)
	cN = m.G1
	Fn214(m, b+60, cN+718, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	a5 = b + 56
	Fn548(m, l0+8, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn422(m, a5)
	a = m.M
	goto a
O:
	if uint32(e) <= uint32(g) {
		goto Z
	}
	aa = f + 1
	aB = aa - e
	if uint32(aa) < uint32(aB) {
		goto ab
	}
	aC = aB
ac:
	if uint32(e) < uint32(aa) {
		goto ad
	}
	aD = 0
ae:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = 2
	ac = ab + g<<(uint(aE)%32)
	E = 0
	ad = d + 16
	s = ac + 4
	aF = 1
	w = aD
	t = ab
af:
	if aF == 2 {
		aH = t
		goto u
	}
	aG = 1
	if t == 0 {
		goto v
	}
	if t == ac {
		goto v
	}
	ae = s
	af = aG
	ag = w
	ah = t + 4
	ai = t
w:
	if f != E {
		goto ag
	}
ah:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	Fn411(m, b+8)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
N:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if cz == 1 {
		goto aa
	}
	u = e
	goto s
R:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Z | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z | base.I64_extend_i32_u(c+8)
	cy = m.G1
	Fn217(m, cy+1881, c+16, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	cw = m.G2
	cl = base.I64_extend_i32_u(cw+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cl | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cl | base.I64_extend_i32_u(c+8)
	cx = m.G1
	Fn217(m, cx+1881, c+16, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	cu = m.G2
	ck = base.I64_extend_i32_u(cu+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ck | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ck | base.I64_extend_i32_u(c+8)
	cv = m.G1
	Fn217(m, cv+1824, c+16, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aC = 0
	goto ac
ad:
	aD = aC
	goto ae
ag:
	h = *(*int32)(unsafe.Add(a, uint32(ad)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aK + 1
ai:
	Fn520(m, b+56, b+8, E)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cA != 1 {
		goto aj
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dQ
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
ak:
	ae = s
	af = aG
	ag = w + -1
	ah = 0
	ai = ac
	goto w
u:
	if s == ab+e<<(uint(aE)%32) {
		goto ah
	}
	ae = s + 4
	af = 2
	ag = w
	ah = aH
	ai = s
	goto w
v:
	if w != 0 {
		goto ak
	}
	aH = 0
	goto u
aj:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cB != 1 {
		goto al
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = cD
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = cC
	cE = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	aP = cE + 8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if cF != 1 {
		aQ = aP
		goto am
	}
	cG = m.G1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[5]))))
	if cH == 3 {
		goto an
	}
	Fn406(m)
	a = m.M
an:
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[6])))
	aQ = cJ + 8
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 40
	Fn702(m, b+100, l4, b+56)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cK == -1 {
		goto ao
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cL
	dR = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dR
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = aT
	F = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = aN
	G = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = aO
	if G == aT {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	if F == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aW {
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	if aX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto a
d:
	E = E + 1
	ad = ad + 4
	s = ae
	aF = af
	w = ag
	t = ah
	goto af
y:
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto d
ao:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = aN
	I = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = aO
	if I == 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a0 {
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a1
	if a1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	if H == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a2 {
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a3
	if a3 != 0 {
		goto d
	}
	a4 = H
	goto y
al:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ == 0 {
		a4 = h
		goto y
	}
	goto d
e:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	Fn411(m, b+8)
	a = m.M
	goto b
A:
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	goto e
B:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ej
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto e
	}
	cf = Y
	goto A
i:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		goto C
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	Fn411(m, b+8)
	a = m.M
	goto b
U:
	Fn194(m, 1, 39)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dM
	ef = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ef
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = b6
	W = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = b4
	X = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = b5
	if X == b6 {
		goto l
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b7 {
		goto l
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b8
	if b8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	if W == 0 {
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b9 {
		goto e
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ca
	if ca != 0 {
		goto e
	}
	cf = W
	goto A
ap:
	Fn194(m, 1, 41)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = 0
	ak = d + 16
	al = cS
	a7 = u << 2
aq:
	if f != J {
		goto ar
	}
	P = f
as:
	if uint32(u) <= uint32(f) {
		l = P
		goto h
	}
	k = m.Env.Malloc(m, int32(41))
	a = m.M
	if k == 0 {
		goto ap
	}
	v = m.G1
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(k)+40)) = uint8(c5)
	dX = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(k))) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 176093659136
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -4294967255
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if c6 != 0 {
		goto at
	}
	Fn422(m, b+56)
	a = m.M
	l = P
	goto h
au:
	P = bu
	goto as
ar:
	i = *(*int32)(unsafe.Add(a, uint32(ak)))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a8 + 1
av:
	Fn520(m, b+56, b+8, J)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cT == 0 {
		goto aw
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dV
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
aw:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cU != 1 {
		goto ax
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = cW
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = cV
	cX = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	bd = cX + 8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if cY != 1 {
		be = bd
		goto ay
	}
	cZ = m.G1
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[5]))))
	if c0 == 3 {
		goto az
	}
	Fn406(m)
	a = m.M
az:
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[6])))
	be = c2 + 8
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 40
	Fn702(m, b+100, l4, b+56)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bf = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
E:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c3 == -1 {
		goto aA
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c4
	dW = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dW
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bh
	K = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bb
	L = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = bc
	if L == bh {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	if K == 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto a
f:
	bt = 4
	bu = J + 1
	bv = a7 + -4
	if bv != 0 {
		J = bu
		ak = ak + bt
		al = al + bt
		a7 = bv
		goto aq
	}
	goto au
F:
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto f
aA:
	N = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bb
	O = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = bc
	if O == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	if N == 0 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bq {
		goto f
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = br
	if br != 0 {
		goto f
	}
	bs = N
	goto F
ax:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn == 0 {
		bs = i
		goto F
	}
	goto f
at:
	an = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if an != c7 {
		goto G
	}
	Q = l3 + 144
	c8 = m.G0
	n = c8 - 16
	m.G0 = n
	ao = 4
	bw = *(*int32)(unsafe.Add(a, uint32(Q)))
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bx = bw << 1
	if uint32(ao) < uint32(bx) {
		goto aB
	}
	ap = ao
aC:
	Fn259(m, n+ao, bw, c9, ap, 4, 36)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if da != 1 {
		goto aD
	}
	db = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, db, dc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = an + 1
	de = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	x = de + an*36
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(x))) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = d5
	df = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = df
	l = P
	goto h
aB:
	ap = bx
	goto aC
aD:
	dd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = dd
	m.G0 = n + 16
	goto G
H:
	Fn520(m, b+56, b+8, u)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dq != 0 {
		Y = o
		goto B
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dr&1 != 0 {
		goto aE
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto g
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC == 0 {
		bN = o
		goto I
	}
g:
	if f-l == 1 {
		goto i
	}
	au = l<<2 + d + 20
	av = u + 1
	bO = l ^ -1 + f
aF:
	r = *(*int32)(unsafe.Add(a, uint32(au)))
	bP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bP {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bP + 1
aG:
	Fn520(m, b+56, b+8, av)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dB == 1 {
		Y = r
		goto B
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dC != 1 {
		goto aH
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = dE
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	dF = m.G1
	bS = dF + 39392
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if dG != 1 {
		bT = bS
		goto aI
	}
	dH = m.G1
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[5]))))
	if dI == 3 {
		goto aJ
	}
	Fn406(m)
	a = m.M
aJ:
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[6])))
	bT = dK + 8
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 40
	Fn702(m, b+100, l4, b+56)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bU {
		goto J
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bV
	if bV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
J:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dL == -1 {
		goto aK
	}
	b4 = bQ
	b5 = bR
	goto D
V:
	Fn422(m, b+56)
	a = m.M
	goto H
t:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = aq + 1
	do = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	z = do + aq*36
	eb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(z))) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = ee
	dp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = dp
	goto H
W:
	as = bA
	goto X
Y:
	dn = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = as
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = dn
	m.G0 = q + 16
	goto t
I:
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	goto g
aE:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = dt
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	du = m.G1
	bF = du + 39392
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if dv != 1 {
		bG = bF
		goto aL
	}
	dw = m.G1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[5]))))
	if dx == 3 {
		goto aM
	}
	Fn406(m)
	a = m.M
aM:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[6])))
	bG = dz + 8
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 40
	Fn702(m, b+100, l4, b+56)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bH {
		goto K
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bI
	if bI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
K:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dA != -1 {
		b4 = bD
		b5 = bE
		goto D
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bD
	T = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = bE
	if T == 0 {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bJ {
		goto o
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bK
	if bK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	if S == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bL {
		goto g
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bM
	if bM != 0 {
		goto g
	}
	bN = S
	goto I
c:
	b3 = bO + -1
	if b3 != 0 {
		au = au + 4
		av = av + 1
		bO = b3
		goto aF
	}
	goto i
L:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	goto c
aK:
	U = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bQ
	V = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = bR
	if V == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	if U == 0 {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b0 {
		goto c
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b1
	if b1 != 0 {
		goto c
	}
	b2 = U
	goto L
aH:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX == 0 {
		b2 = r
		goto L
	}
	goto c
	goto c
}
func Fn744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var co, b, d, f, ax, A, B, ay, az, aA, e, cp, g, C, cq, D int32
	var cr, c, cs, ct, cu, cv, cw, cx, cy, cz, aa, aB, aC, aD, ab, aE int32
	var ac, E, ad, s, aF, w, t, aG, aH, ae, af, ag, ah, ai, aI, aJ int32
	var h, aK, cA, aL, aM, cB, cC, aN, cD, aO, cE, aP, cF, cG, cH, cI int32
	var cJ, aQ, aj, aR, aS, cK, cL, aT, F, G, aU, aV, aW, aX, aY, aZ int32
	var H, I, a0, a1, a2, a3, a4, cM, cN, a5, cO, cP, a6, j, cQ, cR int32
	var u, cS, J, ak, al, a7, i, a8, cT, a9, ba, cU, cV, bb, cW, bc int32
	var cX, bd, cY, cZ, c0, c1, c2, be, am, bf, bg, c3, c4, bh, K, L int32
	var bi, bj, bk, bl, bm, bn, N, O, bo, bp, bq, br, bs, bt, bu, bv int32
	var P, k, v, c5, c6, an, c7, Q, c8, n, ao, bw, c9, bx, ap, da int32
	var db, dc, dd, de, x, df, l, o, by, p, y, dg, aq, dh, R, di int32
	var q, ar, bz, dj, bA, as, dk, dl, dm, dn, do, z, dp, dq, dr, bB int32
	var bC, ds, bD, dt, bE, du, bF, dv, dw, dx, dy, dz, bG, at, bH, bI int32
	var dA, S, T, bJ, bK, bL, bM, bN, au, av, bO, r, bP, dB, dC, dD int32
	var bQ, dE, bR, dF, bS, dG, dH, dI, dJ, dK, bT, aw, bU, bV, dL, bW int32
	var bX, U, V, bY, bZ, b0, b1, b2, b3, b4, b5, dM, b6, W, X, b7 int32
	var b8, b9, ca, cb, cc, Y, cd, ce, cf, cg, ch, ci, cj int32
	var Z, ck, cl, dN, dO, dP, dQ, dR, cm, cn, dS, dT, dU, dV, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int64
	var ee, ef, eg, eh, ei, ej int64
	co = m.G0
	b = co - 112
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ax + 1
M:
	A = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if B == 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741824 <= ay {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ay + 1
q:
	if A == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = az + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cp != aA {
		goto N
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(g) <= uint32(e) {
		goto O
	}
	C = 0
	cq = m.G1
	D = cq + 492992
	cr = m.G0
	c = cr - 32
	m.G0 = c
	if uint32(e) < uint32(C) {
		goto P
	}
	if uint32(e) < uint32(g) {
		goto Q
	}
	cs = m.G2
	Z = base.I64_extend_i32_u(cs+32) << 32
	if uint32(C) <= uint32(g) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Z | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z | base.I64_extend_i32_u(c+8)
	ct = m.G1
	Fn217(m, ct+1206, c+16, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 112
	return
a:
	Fn411(m, b+8)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto b
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if cj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
s:
	if u != 0 {
		goto S
	}
	l = 0
h:
	if uint32(f) <= uint32(l) {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+l<<2+16)))
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = by + 1
T:
	p = m.Env.Malloc(m, int32(39))
	a = m.M
	if p == 0 {
		goto U
	}
	y = m.G1
	d6 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(p)+31)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(p))) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 167503724544
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -4294967257
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if dg == 0 {
		goto V
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	dh = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if aq != dh {
		goto t
	}
	R = l3 + 144
	di = m.G0
	q = di - 16
	m.G0 = q
	ar = 4
	bz = *(*int32)(unsafe.Add(a, uint32(R)))
	dj = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bA = bz << 1
	if uint32(ar) < uint32(bA) {
		goto W
	}
	as = ar
X:
	Fn259(m, q+ar, bz, dj, as, 4, 36)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dk != 1 {
		goto Y
	}
	dl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, dl, dm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	cO = m.G1
	cP = m.G0
	a6 = 32
	j = cP - a6
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	cQ = m.G2
	cn = base.I64_extend_i32_u(cQ+a6) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cn | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cn | base.I64_extend_i32_u(j+12)
	cR = m.G1
	Fn217(m, cR+1375, j+16, cO+492976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	if f == e {
		u = f
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	cM = m.G2
	cm = base.I64_extend_i32_u(cM+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cm | base.I64_extend_i32_u(b+4)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cm | base.I64_extend_i32_u(b+100)
	cN = m.G1
	Fn214(m, b+60, cN+718, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	a5 = b + 56
	Fn548(m, l0+8, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn422(m, a5)
	a = m.M
	goto a
O:
	if uint32(e) <= uint32(g) {
		goto Z
	}
	aa = f + 1
	aB = aa - e
	if uint32(aa) < uint32(aB) {
		goto ab
	}
	aC = aB
ac:
	if uint32(e) < uint32(aa) {
		goto ad
	}
	aD = 0
ae:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = 2
	ac = ab + g<<(uint(aE)%32)
	E = 0
	ad = d + 16
	s = ac + 4
	aF = 1
	w = aD
	t = ab
af:
	if aF == 2 {
		aH = t
		goto u
	}
	aG = 1
	if t == 0 {
		goto v
	}
	if t == ac {
		goto v
	}
	ae = s
	af = aG
	ag = w
	ah = t + 4
	ai = t
w:
	if f != E {
		goto ag
	}
ah:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	Fn411(m, b+8)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
N:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if cz == 1 {
		goto aa
	}
	u = e
	goto s
R:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Z | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z | base.I64_extend_i32_u(c+8)
	cy = m.G1
	Fn217(m, cy+1881, c+16, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	cw = m.G2
	cl = base.I64_extend_i32_u(cw+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cl | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cl | base.I64_extend_i32_u(c+8)
	cx = m.G1
	Fn217(m, cx+1881, c+16, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	cu = m.G2
	ck = base.I64_extend_i32_u(cu+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ck | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ck | base.I64_extend_i32_u(c+8)
	cv = m.G1
	Fn217(m, cv+1824, c+16, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aC = 0
	goto ac
ad:
	aD = aC
	goto ae
ag:
	h = *(*int32)(unsafe.Add(a, uint32(ad)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aK + 1
ai:
	Fn520(m, b+56, b+8, E)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cA != 1 {
		goto aj
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dQ
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
ak:
	ae = s
	af = aG
	ag = w + -1
	ah = 0
	ai = ac
	goto w
u:
	if s == ab+e<<(uint(aE)%32) {
		goto ah
	}
	ae = s + 4
	af = 2
	ag = w
	ah = aH
	ai = s
	goto w
v:
	if w != 0 {
		goto ak
	}
	aH = 0
	goto u
aj:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cB != 1 {
		goto al
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = cD
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = cC
	cE = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	aP = cE + 8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if cF != 1 {
		aQ = aP
		goto am
	}
	cG = m.G1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[5]))))
	if cH == 3 {
		goto an
	}
	Fn406(m)
	a = m.M
an:
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[6])))
	aQ = cJ + 8
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 40
	Fn730(m, b+100, l4, b+56)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cK == -1 {
		goto ao
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cL
	dR = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dR
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = aT
	F = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = aN
	G = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = aO
	if G == aT {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	if F == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aW {
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	if aX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto a
d:
	E = E + 1
	ad = ad + 4
	s = ae
	aF = af
	w = ag
	t = ah
	goto af
y:
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto d
ao:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = aN
	I = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = aO
	if I == 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a0 {
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a1
	if a1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	if H == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a2 {
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a3
	if a3 != 0 {
		goto d
	}
	a4 = H
	goto y
al:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ == 0 {
		a4 = h
		goto y
	}
	goto d
e:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	Fn411(m, b+8)
	a = m.M
	goto b
A:
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	goto e
B:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ej
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto e
	}
	cf = Y
	goto A
i:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		goto C
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	Fn411(m, b+8)
	a = m.M
	goto b
U:
	Fn194(m, 1, 39)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dM
	ef = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ef
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = b6
	W = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = b4
	X = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = b5
	if X == b6 {
		goto l
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b7 {
		goto l
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b8
	if b8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	if W == 0 {
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b9 {
		goto e
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ca
	if ca != 0 {
		goto e
	}
	cf = W
	goto A
ap:
	Fn194(m, 1, 41)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = 0
	ak = d + 16
	al = cS
	a7 = u << 2
aq:
	if f != J {
		goto ar
	}
	P = f
as:
	if uint32(u) <= uint32(f) {
		l = P
		goto h
	}
	k = m.Env.Malloc(m, int32(41))
	a = m.M
	if k == 0 {
		goto ap
	}
	v = m.G1
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(k)+40)) = uint8(c5)
	dX = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(k))) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 176093659136
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -4294967255
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if c6 != 0 {
		goto at
	}
	Fn422(m, b+56)
	a = m.M
	l = P
	goto h
au:
	P = bu
	goto as
ar:
	i = *(*int32)(unsafe.Add(a, uint32(ak)))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a8 + 1
av:
	Fn520(m, b+56, b+8, J)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cT == 0 {
		goto aw
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dV
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
aw:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cU != 1 {
		goto ax
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = cW
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = cV
	cX = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	bd = cX + 8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if cY != 1 {
		be = bd
		goto ay
	}
	cZ = m.G1
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[5]))))
	if c0 == 3 {
		goto az
	}
	Fn406(m)
	a = m.M
az:
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[6])))
	be = c2 + 8
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 40
	Fn730(m, b+100, l4, b+56)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bf = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
E:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c3 == -1 {
		goto aA
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c4
	dW = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dW
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bh
	K = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bb
	L = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = bc
	if L == bh {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	if K == 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto a
f:
	bt = 4
	bu = J + 1
	bv = a7 + -4
	if bv != 0 {
		J = bu
		ak = ak + bt
		al = al + bt
		a7 = bv
		goto aq
	}
	goto au
F:
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto f
aA:
	N = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bb
	O = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = bc
	if O == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	if N == 0 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bq {
		goto f
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = br
	if br != 0 {
		goto f
	}
	bs = N
	goto F
ax:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn == 0 {
		bs = i
		goto F
	}
	goto f
at:
	an = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if an != c7 {
		goto G
	}
	Q = l3 + 144
	c8 = m.G0
	n = c8 - 16
	m.G0 = n
	ao = 4
	bw = *(*int32)(unsafe.Add(a, uint32(Q)))
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bx = bw << 1
	if uint32(ao) < uint32(bx) {
		goto aB
	}
	ap = ao
aC:
	Fn259(m, n+ao, bw, c9, ap, 4, 36)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if da != 1 {
		goto aD
	}
	db = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, db, dc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = an + 1
	de = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	x = de + an*36
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(x))) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = d5
	df = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = df
	l = P
	goto h
aB:
	ap = bx
	goto aC
aD:
	dd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = dd
	m.G0 = n + 16
	goto G
H:
	Fn520(m, b+56, b+8, u)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dq != 0 {
		Y = o
		goto B
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dr&1 != 0 {
		goto aE
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto g
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC == 0 {
		bN = o
		goto I
	}
g:
	if f-l == 1 {
		goto i
	}
	au = l<<2 + d + 20
	av = u + 1
	bO = l ^ -1 + f
aF:
	r = *(*int32)(unsafe.Add(a, uint32(au)))
	bP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bP {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bP + 1
aG:
	Fn520(m, b+56, b+8, av)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dB == 1 {
		Y = r
		goto B
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dC != 1 {
		goto aH
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = dE
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	dF = m.G1
	bS = dF + 39392
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if dG != 1 {
		bT = bS
		goto aI
	}
	dH = m.G1
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[5]))))
	if dI == 3 {
		goto aJ
	}
	Fn406(m)
	a = m.M
aJ:
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[6])))
	bT = dK + 8
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 40
	Fn730(m, b+100, l4, b+56)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bU {
		goto J
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bV
	if bV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
J:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dL == -1 {
		goto aK
	}
	b4 = bQ
	b5 = bR
	goto D
V:
	Fn422(m, b+56)
	a = m.M
	goto H
t:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = aq + 1
	do = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	z = do + aq*36
	eb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(z))) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = ee
	dp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = dp
	goto H
W:
	as = bA
	goto X
Y:
	dn = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = as
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = dn
	m.G0 = q + 16
	goto t
I:
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	goto g
aE:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = dt
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	du = m.G1
	bF = du + 39392
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if dv != 1 {
		bG = bF
		goto aL
	}
	dw = m.G1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[5]))))
	if dx == 3 {
		goto aM
	}
	Fn406(m)
	a = m.M
aM:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[6])))
	bG = dz + 8
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 40
	Fn730(m, b+100, l4, b+56)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bH {
		goto K
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bI
	if bI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
K:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dA != -1 {
		b4 = bD
		b5 = bE
		goto D
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bD
	T = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = bE
	if T == 0 {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bJ {
		goto o
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bK
	if bK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	if S == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bL {
		goto g
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bM
	if bM != 0 {
		goto g
	}
	bN = S
	goto I
c:
	b3 = bO + -1
	if b3 != 0 {
		au = au + 4
		av = av + 1
		bO = b3
		goto aF
	}
	goto i
L:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	goto c
aK:
	U = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bQ
	V = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = bR
	if V == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	if U == 0 {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b0 {
		goto c
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b1
	if b1 != 0 {
		goto c
	}
	b2 = U
	goto L
aH:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX == 0 {
		b2 = r
		goto L
	}
	goto c
	goto c
}
func Fn2049(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bZ, b, av, b0, b1, b2, b3, ag, aw, b4, b5, ax, w, b6, b7, ah int32
	var ay, az, b8, b9, ca, aA, x, cb, cc, ai, I, cd, ce, g, aB, aC int32
	var L, aD, aE, aF, cf, cg, aj, S, aG, aH, ak, aI, ch, aJ, ci, cj int32
	var aK, y, ck, cl, cm, c, cn, co, cp, N, cq, cr, cs, h, aL, aM int32
	var O, aN, aO, aP, aQ, ct, aR, al, aS, cu, cv, aT, z, cw, cx, aU int32
	var aV, cy, aW, aX, aY, A, aZ, a0, a1, T, cz, am, a2, cA, a3, a4 int32
	var U, cB, cC, cD, cE, cF, V, a5, cG, a6, d, cH, cI, cJ, W, a7 int32
	var J, a8, cK, X, B, Y, a9, cL, P, Z, cM, cN, cO, cP, cQ, ba int32
	var cR, bb, e, cS, bc, bd, cT, cU, an, be, cV, cW, cX, bf, C, cY int32
	var cZ, c0, K, ao, bg, c1, c2, c3, bh, bi, bj, c4, c5, bk, D, c6 int32
	var c7, ap, c8, i, bl, bm, c9, aq, aa, bn, ab, bo, ar, E, bp, bq int32
	var ac, da, as, br, db, bs, bt, ad, dc, dd, de, df, dg, dh, di, bu int32
	var F, dj, dk, ae, bv, dl, bw, f, dm, af, at, dn, j, bx, by, do int32
	var Q, bz, bA, t, bB, bC int32
	var bD, bE, dp, bF, bG, bH, bI, bJ, dq, dr, ds, dt, du, bK, u, k int64
	var l, n, o, p, q, r, G, s, v, H, bL, au, bM, R, dv, bN int64
	var dw, bO, bP, bQ, bR, bS, dx, dy, dz, bT, dA, dB, dC, dD, dE, dF int64
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var dW, dX, bU, bV, dY, dZ, d0, d1, bW, bX, d2, d3, d4, d5, d6, d7 int64
	var d8, d9, ea, eb, ec, ed, bY int64
	bZ = m.G0
	b = bZ - 224
	m.G0 = b
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if av == 2 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1697(m, b+168, b0, 1)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b1 != -1 {
		goto q
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	if b2 != 0 {
		goto r
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b3 == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(ag) < uint32(aw) {
		az = ag
		goto l
	}
	b4 = m.G1
	b5 = m.G0
	ax = 32
	w = b5 - ax
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ag
	b6 = m.G2
	bD = base.I64_extend_i32_u(b6+ax) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bD | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bD | base.I64_extend_i32_u(w+12)
	b7 = m.G1
	Fn217(m, b7+1375, w+16, b4+492720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 224
	return
d:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ai == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	cd = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ce = m.G30
	if cd == ce {
		goto s
	}
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aB {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aB + 1
u:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	aC = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	dp = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = dp
	L = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	Fn1261(m, b+8)
	a = m.M
f:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if cm == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = m.G6
	if cn == co {
		goto v
	}
	cp = m.G6
	N = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < N {
		goto g
	}
	cq = m.G6
	*(*int32)(unsafe.Add(a, uint32(cq))) = N + 1
	if N == 1073741823 {
		goto g
	}
	cr = m.G6
	*(*int32)(unsafe.Add(a, uint32(cr))) = N
	if N != 0 {
		goto g
	}
	cs = m.G6
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
g:
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
x:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	aM = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	dw = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dw
	O = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bO
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	Fn1261(m, b+48)
	a = m.M
e:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if aY == 0 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ + 1
z:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a0
	a1 = m.Env.PyDict_GetItemRef(m, aY, A, b+92)
	a = m.M
	if a1 < a0 {
		goto A
	}
	if a1 == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn484(m, b+168, T)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cz == 1 {
		goto B
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+172))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(a2) <= uint32(am) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cA + am<<2
	a3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a3 {
		t = A
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a4
	if a4 != 0 {
		t = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	t = A
c:
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
D:
	b9 = m.G1
	ca = m.G0
	aA = 32
	x = ca - aA
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ah
	cb = m.G2
	bE = base.I64_extend_i32_u(cb+aA) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bE | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = bE | base.I64_extend_i32_u(x+12)
	cc = m.G1
	Fn217(m, cc+1375, x+16, b9+492736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn1261(m, b+168)
	a = m.M
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b8 + az<<2
	goto a
r:
	if av&1 == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(ay) <= uint32(ah) {
		goto D
	}
	az = ah
	goto l
t:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aD {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aD + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483645
	aE = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn2220(m, b+168, b+16)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aF != aE {
		dq = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dq
		dr = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dr
		ds = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ds
		cf = *(*int32)(unsafe.Add(a, uint32(b)+172))
		dt = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dt
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cf
		*(*int32)(unsafe.Add(a, uint32(l0))) = aF
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if cg == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	du = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	bK = *(*int64)(unsafe.Add(a, uint32(b)+176))
	u = du ^ bK
	k = 56
	l = 65280
	n = 40
	o = 16711680
	p = 24
	q = 4278190080
	r = 8
	G = (u<<(uint(k)%64) | u&l<<(uint(n)%64) | (u&o<<(uint(p)%64) | u&q<<(uint(r)%64)) | (int64(uint64(u)>>(uint(r)%64))&q | int64(uint64(u)>>(uint(p)%64))&o | (int64(uint64(u)>>(uint(n)%64))&l | int64(uint64(u)>>(uint(k)%64))))) * -6364136223846793006
	s = G<<(uint(k)%64) | G&l<<(uint(n)%64) | (G&o<<(uint(p)%64) | G&q<<(uint(r)%64)) | (int64(uint64(G)>>(uint(r)%64))&q | int64(uint64(G)>>(uint(p)%64))&o | (int64(uint64(G)>>(uint(n)%64))&l | int64(uint64(G)>>(uint(k)%64)))) ^ u*3278503208170049880
	v = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	H = (s<<(uint(k)%64) | s&l<<(uint(n)%64) | (s&o<<(uint(p)%64) | s&q<<(uint(r)%64)) | (int64(uint64(s)>>(uint(r)%64))&q | int64(uint64(s)>>(uint(p)%64))&o | (int64(uint64(s)>>(uint(n)%64))&l | int64(uint64(s)>>(uint(k)%64))))) * (v ^ -1)
	bL = base.I64_rotl(H<<(uint(k)%64)|H&l<<(uint(n)%64)|(H&o<<(uint(p)%64)|H&q<<(uint(r)%64))|(int64(uint64(H)>>(uint(r)%64))&q|int64(uint64(H)>>(uint(p)%64))&o|(int64(uint64(H)>>(uint(n)%64))&l|int64(uint64(H)>>(uint(k)%64))))^s*(v<<(uint(k)%64)|v&l<<(uint(n)%64)|(v&o<<(uint(p)%64)|v&q<<(uint(r)%64))|(int64(uint64(v)>>(uint(r)%64))&q|int64(uint64(v)>>(uint(p)%64))&o|(int64(uint64(v)>>(uint(n)%64))&l|int64(uint64(v)>>(uint(k)%64))))), s)
	S = aj & base.I32_wrap_i64(bL)
	aG = 0
F:
	au = *(*int64)(unsafe.Add(a, uint32(ai+S)))
	bM = au ^ int64(uint64(bL)>>25)&127*72340172838076673
	R = (bM ^ -1) & (bM + -72340172838076673) & -9187201950435737472
G:
	if R == 0 {
		goto H
	}
	aH = ai - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(R)))>>3)+S)&aj<<4
	dv = *(*int64)(unsafe.Add(a, uint32(aH+-16)))
	if bK != dv {
		R = (R + -1) & R
		goto G
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aH+-8)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(aI) <= uint32(ak) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ch + ak<<2
	goto a
J:
	ci = m.G1
	cj = m.G0
	aK = 32
	y = cj - aK
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ak
	ck = m.G2
	bN = base.I64_extend_i32_u(ck+aK) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = bN | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = bN | base.I64_extend_i32_u(y+12)
	cl = m.G1
	Fn217(m, cl+1375, y+16, ci+492752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	goto J
H:
	if au&(au<<1)&-9187201950435737472 != 0 {
		goto f
	}
	aJ = aG + 8
	S = (S + aJ) & aj
	aG = aJ
	goto F
w:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -4294967297
	Fn1265(m, b+168, c)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aQ == -1 {
		goto L
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dz
	ct = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0))) = aQ
M:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
L:
	aR = Fn2221(m, l1+64, aP, aO)
	a = m.M
	if aR == 0 {
		goto N
	}
	al = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(al) < uint32(aS) {
		goto O
	}
	cu = m.G1
	cv = m.G0
	aT = 32
	z = cv - aT
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = al
	cw = m.G2
	bT = base.I64_extend_i32_u(cw+aT) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = bT | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = bT | base.I64_extend_i32_u(z+12)
	cx = m.G1
	Fn217(m, cx+1375, z+16, cu+492768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cy + al<<2
	goto M
N:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bz {
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bA
	if bA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto a
i:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bp
	bq = m.Env.PyDict_GetItemRef(m, ar, E, b+168)
	a = m.M
	if bq < bp {
		goto P
	}
	if bq == 0 {
		Q = E
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn484(m, b+168, ac)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if da == 1 {
		goto Q
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+172))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(br) <= uint32(as) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	db = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = db + as<<2
	bs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bs {
		t = E
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bt
	if bt != 0 {
		t = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	t = E
	goto c
j:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bo == 0 {
		Q = ab
		goto h
	}
	ar = bo
	E = ab
	goto i
S:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if aq == 0 {
		goto T
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	bn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bn {
		ar = aq
		E = aa
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bn + 1
	ar = aq
	E = aa
	goto i
B:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d1
	ap = m.G1
	c8 = m.G0
	i = c8 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(i))) = ap + 475994
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ap + 492800
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 96
	bl = m.G2
	bW = 32
	bm = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(bl+28)<<(uint(bW)%64) | base.I64_extend_i32_u(i+bm)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(bl+bm)<<(uint(bW)%64) | base.I64_extend_i32_u(i)
	c9 = m.G1
	Fn217(m, c9+3518, i+16, ap+492816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	c4 = m.G1
	c5 = m.G0
	bk = 32
	D = c5 - bk
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = am
	c6 = m.G2
	bV = base.I64_extend_i32_u(c6+bk) << 32
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = bV | base.I64_extend_i32_u(D+8)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = bV | base.I64_extend_i32_u(D+12)
	c7 = m.G1
	Fn217(m, c7+1375, D+16, c4+492784)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if a8 == 0 {
		ab = J
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	X = b + 56
	B = b + 176
	Y = cK
	a9 = a8 << 3
U:
	cL = *(*int32)(unsafe.Add(a, uint32(Y)))
	P = m.Env.PyObject_RichCompare(m, cL, J, int32(2))
	a = m.M
	if P != 0 {
		goto V
	}
	Z = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if Z == 0 {
		goto W
	}
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[18])))
	if cO == 2 {
		goto X
	}
	Fn187(m, b+223)
	a = m.M
X:
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[19])))
	if cN == cQ {
		goto Y
	}
	ba = 0
	cR = m.G0
	bb = 48
	e = cR - bb
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(ba)
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(cS)
	Fn3039(m, e+36, e+47)
	a = m.M
	dM = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(B))) = dP
	m.G0 = e + bb
	dQ = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dT
Z:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(X))) = dX
aa:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if c0 == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ao == 0 {
		goto ab
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if bg == 0 {
		goto ac
	}
	m.T0[bg].(func(*base.Module, int32))(m, ao)
	a = m.M
ac:
	c1 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if c1 == 0 {
		goto b
	}
	m.Env.Free(m, ao)
	a = m.M
b:
	bj = a9 + -8
	if bj == 0 {
		ab = J
		goto j
	}
	Y = Y + 8
	a9 = bj
	goto U
y:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if cJ == -1 {
		goto S
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		J = W
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a7 + 1
	J = W
	goto k
m:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if cI != -1 {
		J = A
		goto k
	}
	ab = A
	goto j
A:
	U = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if U == 0 {
		goto ad
	}
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[18])))
	if cD == 2 {
		goto ae
	}
	Fn187(m, b+223)
	a = m.M
ae:
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[19])))
	if cC != cF {
		goto af
	}
	Fn193(m, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	Fn612(m, b+48)
	a = m.M
	goto m
af:
	V = b + 176
	a5 = 0
	cG = m.G0
	a6 = 48
	d = cG - a6
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(a5)
	cH = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(cH)
	Fn3039(m, d+36, d+47)
	a = m.M
	dA = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(V))) = dD
	m.G0 = d + a6
	dE = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dH
	goto n
ad:
	Fn189(m, b+96)
	a = m.M
	goto n
Y:
	Fn193(m, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn605(m, b+48, P)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if cT != 0 {
		goto aa
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if cU == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(be) <= uint32(an) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cV + an<<2
	t = J
	goto c
W:
	Fn189(m, b+96)
	a = m.M
	goto Z
ag:
	cW = m.G1
	cX = m.G0
	bf = 32
	C = cX - bf
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = an
	cY = m.G2
	bU = base.I64_extend_i32_u(cY+bf) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = bU | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = bU | base.I64_extend_i32_u(C+12)
	cZ = m.G1
	Fn217(m, cZ+1375, C+16, cW+492832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[20])))
	if !(0 < c3) {
		Fn224(m, K)
		a = m.M
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto b
T:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
Q:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ed
	at = m.G1
	dn = m.G0
	j = dn - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(j))) = at + 475994
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = at + 492800
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 96
	bx = m.G2
	bY = 32
	by = 8
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(bx+28)<<(uint(bY)%64) | base.I64_extend_i32_u(j+by)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(bx+by)<<(uint(bY)%64) | base.I64_extend_i32_u(j)
	do = m.G1
	Fn217(m, do+3518, j+16, at+492864)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	af = b + 136
	d6 = *(*int64)(unsafe.Add(a, uint32(af)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(af)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d9
	Fn612(m, b+48)
	a = m.M
	Q = E
	goto h
ah:
	ae = b + 136
	bv = 0
	dl = m.G0
	bw = 48
	f = dl - bw
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bv)
	dm = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(dm)
	Fn3039(m, f+36, f+47)
	a = m.M
	d2 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(ae))) = d5
	m.G0 = f + bw
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 1
	goto p
R:
	dh = m.G1
	di = m.G0
	bu = 32
	F = di - bu
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = as
	dj = m.G2
	bX = base.I64_extend_i32_u(dj+bu) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = bX | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = bX | base.I64_extend_i32_u(F+12)
	dk = m.G1
	Fn217(m, dk+1375, F+16, dh+492848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ad = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if ad == 0 {
		goto ai
	}
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[18])))
	if de == 2 {
		goto aj
	}
	Fn187(m, b+223)
	a = m.M
aj:
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[19])))
	if dd != dg {
		goto ah
	}
	Fn193(m, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	Fn189(m, b+136)
	a = m.M
	goto p
}
func Fn2109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dc, b, aY, aZ, a0, az, dd, de, df, a1, aA, h, bN, aa, dg, bO int32
	var a2, dh, bP, di, R, aB, a3, bQ, a4, S, bR, E, bS, bT, a5, bU int32
	var bV, bW, bX, bY, bZ, b0, dj, b1, b2, b3, b4, b5, b6, F, G, dk int32
	var i, ab, dl, b7, a6, dm, b8, dn, ac, ad, do, c, dp, o, ae, dq int32
	var b9, a7, dr, ca, ds, af, T, k, a8, l, ag, dt, cb, a9, du, cc int32
	var dv, w, j, dw, aC, aD, dx, H, ba, cd, ce, dy, cf, cg, bb, bc int32
	var dz, dA, dB, dC, dD, bd, dE, dF, aE, aF, dG, I, be, ch, ci, dH int32
	var cj, ck, bf, bg, dI, dJ, dK, dL, dM, bh, cl, bi, cm, dN, ah, e int32
	var cn, dO, p, x, dP, dQ, dR, dS, co, dT, cp, dU, dV, dW, dX, q int32
	var ai, dY, cq, bj, dZ, cr, d0, aj, aG, d1, cs, J, d2, aH, aI, d3 int32
	var K, bk, ct, cu, d4, cv, cw, bl, bm, d5, d6, d7, d8, cx, d9, cy int32
	var ea, aJ, aK, cz, eb, f, bn, ec, ak, ed, cA, bo, ee, cB, ef, aL int32
	var aM, r, al, eg, cC, bp, eh, cD, ei, y, U, ej, cE, am, cF, V int32
	var bq, br, bs, ek, an, ao, s, ap, el, cG, bt, em, cH, en, z, aq int32
	var cI, ar, as, at, eo, aN, aO, cJ, ep, g, bu, eq, au, er, cK, bv int32
	var es, cL, et, aP, aQ, t, av, eu, cM, bw, ev, cN, ew, A, W, u int32
	var ex, v, aw, ey, cO, bx, ez, cP, eA, X, aR, eB, eC, eD, aS, aT int32
	var eE, L, by, cQ, cR, eF, cS, cT, bz, bA, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, bB, cU, eO, eP, eQ, cV, aU, eR, bC, Y, bD, eS, eT, eU int32
	var eV, eW, eX, eY, cW, eZ, cX, n, cY, B, ax, e0, cZ, bE, e1, c0 int32
	var e2, N, Z, e3, aV, aW, e4, O, bF, c1, c2, e5, c3, c4, bG, bH int32
	var e6, e7, e8, e9, fa, bI, bJ, aX, bK, c5, fb, fc, fd, fe, c6, C int32
	var D, d, P, Q, ff, c7, fg, fh, fi, fj, fk, fl, c8, fm, c9, fn int32
	var fo, fp, fq, bL, ay, da, fr, fs, ft, fu, bM, fv, fw int32
	var fx, fy, db, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int64
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int64
	var f2, f3, f4, f5, f6, f7, f8, f9 int64
	_, _, _ = dp, ec, eq
	dc = m.G0
	b = dc - 192
	m.G0 = b
	if l3 <= -1 {
		goto Z
	}
	aY = m.Env.Malloc(m, l3)
	a = m.M
	if aY == 0 {
		goto aa
	}
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = de
	df = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	a1 = l2 + l3
	aA = aZ
	h = l2
ab:
	if h != a1 {
		goto ac
	}
	bN = 0
	bQ = aA
	a4 = a1
	S = bN
	bR = bN
ad:
	E = a1
ae:
	if a4 == E {
		F = bR
		goto af
	}
	bS = -1
	bT = E + bS
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(bT))))
	if bS < a5 {
		b5 = a5
		b6 = bT
		goto ag
	}
	bU = E + -2
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	bW = base.I32_extend8_s(bV)
	if bW < -64 {
		goto ah
	}
	b3 = bU
	b4 = bV & 31
ai:
	b5 = b4<<6 | a5&63
	b6 = b3
ag:
	if uint32(b5) < 33 {
		E = b6
		goto ae
	}
	F = bQ - a4 + E
af:
	G = l2 + S
	if az == 0 {
		goto F
	}
	if uint32(l3) <= uint32(F-S) {
		goto aj
	}
	dk = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	m.T0[dk].(func(*base.Module, int32, int32))(m, az, 1)
	a = m.M
aj:
	i = G
G:
	if i == l2+F {
		goto F
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if ab <= -1 {
		goto ak
	}
	ac = i + 1
	ad = ab & 255
l:
	if 13 < uint32(ad) {
		i = ac
		goto G
	}
	if int32(1)<<(uint(ad)%32)&9728 == 0 {
		i = ac
		goto G
	}
	do = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	m.T0[do].(func(*base.Module, int32, int32))(m, az, 9)
	a = m.M
F:
	c = l2 + F
	dp = base.B2i32(F == S)
	if F == S {
		goto al
	}
	o = G
am:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if ae <= -1 {
		goto an
	}
	af = o + 1
	T = ae & 255
m:
	if 13 < uint32(T) {
		goto H
	}
	if int32(1)<<(uint(T)%32)&9728 == 0 {
		goto H
	}
	if af != c {
		o = af
		goto am
	}
I:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ah != 0 {
		goto ao
	}
ap:
	bM = 6
J:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bM)
	fv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if fv == 0 {
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.Env.Free(m, fw)
	a = m.M
a:
	m.G0 = b + 192
	return
d:
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	d = *(*int32)(unsafe.Add(a, uint32(C)+20))
	P = *(*int32)(unsafe.Add(a, uint32(C)+32))
	Q = P + 1
	if Q == 0 {
		goto n
	}
	if uint32(Q) < uint32(D) {
		goto aq
	}
	if Q == D {
		goto n
	}
ar:
	fu = m.G1
	Fn2785(m, d, D, Q, D, fu+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c6 == 0 {
		goto ap
	}
	C = c6
	goto d
b:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d2 != p {
		goto K
	}
	aH = b + 56
	aI = 1
	d3 = m.G0
	K = d3 - 16
	m.G0 = K
	bk = aI + p
	if uint32(aI) <= uint32(bk) {
		goto as
	}
	ct = 0
	Fn257(m, ct, ct)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = 2
	goto b
Z:
	cs = m.G1
	Fn217(m, cs+202154, 35, cs+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	bQ = a3
	a4 = R
	S = aA
	bR = a3
	goto ad
ac:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if aa <= -1 {
		goto au
	}
	R = h + 1
	aB = aa & 255
o:
	a3 = R - h + aA
	if uint32(aB) < 33 {
		aA = a3
		h = R
		goto ab
	}
	goto at
au:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	bO = dg & 63
	a2 = aa & 31
	if !(4294967263 < uint32(aa)) {
		R = h + 2
		aB = a2<<6 | bO
		goto o
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	bP = bO<<6 | dh&63
	if !(4294967280 <= uint32(aa)) {
		R = h + 3
		aB = bP | a2<<12
		goto o
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	R = h + 4
	aB = bP<<6 | di&63 | a2<<18&1835008
	goto o
ah:
	bX = E + -3
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	bZ = base.I32_extend8_s(bY)
	if bZ < -64 {
		goto av
	}
	b1 = bX
	b2 = bY & 15
aw:
	b3 = b1
	b4 = b2<<6 | bW&63
	goto ai
av:
	b0 = E + -4
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	b1 = b0
	b2 = dj&7<<6 | bZ&63
	goto aw
ak:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	b7 = dl & 63
	a6 = ab & 31
	if !(4294967263 < uint32(ab)) {
		ac = i + 2
		ad = a6<<6 | b7
		goto l
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	b8 = b7<<6 | dm&63
	if !(4294967280 <= uint32(ab)) {
		ac = i + 3
		ad = b8 | a6<<12
		goto l
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	ac = i + 4
	ad = b8<<6 | dn&63 | a6<<18&1835008
	goto l
ao:
	if F == S {
		C = ah
		goto d
	}
	q = G
ax:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if ai <= -1 {
		goto ay
	}
	aj = q + 1
	aG = ai & 255
p:
	switch aG + -9 {
	case 0, 1, 4:
		goto az
	default:
		C = ah
		goto d
	case 26:
		goto aA
	}
L:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dO
	fx = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fy
	db = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = db
	fz = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fz
	p = base.I32_wrap_i64(db)
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch cn + -2 {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	case 3:
		goto aE
	default:
		goto c
	}
aF:
	if 25 < uint32(T&2097119+-65) {
		goto I
	}
	k = G
	a8 = aY
	l = 0
M:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if ag <= -1 {
		goto aG
	}
	w = k + 1
	j = ag & 255
q:
	if 13 < uint32(j) {
		goto N
	}
	if int32(1)<<(uint(j)%32)&9728 == 0 {
		goto N
	}
	if w != c {
		k = w
		goto M
	}
	cm = l
aH:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if dN == 1 {
		e = c
		cn = cm
		goto L
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto I
an:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	b9 = dq & 63
	a7 = ae & 31
	if !(4294967263 < uint32(ae)) {
		af = o + 2
		T = a7<<6 | b9
		goto m
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	ca = b9<<6 | dr&63
	if !(4294967280 <= uint32(ae)) {
		af = o + 3
		T = ca | a7<<12
		goto m
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	af = o + 4
	T = ca<<6 | ds&63 | a7<<18&1835008
	goto m
H:
	goto aF
aG:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	cb = dt & 63
	a9 = ag & 31
	if !(4294967263 < uint32(ag)) {
		w = k + 2
		j = a9<<6 | cb
		goto q
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	cc = cb<<6 | du&63
	if !(4294967280 <= uint32(ag)) {
		w = k + 3
		j = cc | a9<<12
		goto q
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	w = k + 4
	j = cc<<6 | dv&63 | a9<<18&1835008
	goto q
N:
	if uint32(j+-97) < 26 {
		goto r
	}
	if uint32(j+-48) < 10 {
		goto r
	}
	switch j + -43 {
	case 0, 2, 3:
		goto r
	default:
	case 15:
		e = w
		cn = l
		goto L
	}
	if 25 < uint32(j+-65) {
		goto aI
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dw != l {
		bd = a8
		goto O
	}
	aC = b + 20
	aD = 1
	dx = m.G0
	H = dx - 16
	m.G0 = H
	ba = aD + l
	if uint32(aD) <= uint32(ba) {
		goto aJ
	}
	cd = 0
	Fn257(m, cd, cd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bi = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bi
	if w != c {
		k = w
		a8 = cl
		l = bi
		goto M
	}
	cm = bi
	goto aH
r:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dF != l {
		bh = a8
		goto Q
	}
	aE = b + 20
	aF = 1
	dG = m.G0
	I = dG - 16
	m.G0 = I
	be = aF + l
	if uint32(aF) <= uint32(be) {
		goto aK
	}
	ch = 0
	Fn257(m, ch, ch)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	dE = j | 32
	*(*uint8)(unsafe.Add(a, uint32(bd+l))) = uint8(dE)
	cl = bd
	goto P
aL:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bd = dD
	goto O
aJ:
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	dy = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	cf = 8
	cg = ce << 1
	if uint32(ba) < uint32(cg) {
		goto aM
	}
	bb = ba
aN:
	if uint32(bb) < uint32(cf) {
		goto aO
	}
	bc = bb
aP:
	Fn3910(m, H+4, ce, dy, bc, aD, aD)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if dz != 1 {
		goto aQ
	}
	dA = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn257(m, dA, dB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	bb = cg
	goto aN
aO:
	bc = cf
	goto aP
aQ:
	dC = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bc
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = dC
	m.G0 = H + 16
	goto aL
Q:
	*(*uint8)(unsafe.Add(a, uint32(bh+l))) = uint8(j)
	cl = bh
	goto P
aR:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bh = dM
	goto Q
aK:
	ci = *(*int32)(unsafe.Add(a, uint32(aE)))
	dH = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cj = 8
	ck = ci << 1
	if uint32(be) < uint32(ck) {
		goto aS
	}
	bf = be
aT:
	if uint32(bf) < uint32(cj) {
		goto aU
	}
	bg = bf
aV:
	Fn3910(m, I+4, ci, dH, bg, aF, aF)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if dI != 1 {
		goto aW
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn257(m, dJ, dK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	bf = ck
	goto aT
aU:
	bg = cj
	goto aV
aW:
	dL = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bg
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = dL
	m.G0 = I + 16
	goto aR
aX:
	dX = *(*int32)(unsafe.Add(a, uint32(x)))
	if dX != 1701603686 {
		goto c
	}
	J = 0
	goto b
aC:
	co = 1
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	cp = x + 2
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if (dT^29559|(dU^115))&65535 == 0 {
		J = co
		goto b
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if (dV^29798|(dW^112))&65535 == 0 {
		J = co
		goto b
	}
	goto c
aB:
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if dS != 29559 {
		goto c
	}
	J = 1
	goto b
aE:
	dQ = *(*int32)(unsafe.Add(a, uint32(x)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(x+4))))
	if dQ^1886680168|(dR^115) != 0 {
		goto c
	}
	J = 1
	goto b
aD:
	dP = *(*int32)(unsafe.Add(a, uint32(x)))
	if dP != 1886680168 {
		goto aX
	}
	J = 1
	goto b
aA:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d1
	fA = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fD
	Fn3911(m, l0, b+152, ah, G, c)
	a = m.M
	goto a
ay:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	cq = dY & 63
	bj = ai & 31
	if !(4294967263 < uint32(ai)) {
		aj = q + 2
		aG = bj<<6 | cq
		goto p
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	cr = cq<<6 | dZ&63
	if !(4294967280 <= uint32(ai)) {
		aj = q + 3
		aG = cr | bj<<12
		goto p
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	aj = q + 4
	aG = cr<<6 | d0&63 | bj<<18&1835008
	goto p
az:
	if aj != c {
		q = aj
		goto ax
	}
	C = ah
	goto d
K:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d9 = 58
	*(*uint8)(unsafe.Add(a, uint32(cx+p))) = uint8(d9)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p + 1
	switch J {
	default:
	case 1:
		goto aY
	case 2:
		goto aZ
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cy == 0 {
		goto R
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	aJ = m.G1
	aK = b + 152
	cz = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(aK)))
	f = aJ + 475989
	bn = eb
a0:
	ec = base.B2i32(f == aJ+475991)
	if f == aJ+475991 {
		goto s
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if ak <= -1 {
		goto a1
	}
	aL = f + 1
	aM = ak & 255
t:
	if bn == cz {
		goto s
	}
	r = bn
a2:
	al = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if al <= -1 {
		goto a3
	}
	y = r + 1
	U = al & 255
u:
	if 13 < uint32(U) {
		goto S
	}
	if int32(1)<<(uint(U)%32)&9728 == 0 {
		goto S
	}
	if y != cz {
		r = y
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = y
a4:
	if f == aJ+475991 {
		goto R
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ea)+20))
	m.T0[ej].(func(*base.Module, int32, int32))(m, cy, 4)
	a = m.M
R:
	cE = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if am == cE {
		aU = cE
		goto e
	}
	cF = 0
	V = *(*int32)(unsafe.Add(a, uint32(am)+32))
	if V == cF {
		aU = cF
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(am)+20))
	br = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if uint32(V) < uint32(br) {
		goto a5
	}
	if V == br {
		goto T
	}
a6:
	fe = m.G1
	Fn2785(m, bq, br, 0, V, fe+596024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	goto K
as:
	cu = *(*int32)(unsafe.Add(a, uint32(aH)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cv = 8
	cw = cu << 1
	if uint32(bk) < uint32(cw) {
		goto a8
	}
	bl = bk
a9:
	if uint32(bl) < uint32(cv) {
		goto ba
	}
	bm = bl
bb:
	Fn3910(m, K+4, cu, d4, bm, aI, aI)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if d5 != 1 {
		goto bc
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn257(m, d6, d7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	bl = cw
	goto a9
ba:
	bm = cv
	goto bb
bc:
	d8 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bm
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = d8
	m.G0 = K + 16
	goto a7
f:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cW == 0 {
		goto v
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 4294967296
	if e == c {
		goto g
	}
	n = e
	cY = 1
	B = cX
U:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if ax <= -1 {
		goto bd
	}
	N = n + 1
	Z = ax & 255
w:
	switch Z + -9 {
	case 0, 1, 4:
		goto be
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		aX = B
		goto h
	case 38:
		goto bf
	default:
	}
	if Z != 92 {
		aX = B
		goto h
	}
bf:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if e3 != B {
		bI = cY
		goto V
	}
	aV = b + 152
	aW = 1
	e4 = m.G0
	O = e4 - 16
	m.G0 = O
	bF = aW + B
	if uint32(aW) <= uint32(bF) {
		goto bg
	}
	c1 = 0
	Fn257(m, c1, c1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eY
	fU = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fX
	Fn3918(m, l0, b+152, eX, eW, 2, p)
	a = m.M
	goto a
bi:
	bC = *(*int32)(unsafe.Add(a, uint32(at)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(at)+32))
	if Y == 0 {
		goto x
	}
	bD = *(*int32)(unsafe.Add(a, uint32(at)+24))
	if uint32(Y) < uint32(bD) {
		goto bj
	}
	if Y == bD {
		goto x
	}
bk:
	eV = m.G1
	Fn2785(m, bC, bD, 0, Y, eV+596024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eR
	fM = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fP
	Fn3916(m, l0, b+152, e, c, aU)
	a = m.M
	goto a
T:
	if V != 4 {
		aU = 0
		goto e
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if eQ == 1701603686 {
		goto bl
	}
	cV = 0
bm:
	aU = cV
	goto e
a5:
	eP = int32(*(*int8)(unsafe.Add(a, uint32(bq+V))))
	if eP < -64 {
		goto a6
	}
	goto T
aZ:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eo
	fE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fH
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	aN = m.G1
	aO = b + 152
	cJ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(aO)))
	g = aN + 475989
	bu = ep
bn:
	eq = base.B2i32(g == aN+475991)
	if g == aN+475991 {
		goto y
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if au <= -1 {
		goto bo
	}
	aP = g + 1
	aQ = au & 255
z:
	if bu == cJ {
		goto y
	}
	t = bu
bp:
	av = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if av <= -1 {
		goto bq
	}
	A = t + 1
	W = av & 255
A:
	if 13 < uint32(W) {
		goto W
	}
	if int32(1)<<(uint(W)%32)&9728 == 0 {
		goto W
	}
	if A != cJ {
		t = A
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = A
br:
	if g == aN+475991 {
		goto bh
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+135)) = uint8(ex)
	if e == c {
		goto X
	}
	v = e
bs:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if aw <= -1 {
		goto bt
	}
	X = v + 1
	aR = aw & 255
B:
	switch aR + -9 {
	case 0, 1, 4:
		goto bu
	default:
	case 38:
		goto bv
	}
X:
	Fn3913(m, b, b+96, e, c)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(b)))
	bB = eB
	cU = eC
bw:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eO
	fI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fL
	Fn3915(m, l0, b+152, 2, p, u, u, u, b+135, 0, bB, u, cU, bB)
	a = m.M
	goto a
aY:
	bs = 0
	ek = base.B2i32(e == c)
	if ek == bs {
		goto bx
	}
	ar = c
	as = bs
i:
	if 1 < uint32(as) {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at != 0 {
		goto bi
	}
	goto f
s:
	goto a4
a1:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	cA = ed & 63
	bo = ak & 31
	if !(4294967263 < uint32(ak)) {
		aL = f + 2
		aM = bo<<6 | cA
		goto t
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	cB = cA<<6 | ee&63
	if !(4294967280 <= uint32(ak)) {
		aL = f + 3
		aM = cB | bo<<12
		goto t
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	aL = f + 4
	aM = cB<<6 | ef&63 | bo<<18&1835008
	goto t
S:
	*(*int32)(unsafe.Add(a, uint32(aK))) = y
	if U == aM {
		f = aL
		bn = y
		goto a0
	}
	goto s
a3:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	cC = eg & 63
	bp = al & 31
	if !(4294967263 < uint32(al)) {
		y = r + 2
		U = bp<<6 | cC
		goto u
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	cD = cC<<6 | eh&63
	if !(4294967280 <= uint32(al)) {
		y = r + 3
		U = cD | bp<<12
		goto u
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	y = r + 4
	U = cD<<6 | ei&63 | bp<<18&1835008
	goto u
bx:
	an = e
	ao = bs
by:
	s = an
bz:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if ap <= -1 {
		goto bA
	}
	z = s + 1
	aq = ap & 255
C:
	switch aq + -9 {
	case 0, 1, 4:
		goto bB
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		ar = an
		as = ao
		goto i
	case 38:
		goto bC
	default:
	}
	if aq != 92 {
		ar = an
		as = ao
		goto i
	}
bC:
	cI = ao + 1
	if z != c {
		an = z
		ao = cI
		goto by
	}
	ar = z
	as = cI
	goto i
bD:
	ar = an
	as = ao
	goto i
bA:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	cG = el & 63
	bt = ap & 31
	if !(4294967263 < uint32(ap)) {
		z = s + 2
		aq = bt<<6 | cG
		goto C
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	cH = cG<<6 | em&63
	if !(4294967280 <= uint32(ap)) {
		z = s + 3
		aq = cH | bt<<12
		goto C
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	z = s + 4
	aq = cH<<6 | en&63 | bt<<18&1835008
	goto C
bB:
	if z != c {
		s = z
		goto bz
	}
	goto bD
y:
	goto br
bo:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	cK = er & 63
	bv = au & 31
	if !(4294967263 < uint32(au)) {
		aP = g + 2
		aQ = bv<<6 | cK
		goto z
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	cL = cK<<6 | es&63
	if !(4294967280 <= uint32(au)) {
		aP = g + 3
		aQ = cL | bv<<12
		goto z
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	aP = g + 4
	aQ = cL<<6 | et&63 | bv<<18&1835008
	goto z
W:
	*(*int32)(unsafe.Add(a, uint32(aO))) = A
	if W == aQ {
		g = aP
		bu = A
		goto bn
	}
	goto y
bq:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	cM = eu & 63
	bw = av & 31
	if !(4294967263 < uint32(av)) {
		A = t + 2
		W = bw<<6 | cM
		goto A
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	cN = cM<<6 | ev&63
	if !(4294967280 <= uint32(av)) {
		A = t + 3
		W = cN | bw<<12
		goto A
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	A = t + 4
	W = cN<<6 | ew&63 | bw<<18&1835008
	goto A
bv:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if eD != u {
		goto Y
	}
	aS = b + 96
	aT = 1
	eE = m.G0
	L = eE - 16
	m.G0 = L
	by = aT + u
	if uint32(aT) <= uint32(by) {
		goto bE
	}
	cQ = 0
	Fn257(m, cQ, cQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	goto X
bt:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	cO = ey & 63
	bx = aw & 31
	if !(4294967263 < uint32(aw)) {
		X = v + 2
		aR = bx<<6 | cO
		goto B
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	cP = cO<<6 | ez&63
	if !(4294967280 <= uint32(aw)) {
		X = v + 3
		aR = cP | bx<<12
		goto B
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	X = v + 4
	aR = cP<<6 | eA&63 | bx<<18&1835008
	goto B
bu:
	if X != c {
		v = X
		goto bs
	}
	goto bF
Y:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eL = 47
	*(*uint8)(unsafe.Add(a, uint32(eK+u))) = uint8(eL)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u + 1
	Fn3914(m, b+8, b+96, u, X, c)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bB = eM
	cU = eN
	goto bw
bE:
	cR = *(*int32)(unsafe.Add(a, uint32(aS)))
	eF = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	cS = 8
	cT = cR << 1
	if uint32(by) < uint32(cT) {
		goto bG
	}
	bz = by
bH:
	if uint32(bz) < uint32(cS) {
		goto bI
	}
	bA = bz
bJ:
	Fn3910(m, L+4, cR, eF, bA, aT, aT)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if eG != 1 {
		goto bK
	}
	eH = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn257(m, eH, eI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	bz = cT
	goto bH
bI:
	bA = cS
	goto bJ
bK:
	eJ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bA
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = eJ
	m.G0 = L + 16
	goto Y
bl:
	cV = am
	goto bm
x:
	if Y != p {
		goto f
	}
	eT = m.Env.Memcmp(m, bC, cx, p)
	a = m.M
	if eT != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	eU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eU
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fT
	Fn3917(m, l0, b+152, e, c, 1, at)
	a = m.M
	goto a
bj:
	eS = int32(*(*int8)(unsafe.Add(a, uint32(bC+Y))))
	if eS < -64 {
		goto bk
	}
	goto x
v:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fd
	fY = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f1
	Fn3918(m, l0, b+152, ar, c, 1, p)
	a = m.M
	goto a
g:
	fc = *(*int32)(unsafe.Add(a, uint32(eZ)+20))
	m.T0[fc].(func(*base.Module, int32, int32))(m, cW, 3)
	a = m.M
	goto v
bL:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aX != 2 {
		goto bM
	}
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(bK))))
	if c5 == 0 {
		goto bN
	}
	m.Env.Free(m, bK)
	a = m.M
bN:
	if fb != 12079 {
		goto g
	}
	goto v
bd:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	cZ = e0 & 63
	bE = ax & 31
	if !(4294967263 < uint32(ax)) {
		N = n + 2
		Z = bE<<6 | cZ
		goto w
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	c0 = cZ<<6 | e1&63
	if !(4294967280 <= uint32(ax)) {
		N = n + 3
		Z = c0 | bE<<12
		goto w
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	N = n + 4
	Z = c0<<6 | e2&63 | bE<<18&1835008
	goto w
h:
	goto bL
be:
	if N != c {
		n = N
		goto U
	}
	aX = B
	goto h
V:
	*(*uint8)(unsafe.Add(a, uint32(bI+B))) = uint8(Z)
	bJ = B + 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bJ
	if N != c {
		n = N
		cY = bI
		B = bJ
		goto U
	}
	aX = bJ
	goto h
bO:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bI = fa
	goto V
bg:
	c2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	e5 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	c3 = 8
	c4 = c2 << 1
	if uint32(bF) < uint32(c4) {
		goto bP
	}
	bG = bF
bQ:
	if uint32(bG) < uint32(c3) {
		goto bR
	}
	bH = bG
bS:
	Fn3910(m, O+4, c2, e5, bH, aW, aW)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if e6 != 1 {
		goto bT
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn257(m, e7, e8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	bG = c4
	goto bQ
bR:
	bH = c3
	goto bS
bT:
	e9 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bH
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = e9
	m.G0 = O + 16
	goto bO
bM:
	if c5 == 0 {
		goto g
	}
	m.Env.Free(m, bK)
	a = m.M
	goto g
n:
	c7 = 7
	if D == Q {
		bM = c7
		goto J
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(d+Q))))
	if fg != 47 {
		bM = c7
		goto J
	}
	if P == 0 {
		goto D
	}
	if uint32(P) < uint32(D) {
		goto bU
	}
	if P == D {
		goto D
	}
bV:
	ft = m.G1
	Fn2785(m, d, D, 0, P, ft+596024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	ff = int32(*(*int8)(unsafe.Add(a, uint32(d+Q))))
	if ff < -64 {
		goto ar
	}
	goto n
D:
	switch P + -2 {
	case 0:
		goto bW
	case 1:
		goto bX
	case 2:
		goto bY
	case 3:
		goto bZ
	default:
	}
j:
	ay = 2
k:
	da = ay & 255
	if da == 0 {
		goto b0
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fr
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f5
	Fn3917(m, l0, b+152, G, c, da, C)
	a = m.M
	goto a
bU:
	fh = int32(*(*int8)(unsafe.Add(a, uint32(d+P))))
	if fh < -64 {
		goto bV
	}
	goto D
b0:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fs
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f9
	Fn3916(m, l0, b+152, G, c, C)
	a = m.M
	goto a
E:
	ay = bL
	goto k
b1:
	fq = *(*int32)(unsafe.Add(a, uint32(d)))
	if fq != 1701603686 {
		goto j
	}
	bL = 0
	goto E
bX:
	c8 = 1
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	c9 = d + 2
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if (fm^29559|(fn^115))&65535 == 0 {
		bL = c8
		goto E
	}
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if (fo^29798|(fp^112))&65535 == 0 {
		bL = c8
		goto E
	}
	goto j
bW:
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if fl != 29559 {
		goto j
	}
	ay = 1
	goto k
bZ:
	fj = *(*int32)(unsafe.Add(a, uint32(d)))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if fj^1886680168|(fk^115) != 0 {
		goto j
	}
	ay = 1
	goto k
bY:
	fi = *(*int32)(unsafe.Add(a, uint32(d)))
	if fi != 1886680168 {
		goto b1
	}
	ay = 1
	goto k
}
func Fn2165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cL, b, cM, av, r, aw, ax, cN, cO, cP, cQ, ay, az, aA, U, aB int32
	var aC, cR, aD, aE, aF, aG, aH, cS, cT, aI, aJ, aK, aL, aM, aN, cU int32
	var u, aO, v, aP, aQ, aR, V, cV, s, w, x, aS, cW, aT, cX, aU int32
	var aV, aW, aX, aY, aZ, cY, cZ, c0, a0, c1, c2, a1, a2, c3, c4, c5 int32
	var c6, a3, a4, a5, a6, a7, a8, a9, c7, k, c, g, l, n, h, c8 int32
	var ba, W, y, bb, bc, z, c9, da, db, bd, be, d, bf, dc, dd, X int32
	var de, bg, bh, bi, bj, bk, df, bl, bm, A, dg, dh, di, B, dj, C int32
	var Y, D, o, dk, bn, bo, E, bp, bq, br, F, G, H, dl, dm, dn int32
	var do, I, J, bs, K, dp, dq, dr, ds, Z, dt, bt, bu, bv, bw, du int32
	var dv, bx, by, bz, bA, L, dw, dx, N, dy, O, dz, dA, dB, dC, dD int32
	var dE, dF, i, e, bB, dG, aa, ab, ac, ad, bC, bD, bE, ae, af, ag int32
	var ah, bF, bG, ai, p, j, f, bH, dH, aj, ak, al, am, bI, bJ, bK int32
	var an, ao, ap, aq, bL, bM, ar, q, dI, P, dJ, dK, dL, dM, dN, dO int32
	var dP, Q, dQ, dR, dS, dT, dU, dV, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, as, bX, bY, t, bZ, b0, b1, dW int32
	var dX, dY, at, b2, R, b3, b4, dZ, d0, d1, d2, d3, d4, d5, b5, b6 int64
	var b7, b8, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int64
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, ek, cl, cm, cn int64
	var au, el, co, cp, cq, em, en, cr, cs, ct, cu, eo, ep, eq, er, cv int64
	var cw, cx, cy, es, et, eu, ev, cz, cA, cB, cC, ew, ex, ey, ez, cD int64
	var cE, cF, cG, eA, eB, eC, eD, cH, cI, cJ, cK, eE, eF, eG, eH, eI int64
	var eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var S, T, eR float64
	cL = m.G0
	b = cL - 272
	m.G0 = b
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+80)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if av == 2 {
		goto D
	}
	r = av
E:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aw < 0 {
		goto F
	}
	ax = 3
G:
	switch ax + -2 {
	case 0:
		goto H
	default:
	case 2:
		goto I
	case 3:
		goto J
	}
q:
	as = m.Env.Malloc(m, int32(72))
	a = m.M
	if as == 0 {
		goto K
	}
	bX = b + 144
	Fn2183(m, bX, l2)
	a = m.M
	bY = b + 184
	Fn2184(m, bY, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -1
	t = m.G1
	eI = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eM
	base.MemoryCopy(m, as, bY, int32(72))
	bZ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bZ
	b0 = 0
	b1 = r
L:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+111))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dW
	eN = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eQ
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(l0))) = b0
a:
	m.G0 = b + 272
	return
D:
	r = cM
	goto E
K:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	if k != -1 {
		b0 = k
		b1 = g
		goto L
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch c8 {
	default:
	case 1:
		goto M
	case 2:
		ba = g
		goto r
	}
s:
	W = h & 255
	if 1 < uint32(W) {
		goto N
	}
	y = 0
O:
	switch y {
	default:
	case 1:
		goto P
	case 2:
		goto Q
	}
	if 2 <= uint32(W) {
		d = c
		goto g
	}
	bc = 1
	if h&bc != 0 {
		goto R
	}
	z = -1
S:
	Fn1346(m, b+184, c*z, z*n, l*z)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if c9 != 0 {
		goto T
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+188))
	d = da
g:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	if bf == 255 {
		goto k
	}
	Fn478(m, b+56, b+128)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dc == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ea = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eh
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dd
b:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if bO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	switch y {
	case 0:
		goto a
	case 1:
		goto V
	default:
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto a
	}
u:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
v:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	k = a6
	c = a7
	g = 0
	l = a8
	n = a9
	h = c7
	goto c
w:
	a6 = -1
	a7 = a3
	a8 = a4
	a9 = a5
	goto v
x:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	k = a1
	c = c6
	g = a2
	l = c4
	n = c5
	h = c3
	goto c
W:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+205))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+213))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d5
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+111)) = c1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+204)))
	a1 = a0
	a2 = c2
	goto x
X:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a1 = -1
	a2 = 1
	goto x
Y:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	Fn2229(m, b+184, l2, c0)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if a0 != -1 {
		goto W
	}
	goto y
I:
	if r&1 != 0 {
		goto q
	}
	S = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	if base.F64_ne(S, S) != 0 {
		goto Z
	}
	T = base.F64_abs(S)
	u = base.I32_trunc_sat_f64_u(base.F64_div(T, float64(86400)))
	d1 = base.I64_rem_u_s(base.I64_trunc_sat_f64_u(T), int64(86400))
	aO = base.I32_wrap_i64(d1)
	eR = m.Env.Round(m, base.F64_mul(base.F64_sub(T, base.F64_trunc(T)), float64(1e+06)))
	a = m.M
	v = base.I32_trunc_sat_f64_u(eR)
	if uint32(v) < 1000000 {
		s = u
		w = v
		x = aO
		goto l
	}
	aP = 1000000
	aQ = base.I32_div_u_s(v, aP)
	aR = v - aQ*aP
	V = aQ + aO
	if uint32(V) < 86400 {
		s = u
		w = aR
		x = V
		goto l
	}
	if u != -1 {
		goto aa
	}
	aS = 34
ab:
	Fn2229(m, b+144, l2, aS)
	a = m.M
ac:
	aU = -1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aZ != aU {
		goto ad
	}
	k = aU
	c = aY
	g = 0
	l = aW
	n = aX
	h = aV
	goto c
ae:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b2 = at >> 63
	R = at ^ b2 - b2
	if 371085174374399 < uint64(R) {
		goto af
	}
	if 86399999999999 < uint64(R) {
		goto ag
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(base.B2i32(-1 < at))
	b3 = 86400
	b4 = base.I64_div_u_s(R, b3)
	az = base.I32_wrap_i64(b4) & 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = az
	aA = base.I32_wrap_i64(R - b4*b3)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aA
	a3 = az
	a4 = ay
	a5 = aA
	goto w
J:
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+81)))
	Fn1773(m, b+144, cN, cO, cP)
	a = m.M
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	if cQ == 2 {
		goto Y
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = dY
	goto y
H:
	if r&1 == 0 {
		goto ae
	}
	goto q
F:
	ax = aw ^ -2147483648
	goto G
z:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+111)) = cU
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+173))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+165))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d0
	k = aI
	c = aJ
	g = aK
	l = aL
	n = aM
	h = aN
	goto c
ag:
	Fn2229(m, b+144, l2, 36)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aH == -1 {
		a3 = aG
		a4 = aE
		a5 = aF
		goto w
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aI = aH
	aJ = aG
	aK = cS
	aL = aE
	aM = aF
	aN = cT
	goto z
af:
	U = m.Env.Malloc(m, int32(72))
	a = m.M
	if U == 0 {
		goto X
	}
	aB = b + 256
	Fn2183(m, aB, l2)
	a = m.M
	aC = b + 184
	Fn2184(m, aC, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = 41
	cR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cR + 62040
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = -2147483566
	base.MemoryCopy(m, U, aC, int32(72))
	aD = 1
	aI = 0
	aJ = aD
	aK = r
	aL = aD
	aM = U
	aN = 0
	goto z
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 24
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = -2147483566
	cX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cX + 41362
	Fn2204(m, b+144, b+184, l2)
	a = m.M
	goto ac
ah:
	cW = base.F64_ge(S, float64(0))
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(cW)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s
	aT = -1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aT
	a6 = aT
	a7 = s
	a8 = w
	a9 = x
	goto v
l:
	if uint32(s) <= 999999999 {
		goto ah
	}
	aS = 36
	goto ab
aa:
	cV = base.I32_rem_u_s(V, int32(86400))
	s = u + 1
	w = aR
	x = cV
	goto l
ad:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+165))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+173))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d3
	cY = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+111)) = cY
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	k = aZ
	c = aY
	g = cZ
	l = aW
	n = aX
	h = aV
	goto c
r:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(ba)
	goto s
M:
	if g&255 != 0 {
		goto s
	}
	ba = 0
	goto r
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
	d = c
	goto g
P:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bd {
		d = c
		goto g
	}
	be = bd
	goto A
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bb {
		d = c
		goto g
	}
	be = bb
	goto A
N:
	y = W + -1
	goto O
R:
	z = bc
	goto S
T:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = b8
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = b7
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = b6
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = b5
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = d9
	db = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = db
	goto a
B:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
ai:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		goto a
	}
	goto B
aj:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU == 0 {
		goto B
	}
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if dP != 0 {
		goto al
	}
	Q = -1
am:
	dQ = *(*int32)(unsafe.Add(a, uint32(f)))
	dR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn1346(m, b+184, Q*dQ, Q*dR, dS*Q)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dT != 1 {
		goto an
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = cK
	eE = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = cJ
	eF = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = cI
	eG = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = cH
	eH = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eH
	dU = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dU
	Fn983(m, b+52)
	a = m.M
	goto b
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if dI != 0 {
		goto ap
	}
	P = -1
aq:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	dK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn1346(m, b+184, P*dJ, P*dK, dL*P)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dM != 1 {
		goto ar
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = cG
	eA = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = cF
	eB = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = cE
	eC = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = cD
	eD = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eD
	dN = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dN
	Fn983(m, b+52)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	switch y {
	case 0:
		goto a
	case 1:
		goto aj
	default:
		goto ai
	}
U:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ej
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if X == 2 {
		goto C
	}
	b9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+260)))
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(b)+256)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b)+268)))
	if de != 0 {
		goto as
	}
	cb = ca*-86400 - b9
	cc = cb
	bg = -1
	cd = cb >> 63
at:
	ce = 0
	m.Env.X__multi3(m, b+32, cc, cd, int64(1000000), ce)
	a = m.M
	bh = 1
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = base.I64_extend_i32_u(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = base.I64_extend_i32_u(bj)
	if X&bh != 0 {
		goto au
	}
	ch = cg*-86400 - cf
	ci = ch >> 63
	bk = -1
	cj = ch
av:
	df = *(*int32)(unsafe.Add(a, uint32(b)+264))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+32))
	ek = *(*int64)(unsafe.Add(a, uint32(b)+40))
	cl = 0
	m.Env.X__multi3(m, b+16, cj, ci, int64(1000000), cl)
	a = m.M
	cm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = base.I64_extend_i32_s(bl * bk)
	au = cm + cn
	el = *(*int64)(unsafe.Add(a, uint32(b)+24))
	co = el + cn>>63 + base.I64_extend_i32_u(base.B2i32(uint64(au) < uint64(cm)))
	if au|co == cl {
		goto aw
	}
	cp = base.I64_extend_i32_s(df * bg)
	cq = ck + cp
	m.Env.X__modti3(m, b, cq, ek+cp>>63+base.I64_extend_i32_u(base.B2i32(uint64(cq) < uint64(ck))), au, co)
	a = m.M
	em = *(*int64)(unsafe.Add(a, uint32(b)))
	en = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if em|en == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	bm = 1
	if X&bm != 0 {
		goto ax
	}
	A = -1
ay:
	Fn1346(m, b+184, A*bj, A*bi, bl*A)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dg != 1 {
		goto az
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cu
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = cu
	eo = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = ct
	ep = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = cs
	eq = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = cr
	er = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = er
	dh = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dh
	Fn983(m, b+96)
	a = m.M
	goto b
d:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if Z == 2 {
		goto h
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+268)))
	if dt != 0 {
		goto aA
	}
	if Z&1 != 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bt == bu {
		goto aB
	}
	L = base.B2i32(uint32(bt) < uint32(bu))
m:
	if L == 0 {
		goto i
	}
h:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if dF == 2 {
		goto aC
	}
	i = b + 256
	e = l1 + 48
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if dG != 0 {
		goto aD
	}
	if bB&1 != 0 {
		ai = 255
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if aa == ab {
		goto aE
	}
	p = base.B2i32(uint32(ab) < uint32(aa)) - base.B2i32(uint32(aa) < uint32(ab))
e:
	if base.I32_extend8_s(p) < 0 {
		goto ao
	}
aC:
	if bf == 2 {
		goto k
	}
	j = b + 256
	f = l1 + 64
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if dH != 0 {
		goto aF
	}
	if bH&1 != 0 {
		ar = 255
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if aj == ak {
		goto aG
	}
	q = base.B2i32(uint32(ak) < uint32(aj)) - base.B2i32(uint32(aj) < uint32(ak))
f:
	if base.I32_extend8_s(q) < 1 {
		goto ak
	}
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bs = 1
	if B&bs != 0 {
		goto aH
	}
	K = -1
aI:
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1346(m, b+184, K*I, K*dp, J*K)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dq != 1 {
		goto aJ
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cy
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = cy
	es = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = cx
	et = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = cw
	eu = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = cv
	ev = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ev
	dr = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dr
	Fn983(m, b+52)
	a = m.M
	goto b
aK:
	do = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if uint32(do) <= uint32(E) {
		goto d
	}
	I = o
	J = E
	goto j
aw:
	dm = m.G1
	dn = m.G1
	Fn217(m, dn+76658, 115, dm+494480)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if B == 2 {
		goto d
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+268)))
	if dj != 0 {
		goto aL
	}
	if B&1 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if Y == D {
		goto aM
	}
	F = Y
	G = C
	H = base.B2i32(uint32(Y) <= uint32(D))
p:
	if H == 0 {
		I = F
		J = G
		goto j
	}
	goto d
as:
	cc = ca*86400 + b9
	bg = 1
	cd = 0
	goto at
au:
	ci = ce
	bk = bh
	cj = cg*86400 + cf
	goto av
ax:
	A = bm
	goto ay
az:
	di = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn2067(m, b+196, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = -2147483625
	Fn1267(m, l0, b+184, d)
	a = m.M
	goto b
aN:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if uint32(C) <= uint32(dl) {
		goto d
	}
	I = D
	J = C
	goto j
aO:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bp == o {
		goto aP
	}
	F = o
	G = E
	H = base.B2i32(uint32(bp) <= uint32(o))
	goto p
aM:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if bn == bo {
		goto aN
	}
	F = D
	G = C
	H = base.B2i32(uint32(bn) <= uint32(bo))
	goto p
aL:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B&1 != 0 {
		goto aO
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = o
	J = dk
	goto j
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+260))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bq == br {
		goto aK
	}
	F = o
	G = E
	H = base.B2i32(uint32(bq) <= uint32(br))
	goto p
aH:
	K = bs
	goto aI
aJ:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn2067(m, b+156, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = -2147483626
	Fn1267(m, l0, b+144, d)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	N = l1 + 32
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(N)+12)))
	if dy != 0 {
		goto aQ
	}
	O = -1
aR:
	dz = *(*int32)(unsafe.Add(a, uint32(N)))
	dA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(N)+8))
	Fn1346(m, b+184, O*dz, O*dA, dB*O)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dC != 1 {
		goto aS
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = cC
	ew = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = cB
	ex = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = cA
	ey = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = cz
	ez = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ez
	dD = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dD
	Fn983(m, b+52)
	a = m.M
	goto b
aT:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+264))
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(dw) < uint32(dx) {
		goto h
	}
	goto i
aA:
	if Z&1 == 0 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+256))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if bx == by {
		goto aU
	}
	L = base.B2i32(uint32(bx) < uint32(by))
	goto m
aB:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if bv != bw {
		L = base.B2i32(uint32(bv) < uint32(bw))
		goto m
	}
	du = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if uint32(du) < uint32(dv) {
		goto h
	}
	goto i
aU:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+260))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bz == bA {
		goto aT
	}
	L = base.B2i32(uint32(bz) < uint32(bA))
	goto m
aQ:
	O = 1
	goto aR
aS:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn2067(m, b+156, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = -2147483627
	Fn1267(m, l0, b+144, d)
	a = m.M
	goto b
n:
	p = ai
	goto e
aD:
	bE = 1
	if bB&bE == 0 {
		ai = bE
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae == af {
		goto aV
	}
	p = base.B2i32(uint32(af) < uint32(ae)) - base.B2i32(uint32(ae) < uint32(af))
	goto e
aE:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ac != ad {
		p = base.B2i32(uint32(ad) < uint32(ac)) - base.B2i32(uint32(ac) < uint32(ad))
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = base.B2i32(uint32(bD) < uint32(bC)) - base.B2i32(uint32(bC) < uint32(bD))
	goto n
aV:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ag != ah {
		p = base.B2i32(uint32(ah) < uint32(ag)) - base.B2i32(uint32(ag) < uint32(ah))
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = base.B2i32(uint32(bG) < uint32(bF)) - base.B2i32(uint32(bF) < uint32(bG))
	goto e
o:
	q = ar
	goto f
aF:
	bK = 1
	if bH&bK == 0 {
		ar = bK
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if an == ao {
		goto aW
	}
	q = base.B2i32(uint32(ao) < uint32(an)) - base.B2i32(uint32(an) < uint32(ao))
	goto f
aG:
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if al != am {
		q = base.B2i32(uint32(am) < uint32(al)) - base.B2i32(uint32(al) < uint32(am))
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ar = base.B2i32(uint32(bJ) < uint32(bI)) - base.B2i32(uint32(bI) < uint32(bJ))
	goto o
aW:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ap != aq {
		q = base.B2i32(uint32(aq) < uint32(ap)) - base.B2i32(uint32(ap) < uint32(aq))
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = base.B2i32(uint32(bM) < uint32(bL)) - base.B2i32(uint32(bL) < uint32(bM))
	goto f
ap:
	P = 1
	goto aq
ar:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn2067(m, b+156, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = -2147483628
	Fn1267(m, l0, b+144, d)
	a = m.M
	goto b
al:
	Q = 1
	goto am
an:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn2067(m, b+156, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = -2147483629
	Fn1267(m, l0, b+144, d)
	a = m.M
	goto b
V:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	if bS != 0 {
		goto a
	}
	goto u
	goto u
}
func Fn2219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bV, b, at, bW, ad, bX, bY, ae, au, bZ, b0, av, t, b1, b2, af int32
	var aw, ax, b3, ay, az, G, b4, b5, aA, u, b6, b7, ag, b8, H, R int32
	var b9, aB, aC, aD, ah, aE, aF, I, aG, ca, cb, ai, S, aH, aI, aj int32
	var aJ, cc, aK, cd, ce, aL, v, cf, cg, ch, ci, ak, cj, ck, aM, al int32
	var aN, cl, aO, aP, J, aQ, cm, cn, aR, w, co, cp, aS, cq, cr, E int32
	var aT, aU, K, cs, am, aV, ct, aW, aX, T, cu, cv, cw, cx, cy, U int32
	var aY, cz, aZ, c, cA, cB, cC, cD, cE, L, a0, cF, V, x, W, a1 int32
	var cG, N, X, cH, cI, cJ, cK, cL, a2, cM, a3, d, cN, a4, a5, cO int32
	var cP, an, a6, cQ, cR, cS, a7, y, cT, cU, cV, F, ao, a8, cW, cX int32
	var cY, a9, ba, bb, cZ, c0, c1, bc, z, c2, c3, ap, c4, f, bd, be int32
	var c5, bf, c6, c7, c8, Y, bg, bh, D, bi, bj, O, c9, aq, bk, da int32
	var bl, bm, Z, db, dc, dd, de, df, dg, dh, bn, A, di, dj, aa, bo int32
	var dk, bp, e, dl, ab, ar, dm, g, bq, br, dn, P, bs, bt, q, ac int32
	var bu, bv int32
	var bw, do, dp, dq, dr, ds, bx, dt, du, dv, dw, dx, dy, dz, dA, dB int64
	var dC, by, dD, dE, dF, dG, dH, bz, r, h, i, j, k, l, n, o int64
	var B, p, s, C, bA, as, bB, Q, dI, bC, dJ, dK, dL, dM, dN, bD int64
	var bE, bF, bG, bH, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef int64
	var bI, bJ, bK, bL, bM, eg, eh, ei, ej, bN, ek, el, em, en, bO, bP int64
	var bQ, bR, bS, eo, ep, eq, er, bT, es, et, eu, ev, ew, ex, ey, ez int64
	var eA, eB, eC, eD, bU int64
	bV = m.G0
	b = bV - 240
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if at == 2 {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bW == -2147483647 {
		goto r
	}
	ad = m.Env.Malloc(m, int32(72))
	a = m.M
	if ad != 0 {
		goto s
	}
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 240
	return
e:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ag == 0 {
		goto f
	}
	Fn2205(m, b+40, l2, 1)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b8 != -1 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	R = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if b9 == 2 {
		goto u
	}
	if R < 0 {
		goto v
	}
	aB = 2
w:
	switch aB {
	case 0, 1:
		goto d
	case 2:
		goto x
	default:
	}
	aC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
d:
	ah = m.Env.Malloc(m, int32(72))
	a = m.M
	if ah == 0 {
		goto y
	}
	aE = b + 160
	Fn2183(m, aE, l2)
	a = m.M
	aF = b + 80
	Fn2184(m, aF, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	I = m.G1
	dt = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dx
	base.MemoryCopy(m, ah, aF, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	Fn1261(m, b)
	a = m.M
f:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if ch == 0 {
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ci == -2147483643 {
		goto z
	}
	ak = m.Env.Malloc(m, int32(72))
	a = m.M
	if ak != 0 {
		goto A
	}
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	b4 = m.G1
	b5 = m.G0
	aA = 32
	u = b5 - aA
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = af
	b6 = m.G2
	bx = base.I64_extend_i32_u(b6+aA) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bx | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = bx | base.I64_extend_i32_u(u+12)
	b7 = m.G1
	Fn217(m, b7+1375, u+16, b4+492736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ay = b + 160
	Fn2183(m, ay, l2)
	a = m.M
	az = b + 80
	Fn2184(m, az, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	G = m.G1
	do = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ds
	base.MemoryCopy(m, ad, az, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	Fn1261(m, b+40)
	a = m.M
	goto e
r:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bX != 0 {
		goto C
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bY == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(ae) < uint32(au) {
		ax = ae
		goto j
	}
	bZ = m.G1
	b0 = m.G0
	av = 32
	t = b0 - av
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ae
	b1 = m.G2
	bw = base.I64_extend_i32_u(b1+av) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bw | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bw | base.I64_extend_i32_u(t+12)
	b2 = m.G1
	Fn217(m, b2+1375, t+16, bZ+492720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b3 + ax<<2
	goto a
C:
	if at&1 == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(aw) <= uint32(af) {
		goto B
	}
	ax = af
	goto j
k:
	Fn2220(m, b+80, b+8)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aG == -1 {
		goto D
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dF
	ca = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG
	goto a
y:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dC
	by = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	if base.I32_wrap_i64(by) == -1 {
		goto k
	}
	Fn1261(m, b)
	a = m.M
	goto f
u:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto k
x:
	if R == 0 {
		goto d
	}
	m.Env.Free(m, H)
	a = m.M
	goto d
v:
	aB = R ^ -2147483648
	goto w
D:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if cb == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+88))
	r = dH ^ bz
	h = 56
	i = 65280
	j = 40
	k = 16711680
	l = 24
	n = 4278190080
	o = 8
	B = (r<<(uint(h)%64) | r&i<<(uint(j)%64) | (r&k<<(uint(l)%64) | r&n<<(uint(o)%64)) | (int64(uint64(r)>>(uint(o)%64))&n | int64(uint64(r)>>(uint(l)%64))&k | (int64(uint64(r)>>(uint(j)%64))&i | int64(uint64(r)>>(uint(h)%64))))) * -6364136223846793006
	p = B<<(uint(h)%64) | B&i<<(uint(j)%64) | (B&k<<(uint(l)%64) | B&n<<(uint(o)%64)) | (int64(uint64(B)>>(uint(o)%64))&n | int64(uint64(B)>>(uint(l)%64))&k | (int64(uint64(B)>>(uint(j)%64))&i | int64(uint64(B)>>(uint(h)%64)))) ^ r*3278503208170049880
	s = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	C = (p<<(uint(h)%64) | p&i<<(uint(j)%64) | (p&k<<(uint(l)%64) | p&n<<(uint(o)%64)) | (int64(uint64(p)>>(uint(o)%64))&n | int64(uint64(p)>>(uint(l)%64))&k | (int64(uint64(p)>>(uint(j)%64))&i | int64(uint64(p)>>(uint(h)%64))))) * (s ^ -1)
	bA = base.I64_rotl(C<<(uint(h)%64)|C&i<<(uint(j)%64)|(C&k<<(uint(l)%64)|C&n<<(uint(o)%64))|(int64(uint64(C)>>(uint(o)%64))&n|int64(uint64(C)>>(uint(l)%64))&k|(int64(uint64(C)>>(uint(j)%64))&i|int64(uint64(C)>>(uint(h)%64))))^p*(s<<(uint(h)%64)|s&i<<(uint(j)%64)|(s&k<<(uint(l)%64)|s&n<<(uint(o)%64))|(int64(uint64(s)>>(uint(o)%64))&n|int64(uint64(s)>>(uint(l)%64))&k|(int64(uint64(s)>>(uint(j)%64))&i|int64(uint64(s)>>(uint(h)%64))))), p)
	S = ai & base.I32_wrap_i64(bA)
	aH = 0
E:
	as = *(*int64)(unsafe.Add(a, uint32(ag+S)))
	bB = as ^ int64(uint64(bA)>>25)&127*72340172838076673
	Q = (bB ^ -1) & (bB + -72340172838076673) & -9187201950435737472
F:
	if Q == 0 {
		goto G
	}
	aI = ag - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(Q)))>>3)+S)&ai<<4
	dI = *(*int64)(unsafe.Add(a, uint32(aI+-16)))
	if bz != dI {
		Q = (Q + -1) & Q
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(aI+-8)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(aJ) <= uint32(aj) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cc + aj<<2
	goto a
I:
	cd = m.G1
	ce = m.G0
	aL = 32
	v = ce - aL
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aj
	cf = m.G2
	bC = base.I64_extend_i32_u(cf+aL) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bC | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bC | base.I64_extend_i32_u(v+12)
	cg = m.G1
	Fn217(m, cg+1375, v+16, cd+492752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	goto I
G:
	if as&(as<<1)&-9187201950435737472 != 0 {
		goto f
	}
	aK = aH + 8
	S = (S + aK) & ai
	aH = aK
	goto E
g:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if aS == 0 {
		goto J
	}
	Fn2187(m, b+80, l2)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cq == 0 {
		goto K
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = bH
	dO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = bG
	dP = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bF
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bE
	dR = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dR
	cr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cr
	q = 0
b:
	if q == 0 {
		goto a
	}
	ac = q
L:
	bu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bu {
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bv
	if bv != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto a
M:
	cm = m.G1
	cn = m.G0
	aR = 32
	w = cn - aR
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = al
	co = m.G2
	bD = base.I64_extend_i32_u(co+aR) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bD | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bD | base.I64_extend_i32_u(w+12)
	cp = m.G1
	Fn217(m, cp+1375, w+16, cm+492768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aO = b + 160
	Fn2183(m, aO, l2)
	a = m.M
	aP = b + 80
	Fn2184(m, aP, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	J = m.G1
	dJ = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dN
	base.MemoryCopy(m, ak, aP, int32(72))
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	Fn1261(m, b+40)
	a = m.M
	goto g
z:
	cj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aM = Fn2221(m, l1+64, cj, ck)
	a = m.M
	if aM == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(aN) <= uint32(al) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cl + al<<2
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bs {
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bt
	if bt != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto a
l:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = m.Env.PyDict_GetItemRef(m, bh, D, b+80)
	a = m.M
	if bj < bi {
		goto N
	}
	if bj == 0 {
		P = D
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn484(m, b+80, O)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c9 == 1 {
		goto O
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(bk) <= uint32(aq) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	da = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = da + aq<<2
	bl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bl {
		q = D
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bm
	if bm != 0 {
		q = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	q = D
	goto b
i:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bg == 0 {
		P = Y
		goto h
	}
	bh = bg
	D = Y
	goto l
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bf == 0 {
		goto R
	}
	Fn2187(m, b+80, l2)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c6 != 0 {
		goto S
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bh = bf
	D = c7
	goto l
T:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = en
	ap = m.G1
	c4 = m.G0
	f = c4 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(f))) = ap + 475994
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ap + 492800
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 160
	bd = m.G2
	bO = 32
	be = 8
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(bd+28)<<(uint(bO)%64) | base.I64_extend_i32_u(f+be)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(bd+be)<<(uint(bO)%64) | base.I64_extend_i32_u(f)
	c5 = m.G1
	Fn217(m, c5+3518, f+16, ap+492816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	c0 = m.G1
	c1 = m.G0
	bc = 32
	z = c1 - bc
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = am
	c2 = m.G2
	bN = base.I64_extend_i32_u(c2+bc) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = bN | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = bN | base.I64_extend_i32_u(z+12)
	c3 = m.G1
	Fn217(m, c3+1375, z+16, c0+492784)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bM
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = bM
	eg = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = bL
	eh = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bK
	ei = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bJ
	ej = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ej
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cZ
	goto a
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if a0 == 0 {
		Y = L
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	V = b + 48
	x = b + 88
	W = cF
	a1 = a0 << 3
W:
	cG = *(*int32)(unsafe.Add(a, uint32(W)))
	N = m.Env.PyObject_RichCompare(m, cG, L, int32(2))
	a = m.M
	if N != 0 {
		goto X
	}
	X = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if X == 0 {
		goto Y
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[18])))
	if cJ == 2 {
		goto Z
	}
	Fn187(m, b+239)
	a = m.M
Z:
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[19])))
	if cI == cL {
		goto aa
	}
	a2 = 0
	cM = m.G0
	a3 = 48
	d = cM - a3
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(a2)
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(cN)
	Fn3039(m, d+36, d+47)
	a = m.M
	d4 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = d7
	m.G0 = d + a3
	d8 = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eb
ab:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(V))) = ef
ac:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cV == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ao == 0 {
		goto ad
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a8 == 0 {
		goto ae
	}
	m.T0[a8].(func(*base.Module, int32))(m, ao)
	a = m.M
ae:
	cW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if cW == 0 {
		goto c
	}
	m.Env.Free(m, ao)
	a = m.M
c:
	bb = a1 + -8
	if bb == 0 {
		Y = L
		goto i
	}
	W = W + 8
	a1 = bb
	goto W
J:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if cC == -1 {
		goto Q
	}
	Fn2187(m, b+80, l2)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cD != 0 {
		goto V
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	L = cE
	goto m
K:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aT
	aU = m.Env.PyDict_GetItemRef(m, aS, E, b+156)
	a = m.M
	if aU < aT {
		goto af
	}
	if aU == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn484(m, b+80, K)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cs == 1 {
		goto T
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(aV) <= uint32(am) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ct + am<<2
	aW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aW {
		q = E
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aX
	if aX != 0 {
		q = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	q = E
	goto b
n:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if cB != -1 {
		L = E
		goto m
	}
	Y = E
	goto i
af:
	T = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if T == 0 {
		goto ag
	}
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[18])))
	if cw == 2 {
		goto ah
	}
	Fn187(m, b+239)
	a = m.M
ah:
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[19])))
	if cv != cy {
		goto ai
	}
	Fn193(m, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Fn612(m, b+40)
	a = m.M
	goto n
ai:
	U = b + 88
	aY = 0
	cz = m.G0
	aZ = 48
	c = cz - aZ
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aY)
	cA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(cA)
	Fn3039(m, c+36, c+47)
	a = m.M
	dS = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(U))) = dV
	m.G0 = c + aZ
	dW = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dZ
	goto o
ag:
	Fn189(m, b+160)
	a = m.M
	goto o
aa:
	Fn193(m, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn605(m, b+40, N)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if cO != 0 {
		goto ac
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if cP == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(a6) <= uint32(an) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cQ + an<<2
	ac = L
	goto L
Y:
	Fn189(m, b+160)
	a = m.M
	goto ab
aj:
	cR = m.G1
	cS = m.G0
	a7 = 32
	y = cS - a7
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = an
	cT = m.G2
	bI = base.I64_extend_i32_u(cT+a7) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = bI | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = bI | base.I64_extend_i32_u(y+12)
	cU = m.G1
	Fn217(m, cU+1375, y+16, cR+492832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[20])))
	if !(0 < cY) {
		Fn224(m, F)
		a = m.M
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
R:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
S:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = bS
	eo = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = bR
	ep = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bQ
	eq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bP
	er = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = er
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c8
	q = 0
	goto b
O:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eD
	ar = m.G1
	dm = m.G0
	g = dm - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(g))) = ar + 475994
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ar + 492800
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 160
	bq = m.G2
	bU = 32
	br = 8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(bq+28)<<(uint(bU)%64) | base.I64_extend_i32_u(g+br)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(bq+br)<<(uint(bU)%64) | base.I64_extend_i32_u(g)
	dn = m.G1
	Fn217(m, dn+3518, g+16, ar+492864)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ab = b + 200
	ew = *(*int64)(unsafe.Add(a, uint32(ab)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ez
	Fn612(m, b+40)
	a = m.M
	P = D
	goto h
ak:
	aa = b + 200
	bo = 0
	dk = m.G0
	bp = 48
	e = dk - bp
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bo)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(bo)
	dl = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(dl)
	Fn3039(m, e+36, e+47)
	a = m.M
	es = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = es
	et = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(aa))) = ev
	m.G0 = e + bp
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 1
	goto q
P:
	dg = m.G1
	dh = m.G0
	bn = 32
	A = dh - bn
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aq
	di = m.G2
	bT = base.I64_extend_i32_u(di+bn) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = bT | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = bT | base.I64_extend_i32_u(A+12)
	dj = m.G1
	Fn217(m, dj+1375, A+16, dg+492848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Z = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if Z == 0 {
		goto al
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[18])))
	if dd == 2 {
		goto am
	}
	Fn187(m, b+239)
	a = m.M
am:
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[19])))
	if dc != df {
		goto ak
	}
	Fn193(m, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	Fn189(m, b+200)
	a = m.M
	goto q
}
func Fn2321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dH, b, by, dI, dJ, dK, bz, bA, aq, bB, dL, bC, dM, I, ar, as int32
	var dN, q, J, at, dO, dP, dQ, dR, s, dS, K, L, N, bD, bE, dT int32
	var bF, bG, au, dU, bH, av, bI, r, aw, ax, dV, ay, dW, bJ, dX, bK int32
	var az, bL, dY, A, B, C, D, dZ, bM, bN, bO, bP, bQ, d0, aA, bR int32
	var bS, d1, bT, bU, h, bV, bW, aB, aC, bX, bY, aD, aE, bZ, b0, O int32
	var d2, b1, d3, b2, d4, aF, d5, d6, d7, aG, b3, b4, b5, P, d8, i int32
	var e, b6, b7, aH, aI, b8, b9, aJ, aK, ca, cb, Q, d9, cc, ea, cd int32
	var eb, aL, ec, ed, ee, aM, ce, cf, cg, R, ef, j, f, ch, ci, aN int32
	var aO, cj, ck, aP, aQ, cl, cm, S, eg, cn, eh, co, ei, aR, ej, ek int32
	var el, aS, cp, cq, cr, T, em, k, g, cs, ct, aT, aU, cu, cv, aV int32
	var aW, cw, cx, U, en, cy, eo, cz, ep, aX, eq, er, es, aY, cA, cB int32
	var cC, V, cD, et, eu, ev, ew, cE, ex, ey, aZ, W, X, ez, x, a0 int32
	var cF, cG, eA, cH, cI, a1, a2, eB, eC, eD, eE, eF, a3, eG, eH, eI int32
	var cJ, eJ, eK, o, Y, a4, eL, eM, cK, eN, eO, a5, Z, aa, eP, y int32
	var a6, cL, cM, eQ, cN, cO, a7, a8, eR, eS, eT, eU, eV, a9, eW, eX int32
	var eY, cP, eZ, e0, p, ab, ba, e1, cQ, e2, c, e3, cR, e4, e5, bb int32
	var bc, e6, bd, e7, e8, e9, cS, fa, be, fb, cT, fc, d, fd, cU, fe int32
	var ff, bf, bg, fg, bh, fh, fi, fj, cV, fk, bi, fl, fm, fn, fo, fp int32
	var cW, z, bj, cX, fq, fr, fs, cY, ft, fu, bk, l, n, cZ, c0, bl int32
	var bm, c1, c2, bn, bo, c3, c4, ac, fv, c5, fw, c6, fx, bp, fy, fz int32
	var fA, bq, c7, c8, c9, ad, E, da, fB, fC, br, fD, t, db, dc, fE int32
	var bs, fF, u, dd, de, fG, F, bt, df, dg, G, dh, di, v, ae, bu int32
	var fH, fI, fJ, fK, fL, fM, fN, fO, fP, w, dj, fQ, fR, dk, dl, fS int32
	var dm, dn int32
	var fT, fU, fV, fW, fX, fY, do, fZ, f0, f1, f2, f3, bv, dp, f4, f5 int64
	var af, f6, f7, f8, H, f9, ga, gb, gc, gd, ge, dq, gf, gg, gh, gi int64
	var gj, gk, gl, gm, gn, gp, gq, gr, ag, gs, gt, gu, gv, gw, gx, gy int64
	var gz, gA, ah, gB, gC, gD, gE, gF, gG, gH, gI, gJ, ai, gK, gL, gM int64
	var gN, gO, gP, gQ, gR, gS, aj, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int64
	var ak, g2, g3, g4, g5, g6, g7, g8, g9, ha, al, hb, hc, hd, he, hf int64
	var hg, hh, hi, hj, am, hk, hl, hm, hn, ho, hp, hq, hr, hs, an, dr int64
	var ds, dt, du, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, bw, bx, dv int64
	var dw, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR int64
	var ao, hS, hT, hU, hV, hW, hX, hY, hZ, h0, ap, h1, h2, h3, h4, h5 int64
	var h6, h7, h8, h9, ia, dx, dy, ib, ic, id, ie, ig, dz, dA, dB, dC int64
	var ih, ii, ij, ik, dD, dE, dF, dG, il, im, in, io int64
	dH = m.G0
	b = dH - 320
	m.G0 = b
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+100)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+101)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+102)))
	Fn2355(m, b+32, l2, l3, dJ, dK)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bz == -1 {
		goto P
	}
	if bz != 0 {
		goto Q
	}
	if by&255 == 2 {
		goto R
	}
	bA = by
S:
	if bA&1 == 0 {
		goto T
	}
Q:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fX
a:
	m.G0 = b + 320
	return
d:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G != 2 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dh
	goto a
m:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < df {
		goto a
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dg
	if dg != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	goto a
n:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = gh
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d1
	bT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bU
	if bR == 2 {
		goto V
	}
	h = b + 76
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if bV&bW != 0 {
		goto W
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	if aB == aC {
		goto X
	}
	O = base.B2i32(uint32(aC) < uint32(aB)) - base.B2i32(uint32(aB) < uint32(aC))
o:
	if O != 0 {
		b5 = O
		goto p
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	b1 = 60
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	b2 = 3600
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	aF = d2*b1 + d3*b2 + d4
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	aG = d5*b1 + d6*b2 + d7
	if aF == aG {
		goto Y
	}
	P = base.B2i32(uint32(aG) < uint32(aF)) - base.B2i32(uint32(aF) < uint32(aG))
f:
	if 0 < base.I32_extend8_s(P) {
		goto Z
	}
V:
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d8 == 2 {
		goto aa
	}
	i = b + 76
	e = l1 + 20
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b6&b7 != 0 {
		goto ab
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if aH == aI {
		goto ac
	}
	Q = base.B2i32(uint32(aI) < uint32(aH)) - base.B2i32(uint32(aH) < uint32(aI))
q:
	if Q != 0 {
		cg = Q
		goto r
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	cc = 60
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	cd = 3600
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	aL = d9*cc + ea*cd + eb
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	aM = ec*cc + ed*cd + ee
	if aL == aM {
		goto ad
	}
	R = base.B2i32(uint32(aM) < uint32(aL)) - base.B2i32(uint32(aL) < uint32(aM))
g:
	if -1 < base.I32_extend8_s(R) {
		goto ae
	}
aa:
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if ef == 2 {
		goto af
	}
	j = b + 76
	f = l1 + 40
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	if ch&ci != 0 {
		goto ag
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if aN == aO {
		goto ah
	}
	S = base.B2i32(uint32(aO) < uint32(aN)) - base.B2i32(uint32(aN) < uint32(aO))
s:
	if S != 0 {
		cr = S
		goto t
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	cn = 60
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	co = 3600
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	aR = eg*cn + eh*co + ei
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	aS = ej*cn + ek*co + el
	if aR == aS {
		goto ai
	}
	T = base.B2i32(uint32(aS) < uint32(aR)) - base.B2i32(uint32(aR) < uint32(aS))
h:
	if base.I32_extend8_s(T) < 0 {
		goto aj
	}
af:
	em = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if em == 2 {
		goto ak
	}
	k = b + 76
	g = l1 + 60
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	ct = *(*int32)(unsafe.Add(a, uint32(k)))
	if cs&ct != 0 {
		goto al
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if aT == aU {
		goto am
	}
	U = base.B2i32(uint32(aU) < uint32(aT)) - base.B2i32(uint32(aT) < uint32(aU))
u:
	if U != 0 {
		cC = U
		goto v
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	cy = 60
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	cz = 3600
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	aX = en*cy + eo*cz + ep
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	aY = eq*cy + er*cz + es
	if aX == aY {
		goto an
	}
	V = base.B2i32(uint32(aY) < uint32(aX)) - base.B2i32(uint32(aX) < uint32(aY))
i:
	if base.I32_extend8_s(V) < 1 {
		goto ao
	}
ak:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if cD == 2 {
		goto j
	}
	et = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	Fn2054(m, b+240, cD, et)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if eu == 0 {
		goto ap
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = du
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = du
	ht = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dt
	hu = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = ds
	hv = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = dr
	hw = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hw
	ev = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ev
b:
	if bS == 0 {
		goto a
	}
	goto m
w:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d0
	gf = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = gg
	aA = bO
	bR = bP
	bS = bQ
	goto n
e:
	Fn1261(m, b+32)
	a = m.M
	dq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dT
	bM = 0
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bN == -1 {
		G = bM
		goto d
	}
	bO = bM
	bP = bN
	bQ = 0
	goto w
x:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ge
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
y:
	Fn1268(m, b+200|4)
	a = m.M
	goto x
aq:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 253 < uint32((dP+-1)&255) {
		goto as
	}
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(dQ)
as:
	Fn2354(m, b+200, l2, l3, 2)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(b)+200))
	switch dR + 1 {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
	Fn1261(m, b+200)
	a = m.M
	goto x
P:
	aq = b + 32 | 4
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch dL {
	default:
	case 1:
		goto av
	case 2:
		bC = bB
		goto z
	}
A:
	dM = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dM
	fY = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fY
	do = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = do
	I = base.I32_wrap_i64(do)
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar == -1 {
		G = I
		goto d
	}
	as = base.B2i32(I == 2)
	if as == 0 {
		bO = I
		bP = ar
		bQ = as
		goto w
	}
	Fn472(m, b+240, b+8|4)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dN == 0 {
		aA = I
		bR = ar
		bS = as
		goto n
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f2
	Fn2024(m, b+280, b+200)
	a = m.M
	q = m.Env.Malloc(m, int32(72))
	a = m.M
	if q == 0 {
		goto ar
	}
	if l3 == 0 {
		at = 1
		goto B
	}
	J = m.Env.Malloc(m, l3)
	a = m.M
	if J == 0 {
		goto aq
	}
	if l3 == 0 {
		at = J
		goto B
	}
	base.MemoryCopy(m, J, l2, l3)
	at = J
B:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = -2147483574
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(q))) = -2147483643
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(q)+20)) = f3
	dO = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = dO
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto m
R:
	bA = dI
	goto S
z:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(bC)
	goto A
av:
	if bB&255 != 0 {
		goto A
	}
	bC = 0
	goto z
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ga
	Fn1261(m, b+32)
	a = m.M
	goto a
au:
	au = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if au == 0 {
		goto y
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bH = 0
	av = bH
	bI = bH
aw:
	r = dU + av*72
	aw = av
ax:
	ax = r + 16
	dV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if dV == -2147483583 {
		goto ay
	}
	ay = aw + 1
	if au != ay {
		r = r + 72
		aw = ay
		goto ax
	}
	if bI&1 != 0 {
		bL = ay
		goto C
	}
	goto y
at:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bv
	dp = bv & 65535
	Fn1793(m, b+240, b+120)
	a = m.M
	s = base.I32_wrap_i64(int64(uint64(bv) >> 32))
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	if dS != 1 {
		goto az
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f5
	K = 1
	L = *(*int32)(unsafe.Add(a, uint32(b)+260))
	N = *(*int32)(unsafe.Add(a, uint32(b)+256))
	af = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if base.B2i32(dp == 0) == 0 {
		goto aA
	}
	A = K
	B = N
	C = L
	D = s
	H = af
	goto c
az:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+242))
	if dp == 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bG
	if bG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto e
aA:
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if !(bD <= 1073741823) {
		A = K
		B = N
		C = L
		D = s
		H = af
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		A = K
		B = N
		C = L
		D = s
		H = af
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	A = K
	B = N
	C = L
	D = s
	H = af
	goto c
aB:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+204))
	A = 0
	B = ax
	C = bL
	D = dY
	H = f8
	goto c
C:
	goto aB
ay:
	dW = *(*int32)(unsafe.Add(a, uint32(r)+28))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = bJ
	f6 = *(*int64)(unsafe.Add(a, uint32(r)+20))
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f6
	Fn981(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = -2147483573
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = bJ
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = f7
	dX = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = dX
	bK = 1
	az = aw + bK
	if az != au {
		av = az
		bI = bK
		goto aw
	}
	bL = az
	goto C
D:
	Fn2347(m, l0, b+144, l2, l3)
	a = m.M
	goto b
E:
	F = m.G1
	ib = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ig
	goto D
aC:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bs = m.G1
	fF = m.G0
	u = fF - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(u))) = bs + 461977
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bs + 495508
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 319
	dd = m.G2
	dy = 32
	de = 8
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = base.I64_extend_i32_u(dd+28)<<(uint(dy)%64) | base.I64_extend_i32_u(u+de)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = base.I64_extend_i32_u(dd+de)<<(uint(dy)%64) | base.I64_extend_i32_u(u)
	fG = m.G1
	Fn217(m, fG+3518, u+16, bs+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	br = m.G1
	fD = m.G0
	t = fD - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(t))) = br + 461977
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = br + 495508
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 319
	db = m.G2
	dx = 32
	dc = 8
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = base.I64_extend_i32_u(db+28)<<(uint(dx)%64) | base.I64_extend_i32_u(t+dc)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = base.I64_extend_i32_u(db+dc)<<(uint(dx)%64) | base.I64_extend_i32_u(t)
	fE = m.G1
	Fn217(m, fE+3518, t+16, br+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	da = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if da == -1 {
		G = aA
		goto d
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	Fn2357(m, b+240, da, fB, bU, bT, l2, l3)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if fC == -1 {
		G = aA
		goto d
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ia
	goto b
ap:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2055(m, b+120, fm)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if fn != 2 {
		goto aG
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	fp = m.G0
	cW = 16
	z = fp - cW
	m.G0 = z
	bj = m.G1
	cX = fo & 255
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(bj+491036+cX))))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(bj+600592+cX<<2)))
	*(*int32)(unsafe.Add(a, uint32(z))) = fr
	fs = m.G2
	cY = 8
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = base.I64_extend_i32_u(fs+cY)<<32 | base.I64_extend_i32_u(z)
	Fn975(m, b+280, bj+2742, z+cY)
	a = m.M
	m.G0 = z + cW
	bw = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = bx
	dv = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = bw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = bx
	hD = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dv
	hE = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = dw
	hF = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = bw
	hG = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hG
	ft = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ft
	goto b
ao:
	cT = b + 252
	fc = m.G0
	d = fc - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967296
	fd = m.G2
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(fd+49)<<32 | base.I64_extend_i32_u(l1+76)
	cU = m.G1
	fe = Fn306(m, d+4, cU+518148, cU+3861, d+16)
	a = m.M
	if fe != 0 {
		goto aH
	}
	ff = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ff != bf {
		bh = bf
		goto aI
	}
	bg = 1
	Fn255(m, d+4, bf, bg, bg, bg)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = fg
aI:
	fh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fi = 84
	*(*uint8)(unsafe.Add(a, uint32(fh+bh))) = uint8(fi)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bh + 1
	fj = m.G2
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(fj+50)<<32 | base.I64_extend_i32_u(g)
	cV = m.G1
	fk = Fn306(m, d+4, cV+518148, cV+3861, d+16)
	a = m.M
	if fk == 0 {
		goto aJ
	}
aH:
	bi = m.G1
	Fn223(m, bi+461977, 55, d+31, bi+495508, bi+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cQ = b + 252
	e2 = m.G0
	c = e2 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4294967296
	e3 = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(e3+49)<<32 | base.I64_extend_i32_u(l1+56)
	cR = m.G1
	e4 = Fn306(m, c+4, cR+518148, cR+3861, c+16)
	a = m.M
	if e4 != 0 {
		goto aK
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e5 != bb {
		bd = bb
		goto aL
	}
	bc = 1
	Fn255(m, c+4, bb, bc, bc, bc)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = e6
aL:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e8 = 84
	*(*uint8)(unsafe.Add(a, uint32(e7+bd))) = uint8(e8)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bd + 1
	e9 = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(e9+50)<<32 | base.I64_extend_i32_u(f)
	cS = m.G1
	fa = Fn306(m, c+4, cS+518148, cS+3861, c+16)
	a = m.M
	if fa == 0 {
		goto aM
	}
aK:
	be = m.G1
	Fn223(m, be+461977, 55, c+31, be+495508, be+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4294967296
	eM = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(eM+49)<<32 | base.I64_extend_i32_u(l1+36)
	cK = m.G1
	eN = Fn306(m, b+240, cK+518148, cK+3861, b+200)
	a = m.M
	if eN != 0 {
		goto F
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+240))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if eO != a5 {
		a9 = a5
		goto H
	}
	Z = b + 240
	aa = 1
	eP = m.G0
	y = eP - 16
	m.G0 = y
	a6 = aa + a5
	if uint32(aa) <= uint32(a6) {
		goto aN
	}
	cL = 0
	Fn257(m, cL, cL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4294967296
	ew = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(ew+49)<<32 | base.I64_extend_i32_u(l1+16)
	cE = m.G1
	ex = Fn306(m, b+240, cE+518148, cE+3861, b+200)
	a = m.M
	if ex != 0 {
		goto G
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ey != aZ {
		a3 = aZ
		goto I
	}
	W = b + 240
	X = 1
	ez = m.G0
	x = ez - 16
	m.G0 = x
	a0 = X + aZ
	if uint32(X) <= uint32(a0) {
		goto aO
	}
	cF = 0
	Fn257(m, cF, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	P = b5
	goto f
X:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if aD == aE {
		goto aP
	}
	O = base.B2i32(uint32(aE) < uint32(aD)) - base.B2i32(uint32(aD) < uint32(aE))
	goto o
W:
	if bW == 0 {
		goto aQ
	}
	gi = Fn475(m, b+92)
	a = m.M
	gj = int64(*(*int32)(unsafe.Add(a, uint32(h)+4)))
	gk = int64(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	gl = int64(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	gm = int64(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	ag = gi - gj + gk*3600 + gl*60 + gm
aR:
	if bV == 0 {
		goto aS
	}
	gs = Fn475(m, l1+16)
	a = m.M
	gt = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	gu = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	gv = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	gw = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	ah = gs - gt + gu*3600 + gv*60 + gw
aT:
	if ag == ah {
		goto aU
	}
	P = base.B2i32(ah < ag) - base.B2i32(ag < ah)
	goto f
aQ:
	gn = int64(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	gp = Fn475(m, b+92)
	a = m.M
	gq = int64(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	gr = int64(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	ag = gn*3600 + gp + gq*60 + gr
	goto aR
aS:
	gx = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	gy = Fn475(m, l1+16)
	a = m.M
	gz = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	gA = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	ah = gx*3600 + gy + gz*60 + gA
	goto aT
aU:
	bX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b5 = base.B2i32(uint32(bY) < uint32(bX)) - base.B2i32(uint32(bX) < uint32(bY))
	goto p
aP:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	O = base.B2i32(uint32(b0) < uint32(bZ)) - base.B2i32(uint32(bZ) < uint32(b0))
	goto o
Y:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = base.B2i32(uint32(b4) < uint32(b3)) - base.B2i32(uint32(b3) < uint32(b4))
	goto f
r:
	R = cg
	goto g
ac:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if aJ == aK {
		goto aV
	}
	Q = base.B2i32(uint32(aK) < uint32(aJ)) - base.B2i32(uint32(aJ) < uint32(aK))
	goto q
ab:
	if b7 == 0 {
		goto aW
	}
	gB = Fn475(m, b+92)
	a = m.M
	gC = int64(*(*int32)(unsafe.Add(a, uint32(i)+4)))
	gD = int64(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	gE = int64(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	gF = int64(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	ai = gB - gC + gD*3600 + gE*60 + gF
aX:
	if b6 == 0 {
		goto aY
	}
	gK = Fn475(m, l1+36)
	a = m.M
	gL = int64(*(*int32)(unsafe.Add(a, uint32(e)+4)))
	gM = int64(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	gN = int64(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	gO = int64(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	aj = gK - gL + gM*3600 + gN*60 + gO
aZ:
	if ai == aj {
		goto a0
	}
	R = base.B2i32(aj < ai) - base.B2i32(ai < aj)
	goto g
aW:
	gG = int64(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	gH = Fn475(m, b+92)
	a = m.M
	gI = int64(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	gJ = int64(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	ai = gG*3600 + gH + gI*60 + gJ
	goto aX
aY:
	gP = int64(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	gQ = Fn475(m, l1+36)
	a = m.M
	gR = int64(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	gS = int64(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	aj = gP*3600 + gQ + gR*60 + gS
	goto aZ
a0:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cg = base.B2i32(uint32(b9) < uint32(b8)) - base.B2i32(uint32(b8) < uint32(b9))
	goto r
aV:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(i)+19)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	Q = base.B2i32(uint32(cb) < uint32(ca)) - base.B2i32(uint32(ca) < uint32(cb))
	goto q
ad:
	ce = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = base.B2i32(uint32(cf) < uint32(ce)) - base.B2i32(uint32(ce) < uint32(cf))
	goto g
t:
	T = cr
	goto h
ah:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if aP == aQ {
		goto a1
	}
	S = base.B2i32(uint32(aQ) < uint32(aP)) - base.B2i32(uint32(aP) < uint32(aQ))
	goto s
ag:
	if ci == 0 {
		goto a2
	}
	gT = Fn475(m, b+92)
	a = m.M
	gU = int64(*(*int32)(unsafe.Add(a, uint32(j)+4)))
	gV = int64(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	gW = int64(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	gX = int64(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	ak = gT - gU + gV*3600 + gW*60 + gX
a3:
	if ch == 0 {
		goto a4
	}
	g2 = Fn475(m, l1+56)
	a = m.M
	g3 = int64(*(*int32)(unsafe.Add(a, uint32(f)+4)))
	g4 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	g5 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	g6 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	al = g2 - g3 + g4*3600 + g5*60 + g6
a5:
	if ak == al {
		goto a6
	}
	T = base.B2i32(al < ak) - base.B2i32(ak < al)
	goto h
a2:
	gY = int64(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	gZ = Fn475(m, b+92)
	a = m.M
	g0 = int64(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	g1 = int64(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	ak = gY*3600 + gZ + g0*60 + g1
	goto a3
a4:
	g7 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	g8 = Fn475(m, l1+56)
	a = m.M
	g9 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	ha = int64(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	al = g7*3600 + g8 + g9*60 + ha
	goto a5
a6:
	cj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cr = base.B2i32(uint32(ck) < uint32(cj)) - base.B2i32(uint32(cj) < uint32(ck))
	goto t
a1:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(j)+19)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	S = base.B2i32(uint32(cm) < uint32(cl)) - base.B2i32(uint32(cl) < uint32(cm))
	goto s
ai:
	cp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = base.B2i32(uint32(cq) < uint32(cp)) - base.B2i32(uint32(cp) < uint32(cq))
	goto h
v:
	V = cC
	goto i
am:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if aV == aW {
		goto a7
	}
	U = base.B2i32(uint32(aW) < uint32(aV)) - base.B2i32(uint32(aV) < uint32(aW))
	goto u
al:
	if ct == 0 {
		goto a8
	}
	hb = Fn475(m, b+92)
	a = m.M
	hc = int64(*(*int32)(unsafe.Add(a, uint32(k)+4)))
	hd = int64(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	he = int64(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	hf = int64(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	am = hb - hc + hd*3600 + he*60 + hf
a9:
	if cs == 0 {
		goto ba
	}
	hk = Fn475(m, l1+76)
	a = m.M
	hl = int64(*(*int32)(unsafe.Add(a, uint32(g)+4)))
	hm = int64(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	hn = int64(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	ho = int64(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	an = hk - hl + hm*3600 + hn*60 + ho
bb:
	if am == an {
		goto bc
	}
	V = base.B2i32(an < am) - base.B2i32(am < an)
	goto i
a8:
	hg = int64(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	hh = Fn475(m, b+92)
	a = m.M
	hi = int64(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	hj = int64(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	am = hg*3600 + hh + hi*60 + hj
	goto a9
ba:
	hp = int64(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	hq = Fn475(m, l1+76)
	a = m.M
	hr = int64(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	hs = int64(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	an = hp*3600 + hq + hr*60 + hs
	goto bb
bc:
	cu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cC = base.B2i32(uint32(cv) < uint32(cu)) - base.B2i32(uint32(cu) < uint32(cv))
	goto v
a7:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+19)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	U = base.B2i32(uint32(cx) < uint32(cw)) - base.B2i32(uint32(cw) < uint32(cx))
	goto u
an:
	cA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = base.B2i32(uint32(cB) < uint32(cA)) - base.B2i32(uint32(cA) < uint32(cB))
	goto i
I:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eH = 84
	*(*uint8)(unsafe.Add(a, uint32(eG+a3))) = uint8(eH)
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = a3 + 1
	eI = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(eI+50)<<32 | base.I64_extend_i32_u(l1)
	cJ = m.G1
	eJ = Fn306(m, b+240, cJ+518148, cJ+3861, b+200)
	a = m.M
	if eJ != 0 {
		goto G
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eK
	hx = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hx
	o = m.Env.Malloc(m, int32(72))
	a = m.M
	if o == 0 {
		goto aF
	}
	if l3 == 0 {
		a4 = 1
		goto J
	}
	Y = m.Env.Malloc(m, l3)
	a = m.M
	if Y == 0 {
		goto aE
	}
	if l3 == 0 {
		a4 = Y
		goto J
	}
	base.MemoryCopy(m, Y, l2, l3)
	a4 = Y
J:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(o))) = -2147483643
	hy = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = hy
	eL = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = eL
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
bd:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	a3 = eF
	goto I
aO:
	cG = *(*int32)(unsafe.Add(a, uint32(W)))
	eA = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cH = 8
	cI = cG << 1
	if uint32(a0) < uint32(cI) {
		goto be
	}
	a1 = a0
bf:
	if uint32(a1) < uint32(cH) {
		goto bg
	}
	a2 = a1
bh:
	Fn259(m, x+4, cG, eA, a2, X, X)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if eB != 1 {
		goto bi
	}
	eC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn257(m, eC, eD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	a1 = cI
	goto bf
bg:
	a2 = cH
	goto bh
bi:
	eE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = a2
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = eE
	m.G0 = x + 16
	goto bd
H:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eX = 84
	*(*uint8)(unsafe.Add(a, uint32(eW+a9))) = uint8(eX)
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = a9 + 1
	eY = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(eY+50)<<32 | base.I64_extend_i32_u(e)
	cP = m.G1
	eZ = Fn306(m, b+240, cP+518148, cP+3861, b+200)
	a = m.M
	if eZ != 0 {
		goto F
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e0
	hz = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hz
	p = m.Env.Malloc(m, int32(72))
	a = m.M
	if p == 0 {
		goto aD
	}
	if l3 == 0 {
		ba = 1
		goto K
	}
	ab = m.Env.Malloc(m, l3)
	a = m.M
	if ab == 0 {
		goto aC
	}
	if l3 == 0 {
		ba = ab
		goto K
	}
	base.MemoryCopy(m, ab, l2, l3)
	ba = ab
K:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(p))) = -2147483643
	hA = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(p)+28)) = hA
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = e1
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
bj:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+248))
	a9 = eV
	goto H
aN:
	cM = *(*int32)(unsafe.Add(a, uint32(Z)))
	eQ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cN = 8
	cO = cM << 1
	if uint32(a6) < uint32(cO) {
		goto bk
	}
	a7 = a6
bl:
	if uint32(a7) < uint32(cN) {
		goto bm
	}
	a8 = a7
bn:
	Fn259(m, y+4, cM, eQ, a8, aa, aa)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if eR != 1 {
		goto bo
	}
	eS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn257(m, eS, eT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	a7 = cO
	goto bl
bm:
	a8 = cN
	goto bn
bo:
	eU = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = a8
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = eU
	m.G0 = y + 16
	goto bj
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -2147483628
	Fn2347(m, l0, b+240, l2, l3)
	a = m.M
	goto b
aM:
	fb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = fb
	hB = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(cQ))) = hB
	m.G0 = c + 32
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -2147483629
	Fn2347(m, l0, b+240, l2, l3)
	a = m.M
	goto b
aJ:
	fl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = fl
	hC = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(cT))) = hC
	m.G0 = d + 32
	goto bq
aG:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hI
	fu = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fu
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	l = b + 76
	n = b + 96
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	c0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if cZ&c0 != 0 {
		goto br
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	if bl == bm {
		goto bs
	}
	ac = base.B2i32(uint32(bm) < uint32(bl)) - base.B2i32(uint32(bl) < uint32(bm))
L:
	if ac != 0 {
		c9 = ac
		goto M
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	c5 = 60
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	c6 = 3600
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	bp = fv*c5 + fw*c6 + fx
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	bq = fy*c5 + fz*c6 + fA
	if bp == bq {
		goto bt
	}
	ad = base.B2i32(uint32(bq) < uint32(bp)) - base.B2i32(uint32(bp) < uint32(bq))
k:
	switch ad & 255 {
	case 0:
		goto bu
	case 1:
		goto bv
	default:
	}
	if bk&1 != 0 {
		goto E
	}
	goto j
N:
	E = m.G1
	h1 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h5
	goto D
bv:
	if bk&1 != 0 {
		goto j
	}
	goto N
bu:
	if bk&1 == 0 {
		goto N
	}
	goto E
M:
	ad = c9
	goto k
bs:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	if bn == bo {
		goto bw
	}
	ac = base.B2i32(uint32(bo) < uint32(bn)) - base.B2i32(uint32(bn) < uint32(bo))
	goto L
br:
	if c0 == 0 {
		goto bx
	}
	hJ = Fn475(m, b+92)
	a = m.M
	hK = int64(*(*int32)(unsafe.Add(a, uint32(l)+4)))
	hL = int64(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	hM = int64(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	hN = int64(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	ao = hJ - hK + hL*3600 + hM*60 + hN
by:
	if cZ == 0 {
		goto bz
	}
	hS = Fn475(m, b+112)
	a = m.M
	hT = int64(*(*int32)(unsafe.Add(a, uint32(n)+4)))
	hU = int64(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	hV = int64(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	hW = int64(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	ap = hS - hT + hU*3600 + hV*60 + hW
bA:
	if ao == ap {
		goto bB
	}
	ad = base.B2i32(ap < ao) - base.B2i32(ao < ap)
	goto k
bx:
	hO = int64(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	hP = Fn475(m, b+92)
	a = m.M
	hQ = int64(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	hR = int64(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	ao = hO*3600 + hP + hQ*60 + hR
	goto by
bz:
	hX = int64(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	hY = Fn475(m, b+112)
	a = m.M
	hZ = int64(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	h0 = int64(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	ap = hX*3600 + hY + hZ*60 + h0
	goto bA
bB:
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c9 = base.B2i32(uint32(c2) < uint32(c1)) - base.B2i32(uint32(c1) < uint32(c2))
	goto M
bw:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+19)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+19)))
	ac = base.B2i32(uint32(c4) < uint32(c3)) - base.B2i32(uint32(c3) < uint32(c4))
	goto L
bt:
	c7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ad = base.B2i32(uint32(c8) < uint32(c7)) - base.B2i32(uint32(c7) < uint32(c8))
	goto k
U:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if di != 0 {
		goto bC
	}
	v = m.Env.Malloc(m, int32(72))
	a = m.M
	if v == 0 {
		goto bD
	}
	if l3 == 0 {
		bu = 1
		goto O
	}
	ae = m.Env.Malloc(m, l3)
	a = m.M
	if ae == 0 {
		goto bE
	}
	if l3 == 0 {
		bu = ae
		goto O
	}
	base.MemoryCopy(m, ae, l2, l3)
	bu = ae
O:
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(v)+28)) = 22
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = -2147483575
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(v))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	fH = m.G1
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = fH + 39192
	goto a
bE:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn2060(m, b+240, G, dh)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if fO == 1 {
		dz = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = dz
		dA = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = dA
		dB = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = dB
		dC = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = dC
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+244)) = dC
		ih = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ih
		*(*int64)(unsafe.Add(a, uint32(b)+252)) = dB
		ii = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ii
		*(*int64)(unsafe.Add(a, uint32(b)+260)) = dA
		ij = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ij
		*(*int64)(unsafe.Add(a, uint32(b)+268)) = dz
		ik = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ik
		fP = *(*int32)(unsafe.Add(a, uint32(b)+272))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fP
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	if w != 0 {
		goto bF
	}
	dj = 0
bG:
	Fn1786(m, b+200, di, fJ, fI, fM, fL, fK, fN, dj)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if fQ != 1 {
		goto bH
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = dG
	il = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dF
	im = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = dE
	in = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = in
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = dD
	io = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = io
	fR = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fR
	if w == 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dk {
		goto a
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dl
	if dl != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
bF:
	dj = b + 120
	goto bG
bH:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if w == 0 {
		goto l
	}
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dm {
		goto l
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dn
	if dn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fS
	goto a
}
func Fn2479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c5, b, c6, G, c7, br, bs, C, bt, bu, c8, bv, c9, bw, da, bx int32
	var db, by, r, aR, bz, aa, bA, bB, aS, D, s, h, i, j, dc, e int32
	var E, aT, T, c, dd, de, df, dg, dh, di, bC, bD, ak, dj, bE, bF int32
	var al, aU, bG, am, t, an, dk, ab, bH, dl, dm, aV, ao, dn, H, aW int32
	var bI, do, bJ, aX, dp, dq, dr, ds, dt, aY, ac, bK, bL, bM, aZ, du int32
	var I, a0, bN, dv, bO, a1, dw, dx, dy, dz, dA, bP, ap, bQ, dB, aq int32
	var dC, J, a2, bR, dD, bS, a3, dE, dF, dG, dH, dI, ar, bT, ad, bU int32
	var dJ, dK, dL, dM, dN, dO, a4, a5, a6, a7, g, d, a8, f, bV, k int32
	var bW, bX, dP, dQ, bY, bZ, as, b0, b1, at, b2, b3, b4, b5, K, ae int32
	var dR, dS, dT, dU, dV, b6, dW, dX, a9, au, dY, av, b7, dZ, z, ba int32
	var b8, b9, u, aw, ca, cb, ax, cc, cd, L, bb, ce, d0, af, d1, ay int32
	var d2, N, bc, cf, bd, cg, d3, ch, be, bf, d4, d5, d6, d7, d8, d9 int32
	var bg, bh, ci, bi, bj, cj, ck, cl, cm, bk, ea, O, bl, cn, eb, co int32
	var bm, ec, ed, ee, ef, eg, cp, az, cq, aA, cr, cs, ct, cu, cv, cw int32
	var aB, eh, ag, ah, ai, aj, ei, ej, cx, cy, P, Q, R, S, ek, el int32
	var cz, cA, v, w, x, y, aC, cB, cC, aD, cD, cE, l, n, o, p int32
	var q, aE, cF, cG, aF, cH, cI, aG, aH, aI, aJ, em, U, F, B, bn int32
	var cJ, cK, cL, cM, bo, aK, cN, aL, cO, en, A, bp, cP, cQ, cR, V int32
	var W, X, Y, Z, bq, cS, cT, cU, cV, cW, cX, cY, cZ, c0, aM, aN int32
	var aO, aP, aQ, eo, c1, c2 int32
	var c3, c4, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC int64
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int64
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 int64
	var e9 int64
	c5 = m.G0
	b = c5 - 480
	m.G0 = b
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if br == 2 {
		goto J
	}
	bs = br
K:
	Fn2520(m, b+408, c6, G, bs&3)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if bt != -1 {
		goto L
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bu + 1
M:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	da = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	db = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(C)+8))
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		goto N
	}
	aR = 8
	bz = c8 + aR
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 34359738368
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = C
	Fn2531(m, b+40, b+408)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(bA)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c4
	ep = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c4
	eq = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eu
	bB = b + 324
	aS = b + 124
	D = b + 464
	s = bv
	h = aR
	i = aa
	j = aa
a:
	Fn2531(m, b+408, b+144)
	a = m.M
	ev = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	ew = *(*int64)(unsafe.Add(a, uint32(aS)))
	ex = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ex
	dc = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	ey = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ey
	e = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ez = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dc
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eA
	T = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eB
	if aT == -2 {
		U = s
		F = h
		B = i
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dd
	eC = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eD
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(de)
	df = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = df + 1
	if aT == -1 {
		goto O
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dg
	eE = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eF
	V = aT
	W = e
	X = E
	Y = c
	Z = T
f:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cS = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cS {
		goto q
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = cT
	if cT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
q:
	Fn2532(m, b+104)
	a = m.M
	cU = V
	cV = W
	cW = X
	cX = Y
	cY = Z
P:
	Fn1268(m, b+28)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cZ {
		goto r
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c0
	if c0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	aM = cU
	aN = cV
	aO = cW
	aP = cX
	aQ = cY
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0))) = aM
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = e9
	eo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eo
	c1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c1 {
		goto n
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c2
	if c2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	m.G0 = b + 480
	return
J:
	bs = c7
	goto K
c:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cJ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cJ {
		goto s
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = cK
	if cK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
s:
	Fn2532(m, b+104)
	a = m.M
	if B == 0 {
		goto Q
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cM = 0
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		cR = bo
		goto t
	}
	aK = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		cR = aK
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	aM = cM
	aN = aK
	aO = cL
	aP = F
	aQ = B
	goto m
L:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e6
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = bt
	goto n
N:
	em = m.G1
	Fn167(m, em+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	di = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = T
	Fn1876(m, b+208, bv+aR, b+192, l3)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(b)+208))
	switch bC + 1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	case 3:
		goto T
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eT
	dK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(b)+224))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+220))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+216))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+212))
	l = bC
	n = dL
	o = dO
	p = dN
	q = dM
b:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if T != 0 {
		goto U
	}
	if 1073741823 < aE {
		goto g
	}
	cF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cF
	if cF == 0 {
		goto u
	}
g:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != 0 {
		goto V
	}
	if 1073741823 < aF {
		V = l
		W = n
		X = o
		Y = p
		Z = q
		goto f
	}
	cH = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		V = l
		W = n
		X = o
		Y = p
		Z = q
		goto f
	}
W:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	V = l
	W = n
	X = o
	Y = p
	Z = q
	goto f
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = aG
	h = aH
	i = aI
	j = aJ
	goto a
d:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if T != 0 {
		goto X
	}
	if 1073741823 < aC {
		goto i
	}
	cB = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB == 0 {
		goto v
	}
i:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != 0 {
		goto Y
	}
	if 1073741823 < aD {
		s = v
		h = w
		i = x
		j = y
		goto a
	}
	cD = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD != 0 {
		s = v
		h = w
		i = x
		j = y
		goto a
	}
	aG = v
	aH = w
	aI = x
	aJ = y
	goto h
w:
	bV = 0
	k = base.B2i32(dh != bV) & base.B2i32(di == -2)
	if k != 0 {
		goto Z
	}
	bW = bV
aa:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(bW)
	if c9&1 != 0 {
		goto ab
	}
	Fn1876(m, b+264, bz, b+200, l3)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if bX == -1 {
		K = a8
		goto x
	}
	L = bX
	bb = a8
ac:
	switch L {
	case 0:
		goto ad
	default:
	case 2:
		goto ae
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+284))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e2
	eh = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eh
	ag = *(*int32)(unsafe.Add(a, uint32(b)+280))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+276))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+272))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if f == 0 {
		l = L
		n = ag
		o = aj
		p = ai
		q = ah
		goto b
	}
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[20])))
	if 0 < ej {
		goto af
	}
	Fn224(m, f)
	a = m.M
	l = L
	n = ag
	o = aj
	p = ai
	q = ah
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a7
	Fn1887(m, b+248)
	a = m.M
	g = a4
	d = a5
	a8 = a6
	f = 0
	goto w
ag:
	a4 = aU
	a5 = bG
	a6 = am
	a7 = t + 72
	goto o
ah:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn1261(m, b+208)
	a = m.M
	v = s
	w = h
	x = i
	y = j
	goto d
R:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	g = h
	d = i
	a8 = j
	f = dJ
	goto w
S:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+216))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ak
	bE = bD * 72
	bF = ak + bE
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bF
	if bD == 0 {
		a4 = h
		a5 = i
		a6 = j
		a7 = ak
		goto o
	}
	al = 0
	aU = h
	bG = i
	am = j
ak:
	t = ak + al
	an = *(*int32)(unsafe.Add(a, uint32(t+56)))
	if an == -2 {
		goto ag
	}
	eG = *(*int64)(unsafe.Add(a, uint32(t+60)))
	*(*int64)(unsafe.Add(a, uint32(bB))) = eG
	dk = *(*int32)(unsafe.Add(a, uint32(t+68)))
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = an
	eH = *(*int64)(unsafe.Add(a, uint32(t)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eN
	ab = m.Env.Malloc(m, int32(5))
	a = m.M
	if ab == 0 {
		goto aj
	}
	bH = m.G1
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(ab)+4)) = uint8(dl)
	dm = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(ab))) = dm
	if an == -1 {
		goto al
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if aV != an {
		goto y
	}
	ao = b + 320
	dn = m.G0
	H = dn - 16
	m.G0 = H
	aW = 4
	bI = *(*int32)(unsafe.Add(a, uint32(ao)))
	do = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bJ = bI << 1
	if uint32(aW) < uint32(bJ) {
		goto am
	}
	aX = aW
an:
	Fn259(m, H+aW, bI, do, aX, 8, 16)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if dp != 1 {
		goto ao
	}
	dq = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn257(m, dq, dr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	a4 = ar
	a5 = ad
	a6 = ad
	a7 = bF
	goto o
z:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bK
	base.MemoryCopy(m, b+408, b+264, int32(72))
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bL + 1
aq:
	Fn2522(m, b+336, E, c)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if bM == -1 {
		goto ar
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if aZ != bM {
		goto A
	}
	du = m.G0
	I = du - 16
	m.G0 = I
	a0 = 4
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	dv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bO = bN << 1
	if uint32(a0) < uint32(bO) {
		goto as
	}
	a1 = a0
at:
	Fn259(m, I+a0, bN, dv, a1, 8, 16)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if dw != 1 {
		goto au
	}
	dx = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn257(m, dx, dy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	ac = m.Env.Malloc(m, int32(48))
	a = m.M
	if ac == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(ac))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 3
	bK = 1
	goto z
y:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+324))
	aY = dt + aV<<4
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(aY))) = 21474836480
	bK = aV + 1
	goto z
am:
	aX = bJ
	goto an
ao:
	ds = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aX
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = ds
	m.G0 = H + 16
	goto y
B:
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = bQ
	base.MemoryCopy(m, b+336, b+408, int32(72))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if am != dB {
		ar = aU
		goto C
	}
	aq = b + 28
	dC = m.G0
	J = dC - 16
	m.G0 = J
	a2 = 4
	bR = *(*int32)(unsafe.Add(a, uint32(aq)))
	dD = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bS = bR << 1
	if uint32(a2) < uint32(bS) {
		goto av
	}
	a3 = a2
aw:
	Fn259(m, J+a2, bR, dD, a3, 8, 72)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if dE != 1 {
		goto ax
	}
	dF = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn257(m, dF, dG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	ap = m.Env.Malloc(m, int32(48))
	a = m.M
	if ap == 0 {
		goto ah
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(ap))) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 3
	bQ = 1
	goto B
A:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+468))
	bP = dA + aZ<<4
	eO = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(bP))) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = eP
	bQ = aZ + 1
	goto B
as:
	a1 = bO
	goto at
au:
	dz = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = dz
	m.G0 = I + 16
	goto A
C:
	bT = 72
	base.MemoryCopy(m, ar+j*72+al, b+336, bT)
	ad = am + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	bU = al + bT
	if bE != bU {
		al = bU
		aU = ar
		bG = ad
		am = ad
		goto ak
	}
	goto ap
ay:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ar = dI
	goto C
av:
	a3 = bS
	goto aw
ax:
	dH = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(aq))) = a3
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = dH
	m.G0 = J + 16
	goto ay
Z:
	bW = bA
	goto aa
x:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if f == 0 {
		goto az
	}
	Fn547(m, b+408, r, f, ae)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if dR == 0 {
		goto aA
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+436))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eV
	dS = *(*int32)(unsafe.Add(a, uint32(b)+444))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(b)+424))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+420))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+416))
	b6 = 1
	l = b6
	n = dT
	o = b6
	p = dV
	q = dU
	goto b
ab:
	if d == 0 {
		goto aB
	}
	if f == 0 {
		goto j
	}
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[20])))
	if 0 < dQ {
		goto aC
	}
	Fn224(m, f)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if T != 0 {
		goto aD
	}
	if 1073741823 < as {
		goto k
	}
	b0 = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 == 0 {
		goto D
	}
k:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != 0 {
		goto aE
	}
	if 1073741823 < at {
		U = k
		F = g
		B = d
		goto c
	}
	b2 = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		U = k
		F = g
		B = d
		goto c
	}
aF:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	U = k
	F = g
	B = d
	goto c
aB:
	Fn1876(m, b+264, bz, b+200, l3)
	a = m.M
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if b5 != -1 {
		L = b5
		bb = b4
		goto ac
	}
	K = b4
	goto x
aC:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto j
D:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto k
aD:
	if 1073741823 < as {
		goto k
	}
	b1 = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto k
	}
	goto D
aE:
	if 1073741823 < at {
		U = k
		F = g
		B = d
		goto c
	}
	b3 = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		U = k
		F = g
		B = d
		goto c
	}
	goto aF
e:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if T != 0 {
		goto aG
	}
	if 1073741823 < aw {
		goto l
	}
	ca = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca == 0 {
		goto E
	}
l:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != 0 {
		goto aH
	}
	if 1073741823 < ax {
		s = u
		h = g
		i = d
		j = K
		goto a
	}
	cc = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		s = u
		h = g
		i = d
		j = K
		goto a
	}
	aG = u
	aH = g
	aI = d
	aJ = K
	goto h
aA:
	if da == 0 {
		u = k
		goto e
	}
	dY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(dY) <= uint32(bw) {
		u = k
		goto e
	}
	av = m.Env.Malloc(m, int32(10))
	a = m.M
	if av == 0 {
		goto aI
	}
	b7 = m.G1
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(b7)+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(av)+8)) = uint16(dZ)
	eW = *(*int64)(unsafe.Add(a, uint32(b7)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(av))) = eW
	z = m.Env.Malloc(m, int32(72))
	a = m.M
	if z == 0 {
		goto aJ
	}
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ba {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ba + 1
aK:
	b8 = -1
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = b8
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = bw
	*(*int64)(unsafe.Add(a, uint32(z)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = av
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 10
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(z))) = b8
	b9 = 1
	l = 0
	n = ba
	o = b9
	p = z
	q = b9
	goto b
az:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[20])))
	if !(0 < dX) {
		Fn224(m, ae)
		a = m.M
		u = k
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a9 {
		u = a9
		goto e
	}
	au = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = au
	if au != 0 {
		u = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	u = au
	goto e
aJ:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto l
aG:
	if 1073741823 < aw {
		goto l
	}
	cb = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto l
	}
	goto E
aH:
	if 1073741823 < ax {
		s = u
		h = g
		i = d
		j = K
		goto a
	}
	cd = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd != 0 {
		s = u
		h = g
		i = d
		j = K
		goto a
	}
	aG = u
	aH = g
	aI = d
	aJ = K
	goto h
p:
	if f == 0 {
		v = P
		w = Q
		x = R
		y = S
		goto d
	}
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[20])))
	if 0 < el {
		goto aL
	}
	Fn224(m, f)
	a = m.M
	v = P
	w = Q
	x = R
	y = S
	goto d
ae:
	Fn1261(m, b+264)
	a = m.M
	P = k
	Q = g
	R = d
	S = bb
	goto p
aM:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if k != 0 {
		goto aN
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+272))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	af = *(*int32)(unsafe.Add(a, uint32(b)+276))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(af) <= uint32(d1-d) {
		goto aO
	}
	ay = b + 28
	d2 = m.G0
	N = d2 - 16
	m.G0 = N
	bc = af + d
	if uint32(af) <= uint32(bc) {
		goto aP
	}
	cf = 0
	Fn257(m, cf, cf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn1268(m, b+264|4)
	a = m.M
	P = k
	Q = g
	R = d
	S = bb
	goto p
F:
	if d0 == 0 {
		goto aQ
	}
	m.Env.Free(m, ce)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	P = cv
	Q = cw
	R = aB
	S = aB
	goto p
G:
	ci = 72
	bi = ce
	bj = bg + bh*ci
	cj = af * ci
	ck = bh
aR:
	base.MemoryCopy(m, b+408, bi, int32(72))
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cl + 1
aS:
	Fn2522(m, b+336, E, c)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if cm == -1 {
		goto aT
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if bk != cm {
		goto H
	}
	ea = m.G0
	O = ea - 16
	m.G0 = O
	bl = 4
	cn = *(*int32)(unsafe.Add(a, uint32(D)))
	eb = *(*int32)(unsafe.Add(a, uint32(D)+4))
	co = cn << 1
	if uint32(bl) < uint32(co) {
		goto aU
	}
	bm = bl
aV:
	Fn259(m, O+bl, cn, eb, bm, 8, 16)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if ec != 1 {
		goto aW
	}
	ed = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn257(m, ed, ee)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	if af == 0 {
		cv = k
		cw = g
		aB = d
		goto F
	}
	bg = g
	bh = d
	goto G
aX:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bg = d8
	bh = d9
	goto G
aP:
	bd = 4
	cg = *(*int32)(unsafe.Add(a, uint32(ay)))
	d3 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ch = cg << 1
	if uint32(bc) < uint32(ch) {
		goto aY
	}
	be = bc
aZ:
	if uint32(be) < uint32(bd) {
		goto a0
	}
	bf = be
a1:
	Fn259(m, N+bd, cg, d3, bf, 8, 72)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if d4 != 1 {
		goto a2
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn257(m, d5, d6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	be = ch
	goto aZ
a0:
	bf = bd
	goto a1
a2:
	d7 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bf
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = d7
	m.G0 = N + 16
	goto aX
a3:
	cv = cs
	cw = bg
	aB = ct
	goto F
I:
	aA = 72
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cq
	cr = b + 336
	base.MemoryCopy(m, cr, b+408, aA)
	base.MemoryCopy(m, bj, cr, aA)
	cs = bj + aA
	ct = ck + 1
	cu = cj + -72
	if cu != 0 {
		bi = bi + aA
		bj = cs
		cj = cu
		ck = ct
		goto aR
	}
	goto a3
aT:
	az = m.Env.Malloc(m, int32(48))
	a = m.M
	if az == 0 {
		goto aM
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(az))) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 3
	cq = 1
	goto I
H:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+468))
	cp = eg + bk<<4
	eX = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(cp))) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(cp)+8)) = eY
	cq = bk + 1
	goto I
aU:
	bm = co
	goto aV
aW:
	ef = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ef
	m.G0 = O + 16
	goto H
af:
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		l = L
		n = ag
		o = aj
		p = ai
		q = ah
		goto b
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	if cy != 0 {
		l = L
		n = ag
		o = aj
		p = ai
		q = ah
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = L
	n = ag
	o = aj
	p = ai
	q = ah
	goto b
aL:
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		v = P
		w = Q
		x = R
		y = S
		goto d
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cA
	if cA != 0 {
		v = P
		w = Q
		x = R
		y = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	v = P
	w = Q
	x = R
	y = S
	goto d
v:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto i
X:
	if 1073741823 < aC {
		goto i
	}
	cC = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cC
	if cC != 0 {
		goto i
	}
	goto v
Y:
	if 1073741823 < aD {
		s = v
		h = w
		i = x
		j = y
		goto a
	}
	cE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		s = v
		h = w
		i = x
		j = y
		goto a
	}
	aG = v
	aH = w
	aI = x
	aJ = y
	goto h
u:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto g
U:
	if 1073741823 < aE {
		goto g
	}
	cG = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cG
	if cG != 0 {
		goto g
	}
	goto u
V:
	if 1073741823 < aF {
		V = l
		W = n
		X = o
		Y = p
		Z = q
		goto f
	}
	cI = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cI
	if cI != 0 {
		V = l
		W = n
		X = o
		Y = p
		Z = q
		goto f
	}
	goto W
t:
	aM = cM
	aN = cR
	aO = cL
	aP = F
	aQ = B
	goto m
Q:
	if db == 0 {
		goto a4
	}
	cN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(cN) < uint32(bx) {
		goto a5
	}
a4:
	Fn1268(m, b+28)
	a = m.M
	aM = -1
	aN = U
	aO = r
	aP = F
	aQ = B
	goto m
a5:
	aL = m.Env.Malloc(m, int32(10))
	a = m.M
	if aL == 0 {
		goto a6
	}
	cO = m.G1
	en = int32(*(*uint16)(unsafe.Add(a, uint32(cO)+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(aL)+8)) = uint16(en)
	e7 = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(aL))) = e7
	A = m.Env.Malloc(m, int32(72))
	a = m.M
	if A == 0 {
		goto a7
	}
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bp {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bp + 1
a8:
	cP = -1
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = cP
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = cN
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = bx
	*(*int64)(unsafe.Add(a, uint32(A)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = 45097156633
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(A))) = cP
	cQ = 1
	cU = 0
	cV = bp
	cW = cQ
	cX = A
	cY = cQ
	goto P
a7:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2631(m *base.Module) int32 {
	c := m.M
	var a, b int32
	a = m.G1
	b = *(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[50])))
	return b
}
func Fn2711(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var hD, b, ep, eq, cm, cn, er, a4, ap, V, a5, es, a6, et, hE, hF int32
	var hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, s, aq, eu, ar, ev, co int32
	var ew, ex, cp, ey, ez, as, eA, eB, eC, v, eD, cq, eE, eF, a7, eG int32
	var eH, eI, a8, a9, hQ, ba, bb, cr, bc, eJ, hR, eK, eL, q, t, eM int32
	var w, cs, eN, eO, eP, eQ, at, ct, cu, eR, hS, x, eS, cv, bd, eT int32
	var cw, cx, eU, eV, hT, hU, hV, hW, hX, hY, hZ, eW, be, cy, au, g int32
	var bf, y, ad, ae, av, j, aw, bg, cz, z, ax, bh, A, W, bi, X int32
	var af, bj, ag, ay, az, aA, n, Y, aB, k, Z, h0, eX, cA, eY, eZ int32
	var cB, h1, h2, aC, h3, e0, bk, h4, e1, cC, e2, h5, aD, h6, bl, cD int32
	var e3, e4, h7, cE, h8, h9, ia, ib, e5, e6, ic, aE, id, bm, ie, e7 int32
	var cF, e8, ig, aF, ih, bn, cG, e9, fa, ii, cH, ij, ik, il, im, fb int32
	var fc, in, fd, cI, io, ip, aG, bo, iq, fe, cJ, ff, ir, aH, is, bp int32
	var cK, fg, fh, it, cL, iu, iv, iw, ix, fi, fj, iy, iz, iA, iB, iC int32
	var fk, B, iD, iE, iF, iG, fl, C, iH, iI, aI, r, fm, fn, bq, aa int32
	var cM, br, cN, fo, fp, ah, cO, cP, cQ, fq, iJ, iK, fr, D, iL, iM int32
	var cR, cS, fs, cT, cU, cV, ft, fu, fv, iN, iO, fw, E, iP, iQ, bs int32
	var cW, bt, cX, aJ, iR, iS, fx, F, iT, iU, fy, aK, bu, cY, iV, iW int32
	var fz, G, iX, iY, fA, fB, iZ, fC, cZ, bv, c0, c1, c2, c3, c4, fD int32
	var c5, bw, c6, c7, fE, fF, i0, i1, fG, H, i2, i3, fH, i4, fI, c8 int32
	var c9, ab, bx, da, ac, db, dc, by, dd, ai, aL, de, bz, aM, bA, aj int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, bB, ds, bC int32
	var aN, fJ, i5, aO, fK, fL, aP, dt, du, bD, fM, dv, fN, fO, bE, dw int32
	var fP, fQ, fR, i6, dx, fS, fT, dy, fU, i7, i8, fV, I, i9, ja, jb int32
	var jc, fW, J, jd, je, jf, jg, fX, K, jh, ji, fY, jj, dz, dA, jk int32
	var dB, dC, dD, fZ, f0, f1, dE, dF, dG, f2, aQ, f3, bF, jl, jm, f4 int32
	var L, jn, jo, jp, jq, f5, N, jr, js, f6, dH, f7, bG, f8, dI, f9 int32
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, dJ, dK, dL, bH, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, bI, dY, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, bJ, ed, ee, ef, gC int32
	var bK, bL, aR, bM, aS, ak, bN, aT, bO, aU, al, aV, bP, bQ, bR, bS int32
	var bT, bU, aW, aX, aY, aZ, a0, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, gD, gE, jt, gF, a1, u, a2, eg, eh, o, p, b5, gG, am, ei int32
	var gH, a3, l, h, ju, an, b6, jv, b7, jw, c, jx, jy, jz, jA, jB int32
	var jC, jD, jE, jF, gI, O, jG, jH, jI, b8, jJ, d, jK, jL, jM, jN int32
	var jO, jP, jQ, jR, b9, gJ, ej, jS, gK, ao, jT, ca, gL, ek, jU, gM int32
	var jV, jW, gN, P, jX, jY, jZ, j0, gO, Q, j1, j2, j3, cb, j4, e int32
	var j5, j6, j7, j8, j9, ka, kb, cc, kc, cd, kd, f, ke, kf, kg, kh int32
	var ki, kj, kk, gP, el, kl, em, km, en, kn, eo, ko, ce, i, kp, cf int32
	var gQ, gR, gS, gT, kq, cg, gU, gV, gW, gX, kr, ch, gY, gZ, g0, g1 int32
	var g2, ks, kt, g3, R, ku, kv, kw, kx, g4, S, ky, kz, kA, kB, g5 int32
	var T, kC, kD, kE, kF, g6, U, kG, kH int32
	var g7, g8, g9, kI, ha, kJ, hb, hc, hd, he, hf, hg, hh, hi, hj, hk int64
	var hl, hm, hn, ci, ho, hp, hq, cj, hr, hs, ht, hu, ck, hv, hw, cl int64
	var hx, hy, hz, hA, hB, hC int64
	hD = m.G0
	b = hD - 640
	m.G0 = b
	ep = l2 + 72
	eq = 255
	base.MemoryCopy(m, b+9, ep, eq)
	cm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+327)))
	if l1&eq != 0 {
		a4 = cm
		goto x
	}
	if cm < 0 {
		goto y
	}
	er = cm << 1
	if uint32(er) < 4 {
		goto z
	}
	a4 = er + -4
x:
	ap = 32 - base.I32_clz(cn)
	V = a4 << (uint(ap) % 32)
	a5 = int32(1) << (uint(ap) % 32)
	if uint32(V) < uint32(a5) {
		goto A
	}
	es = V - a5
	if 2147483646 < uint32(es) {
		goto B
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+340))
	if l1&255 != 0 {
		goto C
	}
	if a6 == 0 {
		goto D
	}
	et = a6 + -1
	if et < 0 {
		goto E
	}
	s = et << 1
F:
	if 1073741823 < uint32(V) {
		goto a
	}
	aq = V << 2
	if 2147483645 <= uint32(aq) {
		goto a
	}
	if aq != 0 {
		goto G
	}
	ar = 4
	ev = 0
H:
	if uint32(V) < 2 {
		ew = ar
		goto I
	}
	co = aq + -4
	if co == 0 {
		goto J
	}
	base.MemoryFill(m, ar, int32(0), co)
J:
	ew = co + ar
I:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(ew))) = ex
	if 178956971 <= uint32(s) {
		goto a
	}
	cp = s * 12
	if cp != 0 {
		goto K
	}
	ez = ex
	as = 4
L:
	if uint32(s) < 2 {
		goto M
	}
	eA = s + -1
	eB = 3
	eC = eA & eB
	if uint32(s+-2) < uint32(eB) {
		eF = as
		goto N
	}
	v = as
	eD = eA & -4
O:
	g7 = 17179869184
	*(*int64)(unsafe.Add(a, uint32(v))) = g7
	g8 = 4
	*(*int64)(unsafe.Add(a, uint32(v+40))) = g8
	g9 = 0
	*(*int64)(unsafe.Add(a, uint32(v+32))) = g9
	*(*int64)(unsafe.Add(a, uint32(v+24))) = g7
	*(*int64)(unsafe.Add(a, uint32(v+16))) = g8
	*(*int64)(unsafe.Add(a, uint32(v+8))) = g9
	cq = v + 48
	eE = eD + -4
	if eE != 0 {
		v = cq
		eD = eE
		goto O
	}
	if eC == 0 {
		a8 = cq
		goto f
	}
	eF = cq
N:
	a7 = eF
	eG = eC
P:
	*(*int64)(unsafe.Add(a, uint32(a7))) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(a7+8))) = 0
	eH = a7 + 12
	eI = eG + -1
	if eI != 0 {
		a7 = eH
		eG = eI
		goto P
	}
	a8 = eH
f:
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a8))) = 17179869184
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	if a9 != 0 {
		goto R
	}
	cr = 4
g:
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	if bc == 0 {
		ha = 0
		goto S
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = eJ + 1
	if eJ < 0 {
		goto T
	}
	kI = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	ha = kI
S:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = ha
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = a4
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+352)))
	*(*uint8)(unsafe.Add(a, uint32(b)+608)) = uint8(hR)
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cn + 1
	kJ = *(*int64)(unsafe.Add(a, uint32(l2)+328))
	eK = b + 328
	eL = 255
	base.MemoryCopy(m, eK, b+9, eL)
	hb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kJ
	*(*uint8)(unsafe.Add(a, uint32(b)+583)) = uint8(cn)
	switch l1 & eL {
	default:
	case 1:
		goto U
	case 2:
		goto V
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 1073741823 < uint32(q) {
		goto a
	}
	t = q << 2
	if 2147483645 <= uint32(t) {
		goto a
	}
	if t != 0 {
		goto W
	}
	w = 4
X:
	if uint32(q) < 2 {
		goto Y
	}
	cs = t + -4
	if cs == 0 {
		goto Z
	}
	base.MemoryFill(m, w, int32(0), cs)
Z:
	eN = cs + w
aa:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(eN))) = eO
	if t != 0 {
		goto ab
	}
	eQ = eO
	at = 4
ac:
	if uint32(q) < 2 {
		cu = at
		goto ad
	}
	ct = t + -4
	if ct == 0 {
		goto ae
	}
	base.MemoryFill(m, at, int32(0), ct)
ae:
	cu = ct + at
ad:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(cu))) = eR
	hS = *(*int32)(unsafe.Add(a, uint32(b)+316))
	x = hS
	eS = cu
	cv = base.B2i32(eQ == eR)
	bd = at
af:
	if x <= -1 {
		goto a
	}
	if x != 0 {
		goto ag
	}
	cw = 1
ah:
	if q == 0 {
		gF = l0
		a1 = l2
		u = b
		a2 = x
		eg = x
		eh = ap
		o = a5
		p = q
		b5 = w
		gG = cv
		am = bd
		ei = cw
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(l2)+344))
	eV = eU << 2
	hT = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	hU = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	hV = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	hW = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	hX = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	hY = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	hZ = *(*int32)(unsafe.Add(a, uint32(l2)+348))
	eW = 0
	be = l0
	cy = l1
	au = l2
	g = b
	bf = ep
	y = x
	ad = hY
	ae = ap
	av = a5
	j = eW
	aw = q
	bg = hW
	cz = eS
	z = cx
	ax = hX
	bh = hV
	A = eK
	W = w
	bi = cv
	X = bd
	af = cw
	bj = cx + q*20
	ag = eU
	ay = bd + eV
	az = w + eV
	aA = b + 329
	n = hT
	Y = hU
	aB = hZ
	k = eW
	Z = cx
ai:
	if k == aw {
		goto aj
	}
	if uint32(k) < 2 {
		goto ak
	}
	h0 = base.B2i32(k == ag)
	if k == ag {
		goto al
	}
	if k != aB {
		goto am
	}
al:
	if h0 == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = j
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
ao:
	ip = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if ip == 0 {
		goto ap
	}
	aG = g + 264
	bo = *(*int32)(unsafe.Add(a, uint32(z+k*20)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(aG)+60))
	fe = int32(uint32(j) >> (uint(iq) % 32))
	if uint32(fe) < 2 {
		goto aq
	}
	if bo == 0 {
		goto ar
	}
	cJ = fe + -2
	ff = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if uint32(ff) <= uint32(cJ) {
		goto as
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	aH = ir + cJ*12
	is = *(*int32)(unsafe.Add(a, uint32(aG)+36))
	bp = bo
	cK = is + 4
at:
	if uint32(n) <= uint32(bp) {
		fj = bp
		goto i
	}
	fg = Y + bp<<3
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	it = *(*int32)(unsafe.Add(a, uint32(fg)))
	cL = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	iu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cL != iu {
		goto au
	}
	Fn2653(m, aH)
	a = m.M
au:
	iv = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(iv+cL<<2))) = it
	*(*int32)(unsafe.Add(a, uint32(aG)+36)) = cK
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = cL + 1
	if fh != 0 {
		bp = fh
		cK = cK + 4
		goto at
	}
ap:
	aI = *(*int32)(unsafe.Add(a, uint32(g)+268))
	r = *(*int32)(unsafe.Add(a, uint32(g)+272))
	fm = *(*int32)(unsafe.Add(a, uint32(z+k*20)))
	if fm == 0 {
		goto av
	}
	fn = 0
	bq = cy
	aa = fn
	cM = fn
	br = fm
aw:
	if uint32(ad) <= uint32(br) {
		goto ax
	}
	cN = ax + br*9
	fo = *(*int32)(unsafe.Add(a, uint32(cN)+5))
	fp = *(*int32)(unsafe.Add(a, uint32(cN)+1))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if uint32(aa) < uint32(ah) {
		goto ay
	}
	bs = bq
	cW = cM
	bt = aa
j:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(A+ah))))
	if cW&1 == 0 {
		goto az
	}
	if bs&255 == cX {
		aK = bs
		goto k
	}
az:
	aJ = j + cX
	if fp == 1 {
		goto aA
	}
	if uint32(aJ) < uint32(r) {
		fy = fp
		goto l
	}
	iR = m.G1
	iS = m.G0
	fx = 32
	F = iS - fx
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aJ
	iT = m.G2
	hg = base.I64_extend_i32_u(iT+fx) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = hg | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = hg | base.I64_extend_i32_u(F+12)
	iU = m.G1
	Fn217(m, iU+1375, F+16, iR+519092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	kE = m.G1
	kF = m.G0
	g6 = 32
	U = kF - g6
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = el
	kG = m.G2
	hC = base.I64_extend_i32_u(kG+g6) << 32
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = hC | base.I64_extend_i32_u(U+8)
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = hC | base.I64_extend_i32_u(U+12)
	kH = m.G1
	Fn217(m, kH+1375, U+16, kE+519864)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	kA = m.G1
	kB = m.G0
	g5 = 32
	T = kB - g5
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = em
	kC = m.G2
	hB = base.I64_extend_i32_u(kC+g5) << 32
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = hB | base.I64_extend_i32_u(T+8)
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = hB | base.I64_extend_i32_u(T+12)
	kD = m.G1
	Fn217(m, kD+1375, T+16, kA+519880)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	kw = m.G1
	kx = m.G0
	g4 = 32
	S = kx - g4
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = en
	ky = m.G2
	hA = base.I64_extend_i32_u(ky+g4) << 32
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = hA | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = hA | base.I64_extend_i32_u(S+12)
	kz = m.G1
	Fn217(m, kz+1375, S+16, kw+519896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	ks = m.G1
	kt = m.G0
	g3 = 32
	R = kt - g3
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = eo
	ku = m.G2
	hz = base.I64_extend_i32_u(ku+g3) << 32
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = hz | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = hz | base.I64_extend_i32_u(R+12)
	kv = m.G1
	Fn217(m, kv+1375, R+16, ks+519912)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = g2 + 640
	return
d:
	kp = *(*int32)(unsafe.Add(a, uint32(i)+264))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if uint32(kp) <= uint32(cf) {
		goto aF
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(i)+268))
	if cf != 0 {
		goto aG
	}
	m.Env.Free(m, gQ)
	a = m.M
	gT = 4
aH:
	*(*int32)(unsafe.Add(a, uint32(i)+264)) = cf
	*(*int32)(unsafe.Add(a, uint32(i)+268)) = gT
aF:
	kq = *(*int32)(unsafe.Add(a, uint32(i)+288))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+296))
	if uint32(kq) <= uint32(cg) {
		goto aI
	}
	gU = *(*int32)(unsafe.Add(a, uint32(i)+292))
	if cg != 0 {
		goto aJ
	}
	m.Env.Free(m, gU)
	a = m.M
	gX = 4
aK:
	*(*int32)(unsafe.Add(a, uint32(i)+288)) = cg
	*(*int32)(unsafe.Add(a, uint32(i)+292)) = gX
aI:
	kr = *(*int32)(unsafe.Add(a, uint32(i)+276))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+284))
	if uint32(kr) <= uint32(ch) {
		goto aL
	}
	gY = *(*int32)(unsafe.Add(a, uint32(i)+280))
	if ch != 0 {
		goto aM
	}
	m.Env.Free(m, gY)
	a = m.M
	g1 = 4
aN:
	*(*int32)(unsafe.Add(a, uint32(i)+276)) = ch
	*(*int32)(unsafe.Add(a, uint32(i)+280)) = g1
aL:
	base.MemoryCopy(m, ce+4, i+264, int32(348))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	g2 = i
	goto m
h:
	if eg == 0 {
		goto n
	}
	gH = int32(4) << (uint(eh) % 32)
	a3 = 0
aO:
	if a3 == a2 {
		goto aP
	}
	l = a3 << (uint(eh) % 32)
	h = *(*int32)(unsafe.Add(a, uint32(u)+272))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(ei+a3))))
	if ju != 0 {
		goto aQ
	}
	if uint32(h) < uint32(l) {
		goto aR
	}
	an = h - l
	if uint32(o) <= uint32(an) {
		goto aS
	}
	b6 = 0
	jv = m.G1
	b7 = jv + 519960
	jw = m.G0
	c = jw - 32
	m.G0 = c
	if uint32(an) < uint32(b6) {
		goto aT
	}
	if uint32(an) < uint32(o) {
		goto aU
	}
	jx = m.G2
	ci = base.I64_extend_i32_u(jx+32) << 32
	if uint32(b6) <= uint32(o) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ci | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ci | base.I64_extend_i32_u(c+8)
	jy = m.G1
	Fn217(m, jy+1206, c+16, b7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	jt = *(*int32)(unsafe.Add(a, uint32(ak)+316))
	gF = aR
	a1 = aS
	u = ak
	a2 = aT
	eg = jt
	eh = aU
	o = al
	p = aV
	b5 = aW
	gG = aX
	am = aY
	ei = aZ
	goto h
a:
	gE = m.G1
	Fn217(m, gE+202154, 35, gE+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn194(m, 4, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn194(m, 4, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn194(m, 4, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn2712(m, 1, l2, b+264)
	a = m.M
	ce = l0
	i = b
	goto d
U:
	Fn2712(m, 0, l2, b+264)
	a = m.M
	ce = l0
	i = b
	goto d
T:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	hO = m.G1
	hP = m.G1
	Fn296(m, hP+76355, 43, hO+519800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	hM = m.G1
	hN = m.G1
	Fn296(m, hN+76355, 43, hM+519816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	hK = m.G1
	hL = m.G1
	Fn296(m, hL+76355, 43, hK+519848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	hI = m.G1
	hJ = m.G1
	Fn296(m, hJ+76355, 43, hI+519768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	hG = m.G1
	hH = m.G1
	Fn296(m, hH+76355, 43, hG+519784)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 2147483646
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = base.I64_extend_i32_u(es)
	g2 = b
	goto m
C:
	if a6 != 0 {
		s = a6 + -1
		goto F
	}
	hE = m.G1
	hF = m.G1
	Fn296(m, hF+76355, 43, hE+519832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if s == 0 {
		goto Q
	}
	a8 = as
	goto f
a0:
	Fn194(m, 4, cp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	Fn194(m, 4, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	eu = m.Env.Malloc(m, aq)
	a = m.M
	if eu == 0 {
		goto a1
	}
	ar = eu
	ev = V
	goto H
K:
	ey = m.Env.Malloc(m, cp)
	a = m.M
	if ey == 0 {
		goto a0
	}
	ez = s
	as = ey
	goto L
R:
	hQ = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	ba = a9 << 2
	bb = m.Env.Malloc(m, ba)
	a = m.M
	if bb == 0 {
		goto aZ
	}
	if ba == 0 {
		cr = bb
		goto g
	}
	base.MemoryCopy(m, bb, hQ, ba)
	cr = bb
	goto g
W:
	eM = Fn252(m, t, 4)
	a = m.M
	if eM == 0 {
		goto aY
	}
	w = eM
	goto X
Y:
	if q != 0 {
		eN = w
		goto aa
	}
	x = a4
	eS = w
	cv = 1
	bd = 4
	goto af
ab:
	eP = Fn252(m, t, 4)
	a = m.M
	if eP == 0 {
		goto aX
	}
	eQ = q
	at = eP
	goto ac
a2:
	Fn194(m, 1, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	eT = Fn2713(m, x, 1)
	a = m.M
	if eT == 0 {
		goto a2
	}
	cw = eT
	goto ah
b:
	gD = b3 + 20
	if gD == a0 {
		goto aW
	}
	be = aR
	cy = bM
	au = aS
	g = ak
	bf = bN
	y = aT
	ad = bO
	ae = aU
	av = al
	j = b4 + al
	aw = aV
	bg = bP
	cz = bQ
	z = bR
	ax = bS
	bh = bT
	A = bU
	W = aW
	bi = aX
	X = aY
	af = aZ
	bj = a0
	ag = bV
	ay = bW
	az = bX
	aA = bY
	n = bZ
	Y = b0
	aB = b1
	k = b2 + 1
	Z = gD
	goto ai
c:
	aR = be
	bM = bK
	aS = au
	ak = g
	bN = bf
	aT = y
	bO = ad
	aU = ae
	al = av
	aV = aw
	bP = bg
	bQ = bL
	bR = z
	bS = ax
	bT = bh
	bU = A
	aW = W
	aX = bi
	aY = X
	aZ = af
	a0 = bj
	bV = ag
	bW = ay
	bX = az
	bY = aA
	bZ = n
	b0 = Y
	b1 = aB
	b2 = k
	b3 = Z
	b4 = j
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(g)+624)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+620)) = Z
	fH = *(*int32)(unsafe.Add(a, uint32(z+k*20)))
	*(*int32)(unsafe.Add(a, uint32(g)+636)) = g + 616
	*(*int32)(unsafe.Add(a, uint32(g)+632)) = g + 612
	*(*int32)(unsafe.Add(a, uint32(g)+628)) = g + 264
	if fH != 0 {
		goto a3
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+328)))
	f7 = be
	bG = i4
	f8 = au
	dI = g
	f9 = bf
	ga = y
	gb = ad
	gc = 1
	gd = ae
	ge = 0
	gf = av
	gg = aw
	gh = bg
	gi = z
	gj = ax
	gk = bh
	gl = A
	gm = W
	gn = bi
	gp = X
	gq = af
	gr = bj
	gs = ag
	gt = ay
	gu = az
	gv = aA
	gw = n
	gx = Y
	gy = aB
	gz = k
	gA = Z
	gB = cA
a4:
	Fn2715(m, dI+620, ge, bG, 1)
	a = m.M
	dJ = f7
	dK = bG
	dL = f8
	bH = dI
	dM = f9
	dN = ga
	dO = gb
	dP = gc
	dQ = gd
	dR = gf
	dS = gg
	dT = gh
	dU = bG
	dV = gi
	dW = gj
	dX = gk
	bI = gl
	dY = gm
	dZ = gn
	d0 = gp
	d1 = gq
	d2 = gr
	d3 = gs
	d4 = gt
	d5 = gu
	d6 = gv
	d7 = gw
	d8 = gx
	d9 = gy
	ea = gz
	eb = gA
	ec = gB
a5:
	if dP == 256 {
		aR = dJ
		bM = dK
		aS = dL
		ak = bH
		bN = dM
		aT = dN
		bO = dO
		aU = dQ
		al = dR
		aV = dS
		bP = dT
		bQ = dU
		bR = dV
		bS = dW
		bT = dX
		bU = bI
		aW = dY
		aX = dZ
		aY = d0
		aZ = d1
		a0 = d2
		bV = d3
		bW = d4
		bX = d5
		bY = d6
		bZ = d7
		b0 = d8
		b1 = d9
		b2 = ea
		b3 = eb
		b4 = ec
		goto b
	}
	bJ = dP
	ed = dU
a6:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bI+bJ))))
	if ed&255 == ee {
		ef = ed
		goto a7
	}
	Fn2715(m, bH+620, bJ, ee, 1)
	a = m.M
	ef = ee
a7:
	gC = bJ + 1
	if gC == 256 {
		aR = dJ
		bM = dK
		aS = dL
		ak = bH
		bN = dM
		aT = dN
		bO = dO
		aU = dQ
		al = dR
		aV = dS
		bP = dT
		bQ = ef
		bR = dV
		bS = dW
		bT = dX
		bU = bI
		aW = dY
		aX = dZ
		aY = d0
		aZ = d1
		a0 = d2
		bV = d3
		bW = d4
		bX = d5
		bY = d6
		bZ = d7
		b0 = d8
		b1 = d9
		b2 = ea
		b3 = eb
		b4 = ec
		goto b
	}
	bJ = gC
	ed = ef
	goto a6
a8:
	iF = m.G1
	iG = m.G0
	fl = 32
	C = iG - fl
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cI
	iH = m.G2
	hd = base.I64_extend_i32_u(iH+fl) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = hd | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = hd | base.I64_extend_i32_u(C+12)
	iI = m.G1
	Fn217(m, iI+1375, C+16, iF+520056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	iB = m.G1
	iC = m.G0
	fk = 32
	B = iC - fk
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = cB
	iD = m.G2
	hc = base.I64_extend_i32_u(iD+fk) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = hc | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = hc | base.I64_extend_i32_u(B+12)
	iE = m.G1
	Fn217(m, iE+1375, B+16, iB+520040)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	iz = m.G1
	iA = m.G1
	Fn296(m, iA+76355, 43, iz+519352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	fd = k << 2
	*(*int32)(unsafe.Add(a, uint32(W+fd))) = 0
	*(*int32)(unsafe.Add(a, uint32(X+fd))) = j
	cI = int32(uint32(j) >> (uint(ae) % 32))
	if uint32(y) <= uint32(cI) {
		goto a8
	}
	io = 1
	*(*uint8)(unsafe.Add(a, uint32(af+cI))) = uint8(io)
	goto ao
am:
	*(*int32)(unsafe.Add(a, uint32(g)+612)) = j
	cA = j + av
	*(*int32)(unsafe.Add(a, uint32(g)+616)) = cA
	eY = k << 2
	*(*int32)(unsafe.Add(a, uint32(W+eY))) = j
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+616))
	*(*int32)(unsafe.Add(a, uint32(X+eY))) = eZ
	cB = int32(uint32(eZ) >> (uint(ae) % 32))
	if uint32(y) <= uint32(cB) {
		goto a9
	}
	h1 = 1
	*(*uint8)(unsafe.Add(a, uint32(af+cB))) = uint8(h1)
	h2 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if h2 == 0 {
		goto o
	}
	aC = g + 264
	h3 = *(*int32)(unsafe.Add(a, uint32(g)+612))
	e0 = z + k*20
	bk = *(*int32)(unsafe.Add(a, uint32(e0)+8))
	h4 = *(*int32)(unsafe.Add(a, uint32(aC)+60))
	e1 = int32(uint32(h3) >> (uint(h4) % 32))
	if uint32(e1) < 2 {
		goto ba
	}
	if bk == 0 {
		goto bb
	}
	cC = e1 + -2
	e2 = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if uint32(e2) <= uint32(cC) {
		goto bc
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	aD = h5 + cC*12
	h6 = *(*int32)(unsafe.Add(a, uint32(aC)+36))
	bl = bk
	cD = h6 + 4
bd:
	if uint32(n) <= uint32(bl) {
		e6 = bl
		goto p
	}
	e3 = Y + bl<<3
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(e3)))
	cE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if cE != h8 {
		goto be
	}
	Fn2653(m, aD)
	a = m.M
be:
	h9 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(h9+cE<<2))) = h7
	*(*int32)(unsafe.Add(a, uint32(aC)+36)) = cD
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cE + 1
	if e4 != 0 {
		bl = e4
		cD = cD + 4
		goto bd
	}
	aE = g + 264
	id = *(*int32)(unsafe.Add(a, uint32(g)+616))
	bm = *(*int32)(unsafe.Add(a, uint32(e0)+8))
	ie = *(*int32)(unsafe.Add(a, uint32(aE)+60))
	e7 = int32(uint32(id) >> (uint(ie) % 32))
	if uint32(e7) < 2 {
		goto bf
	}
	if bm == 0 {
		goto bg
	}
	cF = e7 + -2
	e8 = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if uint32(e8) <= uint32(cF) {
		goto bh
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	aF = ig + cF*12
	ih = *(*int32)(unsafe.Add(a, uint32(aE)+36))
	bn = bm
	cG = ih + 4
bi:
	if uint32(n) <= uint32(bn) {
		fc = bn
		goto q
	}
	e9 = Y + bn<<3
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(e9)))
	cH = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cH != ij {
		goto bj
	}
	Fn2653(m, aF)
	a = m.M
bj:
	ik = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(ik+cH<<2))) = ii
	*(*int32)(unsafe.Add(a, uint32(aE)+36)) = cG
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = cH + 1
	if fa != 0 {
		bn = fa
		cG = cG + 4
		goto bi
	}
	goto o
ak:
	eX = k << 2
	*(*int32)(unsafe.Add(a, uint32(W+eX))) = j
	*(*int32)(unsafe.Add(a, uint32(X+eX))) = j
	bK = cy
	bL = cz
	goto c
p:
	ic = m.G1
	Fn234(m, e6, n, ic+519124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	e5 = m.G1
	Fn217(m, e5+68596, 73, e5+518756)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	if uint32(n) <= uint32(bk) {
		e6 = bk
		goto p
	}
	ib = m.G1
	Fn234(m, cC, e2, ib+518772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	ia = m.G1
	Fn247(m, ia+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	in = m.G1
	Fn234(m, fc, n, in+519124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	fb = m.G1
	Fn217(m, fb+68596, 73, fb+518756)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	if uint32(n) <= uint32(bm) {
		fc = bm
		goto q
	}
	im = m.G1
	Fn234(m, cF, e8, im+518772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	il = m.G1
	Fn247(m, il+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iy = m.G1
	Fn234(m, fj, n, iy+519124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	fi = m.G1
	Fn217(m, fi+68596, 73, fi+518756)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if uint32(n) <= uint32(bo) {
		fj = bo
		goto i
	}
	ix = m.G1
	Fn234(m, cJ, ff, ix+518772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	iw = m.G1
	Fn247(m, iw+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	i0 = m.G1
	i1 = m.G0
	fG = 32
	H = i1 - fG
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = fF
	i2 = m.G2
	hi = base.I64_extend_i32_u(i2+fG) << 32
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = hi | base.I64_extend_i32_u(H+8)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = hi | base.I64_extend_i32_u(H+12)
	i3 = m.G1
	Fn217(m, i3+1375, H+16, i0+519108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if c1 == 256 {
		bK = c0
		bL = c2
		goto c
	}
	c3 = c0
	c4 = c1
	fD = c2
bk:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(A+c4))))
	if c3&255 == c5 {
		c6 = c3
		c7 = fD
		goto bl
	}
	bw = j + c5
	if uint32(r) <= uint32(bw) {
		fF = bw
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aI+bw<<2))) = 0
	c6 = c5
	c7 = bw
bl:
	fE = c4 + 1
	if fE == 256 {
		bK = c6
		bL = c7
		goto c
	}
	c3 = c6
	c4 = fE
	fD = c7
	goto bk
t:
	bv = j + cZ&255
	if uint32(r) <= uint32(bv) {
		fF = bv
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aI+bv<<2))) = 0
	c0 = cZ
	c1 = fC
	c2 = bv
	goto s
av:
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+328)))
	fC = 1
	cZ = iZ
	goto t
bm:
	if 255 < uint32(cY) {
		bK = aK
		bL = bu
		goto c
	}
	fA = bt + 2
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(A+cY))))
	if aK&255 == fB {
		c0 = aK
		c1 = fA
		c2 = bu
		goto s
	}
	fC = fA
	cZ = fB
	goto t
bn:
	iV = m.G1
	iW = m.G0
	fz = 32
	G = iW - fz
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aJ
	iX = m.G2
	hh = base.I64_extend_i32_u(iX+fz) << 32
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = hh | base.I64_extend_i32_u(G+8)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = hh | base.I64_extend_i32_u(G+12)
	iY = m.G1
	Fn217(m, iY+1375, G+16, iV+519108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	iN = m.G1
	iO = m.G0
	fw = 32
	E = iO - fw
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = fv
	iP = m.G2
	hf = base.I64_extend_i32_u(iP+fw) << 32
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = hf | base.I64_extend_i32_u(E+8)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = hf | base.I64_extend_i32_u(E+12)
	iQ = m.G1
	Fn217(m, iQ+1375, E+16, iN+519108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	cR = cQ
	cS = aA + aa
	fs = aa ^ -1 + ah
bp:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if cR&255 == cT {
		cV = cR
		goto bq
	}
	cU = j + cT
	if uint32(r) <= uint32(cU) {
		fv = cU
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aI+cU<<2))) = 0
	cV = cT
bq:
	ft = 1
	fu = fs + -1
	if fu != 0 {
		cR = cV
		cS = cS + ft
		fs = fu
		goto bp
	}
	bs = cV
	cW = ft
	bt = ah
	goto j
ax:
	iJ = m.G1
	iK = m.G0
	fr = 32
	D = iK - fr
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = br
	iL = m.G2
	he = base.I64_extend_i32_u(iL+fr) << 32
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = he | base.I64_extend_i32_u(D+8)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = he | base.I64_extend_i32_u(D+12)
	iM = m.G1
	Fn217(m, iM+1375, D+16, iJ+531592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(A+aa))))
	if cM&base.B2i32(bq&255 == cO) != 0 {
		cQ = bq
		goto br
	}
	cP = j + cO
	if uint32(r) <= uint32(cP) {
		fv = cP
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aI+cP<<2))) = 0
	cQ = cO
br:
	fq = 1
	if aa+fq != ah {
		goto bo
	}
	bs = cQ
	cW = fq
	bt = ah
	goto j
k:
	bu = 1
	cY = bt + bu
	if fo == 0 {
		goto bm
	}
	bq = aK
	aa = cY
	cM = bu
	br = fo
	goto aw
l:
	*(*int32)(unsafe.Add(a, uint32(aI+aJ<<2))) = fy
	aK = cX
	goto k
aA:
	if uint32(r) <= uint32(aJ) {
		goto bn
	}
	fy = 0
	goto l
a3:
	fI = 0
	c8 = be
	c9 = au
	ab = g
	bx = bf
	da = y
	ac = ad
	db = fI
	dc = ae
	by = fI
	dd = av
	ai = aw
	aL = bg
	de = cz
	bz = z
	aM = ax
	bA = bh
	aj = A
	df = W
	dg = bi
	dh = X
	di = af
	dj = bj
	dk = ag
	dl = ay
	dm = az
	dn = aA
	do = n
	dp = Y
	dq = aB
	dr = k
	bB = Z
	ds = cA
	bC = fH
bs:
	if uint32(ac) <= uint32(bC) {
		goto bt
	}
	aN = aM + bC*9
	fJ = *(*int32)(unsafe.Add(a, uint32(aN)+5))
	i5 = *(*int32)(unsafe.Add(a, uint32(aN)+1))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if uint32(aO) <= uint32(by) {
		f0 = aN
		f1 = db
		dE = by
		dF = de
		goto bu
	}
	fK = aN
	fL = db
	aP = by
	dt = de
bv:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aj+aP))))
	if fL&1 == 0 {
		goto bw
	}
	if dt&255 == du {
		dB = fK
		dC = dt
		goto bx
	}
bw:
	bD = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if bD != 0 {
		goto by
	}
	fY = 0
bz:
	jj = *(*int32)(unsafe.Add(a, uint32(ab)+612))
	dz = jj + du
	dA = *(*int32)(unsafe.Add(a, uint32(ab)+272))
	if uint32(dA) <= uint32(dz) {
		goto bA
	}
	jk = *(*int32)(unsafe.Add(a, uint32(ab)+268))
	*(*int32)(unsafe.Add(a, uint32(jk+dz<<2))) = fY
	dB = dA
	dC = du
bx:
	dD = 1
	fZ = aP + dD
	if fZ != aO {
		fK = dB
		fL = dD
		aP = fZ
		dt = dC
		goto bv
	}
	f0 = dB
	f1 = dD
	dE = aO
	dF = dC
bu:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aj+aO))))
	if f1&1 == 0 {
		goto bB
	}
	f2 = 255
	if dF&f2 == dG&f2 {
		aQ = dF
		goto bC
	}
bB:
	Fn2715(m, ab+620, aO, dG, i5)
	a = m.M
	aQ = dG
bC:
	f3 = 1
	bF = dE + f3
	if fJ != 0 {
		db = f3
		by = bF
		de = aQ
		bC = fJ
		goto bs
	}
	if 255 < uint32(bF) {
		aR = c8
		bM = f0
		aS = c9
		ak = ab
		bN = bx
		aT = da
		bO = ac
		aU = dc
		al = dd
		aV = ai
		bP = aL
		bQ = aQ
		bR = bz
		bS = aM
		bT = bA
		bU = aj
		aW = df
		aX = dg
		aY = dh
		aZ = di
		a0 = dj
		bV = dk
		bW = dl
		bX = dm
		bY = dn
		bZ = do
		b0 = dp
		b1 = dq
		b2 = dr
		b3 = bB
		b4 = ds
		goto b
	}
	f6 = dE + 2
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aj+bF))))
	if aQ&255 == dH {
		dJ = c8
		dK = dH
		dL = c9
		bH = ab
		dM = bx
		dN = da
		dO = ac
		dP = f6
		dQ = dc
		dR = dd
		dS = ai
		dT = aL
		dU = aQ
		dV = bz
		dW = aM
		dX = bA
		bI = aj
		dY = df
		dZ = dg
		d0 = dh
		d1 = di
		d2 = dj
		d3 = dk
		d4 = dl
		d5 = dm
		d6 = dn
		d7 = do
		d8 = dp
		d9 = dq
		ea = dr
		eb = bB
		ec = ds
		goto a5
	}
	f7 = c8
	bG = dH
	f8 = c9
	dI = ab
	f9 = bx
	ga = da
	gb = ac
	gc = f6
	gd = dc
	ge = bF
	gf = dd
	gg = ai
	gh = aL
	gi = bz
	gj = aM
	gk = bA
	gl = aj
	gm = df
	gn = dg
	gp = dh
	gq = di
	gr = dj
	gs = dk
	gt = dl
	gu = dm
	gv = dn
	gw = do
	gx = dp
	gy = dq
	gz = dr
	gA = bB
	gB = ds
	goto a4
bt:
	jp = m.G1
	jq = m.G0
	f5 = 32
	N = jq - f5
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bC
	jr = m.G2
	hn = base.I64_extend_i32_u(jr+f5) << 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = hn | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = hn | base.I64_extend_i32_u(N+12)
	js = m.G1
	Fn217(m, js+1375, N+16, jp+531592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	jl = m.G1
	jm = m.G0
	f4 = 32
	L = jm - f4
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = dA
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = dz
	jn = m.G2
	hm = base.I64_extend_i32_u(jn+f4) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = hm | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = hm | base.I64_extend_i32_u(L+12)
	jo = m.G1
	Fn217(m, jo+1375, L+16, jl+519076)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	goto bD
by:
	if uint32(ai) <= uint32(bD) {
		fU = bD
		goto bE
	}
	fM = bD
bF:
	dv = bz + fM*20
	fN = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	if fN != 0 {
		goto bG
	}
	fO = *(*int32)(unsafe.Add(a, uint32(dv)))
	if fO == 0 {
		goto e
	}
	bE = fO
bH:
	if uint32(ac) <= uint32(bE) {
		goto bI
	}
	dw = aM + bE*9
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	fQ = aP & 255
	if uint32(fQ) <= uint32(fP) {
		goto bJ
	}
	fR = *(*int32)(unsafe.Add(a, uint32(dw)+5))
	if fR != 0 {
		bE = fR
		goto bH
	}
e:
	dy = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	if uint32(dy) < uint32(ai) {
		fM = dy
		goto bF
	}
	fU = dy
bE:
	i7 = m.G1
	i8 = m.G0
	fV = 32
	I = i8 - fV
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = fU
	i9 = m.G2
	hj = base.I64_extend_i32_u(i9+fV) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = hj | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = hj | base.I64_extend_i32_u(I+12)
	ja = m.G1
	Fn217(m, ja+1375, I+16, i7+531560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	jf = m.G1
	jg = m.G0
	fX = 32
	K = jg - fX
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = dx
	jh = m.G2
	hl = base.I64_extend_i32_u(jh+fX) << 32
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = hl | base.I64_extend_i32_u(K+8)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = hl | base.I64_extend_i32_u(K+12)
	ji = m.G1
	Fn217(m, ji+1375, K+16, jf+531576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	jb = m.G1
	jc = m.G0
	fW = 32
	J = jc - fW
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bE
	jd = m.G2
	hk = base.I64_extend_i32_u(jd+fW) << 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = hk | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = hk | base.I64_extend_i32_u(J+12)
	je = m.G1
	Fn217(m, je+1375, J+16, jb+531592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	if fT != 1 {
		fY = fT
		goto bz
	}
	goto e
bG:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(bx+aP))))
	dx = fN + i6
	if uint32(aL) <= uint32(dx) {
		goto bK
	}
	fS = bA + dx<<2
	goto v
bJ:
	if fP != fQ {
		goto e
	}
	fS = dw + 1
	goto v
n:
	el = *(*int32)(unsafe.Add(a, uint32(a1)+336))
	if uint32(p) <= uint32(el) {
		goto aB
	}
	kl = *(*int32)(unsafe.Add(a, uint32(am+el<<2)))
	*(*int32)(unsafe.Add(a, uint32(u)+592)) = kl
	em = *(*int32)(unsafe.Add(a, uint32(a1)+340))
	if uint32(p) <= uint32(em) {
		goto aC
	}
	km = *(*int32)(unsafe.Add(a, uint32(am+em<<2)))
	*(*int32)(unsafe.Add(a, uint32(u)+596)) = km
	en = *(*int32)(unsafe.Add(a, uint32(a1)+344))
	if uint32(p) <= uint32(en) {
		goto aD
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b5+en<<2)))
	*(*int32)(unsafe.Add(a, uint32(u)+600)) = kn
	eo = *(*int32)(unsafe.Add(a, uint32(a1)+348))
	if uint32(p) <= uint32(eo) {
		goto aE
	}
	ko = *(*int32)(unsafe.Add(a, uint32(am+eo<<2)))
	*(*int32)(unsafe.Add(a, uint32(u)+604)) = ko
	if a2 == 0 {
		goto bL
	}
	m.Env.Free(m, ei)
	a = m.M
bL:
	if gG != 0 {
		goto bM
	}
	m.Env.Free(m, am)
	a = m.M
bM:
	m.Env.Free(m, b5)
	a = m.M
	ce = gF
	i = u
	goto d
w:
	gP = a3 + 1
	if gP != eg {
		a3 = gP
		goto aO
	}
	goto n
bN:
	cc = 0
	kc = m.G1
	cd = kc + 520008
	kd = m.G0
	f = kd - 32
	m.G0 = f
	if uint32(ao) < uint32(cc) {
		goto bO
	}
	if uint32(ao) < uint32(o) {
		goto bP
	}
	ke = m.G2
	cl = base.I64_extend_i32_u(ke+32) << 32
	if uint32(cc) <= uint32(o) {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cl | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cl | base.I64_extend_i32_u(f+8)
	kf = m.G1
	Fn217(m, kf+1206, f+16, cd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	j3 = m.G1
	cb = j3 + 520024
	j4 = m.G0
	e = j4 - 32
	m.G0 = e
	if uint32(h) < uint32(l) {
		goto bS
	}
	if uint32(h) < uint32(h) {
		goto bT
	}
	j5 = m.G2
	ck = base.I64_extend_i32_u(j5+32) << 32
	if uint32(l) <= uint32(h) {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ck | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ck | base.I64_extend_i32_u(e+8)
	j6 = m.G1
	Fn217(m, j6+1206, e+16, cb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	jZ = m.G1
	j0 = m.G0
	gO = 32
	Q = j0 - gO
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ej
	j1 = m.G2
	hu = base.I64_extend_i32_u(j1+gO) << 32
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = hu | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = hu | base.I64_extend_i32_u(Q+12)
	j2 = m.G1
	Fn217(m, j2+1375, Q+16, jZ+519944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	if uint32(h) < uint32(l) {
		goto bR
	}
	ao = h - l
	if uint32(ao) < uint32(o) {
		goto bN
	}
	jT = *(*int32)(unsafe.Add(a, uint32(u)+268))
	ca = jT + l<<2
	gL = gH
bW:
	ek = *(*int32)(unsafe.Add(a, uint32(ca)))
	if uint32(p) <= uint32(ek) {
		goto bX
	}
	jU = *(*int32)(unsafe.Add(a, uint32(am+ek<<2)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = jU
	gM = gL + -4
	if gM == 0 {
		goto w
	}
	ca = ca + 4
	gL = gM
	goto bW
aS:
	jR = *(*int32)(unsafe.Add(a, uint32(u)+268))
	b9 = jR + l<<2
	gJ = gH
bY:
	ej = *(*int32)(unsafe.Add(a, uint32(b9)))
	if uint32(p) <= uint32(ej) {
		goto bV
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b5+ej<<2)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = jS
	gK = gJ + -4
	if gK != 0 {
		b9 = b9 + 4
		gJ = gK
		goto bY
	}
	goto w
aR:
	jI = m.G1
	b8 = jI + 519976
	jJ = m.G0
	d = jJ - 32
	m.G0 = d
	if uint32(h) < uint32(l) {
		goto bZ
	}
	if uint32(h) < uint32(h) {
		goto b0
	}
	jK = m.G2
	cj = base.I64_extend_i32_u(jK+32) << 32
	if uint32(l) <= uint32(h) {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cj | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cj | base.I64_extend_i32_u(d+8)
	jL = m.G1
	Fn217(m, jL+1206, d+16, b8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	jE = m.G1
	jF = m.G0
	gI = 32
	O = jF - gI
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = a2
	jG = m.G2
	hq = base.I64_extend_i32_u(jG+gI) << 32
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = hq | base.I64_extend_i32_u(O+8)
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = hq | base.I64_extend_i32_u(O+12)
	jH = m.G1
	Fn217(m, jH+1375, O+16, jE+519928)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = an
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ci | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ci | base.I64_extend_i32_u(c+8)
	jD = m.G1
	Fn217(m, jD+1881, c+16, b7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = an
	jB = m.G2
	hp = base.I64_extend_i32_u(jB+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = hp | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hp | base.I64_extend_i32_u(c+8)
	jC = m.G1
	Fn217(m, jC+1881, c+16, b7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = an
	jz = m.G2
	ho = base.I64_extend_i32_u(jz+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ho | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ho | base.I64_extend_i32_u(c+8)
	jA = m.G1
	Fn217(m, jA+1824, c+16, b7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cj | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cj | base.I64_extend_i32_u(d+8)
	jQ = m.G1
	Fn217(m, jQ+1881, d+16, b8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	jO = m.G2
	hs = base.I64_extend_i32_u(jO+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = hs | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = hs | base.I64_extend_i32_u(d+8)
	jP = m.G1
	Fn217(m, jP+1881, d+16, b8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	jM = m.G2
	hr = base.I64_extend_i32_u(jM+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = hr | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = hr | base.I64_extend_i32_u(d+8)
	jN = m.G1
	Fn217(m, jN+1824, d+16, b8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	jV = m.G1
	jW = m.G0
	gN = 32
	P = jW - gN
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ek
	jX = m.G2
	ht = base.I64_extend_i32_u(jX+gN) << 32
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = ht | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = ht | base.I64_extend_i32_u(P+12)
	jY = m.G1
	Fn217(m, jY+1375, P+16, jV+519992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ck | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ck | base.I64_extend_i32_u(e+8)
	kb = m.G1
	Fn217(m, kb+1881, e+16, cb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	j9 = m.G2
	hw = base.I64_extend_i32_u(j9+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = hw | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = hw | base.I64_extend_i32_u(e+8)
	ka = m.G1
	Fn217(m, ka+1881, e+16, cb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	j7 = m.G2
	hv = base.I64_extend_i32_u(j7+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = hv | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = hv | base.I64_extend_i32_u(e+8)
	j8 = m.G1
	Fn217(m, j8+1824, e+16, cb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ao
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cl | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cl | base.I64_extend_i32_u(f+8)
	kk = m.G1
	Fn217(m, kk+1881, f+16, cd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ao
	ki = m.G2
	hy = base.I64_extend_i32_u(ki+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = hy | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hy | base.I64_extend_i32_u(f+8)
	kj = m.G1
	Fn217(m, kj+1881, f+16, cd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ao
	kg = m.G2
	hx = base.I64_extend_i32_u(kg+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = hx | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hx | base.I64_extend_i32_u(f+8)
	kh = m.G1
	Fn217(m, kh+1824, f+16, cd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	gR = cf << 2
	gS = m.Env.Realloc(m, gQ, gR)
	a = m.M
	if gS != 0 {
		gT = gS
		goto aH
	}
	Fn194(m, 4, gR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	gV = cg << 2
	gW = m.Env.Realloc(m, gU, gV)
	a = m.M
	if gW != 0 {
		gX = gW
		goto aK
	}
	Fn194(m, 4, gV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	gZ = ch * 12
	g0 = m.Env.Realloc(m, gY, gZ)
	a = m.M
	if g0 != 0 {
		g1 = g0
		goto aN
	}
	Fn194(m, 4, gZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var br, h, o, ak, al, am, an, ao, k, ap, aq, ar, p, b, q, as int32
	var at, au, g, c, r, s, av, bs, aw, ax, D, ay, E, az, aA, aB int32
	var aC, F, aD, G, aE, aF, aG, e, t, aH, H, l, u, I, bt, bu int32
	var aI, aJ, bv, aK, bw, J, K, L, v, aL, aM, bx, aN, by, i, aO int32
	var aP, aQ, N, aR, aS, w, aT, O, P, aU, n, Q, x, bz, R, aV int32
	var d, f, y, j, aW, aX, S, bA, aY, T, U, aZ, z, V, W, X int32
	var a0, a1, a2, Y, Z, bB, a3, aa, A, a4, a5, ab, a6, a7, a8, a9 int32
	var ba, bb, bc, ac, ad, bC, bd, be, ae, af, ag, B, ah, bf, bg, ai int32
	var bh, bi, bj, aj, C, bk, bl int32
	var bm, bn, bo, bp, bq int64
	_ = bA
	br = m.G0
	h = br - 336
	m.G0 = h
	bm = 4611686018427387904
	bn = base.I64_extend_i32_u(l1)
	bo = base.I64_div_u_s(bm, bn)
	if uint32(l1) < 4097 {
		goto j
	}
	o = 1
	ak = base.I32_clz(l1|o) ^ 31
	al = ak - int32(uint32(ak)>>(uint(o)%32))
	k = int32(uint32(int32(int64(o<<(uint(al)%32))+int64(int32(uint32(l1)>>(uint(al)%32))))) >> (uint(o) % 32))
k:
	bp = bo + base.I64_extend_i32_u(base.B2i32(bo*bn != bm))
	ap = l0 + -4
	aq = l0 + 8
	ar = 0
	p = 1
	b = ar
	q = ar
l:
	as = 0
	at = base.B2i32(uint32(b) < uint32(l1))
	if at == as {
		O = as
		P = 1
		goto m
	}
	au = b << 2
	g = l0 + au
	c = l1 - b
	if uint32(c) < uint32(k) {
		goto c
	}
	if 2 <= uint32(c) {
		goto n
	}
	i = c
a:
	aO = 1
	w = i<<(uint(aO)%32) | aO
d:
	aT = 1
	bq = base.I64_extend_i32_u(b)
	O = base.I32_wrap_i64(base.I64_clz((base.I64_extend_i32_u(int32(uint32(w)>>(uint(aT)%32))+b)+bq)*bp ^ (base.I64_extend_i32_u(b-int32(uint32(p)>>(uint(aT)%32)))+bq)*bp))
	P = w
m:
	if uint32(q) < 2 {
		bi = p
		bj = q
		goto e
	}
	aU = b << 2
	n = p
	Q = q
o:
	x = Q + -1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(h+270+x))))
	if uint32(bz) < uint32(O) {
		bi = n
		bj = Q
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(h+4+x<<2)))
	aV = 1
	d = int32(uint32(R) >> (uint(aV) % 32))
	f = int32(uint32(n) >> (uint(aV) % 32))
	y = d + f
	if uint32(l3) < uint32(y) {
		goto p
	}
	if (R|n)&1 == 0 {
		goto q
	}
p:
	j = l0 + (b-y)<<2
	if R&1 == 0 {
		goto r
	}
s:
	if n&1 != 0 {
		goto t
	}
	aX = 1
	Fn2832(m, j+d<<2, f, l2, l3, base.I32_clz(f|aX)<<(uint(aX)%32)^62, 0)
	a = m.M
t:
	if f == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	if uint32(d) < uint32(f) {
		goto u
	}
	S = f
v:
	if uint32(l3) < uint32(S) {
		goto b
	}
	bA = base.B2i32(uint32(f) < uint32(d))
	aY = 2
	T = j + d<<(uint(aY)%32)
	U = S << (uint(aY) % 32)
	if U == 0 {
		goto w
	}
	if uint32(f) < uint32(d) {
		goto x
	}
	aZ = j
y:
	base.MemoryCopy(m, l2, aZ, U)
w:
	z = l2 + U
	if uint32(f) < uint32(d) {
		goto z
	}
	V = T
	W = j
	X = l2
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(V)))
	a1 = *(*int32)(unsafe.Add(a, uint32(X)))
	a2 = 24
	Y = int32(uint32(a0) >> (uint(a2) % 32))
	Z = int32(uint32(a1) >> (uint(a2) % 32))
	bB = base.B2i32(uint32(Y) < uint32(Z))
	if uint32(Y) < uint32(Z) {
		goto B
	}
	a3 = a1
C:
	*(*int32)(unsafe.Add(a, uint32(W))) = a3
	aa = W + 4
	A = X + base.B2i32(uint32(Z) <= uint32(Y))<<2
	if A == z {
		ag = aa
		B = A
		ah = z
		goto f
	}
	a4 = V + bB<<2
	if a4 != l0+aU {
		V = a4
		W = aa
		X = A
		goto A
	}
	ag = aa
	B = A
	ah = z
f:
	bf = ah - B
	if bf == 0 {
		goto b
	}
	base.MemoryCopy(m, ag, B, bf)
b:
	bg = 1
	ai = y<<(uint(bg)%32) | bg
D:
	bh = 1
	if uint32(bh) < uint32(x) {
		n = ai
		Q = x
		goto o
	}
	aj = ai
	C = bh
E:
	*(*uint8)(unsafe.Add(a, uint32(h+270+C))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(h+4+C<<2))) = aj
	if at == 0 {
		goto g
	}
	bk = 1
	p = P
	b = int32(uint32(P)>>(uint(bk)%32)) + b
	q = C + bk
	goto l
j:
	am = l1 - int32(uint32(l1)>>1)
	an = 64
	if uint32(am) < uint32(an) {
		goto F
	}
	ao = an
G:
	k = ao
	goto k
F:
	ao = am
	goto G
g:
	if aj&1 != 0 {
		goto H
	}
	bl = 1
	Fn2832(m, l0, l1, l2, l3, base.I32_clz(l1|bl)<<(uint(bl)%32)^62, 0)
	a = m.M
H:
	m.G0 = h + 336
	return
c:
	if l4 != 0 {
		goto I
	}
	if uint32(k) < uint32(c) {
		goto J
	}
	aP = c
K:
	w = aP << 1
	goto d
n:
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = 24
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = base.B2i32(uint32(int32(uint32(r)>>(uint(s)%32))) < uint32(int32(uint32(av)>>(uint(s)%32))))
	if uint32(int32(uint32(r)>>(uint(s)%32))) < uint32(int32(uint32(av)>>(uint(s)%32))) {
		goto L
	}
	aw = 2
	if c == aw {
		i = aw
		goto a
	}
	ax = 2
	D = ax
	ay = r
	E = aq + b<<(uint(ax)%32)
M:
	az = 24
	aA = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(int32(uint32(aA)>>(uint(az)%32))) < uint32(int32(uint32(ay)>>(uint(az)%32))) {
		e = D
		goto h
	}
	aB = D + 1
	if c != aB {
		D = aB
		ay = aA
		E = E + 4
		goto M
	}
N:
	e = c
h:
	if uint32(e) < uint32(k) {
		goto c
	}
	if bs == 0 {
		i = e
		goto a
	}
	t = int32(uint32(e) >> 1)
	if t == 0 {
		i = e
		goto a
	}
	aH = e << 2
	H = g + aH
	if t == 1 {
		K = H
		L = e
		v = 0
		goto i
	}
	l = g
	u = ap + (aH + au)
	I = 0
O:
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bu
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	aI = 2
	aJ = H + (I^1073741822)<<(uint(aI)%32)
	bv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = l + 4
	bw = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bw
	*(*int32)(unsafe.Add(a, uint32(aK))) = bv
	J = I + aI
	if t&2147483646 != J {
		l = l + 8
		u = u + -8
		I = J
		goto O
	}
	if t&1 == 0 {
		i = e
		goto a
	}
	K = H
	L = e
	v = J
i:
	aL = 2
	aM = g + v<<(uint(aL)%32)
	bx = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = K + (v^-1)<<(uint(aL)%32)
	by = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = by
	*(*int32)(unsafe.Add(a, uint32(aN))) = bx
	i = L
	goto a
P:
	K = g + 8
	L = 2
	v = 0
	goto i
L:
	if c == 2 {
		goto P
	}
	aC = 2
	F = aC
	aD = r
	G = aq + b<<(uint(aC)%32)
Q:
	aE = 24
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(int32(uint32(aD)>>(uint(aE)%32))) <= uint32(int32(uint32(aF)>>(uint(aE)%32))) {
		e = F
		goto h
	}
	aG = F + 1
	if c != aG {
		F = aG
		aD = aF
		G = G + 4
		goto Q
	}
	goto N
I:
	aQ = 32
	if uint32(c) < uint32(aQ) {
		goto R
	}
	N = aQ
S:
	aR = 0
	Fn2832(m, g, N, l2, l3, aR, aR)
	a = m.M
	aS = 1
	w = N<<(uint(aS)%32) | aS
	goto d
J:
	aP = k
	goto K
R:
	N = c
	goto S
e:
	aj = bi
	C = bj
	goto E
r:
	aW = 1
	Fn2832(m, j, d, l2, l3, base.I32_clz(d|aW)<<(uint(aW)%32)^62, 0)
	a = m.M
	goto s
q:
	ai = y << 1
	goto D
u:
	S = d
	goto v
x:
	aZ = T
	goto y
z:
	a5 = T
	ab = ap + aU
	a6 = z
T:
	a7 = -4
	a8 = a5 + a7
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = a6 + a7
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = 24
	ac = int32(uint32(bb) >> (uint(bc) % 32))
	ad = int32(uint32(a9) >> (uint(bc) % 32))
	bC = base.B2i32(uint32(ac) < uint32(ad))
	if uint32(ac) < uint32(ad) {
		goto U
	}
	bd = bb
V:
	*(*int32)(unsafe.Add(a, uint32(ab))) = bd
	be = 2
	ae = ba + bC<<(uint(be)%32)
	af = a8 + base.B2i32(uint32(ad) <= uint32(ac))<<(uint(be)%32)
	if af == j {
		goto W
	}
	if ae != l2 {
		a5 = af
		ab = ab + -4
		a6 = ae
		goto T
	}
W:
	ag = af
	B = l2
	ah = ae
	goto f
B:
	a3 = a0
	goto C
U:
	bd = a9
	goto V
	goto g
}
func Fn2832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d7, aa, ab, d, b, ac, au, ad, u, v, D, av, aw, d8, d9, ea int32
	var ax, ay, az, eb, aA, bM, ec, bN, bO, ed, bP, bQ, bR, ee, aB, bS int32
	var ef, bT, bU, eg, bV, bW, bX, E, aC, aD, bY, eh, h, aE, ae, aF int32
	var af, aG, F, bZ, b0, b1, aH, w, G, aI, ei, b2, aJ, ej, b3, b4 int32
	var aK, ek, b5, b6, aL, aM, el, b7, b8, b9, aN, aO, ag, aP, ca, aQ int32
	var aR, cb, aS, aT, em, cc, cd, aU, f, aV, ce, cf, en, H, aW, cg int32
	var x, I, aX, eo, ch, aY, ep, eq, er, aZ, ci, cj, a0, a1, ck, es int32
	var cl, a2, ah, ai, a3, a4, J, cm, cn, co, j, y, K, a5, a6, et int32
	var cp, a7, eu, cq, cr, a8, ev, cs, ct, a9, ba, ew, cu, cv, cw, bb int32
	var aj, bc, bd, cx, cy, be, cz, bf, bg, bh, ex, cA, cB, bi, bj, cC int32
	var g, ey, ak, L, cD, bk, z, N, bl, ez, cE, bm, eA, eB, eC, bn int32
	var cF, cG, bo, bp, cH, eD, cI, eE, al, eF, c, eG, eH, eI, eJ, eK int32
	var eL, eM, cJ, eN, k, eO, e, i, l, eP, cK, cL, eQ, cM, bq, O int32
	var br, bs, eR, cN, cO, P, n, eS, cP, cQ, bt, Q, cR, R, o, eT int32
	var cS, cT, cU, S, cV, cW, T, A, eU, cX, cY, cZ, c0, am, p, eV int32
	var c1, c2, eW, c3, bu, U, bv, bw, eX, c4, c5, V, q, eY, c6, c7 int32
	var bx, W, c8, X, r, eZ, c9, da, db, Y, dc, dd, Z, B, e0, de int32
	var df, e1, dg, e2, dh, di, dj, s, dk, by, bz, dl, dm, bA, dn, do int32
	var dp, an, dq, dr, ds, dt, du, dv, dw, C, bB, bC, dx, dy, bD, dz int32
	var dA, dB, ao, dC, dD, dE, dF, dG, dH, dI, dJ, bE, bF, bG, bH, bI int32
	var bJ, dK, dL, dM, dN, bK, bL, e3, dO, dP, dQ, dR, ap, aq, e4, dS int32
	var dT, dU, dV, dW, dX, t, ar, dY, dZ, as, e5, d0, e6, d1, d2, d3 int32
	var d4 int32
	var at, d5, d6 int64
	_, _, _, _, _, _, _, _, _ = eR, eS, eT, eU, eX, eY, eZ, e0, e4
	d7 = m.G0
	aa = d7 - 16
	m.G0 = aa
	if 33 <= uint32(l1) {
		goto h
	}
	e = l0
	i = l1
b:
	if uint32(i) < 2 {
		goto a
	}
	l = int32(uint32(i) >> 1)
	if 15 < uint32(i) {
		goto i
	}
	if uint32(i) <= 7 {
		goto j
	}
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cK = 24
	cL = int32(uint32(eP) >> (uint(cK) % 32))
	eQ = *(*int32)(unsafe.Add(a, uint32(e)))
	cM = int32(uint32(eQ) >> (uint(cK) % 32))
	bq = e + base.B2i32(uint32(cM) <= uint32(cL))<<2
	O = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	eR = base.B2i32(uint32(br) < uint32(bs))
	if uint32(br) < uint32(bs) {
		goto k
	}
	cN = 12
l:
	cO = e + cN
	P = *(*int32)(unsafe.Add(a, uint32(cO)))
	n = 24
	eS = base.B2i32(uint32(int32(uint32(P)>>(uint(n)%32))) < uint32(int32(uint32(O)>>(uint(n)%32))))
	if uint32(int32(uint32(P)>>(uint(n)%32))) < uint32(int32(uint32(O)>>(uint(n)%32))) {
		goto m
	}
	cP = P
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = cP
	if uint32(br) < uint32(bs) {
		goto o
	}
	cQ = 8
p:
	bt = e + cQ
	Q = *(*int32)(unsafe.Add(a, uint32(bt)))
	cR = e + base.B2i32(uint32(cL) < uint32(cM))<<2
	R = *(*int32)(unsafe.Add(a, uint32(cR)))
	o = 24
	eT = base.B2i32(uint32(int32(uint32(Q)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))))
	if uint32(int32(uint32(Q)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))) {
		goto q
	}
	cS = R
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = cS
	if uint32(int32(uint32(P)>>(uint(n)%32))) < uint32(int32(uint32(O)>>(uint(n)%32))) {
		goto s
	}
	cT = bq
t:
	if uint32(int32(uint32(Q)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))) {
		goto u
	}
	cU = cT
v:
	S = *(*int32)(unsafe.Add(a, uint32(cU)))
	if uint32(int32(uint32(Q)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))) {
		goto w
	}
	cV = bt
x:
	if uint32(int32(uint32(P)>>(uint(n)%32))) < uint32(int32(uint32(O)>>(uint(n)%32))) {
		goto y
	}
	cW = cV
z:
	T = *(*int32)(unsafe.Add(a, uint32(cW)))
	A = 24
	eU = base.B2i32(uint32(int32(uint32(T)>>(uint(A)%32))) < uint32(int32(uint32(S)>>(uint(A)%32))))
	if uint32(int32(uint32(T)>>(uint(A)%32))) < uint32(int32(uint32(S)>>(uint(A)%32))) {
		goto A
	}
	cX = T
B:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cX
	if uint32(int32(uint32(T)>>(uint(A)%32))) < uint32(int32(uint32(S)>>(uint(A)%32))) {
		goto C
	}
	cY = S
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cY
	cZ = 2
	c0 = l << (uint(cZ) % 32)
	am = l2 + c0
	p = e + c0
	eV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c1 = 24
	c2 = int32(uint32(eV) >> (uint(c1) % 32))
	eW = *(*int32)(unsafe.Add(a, uint32(p)))
	c3 = int32(uint32(eW) >> (uint(c1) % 32))
	bu = p + base.B2i32(uint32(c3) <= uint32(c2))<<(uint(cZ)%32)
	U = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(p)+15)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+11)))
	eX = base.B2i32(uint32(bv) < uint32(bw))
	if uint32(bv) < uint32(bw) {
		goto E
	}
	c4 = 12
F:
	c5 = p + c4
	V = *(*int32)(unsafe.Add(a, uint32(c5)))
	q = 24
	eY = base.B2i32(uint32(int32(uint32(V)>>(uint(q)%32))) < uint32(int32(uint32(U)>>(uint(q)%32))))
	if uint32(int32(uint32(V)>>(uint(q)%32))) < uint32(int32(uint32(U)>>(uint(q)%32))) {
		goto G
	}
	c6 = V
H:
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = c6
	if uint32(bv) < uint32(bw) {
		goto I
	}
	c7 = 8
J:
	bx = p + c7
	W = *(*int32)(unsafe.Add(a, uint32(bx)))
	c8 = p + base.B2i32(uint32(c2) < uint32(c3))<<2
	X = *(*int32)(unsafe.Add(a, uint32(c8)))
	r = 24
	eZ = base.B2i32(uint32(int32(uint32(W)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))))
	if uint32(int32(uint32(W)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))) {
		goto K
	}
	c9 = X
L:
	*(*int32)(unsafe.Add(a, uint32(am))) = c9
	if uint32(int32(uint32(W)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))) {
		goto M
	}
	da = bx
N:
	if uint32(int32(uint32(V)>>(uint(q)%32))) < uint32(int32(uint32(U)>>(uint(q)%32))) {
		goto O
	}
	db = da
P:
	Y = *(*int32)(unsafe.Add(a, uint32(db)))
	if uint32(int32(uint32(V)>>(uint(q)%32))) < uint32(int32(uint32(U)>>(uint(q)%32))) {
		goto Q
	}
	dc = bu
R:
	if uint32(int32(uint32(W)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))) {
		goto S
	}
	dd = dc
T:
	Z = *(*int32)(unsafe.Add(a, uint32(dd)))
	B = 24
	e0 = base.B2i32(uint32(int32(uint32(Y)>>(uint(B)%32))) < uint32(int32(uint32(Z)>>(uint(B)%32))))
	if uint32(int32(uint32(Y)>>(uint(B)%32))) < uint32(int32(uint32(Z)>>(uint(B)%32))) {
		goto U
	}
	de = Z
V:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = de
	if uint32(int32(uint32(Y)>>(uint(B)%32))) < uint32(int32(uint32(Z)>>(uint(B)%32))) {
		goto W
	}
	df = Y
X:
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = df
	s = 4
c:
	dk = i - l
	if uint32(l) <= uint32(s) {
		goto Y
	}
	by = s << 2
	bz = s
Z:
	dl = bz << 2
	dm = l2 + dl
	bA = *(*int32)(unsafe.Add(a, uint32(e+dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bA
	dn = 24
	do = int32(uint32(bA) >> (uint(dn) % 32))
	dp = *(*int32)(unsafe.Add(a, uint32(dm+-4)))
	if uint32(int32(uint32(dp)>>(uint(dn)%32))) <= uint32(do) {
		goto aa
	}
	an = by
	dq = dp
ab:
	dr = l2 + an
	*(*int32)(unsafe.Add(a, uint32(dr))) = dq
	if an != 4 {
		goto ac
	}
	du = l2
ad:
	*(*int32)(unsafe.Add(a, uint32(du))) = bA
aa:
	dv = bz + 1
	if dv != l {
		by = by + 4
		bz = dv
		goto Z
	}
Y:
	dw = l << 2
	C = l2 + dw
	if uint32(dk) <= uint32(s) {
		goto ae
	}
	bB = s << 2
	bC = s
af:
	dx = bC << 2
	dy = C + dx
	bD = *(*int32)(unsafe.Add(a, uint32(e+dw+dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = bD
	dz = 24
	dA = int32(uint32(bD) >> (uint(dz) % 32))
	dB = *(*int32)(unsafe.Add(a, uint32(dy+-4)))
	if uint32(int32(uint32(dB)>>(uint(dz)%32))) <= uint32(dA) {
		goto ag
	}
	ao = bB
	dC = dB
ah:
	dD = C + ao
	*(*int32)(unsafe.Add(a, uint32(dD))) = dC
	if ao != 4 {
		goto ai
	}
	dG = C
aj:
	*(*int32)(unsafe.Add(a, uint32(dG))) = bD
ag:
	dH = bC + 1
	if dH != dk {
		bB = bB + 4
		bC = dH
		goto af
	}
ae:
	dI = -4
	dJ = i<<2 + dI
	bE = l2
	bF = e
	bG = C + dI
	bH = l2 + dJ
	bI = e + dJ
	bJ = C
	dK = l
ak:
	dL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dM = *(*int32)(unsafe.Add(a, uint32(bE)))
	dN = 24
	bK = int32(uint32(dL) >> (uint(dN) % 32))
	bL = int32(uint32(dM) >> (uint(dN) % 32))
	e3 = base.B2i32(uint32(bK) < uint32(bL))
	if uint32(bK) < uint32(bL) {
		goto al
	}
	dO = dM
am:
	*(*int32)(unsafe.Add(a, uint32(bF))) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(bG)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bH)))
	dR = 24
	ap = int32(uint32(dQ) >> (uint(dR) % 32))
	aq = int32(uint32(dP) >> (uint(dR) % 32))
	e4 = base.B2i32(uint32(ap) < uint32(aq))
	if uint32(ap) < uint32(aq) {
		goto an
	}
	dS = dQ
ao:
	*(*int32)(unsafe.Add(a, uint32(bI))) = dS
	if uint32(ap) < uint32(aq) {
		goto ap
	}
	dT = 0
aq:
	dU = bG + dT
	if uint32(aq) <= uint32(ap) {
		goto ar
	}
	dV = 0
as:
	dW = bH + dV
	dX = 2
	t = bE + base.B2i32(uint32(bL) <= uint32(bK))<<(uint(dX)%32)
	ar = bJ + e3<<(uint(dX)%32)
	dY = bF + 4
	dZ = dK + -1
	if dZ != 0 {
		bE = t
		bF = dY
		bG = dU
		bH = dW
		bI = bI + -4
		bJ = ar
		dK = dZ
		goto ak
	}
	as = dU + 4
	if i&1 == 0 {
		d2 = t
		d3 = ar
		goto at
	}
	e5 = base.B2i32(uint32(t) < uint32(as))
	if uint32(t) < uint32(as) {
		goto au
	}
	d0 = ar
av:
	e6 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = e6
	d1 = 2
	d2 = t + e5<<(uint(d1)%32)
	d3 = ar + base.B2i32(uint32(as) <= uint32(t))<<(uint(d1)%32)
at:
	if d2 != as {
		goto aw
	}
	if d3 == dW+4 {
		goto a
	}
aw:
	d4 = m.G1
	Fn217(m, d4+84110, 153, d4+522416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = aa + 16
	return
h:
	ab = l2 + -4
	d = l0
	b = l1
	ac = l4
	au = l5
d:
	if ac != 0 {
		goto ax
	}
	Fn2831(m, d, b, l2, l3, 1)
	a = m.M
	goto a
e:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	cJ = m.G1
	eN = m.G0
	k = eN - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cJ + 211082
	eO = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(eO)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = cJ + 534524
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2772(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	eE = m.G1
	al = eE + 534540
	eF = m.G0
	c = eF - 32
	m.G0 = c
	if uint32(b) < uint32(g) {
		goto aA
	}
	if uint32(b) < uint32(b) {
		goto aB
	}
	eG = m.G2
	at = base.I64_extend_i32_u(eG+32) << 32
	if uint32(g) <= uint32(b) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = at | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = at | base.I64_extend_i32_u(c+8)
	eH = m.G1
	Fn217(m, eH+1206, c+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	ad = int32(uint32(b) >> 3)
	u = d + ad*28
	v = d + ad<<4
	if uint32(b) < 64 {
		goto aD
	}
	if uint32(ad) < 8 {
		ax = d
		ay = v
		az = u
		goto aE
	}
	D = int32(uint32(ad) >> 3)
	av = D << 4
	aw = D * 28
	d8 = Fn2833(m, d, d+av, d+aw, D)
	a = m.M
	d9 = Fn2833(m, v, v+av, v+aw, D)
	a = m.M
	ea = Fn2833(m, u, u+av, u+aw, D)
	a = m.M
	ax = d8
	ay = d9
	az = ea
aE:
	eb = *(*int32)(unsafe.Add(a, uint32(ax)))
	aA = 24
	bM = int32(uint32(eb) >> (uint(aA) % 32))
	ec = *(*int32)(unsafe.Add(a, uint32(ay)))
	bN = int32(uint32(ec) >> (uint(aA) % 32))
	bO = base.B2i32(uint32(bM) < uint32(bN))
	ed = *(*int32)(unsafe.Add(a, uint32(az)))
	bP = int32(uint32(ed) >> (uint(aA) % 32))
	if bO^base.B2i32(uint32(bN) < uint32(bP)) != 0 {
		goto aF
	}
	bQ = ay
aG:
	if bO^base.B2i32(uint32(bM) < uint32(bP)) != 0 {
		goto aH
	}
	bR = bQ
aI:
	E = bR
aJ:
	aC = ac + -1
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aD
	bY = int32(uint32(E-d) >> 2)
	if au == 0 {
		goto aK
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(au)+3)))
	if uint32(int32(uint32(aD)>>24)) <= uint32(eh) {
		goto f
	}
aK:
	if uint32(l3) < uint32(b) {
		goto e
	}
	h = int32(uint32(aD) >> 24)
	aE = b << 2
	ae = l2 + aE
	aF = 0
	af = d
	aG = ae
	F = bY
aL:
	bZ = F + -3
	if uint32(F) < uint32(bZ) {
		goto aM
	}
	b0 = bZ
aN:
	b1 = d + b0<<2
	if uint32(b1) <= uint32(af) {
		aO = aF
		ag = af
		aP = aG
		goto aO
	}
	aH = aF
	w = af
	G = aG
aP:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	ei = base.B2i32(uint32(int32(uint32(aI)>>24)) < uint32(h))
	if uint32(int32(uint32(aI)>>24)) < uint32(h) {
		goto aQ
	}
	b2 = G + -4
aR:
	*(*int32)(unsafe.Add(a, uint32(b2+aH<<2))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(w+4)))
	ej = base.B2i32(uint32(int32(uint32(aJ)>>24)) < uint32(h))
	if uint32(int32(uint32(aJ)>>24)) < uint32(h) {
		goto aS
	}
	b3 = G + -8
aT:
	b4 = aH + ei
	*(*int32)(unsafe.Add(a, uint32(b3+b4<<2))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(w+8)))
	ek = base.B2i32(uint32(int32(uint32(aK)>>24)) < uint32(h))
	if uint32(int32(uint32(aK)>>24)) < uint32(h) {
		goto aU
	}
	b5 = G + -12
aV:
	b6 = b4 + ej
	*(*int32)(unsafe.Add(a, uint32(b5+b6<<2))) = aK
	aL = G + -16
	aM = *(*int32)(unsafe.Add(a, uint32(w+12)))
	el = base.B2i32(uint32(int32(uint32(aM)>>24)) < uint32(h))
	if uint32(int32(uint32(aM)>>24)) < uint32(h) {
		goto aW
	}
	b7 = aL
aX:
	b8 = b6 + ek
	*(*int32)(unsafe.Add(a, uint32(b7+b8<<2))) = aM
	b9 = b8 + el
	aN = w + 16
	if uint32(aN) < uint32(b1) {
		aH = b9
		w = aN
		G = aL
		goto aP
	}
	aO = b9
	ag = aN
	aP = aL
aO:
	ca = d + F<<2
	if uint32(ca) <= uint32(ag) {
		f = aO
		aV = ag
		ce = aP
		goto aY
	}
	aQ = aO
	aR = ag
	cb = aP
aZ:
	aS = cb + -4
	aT = *(*int32)(unsafe.Add(a, uint32(aR)))
	em = base.B2i32(uint32(int32(uint32(aT)>>24)) < uint32(h))
	if uint32(int32(uint32(aT)>>24)) < uint32(h) {
		goto a0
	}
	cc = aS
a1:
	*(*int32)(unsafe.Add(a, uint32(cc+aQ<<2))) = aT
	cd = aQ + em
	aU = aR + 4
	if uint32(aU) < uint32(ca) {
		aQ = cd
		aR = aU
		cb = aS
		goto aZ
	}
	f = cd
	aV = aU
	ce = aS
aY:
	if F == b {
		goto a2
	}
	cf = ce + -4
	en = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(cf+f<<2))) = en
	aF = f
	af = aV + 4
	aG = cf
	F = b
	goto aL
aD:
	ee = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = 24
	bS = int32(uint32(ee) >> (uint(aB) % 32))
	ef = *(*int32)(unsafe.Add(a, uint32(v)))
	bT = int32(uint32(ef) >> (uint(aB) % 32))
	bU = base.B2i32(uint32(bS) < uint32(bT))
	eg = *(*int32)(unsafe.Add(a, uint32(u)))
	bV = int32(uint32(eg) >> (uint(aB) % 32))
	if bU^base.B2i32(uint32(bT) < uint32(bV)) != 0 {
		goto a3
	}
	bW = v
a4:
	if bU^base.B2i32(uint32(bS) < uint32(bV)) != 0 {
		goto a5
	}
	bX = bW
a6:
	E = bX
	goto aJ
aF:
	bQ = az
	goto aG
aH:
	bR = ax
	goto aI
a3:
	bW = u
	goto a4
a5:
	bX = d
	goto a6
f:
	if uint32(l3) < uint32(b) {
		goto e
	}
	a2 = b << 2
	ah = l2 + a2
	ai = d
	a3 = ah
	a4 = 0
	J = bY
a7:
	cm = J + -3
	if uint32(J) < uint32(cm) {
		goto a8
	}
	cn = cm
a9:
	co = d + cn<<2
	if uint32(co) <= uint32(ai) {
		aj = ai
		bc = a3
		bd = a4
		goto ba
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	y = ai
	K = a3
	a5 = a4
bb:
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	et = base.B2i32(uint32(int32(uint32(a6)>>24)) <= uint32(j))
	if uint32(int32(uint32(a6)>>24)) <= uint32(j) {
		goto bc
	}
	cp = K + -4
bd:
	*(*int32)(unsafe.Add(a, uint32(cp+a5<<2))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	eu = base.B2i32(uint32(int32(uint32(a7)>>24)) <= uint32(j))
	if uint32(int32(uint32(a7)>>24)) <= uint32(j) {
		goto be
	}
	cq = K + -8
bf:
	cr = a5 + et
	*(*int32)(unsafe.Add(a, uint32(cq+cr<<2))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	ev = base.B2i32(uint32(int32(uint32(a8)>>24)) <= uint32(j))
	if uint32(int32(uint32(a8)>>24)) <= uint32(j) {
		goto bg
	}
	cs = K + -12
bh:
	ct = cr + eu
	*(*int32)(unsafe.Add(a, uint32(cs+ct<<2))) = a8
	a9 = K + -16
	ba = *(*int32)(unsafe.Add(a, uint32(y+12)))
	ew = base.B2i32(uint32(int32(uint32(ba)>>24)) <= uint32(j))
	if uint32(int32(uint32(ba)>>24)) <= uint32(j) {
		goto bi
	}
	cu = a9
bj:
	cv = ct + ev
	*(*int32)(unsafe.Add(a, uint32(cu+cv<<2))) = ba
	cw = cv + ew
	bb = y + 16
	if uint32(bb) < uint32(co) {
		y = bb
		K = a9
		a5 = cw
		goto bb
	}
	aj = bb
	bc = a9
	bd = cw
ba:
	cx = d + J<<2
	if uint32(cx) <= uint32(aj) {
		bj = aj
		cC = bc
		g = bd
		goto bk
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	be = aj
	cz = bc
	bf = bd
bl:
	bg = cz + -4
	bh = *(*int32)(unsafe.Add(a, uint32(be)))
	ex = base.B2i32(uint32(int32(uint32(bh)>>24)) <= uint32(cy))
	if uint32(int32(uint32(bh)>>24)) <= uint32(cy) {
		goto bm
	}
	cA = bg
bn:
	*(*int32)(unsafe.Add(a, uint32(cA+bf<<2))) = bh
	cB = bf + ex
	bi = be + 4
	if uint32(bi) < uint32(cx) {
		be = bi
		cz = bg
		bf = cB
		goto bl
	}
	bj = bi
	cC = bg
	g = cB
bk:
	if J == b {
		goto bo
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(l2+g<<2))) = ey
	ai = bj + 4
	a3 = cC + -4
	a4 = g + 1
	J = b
	goto a7
a2:
	H = f << 2
	if H == 0 {
		goto bp
	}
	base.MemoryCopy(m, d, l2, H)
bp:
	aW = b - f
	if b == f {
		goto g
	}
	cg = aW & 3
	if 4294967292 < uint32(f-b) {
		ci = 0
		goto bq
	}
	x = d + H
	I = 0
	aX = ab + aE
br:
	eo = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(x))) = eo
	ch = 4
	aY = 2
	ep = *(*int32)(unsafe.Add(a, uint32(ae+(I^1073741822)<<(uint(aY)%32))))
	*(*int32)(unsafe.Add(a, uint32(x+ch))) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(ae+(I^1073741821)<<(uint(aY)%32))))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = eq
	er = *(*int32)(unsafe.Add(a, uint32(ae+(I^1073741820)<<(uint(aY)%32))))
	*(*int32)(unsafe.Add(a, uint32(x+12))) = er
	aZ = I + ch
	if aW&-4 != aZ {
		x = x + 16
		I = aZ
		aX = aX + -16
		goto br
	}
	if cg == 0 {
		goto g
	}
	ci = aZ
bq:
	cj = ci << 2
	a0 = ab + (aE - cj)
	a1 = d + cj + H
	ck = cg
bs:
	es = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = es
	cl = ck + -1
	if cl != 0 {
		a0 = a0 + -4
		a1 = a1 + 4
		ck = cl
		goto bs
	}
g:
	if f == 0 {
		goto f
	}
	if uint32(b) < uint32(f) {
		goto ay
	}
	Fn2832(m, d+H, aW, l2, l3, aC, aa+12)
	a = m.M
	if 33 <= uint32(f) {
		b = f
		ac = aC
		goto d
	}
	e = d
	i = f
	goto b
aM:
	b0 = 0
	goto aN
aQ:
	b2 = l2
	goto aR
aS:
	b3 = l2
	goto aT
aU:
	b5 = l2
	goto aV
aW:
	b7 = l2
	goto aX
a0:
	cc = l2
	goto a1
bo:
	ak = g << 2
	if ak == 0 {
		goto bt
	}
	base.MemoryCopy(m, d, l2, ak)
bt:
	if b == g {
		goto a
	}
	L = b - g
	cD = L & 3
	bk = d + ak
	if 4294967292 < uint32(g-b) {
		cF = 0
		goto bu
	}
	z = bk
	N = 0
	bl = ab + a2
bv:
	ez = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ez
	cE = 4
	bm = 2
	eA = *(*int32)(unsafe.Add(a, uint32(ah+(N^1073741822)<<(uint(bm)%32))))
	*(*int32)(unsafe.Add(a, uint32(z+cE))) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(ah+(N^1073741821)<<(uint(bm)%32))))
	*(*int32)(unsafe.Add(a, uint32(z+8))) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(ah+(N^1073741820)<<(uint(bm)%32))))
	*(*int32)(unsafe.Add(a, uint32(z+12))) = eC
	bn = N + cE
	if L&-4 != bn {
		z = z + 16
		N = bn
		bl = bl + -16
		goto bv
	}
	if cD == 0 {
		goto bw
	}
	cF = bn
bu:
	cG = cF << 2
	bo = ab - cG + a2
	bp = d + cG + ak
	cH = cD
bx:
	eD = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = eD
	cI = cH + -1
	if cI != 0 {
		bo = bo + -4
		bp = bp + 4
		cH = cI
		goto bx
	}
bw:
	if uint32(b) < uint32(g) {
		goto az
	}
	if uint32(L) < 33 {
		e = bk
		i = L
		goto b
	}
	d = bk
	b = L
	ac = aC
	au = 0
	goto d
a8:
	cn = 0
	goto a9
bc:
	cp = l2
	goto bd
be:
	cq = l2
	goto bf
bg:
	cs = l2
	goto bh
bi:
	cu = l2
	goto bj
bm:
	cA = l2
	goto bn
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = at | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = at | base.I64_extend_i32_u(c+8)
	eM = m.G1
	Fn217(m, eM+1881, c+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	eK = m.G2
	d6 = base.I64_extend_i32_u(eK+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d6 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d6 | base.I64_extend_i32_u(c+8)
	eL = m.G1
	Fn217(m, eL+1881, c+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	eI = m.G2
	d5 = base.I64_extend_i32_u(eI+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d5 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d5 | base.I64_extend_i32_u(c+8)
	eJ = m.G1
	Fn217(m, eJ+1824, c+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dh = 2
	di = l2 + i<<(uint(dh)%32)
	Fn2834(m, e, l2, di)
	a = m.M
	dj = l << (uint(dh) % 32)
	Fn2834(m, e+dj, l2+dj, di+32)
	a = m.M
	s = 8
	goto c
j:
	e1 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = e1
	dg = l << 2
	e2 = *(*int32)(unsafe.Add(a, uint32(e+dg)))
	*(*int32)(unsafe.Add(a, uint32(l2+dg))) = e2
	s = 1
	goto c
k:
	cN = 8
	goto l
m:
	cP = O
	goto n
o:
	cQ = 12
	goto p
q:
	cS = Q
	goto r
s:
	cT = bt
	goto t
u:
	cU = cR
	goto v
w:
	cV = bq
	goto x
y:
	cW = cO
	goto z
A:
	cX = S
	goto B
C:
	cY = T
	goto D
E:
	c4 = 8
	goto F
G:
	c6 = U
	goto H
I:
	c7 = 12
	goto J
K:
	c9 = W
	goto L
M:
	da = bu
	goto N
O:
	db = c5
	goto P
Q:
	dc = bx
	goto R
S:
	dd = c8
	goto T
U:
	de = Y
	goto V
W:
	df = Z
	goto X
by:
	du = l2 + ds
	goto ad
ac:
	ds = an + -4
	dt = *(*int32)(unsafe.Add(a, uint32(dr+-8)))
	if uint32(do) < uint32(int32(uint32(dt)>>24)) {
		an = ds
		dq = dt
		goto ab
	}
	goto by
bz:
	dG = C + dE
	goto aj
ai:
	dE = ao + -4
	dF = *(*int32)(unsafe.Add(a, uint32(dD+-8)))
	if uint32(dA) < uint32(int32(uint32(dF)>>24)) {
		ao = dE
		dC = dF
		goto ah
	}
	goto bz
al:
	dO = dL
	goto am
an:
	dS = dP
	goto ao
ap:
	dT = -4
	goto aq
ar:
	dV = -4
	goto as
au:
	d0 = t
	goto av
}
func Fn2840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bg, g, o, an, ao, ap, aq, ar, k, as, at, p, d, q, au, av int32
	var l, h, b, r, aw, bh, ax, D, ay, E, az, aA, F, aB, G, aC int32
	var aD, e, s, aE, H, I, J, K, aF, L, aG, aH, N, O, t, P int32
	var aI, aJ, aK, i, aL, aM, aN, Q, aO, aP, u, aQ, R, S, aR, n int32
	var T, v, bi, U, aS, c, f, w, j, aT, aU, V, bj, aV, W, X int32
	var aW, x, y, Y, z, Z, aa, bk, aX, ab, A, aY, aZ, a0, ac, a1 int32
	var ad, ae, af, ag, bl, a2, a3, ah, ai, aj, ak, B, a4, a5, al, a6 int32
	var a7, a8, am, C, a9, ba int32
	var bb, bc, bd, be, bm, bn, bo, bp, bq, br, bf, bs, bt int64
	_ = bj
	bg = m.G0
	g = bg - 336
	m.G0 = g
	bb = 4611686018427387904
	bc = base.I64_extend_i32_u(l1)
	bd = base.I64_div_u_s(bb, bc)
	if uint32(l1) < 4097 {
		goto j
	}
	o = 1
	an = base.I32_clz(l1|o) ^ 31
	ao = an - int32(uint32(an)>>(uint(o)%32))
	k = int32(uint32(int32(int64(o<<(uint(ao)%32))+int64(int32(uint32(l1)>>(uint(ao)%32))))) >> (uint(o) % 32))
k:
	be = bd + base.I64_extend_i32_u(base.B2i32(bd*bc != bb))
	as = l0 + 16
	at = 0
	p = 1
	d = at
	q = at
l:
	au = 0
	av = base.B2i32(uint32(d) < uint32(l1))
	if av == au {
		R = au
		S = 1
		goto m
	}
	l = d << 3
	h = l0 + l
	b = l1 - d
	if uint32(b) < uint32(k) {
		goto c
	}
	if 2 <= uint32(b) {
		goto n
	}
	i = b
a:
	aL = 1
	u = i<<(uint(aL)%32) | aL
d:
	aQ = 1
	bf = base.I64_extend_i32_u(d)
	R = base.I32_wrap_i64(base.I64_clz((base.I64_extend_i32_u(int32(uint32(u)>>(uint(aQ)%32))+d)+bf)*be ^ (base.I64_extend_i32_u(d-int32(uint32(p)>>(uint(aQ)%32)))+bf)*be))
	S = u
m:
	if uint32(q) < 2 {
		a7 = p
		a8 = q
		goto e
	}
	aR = d << 3
	n = p
	T = q
o:
	v = T + -1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(g+270+v))))
	if uint32(bi) < uint32(R) {
		a7 = n
		a8 = T
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(g+4+v<<2)))
	aS = 1
	c = int32(uint32(U) >> (uint(aS) % 32))
	f = int32(uint32(n) >> (uint(aS) % 32))
	w = c + f
	if uint32(l3) < uint32(w) {
		goto p
	}
	if (U|n)&1 == 0 {
		goto q
	}
p:
	j = l0 + (d-w)<<3
	if U&1 == 0 {
		goto r
	}
s:
	if n&1 != 0 {
		goto t
	}
	aU = 1
	Fn2841(m, j+c<<3, f, l2, l3, base.I32_clz(f|aU)<<(uint(aU)%32)^62, 0)
	a = m.M
t:
	if f == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(f) {
		goto u
	}
	V = f
v:
	if uint32(l3) < uint32(V) {
		goto b
	}
	bj = base.B2i32(uint32(f) < uint32(c))
	aV = 3
	W = j + c<<(uint(aV)%32)
	X = V << (uint(aV) % 32)
	if X == 0 {
		goto w
	}
	if uint32(f) < uint32(c) {
		goto x
	}
	aW = j
y:
	base.MemoryCopy(m, l2, aW, X)
w:
	x = l2 + X
	if uint32(f) < uint32(c) {
		goto z
	}
	y = W
	Y = j
	z = l2
A:
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	bk = base.B2i32(uint32(Z) < uint32(aa))
	if uint32(Z) < uint32(aa) {
		goto B
	}
	aX = z
C:
	bs = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = bs
	ab = Y + 8
	A = z + base.B2i32(uint32(aa) <= uint32(Z))<<3
	if A == x {
		aj = ab
		ak = x
		B = A
		goto f
	}
	aY = y + bk<<3
	if aY != l0+aR {
		y = aY
		Y = ab
		z = A
		goto A
	}
	aj = ab
	ak = x
	B = A
f:
	a4 = ak - B
	if a4 == 0 {
		goto b
	}
	base.MemoryCopy(m, aj, B, a4)
b:
	a5 = 1
	al = w<<(uint(a5)%32) | a5
D:
	a6 = 1
	if uint32(a6) < uint32(v) {
		n = al
		T = v
		goto o
	}
	am = al
	C = a6
E:
	*(*uint8)(unsafe.Add(a, uint32(g+270+C))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(g+4+C<<2))) = am
	if av == 0 {
		goto g
	}
	a9 = 1
	p = S
	d = int32(uint32(S)>>(uint(a9)%32)) + d
	q = C + a9
	goto l
j:
	ap = l1 - int32(uint32(l1)>>1)
	aq = 64
	if uint32(ap) < uint32(aq) {
		goto F
	}
	ar = aq
G:
	k = ar
	goto k
F:
	ar = ap
	goto G
g:
	if am&1 != 0 {
		goto H
	}
	ba = 1
	Fn2841(m, l0, l1, l2, l3, base.I32_clz(l1|ba)<<(uint(ba)%32)^62, 0)
	a = m.M
H:
	m.G0 = g + 336
	return
c:
	if l4 != 0 {
		goto I
	}
	if uint32(k) < uint32(b) {
		goto J
	}
	aM = b
K:
	u = aM << 1
	goto d
n:
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	bh = base.B2i32(uint32(r) < uint32(aw))
	if uint32(r) < uint32(aw) {
		goto L
	}
	ax = 2
	if b == ax {
		i = ax
		goto a
	}
	D = 2
	ay = r
	E = as + l
M:
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(az) < uint32(ay) {
		e = D
		goto h
	}
	aA = D + 1
	if b != aA {
		D = aA
		ay = az
		E = E + 8
		goto M
	}
N:
	e = b
h:
	if uint32(e) < uint32(k) {
		goto c
	}
	if bh == 0 {
		i = e
		goto a
	}
	s = int32(uint32(e) >> 1)
	if s == 0 {
		i = e
		goto a
	}
	aE = e << 3
	H = h + aE
	if s == 1 {
		O = H
		t = 0
		P = e
		goto i
	}
	I = 0
	J = l0 + aE
	K = l0
O:
	aF = J + l + -8
	bm = *(*int64)(unsafe.Add(a, uint32(aF)))
	L = K + l
	bn = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(aF))) = bn
	*(*int64)(unsafe.Add(a, uint32(L))) = bm
	aG = L + 8
	bo = *(*int64)(unsafe.Add(a, uint32(aG)))
	aH = H + (I^536870910)<<3
	bp = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = bp
	*(*int64)(unsafe.Add(a, uint32(aH))) = bo
	N = I + 2
	if s&2147483646 != N {
		I = N
		J = J + -16
		K = K + 16
		goto O
	}
	if s&1 == 0 {
		i = e
		goto a
	}
	O = H
	t = N
	P = e
i:
	aI = 3
	aJ = h + t<<(uint(aI)%32)
	bq = *(*int64)(unsafe.Add(a, uint32(aJ)))
	aK = O + (t^-1)<<(uint(aI)%32)
	br = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = br
	*(*int64)(unsafe.Add(a, uint32(aK))) = bq
	i = P
	goto a
P:
	O = h + 16
	t = 0
	P = 2
	goto i
L:
	if b == 2 {
		goto P
	}
	F = 2
	aB = r
	G = as + l
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(aB) <= uint32(aC) {
		e = F
		goto h
	}
	aD = F + 1
	if b != aD {
		F = aD
		aB = aC
		G = G + 8
		goto Q
	}
	goto N
I:
	aN = 32
	if uint32(b) < uint32(aN) {
		goto R
	}
	Q = aN
S:
	aO = 0
	Fn2841(m, h, Q, l2, l3, aO, aO)
	a = m.M
	aP = 1
	u = Q<<(uint(aP)%32) | aP
	goto d
J:
	aM = k
	goto K
R:
	Q = b
	goto S
e:
	am = a7
	C = a8
	goto E
r:
	aT = 1
	Fn2841(m, j, c, l2, l3, base.I32_clz(c|aT)<<(uint(aT)%32)^62, 0)
	a = m.M
	goto s
q:
	al = w << 1
	goto D
u:
	V = c
	goto v
x:
	aW = W
	goto y
z:
	aZ = W
	a0 = x
	ac = l0 + -8 + aR
T:
	a1 = -8
	ad = aZ + a1
	ae = a0 + a1
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(ad)))
	bl = base.B2i32(uint32(af) < uint32(ag))
	if uint32(af) < uint32(ag) {
		goto U
	}
	a2 = ae
V:
	bt = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = bt
	a3 = 3
	ah = ae + bl<<(uint(a3)%32)
	ai = ad + base.B2i32(uint32(ag) <= uint32(af))<<(uint(a3)%32)
	if ai == j {
		goto W
	}
	if ah != l2 {
		aZ = ai
		a0 = ah
		ac = ac + -8
		goto T
	}
W:
	aj = ai
	ak = ah
	B = l2
	goto f
B:
	aX = y
	goto C
U:
	a2 = ad
	goto V
	goto g
}
func Fn2841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dP, x, I, d, b, J, ax, K, s, t, y, ay, az, dQ, dR, dS int32
	var aA, aB, aC, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, u int32
	var aD, dT, f, bS, dU, aE, L, aF, N, aG, z, bT, bU, bV, aH, p int32
	var A, bW, dV, bX, bY, bZ, dW, b0, b1, b2, b3, dX, b4, b5, aI, b6 int32
	var b7, dY, b8, b9, ca, aJ, aK, O, aL, cb, aM, P, cc, aN, cd, dZ int32
	var ce, cf, aO, g, aP, cg, ch, B, aQ, ci, v, C, aR, aS, aT, cj int32
	var ck, aU, aV, cl, cm, aW, Q, R, aX, aY, D, cn, co, cp, j, q int32
	var E, aZ, cq, d0, cr, cs, ct, d1, cu, cv, cw, cx, d2, cy, cz, a0 int32
	var cA, cB, d3, cC, cD, cE, a1, S, a2, a3, cF, cG, T, cH, a4, a5 int32
	var cI, d4, cJ, cK, a6, a7, cL, h, U, F, cM, a8, w, G, a9, ba int32
	var bb, cN, cO, bc, bd, cP, cQ, d5, V, d6, c, d7, d8, d9, ea, eb int32
	var ec, ed, cR, ee, k, ef, e, i, l, be, bf, eg, cS, W, cT, cU int32
	var bg, X, Y, eh, cV, Z, cW, bh, aa, ab, ei, cX, cY, ac, cZ, ad int32
	var bi, bj, ej, c0, c1, c2, ae, n, bk, bl, ek, c3, af, c4, c5, bm int32
	var ag, ah, el, c6, c7, bn, ai, c8, aj, ak, em, al, c9, am, bo, bp int32
	var en, da, db, dc, dd, de, df, dg, o, dh, bq, br, di, dj, eo, dk int32
	var an, bs, dl, ep, dm, dn, do, H, bt, bu, bv, bw, dp, dq, eq, dr int32
	var bx, by, bz, ds, er, dt, du, dv, dw, ao, bA, ap, aq, bB, ar, dx int32
	var bC, bD, es, dy, as, at, et, dz, dA, dB, dC, dD, dE, dF, dG, r int32
	var au, dH, av, eu, dI, dJ, dK, dL, dM int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, eO, eP, eQ, aw, dN, dO, eR, eS, eT, eU, eV, eW, eX int64
	var eY, eZ, e0, bE, e1, bF, e2, e3, e4, e5 int64
	_, _, _, _, _, _, _, _, _ = eg, eh, ei, ej, ek, el, em, en, et
	dP = m.G0
	x = dP - 16
	m.G0 = x
	if 33 <= uint32(l1) {
		goto h
	}
	e = l0
	i = l1
b:
	if uint32(i) < 2 {
		goto a
	}
	l = int32(uint32(i) >> 1)
	if 15 < uint32(i) {
		goto i
	}
	if uint32(i) <= 7 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eg = base.B2i32(uint32(be) < uint32(bf))
	if uint32(be) < uint32(bf) {
		goto k
	}
	cS = 16
l:
	W = e + cS
	cT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = e + base.B2i32(uint32(cT) < uint32(cU))<<3
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(bg)))
	eh = base.B2i32(uint32(X) < uint32(Y))
	if uint32(X) < uint32(Y) {
		goto m
	}
	cV = bg
n:
	eR = *(*int64)(unsafe.Add(a, uint32(cV)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eR
	Z = e + base.B2i32(uint32(cU) <= uint32(cT))<<3
	if uint32(be) < uint32(bf) {
		goto o
	}
	cW = 24
p:
	bh = e + cW
	aa = *(*int32)(unsafe.Add(a, uint32(bh)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)))
	ei = base.B2i32(uint32(aa) < uint32(ab))
	if uint32(aa) < uint32(ab) {
		goto q
	}
	cX = bh
r:
	eS = *(*int64)(unsafe.Add(a, uint32(cX)))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = eS
	if uint32(X) < uint32(Y) {
		goto s
	}
	cY = W
t:
	if uint32(aa) < uint32(ab) {
		goto u
	}
	ac = cY
v:
	if uint32(aa) < uint32(ab) {
		goto w
	}
	cZ = Z
x:
	if uint32(X) < uint32(Y) {
		goto y
	}
	ad = cZ
z:
	bi = *(*int32)(unsafe.Add(a, uint32(ac)))
	bj = *(*int32)(unsafe.Add(a, uint32(ad)))
	ej = base.B2i32(uint32(bi) < uint32(bj))
	if uint32(bi) < uint32(bj) {
		goto A
	}
	c0 = ad
B:
	eT = *(*int64)(unsafe.Add(a, uint32(c0)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = eT
	if uint32(bi) < uint32(bj) {
		goto C
	}
	c1 = ac
D:
	eU = *(*int64)(unsafe.Add(a, uint32(c1)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = eU
	c2 = l << 3
	ae = l2 + c2
	n = e + c2
	bk = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ek = base.B2i32(uint32(bk) < uint32(bl))
	if uint32(bk) < uint32(bl) {
		goto E
	}
	c3 = 16
F:
	af = n + c3
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(n)))
	bm = n + base.B2i32(uint32(c4) < uint32(c5))<<3
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(bm)))
	el = base.B2i32(uint32(ag) < uint32(ah))
	if uint32(ag) < uint32(ah) {
		goto G
	}
	c6 = bm
H:
	eV = *(*int64)(unsafe.Add(a, uint32(c6)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = eV
	if uint32(bk) < uint32(bl) {
		goto I
	}
	c7 = 24
J:
	bn = n + c7
	ai = n + base.B2i32(uint32(c5) <= uint32(c4))<<3
	if uint32(ag) < uint32(ah) {
		goto K
	}
	c8 = af
L:
	aj = *(*int32)(unsafe.Add(a, uint32(bn)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)))
	em = base.B2i32(uint32(aj) < uint32(ak))
	if uint32(aj) < uint32(ak) {
		goto M
	}
	al = c8
N:
	if uint32(aj) < uint32(ak) {
		goto O
	}
	c9 = ai
P:
	if uint32(ag) < uint32(ah) {
		goto Q
	}
	am = c9
R:
	bo = *(*int32)(unsafe.Add(a, uint32(al)))
	bp = *(*int32)(unsafe.Add(a, uint32(am)))
	en = base.B2i32(uint32(bo) < uint32(bp))
	if uint32(bo) < uint32(bp) {
		goto S
	}
	da = am
T:
	eW = *(*int64)(unsafe.Add(a, uint32(da)))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = eW
	if uint32(bo) < uint32(bp) {
		goto U
	}
	db = al
V:
	eX = *(*int64)(unsafe.Add(a, uint32(db)))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = eX
	if uint32(aj) < uint32(ak) {
		goto W
	}
	dc = bn
X:
	eY = *(*int64)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = eY
	o = 4
c:
	dh = i - l
	if uint32(l) <= uint32(o) {
		goto Y
	}
	bq = o
	br = o << 3
Z:
	di = bq << 3
	dj = l2 + di
	bE = *(*int64)(unsafe.Add(a, uint32(e+di)))
	*(*int64)(unsafe.Add(a, uint32(dj))) = bE
	eo = *(*int32)(unsafe.Add(a, uint32(dj+-8)))
	dk = base.I32_wrap_i64(bE)
	if uint32(eo) <= uint32(dk) {
		goto aa
	}
	an = br
ab:
	bs = l2 + an
	e1 = *(*int64)(unsafe.Add(a, uint32(bs+-8)))
	*(*int64)(unsafe.Add(a, uint32(bs))) = e1
	if an != 8 {
		goto ac
	}
	dm = l2
ad:
	*(*int64)(unsafe.Add(a, uint32(dm))) = bE
aa:
	dn = bq + 1
	if dn != l {
		bq = dn
		br = br + 8
		goto Z
	}
Y:
	do = l << 3
	H = l2 + do
	if uint32(dh) <= uint32(o) {
		goto ae
	}
	bt = o << 3
	bu = o
	bv = 8
	bw = H
af:
	dp = bu << 3
	dq = H + dp
	bF = *(*int64)(unsafe.Add(a, uint32(e+do+dp)))
	*(*int64)(unsafe.Add(a, uint32(dq))) = bF
	eq = *(*int32)(unsafe.Add(a, uint32(dq+-8)))
	dr = base.I32_wrap_i64(bF)
	if uint32(eq) <= uint32(dr) {
		goto ag
	}
	bx = bw
	by = bv
ah:
	bz = bx + bt
	e2 = *(*int64)(unsafe.Add(a, uint32(bz+-8)))
	*(*int64)(unsafe.Add(a, uint32(bz))) = e2
	if bt != by {
		goto ai
	}
	dt = H
aj:
	*(*int64)(unsafe.Add(a, uint32(dt))) = bF
ag:
	du = bu + 1
	if du != dh {
		bu = du
		bv = bv + -8
		bw = bw + 8
		goto af
	}
ae:
	dv = -8
	dw = i<<3 + dv
	ao = l2
	bA = e
	ap = H + dv
	aq = l2 + dw
	bB = e + dw
	ar = H
	dx = l
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	bD = *(*int32)(unsafe.Add(a, uint32(ao)))
	es = base.B2i32(uint32(bC) < uint32(bD))
	if uint32(bC) < uint32(bD) {
		goto al
	}
	dy = ao
am:
	e3 = *(*int64)(unsafe.Add(a, uint32(dy)))
	*(*int64)(unsafe.Add(a, uint32(bA))) = e3
	as = *(*int32)(unsafe.Add(a, uint32(aq)))
	at = *(*int32)(unsafe.Add(a, uint32(ap)))
	et = base.B2i32(uint32(as) < uint32(at))
	if uint32(as) < uint32(at) {
		goto an
	}
	dz = aq
ao:
	e4 = *(*int64)(unsafe.Add(a, uint32(dz)))
	*(*int64)(unsafe.Add(a, uint32(bB))) = e4
	dA = -8
	dB = bA + 8
	if uint32(as) < uint32(at) {
		goto ap
	}
	dC = 0
aq:
	dD = ap + dC
	if uint32(at) <= uint32(as) {
		goto ar
	}
	dE = 0
as:
	dF = aq + dE
	dG = 3
	r = ao + base.B2i32(uint32(bD) <= uint32(bC))<<(uint(dG)%32)
	au = ar + es<<(uint(dG)%32)
	dH = dx + -1
	if dH != 0 {
		ao = r
		bA = dB
		ap = dD
		aq = dF
		bB = bB + dA
		ar = au
		dx = dH
		goto ak
	}
	av = dD + 8
	if i&1 == 0 {
		dK = r
		dL = au
		goto at
	}
	eu = base.B2i32(uint32(r) < uint32(av))
	if uint32(r) < uint32(av) {
		goto au
	}
	dI = au
av:
	e5 = *(*int64)(unsafe.Add(a, uint32(dI)))
	*(*int64)(unsafe.Add(a, uint32(dB))) = e5
	dJ = 3
	dK = r + eu<<(uint(dJ)%32)
	dL = au + base.B2i32(uint32(av) <= uint32(r))<<(uint(dJ)%32)
at:
	if dK != av {
		goto aw
	}
	if dL == dF+8 {
		goto a
	}
aw:
	dM = m.G1
	Fn217(m, dM+84110, 153, dM+522416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = x + 16
	return
h:
	I = l2 + -8
	d = l0
	b = l1
	J = l4
	ax = l5
d:
	if J != 0 {
		goto ax
	}
	Fn2840(m, d, b, l2, l3, 1)
	a = m.M
	goto a
e:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	cR = m.G1
	ee = m.G0
	k = ee - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cR + 211082
	ef = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(ef)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = cR + 534524
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2772(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	d5 = m.G1
	V = d5 + 534540
	d6 = m.G0
	c = d6 - 32
	m.G0 = c
	if uint32(b) < uint32(h) {
		goto aA
	}
	if uint32(b) < uint32(b) {
		goto aB
	}
	d7 = m.G2
	aw = base.I64_extend_i32_u(d7+32) << 32
	if uint32(h) <= uint32(b) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aw | base.I64_extend_i32_u(c+8)
	d8 = m.G1
	Fn217(m, d8+1206, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	K = int32(uint32(b) >> 3)
	s = d + K*56
	t = d + K<<5
	if uint32(b) < 64 {
		goto aD
	}
	if uint32(K) < 8 {
		aA = d
		aB = t
		aC = s
		goto aE
	}
	y = int32(uint32(K) >> 3)
	ay = y << 5
	az = y * 56
	dQ = Fn2842(m, d, d+ay, d+az, y)
	a = m.M
	dR = Fn2842(m, t, t+ay, t+az, y)
	a = m.M
	dS = Fn2842(m, s, s+ay, s+az, y)
	a = m.M
	aA = dQ
	aB = dR
	aC = dS
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(aA)))
	bH = *(*int32)(unsafe.Add(a, uint32(aB)))
	bI = base.B2i32(uint32(bG) < uint32(bH))
	bJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bI^base.B2i32(uint32(bH) < uint32(bJ)) != 0 {
		goto aF
	}
	bK = aB
aG:
	if bI^base.B2i32(uint32(bG) < uint32(bJ)) != 0 {
		goto aH
	}
	bL = bK
aI:
	u = bL
aJ:
	aD = J + -1
	dT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = dT
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	bS = int32(uint32(u-d) >> 3)
	if ax == 0 {
		goto aK
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(f) <= uint32(dU) {
		goto f
	}
aK:
	if uint32(l3) < uint32(b) {
		goto e
	}
	aE = b << 3
	L = l2 + aE
	aF = 0
	N = d
	aG = L
	z = bS
aL:
	bT = z + -3
	if uint32(z) < uint32(bT) {
		goto aM
	}
	bU = bT
aN:
	bV = d + bU<<3
	if uint32(bV) <= uint32(N) {
		aK = aF
		O = N
		aL = aG
		goto aO
	}
	aH = aF
	p = N
	A = aG
aP:
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	dV = base.B2i32(uint32(bW) < uint32(f))
	if uint32(bW) < uint32(f) {
		goto aQ
	}
	bX = A + -8
aR:
	ev = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(bX+aH<<3))) = ev
	bY = p + 8
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	dW = base.B2i32(uint32(bZ) < uint32(f))
	if uint32(bZ) < uint32(f) {
		goto aS
	}
	b0 = A + -16
aT:
	b1 = aH + dV
	ew = *(*int64)(unsafe.Add(a, uint32(bY)))
	*(*int64)(unsafe.Add(a, uint32(b0+b1<<3))) = ew
	b2 = p + 16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	dX = base.B2i32(uint32(b3) < uint32(f))
	if uint32(b3) < uint32(f) {
		goto aU
	}
	b4 = A + -24
aV:
	b5 = b1 + dW
	ex = *(*int64)(unsafe.Add(a, uint32(b2)))
	*(*int64)(unsafe.Add(a, uint32(b4+b5<<3))) = ex
	aI = A + -32
	b6 = p + 24
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	dY = base.B2i32(uint32(b7) < uint32(f))
	if uint32(b7) < uint32(f) {
		goto aW
	}
	b8 = aI
aX:
	b9 = b5 + dX
	ey = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(b8+b9<<3))) = ey
	ca = b9 + dY
	aJ = p + 32
	if uint32(aJ) < uint32(bV) {
		aH = ca
		p = aJ
		A = aI
		goto aP
	}
	aK = ca
	O = aJ
	aL = aI
aO:
	cb = d + z<<3
	if uint32(cb) <= uint32(O) {
		g = aK
		aP = O
		cg = aL
		goto aY
	}
	aM = aK
	P = O
	cc = aL
aZ:
	aN = cc + -8
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	dZ = base.B2i32(uint32(cd) < uint32(f))
	if uint32(cd) < uint32(f) {
		goto a0
	}
	ce = aN
a1:
	ez = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(ce+aM<<3))) = ez
	cf = aM + dZ
	aO = P + 8
	if uint32(aO) < uint32(cb) {
		aM = cf
		P = aO
		cc = aN
		goto aZ
	}
	g = cf
	aP = aO
	cg = aN
aY:
	if z == b {
		goto a2
	}
	ch = cg + -8
	eA = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(ch+g<<3))) = eA
	aF = g
	N = aP + 8
	aG = ch
	z = b
	goto aL
aD:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	bO = base.B2i32(uint32(bM) < uint32(bN))
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if bO^base.B2i32(uint32(bN) < uint32(bP)) != 0 {
		goto a3
	}
	bQ = t
a4:
	if bO^base.B2i32(uint32(bM) < uint32(bP)) != 0 {
		goto a5
	}
	bR = bQ
a6:
	u = bR
	goto aJ
aF:
	bK = aC
	goto aG
aH:
	bL = aA
	goto aI
a3:
	bQ = s
	goto a4
a5:
	bR = d
	goto a6
f:
	if uint32(l3) < uint32(b) {
		goto e
	}
	aW = b << 3
	Q = l2 + aW
	R = d
	aX = Q
	aY = 0
	D = bS
a7:
	cn = D + -3
	if uint32(D) < uint32(cn) {
		goto a8
	}
	co = cn
a9:
	cp = d + co<<3
	if uint32(cp) <= uint32(R) {
		S = R
		a2 = aX
		a3 = aY
		goto ba
	}
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	q = R
	E = aX
	aZ = aY
bb:
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	d0 = base.B2i32(uint32(cq) <= uint32(j))
	if uint32(cq) <= uint32(j) {
		goto bc
	}
	cr = E + -8
bd:
	eG = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(cr+aZ<<3))) = eG
	cs = q + 8
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	d1 = base.B2i32(uint32(ct) <= uint32(j))
	if uint32(ct) <= uint32(j) {
		goto be
	}
	cu = E + -16
bf:
	cv = aZ + d0
	eH = *(*int64)(unsafe.Add(a, uint32(cs)))
	*(*int64)(unsafe.Add(a, uint32(cu+cv<<3))) = eH
	cw = q + 16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	d2 = base.B2i32(uint32(cx) <= uint32(j))
	if uint32(cx) <= uint32(j) {
		goto bg
	}
	cy = E + -24
bh:
	cz = cv + d1
	eI = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(cy+cz<<3))) = eI
	a0 = E + -32
	cA = q + 24
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	d3 = base.B2i32(uint32(cB) <= uint32(j))
	if uint32(cB) <= uint32(j) {
		goto bi
	}
	cC = a0
bj:
	cD = cz + d2
	eJ = *(*int64)(unsafe.Add(a, uint32(cA)))
	*(*int64)(unsafe.Add(a, uint32(cC+cD<<3))) = eJ
	cE = cD + d3
	a1 = q + 32
	if uint32(a1) < uint32(cp) {
		q = a1
		E = a0
		aZ = cE
		goto bb
	}
	S = a1
	a2 = a0
	a3 = cE
ba:
	cF = d + D<<3
	if uint32(cF) <= uint32(S) {
		a7 = S
		cL = a2
		h = a3
		goto bk
	}
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	T = S
	cH = a2
	a4 = a3
bl:
	a5 = cH + -8
	cI = *(*int32)(unsafe.Add(a, uint32(T)))
	d4 = base.B2i32(uint32(cI) <= uint32(cG))
	if uint32(cI) <= uint32(cG) {
		goto bm
	}
	cJ = a5
bn:
	eK = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(cJ+a4<<3))) = eK
	cK = a4 + d4
	a6 = T + 8
	if uint32(a6) < uint32(cF) {
		T = a6
		cH = a5
		a4 = cK
		goto bl
	}
	a7 = a6
	cL = a5
	h = cK
bk:
	if D == b {
		goto bo
	}
	eL = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(l2+h<<3))) = eL
	R = a7 + 8
	aX = cL + -8
	aY = h + 1
	D = b
	goto a7
a2:
	B = g << 3
	if B == 0 {
		goto bp
	}
	base.MemoryCopy(m, d, l2, B)
bp:
	aQ = b - g
	if b == g {
		goto g
	}
	ci = aQ & 3
	if 4294967292 < uint32(g-b) {
		cj = 0
		goto bq
	}
	v = d + B
	C = 0
	aR = I + aE
br:
	eB = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(v))) = eB
	aS = 3
	eC = *(*int64)(unsafe.Add(a, uint32(L+(C^536870910)<<(uint(aS)%32))))
	*(*int64)(unsafe.Add(a, uint32(v+8))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(L+(C^536870909)<<(uint(aS)%32))))
	*(*int64)(unsafe.Add(a, uint32(v+16))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(L+(C^536870908)<<(uint(aS)%32))))
	*(*int64)(unsafe.Add(a, uint32(v+24))) = eE
	aT = C + 4
	if aQ&-4 != aT {
		v = v + 32
		C = aT
		aR = aR + -32
		goto br
	}
	if ci == 0 {
		goto g
	}
	cj = aT
bq:
	ck = cj << 3
	aU = I + (aE - ck)
	aV = d + ck + B
	cl = ci
bs:
	eF = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = eF
	cm = cl + -1
	if cm != 0 {
		aU = aU + -8
		aV = aV + 8
		cl = cm
		goto bs
	}
g:
	if g == 0 {
		goto f
	}
	if uint32(b) < uint32(g) {
		goto ay
	}
	Fn2841(m, d+B, aQ, l2, l3, aD, x+8)
	a = m.M
	if 33 <= uint32(g) {
		b = g
		J = aD
		goto d
	}
	e = d
	i = g
	goto b
aM:
	bU = 0
	goto aN
aQ:
	bX = l2
	goto aR
aS:
	b0 = l2
	goto aT
aU:
	b4 = l2
	goto aV
aW:
	b8 = l2
	goto aX
a0:
	ce = l2
	goto a1
bo:
	U = h << 3
	if U == 0 {
		goto bt
	}
	base.MemoryCopy(m, d, l2, U)
bt:
	if b == h {
		goto a
	}
	F = b - h
	cM = F & 3
	a8 = d + U
	if 4294967292 < uint32(h-b) {
		cN = 0
		goto bu
	}
	w = a8
	G = 0
	a9 = I + aW
bv:
	eM = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(w))) = eM
	ba = 3
	eN = *(*int64)(unsafe.Add(a, uint32(Q+(G^536870910)<<(uint(ba)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+8))) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(Q+(G^536870909)<<(uint(ba)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+16))) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(Q+(G^536870908)<<(uint(ba)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+24))) = eP
	bb = G + 4
	if F&-4 != bb {
		w = w + 32
		G = bb
		a9 = a9 + -32
		goto bv
	}
	if cM == 0 {
		goto bw
	}
	cN = bb
bu:
	cO = cN << 3
	bc = I - cO + aW
	bd = d + cO + U
	cP = cM
bx:
	eQ = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(bd))) = eQ
	cQ = cP + -1
	if cQ != 0 {
		bc = bc + -8
		bd = bd + 8
		cP = cQ
		goto bx
	}
bw:
	if uint32(b) < uint32(h) {
		goto az
	}
	if uint32(F) < 33 {
		e = a8
		i = F
		goto b
	}
	d = a8
	b = F
	J = aD
	ax = 0
	goto d
a8:
	co = 0
	goto a9
bc:
	cr = l2
	goto bd
be:
	cu = l2
	goto bf
bg:
	cy = l2
	goto bh
bi:
	cC = l2
	goto bj
bm:
	cJ = l2
	goto bn
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aw | base.I64_extend_i32_u(c+8)
	ed = m.G1
	Fn217(m, ed+1881, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	eb = m.G2
	dO = base.I64_extend_i32_u(eb+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dO | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dO | base.I64_extend_i32_u(c+8)
	ec = m.G1
	Fn217(m, ec+1881, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	d9 = m.G2
	dN = base.I64_extend_i32_u(d9+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dN | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dN | base.I64_extend_i32_u(c+8)
	ea = m.G1
	Fn217(m, ea+1824, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	de = 3
	df = l2 + i<<(uint(de)%32)
	Fn2843(m, e, l2, df)
	a = m.M
	dg = l << (uint(de) % 32)
	Fn2843(m, e+dg, l2+dg, df+64)
	a = m.M
	o = 8
	goto c
j:
	eZ = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eZ
	dd = l << 3
	e0 = *(*int64)(unsafe.Add(a, uint32(e+dd)))
	*(*int64)(unsafe.Add(a, uint32(l2+dd))) = e0
	o = 1
	goto c
k:
	cS = 24
	goto l
m:
	cV = W
	goto n
o:
	cW = 16
	goto p
q:
	cX = Z
	goto r
s:
	cY = Z
	goto t
u:
	ac = bh
	goto v
w:
	cZ = W
	goto x
y:
	ad = bg
	goto z
A:
	c0 = ac
	goto B
C:
	c1 = ad
	goto D
E:
	c3 = 24
	goto F
G:
	c6 = af
	goto H
I:
	c7 = 16
	goto J
K:
	c8 = ai
	goto L
M:
	al = bn
	goto N
O:
	c9 = af
	goto P
Q:
	am = bm
	goto R
S:
	da = al
	goto T
U:
	db = am
	goto V
W:
	dc = ai
	goto X
by:
	dm = l2 + dl
	goto ad
ac:
	dl = an + -8
	ep = *(*int32)(unsafe.Add(a, uint32(bs+-16)))
	if uint32(dk) < uint32(ep) {
		an = dl
		goto ab
	}
	goto by
bz:
	dt = ds + bt
	goto aj
ai:
	ds = bx + -8
	er = *(*int32)(unsafe.Add(a, uint32(bz+-16)))
	if uint32(dr) < uint32(er) {
		bx = ds
		by = by + 8
		goto ah
	}
	goto bz
al:
	dy = ar
	goto am
an:
	dz = ap
	goto ao
ap:
	dC = dA
	goto aq
ar:
	dE = -8
	goto as
au:
	dI = r
	goto av
}
func Fn2847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bg, g, o, an, ao, ap, aq, ar, k, as, at, p, d, q, au, av int32
	var l, h, b, r, aw, bh, ax, D, ay, E, az, aA, F, aB, G, aC int32
	var aD, e, s, aE, H, I, J, K, aF, L, aG, aH, N, O, t, P int32
	var aI, aJ, aK, i, aL, aM, aN, Q, aO, aP, u, aQ, R, S, aR, n int32
	var T, v, bi, U, aS, c, f, w, j, aT, aU, V, bj, aV, W, X int32
	var aW, x, y, Y, z, Z, aa, bk, aX, ab, A, aY, aZ, a0, ac, a1 int32
	var ad, ae, af, ag, bl, a2, a3, ah, ai, aj, ak, B, a4, a5, al, a6 int32
	var a7, a8, am, C, a9, ba int32
	var bb, bc, bd, be, bm, bn, bo, bp, bq, br, bf, bs, bt int64
	_ = bj
	bg = m.G0
	g = bg - 336
	m.G0 = g
	bb = 4611686018427387904
	bc = base.I64_extend_i32_u(l1)
	bd = base.I64_div_u_s(bb, bc)
	if uint32(l1) < 4097 {
		goto j
	}
	o = 1
	an = base.I32_clz(l1|o) ^ 31
	ao = an - int32(uint32(an)>>(uint(o)%32))
	k = int32(uint32(int32(int64(o<<(uint(ao)%32))+int64(int32(uint32(l1)>>(uint(ao)%32))))) >> (uint(o) % 32))
k:
	be = bd + base.I64_extend_i32_u(base.B2i32(bd*bc != bb))
	as = l0 + 16
	at = 0
	p = 1
	d = at
	q = at
l:
	au = 0
	av = base.B2i32(uint32(d) < uint32(l1))
	if av == au {
		R = au
		S = 1
		goto m
	}
	l = d << 3
	h = l0 + l
	b = l1 - d
	if uint32(b) < uint32(k) {
		goto c
	}
	if 2 <= uint32(b) {
		goto n
	}
	i = b
a:
	aL = 1
	u = i<<(uint(aL)%32) | aL
d:
	aQ = 1
	bf = base.I64_extend_i32_u(d)
	R = base.I32_wrap_i64(base.I64_clz((base.I64_extend_i32_u(int32(uint32(u)>>(uint(aQ)%32))+d)+bf)*be ^ (base.I64_extend_i32_u(d-int32(uint32(p)>>(uint(aQ)%32)))+bf)*be))
	S = u
m:
	if uint32(q) < 2 {
		a7 = p
		a8 = q
		goto e
	}
	aR = d << 3
	n = p
	T = q
o:
	v = T + -1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(g+270+v))))
	if uint32(bi) < uint32(R) {
		a7 = n
		a8 = T
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(g+4+v<<2)))
	aS = 1
	c = int32(uint32(U) >> (uint(aS) % 32))
	f = int32(uint32(n) >> (uint(aS) % 32))
	w = c + f
	if uint32(l3) < uint32(w) {
		goto p
	}
	if (U|n)&1 == 0 {
		goto q
	}
p:
	j = l0 + (d-w)<<3
	if U&1 == 0 {
		goto r
	}
s:
	if n&1 != 0 {
		goto t
	}
	aU = 1
	Fn2848(m, j+c<<3, f, l2, l3, base.I32_clz(f|aU)<<(uint(aU)%32)^62, 0)
	a = m.M
t:
	if f == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(f) {
		goto u
	}
	V = f
v:
	if uint32(l3) < uint32(V) {
		goto b
	}
	bj = base.B2i32(uint32(f) < uint32(c))
	aV = 3
	W = j + c<<(uint(aV)%32)
	X = V << (uint(aV) % 32)
	if X == 0 {
		goto w
	}
	if uint32(f) < uint32(c) {
		goto x
	}
	aW = j
y:
	base.MemoryCopy(m, l2, aW, X)
w:
	x = l2 + X
	if uint32(f) < uint32(c) {
		goto z
	}
	y = W
	Y = j
	z = l2
A:
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	bk = base.B2i32(uint32(Z) < uint32(aa))
	if uint32(Z) < uint32(aa) {
		goto B
	}
	aX = z
C:
	bs = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = bs
	ab = Y + 8
	A = z + base.B2i32(uint32(aa) <= uint32(Z))<<3
	if A == x {
		aj = ab
		ak = x
		B = A
		goto f
	}
	aY = y + bk<<3
	if aY != l0+aR {
		y = aY
		Y = ab
		z = A
		goto A
	}
	aj = ab
	ak = x
	B = A
f:
	a4 = ak - B
	if a4 == 0 {
		goto b
	}
	base.MemoryCopy(m, aj, B, a4)
b:
	a5 = 1
	al = w<<(uint(a5)%32) | a5
D:
	a6 = 1
	if uint32(a6) < uint32(v) {
		n = al
		T = v
		goto o
	}
	am = al
	C = a6
E:
	*(*uint8)(unsafe.Add(a, uint32(g+270+C))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(g+4+C<<2))) = am
	if av == 0 {
		goto g
	}
	a9 = 1
	p = S
	d = int32(uint32(S)>>(uint(a9)%32)) + d
	q = C + a9
	goto l
j:
	ap = l1 - int32(uint32(l1)>>1)
	aq = 64
	if uint32(ap) < uint32(aq) {
		goto F
	}
	ar = aq
G:
	k = ar
	goto k
F:
	ar = ap
	goto G
g:
	if am&1 != 0 {
		goto H
	}
	ba = 1
	Fn2848(m, l0, l1, l2, l3, base.I32_clz(l1|ba)<<(uint(ba)%32)^62, 0)
	a = m.M
H:
	m.G0 = g + 336
	return
c:
	if l4 != 0 {
		goto I
	}
	if uint32(k) < uint32(b) {
		goto J
	}
	aM = b
K:
	u = aM << 1
	goto d
n:
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	bh = base.B2i32(uint32(r) < uint32(aw))
	if uint32(r) < uint32(aw) {
		goto L
	}
	ax = 2
	if b == ax {
		i = ax
		goto a
	}
	D = 2
	ay = r
	E = as + l
M:
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(az) < uint32(ay) {
		e = D
		goto h
	}
	aA = D + 1
	if b != aA {
		D = aA
		ay = az
		E = E + 8
		goto M
	}
N:
	e = b
h:
	if uint32(e) < uint32(k) {
		goto c
	}
	if bh == 0 {
		i = e
		goto a
	}
	s = int32(uint32(e) >> 1)
	if s == 0 {
		i = e
		goto a
	}
	aE = e << 3
	H = h + aE
	if s == 1 {
		O = H
		t = 0
		P = e
		goto i
	}
	I = 0
	J = l0 + aE
	K = l0
O:
	aF = J + l + -8
	bm = *(*int64)(unsafe.Add(a, uint32(aF)))
	L = K + l
	bn = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(aF))) = bn
	*(*int64)(unsafe.Add(a, uint32(L))) = bm
	aG = L + 8
	bo = *(*int64)(unsafe.Add(a, uint32(aG)))
	aH = H + (I^536870910)<<3
	bp = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = bp
	*(*int64)(unsafe.Add(a, uint32(aH))) = bo
	N = I + 2
	if s&2147483646 != N {
		I = N
		J = J + -16
		K = K + 16
		goto O
	}
	if s&1 == 0 {
		i = e
		goto a
	}
	O = H
	t = N
	P = e
i:
	aI = 3
	aJ = h + t<<(uint(aI)%32)
	bq = *(*int64)(unsafe.Add(a, uint32(aJ)))
	aK = O + (t^-1)<<(uint(aI)%32)
	br = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = br
	*(*int64)(unsafe.Add(a, uint32(aK))) = bq
	i = P
	goto a
P:
	O = h + 16
	t = 0
	P = 2
	goto i
L:
	if b == 2 {
		goto P
	}
	F = 2
	aB = r
	G = as + l
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(aB) <= uint32(aC) {
		e = F
		goto h
	}
	aD = F + 1
	if b != aD {
		F = aD
		aB = aC
		G = G + 8
		goto Q
	}
	goto N
I:
	aN = 32
	if uint32(b) < uint32(aN) {
		goto R
	}
	Q = aN
S:
	aO = 0
	Fn2848(m, h, Q, l2, l3, aO, aO)
	a = m.M
	aP = 1
	u = Q<<(uint(aP)%32) | aP
	goto d
J:
	aM = k
	goto K
R:
	Q = b
	goto S
e:
	am = a7
	C = a8
	goto E
r:
	aT = 1
	Fn2848(m, j, c, l2, l3, base.I32_clz(c|aT)<<(uint(aT)%32)^62, 0)
	a = m.M
	goto s
q:
	al = w << 1
	goto D
u:
	V = c
	goto v
x:
	aW = W
	goto y
z:
	aZ = W
	a0 = x
	ac = l0 + -8 + aR
T:
	a1 = -8
	ad = aZ + a1
	ae = a0 + a1
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(ad)))
	bl = base.B2i32(uint32(af) < uint32(ag))
	if uint32(af) < uint32(ag) {
		goto U
	}
	a2 = ae
V:
	bt = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = bt
	a3 = 3
	ah = ae + bl<<(uint(a3)%32)
	ai = ad + base.B2i32(uint32(ag) <= uint32(af))<<(uint(a3)%32)
	if ai == j {
		goto W
	}
	if ah != l2 {
		aZ = ai
		a0 = ah
		ac = ac + -8
		goto T
	}
W:
	aj = ai
	ak = ah
	B = l2
	goto f
B:
	aX = y
	goto C
U:
	a2 = ad
	goto V
	goto g
}
func Fn2848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dP, x, I, d, b, J, ax, K, s, t, y, ay, az, dQ, dR, dS int32
	var aA, aB, aC, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, u int32
	var aD, dT, f, bS, dU, aE, L, aF, N, aG, z, bT, bU, bV, aH, p int32
	var A, bW, dV, bX, bY, bZ, dW, b0, b1, b2, b3, dX, b4, b5, aI, b6 int32
	var b7, dY, b8, b9, ca, aJ, aK, O, aL, cb, aM, P, cc, aN, cd, dZ int32
	var ce, cf, aO, g, aP, cg, ch, B, aQ, ci, v, C, aR, aS, aT, cj int32
	var ck, aU, aV, cl, cm, aW, Q, R, aX, aY, D, cn, co, cp, j, q int32
	var E, aZ, cq, d0, cr, cs, ct, d1, cu, cv, cw, cx, d2, cy, cz, a0 int32
	var cA, cB, d3, cC, cD, cE, a1, S, a2, a3, cF, cG, T, cH, a4, a5 int32
	var cI, d4, cJ, cK, a6, a7, cL, h, U, F, cM, a8, w, G, a9, ba int32
	var bb, cN, cO, bc, bd, cP, cQ, d5, V, d6, c, d7, d8, d9, ea, eb int32
	var ec, ed, cR, ee, k, ef, e, i, l, be, bf, eg, cS, W, cT, cU int32
	var bg, X, Y, eh, cV, Z, cW, bh, aa, ab, ei, cX, cY, ac, cZ, ad int32
	var bi, bj, ej, c0, c1, c2, ae, n, bk, bl, ek, c3, af, c4, c5, bm int32
	var ag, ah, el, c6, c7, bn, ai, c8, aj, ak, em, al, c9, am, bo, bp int32
	var en, da, db, dc, dd, de, df, dg, o, dh, bq, br, di, dj, eo, dk int32
	var an, bs, dl, ep, dm, dn, do, H, bt, bu, bv, bw, dp, dq, eq, dr int32
	var bx, by, bz, ds, er, dt, du, dv, dw, ao, bA, ap, aq, bB, ar, dx int32
	var bC, bD, es, dy, as, at, et, dz, dA, dB, dC, dD, dE, dF, dG, r int32
	var au, dH, av, eu, dI, dJ, dK, dL, dM int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, eO, eP, eQ, aw, dN, dO, eR, eS, eT, eU, eV, eW, eX int64
	var eY, eZ, e0, bE, e1, bF, e2, e3, e4, e5 int64
	_, _, _, _, _, _, _, _, _ = eg, eh, ei, ej, ek, el, em, en, et
	dP = m.G0
	x = dP - 16
	m.G0 = x
	if 33 <= uint32(l1) {
		goto h
	}
	e = l0
	i = l1
b:
	if uint32(i) < 2 {
		goto a
	}
	l = int32(uint32(i) >> 1)
	if 15 < uint32(i) {
		goto i
	}
	if uint32(i) <= 7 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eg = base.B2i32(uint32(be) < uint32(bf))
	if uint32(be) < uint32(bf) {
		goto k
	}
	cS = 16
l:
	W = e + cS
	cT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = e + base.B2i32(uint32(cT) < uint32(cU))<<3
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(bg)))
	eh = base.B2i32(uint32(X) < uint32(Y))
	if uint32(X) < uint32(Y) {
		goto m
	}
	cV = bg
n:
	eR = *(*int64)(unsafe.Add(a, uint32(cV)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eR
	Z = e + base.B2i32(uint32(cU) <= uint32(cT))<<3
	if uint32(be) < uint32(bf) {
		goto o
	}
	cW = 24
p:
	bh = e + cW
	aa = *(*int32)(unsafe.Add(a, uint32(bh)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)))
	ei = base.B2i32(uint32(aa) < uint32(ab))
	if uint32(aa) < uint32(ab) {
		goto q
	}
	cX = bh
r:
	eS = *(*int64)(unsafe.Add(a, uint32(cX)))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = eS
	if uint32(X) < uint32(Y) {
		goto s
	}
	cY = W
t:
	if uint32(aa) < uint32(ab) {
		goto u
	}
	ac = cY
v:
	if uint32(aa) < uint32(ab) {
		goto w
	}
	cZ = Z
x:
	if uint32(X) < uint32(Y) {
		goto y
	}
	ad = cZ
z:
	bi = *(*int32)(unsafe.Add(a, uint32(ac)))
	bj = *(*int32)(unsafe.Add(a, uint32(ad)))
	ej = base.B2i32(uint32(bi) < uint32(bj))
	if uint32(bi) < uint32(bj) {
		goto A
	}
	c0 = ad
B:
	eT = *(*int64)(unsafe.Add(a, uint32(c0)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = eT
	if uint32(bi) < uint32(bj) {
		goto C
	}
	c1 = ac
D:
	eU = *(*int64)(unsafe.Add(a, uint32(c1)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = eU
	c2 = l << 3
	ae = l2 + c2
	n = e + c2
	bk = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ek = base.B2i32(uint32(bk) < uint32(bl))
	if uint32(bk) < uint32(bl) {
		goto E
	}
	c3 = 16
F:
	af = n + c3
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(n)))
	bm = n + base.B2i32(uint32(c4) < uint32(c5))<<3
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(bm)))
	el = base.B2i32(uint32(ag) < uint32(ah))
	if uint32(ag) < uint32(ah) {
		goto G
	}
	c6 = bm
H:
	eV = *(*int64)(unsafe.Add(a, uint32(c6)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = eV
	if uint32(bk) < uint32(bl) {
		goto I
	}
	c7 = 24
J:
	bn = n + c7
	ai = n + base.B2i32(uint32(c5) <= uint32(c4))<<3
	if uint32(ag) < uint32(ah) {
		goto K
	}
	c8 = af
L:
	aj = *(*int32)(unsafe.Add(a, uint32(bn)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)))
	em = base.B2i32(uint32(aj) < uint32(ak))
	if uint32(aj) < uint32(ak) {
		goto M
	}
	al = c8
N:
	if uint32(aj) < uint32(ak) {
		goto O
	}
	c9 = ai
P:
	if uint32(ag) < uint32(ah) {
		goto Q
	}
	am = c9
R:
	bo = *(*int32)(unsafe.Add(a, uint32(al)))
	bp = *(*int32)(unsafe.Add(a, uint32(am)))
	en = base.B2i32(uint32(bo) < uint32(bp))
	if uint32(bo) < uint32(bp) {
		goto S
	}
	da = am
T:
	eW = *(*int64)(unsafe.Add(a, uint32(da)))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = eW
	if uint32(bo) < uint32(bp) {
		goto U
	}
	db = al
V:
	eX = *(*int64)(unsafe.Add(a, uint32(db)))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = eX
	if uint32(aj) < uint32(ak) {
		goto W
	}
	dc = bn
X:
	eY = *(*int64)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = eY
	o = 4
c:
	dh = i - l
	if uint32(l) <= uint32(o) {
		goto Y
	}
	bq = o
	br = o << 3
Z:
	di = bq << 3
	dj = l2 + di
	bE = *(*int64)(unsafe.Add(a, uint32(e+di)))
	*(*int64)(unsafe.Add(a, uint32(dj))) = bE
	eo = *(*int32)(unsafe.Add(a, uint32(dj+-8)))
	dk = base.I32_wrap_i64(bE)
	if uint32(eo) <= uint32(dk) {
		goto aa
	}
	an = br
ab:
	bs = l2 + an
	e1 = *(*int64)(unsafe.Add(a, uint32(bs+-8)))
	*(*int64)(unsafe.Add(a, uint32(bs))) = e1
	if an != 8 {
		goto ac
	}
	dm = l2
ad:
	*(*int64)(unsafe.Add(a, uint32(dm))) = bE
aa:
	dn = bq + 1
	if dn != l {
		bq = dn
		br = br + 8
		goto Z
	}
Y:
	do = l << 3
	H = l2 + do
	if uint32(dh) <= uint32(o) {
		goto ae
	}
	bt = o << 3
	bu = o
	bv = 8
	bw = H
af:
	dp = bu << 3
	dq = H + dp
	bF = *(*int64)(unsafe.Add(a, uint32(e+do+dp)))
	*(*int64)(unsafe.Add(a, uint32(dq))) = bF
	eq = *(*int32)(unsafe.Add(a, uint32(dq+-8)))
	dr = base.I32_wrap_i64(bF)
	if uint32(eq) <= uint32(dr) {
		goto ag
	}
	bx = bw
	by = bv
ah:
	bz = bx + bt
	e2 = *(*int64)(unsafe.Add(a, uint32(bz+-8)))
	*(*int64)(unsafe.Add(a, uint32(bz))) = e2
	if bt != by {
		goto ai
	}
	dt = H
aj:
	*(*int64)(unsafe.Add(a, uint32(dt))) = bF
ag:
	du = bu + 1
	if du != dh {
		bu = du
		bv = bv + -8
		bw = bw + 8
		goto af
	}
ae:
	dv = -8
	dw = i<<3 + dv
	ao = l2
	bA = e
	ap = H + dv
	aq = l2 + dw
	bB = e + dw
	ar = H
	dx = l
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	bD = *(*int32)(unsafe.Add(a, uint32(ao)))
	es = base.B2i32(uint32(bC) < uint32(bD))
	if uint32(bC) < uint32(bD) {
		goto al
	}
	dy = ao
am:
	e3 = *(*int64)(unsafe.Add(a, uint32(dy)))
	*(*int64)(unsafe.Add(a, uint32(bA))) = e3
	as = *(*int32)(unsafe.Add(a, uint32(aq)))
	at = *(*int32)(unsafe.Add(a, uint32(ap)))
	et = base.B2i32(uint32(as) < uint32(at))
	if uint32(as) < uint32(at) {
		goto an
	}
	dz = aq
ao:
	e4 = *(*int64)(unsafe.Add(a, uint32(dz)))
	*(*int64)(unsafe.Add(a, uint32(bB))) = e4
	dA = -8
	dB = bA + 8
	if uint32(as) < uint32(at) {
		goto ap
	}
	dC = 0
aq:
	dD = ap + dC
	if uint32(at) <= uint32(as) {
		goto ar
	}
	dE = 0
as:
	dF = aq + dE
	dG = 3
	r = ao + base.B2i32(uint32(bD) <= uint32(bC))<<(uint(dG)%32)
	au = ar + es<<(uint(dG)%32)
	dH = dx + -1
	if dH != 0 {
		ao = r
		bA = dB
		ap = dD
		aq = dF
		bB = bB + dA
		ar = au
		dx = dH
		goto ak
	}
	av = dD + 8
	if i&1 == 0 {
		dK = r
		dL = au
		goto at
	}
	eu = base.B2i32(uint32(r) < uint32(av))
	if uint32(r) < uint32(av) {
		goto au
	}
	dI = au
av:
	e5 = *(*int64)(unsafe.Add(a, uint32(dI)))
	*(*int64)(unsafe.Add(a, uint32(dB))) = e5
	dJ = 3
	dK = r + eu<<(uint(dJ)%32)
	dL = au + base.B2i32(uint32(av) <= uint32(r))<<(uint(dJ)%32)
at:
	if dK != av {
		goto aw
	}
	if dL == dF+8 {
		goto a
	}
aw:
	dM = m.G1
	Fn217(m, dM+84110, 153, dM+522416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = x + 16
	return
h:
	I = l2 + -8
	d = l0
	b = l1
	J = l4
	ax = l5
d:
	if J != 0 {
		goto ax
	}
	Fn2847(m, d, b, l2, l3, 1)
	a = m.M
	goto a
e:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	cR = m.G1
	ee = m.G0
	k = ee - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cR + 211082
	ef = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(ef)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = cR + 534524
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2772(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	d5 = m.G1
	V = d5 + 534540
	d6 = m.G0
	c = d6 - 32
	m.G0 = c
	if uint32(b) < uint32(h) {
		goto aA
	}
	if uint32(b) < uint32(b) {
		goto aB
	}
	d7 = m.G2
	aw = base.I64_extend_i32_u(d7+32) << 32
	if uint32(h) <= uint32(b) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aw | base.I64_extend_i32_u(c+8)
	d8 = m.G1
	Fn217(m, d8+1206, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	K = int32(uint32(b) >> 3)
	s = d + K*56
	t = d + K<<5
	if uint32(b) < 64 {
		goto aD
	}
	if uint32(K) < 8 {
		aA = d
		aB = t
		aC = s
		goto aE
	}
	y = int32(uint32(K) >> 3)
	ay = y << 5
	az = y * 56
	dQ = Fn2842(m, d, d+ay, d+az, y)
	a = m.M
	dR = Fn2842(m, t, t+ay, t+az, y)
	a = m.M
	dS = Fn2842(m, s, s+ay, s+az, y)
	a = m.M
	aA = dQ
	aB = dR
	aC = dS
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(aA)))
	bH = *(*int32)(unsafe.Add(a, uint32(aB)))
	bI = base.B2i32(uint32(bG) < uint32(bH))
	bJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bI^base.B2i32(uint32(bH) < uint32(bJ)) != 0 {
		goto aF
	}
	bK = aB
aG:
	if bI^base.B2i32(uint32(bG) < uint32(bJ)) != 0 {
		goto aH
	}
	bL = bK
aI:
	u = bL
aJ:
	aD = J + -1
	dT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = dT
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	bS = int32(uint32(u-d) >> 3)
	if ax == 0 {
		goto aK
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(f) <= uint32(dU) {
		goto f
	}
aK:
	if uint32(l3) < uint32(b) {
		goto e
	}
	aE = b << 3
	L = l2 + aE
	aF = 0
	N = d
	aG = L
	z = bS
aL:
	bT = z + -3
	if uint32(z) < uint32(bT) {
		goto aM
	}
	bU = bT
aN:
	bV = d + bU<<3
	if uint32(bV) <= uint32(N) {
		aK = aF
		O = N
		aL = aG
		goto aO
	}
	aH = aF
	p = N
	A = aG
aP:
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	dV = base.B2i32(uint32(bW) < uint32(f))
	if uint32(bW) < uint32(f) {
		goto aQ
	}
	bX = A + -8
aR:
	ev = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(bX+aH<<3))) = ev
	bY = p + 8
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	dW = base.B2i32(uint32(bZ) < uint32(f))
	if uint32(bZ) < uint32(f) {
		goto aS
	}
	b0 = A + -16
aT:
	b1 = aH + dV
	ew = *(*int64)(unsafe.Add(a, uint32(bY)))
	*(*int64)(unsafe.Add(a, uint32(b0+b1<<3))) = ew
	b2 = p + 16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	dX = base.B2i32(uint32(b3) < uint32(f))
	if uint32(b3) < uint32(f) {
		goto aU
	}
	b4 = A + -24
aV:
	b5 = b1 + dW
	ex = *(*int64)(unsafe.Add(a, uint32(b2)))
	*(*int64)(unsafe.Add(a, uint32(b4+b5<<3))) = ex
	aI = A + -32
	b6 = p + 24
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	dY = base.B2i32(uint32(b7) < uint32(f))
	if uint32(b7) < uint32(f) {
		goto aW
	}
	b8 = aI
aX:
	b9 = b5 + dX
	ey = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(b8+b9<<3))) = ey
	ca = b9 + dY
	aJ = p + 32
	if uint32(aJ) < uint32(bV) {
		aH = ca
		p = aJ
		A = aI
		goto aP
	}
	aK = ca
	O = aJ
	aL = aI
aO:
	cb = d + z<<3
	if uint32(cb) <= uint32(O) {
		g = aK
		aP = O
		cg = aL
		goto aY
	}
	aM = aK
	P = O
	cc = aL
aZ:
	aN = cc + -8
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	dZ = base.B2i32(uint32(cd) < uint32(f))
	if uint32(cd) < uint32(f) {
		goto a0
	}
	ce = aN
a1:
	ez = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(ce+aM<<3))) = ez
	cf = aM + dZ
	aO = P + 8
	if uint32(aO) < uint32(cb) {
		aM = cf
		P = aO
		cc = aN
		goto aZ
	}
	g = cf
	aP = aO
	cg = aN
aY:
	if z == b {
		goto a2
	}
	ch = cg + -8
	eA = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(ch+g<<3))) = eA
	aF = g
	N = aP + 8
	aG = ch
	z = b
	goto aL
aD:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	bO = base.B2i32(uint32(bM) < uint32(bN))
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if bO^base.B2i32(uint32(bN) < uint32(bP)) != 0 {
		goto a3
	}
	bQ = t
a4:
	if bO^base.B2i32(uint32(bM) < uint32(bP)) != 0 {
		goto a5
	}
	bR = bQ
a6:
	u = bR
	goto aJ
aF:
	bK = aC
	goto aG
aH:
	bL = aA
	goto aI
a3:
	bQ = s
	goto a4
a5:
	bR = d
	goto a6
f:
	if uint32(l3) < uint32(b) {
		goto e
	}
	aW = b << 3
	Q = l2 + aW
	R = d
	aX = Q
	aY = 0
	D = bS
a7:
	cn = D + -3
	if uint32(D) < uint32(cn) {
		goto a8
	}
	co = cn
a9:
	cp = d + co<<3
	if uint32(cp) <= uint32(R) {
		S = R
		a2 = aX
		a3 = aY
		goto ba
	}
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	q = R
	E = aX
	aZ = aY
bb:
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	d0 = base.B2i32(uint32(cq) <= uint32(j))
	if uint32(cq) <= uint32(j) {
		goto bc
	}
	cr = E + -8
bd:
	eG = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(cr+aZ<<3))) = eG
	cs = q + 8
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	d1 = base.B2i32(uint32(ct) <= uint32(j))
	if uint32(ct) <= uint32(j) {
		goto be
	}
	cu = E + -16
bf:
	cv = aZ + d0
	eH = *(*int64)(unsafe.Add(a, uint32(cs)))
	*(*int64)(unsafe.Add(a, uint32(cu+cv<<3))) = eH
	cw = q + 16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	d2 = base.B2i32(uint32(cx) <= uint32(j))
	if uint32(cx) <= uint32(j) {
		goto bg
	}
	cy = E + -24
bh:
	cz = cv + d1
	eI = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(cy+cz<<3))) = eI
	a0 = E + -32
	cA = q + 24
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	d3 = base.B2i32(uint32(cB) <= uint32(j))
	if uint32(cB) <= uint32(j) {
		goto bi
	}
	cC = a0
bj:
	cD = cz + d2
	eJ = *(*int64)(unsafe.Add(a, uint32(cA)))
	*(*int64)(unsafe.Add(a, uint32(cC+cD<<3))) = eJ
	cE = cD + d3
	a1 = q + 32
	if uint32(a1) < uint32(cp) {
		q = a1
		E = a0
		aZ = cE
		goto bb
	}
	S = a1
	a2 = a0
	a3 = cE
ba:
	cF = d + D<<3
	if uint32(cF) <= uint32(S) {
		a7 = S
		cL = a2
		h = a3
		goto bk
	}
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	T = S
	cH = a2
	a4 = a3
bl:
	a5 = cH + -8
	cI = *(*int32)(unsafe.Add(a, uint32(T)))
	d4 = base.B2i32(uint32(cI) <= uint32(cG))
	if uint32(cI) <= uint32(cG) {
		goto bm
	}
	cJ = a5
bn:
	eK = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(cJ+a4<<3))) = eK
	cK = a4 + d4
	a6 = T + 8
	if uint32(a6) < uint32(cF) {
		T = a6
		cH = a5
		a4 = cK
		goto bl
	}
	a7 = a6
	cL = a5
	h = cK
bk:
	if D == b {
		goto bo
	}
	eL = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(l2+h<<3))) = eL
	R = a7 + 8
	aX = cL + -8
	aY = h + 1
	D = b
	goto a7
a2:
	B = g << 3
	if B == 0 {
		goto bp
	}
	base.MemoryCopy(m, d, l2, B)
bp:
	aQ = b - g
	if b == g {
		goto g
	}
	ci = aQ & 3
	if 4294967292 < uint32(g-b) {
		cj = 0
		goto bq
	}
	v = d + B
	C = 0
	aR = I + aE
br:
	eB = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(v))) = eB
	aS = 3
	eC = *(*int64)(unsafe.Add(a, uint32(L+(C^536870910)<<(uint(aS)%32))))
	*(*int64)(unsafe.Add(a, uint32(v+8))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(L+(C^536870909)<<(uint(aS)%32))))
	*(*int64)(unsafe.Add(a, uint32(v+16))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(L+(C^536870908)<<(uint(aS)%32))))
	*(*int64)(unsafe.Add(a, uint32(v+24))) = eE
	aT = C + 4
	if aQ&-4 != aT {
		v = v + 32
		C = aT
		aR = aR + -32
		goto br
	}
	if ci == 0 {
		goto g
	}
	cj = aT
bq:
	ck = cj << 3
	aU = I + (aE - ck)
	aV = d + ck + B
	cl = ci
bs:
	eF = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = eF
	cm = cl + -1
	if cm != 0 {
		aU = aU + -8
		aV = aV + 8
		cl = cm
		goto bs
	}
g:
	if g == 0 {
		goto f
	}
	if uint32(b) < uint32(g) {
		goto ay
	}
	Fn2848(m, d+B, aQ, l2, l3, aD, x+8)
	a = m.M
	if 33 <= uint32(g) {
		b = g
		J = aD
		goto d
	}
	e = d
	i = g
	goto b
aM:
	bU = 0
	goto aN
aQ:
	bX = l2
	goto aR
aS:
	b0 = l2
	goto aT
aU:
	b4 = l2
	goto aV
aW:
	b8 = l2
	goto aX
a0:
	ce = l2
	goto a1
bo:
	U = h << 3
	if U == 0 {
		goto bt
	}
	base.MemoryCopy(m, d, l2, U)
bt:
	if b == h {
		goto a
	}
	F = b - h
	cM = F & 3
	a8 = d + U
	if 4294967292 < uint32(h-b) {
		cN = 0
		goto bu
	}
	w = a8
	G = 0
	a9 = I + aW
bv:
	eM = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(w))) = eM
	ba = 3
	eN = *(*int64)(unsafe.Add(a, uint32(Q+(G^536870910)<<(uint(ba)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+8))) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(Q+(G^536870909)<<(uint(ba)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+16))) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(Q+(G^536870908)<<(uint(ba)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+24))) = eP
	bb = G + 4
	if F&-4 != bb {
		w = w + 32
		G = bb
		a9 = a9 + -32
		goto bv
	}
	if cM == 0 {
		goto bw
	}
	cN = bb
bu:
	cO = cN << 3
	bc = I - cO + aW
	bd = d + cO + U
	cP = cM
bx:
	eQ = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(bd))) = eQ
	cQ = cP + -1
	if cQ != 0 {
		bc = bc + -8
		bd = bd + 8
		cP = cQ
		goto bx
	}
bw:
	if uint32(b) < uint32(h) {
		goto az
	}
	if uint32(F) < 33 {
		e = a8
		i = F
		goto b
	}
	d = a8
	b = F
	J = aD
	ax = 0
	goto d
a8:
	co = 0
	goto a9
bc:
	cr = l2
	goto bd
be:
	cu = l2
	goto bf
bg:
	cy = l2
	goto bh
bi:
	cC = l2
	goto bj
bm:
	cJ = l2
	goto bn
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aw | base.I64_extend_i32_u(c+8)
	ed = m.G1
	Fn217(m, ed+1881, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	eb = m.G2
	dO = base.I64_extend_i32_u(eb+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dO | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dO | base.I64_extend_i32_u(c+8)
	ec = m.G1
	Fn217(m, ec+1881, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	d9 = m.G2
	dN = base.I64_extend_i32_u(d9+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dN | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dN | base.I64_extend_i32_u(c+8)
	ea = m.G1
	Fn217(m, ea+1824, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	de = 3
	df = l2 + i<<(uint(de)%32)
	Fn2843(m, e, l2, df)
	a = m.M
	dg = l << (uint(de) % 32)
	Fn2843(m, e+dg, l2+dg, df+64)
	a = m.M
	o = 8
	goto c
j:
	eZ = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eZ
	dd = l << 3
	e0 = *(*int64)(unsafe.Add(a, uint32(e+dd)))
	*(*int64)(unsafe.Add(a, uint32(l2+dd))) = e0
	o = 1
	goto c
k:
	cS = 24
	goto l
m:
	cV = W
	goto n
o:
	cW = 16
	goto p
q:
	cX = Z
	goto r
s:
	cY = Z
	goto t
u:
	ac = bh
	goto v
w:
	cZ = W
	goto x
y:
	ad = bg
	goto z
A:
	c0 = ac
	goto B
C:
	c1 = ad
	goto D
E:
	c3 = 24
	goto F
G:
	c6 = af
	goto H
I:
	c7 = 16
	goto J
K:
	c8 = ai
	goto L
M:
	al = bn
	goto N
O:
	c9 = af
	goto P
Q:
	am = bm
	goto R
S:
	da = al
	goto T
U:
	db = am
	goto V
W:
	dc = ai
	goto X
by:
	dm = l2 + dl
	goto ad
ac:
	dl = an + -8
	ep = *(*int32)(unsafe.Add(a, uint32(bs+-16)))
	if uint32(dk) < uint32(ep) {
		an = dl
		goto ab
	}
	goto by
bz:
	dt = ds + bt
	goto aj
ai:
	ds = bx + -8
	er = *(*int32)(unsafe.Add(a, uint32(bz+-16)))
	if uint32(dr) < uint32(er) {
		bx = ds
		by = by + 8
		goto ah
	}
	goto bz
al:
	dy = ar
	goto am
an:
	dz = ap
	goto ao
ap:
	dC = dA
	goto aq
ar:
	dE = -8
	goto as
au:
	dI = r
	goto av
}
func Fn2875(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cf, ek, b, cg, d, bb, bc, h, C, v, ch, ci, cj, ck, cl, S int32
	var w, T, el, em, ao, en, bd, k, cm, g, e, cn, co, ap, cp, cq int32
	var U, aq, eo, cr, cs, n, ar, j, ep, s, as, x, V, eq, be, bf int32
	var D, er, bg, es, bh, et, bi, eu, bj, ev, bk, ew, bl, ex, ct, cu int32
	var o, p, ey, ez, eA, eB, eC, eD, at, eE, c, eF, eG, eH, eI, eJ int32
	var eK, eL, eM, W, cv, au, cw, cx, X, av, eN, cy, cz, aw, bm, cA int32
	var q, E, r, ax, ay, cB, cC, az, eO, aA, F, aB, eP, cD, cE, bn int32
	var bo, cF, aC, y, cG, cH, cI, cJ, cK, aD, aE, Y, aF, eQ, cL, aG int32
	var aH, aI, cM, aJ, eR, cN, z, cO, cP, cQ, aK, aL, eS, A, eT, eU int32
	var cR, cS, eV, eW, eX, eY, eZ, e0, aM, aN, aO, G, H, aP, bp, e1 int32
	var bq, br, aQ, cT, aR, e2, cU, I, Z, bs, aS, cV, cW, cX, bt, e3 int32
	var e4, J, aT, bu, bv, bw, e5, aU, aa, ab, t, e6, cY, cZ, e7, e8 int32
	var K, L, e9, c0, bx, fa, c1, c2, c3, fb, by, ac, B, fc, c4, c5 int32
	var aV, c6, c7, bz, bA, bB, bC, bD, c8, c9, da, db, fd, bE, dc, dd int32
	var de, df, fe, aW, ff, fg, fh, fi, fj, fk, dg, u, fl, fm, fn, fo int32
	var bF, fp, bG, fq, dh, di, aX, aY, dj, dk, dl, bH, N, bI, dm, dn int32
	var ad, fr, ae, do, dp, dq, af, ag, ah, O, f, bJ, P, bK, aZ, dr int32
	var bL, bM, bN, bO, bP, ds, dt, du, dv, fs, bQ, dw, dx, dy, dz, ft int32
	var a0, fu, fv, fw, fx, fy, ai, dA, dB, fz, fA, dC, dD int32
	var dE, fB, fC, dF, fD, fE, aj, dG, a1, fF, bR float64
	var dH, bS, dI, bT, dJ, dK, dL, a2, bU, dM, ak, fG, fH, fI, fJ, a3 int64
	var dN, dO, bV, dP, bW, dQ, dR, dS, a4, bX, dT, bY, bZ, a5, al, b0 int64
	var b1, b2, a6, b3, dU, dV, b4, dW, dX, b5, dY, b6, dZ, d0, fK, fL int64
	var fM, Q, R, b7, b8, a7, a8, d1, b9, d2, d3, d4, am, d5, ca, an int64
	var l, i, cb, fN, fO, d6, a9, fP, d7, fQ, d8, d9, cc, ea, fR, fS int64
	var eb, fT, cd, ec, fU, ce, ed, fV, ee, ba, ef, eg, eh, fW, ei, ej int64
	_, _, _, _ = el, eq, ex, fq
	cf = 0
	dE = float64(0)
	dH = 0
	ek = m.G0
	b = ek - 144
	m.G0 = b
	cg = 6
	if l2 != 0 {
		goto Q
	}
	O = l0
	f = b
	bJ = cg
	P = 0
	bK = cf
	bR = dE
v:
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = bK
	*(*float64)(unsafe.Add(a, uint32(f)+92)) = bR
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = bJ
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = P
	if uint32(P) < uint32(l2) {
		goto R
	}
	aZ = l2
S:
	dr = 1
	bL = l1
	bM = l2
	bN = cf
	bO = dr
	bP = 0
T:
	if bM != 0 {
		goto U
	}
	ds = aZ - bP
	if uint32(aZ) < uint32(ds) {
		goto V
	}
	dt = ds
W:
	dx = dt
	dy = bO
X:
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = dx
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = dy
	dz = m.G2
	eh = 32
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = base.I64_extend_i32_u(dz+145)<<(uint(eh)%64) | base.I64_extend_i32_u(f+72)
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = base.I64_extend_i32_u(dz+342)<<(uint(eh)%64) | base.I64_extend_i32_u(f+88)
	ft = m.G1
	Fn214(m, f+128, ft+1321, f+48)
	a = m.M
	a0 = m.Env.Malloc(m, int32(12))
	a = m.M
	if a0 == 0 {
		goto Y
	}
	fu = *(*int32)(unsafe.Add(a, uint32(f)+136))
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = fu
	fW = *(*int64)(unsafe.Add(a, uint32(f)+128))
	*(*int64)(unsafe.Add(a, uint32(a0))) = fW
	fv = *(*int32)(unsafe.Add(a, uint32(f)+88))
	switch fv + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
j:
	ei = 0
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = ei
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = ei
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = 1
	ai = O
	dA = a0
	dB = f
ab:
	fz = 0
	*(*uint8)(unsafe.Add(a, uint32(ai)+36)) = uint8(fz)
	*(*int32)(unsafe.Add(a, uint32(ai)+28)) = dA
	fA = m.G1
	*(*int32)(unsafe.Add(a, uint32(ai)+32)) = fA + 523892
	dC = ai
	dD = dB
	ej = 1
ac:
	*(*int64)(unsafe.Add(a, uint32(dC))) = ej
	m.G0 = dD + 144
	return
Q:
	d = 0
	bb = l2 + -1
	bc = l2
	h = l1
ad:
	C = l1 + d
	v = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ch = v + -9
	if 23 < uint32(ch) {
		goto w
	}
	if int32(1)<<(uint(ch)%32)&8388627 == 0 {
		goto w
	}
	ci = -1
	cj = 1
	ck = h + cj
	cl = d + cj
	if cl != l2 {
		d = cl
		bb = bb + ci
		bc = bc + ci
		h = ck
		goto ad
	}
	O = l0
	f = b
	bJ = cg
	P = l2
	bK = ck
	bR = dE
	goto v
w:
	if v == 45 {
		goto ae
	}
	if v != 78 {
		bd = v
		k = d
		cm = 1
		goto x
	}
	S = d + 3
	w = d + 1
	T = d + 2
	el = base.B2i32(uint32(l2) <= uint32(T))
	if uint32(l2) <= uint32(T) {
		goto k
	}
	if uint32(S) < uint32(w) {
		goto k
	}
	em = int32(*(*uint16)(unsafe.Add(a, uint32(l1+w))))
	if em != 20065 {
		goto k
	}
	ac = S
	a1 = math.Float64frombits(uint64(0x7ff8000000000000))
l:
	if uint32(l2) <= uint32(ac) {
		goto af
	}
	B = ac
ag:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l1+B))))
	c4 = fc + -9
	if 23 < uint32(c4) {
		goto y
	}
	if int32(1)<<(uint(c4)%32)&8388627 == 0 {
		goto y
	}
	c5 = B + 1
	if l2 != c5 {
		B = c5
		goto ag
	}
af:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = a1
	dC = l0
	dD = b
	ej = 0
	goto ac
e:
	fF = *(*float64)(unsafe.Add(a, uint32(b)+88))
	O = l0
	f = b
	bJ = af
	P = ag
	bK = ah
	bR = fF
	goto v
z:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eg
	af = do
	ag = dq
	ah = dp
	goto e
A:
	switch v + -34 {
	case 0:
		goto ah
	default:
		ae = 11
	case 11, 39, 44:
		do = bH
		dp = N
		dq = dm
		eg = ef
		goto z
	case 57:
		goto ai
	case 68, 82:
		ad = 1
		goto f
	case 76:
		goto aj
	case 89:
		goto ak
	}
al:
	switch bH + -1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
		af = ae
		ag = d
		ah = N
		goto e
	}
B:
	bH = dj
	N = dk
	bI = base.I32_wrap_i64(ba)
	dm = dl
	dn = base.I32_wrap_i64(int64(uint64(ba) >> 32))
	ef = ba
	goto A
k:
	if uint32(w) < uint32(l2) {
		goto ao
	}
	bF = w
ap:
	if uint32(w) < uint32(l2) {
		goto aq
	}
	aX = 6
	aY = bF
m:
	dj = aX
	dk = S
	dl = aY
	ba = base.I64_extend_i32_u(S)
	goto B
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	fo = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(fo)
	ai = l0
	dA = aW
	dB = b
	goto ab
C:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m.Env.Free(m, fn)
	a = m.M
	goto h
ar:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	fj = m.G1
	fk = m.G0
	dg = 32
	u = fk - dg
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 651
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bx
	fl = m.G2
	ee = base.I64_extend_i32_u(fl+dg) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = ee | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = ee | base.I64_extend_i32_u(u+12)
	fm = m.G1
	Fn217(m, fm+1375, u+16, fj+595100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if uint32((bd+-48)&255) < 10 {
		goto at
	}
	if bd&255 == 73 {
		goto au
	}
	aM = 13
	aN = h
	aO = k
	Q = dH
D:
	if uint32((v+-48)&255) < 10 {
		do = aM
		dp = aN
		dq = aO
		eg = Q
		goto z
	}
	bH = aM
	N = aN
	bI = base.I32_wrap_i64(Q)
	dm = aO
	dn = base.I32_wrap_i64(int64(uint64(Q) >> 32))
	ef = Q
	goto A
ae:
	ao = d + 1
	if !(uint32(ao) < uint32(l2)) {
		dj = 6
		dk = h
		dl = ao
		ba = dH
		goto B
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ao))))
	bd = en
	k = ao
	cm = 0
	goto x
n:
	*(*uint8)(unsafe.Add(a, uint32(b)+121)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	if i <= -23 {
		K = t
		goto c
	}
	if 37 < i {
		K = t
		goto c
	}
	if 9007199254740992 < uint64(l) {
		K = t
		goto c
	}
	if t != 0 {
		K = t
		goto c
	}
	if i < 23 {
		goto av
	}
	cb = 0
	e6 = m.G1
	fN = *(*int64)(unsafe.Add(a, uint32(e6+463440+base.I32_wrap_i64(i)<<3+-176)))
	m.Env.X__multi3(m, b+32, l, cb, fN, cb)
	a = m.M
	cY = 0
	fO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if fO != cb {
		K = cY
		goto c
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if 9007199254740992 < uint64(d6) {
		K = cY
		goto c
	}
	aj = base.F64_mul(base.F64_convert_i64_u(d6), float64(1e+22))
o:
	if g != 0 {
		goto aw
	}
	dG = aj
ax:
	ac = bo + d
	a1 = dG
	goto l
g:
	if uint32(j) <= uint32(G) {
		aQ = H
		a7 = R
		goto E
	}
	aP = G
	bp = H
	b7 = R
ay:
	if bp != 0 {
		goto az
	}
	aa = aP
	ab = j
	an = b7
i:
	t = 1
	l = an
	i = base.I64_extend_i32_u(ab) - base.I64_extend_i32_u(aa) + b3
	goto n
a:
	aL = b + 48
	eS = m.G0
	A = eS - 32
	m.G0 = A
	if uint32(l2) <= uint32(d) {
		goto aA
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(l1+d))))
	Fn2898(m, A+12, l1, l2, d, eT, 1)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if eU != -1 {
		goto aB
	}
	cR = m.G1
	Fn217(m, cR+202850, 207, cR+524100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if uint32(e) <= uint32(n) {
		goto G
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(C+n))))
	if eM != 46 {
		goto G
	}
	W = n + 1
	if 8 <= uint32(e-W) {
		goto aC
	}
	X = W
	a4 = ak
H:
	if uint32(e) <= uint32(X) {
		aw = X
		bY = a4
		goto I
	}
	av = X
	bX = a4
aD:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(h+av))))
	cy = eN + -48
	if 9 < uint32(cy&255) {
		aw = av
		bY = bX
		goto I
	}
	dT = bX*10 + base.I64_extend_i32_u(cy)&255
	cz = av + 1
	if uint32(cz) < uint32(e) {
		av = cz
		bX = dT
		goto aD
	}
	aw = e
	bY = dT
I:
	bm = aw - W
	if bm == 0 {
		goto a
	}
	q = aw
	bZ = bY
	a5 = 0 - base.I64_extend_i32_u(bm)
	E = C + W
	r = bm
aE:
	ax = r + j
	if uint32(e) <= uint32(q) {
		goto aF
	}
	if q == 0 {
		goto a
	}
	if ax == 0 {
		goto a
	}
	ay = 0
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(C+q))))
	if uint32((cB+-65)&255) < 26 {
		goto aG
	}
	cC = ay
aH:
	if (cC|cB)&255 == 101 {
		goto aI
	}
	bo = q
	a6 = a5
	b3 = 0
J:
	cF = 0
	if uint32(ax) < 20 {
		t = cF
		l = bZ
		i = a6
		goto n
	}
	aC = ax + -19
	y = g
aJ:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(h+y))))
	if cG != 48 {
		goto aK
	}
	cH = y + 1
	if uint32(cH) < uint32(e) {
		y = cH
		goto aJ
	}
	cI = aC - cn
	if uint32(aC) < uint32(cI) {
		goto aL
	}
	cJ = cI
aM:
	aG = e
	aH = cJ
	aI = e
p:
	if uint32(aH) <= uint32(aG-aI) {
		t = cF
		l = bZ
		i = a6
		goto n
	}
	cM = h + g
	aJ = 0
aN:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(cM+aJ))))
	if eR != 48 {
		z = aJ
		goto aO
	}
	cN = aJ + 1
	if j != cN {
		aJ = cN
		goto aN
	}
	z = j
aO:
	cO = 19
	if uint32(j-z) <= 7 {
		G = z
		H = cO
		R = 0
		goto g
	}
	dU = 0
	dV = *(*int64)(unsafe.Add(a, uint32(ar+z)))
	b4 = dV + -3472328296227680304
	if (dV+5063812098665367110|b4)&-9187201950435737472 != dU {
		G = z
		H = cO
		R = dU
		goto g
	}
	dW = b4*10 + int64(uint64(b4)>>8)
	dX = 1095216660735
	b5 = int64(uint64(int64(uint64(dW)>>16)&dX*42949672960001+dW&dX*4294967296000100) >> 32)
	cP = 11
	cQ = 8
	aK = z + cQ
	if uint32(cQ) <= uint32(j-aK) {
		goto aP
	}
	G = aK
	H = cP
	R = b5
	goto g
aQ:
	eD = m.G1
	at = eD + 524148
	eE = m.G0
	c = eE - 32
	m.G0 = c
	if uint32(l2) < uint32(d) {
		goto aR
	}
	if uint32(l2) < uint32(l2) {
		goto aS
	}
	eF = m.G2
	a3 = base.I64_extend_i32_u(eF+32) << 32
	if uint32(d) <= uint32(l2) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a3 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a3 | base.I64_extend_i32_u(c+8)
	eG = m.G1
	Fn217(m, eG+1206, c+16, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	s = b + 88
	as = k + 8
	x = k + 1
	V = k + 7
	eq = base.B2i32(uint32(l2) <= uint32(V))
	if uint32(l2) <= uint32(V) {
		goto q
	}
	if uint32(as) < uint32(x) {
		goto q
	}
	be = l1 + x
	fG = int64(*(*uint32)(unsafe.Add(a, uint32(be))))
	fH = int64(*(*uint8)(unsafe.Add(a, uint32(be+6))))
	fI = int64(*(*uint16)(unsafe.Add(a, uint32(be+4))))
	if fG|(fH<<48|fI<<32) != 34186468354778734 {
		goto q
	}
	if cm != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = -4503599627370496
aV:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
aW:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ey != 1 {
		goto aX
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aM = eB
	aN = eA
	aO = ez
	Q = fJ
	goto D
at:
	if uint32(l2) < uint32(d) {
		goto aQ
	}
	if l2 == d {
		g = 0
		goto K
	}
	switch v + -43 {
	case 0:
		goto a
	default:
		g = 0
	case 2:
		goto aY
	}
K:
	e = l2 - d
	if uint32(e) <= uint32(g) {
		goto a
	}
	cn = e - g
	if uint32(cn) < 8 {
		U = g
		a2 = 0
		goto L
	}
	co = bc - g
	ap = g
	bS = 0
aZ:
	dI = *(*int64)(unsafe.Add(a, uint32(h+ap)))
	bT = dI + -3472328296227680304
	if (dI+5063812098665367110|bT)&-9187201950435737472 != 0 {
		U = ap
		a2 = bS
		goto L
	}
	dJ = bT*10 + int64(uint64(bT)>>8)
	dK = 1095216660735
	dL = int64(uint64(int64(uint64(dJ)>>16)&dK*42949672960001+dJ&dK*4294967296000100)>>32) + bS*100000000
	cp = ap + 8
	cq = co + -8
	if 7 < uint32(cq) {
		co = cq
		ap = cp
		bS = dL
		goto aZ
	}
	U = cp
	a2 = dL
L:
	if uint32(e) <= uint32(U) {
		n = U
		ak = a2
		goto M
	}
	aq = U
	bU = a2
a0:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(h+aq))))
	cr = eo + -48
	if 9 < uint32(cr&255) {
		n = aq
		ak = bU
		goto M
	}
	dM = bU*10 + base.I64_extend_i32_u(cr)&255
	cs = aq + 1
	if uint32(cs) < uint32(e) {
		aq = cs
		bU = dM
		goto a0
	}
	n = e
	ak = dM
M:
	if n == g {
		goto a
	}
	ar = C + g
	j = n - g
	if uint32(j) <= 1 {
		goto F
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if ep != 48 {
		goto F
	}
	goto a
aY:
	g = 1
	goto K
b:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	goto aW
q:
	if uint32(x) < uint32(l2) {
		goto a1
	}
	bf = x
a2:
	if uint32(l2) <= uint32(x) {
		goto d
	}
	D = 10
	er = int32(*(*uint8)(unsafe.Add(a, uint32(l1+x))))
	if er == 110 {
		goto a3
	}
	o = x
	p = D
	goto b
aU:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 9218868437227405312
	goto aV
a1:
	bf = l2
	goto a2
d:
	o = bf
	p = 6
	goto b
a3:
	bg = k + 2
	if uint32(l2) <= uint32(bg) {
		goto d
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bg))))
	if es != 102 {
		o = bg
		p = D
		goto b
	}
	bh = k + 3
	if uint32(l2) <= uint32(bh) {
		goto d
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bh))))
	if et != 105 {
		o = bh
		p = D
		goto b
	}
	bi = k + 4
	if uint32(l2) <= uint32(bi) {
		goto d
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bi))))
	if eu != 110 {
		o = bi
		p = D
		goto b
	}
	bj = k + 5
	if uint32(l2) <= uint32(bj) {
		goto d
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bj))))
	if ev != 105 {
		o = bj
		p = D
		goto b
	}
	bk = k + 6
	if uint32(l2) <= uint32(bk) {
		goto d
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bk))))
	if ew != 116 {
		o = bk
		p = D
		goto b
	}
	if uint32(l2) <= uint32(V) {
		o = bf
		p = 6
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1+V))))
	ex = base.B2i32(bl == 121)
	if bl == 121 {
		goto a4
	}
	ct = 10
a5:
	if bl == 121 {
		goto a6
	}
	cu = V
a7:
	o = cu
	p = ct
	goto b
a4:
	ct = 6
	goto a5
a6:
	cu = as
	goto a7
aX:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fB = *(*float64)(unsafe.Add(a, uint32(b)+96))
	ac = eC
	a1 = fB
	goto l
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a3 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a3 | base.I64_extend_i32_u(c+8)
	eL = m.G1
	Fn217(m, eL+1881, c+16, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	eJ = m.G2
	dO = base.I64_extend_i32_u(eJ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dO | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dO | base.I64_extend_i32_u(c+8)
	eK = m.G1
	Fn217(m, eK+1881, c+16, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	eH = m.G2
	dN = base.I64_extend_i32_u(eH+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dN | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dN | base.I64_extend_i32_u(c+8)
	eI = m.G1
	Fn217(m, eI+1824, c+16, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cA = 0
	q = n
	bZ = ak
	a5 = 0
	E = cA
	r = cA
	goto aE
aC:
	cv = bb - n
	au = W
	bV = ak
a8:
	dP = *(*int64)(unsafe.Add(a, uint32(h+au)))
	bW = dP + -3472328296227680304
	if (dP+5063812098665367110|bW)&-9187201950435737472 != 0 {
		X = au
		a4 = bV
		goto H
	}
	dQ = bW*10 + int64(uint64(bW)>>8)
	dR = 1095216660735
	dS = int64(uint64(int64(uint64(dQ)>>16)&dR*42949672960001+dQ&dR*4294967296000100)>>32) + bV*100000000
	cw = au + 8
	cx = cv + -8
	if 7 < uint32(cx) {
		cv = cx
		au = cw
		bV = dS
		goto a8
	}
	X = cw
	a4 = dS
	goto H
aI:
	az = q + 1
	if uint32(e) <= uint32(az) {
		aA = ay
		F = az
		goto r
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(C+az))))
	switch eO + -43 {
	case 0:
		goto a9
	default:
		aA = ay
		F = az
	case 2:
		goto ba
	}
r:
	if uint32(e) <= uint32(F) {
		goto a
	}
	aB = F
	al = 0
bb:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(h+aB))))
	cD = eP + -48
	if 9 < uint32(cD&255) {
		bn = aB
		b1 = al
		goto bc
	}
	if al < 268435456 {
		goto bd
	}
	b0 = al
be:
	cE = aB + 1
	if uint32(cE) < uint32(e) {
		aB = cE
		al = b0
		goto bb
	}
	bn = e
	b1 = b0
bc:
	if bn == F {
		goto a
	}
	if aA != 0 {
		goto bf
	}
	b2 = b1
bg:
	bo = bn
	a6 = b2 + a5
	b3 = b2
	goto J
aF:
	if ax == 0 {
		goto a
	}
	bo = q
	a6 = a5
	b3 = 0
	goto J
aG:
	cC = 32
	goto aH
a9:
	aA = ay
	F = q + 2
	goto r
ba:
	aA = 1
	F = q + 2
	goto r
bd:
	b0 = al*10 + base.I64_extend_i32_u(cD)&255
	goto be
bf:
	b2 = 0 - b1
	goto bg
aK:
	cK = aC + (g - y)
	if uint32(aC) < uint32(cK) {
		goto bh
	}
	aD = cK
bi:
	aE = base.B2i32(uint32(y) < uint32(e)) & base.B2i32(cG == 46)
	Y = y + aE
	if uint32(Y) < uint32(e) {
		goto bj
	}
	aG = Y
	aH = aD
	aI = Y
	goto p
aL:
	cJ = 0
	goto aM
bh:
	aD = 0
	goto bi
bj:
	aF = y
bk:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(h+aE+aF))))
	if eQ != 48 {
		goto bl
	}
	cL = aF + 1
	if uint32(aE+cL) < uint32(e) {
		aF = cL
		goto bk
	}
	aG = e
	aH = aD
	aI = Y
	goto p
bl:
	aG = aE + aF
	aH = aD
	aI = Y
	goto p
aP:
	dY = *(*int64)(unsafe.Add(a, uint32(ar+aK)))
	b6 = dY + -3472328296227680304
	if (dY+5063812098665367110|b6)&-9187201950435737472 != 0 {
		G = aK
		H = cP
		R = b5
		goto g
	}
	dZ = b6*10 + int64(uint64(b6)>>8)
	d0 = 1095216660735
	G = z + 16
	H = 3
	R = int64(uint64(int64(uint64(dZ)>>16)&d0*42949672960001+dZ&d0*4294967296000100)>>32) + b5*100000000
	goto g
bm:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if eW != 0 {
		goto bn
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fC = *(*float64)(unsafe.Add(a, uint32(b)+56))
	ac = eX
	a1 = fC
	goto l
aB:
	eV = *(*int32)(unsafe.Add(a, uint32(A)+28))
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = eV
	fK = *(*int64)(unsafe.Add(a, uint32(A)+20))
	*(*int64)(unsafe.Add(a, uint32(aL)+12)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(A)+12))
	*(*int64)(unsafe.Add(a, uint32(aL)+4)) = fL
	*(*int32)(unsafe.Add(a, uint32(aL))) = 1
	m.G0 = A + 32
	goto bm
aA:
	cS = m.G1
	Fn191(m, cS+202815, 35, cS+524084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aM = e0
	aN = eZ
	aO = eY
	Q = fM
	goto D
E:
	if E == 0 {
		goto bo
	}
	cT = 0
	if a7 != 0 {
		I = cT
		goto s
	}
	if r == 0 {
		I = cT
		goto s
	}
	aR = 0
bp:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(E+aR))))
	if e2 != 48 {
		I = aR
		goto s
	}
	cU = aR + 1
	if r != cU {
		aR = cU
		goto bp
	}
	I = r
s:
	if uint32(aQ) < 9 {
		J = I
		aT = aQ
		am = a7
		goto t
	}
	Z = I
	bs = r - I
	aS = aQ
	a8 = a7
bq:
	if uint32(bs) < 8 {
		J = Z
		aT = aS
		am = a8
		goto t
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(E+Z)))
	b9 = d1 + -3472328296227680304
	if (d1+5063812098665367110|b9)&-9187201950435737472 != 0 {
		J = Z
		aT = aS
		am = a8
		goto t
	}
	d2 = b9*10 + int64(uint64(b9)>>8)
	d3 = 1095216660735
	d4 = int64(uint64(int64(uint64(d2)>>16)&d3*42949672960001+d2&d3*4294967296000100)>>32) + a8*100000000
	cV = -8
	cW = 8
	cX = Z + cW
	bt = aS + cV
	if uint32(cW) < uint32(bt) {
		Z = cX
		bs = bs + cV
		aS = bt
		a8 = d4
		goto bq
	}
	J = cX
	aT = bt
	am = d4
t:
	bu = 0
	if uint32(r) <= uint32(J) {
		aa = J
		ab = bu
		an = am
		goto i
	}
	bv = J
	bw = aT + -1
	d5 = am
br:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(E+bv))))
	ca = d5*10 + base.I64_extend_i32_u(e5+-48)&255
	aU = bv + 1
	if uint32(r) <= uint32(aU) {
		aa = aU
		ab = bu
		an = ca
		goto i
	}
	if bw != 0 {
		bv = aU
		bw = bw + -1
		d5 = ca
		goto br
	}
	aa = aU
	ab = bu
	an = ca
	goto i
bs:
	if bq == 0 {
		aa = br
		ab = j
		an = b8
		goto i
	}
	aQ = bq
	a7 = b8
	goto E
az:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(cM+aP))))
	b8 = b7*10 + base.I64_extend_i32_u(e1+-48)&255
	bq = bp + -1
	br = aP + 1
	if uint32(br) < uint32(j) {
		aP = br
		bp = bq
		b7 = b8
		goto ay
	}
	goto bs
bo:
	e3 = m.G1
	e4 = m.G1
	Fn296(m, e4+76355, 43, e3+595052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2884(m, b+72, i, l)
	a = m.M
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto N
	}
	if L < 0 {
		goto N
	}
	Fn2884(m, b+128, i, l+1)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if L != e9 {
		goto bt
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if a9 == fP {
		by = L
		ce = a9
		goto O
	}
bt:
	c0 = base.I32_wrap_i64(i)
	bx = c0 + 342
	if 650 < uint32(bx) {
		goto as
	}
	d7 = base.I64_clz(l)
	fa = m.G1
	c1 = fa + 463600 + bx<<4
	fQ = *(*int64)(unsafe.Add(a, uint32(c1)))
	d8 = 0
	d9 = l << (uint(d7) % 64)
	m.Env.X__multi3(m, b+16, fQ, d8, d9, d8)
	a = m.M
	cc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ea = 511
	if cc&ea != ea {
		cd = cc
		goto bu
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+16))
	fS = *(*int64)(unsafe.Add(a, uint32(c1)+8))
	eb = 0
	m.Env.X__multi3(m, b, fS, eb, d9, eb)
	a = m.M
	fT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cd = base.I64_extend_i32_u(base.B2i32(uint64(fT^-1) < uint64(fR))) + cc
bu:
	c2 = base.I32_wrap_i64(int64(uint64(cd)>>63)) ^ 1
	c3 = c0*217706>>16 - (c2 + base.I32_wrap_i64(d7)) + -31692
	ec = cd << (uint(base.I64_extend_i32_u(c2)) % 64)
bv:
	Fn2885(m, b+128, b+88, ec, c3+32768)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(b)+136))
	fU = *(*int64)(unsafe.Add(a, uint32(b)+128))
	by = fb
	ce = fU
O:
	aj = base.F64_reinterpret_i64(base.I64_extend_i32_u(by)<<52 | ce)
	goto o
av:
	cZ = base.I32_wrap_i64(i)
	dF = base.F64_convert_i64_u(l)
	if !(i < 0) {
		e7 = m.G1
		fD = *(*float64)(unsafe.Add(a, uint32(e7+474128+cZ<<3)))
		aj = base.F64_mul(fD, dF)
		goto o
	}
	e8 = m.G1
	fE = *(*float64)(unsafe.Add(a, uint32(e8+474128-cZ<<3)))
	aj = base.F64_div(dF, fE)
	goto o
N:
	if -1 < L {
		by = L
		ce = a9
		goto O
	}
	c3 = L
	ec = a9
	goto bv
aw:
	dG = base.F64_neg(aj)
	goto ax
y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 20
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	if uint32(B) < uint32(l2) {
		goto bw
	}
	aV = l2
bx:
	c6 = 1
	c7 = 0
	bz = l1
	bA = l2
	bB = c7
	bC = c7
	bD = c6
by:
	if bA != 0 {
		goto bz
	}
	c8 = aV - bB
	if uint32(aV) < uint32(c8) {
		goto bA
	}
	c9 = c8
bB:
	dd = c9
	de = bD
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = de
	df = m.G2
	ed = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(df+145)<<(uint(ed)%64) | base.I64_extend_i32_u(b+72)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(df+342)<<(uint(ed)%64) | base.I64_extend_i32_u(b+88)
	fe = m.G1
	Fn214(m, b+128, fe+1321, b+48)
	a = m.M
	aW = m.Env.Malloc(m, int32(12))
	a = m.M
	if aW == 0 {
		goto ar
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = ff
	fV = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(aW))) = fV
	fg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	switch fg + -1 {
	case 0:
		goto bD
	case 1:
		goto bE
	default:
		goto h
	}
bw:
	aV = B
	goto bx
bF:
	dd = aV + c6 - bE
	de = dc
	goto bC
bz:
	da = bC + 1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	fd = base.B2i32(db == 10)
	if db == 10 {
		goto bG
	}
	bE = bB
bH:
	dc = bD + fd
	if bC != B {
		bz = bz + 1
		bA = bA + -1
		bB = bE
		bC = da
		bD = dc
		goto by
	}
	goto bF
bA:
	c9 = 0
	goto bB
bG:
	bE = da
	goto bH
bE:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if fi != 0 {
		goto C
	}
	goto h
bD:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if fh == 0 {
		goto h
	}
	goto C
ao:
	bF = l2
	goto ap
aq:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+w))))
	if fp != 97 {
		aX = 10
		aY = w
		goto m
	}
	if uint32(l2) <= uint32(T) {
		aX = 6
		aY = bF
		goto m
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1+T))))
	fq = base.B2i32(bG == 78)
	if bG == 78 {
		goto bI
	}
	dh = 10
bJ:
	if bG == 78 {
		goto bK
	}
	di = T
bL:
	aX = dh
	aY = di
	goto m
bI:
	dh = 6
	goto bJ
bK:
	di = S
	goto bL
f:
	*(*uint8)(unsafe.Add(a, uint32(b)+89)) = uint8(ad)
	fr = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(fr)
	ae = -1
	goto al
ak:
	ad = 6
	goto f
ai:
	ad = 5
	goto f
ah:
	ad = 4
	goto f
aj:
	ad = 0
	goto f
P:
	m.Env.Free(m, dn)
	a = m.M
	af = ae
	ag = d
	ah = N
	goto e
an:
	if bI != 0 {
		goto P
	}
	af = ae
	ag = d
	ah = N
	goto e
am:
	if bI != 0 {
		goto P
	}
	af = ae
	ag = d
	ah = N
	goto e
R:
	aZ = P
	goto S
bM:
	dx = aZ + dr - bQ
	dy = dw
	goto X
U:
	du = bN + 1
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	fs = base.B2i32(dv == 10)
	if dv == 10 {
		goto bN
	}
	bQ = bP
bO:
	dw = bO + fs
	if bN != P {
		bL = bL + 1
		bM = bM + -1
		bN = du
		bO = dw
		bP = bQ
		goto T
	}
	goto bM
V:
	dt = 0
	goto W
bN:
	bQ = du
	goto bO
u:
	fy = *(*int32)(unsafe.Add(a, uint32(f)+96))
	m.Env.Free(m, fy)
	a = m.M
	goto j
Y:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	fx = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if fx != 0 {
		goto u
	}
	goto j
Z:
	fw = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if fw == 0 {
		goto j
	}
	goto u
	goto u
}
func Fn3450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bB, b, bC, bD, bE, bF, bG, bH, af, G, bI, bJ, ag, bK, j, bL int32
	var bM, bN, H, I, J, ah, ai, bO, bP, bQ, aj, bR, bS, bT, ak, bU int32
	var al, D, f, i, w, am, bV, bW, K, an, ao, ap, aq, ar, z, bX int32
	var L, as, at, bY, bZ, b0, A, au, b1, av, aw, b2, b3, ax, ay, az int32
	var N, aA, b4, aB, b5, O, aC, b6, k, b7, b8, aD, b9, ca, cb, aE int32
	var cc, aF, B, e, g, l, aG, cd, ce, P, aH, Q, R, aI, aJ, aK int32
	var C, cf, aL, aM, aN, cg, ch, ci, S, cj, ck, cl, cm, cn, aO, co int32
	var cp, cq, aP, T, aQ, U, aR, aS, cr, aT, cs, ct, cu, aU, cv, cw int32
	var cx, cy, cz, cA, E, V, cB, W, cC, h, aV, aW, aX, cD, aY, cE int32
	var cF, aZ, cG, x, cH, a0, cI, a1, cJ, cK, cL, cM, a2, a3, a4, cN int32
	var n, cO, cP, cQ, a5, cR, o, cS, cT, cU, cV, cW, a6, a7, a8, cX int32
	var p, cY, cZ, c0, c1, c2, c3, c4, X, a9, c5, q, c6, ba, bb, bc int32
	var c7, r, c8, c9, Y, Z, aa, bd, be, ab, bf, da, s, db, bg, bh int32
	var bi, dc, t, dd, de, df, bj, ac, dg, dh, di, dj, ad, dk, ae, dl int32
	var F, bk, bl, bm, dm, u, dn, bn, do, dp, bo, dq, y, dr, bp, ds int32
	var dt, du, bq, dv, dw, dx, br, dy, v, dz, c, d int32
	var dA, dB, dC, bs, dD, dE, dF, dG, dH, dI, bt, bu, dJ, dK, bv, bw int64
	var bx, by, bz, dL, dM, bA int64
	bB = m.G0
	b = bB - 192
	m.G0 = b
	bC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bC == 0 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+1700))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+324))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	if uint32(bF<<1) < uint32(l5) {
		goto m
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if bG == 1 {
		goto n
	}
	dA = *(*int64)(unsafe.Add(a, uint32(l1)))
	dB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dA^2|dB == 0 {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if bH == 2 {
		goto p
	}
	Fn3332(m, b+128, l1, l2+216, l3)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if af != 2 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = G
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if uint32(bI) < 2 {
		goto r
	}
	bJ = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(bJ+369)<<32 | base.I64_extend_i32_u(b+160)
	ag = m.G1
	bK = m.G0
	j = bK - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ag + 3000
	bL = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bL)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ag + 534108
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2772(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 192
	return
s:
	dx = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = base.I64_extend_i32_u(dx+369)<<32 | base.I64_extend_i32_u(b+80)
	br = m.G1
	dy = m.G0
	v = dy - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = br + 3000
	dz = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+28)) = uint16(dz)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = br + 534108
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = v + 12
	Fn2772(m, v+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dv = m.G1
	dw = m.G1
	Fn296(m, dw+76355, 43, dv+531272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bq = m.G1
	Fn217(m, bq+211340, 81, bq+528984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = 0
	d = l3
	goto a
v:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if de == 1 {
		goto u
	}
	dL = *(*int64)(unsafe.Add(a, uint32(l1)))
	dM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dL^2|dM == 0 {
		goto w
	}
	df = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if df == 2 {
		goto t
	}
	Fn3332(m, b+128, l1, l2+216, l3)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bj != 2 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if 2 <= uint32(dg) {
		goto s
	}
	m.Env.Free(m, ac)
	a = m.M
	Fn3340(m, b+56, l1, l2, l3, l4, l5)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	di = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = di
	d = dh
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
	bg = m.G2
	bh = 32
	bz = 32
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(bg+bh)<<(uint(bz)%64) | base.I64_extend_i32_u(b+172)
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = base.I64_extend_i32_u(bg+358)<<(uint(bz)%64) | base.I64_extend_i32_u(b+160)
	bi = m.G1
	dc = m.G0
	t = dc - bh
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bi + 1606
	dd = 1
	*(*uint16)(unsafe.Add(a, uint32(t)+28)) = uint16(dd)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = bi + 526796
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = t + 12
	Fn2772(m, t+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i
	if uint32(f) < uint32(ab) {
		goto c
	}
	if uint32(ab+1) < uint32(i) {
		goto c
	}
	bf = m.G1
	da = m.G0
	s = da - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 145
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bf + 208036
	db = 1
	*(*uint16)(unsafe.Add(a, uint32(s)+28)) = uint16(db)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = bf + 530824
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = s + 12
	Fn2772(m, s+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c9 == 0 {
		goto b
	}
	Y = 1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aa = Z << (uint(Y) % 32)
	bd = aa | Y
	by = *(*int64)(unsafe.Add(a, uint32(b)+84))
	if uint32(l5) <= uint32(aa) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l4+aa<<2))) = base.I32_wrap_i64(by) + 1
z:
	if uint32(l5) <= uint32(bd) {
		c = Y
		d = Z
		goto a
	}
	be = 1
	*(*int32)(unsafe.Add(a, uint32(l4+bd<<2))) = base.I32_wrap_i64(int64(uint64(by)>>32)) + be
	c = be
	d = Z
	goto a
A:
	Fn3334(m, b+80, l1, l2, l3)
	a = m.M
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	ba = m.G2
	bb = 32
	bx = 32
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(ba+bb)<<(uint(bx)%64) | base.I64_extend_i32_u(b+160)
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = base.I64_extend_i32_u(ba+358)<<(uint(bx)%64) | base.I64_extend_i32_u(b+80)
	bc = m.G1
	c7 = m.G0
	r = c7 - bb
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bc + 1606
	c8 = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+28)) = uint16(c8)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = bc + 526796
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 12
	Fn2772(m, r+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	X = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	if uint32(e) < uint32(X) {
		goto e
	}
	if uint32(X+1) < uint32(g) {
		goto e
	}
	a9 = m.G1
	c5 = m.G0
	q = c5 - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 145
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = a9 + 208036
	c6 = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+28)) = uint16(c6)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = a9 + 530824
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 12
	Fn2772(m, q+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn3340(m, b+8, l1, l2, l3, l4, l5)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = c4
	d = c3
	goto a
D:
	c1 = m.G1
	c2 = m.G1
	Fn296(m, c2+76355, 43, c1+531272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cZ = m.G1
	c0 = m.G1
	Fn296(m, c0+76355, 43, cZ+531272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	a6 = m.G2
	a7 = 32
	bw = 32
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(a6+a7)<<(uint(bw)%64) | base.I64_extend_i32_u(b+80)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_extend_i32_u(a6+358)<<(uint(bw)%64) | base.I64_extend_i32_u(b+176)
	a8 = m.G1
	cX = m.G0
	p = cX - a7
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = a8 + 1606
	cY = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(cY)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = a8 + 526796
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn2772(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cV = m.G1
	cW = m.G1
	Fn296(m, cW+76355, 43, cV+530840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cT = m.G1
	cU = m.G1
	Fn296(m, cU+76355, 43, cT+531272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	a5 = m.G1
	cR = m.G0
	o = cR - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = a5 + 206688
	cS = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(cS)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = a5 + 527552
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn2772(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cP = m.G1
	cQ = m.G1
	Fn296(m, cQ+76355, 43, cP+531288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
	a2 = m.G2
	a3 = 32
	bv = 32
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(a2+a3)<<(uint(bv)%64) | base.I64_extend_i32_u(b+172)
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = base.I64_extend_i32_u(a2+358)<<(uint(bv)%64) | base.I64_extend_i32_u(b+160)
	a4 = m.G1
	cN = m.G0
	n = cN - a3
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a4 + 1606
	cO = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(cO)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = a4 + 526796
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn2772(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cL = m.G1
	cM = m.G1
	Fn296(m, cM+76355, 43, cL+530840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cJ = m.G1
	cK = m.G1
	Fn296(m, cK+76355, 43, cJ+531272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a1 = m.G1
	Fn217(m, a1+211340, 81, a1+528984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+1700))
	bR = *(*int32)(unsafe.Add(a, uint32(aj)+324))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	if uint32(bS<<1) < uint32(l5) {
		goto K
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+1712))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+1716))
	bU = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = bT + (bU+-1)&-8 + 8
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	am = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	m.T0[am].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+128, al, D, f, i, w)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bV != 1 {
		goto f
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if bW&1 == 0 {
		goto L
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i
	if uint32(f) < uint32(K) {
		goto c
	}
	if uint32(K+1) < uint32(i) {
		goto c
	}
	an = m.G1
	Fn217(m, an+211340, 81, an+530856)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if bO == -1 {
		goto v
	}
	Fn3340(m, b+72, l1, l2, l3, l4, l5)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = bQ
	d = bP
	goto a
g:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bN == 0 {
		goto b
	}
	H = 1
	I = *(*int32)(unsafe.Add(a, uint32(b)+188))
	J = I << (uint(H) % 32)
	ah = J | H
	bs = *(*int64)(unsafe.Add(a, uint32(b)+180))
	if uint32(l5) <= uint32(J) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l4+J<<2))) = base.I32_wrap_i64(bs) + 1
M:
	if uint32(l5) <= uint32(ah) {
		c = H
		d = I
		goto a
	}
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(l4+ah<<2))) = base.I32_wrap_i64(int64(uint64(bs)>>32)) + ai
	c = ai
	d = I
	goto a
q:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dC
	bM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = af
	goto g
r:
	m.Env.Free(m, G)
	a = m.M
	Fn3334(m, b+176, l1, l2, l3)
	a = m.M
	goto g
o:
	Fn3334(m, b+176, l1, l2, l3)
	a = m.M
	goto g
K:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+1712))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+1716))
	cc = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aF = cb + (cc+-1)&-8 + 8
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	m.T0[aG].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+128, aF, B, e, g, l)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cd != 1 {
		goto b
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if ce&1 == 0 {
		goto N
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	if uint32(e) < uint32(P) {
		goto e
	}
	if uint32(P+1) < uint32(g) {
		goto e
	}
	aH = m.G1
	Fn217(m, aH+211340, 81, aH+530856)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if L&1 != 0 {
		goto A
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if b8 == 2 {
		goto G
	}
	Fn3332(m, b+128, l1, l2+216, l3)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aD != 2 {
		goto P
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn3336(m, b9)
	a = m.M
	Fn3334(m, b+80, l1, l2, l3)
	a = m.M
	goto d
Q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = w
	if uint32(f) < uint32(w) {
		goto i
	}
	if uint32(w+1) < uint32(A) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	au = 2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if b1 == au {
		goto I
	}
	av = l2 + 216
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+354)))
	if b2 != 1 {
		ax = 0
		goto R
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+355)))
	ax = b3
R:
	Fn3162(m, b+176, l1, av, b+128)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+180))
	az = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if az == 2 {
		aB = ay
		goto S
	}
	if az != 1 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if ax&1 == 0 {
		O = N
		goto k
	}
	Fn3161(m, b+160, b+128, ay, N, N, l1, av)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aA != 2 {
		goto T
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aB = b4
S:
	Fn3336(m, aB)
	a = m.M
	Fn3334(m, b+80, l1, l2, l3)
	a = m.M
	goto d
U:
	bZ = m.G1
	b0 = m.G1
	Fn296(m, b0+76355, 43, bZ+530808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto d
L:
	dD = *(*int64)(unsafe.Add(a, uint32(l1)))
	dE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dD^2|dE == 0 {
		goto y
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	ap = 0
	aq = i
V:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+132))
	z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i
	if uint32(f) < uint32(z) {
		goto c
	}
	if uint32(z+1) < uint32(i) {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if bX == 2 {
		goto J
	}
	Fn3330(m, b+176, l1+656, l2+408, b+128, ap)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+180))
	as = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if as == 2 {
		goto O
	}
	if as&1 != 0 {
		goto Q
	}
	if uint32(w) <= uint32(aq) {
		goto f
	}
	if ar == -1 {
		goto U
	}
	at = ar + 1
	m.T0[am].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+128, al, D, f, at, w)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bY != 0 {
		ap = z
		aq = at
		goto V
	}
	goto f
j:
	aC = m.G1
	b6 = m.G0
	k = b6 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 207
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aC + 209530
	b7 = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(b7)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aC + 533628
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2772(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if uint32(O) < uint32(A) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1
	goto d
T:
	if aA == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	O = b5
	goto k
P:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dF
	ca = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	goto d
N:
	dG = *(*int64)(unsafe.Add(a, uint32(l1)))
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dG^2|dH == 0 {
		goto B
	}
	Q = b + 108
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	aI = 0
	aJ = g
W:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	C = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	if uint32(e) < uint32(C) {
		goto e
	}
	if uint32(C+1) < uint32(g) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if cf == 2 {
		goto F
	}
	Fn3330(m, b+176, l1+656, l2+408, b+128, aI)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aM == 2 {
		goto X
	}
	if aM&1 != 0 {
		goto Y
	}
	if uint32(l) <= uint32(aJ) {
		goto b
	}
	if aK == -1 {
		goto Z
	}
	aN = aK + 1
	m.T0[aG].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+128, aF, B, e, aN, l)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cg != 0 {
		aI = C
		aJ = aN
		goto W
	}
	goto b
X:
	if aL&1 != 0 {
		goto C
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aj)+324))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	if uint32(cm<<1) < uint32(l5) {
		goto aa
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if cn == 2 {
		goto E
	}
	Fn3332(m, b+128, l1, l2+216, l3)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aO != 2 {
		goto ab
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn3336(m, co)
	a = m.M
	Fn3334(m, b+176, l1, l2, l3)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aP = cp
ac:
	if aP&1 == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aQ = 1
	U = T << (uint(aQ) % 32)
	aR = U | aQ
	bt = *(*int64)(unsafe.Add(a, uint32(b)+180))
	if uint32(l5) <= uint32(U) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l4+U<<2))) = base.I32_wrap_i64(bt) + 1
ad:
	if uint32(l5) <= uint32(aR) {
		c = 1
		d = T
		goto a
	}
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(l4+aR<<2))) = base.I32_wrap_i64(int64(uint64(bt)>>32)) + aS
	c = aS
	d = T
	goto a
Y:
	S = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l
	if uint32(e) < uint32(l) {
		goto h
	}
	if uint32(l+1) < uint32(S) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	Fn3340(m, b+40, l1, l2, b+128, l4, l5)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c = ck
	d = cj
	goto a
ae:
	ch = m.G1
	ci = m.G1
	Fn296(m, ci+76355, 43, ch+530808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	goto ae
aa:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if cr == -1 {
		goto af
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+1416))
	cs = *(*int32)(unsafe.Add(a, uint32(aT)+304))
	ct = *(*int32)(unsafe.Add(a, uint32(aT)+308))
	if cs == ct {
		goto ag
	}
af:
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if cu == 2 {
		goto D
	}
	Fn3332(m, b+128, l1, l2+216, l3)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aU != 2 {
		goto ah
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn3336(m, cv)
	a = m.M
	Fn3340(m, b+16, l1, l2, l3, l4, l5)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = cx
	d = cw
	goto a
ab:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dI
	cq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cq
	aP = aO
	goto ac
ai:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	E = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cB
	W = b + 100
	cC = m.G0
	h = cC - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = V
	aV = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if uint32(E+1) < uint32(V) {
		goto aj
	}
	if uint32(E) <= uint32(aV) {
		goto ak
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aV
	aW = m.G2
	bu = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(aW+32)<<(uint(bu)%64) | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(aW+358)<<(uint(bu)%64) | base.I64_extend_i32_u(h+4)
	aX = m.G1
	Fn217(m, aX+1606, h+16, aX+526796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn3340(m, b+32, l1, l2, l3, l4, l5)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = cz
	d = cy
	goto a
ah:
	if aU != 0 {
		goto ai
	}
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	dJ = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dK
	cD = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cD
	Fn3340(m, b+24, l1, l2, b+128, l4, l5)
	a = m.M
	aY = 1
	cE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cE != aY {
		goto am
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = aY
	d = cF
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = V
	m.G0 = h + 32
	goto al
am:
	aZ = m.G1
	cG = m.G0
	x = cG - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ + 209261
	cH = m.G2
	a0 = 8
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = base.I64_extend_i32_u(cH+a0)<<32 | base.I64_extend_i32_u(x)
	cI = m.G1
	Fn217(m, cI+3861, x+a0, aZ+533492)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn3340(m, b+48, l1, l2, l3, l4, l5)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	du = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c = du
	d = dt
	goto a
x:
	if bj == 0 {
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ad
	if uint32(F+1) < uint32(ad) {
		goto an
	}
	if uint32(F) <= uint32(ae) {
		goto ao
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	bk = m.G2
	bl = 32
	bA = 32
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(bk+bl)<<(uint(bA)%64) | base.I64_extend_i32_u(b+80)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_extend_i32_u(bk+358)<<(uint(bA)%64) | base.I64_extend_i32_u(b+176)
	bm = m.G1
	dm = m.G0
	u = dm - bl
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bm + 1606
	dn = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+28)) = uint16(dn)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = bm + 526796
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = u + 12
	Fn2772(m, u+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(dk)
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	Fn3340(m, b+64, l1, l2, b+128, l4, l5)
	a = m.M
	bn = 1
	do = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if do == bn {
		dp = *(*int32)(unsafe.Add(a, uint32(b)+68))
		c = bn
		d = dp
		goto a
	}
	bo = m.G1
	dq = m.G0
	y = dq - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(y))) = bo + 209261
	dr = m.G2
	bp = 8
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(dr+bp)<<32 | base.I64_extend_i32_u(y)
	ds = m.G1
	Fn217(m, ds+3861, y+bp, bo+533492)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3774(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cn, gm, b, gn, V, aP, co, gp, s, gq, br, aQ, gr, dv, cp, gs int32
	var dw, gt, dx, gu, bs, gv, gw, W, aR, cq, gx, t, gy, bt, aS, gz int32
	var dy, cr, gA, dz, gB, dA, gC, bu, gD, d, gE, dB, gF, X, aT, cs int32
	var gG, u, gH, bv, aU, gI, dC, ct, gJ, dD, gK, dE, gL, bw, gM, dF int32
	var Y, dG, Z, dH, cu, gN, dI, gO, gP, dJ, dK, cv, dL, cw, v, cx int32
	var gQ, dM, gR, bx, gS, gT, gU, gV, by, gW, gX, dN, g, w, dO, gY int32
	var bz, cy, gZ, aa, aV, cz, g0, x, g1, bA, aW, g2, dP, cA, g3, dQ int32
	var g4, dR, g5, ab, g6, j, cB, g7, ac, aX, cC, g8, y, g9, bB, aY int32
	var ha, dS, cD, hb, dT, hc, dU, hd, ad, he, dV, bC, aZ, dW, hf, dX int32
	var hg, ae, a0, cE, hh, z, hi, bD, a1, hj, dY, cF, hk, dZ, hl, d0 int32
	var hm, a2, hn, ho, a3, bE, bF, d1, af, d2, ag, d3, cG, hp, d4, hq int32
	var hr, d5, d6, cH, d7, cI, A, cJ, hs, d8, ht, bG, hu, hv, hw, ah int32
	var a4, cK, hx, B, hy, bH, a5, hz, d9, cL, hA, ea, hB, eb, hC, bI int32
	var hD, hE, ai, a6, cM, hF, C, hG, bJ, a7, hH, ec, cN, hI, ed, hJ int32
	var ee, hK, h, hL, hM, ef, aj, hN, bK, eg, hO, N, cO, eh, ei, hP int32
	var ej, ek, cP, cQ, hQ, hR, hS, hT, hU, k, cR, el, hV, em, en, hW int32
	var hX, hY, hZ, h0, h1, h2, eo, ep, eq, h3, ak, a8, cS, h4, D, h5 int32
	var bL, a9, h6, er, cT, h7, es, h8, et, h9, al, ia, eu, ev, am, ew int32
	var an, ex, cU, ib, ey, ic, id, ez, eA, cV, eB, cW, E, cX, ie, eC int32
	var ig, bM, ih, ii, ij, ao, ba, cY, ik, F, il, bN, bb, im, eD, cZ int32
	var in, eE, io, eF, ip, ap, iq, eG, bO, eH, eI, ir, is, aq, bc, c0 int32
	var it, G, iu, bP, bd, iv, eJ, c1, iw, eK, ix, eL, iy, be, iz, iA int32
	var iB, bQ, c2, iC, eM, iD, eN, iE, iF, iG, iH, iI, iJ, ar, bf, c3 int32
	var iK, H, iL, bR, bg, iM, eO, c4, iN, eP, iO, eQ, iP, bh, iQ, as int32
	var eR, at, eS, c5, iR, eT, iS, iT, eU, eV, c6, eW, c7, I, c8, iU int32
	var iV, iW, iX, e, c, iY, eX, iZ, bS, c9, i0, l, bi, eY, n, i1 int32
	var bT, bj, i2, eZ, da, i3, e0, i4, au, e1, e2, db, o, i5, i6, e3 int32
	var bU, i7, O, bV, av, bW, i8, e4, e5, e6, bX, bY, i9, dc, e7, e8 int32
	var e9, bZ, b0, fa, fb, ja, fc, jb, fd, fe, dd, aw, de, b1, jc, df int32
	var ff, dg, dh, jd, je, fg, i, fh, b2, b3, b4, bk, fi, fj, fk, b5 int32
	var fl, fm, b6, ax, b7, fn, fo, ay, P, jf, jg, jh, ji, jj, jk, fp int32
	var J, jl, jm, fq, fr, di, fs, ft, fu, fv, jn, az, jo, fw, fx, fy int32
	var Q, fz, dj, fA, jp, fB, K, aA, jq, jr, bl, js, jt, ju, jv, fC int32
	var L, jw, jx, b8, fD, aB, R, bm, b9, jy, fE, fF, ca, cb, jz, fG int32
	var fH, fI, fJ, cc, fK, fL, fM, fN, fO, fP, dk, aC, cd, jA, fQ, dl int32
	var p, jB, ce, dm, bn, jC, S, dn, jD, fR, aD, T, bo, cf, jE, fS int32
	var fT, cg, ch, jF, fU, fV, fW, fX, ci, fY, fZ, f0, f1, f2, f3, do int32
	var aE, cj, jG, f4, dp, bp, jH, jI, jJ, jK, bq, jL, jM, jN, f5, f6 int32
	var f7, f8, dq, f, jO, jP, ck, f9, aF, dr, jQ, jR, ds, cl, U, dt int32
	var ga, gb, gc, du, aG, aH, aI, aJ, aK, aL, aM, aN, jS, jT, cm, jU int32
	var r, gd, jV, jW, jX, jY, jZ, ge, j0, j1, j2, gf, j3, gg, gh, j4 int64
	var gi, q, gj, j5, gk, gl, aO, j6 int64
	cn = 0
	r = 0
	gm = m.G0
	b = gm - 80
	m.G0 = b
	gn = m.G0
	V = gn - 16
	m.G0 = V
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	co = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(gp)+80))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = s
	if s == cn {
		goto l
	}
	if uint32(s) < uint32(aP) {
		goto aw
	}
	if s == aP {
		goto l
	}
ax:
	gv = m.G1
	Fn258(m, co, aP, s, aP, gv+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	jU = m.G1
	Fn2785(m, bi, l, cm, l, jU+594796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn194(m, 1, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	jT = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = jT + 1
	m.G0 = b + 80
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aJ
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aI)
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	jS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = jS
	j6 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = j6
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(base.B2i32(bw == 80))
	goto e
m:
	iI = *(*int32)(unsafe.Add(a, uint32(j)))
	if iI == g {
		goto az
	}
	iJ = m.G0
	ar = iJ - 16
	m.G0 = ar
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(iK)+80))
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = H
	if H == 0 {
		goto n
	}
	if uint32(H) < uint32(bf) {
		goto aA
	}
	if H == bf {
		goto n
	}
aB:
	iQ = m.G1
	Fn258(m, c3, bf, H, bf, iQ+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	ep = *(*int32)(unsafe.Add(a, uint32(d)+88))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	h3 = m.G0
	ak = h3 - 16
	m.G0 = ak
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(h4)+80))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = D
	if D == 0 {
		goto o
	}
	if uint32(D) < uint32(a8) {
		goto aD
	}
	if D == a8 {
		goto o
	}
aE:
	ia = m.G1
	Fn258(m, cS, a8, D, a8, ia+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	eo = m.G1
	Fn217(m, eo+212082, 117, eo+536060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	gE = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if gE != 0 {
		goto aG
	}
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = dB
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = -1
	gF = m.G0
	X = gF - 16
	m.G0 = X
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(gG)+80))
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = u
	if u == dB {
		goto p
	}
	if uint32(u) < uint32(aT) {
		goto aH
	}
	if u == aT {
		goto p
	}
aI:
	gM = m.G1
	Fn258(m, cs, aT, u, aT, gM+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	if bs == 112 {
		goto Y
	}
	gw = m.G0
	W = gw - 16
	m.G0 = W
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(gx)+80))
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = t
	if t == 0 {
		goto q
	}
	if uint32(t) < uint32(aR) {
		goto aK
	}
	if t == aR {
		goto q
	}
aL:
	gD = m.G1
	Fn258(m, cq, aR, t, aR, gD+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if s == aP {
		goto aM
	}
	br = co + s
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(br))))
	if aQ <= -1 {
		goto aN
	}
	bs = aQ & 255
r:
	m.G0 = V + 16
	goto aJ
aw:
	gq = int32(*(*int8)(unsafe.Add(a, uint32(co+s))))
	if gq < -64 {
		goto ax
	}
	goto l
aO:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(br)+3)))
	bs = dw<<6 | gu&63 | cp<<18&1835008
	goto r
aM:
	gt = m.G2
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = base.I64_extend_i32_u(gt+32)<<32 | base.I64_extend_i32_u(V+4)
	dx = m.G1
	Fn217(m, dx+1099, V+8, dx+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(br)+1)))
	dv = gr & 63
	cp = aQ & 31
	if !(4294967263 < uint32(aQ)) {
		bs = cp<<6 | dv
		goto r
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+2)))
	dw = dv<<6 | gs&63
	if 4294967280 <= uint32(aQ) {
		goto aO
	}
	bs = dw | cp<<12
	goto r
aP:
	if bu != 80 {
		goto aF
	}
	goto Y
q:
	if t == aR {
		goto aQ
	}
	bt = cq + t
	aS = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	if aS <= -1 {
		goto aR
	}
	bu = aS & 255
s:
	m.G0 = W + 16
	goto aP
aK:
	gy = int32(*(*int8)(unsafe.Add(a, uint32(cq+t))))
	if gy < -64 {
		goto aL
	}
	goto q
aS:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+3)))
	bu = dz<<6 | gC&63 | cr<<18&1835008
	goto s
aQ:
	gB = m.G2
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = base.I64_extend_i32_u(gB+32)<<32 | base.I64_extend_i32_u(W+4)
	dA = m.G1
	Fn217(m, dA+1099, W+8, dA+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+1)))
	dy = gz & 63
	cr = aS & 31
	if !(4294967263 < uint32(aS)) {
		bu = cr<<6 | dy
		goto s
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+2)))
	dz = dy<<6 | gA&63
	if 4294967280 <= uint32(aS) {
		goto aS
	}
	bu = dz | cr<<12
	goto s
aT:
	Fn194(m, 1, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	gZ = m.G0
	aa = gZ - 16
	m.G0 = aa
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(g0)+80))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = x
	if x == 0 {
		goto t
	}
	if uint32(x) < uint32(aV) {
		goto aV
	}
	if x == aV {
		goto t
	}
aW:
	g6 = m.G1
	Fn258(m, cz, aV, x, aV, g6+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	dO = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dO
	gd = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dO
	if w != 0 {
		goto aX
	}
	cy = 1
aa:
	jV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = jX
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = cy
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10
	goto e
aY:
	Fn3195(m, l1)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(d)+80))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dN != g {
		goto aU
	}
	w = dN
	goto Z
aG:
	gU = m.G1
	gV = m.G0
	by = gV - 16
	m.G0 = by
	gW = m.G2
	*(*int64)(unsafe.Add(a, uint32(by))) = base.I64_extend_i32_u(gW+69)<<32 | base.I64_extend_i32_u(by+15)
	gX = m.G1
	Fn217(m, gX+3861, by, gU+536044)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	dF = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	dG = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dG == Z {
		bx = dF
		goto f
	}
	dH = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	cu = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	gN = Fn3196(m, l1)
	a = m.M
	if gN != 10 {
		goto a0
	}
	if cu == -1 {
		goto a1
	}
	dI = 1
	dJ = dI
	dK = cu + dI
a2:
	cv = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(cv) {
		goto a3
	}
	cw = 1
ab:
	*(*int32)(unsafe.Add(a, uint32(Y)+88)) = dJ
	*(*int32)(unsafe.Add(a, uint32(Y)+84)) = dK
	v = cw + dG
	*(*int32)(unsafe.Add(a, uint32(Y)+80)) = v
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v == 0 {
		goto u
	}
	if uint32(v) < uint32(Z) {
		goto a4
	}
	if v == Z {
		goto u
	}
a5:
	gS = m.G1
	Fn258(m, cx, Z, v, Z, gS+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if u == aT {
		goto a6
	}
	bv = cs + u
	aU = int32(*(*int8)(unsafe.Add(a, uint32(bv))))
	if aU <= -1 {
		goto a7
	}
	bw = aU & 255
v:
	m.G0 = X + 16
	goto aZ
aH:
	gH = int32(*(*int8)(unsafe.Add(a, uint32(cs+u))))
	if gH < -64 {
		goto aI
	}
	goto p
a8:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+3)))
	bw = dD<<6 | gL&63 | ct<<18&1835008
	goto v
a6:
	gK = m.G2
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = base.I64_extend_i32_u(gK+32)<<32 | base.I64_extend_i32_u(X+4)
	dE = m.G1
	Fn217(m, dE+1099, X+8, dE+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+1)))
	dC = gI & 63
	ct = aU & 31
	if !(4294967263 < uint32(aU)) {
		bw = ct<<6 | dC
		goto v
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+2)))
	dD = dC<<6 | gJ&63
	if 4294967280 <= uint32(aU) {
		goto a8
	}
	bw = dD | ct<<12
	goto v
a9:
	if bx != 0 {
		goto aY
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = gT
	goto Z
f:
	goto a9
a1:
	gP = m.G1
	Fn247(m, gP+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	if dH != -1 {
		dJ = dH + 1
		dK = cu
		goto a2
	}
	gO = m.G1
	Fn247(m, gO+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	if !(2048 <= uint32(cv)) {
		cw = 2
		goto ab
	}
	if uint32(cv) < 65536 {
		goto ba
	}
	dL = 4
bb:
	cw = dL
	goto ab
ba:
	dL = 3
	goto bb
u:
	if v == Z {
		bx = dF
		goto f
	}
	dM = 1
	gR = int32(*(*int8)(unsafe.Add(a, uint32(cx+v))))
	if -1 < gR {
		bx = dM
		goto f
	}
	bx = dM
	goto f
a4:
	gQ = int32(*(*int8)(unsafe.Add(a, uint32(cx+v))))
	if gQ < -64 {
		goto a5
	}
	goto u
aX:
	gY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = m.Env.Malloc(m, w)
	a = m.M
	if bz == 0 {
		goto aT
	}
	if w == 0 {
		cy = bz
		goto aa
	}
	base.MemoryCopy(m, bz, gY, w)
	cy = bz
	goto aa
bc:
	j = d + 80
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	if ab != 123 {
		goto aC
	}
	g7 = m.G0
	ac = g7 - 16
	m.G0 = ac
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(g8)+80))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = y
	if y == 0 {
		goto w
	}
	if uint32(y) < uint32(aX) {
		goto bd
	}
	if y == aX {
		goto w
	}
be:
	he = m.G1
	Fn258(m, cC, aX, y, aX, he+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if x == aV {
		goto bf
	}
	bA = cz + x
	aW = int32(*(*int8)(unsafe.Add(a, uint32(bA))))
	if aW <= -1 {
		goto bg
	}
	ab = aW & 255
x:
	m.G0 = aa + 16
	goto bc
aV:
	g1 = int32(*(*int8)(unsafe.Add(a, uint32(cz+x))))
	if g1 < -64 {
		goto aW
	}
	goto t
bh:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+3)))
	ab = dQ<<6 | g5&63 | cA<<18&1835008
	goto x
bf:
	g4 = m.G2
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = base.I64_extend_i32_u(g4+32)<<32 | base.I64_extend_i32_u(aa+4)
	dR = m.G1
	Fn217(m, dR+1099, aa+8, dR+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+1)))
	dP = g2 & 63
	cA = aW & 31
	if !(4294967263 < uint32(aW)) {
		ab = cA<<6 | dP
		goto x
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+2)))
	dQ = dP<<6 | g3&63
	if 4294967280 <= uint32(aW) {
		goto bh
	}
	ab = dQ | cA<<12
	goto x
y:
	aZ = bC + cB
	if uint32(aZ) < uint32(bC) {
		goto bi
	}
	dW = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if dW == -1 {
		goto bj
	}
	hf = *(*int32)(unsafe.Add(a, uint32(d)+84))
	dX = 1
	hg = m.G0
	ae = hg - 16
	m.G0 = ae
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(hh)+80))
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = z
	if z == 0 {
		goto z
	}
	if uint32(z) < uint32(a0) {
		goto bk
	}
	if z == a0 {
		goto z
	}
bl:
	hn = m.G1
	Fn258(m, cE, a0, z, a0, hn+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	if 2048 <= uint32(ad) {
		goto bn
	}
	bC = 2
	goto y
bo:
	if 128 <= uint32(ad) {
		goto bm
	}
	bC = 1
	goto y
w:
	if y == aX {
		goto bp
	}
	bB = cC + y
	aY = int32(*(*int8)(unsafe.Add(a, uint32(bB))))
	if aY <= -1 {
		goto bq
	}
	ad = aY & 255
A:
	m.G0 = ac + 16
	goto bo
bd:
	g9 = int32(*(*int8)(unsafe.Add(a, uint32(cC+y))))
	if g9 < -64 {
		goto be
	}
	goto w
br:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+3)))
	ad = dT<<6 | hd&63 | cD<<18&1835008
	goto A
bp:
	hc = m.G2
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = base.I64_extend_i32_u(hc+32)<<32 | base.I64_extend_i32_u(ac+4)
	dU = m.G1
	Fn217(m, dU+1099, ac+8, dU+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+1)))
	dS = ha & 63
	cD = aY & 31
	if !(4294967263 < uint32(aY)) {
		ad = cD<<6 | dS
		goto A
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+2)))
	dT = dS<<6 | hb&63
	if 4294967280 <= uint32(aY) {
		goto br
	}
	ad = dT | cD<<12
	goto A
bn:
	if uint32(ad) < 65536 {
		goto bs
	}
	dV = 4
bt:
	bC = dV
	goto y
bs:
	dV = 3
	goto bt
bi:
	h1 = m.G1
	h2 = m.G1
	Fn296(m, h2+76355, 43, h1+535500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	hZ = m.G1
	h0 = m.G1
	Fn296(m, h0+76355, 43, hZ+535484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	ho = base.B2i32(a2 == 10)
	if a2 == 10 {
		goto bv
	}
	a3 = dW + dX
bw:
	bE = hf + ho
	bF = d + 68
bx:
	d1 = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(af)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d2 == ag {
		bG = d1
		goto g
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(af)+88))
	cG = *(*int32)(unsafe.Add(a, uint32(af)+84))
	hp = Fn3196(m, l1)
	a = m.M
	if hp != 10 {
		goto by
	}
	if cG == -1 {
		goto bz
	}
	d4 = 1
	d5 = d4
	d6 = cG + d4
bA:
	cH = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(cH) {
		goto bB
	}
	cI = 1
ac:
	*(*int32)(unsafe.Add(a, uint32(af)+88)) = d5
	*(*int32)(unsafe.Add(a, uint32(af)+84)) = d6
	A = cI + d2
	*(*int32)(unsafe.Add(a, uint32(af)+80)) = A
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if A == 0 {
		goto B
	}
	if uint32(A) < uint32(ag) {
		goto bC
	}
	if A == ag {
		goto B
	}
bD:
	hu = m.G1
	Fn258(m, cJ, ag, A, ag, hu+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if z == a0 {
		goto bE
	}
	bD = cE + z
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(bD))))
	if a1 <= -1 {
		goto bF
	}
	a2 = a1 & 255
C:
	m.G0 = ae + 16
	goto bu
bk:
	hi = int32(*(*int8)(unsafe.Add(a, uint32(cE+z))))
	if hi < -64 {
		goto bl
	}
	goto z
bG:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+3)))
	a2 = dZ<<6 | hm&63 | cF<<18&1835008
	goto C
bE:
	hl = m.G2
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = base.I64_extend_i32_u(hl+32)<<32 | base.I64_extend_i32_u(ae+4)
	d0 = m.G1
	Fn217(m, d0+1099, ae+8, d0+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+1)))
	dY = hj & 63
	cF = a1 & 31
	if !(4294967263 < uint32(a1)) {
		a2 = cF<<6 | dY
		goto C
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+2)))
	dZ = dY<<6 | hk&63
	if 4294967280 <= uint32(a1) {
		goto bG
	}
	a2 = dZ | cF<<12
	goto C
bv:
	a3 = dX
	goto bw
bH:
	if bG == 0 {
		goto m
	}
	Fn3195(m, l1)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(j)))
	if hv == g {
		goto m
	}
	hw = m.G0
	ah = hw - 16
	m.G0 = ah
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(hx)+80))
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = B
	if B == 0 {
		goto D
	}
	if uint32(B) < uint32(a4) {
		goto bI
	}
	if B == a4 {
		goto D
	}
bJ:
	hD = m.G1
	Fn258(m, cK, a4, B, a4, hD+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto bH
bz:
	hr = m.G1
	Fn247(m, hr+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	if d3 != -1 {
		d5 = d3 + 1
		d6 = cG
		goto bA
	}
	hq = m.G1
	Fn247(m, hq+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	if !(2048 <= uint32(cH)) {
		cI = 2
		goto ac
	}
	if uint32(cH) < 65536 {
		goto bK
	}
	d7 = 4
bL:
	cI = d7
	goto ac
bK:
	d7 = 3
	goto bL
B:
	if A == ag {
		bG = d1
		goto g
	}
	d8 = 1
	ht = int32(*(*int8)(unsafe.Add(a, uint32(cJ+A))))
	if -1 < ht {
		bG = d8
		goto g
	}
	bG = d8
	goto g
bC:
	hs = int32(*(*int8)(unsafe.Add(a, uint32(cJ+A))))
	if hs < -64 {
		goto bD
	}
	goto B
bM:
	if bI == 125 {
		goto m
	}
	hE = m.G0
	ai = hE - 16
	m.G0 = ai
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(hF)+80))
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = C
	if C == 0 {
		goto E
	}
	if uint32(C) < uint32(a6) {
		goto bN
	}
	if C == a6 {
		goto E
	}
bO:
	hL = m.G1
	Fn258(m, cM, a6, C, a6, hL+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if B == a4 {
		goto bP
	}
	bH = cK + B
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(bH))))
	if a5 <= -1 {
		goto bQ
	}
	bI = a5 & 255
F:
	m.G0 = ah + 16
	goto bM
bI:
	hy = int32(*(*int8)(unsafe.Add(a, uint32(cK+B))))
	if hy < -64 {
		goto bJ
	}
	goto D
bR:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+3)))
	bI = ea<<6 | hC&63 | cL<<18&1835008
	goto F
bP:
	hB = m.G2
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = base.I64_extend_i32_u(hB+32)<<32 | base.I64_extend_i32_u(ah+4)
	eb = m.G1
	Fn217(m, eb+1099, ah+8, eb+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+1)))
	d9 = hz & 63
	cL = a5 & 31
	if !(4294967263 < uint32(a5)) {
		bI = cL<<6 | d9
		goto F
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+2)))
	ea = d9<<6 | hA&63
	if 4294967280 <= uint32(a5) {
		goto bR
	}
	bI = ea | cL<<12
	goto F
G:
	hN = *(*int32)(unsafe.Add(a, uint32(d)+68))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if uint32(aj) <= uint32(hN-bK) {
		goto ad
	}
	eg = 1
	hO = m.G0
	N = hO - 16
	m.G0 = N
	cO = aj + bK
	if uint32(aj) <= uint32(cO) {
		goto bS
	}
	eh = 0
	Fn257(m, eh, eh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	if 2048 <= uint32(h) {
		goto bU
	}
	aj = 2
	goto G
bV:
	hM = base.B2i32(uint32(h) < 128)
	if hM == 0 {
		goto bT
	}
	aj = 1
	goto G
E:
	if C == a6 {
		goto bW
	}
	bJ = cM + C
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(bJ))))
	if a7 <= -1 {
		goto bX
	}
	h = a7 & 255
H:
	m.G0 = ai + 16
	goto bV
bN:
	hG = int32(*(*int8)(unsafe.Add(a, uint32(cM+C))))
	if hG < -64 {
		goto bO
	}
	goto E
bY:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+3)))
	h = ed<<6 | hK&63 | cN<<18&1835008
	goto H
bW:
	hJ = m.G2
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = base.I64_extend_i32_u(hJ+32)<<32 | base.I64_extend_i32_u(ai+4)
	ee = m.G1
	Fn217(m, ee+1099, ai+8, ee+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+1)))
	ec = hH & 63
	cN = a7 & 31
	if !(4294967263 < uint32(a7)) {
		h = cN<<6 | ec
		goto H
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+2)))
	ed = ec<<6 | hI&63
	if 4294967280 <= uint32(a7) {
		goto bY
	}
	h = ed | cN<<12
	goto H
bU:
	if uint32(h) < 65536 {
		goto bZ
	}
	ef = 4
b0:
	aj = ef
	goto G
bZ:
	ef = 3
	goto b0
ad:
	hU = *(*int32)(unsafe.Add(a, uint32(d)+72))
	k = hU + bK
	if uint32(h) < 128 {
		goto b1
	}
	cR = h&63 | -128
	el = int32(uint32(h) >> 6)
	if 2048 <= uint32(h) {
		goto b2
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(cR)
	hV = el | 192
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(hV)
I:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aj + bK
	goto bx
bS:
	ei = *(*int32)(unsafe.Add(a, uint32(bF)))
	hP = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	ej = 8
	ek = ei << 1
	if uint32(cO) < uint32(ek) {
		goto b3
	}
	cP = cO
b4:
	if uint32(cP) < uint32(ej) {
		goto b5
	}
	cQ = cP
b6:
	Fn3691(m, N+4, ei, hP, cQ, eg, eg)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if hQ != 1 {
		goto b7
	}
	hR = *(*int32)(unsafe.Add(a, uint32(N)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn257(m, hR, hS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	cP = ek
	goto b4
b5:
	cQ = ej
	goto b6
b7:
	hT = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(bF))) = cQ
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = hT
	m.G0 = N + 16
	goto ad
b1:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(h)
	goto I
b2:
	em = int32(uint32(h) >> 12)
	en = el&63 | -128
	if !(65535 < uint32(h)) {
		*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(cR)
		*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(en)
		hW = em | 224
		*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(hW)
		goto I
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(cR)
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(en)
	hX = em&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(hX)
	hY = int32(uint32(h)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(hY)
	goto I
b8:
	ii = *(*int32)(unsafe.Add(a, uint32(j)))
	ij = m.G0
	ao = ij - 16
	m.G0 = ao
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(ik)+80))
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = F
	if F == 0 {
		goto J
	}
	if uint32(F) < uint32(ba) {
		goto b9
	}
	if F == ba {
		goto J
	}
ca:
	iq = m.G1
	Fn258(m, cY, ba, F, ba, iq+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	if al == 92 {
		goto b8
	}
	eu = -2147483648
	ev = 0
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	ew = *(*int32)(unsafe.Add(a, uint32(am)+80))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ew == an {
		bM = ev
		goto h
	}
	ex = *(*int32)(unsafe.Add(a, uint32(am)+88))
	cU = *(*int32)(unsafe.Add(a, uint32(am)+84))
	ib = Fn3196(m, l1)
	a = m.M
	if ib != 10 {
		goto cc
	}
	if cU == -1 {
		goto cd
	}
	ey = 1
	ez = ey
	eA = cU + ey
ce:
	cV = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(cV) {
		goto cf
	}
	cW = 1
ae:
	*(*int32)(unsafe.Add(a, uint32(am)+88)) = ez
	*(*int32)(unsafe.Add(a, uint32(am)+84)) = eA
	E = cW + ew
	*(*int32)(unsafe.Add(a, uint32(am)+80)) = E
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E == 0 {
		goto K
	}
	if uint32(E) < uint32(an) {
		goto cg
	}
	if E == an {
		goto K
	}
ch:
	ih = m.G1
	Fn258(m, cX, an, E, an, ih+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if D == a8 {
		goto ci
	}
	bL = cS + D
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(bL))))
	if a9 <= -1 {
		goto cj
	}
	al = a9 & 255
L:
	m.G0 = ak + 16
	goto cb
aD:
	h5 = int32(*(*int8)(unsafe.Add(a, uint32(cS+D))))
	if h5 < -64 {
		goto aE
	}
	goto o
ck:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+3)))
	al = es<<6 | h9&63 | cT<<18&1835008
	goto L
ci:
	h8 = m.G2
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = base.I64_extend_i32_u(h8+32)<<32 | base.I64_extend_i32_u(ak+4)
	et = m.G1
	Fn217(m, et+1099, ak+8, et+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+1)))
	er = h6 & 63
	cT = a9 & 31
	if !(4294967263 < uint32(a9)) {
		al = cT<<6 | er
		goto L
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+2)))
	es = er<<6 | h7&63
	if 4294967280 <= uint32(a9) {
		goto ck
	}
	al = es | cT<<12
	goto L
cl:
	Fn3195(m, l1)
	a = m.M
	aG = l1
	aH = ab
	aI = cn
	aO = r
	aJ = cB
	aK = ep
	aL = eq
	aM = al
	aN = eu
	goto c
cm:
	if bM != 0 {
		goto cl
	}
	aG = l1
	aH = ab
	aI = cn
	aO = r
	aJ = cB
	aK = ep
	aL = eq
	aM = al
	aN = eu
	goto c
h:
	goto cm
cd:
	id = m.G1
	Fn247(m, id+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	if ex != -1 {
		ez = ex + 1
		eA = cU
		goto ce
	}
	ic = m.G1
	Fn247(m, ic+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	if !(2048 <= uint32(cV)) {
		cW = 2
		goto ae
	}
	if uint32(cV) < 65536 {
		goto cn
	}
	eB = 4
co:
	cW = eB
	goto ae
cn:
	eB = 3
	goto co
K:
	if E == an {
		bM = ev
		goto h
	}
	eC = 1
	ig = int32(*(*int8)(unsafe.Add(a, uint32(cX+E))))
	if -1 < ig {
		bM = eC
		goto h
	}
	bM = eC
	goto h
cg:
	ie = int32(*(*int8)(unsafe.Add(a, uint32(cX+E))))
	if ie < -64 {
		goto ch
	}
	goto K
M:
	eH = bO + ii
	if uint32(eH) < uint32(bO) {
		goto cp
	}
	eI = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if eI == -1 {
		goto cq
	}
	ir = *(*int32)(unsafe.Add(a, uint32(d)+84))
	is = m.G0
	aq = is - 16
	m.G0 = aq
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	it = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(it)+80))
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = G
	if G == 0 {
		goto N
	}
	if uint32(G) < uint32(bc) {
		goto cr
	}
	if G == bc {
		goto N
	}
cs:
	iz = m.G1
	Fn258(m, c0, bc, G, bc, iz+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	if 2048 <= uint32(ap) {
		goto cu
	}
	bO = 2
	goto M
cv:
	if 128 <= uint32(ap) {
		goto ct
	}
	bO = 1
	goto M
J:
	if F == ba {
		goto cw
	}
	bN = cY + F
	bb = int32(*(*int8)(unsafe.Add(a, uint32(bN))))
	if bb <= -1 {
		goto cx
	}
	ap = bb & 255
O:
	m.G0 = ao + 16
	goto cv
b9:
	il = int32(*(*int8)(unsafe.Add(a, uint32(cY+F))))
	if il < -64 {
		goto ca
	}
	goto J
cy:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+3)))
	ap = eE<<6 | ip&63 | cZ<<18&1835008
	goto O
cw:
	io = m.G2
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = base.I64_extend_i32_u(io+32)<<32 | base.I64_extend_i32_u(ao+4)
	eF = m.G1
	Fn217(m, eF+1099, ao+8, eF+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+1)))
	eD = im & 63
	cZ = bb & 31
	if !(4294967263 < uint32(bb)) {
		ap = cZ<<6 | eD
		goto O
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+2)))
	eE = eD<<6 | in&63
	if 4294967280 <= uint32(bb) {
		goto cy
	}
	ap = eE | cZ<<12
	goto O
cu:
	if uint32(ap) < 65536 {
		goto cz
	}
	eG = 4
cA:
	bO = eG
	goto M
cz:
	eG = 3
	goto cA
cB:
	Fn194(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	iG = m.G1
	iH = m.G1
	Fn296(m, iH+76355, 43, iG+535484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	iE = m.G1
	iF = m.G1
	Fn296(m, iF+76355, 43, iE+535500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	iA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iA
	jY = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jY
	if g == 0 {
		c2 = 1
		goto af
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = m.Env.Malloc(m, g)
	a = m.M
	if bQ == 0 {
		goto cB
	}
	if g == 0 {
		c2 = bQ
		goto af
	}
	base.MemoryCopy(m, bQ, iB, g)
	c2 = bQ
af:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = iC
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = jZ
	eM = 1
	iD = base.B2i32(be == 10)
	if be == 10 {
		goto cD
	}
	eN = eI + eM
cE:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = eN
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ir + iD
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = eH
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 31
	goto e
N:
	if G == bc {
		goto cF
	}
	bP = c0 + G
	bd = int32(*(*int8)(unsafe.Add(a, uint32(bP))))
	if bd <= -1 {
		goto cG
	}
	be = bd & 255
P:
	m.G0 = aq + 16
	goto cC
cr:
	iu = int32(*(*int8)(unsafe.Add(a, uint32(c0+G))))
	if iu < -64 {
		goto cs
	}
	goto N
cH:
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+3)))
	be = eK<<6 | iy&63 | c1<<18&1835008
	goto P
cF:
	ix = m.G2
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = base.I64_extend_i32_u(ix+32)<<32 | base.I64_extend_i32_u(aq+4)
	eL = m.G1
	Fn217(m, eL+1099, aq+8, eL+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+1)))
	eJ = iv & 63
	c1 = bd & 31
	if !(4294967263 < uint32(bd)) {
		be = c1<<6 | eJ
		goto P
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+2)))
	eK = eJ<<6 | iw&63
	if 4294967280 <= uint32(bd) {
		goto cH
	}
	be = eK | c1<<12
	goto P
cD:
	eN = eM
	goto cE
ag:
	aG = ga
	aH = du
	aI = gb
	aO = gl
	aJ = aZ
	aK = a3
	aL = bE
	aM = gc
	aN = du
	goto c
a:
	if f != 0 {
		goto cI
	}
	aF = 2
	dr = 1
cJ:
	if uint32(aF) < uint32(c) {
		goto cK
	}
	if aF != c {
		goto ah
	}
	ds = dr
	cl = c
ai:
	U = c - cl
	if U != 0 {
		goto cL
	}
	gk = 1
cM:
	ga = U
	gb = 2
	gl = gk | base.I64_extend_i32_u(U)<<32
	gc = ds
	du = f
	goto ag
b:
	aB = 0
cN:
	R = e + aB
	bm = c - aB
	if 7 < uint32(bm) {
		goto cO
	}
	if c == aB {
		goto i
	}
	b9 = 0
cP:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(R+b9))))
	if jy == 58 {
		dl = b9
		goto Q
	}
	fE = b9 + 1
	if bm != fE {
		b9 = fE
		goto cP
	}
i:
	aD = 0
cQ:
	T = e + aD
	bo = c - aD
	if 7 < uint32(bo) {
		goto cR
	}
	if c == aD {
		goto j
	}
	cf = 0
cS:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(T+cf))))
	if jE == 61 {
		dp = cf
		goto R
	}
	fS = cf + 1
	if bo != fS {
		cf = fS
		goto cS
	}
j:
	f6 = 0
	f7 = -2147483647
	if c != 0 {
		goto cT
	}
	f8 = 0
	aG = f8
	aH = 1
	aI = f6
	aO = q
	aJ = aZ
	aK = a3
	aL = bE
	aM = f8
	aN = f7
	goto c
cU:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fy = fx + b2
	if uint32(b4) <= uint32(fy) {
		q = r
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(i) < uint32(Q) {
		goto cV
	}
	fz = i
cW:
	dj = -1
	fA = Q + dj
	jp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gh = *(*int64)(unsafe.Add(a, uint32(b)+24))
	fB = fy
	K = fx
cX:
	j4 = int64(*(*uint8)(unsafe.Add(a, uint32(bk+fB))))
	if int64(uint64(gh)>>(uint(j4)%64))&1 == 0 {
		goto cY
	}
	aA = Q
cZ:
	if fz == aA {
		goto c0
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(b3+aA))))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(bk+K+aA))))
	if jq != jr {
		goto c1
	}
	aA = aA + 1
	goto cZ
c2:
	ft = 16
	fu = m.G1
	fv = 0
	jn = m.G0
	az = jn - ft
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = fu + 211964
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = b + ft
	jo = m.G1
	fw = jo + 534508
	Fn784(m, fv, az+8, fw, az+12, fw, fv, az, fu+536028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	if eY&1 != 0 {
		f = l
		goto a
	}
	q = r
	goto b
c4:
	Fn194(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fh = -1
	b2 = i + fh
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fi == fh {
		goto cU
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fk = fj + b2
	if uint32(b4) <= uint32(fk) {
		q = r
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	fm = fk
	b6 = fi
	ax = fj
c6:
	j3 = int64(*(*uint8)(unsafe.Add(a, uint32(bk+fm))))
	if base.I32_wrap_i64(int64(uint64(gf)>>(uint(j3)%64)))&1 != 0 {
		goto c7
	}
	fq = ax + i
c8:
	fr = 0
	di = fq
c9:
	fs = di + b2
	if uint32(fs) < uint32(b4) {
		fm = fs
		b6 = fr
		ax = di
		goto c6
	}
	q = gf
	goto b
da:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(e3) <= uint32(bU) {
		q = r
		goto b
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	O = i7 + bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	av = e3 - bU
	if 7 < uint32(av) {
		goto db
	}
	bW = 0
dc:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(O+bW))))
	if i8 == bV&255 {
		fg = bW
		goto aj
	}
	e4 = bW + 1
	if av != e4 {
		bW = e4
		goto dc
	}
	q = r
	goto b
dd:
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	if i0 != 0 {
		q = r
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if n == 0 {
		goto S
	}
	if uint32(n) < uint32(l) {
		goto de
	}
	if n == l {
		goto S
	}
	cm = n
	goto d
az:
	eX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eX
	ge = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eX
	if g != 0 {
		goto df
	}
	c9 = 1
ak:
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = j2
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c9
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10
	goto e
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh
	if bh != 125 {
		goto c2
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	eR = *(*int32)(unsafe.Add(a, uint32(as)+80))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if eR == at {
		goto k
	}
	eS = *(*int32)(unsafe.Add(a, uint32(as)+88))
	c5 = *(*int32)(unsafe.Add(a, uint32(as)+84))
	iR = Fn3196(m, l1)
	a = m.M
	if iR != 10 {
		goto dh
	}
	if c5 == -1 {
		goto di
	}
	eT = 1
	eU = eT
	eV = c5 + eT
dj:
	c6 = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(c6) {
		goto dk
	}
	c7 = 1
al:
	*(*int32)(unsafe.Add(a, uint32(as)+88)) = eU
	*(*int32)(unsafe.Add(a, uint32(as)+84)) = eV
	I = c7 + eR
	*(*int32)(unsafe.Add(a, uint32(as)+80)) = I
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if I == 0 {
		goto T
	}
	if uint32(I) < uint32(at) {
		goto dl
	}
	if I == at {
		goto T
	}
dm:
	iW = m.G1
	Fn258(m, c8, at, I, at, iW+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if H == bf {
		goto dn
	}
	bR = c3 + H
	bg = int32(*(*int8)(unsafe.Add(a, uint32(bR))))
	if bg <= -1 {
		goto do
	}
	bh = bg & 255
U:
	m.G0 = ar + 16
	goto dg
aA:
	iL = int32(*(*int8)(unsafe.Add(a, uint32(c3+H))))
	if iL < -64 {
		goto aB
	}
	goto n
dp:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+3)))
	bh = eP<<6 | iP&63 | c4<<18&1835008
	goto U
dn:
	iO = m.G2
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = base.I64_extend_i32_u(iO+32)<<32 | base.I64_extend_i32_u(ar+4)
	eQ = m.G1
	Fn217(m, eQ+1099, ar+8, eQ+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
do:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+1)))
	eO = iM & 63
	c4 = bg & 31
	if !(4294967263 < uint32(bg)) {
		bh = c4<<6 | eO
		goto U
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+2)))
	eP = eO<<6 | iN&63
	if 4294967280 <= uint32(bg) {
		goto dp
	}
	bh = eP | c4<<12
	goto U
dq:
	iX = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+72))
	c = *(*int32)(unsafe.Add(a, uint32(d)+76))
	Fn253(m, b+16, e, c, iX+212080, 2)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch iY {
	default:
		goto dd
	case 1:
		goto da
	case 2:
		goto c5
	}
k:
	goto dq
di:
	iT = m.G1
	Fn247(m, iT+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	if eS != -1 {
		eU = eS + 1
		eV = c5
		goto dj
	}
	iS = m.G1
	Fn247(m, iS+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	if !(2048 <= uint32(c6)) {
		c7 = 2
		goto al
	}
	if uint32(c6) < 65536 {
		goto dr
	}
	eW = 4
ds:
	c7 = eW
	goto al
dr:
	eW = 3
	goto ds
T:
	if I == at {
		goto k
	}
	iV = int32(*(*int8)(unsafe.Add(a, uint32(c8+I))))
	if -1 < iV {
		goto k
	}
	goto k
dl:
	iU = int32(*(*int8)(unsafe.Add(a, uint32(c8+I))))
	if iU < -64 {
		goto dm
	}
	goto T
df:
	iZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bS = m.Env.Malloc(m, g)
	a = m.M
	if bS == 0 {
		goto c4
	}
	if g == 0 {
		c9 = bS
		goto ak
	}
	base.MemoryCopy(m, bS, iZ, g)
	c9 = bS
	goto ak
S:
	if n == l {
		goto c3
	}
	bT = bi + n
	bj = int32(*(*int8)(unsafe.Add(a, uint32(bT))))
	if -1 < bj {
		goto dt
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+1)))
	eZ = i2 & 63
	da = bj & 31
	if 4294967264 <= uint32(bj) {
		goto du
	}
	au = da<<6 | eZ
V:
	e1 = 1
	if eY&e1 == 0 {
		goto dv
	}
	f = n
	goto a
de:
	i1 = int32(*(*int8)(unsafe.Add(a, uint32(bi+n))))
	if i1 < -64 {
		cm = n
		goto d
	}
	goto S
dt:
	au = bj & 255
	goto V
du:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+2)))
	e0 = eZ<<6 | i3&63
	if !(4294967280 <= uint32(bj)) {
		au = e0 | da<<12
		goto V
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+3)))
	au = e0<<6 | i4&63 | da<<18&1835008
	goto V
dv:
	if uint32(au) < 128 {
		db = e1
		goto am
	}
	if uint32(au) < 2048 {
		db = 2
		goto am
	}
	if uint32(au) < 65536 {
		goto dw
	}
	e2 = 4
dx:
	db = e2
am:
	o = db + n
	if o == 0 {
		goto an
	}
	if uint32(o) < uint32(l) {
		goto dy
	}
	if o != l {
		cm = o
		goto d
	}
an:
	if o == l {
		f = l
		goto a
	}
	i6 = int32(*(*int8)(unsafe.Add(a, uint32(bi+o))))
	if i6 <= -1 {
		goto dz
	}
	f = o
	goto a
dw:
	e2 = 3
	goto dx
dy:
	i5 = int32(*(*int8)(unsafe.Add(a, uint32(bi+o))))
	if i5 < -64 {
		cm = o
		goto d
	}
	goto an
dz:
	f = o
	goto a
aj:
	f = fg + bU
	goto a
db:
	e5 = b + 8
	e6 = (O + 3) & -4
	if e6 == O {
		goto dA
	}
	bX = e6 - O
	bY = 0
dB:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(O+bY))))
	if i9 == bV&255 {
		dg = bY
		dh = 1
		goto W
	}
	dc = bY + 1
	if bX != dc {
		bY = dc
		goto dB
	}
	e7 = av + -8
	if uint32(e7) < uint32(bX) {
		aw = bX
		de = dc
		goto ao
	}
	e8 = bX
	e9 = e7
dC:
	bZ = bV & 255 * 16843009
	b0 = e8
dD:
	fa = 16843008
	fb = O + b0
	ja = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = ja ^ bZ
	jb = *(*int32)(unsafe.Add(a, uint32(fb+4)))
	fd = jb ^ bZ
	fe = -2139062144
	if (fa-fc|fc)&(fa-fd|fd)&fe != fe {
		aw = b0
		de = bZ
		goto ao
	}
	dd = b0 + 8
	if uint32(dd) <= uint32(e9) {
		b0 = dd
		goto dD
	}
	aw = dd
	de = bZ
ao:
	if av == aw {
		ff = de
		goto ap
	}
	b1 = 0
dE:
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(O+aw+b1))))
	if jc == bV&255 {
		goto dF
	}
	df = b1 + 1
	if av-aw == df {
		ff = df
		goto ap
	}
	b1 = df
	goto dE
dG:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if jd&1 == 0 {
		q = r
		goto b
	}
	je = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fg = je
	goto aj
W:
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(e5))) = dh
	goto dG
dA:
	e8 = 0
	e9 = av + -8
	goto dC
ap:
	dg = ff
	dh = 0
	goto W
dF:
	dg = b1 + aw
	dh = 1
	goto W
c7:
	if uint32(b6) < uint32(b5) {
		goto dH
	}
	b7 = b6
dI:
	if uint32(i) < uint32(b7) {
		goto dJ
	}
	fn = i
dK:
	fo = bk + ax
	ay = b7
dL:
	if fn != ay {
		goto dM
	}
	P = b5 + -1
dN:
	if uint32(P+1) <= uint32(b6) {
		f = ax
		goto a
	}
	if uint32(i) <= uint32(P) {
		goto dO
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(b3+P))))
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(fo+P))))
	if jf == jg {
		P = P + -1
		goto dN
	}
	fr = i - fl
	di = ax + fl
	goto c9
dH:
	b7 = b5
	goto dI
dJ:
	fn = b7
	goto dK
dO:
	jj = m.G1
	jk = m.G0
	fp = 32
	J = jk - fp
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = P
	jl = m.G2
	gg = base.I64_extend_i32_u(jl+fp) << 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = gg | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = gg | base.I64_extend_i32_u(J+12)
	jm = m.G1
	Fn217(m, jm+1375, J+16, jj+534460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	fq = ax + (1 - b5) + ay
	goto c8
dM:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(b3+ay))))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(fo+ay))))
	if jh == ji {
		ay = ay + 1
		goto dL
	}
	goto dP
cV:
	fz = Q
	goto cW
dQ:
	q = gh
	goto b
X:
	fD = b8 + b2
	if uint32(fD) < uint32(b4) {
		fB = fD
		K = b8
		goto cX
	}
	goto dQ
cY:
	b8 = K + i
	goto X
dR:
	if Q == 0 {
		f = K
		goto a
	}
	ju = m.G1
	jv = m.G0
	fC = 32
	L = jv - fC
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = fA
	jw = m.G2
	gi = base.I64_extend_i32_u(jw+fC) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = gi | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = gi | base.I64_extend_i32_u(L+12)
	jx = m.G1
	Fn217(m, jx+1375, L+16, ju+534460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	b8 = K + (1 - Q) + aA
	goto X
c0:
	if uint32(i) <= uint32(fA) {
		goto dR
	}
	bl = Q
dS:
	if bl == 0 {
		f = K
		goto a
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(b3+dj+bl))))
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(bk+dj+K+bl))))
	if js == jt {
		bl = bl + -1
		goto dS
	}
	b8 = K + jp
	goto X
Q:
	p = dl + aB
	if uint32(c) <= uint32(p) {
		goto aq
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(e+p))))
	if jB != 58 {
		goto aq
	}
	if p == 0 {
		dm = 1
		goto ar
	}
	ce = Fn252(m, p, 1)
	a = m.M
	if ce == 0 {
		goto dT
	}
	if p == 0 {
		dm = ce
		goto ar
	}
	base.MemoryCopy(m, ce, e, p)
	dm = ce
ar:
	bn = p + 1
	if uint32(c) <= uint32(bn) {
		goto dU
	}
	jC = int32(*(*int8)(unsafe.Add(a, uint32(e+bn))))
	if jC < -64 {
		goto dV
	}
dU:
	S = c - bn
	if S != 0 {
		goto dW
	}
	gj = 1
dX:
	ga = S
	gb = 1
	gl = gj | base.I64_extend_i32_u(S)<<32
	gc = dm
	du = p
	goto ag
cO:
	fF = (R + 3) & -4
	if fF == R {
		goto dY
	}
	ca = fF - R
	cb = 0
dZ:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(R+cb))))
	if jz == 58 {
		dl = cb
		goto Q
	}
	fG = cb + 1
	if ca != fG {
		cb = fG
		goto dZ
	}
	fH = bm + -8
	if uint32(fH) < uint32(ca) {
		aC = ca
		goto as
	}
	fI = ca
	fJ = fH
d0:
	cc = fI
d1:
	fK = 16843008
	fL = R + cc
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = 976894522
	fO = *(*int32)(unsafe.Add(a, uint32(fL+4)))
	fP = -2139062144
	if (fK-(fM^fN)|fM)&(fK-(fO^fN)|fO)&fP != fP {
		aC = cc
		goto as
	}
	dk = cc + 8
	if uint32(dk) <= uint32(fJ) {
		cc = dk
		goto d1
	}
	aC = dk
as:
	if bm == aC {
		goto i
	}
	cd = 0
d2:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(R+aC+cd))))
	if jA == 58 {
		goto d3
	}
	fQ = cd + 1
	if c-aC-aB != fQ {
		cd = fQ
		goto d2
	}
	goto i
dY:
	fI = 0
	fJ = bm + -8
	goto d0
d3:
	dl = cd + aC
	goto Q
aq:
	fR = p + 1
	if uint32(fR) <= uint32(c) {
		aB = fR
		goto cN
	}
	goto i
d4:
	Fn194(m, 1, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	Fn194(m, 1, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	jD = m.G1
	Fn2785(m, e, c, bn, c, jD+535980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	dn = Fn252(m, S, 1)
	a = m.M
	if dn == 0 {
		goto d4
	}
	if S == 0 {
		goto d5
	}
	base.MemoryCopy(m, dn, e+bn, S)
d5:
	gj = base.I64_extend_i32_u(dn)
	goto dX
R:
	bp = dp + aD
	if uint32(c) <= uint32(bp) {
		goto at
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(e+bp))))
	if jH != 61 {
		goto at
	}
	Fn3776(m, b+16, e, bp)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bq = bp + 1
	if uint32(c) <= uint32(bq) {
		goto d6
	}
	jL = int32(*(*int8)(unsafe.Add(a, uint32(e+bq))))
	if jL < -64 {
		goto d7
	}
d6:
	Fn3776(m, b+16, e+bq, c-bq)
	a = m.M
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	jM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aG = jM
	aH = jI
	aI = 0
	aO = j5
	aJ = aZ
	aK = a3
	aL = bE
	aM = jJ
	aN = jK
	goto c
cR:
	fT = (T + 3) & -4
	if fT == T {
		goto d8
	}
	cg = fT - T
	ch = 0
d9:
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(T+ch))))
	if jF == 61 {
		dp = ch
		goto R
	}
	fU = ch + 1
	if cg != fU {
		ch = fU
		goto d9
	}
	fV = bo + -8
	if uint32(fV) < uint32(cg) {
		aE = cg
		goto au
	}
	fW = cg
	fX = fV
ea:
	ci = fW
eb:
	fY = 16843008
	fZ = T + ci
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = 1027423549
	f2 = *(*int32)(unsafe.Add(a, uint32(fZ+4)))
	f3 = -2139062144
	if (fY-(f0^f1)|f0)&(fY-(f2^f1)|f2)&f3 != f3 {
		aE = ci
		goto au
	}
	do = ci + 8
	if uint32(do) <= uint32(fX) {
		ci = do
		goto eb
	}
	aE = do
au:
	if bo == aE {
		goto j
	}
	cj = 0
ec:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(T+aE+cj))))
	if jG == 61 {
		goto ed
	}
	f4 = cj + 1
	if c-aE-aD != f4 {
		cj = f4
		goto ec
	}
	goto j
d8:
	fW = 0
	fX = bo + -8
	goto ea
ed:
	dp = cj + aE
	goto R
at:
	f5 = bp + 1
	if uint32(f5) <= uint32(c) {
		aD = f5
		goto cQ
	}
	goto j
d7:
	jN = m.G1
	Fn2785(m, e, c, bq, c, jN+535964)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	dq = m.Env.Malloc(m, c)
	a = m.M
	if dq == 0 {
		goto ee
	}
	if c == 0 {
		goto ef
	}
	base.MemoryCopy(m, dq, e, c)
ef:
	aG = c
	aH = dq
	aI = f6
	aO = q
	aJ = aZ
	aK = a3
	aL = bE
	aM = c
	aN = f7
	goto c
ee:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	if uint32(f) < uint32(c) {
		goto eg
	}
	if f != c {
		goto av
	}
eh:
	ck = Fn252(m, f, 1)
	a = m.M
	if ck == 0 {
		goto ei
	}
	if f == 0 {
		goto ej
	}
	base.MemoryCopy(m, ck, e, f)
ej:
	f9 = f + 2
	if f9 != 0 {
		aF = f9
		dr = ck
		goto cJ
	}
	ds = ck
	cl = 0
	goto ai
av:
	jP = m.G1
	Fn2785(m, e, c, 0, f, jP+535996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	jO = int32(*(*int8)(unsafe.Add(a, uint32(e+f))))
	if -65 < jO {
		goto eh
	}
	goto av
ei:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	jR = m.G1
	Fn2785(m, e, c, aF, c, jR+536012)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	jQ = int32(*(*int8)(unsafe.Add(a, uint32(e+aF))))
	if jQ <= -65 {
		goto ah
	}
	ds = dr
	cl = aF
	goto ai
cL:
	dt = Fn252(m, U, 1)
	a = m.M
	if dt == 0 {
		goto ay
	}
	if U == 0 {
		goto ek
	}
	base.MemoryCopy(m, dt, e+cl, U)
ek:
	gk = base.I64_extend_i32_u(dt)
	goto cM
}
