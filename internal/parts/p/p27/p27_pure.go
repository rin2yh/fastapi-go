//go:build !arm64 && !amd64

package p27

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p26"
	"unsafe"
)

func Fn654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dy, b, d, f, ba, Y, Z, bb, bc, bd, e, dz, p, aa, dA, ab int32
	var dB, c, dC, dD, dE, dF, dG, dH, dI, dJ, be, aB, bf, bg, bh, aC int32
	var bi, aD, dK, i, dL, bj, E, N, O, P, Q, F, ac, aE, G, bk int32
	var H, R, bl, bm, t, u, v, w, aF, bn, bo, g, bp, dM, bq, br int32
	var bs, S, dN, dO, bt, dP, bu, dQ, bv, dR, dS, dT, dU, dV, bw, dW int32
	var aG, ad, dX, x, aH, bx, by, dY, bz, bA, aI, aJ, dZ, d0, d1, d2 int32
	var d3, aK, d4, d5, d6, bB, bC, d7, d8, bD, ae, af, bE, bF, bG, bH int32
	var bI, bJ, ag, ah, bK, bL, bM, bN, bO, bP, bQ, bR, d9, ea, bS, eb int32
	var ec, bT, q, ed, ee, bU, I, ef, eg, j, eh, ai, aL, aM, bV, T int32
	var h, bW, ei, bX, bY, ej, ek, bZ, el, b0, em, b1, en, eo, ep, eq int32
	var er, b2, es, aN, aj, et, y, aO, b3, b4, eu, b5, b6, aP, aQ, ev int32
	var ew, ex, ey, ez, aR, eA, eB, eC, b7, b8, eD, eE, b9, ak, al, ca int32
	var cb, cc, cd, ce, cf, am, an, cg, ch, ci, cj, ck, cl, cm, cn, J int32
	var co, cp, cq, cr, ao, r, K, eF, eG, aS, eH, ap, eI, z, aT, cs int32
	var eJ, ct, aU, eK, eL, eM, eN, eO, U, eP, s, k, cu, A, V, eQ int32
	var aV, eR, aq, eS, B, aW, cv, eT, cw, aX, eU, eV, eW, eX, eY, W int32
	var eZ, e0, e1, cx, cy, e2, cz, e3, cA, e4, cB, e5, e6, e7, e8, e9 int32
	var cC, fa, l, fb, fc, aY, ar, fd, C, aZ, cD, cE, fe, cF, cG, a0 int32
	var a1, ff, fg, fh, fi, fj, a2, fk, fl, fm, cH, cI, fn, as, at, cJ int32
	var cK, cL, cM, cN, cO, fo, n, fp, a3, X, a4, cP, o, cQ, fq, fr int32
	var fs, cR, ft, cS, fu, cT, fv, fw, fx, fy, fz, cU, fA, a5, au, fB int32
	var D, a6, cV, cW, fC, cX, cY, a7, a8, fD, fE, fF, fG, fH, a9, fI int32
	var fJ, fK, cZ, c0, fL, c1, c2, av, aw, c3, c4, c5, c6, c7, c8, c9 int32
	var da, L, db, dc, dd, de, df, fM, dg, ax, ay, dh, di, dj, dk, dl int32
	var dm, az, dn, do, dp, dq, dr, ds, dt int32
	var aA, du, dv, fN, fO, fP, fQ, fR, dw, dx, fS, fT, fU, fV, fW, fX int64
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd int64
	var ge, gf, gg, gh, gi, gj int64
	dy = m.G0
	b = dy - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
U:
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if Z == 0 {
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741824 <= bb {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb + 1
q:
	if Y == 0 {
		goto r
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bc {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bc + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dz != bd {
		goto V
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(p) <= uint32(e) {
		goto W
	}
	aa = 0
	dA = m.G1
	ab = dA + 492992
	dB = m.G0
	c = dB - 32
	m.G0 = c
	if uint32(e) < uint32(aa) {
		goto X
	}
	if uint32(e) < uint32(p) {
		goto Y
	}
	dC = m.G2
	aA = base.I64_extend_i32_u(dC+32) << 32
	if uint32(aa) <= uint32(p) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aA | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aA | base.I64_extend_i32_u(c+8)
	dD = m.G1
	Fn217(m, dD+1206, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 96
	return
a:
	Fn411(m, b+4)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ds {
		goto b
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dt
	if dt != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
s:
	if I != 0 {
		goto aa
	}
	s = 0
h:
	if uint32(f) <= uint32(s) {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+s<<2+16)))
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cu {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cu + 1
ab:
	A = m.Env.Malloc(m, int32(39))
	a = m.M
	if A == 0 {
		goto ac
	}
	V = m.G1
	f6 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(A)+31)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(A))) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 167503724544
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -4294967257
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if eQ == 0 {
		goto ad
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	eR = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if aV != eR {
		goto t
	}
	aq = l3 + 144
	eS = m.G0
	B = eS - 16
	m.G0 = B
	aW = 4
	cv = *(*int32)(unsafe.Add(a, uint32(aq)))
	eT = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cw = cv << 1
	if uint32(aW) < uint32(cw) {
		goto ae
	}
	aX = aW
af:
	Fn259(m, B+aW, cv, eT, aX, 4, 36)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if eU != 1 {
		goto ag
	}
	eV = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn257(m, eV, eW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bU = m.G1
	Fn217(m, bU+211340, 81, bU+494272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	eb = m.G1
	ec = m.G0
	bT = 32
	q = ec - bT
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	ed = m.G2
	dx = base.I64_extend_i32_u(ed+bT) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = dx | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = dx | base.I64_extend_i32_u(q+12)
	ee = m.G1
	Fn217(m, ee+1375, q+16, eb+492976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if f == e {
		I = f
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	d9 = m.G2
	dw = base.I64_extend_i32_u(d9+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dw | base.I64_extend_i32_u(b)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dw | base.I64_extend_i32_u(b+36)
	ea = m.G1
	Fn214(m, b+60, ea+718, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	bS = b + 56
	Fn548(m, l0+8, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn422(m, bS)
	a = m.M
	goto a
W:
	if uint32(e) <= uint32(p) {
		goto ai
	}
	be = 0
	aB = f + 1
	bf = aB - e
	if uint32(aB) < uint32(bf) {
		goto ak
	}
	bg = bf
al:
	if uint32(e) < uint32(aB) {
		goto am
	}
	bh = 0
an:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bi = 2
	aD = aC + p<<(uint(bi)%32)
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	i = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	bj = 1
	E = be
	N = aD + 4
	O = bj
	P = aC
	Q = bh
	F = dK
g:
	ac = E
	aE = d + 16 + E<<2
	G = N
	bk = O
	H = P
	R = Q
ao:
	if bk == 2 {
		bm = H
		goto u
	}
	bl = 1
	if H == 0 {
		goto v
	}
	if H == aD {
		goto v
	}
	t = G
	u = bl
	v = H + 4
	w = R
	aF = H
w:
	if f != ac {
		goto ap
	}
aq:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	Fn411(m, b+4)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
V:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if dJ == 1 {
		goto aj
	}
	I = e
	goto s
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aA | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aA | base.I64_extend_i32_u(c+8)
	dI = m.G1
	Fn217(m, dI+1881, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	dG = m.G2
	dv = base.I64_extend_i32_u(dG+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dv | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dv | base.I64_extend_i32_u(c+8)
	dH = m.G1
	Fn217(m, dH+1881, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	dE = m.G2
	du = base.I64_extend_i32_u(dE+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = du | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = du | base.I64_extend_i32_u(c+8)
	dF = m.G1
	Fn217(m, dF+1824, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bg = be
	goto al
am:
	bh = bg
	goto an
x:
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	E = S
	N = t
	O = u
	P = v
	Q = w
	F = bR
	goto g
ar:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bt
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = bu
	if ah == 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bK {
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bL
	if bL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	bM = 2
	if ag == 0 {
		E = S
		N = t
		O = u
		P = v
		Q = w
		F = bM
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bN {
		E = S
		N = t
		O = u
		P = v
		Q = w
		F = bM
		goto g
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bO
	bP = 2
	if bO != 0 {
		E = S
		N = t
		O = u
		P = v
		Q = w
		F = bP
		goto g
	}
	bQ = ag
	bR = bP
	goto x
ap:
	g = *(*int32)(unsafe.Add(a, uint32(aE)))
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bp + 1
as:
	Fn520(m, b+56, b+4, ac)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dM != 1 {
		goto at
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fQ
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
au:
	t = G
	u = bl
	v = 0
	w = R + -1
	aF = aD
	goto w
u:
	if G == aC+e<<(uint(bi)%32) {
		goto aq
	}
	t = G + 4
	u = 2
	v = bm
	w = R
	aF = G
	goto w
v:
	if R != 0 {
		goto au
	}
	bm = 0
	goto u
at:
	bs = 1
	S = ac + bs
	dN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dN != bs {
		goto av
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = dP
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = dO
	dQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	bv = dQ + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if dR != 1 {
		bw = bv
		goto aw
	}
	dS = m.G1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+uint32(_consts[5]))))
	if dT == 3 {
		goto ax
	}
	Fn406(m)
	a = m.M
ax:
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[6])))
	bw = dV + 8
aw:
	if dL&bj != 0 {
		goto ah
	}
	if F&255 == 1 {
		goto y
	}
	dW = *(*int32)(unsafe.Add(a, uint32(i)))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dW != aG {
		aK = aG
		goto z
	}
	ad = 1
	dX = m.G0
	x = dX - 16
	m.G0 = x
	aH = ad + aG
	if uint32(ad) <= uint32(aH) {
		goto ay
	}
	bx = 0
	Fn257(m, bx, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	goto ar
av:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto aA
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ == 0 {
		bQ = g
		bR = F
		goto x
	}
aA:
	ac = S
	aE = aE + 4
	G = t
	bk = u
	H = v
	R = w
	goto ao
y:
	d6 = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(d6)
	Fn618(m, b+40, bw, b+56, i, l3)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto A
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d7 == -1 {
		goto az
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d8
	fR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fR
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bD
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bt
	af = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = bu
	if af == bD {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bE {
		goto k
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bF
	if bF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	if ae == 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bG {
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bH
	if bH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aK + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d5 = 44
	*(*uint8)(unsafe.Add(a, uint32(d4+aK))) = uint8(d5)
	goto y
aB:
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = d3
	goto z
ay:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	dY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bz = 8
	bA = by << 1
	if uint32(aH) < uint32(bA) {
		goto aC
	}
	aI = aH
aD:
	if uint32(aI) < uint32(bz) {
		goto aE
	}
	aJ = aI
aF:
	Fn259(m, x+4, by, dY, aJ, ad, ad)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if dZ != 1 {
		goto aG
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn257(m, d0, d1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	aI = bA
	goto aD
aE:
	aJ = bz
	goto aF
aG:
	d2 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d2
	m.G0 = x + 16
	goto aB
c:
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dq {
		goto B
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dr
	if dr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	Fn411(m, b+4)
	a = m.M
	goto b
C:
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	goto c
D:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gj
	dn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dn {
		goto c
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = do
	if do != 0 {
		goto c
	}
	dp = az
	goto C
i:
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dl {
		goto E
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dm
	if dm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	Fn411(m, b+4)
	a = m.M
	goto b
ac:
	Fn194(m, 1, 39)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fM
	gf = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gf
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = dg
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = df
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = de
	if ay == dg {
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dh {
		goto l
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = di
	if di != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
l:
	if ax == 0 {
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dj {
		goto c
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dk
	if dk != 0 {
		goto c
	}
	dp = ax
	goto C
aH:
	dd = m.G1
	Fn217(m, dd+211340, 81, dd+494272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	dc = m.G1
	Fn217(m, dc+211340, 81, dc+494272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn194(m, 1, 41)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	j = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	ai = 0
	aL = d + 16
	aM = ef
	bV = I << 2
	T = eg
aK:
	if f != ai {
		goto aL
	}
	ao = f
aM:
	if uint32(I) <= uint32(f) {
		s = ao
		goto h
	}
	r = m.Env.Malloc(m, int32(41))
	a = m.M
	if r == 0 {
		goto aJ
	}
	K = m.G1
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(r)+40)) = uint8(eF)
	fX = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(r))) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 176093659136
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -4294967255
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if eG != 0 {
		goto aN
	}
	Fn422(m, b+56)
	a = m.M
	s = ao
	goto h
aO:
	cr = m.G1
	Fn217(m, cr+211340, 81, cr+494272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	h = *(*int32)(unsafe.Add(a, uint32(aL)))
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bW + 1
aP:
	Fn520(m, b+56, b+4, ai)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ei == 0 {
		goto aQ
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fV
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	if bY != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
aQ:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ej != 1 {
		goto aR
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	el = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = el
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = ek
	em = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	b1 = em + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b1
	en = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if en != 1 {
		b2 = b1
		goto aS
	}
	eo = m.G1
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+uint32(_consts[5]))))
	if ep == 3 {
		goto aT
	}
	Fn406(m)
	a = m.M
aT:
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[6])))
	b2 = er + 8
aS:
	if eh&1 != 0 {
		goto aU
	}
	if T&255 == 1 {
		goto G
	}
	es = *(*int32)(unsafe.Add(a, uint32(j)))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if es != aN {
		aR = aN
		goto H
	}
	aj = 1
	et = m.G0
	y = et - 16
	m.G0 = y
	aO = aj + aN
	if uint32(aj) <= uint32(aO) {
		goto aV
	}
	b3 = 0
	Fn257(m, b3, b3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	goto aO
d:
	co = 4
	cp = ai + 1
	cq = bV + -4
	if cq != 0 {
		ai = cp
		aL = aL + co
		aM = aM + co
		bV = cq
		T = J
		goto aK
	}
	ao = cp
	goto aM
I:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	J = cn
	goto d
aW:
	am = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bZ
	an = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = b0
	if an == 0 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cg {
		goto m
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ch
	if ch != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
m:
	ci = 2
	if am == 0 {
		J = ci
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cj {
		J = ci
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ck
	cl = 2
	if ck != 0 {
		J = cl
		goto d
	}
	cm = am
	cn = cl
	goto I
aR:
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		J = T
		goto d
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	if cf == 0 {
		cm = h
		cn = T
		goto I
	}
	J = T
	goto d
G:
	eC = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(eC)
	Fn618(m, b+40, b2, b+56, j, l3)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b7 {
		goto J
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	if b8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if eD == -1 {
		goto aW
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eE
	fW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fW
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = b9
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bZ
	al = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = b0
	if al == b9 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ca {
		goto n
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cb
	if cb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	if ak == 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cc {
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cd
	if cd != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aR + 1
	eA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eB = 44
	*(*uint8)(unsafe.Add(a, uint32(eA+aR))) = uint8(eB)
	goto G
aX:
	ez = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aR = ez
	goto H
aV:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	eu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b5 = 8
	b6 = b4 << 1
	if uint32(aO) < uint32(b6) {
		goto aY
	}
	aP = aO
aZ:
	if uint32(aP) < uint32(b5) {
		goto a0
	}
	aQ = aP
a1:
	Fn259(m, y+4, b4, eu, aQ, aj, aj)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ev != 1 {
		goto a2
	}
	ew = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn257(m, ew, ex)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	aP = b6
	goto aZ
a0:
	aQ = b5
	goto a1
a2:
	ey = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ey
	m.G0 = y + 16
	goto aX
aN:
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	eH = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if aS != eH {
		goto K
	}
	ap = l3 + 144
	eI = m.G0
	z = eI - 16
	m.G0 = z
	aT = 4
	cs = *(*int32)(unsafe.Add(a, uint32(ap)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ct = cs << 1
	if uint32(aT) < uint32(ct) {
		goto a3
	}
	aU = aT
a4:
	Fn259(m, z+aT, cs, eJ, aU, 4, 36)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if eK != 1 {
		goto a5
	}
	eL = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn257(m, eL, eM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = aS + 1
	eO = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	U = eO + aS*36
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(U))) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = f5
	eP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = eP
	s = ao
	goto h
a3:
	aU = ct
	goto a4
a5:
	eN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aU
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = eN
	m.G0 = z + 16
	goto K
L:
	Fn520(m, b+56, b+4, I)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if e0 != 0 {
		az = k
		goto D
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if e1&1 != 0 {
		goto a6
	}
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto f
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy == 0 {
		cN = k
		goto M
	}
f:
	if f-s == 1 {
		goto i
	}
	cO = 1
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	n = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	a3 = s<<2 + d + 20
	X = fo
	a4 = I + cO
	cP = s ^ -1 + f
a7:
	o = *(*int32)(unsafe.Add(a, uint32(a3)))
	cQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cQ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cQ + 1
a8:
	Fn520(m, b+56, b+4, a4)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fq == 1 {
		az = o
		goto D
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fr != 1 {
		goto a9
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cR = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = ft
	cS = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	fu = m.G1
	cT = fu + 39392
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if fv != 1 {
		cU = cT
		goto ba
	}
	fw = m.G1
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(fw)+uint32(_consts[5]))))
	if fx == 3 {
		goto bb
	}
	Fn406(m)
	a = m.M
bb:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[6])))
	cU = fz + 8
ba:
	if fp&cO != 0 {
		goto aH
	}
	if X&255 == 1 {
		goto N
	}
	fA = *(*int32)(unsafe.Add(a, uint32(n)))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fA != a5 {
		a9 = a5
		goto O
	}
	au = 1
	fB = m.G0
	D = fB - 16
	m.G0 = D
	a6 = au + a5
	if uint32(au) <= uint32(a6) {
		goto bc
	}
	cV = 0
	Fn257(m, cV, cV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn422(m, b+56)
	a = m.M
	goto L
t:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = aV + 1
	eY = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	W = eY + aV*36
	gb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(W))) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = ge
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = eZ
	goto L
ae:
	aX = cw
	goto af
ag:
	eX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aX
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = eX
	m.G0 = B + 16
	goto t
M:
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	goto f
a6:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cz = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = e3
	cA = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	e4 = m.G1
	cB = e4 + 39392
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if e5 != 1 {
		cC = cB
		goto bd
	}
	e6 = m.G1
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+uint32(_consts[5]))))
	if e7 == 3 {
		goto be
	}
	Fn406(m)
	a = m.M
be:
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[6])))
	cC = e9 + 8
bd:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if fa == 1 {
		goto aI
	}
	l = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if fb == 1 {
		goto P
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l)))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fc != aY {
		a2 = aY
		goto Q
	}
	ar = 1
	fd = m.G0
	C = fd - 16
	m.G0 = C
	aZ = ar + aY
	if uint32(ar) <= uint32(aZ) {
		goto bf
	}
	cD = 0
	Fn257(m, cD, cD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	fm = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(fm)
	Fn618(m, b+40, cC, b+56, l, l3)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cH {
		goto R
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cI
	if cI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if fn != -1 {
		de = cA
		df = cz
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = cz
	at = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = cA
	if at == 0 {
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cJ {
		goto o
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cK
	if cK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
o:
	if as == 0 {
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cL {
		goto f
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cM
	if cM != 0 {
		goto f
	}
	cN = as
	goto M
Q:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a2 + 1
	fk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fl = 44
	*(*uint8)(unsafe.Add(a, uint32(fk+a2))) = uint8(fl)
	goto P
bg:
	fj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a2 = fj
	goto Q
bf:
	cE = *(*int32)(unsafe.Add(a, uint32(l)))
	fe = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cF = 8
	cG = cE << 1
	if uint32(aZ) < uint32(cG) {
		goto bh
	}
	a0 = aZ
bi:
	if uint32(a0) < uint32(cF) {
		goto bj
	}
	a1 = a0
bk:
	Fn259(m, C+4, cE, fe, a1, ar, ar)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ff != 1 {
		goto bl
	}
	fg = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn257(m, fg, fh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	a0 = cG
	goto bi
bj:
	a1 = cF
	goto bk
bl:
	fi = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = fi
	m.G0 = C + 16
	goto bg
e:
	db = cP + -1
	if db != 0 {
		a3 = a3 + 4
		X = L
		a4 = a4 + 1
		cP = db
		goto a7
	}
	goto i
S:
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
	L = da
	goto e
bm:
	av = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = cR
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = cS
	if aw == 0 {
		goto p
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c3 {
		goto p
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c4
	if c4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	c5 = 2
	if av == 0 {
		L = c5
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c6 {
		L = c5
		goto e
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c7
	c8 = 2
	if c7 != 0 {
		L = c8
		goto e
	}
	c9 = av
	da = c8
	goto S
a9:
	c1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c1 {
		L = X
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c2
	if c2 == 0 {
		c9 = o
		da = X
		goto S
	}
	L = X
	goto e
N:
	fK = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(fK)
	Fn618(m, b+40, cU, b+56, n, l3)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cZ {
		goto T
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c0
	if c0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if fL == -1 {
		goto bm
	}
	de = cS
	df = cR
	goto F
O:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a9 + 1
	fI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fJ = 44
	*(*uint8)(unsafe.Add(a, uint32(fI+a9))) = uint8(fJ)
	goto N
bn:
	fH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a9 = fH
	goto O
bc:
	cW = *(*int32)(unsafe.Add(a, uint32(n)))
	fC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cX = 8
	cY = cW << 1
	if uint32(a6) < uint32(cY) {
		goto bo
	}
	a7 = a6
bp:
	if uint32(a7) < uint32(cX) {
		goto bq
	}
	a8 = a7
br:
	Fn259(m, D+4, cW, fC, a8, au, au)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if fD != 1 {
		goto bs
	}
	fE = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn257(m, fE, fF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	a7 = cY
	goto bp
bq:
	a8 = cX
	goto br
bs:
	fG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = fG
	m.G0 = D + 16
	goto bn
}
func Fn684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dy, b, d, f, ba, Y, Z, bb, bc, bd, e, dz, p, aa, dA, ab int32
	var dB, c, dC, dD, dE, dF, dG, dH, dI, dJ, be, aB, bf, bg, bh, aC int32
	var bi, aD, dK, i, dL, bj, E, N, O, P, Q, F, ac, aE, G, bk int32
	var H, R, bl, bm, t, u, v, w, aF, bn, bo, g, bp, dM, bq, br int32
	var bs, S, dN, dO, bt, dP, bu, dQ, bv, dR, dS, dT, dU, dV, bw, dW int32
	var aG, ad, dX, x, aH, bx, by, dY, bz, bA, aI, aJ, dZ, d0, d1, d2 int32
	var d3, aK, d4, d5, d6, bB, bC, d7, d8, bD, ae, af, bE, bF, bG, bH int32
	var bI, bJ, ag, ah, bK, bL, bM, bN, bO, bP, bQ, bR, d9, ea, bS, eb int32
	var ec, bT, q, ed, ee, bU, I, ef, eg, j, eh, ai, aL, aM, bV, T int32
	var h, bW, ei, bX, bY, ej, ek, bZ, el, b0, em, b1, en, eo, ep, eq int32
	var er, b2, es, aN, aj, et, y, aO, b3, b4, eu, b5, b6, aP, aQ, ev int32
	var ew, ex, ey, ez, aR, eA, eB, eC, b7, b8, eD, eE, b9, ak, al, ca int32
	var cb, cc, cd, ce, cf, am, an, cg, ch, ci, cj, ck, cl, cm, cn, J int32
	var co, cp, cq, cr, ao, r, K, eF, eG, aS, eH, ap, eI, z, aT, cs int32
	var eJ, ct, aU, eK, eL, eM, eN, eO, U, eP, s, k, cu, A, V, eQ int32
	var aV, eR, aq, eS, B, aW, cv, eT, cw, aX, eU, eV, eW, eX, eY, W int32
	var eZ, e0, e1, cx, cy, e2, cz, e3, cA, e4, cB, e5, e6, e7, e8, e9 int32
	var cC, fa, l, fb, fc, aY, ar, fd, C, aZ, cD, cE, fe, cF, cG, a0 int32
	var a1, ff, fg, fh, fi, fj, a2, fk, fl, fm, cH, cI, fn, as, at, cJ int32
	var cK, cL, cM, cN, cO, fo, n, fp, a3, X, a4, cP, o, cQ, fq, fr int32
	var fs, cR, ft, cS, fu, cT, fv, fw, fx, fy, fz, cU, fA, a5, au, fB int32
	var D, a6, cV, cW, fC, cX, cY, a7, a8, fD, fE, fF, fG, fH, a9, fI int32
	var fJ, fK, cZ, c0, fL, c1, c2, av, aw, c3, c4, c5, c6, c7, c8, c9 int32
	var da, L, db, dc, dd, de, df, fM, dg, ax, ay, dh, di, dj, dk, dl int32
	var dm, az, dn, do, dp, dq, dr, ds, dt int32
	var aA, du, dv, fN, fO, fP, fQ, fR, dw, dx, fS, fT, fU, fV, fW, fX int64
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd int64
	var ge, gf, gg, gh, gi, gj int64
	dy = m.G0
	b = dy - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
U:
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if Z == 0 {
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741824 <= bb {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb + 1
q:
	if Y == 0 {
		goto r
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bc {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bc + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dz != bd {
		goto V
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(p) <= uint32(e) {
		goto W
	}
	aa = 0
	dA = m.G1
	ab = dA + 492992
	dB = m.G0
	c = dB - 32
	m.G0 = c
	if uint32(e) < uint32(aa) {
		goto X
	}
	if uint32(e) < uint32(p) {
		goto Y
	}
	dC = m.G2
	aA = base.I64_extend_i32_u(dC+32) << 32
	if uint32(aa) <= uint32(p) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aA | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aA | base.I64_extend_i32_u(c+8)
	dD = m.G1
	Fn217(m, dD+1206, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 96
	return
a:
	Fn411(m, b+4)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ds {
		goto b
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dt
	if dt != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
s:
	if I != 0 {
		goto aa
	}
	s = 0
h:
	if uint32(f) <= uint32(s) {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+s<<2+16)))
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cu {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cu + 1
ab:
	A = m.Env.Malloc(m, int32(39))
	a = m.M
	if A == 0 {
		goto ac
	}
	V = m.G1
	f6 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(A)+31)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(A))) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 167503724544
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -4294967257
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if eQ == 0 {
		goto ad
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	eR = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if aV != eR {
		goto t
	}
	aq = l3 + 144
	eS = m.G0
	B = eS - 16
	m.G0 = B
	aW = 4
	cv = *(*int32)(unsafe.Add(a, uint32(aq)))
	eT = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cw = cv << 1
	if uint32(aW) < uint32(cw) {
		goto ae
	}
	aX = aW
af:
	Fn259(m, B+aW, cv, eT, aX, 4, 36)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if eU != 1 {
		goto ag
	}
	eV = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn257(m, eV, eW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bU = m.G1
	Fn217(m, bU+211340, 81, bU+494272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	eb = m.G1
	ec = m.G0
	bT = 32
	q = ec - bT
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	ed = m.G2
	dx = base.I64_extend_i32_u(ed+bT) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = dx | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = dx | base.I64_extend_i32_u(q+12)
	ee = m.G1
	Fn217(m, ee+1375, q+16, eb+492976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if f == e {
		I = f
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	d9 = m.G2
	dw = base.I64_extend_i32_u(d9+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dw | base.I64_extend_i32_u(b)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dw | base.I64_extend_i32_u(b+36)
	ea = m.G1
	Fn214(m, b+60, ea+718, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	bS = b + 56
	Fn548(m, l0+8, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn422(m, bS)
	a = m.M
	goto a
W:
	if uint32(e) <= uint32(p) {
		goto ai
	}
	be = 0
	aB = f + 1
	bf = aB - e
	if uint32(aB) < uint32(bf) {
		goto ak
	}
	bg = bf
al:
	if uint32(e) < uint32(aB) {
		goto am
	}
	bh = 0
an:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bi = 2
	aD = aC + p<<(uint(bi)%32)
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	i = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	bj = 1
	E = be
	N = aD + 4
	O = bj
	P = aC
	Q = bh
	F = dK
g:
	ac = E
	aE = d + 16 + E<<2
	G = N
	bk = O
	H = P
	R = Q
ao:
	if bk == 2 {
		bm = H
		goto u
	}
	bl = 1
	if H == 0 {
		goto v
	}
	if H == aD {
		goto v
	}
	t = G
	u = bl
	v = H + 4
	w = R
	aF = H
w:
	if f != ac {
		goto ap
	}
aq:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	Fn411(m, b+4)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
V:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if dJ == 1 {
		goto aj
	}
	I = e
	goto s
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aA | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aA | base.I64_extend_i32_u(c+8)
	dI = m.G1
	Fn217(m, dI+1881, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	dG = m.G2
	dv = base.I64_extend_i32_u(dG+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dv | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dv | base.I64_extend_i32_u(c+8)
	dH = m.G1
	Fn217(m, dH+1881, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	dE = m.G2
	du = base.I64_extend_i32_u(dE+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = du | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = du | base.I64_extend_i32_u(c+8)
	dF = m.G1
	Fn217(m, dF+1824, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bg = be
	goto al
am:
	bh = bg
	goto an
x:
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	E = S
	N = t
	O = u
	P = v
	Q = w
	F = bR
	goto g
ar:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bt
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = bu
	if ah == 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bK {
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bL
	if bL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	bM = 2
	if ag == 0 {
		E = S
		N = t
		O = u
		P = v
		Q = w
		F = bM
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bN {
		E = S
		N = t
		O = u
		P = v
		Q = w
		F = bM
		goto g
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bO
	bP = 2
	if bO != 0 {
		E = S
		N = t
		O = u
		P = v
		Q = w
		F = bP
		goto g
	}
	bQ = ag
	bR = bP
	goto x
ap:
	g = *(*int32)(unsafe.Add(a, uint32(aE)))
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bp + 1
as:
	Fn520(m, b+56, b+4, ac)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dM != 1 {
		goto at
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fQ
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
au:
	t = G
	u = bl
	v = 0
	w = R + -1
	aF = aD
	goto w
u:
	if G == aC+e<<(uint(bi)%32) {
		goto aq
	}
	t = G + 4
	u = 2
	v = bm
	w = R
	aF = G
	goto w
v:
	if R != 0 {
		goto au
	}
	bm = 0
	goto u
at:
	bs = 1
	S = ac + bs
	dN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dN != bs {
		goto av
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = dP
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = dO
	dQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	bv = dQ + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if dR != 1 {
		bw = bv
		goto aw
	}
	dS = m.G1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+uint32(_consts[5]))))
	if dT == 3 {
		goto ax
	}
	Fn406(m)
	a = m.M
ax:
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[6])))
	bw = dV + 8
aw:
	if dL&bj != 0 {
		goto ah
	}
	if F&255 == 1 {
		goto y
	}
	dW = *(*int32)(unsafe.Add(a, uint32(i)))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dW != aG {
		aK = aG
		goto z
	}
	ad = 1
	dX = m.G0
	x = dX - 16
	m.G0 = x
	aH = ad + aG
	if uint32(ad) <= uint32(aH) {
		goto ay
	}
	bx = 0
	Fn257(m, bx, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	goto ar
av:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto aA
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ == 0 {
		bQ = g
		bR = F
		goto x
	}
aA:
	ac = S
	aE = aE + 4
	G = t
	bk = u
	H = v
	R = w
	goto ao
y:
	d6 = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(d6)
	Fn620(m, b+40, bw, b+56, i, l3)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto A
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d7 == -1 {
		goto az
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d8
	fR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fR
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bD
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bt
	af = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = bu
	if af == bD {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bE {
		goto k
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bF
	if bF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	if ae == 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bG {
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bH
	if bH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aK + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d5 = 44
	*(*uint8)(unsafe.Add(a, uint32(d4+aK))) = uint8(d5)
	goto y
aB:
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = d3
	goto z
ay:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	dY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bz = 8
	bA = by << 1
	if uint32(aH) < uint32(bA) {
		goto aC
	}
	aI = aH
aD:
	if uint32(aI) < uint32(bz) {
		goto aE
	}
	aJ = aI
aF:
	Fn259(m, x+4, by, dY, aJ, ad, ad)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if dZ != 1 {
		goto aG
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn257(m, d0, d1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	aI = bA
	goto aD
aE:
	aJ = bz
	goto aF
aG:
	d2 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d2
	m.G0 = x + 16
	goto aB
c:
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dq {
		goto B
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dr
	if dr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	Fn411(m, b+4)
	a = m.M
	goto b
C:
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	goto c
D:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gj
	dn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dn {
		goto c
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = do
	if do != 0 {
		goto c
	}
	dp = az
	goto C
i:
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dl {
		goto E
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dm
	if dm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	Fn411(m, b+4)
	a = m.M
	goto b
ac:
	Fn194(m, 1, 39)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fM
	gf = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gf
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = dg
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = df
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = de
	if ay == dg {
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dh {
		goto l
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = di
	if di != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
l:
	if ax == 0 {
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dj {
		goto c
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dk
	if dk != 0 {
		goto c
	}
	dp = ax
	goto C
aH:
	dd = m.G1
	Fn217(m, dd+211340, 81, dd+494272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	dc = m.G1
	Fn217(m, dc+211340, 81, dc+494272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn194(m, 1, 41)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	j = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	ai = 0
	aL = d + 16
	aM = ef
	bV = I << 2
	T = eg
aK:
	if f != ai {
		goto aL
	}
	ao = f
aM:
	if uint32(I) <= uint32(f) {
		s = ao
		goto h
	}
	r = m.Env.Malloc(m, int32(41))
	a = m.M
	if r == 0 {
		goto aJ
	}
	K = m.G1
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(r)+40)) = uint8(eF)
	fX = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(r))) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 176093659136
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -4294967255
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if eG != 0 {
		goto aN
	}
	Fn422(m, b+56)
	a = m.M
	s = ao
	goto h
aO:
	cr = m.G1
	Fn217(m, cr+211340, 81, cr+494272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	h = *(*int32)(unsafe.Add(a, uint32(aL)))
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bW + 1
aP:
	Fn520(m, b+56, b+4, ai)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ei == 0 {
		goto aQ
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fV
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	if bY != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
aQ:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ej != 1 {
		goto aR
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	el = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = el
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = ek
	em = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	b1 = em + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b1
	en = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if en != 1 {
		b2 = b1
		goto aS
	}
	eo = m.G1
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+uint32(_consts[5]))))
	if ep == 3 {
		goto aT
	}
	Fn406(m)
	a = m.M
aT:
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[6])))
	b2 = er + 8
aS:
	if eh&1 != 0 {
		goto aU
	}
	if T&255 == 1 {
		goto G
	}
	es = *(*int32)(unsafe.Add(a, uint32(j)))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if es != aN {
		aR = aN
		goto H
	}
	aj = 1
	et = m.G0
	y = et - 16
	m.G0 = y
	aO = aj + aN
	if uint32(aj) <= uint32(aO) {
		goto aV
	}
	b3 = 0
	Fn257(m, b3, b3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	goto aO
d:
	co = 4
	cp = ai + 1
	cq = bV + -4
	if cq != 0 {
		ai = cp
		aL = aL + co
		aM = aM + co
		bV = cq
		T = J
		goto aK
	}
	ao = cp
	goto aM
I:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	J = cn
	goto d
aW:
	am = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bZ
	an = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = b0
	if an == 0 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cg {
		goto m
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ch
	if ch != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
m:
	ci = 2
	if am == 0 {
		J = ci
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cj {
		J = ci
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ck
	cl = 2
	if ck != 0 {
		J = cl
		goto d
	}
	cm = am
	cn = cl
	goto I
aR:
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		J = T
		goto d
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	if cf == 0 {
		cm = h
		cn = T
		goto I
	}
	J = T
	goto d
G:
	eC = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(eC)
	Fn620(m, b+40, b2, b+56, j, l3)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b7 {
		goto J
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	if b8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if eD == -1 {
		goto aW
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eE
	fW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fW
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = b9
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bZ
	al = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = b0
	if al == b9 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ca {
		goto n
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cb
	if cb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	if ak == 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cc {
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cd
	if cd != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aR + 1
	eA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eB = 44
	*(*uint8)(unsafe.Add(a, uint32(eA+aR))) = uint8(eB)
	goto G
aX:
	ez = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aR = ez
	goto H
aV:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	eu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b5 = 8
	b6 = b4 << 1
	if uint32(aO) < uint32(b6) {
		goto aY
	}
	aP = aO
aZ:
	if uint32(aP) < uint32(b5) {
		goto a0
	}
	aQ = aP
a1:
	Fn259(m, y+4, b4, eu, aQ, aj, aj)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ev != 1 {
		goto a2
	}
	ew = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn257(m, ew, ex)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	aP = b6
	goto aZ
a0:
	aQ = b5
	goto a1
a2:
	ey = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ey
	m.G0 = y + 16
	goto aX
aN:
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	eH = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if aS != eH {
		goto K
	}
	ap = l3 + 144
	eI = m.G0
	z = eI - 16
	m.G0 = z
	aT = 4
	cs = *(*int32)(unsafe.Add(a, uint32(ap)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ct = cs << 1
	if uint32(aT) < uint32(ct) {
		goto a3
	}
	aU = aT
a4:
	Fn259(m, z+aT, cs, eJ, aU, 4, 36)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if eK != 1 {
		goto a5
	}
	eL = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn257(m, eL, eM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = aS + 1
	eO = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	U = eO + aS*36
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(U))) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = f5
	eP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = eP
	s = ao
	goto h
a3:
	aU = ct
	goto a4
a5:
	eN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aU
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = eN
	m.G0 = z + 16
	goto K
L:
	Fn520(m, b+56, b+4, I)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if e0 != 0 {
		az = k
		goto D
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if e1&1 != 0 {
		goto a6
	}
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto f
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy == 0 {
		cN = k
		goto M
	}
f:
	if f-s == 1 {
		goto i
	}
	cO = 1
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	n = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	a3 = s<<2 + d + 20
	X = fo
	a4 = I + cO
	cP = s ^ -1 + f
a7:
	o = *(*int32)(unsafe.Add(a, uint32(a3)))
	cQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cQ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cQ + 1
a8:
	Fn520(m, b+56, b+4, a4)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fq == 1 {
		az = o
		goto D
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fr != 1 {
		goto a9
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cR = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = ft
	cS = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	fu = m.G1
	cT = fu + 39392
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if fv != 1 {
		cU = cT
		goto ba
	}
	fw = m.G1
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(fw)+uint32(_consts[5]))))
	if fx == 3 {
		goto bb
	}
	Fn406(m)
	a = m.M
bb:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[6])))
	cU = fz + 8
ba:
	if fp&cO != 0 {
		goto aH
	}
	if X&255 == 1 {
		goto N
	}
	fA = *(*int32)(unsafe.Add(a, uint32(n)))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fA != a5 {
		a9 = a5
		goto O
	}
	au = 1
	fB = m.G0
	D = fB - 16
	m.G0 = D
	a6 = au + a5
	if uint32(au) <= uint32(a6) {
		goto bc
	}
	cV = 0
	Fn257(m, cV, cV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn422(m, b+56)
	a = m.M
	goto L
t:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = aV + 1
	eY = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	W = eY + aV*36
	gb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(W))) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = ge
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = eZ
	goto L
ae:
	aX = cw
	goto af
ag:
	eX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aX
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = eX
	m.G0 = B + 16
	goto t
M:
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	goto f
a6:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cz = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = e3
	cA = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	e4 = m.G1
	cB = e4 + 39392
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if e5 != 1 {
		cC = cB
		goto bd
	}
	e6 = m.G1
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+uint32(_consts[5]))))
	if e7 == 3 {
		goto be
	}
	Fn406(m)
	a = m.M
be:
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[6])))
	cC = e9 + 8
bd:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if fa == 1 {
		goto aI
	}
	l = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if fb == 1 {
		goto P
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l)))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fc != aY {
		a2 = aY
		goto Q
	}
	ar = 1
	fd = m.G0
	C = fd - 16
	m.G0 = C
	aZ = ar + aY
	if uint32(ar) <= uint32(aZ) {
		goto bf
	}
	cD = 0
	Fn257(m, cD, cD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	fm = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(fm)
	Fn620(m, b+40, cC, b+56, l, l3)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cH {
		goto R
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cI
	if cI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if fn != -1 {
		de = cA
		df = cz
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = cz
	at = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = cA
	if at == 0 {
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cJ {
		goto o
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cK
	if cK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
o:
	if as == 0 {
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cL {
		goto f
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cM
	if cM != 0 {
		goto f
	}
	cN = as
	goto M
Q:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a2 + 1
	fk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fl = 44
	*(*uint8)(unsafe.Add(a, uint32(fk+a2))) = uint8(fl)
	goto P
bg:
	fj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a2 = fj
	goto Q
bf:
	cE = *(*int32)(unsafe.Add(a, uint32(l)))
	fe = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cF = 8
	cG = cE << 1
	if uint32(aZ) < uint32(cG) {
		goto bh
	}
	a0 = aZ
bi:
	if uint32(a0) < uint32(cF) {
		goto bj
	}
	a1 = a0
bk:
	Fn259(m, C+4, cE, fe, a1, ar, ar)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ff != 1 {
		goto bl
	}
	fg = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn257(m, fg, fh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	a0 = cG
	goto bi
bj:
	a1 = cF
	goto bk
bl:
	fi = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = fi
	m.G0 = C + 16
	goto bg
e:
	db = cP + -1
	if db != 0 {
		a3 = a3 + 4
		X = L
		a4 = a4 + 1
		cP = db
		goto a7
	}
	goto i
S:
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
	L = da
	goto e
bm:
	av = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = cR
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = cS
	if aw == 0 {
		goto p
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c3 {
		goto p
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c4
	if c4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	c5 = 2
	if av == 0 {
		L = c5
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c6 {
		L = c5
		goto e
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c7
	c8 = 2
	if c7 != 0 {
		L = c8
		goto e
	}
	c9 = av
	da = c8
	goto S
a9:
	c1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c1 {
		L = X
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c2
	if c2 == 0 {
		c9 = o
		da = X
		goto S
	}
	L = X
	goto e
N:
	fK = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(fK)
	Fn620(m, b+40, cU, b+56, n, l3)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cZ {
		goto T
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c0
	if c0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if fL == -1 {
		goto bm
	}
	de = cS
	df = cR
	goto F
O:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a9 + 1
	fI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fJ = 44
	*(*uint8)(unsafe.Add(a, uint32(fI+a9))) = uint8(fJ)
	goto N
bn:
	fH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a9 = fH
	goto O
bc:
	cW = *(*int32)(unsafe.Add(a, uint32(n)))
	fC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cX = 8
	cY = cW << 1
	if uint32(a6) < uint32(cY) {
		goto bo
	}
	a7 = a6
bp:
	if uint32(a7) < uint32(cX) {
		goto bq
	}
	a8 = a7
br:
	Fn259(m, D+4, cW, fC, a8, au, au)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if fD != 1 {
		goto bs
	}
	fE = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn257(m, fE, fF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	a7 = cY
	goto bp
bq:
	a8 = cX
	goto br
bs:
	fG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = fG
	m.G0 = D + 16
	goto bn
}
func Fn850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, x, aW, aX, aY, aZ, y, z, a0, a1, a2, L, g, a3, a4 int32
	var d, a5, a6, f, c, a7, a8, a9, ba, bb, bc, bd, N, O, P, Q int32
	var be, R, S, T, U, j, k, bf, bg, V, bh, bi, A, bj, bk, bl int32
	var W, bm, bn, bo, B, bp, bq, br, X, bs, bt, C, l, bu, bv, bw int32
	var Y, bx, e, by, D, bz, bA, bB, Z, bC, q, bD, aa, bE, n, E int32
	var ab, bF, bG, bH, ac, ad, ae, af, ag, bI, t, F, bJ, ah, ai, u int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, G, bK, av, aw int32
	var ax, ay, bL, h, H, bM, bN, bO, az, bP, i, r, bQ, bR, bS, bT int32
	var bU, I, bV, bW, bX, aA, bY, bZ, s, J, aB, b0, b1, aC, b2, aD int32
	var b3, aE, aF, aG, aH, K, aI, aJ, b4, aK, v, b5, o, b6, b7, aL int32
	var b8, aM, aN, aO, b9, p, ca, w, aP, aQ int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, aR, aS int64
	var aT, aU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int64
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int64
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var dV, dW, dX, dY int64
	aV = m.G0
	b = aV - 432
	m.G0 = b
	x = m.G1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+48)))
	cb = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = cb
	aX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 431
	if aX != 2 {
		goto A
	}
	y = x + 501228
B:
	z = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = cc
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 431
	if a0 != 2 {
		goto C
	}
	L = z + 501244
D:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn962(m, b+144, g, a3)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a4 != 1 {
		goto E
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
a:
	bL = *(*int32)(unsafe.Add(a, uint32(b)))
	if bL != 1 {
		goto F
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dv
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
f:
	m.G0 = b + 432
	return
A:
	aY = m.G1
	aZ = Fn272(m, aY+501224, b+144)
	a = m.M
	y = aZ
	goto B
C:
	a1 = m.G1
	a2 = Fn272(m, a1+501240, b+40)
	a = m.M
	L = a2
	goto D
E:
	d = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn963(m, b+144, d, a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a6 != 1 {
		goto G
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
k:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
H:
	j = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	k = m.Env.PyUnicode_AsUTF8AndSize(m, j, b+40)
	a = m.M
	if k != 0 {
		goto I
	}
	Fn239(m, b+152)
	a = m.M
	cK = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = cM
	bf = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bf
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
s:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto a
	}
J:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
d:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto k
e:
	Fn850(m, b, b+288, l2, l3)
	a = m.M
	goto d
g:
	Fn968(m, b+144, g, y)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if be == 0 {
		goto H
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto a
G:
	f = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	c = m.Env.PyUnicode_AsUTF8AndSize(m, f, b+40)
	a = m.M
	if c != 0 {
		goto K
	}
	Fn239(m, b+152)
	a = m.M
	cl = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = cn
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a8
	goto d
h:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch a9 + -6 {
	case 0:
		goto L
	default:
		goto e
	case 7:
		goto M
	case 8:
		goto N
	case 14:
		goto O
	case 18:
		goto P
	}
l:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto h
P:
	cD = *(*int64)(unsafe.Add(a, uint32(c)))
	cE = *(*int64)(unsafe.Add(a, uint32(c+8)))
	cF = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if base.B2i32(cD^3271131159846940265|(cE^3271131159846942821)|(cF^7305804402566194547) == 0) == 0 {
		goto e
	}
	goto l
L:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if bc^1702060386|(bd^13366) == 0 {
		goto l
	}
	goto e
O:
	cA = *(*int64)(unsafe.Add(a, uint32(c)))
	cB = *(*int64)(unsafe.Add(a, uint32(c+8)))
	cC = int64(*(*uint32)(unsafe.Add(a, uint32(c+16))))
	if cA^3271131159846940265|(cB^3271131159846942821)|(cC^1952672100) == 0 {
		goto l
	}
	goto e
M:
	cu = *(*int64)(unsafe.Add(a, uint32(c)))
	cv = *(*int64)(unsafe.Add(a, uint32(c+5)))
	if cu^7957695015192261990|(cv^8097879461177749353) != 0 {
		goto e
	}
	Fn966(m, b, l1, l2, l3)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	if bb == 0 {
		goto d
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cz
	Fn967(m, b+8, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto d
N:
	co = *(*int64)(unsafe.Add(a, uint32(c)))
	cp = *(*int64)(unsafe.Add(a, uint32(c+6)))
	if co^7957695015192261990|(cp^7955997335093079663) != 0 {
		goto e
	}
	Fn964(m, b, l1, l2, l3)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	if ba == 0 {
		goto d
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ct
	Fn965(m, b+8, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto d
b:
	Fn972(m, b, k, V, l1, l2, l3)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto a
	}
	goto J
I:
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aW&1 == 0 {
		goto b
	}
	switch V + -5 {
	case 0:
		goto Q
	default:
		goto b
	case 4:
		goto R
	}
S:
	as = b + 144
	at = 104
	base.MemoryCopy(m, as, b+40, at)
	au = 8
	G = Fn289(m, au, 112)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(G))) = 4294967297
	base.MemoryCopy(m, G+au, as, at)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if bK != 254 {
		goto s
	}
	Fn971(m, b+40)
	a = m.M
	goto s
m:
	Fn971(m, b+40)
	a = m.M
	goto b
t:
	B = m.G1
	cV = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = cV
	bp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 431
	if bp != 2 {
		goto T
	}
	X = B + 504316
U:
	Fn969(m, b+144, g, X)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bs == 0 {
		goto V
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cZ
	bt = 254
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(bt)
	goto m
R:
	cN = *(*int64)(unsafe.Add(a, uint32(k)))
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if base.B2i32(cN^8314045561195225444|(cO^115) == 0) == 0 {
		goto b
	}
	A = m.G1
	cP = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = cP
	bj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 431
	if bj != 2 {
		goto W
	}
	W = A + 504268
X:
	bm = *(*int32)(unsafe.Add(a, uint32(W)))
	bn = m.Env.PyDict_Contains(m, g, bm)
	a = m.M
	switch bn {
	case 0:
		goto t
	case 1:
		goto b
	default:
	}
	Fn286(m, b+144)
	a = m.M
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if cQ != 1 {
		goto Y
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cU
Z:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+254)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+262)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+270)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+278)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	bo = 254
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(bo)
	goto m
Q:
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(k+4))))
	if bh^1701080941|(bi^108) != 0 {
		goto b
	}
	goto t
W:
	bk = m.G1
	bl = Fn272(m, bk+504264, b+144)
	a = m.M
	W = bl
	goto X
Y:
	Fn189(m, b+328)
	a = m.M
	goto Z
T:
	bq = m.G1
	br = Fn272(m, bq+504312, b+288)
	a = m.M
	X = br
	goto U
V:
	C = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c0 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = c0
	bu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 431
	if bu != 2 {
		goto aa
	}
	Y = C + 504284
ab:
	bx = *(*int32)(unsafe.Add(a, uint32(Y)))
	e = m.Env.PyObject_GetAttr(m, l, bx)
	a = m.M
	if e != 0 {
		goto ac
	}
	Fn286(m, b+144)
	a = m.M
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if c1 != 1 {
		goto ad
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c5
ae:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c9
	by = 254
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(by)
n:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am == 0 {
		goto u
	}
i:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if uint32(ar) <= 253 {
		goto S
	}
	if ar != 254 {
		goto b
	}
	goto m
aa:
	bv = m.G1
	bw = Fn272(m, bv+504280, b+144)
	a = m.M
	Y = bw
	goto ab
u:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto i
af:
	Fn970(m, b+40, F)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto i
	}
	goto u
ac:
	D = m.G1
	da = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = da
	bz = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 431
	if bz != 2 {
		goto ag
	}
	Z = D + 504300
ah:
	bC = *(*int32)(unsafe.Add(a, uint32(Z)))
	q = m.Env.PyObject_GetItem(m, e, bC)
	a = m.M
	if q != 0 {
		goto ai
	}
	Fn286(m, b+144)
	a = m.M
	db = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if db != 1 {
		goto aj
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = df
ak:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 1
	Fn440(m, b+288)
	a = m.M
	u = 255
o:
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(u)
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto n
ad:
	Fn189(m, b+360)
	a = m.M
	goto ae
ag:
	bA = m.G1
	bB = Fn272(m, bA+504296, b+144)
	a = m.M
	Z = bB
	goto ah
p:
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		goto w
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if F != 0 {
		goto af
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dr
	u = 254
	goto o
al:
	Fn189(m, b+392)
	a = m.M
	goto p
aj:
	Fn189(m, b+248)
	a = m.M
	goto ak
ai:
	Fn314(m, b+144, q)
	a = m.M
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+145)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if aa != 1 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bE == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+176))
	E = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if E == 0 {
		goto am
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if ab == 0 {
		goto an
	}
	m.T0[ab].(func(*base.Module, int32))(m, E)
	a = m.M
an:
	bF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bF == 0 {
		goto c
	}
	m.Env.Free(m, E)
	a = m.M
c:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto x
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	ag = 255
	if aa != 0 {
		u = ag
		goto o
	}
	if bD&1 == 0 {
		u = ag
		goto o
	}
	bI = m.G1
	t = Fn357(m, bI+43933, 23)
	a = m.M
	F = m.Env.PyObject_GetItem(m, e, t)
	a = m.M
	if F != 0 {
		goto p
	}
	Fn286(m, b+144)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bJ == 0 {
		goto al
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dj
	goto p
am:
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[25])))
	if !(0 < bH) {
		Fn224(m, n)
		a = m.M
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
F:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h
	H = m.G1
	dw = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dw
	bM = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 431
	if bM != 2 {
		goto ao
	}
	az = H + 501180
ap:
	Fn968(m, b+144, g, az)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bP != 1 {
		goto aq
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
q:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aO + -1
	if aO != 1 {
		goto f
	}
	Fn489(m, b+288)
	a = m.M
	goto f
ao:
	bN = m.G1
	bO = Fn272(m, bN+501176, b+40)
	a = m.M
	az = bO
	goto ap
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
ar:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	p = Fn289(m, 8, 112)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b9
	ca = 4
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(ca)
	*(*int64)(unsafe.Add(a, uint32(p))) = 4294967297
	w = p
	goto j
aq:
	i = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	r = m.Env.PyUnicode_AsUTF8AndSize(m, i, b+40)
	a = m.M
	if r != 0 {
		goto as
	}
	Fn239(m, b+152)
	a = m.M
	dB = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dD
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bR
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto q
as:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch bS + -5 {
	case 0:
		goto at
	default:
		w = h
		goto j
	case 4:
		goto au
	}
y:
	I = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dG
	bV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 431
	if bV != 2 {
		goto av
	}
	aA = I + 501212
aw:
	bY = *(*int32)(unsafe.Add(a, uint32(aA)))
	Fn962(m, b+144, g, bY)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bZ == 0 {
		goto ax
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dK
	goto r
au:
	dE = *(*int64)(unsafe.Add(a, uint32(r)))
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if base.B2i32(dE^8314045561195225444|(dF^115) == 0) == 0 {
		w = h
		goto j
	}
	goto y
at:
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(r+4))))
	if bT^1701080941|(bU^108) != 0 {
		w = h
		goto j
	}
	goto y
av:
	bW = m.G1
	bX = Fn272(m, bW+501208, b+40)
	a = m.M
	aA = bX
	goto aw
ax:
	s = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if s == 0 {
		goto ay
	}
	J = m.G1
	dL = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dL
	aB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 431
	if aB != 2 {
		goto az
	}
	aC = J + 499256
aA:
	b2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	Fn973(m, b+144, s, b2)
	a = m.M
	aD = 1
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if b3 != aD {
		goto aB
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+70)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+62)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+54)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+46)) = dP
	aH = aB
	K = aD
aC:
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	b4 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(b4)
	if K != 2 {
		goto aD
	}
ay:
	aK = 0
aE:
	v = m.G1
	b5 = m.G0
	o = b5 - 16
	m.G0 = o
	dU = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = dU
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(o))) = o + 15
	if b6 != 2 {
		goto aF
	}
	aL = v + 501196
aG:
	m.G0 = o + 16
	Fn974(m, b+144, g, aL)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b8 != 1 {
		goto ar
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dY
	goto r
aD:
	Fn335(m, b+144)
	a = m.M
	if K&1 == 0 {
		aK = aH
		goto aE
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+70))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+62))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+54))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+46))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dT
	goto r
az:
	b0 = m.G1
	b1 = Fn272(m, b0+499252, b+144)
	a = m.M
	aC = b1
	goto aA
aB:
	aE = 2
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+145)))
	if aF == aE {
		goto aH
	}
	aG = 0
aI:
	aH = aF
	K = aG
	goto aC
aH:
	aG = aE
	goto aI
aF:
	b7 = Fn272(m, v+501192, o)
	a = m.M
	aL = b7
	goto aG
}
func Fn1003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, b, f, n, o, G, p, q, r, s, t, u, H, I, v int32
	var g, w, J, x, y, z, A, K, h, B, L, N, i, O int32
	var c, C, j, d, D, k, e, l int64
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int64)(unsafe.Add(a, uint32(E)))
	F = m.G0
	b = F - 32
	m.G0 = b
	C = c >> 63
	j = c ^ C - C
	if uint64(j) < 1000 {
		g = 20
		e = j
		goto a
	}
	f = 20
	d = j
b:
	n = b + 12 + f
	o = -4
	G = m.G1
	p = G + 489912
	D = 10000
	k = base.I64_div_u_s(d, D)
	q = base.I32_wrap_i64(d - k*D)
	r = 65535
	s = 100
	t = base.I32_div_u_s(q&r, s)
	u = 1
	H = int32(*(*uint16)(unsafe.Add(a, uint32(p+t<<(uint(u)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(n+o))) = uint16(H)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(p+(q-t*s)&r<<(uint(u)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(n+-2))) = uint16(I)
	v = f + o
	if 9999999 < uint64(d) {
		f = v
		d = k
		goto b
	}
	g = v
	e = k
a:
	if uint64(e) <= 9 {
		h = g
		l = e
		goto c
	}
	w = g + -2
	J = m.G1
	x = base.I32_wrap_i64(e)
	y = 65535
	z = 100
	A = base.I32_div_u_s(x&y, z)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J+489912+(x-A*z)&y<<1))))
	*(*uint16)(unsafe.Add(a, uint32(b+12+w))) = uint16(K)
	h = w
	l = base.I64_extend_i32_u(A)
c:
	if c == 0 {
		goto d
	}
	if l == 0 {
		i = h
		goto e
	}
d:
	B = h + -1
	L = m.G1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+489912+base.I32_wrap_i64(l)<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b+12+B))) = uint8(N)
	i = B
e:
	O = Fn789(m, l1, base.B2i32(-1 < c), 1, 0, b+12+i, 20-i)
	a = m.M
	m.G0 = b + 32
	return O
}
func Fn1026(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var gj, b, K, cY, aZ, ah, h, i, a0, l, n, j, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, cZ, gk, c0, gl, c1 int32
	var gm, c2, gn, c3, gp, c4, gq, c5, gr, c6, gs, c7, gt, c8, gu, c9 int32
	var gv, da, gw, db, gx, dc, gy, dd, gz, de, gA, bg, at, au, bh, av int32
	var bi, ai, bj, bk, aj, bl, df, gB, bm, dg, bn, bo, aw, ax, t, k int32
	var ak, gC, dh, bp, gD, di, gE, d, o, q, al, Q, gF, am, dj, dk int32
	var bq, dl, dm, dn, do, dp, dq, dr, gG, ds, dt, br, bs, r, ay, bt int32
	var du, dv, gH, R, bu, dw, gI, bv, dx, gJ, bw, dy, dz, gK, bx, dA int32
	var gL, by, dB, gM, bz, dC, gN, dD, dE, dF, bA, bB, gO, bC, gP, dG int32
	var dH, gQ, dI, bD, dJ, az, gR, gS, dK, bE, bF, f, dL, gT, aA, bG int32
	var dM, dN, dO, gU, gV, dP, aB, gW, gX, gY, dQ, L, gZ, g0, dR, dS int32
	var dT, aC, dU, dV, dW, G, g1, ac, dX, dY, bH, bI, dZ, d0, g2, bJ int32
	var d1, d2, aD, bK, d3, g3, g4, g5, d4, d5, bL, bM, d6, d7, g6, bN int32
	var d8, d9, aE, g7, ea, g8, bO, g9, ha, hb, an, eb, hc, ec, hd, c int32
	var e, s, he, ed, ad, hf, aF, hg, S, bP, ee, ef, hh, eg, bQ, eh int32
	var bR, hi, hj, hk, hl, hm, ei, x, bS, ej, hn, ek, el, ho, hp, hq int32
	var hr, em, ae, hs, aG, ht, T, bT, en, eo, hu, ep, bU, eq, bV, hv int32
	var hw, hx, hy, hz, er, y, bW, es, hA, et, eu, hB, hC, hD, ao, hE int32
	var ev, af, hF, aH, hG, U, bX, ew, ex, hH, ey, bY, ez, bZ, hI, hJ int32
	var hK, hL, eA, z, b0, eB, hM, eC, eD, hN, hO, hP, N, hQ, eE, H int32
	var hR, aI, hS, V, b1, eF, eG, hT, eH, b2, eI, b3, hU, hV, hW, hX int32
	var hY, ag, A, b4, eJ, hZ, eK, eL, h0, h1, h2, O, h3, eM, I, h4 int32
	var aJ, h5, W, b5, eN, eO, h6, eP, b6, eQ, b7, h7, h8, h9, ia, ap int32
	var B, b8, eR, ib, eS, eT, ic, id, ie, aK, b9, ca, eU, aq, cb, cc int32
	var eV, eW, C, X, aL, aM, aN, ig, aO, ih, Y, cd, eX, eY, ii, eZ int32
	var ce, e0, cf, ij, ik, il, im, in, cg, D, ch, e1, io, e2, e3, ip int32
	var iq, ir, e4, is, aP, ci, e5, e6, e7, it, iu, e8, iv, iw, ix, e9 int32
	var P, iy, iz, iA, cj, iB, ck, iC, cl, fa, iD, fb, fc, fd, cm, cn int32
	var iE, co, iF, fe, ff, iG, cp, fg, fh, aQ, iH, iI, fi, cq, cr, Z int32
	var iJ, ar, J, as, iK, fj, cs, iL, fk, iM, p, aR, fl, iN, aa, ct int32
	var fm, iO, cu, fn, iP, cv, fo, fp, iQ, cw, fq, iR, cx, fr, iS, cy int32
	var fs, iT, ft, fu, fv, cz, cA, iU, cB, iV, fw, fx, iW, fy, cC, fz int32
	var aS, iX, iY, fA, cD, cE, aT, cF, fB, g, fC, iZ, aU, cG, fD, fE int32
	var fF, i0, i1, fG, i2, i3, fH, fI, i4, aV, cH, fJ, fK, fL, i5, i6 int32
	var fM, i7, i8, fN, i9, cI, ja, cJ, jb, cK, fO, jc, fP, fQ, fR, cL int32
	var cM, jd, cN, je, fS, fT, jf, cO, fU, fV, aW, jg, jh, fW, cP, cQ int32
	var aX, u, ji, aY, fX, jj, ab, cR, fY, fZ, jk, f0, cS, f1, cT, jl int32
	var jm, jn, jo, f2, f3, jp, E, v, w, F, jq, f4, jr, js int32
	var f5, jt, f6, f7, ju, f8, jv, cU, f9, jw, ga, gb, jx, gc, cV, gd int64
	var jy, ge, gf, jz, cW, gg, jA, gh, gi, jB, cX, jC int64
	gj = m.G0
	b = gj - 32
	m.G0 = b
	if l2 <= -1 {
		goto Y
	}
	if l2 != 0 {
		goto Z
	}
	bn = 0
	bo = 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
aa:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = jq
	jC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jC
	m.G0 = b + 32
	return
q:
	js = m.G1
	Fn2785(m, l1, l2, 0, Q, js+521460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jr = m.G1
	Fn2785(m, l1, l2, Z, l2, jr+521476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	f4 = m.G1
	Fn217(m, f4+202154, 35, f4+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	aw = K
	ax = 0
	t = aj
	k = ai
ad:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if -1 < ak {
		goto ae
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	dh = gC & 63
	bp = ak & 31
	if 4294967263 < uint32(ak) {
		goto af
	}
	d = bp<<6 | dh
	o = t + 2
s:
	q = ax - t + o
	if d != 931 {
		goto ag
	}
	al = 131
	Q = ax + ai
	if Q == 0 {
		u = al
		goto a
	}
	if uint32(Q) < uint32(l2) {
		goto ah
	}
	if Q == l2 {
		goto t
	}
	goto q
Z:
	K = m.Env.Malloc(m, l2)
	a = m.M
	if K == 0 {
		goto ab
	}
	if uint32(l2) < 16 {
		au = 0
		bh = K
		av = l2
		bi = l1
		goto u
	}
	cY = l2 & 2147483632
	aZ = l2
	ah = 0
ai:
	h = K + ah
	i = l1 + ah
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(i+1))))
	l = -1
	n = 128
	j = 7
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(i+2))))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(i+3))))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(i+4))))
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(i+5))))
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(i+6))))
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(i+j))))
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(i+8))))
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(i+9))))
	ba = int32(*(*int8)(unsafe.Add(a, uint32(i+10))))
	bb = int32(*(*int8)(unsafe.Add(a, uint32(i+11))))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(i+12))))
	bd = int32(*(*int8)(unsafe.Add(a, uint32(i+13))))
	be = int32(*(*int8)(unsafe.Add(a, uint32(i+14))))
	bf = int32(*(*int8)(unsafe.Add(a, uint32(i+15))))
	if (int32(uint32((a0^l)&n)>>(uint(j)%32))+int32(uint32((a1^l)&n)>>(uint(j)%32))+int32(uint32((a2^l)&n)>>(uint(j)%32))+int32(uint32((a3^l)&n)>>(uint(j)%32))+int32(uint32((a4^l)&n)>>(uint(j)%32))+int32(uint32((a5^l)&n)>>(uint(j)%32))+int32(uint32((a6^l)&n)>>(uint(j)%32))+int32(uint32((a7^l)&n)>>(uint(j)%32))+int32(uint32((a8^l)&n)>>(uint(j)%32))+int32(uint32((a9^l)&n)>>(uint(j)%32))+int32(uint32((ba^l)&n)>>(uint(j)%32))+int32(uint32((bb^l)&n)>>(uint(j)%32))+int32(uint32((bc^l)&n)>>(uint(j)%32))+int32(uint32((bd^l)&n)>>(uint(j)%32))+int32(uint32((be^l)&n)>>(uint(j)%32))+int32(uint32((bf^l)&n)>>(uint(j)%32)))&255 == 16 {
		goto aj
	}
	au = ah
	bh = h
	av = aZ
	bi = i
u:
	ai = au
	bj = bh
	bk = av
	aj = bi
ak:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	if bl < 0 {
		goto ac
	}
	if uint32((bl+-65)&255) < 26 {
		goto al
	}
	df = 0
am:
	gB = df | bl
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(gB)
	bm = 1
	dg = bk + -1
	if dg != 0 {
		ai = ai + bm
		bj = bj + bm
		bk = dg
		aj = aj + bm
		goto ak
	}
	bn = av + au
	bo = K
	goto p
an:
	if at == 0 {
		bn = cY
		bo = K
		goto p
	}
	au = cY
	bh = K + bg
	av = at
	bi = l1 + bg
	goto u
aj:
	if uint32((bf+-65)&255) < 26 {
		goto ao
	}
	cZ = 0
ap:
	gk = cZ | bf
	*(*uint8)(unsafe.Add(a, uint32(h+15))) = uint8(gk)
	if uint32((be+-65)&255) < 26 {
		goto aq
	}
	c0 = 0
ar:
	gl = c0 | be
	*(*uint8)(unsafe.Add(a, uint32(h+14))) = uint8(gl)
	if uint32((bd+-65)&255) < 26 {
		goto as
	}
	c1 = 0
at:
	gm = c1 | bd
	*(*uint8)(unsafe.Add(a, uint32(h+13))) = uint8(gm)
	if uint32((bc+-65)&255) < 26 {
		goto au
	}
	c2 = 0
av:
	gn = c2 | bc
	*(*uint8)(unsafe.Add(a, uint32(h+12))) = uint8(gn)
	if uint32((bb+-65)&255) < 26 {
		goto aw
	}
	c3 = 0
ax:
	gp = c3 | bb
	*(*uint8)(unsafe.Add(a, uint32(h+11))) = uint8(gp)
	if uint32((ba+-65)&255) < 26 {
		goto ay
	}
	c4 = 0
az:
	gq = c4 | ba
	*(*uint8)(unsafe.Add(a, uint32(h+10))) = uint8(gq)
	if uint32((a9+-65)&255) < 26 {
		goto aA
	}
	c5 = 0
aB:
	gr = c5 | a9
	*(*uint8)(unsafe.Add(a, uint32(h+9))) = uint8(gr)
	if uint32((a8+-65)&255) < 26 {
		goto aC
	}
	c6 = 0
aD:
	gs = c6 | a8
	*(*uint8)(unsafe.Add(a, uint32(h+8))) = uint8(gs)
	if uint32((a7+-65)&255) < 26 {
		goto aE
	}
	c7 = 0
aF:
	gt = c7 | a7
	*(*uint8)(unsafe.Add(a, uint32(h+7))) = uint8(gt)
	if uint32((a6+-65)&255) < 26 {
		goto aG
	}
	c8 = 0
aH:
	gu = c8 | a6
	*(*uint8)(unsafe.Add(a, uint32(h+6))) = uint8(gu)
	if uint32((a5+-65)&255) < 26 {
		goto aI
	}
	c9 = 0
aJ:
	gv = c9 | a5
	*(*uint8)(unsafe.Add(a, uint32(h+5))) = uint8(gv)
	if uint32((a4+-65)&255) < 26 {
		goto aK
	}
	da = 0
aL:
	gw = da | a4
	*(*uint8)(unsafe.Add(a, uint32(h+4))) = uint8(gw)
	if uint32((a3+-65)&255) < 26 {
		goto aM
	}
	db = 0
aN:
	gx = db | a3
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(gx)
	if uint32((a2+-65)&255) < 26 {
		goto aO
	}
	dc = 0
aP:
	gy = dc | a2
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(gy)
	if uint32((a0+-65)&255) < 26 {
		goto aQ
	}
	dd = 0
aR:
	gz = dd | a0
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(gz)
	if uint32((a1+-65)&255) < 26 {
		goto aS
	}
	de = 0
aT:
	gA = de | a1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(gA)
	bg = ah + 16
	at = aZ + -16
	if 15 < uint32(at) {
		aZ = at
		ah = bg
		goto ai
	}
	goto an
ao:
	cZ = 32
	goto ap
aq:
	c0 = 32
	goto ar
as:
	c1 = 32
	goto at
au:
	c2 = 32
	goto av
aw:
	c3 = 32
	goto ax
ay:
	c4 = 32
	goto az
aA:
	c5 = 32
	goto aB
aC:
	c6 = 32
	goto aD
aE:
	c7 = 32
	goto aF
aG:
	c8 = 32
	goto aH
aI:
	c9 = 32
	goto aJ
aK:
	da = 32
	goto aL
aM:
	db = 32
	goto aN
aO:
	dc = 32
	goto aP
aQ:
	dd = 32
	goto aR
aS:
	de = 32
	goto aT
al:
	df = 32
	goto am
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	if w != aj+bk {
		aw = E
		ax = F
		t = w
		k = v
		goto ad
	}
	goto aa
a:
	ji = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 < uint32(ji-k) {
		goto v
	}
	aY = b + 8
	fX = 2
	jj = m.G0
	ab = jj - 16
	m.G0 = ab
	cR = fX + k
	if uint32(fX) <= uint32(cR) {
		goto aU
	}
	fY = 0
	Fn257(m, fY, fY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = Q + 2
	if Z == 0 {
		goto h
	}
	if uint32(Z) < uint32(l2) {
		goto aV
	}
	if Z == l2 {
		goto h
	}
	goto r
w:
	if 127807 < uint32(f+-192) {
		goto aW
	}
	e4 = m.G1
	is = int32(*(*uint8)(unsafe.Add(a, uint32(e4+74712+int32(uint32(f)>>10)))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e4+82368+is<<4+int32(uint32(f)>>6)&15))))
	if uint32(aP) < 46 {
		goto aX
	}
	ci = aP + -46
	if 71 <= uint32(aP) {
		goto aY
	}
	e5 = m.G1
	e6 = 1
	e7 = e5 + 81944 + ci<<(uint(e6)%32)
	it = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+1)))
	f9 = base.I64_extend_i32_u(it)
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	jw = *(*int64)(unsafe.Add(a, uint32(e5+82000+iu<<3)))
	e8 = e6 << (uint(ci) % 32)
	if e8&33539069 != 0 {
		goto aZ
	}
	ga = -1
a0:
	gb = jw ^ ga
	if e8&4258818 == 0 {
		goto a1
	}
	cV = base.I64_rotl(gb, f9&255)
x:
	if base.I32_wrap_i64(int64(uint64(cV)>>(uint(base.I64_extend_i32_u(f))%64)))&1 != 0 {
		goto c
	}
aW:
	if uint32(f) < 453 {
		u = al
		goto a
	}
	iA = m.G1
	cj = iA + 81068
	iB = base.B2i32(8071 < uint32(f))
	if 8071 < uint32(f) {
		goto a2
	}
	ck = 1
a3:
	iC = *(*int32)(unsafe.Add(a, uint32(cj+ck<<2)))
	if uint32(f) < uint32(iC&2097151) {
		goto a4
	}
	cl = ck
a5:
	fa = 2
	iD = *(*int32)(unsafe.Add(a, uint32(cj+cl<<(uint(fa)%32))))
	fb = 11
	fc = iD << (uint(fb) % 32)
	fd = f << (uint(fb) % 32)
	cm = cl + base.B2i32(uint32(fc) < uint32(fd)) + base.B2i32(fc == fd)
	cn = cj + cm<<(uint(fa)%32)
	iE = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = int32(uint32(iE) >> 21)
	if 1 < uint32(cm) {
		ff = 21
		goto y
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	fe = int32(uint32(iF) >> 21)
	if cm != 0 {
		ff = fe
		goto y
	}
	cp = fe
	fg = 0
a6:
	if cp+(co^-1) == 0 {
		cr = co
		goto z
	}
	fh = 0
	aQ = co
a7:
	iH = m.G1
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(iH+74568+aQ))))
	fi = fh + iI
	if uint32(f-fg) < uint32(fi) {
		cr = aQ
		goto z
	}
	cq = aQ + 1
	if cp+-1 != cq {
		fh = fi
		aQ = cq
		goto a7
	}
	cr = cq
z:
	if cr&1 == 0 {
		u = al
		goto a
	}
	goto c
i:
	if base.I32_wrap_i64(int64(uint64(cU)>>(uint(base.I64_extend_i32_u(f))%64)))&1 != 0 {
		goto c
	}
	goto w
d:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(X) <= uint32(ig-k) {
		cg = aw
		goto A
	}
	aO = b + 8
	ih = m.G0
	Y = ih - 16
	m.G0 = Y
	cd = X + k
	if uint32(X) <= uint32(cd) {
		goto a8
	}
	eX = 0
	Fn257(m, eX, eX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	eV = 0
	if uint32(aq) < 2048 {
		C = aq
		X = 2
		aL = cb
		aM = cc
		aN = eV
		goto d
	}
	if uint32(aq) < 65536 {
		goto a9
	}
	eW = 4
ba:
	C = aq
	X = eW
	aL = cb
	aM = cc
	aN = eV
	goto d
C:
	eU = 1
	if uint32(aK) < 128 {
		C = aK
		X = eU
		aL = b9
		aM = ca
		aN = eU
		goto d
	}
	aq = aK
	cb = b9
	cc = ca
	goto B
bb:
	G = b + 20
	g1 = m.G1
	if uint32(d) < 131072 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = -1
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c == -1 {
		aq = d
		cb = o
		cc = q
		goto B
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e != 0 {
		goto bd
	}
	aK = c
	b9 = o
	ca = q
	goto C
D:
	if uint32(aC+-65) < 26 {
		goto be
	}
	dW = aC
bf:
	aK = dW
	b9 = dU
	ca = dV
	goto C
ag:
	if uint32(d) < 192 {
		aC = d
		dU = o
		dV = q
		goto D
	}
	if 256 <= uint32(d) {
		goto bb
	}
	if d == 215 {
		goto bg
	}
	dS = d + 32
bh:
	if 222 < uint32(d) {
		goto bi
	}
	dT = dS
bj:
	C = dT
	X = 2
	aL = o
	aM = q
	aN = 0
	goto d
ae:
	dR = t + 1
	aC = ak & 255
	dU = dR
	dV = ax - t + dR
	goto D
af:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	di = dh<<6 | gD&63
	if !(4294967280 <= uint32(ak)) {
		d = di | bp<<12
		o = t + 3
		goto s
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	d = di<<6 | gE&63 | bp<<18&1835008
	o = t + 4
	goto s
t:
	am = l1 + Q
bk:
	dj = -1
	dk = am + dj
	bq = int32(*(*int8)(unsafe.Add(a, uint32(dk))))
	if dj < bq {
		ay = bq
		bt = dk
		goto bl
	}
	dl = am + -2
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	dn = base.I32_extend8_s(dm)
	if dn < -64 {
		goto bm
	}
	br = dm & 31
	bs = dl
bn:
	r = br<<6 | bq&63
	if 2 <= uint32(br) {
		goto bo
	}
	ay = r
	bt = bs
bl:
	du = ay + -39
	if uint32(du) <= 19 {
		goto bp
	}
bq:
	switch ay + -94 {
	case 0, 2:
		aB = bt
		goto j
	default:
		f = ay
	}
E:
	if uint32(f&2097119+-65) < 26 {
		goto c
	}
	if uint32(f) < 170 {
		u = al
		goto a
	}
	if 125951 < uint32(f) {
		goto w
	}
	dL = m.G1
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(dL+74589+int32(uint32(f)>>10)))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(dL+81624+gT<<4+int32(uint32(f)>>6)&15))))
	if uint32(aA) < 62 {
		goto br
	}
	bG = aA + -62
	if 83 <= uint32(aA) {
		goto bs
	}
	dM = m.G1
	dN = 1
	dO = dM + 81080 + bG<<(uint(dN)%32)
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+1)))
	f5 = base.I64_extend_i32_u(gU)
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	jt = *(*int64)(unsafe.Add(a, uint32(dM+81128+gV<<3)))
	dP = dN << (uint(bG) % 32)
	if dP&1046526 != 0 {
		goto bt
	}
	f6 = -1
bu:
	f7 = jt ^ f6
	if dP&1247233 == 0 {
		goto bv
	}
	cU = base.I64_rotl(f7, f5&255)
	goto i
ah:
	gF = int32(*(*int8)(unsafe.Add(a, uint32(l1+Q))))
	if gF < -64 {
		goto q
	}
	goto t
bs:
	gX = m.G1
	gY = m.G0
	dQ = 32
	L = gY - dQ
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 21
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bG
	gZ = m.G2
	f8 = base.I64_extend_i32_u(gZ+dQ) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = f8 | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = f8 | base.I64_extend_i32_u(L+12)
	g0 = m.G1
	Fn217(m, g0+1375, L+16, gX+521852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	gW = m.G1
	ju = *(*int64)(unsafe.Add(a, uint32(gW+81128+aA<<3)))
	cU = ju
	goto i
bv:
	cU = int64(uint64(f7) >> (uint(f5) % 64))
	goto i
j:
	if l1 != aB {
		am = aB
		goto bk
	}
	u = al
	goto a
bp:
	if int32(1)<<(uint(du)%32)&524417 == 0 {
		goto bq
	}
	aB = bt
	goto j
bo:
	if uint32(r) <= 167 {
		f = r
		goto E
	}
	dv = 0
	gH = m.G1
	R = gH + 80524
	if uint32(r) < 73459 {
		goto bw
	}
	bu = 18
bx:
	dw = bu | 9
	gI = *(*int32)(unsafe.Add(a, uint32(R+dw<<2)))
	if uint32(r) < uint32(gI&2097151) {
		goto by
	}
	bv = dw
bz:
	dx = bv | 4
	gJ = *(*int32)(unsafe.Add(a, uint32(R+dx<<2)))
	if uint32(r) < uint32(gJ&2097151) {
		goto bA
	}
	bw = dx
bB:
	dy = 2
	dz = bw + dy
	gK = *(*int32)(unsafe.Add(a, uint32(R+dz<<(uint(dy)%32))))
	if uint32(r) < uint32(gK&2097151) {
		goto bC
	}
	bx = dz
bD:
	dA = bx + 1
	gL = *(*int32)(unsafe.Add(a, uint32(R+dA<<2)))
	if uint32(r) < uint32(gL&2097151) {
		goto bE
	}
	by = dA
bF:
	dB = by + 1
	gM = *(*int32)(unsafe.Add(a, uint32(R+dB<<2)))
	if uint32(r) < uint32(gM&2097151) {
		goto bG
	}
	bz = dB
bH:
	dC = 2
	gN = *(*int32)(unsafe.Add(a, uint32(R+bz<<(uint(dC)%32))))
	dD = 11
	dE = gN << (uint(dD) % 32)
	dF = r << (uint(dD) % 32)
	bA = base.B2i32(dE == dF) + base.B2i32(uint32(dE) < uint32(dF)) + bz
	bB = R + bA<<(uint(dC)%32)
	gO = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = int32(uint32(gO) >> 21)
	if 34 < uint32(bA) {
		dH = 927
		goto bI
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	dG = int32(uint32(gP) >> 21)
	if bA == 0 {
		dI = dv
		bD = dG
		goto bJ
	}
	dH = dG
bI:
	gQ = *(*int32)(unsafe.Add(a, uint32(bB+-4)))
	dI = gQ & 2097151
	bD = dH
bJ:
	if bD+(bC^-1) == 0 {
		bF = bC
		goto F
	}
	dJ = 0
	az = bC
bK:
	gR = m.G1
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(gR+72489+az))))
	dK = dJ + gS
	if uint32(r-dI) < uint32(dK) {
		bF = az
		goto F
	}
	bE = az + 1
	if bD+-1 != bE {
		dJ = dK
		az = bE
		goto bK
	}
	bF = bE
F:
	if bF&1 != 0 {
		aB = bs
		goto j
	}
	f = r
	goto E
bm:
	do = am + -3
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	dq = base.I32_extend8_s(dp)
	if dq < -64 {
		goto bL
	}
	ds = dp & 15
	dt = do
bM:
	br = ds<<6 | dn&63
	bs = dt
	goto bn
bL:
	dr = am + -4
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	ds = gG&7<<6 | dq&63
	dt = dr
	goto bM
bw:
	bu = dv
	goto bx
by:
	bv = bu
	goto bz
bA:
	bw = bv
	goto bB
bC:
	bx = bw
	goto bD
bE:
	by = bx
	goto bF
bG:
	bz = by
	goto bH
bt:
	f6 = 0
	goto bu
bg:
	dS = d
	goto bh
bi:
	dT = d
	goto bj
be:
	dW = aC | 32
	goto bf
bc:
	ac = g1 + 522256 + int32(uint32(d)>>16)*24
	dX = *(*int32)(unsafe.Add(a, uint32(ac)))
	dY = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	switch dY {
	case 0:
		goto k
	case 1:
		d2 = 0
		goto bN
	default:
	}
	bH = 0
	bI = dY
bO:
	dZ = int32(uint32(bI) >> 1)
	d0 = dZ + bH
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(dX+d0*6))))
	if uint32(d&65535) < uint32(g2) {
		goto bP
	}
	bJ = d0
bQ:
	d1 = bI - dZ
	if 1 < uint32(d1) {
		bH = bJ
		bI = d1
		goto bO
	}
	d2 = bJ
bN:
	aD = dX + d2*6
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	d3 = d & 65535
	if uint32(d3) < uint32(bK) {
		goto k
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(aD+2))))
	if uint32((bK+g3)&65535) < uint32(d3) {
		goto k
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+3)))
	if (bK^d)&g4&1 == 0 {
		*(*int64)(unsafe.Add(a, uint32(G)+4)) = 0
		g5 = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+4)))
		*(*int32)(unsafe.Add(a, uint32(G))) = d&65536 | (g5+d)&65535
		goto e
	}
k:
	d4 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	switch d5 {
	case 0:
		goto bR
	case 1:
		d9 = 0
		goto bS
	default:
	}
	bL = 0
	bM = d5
bT:
	d6 = int32(uint32(bM) >> 1)
	d7 = d6 + bL
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(d4+d7<<3))))
	if uint32(d&65535) < uint32(g6) {
		goto bU
	}
	bN = d7
bV:
	d8 = bM - d6
	if 1 < uint32(d8) {
		bL = bN
		bM = d8
		goto bT
	}
	d9 = bN
bS:
	aE = d4 + d9<<3
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if g7 == d&65535 {
		goto bW
	}
bR:
	ea = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if ea == 0 {
		goto G
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	an = g8
	eb = ea << 4
bX:
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if hc == d&65535 {
		goto bY
	}
	ec = eb + -16
	if ec == 0 {
		goto G
	}
	an = an + 16
	eb = ec
	goto bX
bP:
	bJ = bH
	goto bQ
G:
	*(*int32)(unsafe.Add(a, uint32(G))) = -1
	goto e
bW:
	bO = d & 65536
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(aE)+6)))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bO | g9
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(aE)+4)))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bO | ha
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(aE)+2)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bO | hb
	goto e
bU:
	bN = bL
	goto bV
bY:
	hd = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = hd
	jv = *(*int64)(unsafe.Add(a, uint32(an)+4))
	*(*int64)(unsafe.Add(a, uint32(G))) = jv
	goto e
bd:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s != 0 {
		goto bZ
	}
	he = base.B2i32(uint32(c) < 128)
	if he == 0 {
		goto b0
	}
	ad = 1
H:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(ad) <= uint32(hf-k) {
		ei = aw
		goto I
	}
	aF = b + 8
	hg = m.G0
	S = hg - 16
	m.G0 = S
	bP = ad + k
	if uint32(ad) <= uint32(bP) {
		goto b1
	}
	ee = 0
	Fn257(m, ee, ee)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = ad + k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	h3 = base.B2i32(uint32(e) < 128)
	if h3 == 0 {
		goto b2
	}
	I = 1
J:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(I) <= uint32(h4-O) {
		goto K
	}
	aJ = b + 8
	h5 = m.G0
	W = h5 - 16
	m.G0 = W
	b5 = I + O
	if uint32(I) <= uint32(b5) {
		goto b3
	}
	eN = 0
	Fn257(m, eN, eN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ao = ae + k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	hE = base.B2i32(uint32(e) < 128)
	if hE == 0 {
		goto b4
	}
	af = 1
L:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(af) <= uint32(hF-ao) {
		goto M
	}
	aH = b + 8
	hG = m.G0
	U = hG - 16
	m.G0 = U
	bX = af + ao
	if uint32(af) <= uint32(bX) {
		goto b5
	}
	ew = 0
	Fn257(m, ew, ew)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(c)
	goto g
b7:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(c)
	goto f
bZ:
	hr = base.B2i32(uint32(c) < 128)
	if hr == 0 {
		goto b8
	}
	ae = 1
N:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(ae) <= uint32(hs-k) {
		er = aw
		goto O
	}
	aG = b + 8
	ht = m.G0
	T = ht - 16
	m.G0 = T
	bT = ae + k
	if uint32(ae) <= uint32(bT) {
		goto b9
	}
	en = 0
	Fn257(m, en, en)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	if !(2048 <= uint32(c)) {
		ad = 2
		goto H
	}
	if uint32(c) < 65536 {
		goto ca
	}
	ed = 4
cb:
	ad = ed
	goto H
ca:
	ed = 3
	goto cb
I:
	x = ei + k
	if uint32(c) < 128 {
		goto b7
	}
	bS = c&63 | -128
	ej = int32(uint32(c) >> 6)
	if 2048 <= uint32(c) {
		goto cc
	}
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(bS)
	hn = ej | 192
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(hn)
	goto f
cd:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ei = hm
	goto I
b1:
	ef = *(*int32)(unsafe.Add(a, uint32(aF)))
	hh = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	eg = ef << 1
	if uint32(bP) < uint32(eg) {
		goto ce
	}
	bQ = bP
cf:
	eh = 8
	if uint32(eh) < uint32(bQ) {
		goto cg
	}
	bR = eh
ch:
	Fn2750(m, S+4, ef, hh, bR)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if hi != 1 {
		goto ci
	}
	hj = *(*int32)(unsafe.Add(a, uint32(S)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Fn257(m, hj, hk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	bQ = eg
	goto cf
cg:
	bR = bQ
	goto ch
ci:
	hl = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bR
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = hl
	m.G0 = S + 16
	goto cd
cc:
	ek = int32(uint32(c) >> 12)
	el = ej&63 | -128
	if !(65535 < uint32(c)) {
		*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(bS)
		*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(el)
		ho = ek | 224
		*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ho)
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(x)+3)) = uint8(bS)
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(el)
	hp = ek&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(hp)
	hq = int32(uint32(c)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(hq)
	goto f
b8:
	if !(2048 <= uint32(c)) {
		ae = 2
		goto N
	}
	if uint32(c) < 65536 {
		goto cj
	}
	em = 4
ck:
	ae = em
	goto N
cj:
	em = 3
	goto ck
O:
	y = er + k
	if uint32(c) < 128 {
		goto b6
	}
	bW = c&63 | -128
	es = int32(uint32(c) >> 6)
	if 2048 <= uint32(c) {
		goto cl
	}
	*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(bW)
	hA = es | 192
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(hA)
	goto g
cm:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	er = hz
	goto O
b9:
	eo = *(*int32)(unsafe.Add(a, uint32(aG)))
	hu = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ep = eo << 1
	if uint32(bT) < uint32(ep) {
		goto cn
	}
	bU = bT
co:
	eq = 8
	if uint32(eq) < uint32(bU) {
		goto cp
	}
	bV = eq
cq:
	Fn2750(m, T+4, eo, hu, bV)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if hv != 1 {
		goto cr
	}
	hw = *(*int32)(unsafe.Add(a, uint32(T)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Fn257(m, hw, hx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	bU = ep
	goto co
cp:
	bV = bU
	goto cq
cr:
	hy = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bV
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = hy
	m.G0 = T + 16
	goto cm
cl:
	et = int32(uint32(c) >> 12)
	eu = es&63 | -128
	if !(65535 < uint32(c)) {
		*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(bW)
		*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(eu)
		hB = et | 224
		*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(hB)
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(y)+3)) = uint8(bW)
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(eu)
	hC = et&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(hC)
	hD = int32(uint32(c)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(hD)
	goto g
b4:
	if !(2048 <= uint32(e)) {
		af = 2
		goto L
	}
	if uint32(e) < 65536 {
		goto cs
	}
	ev = 4
ct:
	af = ev
	goto L
cs:
	ev = 3
	goto ct
M:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = eA + ao
	if uint32(e) < 128 {
		goto cu
	}
	b0 = e&63 | -128
	eB = int32(uint32(e) >> 6)
	if 2048 <= uint32(e) {
		goto cv
	}
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(b0)
	hM = eB | 192
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(hM)
l:
	N = af + ao
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	hQ = base.B2i32(uint32(s) < 128)
	if hQ == 0 {
		goto cw
	}
	H = 1
P:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(H) <= uint32(hR-N) {
		ag = eA
		goto Q
	}
	aI = b + 8
	hS = m.G0
	V = hS - 16
	m.G0 = V
	b1 = H + N
	if uint32(H) <= uint32(b1) {
		goto cx
	}
	eF = 0
	Fn257(m, eF, eF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	goto M
b5:
	ex = *(*int32)(unsafe.Add(a, uint32(aH)))
	hH = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	ey = ex << 1
	if uint32(bX) < uint32(ey) {
		goto cz
	}
	bY = bX
cA:
	ez = 8
	if uint32(ez) < uint32(bY) {
		goto cB
	}
	bZ = ez
cC:
	Fn2750(m, U+4, ex, hH, bZ)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if hI != 1 {
		goto cD
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(U)+12))
	Fn257(m, hJ, hK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	bY = ey
	goto cA
cB:
	bZ = bY
	goto cC
cD:
	hL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = hL
	m.G0 = U + 16
	goto cy
cu:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(e)
	goto l
cv:
	eC = int32(uint32(e) >> 12)
	eD = eB&63 | -128
	if !(65535 < uint32(e)) {
		*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(b0)
		*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(eD)
		hN = eC | 224
		*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(hN)
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(z)+3)) = uint8(b0)
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(eD)
	hO = eC&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(hO)
	hP = int32(uint32(e)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(hP)
	goto l
cw:
	if !(2048 <= uint32(s)) {
		H = 2
		goto P
	}
	if uint32(s) < 65536 {
		goto cE
	}
	eE = 4
cF:
	H = eE
	goto P
cE:
	eE = 3
	goto cF
Q:
	A = ag + N
	if uint32(s) < 128 {
		goto cG
	}
	b4 = s&63 | -128
	eJ = int32(uint32(s) >> 6)
	if 2048 <= uint32(s) {
		goto cH
	}
	*(*uint8)(unsafe.Add(a, uint32(A)+1)) = uint8(b4)
	hZ = eJ | 192
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(hZ)
	E = ag
	v = H + N
	w = o
	F = q
	goto b
cI:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = hY
	goto Q
cx:
	eG = *(*int32)(unsafe.Add(a, uint32(aI)))
	hT = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	eH = eG << 1
	if uint32(b1) < uint32(eH) {
		goto cJ
	}
	b2 = b1
cK:
	eI = 8
	if uint32(eI) < uint32(b2) {
		goto cL
	}
	b3 = eI
cM:
	Fn2750(m, V+4, eG, hT, b3)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if hU != 1 {
		goto cN
	}
	hV = *(*int32)(unsafe.Add(a, uint32(V)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(V)+12))
	Fn257(m, hV, hW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	b2 = eH
	goto cK
cL:
	b3 = b2
	goto cM
cN:
	hX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(aI))) = b3
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = hX
	m.G0 = V + 16
	goto cI
cH:
	eK = int32(uint32(s) >> 12)
	eL = eJ&63 | -128
	if 65535 < uint32(s) {
		goto cO
	}
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(b4)
	*(*uint8)(unsafe.Add(a, uint32(A)+1)) = uint8(eL)
	h0 = eK | 224
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(h0)
	E = ag
	v = H + N
	w = o
	F = q
	goto b
cG:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(s)
	E = ag
	v = H + N
	w = o
	F = q
	goto b
cO:
	*(*uint8)(unsafe.Add(a, uint32(A)+3)) = uint8(b4)
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(eL)
	h1 = eK&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(A)+1)) = uint8(h1)
	h2 = int32(uint32(s)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(h2)
	E = ag
	v = H + N
	w = o
	F = q
	goto b
b2:
	if !(2048 <= uint32(e)) {
		I = 2
		goto J
	}
	if uint32(e) < 65536 {
		goto cP
	}
	eM = 4
cQ:
	I = eM
	goto J
cP:
	eM = 3
	goto cQ
K:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = ap + O
	if uint32(e) < 128 {
		goto cR
	}
	b8 = e&63 | -128
	eR = int32(uint32(e) >> 6)
	if 2048 <= uint32(e) {
		goto cS
	}
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(b8)
	ib = eR | 192
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ib)
	E = ap
	v = I + O
	w = o
	F = q
	goto b
b3:
	eO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	h6 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	eP = eO << 1
	if uint32(b5) < uint32(eP) {
		goto cT
	}
	b6 = b5
cU:
	eQ = 8
	if uint32(eQ) < uint32(b6) {
		goto cV
	}
	b7 = eQ
cW:
	Fn2750(m, W+4, eO, h6, b7)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if h7 != 1 {
		goto cX
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn257(m, h8, h9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	b6 = eP
	goto cU
cV:
	b7 = b6
	goto cW
cX:
	ia = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b7
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ia
	m.G0 = W + 16
	goto K
cS:
	eS = int32(uint32(e) >> 12)
	eT = eR&63 | -128
	if 65535 < uint32(e) {
		goto cY
	}
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(b8)
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(eT)
	ic = eS | 224
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ic)
	E = ap
	v = I + O
	w = o
	F = q
	goto b
cR:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(e)
	E = ap
	v = I + O
	w = o
	F = q
	goto b
cY:
	*(*uint8)(unsafe.Add(a, uint32(B)+3)) = uint8(b8)
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(eT)
	id = eS&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(id)
	ie = int32(uint32(e)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ie)
	E = ap
	v = I + O
	w = o
	F = q
	goto b
a9:
	eW = 3
	goto ba
A:
	D = cg + k
	if aN != 0 {
		goto cZ
	}
	ch = C&63 | -128
	e1 = int32(uint32(C) >> 6)
	if 2048 <= uint32(C) {
		goto c0
	}
	*(*uint8)(unsafe.Add(a, uint32(D)+1)) = uint8(ch)
	io = e1 | 192
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(io)
m:
	E = cg
	v = X + k
	w = aL
	F = aM
	goto b
c1:
	in = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cg = in
	goto A
a8:
	eY = *(*int32)(unsafe.Add(a, uint32(aO)))
	ii = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	eZ = eY << 1
	if uint32(cd) < uint32(eZ) {
		goto c2
	}
	ce = cd
c3:
	e0 = 8
	if uint32(e0) < uint32(ce) {
		goto c4
	}
	cf = e0
c5:
	Fn2750(m, Y+4, eY, ii, cf)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if ij != 1 {
		goto c6
	}
	ik = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	il = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Fn257(m, ik, il)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	ce = eZ
	goto c3
c4:
	cf = ce
	goto c5
c6:
	im = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(aO))) = cf
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = im
	m.G0 = Y + 16
	goto c1
c0:
	e2 = int32(uint32(C) >> 12)
	e3 = e1&63 | -128
	if 65535 < uint32(C) {
		goto c7
	}
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(ch)
	*(*uint8)(unsafe.Add(a, uint32(D)+1)) = uint8(e3)
	ip = e2 | 224
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ip)
	goto m
cZ:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(C)
	goto m
c7:
	*(*uint8)(unsafe.Add(a, uint32(D)+3)) = uint8(ch)
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(e3)
	iq = e2&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(D)+1)) = uint8(iq)
	ir = int32(uint32(C)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ir)
	goto m
aY:
	iw = m.G1
	ix = m.G0
	e9 = 32
	P = ix - e9
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 25
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ci
	iy = m.G2
	gc = base.I64_extend_i32_u(iy+e9) << 32
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = gc | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = gc | base.I64_extend_i32_u(P+12)
	iz = m.G1
	Fn217(m, iz+1375, P+16, iw+521852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	iv = m.G1
	jx = *(*int64)(unsafe.Add(a, uint32(iv+82000+aP<<3)))
	cV = jx
	goto x
aZ:
	ga = 0
	goto a0
a1:
	cV = int64(uint64(gb) >> (uint(f9) % 64))
	goto x
a2:
	ck = 2
	goto a3
a4:
	cl = iB
	goto a5
y:
	iG = *(*int32)(unsafe.Add(a, uint32(cn+-4)))
	cp = ff
	fg = iG & 2097151
	goto a6
h:
	ar = 130
	if Z == l2 {
		u = ar
		goto a
	}
	J = l1 + Z
c8:
	as = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	if as <= -1 {
		goto c9
	}
	aT = as & 255
	cF = J + 1
da:
	fB = aT + -39
	if 19 < uint32(fB) {
		goto db
	}
	if int32(1)<<(uint(fB)%32)&524417 != 0 {
		aX = cF
		goto n
	}
db:
	switch aT + -94 {
	case 0, 2:
		aX = cF
		goto n
	default:
		g = aT
	}
R:
	if uint32(g&2097119+-65) < 26 {
		goto o
	}
	if uint32(g) < 170 {
		u = ar
		goto a
	}
	if 125951 < uint32(g) {
		fH = 0
		goto dc
	}
	fC = m.G1
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(fC+74589+int32(uint32(g)>>10)))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(fC+81624+iZ<<4+int32(uint32(g)>>6)&15))))
	if uint32(aU) < 62 {
		goto dd
	}
	cG = aU + -62
	if 83 <= uint32(aU) {
		goto de
	}
	fD = m.G1
	fE = 1
	fF = fD + 81080 + cG<<(uint(fE)%32)
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+1)))
	gd = base.I64_extend_i32_u(i0)
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	jy = *(*int64)(unsafe.Add(a, uint32(fD+81128+i1<<3)))
	fG = fE << (uint(cG) % 32)
	if fG&1046526 != 0 {
		goto df
	}
	ge = -1
dg:
	gf = jy ^ ge
	if fG&1247233 == 0 {
		goto dh
	}
	cW = base.I64_rotl(gf, gd&255)
S:
	fH = base.I32_wrap_i64(int64(uint64(cW) >> (uint(base.I64_extend_i32_u(g)) % 64)))
dc:
	if fH&1 != 0 {
		goto o
	}
	if 127807 < uint32(g+-192) {
		fN = 0
		goto di
	}
	fI = m.G1
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(fI+74712+int32(uint32(g)>>10)))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(fI+82368+i4<<4+int32(uint32(g)>>6)&15))))
	if uint32(aV) < 46 {
		goto dj
	}
	cH = aV + -46
	if 71 <= uint32(aV) {
		goto dk
	}
	fJ = m.G1
	fK = 1
	fL = fJ + 81944 + cH<<(uint(fK)%32)
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(fL)+1)))
	gg = base.I64_extend_i32_u(i5)
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	jA = *(*int64)(unsafe.Add(a, uint32(fJ+82000+i6<<3)))
	fM = fK << (uint(cH) % 32)
	if fM&33539069 != 0 {
		goto dl
	}
	gh = -1
dm:
	gi = jA ^ gh
	if fM&4258818 == 0 {
		goto dn
	}
	cX = base.I64_rotl(gi, gg&255)
T:
	fN = base.I32_wrap_i64(int64(uint64(cX) >> (uint(base.I64_extend_i32_u(g)) % 64)))
di:
	if fN&1 != 0 {
		goto o
	}
	if uint32(g) < 453 {
		u = ar
		goto a
	}
	i9 = m.G1
	cI = i9 + 81068
	ja = base.B2i32(8071 < uint32(g))
	if 8071 < uint32(g) {
		goto do
	}
	cJ = 1
dp:
	jb = *(*int32)(unsafe.Add(a, uint32(cI+cJ<<2)))
	if uint32(g) < uint32(jb&2097151) {
		goto dq
	}
	cK = cJ
dr:
	fO = 2
	jc = *(*int32)(unsafe.Add(a, uint32(cI+cK<<(uint(fO)%32))))
	fP = 11
	fQ = jc << (uint(fP) % 32)
	fR = g << (uint(fP) % 32)
	cL = cK + base.B2i32(uint32(fQ) < uint32(fR)) + base.B2i32(fQ == fR)
	cM = cI + cL<<(uint(fO)%32)
	jd = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = int32(uint32(jd) >> 21)
	if 1 < uint32(cL) {
		fT = 21
		goto U
	}
	je = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	fS = int32(uint32(je) >> 21)
	if cL != 0 {
		fT = fS
		goto U
	}
	cO = fS
	fU = 0
ds:
	if cO+(cN^-1) == 0 {
		cQ = cN
		goto V
	}
	fV = 0
	aW = cN
dt:
	jg = m.G1
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(jg+74568+aW))))
	fW = fV + jh
	if uint32(g-fU) < uint32(fW) {
		cQ = aW
		goto V
	}
	cP = aW + 1
	if cO+-1 != cP {
		fV = fW
		aW = cP
		goto dt
	}
	cQ = cP
V:
	if cQ&1 == 0 {
		u = ar
		goto a
	}
o:
	u = 131
	goto a
aV:
	iJ = int32(*(*int8)(unsafe.Add(a, uint32(l1+Z))))
	if iJ < -64 {
		goto r
	}
	goto h
du:
	u = ar
	goto a
n:
	if aX != l1+l2 {
		J = aX
		goto c8
	}
	goto du
c9:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	fj = iK & 63
	cs = as & 31
	if 4294967263 < uint32(as) {
		goto dv
	}
	p = cs<<6 | fj
	aR = J + 2
W:
	if uint32(p) < 128 {
		aT = p
		cF = aR
		goto da
	}
	if uint32(p) <= 167 {
		g = p
		goto R
	}
	fl = 0
	iN = m.G1
	aa = iN + 80524
	if uint32(p) < 73459 {
		goto dw
	}
	ct = 18
dx:
	fm = ct | 9
	iO = *(*int32)(unsafe.Add(a, uint32(aa+fm<<2)))
	if uint32(p) < uint32(iO&2097151) {
		goto dy
	}
	cu = fm
dz:
	fn = cu | 4
	iP = *(*int32)(unsafe.Add(a, uint32(aa+fn<<2)))
	if uint32(p) < uint32(iP&2097151) {
		goto dA
	}
	cv = fn
dB:
	fo = 2
	fp = cv + fo
	iQ = *(*int32)(unsafe.Add(a, uint32(aa+fp<<(uint(fo)%32))))
	if uint32(p) < uint32(iQ&2097151) {
		goto dC
	}
	cw = fp
dD:
	fq = cw + 1
	iR = *(*int32)(unsafe.Add(a, uint32(aa+fq<<2)))
	if uint32(p) < uint32(iR&2097151) {
		goto dE
	}
	cx = fq
dF:
	fr = cx + 1
	iS = *(*int32)(unsafe.Add(a, uint32(aa+fr<<2)))
	if uint32(p) < uint32(iS&2097151) {
		goto dG
	}
	cy = fr
dH:
	fs = 2
	iT = *(*int32)(unsafe.Add(a, uint32(aa+cy<<(uint(fs)%32))))
	ft = 11
	fu = iT << (uint(ft) % 32)
	fv = p << (uint(ft) % 32)
	cz = base.B2i32(fu == fv) + base.B2i32(uint32(fu) < uint32(fv)) + cy
	cA = aa + cz<<(uint(fs)%32)
	iU = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = int32(uint32(iU) >> 21)
	if 34 < uint32(cz) {
		fx = 927
		goto dI
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	fw = int32(uint32(iV) >> 21)
	if cz == 0 {
		fy = fl
		cC = fw
		goto dJ
	}
	fx = fw
dI:
	iW = *(*int32)(unsafe.Add(a, uint32(cA+-4)))
	fy = iW & 2097151
	cC = fx
dJ:
	if cC+(cB^-1) == 0 {
		cE = cB
		goto X
	}
	fz = 0
	aS = cB
dK:
	iX = m.G1
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(iX+72489+aS))))
	fA = fz + iY
	if uint32(p-fy) < uint32(fA) {
		cE = aS
		goto X
	}
	cD = aS + 1
	if cC+-1 != cD {
		fz = fA
		aS = cD
		goto dK
	}
	cE = cD
X:
	if cE&1 != 0 {
		aX = aR
		goto n
	}
	g = p
	goto R
dv:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	fk = fj<<6 | iL&63
	if !(4294967280 <= uint32(as)) {
		p = fk | cs<<12
		aR = J + 3
		goto W
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(J)+3)))
	p = fk<<6 | iM&63 | cs<<18&1835008
	aR = J + 4
	goto W
dw:
	ct = fl
	goto dx
dy:
	cu = ct
	goto dz
dA:
	cv = cu
	goto dB
dC:
	cw = cv
	goto dD
dE:
	cx = cw
	goto dF
dG:
	cy = cx
	goto dH
de:
	i3 = m.G1
	Fn234(m, cG, 21, i3+521852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	i2 = m.G1
	jz = *(*int64)(unsafe.Add(a, uint32(i2+81128+aU<<3)))
	cW = jz
	goto S
df:
	ge = 0
	goto dg
dh:
	cW = int64(uint64(gf) >> (uint(gd) % 64))
	goto S
dk:
	i8 = m.G1
	Fn234(m, cH, 25, i8+521852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	i7 = m.G1
	jB = *(*int64)(unsafe.Add(a, uint32(i7+82000+aV<<3)))
	cX = jB
	goto T
dl:
	gh = 0
	goto dm
dn:
	cX = int64(uint64(gi) >> (uint(gg) % 64))
	goto T
do:
	cJ = 2
	goto dp
dq:
	cK = ja
	goto dr
U:
	jf = *(*int32)(unsafe.Add(a, uint32(cM+-4)))
	cO = fT
	fU = jf & 2097151
	goto ds
v:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f3 = f2 + k
	*(*uint8)(unsafe.Add(a, uint32(f3)+1)) = uint8(u)
	jp = 207
	*(*uint8)(unsafe.Add(a, uint32(f3))) = uint8(jp)
	E = f2
	v = k + 2
	w = o
	F = q
	goto b
aU:
	fZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	jk = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	f0 = fZ << 1
	if uint32(cR) < uint32(f0) {
		goto dL
	}
	cS = cR
dM:
	f1 = 8
	if uint32(f1) < uint32(cS) {
		goto dN
	}
	cT = f1
dO:
	Fn2750(m, ab+4, fZ, jk, cT)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if jl != 1 {
		goto dP
	}
	jm = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	jn = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	Fn257(m, jm, jn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	cS = f0
	goto dM
dN:
	cT = cS
	goto dO
dP:
	jo = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cT
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = jo
	m.G0 = ab + 16
	goto v
}
func Fn1103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bw, b, bx, E, ad, by, bz, bA, ae, af, bB, i, bC, F, bD, bE int32
	var bF, ag, bG, ah, ai, c, bH, bI, bJ, aj, bK, bL, u, bM, bN, bO int32
	var bP, bQ, v, ak, bR, al, f, bS, w, am, an, bT, ao, G, bU, H int32
	var ap, x, q, aq, I, bV, J, ar, h, K, bW, bX, bY, as, bZ, b0 int32
	var b1, b2, b3, L, N, b4, at, y, z, A, B, C, r, au, b5, av int32
	var b6, j, b7, O, b8, b9, e, aw, g, ax, ca, cb, cc, ay, cd, ce int32
	var az, aA, cf, cg, aB, aC, P, aD, aE, ch, aF, ci, Q, aG, s, aH int32
	var aI, aJ, aK, aL, o, cj, ck, cl, cm, R, S, aM, aN, aO, T, aP int32
	var cn, aQ, aR, U, d, co, cp, cq, cr, cs, ct, cu, cv, aS, cw, cx int32
	var V, cy, cz, cA, aT, cB, cC, cD, W, cE, cF, cG, aU, cH, cI, cJ int32
	var X, cK, cL, cM, aV, cN, aW, aX, k, t, p, Y, cO, cP, cQ, aY int32
	var cR, n, cS, aZ, a0, Z, a1, cT, a2, cU, cV, cW, a3, a4, aa, a5 int32
	var cX, cY, a6, a7, a8, a9, cZ, ba, c0, bb, c1, l, c2, c3, D, c4 int32
	var bc, bd, be, bf, bg, bh, ab, bi, bj, bk, c5, c6, bl, bm, bn, bo int32
	var bp, bq, c7, c8, br, bs int32
	var ac, bt, bu, bv, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int64
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int64
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int64
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int64
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em int64
	var en, eo, ep, eq int64
	bw = m.G0
	b = bw - 560
	m.G0 = b
	Fn1110(m, b+512, l1, l2, 2)
	a = m.M
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if bx != 1 {
		goto t
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+82)) = ac
	bt = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+18)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+26)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+34)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+42)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bv
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bu
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 560
	return
t:
	E = m.G1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	c9 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c9
	by = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 559
	if by != 2 {
		goto u
	}
	ae = E + 507716
v:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1049(m, b+512, af, ae)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if bB != 1 {
		goto w
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
u:
	bz = m.G1
	bA = Fn272(m, bz+507712, b+52)
	a = m.M
	ae = bA
	goto v
w:
	i = *(*int32)(unsafe.Add(a, uint32(b)+516))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn1127(m, b+376, bC)
	a = m.M
	F = m.G1
	de = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = de
	bD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = b + 559
	if bD != 2 {
		goto x
	}
	ag = F + 507812
y:
	bG = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ah
	ai = m.Env.PyDict_GetItemRef(m, af, bG, b+512)
	a = m.M
	if ai < ah {
		goto z
	}
	if ai == 0 {
		goto A
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if ad != 0 {
		goto B
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+87)))
	if bI&32 != 0 {
		goto C
	}
	bJ = m.G14
	aj = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aj {
		goto D
	}
	bK = m.G14
	*(*int32)(unsafe.Add(a, uint32(bK))) = aj + 1
D:
	bL = m.G14
	Fn274(m, l0+8, c, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
E:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	H = bU
F:
	if 1073741823 < H {
		goto a
	}
	ap = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap == 0 {
		goto k
	}
a:
	Fn494(m, b+424)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if c7 == 0 {
		goto G
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+428))
	m.Env.Free(m, c8)
	a = m.M
G:
	Fn495(m, b+376)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto b
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
x:
	bE = m.G1
	bF = Fn272(m, bE+507808, b+512)
	a = m.M
	ag = bF
	goto y
k:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 54
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(x))) = bm + 59597
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bo
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(l0))) = bo
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bm + 493600
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto a
	}
	goto k
I:
	en = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if h == 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bl + -1
	if bl != 1 {
		goto a
	}
	Fn489(m, b+92)
	a = m.M
	goto a
e:
	if h == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bk + -1
	if bk != 1 {
		goto l
	}
	Fn489(m, b+92)
	a = m.M
l:
	Fn494(m, b+424)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if c5 == 0 {
		goto J
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+428))
	m.Env.Free(m, c6)
	a = m.M
J:
	Fn495(m, b+376)
	a = m.M
	goto b
c:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bi {
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bj
	if bj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ej = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = el
	em = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = em
	goto c
g:
	c3 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b)+96))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[25])))
	if 0 < c4 {
		goto K
	}
	Fn224(m, D)
	a = m.M
	goto c
L:
	Fn193(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G1
	dr = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = dr
	bW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = b + 559
	if bW != 2 {
		goto M
	}
	as = K + 507732
N:
	if l2 != 0 {
		goto O
	}
	bZ = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+176)) = uint16(bZ)
	L = 2
P:
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if N != b4 {
		goto o
	}
	at = 4
	y = b + 524
	z = b + 228
	A = b + 532
	B = b + 296 | at
	C = b + 216 | at
	r = b + 224
	au = i
Q:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b5 != -1 {
		goto R
	}
	av = m.G1
	b6 = m.G0
	j = b6 - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = av + 50868
	b7 = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(b7)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = av + 495604
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2772(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	q = *(*int32)(unsafe.Add(a, uint32(b)+516))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aq {
		h = q
		goto d
	}
	I = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		J = I
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	J = bV
T:
	if 1073741823 < J {
		h = q
		goto d
	}
	ar = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		h = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = q
	goto d
B:
	x = m.Env.Malloc(m, int32(8))
	a = m.M
	if x != 0 {
		goto H
	}
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	Fn850(m, b+512, b+52, l2, l3)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if bT != 1 {
		goto S
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ao {
		goto a
	}
	G = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		H = G
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto E
A:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	h = am
	goto d
z:
	u = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if u == 0 {
		goto V
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[40])))
	if bO == 2 {
		goto W
	}
	Fn187(m, b+559)
	a = m.M
W:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[41])))
	if bN == bQ {
		goto L
	}
	v = b + 448
	ak = 0
	bR = m.G0
	al = 48
	f = bR - al
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(ak)
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(bS)
	Fn3039(m, f+36, f+47)
	a = m.M
	df = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = di
	m.G0 = f + al
X:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	w = b + 448
	dj = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dm
	goto a
V:
	Fn189(m, b+448)
	a = m.M
	goto X
M:
	bX = m.G1
	bY = Fn272(m, bX+507728, b+512)
	a = m.M
	as = bY
	goto N
O:
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b1 = *(*int32)(unsafe.Add(a, uint32(as)))
	Fn973(m, b+176, b0, b1)
	a = m.M
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if b2 != 0 {
		goto I
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	L = b3
	goto P
o:
	bb = m.G1
	c1 = m.G0
	l = c1 - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bb + 50908
	c2 = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(c2)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = bb + 495620
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn2772(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	goto o
R:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = O
	b8 = m.Env.PyDict_Next(m, au, b+56, b+12, b+512)
	a = m.M
	if b8 == O {
		goto Z
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b9 + -1
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
aa:
	g = *(*int32)(unsafe.Add(a, uint32(b)+512))
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
ab:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+87)))
	if cb&16 != 0 {
		goto ac
	}
	cc = m.G6
	ay = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ay {
		goto ad
	}
	cd = m.G6
	*(*int32)(unsafe.Add(a, uint32(cd))) = ay + 1
ad:
	ce = m.G6
	Fn274(m, r, e, ce)
	a = m.M
	goto f
ae:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e
	cs = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cs
	dG = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dG
	ct = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+87)))
	if cu&32 != 0 {
		goto af
	}
	cv = m.G14
	aS = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aS {
		goto ag
	}
	cw = m.G14
	*(*int32)(unsafe.Add(a, uint32(cw))) = aS + 1
ag:
	cx = m.G14
	Fn274(m, l0+8, g, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto g
Z:
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aD {
		goto p
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aE
	if aE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	Fn1128(m, b+336, l1, l2, l3)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if ch != 1 {
		goto ah
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto e
ac:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = az + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	aA = m.Env.PyUnicode_AsUTF8AndSize(m, e, b+12)
	a = m.M
	if aA != 0 {
		goto ae
	}
	Fn239(m, b+520)
	a = m.M
	ds = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(z))) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = du
	cf = *(*int32)(unsafe.Add(a, uint32(y)+24))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cg
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
ah:
	aF = b + 336 | 4
	ci = *(*int32)(unsafe.Add(a, uint32(b)+436))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aG = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if s == aG {
		U = aG
		goto q
	}
	aH = s & 3
	aI = 0
	if uint32(s) < 4 {
		aM = aI
		aN = aI
		goto aj
	}
	aJ = 0
	aK = aJ
	aL = aJ
	o = Q + 141
ak:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(o+-108))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(o+-72))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(o+-36))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	R = aK + cj + ck + cl + cm
	S = aL + 4
	if s&-4 != S {
		aK = R
		aL = S
		o = o + 144
		goto ak
	}
	if aH == 0 {
		U = R
		goto q
	}
	aM = R
	aN = S
aj:
	aO = aM
	T = aN*36 + Q + 33
	aP = aH
al:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aQ = aO + cn
	aR = aP + -1
	if aR != 0 {
		aO = aQ
		T = T + 36
		aP = aR
		goto al
	}
	U = aQ
q:
	d = Fn289(m, 8, 112)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	co = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(co)
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	dz = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = dE
	cp = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = cp
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ci
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = Q
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(base.B2i32(ad == 0))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	dF = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = dF
	cq = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = cq
	goto b
af:
	V = m.G1
	dH = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = dH
	cy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = b + 559
	if cy != 2 {
		goto am
	}
	aT = V + 507748
an:
	cB = *(*int32)(unsafe.Add(a, uint32(aT)))
	Fn973(m, b+256, g, cB)
	a = m.M
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+256)))
	if cC != 1 {
		goto ao
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto g
am:
	cz = m.G1
	cA = Fn272(m, cz+507744, b+512)
	a = m.M
	aT = cA
	goto an
ao:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+257)))
	if cD&1 != 0 {
		goto ap
	}
	W = m.G1
	dM = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = dM
	cE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = b + 559
	if cE != 2 {
		goto aq
	}
	aU = W + 507764
ar:
	cH = *(*int32)(unsafe.Add(a, uint32(aU)))
	Fn1129(m, b+296, g, cH)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cI == 0 {
		goto as
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto g
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto r
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto s
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c0 = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if cZ == c0 {
		au = ba
		goto Q
	}
	goto Y
ap:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741824 <= a5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a5 + 1
at:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	cX = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = cX
	ei = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(A))) = ei
	cY = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+545)) = uint8(cY)
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+544)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(b)+524)) = 0
	Fn1131(m, b+376, b+12, b+512)
	a = m.M
	goto h
aq:
	cF = m.G1
	cG = Fn272(m, cF+507760, b+512)
	a = m.M
	aU = cG
	goto ar
as:
	cJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	dR = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dR
	X = m.G1
	dS = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = dS
	cK = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = b + 559
	if cK != 2 {
		goto au
	}
	aV = X + 507780
av:
	cN = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
	aX = m.Env.PyDict_GetItemRef(m, g, cN, b+12)
	a = m.M
	if aX < aW {
		goto aw
	}
	if aX == 0 {
		goto ax
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= t {
		p = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
	if t == 1073741823 {
		p = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		p = k
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = k
i:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	Y = m.G1
	d2 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d2
	cO = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 559
	if cO != 2 {
		goto ay
	}
	aY = Y + 507796
az:
	Fn1049(m, b+512, g, aY)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if cR != 1 {
		goto aA
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
j:
	Fn985(m, b+128)
	a = m.M
aB:
	Fn959(m, b+112)
	a = m.M
	goto g
au:
	cL = m.G1
	cM = Fn272(m, cL+507776, b+512)
	a = m.M
	aV = cM
	goto av
aC:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a1 + 1
aD:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2
	cU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = a2
	ef = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(A))) = ef
	cV = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+545)) = uint8(cV)
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = cT
	*(*uint8)(unsafe.Add(a, uint32(b)+544)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = p
	eg = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eg
	cW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = cW
	Fn1131(m, b+376, b+12, b+512)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto h
ax:
	p = 0
	goto i
aw:
	Fn286(m, b+512)
	a = m.M
	dT = *(*int64)(unsafe.Add(a, uint32(b)+512))
	if dT != 1 {
		goto aE
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dX
aF:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto aB
aE:
	Fn189(m, b+480)
	a = m.M
	goto aF
ay:
	cP = m.G1
	cQ = Fn272(m, cP+507792, b+12)
	a = m.M
	aY = cQ
	goto az
aA:
	n = *(*int32)(unsafe.Add(a, uint32(b)+516))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	Fn850(m, b+136, b+132, l2, l3)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cS != 1 {
		goto aC
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ea
	Fn1130(m, b+144, b+96, b+512)
	a = m.M
	eb = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ee
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aZ {
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto j
K:
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto c
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
}
func Fn1140(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aA, bi, b, bj, aB, bk, bl, bm, bn, aC, bo, aD, am, bp, aE, aF int32
	var bq, br, bs, aG, bt, au, bu, bv, bw, aH, bx, ab, by, bz, aI, ac int32
	var an, bA, av, bB, j, aJ, aK, bC, aL, aM, J, ad, bD, aw, bE, bF int32
	var ae, aN, K, af, aO, aP, ao, bG, ap, aQ, aR, bH, aS, ag, aT, bI int32
	var aU, bJ, aq, aV, aW, aX, aY, aZ, a0, a1, a2, a3, ax, a4, bK, a5 int32
	var a6, a7, a8, a9 int32
	var ah, ai, c, d, e, f, g, h, i, x, L, y, ar, ba, z, N int64
	var bb, A, O, k, B, as, P, at, bc, C, Q, bd, D, R, l, S int64
	var E, T, F, U, n, V, G, W, H, X, o, Y, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, be, bV, bW, bX, bY, bZ, b0, aj, ak, p int64
	var q, r, s, t, u, v, Z, w, I, aa, bf, bg, ay, bh, al, az int64
	var b1, b2, b3, b4, b5 int64
	_ = bF
	aA = 0
	bi = m.G0
	b = bi - 128
	m.G0 = b
	if l1 == aA {
		goto j
	}
	bj = m.G15
	if l1 == bj {
		a5 = 0
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = m.G22
	if aB == bk {
		goto e
	}
	bl = m.G22
	bm = m.Env.PyType_IsSubtype(m, aB, bl)
	a = m.M
	if bm != 0 {
		goto e
	}
	bn = m.G22
	aC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < aC {
		goto k
	}
	bo = m.G22
	*(*int32)(unsafe.Add(a, uint32(bo))) = aC + 1
k:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aD {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aD + 1
l:
	am = m.Env.Malloc(m, int32(8))
	a = m.M
	if am == 0 {
		goto m
	}
	bp = m.G22
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(am))) = l1
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = am
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aF
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bq + 526564
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < a8 {
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = a9
	if a9 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a:
	m.G0 = b + 128
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < a6 {
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = a7
	if a7 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	goto a
n:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a0 {
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a1
	if a1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
g:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ax == 0 {
		goto b
	}
	a4 = ax << 2 & -8
	if a4+ax == -17 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)))
	m.Env.Free(m, bK-a4+-8)
	a = m.M
	goto b
m:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[50])))
	if aG != 0 {
		au = aG
		goto o
	}
	bt = Fn267(m)
	a = m.M
	au = bt
o:
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(au)))
	aH = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[51])))
	if aH != 0 {
		ab = aH
		goto p
	}
	bx = Fn268(m)
	a = m.M
	ab = bx
p:
	by = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bz = m.T0[by].(func(*base.Module, int32) int32)(m, bw)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(ab+8)))
	ai = ah ^ base.I64_extend_i32_u(bz)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	x = -6364136223846793006
	L = (ai<<(uint(c)%64) | ai&d<<(uint(e)%64) | (ai&f<<(uint(g)%64) | ai&h<<(uint(i)%64)) | (int64(uint64(ah)>>(uint(i)%64))&h | int64(uint64(ah)>>(uint(g)%64))&f | (int64(uint64(ah)>>(uint(e)%64))&d | int64(uint64(ah)>>(uint(c)%64))))) * x
	y = 3278503208170049880
	ar = L<<(uint(c)%64) | L&d<<(uint(e)%64) | (L&f<<(uint(g)%64) | L&h<<(uint(i)%64)) | (int64(uint64(L)>>(uint(i)%64))&h | int64(uint64(L)>>(uint(g)%64))&f | (int64(uint64(L)>>(uint(e)%64))&d | int64(uint64(L)>>(uint(c)%64)))) ^ ai*y
	ba = *(*int64)(unsafe.Add(a, uint32(ab)+56))
	z = ar ^ ba
	N = (z<<(uint(c)%64) | z&d<<(uint(e)%64) | (z&f<<(uint(g)%64) | z&h<<(uint(i)%64)) | (int64(uint64(z)>>(uint(i)%64))&h | int64(uint64(z)>>(uint(g)%64))&f | (int64(uint64(z)>>(uint(e)%64))&d | int64(uint64(z)>>(uint(c)%64))))) * x
	bb = *(*int64)(unsafe.Add(a, uint32(ab)+32))
	A = z*y ^ (N<<(uint(c)%64) | N&d<<(uint(e)%64) | (N&f<<(uint(g)%64) | N&h<<(uint(i)%64)) | (int64(uint64(N)>>(uint(i)%64))&h | int64(uint64(N)>>(uint(g)%64))&f | (int64(uint64(N)>>(uint(e)%64))&d | int64(uint64(N)>>(uint(c)%64))))) ^ bb
	O = (A<<(uint(c)%64) | A&d<<(uint(e)%64) | (A&f<<(uint(g)%64) | A&h<<(uint(i)%64)) | (int64(uint64(A)>>(uint(i)%64))&h | int64(uint64(A)>>(uint(g)%64))&f | (int64(uint64(A)>>(uint(e)%64))&d | int64(uint64(A)>>(uint(c)%64))))) * x
	k = O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64)))) ^ A*y
	B = *(*int64)(unsafe.Add(a, uint32(ab)))
	as = B ^ -1
	P = (k<<(uint(c)%64) | k&d<<(uint(e)%64) | (k&f<<(uint(g)%64) | k&h<<(uint(i)%64)) | (int64(uint64(k)>>(uint(i)%64))&h | int64(uint64(k)>>(uint(g)%64))&f | (int64(uint64(k)>>(uint(e)%64))&d | int64(uint64(k)>>(uint(c)%64))))) * as
	at = B<<(uint(c)%64) | B&d<<(uint(e)%64) | (B&f<<(uint(g)%64) | B&h<<(uint(i)%64)) | (int64(uint64(B)>>(uint(i)%64))&h | int64(uint64(B)>>(uint(g)%64))&f | (int64(uint64(B)>>(uint(e)%64))&d | int64(uint64(B)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_rotl(P<<(uint(c)%64)|P&d<<(uint(e)%64)|(P&f<<(uint(g)%64)|P&h<<(uint(i)%64))|(int64(uint64(P)>>(uint(i)%64))&h|int64(uint64(P)>>(uint(g)%64))&f|(int64(uint64(P)>>(uint(e)%64))&d|int64(uint64(P)>>(uint(c)%64))))^k*at, k)
	bc = *(*int64)(unsafe.Add(a, uint32(ab)+48))
	C = ar ^ bc
	Q = (C<<(uint(c)%64) | C&d<<(uint(e)%64) | (C&f<<(uint(g)%64) | C&h<<(uint(i)%64)) | (int64(uint64(C)>>(uint(i)%64))&h | int64(uint64(C)>>(uint(g)%64))&f | (int64(uint64(C)>>(uint(e)%64))&d | int64(uint64(C)>>(uint(c)%64))))) * x
	bd = *(*int64)(unsafe.Add(a, uint32(ab)+40))
	D = C*y ^ (Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64))))) ^ bd
	R = (D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64))))) * x
	l = R<<(uint(c)%64) | R&d<<(uint(e)%64) | (R&f<<(uint(g)%64) | R&h<<(uint(i)%64)) | (int64(uint64(R)>>(uint(i)%64))&h | int64(uint64(R)>>(uint(g)%64))&f | (int64(uint64(R)>>(uint(e)%64))&d | int64(uint64(R)>>(uint(c)%64)))) ^ D*y
	S = (l<<(uint(c)%64) | l&d<<(uint(e)%64) | (l&f<<(uint(g)%64) | l&h<<(uint(i)%64)) | (int64(uint64(l)>>(uint(i)%64))&h | int64(uint64(l)>>(uint(g)%64))&f | (int64(uint64(l)>>(uint(e)%64))&d | int64(uint64(l)>>(uint(c)%64))))) * as
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_rotl(S<<(uint(c)%64)|S&d<<(uint(e)%64)|(S&f<<(uint(g)%64)|S&h<<(uint(i)%64))|(int64(uint64(S)>>(uint(i)%64))&h|int64(uint64(S)>>(uint(g)%64))&f|(int64(uint64(S)>>(uint(e)%64))&d|int64(uint64(S)>>(uint(c)%64))))^l*at, l)
	E = ar ^ bd
	T = (E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))) * x
	F = ba ^ (E*y ^ (T<<(uint(c)%64) | T&d<<(uint(e)%64) | (T&f<<(uint(g)%64) | T&h<<(uint(i)%64)) | (int64(uint64(T)>>(uint(i)%64))&h | int64(uint64(T)>>(uint(g)%64))&f | (int64(uint64(T)>>(uint(e)%64))&d | int64(uint64(T)>>(uint(c)%64))))))
	U = (F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64))))) * x
	n = U<<(uint(c)%64) | U&d<<(uint(e)%64) | (U&f<<(uint(g)%64) | U&h<<(uint(i)%64)) | (int64(uint64(U)>>(uint(i)%64))&h | int64(uint64(U)>>(uint(g)%64))&f | (int64(uint64(U)>>(uint(e)%64))&d | int64(uint64(U)>>(uint(c)%64)))) ^ F*y
	V = (n<<(uint(c)%64) | n&d<<(uint(e)%64) | (n&f<<(uint(g)%64) | n&h<<(uint(i)%64)) | (int64(uint64(n)>>(uint(i)%64))&h | int64(uint64(n)>>(uint(g)%64))&f | (int64(uint64(n)>>(uint(e)%64))&d | int64(uint64(n)>>(uint(c)%64))))) * as
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_rotl(V<<(uint(c)%64)|V&d<<(uint(e)%64)|(V&f<<(uint(g)%64)|V&h<<(uint(i)%64))|(int64(uint64(V)>>(uint(i)%64))&h|int64(uint64(V)>>(uint(g)%64))&f|(int64(uint64(V)>>(uint(e)%64))&d|int64(uint64(V)>>(uint(c)%64))))^n*at, n)
	G = ar ^ bb
	W = (G<<(uint(c)%64) | G&d<<(uint(e)%64) | (G&f<<(uint(g)%64) | G&h<<(uint(i)%64)) | (int64(uint64(G)>>(uint(i)%64))&h | int64(uint64(G)>>(uint(g)%64))&f | (int64(uint64(G)>>(uint(e)%64))&d | int64(uint64(G)>>(uint(c)%64))))) * x
	H = bc ^ (G*y ^ (W<<(uint(c)%64) | W&d<<(uint(e)%64) | (W&f<<(uint(g)%64) | W&h<<(uint(i)%64)) | (int64(uint64(W)>>(uint(i)%64))&h | int64(uint64(W)>>(uint(g)%64))&f | (int64(uint64(W)>>(uint(e)%64))&d | int64(uint64(W)>>(uint(c)%64))))))
	X = (H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))) * x
	o = X<<(uint(c)%64) | X&d<<(uint(e)%64) | (X&f<<(uint(g)%64) | X&h<<(uint(i)%64)) | (int64(uint64(X)>>(uint(i)%64))&h | int64(uint64(X)>>(uint(g)%64))&f | (int64(uint64(X)>>(uint(e)%64))&d | int64(uint64(X)>>(uint(c)%64)))) ^ H*y
	Y = (o<<(uint(c)%64) | o&d<<(uint(e)%64) | (o&f<<(uint(g)%64) | o&h<<(uint(i)%64)) | (int64(uint64(o)>>(uint(i)%64))&h | int64(uint64(o)>>(uint(g)%64))&f | (int64(uint64(o)>>(uint(e)%64))&d | int64(uint64(o)>>(uint(c)%64))))) * as
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_rotl(Y<<(uint(c)%64)|Y&d<<(uint(e)%64)|(Y&f<<(uint(g)%64)|Y&h<<(uint(i)%64))|(int64(uint64(Y)>>(uint(i)%64))&h|int64(uint64(Y)>>(uint(g)%64))&f|(int64(uint64(Y)>>(uint(e)%64))&d|int64(uint64(Y)>>(uint(c)%64))))^o*at, o)
	Fn293(m, b+48, 4, bs)
	a = m.M
	bL = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = bQ
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aI {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aI + 1
q:
	ac = Fn365(m, l1)
	a = m.M
	an = aA
c:
	Fn297(m, b+48, ac)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	switch bA {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	av = m.G1
	bB = m.G0
	j = bB - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 206343
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = av + 525636
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 96
	aJ = m.G2
	be = 32
	aK = 8
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(aJ+28)<<(uint(be)%64) | base.I64_extend_i32_u(j+aK)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(aJ+aK)<<(uint(be)%64) | base.I64_extend_i32_u(j)
	bC = m.G1
	Fn217(m, bC+3518, j+16, av+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
t:
	Fn2748(m, 48, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn484(m, b+48, ad)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bD != 0 {
		goto n
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ak = aj ^ base.I64_extend_i32_u(aw)
	p = 56
	q = 65280
	r = 40
	s = 16711680
	t = 24
	u = 4278190080
	v = 8
	Z = (ak<<(uint(p)%64) | ak&q<<(uint(r)%64) | (ak&s<<(uint(t)%64) | ak&u<<(uint(v)%64)) | (int64(uint64(aj)>>(uint(v)%64))&u | int64(uint64(aj)>>(uint(t)%64))&s | (int64(uint64(aj)>>(uint(r)%64))&q | int64(uint64(aj)>>(uint(p)%64))))) * -6364136223846793006
	w = Z<<(uint(p)%64) | Z&q<<(uint(r)%64) | (Z&s<<(uint(t)%64) | Z&u<<(uint(v)%64)) | (int64(uint64(Z)>>(uint(v)%64))&u | int64(uint64(Z)>>(uint(t)%64))&s | (int64(uint64(Z)>>(uint(r)%64))&q | int64(uint64(Z)>>(uint(p)%64)))) ^ ak*3278503208170049880
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aa = (w<<(uint(p)%64) | w&q<<(uint(r)%64) | (w&s<<(uint(t)%64) | w&u<<(uint(v)%64)) | (int64(uint64(w)>>(uint(v)%64))&u | int64(uint64(w)>>(uint(t)%64))&s | (int64(uint64(w)>>(uint(r)%64))&q | int64(uint64(w)>>(uint(p)%64))))) * (I ^ -1)
	bf = base.I64_rotl(aa<<(uint(p)%64)|aa&q<<(uint(r)%64)|(aa&s<<(uint(t)%64)|aa&u<<(uint(v)%64))|(int64(uint64(aa)>>(uint(v)%64))&u|int64(uint64(aa)>>(uint(t)%64))&s|(int64(uint64(aa)>>(uint(r)%64))&q|int64(uint64(aa)>>(uint(p)%64))))^w*(I<<(uint(p)%64)|I&q<<(uint(r)%64)|(I&s<<(uint(t)%64)|I&u<<(uint(v)%64))|(int64(uint64(I)>>(uint(v)%64))&u|int64(uint64(I)>>(uint(t)%64))&s|(int64(uint64(I)>>(uint(r)%64))&q|int64(uint64(I)>>(uint(p)%64))))), w)
	bE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bE != 0 {
		goto u
	}
	bF = Fn1141(m, b, b+16)
	a = m.M
u:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = int64(uint64(bf) >> 25)
	aN = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	af = ae & base.I32_wrap_i64(bf)
	aO = aN
	aP = aN
	ao = an
v:
	ay = *(*int64)(unsafe.Add(a, uint32(K+af)))
	bh = ay ^ bg&127*72340172838076673
	al = (bh ^ -1) & (bh + -72340172838076673) & -9187201950435737472
w:
	if al == 0 {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(al)))>>3)+af)&ae<<2+-4)))
	if aw != bG {
		al = (al + -1) & al
		goto w
	}
	aq = ao
y:
	aV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aV {
		an = aq
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aW
	if aW != 0 {
		an = aq
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	an = aq
	goto c
s:
	aL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
h:
	J = m.Env.Malloc(m, int32(48))
	a = m.M
	if J == 0 {
		goto t
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(J)+40)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(J))) = b0
	a5 = J
	goto d
i:
	aZ = aP + 8
	af = (aZ + af) & ae
	aO = aX
	aP = aZ
	ao = aY
	goto v
z:
	aX = 0
	aY = ao
	goto i
x:
	az = ay & -9187201950435737472
	if aO == 1 {
		ap = ao
		goto A
	}
	if az == 0 {
		goto z
	}
	ap = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(az)))>>3) + af) & ae
A:
	if az&(ay<<1) == 0 {
		aX = 1
		aY = ap
		goto i
	}
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(K+ap))))
	if aQ < 0 {
		aS = aQ
		ag = ap
		goto B
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(K)))
	aR = int32(uint32(base.I32_wrap_i64(base.I64_ctz(b1&-9187201950435737472))) >> 3)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(K+aR))))
	aS = bH
	ag = aR
B:
	aT = base.I32_wrap_i64(bg) & 127
	*(*uint8)(unsafe.Add(a, uint32(K+ag))) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(K+(ag+-8)&ae+8))) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(K-ag<<2+-4))) = aw
	bI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI + aU
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bJ - aS&aU
	aq = ag
	goto y
}
func Fn1159(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aG, bl, b, af, bm, aH, bn, bo, bp, bq, aI, br, aJ, ao, bs, aK int32
	var aL, bt, bu, bv, aM, bw, aA, bx, by, bz, aN, bA, ac, bB, bC, aB int32
	var aO, ap, ad, aq, bD, aC, bE, k, aP, aQ, bF, ae, ar, as, bG, bH int32
	var bI, bJ, bK, at, aR, bL, aS, j, bM, aT, aU, K, aV, aW, aX, aY int32
	var aD, aZ, bN, bO, bP, ag, a0, L, ah, a1, a2, au, bQ, av, a3, a4 int32
	var bR, a5, ai, a6, bS, a7, bT, aw, a8, a9, ba, bb, bc int32
	var aj, ak, c, d, e, f, g, h, i, y, N, z, ax, bd, A, O int64
	var be, B, P, l, C, ay, Q, az, bf, D, R, bg, E, S, n, T int64
	var F, U, G, V, o, W, H, X, I, Y, p, Z, bU, bV, bW, bX int64
	var bY, bZ, b0, b1, b2, b3, bh, b4, b5, b6, b7, b8, b9, ca, cb, cc int64
	var cd, ce, cf, cg, ch, al, am, q, r, s, t, u, v, w, aa, x int64
	var J, ab, bi, bj, aE, bk, an, aF, ci int64
	_ = bP
	aG = 0
	bl = m.G0
	b = bl - 176
	m.G0 = b
	if l1 == aG {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = m.G15
	if af == bm {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bn = m.G22
	if aH == bn {
		goto c
	}
	bo = m.G22
	bp = m.Env.PyType_IsSubtype(m, aH, bo)
	a = m.M
	if bp != 0 {
		goto c
	}
	bq = m.G22
	aI = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < aI {
		goto k
	}
	br = m.G22
	*(*int32)(unsafe.Add(a, uint32(br))) = aI + 1
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aJ {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aJ + 1
l:
	ao = m.Env.Malloc(m, int32(8))
	a = m.M
	if ao == 0 {
		goto m
	}
	bs = m.G22
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(ao))) = af
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ao
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bt + 526564
a:
	m.G0 = b + 176
	return
m:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[50])))
	if aM != 0 {
		aA = aM
		goto n
	}
	bw = Fn267(m)
	a = m.M
	aA = bw
n:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aA)))
	aN = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[51])))
	if aN != 0 {
		ac = aN
		goto o
	}
	bA = Fn268(m)
	a = m.M
	ac = bA
o:
	bB = *(*int32)(unsafe.Add(a, uint32(by)+12))
	bC = m.T0[bB].(func(*base.Module, int32) int32)(m, bz)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(ac+8)))
	ak = aj ^ base.I64_extend_i32_u(bC)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	y = -6364136223846793006
	N = (ak<<(uint(c)%64) | ak&d<<(uint(e)%64) | (ak&f<<(uint(g)%64) | ak&h<<(uint(i)%64)) | (int64(uint64(aj)>>(uint(i)%64))&h | int64(uint64(aj)>>(uint(g)%64))&f | (int64(uint64(aj)>>(uint(e)%64))&d | int64(uint64(aj)>>(uint(c)%64))))) * y
	z = 3278503208170049880
	ax = N<<(uint(c)%64) | N&d<<(uint(e)%64) | (N&f<<(uint(g)%64) | N&h<<(uint(i)%64)) | (int64(uint64(N)>>(uint(i)%64))&h | int64(uint64(N)>>(uint(g)%64))&f | (int64(uint64(N)>>(uint(e)%64))&d | int64(uint64(N)>>(uint(c)%64)))) ^ ak*z
	bd = *(*int64)(unsafe.Add(a, uint32(ac)+56))
	A = ax ^ bd
	O = (A<<(uint(c)%64) | A&d<<(uint(e)%64) | (A&f<<(uint(g)%64) | A&h<<(uint(i)%64)) | (int64(uint64(A)>>(uint(i)%64))&h | int64(uint64(A)>>(uint(g)%64))&f | (int64(uint64(A)>>(uint(e)%64))&d | int64(uint64(A)>>(uint(c)%64))))) * y
	be = *(*int64)(unsafe.Add(a, uint32(ac)+32))
	B = A*z ^ (O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64))))) ^ be
	P = (B<<(uint(c)%64) | B&d<<(uint(e)%64) | (B&f<<(uint(g)%64) | B&h<<(uint(i)%64)) | (int64(uint64(B)>>(uint(i)%64))&h | int64(uint64(B)>>(uint(g)%64))&f | (int64(uint64(B)>>(uint(e)%64))&d | int64(uint64(B)>>(uint(c)%64))))) * y
	l = P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64)))) ^ B*z
	C = *(*int64)(unsafe.Add(a, uint32(ac)))
	ay = C ^ -1
	Q = (l<<(uint(c)%64) | l&d<<(uint(e)%64) | (l&f<<(uint(g)%64) | l&h<<(uint(i)%64)) | (int64(uint64(l)>>(uint(i)%64))&h | int64(uint64(l)>>(uint(g)%64))&f | (int64(uint64(l)>>(uint(e)%64))&d | int64(uint64(l)>>(uint(c)%64))))) * ay
	az = C<<(uint(c)%64) | C&d<<(uint(e)%64) | (C&f<<(uint(g)%64) | C&h<<(uint(i)%64)) | (int64(uint64(C)>>(uint(i)%64))&h | int64(uint64(C)>>(uint(g)%64))&f | (int64(uint64(C)>>(uint(e)%64))&d | int64(uint64(C)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_rotl(Q<<(uint(c)%64)|Q&d<<(uint(e)%64)|(Q&f<<(uint(g)%64)|Q&h<<(uint(i)%64))|(int64(uint64(Q)>>(uint(i)%64))&h|int64(uint64(Q)>>(uint(g)%64))&f|(int64(uint64(Q)>>(uint(e)%64))&d|int64(uint64(Q)>>(uint(c)%64))))^l*az, l)
	bf = *(*int64)(unsafe.Add(a, uint32(ac)+48))
	D = ax ^ bf
	R = (D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64))))) * y
	bg = *(*int64)(unsafe.Add(a, uint32(ac)+40))
	E = D*z ^ (R<<(uint(c)%64) | R&d<<(uint(e)%64) | (R&f<<(uint(g)%64) | R&h<<(uint(i)%64)) | (int64(uint64(R)>>(uint(i)%64))&h | int64(uint64(R)>>(uint(g)%64))&f | (int64(uint64(R)>>(uint(e)%64))&d | int64(uint64(R)>>(uint(c)%64))))) ^ bg
	S = (E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))) * y
	n = S<<(uint(c)%64) | S&d<<(uint(e)%64) | (S&f<<(uint(g)%64) | S&h<<(uint(i)%64)) | (int64(uint64(S)>>(uint(i)%64))&h | int64(uint64(S)>>(uint(g)%64))&f | (int64(uint64(S)>>(uint(e)%64))&d | int64(uint64(S)>>(uint(c)%64)))) ^ E*z
	T = (n<<(uint(c)%64) | n&d<<(uint(e)%64) | (n&f<<(uint(g)%64) | n&h<<(uint(i)%64)) | (int64(uint64(n)>>(uint(i)%64))&h | int64(uint64(n)>>(uint(g)%64))&f | (int64(uint64(n)>>(uint(e)%64))&d | int64(uint64(n)>>(uint(c)%64))))) * ay
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_rotl(T<<(uint(c)%64)|T&d<<(uint(e)%64)|(T&f<<(uint(g)%64)|T&h<<(uint(i)%64))|(int64(uint64(T)>>(uint(i)%64))&h|int64(uint64(T)>>(uint(g)%64))&f|(int64(uint64(T)>>(uint(e)%64))&d|int64(uint64(T)>>(uint(c)%64))))^n*az, n)
	F = ax ^ bg
	U = (F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64))))) * y
	G = bd ^ (F*z ^ (U<<(uint(c)%64) | U&d<<(uint(e)%64) | (U&f<<(uint(g)%64) | U&h<<(uint(i)%64)) | (int64(uint64(U)>>(uint(i)%64))&h | int64(uint64(U)>>(uint(g)%64))&f | (int64(uint64(U)>>(uint(e)%64))&d | int64(uint64(U)>>(uint(c)%64))))))
	V = (G<<(uint(c)%64) | G&d<<(uint(e)%64) | (G&f<<(uint(g)%64) | G&h<<(uint(i)%64)) | (int64(uint64(G)>>(uint(i)%64))&h | int64(uint64(G)>>(uint(g)%64))&f | (int64(uint64(G)>>(uint(e)%64))&d | int64(uint64(G)>>(uint(c)%64))))) * y
	o = V<<(uint(c)%64) | V&d<<(uint(e)%64) | (V&f<<(uint(g)%64) | V&h<<(uint(i)%64)) | (int64(uint64(V)>>(uint(i)%64))&h | int64(uint64(V)>>(uint(g)%64))&f | (int64(uint64(V)>>(uint(e)%64))&d | int64(uint64(V)>>(uint(c)%64)))) ^ G*z
	W = (o<<(uint(c)%64) | o&d<<(uint(e)%64) | (o&f<<(uint(g)%64) | o&h<<(uint(i)%64)) | (int64(uint64(o)>>(uint(i)%64))&h | int64(uint64(o)>>(uint(g)%64))&f | (int64(uint64(o)>>(uint(e)%64))&d | int64(uint64(o)>>(uint(c)%64))))) * ay
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_rotl(W<<(uint(c)%64)|W&d<<(uint(e)%64)|(W&f<<(uint(g)%64)|W&h<<(uint(i)%64))|(int64(uint64(W)>>(uint(i)%64))&h|int64(uint64(W)>>(uint(g)%64))&f|(int64(uint64(W)>>(uint(e)%64))&d|int64(uint64(W)>>(uint(c)%64))))^o*az, o)
	H = ax ^ be
	X = (H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))) * y
	I = bf ^ (H*z ^ (X<<(uint(c)%64) | X&d<<(uint(e)%64) | (X&f<<(uint(g)%64) | X&h<<(uint(i)%64)) | (int64(uint64(X)>>(uint(i)%64))&h | int64(uint64(X)>>(uint(g)%64))&f | (int64(uint64(X)>>(uint(e)%64))&d | int64(uint64(X)>>(uint(c)%64))))))
	Y = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * y
	p = Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64)))) ^ I*z
	Z = (p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))) * ay
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_rotl(Z<<(uint(c)%64)|Z&d<<(uint(e)%64)|(Z&f<<(uint(g)%64)|Z&h<<(uint(i)%64))|(int64(uint64(Z)>>(uint(i)%64))&h|int64(uint64(Z)>>(uint(g)%64))&f|(int64(uint64(Z)>>(uint(e)%64))&d|int64(uint64(Z)>>(uint(c)%64))))^p*az, p)
	Fn293(m, b+48, 4, bv)
	a = m.M
	bU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aO {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aO + 1
p:
	ap = b + 136
	ad = Fn365(m, aB)
	a = m.M
	aq = aG
b:
	Fn297(m, b+48, ad)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	switch bD {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	aC = m.G1
	bE = m.G0
	k = bE - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(k))) = aC + 206343
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aC + 525636
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 96
	aP = m.G2
	bh = 32
	aQ = 8
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(aP+28)<<(uint(bh)%64) | base.I64_extend_i32_u(k+aQ)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(aP+aQ)<<(uint(bh)%64) | base.I64_extend_i32_u(k)
	bF = m.G1
	Fn217(m, bF+3518, k+16, aC+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
s:
	Fn193(m, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2748(m, 48, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	al = *(*int64)(unsafe.Add(a, uint32(b)+24))
	am = al ^ base.I64_extend_i32_u(ar)
	q = 56
	r = 65280
	s = 40
	t = 16711680
	u = 24
	v = 4278190080
	w = 8
	aa = (am<<(uint(q)%64) | am&r<<(uint(s)%64) | (am&t<<(uint(u)%64) | am&v<<(uint(w)%64)) | (int64(uint64(al)>>(uint(w)%64))&v | int64(uint64(al)>>(uint(u)%64))&t | (int64(uint64(al)>>(uint(s)%64))&r | int64(uint64(al)>>(uint(q)%64))))) * -6364136223846793006
	x = aa<<(uint(q)%64) | aa&r<<(uint(s)%64) | (aa&t<<(uint(u)%64) | aa&v<<(uint(w)%64)) | (int64(uint64(aa)>>(uint(w)%64))&v | int64(uint64(aa)>>(uint(u)%64))&t | (int64(uint64(aa)>>(uint(s)%64))&r | int64(uint64(aa)>>(uint(q)%64)))) ^ am*3278503208170049880
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ab = (x<<(uint(q)%64) | x&r<<(uint(s)%64) | (x&t<<(uint(u)%64) | x&v<<(uint(w)%64)) | (int64(uint64(x)>>(uint(w)%64))&v | int64(uint64(x)>>(uint(u)%64))&t | (int64(uint64(x)>>(uint(s)%64))&r | int64(uint64(x)>>(uint(q)%64))))) * (J ^ -1)
	bi = base.I64_rotl(ab<<(uint(q)%64)|ab&r<<(uint(s)%64)|(ab&t<<(uint(u)%64)|ab&v<<(uint(w)%64))|(int64(uint64(ab)>>(uint(w)%64))&v|int64(uint64(ab)>>(uint(u)%64))&t|(int64(uint64(ab)>>(uint(s)%64))&r|int64(uint64(ab)>>(uint(q)%64))))^x*(J<<(uint(q)%64)|J&r<<(uint(s)%64)|(J&t<<(uint(u)%64)|J&v<<(uint(w)%64))|(int64(uint64(J)>>(uint(w)%64))&v|int64(uint64(J)>>(uint(u)%64))&t|(int64(uint64(J)>>(uint(s)%64))&r|int64(uint64(J)>>(uint(q)%64))))), x)
	bO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bO != 0 {
		goto v
	}
	bP = Fn1141(m, b, b+16)
	a = m.M
v:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bj = int64(uint64(bi) >> 25)
	a0 = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = ag & base.I32_wrap_i64(bi)
	a1 = a0
	a2 = a0
	au = aq
w:
	aE = *(*int64)(unsafe.Add(a, uint32(L+ah)))
	bk = aE ^ bj&127*72340172838076673
	an = (bk ^ -1) & (bk + -72340172838076673) & -9187201950435737472
x:
	if an == 0 {
		goto y
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(L-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(an)))>>3)+ah)&ag<<2+-4)))
	if ar != bQ {
		an = (an + -1) & an
		goto x
	}
	aw = au
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a8 {
		aq = aw
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = a9
	if a9 != 0 {
		aq = aw
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aq = aw
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ce = *(*int64)(unsafe.Add(a, uint32(ap)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ch
	aV = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aV {
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aW
	if aW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
e:
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
f:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aD == 0 {
		goto a
	}
	aZ = aD << 2 & -8
	if aZ+aD == -17 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	m.Env.Free(m, bN-aZ+-8)
	a = m.M
	goto a
A:
	Fn189(m, b+136)
	a = m.M
	goto d
r:
	aT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
g:
	K = m.Env.Malloc(m, int32(48))
	a = m.M
	if K == 0 {
		goto t
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(K)+40)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(K))) = cd
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
q:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ar = m.Env.PyObject_Hash(m, ae)
	a = m.M
	if ar != -1 {
		goto u
	}
	as = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if as == 0 {
		goto A
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[40])))
	if bI == 2 {
		goto B
	}
	Fn187(m, b+175)
	a = m.M
B:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[41])))
	if bH == bK {
		goto s
	}
	at = b + 136
	aR = 0
	bL = m.G0
	aS = 48
	j = bL - aS
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = as
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(aR)
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+47)) = uint8(bM)
	Fn3039(m, j+36, j+47)
	a = m.M
	b4 = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(at))) = b7
	m.G0 = j + aS
	goto d
h:
	bc = a2 + 8
	ah = (bc + ah) & ag
	a1 = ba
	a2 = bc
	au = bb
	goto w
C:
	ba = 0
	bb = au
	goto h
y:
	aF = aE & -9187201950435737472
	if a1 == 1 {
		av = au
		goto D
	}
	if aF == 0 {
		goto C
	}
	av = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aF)))>>3) + ah) & ag
D:
	if aF&(aE<<1) == 0 {
		ba = 1
		bb = av
		goto h
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(L+av))))
	if a3 < 0 {
		a5 = a3
		ai = av
		goto E
	}
	ci = *(*int64)(unsafe.Add(a, uint32(L)))
	a4 = int32(uint32(base.I32_wrap_i64(base.I64_ctz(ci&-9187201950435737472))) >> 3)
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(L+a4))))
	a5 = bR
	ai = a4
E:
	a6 = base.I32_wrap_i64(bj) & 127
	*(*uint8)(unsafe.Add(a, uint32(L+ai))) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(L+(ai+-8)&ag+8))) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(L-ai<<2+-4))) = ar
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bS + a7
	bT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT - a5&a7
	aw = ai
	goto z
}
func Fn1332(m *base.Module, l0 int32) int32 {
	a := m.M
	var bp, cI, c, bq, cJ, cK, bK, cL, cM, bL, cN, br, cO, cP, cQ, bM int32
	var cR, ah, bN, cS, cT, aU, bs, bt, bO, bu, bv, bw, b, bP, cU, cV int32
	var bQ, k, l, bR, bS, a7, bT, bU, bV, cW, cX, aV, bW, N, aW, bX int32
	var bY, aX, bx, cY, cZ, c0, a8, bZ, b0, c1, b1, aY, b2, a9, aj, c2 int32
	var c3, b3, c4, n, c5, b4, b5, b6, by, c6, o, b7, b8, c7, ba, b9 int32
	var ca, bz, aZ, bA, cb, bB, bC, cc, cd, bD, ce, cf, bE, cg, ch, bF int32
	var c8, c9, ci, cj, ak int32
	var da, db, a0, a1, d, e, f, g, h, i, j, u, O, v, bb, ck int64
	var w, P, cl, x, Q, p, y, bc, R, bd, cm, z, S, cn, A, T int64
	var q, U, B, V, C, W, r, X, D, Y, E, Z, s, aa, co, cp int64
	var cq, dc, dd, de, df, cr, dg, dh, di, dj, dk, dl, cs, dm, dn, bG int64
	var ct, cu, do, dp, dq, dr, be, bf, a2, a3, al, am, an, ao, ap, aq int64
	var ar, a4, a5, ab, ds, dt, du, F, as, at, au, av, aw, ax, ay, dv int64
	var dw, G, ac, dx, cv, dy, H, az, aA, aB, aC, aD, aE, aF, cw, dz int64
	var I, ad, cx, cy, dA, J, aG, aH, aI, aJ, aK, aL, aM, dB, K, ae int64
	var cz, ai, a6, bg, bh, bi, bj, bk, bl, bm, af, L, aN, aO, aP, aQ int64
	var aR, aS, aT, t, ag, cA, cB, bH, cC, cD, bn, cE, bI, dC, dD, dE int64
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var dV, dW, cF, dX, dY, dZ, d0, d1, d2, d3, bJ, d4, cG, cH, bo, d5 int64
	var d6, d7, d8, d9, ea int64
	_ = cX
	bp = 0
	cI = m.G0
	c = cI - 224
	m.G0 = c
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp
	cJ = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	m.Env.PyEval_RestoreThread(m, cK)
	a = m.M
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[25]))) = cJ
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[52]))))
	if cL == bp {
		goto g
	}
	Fn186(m)
	a = m.M
g:
	cM = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[50])))
	if bL != 0 {
		br = bL
		goto h
	}
	cN = Fn267(m)
	a = m.M
	br = cN
h:
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(br)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(br)))
	bM = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[51])))
	if bM != 0 {
		ah = bM
		goto i
	}
	cR = Fn268(m)
	a = m.M
	ah = cR
i:
	bN = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, cQ)
	a = m.M
	da = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = da
	db = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = db
	a0 = *(*int64)(unsafe.Add(a, uint32(ah+8)))
	a1 = a0 ^ base.I64_extend_i32_u(cT)
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	i = 4278190080
	j = 8
	u = -6364136223846793006
	O = (a1<<(uint(d)%64) | a1&e<<(uint(f)%64) | (a1&g<<(uint(h)%64) | a1&i<<(uint(j)%64)) | (int64(uint64(a0)>>(uint(j)%64))&i | int64(uint64(a0)>>(uint(h)%64))&g | (int64(uint64(a0)>>(uint(f)%64))&e | int64(uint64(a0)>>(uint(d)%64))))) * u
	v = 3278503208170049880
	bb = O<<(uint(d)%64) | O&e<<(uint(f)%64) | (O&g<<(uint(h)%64) | O&i<<(uint(j)%64)) | (int64(uint64(O)>>(uint(j)%64))&i | int64(uint64(O)>>(uint(h)%64))&g | (int64(uint64(O)>>(uint(f)%64))&e | int64(uint64(O)>>(uint(d)%64)))) ^ a1*v
	ck = *(*int64)(unsafe.Add(a, uint32(ah)+56))
	w = bb ^ ck
	P = (w<<(uint(d)%64) | w&e<<(uint(f)%64) | (w&g<<(uint(h)%64) | w&i<<(uint(j)%64)) | (int64(uint64(w)>>(uint(j)%64))&i | int64(uint64(w)>>(uint(h)%64))&g | (int64(uint64(w)>>(uint(f)%64))&e | int64(uint64(w)>>(uint(d)%64))))) * u
	cl = *(*int64)(unsafe.Add(a, uint32(ah)+32))
	x = w*v ^ (P<<(uint(d)%64) | P&e<<(uint(f)%64) | (P&g<<(uint(h)%64) | P&i<<(uint(j)%64)) | (int64(uint64(P)>>(uint(j)%64))&i | int64(uint64(P)>>(uint(h)%64))&g | (int64(uint64(P)>>(uint(f)%64))&e | int64(uint64(P)>>(uint(d)%64))))) ^ cl
	Q = (x<<(uint(d)%64) | x&e<<(uint(f)%64) | (x&g<<(uint(h)%64) | x&i<<(uint(j)%64)) | (int64(uint64(x)>>(uint(j)%64))&i | int64(uint64(x)>>(uint(h)%64))&g | (int64(uint64(x)>>(uint(f)%64))&e | int64(uint64(x)>>(uint(d)%64))))) * u
	p = Q<<(uint(d)%64) | Q&e<<(uint(f)%64) | (Q&g<<(uint(h)%64) | Q&i<<(uint(j)%64)) | (int64(uint64(Q)>>(uint(j)%64))&i | int64(uint64(Q)>>(uint(h)%64))&g | (int64(uint64(Q)>>(uint(f)%64))&e | int64(uint64(Q)>>(uint(d)%64)))) ^ x*v
	y = *(*int64)(unsafe.Add(a, uint32(ah)))
	bc = y ^ -1
	R = (p<<(uint(d)%64) | p&e<<(uint(f)%64) | (p&g<<(uint(h)%64) | p&i<<(uint(j)%64)) | (int64(uint64(p)>>(uint(j)%64))&i | int64(uint64(p)>>(uint(h)%64))&g | (int64(uint64(p)>>(uint(f)%64))&e | int64(uint64(p)>>(uint(d)%64))))) * bc
	bd = y<<(uint(d)%64) | y&e<<(uint(f)%64) | (y&g<<(uint(h)%64) | y&i<<(uint(j)%64)) | (int64(uint64(y)>>(uint(j)%64))&i | int64(uint64(y)>>(uint(h)%64))&g | (int64(uint64(y)>>(uint(f)%64))&e | int64(uint64(y)>>(uint(d)%64))))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = base.I64_rotl(R<<(uint(d)%64)|R&e<<(uint(f)%64)|(R&g<<(uint(h)%64)|R&i<<(uint(j)%64))|(int64(uint64(R)>>(uint(j)%64))&i|int64(uint64(R)>>(uint(h)%64))&g|(int64(uint64(R)>>(uint(f)%64))&e|int64(uint64(R)>>(uint(d)%64))))^p*bd, p)
	cm = *(*int64)(unsafe.Add(a, uint32(ah)+48))
	z = bb ^ cm
	S = (z<<(uint(d)%64) | z&e<<(uint(f)%64) | (z&g<<(uint(h)%64) | z&i<<(uint(j)%64)) | (int64(uint64(z)>>(uint(j)%64))&i | int64(uint64(z)>>(uint(h)%64))&g | (int64(uint64(z)>>(uint(f)%64))&e | int64(uint64(z)>>(uint(d)%64))))) * u
	cn = *(*int64)(unsafe.Add(a, uint32(ah)+40))
	A = z*v ^ (S<<(uint(d)%64) | S&e<<(uint(f)%64) | (S&g<<(uint(h)%64) | S&i<<(uint(j)%64)) | (int64(uint64(S)>>(uint(j)%64))&i | int64(uint64(S)>>(uint(h)%64))&g | (int64(uint64(S)>>(uint(f)%64))&e | int64(uint64(S)>>(uint(d)%64))))) ^ cn
	T = (A<<(uint(d)%64) | A&e<<(uint(f)%64) | (A&g<<(uint(h)%64) | A&i<<(uint(j)%64)) | (int64(uint64(A)>>(uint(j)%64))&i | int64(uint64(A)>>(uint(h)%64))&g | (int64(uint64(A)>>(uint(f)%64))&e | int64(uint64(A)>>(uint(d)%64))))) * u
	q = T<<(uint(d)%64) | T&e<<(uint(f)%64) | (T&g<<(uint(h)%64) | T&i<<(uint(j)%64)) | (int64(uint64(T)>>(uint(j)%64))&i | int64(uint64(T)>>(uint(h)%64))&g | (int64(uint64(T)>>(uint(f)%64))&e | int64(uint64(T)>>(uint(d)%64)))) ^ A*v
	U = (q<<(uint(d)%64) | q&e<<(uint(f)%64) | (q&g<<(uint(h)%64) | q&i<<(uint(j)%64)) | (int64(uint64(q)>>(uint(j)%64))&i | int64(uint64(q)>>(uint(h)%64))&g | (int64(uint64(q)>>(uint(f)%64))&e | int64(uint64(q)>>(uint(d)%64))))) * bc
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = base.I64_rotl(U<<(uint(d)%64)|U&e<<(uint(f)%64)|(U&g<<(uint(h)%64)|U&i<<(uint(j)%64))|(int64(uint64(U)>>(uint(j)%64))&i|int64(uint64(U)>>(uint(h)%64))&g|(int64(uint64(U)>>(uint(f)%64))&e|int64(uint64(U)>>(uint(d)%64))))^q*bd, q)
	B = bb ^ cn
	V = (B<<(uint(d)%64) | B&e<<(uint(f)%64) | (B&g<<(uint(h)%64) | B&i<<(uint(j)%64)) | (int64(uint64(B)>>(uint(j)%64))&i | int64(uint64(B)>>(uint(h)%64))&g | (int64(uint64(B)>>(uint(f)%64))&e | int64(uint64(B)>>(uint(d)%64))))) * u
	C = ck ^ (B*v ^ (V<<(uint(d)%64) | V&e<<(uint(f)%64) | (V&g<<(uint(h)%64) | V&i<<(uint(j)%64)) | (int64(uint64(V)>>(uint(j)%64))&i | int64(uint64(V)>>(uint(h)%64))&g | (int64(uint64(V)>>(uint(f)%64))&e | int64(uint64(V)>>(uint(d)%64))))))
	W = (C<<(uint(d)%64) | C&e<<(uint(f)%64) | (C&g<<(uint(h)%64) | C&i<<(uint(j)%64)) | (int64(uint64(C)>>(uint(j)%64))&i | int64(uint64(C)>>(uint(h)%64))&g | (int64(uint64(C)>>(uint(f)%64))&e | int64(uint64(C)>>(uint(d)%64))))) * u
	r = W<<(uint(d)%64) | W&e<<(uint(f)%64) | (W&g<<(uint(h)%64) | W&i<<(uint(j)%64)) | (int64(uint64(W)>>(uint(j)%64))&i | int64(uint64(W)>>(uint(h)%64))&g | (int64(uint64(W)>>(uint(f)%64))&e | int64(uint64(W)>>(uint(d)%64)))) ^ C*v
	X = (r<<(uint(d)%64) | r&e<<(uint(f)%64) | (r&g<<(uint(h)%64) | r&i<<(uint(j)%64)) | (int64(uint64(r)>>(uint(j)%64))&i | int64(uint64(r)>>(uint(h)%64))&g | (int64(uint64(r)>>(uint(f)%64))&e | int64(uint64(r)>>(uint(d)%64))))) * bc
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_rotl(X<<(uint(d)%64)|X&e<<(uint(f)%64)|(X&g<<(uint(h)%64)|X&i<<(uint(j)%64))|(int64(uint64(X)>>(uint(j)%64))&i|int64(uint64(X)>>(uint(h)%64))&g|(int64(uint64(X)>>(uint(f)%64))&e|int64(uint64(X)>>(uint(d)%64))))^r*bd, r)
	D = bb ^ cl
	Y = (D<<(uint(d)%64) | D&e<<(uint(f)%64) | (D&g<<(uint(h)%64) | D&i<<(uint(j)%64)) | (int64(uint64(D)>>(uint(j)%64))&i | int64(uint64(D)>>(uint(h)%64))&g | (int64(uint64(D)>>(uint(f)%64))&e | int64(uint64(D)>>(uint(d)%64))))) * u
	E = cm ^ (D*v ^ (Y<<(uint(d)%64) | Y&e<<(uint(f)%64) | (Y&g<<(uint(h)%64) | Y&i<<(uint(j)%64)) | (int64(uint64(Y)>>(uint(j)%64))&i | int64(uint64(Y)>>(uint(h)%64))&g | (int64(uint64(Y)>>(uint(f)%64))&e | int64(uint64(Y)>>(uint(d)%64))))))
	Z = (E<<(uint(d)%64) | E&e<<(uint(f)%64) | (E&g<<(uint(h)%64) | E&i<<(uint(j)%64)) | (int64(uint64(E)>>(uint(j)%64))&i | int64(uint64(E)>>(uint(h)%64))&g | (int64(uint64(E)>>(uint(f)%64))&e | int64(uint64(E)>>(uint(d)%64))))) * u
	s = Z<<(uint(d)%64) | Z&e<<(uint(f)%64) | (Z&g<<(uint(h)%64) | Z&i<<(uint(j)%64)) | (int64(uint64(Z)>>(uint(j)%64))&i | int64(uint64(Z)>>(uint(h)%64))&g | (int64(uint64(Z)>>(uint(f)%64))&e | int64(uint64(Z)>>(uint(d)%64)))) ^ E*v
	aa = (s<<(uint(d)%64) | s&e<<(uint(f)%64) | (s&g<<(uint(h)%64) | s&i<<(uint(j)%64)) | (int64(uint64(s)>>(uint(j)%64))&i | int64(uint64(s)>>(uint(h)%64))&g | (int64(uint64(s)>>(uint(f)%64))&e | int64(uint64(s)>>(uint(d)%64))))) * bc
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = base.I64_rotl(aa<<(uint(d)%64)|aa&e<<(uint(f)%64)|(aa&g<<(uint(h)%64)|aa&i<<(uint(j)%64))|(int64(uint64(aa)>>(uint(j)%64))&i|int64(uint64(aa)>>(uint(h)%64))&g|(int64(uint64(aa)>>(uint(f)%64))&e|int64(uint64(aa)>>(uint(d)%64))))^s*bd, s)
	aU = c + 4
	bt = 1
	bu = 0
	bw = bp
	bs = bt
	bO = bu
	bv = bw
j:
	b = c + 96
	switch bO {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8:
		goto s
	case 9:
		goto t
	case 10:
		goto u
	case 11:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	case 14:
		goto y
	case 15:
		goto z
	case 16:
		goto A
	case 17:
		goto B
	case 18:
		goto C
	case 19:
		goto D
	case 20:
		goto E
	case 21:
		goto F
	case 22:
		goto G
	case 23:
		goto H
	case 24:
		goto I
	case 25:
		goto J
	case 26:
		goto K
	case 27:
		goto L
	case 28:
		goto M
	case 29:
		goto N
	case 30:
		goto O
	case 31:
		goto P
	case 32:
		goto Q
	case 33:
		goto R
	case 34:
		goto S
	case 35:
		goto T
	case 36:
		goto U
	case 37:
		goto V
	case 38:
		goto W
	case 39:
		goto X
	case 40:
		goto Y
	case 41:
		goto Z
	case 42:
		goto aa
	case 43:
		goto ab
	case 44:
		goto ac
	case 45:
		goto ad
	case 46:
		goto ae
	case 47:
		goto af
	case 48:
		goto ag
	case 49:
		goto ah
	case 50:
		goto ai
	case 51:
		goto aj
	case 52:
		goto ak
	case 53:
		goto al
	case 54:
		goto am
	case 55:
		goto an
	case 56:
		goto ao
	case 57:
		goto ap
	case 58:
		goto aq
	case 59:
		goto ar
	case 60:
		goto as
	case 61:
		goto at
	case 62:
		goto au
	case 63:
		goto av
	case 64:
		goto aw
	case 65:
		goto ax
	case 66:
		goto ay
	case 67:
		goto az
	case 68:
		goto aA
	case 69:
		goto aB
	case 70:
		goto aC
	case 71:
		goto aD
	case 72:
		goto aE
	case 73:
		goto aF
	case 74:
		goto aG
	case 75:
		goto aH
	case 76:
		goto aI
	case 77:
		goto aJ
	case 78:
		goto aK
	case 79:
		goto aL
	case 80:
		goto aM
	case 81:
		goto aN
	case 82:
		goto aO
	case 83:
		goto aP
	case 84:
		goto aQ
	case 85:
		goto aR
	case 86:
		goto aS
	case 87:
		goto aT
	case 88:
		goto aU
	case 89:
		goto aV
	case 90:
		goto aW
	case 91:
		goto aX
	case 92:
		goto aY
	case 93:
		goto aZ
	case 94:
		goto a0
	case 95:
		goto a1
	case 96:
		goto a2
	case 97:
		goto a3
	case 98:
		goto a4
	case 99:
		goto a5
	case 100:
		goto a6
	case 101:
		goto a7
	case 102:
		goto a8
	case 103:
		goto a9
	case 104:
		goto ba
	case 105:
		goto bb
	case 106:
		goto bc
	case 107:
		goto bd
	case 108:
		goto be
	case 109:
		goto bf
	case 110:
		goto bg
	case 111:
		goto bh
	case 112:
		goto bi
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
a:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if bP == -1 {
		goto e
	}
	dc = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = de
	df = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = df
	cr = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = cr
	if base.I32_wrap_i64(cr) == -2147483588 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4294967296
	cU = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cU + 518148
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 176
	cV = Fn1001(m, bP, c)
	a = m.M
	if cV != 0 {
		goto bk
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+176))
	k = *(*int32)(unsafe.Add(a, uint32(c)+184))
	l = *(*int32)(unsafe.Add(a, uint32(c)+180))
	dg = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dl
	cs = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cs
	dm = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = dn
	bG = (cs + base.I64_extend_i32_u(k)) * 6364136223846793005
	if 8 < uint32(k) {
		goto bl
	}
	if 1 < uint32(k) {
		goto bm
	}
	ct = 0
	if k != 1 {
		be = ct
		bf = ct
		goto c
	}
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(l))))
	be = cu
	bf = cu
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(c)))
	a3 = a2 ^ be
	al = 56
	am = 65280
	an = 40
	ao = 16711680
	ap = 24
	aq = 4278190080
	ar = 8
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	a5 = a4 ^ bf
	ab = (a3<<(uint(al)%64) | a3&am<<(uint(an)%64) | (a3&ao<<(uint(ap)%64) | a3&aq<<(uint(ar)%64)) | (int64(uint64(a2)>>(uint(ar)%64))&aq | int64(uint64(a2)>>(uint(ap)%64))&ao | (int64(uint64(a2)>>(uint(an)%64))&am | int64(uint64(a2)>>(uint(al)%64))))) * (a5 ^ -1)
	ds = *(*int64)(unsafe.Add(a, uint32(c)+24))
	ai = base.I64_rotl(ab<<(uint(al)%64)|ab&am<<(uint(an)%64)|(ab&ao<<(uint(ap)%64)|ab&aq<<(uint(ar)%64))|(int64(uint64(ab)>>(uint(ar)%64))&aq|int64(uint64(ab)>>(uint(ap)%64))&ao|(int64(uint64(ab)>>(uint(an)%64))&am|int64(uint64(ab)>>(uint(al)%64))))^(ds+bG)^(a5<<(uint(al)%64)|a5&am<<(uint(an)%64)|(a5&ao<<(uint(ap)%64)|a5&aq<<(uint(ar)%64))|(int64(uint64(a4)>>(uint(ar)%64))&aq|int64(uint64(a4)>>(uint(ap)%64))&ao|(int64(uint64(a4)>>(uint(an)%64))&am|int64(uint64(a4)>>(uint(al)%64)))))*a3, int64(23))
f:
	a6 = ai ^ 255
	bg = 56
	bh = 65280
	bi = 40
	bj = 16711680
	bk = 24
	bl = 4278190080
	bm = 8
	af = (a6<<(uint(bg)%64) | a6&bh<<(uint(bi)%64) | (a6&bj<<(uint(bk)%64) | a6&bl<<(uint(bm)%64)) | (int64(uint64(ai)>>(uint(bm)%64))&bl | int64(uint64(ai)>>(uint(bk)%64))&bj | (int64(uint64(ai)>>(uint(bi)%64))&bh | int64(uint64(ai)>>(uint(bg)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = af<<(uint(bg)%64) | af&bh<<(uint(bi)%64) | (af&bj<<(uint(bk)%64) | af&bl<<(uint(bm)%64)) | (int64(uint64(af)>>(uint(bm)%64))&bl | int64(uint64(af)>>(uint(bk)%64))&bj | (int64(uint64(af)>>(uint(bi)%64))&bh | int64(uint64(af)>>(uint(bg)%64)))) ^ a6*3278503208170049880
	L = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aN = 56
	aO = 65280
	aP = 40
	aQ = 16711680
	aR = 24
	aS = 4278190080
	aT = 8
	t = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ag = (t<<(uint(aN)%64) | t&aO<<(uint(aP)%64) | (t&aQ<<(uint(aR)%64) | t&aS<<(uint(aT)%64)) | (int64(uint64(t)>>(uint(aT)%64))&aS | int64(uint64(t)>>(uint(aR)%64))&aQ | (int64(uint64(t)>>(uint(aP)%64))&aO | int64(uint64(t)>>(uint(aN)%64))))) * (L ^ -1)
	cA = base.I64_rotl((L<<(uint(aN)%64)|L&aO<<(uint(aP)%64)|(L&aQ<<(uint(aR)%64)|L&aS<<(uint(aT)%64))|(int64(uint64(L)>>(uint(aT)%64))&aS|int64(uint64(L)>>(uint(aR)%64))&aQ|(int64(uint64(L)>>(uint(aP)%64))&aO|int64(uint64(L)>>(uint(aN)%64)))))*t^(ag<<(uint(aN)%64)|ag&aO<<(uint(aP)%64)|(ag&aQ<<(uint(aR)%64)|ag&aS<<(uint(aT)%64))|(int64(uint64(ag)>>(uint(aT)%64))&aS|int64(uint64(ag)>>(uint(aR)%64))&aQ|(int64(uint64(ag)>>(uint(aP)%64))&aO|int64(uint64(ag)>>(uint(aN)%64))))), t)
	cW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cW != 0 {
		goto bn
	}
	cX = Fn1333(m, c+48, c+64)
	a = m.M
bn:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cB = int64(uint64(cA) >> 25)
	bW = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aW = aV & base.I32_wrap_i64(cA)
	bX = bW
	bY = bW
	aX = bv
bo:
	bH = *(*int64)(unsafe.Add(a, uint32(N+aW)))
	cC = bH ^ cB&127*72340172838076673
	cD = (cC ^ -1) & (cC + -72340172838076673) & -9187201950435737472
	if cD == 0 {
		goto bp
	}
	bn = cD
bq:
	bx = N + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bn)))>>3)+aW)&aV)*56
	cY = *(*int32)(unsafe.Add(a, uint32(bx+-48)))
	if k != cY {
		goto br
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bx+-52)))
	c0 = m.Env.Memcmp(m, l, cZ, k)
	a = m.M
	if c0 == 0 {
		goto bs
	}
br:
	cE = (bn + -1) & bn
	if cE != 0 {
		bn = cE
		goto bq
	}
bp:
	bI = bH & -9187201950435737472
	if bX == 1 {
		a8 = aX
		goto bt
	}
	if bI == 0 {
		goto bu
	}
	a8 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bI)))>>3) + aW) & aV
bt:
	if bI&(bH<<1) != 0 {
		goto bv
	}
	b4 = 1
	b5 = a8
bw:
	b6 = bY + 8
	aW = (b6 + aW) & aV
	bX = b4
	bY = b6
	aX = b5
	goto bo
e:
	dX = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c))) = d2
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(ca)))
	aZ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if aZ == 0 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if bA == 0 {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	if cb == 0 {
		goto bx
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(aZ)))
	bB = aZ
	bC = aZ + 8
	cc = cb
	bJ = (d3 ^ -1) & -9187201950435737472
by:
	if bJ != 0 {
		bE = bB
		cg = bC
		bo = bJ
		goto bz
	}
	cd = bB
	bD = bC
bA:
	ce = bD + 8
	cf = cd + -448
	d4 = *(*int64)(unsafe.Add(a, uint32(bD)))
	cG = -9187201950435737472
	cH = d4 & cG
	if cH == cG {
		cd = cf
		bD = ce
		goto bA
	}
	bE = cf
	cg = ce
	bo = cH ^ -9187201950435737472
bz:
	ch = 0
	bF = bE + (ch-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bo)))>>3))*56
	c8 = *(*int32)(unsafe.Add(a, uint32(bF+-56)))
	if c8 == ch {
		goto bB
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bF+-52)))
	m.Env.Free(m, c9)
	a = m.M
bB:
	Fn981(m, bF+-40)
	a = m.M
	ci = cc + -1
	if ci != 0 {
		bB = bE
		bC = cg
		cc = ci
		bJ = (bo + -1) & bo
		goto by
	}
bx:
	cj = bA * 56
	if cj+bA == -65 {
		goto d
	}
	m.Env.Free(m, aZ-cj+-56)
	a = m.M
d:
	ak = *(*int32)(unsafe.Add(a, uint32(ca)))
	d5 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(ak)+40)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(ak)+32)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = ea
	m.G0 = c + 224
	return 1
bi:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483760
	goto a
bh:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483759
	goto a
bg:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483758
	goto a
bf:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483757
	goto a
be:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483540
	goto a
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483541
	goto a
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483542
	goto a
bb:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483753
	goto a
ba:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483752
	goto a
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483751
	goto a
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483750
	goto a
a7:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483749
	goto a
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483748
	goto a
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483747
	goto a
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483746
	goto a
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483745
	goto a
a2:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483744
	goto a
a1:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483743
	goto a
a0:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483742
	goto a
aZ:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483741
	goto a
aY:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483740
	goto a
aX:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483739
	goto a
aW:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483738
	goto a
aV:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483737
	goto a
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483736
	goto a
aT:
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cp
	cq = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cp
	*(*int64)(unsafe.Add(a, uint32(b))) = cq
	goto a
aS:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483734
	goto a
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483733
	goto a
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483732
	goto a
aP:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483731
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483730
	goto a
aN:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483729
	goto a
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483728
	goto a
aL:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483727
	goto a
aK:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483726
	goto a
aJ:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483725
	goto a
aI:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483724
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483723
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483722
	goto a
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483721
	goto a
aE:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483720
	goto a
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483719
	goto a
aC:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483718
	goto a
aB:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483717
	goto a
aA:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483716
	goto a
az:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483715
	goto a
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483714
	goto a
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483713
	goto a
aw:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483712
	goto a
av:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483711
	goto a
au:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483710
	goto a
at:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483709
	goto a
as:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483708
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483707
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483706
	goto a
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483705
	goto a
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483704
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483703
	goto a
am:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483702
	goto a
al:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483701
	goto a
ak:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483700
	goto a
aj:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483699
	goto a
ai:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483698
	goto a
ah:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483697
	goto a
ag:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483696
	goto a
af:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483695
	goto a
ae:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483694
	goto a
ad:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483693
	goto a
ac:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483692
	goto a
ab:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483691
	goto a
aa:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483690
	goto a
Z:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483689
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483688
	goto a
X:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483687
	goto a
W:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483686
	goto a
V:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483685
	goto a
U:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483684
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483683
	goto a
S:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483682
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483681
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483680
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483679
	goto a
O:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483678
	goto a
N:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483677
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483676
	goto a
L:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483675
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483674
	goto a
J:
	co = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483673
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = co
	goto a
I:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483672
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483625
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483626
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483627
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483628
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483629
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483666
	goto a
B:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483665
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483664
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483663
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483662
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483661
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483660
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483659
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483658
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483657
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483656
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483655
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483654
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483653
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483652
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483651
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483650
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483649
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483648
	goto a
b:
	b9 = bs + 1
	if b9 != 114 {
		bt = b9
		bu = bs
		bw = ba
		bs = bt
		bO = bu
		bv = bw
		goto j
	}
	goto e
bj:
	Fn981(m, c+136)
	a = m.M
	ba = bv
	goto b
bk:
	by = m.G1
	c6 = m.G0
	o = c6 - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(o))) = by + 461977
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = by + 495508
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c + 223
	b7 = m.G2
	cF = 32
	b8 = 8
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = base.I64_extend_i32_u(b7+28)<<(uint(cF)%64) | base.I64_extend_i32_u(o+b8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = base.I64_extend_i32_u(b7+b8)<<(uint(cF)%64) | base.I64_extend_i32_u(o)
	c7 = m.G1
	Fn217(m, c7+3518, o+16, by+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	if 16 < uint32(k) {
		goto bC
	}
	dt = *(*int64)(unsafe.Add(a, uint32(c)))
	du = *(*int64)(unsafe.Add(a, uint32(l)))
	F = dt ^ du
	as = 56
	at = 65280
	au = 40
	av = 16711680
	aw = 24
	ax = 4278190080
	ay = 8
	dv = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dw = *(*int64)(unsafe.Add(a, uint32(l+k+-8)))
	G = dv ^ dw
	ac = (F<<(uint(as)%64) | F&at<<(uint(au)%64) | (F&av<<(uint(aw)%64) | F&ax<<(uint(ay)%64)) | (int64(uint64(F)>>(uint(ay)%64))&ax | int64(uint64(F)>>(uint(aw)%64))&av | (int64(uint64(F)>>(uint(au)%64))&at | int64(uint64(F)>>(uint(as)%64))))) * (G ^ -1)
	dx = *(*int64)(unsafe.Add(a, uint32(c)+24))
	ai = base.I64_rotl(ac<<(uint(as)%64)|ac&at<<(uint(au)%64)|(ac&av<<(uint(aw)%64)|ac&ax<<(uint(ay)%64))|(int64(uint64(ac)>>(uint(ay)%64))&ax|int64(uint64(ac)>>(uint(aw)%64))&av|(int64(uint64(ac)>>(uint(au)%64))&at|int64(uint64(ac)>>(uint(as)%64))))^(dx+bG)^(G<<(uint(as)%64)|G&at<<(uint(au)%64)|(G&av<<(uint(aw)%64)|G&ax<<(uint(ay)%64))|(int64(uint64(G)>>(uint(ay)%64))&ax|int64(uint64(G)>>(uint(aw)%64))&av|(int64(uint64(G)>>(uint(au)%64))&at|int64(uint64(G)>>(uint(as)%64)))))*F, int64(23))
	goto f
bm:
	bR = l + k
	if !(3 < uint32(k)) {
		do = int64(*(*uint8)(unsafe.Add(a, uint32(bR+-1))))
		dp = int64(*(*uint16)(unsafe.Add(a, uint32(l))))
		be = dp
		bf = do
		goto c
	}
	dq = int64(*(*uint32)(unsafe.Add(a, uint32(bR+-4))))
	dr = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	be = dr
	bf = dq
	goto c
bC:
	cv = *(*int64)(unsafe.Add(a, uint32(c)))
	bS = l + k + -16
	dy = *(*int64)(unsafe.Add(a, uint32(bS)))
	H = cv ^ dy
	az = 56
	aA = 65280
	aB = 40
	aC = 16711680
	aD = 24
	aE = 4278190080
	aF = 8
	cw = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dz = *(*int64)(unsafe.Add(a, uint32(bS)+8))
	I = cw ^ dz
	ad = (H<<(uint(az)%64) | H&aA<<(uint(aB)%64) | (H&aC<<(uint(aD)%64) | H&aE<<(uint(aF)%64)) | (int64(uint64(H)>>(uint(aF)%64))&aE | int64(uint64(H)>>(uint(aD)%64))&aC | (int64(uint64(H)>>(uint(aB)%64))&aA | int64(uint64(H)>>(uint(az)%64))))) * (I ^ -1)
	cx = *(*int64)(unsafe.Add(a, uint32(c)+24))
	a7 = l
	bT = k
	cy = base.I64_rotl(ad<<(uint(az)%64)|ad&aA<<(uint(aB)%64)|(ad&aC<<(uint(aD)%64)|ad&aE<<(uint(aF)%64))|(int64(uint64(ad)>>(uint(aF)%64))&aE|int64(uint64(ad)>>(uint(aD)%64))&aC|(int64(uint64(ad)>>(uint(aB)%64))&aA|int64(uint64(ad)>>(uint(az)%64))))^(cx+bG)^(I<<(uint(az)%64)|I&aA<<(uint(aB)%64)|(I&aC<<(uint(aD)%64)|I&aE<<(uint(aF)%64))|(int64(uint64(I)>>(uint(aF)%64))&aE|int64(uint64(I)>>(uint(aD)%64))&aC|(int64(uint64(I)>>(uint(aB)%64))&aA|int64(uint64(I)>>(uint(az)%64)))))*H, int64(23))
bD:
	dA = *(*int64)(unsafe.Add(a, uint32(a7)))
	J = cv ^ dA
	aG = 56
	aH = 65280
	aI = 40
	aJ = 16711680
	aK = 24
	aL = 4278190080
	aM = 8
	dB = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	K = cw ^ dB
	ae = (J<<(uint(aG)%64) | J&aH<<(uint(aI)%64) | (J&aJ<<(uint(aK)%64) | J&aL<<(uint(aM)%64)) | (int64(uint64(J)>>(uint(aM)%64))&aL | int64(uint64(J)>>(uint(aK)%64))&aJ | (int64(uint64(J)>>(uint(aI)%64))&aH | int64(uint64(J)>>(uint(aG)%64))))) * (K ^ -1)
	cz = base.I64_rotl(ae<<(uint(aG)%64)|ae&aH<<(uint(aI)%64)|(ae&aJ<<(uint(aK)%64)|ae&aL<<(uint(aM)%64))|(int64(uint64(ae)>>(uint(aM)%64))&aL|int64(uint64(ae)>>(uint(aK)%64))&aJ|(int64(uint64(ae)>>(uint(aI)%64))&aH|int64(uint64(ae)>>(uint(aG)%64))))^(cy+cx)^(K<<(uint(aG)%64)|K&aH<<(uint(aI)%64)|(K&aJ<<(uint(aK)%64)|K&aL<<(uint(aM)%64))|(int64(uint64(K)>>(uint(aM)%64))&aL|int64(uint64(K)>>(uint(aK)%64))&aJ|(int64(uint64(K)>>(uint(aI)%64))&aH|int64(uint64(K)>>(uint(aG)%64)))))*J, int64(23))
	bU = 16
	bV = bT + -16
	if uint32(bU) < uint32(bV) {
		a7 = a7 + bU
		bT = bV
		cy = cz
		goto bD
	}
	ai = cz
	goto f
bu:
	b4 = 0
	b5 = aX
	goto bw
bs:
	n = bx + -40
	dN = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c))) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(n))) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(c)+192))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = dW
	if bQ == 0 {
		goto bE
	}
	m.Env.Free(m, l)
	a = m.M
bE:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c5 == -1 {
		ba = aX
		goto b
	}
	Fn981(m, c)
	a = m.M
	ba = aX
	goto b
bv:
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(N+a8))))
	if bZ < 0 {
		b1 = bZ
		aY = a8
		goto bF
	}
	dC = *(*int64)(unsafe.Add(a, uint32(N)))
	b0 = int32(uint32(base.I32_wrap_i64(base.I64_ctz(dC&-9187201950435737472))) >> 3)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(N+b0))))
	b1 = c1
	aY = b0
bF:
	b2 = base.I32_wrap_i64(cB) & 127
	*(*uint8)(unsafe.Add(a, uint32(N+aY))) = uint8(b2)
	*(*uint8)(unsafe.Add(a, uint32(N+(aY+-8)&aV+8))) = uint8(b2)
	dD = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(aU)+32)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(aU)+24)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(c)+192))
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(aU))) = dH
	a9 = N + (0-aY)*56
	*(*int32)(unsafe.Add(a, uint32(a9+-48))) = k
	*(*int32)(unsafe.Add(a, uint32(a9+-52))) = l
	*(*int32)(unsafe.Add(a, uint32(a9+-56))) = bQ
	aj = a9 + -44
	dI = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(aj)+32)) = dM
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aj)+40)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	b3 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c3 + b3
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c4 - b1&b3
	ba = aY
	goto b
}
func Fn1654(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cc, b, T, cd, ce, cf, aw, U, cg, k, ch, V, ci, cj, ck, ax int32
	var ay, cl, z, az, cm, A, C, aA, aB, aC, W, aD, aE, aF, cn, o int32
	var X, aG, aH, co, cp, D, aI, cq, p, Y, aJ, Z, aK, cr, aL, aa int32
	var ab, cs, ct, cu, cv, cw, ac, aM, aN, ad, aO, aP, l, aQ, cx, cy int32
	var aR, E, F, ae, aS, aT, cz, cA, aU, aV, aW, cB, aX, t, aY, aZ int32
	var a0, G, a1, a2, cC, B, af, a3, a4, cD, H, a5, a6, cE, q, ag int32
	var a7, ah, a8, cF, a9, ai, aj, cG, cH, cI, cJ, cK, ak, ba, cL, cM int32
	var r, s, I, cN, cO, bb, al, am, bc, bd, be, cP, an, J, i, j int32
	var cQ, cR, cS, bf, cT, bg, ao, ap, bh, bi, bj, c, cU, bk, bl, bm int32
	var K, L, aq, bn, bo, cV, cW, bp, bq, br, cX, bs, cY, cZ, bt, bu int32
	var h, c0, N, c1, u, c2, c3, bv, c4, c5, c6, c7, bw, bx, O, n int32
	var c8, by, v, c9, d, ar, da, db, dc, bz, dd, bA, de, bB, df, dg int32
	var dh, P, bC, bD, bE, di, dj, dk, dl, dm, dn, do, dp, bF, dq, bG int32
	var w, dr, e, as, ds, dt, du, bH, dv, bI, dw, bJ, dx, dy, dz, Q int32
	var bK, bL, bM, dA, dB, dC, bN, x, dD, f, at, dE, dF, dG, bO, dH int32
	var bP, dI, bQ, dJ, dK, dL, R, bR, bS, bT, dM, dN, dO, dP, dQ, dR int32
	var bU, bV, bW, y, dS, g, au, dT, dU, dV, bX, dW, bY, dX, bZ, dY int32
	var dZ, d0, S, b0, b1, b2, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, ee, ef, b3, b4, b5, b6, eg, eh, ei, ej, ek, el, av int32
	var b7, em, en, b8, b9, ca, cb int32
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD int64
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int64
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int64
	var fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp int64
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF int64
	var fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV int64
	var fW, fX, fY, fZ, f0, f1 int64
	cc = m.G0
	b = cc - 624
	m.G0 = b
	T = m.G1
	eo = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = eo
	cd = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = b + 623
	if cd != 2 {
		goto D
	}
	aw = T + 505964
E:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1092(m, b+80, U, aw)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cg != 1 {
		goto F
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = es
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	m.G0 = b + 624
	return
D:
	ce = m.G1
	cf = Fn272(m, ce+505960, b+584)
	a = m.M
	aw = cf
	goto E
F:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ch = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ch == 0 {
		goto G
	}
	V = m.G1
	et = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = et
	ci = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 623
	if ci != 2 {
		goto H
	}
	ax = V + 506012
I:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= ay {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ay + 1
J:
	cl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = cl
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = b + 28
	Fn1735(m, b+16, b+560)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if az == z {
		goto K
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = m.Env.Malloc(m, int32(32))
	a = m.M
	if A != 0 {
		goto L
	}
	Fn194(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
d:
	Fn1734(m, b+60)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto c
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cb
	if cb != 0 {
		goto c
	}
	goto l
e:
	em = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if em == 0 {
		goto M
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+588))
	m.Env.Free(m, en)
	a = m.M
M:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
f:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = b7
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av
	if O == b7 {
		goto e
	}
	m.Env.Free(m, n)
	a = m.M
	goto e
N:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+481)))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+588))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+592))
	Fn1291(m, b+96, eh, ei)
	a = m.M
	ej = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = base.I64_extend_i32_u(ej+33)<<32 | base.I64_extend_i32_u(b+584)
	ek = m.G1
	Fn837(m, b+108, ek+30532, b+560)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(eg)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 40
	el = Fn1054(m, b+80)
	a = m.M
	av = el
	goto f
a:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto c
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 == 0 {
		goto l
	}
	goto c
O:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = cX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	Fn1738(m, b+256, b+80)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bs != -1 {
		goto P
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cY = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if cY == 0 {
		goto Q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+588))
	m.Env.Free(m, cZ)
	a = m.M
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto m
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if j == 0 {
		goto R
	}
	m.Env.Free(m, i)
	a = m.M
R:
	Fn1734(m, b+60)
	a = m.M
	goto a
S:
	Fn194(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if ew != 1 {
		goto U
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ez
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+612))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto V
	}
	aR = l
	E = aQ
W:
	F = *(*int32)(unsafe.Add(a, uint32(E+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	aS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[25])))
	if 0 < cA {
		goto X
	}
	Fn224(m, F)
	a = m.M
g:
	aW = aR + -1
	if aW != 0 {
		aR = aW
		E = E + 8
		goto W
	}
V:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+608))
	if cB == 0 {
		goto Y
	}
	m.Env.Free(m, aQ)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cy
	eA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(A))) = az
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 4
	cn = *(*int32)(unsafe.Add(a, uint32(b)+576))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = cn
	eu = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ev
	o = aF
	X = 12
	aG = A
Z:
	Fn1735(m, b+8, b+584)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aH == 0 {
		goto aa
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+608))
	if o != cp {
		ac = aG
		goto o
	}
	D = b + 608
	aI = 1
	cq = m.G0
	p = cq - 16
	m.G0 = p
	Y = aI + o
	if uint32(aI) <= uint32(Y) {
		goto ab
	}
	aJ = 0
	Fn257(m, aJ, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 17179869184
	W = *(*int32)(unsafe.Add(a, uint32(b)+560))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		l = z
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aE
	if aE != 0 {
		l = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	l = z
	goto b
G:
	C = m.Env.Malloc(m, int32(8))
	a = m.M
	if C == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 32
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aB
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(C))) = aC + 59896
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aC + 493600
	goto a
H:
	cj = m.G1
	ck = Fn272(m, cj+506008, b+80)
	a = m.M
	ax = ck
	goto I
aa:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+584))
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aO {
		l = o
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aP
	if aP != 0 {
		l = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	l = o
	goto b
o:
	aM = ac + X
	*(*int32)(unsafe.Add(a, uint32(aM))) = co
	*(*int32)(unsafe.Add(a, uint32(aM+-4))) = aH
	aN = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = aN
	o = aN
	X = X + 8
	aG = ac
	goto Z
ac:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+612))
	ac = cw
	goto o
ab:
	Z = 4
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	cr = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aL = aK << 1
	if uint32(Y) < uint32(aL) {
		goto ad
	}
	aa = Y
ae:
	if uint32(aa) < uint32(Z) {
		goto af
	}
	ab = aa
ag:
	Fn259(m, p+Z, aK, cr, ab, 4, 8)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cs != 1 {
		goto ah
	}
	ct = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn257(m, ct, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aa = aL
	goto ae
af:
	ab = Z
	goto ag
ah:
	cv = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = ab
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cv
	m.G0 = p + 16
	goto ac
U:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+608))
	t = *(*int32)(unsafe.Add(a, uint32(b)+612))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aY = t + l<<3
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = b + 80
	aZ = Fn1736(m, b+608)
	a = m.M
	if aZ != 0 {
		goto ai
	}
	a0 = 0
	r = a0
	s = 4
	I = a0
aj:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if eE != 1 {
		goto ak
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eH
	cN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto al
	}
	bb = r
	al = s
am:
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	be = bb + -1
	if be != 0 {
		bb = be
		al = al + 4
		goto am
	}
al:
	if I == 0 {
		goto an
	}
	m.Env.Free(m, s)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cN
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cO
	eI = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
h:
	if l == 0 {
		goto ao
	}
	bm = l
	K = t
ap:
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	bn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
q:
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[25])))
	if 0 < cW {
		goto aq
	}
	Fn224(m, L)
	a = m.M
i:
	br = bm + -1
	if br != 0 {
		bm = br
		K = K + 8
		goto ap
	}
ao:
	if aX == 0 {
		goto a
	}
	m.Env.Free(m, t)
	a = m.M
	goto a
X:
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto g
ai:
	G = m.Env.Malloc(m, int32(16))
	a = m.M
	if G == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aZ
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = G
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = a2
	cC = *(*int32)(unsafe.Add(a, uint32(b)+616))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = cC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eD
	B = a1
	af = a2
	a3 = G
ar:
	a4 = Fn1736(m, b+584)
	a = m.M
	if a4 == 0 {
		goto as
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if B != cD {
		ak = a3
		goto r
	}
	H = b + 560
	a5 = 1
	a6 = 4
	cE = m.G0
	q = cE - 16
	m.G0 = q
	ag = a5 + B
	if uint32(a5) <= uint32(ag) {
		goto at
	}
	a7 = 0
	Fn257(m, a7, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+564))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+560))
	r = B
	s = cL
	I = cM
	goto aj
r:
	*(*int32)(unsafe.Add(a, uint32(ak+af))) = a4
	ba = B + 1
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ba
	B = ba
	af = af + 4
	a3 = ak
	goto ar
au:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+564))
	ak = cK
	goto r
at:
	ah = 4
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	cF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a9 = a8 << 1
	if uint32(ag) < uint32(a9) {
		goto av
	}
	ai = ag
aw:
	if uint32(ai) < uint32(ah) {
		goto ax
	}
	aj = ai
ay:
	Fn259(m, q+ah, a8, cF, aj, a6, a6)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cG != 1 {
		goto az
	}
	cH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, cH, cI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ai = a9
	goto aw
ax:
	aj = ah
	goto ay
az:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(H))) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = cJ
	m.G0 = q + 16
	goto au
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	Fn1732(m, b+80, s, r)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cP != 1 {
		goto aA
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eO
s:
	if r == 0 {
		goto aB
	}
	bg = r
	ao = s
aC:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	bh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bh {
		goto t
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
t:
	bj = bg + -1
	if bj != 0 {
		bg = bj
		ao = ao + 4
		goto aC
	}
aB:
	if I == 0 {
		goto h
	}
	m.Env.Free(m, s)
	a = m.M
	goto h
aD:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Fn1737(m, b+216, l1, b+72)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cU != 1 {
		goto O
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eX
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto u
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if j == 0 {
		goto aE
	}
	m.Env.Free(m, i)
	a = m.M
aE:
	Fn1734(m, b+60)
	a = m.M
	goto h
aA:
	an = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eP = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = eP
	cQ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = b + 623
	if cQ != 2 {
		goto aF
	}
	bf = an + 505980
aG:
	Fn969(m, b+80, U, bf)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cT != 1 {
		goto aD
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eT
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if j == 0 {
		goto s
	}
	m.Env.Free(m, i)
	a = m.M
	goto s
aF:
	cR = m.G1
	cS = Fn272(m, cR+505976, b+584)
	a = m.M
	bf = cS
	goto aG
aq:
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto i
P:
	h = Fn289(m, 8, 144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+260))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+276))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+284))
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = e6
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = c0
	base.MemoryCopy(m, h+40, b+296, int32(104))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	N = m.G1
	c1 = m.G0
	u = c1 - 16
	m.G0 = u
	e7 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = e7
	c2 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(u))) = u + 15
	if c2 != 2 {
		goto aH
	}
	bv = N + 505996
aI:
	m.G0 = u + 16
	c4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	Fn1091(m, b+80, U, c4)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c5 != 1 {
		goto aJ
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fb
	Fn1412(m, b+76)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if c6 == 0 {
		goto aK
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+588))
	m.Env.Free(m, c7)
	a = m.M
aK:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto v
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if j == 0 {
		goto aL
	}
	m.Env.Free(m, i)
	a = m.M
aL:
	Fn1734(m, b+60)
	a = m.M
	goto a
aH:
	c3 = Fn272(m, N+505992, u)
	a = m.M
	bv = c3
	goto aI
aJ:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == -1 {
		goto aM
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	switch c8 + -3 {
	case 0:
		goto aN
	default:
	case 2:
		goto aO
	}
w:
	dP = m.G1
	Fn975(m, l0+8, dP+59840, 113)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if O == 0 {
		goto aP
	}
	m.Env.Free(m, n)
	a = m.M
aP:
	Fn1412(m, b+76)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if dQ == 0 {
		goto aQ
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+588))
	m.Env.Free(m, dR)
	a = m.M
aQ:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto x
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if j == 0 {
		goto d
	}
	m.Env.Free(m, i)
	a = m.M
	goto d
j:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if ee == 0 {
		goto aR
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+588))
	m.Env.Free(m, ef)
	a = m.M
aR:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b4
	if b4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	Fn1734(m, b+60)
	a = m.M
	goto a
k:
	if O == 0 {
		goto j
	}
	m.Env.Free(m, n)
	a = m.M
	goto j
aS:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+401)))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+588))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+592))
	Fn1291(m, b+96, d9, ea)
	a = m.M
	eb = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = base.I64_extend_i32_u(eb+33)<<32 | base.I64_extend_i32_u(b+584)
	ec = m.G1
	Fn837(m, b+108, ec+30518, b+560)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(d8)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 38
	ed = Fn1054(m, b+80)
	a = m.M
	av = ed
	goto f
aT:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+441)))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+588))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+592))
	Fn1291(m, b+96, d3, d4)
	a = m.M
	d5 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = base.I64_extend_i32_u(d5+33)<<32 | base.I64_extend_i32_u(b+584)
	d6 = m.G1
	Fn837(m, b+108, d6+30548, b+560)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(d2)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 39
	d7 = Fn1054(m, b+80)
	a = m.M
	av = d7
	goto f
aU:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = h
	y = b + 480
	dS = m.G0
	g = dS - 96
	m.G0 = g
	au = m.G1
	fP = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(g)+52)) = fP
	dT = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = g + 95
	if dT != 2 {
		goto aW
	}
	bX = au + 502540
aX:
	dW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	Fn973(m, g+48, dW, bY)
	a = m.M
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	if dX != 1 {
		goto aY
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(g)+80))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(g)+72))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(g)+64))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(g)+56))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = fT
aZ:
	fU = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = fX
	b2 = 1
a0:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(b2)
	m.G0 = g + 96
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+480)))
	if d1 != 1 {
		goto N
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if j == 0 {
		goto a1
	}
	m.Env.Free(m, i)
	a = m.M
a1:
	Fn1412(m, b+608)
	a = m.M
	Fn402(m, b+188)
	a = m.M
	goto k
aO:
	dN = *(*int32)(unsafe.Add(a, uint32(n)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(n+4))))
	if dN^1634692198|(dO^116) == 0 {
		goto aU
	}
	goto w
aN:
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	bF = n + 2
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if (dp^28265|(dq^116))&65535 != 0 {
		goto a2
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bG {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bG + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = h
	w = b + 400
	dr = m.G0
	e = dr - 96
	m.G0 = e
	as = m.G1
	fp = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = fp
	ds = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = e + 95
	if ds != 2 {
		goto a4
	}
	bH = as + 502540
a5:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	Fn973(m, e+48, dv, bI)
	a = m.M
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	if dw != 1 {
		goto a6
	}
	fq = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ft
a7:
	fu = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = fx
	bM = 1
a8:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bM)
	m.G0 = e + 96
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+400)))
	if dA != 1 {
		goto aS
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if j == 0 {
		goto a9
	}
	m.Env.Free(m, i)
	a = m.M
a9:
	Fn1412(m, b+608)
	a = m.M
	Fn402(m, b+188)
	a = m.M
	goto k
aM:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = h
	v = b + 520
	c9 = m.G0
	d = c9 - 96
	m.G0 = d
	ar = m.G1
	fc = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = fc
	da = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = d + 95
	if da != 2 {
		goto bb
	}
	bz = ar + 502540
bc:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	Fn973(m, d+48, dd, bA)
	a = m.M
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if de != 1 {
		goto bd
	}
	fd = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fg
be:
	fh = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = fk
	bE = 1
bf:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bE)
	m.G0 = d + 96
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b)+520)))
	if di != 1 {
		goto bg
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fo
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if j == 0 {
		goto bh
	}
	m.Env.Free(m, i)
	a = m.M
bh:
	Fn1412(m, b+608)
	a = m.M
	Fn402(m, b+188)
	a = m.M
	goto j
bb:
	db = m.G1
	dc = Fn272(m, db+502536, d+48)
	a = m.M
	bz = dc
	goto bc
bd:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+49)))
	if bB != 2 {
		P = bB
		goto z
	}
	if l2 == 0 {
		P = 2
		goto z
	}
	df = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn973(m, d+8, df, bA)
	a = m.M
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dg != 0 {
		goto be
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	P = dh
z:
	bC = 0
	if P&255 == 2 {
		goto bi
	}
	bD = P
bj:
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(bD)
	bE = bC
	goto bf
bi:
	bD = bC
	goto bj
bg:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+521)))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+588))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+592))
	Fn1291(m, b+96, dk, dl)
	a = m.M
	dm = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = base.I64_extend_i32_u(dm+33)<<32 | base.I64_extend_i32_u(b+584)
	dn = m.G1
	Fn837(m, b+108, dn+30562, b+560)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(dj)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 41
	do = Fn1054(m, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = do
	goto e
a2:
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if (dB^29811|(dC^114))&65535 != 0 {
		goto w
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bN {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = h
	x = b + 440
	dD = m.G0
	f = dD - 96
	m.G0 = f
	at = m.G1
	fC = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(f)+52)) = fC
	dE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = f + 95
	if dE != 2 {
		goto bl
	}
	bO = at + 502540
bm:
	dH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	Fn973(m, f+48, dH, bP)
	a = m.M
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	if dI != 1 {
		goto bn
	}
	fD = *(*int64)(unsafe.Add(a, uint32(f)+80))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = fG
bo:
	fH = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = fK
	bT = 1
bp:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bT)
	m.G0 = f + 96
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+440)))
	if dM != 1 {
		goto aT
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if j == 0 {
		goto bq
	}
	m.Env.Free(m, i)
	a = m.M
bq:
	Fn1412(m, b+608)
	a = m.M
	Fn402(m, b+188)
	a = m.M
	goto k
a4:
	dt = m.G1
	du = Fn272(m, dt+502536, e+48)
	a = m.M
	bH = du
	goto a5
a6:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+49)))
	if bJ != 2 {
		Q = bJ
		goto A
	}
	if l2 == 0 {
		Q = 2
		goto A
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn973(m, e+8, dx, bI)
	a = m.M
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if dy != 0 {
		goto a7
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	Q = dz
A:
	bK = 0
	if Q&255 == 2 {
		goto br
	}
	bL = Q
bs:
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(bL)
	bM = bK
	goto a8
br:
	bL = bK
	goto bs
bl:
	dF = m.G1
	dG = Fn272(m, dF+502536, f+48)
	a = m.M
	bO = dG
	goto bm
bn:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+49)))
	if bQ != 2 {
		R = bQ
		goto B
	}
	if l2 == 0 {
		R = 2
		goto B
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn973(m, f+8, dJ, bP)
	a = m.M
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if dK != 0 {
		goto bo
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	R = dL
B:
	bR = 0
	if R&255 == 2 {
		goto bt
	}
	bS = R
bu:
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(bS)
	bT = bR
	goto bp
bt:
	bS = bR
	goto bu
aW:
	dU = m.G1
	dV = Fn272(m, dU+502536, g+48)
	a = m.M
	bX = dV
	goto aX
aY:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+49)))
	if bZ != 2 {
		S = bZ
		goto C
	}
	if l2 == 0 {
		S = 2
		goto C
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn973(m, g+8, dY, bY)
	a = m.M
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if dZ != 0 {
		goto aZ
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	S = d0
C:
	b0 = 0
	if S&255 == 2 {
		goto bv
	}
	b1 = S
bw:
	*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(b1)
	b2 = b0
	goto a0
bv:
	b1 = b0
	goto bw
}
func Fn1754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bw, b, aj, bx, by, bz, aC, bA, bB, bC, j, bD, bE, aD, bF, ak int32
	var bG, bH, bI, aE, bJ, R, aF, bK, bL, al, am, X, aG, U, Y, aH int32
	var bM, l, aI, bN, bO, aJ, aK, aL, Z, bP, bQ, bR, bS, bT, aa, aM int32
	var bU, aN, k, bV, aO, aP, aQ, aR, bW, ab, bX, S, an, aS, bY, aT int32
	var ao, aU, bZ, b0, b1, b2, b3, ap, ac, aV, aW, aX, aY, C, aZ, a0 int32
	var ad, b4, b5, a1, a2, b6, T, a3, aq, a4, ar, a5, a6, a7, b7, as int32
	var a8, at, a9, au, av, aw, ba, bb, bc, bd, ax, be, bf, b8, b9, bg int32
	var bh, ca, cb, ay, bi, az, bj, bk, bl, cc, ae, bm, bn, bo, bp, aA int32
	var cd, ce, cf, cg, ch, ci, cj, V, W, c, d, e, f, g, h, i int64
	var r, D, s, af, bq, t, E, br, u, F, n, v, ag, G, ah, bs int64
	var w, H, bt, x, I, o, J, y, K, z, L, p, N, A, O, B int64
	var P, q, Q, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int64
	var cx, cy, cz, cA, cB, cC, cD, cE, aB, cF, bu, bv, ai, cG, cH, cI int64
	var cJ, cK, cL, cM int64
	bw = m.G0
	b = bw - 192
	m.G0 = b
	aj = m.G1
	cd = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = cd
	bx = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 191
	if bx != 2 {
		goto k
	}
	aC = aj + 503292
l:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aC)))
	Fn1137(m, b, bA, bB)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	if bC != 1 {
		goto m
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ch
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = -1
a:
	m.G0 = b + 192
	return
k:
	by = m.G1
	bz = Fn272(m, by+503288, b+64)
	a = m.M
	aC = bz
	goto l
n:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j == 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bD == 0 {
		goto p
	}
	bE = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[50])))
	if aD != 0 {
		ak = aD
		goto q
	}
	bF = Fn267(m)
	a = m.M
	ak = bF
q:
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(ak)))
	aE = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[51])))
	if aE != 0 {
		R = aE
		goto r
	}
	bJ = Fn268(m)
	a = m.M
	R = bJ
r:
	aF = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bL = m.T0[bK].(func(*base.Module, int32) int32)(m, bI)
	a = m.M
	ci = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cj
	V = *(*int64)(unsafe.Add(a, uint32(R+8)))
	W = V ^ base.I64_extend_i32_u(bL)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	r = -6364136223846793006
	D = (W<<(uint(c)%64) | W&d<<(uint(e)%64) | (W&f<<(uint(g)%64) | W&h<<(uint(i)%64)) | (int64(uint64(V)>>(uint(i)%64))&h | int64(uint64(V)>>(uint(g)%64))&f | (int64(uint64(V)>>(uint(e)%64))&d | int64(uint64(V)>>(uint(c)%64))))) * r
	s = 3278503208170049880
	af = D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64)))) ^ W*s
	bq = *(*int64)(unsafe.Add(a, uint32(R)+56))
	t = af ^ bq
	E = (t<<(uint(c)%64) | t&d<<(uint(e)%64) | (t&f<<(uint(g)%64) | t&h<<(uint(i)%64)) | (int64(uint64(t)>>(uint(i)%64))&h | int64(uint64(t)>>(uint(g)%64))&f | (int64(uint64(t)>>(uint(e)%64))&d | int64(uint64(t)>>(uint(c)%64))))) * r
	br = *(*int64)(unsafe.Add(a, uint32(R)+32))
	u = t*s ^ (E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))) ^ br
	F = (u<<(uint(c)%64) | u&d<<(uint(e)%64) | (u&f<<(uint(g)%64) | u&h<<(uint(i)%64)) | (int64(uint64(u)>>(uint(i)%64))&h | int64(uint64(u)>>(uint(g)%64))&f | (int64(uint64(u)>>(uint(e)%64))&d | int64(uint64(u)>>(uint(c)%64))))) * r
	n = F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64)))) ^ u*s
	v = *(*int64)(unsafe.Add(a, uint32(R)))
	ag = v ^ -1
	G = (n<<(uint(c)%64) | n&d<<(uint(e)%64) | (n&f<<(uint(g)%64) | n&h<<(uint(i)%64)) | (int64(uint64(n)>>(uint(i)%64))&h | int64(uint64(n)>>(uint(g)%64))&f | (int64(uint64(n)>>(uint(e)%64))&d | int64(uint64(n)>>(uint(c)%64))))) * ag
	ah = v<<(uint(c)%64) | v&d<<(uint(e)%64) | (v&f<<(uint(g)%64) | v&h<<(uint(i)%64)) | (int64(uint64(v)>>(uint(i)%64))&h | int64(uint64(v)>>(uint(g)%64))&f | (int64(uint64(v)>>(uint(e)%64))&d | int64(uint64(v)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_rotl(G<<(uint(c)%64)|G&d<<(uint(e)%64)|(G&f<<(uint(g)%64)|G&h<<(uint(i)%64))|(int64(uint64(G)>>(uint(i)%64))&h|int64(uint64(G)>>(uint(g)%64))&f|(int64(uint64(G)>>(uint(e)%64))&d|int64(uint64(G)>>(uint(c)%64))))^n*ah, n)
	bs = *(*int64)(unsafe.Add(a, uint32(R)+48))
	w = af ^ bs
	H = (w<<(uint(c)%64) | w&d<<(uint(e)%64) | (w&f<<(uint(g)%64) | w&h<<(uint(i)%64)) | (int64(uint64(w)>>(uint(i)%64))&h | int64(uint64(w)>>(uint(g)%64))&f | (int64(uint64(w)>>(uint(e)%64))&d | int64(uint64(w)>>(uint(c)%64))))) * r
	bt = *(*int64)(unsafe.Add(a, uint32(R)+40))
	x = w*s ^ (H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))) ^ bt
	I = (x<<(uint(c)%64) | x&d<<(uint(e)%64) | (x&f<<(uint(g)%64) | x&h<<(uint(i)%64)) | (int64(uint64(x)>>(uint(i)%64))&h | int64(uint64(x)>>(uint(g)%64))&f | (int64(uint64(x)>>(uint(e)%64))&d | int64(uint64(x)>>(uint(c)%64))))) * r
	o = I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64)))) ^ x*s
	J = (o<<(uint(c)%64) | o&d<<(uint(e)%64) | (o&f<<(uint(g)%64) | o&h<<(uint(i)%64)) | (int64(uint64(o)>>(uint(i)%64))&h | int64(uint64(o)>>(uint(g)%64))&f | (int64(uint64(o)>>(uint(e)%64))&d | int64(uint64(o)>>(uint(c)%64))))) * ag
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_rotl(J<<(uint(c)%64)|J&d<<(uint(e)%64)|(J&f<<(uint(g)%64)|J&h<<(uint(i)%64))|(int64(uint64(J)>>(uint(i)%64))&h|int64(uint64(J)>>(uint(g)%64))&f|(int64(uint64(J)>>(uint(e)%64))&d|int64(uint64(J)>>(uint(c)%64))))^o*ah, o)
	y = af ^ bt
	K = (y<<(uint(c)%64) | y&d<<(uint(e)%64) | (y&f<<(uint(g)%64) | y&h<<(uint(i)%64)) | (int64(uint64(y)>>(uint(i)%64))&h | int64(uint64(y)>>(uint(g)%64))&f | (int64(uint64(y)>>(uint(e)%64))&d | int64(uint64(y)>>(uint(c)%64))))) * r
	z = bq ^ (y*s ^ (K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))))
	L = (z<<(uint(c)%64) | z&d<<(uint(e)%64) | (z&f<<(uint(g)%64) | z&h<<(uint(i)%64)) | (int64(uint64(z)>>(uint(i)%64))&h | int64(uint64(z)>>(uint(g)%64))&f | (int64(uint64(z)>>(uint(e)%64))&d | int64(uint64(z)>>(uint(c)%64))))) * r
	p = L<<(uint(c)%64) | L&d<<(uint(e)%64) | (L&f<<(uint(g)%64) | L&h<<(uint(i)%64)) | (int64(uint64(L)>>(uint(i)%64))&h | int64(uint64(L)>>(uint(g)%64))&f | (int64(uint64(L)>>(uint(e)%64))&d | int64(uint64(L)>>(uint(c)%64)))) ^ z*s
	N = (p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))) * ag
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(N<<(uint(c)%64)|N&d<<(uint(e)%64)|(N&f<<(uint(g)%64)|N&h<<(uint(i)%64))|(int64(uint64(N)>>(uint(i)%64))&h|int64(uint64(N)>>(uint(g)%64))&f|(int64(uint64(N)>>(uint(e)%64))&d|int64(uint64(N)>>(uint(c)%64))))^p*ah, p)
	A = af ^ br
	O = (A<<(uint(c)%64) | A&d<<(uint(e)%64) | (A&f<<(uint(g)%64) | A&h<<(uint(i)%64)) | (int64(uint64(A)>>(uint(i)%64))&h | int64(uint64(A)>>(uint(g)%64))&f | (int64(uint64(A)>>(uint(e)%64))&d | int64(uint64(A)>>(uint(c)%64))))) * r
	B = bs ^ (A*s ^ (O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64))))))
	P = (B<<(uint(c)%64) | B&d<<(uint(e)%64) | (B&f<<(uint(g)%64) | B&h<<(uint(i)%64)) | (int64(uint64(B)>>(uint(i)%64))&h | int64(uint64(B)>>(uint(g)%64))&f | (int64(uint64(B)>>(uint(e)%64))&d | int64(uint64(B)>>(uint(c)%64))))) * r
	q = P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64)))) ^ B*s
	Q = (q<<(uint(c)%64) | q&d<<(uint(e)%64) | (q&f<<(uint(g)%64) | q&h<<(uint(i)%64)) | (int64(uint64(q)>>(uint(i)%64))&h | int64(uint64(q)>>(uint(g)%64))&f | (int64(uint64(q)>>(uint(e)%64))&d | int64(uint64(q)>>(uint(c)%64))))) * ag
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_rotl(Q<<(uint(c)%64)|Q&d<<(uint(e)%64)|(Q&f<<(uint(g)%64)|Q&h<<(uint(i)%64))|(int64(uint64(Q)>>(uint(i)%64))&h|int64(uint64(Q)>>(uint(g)%64))&f|(int64(uint64(Q)>>(uint(e)%64))&d|int64(uint64(Q)>>(uint(c)%64))))^q*ah, q)
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 17179869184
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if am == al {
		C = al
		goto c
	}
	X = b + 152
	aG = 0
	U = aG
	Y = aG
	aH = 4
s:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	l = *(*int32)(unsafe.Add(a, uint32(bM+Y)))
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aI + 1
t:
	Fn434(m, b+64, l)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bN == 0 {
		goto u
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0))) = cn
d:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		T = U
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		T = U
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	T = U
b:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if T == 0 {
		goto v
	}
	aq = a3
	a4 = T
w:
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a5 {
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = a6
	if a6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
f:
	a7 = a4 + -1
	if a7 != 0 {
		aq = aq + 4
		a4 = a7
		goto w
	}
v:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b7 == 0 {
		goto x
	}
	m.Env.Free(m, a3)
	a = m.M
x:
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if as == 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a8 == 0 {
		goto y
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	cE = *(*int64)(unsafe.Add(a, uint32(at)))
	a9 = a8
	au = at + 8
	av = at
	aB = (cE ^ -1) & -9187201950435737472
z:
	if aB != 0 {
		bd = au
		ax = av
		ai = aB
		goto A
	}
	aw = au
	ba = av
B:
	bb = aw + 8
	bc = ba + -96
	cF = *(*int64)(unsafe.Add(a, uint32(aw)))
	bu = -9187201950435737472
	bv = cF & bu
	if bv == bu {
		aw = bb
		ba = bc
		goto B
	}
	bd = bb
	ax = bc
	ai = bv ^ -9187201950435737472
A:
	be = 0
	bf = ax + (be-int32(uint32(base.I32_wrap_i64(base.I64_ctz(ai)))>>3))*12
	b8 = *(*int32)(unsafe.Add(a, uint32(bf+-12)))
	if b8 == be {
		goto C
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(bf+-8)))
	m.Env.Free(m, b9)
	a = m.M
C:
	bg = a9 + -1
	if bg != 0 {
		a9 = bg
		au = bd
		av = ax
		aB = (ai + -1) & ai
		goto z
	}
y:
	bh = as * 12 & -8
	if bh+as == -25 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)))
	m.Env.Free(m, ca-bh+-16)
	a = m.M
	goto a
o:
	aA = m.Env.Malloc(m, l3)
	a = m.M
	if aA == 0 {
		goto n
	}
	if l3 == 0 {
		goto D
	}
	base.MemoryCopy(m, aA, l2, l3)
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = -1
	goto a
p:
	ae = m.Env.Malloc(m, int32(8))
	a = m.M
	if ae == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 40
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bm + 54574
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = -1
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bm + 493600
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
F:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cb
	cG = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cM
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = a2
	if C == 0 {
		goto G
	}
	ay = ad
	bi = C
H:
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	bj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bj {
		goto g
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bk
	if bk != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
g:
	bl = bi + -1
	if bl != 0 {
		ay = ay + 4
		bi = bl
		goto H
	}
G:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cc == 0 {
		goto a
	}
	m.Env.Free(m, ad)
	a = m.M
	goto a
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1732(m, b+64, ad, C)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b4 == 0 {
		goto I
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0))) = cz
	T = C
	goto b
J:
	Fn193(m, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	goto J
L:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U != bW {
		ap = aH
		goto i
	}
	ab = b + 52
	bX = m.G0
	S = bX - 16
	m.G0 = S
	an = 4
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	bY = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aT = aS << 1
	if uint32(an) < uint32(aT) {
		goto M
	}
	ao = an
N:
	aU = 4
	Fn259(m, S+an, aS, bY, ao, aU, aU)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if bZ != 1 {
		goto O
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Fn257(m, b0, b1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aL = m.Env.PyObject_Repr(m, l)
	a = m.M
	if aL != 0 {
		goto L
	}
	Z = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if Z == 0 {
		goto P
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[40])))
	if bR == 2 {
		goto Q
	}
	Fn187(m, b+191)
	a = m.M
Q:
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[41])))
	if bQ == bT {
		goto K
	}
	aa = b + 152
	aM = 0
	bU = m.G0
	aN = 48
	k = bU - aN
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(aM)
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+47)) = uint8(bV)
	Fn3039(m, k+36, k+47)
	a = m.M
	co = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(aa))) = cr
	m.G0 = k + aN
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = -1
	cs = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cv
	if aK == 0 {
		goto d
	}
	m.Env.Free(m, aJ)
	a = m.M
	goto d
P:
	Fn189(m, b+152)
	a = m.M
	goto R
i:
	*(*int32)(unsafe.Add(a, uint32(ap+Y))) = aL
	ac = U + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	Fn1121(m, b, b+64)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(am) < uint32(aX) {
		goto S
	}
	aY = aX
T:
	if uint32(ac) < uint32(aY) {
		U = ac
		Y = Y + 4
		aH = ap
		goto s
	}
	C = ac
	goto c
U:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ap = b3
	goto i
M:
	ao = aT
	goto N
O:
	b2 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ao
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = b2
	m.G0 = S + 16
	goto U
S:
	aY = am
	goto T
I:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn1733(m, b+104, ad, C, l2, l3)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b6 != 1 {
		goto F
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cD
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = -1
	if a2 == 0 {
		T = C
		goto b
	}
	m.Env.Free(m, a1)
	a = m.M
	T = C
	goto b
E:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ci, b, cj, G, az, ck, cl, cm, cn, co, H, d, aA, h, cp, cq int32
	var cr, aB, cs, aC, y, ct, cu, I, aD, aE, cv, cw, cx, cy, cz, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, cA, cB, cC, J, K, L int32
	var aQ, aR, N, aS, c, aT, O, cD, cE, cF, P, cG, cH, Q, R, S int32
	var aU, aV, aW, aX, cI, aY, aZ, v, cJ, cK, cL, cM, a0, cN, a1, cO int32
	var cP, T, U, V, a2, a3, a4, a5, w, a6, W, cQ, cR, cS, X, cT int32
	var cU, Y, Z, aa, a7, a8, a9, ba, cV, bb, ab, ac, cW, ad, ae, cX int32
	var cY, cZ, af, c0, c1, ag, ah, ai, bc, bd, be, bf, c2, bg, aj, c3 int32
	var c4, c5, ak, c6, c7, al, am, an, bh, bi, bj, bk, c8, bl, c9, n int32
	var da, db, z, bm, dc, o, dd, de, df, dg, bn, dh, di, dj, dk, dl int32
	var bo, dm, dn, do, dp, dq, dr, ds, A, dt, du, q, ao, bp, dv, dw int32
	var dx, bq, br, bs, dy, bt, bu, dz, B, dA, bv, bw, bx, by, dB, bz int32
	var dC, dD, p, bA, dE, ap, dF, dG, aq, bB, dH, dI, dJ, x, C, D int32
	var bC, bD, bE, bF, dK, ar, bG, dL, bH, bI, dM, dN, bJ, bK, bL, bM int32
	var bN, as, dO, dP, dQ, dR, dS, at, dT, bO, au, bP, bQ, dU, j, dV int32
	var bR, dW, k, dX, bS, dY, l, dZ, av, d0, i, bT, bU, d1, r, s int32
	var t, e, g, f, bV, d2, u, d3, bW, d4, d5, d6, bX, bY, d7 int32
	var E, d8, d9, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int64
	var el, em, F, aw, ax, ay, ch int64
	ci = m.G0
	b = ci - 832
	m.G0 = b
	cj = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[25])))
	if G <= -1 {
		goto w
	}
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[25]))) = G + 1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[52]))))
	if ck == 0 {
		goto x
	}
	Fn186(m)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	cl = m.G1
	Fn249(m, b+560, cl+498712, l1, l2, l3, b+8, 9)
	a = m.M
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	if d8 != 1 {
		goto y
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+592))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+588))
	co = *(*int32)(unsafe.Add(a, uint32(b)+584))
	e = cm
	g = co
	f = cn
a:
	if g != 1 {
		goto z
	}
	if f != 0 {
		goto A
	}
	m.Env.PyErr_SetRaisedException(m, e)
	a = m.M
B:
	bX = 0
C:
	bY = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[25]))) = d7 + -1
	m.G0 = b + 832
	return bX
b:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = r
	g = s
	f = t
	goto a
D:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	av = m.G1
	d0 = m.G0
	i = d0 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(i))) = av + 461977
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = av + 495508
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 831
	bT = m.G2
	ch = 32
	bU = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(bT+28)<<(uint(ch)%64) | base.I64_extend_i32_u(i+bU)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(bT+bU)<<(uint(ch)%64) | base.I64_extend_i32_u(i)
	d1 = m.G1
	Fn217(m, d1+3518, i+16, av+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bS = m.G1
	dY = m.G0
	l = dY - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bS + 202413
	dZ = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(dZ)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = bS + 523828
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn2772(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bR = m.G1
	dW = m.G0
	k = dW - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bR + 202413
	dX = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(dX)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bR + 523828
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2772(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bQ = m.G1
	dU = m.G0
	j = dU - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bQ + 202413
	dV = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(dV)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bQ + 523828
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2772(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dS = m.G0
	at = dS - 16
	m.G0 = at
	if G != -1 {
		goto J
	}
	dT = m.G2
	bO = 8
	au = m.G1
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = base.I64_extend_i32_u(dT+bO)<<32 | base.I64_extend_i32_u(au+525876)
	Fn217(m, au+3861, at+bO, au+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == H {
		goto I
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aA + 1
K:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		goto G
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+87)))
	if cq&16 != 0 {
		goto L
	}
	cr = m.G6
	aB = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aB {
		goto M
	}
	cs = m.G6
	*(*int32)(unsafe.Add(a, uint32(cs))) = aB + 1
M:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
N:
	y = m.Env.Malloc(m, int32(8))
	a = m.M
	if y == 0 {
		goto H
	}
	ct = m.G6
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	cu = m.G1
	I = 0
	aI = y
	aJ = cu + 526564
	aK = I
	aL = 1
	bZ = 0
	aM = I
	aN = I
	aO = 0
O:
	*(*uint8)(unsafe.Add(a, uint32(b)+588)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = aO
	aP = b + 429
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	*(*uint16)(unsafe.Add(a, uint32(b)+589)) = uint16(cA)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+591)) = uint8(cB)
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = aN | aK&255
	cC = m.G1
	Fn265(m, b+160, cC+52564, 10, b+560)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+176))
	K = *(*int32)(unsafe.Add(a, uint32(b)+180))
	L = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		e = L
		g = J
		f = K
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR == 0 {
		r = L
		s = J
		t = K
		goto b
	}
	e = L
	g = J
	f = K
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	N = *(*int32)(unsafe.Add(a, uint32(b)+560))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b0
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c == aS {
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
Q:
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if O == 0 {
		goto R
	}
	cD = m.G15
	if O != cD {
		goto S
	}
	P = 2
T:
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(cG)
	*(*uint8)(unsafe.Add(a, uint32(b)+193)) = uint8(P)
	aY = P
U:
	aZ = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if v == aZ {
		w = aZ
		goto d
	}
	cJ = m.G15
	if v == cJ {
		w = 0
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+87)))
	if cL&16 != 0 {
		goto V
	}
	cM = m.G6
	a0 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < a0 {
		goto W
	}
	cN = m.G6
	*(*int32)(unsafe.Add(a, uint32(cN))) = a0 + 1
W:
	a1 = b + 560
	cO = m.G6
	Fn274(m, a1, v, cO)
	a = m.M
	cP = m.G1
	Fn265(m, b+240, cP+53747, 5, a1)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+264))
	U = *(*int32)(unsafe.Add(a, uint32(b)+260))
	V = *(*int32)(unsafe.Add(a, uint32(b)+256))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	Fn686(m, b+112)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		e = T
		g = V
		f = U
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 == 0 {
		r = T
		s = V
		t = U
		goto b
	}
	e = T
	g = V
	f = U
	goto a
L:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aD + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 0
	aE = m.Env.PyUnicode_AsUTF8AndSize(m, h, b+560)
	a = m.M
	if aE != 0 {
		goto P
	}
	Fn239(m, b+400)
	a = m.M
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+428)))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+424))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+420))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+416))
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+404))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+400))
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	aI = cx
	aJ = cw
	aK = aF
	aL = cy
	bZ = d9
	aM = cv
	aN = aF & -256
	aO = cz
	goto O
R:
	cI = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+192)) = uint16(cI)
	aY = 2
	goto U
Y:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+774)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+766)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+758)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+750)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b4
	cH = m.G1
	Fn265(m, b+200, cH+53741, 6, b+560)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+224))
	R = *(*int32)(unsafe.Add(a, uint32(b)+220))
	S = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	Fn686(m, b+112)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		e = Q
		g = S
		f = R
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		e = Q
		g = S
		f = R
		goto a
	}
	r = Q
	s = S
	t = R
	goto b
S:
	Fn314(m, b+560, O)
	a = m.M
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+560)))
	if cE != 0 {
		goto Y
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+561)))
	P = cF
	goto T
d:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = w
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if W == a6 {
		goto Z
	}
	cQ = m.G15
	if W != cQ {
		goto aa
	}
	X = 2
ab:
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(cT)
	*(*uint8)(unsafe.Add(a, uint32(b)+273)) = uint8(X)
	bb = X
ac:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ac == ab {
		ad = ab
		goto o
	}
	cW = m.G15
	if ac == cW {
		ad = ab
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	ad = b + 52
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ae == 0 {
		goto ad
	}
	cX = m.G15
	if ae != cX {
		goto ae
	}
	af = 2
af:
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(c0)
	*(*uint8)(unsafe.Add(a, uint32(b)+313)) = uint8(af)
	bg = af
ag:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aj == 0 {
		goto ah
	}
	c3 = m.G15
	if aj != c3 {
		goto ai
	}
	ak = 2
aj:
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+352)) = uint8(c6)
	*(*uint8)(unsafe.Add(a, uint32(b)+353)) = uint8(ak)
	bl = ak
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = d
	if w != 0 {
		goto al
	}
	bz = 255
am:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	dD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+696)) = uint8(dD)
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= bA {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bA + 1
an:
	dE = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+742)) = uint8(dE)
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = ap
	*(*uint16)(unsafe.Add(a, uint32(b)+740)) = uint16(ap)
	*(*int64)(unsafe.Add(a, uint32(b)+732)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+722)) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(b)+721)) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(b)+720)) = uint8(dC)
	*(*uint8)(unsafe.Add(a, uint32(b)+719)) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(b)+718)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(b)+717)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(b)+716)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ad
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = b + 560
	Fn1878(m, b+744, dF+8, b+436, b+96, b+440, b+704)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if dG == -1 {
		goto ao
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bB + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = -1
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+74)))
	Fn1867(m, b+64, aq, 0, b+744, b+520, dH, dI)
	a = m.M
	x = 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	C = *(*int32)(unsafe.Add(a, uint32(b)+732))
	D = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if D == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bC {
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bD
	if bD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
e:
	if C == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bE {
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bF
	if bF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if dK == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if ar == 0 {
		goto g
	}
	bG = ar << 3
	if bG+ar == -17 {
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+568))
	m.Env.Free(m, dL-bG+-8)
	a = m.M
g:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[25])))
	if 0 < dN {
		goto ar
	}
	Fn224(m, p)
	a = m.M
h:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		as = x
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		as = x
		goto q
	}
	bN = x
as:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	as = bN
q:
	if as != 0 {
		goto i
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bX = dO
	goto C
V:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	w = b + 48
	goto d
Z:
	cV = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+272)) = uint16(cV)
	bb = 2
	goto ac
at:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+774)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+766)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+758)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+750)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b8
	cU = m.G1
	Fn265(m, b+280, cU+53787, 15, b+560)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+300))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+296))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto r
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	Fn686(m, b+112)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		e = Y
		g = aa
		f = Z
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba == 0 {
		r = Y
		s = aa
		t = Z
		goto b
	}
	e = Y
	g = aa
	f = Z
	goto a
aa:
	Fn314(m, b+560, W)
	a = m.M
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+560)))
	if cR != 0 {
		goto at
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+561)))
	X = cS
	goto ab
ad:
	c2 = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+312)) = uint16(c2)
	bg = 2
	goto ag
au:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+774)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+766)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+758)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+750)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cc
	c1 = m.G1
	Fn265(m, b+320, c1+52687, 8, b+560)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+344))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+340))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+336))
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto s
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	Fn686(m, b+112)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		e = ag
		g = ai
		f = ah
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf == 0 {
		r = ag
		s = ai
		t = ah
		goto b
	}
	e = ag
	g = ai
	f = ah
	goto a
ae:
	Fn314(m, b+560, ae)
	a = m.M
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+560)))
	if cY != 0 {
		goto au
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+561)))
	af = cZ
	goto af
ah:
	c8 = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+352)) = uint16(c8)
	bl = 2
	goto ak
av:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+774)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+766)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+758)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+750)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cg
	c7 = m.G1
	Fn265(m, b+360, c7+53765, 7, b+560)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+384))
	am = *(*int32)(unsafe.Add(a, uint32(b)+380))
	an = *(*int32)(unsafe.Add(a, uint32(b)+376))
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto t
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	Fn686(m, b+96)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		e = al
		g = an
		f = am
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk == 0 {
		r = al
		s = an
		t = am
		goto b
	}
	e = al
	g = an
	f = am
	goto a
ai:
	Fn314(m, b+560, aj)
	a = m.M
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+560)))
	if c4 != 0 {
		goto av
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+561)))
	ak = c5
	goto aj
i:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e = dP
	g = dR
	f = dQ
	goto a
al:
	c9 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = 0
	n = m.Env.PyUnicode_AsUTF8AndSize(m, c9, b+812)
	a = m.M
	if n != 0 {
		goto aw
	}
	Fn239(m, b+568)
	a = m.M
	ea = *(*int64)(unsafe.Add(a, uint32(b)+572))
	*(*int64)(unsafe.Add(a, uint32(b)+716)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+580))
	*(*int64)(unsafe.Add(a, uint32(b)+724)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+588))
	*(*int64)(unsafe.Add(a, uint32(b)+732)) = ec
	da = *(*int32)(unsafe.Add(a, uint32(b)+596))
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = da
	db = *(*int32)(unsafe.Add(a, uint32(b)+568))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = db
ax:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+714))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+706))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+722))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+730))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = em
	F = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+550)) = F
	aw = *(*int64)(unsafe.Add(a, uint32(b)+526))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+534))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+542))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+474)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+466)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+458)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+450)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	dz = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[25])))
	if 0 < dA {
		goto ay
	}
	Fn224(m, B)
	a = m.M
j:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto i
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by != 0 {
		goto i
	}
	bN = 1
	goto as
az:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+705)))
	bz = dB
	goto am
aw:
	z = b + 704
	bm = *(*int32)(unsafe.Add(a, uint32(b)+812))
	dc = m.G0
	o = dc - 16
	m.G0 = o
	switch bm + -5 {
	case 0:
		goto aA
	case 1:
		goto aB
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	dl = m.G2
	bo = 8
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(dl+bo)<<32 | base.I64_extend_i32_u(o)
	dm = m.G1
	Fn975(m, b+712, dm+30104, o+bo)
	a = m.M
	dn = 1
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(dn)
k:
	m.G0 = o + 16
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+704)))
	if dp != 1 {
		goto az
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 4294967296
	dq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = dq + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+820)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = b + 800
	dr = Fn438(m, b+560, b+812)
	a = m.M
	if dr != 0 {
		goto E
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+808))
	*(*int32)(unsafe.Add(a, uint32(b)+792)) = ds
	eh = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eh
	A = m.Env.Malloc(m, int32(12))
	a = m.M
	if A == 0 {
		goto D
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+792))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = dt
	ei = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(A))) = ei
	du = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if du == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+584))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+580))
	if ao == 0 {
		goto aC
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if bp == 0 {
		goto aD
	}
	m.T0[bp].(func(*base.Module, int32))(m, ao)
	a = m.M
aD:
	dv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dv == 0 {
		goto c
	}
	m.Env.Free(m, ao)
	a = m.M
c:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+740)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+712)) = uint8(bs)
	dy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = dy + 493696
	goto ax
aE:
	do = 512
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(do)
	goto k
aB:
	dg = *(*int32)(unsafe.Add(a, uint32(n)))
	bn = n + 4
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	if dg^1651666790|(dh^25705) != 0 {
		goto aF
	}
	di = 256
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(di)
	goto k
aA:
	dd = *(*int32)(unsafe.Add(a, uint32(n)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(n+4))))
	if dd^1869376609|(de^119) != 0 {
		goto v
	}
	df = 0
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(df)
	goto k
aF:
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	if dj^1869506409|(dk^25970) == 0 {
		goto aE
	}
	goto v
aC:
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[25])))
	if !(0 < dx) {
		Fn224(m, q)
		a = m.M
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
ay:
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto j
ao:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+748))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dJ
	x = 0
	goto aq
ar:
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto h
J:
	bP = m.G1
	Fn217(m, bP+205496, 125, bP+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	d5 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Fn190(m, f, d5, d6)
	a = m.M
	goto B
z:
	bV = m.G1
	d2 = m.G0
	u = d2 - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(u))) = bV + 205295
	d3 = m.G2
	bW = 8
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = base.I64_extend_i32_u(d3+bW)<<32 | base.I64_extend_i32_u(u)
	d4 = m.G1
	Fn217(m, d4+3861, u+bW, bV+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, be, b, V, W, I, X, Y, l, J, bf, bg, bh, Z, bi, n int32
	var aa, bj, bk, bl, bm, K, L, N, O, ab, ac, bn, s, ad, bo, bp int32
	var bq, br, t, u, v, w, ae, af, bs, bt, ag, ah, ai, P, bu, f int32
	var aj, ak, bv, bw, j, k, o, c, bx, x, al, am, an, by, bz, ao int32
	var y, g, z, bA, bB, bC, bD, bE, A, ap, bF, aq, d, bG, B, bH int32
	var bI, bJ, ar, as, C, bK, at, au, av, aw, ax, bL, bM, ay, bN, bO int32
	var bP, bQ, bR, az, bS, Q, bT, h, aA, aB, bU, D, p, E, bV, bW int32
	var bX, bY, bZ, F, aC, b0, aD, e, b1, G, aE, aF, b2, b3, b4, aG int32
	var aH, b5, b6, aI, b7, b8, b9, ca, cb, cc, R, cd, i, aJ, aK, ce int32
	var S, q, aL, aM, cf, cg, ch, ci, cj, ck, cl, T, r, aN, aO, cm int32
	var cn, co, cp, cq, cr, cs, U, ct, cu, cv, cw, cx, cy, cz, aP, aQ int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, aR, cO int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int64
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, aS, aT, aU, aV, dg int64
	var dh, di, dj, dk, dl, aW, dm, dn, do, dp, dq, dr, ds, dt, du, dv int64
	var dw, dx, dy, dz, dA, dB, dC, aX, aY, aZ, a0, dD, dE, dF, dG, dH int64
	var dI, a1, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW int64
	var dX, dY, dZ, a2, a3, a4, a5, d0, d1, d2, d3, d4, d5, d6, d7, d8 int64
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, a6, a7 int64
	var a8, a9, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int64
	var ba, bb, bc, bd, eB, eC, eD, eE, eF, eG int64
	var eH float64
	H = 0
	be = m.G0
	b = be - 448
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if V < H {
		goto p
	}
	W = 3
q:
	switch W + -2 {
	case 0, 1, 3:
		goto r
	case 2:
		goto s
	default:
	}
	I = m.Env.Malloc(m, int32(72))
	a = m.M
	if I == 0 {
		goto t
	}
	X = b + 328
	Fn2183(m, X, l2)
	a = m.M
	Y = b + 368
	Fn2184(m, Y, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = -1
	l = m.G1
	cA = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cE
	base.MemoryCopy(m, I, Y, int32(72))
	ag = I
	ah = 0
	ai = 1
u:
	x = ag
	al = ah
	am = ai
	an = 1
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = am
	cO = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cQ
	by = int32(uint32(x) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0+11))) = uint8(by)
	bz = int32(uint32(x) >> 8)
	*(*uint16)(unsafe.Add(a, uint32(l0)+9)) = uint16(bz)
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
c:
	m.G0 = b + 448
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y == 0 {
		goto d
	}
	g = m.Env.PyNumber_Remainder(m, c, y)
	a = m.M
	if g != 0 {
		goto w
	}
	z = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if z == 0 {
		goto x
	}
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[40])))
	if bC == 2 {
		goto y
	}
	Fn187(m, b+447)
	a = m.M
y:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[41])))
	if bB == bE {
		goto z
	}
	A = b + 256
	ap = 0
	bF = m.G0
	aq = 48
	d = bF - aq
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ap)
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bG)
	Fn3039(m, d+36, d+47)
	a = m.M
	cR = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = cU
	m.G0 = d + aq
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	B = b + 256
	cV = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c2
	bH = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bH
a:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
f:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(ao)
	goto e
B:
	if j&255 != 0 {
		goto e
	}
	ao = 0
	goto f
b:
	if k != -1 {
		x = j
		al = k
		am = o
		an = c
		goto v
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch bx {
	default:
		goto e
	case 1:
		goto B
	case 2:
		ao = j
		goto f
	}
C:
	bw = m.G1
	Fn167(m, bw+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	P = m.G1
	bu = m.G0
	f = bu - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 461977
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P + 495508
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 447
	aj = m.G2
	aR = 32
	ak = 8
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(aj+28)<<(uint(aR)%64) | base.I64_extend_i32_u(f+ak)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(aj+ak)<<(uint(aR)%64) | base.I64_extend_i32_u(f)
	bv = m.G1
	Fn217(m, bv+3518, f+16, P+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2187(m, b+368, l2)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if bn != 0 {
		goto E
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+372))
	Fn2209(m, b+328, s, l2)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ad == -1 {
		goto F
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cK
	bo = *(*int32)(unsafe.Add(a, uint32(b)+340))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+336))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+332))
	t = bp
	u = ad
	v = bo
	w = bq
G:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		j = t
		k = u
		o = v
		c = w
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		j = t
		k = u
		o = v
		c = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = t
	k = u
	o = v
	c = w
	goto b
s:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 4294967296
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bf + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 328
	eH = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	bg = Fn809(m, b+368, eH, J, J)
	a = m.M
	if bg != 0 {
		goto D
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+336))
	n = m.Env.PyUnicode_FromStringAndSize(m, Z, bi)
	a = m.M
	if n == 0 {
		goto C
	}
	Fn2209(m, b+368, n, l2)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if aa == -1 {
		goto H
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cH
	bj = *(*int32)(unsafe.Add(a, uint32(b)+380))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+376))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+372))
	K = bk
	L = aa
	N = bj
	O = bl
I:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if bh == 0 {
		j = K
		k = L
		o = N
		c = O
		goto b
	}
	m.Env.Free(m, Z)
	a = m.M
	j = K
	k = L
	o = N
	c = O
	goto b
p:
	W = V ^ -2147483648
	goto q
H:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+372))
	K = 1
	L = -1
	N = H
	O = bm
	goto I
E:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cN
	bs = *(*int32)(unsafe.Add(a, uint32(b)+380))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+376))
	ag = bt
	ah = 1
	ai = bs
	goto u
F:
	br = *(*int32)(unsafe.Add(a, uint32(b)+332))
	t = 1
	u = -1
	v = H
	w = br
	goto G
d:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D == 0 {
		goto h
	}
	p = m.Env.PyObject_RichCompare(m, c, D, int32(1))
	a = m.M
	if p != 0 {
		goto J
	}
	E = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if E == 0 {
		goto K
	}
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[40])))
	if bX == 2 {
		goto L
	}
	Fn187(m, b+447)
	a = m.M
L:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[41])))
	if bW == bZ {
		goto M
	}
	F = b + 296
	aC = 0
	b0 = m.G0
	aD = 48
	e = b0 - aD
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aC)
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(b1)
	Fn3039(m, e+36, e+47)
	a = m.M
	dm = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(F))) = dp
	m.G0 = e + aD
N:
	G = b + 296
	dq = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dt
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	du = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dB
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b3
	goto a
P:
	Q = m.G1
	bT = m.G0
	h = bT - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 461977
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Q + 495508
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 447
	aA = m.G2
	aW = 32
	aB = 8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(aA+28)<<(uint(aW)%64) | base.I64_extend_i32_u(h+aB)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(aA+aB)<<(uint(aW)%64) | base.I64_extend_i32_u(h)
	bU = m.G1
	Fn217(m, bU+3518, h+16, Q+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn193(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2019(m, b+16, g)
	a = m.M
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bI != 1 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = da
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bJ
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
x:
	Fn189(m, b+256)
	a = m.M
	goto A
Q:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if bK != 0 {
		goto R
	}
	if 1073741823 < C {
		goto i
	}
	at = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	av = Fn442(m)
	a = m.M
	aw = m.Env.PyObject_Str(m, y)
	a = m.M
	if aw != 0 {
		goto S
	}
	Fn239(m, b+376)
	a = m.M
	db = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = de
	ax = 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ax
	bL = m.G1
	bM = Fn425(m, y, b+328, b, bL+518148)
	a = m.M
	if av == 2 {
		goto U
	}
	m.Env.PyGILState_Release(m, av)
	a = m.M
U:
	ay = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[25]))) = bN + -1
	if bM != 0 {
		goto P
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bO
	df = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 11
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bP + 42581
	Fn2012(m, b+368, b+328)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if bQ != 0 {
		aS = *(*int64)(unsafe.Add(a, uint32(b)+400))
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = aS
		aT = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = aT
		aU = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = aU
		aV = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = aV
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+372)) = aV
		dg = *(*int64)(unsafe.Add(a, uint32(b)+368))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dg
		*(*int64)(unsafe.Add(a, uint32(b)+380)) = aU
		dh = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dh
		*(*int64)(unsafe.Add(a, uint32(b)+388)) = aT
		di = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = di
		*(*int64)(unsafe.Add(a, uint32(b)+396)) = aS
		dj = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dj
		bR = *(*int32)(unsafe.Add(a, uint32(b)+400))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bR
		Fn984(m, b+216)
		a = m.M
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bS
	dk = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -2147483625
	Fn2204(m, l0, b+328, l2)
	a = m.M
	goto a
R:
	if 1073741823 < C {
		goto d
	}
	az = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
S:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aw
	ax = au
	goto T
h:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if S == 0 {
		goto j
	}
	q = m.Env.PyObject_RichCompare(m, c, S, int32(0))
	a = m.M
	if q != 0 {
		goto V
	}
	Fn286(m, b+368)
	a = m.M
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if dJ != 1 {
		goto W
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dN
X:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dR
Y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dZ
	cg = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cg
	goto a
Z:
	R = m.G1
	cd = m.G0
	i = cd - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 461977
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R + 495508
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 447
	aJ = m.G2
	a1 = 32
	aK = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(aJ+28)<<(uint(a1)%64) | base.I64_extend_i32_u(i+aK)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(aJ+aK)<<(uint(a1)%64) | base.I64_extend_i32_u(i)
	ce = m.G1
	Fn217(m, ce+3518, i+16, R+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn193(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if b4 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 4294967296
	aG = Fn442(m)
	a = m.M
	aH = b + 368
	Fn345(m, aH, D)
	a = m.M
	b5 = m.G1
	b6 = Fn425(m, D, aH, b+216, b5+518148)
	a = m.M
	if aG == 2 {
		goto ab
	}
	m.Env.PyGILState_Release(m, aG)
	a = m.M
ab:
	aI = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[25]))) = b7 + -1
	if b6 != 0 {
		goto Z
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b8
	dC = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l1 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 2
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b9 + 330945
	Fn2012(m, b+368, b+216)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if ca != 1 {
		goto ac
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = a0
	dD = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = aZ
	dE = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = aY
	dF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = aX
	dG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dG
	cb = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cb
	Fn984(m, b)
	a = m.M
	goto a
J:
	Fn605(m, b+56, p)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if b2 == 0 {
		goto aa
	}
	goto O
K:
	Fn189(m, b+296)
	a = m.M
	goto N
ac:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cc
	dH = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -2147483626
	Fn2204(m, l0, b+328, l2)
	a = m.M
	goto a
j:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if T == 0 {
		goto l
	}
	r = m.Env.PyObject_RichCompare(m, c, T, int32(5))
	a = m.M
	if r != 0 {
		goto ad
	}
	Fn286(m, b+368)
	a = m.M
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if d6 != 1 {
		goto ae
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ea
af:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ee
ag:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ef = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = em
	cn = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cn
	goto a
ah:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if ch != 0 {
		goto j
	}
	Fn2015(m, b|4, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l1 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 2
	ci = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ci + 326718
	Fn2012(m, b+368, b+216)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if cj != 1 {
		goto ai
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = a5
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = a4
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = a3
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = a2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = d3
	ck = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ck
	Fn984(m, b)
	a = m.M
	goto a
V:
	Fn605(m, b+96, q)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if cf == 0 {
		goto ah
	}
	goto Y
W:
	Fn189(m, b+328)
	a = m.M
	goto X
ai:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cl
	d4 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -2147483627
	Fn2204(m, l0, b+328, l2)
	a = m.M
	goto a
l:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if U == 0 {
		goto n
	}
	Fn2018(m, b+176, c, U)
	a = m.M
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if ct == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	et = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eA
	cu = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cu
	goto a
ak:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	if co != 0 {
		goto l
	}
	Fn2015(m, b|4, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 2
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cp + 42592
	Fn2012(m, b+368, b+216)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if cq != 1 {
		goto al
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = a9
	en = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = a8
	eo = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = a7
	ep = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = a6
	eq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eq
	cr = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cr
	Fn984(m, b)
	a = m.M
	goto a
ad:
	Fn605(m, b+136, r)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aN {
		goto o
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aO
	if aO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if cm == 0 {
		goto ak
	}
	goto ag
ae:
	Fn189(m, b+328)
	a = m.M
	goto af
al:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cs
	er = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -2147483628
	Fn2204(m, l0, b+328, l2)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto c
aj:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	if cv != 0 {
		goto n
	}
	Fn2015(m, b|4, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l1 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 2
	cw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cw + 42594
	Fn2012(m, b+368, b+216)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if cx == 1 {
		ba = *(*int64)(unsafe.Add(a, uint32(b)+400))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
		bb = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = bb
		bc = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = bc
		bd = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = bd
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+372)) = bd
		eB = *(*int64)(unsafe.Add(a, uint32(b)+368))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eB
		*(*int64)(unsafe.Add(a, uint32(b)+380)) = bc
		eC = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eC
		*(*int64)(unsafe.Add(a, uint32(b)+388)) = bb
		eD = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eD
		*(*int64)(unsafe.Add(a, uint32(b)+396)) = ba
		eE = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eE
		cy = *(*int32)(unsafe.Add(a, uint32(b)+400))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cy
		Fn984(m, b)
		a = m.M
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cz
	eF = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -2147483629
	Fn2204(m, l0, b+328, l2)
	a = m.M
	goto a
}
func Fn2659(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, eJ, b, eK, cc, aA, cd, eL, ce, eM, eN, c, h, cf, cg, O int32
	var ch, aB, bj, ci, cj, ck, cl, cm, cn, P, co, cp, bk, eO, bl, eP int32
	var eQ, eR, bm, cq, cr, bn, cs, ct, cu, cv, cw, bo, cx, cy, bp, cz int32
	var eS, cA, cB, aC, aD, eT, eU, eV, cC, eW, eX, cD, cE, cF, cG, cH int32
	var cI, cJ, bq, br, Q, bs, ac, ad, r, ae, R, af, cK, bt, eY, cL int32
	var cM, cN, k, S, cO, cP, cQ, cR, cS, eZ, cT, cU, cV, cW, bu, cX int32
	var e0, cY, cZ, c0, c1, c2, c3, e1, c4, H, e2, c5, aE, c6, c7, e3 int32
	var e4, e5, bv, bw, e6, c8, ag, e7, e8, T, e9, c9, fa, fb, bx, fc int32
	var s, da, db, fd, fe, aF, ff, fg, fh, fi, dc, y, fj, fk, aG, fl int32
	var fm, by, bz, dd, de, U, df, dg, dh, bA, di, dj, bB, dk, ah, V int32
	var bC, dl, ai, bD, dm, dn, aj, fn, do, dp, dq, dr, I, aH, aI, aJ int32
	var ds, bE, dt, ak, bF, du, al, W, bG, dv, dw, am, fo, dx, dy, dz int32
	var dA, J, aK, aL, aM, dB, fp, o, z, bH, aN, l, aO, dC, fq, fr int32
	var bI, bJ, aP, aQ, aR, dD, fs, ft, dE, dF, dG, dH, aS, dI, dJ, fu int32
	var dK, aT, fv, aU, fw, d, fx, fy, fz, fA, fB, fC, fD, dL, bK, fE int32
	var an, fF, dM, dN, fG, dO, fH, fI, dP, fJ, dQ, dR, aV, fK, fL, fM int32
	var dS, fN, bL, dT, p, dU, i, ao, aW, ap, fO, bM, aq, q, ar, aX int32
	var t, aY, dV, X, aZ, fP, fQ, fR, dW, dX, fS, Y, K, as, x, dY int32
	var bN, fT, at, L, bO, bP, fU, dZ, bQ, d0, bR, a0, au, bS, bT, d1 int32
	var fV, fW, bU, fX, u, d2, d3, fY, fZ, f0, d4, A, f1, f2, f3, f4 int32
	var d5, B, f5, f6, f7, f8, d6, C, f9, ga, d7, gb, D, gc, d8, gd int32
	var ge, d9, E, gf, gg, Z, gh, av, gi, a1, gj, e, n, v, a2, ea int32
	var gk, a3, aw, aa, bV, gl, gm, gn, eb, F, gp, gq, bW, ec, bX, ed int32
	var gr, gs, ab, gt, gu, gv, gw, N, gx, ee, gy, ax, gz, g, w, ay int32
	var a4, ef, gA, gB, eg, eh, ei, ej, ek, el, em, en, a5, gC, gD, eo int32
	var G, gE, gF, ep, eq, a6, a7, a8, a9, ba, bY, bb, bc, bd, be, bf int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, f, er, gG, gH, es int32
	var et, eu, ev, ew, bg, gI, gJ, gK, gL, b9, ex, ey, gM, ez, ca, bh int64
	var eA, eB, gN, gO, gP, az, eC, eD, eE, eF, eG, gQ, gR, eH, eI, bi int64
	var cb int64
	_, _, _ = fn, fo, fp
	j = 0
	et = 0
	eJ = m.G0
	b = eJ - 80
	m.G0 = b
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+389)))
	if eK != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = b + 80
	return
t:
	cc = 0
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+388)))
	if aA == cc {
		goto u
	}
	cd = 0
	az = 0
	i = cd
	ao = cd
	aW = j
	ap = j
h:
	fO = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+380))
	if 3 < uint32(bM) {
		e = cc
		n = aW
		v = ap
		goto b
	}
	aq = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)+376))
	ar = aq - q
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+372))
	t = -256
	aY = aq
	dV = ap
v:
	if t != 0 {
		goto w
	}
	e = aq
	n = ar
	v = dV
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	ea = 0
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+295)))
	if gk == 1 {
		goto x
	}
	g = ea
	w = v
c:
	ay = base.I32_wrap_i64(az) | (fO + 519332)
	a4 = base.I32_wrap_i64(int64(uint64(az) >> 32))
	if e == 0 {
		goto y
	}
	ef = ao & base.B2i32(2 < uint32(bM))
	if g == 0 {
		goto z
	}
	if ef&base.B2i32(2 < uint32(a2)) != 0 {
		goto A
	}
	if uint32(bM) < uint32(a2) {
		goto m
	}
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+384)))
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+292)))
	if uint32(gA) <= uint32((gB+50)&65535) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	eg = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = eg + -1
	if eg != 1 {
		goto d
	}
	Fn2666(m, e, n)
	a = m.M
d:
	if i == 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = en + -1
	if en != 1 {
		goto a
	}
B:
	Fn2666(m, i, ay)
	a = m.M
	goto a
C:
	Fn2748(m, c, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f = m.Env.Malloc(m, int32(80))
	a = m.M
	if f != 0 {
		goto D
	}
	Fn2748(m, 80, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bf = m.Env.Malloc(m, bY)
	a = m.M
	if bf == 0 {
		goto C
	}
	if c == 0 {
		bZ = a6
		b0 = a7
		b1 = a8
		cb = bi
		b2 = a9
		b3 = ba
		b4 = bb
		b5 = bf
		b6 = bc
		b7 = bd
		b8 = be
		goto i
	}
	base.MemoryCopy(m, bf, h, c)
	bZ = a6
	b0 = a7
	b1 = a8
	cb = bi
	b2 = a9
	b3 = ba
	b4 = bb
	b5 = bf
	b6 = bc
	b7 = bd
	b8 = be
	goto i
n:
	a6 = ep
	a7 = aD
	a8 = Q
	bi = ca
	a9 = eq
	ba = aC
	bY = c
	bb = by
	bc = o
	bd = aF
	be = bz
	goto j
e:
	gC = m.G1
	gD = m.G0
	eo = 32
	G = gD - eo
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = a5
	gE = m.G2
	eI = base.I64_extend_i32_u(gE+eo) << 32
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = eI | base.I64_extend_i32_u(G+8)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = eI | base.I64_extend_i32_u(G+12)
	gF = m.G1
	Fn217(m, gF+1375, G+16, gC+521220)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	a1 = m.Env.Malloc(m, int32(12))
	a = m.M
	if a1 == 0 {
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(a1)+8)) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(a1))) = 4294967297
	gj = m.G1
	e = a1
	n = gj + 521160
	v = as
	goto b
G:
	av = m.Env.Malloc(m, int32(12))
	a = m.M
	if av == 0 {
		goto H
	}
	*(*uint8)(unsafe.Add(a, uint32(av)+9)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(av)+8)) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(av))) = 4294967297
	gi = m.G1
	e = av
	n = gi + 521180
	v = at
	goto b
I:
	Z = m.Env.Malloc(m, int32(12))
	a = m.M
	if Z == 0 {
		goto J
	}
	*(*uint8)(unsafe.Add(a, uint32(Z)+10)) = uint8(bP)
	*(*uint8)(unsafe.Add(a, uint32(Z)+9)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(Z)+8)) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(Z))) = 4294967297
	gh = m.G1
	e = Z
	n = gh + 521200
	v = a0
	goto b
K:
	d8 = 3
	gd = m.G1
	ge = m.G0
	d9 = 32
	E = ge - d9
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = d8
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = d8
	gf = m.G2
	eG = base.I64_extend_i32_u(gf+d9) << 32
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = eG | base.I64_extend_i32_u(E+8)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = eG | base.I64_extend_i32_u(E+12)
	gg = m.G1
	Fn217(m, gg+1375, E+16, gd+521236)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn2748(m, 56, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	d7 = m.G1
	gb = m.G0
	D = gb - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = d7 + 211082
	gc = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(gc)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = d7 + 524780
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = D + 12
	Fn2772(m, D+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	f7 = m.G1
	f8 = m.G0
	d6 = 32
	C = f8 - d6
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bG
	f9 = m.G2
	eF = base.I64_extend_i32_u(f9+d6) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = eF | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = eF | base.I64_extend_i32_u(C+12)
	ga = m.G1
	Fn217(m, ga+1375, C+16, f7+529032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	f3 = m.G1
	f4 = m.G0
	d5 = 32
	B = f4 - d5
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bD
	f5 = m.G2
	eE = base.I64_extend_i32_u(f5+d5) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = eE | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = eE | base.I64_extend_i32_u(B+12)
	f6 = m.G1
	Fn217(m, f6+1375, B+16, f3+529032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	fZ = m.G1
	f0 = m.G0
	d4 = 32
	A = f0 - d4
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aG
	f1 = m.G2
	eD = base.I64_extend_i32_u(f1+d4) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = eD | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = eD | base.I64_extend_i32_u(A+12)
	f2 = m.G1
	Fn217(m, f2+1375, A+16, fZ+526956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	fW = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(fW)
	bU = m.G1
	fX = m.G0
	u = fX - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(u))) = bU + 475994
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bU + 518852
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 79
	d2 = m.G2
	eC = 32
	d3 = 8
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = base.I64_extend_i32_u(d2+28)<<(uint(eC)%64) | base.I64_extend_i32_u(u+d3)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = base.I64_extend_i32_u(d2+d3)<<(uint(eC)%64) | base.I64_extend_i32_u(u)
	fY = m.G1
	Fn217(m, fY+3518, u+16, bU+527500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	if eL == -1 {
		goto R
	}
	ce = 1
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	if eM != ce {
		goto S
	}
	eN = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(l1)+312))
	if c != 0 {
		goto T
	}
	bZ = l1
	b0 = 0
	b1 = aA
	cb = et
	b2 = j
	b3 = ce
	b4 = eN + 319
	b5 = 1
	b6 = j
	b7 = j
	b8 = j
	goto i
R:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = dN
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	if fG != -1 {
		goto U
	}
	dO = 0
	az = 0
	i = dO
	ao = dO
	aW = j
	ap = j
	goto h
S:
	dL = 0
	bK = m.G1
	fE = m.G0
	an = fE - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = l1 + 316
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bK + 461916
	fF = m.G1
	dM = fF + 521820
	Fn784(m, dL, an+8, dM, an+12, dM, dL, bK, bK+521052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	cf = m.G2
	cg = 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if c == cg {
		a6 = l1
		a7 = O
		a8 = aA
		bi = et
		a9 = O
		ba = 1
		bY = cg
		bb = cf + 320
		bc = cf
		bd = j
		be = j
		goto j
	}
	ch = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	bj = O<<(uint(ch)%32) + aB
	ci = 2
	if c == ci {
		aC = ci
		aD = bj
		goto o
	}
	cj = 2
	ck = h + cj
	cl = c + -2
	cm = cl & 3
	if uint32(c) < 6 {
		ct = cj
		cu = ck
		cv = bj
		goto V
	}
	cn = 2
	P = ck
	co = cl & -4
	cp = bj
W:
	bk = 2
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	bl = 1
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(P+bl))))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(P+bk))))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(P+3))))
	bm = (cp<<(uint(bk)%32)+eO<<(uint(bl)%32)+eP)<<(uint(bk)%32) + eQ<<(uint(bl)%32) + eR
	cq = 4
	cr = P + cq
	bn = cn << (uint(cq) % 32)
	cs = co + -4
	if cs != 0 {
		cn = bn
		P = cr
		co = cs
		cp = bm
		goto W
	}
	if cm == 0 {
		aC = bn
		aD = bm
		goto o
	}
	ct = bn
	cu = cr
	cv = bm
V:
	cw = ct
	bo = cu
	cx = cm
	cy = cv
X:
	bp = 1
	cz = cw << (uint(bp) % 32)
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	cA = cy<<(uint(bp)%32) + eS
	cB = cx + -1
	if cB != 0 {
		cw = cz
		bo = bo + bp
		cx = cB
		cy = cA
		goto X
	}
	aC = cz
	aD = cA
o:
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(eT)
	eU = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+78)) = uint8(eU)
	eV = m.G1
	cC = eV + 211520
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(cC+aB))))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(cC+O))))
	if uint32(eW) < uint32(eX) {
		goto Y
	}
	cF = O
	cG = 0
	cH = aB
	cI = ch
Z:
	cJ = 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1095216660480
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	br = cF
	bs = cG
	ad = cH
	ae = cJ
	af = cI
	bq = br
	Q = bs
	ac = ad
	r = ae
	R = af
p:
	if r != 0 {
		goto aa
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cK == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cK + -1
	bt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bt == eY {
		goto k
	}
	cL = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bt + cL
	cM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cM + cL
	c4 = bt
	H = cM
ab:
	e2 = m.G1
	c5 = e2 + 211520
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5+aE))))
	c7 = bq & 255
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c5+c7))))
	if uint32(c6) < uint32(e3) {
		goto ac
	}
	if aE == c7 {
		bv = ac
		bw = R
		goto q
	}
	e4 = m.G1
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4+211520+ac&255))))
	if uint32(e5) <= uint32(c6) {
		bv = ac
		bw = R
		goto q
	}
	if 255 < uint32(H) {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+78)) = uint8(H)
	bv = aE
	bw = H
q:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ad = bv
	ae = e6
	af = bw
	ac = ad
	r = ae
	R = af
	goto p
Y:
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+78)) = uint8(cD)
	cE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(cE)
	cF = aB
	cG = cE
	cH = O
	cI = cD
	goto Z
ad:
	if uint32(c) <= uint32(ag) {
		goto ae
	}
	fe = m.G1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h+ag))))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fe+211520+aF))))
	fg = m.G2
	if uint32(ff) <= 250 {
		goto af
	}
	by = fg + 321
	bz = j
ag:
	dd = c & 3
	if uint32(c) < 4 {
		ex = 0
		dh = h
		goto ah
	}
	de = c & -4
	ew = 0
	U = h
ai:
	bg = 1
	gI = int64(*(*uint8)(unsafe.Add(a, uint32(U+3))))
	gJ = int64(*(*uint8)(unsafe.Add(a, uint32(U+2))))
	gK = int64(*(*uint8)(unsafe.Add(a, uint32(U+1))))
	gL = int64(*(*uint8)(unsafe.Add(a, uint32(U))))
	b9 = bg<<(uint(gI)%64) | (bg<<(uint(gJ)%64) | (bg<<(uint(gK)%64) | (bg<<(uint(gL)%64) | ew)))
	df = U + 4
	dg = de + -4
	if dg != 0 {
		de = dg
		ew = b9
		U = df
		goto ai
	}
	if dd == 0 {
		ca = b9
		goto aj
	}
	ex = b9
	dh = df
ah:
	ey = ex
	bA = dh
	di = dd
ak:
	gM = int64(*(*uint8)(unsafe.Add(a, uint32(bA))))
	ez = int64(1)<<(uint(gM)%64) | ey
	dj = di + -1
	if dj != 0 {
		ey = ez
		bA = bA + 1
		di = dj
		goto ak
	}
	ca = ez
aj:
	bB = 1
	dk = 0
	ah = dk
	V = bB
	bC = dk
	dl = bB
	ai = bB
al:
	bD = bC + ah
	if uint32(c) <= uint32(bD) {
		goto O
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(h+dl))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(h+bD))))
	if uint32(dm) < uint32(dn) {
		goto am
	}
	aj = bC + 1
	if uint32(dn) < uint32(dm) {
		goto an
	}
	fn = base.B2i32(aj == V)
	if aj == V {
		goto ao
	}
	do = aj
ap:
	if aj == V {
		goto aq
	}
	dp = 0
ar:
	I = ah
	aH = V
	aI = do
	aJ = dp + ai
r:
	ds = aJ + aI
	if uint32(ds) < uint32(c) {
		ah = I
		V = aH
		bC = aI
		dl = ds
		ai = aJ
		goto al
	}
	bE = 1
	dt = 0
	ak = dt
	bF = dt
	du = bE
	al = bE
	W = bE
as:
	bG = bF + ak
	if uint32(c) <= uint32(bG) {
		goto N
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(h+du))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(h+bG))))
	if uint32(dw) < uint32(dv) {
		goto at
	}
	am = bF + 1
	if uint32(dv) < uint32(dw) {
		goto au
	}
	fo = base.B2i32(am == W)
	if am == W {
		goto av
	}
	dx = am
aw:
	if am == W {
		goto ax
	}
	dy = 0
ay:
	J = ak
	aK = dx
	aL = dy + al
	aM = W
s:
	dB = aL + aK
	if uint32(dB) < uint32(c) {
		ak = J
		bF = aK
		du = dB
		al = aL
		W = aM
		goto as
	}
	fp = base.B2i32(uint32(J) < uint32(I))
	if uint32(J) < uint32(I) {
		goto az
	}
	o = J
aA:
	z = c - o
	if uint32(z) < uint32(o) {
		goto aB
	}
	bH = z
aC:
	aN = 1
	if uint32(c) <= uint32(o<<(uint(aN)%32)) {
		aS = aN
		goto f
	}
	if uint32(c) < uint32(o) {
		goto M
	}
	if uint32(J) < uint32(I) {
		goto aD
	}
	l = aM
aE:
	if uint32(z) < uint32(l) {
		goto aF
	}
	if uint32(l) < uint32(o) {
		aS = aN
		goto f
	}
	if 4 <= uint32(o) {
		goto aG
	}
	aP = h + l
	aQ = h
	aR = o
aH:
	dD = 1
	if uint32(aR) <= uint32(dD) {
		dF = aP
		dG = aQ
		dH = aR
		goto aI
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if fs != ft {
		aS = dD
		goto f
	}
	dE = 2
	dF = aP + dE
	dG = aQ + dE
	dH = aR + -2
aI:
	if dH != 0 {
		goto aJ
	}
	ep = l
	eq = 0
	goto n
aK:
	fb = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(fb)
	bx = m.G1
	fc = m.G0
	s = fc - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(s))) = bx + 475994
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bx + 518852
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b + 79
	da = m.G2
	eu = 32
	db = 8
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = base.I64_extend_i32_u(da+28)<<(uint(eu)%64) | base.I64_extend_i32_u(s+db)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = base.I64_extend_i32_u(da+db)<<(uint(eu)%64) | base.I64_extend_i32_u(s)
	fd = m.G1
	Fn217(m, fd+3518, s+16, bx+527516)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*uint8)(unsafe.Add(a, uint32(b)+78)) = uint8(Q)
	if 255 < uint32(H) {
		goto aK
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(H)
	fa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	br = aE
	bs = H
	ad = bq
	ae = fa
	af = Q
	bq = br
	Q = bs
	ac = ad
	r = ae
	R = af
	goto p
k:
	c8 = 255
	ag = Q & c8
	if ag != R&c8 {
		goto ad
	}
	e7 = m.G1
	e8 = m.G0
	T = e8 - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = b + 78
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = b + 77
	e9 = m.G1
	c9 = e9 + 518692
	Fn784(m, 1, T+8, c9, T+12, c9, 0, T, e7+527468)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	cN = b + 16
	k = b + 24
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(r) < uint32(S) {
		goto aL
	}
	if S != 0 {
		goto aM
	}
aN:
	cZ = r
	c0 = 0
aO:
	c1 = cZ
	c2 = c0
aP:
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(cN))) = c1
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c3 == 0 {
		goto k
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c4 = c3
	H = e1
	goto ab
aM:
	cU = *(*int32)(unsafe.Add(a, uint32(k)))
	cV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cW = S + -1
	bu = cV - cU
	if uint32(cW) < uint32(bu) {
		goto aQ
	}
	cX = cV
aR:
	*(*int32)(unsafe.Add(a, uint32(k))) = cX
	if uint32(bu) <= uint32(cW) {
		goto aS
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = e0 + S
aS:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cY
	cZ = bu
	c0 = cY
	goto aO
aL:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = S + (r ^ -1)
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	cP = cO + r
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cR = cQ - cO
	if uint32(r) < uint32(cR) {
		goto aT
	}
	cS = cQ
aU:
	*(*int32)(unsafe.Add(a, uint32(k))) = cS
	if uint32(cR) <= uint32(r) {
		goto aN
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cT = eZ + r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cT + 1
	c1 = cT
	c2 = cP
	goto aP
aT:
	cS = cP + 1
	goto aU
aQ:
	cX = cU + S
	goto aR
af:
	aG = R & 255
	if uint32(c) <= uint32(aG) {
		goto P
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(h+aG))))
	fm = m.G2
	by = fm + 322
	bz = aF<<16 | fl<<24 | aG<<8 | ag
	goto ag
ae:
	fh = m.G1
	fi = m.G0
	dc = 32
	y = fi - dc
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ag
	fj = m.G2
	ev = base.I64_extend_i32_u(fj+dc) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = ev | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = ev | base.I64_extend_i32_u(y+12)
	fk = m.G1
	Fn217(m, fk+1375, y+16, fh+526940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	dr = 1
	I = ai
	aH = dr
	aI = 0
	aJ = ai + dr
	goto r
an:
	dq = aj + ai
	I = ah
	aH = dq - ah
	aI = 0
	aJ = dq
	goto r
ao:
	do = 0
	goto ap
aq:
	dp = V
	goto ar
at:
	dA = 1
	J = al
	aK = 0
	aL = al + dA
	aM = dA
	goto s
au:
	dz = am + al
	J = ak
	aK = 0
	aL = dz
	aM = dz - ak
	goto s
av:
	dx = 0
	goto aw
ax:
	dy = W
	goto ay
az:
	o = I
	goto aA
aB:
	bH = o
	goto aC
aF:
	aT = 0
	fv = m.G1
	aU = fv + 524796
	fw = m.G0
	d = fw - 32
	m.G0 = d
	if uint32(z) < uint32(aT) {
		goto aV
	}
	if uint32(z) < uint32(l) {
		goto aW
	}
	fx = m.G2
	bh = base.I64_extend_i32_u(fx+32) << 32
	if uint32(aT) <= uint32(l) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bh | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bh | base.I64_extend_i32_u(d+8)
	fy = m.G1
	Fn217(m, fy+1206, d+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	fu = base.B2i32(dI != dJ)
	if dI != dJ {
		goto aY
	}
	dK = l
aZ:
	ep = dK
	eq = fu
	goto n
f:
	a6 = bH
	a7 = aD
	a8 = Q
	bi = ca
	a9 = aS
	ba = aC
	bY = c
	bb = by
	bc = o
	bd = aF
	be = bz
	goto j
aD:
	l = aH
	goto aE
aG:
	aO = h
	dC = o
a0:
	fq = *(*int32)(unsafe.Add(a, uint32(aO+l)))
	fr = *(*int32)(unsafe.Add(a, uint32(aO)))
	if fq != fr {
		aS = aN
		goto f
	}
	bI = aO + 4
	bJ = dC + -4
	if 3 < uint32(bJ) {
		aO = bI
		dC = bJ
		goto a0
	}
	aP = bI + l
	aQ = bI
	aR = bJ
	goto aH
aY:
	dK = bH
	goto aZ
aX:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bh | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bh | base.I64_extend_i32_u(d+8)
	fD = m.G1
	Fn217(m, fD+1881, d+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	fB = m.G2
	eB = base.I64_extend_i32_u(fB+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eB | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eB | base.I64_extend_i32_u(d+8)
	fC = m.G1
	Fn217(m, fC+1881, d+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	fz = m.G2
	eA = base.I64_extend_i32_u(fz+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eA | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eA | base.I64_extend_i32_u(d+8)
	fA = m.G1
	Fn217(m, fA+1824, d+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	fH = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	Fn2665(m, b+24, l1+324)
	a = m.M
	dP = base.B2i32(uint32(fH) < 17) & base.B2i32(1 < uint32(fI))
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fJ == -1 {
		az = 0
		i = dN
		ao = dP
		aW = j
		ap = j
		goto h
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fK = *(*int32)(unsafe.Add(a, uint32(aV)+36))
	fL = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(aV)+28))
	gN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gP = *(*int64)(unsafe.Add(a, uint32(b)+24))
	p = m.Env.Malloc(m, int32(56))
	a = m.M
	if p == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = gN
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = dS
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = fN
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = bL
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = aV
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = gO
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = dQ
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = dT
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = gP
	*(*int64)(unsafe.Add(a, uint32(p))) = 4294967297
	if bL != 0 {
		goto a1
	}
	dU = 0
a2:
	az = base.I64_extend_i32_u(fM<<2+dU+fK+(fL+dT)*12+dR<<3) << 32
	i = p
	ao = dP
	aW = dR
	ap = bL
	goto h
a1:
	dU = dS
	goto a2
g:
	if uint32(K) <= 127 {
		goto a3
	}
	e = aq
	n = ar
	v = X
	goto b
a4:
	Y = t + 258
	K = t + 257
	goto g
a5:
	Y = aY | 1
	K = t + 256
	goto g
a6:
	Y = aY | 3
	K = t + 258
	goto g
a7:
	Y = dX
	K = t + 259
	goto g
w:
	X = ar + t
	if X == -256 {
		goto l
	}
	aZ = aX + t
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+256))))
	if fP != 0 {
		goto a5
	}
	if X == -257 {
		goto l
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+257))))
	if fQ != 0 {
		goto a4
	}
	if X == -258 {
		goto l
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+258))))
	if fR != 0 {
		goto a6
	}
	if X != -259 {
		goto a8
	}
l:
	a5 = q
	goto e
a8:
	dW = 4
	dX = aY + dW
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+259))))
	if fS == 0 {
		t = t + dW
		aY = dX
		dV = X
		goto v
	}
	goto a7
a3:
	if uint32(q) < uint32(Y) {
		goto a9
	}
	as = q
ba:
	x = Y
bb:
	if x == 256 {
		goto F
	}
	if as == x {
		a5 = as
		goto e
	}
	dY = 1
	bN = x + dY
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(aX+x))))
	if fT != dY {
		x = bN
		goto bb
	}
	if 127 < uint32(x) {
		e = aq
		n = ar
		v = as
		goto b
	}
	es = 0
	if uint32(q) < uint32(bN) {
		goto bc
	}
	at = q
bd:
	L = x + es
be:
	if L == 255 {
		goto G
	}
	if es-at+L == -1 {
		a5 = at
		goto e
	}
	bO = 1
	bP = L + bO
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(aX+L+bO))))
	if fU != bO {
		L = bP
		goto be
	}
	dZ = 0
	if uint32(bP) <= 127 {
		goto bf
	}
	e = dZ
	n = ar
	v = at
	goto b
a9:
	as = Y
	goto ba
bc:
	at = bN
	goto bd
bf:
	bQ = L + 2
	if uint32(bQ) < uint32(q) {
		goto bg
	}
	d0 = bQ
bh:
	bR = L + 2
	if uint32(q) < uint32(bR) {
		goto bi
	}
	a0 = q
bj:
	au = bR
	bS = bQ + aX
bk:
	if au == 256 {
		goto I
	}
	if d0 == au {
		a5 = a0
		goto e
	}
	bT = 1
	d1 = au + bT
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if fV != bT {
		au = d1
		bS = bS + bT
		goto bk
	}
	if uint32(au) <= 127 {
		goto K
	}
	e = dZ
	n = d1
	v = a0
	goto b
bg:
	d0 = q
	goto bh
bi:
	a0 = bR
	goto bj
J:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if 3 < uint32(a2) {
		g = ea
		w = v
		goto c
	}
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(a3)
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(a3)
	aw = a3
	aa = a3
bl:
	bV = l1 + 256 + int32(uint32(aw&128)>>3)
	gQ = *(*int64)(unsafe.Add(a, uint32(bV)))
	gR = *(*int64)(unsafe.Add(a, uint32(bV+8)))
	m.Env.X__lshrti3(m, b, gQ, gR, aw&127)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(b)))
	if gl&1 == 0 {
		bW = aa
		goto bm
	}
	if 2 < uint32(aa) {
		goto bn
	}
	*(*uint8)(unsafe.Add(a, uint32(b+24+aa))) = uint8(aw)
	bW = aa + 1
bm:
	ec = 255
	bX = aw&ec + 1
	if bX&ec == bX {
		aw = bX
		aa = bW
		goto bl
	}
	switch bW {
	case 0:
		g = 0
		w = bV
		goto c
	case 1:
		goto bo
	case 2:
		goto bp
	case 3:
		goto bq
	default:
	}
	ed = m.G1
	Fn217(m, ed+211340, 81, ed+521128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	gm = m.G1
	gn = m.G0
	eb = 32
	F = gn - eb
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aa
	gp = m.G2
	eH = base.I64_extend_i32_u(gp+eb) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = eH | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = eH | base.I64_extend_i32_u(F+12)
	gq = m.G1
	Fn217(m, gq+1375, F+16, gm+521144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	Fn2748(m, 268, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn2748(m, 268, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ee))))
	ax = m.Env.Malloc(m, int32(12))
	a = m.M
	if ax == 0 {
		goto br
	}
	*(*uint8)(unsafe.Add(a, uint32(ax)+9)) = uint8(gy)
	*(*uint8)(unsafe.Add(a, uint32(ax)+8)) = uint8(ee)
	*(*int64)(unsafe.Add(a, uint32(ax))) = 4294967297
	gz = m.G1
	g = ax
	w = gz + 521068
	goto c
bq:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	N = m.Env.Malloc(m, int32(268))
	a = m.M
	if N == 0 {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(N))) = 4294967297
	base.MemoryCopy(m, N+8, l1, int32(256))
	*(*uint8)(unsafe.Add(a, uint32(N)+266)) = uint8(gu)
	*(*uint8)(unsafe.Add(a, uint32(N)+265)) = uint8(gv)
	*(*uint8)(unsafe.Add(a, uint32(N)+264)) = uint8(gw)
	gx = m.G1
	g = N
	w = gx + 521108
	goto c
bp:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	ab = m.Env.Malloc(m, int32(268))
	a = m.M
	if ab == 0 {
		goto bt
	}
	*(*int64)(unsafe.Add(a, uint32(ab))) = 4294967297
	base.MemoryCopy(m, ab+8, l1, int32(256))
	*(*uint8)(unsafe.Add(a, uint32(ab)+265)) = uint8(gr)
	*(*uint8)(unsafe.Add(a, uint32(ab)+264)) = uint8(gs)
	gt = m.G1
	g = ab
	w = gt + 521088
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	em = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = em + -1
	if em != 1 {
		goto d
	}
	Fn2666(m, g, w)
	a = m.M
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ek + -1
	if ek != 1 {
		goto bu
	}
	Fn2666(m, g, w)
	a = m.M
bu:
	el = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = el + -1
	if el != 1 {
		goto a
	}
	Fn2666(m, e, n)
	a = m.M
	goto a
z:
	if ef != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	goto d
y:
	if g == 0 {
		goto bw
	}
	if ao&base.B2i32(2 < uint32(a2)) != 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
by:
	if i == 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = eh + -1
	if eh != 1 {
		goto a
	}
	goto B
bx:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	ei = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ei + -1
	if ei != 1 {
		goto a
	}
	Fn2666(m, g, w)
	a = m.M
	goto a
bw:
	if aA == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a4
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay
		*(*int32)(unsafe.Add(a, uint32(l0))) = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto by
bv:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ej + -1
	if ej != 1 {
		goto a
	}
	Fn2666(m, e, n)
	a = m.M
	goto a
D:
	er = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+9)) = uint16(er)
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = b5
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = b4
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = b3
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = b0
	*(*uint8)(unsafe.Add(a, uint32(f)+41)) = uint8(b1)
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = b8
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = b6
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cb
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bZ
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(b2)
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*uint8)(unsafe.Add(a, uint32(f+11))) = uint8(er)
	gG = m.G2
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = gG + 323
	gH = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gH + 521032
	goto a
}
func Fn2718(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var fJ, b, g, aj, cy, cz, h, bB, cA, az, fK, aA, aB, bC, aC, cB int32
	var cC, fL, aD, bD, bE, ak, au, l, al, av, bF, cD, fM, j, am, an int32
	var aE, cE, cF, cG, fN, fO, cH, r, fP, fQ, fR, fS, aF, cI, aG, aH int32
	var fT, T, cJ, fU, cK, bG, cL, fV, fW, fX, fY, fZ, cM, cN, bH, aI int32
	var aJ, f0, U, cO, f1, cP, bI, cQ, f2, f3, f4, f5, f6, aK, cR, bJ int32
	var cS, aL, s, aM, cT, aN, cU, f7, cV, aw, bK, f8, f9, aO, aP, ga int32
	var V, cW, gb, cX, bL, cY, gc, gd, ge, gf, gg, aQ, bM, cZ, c0, c1 int32
	var c2, c3, gh, gi, c4, t, gj, gk, c5, gl, gm, aR, aS, gn, W, c6 int32
	var gp, c7, bN, c8, gq, gr, gs, gt, gu, bO, c9, aT, bP, da, bQ, bR int32
	var aU, db, dc, dd, gv, gw, aV, aW, gx, X, de, gy, df, bS, dg, gz int32
	var gA, gB, gC, gD, aX, bT, dh, gE, gF, gG, di, aY, aZ, gH, Y, dj int32
	var gI, dk, bU, dl, gJ, gK, gL, gM, gN, bV, dm, bW, a0, a1, gO, Z int32
	var dn, gP, do, bX, dp, gQ, gR, gS, gT, gU, gV, dq, bY, dr, bZ, a2 int32
	var a3, gW, aa, ds, gX, dt, b0, du, gY, gZ, g0, g1, g2, dv, dw, a4 int32
	var a5, g3, ab, dx, g4, dy, b1, dz, g5, g6, g7, g8, g9, b2, dA, b3 int32
	var a6, a7, ha, ac, dB, hb, dC, b4, dD, hc, hd, he, hf, hg, hh, dE int32
	var b5, dF, ao, a8, b6, dG, a9, hi, ad, dH, hj, dI, dJ, b7, dK, b8 int32
	var dL, hk, hl, hm, hn, ho, hp, ba, ap, bb, dM, b9, dN, bc, dO, dP int32
	var bd, dQ, dR, dS, ae, dT, be, ca, hq, hr, cb, dU, hs, ht, hu, dV int32
	var u, hv, hw, hx, hy, dW, v, hz, hA, hB, hC, hD, hE, dX, w, hF int32
	var hG, dY, hH, x, hI, hJ, hK, dZ, y, hL, hM, p, aq, ax, cc, bf int32
	var d0, d1, d2, d3, d4, cd, hN, ay, hO, d5, d6, d7, hP, bg, bh, hQ int32
	var af, d8, hR, d9, ce, ea, hS, hT, hU, hV, hW, eb, ec, hX, bi, bj int32
	var hY, ag, ed, hZ, ee, cf, ef, h0, h1, h2, h3, h4, cg, eg, eh, ei int32
	var bk, ch, bl, ej, ek, el, h5, h6, em, bm, en, h7, ah, eo, h8, ep int32
	var eq, ci, er, cj, es, h9, ia, ib, ic, id, ck, et, ie, ig, eu, z int32
	var ih, ii, ij, ik, ev, A, il, im, ew, in, ar, cl, ex, io, ip, ey int32
	var B, iq, ir, ez, eA, eB, cm, q, k, i, is, n, o, eC, it, iu int32
	var eD, C, iv, iw, cn, D, ix, as, bn, eE, co, iy, eF, iz, iA, eG int32
	var E, iB, iC, cp, iD, cq, iE, cr, cs, iF, ai, at, eH, bo, eI, ct int32
	var iG, eJ, iH, iI, eK, F, iJ, iK, iL, bp, iM, c, iN, iO, iP, iQ int32
	var iR, iS, iT, eL, iU, iV, eM, G, iW, iX, iY, iZ, eN, H, i0, i1 int32
	var bq, i2, br, i3, d, i4, i5, i6, i7, i8, i9, ja, eO, jb, jc, eP int32
	var I, jd, je, jf, jg, eQ, J, jh, ji, eR, jj, jk, eS, K, jl, jm int32
	var jn, jo, eT, L, jp, jq, eU, jr, js, eV, N, jt, ju, jv, jw, eW int32
	var O, jx, jy, jz, bs, jA, e, jB, jC, jD, jE, jF, jG, jH, bt, jI int32
	var bu, jJ, f, jK, jL, jM, jN, jO, jP, jQ, eX, cu, jR, cv, jS, cw int32
	var jT, cx, jU, jV, bv, eY, eZ, e0, jW, jX, e1, P, jY, jZ, j0, j1 int32
	var e2, Q, j2, j3, j4, j5, e3, R, j6, j7, j8, j9, e4, S, ka, kb int32
	var e5, kc, bw, e6, e7, e8, e9 int32
	var kd, fa, ke, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int64
	var fo, bx, fp, fq, fr, fs, by, ft, fu, fv, fw, fx, fy, fz, fA, bz int64
	var fB, fC, bA, fD, fE, fF, fG, fH, fI int64
	fJ = m.G0
	b = fJ - 336
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1073741823 < uint32(g) {
		goto d
	}
	aj = g << 2
	if 2147483645 <= uint32(aj) {
		goto d
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+327)))
	if aj != 0 {
		goto A
	}
	h = 4
B:
	if uint32(g) < 2 {
		goto C
	}
	bB = aj + -4
	if bB == 0 {
		goto D
	}
	base.MemoryFill(m, h, int32(0), bB)
D:
	cA = bB + h
E:
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
F:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if az != 0 {
		goto G
	}
	bC = 4
e:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if aC == 0 {
		fa = 0
		goto H
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = cB + 1
	if cB < 0 {
		goto I
	}
	kd = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	fa = kd
H:
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = fa
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 17179869184
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+352)))
	*(*uint8)(unsafe.Add(a, uint32(b)+328)) = uint8(fL)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cy + 1
	ke = *(*int64)(unsafe.Add(a, uint32(l1)+328))
	aD = b + 48
	base.MemoryCopy(m, aD, l1+72, int32(255))
	fb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ke
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(cy)
	if g == cC {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	al = 0
	av = bD
J:
	if uint32(g) <= uint32(al) {
		goto K
	}
	if al == 1 {
		goto L
	}
	bF = *(*int32)(unsafe.Add(a, uint32(av+12)))
	cD = *(*int32)(unsafe.Add(a, uint32(av+8)))
	fM = *(*int32)(unsafe.Add(a, uint32(av)+16))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = bD + al*20
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an != 0 {
		goto M
	}
	aF = 0
N:
	if uint32(fM) < 2 {
		goto g
	}
	if 127 < uint32(aF) {
		goto g
	}
	if aF != 1 {
		goto O
	}
	if cD == 0 {
		goto P
	}
O:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != cI {
		cM = cI
		goto h
	}
	aG = 4
	aH = b + aG
	fT = m.G0
	T = fT - 16
	m.G0 = T
	cJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	fU = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cK = cJ << 1
	if uint32(aG) < uint32(cK) {
		goto Q
	}
	bG = aG
R:
	cL = 4
	Fn2655(m, T+aG, cJ, fU, bG, cL, cL)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if fV != 1 {
		goto S
	}
	fW = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Fn257(m, fW, fX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	if uint32(g) <= uint32(cu) {
		goto T
	}
	jR = *(*int32)(unsafe.Add(a, uint32(h+cu<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jR
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+340))
	if uint32(g) <= uint32(cv) {
		goto U
	}
	jS = *(*int32)(unsafe.Add(a, uint32(h+cv<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = jS
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+344))
	if uint32(g) <= uint32(cw) {
		goto V
	}
	jT = *(*int32)(unsafe.Add(a, uint32(h+cw<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = jT
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	if uint32(g) <= uint32(cx) {
		goto W
	}
	jU = *(*int32)(unsafe.Add(a, uint32(h+cx<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(jV) <= uint32(bv) {
		goto X
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bv != 0 {
		goto Y
	}
	m.Env.Free(m, eY)
	a = m.M
	e5 = 4
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e5
X:
	kc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(kc) <= uint32(bw) {
		goto aa
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bw != 0 {
		goto ab
	}
	m.Env.Free(m, e6)
	a = m.M
	e9 = 4
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e9
aa:
	base.MemoryCopy(m, l0, b+4, int32(328))
	m.Env.Free(m, h)
	a = m.M
	m.G0 = b + 336
	return
ad:
	cm = h
ae:
	q = *(*int32)(unsafe.Add(a, uint32(cm)))
	if q == 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(k) < uint32(q) {
		goto af
	}
	if k == q {
		goto ag
	}
	i = k - q
	is = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = is + q<<2
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch o + -254 {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
	if i == 1 {
		goto aj
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(g) <= uint32(cr) {
		goto ak
	}
	cs = 2
	iF = *(*int32)(unsafe.Add(a, uint32(h+cr<<(uint(cs)%32))))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = iF
	ai = int32(uint32(o)>>(uint(cs)%32)) + base.B2i32(o&3 != 0) + cs
	if uint32(i) < uint32(ai) {
		goto al
	}
	at = i - ai
	if uint32(at) < uint32(o) {
		goto am
	}
	if o == 0 {
		goto a
	}
	eH = 2
	bo = n + ai<<(uint(eH)%32)
	eI = o << (uint(eH) % 32)
an:
	ct = *(*int32)(unsafe.Add(a, uint32(bo)))
	if uint32(g) <= uint32(ct) {
		goto ao
	}
	iG = *(*int32)(unsafe.Add(a, uint32(h+ct<<2)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = iG
	eJ = eI + -4
	if eJ == 0 {
		goto a
	}
	bo = bo + 4
	eI = eJ
	goto an
d:
	eB = m.G1
	Fn217(m, eB+202154, 35, eB+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn194(m, 4, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cz = m.Env.Malloc(m, aj)
	a = m.M
	if cz == 0 {
		goto ap
	}
	h = cz
	goto B
C:
	if g == 0 {
		goto F
	}
	cA = h
	goto E
I:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn194(m, 4, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aA = az << 2
	aB = m.Env.Malloc(m, aA)
	a = m.M
	if aB == 0 {
		goto aq
	}
	if aA == 0 {
		bC = aB
		goto e
	}
	base.MemoryCopy(m, aB, fK, aA)
	bC = aB
	goto e
i:
	eA = av + 20
	if eA == bD+g*20 {
		goto ad
	}
	al = ez
	av = eA
	goto J
K:
	fR = m.G1
	fS = m.G1
	Fn296(m, fS+76355, 43, fR+519352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 1
	ez = 2
	goto i
M:
	aE = an
	cE = 0
ar:
	if uint32(l) <= uint32(aE) {
		goto as
	}
	cF = cE + 1
	cG = *(*int32)(unsafe.Add(a, uint32(au+aE*9)+5))
	if cG == 0 {
		aF = cF
		goto N
	}
	aE = cG
	cE = cF
	goto ar
as:
	fN = m.G1
	fO = m.G0
	cH = 32
	r = fO - cH
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aE
	fP = m.G2
	fc = base.I64_extend_i32_u(fP+cH) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = fc | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = fc | base.I64_extend_i32_u(r+12)
	fQ = m.G1
	Fn217(m, fQ+1375, r+16, fN+531592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(h+al<<2))) = j
	ez = al + 1
	goto i
c:
	if cD == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if ax == 0 {
		goto at
	}
	cc = -1
	bf = ax
au:
	if uint32(ak) <= uint32(bf) {
		goto av
	}
	d0 = cc + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(bE+bf<<3)+4))
	if d1 != 0 {
		cc = d0
		bf = d1
		goto au
	}
	if d0 == 0 {
		goto aw
	}
	d2 = cc + 2
	d3 = d2 & -2147483648
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d3
	if d3 == 0 {
		ec = d2
		goto j
	}
	d4 = 0
	cd = m.G1
	hN = m.G0
	ay = hN - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = b + 332
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = cd + 212140
	hO = m.G1
	d5 = hO + 521820
	Fn784(m, d4, ay+8, d5, ay+12, d5, d4, cd, cd+519752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	hJ = m.G1
	hK = m.G0
	dZ = 32
	y = hK - dZ
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = be
	hL = m.G2
	fi = base.I64_extend_i32_u(hL+dZ) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = fi | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = fi | base.I64_extend_i32_u(y+12)
	hM = m.G1
	Fn217(m, hM+1375, y+16, hJ+531592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	dY = m.G1
	hH = m.G0
	x = hH - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 71
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = dY + 68804
	hI = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+28)) = uint16(hI)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = dY + 519368
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = x + 12
	Fn2772(m, x+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	hD = m.G1
	hE = m.G0
	dX = 32
	w = hE - dX
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = an
	hF = m.G2
	fh = base.I64_extend_i32_u(hF+dX) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = fh | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = fh | base.I64_extend_i32_u(w+12)
	hG = m.G1
	Fn217(m, hG+1375, w+16, hD+531592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	hB = m.G1
	hC = m.G1
	Fn296(m, hC+76355, 43, hB+519720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	hx = m.G1
	hy = m.G0
	dW = 32
	v = hy - dW
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aU
	hz = m.G2
	fg = base.I64_extend_i32_u(hz+dW) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = fg | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = fg | base.I64_extend_i32_u(v+12)
	hA = m.G1
	Fn217(m, hA+1375, v+16, hx+531592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != dw {
		b2 = dw
		goto k
	}
	a4 = 4
	a5 = b + a4
	g3 = m.G0
	ab = g3 - 16
	m.G0 = ab
	dx = *(*int32)(unsafe.Add(a, uint32(a5)))
	g4 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	dy = dx << 1
	if uint32(a4) < uint32(dy) {
		goto aC
	}
	b1 = a4
aD:
	dz = 4
	Fn2655(m, ab+a4, dx, g4, b1, dz, dz)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if g5 != 1 {
		goto aE
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	Fn257(m, g6, g7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if an == 0 {
		goto aA
	}
	if uint32(l) <= uint32(an) {
		goto az
	}
	dh = au + an*9
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(aD+gE))))
	gG = *(*int32)(unsafe.Add(a, uint32(dh)+1))
	di = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != di {
		bV = di
		goto l
	}
	aY = 4
	aZ = b + aY
	gH = m.G0
	Y = gH - 16
	m.G0 = Y
	dj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	gI = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	dk = dj << 1
	if uint32(aY) < uint32(dk) {
		goto aF
	}
	bU = aY
aG:
	dl = 4
	Fn2655(m, Y+aY, dj, gI, bU, dl, dl)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if gJ != 1 {
		goto aH
	}
	gK = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Fn257(m, gK, gL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(cN+j<<2))) = aF
	bH = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bH
	if bH != cM {
		aK = cN
		goto m
	}
	aI = 4
	aJ = b + aI
	f0 = m.G0
	U = f0 - 16
	m.G0 = U
	cO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	cP = cO << 1
	if uint32(aI) < uint32(cP) {
		goto aI
	}
	bI = aI
aJ:
	cQ = 4
	Fn2655(m, U+aI, cO, f1, bI, cQ, cQ)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if f2 != 1 {
		goto aK
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	Fn257(m, f3, f4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cM = fZ
	goto h
Q:
	bG = cK
	goto R
S:
	fY = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bG
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = fY
	m.G0 = T + 16
	goto aL
m:
	cR = 2
	*(*int32)(unsafe.Add(a, uint32(aK+bH<<(uint(cR)%32)))) = bF
	bJ = j + cR
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cS
	aL = *(*int32)(unsafe.Add(a, uint32(am)))
	if aL == cS {
		p = bJ
		aq = aK
		goto c
	}
	if uint32(l) <= uint32(aL) {
		c3 = aL
		goto n
	}
	s = bJ
	aM = 0
	cT = aL
	aN = aK
aM:
	cU = au + cT*9
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aD+f7))))
	*(*uint8)(unsafe.Add(a, uint32(b+332+aM))) = uint8(cV)
	aw = *(*int32)(unsafe.Add(a, uint32(cU)+5))
	bK = aM + 1
	if bK != 4 {
		goto aN
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s != f9 {
		aQ = aN
		goto o
	}
	aO = 4
	aP = b + aO
	ga = m.G0
	V = ga - 16
	m.G0 = V
	cW = *(*int32)(unsafe.Add(a, uint32(aP)))
	gb = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	cX = cW << 1
	if uint32(aO) < uint32(cX) {
		goto aO
	}
	bL = aO
aP:
	cY = 4
	Fn2655(m, V+aO, cW, gb, bL, cY, cY)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if gc != 1 {
		goto aQ
	}
	gd = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(V)+12))
	Fn257(m, gd, ge)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aK = f6
	goto m
aI:
	bI = cP
	goto aJ
aK:
	f5 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bI
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = f5
	m.G0 = U + 16
	goto aR
p:
	da = *(*int32)(unsafe.Add(a, uint32(am)))
	if da == 0 {
		p = aT
		aq = bP
		goto c
	}
	bQ = aT
	bR = aT << 2
	aU = da
	db = bP
aS:
	if uint32(l) <= uint32(aU) {
		goto aB
	}
	dc = au + aU*9
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+5))
	gv = *(*int32)(unsafe.Add(a, uint32(dc)+1))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bQ != gw {
		aX = db
		goto q
	}
	aV = 4
	aW = b + aV
	gx = m.G0
	X = gx - 16
	m.G0 = X
	de = *(*int32)(unsafe.Add(a, uint32(aW)))
	gy = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	df = de << 1
	if uint32(aV) < uint32(df) {
		goto aT
	}
	bS = aV
aU:
	dg = 4
	Fn2655(m, X+aV, de, gy, bS, dg, dg)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if gz != 1 {
		goto aV
	}
	gA = *(*int32)(unsafe.Add(a, uint32(X)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Fn257(m, gA, gB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	c5 = aM ^ 3
	if c5 == 0 {
		goto aX
	}
	base.MemoryFill(m, b+332+bK, cV, c5)
aX:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+332))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s != gm {
		bO = aN
		goto r
	}
	aR = 4
	aS = b + aR
	gn = m.G0
	W = gn - 16
	m.G0 = W
	c6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	gp = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	c7 = c6 << 1
	if uint32(aR) < uint32(c7) {
		goto aY
	}
	bN = aR
aZ:
	c8 = 4
	Fn2655(m, W+aR, c6, gp, bN, c8, c8)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if gq != 1 {
		goto a0
	}
	gr = *(*int32)(unsafe.Add(a, uint32(W)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn257(m, gr, gs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gh = m.G1
	gi = m.G0
	c4 = 32
	t = gi - c4
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c3
	gj = m.G2
	fd = base.I64_extend_i32_u(gj+c4) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = fd | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = fd | base.I64_extend_i32_u(t+12)
	gk = m.G1
	Fn217(m, gk+1375, t+16, gh+531592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	c3 = aw
	goto n
s:
	if uint32(aw) < uint32(l) {
		s = c0
		aM = c1
		cT = aw
		aN = c2
		goto aM
	}
	goto a1
aN:
	if aw == 0 {
		goto aW
	}
	c0 = s
	c1 = bK
	c2 = aN
	goto s
o:
	*(*int32)(unsafe.Add(a, uint32(aQ+s<<2))) = f8
	bM = s + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bM
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cZ
	if aw != 0 {
		c0 = bM
		c1 = cZ
		c2 = aQ
		goto s
	}
	aT = bM
	bP = aQ
	goto p
a2:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aQ = gg
	goto o
aO:
	bL = cX
	goto aP
aQ:
	gf = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bL
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = gf
	m.G0 = V + 16
	goto a2
r:
	*(*int32)(unsafe.Add(a, uint32(bO+s<<2))) = gl
	c9 = s + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c9
	aT = c9
	bP = bO
	goto p
a3:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bO = gu
	goto r
aY:
	bN = c7
	goto aZ
a0:
	gt = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bN
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = gt
	m.G0 = W + 16
	goto a3
q:
	*(*int32)(unsafe.Add(a, uint32(aX+bR))) = gv
	bT = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bT
	if dd != 0 {
		bQ = bT
		bR = bR + 4
		aU = dd
		db = aX
		goto aS
	}
	p = bT
	aq = aX
	goto c
a4:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aX = gD
	goto q
aT:
	bS = df
	goto aU
aV:
	gC = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(aW))) = bS
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = gC
	m.G0 = X + 16
	goto a4
l:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(dm+j<<2))) = gF<<8 | 254
	bW = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW
	if bW != bV {
		dq = bV
		bY = dm
		goto t
	}
	a0 = 4
	a1 = b + a0
	gO = m.G0
	Z = gO - 16
	m.G0 = Z
	dn = *(*int32)(unsafe.Add(a, uint32(a1)))
	gP = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	do = dn << 1
	if uint32(a0) < uint32(do) {
		goto a5
	}
	bX = a0
a6:
	dp = 4
	Fn2655(m, Z+a0, dn, gP, bX, dp, dp)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if gQ != 1 {
		goto a7
	}
	gR = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	Fn257(m, gR, gS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bV = gN
	goto l
aF:
	bU = dk
	goto aG
aH:
	gM = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bU
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = gM
	m.G0 = Y + 16
	goto a8
t:
	dr = 2
	*(*int32)(unsafe.Add(a, uint32(bY+bW<<(uint(dr)%32)))) = bF
	bZ = j + dr
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bZ
	if bZ != dq {
		dv = bY
		goto u
	}
	a2 = 4
	a3 = b + a2
	gW = m.G0
	aa = gW - 16
	m.G0 = aa
	ds = *(*int32)(unsafe.Add(a, uint32(a3)))
	gX = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	dt = ds << 1
	if uint32(a2) < uint32(dt) {
		goto a9
	}
	b0 = a2
ba:
	du = 4
	Fn2655(m, aa+a2, ds, gX, b0, du, du)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if gY != 1 {
		goto bb
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	Fn257(m, gZ, g0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	gU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dq = gU
	bY = gV
	goto t
a5:
	bX = do
	goto a6
a7:
	gT = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(a1))) = bX
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = gT
	m.G0 = Z + 16
	goto bc
u:
	*(*int32)(unsafe.Add(a, uint32(dv+bZ<<2))) = gG
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 3
	goto b
bd:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dv = g2
	goto u
a9:
	b0 = dt
	goto ba
bb:
	g1 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(a3))) = b0
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = g1
	m.G0 = aa + 16
	goto bd
k:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(dA+j<<2))) = 255
	b3 = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b3
	if b3 != b2 {
		dE = b2
		b5 = dA
		goto v
	}
	a6 = 4
	a7 = b + a6
	ha = m.G0
	ac = ha - 16
	m.G0 = ac
	dB = *(*int32)(unsafe.Add(a, uint32(a7)))
	hb = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	dC = dB << 1
	if uint32(a6) < uint32(dC) {
		goto be
	}
	b4 = a6
bf:
	dD = 4
	Fn2655(m, ac+a6, dB, hb, b4, dD, dD)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if hc != 1 {
		goto bg
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	he = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	Fn257(m, hd, he)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b2 = g9
	goto k
aC:
	b1 = dy
	goto aD
aE:
	g8 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(a5))) = b1
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = g8
	m.G0 = ab + 16
	goto bh
v:
	dF = 2
	*(*int32)(unsafe.Add(a, uint32(b5+b3<<(uint(dF)%32)))) = bF
	ao = j + dF
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+303)))
	b6 = a8 + 1
	if uint32(a8) < uint32(dE-ao) {
		ba = ao
		ap = b5
		goto w
	}
	dG = 4
	a9 = b + dG
	hi = m.G0
	ad = hi - 16
	m.G0 = ad
	dH = *(*int32)(unsafe.Add(a, uint32(a9)))
	hj = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	dI = dH << 1
	dJ = b6 + ao
	if uint32(dJ) < uint32(dI) {
		goto bi
	}
	b7 = dJ
bj:
	dK = 4
	if uint32(dK) < uint32(b7) {
		goto bk
	}
	b8 = dK
bl:
	dL = 4
	Fn2655(m, ad+dG, dH, hj, b8, dL, dL)
	a = m.M
	hk = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if hk != 1 {
		goto bm
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	Fn257(m, hl, hm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dE = hg
	b5 = hh
	goto v
be:
	b4 = dC
	goto bf
bg:
	hf = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(a7))) = b4
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = hf
	m.G0 = ac + 16
	goto bn
w:
	bb = b6 & 3
	if bb != 0 {
		goto bo
	}
	bc = ba
	dO = b6
bp:
	if uint32(a8) < 3 {
		ae = bc
		goto bq
	}
	dP = bc
	bd = ap + bc<<2
	dQ = dO
br:
	fe = 4294967297
	*(*int64)(unsafe.Add(a, uint32(bd))) = fe
	*(*int64)(unsafe.Add(a, uint32(bd+8))) = fe
	dR = dP + 4
	dS = dQ + -4
	if dS != 0 {
		dP = dR
		bd = bd + 16
		dQ = dS
		goto br
	}
	ae = dR
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	if uint32(ae) <= uint32(ao) {
		goto ay
	}
	dT = *(*int32)(unsafe.Add(a, uint32(am)))
	if dT == 0 {
		p = ae
		aq = ap
		goto c
	}
	be = dT
bs:
	if uint32(l) <= uint32(be) {
		goto ax
	}
	ca = au + be*9
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(aD+hq))))
	cb = ao + hr
	if uint32(ae) <= uint32(cb) {
		goto bt
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ca)+5))
	hs = *(*int32)(unsafe.Add(a, uint32(ca)+1))
	*(*int32)(unsafe.Add(a, uint32(ap+cb<<2))) = hs
	if dU == 0 {
		p = ae
		aq = ap
		goto c
	}
	be = dU
	goto bs
bu:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ba = hp
	ap = ho
	goto w
bi:
	b7 = dI
	goto bj
bk:
	b8 = b7
	goto bl
bm:
	hn = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(a9))) = b8
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = hn
	m.G0 = ad + 16
	goto bu
bo:
	dM = bb
	b9 = ap + ba<<2
bv:
	*(*int32)(unsafe.Add(a, uint32(b9))) = 1
	dN = dM + -1
	if dN != 0 {
		dM = dN
		b9 = b9 + 4
		goto bv
	}
	bc = ba + bb
	dO = a8 - bb + 1
	goto bp
bw:
	ht = m.G1
	hu = m.G0
	dV = 32
	u = hu - dV
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cb
	hv = m.G2
	ff = base.I64_extend_i32_u(hv+dV) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = ff | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = ff | base.I64_extend_i32_u(u+12)
	hw = m.G1
	Fn217(m, hw+1375, u+16, ht+519384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	goto bw
bx:
	io = m.G1
	ip = m.G0
	ey = 32
	B = ip - ey
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bk
	iq = m.G2
	fl = base.I64_extend_i32_u(iq+ey) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = fl | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = fl | base.I64_extend_i32_u(B+12)
	ir = m.G1
	Fn217(m, ir+1375, B+16, io+519124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	ew = 0
	in = m.G0
	ar = in - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = b + 332
	cl = m.G1
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = cl + 212140
	ex = cl + 518900
	Fn784(m, ew, ar+8, ex, ar+12, ex, ew, ar, cl+519736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	ij = m.G1
	ik = m.G0
	ev = 32
	A = ik - ev
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ax
	il = m.G2
	fk = base.I64_extend_i32_u(il+ev) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = fk | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = fk | base.I64_extend_i32_u(A+12)
	im = m.G1
	Fn217(m, im+1375, A+16, ij+519124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ie = m.G1
	ig = m.G0
	eu = 32
	z = ig - eu
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bf
	ih = m.G2
	fj = base.I64_extend_i32_u(ih+eu) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = fj | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = fj | base.I64_extend_i32_u(z+12)
	ii = m.G1
	Fn217(m, ii+1375, z+16, ie+519124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p != hX {
		cg = aq
		goto x
	}
	bi = 4
	bj = b + bi
	hY = m.G0
	ag = hY - 16
	m.G0 = ag
	ed = *(*int32)(unsafe.Add(a, uint32(bj)))
	hZ = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	ee = ed << 1
	if uint32(bi) < uint32(ee) {
		goto bA
	}
	cf = bi
bB:
	ef = 4
	Fn2655(m, ag+bi, ed, hZ, cf, ef, ef)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if h0 != 1 {
		goto bC
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	Fn257(m, h1, h2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	ec = 0
	goto j
aw:
	if uint32(ak) <= uint32(ax) {
		goto bz
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bE+ax<<3)))
	d7 = d6 & -2147483648
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d7
	if d7 != 0 {
		goto by
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p != hP {
		eb = aq
		goto y
	}
	bg = 4
	bh = b + bg
	hQ = m.G0
	af = hQ - 16
	m.G0 = af
	d8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	hR = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	d9 = d8 << 1
	if uint32(bg) < uint32(d9) {
		goto bD
	}
	ce = bg
bE:
	ea = 4
	Fn2655(m, af+bg, d8, hR, ce, ea, ea)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if hS != 1 {
		goto bF
	}
	hT = *(*int32)(unsafe.Add(a, uint32(af)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(af)+12))
	Fn257(m, hT, hU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(eb+p<<2))) = d6 | -2147483648
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 1
	goto b
bG:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eb = hW
	goto y
bD:
	ce = d9
	goto bE
bF:
	hV = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ce
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = hV
	m.G0 = af + 16
	goto bG
x:
	eg = p << 2
	*(*int32)(unsafe.Add(a, uint32(cg+eg))) = ec
	eh = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if ei == 0 {
		goto b
	}
	bk = ei
	ch = eg + 4
	bl = eh
	ej = cg
bH:
	if uint32(ak) <= uint32(bk) {
		goto bx
	}
	ek = bE + bk<<3
	el = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(ek)))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bl != h6 {
		ck = ej
		goto z
	}
	em = 4
	bm = b + em
	en = 1
	h7 = m.G0
	ah = h7 - 16
	m.G0 = ah
	eo = *(*int32)(unsafe.Add(a, uint32(bm)))
	h8 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	ep = eo << (uint(en) % 32)
	eq = en + bl
	if uint32(eq) < uint32(ep) {
		goto bI
	}
	ci = eq
bJ:
	er = 4
	if uint32(er) < uint32(ci) {
		goto bK
	}
	cj = er
bL:
	es = 4
	Fn2655(m, ah+em, eo, h8, cj, es, es)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if h9 != 1 {
		goto bM
	}
	ia = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	Fn257(m, ia, ib)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cg = h4
	goto x
bA:
	cf = ee
	goto bB
bC:
	h3 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cf
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = h3
	m.G0 = ag + 16
	goto bN
z:
	*(*int32)(unsafe.Add(a, uint32(ck+ch))) = h5
	et = bl + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = et
	if el == 0 {
		goto b
	}
	bk = el
	ch = ch + 4
	bl = et
	ej = ck
	goto bH
bO:
	id = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ck = id
	goto z
bI:
	ci = ep
	goto bJ
bK:
	cj = ci
	goto bL
bM:
	ic = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	*(*int32)(unsafe.Add(a, uint32(bm))) = cj
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = ic
	m.G0 = ah + 16
	goto bO
a:
	eX = cm + 4
	if eX != h+aj {
		cm = eX
		goto ae
	}
	goto f
am:
	bt = 0
	jI = m.G1
	bu = jI + 519688
	jJ = m.G0
	f = jJ - 32
	m.G0 = f
	if uint32(at) < uint32(bt) {
		goto bP
	}
	if uint32(at) < uint32(o) {
		goto bQ
	}
	jK = m.G2
	bA = base.I64_extend_i32_u(jK+32) << 32
	if uint32(bt) <= uint32(o) {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bA | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bA | base.I64_extend_i32_u(f+8)
	jL = m.G1
	Fn217(m, jL+1206, f+16, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	jz = m.G1
	bs = jz + 519704
	jA = m.G0
	e = jA - 32
	m.G0 = e
	if uint32(i) < uint32(ai) {
		goto bS
	}
	if uint32(i) < uint32(i) {
		goto bT
	}
	jB = m.G2
	bz = base.I64_extend_i32_u(jB+32) << 32
	if uint32(ai) <= uint32(i) {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bz | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bz | base.I64_extend_i32_u(e+8)
	jC = m.G1
	Fn217(m, jC+1206, e+16, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	jv = m.G1
	jw = m.G0
	eW = 32
	O = jw - eW
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cr
	jx = m.G2
	fA = base.I64_extend_i32_u(jx+eW) << 32
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = fA | base.I64_extend_i32_u(O+8)
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = fA | base.I64_extend_i32_u(O+12)
	jy = m.G1
	Fn217(m, jy+1375, O+16, jv+519656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	eU = 1
	jr = m.G1
	js = m.G0
	eV = 32
	N = js - eV
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = eU
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = eU
	jt = m.G2
	fz = base.I64_extend_i32_u(jt+eV) << 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = fz | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = fz | base.I64_extend_i32_u(N+12)
	ju = m.G1
	Fn217(m, ju+1375, N+16, jr+519640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	jn = m.G1
	jo = m.G0
	eT = 32
	L = jo - eT
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cq
	jp = m.G2
	fy = base.I64_extend_i32_u(jp+eT) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = fy | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = fy | base.I64_extend_i32_u(L+12)
	jq = m.G1
	Fn217(m, jq+1375, L+16, jn+519624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	eR = 2
	jj = m.G1
	jk = m.G0
	eS = 32
	K = jk - eS
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = eR
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = eR
	jl = m.G2
	fx = base.I64_extend_i32_u(jl+eS) << 32
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = fx | base.I64_extend_i32_u(K+8)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = fx | base.I64_extend_i32_u(K+12)
	jm = m.G1
	Fn217(m, jm+1375, K+16, jj+519608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	jf = m.G1
	jg = m.G0
	eQ = 32
	J = jg - eQ
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cp
	jh = m.G2
	fw = base.I64_extend_i32_u(jh+eQ) << 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = fw | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = fw | base.I64_extend_i32_u(J+12)
	ji = m.G1
	Fn217(m, ji+1375, J+16, jf+519592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	eO = 1
	jb = m.G1
	jc = m.G0
	eP = 32
	I = jc - eP
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = eO
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = eO
	jd = m.G2
	fv = base.I64_extend_i32_u(jd+eP) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = fv | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = fv | base.I64_extend_i32_u(I+12)
	je = m.G1
	Fn217(m, je+1375, I+16, jb+519576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	bq = 0
	i2 = m.G1
	br = i2 + 519560
	i3 = m.G0
	d = i3 - 32
	m.G0 = d
	if uint32(as) < uint32(bq) {
		goto b0
	}
	if uint32(as) < uint32(D) {
		goto b1
	}
	i4 = m.G2
	by = base.I64_extend_i32_u(i4+32) << 32
	if uint32(bq) <= uint32(D) {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = by | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = by | base.I64_extend_i32_u(d+8)
	i5 = m.G1
	Fn217(m, i5+1206, d+16, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	iY = m.G1
	iZ = m.G0
	eN = 32
	H = iZ - eN
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cn
	i0 = m.G2
	fs = base.I64_extend_i32_u(i0+eN) << 32
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = fs | base.I64_extend_i32_u(H+8)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = fs | base.I64_extend_i32_u(H+12)
	i1 = m.G1
	Fn217(m, i1+1375, H+16, iY+519528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	eL = 1
	iU = m.G1
	iV = m.G0
	eM = 32
	G = iV - eM
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = eL
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = eL
	iW = m.G2
	fr = base.I64_extend_i32_u(iW+eM) << 32
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = fr | base.I64_extend_i32_u(G+8)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = fr | base.I64_extend_i32_u(G+12)
	iX = m.G1
	Fn217(m, iX+1375, G+16, iU+519512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	iL = m.G1
	bp = iL + 520088
	iM = m.G0
	c = iM - 32
	m.G0 = c
	if uint32(k) < uint32(q) {
		goto b5
	}
	if uint32(k) < uint32(k) {
		goto b6
	}
	iN = m.G2
	bx = base.I64_extend_i32_u(iN+32) << 32
	if uint32(q) <= uint32(k) {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bx | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bx | base.I64_extend_i32_u(c+8)
	iO = m.G1
	Fn217(m, iO+1206, c+16, bp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	if i == 1 {
		goto bY
	}
	cp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(g) <= uint32(cp) {
		goto bX
	}
	iD = *(*int32)(unsafe.Add(a, uint32(h+cp<<2)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = iD
	if uint32(i) < 3 {
		goto bW
	}
	cq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(g) <= uint32(cq) {
		goto bV
	}
	iE = *(*int32)(unsafe.Add(a, uint32(h+cq<<2)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = iE
	goto a
ai:
	if i == 1 {
		goto b4
	}
	cn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(g) <= uint32(cn) {
		goto b3
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ix = *(*int32)(unsafe.Add(a, uint32(h+cn<<2)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ix
	as = i + -2
	if uint32(as) < uint32(D) {
		goto bZ
	}
	if D == 0 {
		goto a
	}
	bn = n + 8
	eE = D << 2
b8:
	co = *(*int32)(unsafe.Add(a, uint32(bn)))
	if uint32(g) <= uint32(co) {
		goto b9
	}
	iy = *(*int32)(unsafe.Add(a, uint32(h+co<<2)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = iy
	eF = eE + -4
	if eF != 0 {
		bn = bn + 4
		eE = eF
		goto b8
	}
	goto a
ag:
	eC = 0
	it = m.G1
	iu = m.G0
	eD = 32
	C = iu - eD
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = eC
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = eC
	iv = m.G2
	fm = base.I64_extend_i32_u(iv+eD) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = fm | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = fm | base.I64_extend_i32_u(C+12)
	iw = m.G1
	Fn217(m, iw+1375, C+16, it+529368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	iz = m.G1
	iA = m.G0
	eG = 32
	E = iA - eG
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = co
	iB = m.G2
	fn = base.I64_extend_i32_u(iB+eG) << 32
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = fn | base.I64_extend_i32_u(E+8)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = fn | base.I64_extend_i32_u(E+12)
	iC = m.G1
	Fn217(m, iC+1375, E+16, iz+519544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	iH = m.G1
	iI = m.G0
	eK = 32
	F = iI - eK
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ct
	iJ = m.G2
	fo = base.I64_extend_i32_u(iJ+eK) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = fo | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = fo | base.I64_extend_i32_u(F+12)
	iK = m.G1
	Fn217(m, iK+1375, F+16, iH+519672)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bx | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bx | base.I64_extend_i32_u(c+8)
	iT = m.G1
	Fn217(m, iT+1881, c+16, bp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	iR = m.G2
	fq = base.I64_extend_i32_u(iR+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fq | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fq | base.I64_extend_i32_u(c+8)
	iS = m.G1
	Fn217(m, iS+1881, c+16, bp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	iP = m.G2
	fp = base.I64_extend_i32_u(iP+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fp | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fp | base.I64_extend_i32_u(c+8)
	iQ = m.G1
	Fn217(m, iQ+1824, c+16, bp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = by | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = by | base.I64_extend_i32_u(d+8)
	ja = m.G1
	Fn217(m, ja+1881, d+16, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	i8 = m.G2
	fu = base.I64_extend_i32_u(i8+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fu | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fu | base.I64_extend_i32_u(d+8)
	i9 = m.G1
	Fn217(m, i9+1881, d+16, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	i6 = m.G2
	ft = base.I64_extend_i32_u(i6+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ft | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ft | base.I64_extend_i32_u(d+8)
	i7 = m.G1
	Fn217(m, i7+1824, d+16, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bz | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bz | base.I64_extend_i32_u(e+8)
	jH = m.G1
	Fn217(m, jH+1881, e+16, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	jF = m.G2
	fC = base.I64_extend_i32_u(jF+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fC | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fC | base.I64_extend_i32_u(e+8)
	jG = m.G1
	Fn217(m, jG+1881, e+16, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	jD = m.G2
	fB = base.I64_extend_i32_u(jD+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fB | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fB | base.I64_extend_i32_u(e+8)
	jE = m.G1
	Fn217(m, jE+1824, e+16, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = at
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bA | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bA | base.I64_extend_i32_u(f+8)
	jQ = m.G1
	Fn217(m, jQ+1881, f+16, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = at
	jO = m.G2
	fE = base.I64_extend_i32_u(jO+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = fE | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = fE | base.I64_extend_i32_u(f+8)
	jP = m.G1
	Fn217(m, jP+1881, f+16, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = at
	jM = m.G2
	fD = base.I64_extend_i32_u(jM+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = fD | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = fD | base.I64_extend_i32_u(f+8)
	jN = m.G1
	Fn217(m, jN+1824, f+16, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	j8 = m.G1
	j9 = m.G0
	e4 = 32
	S = j9 - e4
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = cx
	ka = m.G2
	fI = base.I64_extend_i32_u(ka+e4) << 32
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = fI | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = fI | base.I64_extend_i32_u(S+12)
	kb = m.G1
	Fn217(m, kb+1375, S+16, j8+520152)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	j4 = m.G1
	j5 = m.G0
	e3 = 32
	R = j5 - e3
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cw
	j6 = m.G2
	fH = base.I64_extend_i32_u(j6+e3) << 32
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = fH | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = fH | base.I64_extend_i32_u(R+12)
	j7 = m.G1
	Fn217(m, j7+1375, R+16, j4+520136)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	j0 = m.G1
	j1 = m.G0
	e2 = 32
	Q = j1 - e2
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cv
	j2 = m.G2
	fG = base.I64_extend_i32_u(j2+e2) << 32
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = fG | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = fG | base.I64_extend_i32_u(Q+12)
	j3 = m.G1
	Fn217(m, j3+1375, Q+16, j0+520120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	jW = m.G1
	jX = m.G0
	e1 = 32
	P = jX - e1
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = cu
	jY = m.G2
	fF = base.I64_extend_i32_u(jY+e1) << 32
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = fF | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = fF | base.I64_extend_i32_u(P+12)
	jZ = m.G1
	Fn217(m, jZ+1375, P+16, jW+520104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	eZ = bv << 2
	e0 = m.Env.Realloc(m, eY, eZ)
	a = m.M
	if e0 != 0 {
		e5 = e0
		goto Z
	}
	Fn194(m, 4, eZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	e7 = bw << 2
	e8 = m.Env.Realloc(m, e6, e7)
	a = m.M
	if e8 != 0 {
		e9 = e8
		goto ac
	}
	Fn194(m, 4, e7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
