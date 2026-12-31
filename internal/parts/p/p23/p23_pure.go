//go:build !arm64 && !amd64

package p23

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p22"
	"unsafe"
)

func Fn622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var V, d8, b, d9, G, w, h, j, bm, ea, aG, W, eb, x, aH, bn int32
	var bo, ec, bp, bq, aI, aJ, ed, ee, ef, eg, eh, aK, ei, ej, aL, ek int32
	var el, y, em, en, eo, P, br, bs, bt, ep, eq, er, Q, bu, bv, bw int32
	var bx, by, bz, es, et, eu, R, ev, ew, bA, ex, ey, X, bB, ez, bC int32
	var eA, eB, bD, aM, eC, bE, aN, Y, H, aO, aP, eD, eE, bF, bG, i int32
	var c, S, Z, bH, eF, bI, eG, eH, eI, eJ, eK, bJ, eL, bK, aa, eM int32
	var eN, bL, z, aQ, aR, aS, aT, aU, aV, bM, bN, ab, ac, ad, ae, af int32
	var ag, eO, eP, I, bO, ah, f, J, bP, bQ, bR, o, p, eQ, eR, eS int32
	var eT, eU, g, eV, eW, eX, aW, bS, eY, eZ, bT, e0, bU, e1, bV, bW int32
	var bX, e2, e3, e4, ai, bY, bZ, A, B, b0, e5, e6, b1, b2, b3, b4 int32
	var e7, e8, e9, b5, fa, b6, b7, b8, b9, fb, fc, e, fd, fe, aX, aj int32
	var ff, C, aY, ca, cb, fg, cc, cd, aZ, a0, fh, fi, fj, fk, fl, a1 int32
	var fm, fn, fo, ce, fp, a2, ak, fq, D, a3, cf, cg, fr, ch, ci, a4 int32
	var a5, fs, ft, fu, fv, fw, a6, fx, fy, cj, ck, al, am, cl, cm, cn int32
	var co, an, cp, cq, fz, fA, cr, cs, ct, cu, cv, cw, ao, ap, cx, cy int32
	var cz, cA, aq, cB, cC, fB, fC, cD, q, fD, fE, cE, k, r, s, t int32
	var u, fF, fG, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, K, T, L int32
	var U, cP, fH, cQ, cR, l, fI, fJ, cS, cT, cU, cV, cW, cX, a7, cY int32
	var fK, cZ, c0, a8, ar, as, c1, fL, fM, a9, c2, c3, at, c4, c5, fN int32
	var fO, v, d, fP, au, c6, c7, av, c8, c9, aw, da, db, fQ, fR, fS int32
	var dc, n, fT, ba, ax, fU, E, bb, dd, de, fV, df, dg, bc, bd, fW int32
	var fX, fY, fZ, f0, be, f1, f2, f3, f4, f5, dh, f6, di, ay, f7, f8 int32
	var dj, dk, bf, f9, ga, gb, gc, gd, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, ge, gf, az, gg, gh, gi, gj, dv, dw, gk, gl, dx, dy, dz int32
	var dA, bg, dB, dC, dD, gm, dE, dF, dG, dH, dI, dJ, dK, gn, aA, dL int32
	var dM, aB, dN, dO, aC, dP, dQ, dR, dS, dT, dU, bh, aD, dV, dW, bi int32
	var gp, aE, gq, F, bj, dX, gr, dY, bk, gs, gt, gu, gv, gw, N, dZ int32
	var d0, O, d1, gx, d2, gy, d3, d4, d5, gz, gA int32
	var gB, gC, gD, gE, gF, gG, bl, aF, gH, gI, gJ, gK, gL, gM, gN, d6 int64
	var gO, gP, gQ, gR, gS, gT, d7, gU, gV, gW, gX int64
	V = 0
	d8 = m.G0
	b = d8 - 560
	m.G0 = b
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn587(m, b+24, d9, G)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if w == V {
		goto ae
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = *(*int32)(unsafe.Add(a, uint32(l3)+208))
	if j == 0 {
		goto af
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= bm {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bm + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	Fn588(m, b+40, w)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(l4)))
	aG = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ea != aG {
		aK = aG
		goto B
	}
	W = 1
	eb = m.G0
	x = eb - 16
	m.G0 = x
	aH = W + aG
	if uint32(W) <= uint32(aH) {
		goto ah
	}
	bn = 0
	Fn257(m, bn, bn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn194(m, 1, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 560
	return
h:
	d0 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	O = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d1 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = d1 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	gx = Fn314(m, d0, l2, b+40)
	a = m.M
	d2 = gx & 255
	if d2 != 39 {
		d3 = d2
		goto ak
	}
	gy = Fn315(m, d0, l2)
	a = m.M
	d3 = gy & 255
ak:
	d4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d4 {
		goto C
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d5
	if d5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
C:
	Fn632(m, b+232, d3, l2, l4, l3)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if gz == -1 {
		goto al
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gA
	gX = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gX
	goto b
l:
	aD = m.Env.Malloc(m, int32(14))
	a = m.M
	if aD == 0 {
		goto ai
	}
	dV = m.G1
	gV = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(aD)+6)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(aD))) = gW
	dW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= dW {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dW + 1
am:
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	gp = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if bi != gp {
		goto D
	}
	aE = l3 + 144
	gq = m.G0
	F = gq - 16
	m.G0 = F
	bj = 4
	dX = *(*int32)(unsafe.Add(a, uint32(aE)))
	gr = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dY = dX << 1
	if uint32(bj) < uint32(dY) {
		goto an
	}
	bk = bj
ao:
	Fn259(m, F+bj, dX, gr, bk, 4, 36)
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if gs != 1 {
		goto ap
	}
	gt = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn257(m, gt, gu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
a:
	dR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dR {
		goto F
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dS
	if dS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	dT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dT {
		goto b
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dU
	if dU != 0 {
		goto b
	}
	goto E
e:
	dH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dH {
		goto G
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dI
	if dI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dJ {
		goto H
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dK
	if dK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if gn == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if aA == 0 {
		goto i
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dL {
		goto i
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dM
	if dM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
i:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if aB == 0 {
		goto m
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dN {
		goto m
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dO
	if dO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
m:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if aC == 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dP {
		goto a
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dQ
	if dQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto a
I:
	if h == 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dF {
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dG
	if dG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
J:
	Fn589(m, b+232)
	a = m.M
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if fK == 0 {
		goto aq
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if uint32(a7) < uint32(cZ) {
		goto ar
	}
aq:
	c0 = b + 509
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 1
	ar = a8
	as = cY
j:
	Fn590(m, b+16, b+240)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c1 == 0 {
		goto as
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = fL
	d = c1
at:
	if d != 0 {
		goto au
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if fP == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if au == 0 {
		goto k
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c6 {
		goto k
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c7
	if c7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if av == 0 {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c8 {
		goto n
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c9
	if c9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if aw == 0 {
		goto o
	}
	da = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < da {
		goto o
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = db
	if db != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if fQ == -1 {
		goto K
	}
	Fn661(m, b+232, l1+80, b+36, b+224, l1, l3, R)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if fR == -1 {
		goto K
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fS
	gS = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gS
	goto a
f:
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cU {
		goto L
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cV
	if cV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto M
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cX
	if cX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	Fn589(m, b+232)
	a = m.M
	goto I
c:
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[2])))
	if 0 < fJ {
		goto av
	}
	Fn224(m, l)
	a = m.M
	goto f
N:
	l = c
	goto c
aw:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gR
	Fn623(m, l0, b+384)
	a = m.M
	if h == 0 {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cQ {
		goto p
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	if cR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	Fn589(m, b+40)
	a = m.M
	goto a
ax:
	*(*int32)(unsafe.Add(a, uint32(P))) = br + 1
	bh = P
	goto l
O:
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if ev == 0 {
		goto P
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if ew&1 != 0 {
		goto P
	}
	X = l1 + 72
Q:
	base.MemoryCopy(m, b+232, b+40, int32(144))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+368))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if bB == ez {
		a7 = 0
		cY = V
		goto J
	}
	bC = b + 549
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	bE = 0
	aN = bB
	Y = bE
	H = bE
	aO = V
	aP = V
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = aN + 1
	eD = *(*int32)(unsafe.Add(a, uint32(b)+240))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if 16 < uint32(eE) {
		goto az
	}
	bF = b + 236
aA:
	bG = bF + aN<<3
	i = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	c = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = i
	if uint32(aM) <= uint32(H) {
		goto R
	}
	S = bD + H*36
	Z = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if Z != c {
		goto R
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741824 <= bH {
		bI = Z
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bH + 1
	eF = *(*int32)(unsafe.Add(a, uint32(S)+20))
	bI = eF
aB:
	eG = *(*int32)(unsafe.Add(a, uint32(S)+28))
	eH = *(*int32)(unsafe.Add(a, uint32(S)+24))
	f = bI
	J = S
	bP = H
	bQ = eG
	bR = eH
	o = aO
	p = aP
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = f
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+33)))
	eR = *(*int32)(unsafe.Add(a, uint32(R)))
	Fn571(m, b+384, eB, eA, b+380, i, J, l3, eR)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if eS == 0 {
		goto aD
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	gI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gH
	Fn623(m, l0, b+440)
	a = m.M
	l = f
	goto c
aE:
	es = m.G1
	Fn450(m, b+232, es+604404, b+384)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if et != 0 {
		goto aw
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+236))
	R = eu
	goto O
aF:
	Q = m.G1
	gC = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(y)+31)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(y))) = gG
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 167503724544
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = -4294967257
	bu = b + 192
	bv = b + 232
	Fn545(m, bu, bv)
	a = m.M
	Fn418(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	Fn623(m, l0, bu)
	a = m.M
	if h == 0 {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz == 0 {
		goto E
	}
	goto b
ae:
	em = m.G15
	if G == em {
		goto h
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if en != 0 {
		goto aG
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if eo == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	if P != 0 {
		goto aH
	}
	bh = 0
	goto l
af:
	y = m.Env.Malloc(m, int32(39))
	a = m.M
	if y != 0 {
		goto aF
	}
	Fn194(m, 1, 39)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = aK + 1
	ei = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ej = 123
	*(*uint8)(unsafe.Add(a, uint32(ei+aK))) = uint8(ej)
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = base.I64_extend_i32_u(l4)<<32 | 256
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = 7
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = aL + 55071
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = aL + 55058
	ek = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = b + 440
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = b + 428
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b + 559
	if ek != 2 {
		goto aE
	}
	el = m.G1
	R = el + 604408
	goto O
aI:
	eh = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aK = eh
	goto B
ah:
	bo = *(*int32)(unsafe.Add(a, uint32(l4)))
	ec = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bp = 8
	bq = bo << 1
	if uint32(aH) < uint32(bq) {
		goto aJ
	}
	aI = aH
aK:
	if uint32(aI) < uint32(bp) {
		goto aL
	}
	aJ = aI
aM:
	Fn259(m, x+4, bo, ec, aJ, W, W)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ed != 1 {
		goto aN
	}
	ee = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn257(m, ee, ef)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	aI = bq
	goto aK
aL:
	aJ = bp
	goto aM
aN:
	eg = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aJ
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eg
	m.G0 = x + 16
	goto aI
aG:
	bs = 40
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bs
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bt + 54681
	ep = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(ep+8)<<32 | base.I64_extend_i32_u(b+384)
	Fn214(m, b+232, bt+3861, b+bs)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if eq == -1 {
		goto h
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = er
	gB = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gB
	goto b
aH:
	br = *(*int32)(unsafe.Add(a, uint32(P)))
	if br < 1073741824 {
		goto ax
	}
	bh = P
	goto l
P:
	bA = m.G1
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[9]))))
	if ex == 3 {
		X = bA + 604512
		goto Q
	}
	ey = m.G1
	Fn402(m)
	a = m.M
	X = ey + 604512
	goto Q
az:
	bF = eD
	goto aA
g:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+368))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if cP != fH {
		aN = cP
		Y = K
		H = T
		aO = L
		aP = U
		goto ay
	}
	a7 = K
	cY = L
	goto J
S:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	K = cL
	T = cM
	L = cN
	U = cO
	goto g
d:
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[2])))
	if 0 < fG {
		goto aO
	}
	Fn224(m, k)
	a = m.M
r:
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cH {
		goto T
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cI
	if cI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		K = r
		T = s
		L = t
		U = u
		goto g
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	if cK != 0 {
		K = r
		T = s
		L = t
		U = u
		goto g
	}
	cL = r
	cM = s
	cN = t
	cO = u
	goto S
aP:
	cE = m.G1
	Fn217(m, cE+211140, 81, cE+494208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	fB = m.G1
	fC = m.G0
	cD = 32
	q = fC - cD
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ah
	fD = m.G2
	d6 = base.I64_extend_i32_u(fD+cD) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = d6 | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = d6 | base.I64_extend_i32_u(q+12)
	fE = m.G1
	Fn217(m, fE+1375, q+16, fB+494352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	A = bP + 1
	B = Y + eQ
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if b0 == 0 {
		goto aS
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= b1 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b1 + 1
aT:
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = f
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = e6
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = e5
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if e7 == 1 {
		goto aP
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b0)))
	e9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if e9 != 0 {
		goto aU
	}
	b5 = 20
aV:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(J)+32)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+199)))
	if b6 == 2 {
		goto aW
	}
	b7 = b6
aX:
	if b7&1 != 0 {
		goto aY
	}
	b8 = 20
aZ:
	b9 = J + b8
	fb = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)+228))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+225)))
	if fd == 1 {
		goto U
	}
	fe = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fe != aX {
		a1 = aX
		goto V
	}
	aj = 1
	ff = m.G0
	C = ff - 16
	m.G0 = C
	aY = aj + aX
	if uint32(aj) <= uint32(aY) {
		goto a0
	}
	ca = 0
	Fn257(m, ca, ca)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = c
	if eC&255 == 2 {
		goto a2
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if eT != 1 {
		k = c
		r = Y
		s = H
		t = z
		u = I
		goto d
	}
	eU = m.G0
	g = eU - 64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b + 428
	eV = m.G2
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(eV+45)<<32 | base.I64_extend_i32_u(g+12)
	eW = m.G1
	Fn214(m, g+52, eW+29878, g+16)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(eX)))
	bS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bS {
		bT = aW
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bS + 1
	eY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	bT = eZ
a3:
	e0 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Fn772(m, g+32, e0)
	a = m.M
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bU
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = bU
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = bT
	gL = *(*int64)(unsafe.Add(a, uint32(g)+52))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = gL
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = e1
	bV = g + 16
	Fn545(m, b+384, bV)
	a = m.M
	Fn418(m, bV)
	a = m.M
	m.G0 = g + 64
	Fn623(m, l0, b+384)
	a = m.M
	goto N
R:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(eI)+87)))
	if eJ&16 != 0 {
		goto a4
	}
	eK = m.G6
	bJ = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < bJ {
		goto a5
	}
	eL = m.G6
	*(*int32)(unsafe.Add(a, uint32(eL))) = bJ + 1
a5:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bK + 1
a6:
	aa = m.Env.Malloc(m, int32(8))
	a = m.M
	if aa == 0 {
		goto aR
	}
	eM = m.G6
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = eM
	*(*int32)(unsafe.Add(a, uint32(aa))) = c
	eN = m.G1
	ab = 0
	ac = aa
	ad = 1
	ae = eN + 526372
	af = aO & -256
	aF = 0
	ag = aP
s:
	*(*uint8)(unsafe.Add(a, uint32(b)+412)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = af
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	*(*uint16)(unsafe.Add(a, uint32(b)+413)) = uint16(eO)
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+415)) = uint8(eP)
	Fn623(m, l0, b+384)
	a = m.M
	goto f
a7:
	I = *(*int32)(unsafe.Add(a, uint32(b)+384))
	bO = Fn570(m, l1+8, z, I)
	a = m.M
	if bO == 0 {
		goto a1
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bO)))
	if uint32(aM) <= uint32(ah) {
		goto aQ
	}
	f = c
	J = bD + ah*36
	bP = ah
	bQ = I
	bR = z
	o = z
	p = I
	goto aC
a4:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bL + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	z = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+384)
	a = m.M
	if z != 0 {
		goto a7
	}
	Fn239(m, b+520)
	a = m.M
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+548)))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+544))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+540))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+536))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+524))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+520))
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		ab = aQ
		ac = aS
		ad = aT
		ae = aR
		af = aV
		aF = bl
		ag = aU
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		ab = aQ
		ac = aS
		ad = aT
		ae = aR
		af = aV
		aF = bl
		ag = aU
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = aQ
	ac = aS
	ad = aT
	ae = aR
	af = aV
	aF = bl
	ag = aU
	goto s
a2:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bW {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
a9:
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bX
	e2 = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = e2 + 53
	Fn643(m, b+384, l1, b+428, b+424, l3, R, X, b+224)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if e3 != -1 {
		e4 = *(*int32)(unsafe.Add(a, uint32(b)+392))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e4
		gM = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(l0))) = gM
		Fn575(m, b+440)
		a = m.M
		goto N
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = bX
	if ai == 0 {
		goto t
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bZ
	if bZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
t:
	k = c
	r = Y
	s = H
	t = z
	u = I
	goto d
ba:
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = b4
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = b3
	if ap == 0 {
		goto u
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cx {
		goto u
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cy
	if cy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	if ao == 0 {
		goto v
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cz {
		goto v
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cA
	if cA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
v:
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = b2
	if aq == 0 {
		k = f
		r = B
		s = A
		t = o
		u = p
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cB {
		k = f
		r = B
		s = A
		t = o
		u = p
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cC
	if cC != 0 {
		k = f
		r = B
		s = A
		t = o
		u = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	k = f
	r = B
	s = A
	t = o
	u = p
	goto d
aS:
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[2])))
	if 0 < fA {
		goto bb
	}
	Fn224(m, f)
	a = m.M
w:
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ct {
		goto W
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cu
	if cu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		K = B
		T = A
		L = o
		U = p
		goto g
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	if cw == 0 {
		cL = B
		cM = A
		cN = o
		cO = p
		goto S
	}
	K = B
	T = A
	L = o
	U = p
	goto g
aU:
	b5 = 0
	goto aV
aW:
	b7 = fa
	goto aX
aY:
	b8 = b5
	goto aZ
U:
	fo = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+225)) = uint8(fo)
	Fn644(m, b+384, e, fc, fb)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if ce != -1 {
		ck = ce
		goto X
	}
	fp = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fp != a2 {
		a6 = a2
		goto Y
	}
	ak = 1
	fq = m.G0
	D = fq - 16
	m.G0 = D
	a3 = ak + a2
	if uint32(ak) <= uint32(a3) {
		goto bc
	}
	cf = 0
	Fn257(m, cf, cf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a1 + 1
	fm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fn = 44
	*(*uint8)(unsafe.Add(a, uint32(fm+a1))) = uint8(fn)
	goto U
bd:
	fl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a1 = fl
	goto V
a0:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	fg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cc = 8
	cd = cb << 1
	if uint32(aY) < uint32(cd) {
		goto be
	}
	aZ = aY
bf:
	if uint32(aZ) < uint32(cc) {
		goto bg
	}
	a0 = aZ
bh:
	Fn259(m, C+4, cb, fg, a0, aj, aj)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if fh != 1 {
		goto bi
	}
	fi = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn257(m, fi, fj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	aZ = cd
	goto bf
bg:
	a0 = cc
	goto bh
bi:
	fk = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = fk
	m.G0 = C + 16
	goto bd
X:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+388))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gN
	*(*int32)(unsafe.Add(a, uint32(l0))) = ck
	al = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = b3
	am = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = b4
	if al == 0 {
		goto x
	}
	cl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cl {
		goto x
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cm
	if cm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	if am == 0 {
		goto y
	}
	cn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cn {
		goto y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = co
	if co != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	an = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = b2
	if an == 0 {
		l = f
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cp {
		l = f
		goto c
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cq
	if cq != 0 {
		l = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	l = f
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a6 + 1
	fx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fy = 58
	*(*uint8)(unsafe.Add(a, uint32(fx+a6))) = uint8(fy)
	Fn615(m, b+384, e8+8, b+424, e, l3)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if cj == -1 {
		goto ba
	}
	ck = cj
	goto X
bj:
	fw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a6 = fw
	goto Y
bc:
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	fr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ch = 8
	ci = cg << 1
	if uint32(a3) < uint32(ci) {
		goto bk
	}
	a4 = a3
bl:
	if uint32(a4) < uint32(ch) {
		goto bm
	}
	a5 = a4
bn:
	Fn259(m, D+4, cg, fr, a5, ak, ak)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if fs != 1 {
		goto bo
	}
	ft = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn257(m, ft, fu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	a4 = ci
	goto bl
bm:
	a5 = ch
	goto bn
bo:
	fv = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = fv
	m.G0 = D + 16
	goto bj
bb:
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cr {
		goto w
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	if cs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto w
aO:
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cF {
		goto r
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cG
	if cG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto r
av:
	cS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cS {
		goto f
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cT
	if cT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto f
bp:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	dE = m.G1
	Fn217(m, dE+211140, 81, dE+517260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	dD = b + 232
	gm = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	Fn578(m, dD, cZ, a7, j, gm)
	a = m.M
	Fn623(m, l0, dD)
	a = m.M
	goto I
as:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if fM != 1 {
		goto Z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c2
	if a9 == c2 {
		goto Z
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	at = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if at == 0 {
		goto z
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c4 {
		goto z
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c5
	if c5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a9
	goto j
Z:
	Fn590(m, b+8, b+256)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = fN
	d = fO
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = v
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+87)))
	if f4&16 != 0 {
		goto br
	}
	f5 = m.G6
	dh = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < dh {
		goto bs
	}
	f6 = m.G6
	*(*int32)(unsafe.Add(a, uint32(f6))) = dh + 1
bs:
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < di {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = di + 1
bt:
	ay = m.Env.Malloc(m, int32(8))
	a = m.M
	if ay == 0 {
		goto bp
	}
	f7 = m.G6
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = f7
	*(*int32)(unsafe.Add(a, uint32(ay))) = d
	f8 = m.G1
	dj = 0
	do = dj
	dp = dj
	dq = ay
	dr = f8 + 526372
	ds = ar
	dt = 1
	du = as
	d7 = 0
bu:
	*(*uint8)(unsafe.Add(a, uint32(b)+412)) = uint8(dp)
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = du
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(c0))))
	*(*uint16)(unsafe.Add(a, uint32(b)+413)) = uint16(ge)
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+415)) = uint8(gf)
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ds<<8 | do
	Fn623(m, l0, b+384)
	a = m.M
	goto e
K:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dc&1 != 0 {
		goto bq
	}
	if dc&65280 == 0 {
		goto aa
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+228))
	fT = *(*int32)(unsafe.Add(a, uint32(n)))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fT != ba {
		be = ba
		goto ab
	}
	ax = 1
	fU = m.G0
	E = fU - 16
	m.G0 = E
	bb = ax + ba
	if uint32(ax) <= uint32(bb) {
		goto bv
	}
	dd = 0
	Fn257(m, dd, dd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = be + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f2 = 125
	*(*uint8)(unsafe.Add(a, uint32(f1+be))) = uint8(f2)
	goto aa
bw:
	f0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	be = f0
	goto ab
bv:
	de = *(*int32)(unsafe.Add(a, uint32(n)))
	fV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	df = 8
	dg = de << 1
	if uint32(bb) < uint32(dg) {
		goto bx
	}
	bc = bb
by:
	if uint32(bc) < uint32(df) {
		goto bz
	}
	bd = bc
bA:
	Fn259(m, E+4, de, fV, bd, ax, ax)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if fW != 1 {
		goto bB
	}
	fX = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn257(m, fX, fY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	bc = dg
	goto by
bz:
	bd = df
	goto bA
bB:
	fZ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = fZ
	m.G0 = E + 16
	goto bw
bC:
	az = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = bf
	Fn643(m, b+428, l1, b+440, b+424, l3, R, X, b+224)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if gg == -1 {
		goto bD
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gh
	gU = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gU
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[2])))
	if 0 < gj {
		goto bE
	}
	Fn224(m, d)
	a = m.M
	goto e
br:
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dk {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dk + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	bf = m.Env.PyUnicode_AsUTF8AndSize(m, d, b+384)
	a = m.M
	if bf != 0 {
		goto bC
	}
	Fn239(m, b+480)
	a = m.M
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+508)))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+504))
	gb = *(*int32)(unsafe.Add(a, uint32(b)+500))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+496))
	gT = *(*int64)(unsafe.Add(a, uint32(b)+488))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+484))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+480))
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto ac
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dn
	if dn != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	do = dl & 255
	dp = f9
	dq = gb
	dr = ga
	ds = int32(uint32(dl) >> 8)
	dt = gc
	du = gd
	d7 = gT
	goto bu
bD:
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[2])))
	if 0 < gl {
		goto bG
	}
	Fn224(m, d)
	a = m.M
A:
	dz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dz {
		goto ad
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dA
	if dA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	bg = int32(uint32(bf) >> 8)
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dB {
		ar = bg
		as = az
		goto j
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		ar = bg
		as = az
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ar = bg
	as = az
	goto j
bE:
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dv {
		goto e
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dw
	if dw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
bG:
	dx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dx {
		goto A
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dy
	if dy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto A
D:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = bi + 1
	gw = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	N = gw + bi*36
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = bh
	dZ = 14
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = dZ
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = dZ
	*(*int32)(unsafe.Add(a, uint32(N))) = 2
	goto h
an:
	bk = dY
	goto ao
ap:
	gv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bk
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = gv
	m.G0 = F + 16
	goto D
al:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
}
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var V, d8, b, d9, G, w, h, j, bm, ea, aG, W, eb, x, aH, bn int32
	var bo, ec, bp, bq, aI, aJ, ed, ee, ef, eg, eh, aK, ei, ej, aL, ek int32
	var el, y, em, en, eo, P, br, bs, bt, ep, eq, er, Q, bu, bv, bw int32
	var bx, by, bz, es, et, eu, R, ev, ew, bA, ex, ey, X, bB, ez, bC int32
	var eA, eB, bD, aM, eC, bE, aN, Y, H, aO, aP, eD, eE, bF, bG, i int32
	var c, S, Z, bH, eF, bI, eG, eH, eI, eJ, eK, bJ, eL, bK, aa, eM int32
	var eN, bL, z, aQ, aR, aS, aT, aU, aV, bM, bN, ab, ac, ad, ae, af int32
	var ag, eO, eP, I, bO, ah, f, J, bP, bQ, bR, o, p, eQ, eR, eS int32
	var eT, eU, g, eV, eW, eX, aW, bS, eY, eZ, bT, e0, bU, e1, bV, bW int32
	var bX, e2, e3, e4, ai, bY, bZ, A, B, b0, e5, e6, b1, b2, b3, b4 int32
	var e7, e8, e9, b5, fa, b6, b7, b8, b9, fb, fc, e, fd, fe, aX, aj int32
	var ff, C, aY, ca, cb, fg, cc, cd, aZ, a0, fh, fi, fj, fk, fl, a1 int32
	var fm, fn, fo, ce, fp, a2, ak, fq, D, a3, cf, cg, fr, ch, ci, a4 int32
	var a5, fs, ft, fu, fv, fw, a6, fx, fy, cj, ck, al, am, cl, cm, cn int32
	var co, an, cp, cq, fz, fA, cr, cs, ct, cu, cv, cw, ao, ap, cx, cy int32
	var cz, cA, aq, cB, cC, fB, fC, cD, q, fD, fE, cE, k, r, s, t int32
	var u, fF, fG, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, K, T, L int32
	var U, cP, fH, cQ, cR, l, fI, fJ, cS, cT, cU, cV, cW, cX, a7, cY int32
	var fK, cZ, c0, a8, ar, as, c1, fL, fM, a9, c2, c3, at, c4, c5, fN int32
	var fO, v, d, fP, au, c6, c7, av, c8, c9, aw, da, db, fQ, fR, fS int32
	var dc, n, fT, ba, ax, fU, E, bb, dd, de, fV, df, dg, bc, bd, fW int32
	var fX, fY, fZ, f0, be, f1, f2, f3, f4, f5, dh, f6, di, ay, f7, f8 int32
	var dj, dk, bf, f9, ga, gb, gc, gd, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, ge, gf, az, gg, gh, gi, gj, dv, dw, gk, gl, dx, dy, dz int32
	var dA, bg, dB, dC, dD, gm, dE, dF, dG, dH, dI, dJ, dK, gn, aA, dL int32
	var dM, aB, dN, dO, aC, dP, dQ, dR, dS, dT, dU, bh, aD, dV, dW, bi int32
	var gp, aE, gq, F, bj, dX, gr, dY, bk, gs, gt, gu, gv, gw, N, dZ int32
	var d0, O, d1, gx, d2, gy, d3, d4, d5, gz, gA int32
	var gB, gC, gD, gE, gF, gG, bl, aF, gH, gI, gJ, gK, gL, gM, gN, d6 int64
	var gO, gP, gQ, gR, gS, gT, d7, gU, gV, gW, gX int64
	V = 0
	d8 = m.G0
	b = d8 - 560
	m.G0 = b
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn587(m, b+24, d9, G)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if w == V {
		goto ae
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = *(*int32)(unsafe.Add(a, uint32(l3)+208))
	if j == 0 {
		goto af
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= bm {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bm + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	Fn588(m, b+40, w)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(l4)))
	aG = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ea != aG {
		aK = aG
		goto B
	}
	W = 1
	eb = m.G0
	x = eb - 16
	m.G0 = x
	aH = W + aG
	if uint32(W) <= uint32(aH) {
		goto ah
	}
	bn = 0
	Fn257(m, bn, bn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn194(m, 1, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 560
	return
h:
	d0 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	O = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d1 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = d1 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	gx = Fn314(m, d0, l2, b+40)
	a = m.M
	d2 = gx & 255
	if d2 != 39 {
		d3 = d2
		goto ak
	}
	gy = Fn315(m, d0, l2)
	a = m.M
	d3 = gy & 255
ak:
	d4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d4 {
		goto C
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d5
	if d5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
C:
	Fn668(m, b+232, d3, l2, l4, l3)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if gz == -1 {
		goto al
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gA
	gX = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gX
	goto b
l:
	aD = m.Env.Malloc(m, int32(14))
	a = m.M
	if aD == 0 {
		goto ai
	}
	dV = m.G1
	gV = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(aD)+6)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(aD))) = gW
	dW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= dW {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dW + 1
am:
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	gp = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if bi != gp {
		goto D
	}
	aE = l3 + 144
	gq = m.G0
	F = gq - 16
	m.G0 = F
	bj = 4
	dX = *(*int32)(unsafe.Add(a, uint32(aE)))
	gr = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dY = dX << 1
	if uint32(bj) < uint32(dY) {
		goto an
	}
	bk = bj
ao:
	Fn259(m, F+bj, dX, gr, bk, 4, 36)
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if gs != 1 {
		goto ap
	}
	gt = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn257(m, gt, gu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
a:
	dR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dR {
		goto F
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dS
	if dS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	dT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dT {
		goto b
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dU
	if dU != 0 {
		goto b
	}
	goto E
e:
	dH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dH {
		goto G
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dI
	if dI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dJ {
		goto H
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dK
	if dK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if gn == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if aA == 0 {
		goto i
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dL {
		goto i
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dM
	if dM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
i:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if aB == 0 {
		goto m
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dN {
		goto m
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dO
	if dO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
m:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if aC == 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dP {
		goto a
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dQ
	if dQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto a
I:
	if h == 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dF {
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dG
	if dG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
J:
	Fn589(m, b+232)
	a = m.M
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if fK == 0 {
		goto aq
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if uint32(a7) < uint32(cZ) {
		goto ar
	}
aq:
	c0 = b + 509
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 1
	ar = a8
	as = cY
j:
	Fn590(m, b+16, b+240)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c1 == 0 {
		goto as
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = fL
	d = c1
at:
	if d != 0 {
		goto au
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if fP == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if au == 0 {
		goto k
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c6 {
		goto k
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c7
	if c7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if av == 0 {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c8 {
		goto n
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c9
	if c9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if aw == 0 {
		goto o
	}
	da = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < da {
		goto o
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = db
	if db != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if fQ == -1 {
		goto K
	}
	Fn684(m, b+232, l1+80, b+36, b+224, l1, l3, R)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if fR == -1 {
		goto K
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fS
	gS = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gS
	goto a
f:
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cU {
		goto L
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cV
	if cV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto M
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cX
	if cX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	Fn589(m, b+232)
	a = m.M
	goto I
c:
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[2])))
	if 0 < fJ {
		goto av
	}
	Fn224(m, l)
	a = m.M
	goto f
N:
	l = c
	goto c
aw:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gR
	Fn623(m, l0, b+384)
	a = m.M
	if h == 0 {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cQ {
		goto p
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	if cR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	Fn589(m, b+40)
	a = m.M
	goto a
ax:
	*(*int32)(unsafe.Add(a, uint32(P))) = br + 1
	bh = P
	goto l
O:
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if ev == 0 {
		goto P
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if ew&1 != 0 {
		goto P
	}
	X = l1 + 72
Q:
	base.MemoryCopy(m, b+232, b+40, int32(144))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+368))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if bB == ez {
		a7 = 0
		cY = V
		goto J
	}
	bC = b + 549
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	bE = 0
	aN = bB
	Y = bE
	H = bE
	aO = V
	aP = V
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = aN + 1
	eD = *(*int32)(unsafe.Add(a, uint32(b)+240))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if 16 < uint32(eE) {
		goto az
	}
	bF = b + 236
aA:
	bG = bF + aN<<3
	i = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	c = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = i
	if uint32(aM) <= uint32(H) {
		goto R
	}
	S = bD + H*36
	Z = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if Z != c {
		goto R
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741824 <= bH {
		bI = Z
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bH + 1
	eF = *(*int32)(unsafe.Add(a, uint32(S)+20))
	bI = eF
aB:
	eG = *(*int32)(unsafe.Add(a, uint32(S)+28))
	eH = *(*int32)(unsafe.Add(a, uint32(S)+24))
	f = bI
	J = S
	bP = H
	bQ = eG
	bR = eH
	o = aO
	p = aP
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = f
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+33)))
	eR = *(*int32)(unsafe.Add(a, uint32(R)))
	Fn571(m, b+384, eB, eA, b+380, i, J, l3, eR)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if eS == 0 {
		goto aD
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	gI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gH
	Fn623(m, l0, b+440)
	a = m.M
	l = f
	goto c
aE:
	es = m.G1
	Fn450(m, b+232, es+604404, b+384)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if et != 0 {
		goto aw
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+236))
	R = eu
	goto O
aF:
	Q = m.G1
	gC = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(y)+31)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(y))) = gG
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 167503724544
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = -4294967257
	bu = b + 192
	bv = b + 232
	Fn545(m, bu, bv)
	a = m.M
	Fn418(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	Fn623(m, l0, bu)
	a = m.M
	if h == 0 {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz == 0 {
		goto E
	}
	goto b
ae:
	em = m.G15
	if G == em {
		goto h
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if en != 0 {
		goto aG
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if eo == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	if P != 0 {
		goto aH
	}
	bh = 0
	goto l
af:
	y = m.Env.Malloc(m, int32(39))
	a = m.M
	if y != 0 {
		goto aF
	}
	Fn194(m, 1, 39)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = aK + 1
	ei = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ej = 123
	*(*uint8)(unsafe.Add(a, uint32(ei+aK))) = uint8(ej)
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = base.I64_extend_i32_u(l4)<<32 | 256
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = 7
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = aL + 55071
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = aL + 55058
	ek = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = b + 440
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = b + 428
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b + 559
	if ek != 2 {
		goto aE
	}
	el = m.G1
	R = el + 604408
	goto O
aI:
	eh = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aK = eh
	goto B
ah:
	bo = *(*int32)(unsafe.Add(a, uint32(l4)))
	ec = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bp = 8
	bq = bo << 1
	if uint32(aH) < uint32(bq) {
		goto aJ
	}
	aI = aH
aK:
	if uint32(aI) < uint32(bp) {
		goto aL
	}
	aJ = aI
aM:
	Fn259(m, x+4, bo, ec, aJ, W, W)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ed != 1 {
		goto aN
	}
	ee = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn257(m, ee, ef)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	aI = bq
	goto aK
aL:
	aJ = bp
	goto aM
aN:
	eg = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aJ
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eg
	m.G0 = x + 16
	goto aI
aG:
	bs = 40
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bs
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bt + 54681
	ep = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(ep+8)<<32 | base.I64_extend_i32_u(b+384)
	Fn214(m, b+232, bt+3861, b+bs)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if eq == -1 {
		goto h
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = er
	gB = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gB
	goto b
aH:
	br = *(*int32)(unsafe.Add(a, uint32(P)))
	if br < 1073741824 {
		goto ax
	}
	bh = P
	goto l
P:
	bA = m.G1
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[9]))))
	if ex == 3 {
		X = bA + 604512
		goto Q
	}
	ey = m.G1
	Fn402(m)
	a = m.M
	X = ey + 604512
	goto Q
az:
	bF = eD
	goto aA
g:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+368))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if cP != fH {
		aN = cP
		Y = K
		H = T
		aO = L
		aP = U
		goto ay
	}
	a7 = K
	cY = L
	goto J
S:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	K = cL
	T = cM
	L = cN
	U = cO
	goto g
d:
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[2])))
	if 0 < fG {
		goto aO
	}
	Fn224(m, k)
	a = m.M
r:
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cH {
		goto T
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cI
	if cI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		K = r
		T = s
		L = t
		U = u
		goto g
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	if cK != 0 {
		K = r
		T = s
		L = t
		U = u
		goto g
	}
	cL = r
	cM = s
	cN = t
	cO = u
	goto S
aP:
	cE = m.G1
	Fn217(m, cE+211140, 81, cE+494208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	fB = m.G1
	fC = m.G0
	cD = 32
	q = fC - cD
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ah
	fD = m.G2
	d6 = base.I64_extend_i32_u(fD+cD) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = d6 | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = d6 | base.I64_extend_i32_u(q+12)
	fE = m.G1
	Fn217(m, fE+1375, q+16, fB+494352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	A = bP + 1
	B = Y + eQ
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if b0 == 0 {
		goto aS
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= b1 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b1 + 1
aT:
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = f
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = e6
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = e5
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if e7 == 1 {
		goto aP
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b0)))
	e9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if e9 != 0 {
		goto aU
	}
	b5 = 20
aV:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(J)+32)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+199)))
	if b6 == 2 {
		goto aW
	}
	b7 = b6
aX:
	if b7&1 != 0 {
		goto aY
	}
	b8 = 20
aZ:
	b9 = J + b8
	fb = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)+228))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+225)))
	if fd == 1 {
		goto U
	}
	fe = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fe != aX {
		a1 = aX
		goto V
	}
	aj = 1
	ff = m.G0
	C = ff - 16
	m.G0 = C
	aY = aj + aX
	if uint32(aj) <= uint32(aY) {
		goto a0
	}
	ca = 0
	Fn257(m, ca, ca)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = c
	if eC&255 == 2 {
		goto a2
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if eT != 1 {
		k = c
		r = Y
		s = H
		t = z
		u = I
		goto d
	}
	eU = m.G0
	g = eU - 64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b + 428
	eV = m.G2
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(eV+45)<<32 | base.I64_extend_i32_u(g+12)
	eW = m.G1
	Fn214(m, g+52, eW+29878, g+16)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(eX)))
	bS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bS {
		bT = aW
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bS + 1
	eY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	bT = eZ
a3:
	e0 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Fn772(m, g+32, e0)
	a = m.M
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bU
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = bU
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = bT
	gL = *(*int64)(unsafe.Add(a, uint32(g)+52))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = gL
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = e1
	bV = g + 16
	Fn545(m, b+384, bV)
	a = m.M
	Fn418(m, bV)
	a = m.M
	m.G0 = g + 64
	Fn623(m, l0, b+384)
	a = m.M
	goto N
R:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(eI)+87)))
	if eJ&16 != 0 {
		goto a4
	}
	eK = m.G6
	bJ = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < bJ {
		goto a5
	}
	eL = m.G6
	*(*int32)(unsafe.Add(a, uint32(eL))) = bJ + 1
a5:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bK + 1
a6:
	aa = m.Env.Malloc(m, int32(8))
	a = m.M
	if aa == 0 {
		goto aR
	}
	eM = m.G6
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = eM
	*(*int32)(unsafe.Add(a, uint32(aa))) = c
	eN = m.G1
	ab = 0
	ac = aa
	ad = 1
	ae = eN + 526372
	af = aO & -256
	aF = 0
	ag = aP
s:
	*(*uint8)(unsafe.Add(a, uint32(b)+412)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = af
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	*(*uint16)(unsafe.Add(a, uint32(b)+413)) = uint16(eO)
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+415)) = uint8(eP)
	Fn623(m, l0, b+384)
	a = m.M
	goto f
a7:
	I = *(*int32)(unsafe.Add(a, uint32(b)+384))
	bO = Fn570(m, l1+8, z, I)
	a = m.M
	if bO == 0 {
		goto a1
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bO)))
	if uint32(aM) <= uint32(ah) {
		goto aQ
	}
	f = c
	J = bD + ah*36
	bP = ah
	bQ = I
	bR = z
	o = z
	p = I
	goto aC
a4:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bL + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	z = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+384)
	a = m.M
	if z != 0 {
		goto a7
	}
	Fn239(m, b+520)
	a = m.M
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+548)))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+544))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+540))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+536))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+524))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+520))
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		ab = aQ
		ac = aS
		ad = aT
		ae = aR
		af = aV
		aF = bl
		ag = aU
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		ab = aQ
		ac = aS
		ad = aT
		ae = aR
		af = aV
		aF = bl
		ag = aU
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = aQ
	ac = aS
	ad = aT
	ae = aR
	af = aV
	aF = bl
	ag = aU
	goto s
a2:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bW {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
a9:
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bX
	e2 = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = e2 + 53
	Fn672(m, b+384, l1, b+428, b+424, l3, R, X, b+224)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if e3 != -1 {
		e4 = *(*int32)(unsafe.Add(a, uint32(b)+392))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e4
		gM = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(l0))) = gM
		Fn575(m, b+440)
		a = m.M
		goto N
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = bX
	if ai == 0 {
		goto t
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bZ
	if bZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
t:
	k = c
	r = Y
	s = H
	t = z
	u = I
	goto d
ba:
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = b4
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = b3
	if ap == 0 {
		goto u
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cx {
		goto u
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cy
	if cy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	if ao == 0 {
		goto v
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cz {
		goto v
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cA
	if cA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
v:
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = b2
	if aq == 0 {
		k = f
		r = B
		s = A
		t = o
		u = p
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cB {
		k = f
		r = B
		s = A
		t = o
		u = p
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cC
	if cC != 0 {
		k = f
		r = B
		s = A
		t = o
		u = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	k = f
	r = B
	s = A
	t = o
	u = p
	goto d
aS:
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[2])))
	if 0 < fA {
		goto bb
	}
	Fn224(m, f)
	a = m.M
w:
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ct {
		goto W
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cu
	if cu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		K = B
		T = A
		L = o
		U = p
		goto g
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	if cw == 0 {
		cL = B
		cM = A
		cN = o
		cO = p
		goto S
	}
	K = B
	T = A
	L = o
	U = p
	goto g
aU:
	b5 = 0
	goto aV
aW:
	b7 = fa
	goto aX
aY:
	b8 = b5
	goto aZ
U:
	fo = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+225)) = uint8(fo)
	Fn673(m, b+384, e, fc, fb)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if ce != -1 {
		ck = ce
		goto X
	}
	fp = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fp != a2 {
		a6 = a2
		goto Y
	}
	ak = 1
	fq = m.G0
	D = fq - 16
	m.G0 = D
	a3 = ak + a2
	if uint32(ak) <= uint32(a3) {
		goto bc
	}
	cf = 0
	Fn257(m, cf, cf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a1 + 1
	fm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fn = 44
	*(*uint8)(unsafe.Add(a, uint32(fm+a1))) = uint8(fn)
	goto U
bd:
	fl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a1 = fl
	goto V
a0:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	fg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cc = 8
	cd = cb << 1
	if uint32(aY) < uint32(cd) {
		goto be
	}
	aZ = aY
bf:
	if uint32(aZ) < uint32(cc) {
		goto bg
	}
	a0 = aZ
bh:
	Fn259(m, C+4, cb, fg, a0, aj, aj)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if fh != 1 {
		goto bi
	}
	fi = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn257(m, fi, fj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	aZ = cd
	goto bf
bg:
	a0 = cc
	goto bh
bi:
	fk = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = fk
	m.G0 = C + 16
	goto bd
X:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+388))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gN
	*(*int32)(unsafe.Add(a, uint32(l0))) = ck
	al = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = b3
	am = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = b4
	if al == 0 {
		goto x
	}
	cl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cl {
		goto x
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cm
	if cm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	if am == 0 {
		goto y
	}
	cn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cn {
		goto y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = co
	if co != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	an = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = b2
	if an == 0 {
		l = f
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cp {
		l = f
		goto c
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cq
	if cq != 0 {
		l = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	l = f
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a6 + 1
	fx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fy = 58
	*(*uint8)(unsafe.Add(a, uint32(fx+a6))) = uint8(fy)
	Fn617(m, b+384, e8+8, b+424, e, l3)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if cj == -1 {
		goto ba
	}
	ck = cj
	goto X
bj:
	fw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a6 = fw
	goto Y
bc:
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	fr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ch = 8
	ci = cg << 1
	if uint32(a3) < uint32(ci) {
		goto bk
	}
	a4 = a3
bl:
	if uint32(a4) < uint32(ch) {
		goto bm
	}
	a5 = a4
bn:
	Fn259(m, D+4, cg, fr, a5, ak, ak)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if fs != 1 {
		goto bo
	}
	ft = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn257(m, ft, fu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	a4 = ci
	goto bl
bm:
	a5 = ch
	goto bn
bo:
	fv = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = fv
	m.G0 = D + 16
	goto bj
bb:
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cr {
		goto w
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	if cs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto w
aO:
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cF {
		goto r
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cG
	if cG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto r
av:
	cS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cS {
		goto f
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cT
	if cT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto f
bp:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	dE = m.G1
	Fn217(m, dE+211140, 81, dE+517260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	dD = b + 232
	gm = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	Fn578(m, dD, cZ, a7, j, gm)
	a = m.M
	Fn623(m, l0, dD)
	a = m.M
	goto I
as:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if fM != 1 {
		goto Z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c2
	if a9 == c2 {
		goto Z
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	at = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if at == 0 {
		goto z
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c4 {
		goto z
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c5
	if c5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a9
	goto j
Z:
	Fn590(m, b+8, b+256)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = fN
	d = fO
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = v
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+87)))
	if f4&16 != 0 {
		goto br
	}
	f5 = m.G6
	dh = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < dh {
		goto bs
	}
	f6 = m.G6
	*(*int32)(unsafe.Add(a, uint32(f6))) = dh + 1
bs:
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < di {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = di + 1
bt:
	ay = m.Env.Malloc(m, int32(8))
	a = m.M
	if ay == 0 {
		goto bp
	}
	f7 = m.G6
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = f7
	*(*int32)(unsafe.Add(a, uint32(ay))) = d
	f8 = m.G1
	dj = 0
	do = dj
	dp = dj
	dq = ay
	dr = f8 + 526372
	ds = ar
	dt = 1
	du = as
	d7 = 0
bu:
	*(*uint8)(unsafe.Add(a, uint32(b)+412)) = uint8(dp)
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = du
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(c0))))
	*(*uint16)(unsafe.Add(a, uint32(b)+413)) = uint16(ge)
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+415)) = uint8(gf)
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ds<<8 | do
	Fn623(m, l0, b+384)
	a = m.M
	goto e
K:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dc&1 != 0 {
		goto bq
	}
	if dc&65280 == 0 {
		goto aa
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+228))
	fT = *(*int32)(unsafe.Add(a, uint32(n)))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fT != ba {
		be = ba
		goto ab
	}
	ax = 1
	fU = m.G0
	E = fU - 16
	m.G0 = E
	bb = ax + ba
	if uint32(ax) <= uint32(bb) {
		goto bv
	}
	dd = 0
	Fn257(m, dd, dd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = be + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f2 = 125
	*(*uint8)(unsafe.Add(a, uint32(f1+be))) = uint8(f2)
	goto aa
bw:
	f0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	be = f0
	goto ab
bv:
	de = *(*int32)(unsafe.Add(a, uint32(n)))
	fV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	df = 8
	dg = de << 1
	if uint32(bb) < uint32(dg) {
		goto bx
	}
	bc = bb
by:
	if uint32(bc) < uint32(df) {
		goto bz
	}
	bd = bc
bA:
	Fn259(m, E+4, de, fV, bd, ax, ax)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if fW != 1 {
		goto bB
	}
	fX = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn257(m, fX, fY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	bc = dg
	goto by
bz:
	bd = df
	goto bA
bB:
	fZ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = fZ
	m.G0 = E + 16
	goto bw
bC:
	az = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = bf
	Fn672(m, b+428, l1, b+440, b+424, l3, R, X, b+224)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if gg == -1 {
		goto bD
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gh
	gU = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gU
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[2])))
	if 0 < gj {
		goto bE
	}
	Fn224(m, d)
	a = m.M
	goto e
br:
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dk {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dk + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	bf = m.Env.PyUnicode_AsUTF8AndSize(m, d, b+384)
	a = m.M
	if bf != 0 {
		goto bC
	}
	Fn239(m, b+480)
	a = m.M
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+508)))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+504))
	gb = *(*int32)(unsafe.Add(a, uint32(b)+500))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+496))
	gT = *(*int64)(unsafe.Add(a, uint32(b)+488))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+484))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+480))
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto ac
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dn
	if dn != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	do = dl & 255
	dp = f9
	dq = gb
	dr = ga
	ds = int32(uint32(dl) >> 8)
	dt = gc
	du = gd
	d7 = gT
	goto bu
bD:
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[2])))
	if 0 < gl {
		goto bG
	}
	Fn224(m, d)
	a = m.M
A:
	dz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dz {
		goto ad
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dA
	if dA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	bg = int32(uint32(bf) >> 8)
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dB {
		ar = bg
		as = az
		goto j
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		ar = bg
		as = az
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ar = bg
	as = az
	goto j
bE:
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dv {
		goto e
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dw
	if dw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
bG:
	dx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dx {
		goto A
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dy
	if dy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto A
D:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = bi + 1
	gw = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	N = gw + bi*36
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = bh
	dZ = 14
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = dZ
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = dZ
	*(*int32)(unsafe.Add(a, uint32(N))) = 2
	goto h
an:
	bk = dY
	goto ao
ap:
	gv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bk
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = gv
	m.G0 = F + 16
	goto D
al:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
}
func Fn688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var X, eg, b, eh, F, x, h, k, bp, bq, ei, ej, aH, Y, ek, y int32
	var aI, br, bs, el, bt, bu, aJ, aK, em, en, eo, ep, eq, aL, er, es int32
	var aM, et, eu, z, ev, ew, ex, Q, bv, bw, ey, ez, eA, R, bx, by int32
	var bz, bA, bB, bC, eB, eC, eD, S, eE, eF, bD, eG, eH, Z, bE, eI int32
	var bF, eJ, eK, bG, aN, eL, bH, aO, aa, G, aP, aQ, eM, eN, bI, bJ int32
	var i, c, T, ab, bK, eO, bL, eP, eQ, eR, eS, eT, bM, eU, bN, ac int32
	var eV, eW, bO, A, aR, aS, aT, aU, aV, aW, bP, bQ, ad, ae, af, ag int32
	var ah, ai, eX, eY, H, bR, aj, f, I, bS, bT, bU, p, q, eZ, e0 int32
	var e1, e2, e3, g, e4, e5, e6, aX, bV, e7, e8, bW, e9, bX, fa, bY int32
	var bZ, b0, fb, fc, fd, ak, b1, b2, B, C, b3, fe, ff, b4, b5, b6 int32
	var b7, fg, fh, b8, fi, b9, ca, cb, cc, fj, fk, cd, fl, j, fm, aY int32
	var ce, cf, fn, D, aZ, cg, ch, fo, ci, cj, a0, a1, fp, fq, fr, fs int32
	var ft, a2, fu, fv, ck, cl, al, am, cm, cn, co, cp, an, cq, cr, fw int32
	var fx, cs, ct, cu, cv, cw, cx, fy, ao, ap, cy, cz, cA, cB, aq, cC int32
	var cD, fz, fA, cE, r, fB, fC, cF, n, s, t, u, v, fD, fE, cG int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, J, U, K, V, cQ, fF, cR int32
	var cS, o, fG, fH, cT, cU, cV, cW, cX, cY, a3, cZ, fI, c0, c1, a4 int32
	var ar, as, c2, fJ, fK, a5, c3, c4, at, c5, c6, fL, fM, w, d, fN int32
	var au, c7, c8, av, c9, da, aw, db, dc, fO, fP, fQ, dd, e, W, fR int32
	var a6, fS, fT, fU, a7, a8, fV, a9, ax, de, fW, L, fX, fY, ba, df int32
	var ay, dg, dh, fZ, f0, f1, di, bb, bc, bd, dj, N, f2, be, f3, bf int32
	var f4, f5, f6, f7, f8, f9, dk, dl, ga, gb, gc, gd, dm, ge, dn, az int32
	var gf, gg, do, dp, bg, gh, gi, gj, gk, gl, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, gm, gn, aA, gp, gq, gr, gs, dA, dB, gt, gu, dC int32
	var dD, dE, dF, bh, dG, dH, dI, gv, dJ, bi, gw, l, dK, dL, gx, dM int32
	var dN, dO, dP, dQ, dR, gy, aB, dS, dT, aC, dU, dV, aD, dW, dX, dY int32
	var dZ, d0, d1, bj, aE, d2, d3, bk, gz, aF, gA, E, bl, d4, gB, d5 int32
	var bm, gC, gD, gE, gF, gG, O, d6, d7, P, d8, gH, d9, gI, ea, eb int32
	var ec, gJ, gK int32
	var gL, gM, gN, gO, gP, gQ, bn, aG, gR, gS, gT, gU, gV, gW, gX, ed int64
	var gY, gZ, g0, g1, g2, bo, g3, g4, ee, g5, ef, g6, g7, g8 int64
	X = 0
	eg = m.G0
	b = eg - 560
	m.G0 = b
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn587(m, b+16, eh, F)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if x == X {
		goto ac
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l3)+208))
	if k == 0 {
		goto ad
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= bp {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bp + 1
ae:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn588(m, b+32, x)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l4)+24)) = uint8(bq)
	ei = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = ei + 1
	ej = *(*int32)(unsafe.Add(a, uint32(l4)))
	aH = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ej != aH {
		aL = aH
		goto C
	}
	Y = 1
	ek = m.G0
	y = ek - 16
	m.G0 = y
	aI = Y + aH
	if uint32(Y) <= uint32(aI) {
		goto af
	}
	br = 0
	Fn257(m, br, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn194(m, 1, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 560
	return
h:
	d7 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	P = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d8 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = d8 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	gH = Fn314(m, d7, l2, b+32)
	a = m.M
	d9 = gH & 255
	if d9 != 39 {
		ea = d9
		goto ai
	}
	gI = Fn315(m, d7, l2)
	a = m.M
	ea = gI & 255
ai:
	eb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eb {
		goto D
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ec
	if ec != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
D:
	Fn695(m, b+224, ea, l2, l4, l3)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if gJ == -1 {
		goto aj
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gK
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g8
	goto b
l:
	aE = m.Env.Malloc(m, int32(14))
	a = m.M
	if aE == 0 {
		goto ag
	}
	d2 = m.G1
	g6 = *(*int64)(unsafe.Add(a, uint32(d2)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(aE)+6)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(d2)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(aE))) = g7
	d3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741824 <= d3 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = d3 + 1
ak:
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	gz = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if bk != gz {
		goto E
	}
	aF = l3 + 144
	gA = m.G0
	E = gA - 16
	m.G0 = E
	bl = 4
	d4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	gB = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	d5 = d4 << 1
	if uint32(bl) < uint32(d5) {
		goto al
	}
	bm = bl
am:
	Fn259(m, E+bl, d4, gB, bm, 4, 36)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if gC != 1 {
		goto an
	}
	gD = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn257(m, gD, gE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
a:
	dY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dY {
		goto G
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dZ
	if dZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	d0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d0 {
		goto b
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d1
	if d1 != 0 {
		goto b
	}
	goto F
e:
	dO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dO {
		goto H
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dP
	if dP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	dQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dQ {
		goto I
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dR
	if dR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if gy == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if aB == 0 {
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dS {
		goto i
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dT
	if dT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
i:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aC == 0 {
		goto m
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dU {
		goto m
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dV
	if dV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if aD == 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dW {
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dX
	if dX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto a
J:
	if h == 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dM {
		goto a
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dN
	if dN != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
K:
	Fn589(m, b+224)
	a = m.M
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if fI == 0 {
		goto ao
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if uint32(a3) < uint32(c0) {
		goto ap
	}
ao:
	c1 = b + 509
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 1
	ar = a4
	as = cZ
j:
	Fn590(m, b+8, b+232)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c2 == 0 {
		goto aq
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = fJ
	d = c2
ar:
	if d != 0 {
		goto as
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if fN == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if au == 0 {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c7 {
		goto k
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c8
	if c8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if av == 0 {
		goto n
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c9 {
		goto n
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = da
	if da != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if aw == 0 {
		goto o
	}
	db = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < db {
		goto o
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dc
	if dc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	fO = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if fO == -1 {
		goto L
	}
	Fn717(m, b+224, l1+80, b+28, b+216, l1, l3, S)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if fP == -1 {
		goto L
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fQ
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g2
	goto a
f:
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cV {
		goto M
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cW
	if cW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto N
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	if cY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	Fn589(m, b+224)
	a = m.M
	goto J
c:
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[2])))
	if 0 < fH {
		goto at
	}
	Fn224(m, o)
	a = m.M
	goto f
O:
	o = c
	goto c
au:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g1
	Fn623(m, l0, b+376)
	a = m.M
	if h == 0 {
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cR {
		goto p
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cS
	if cS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	Fn589(m, b+32)
	a = m.M
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(Q))) = bv + 1
	bj = Q
	goto l
P:
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if eE == 0 {
		goto Q
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if eF&1 != 0 {
		goto Q
	}
	Z = l1 + 72
R:
	base.MemoryCopy(m, b+224, b+32, int32(144))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+360))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if bE == eI {
		a3 = 0
		cZ = X
		goto K
	}
	bF = b + 549
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	bH = 0
	aO = bE
	aa = bH
	G = bH
	aP = X
	aQ = X
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = aO + 1
	eM = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if 16 < uint32(eN) {
		goto ax
	}
	bI = b + 228
ay:
	bJ = bI + aO<<3
	i = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	c = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = i
	if uint32(aN) <= uint32(G) {
		goto S
	}
	T = bG + G*36
	ab = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if ab != c {
		goto S
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741824 <= bK {
		bL = ab
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bK + 1
	eO = *(*int32)(unsafe.Add(a, uint32(T)+20))
	bL = eO
az:
	eP = *(*int32)(unsafe.Add(a, uint32(T)+28))
	eQ = *(*int32)(unsafe.Add(a, uint32(T)+24))
	f = bL
	I = T
	bS = G
	bT = eP
	bU = eQ
	p = aP
	q = aQ
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = f
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+33)))
	e0 = *(*int32)(unsafe.Add(a, uint32(S)))
	Fn571(m, b+376, eK, eJ, b+372, i, I, l3, e0)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if e1 == 0 {
		goto aB
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+384))
	gS = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gR
	Fn623(m, l0, b+440)
	a = m.M
	o = f
	goto c
aC:
	eB = m.G1
	Fn450(m, b+224, eB+604404, b+376)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if eC != 0 {
		goto au
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+228))
	S = eD
	goto P
aD:
	R = m.G1
	gM = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(z)+31)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(z))) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 167503724544
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = -4294967257
	bx = b + 184
	by = b + 224
	Fn545(m, bx, by)
	a = m.M
	Fn418(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 1
	Fn623(m, l0, bx)
	a = m.M
	if h == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bB {
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bC
	if bC == 0 {
		goto F
	}
	goto b
ac:
	ev = m.G15
	if F == ev {
		goto h
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if ew != 0 {
		goto aE
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if ex == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	if Q != 0 {
		goto aF
	}
	bj = 0
	goto l
ad:
	z = m.Env.Malloc(m, int32(39))
	a = m.M
	if z != 0 {
		goto aD
	}
	Fn194(m, 1, 39)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = aL + 1
	er = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	es = 123
	*(*uint8)(unsafe.Add(a, uint32(er+aL))) = uint8(es)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_extend_i32_u(l4)<<32 | 256
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = 7
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = aM + 55071
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = aM + 55058
	et = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b + 440
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = b + 424
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = b + 559
	if et != 2 {
		goto aC
	}
	eu = m.G1
	S = eu + 604408
	goto P
aG:
	eq = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aL = eq
	goto C
af:
	bs = *(*int32)(unsafe.Add(a, uint32(l4)))
	el = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bt = 8
	bu = bs << 1
	if uint32(aI) < uint32(bu) {
		goto aH
	}
	aJ = aI
aI:
	if uint32(aJ) < uint32(bt) {
		goto aJ
	}
	aK = aJ
aK:
	Fn259(m, y+4, bs, el, aK, Y, Y)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if em != 1 {
		goto aL
	}
	en = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn257(m, en, eo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	aJ = bu
	goto aI
aJ:
	aK = bt
	goto aK
aL:
	ep = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aK
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ep
	m.G0 = y + 16
	goto aG
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 40
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = bw + 54681
	ey = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(ey+8)<<32 | base.I64_extend_i32_u(b+376)
	Fn214(m, b+224, bw+3861, b+32)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ez == -1 {
		goto h
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eA
	gL = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gL
	goto b
aF:
	bv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bv < 1073741824 {
		goto av
	}
	bj = Q
	goto l
Q:
	bD = m.G1
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[9]))))
	if eG == 3 {
		Z = bD + 604512
		goto R
	}
	eH = m.G1
	Fn402(m)
	a = m.M
	Z = eH + 604512
	goto R
ax:
	bI = eM
	goto ay
g:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+360))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if cQ != fF {
		aO = cQ
		aa = J
		G = U
		aP = K
		aQ = V
		goto aw
	}
	a3 = J
	cZ = K
	goto K
T:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	J = cM
	U = cN
	K = cO
	V = cP
	goto g
d:
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[2])))
	if 0 < fE {
		goto aM
	}
	Fn224(m, n)
	a = m.M
r:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto U
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cK {
		J = s
		U = t
		K = u
		V = v
		goto g
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		J = s
		U = t
		K = u
		V = v
		goto g
	}
	cM = s
	cN = t
	cO = u
	cP = v
	goto T
aN:
	cF = m.G1
	Fn217(m, cF+211140, 81, cF+494224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	fz = m.G1
	fA = m.G0
	cE = 32
	r = fA - cE
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aj
	fB = m.G2
	ed = base.I64_extend_i32_u(fB+cE) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ed | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = ed | base.I64_extend_i32_u(r+12)
	fC = m.G1
	Fn217(m, fC+1375, r+16, fz+494352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	B = bS + 1
	C = aa + eZ
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if b3 == 0 {
		goto aQ
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+388))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+384))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= b4 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b4 + 1
aR:
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = f
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = ff
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = fe
	fg = *(*int32)(unsafe.Add(a, uint32(b3)))
	fh = *(*int32)(unsafe.Add(a, uint32(I)))
	if fh != 0 {
		goto aS
	}
	b8 = 20
aT:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(I)+32)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+199)))
	if b9 == 2 {
		goto aU
	}
	ca = b9
aV:
	if ca&1 != 0 {
		goto aW
	}
	cb = 20
aX:
	cc = I + cb
	fj = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	Fn705(m, b+376, b+216, fj, fk)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if cd != -1 {
		cl = cd
		goto V
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+216)))
	if fl == 1 {
		goto aN
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+220))
	fm = *(*int32)(unsafe.Add(a, uint32(j)))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 < uint32(fm-aY) {
		a2 = aY
		goto W
	}
	ce = 2
	cf = 1
	fn = m.G0
	D = fn - 16
	m.G0 = D
	aZ = ce + aY
	if uint32(ce) <= uint32(aZ) {
		goto aY
	}
	cg = 0
	Fn257(m, cg, cg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = c
	if eL&255 == 2 {
		goto a0
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if e2 != 1 {
		n = c
		s = aa
		t = G
		u = A
		v = H
		goto d
	}
	e3 = m.G0
	g = e3 - 64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b + 424
	e4 = m.G2
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(e4+45)<<32 | base.I64_extend_i32_u(g+12)
	e5 = m.G1
	Fn214(m, g+52, e5+29878, g+16)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(e6)))
	bV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bV {
		bW = aX
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bV + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	bW = e8
a1:
	e9 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	Fn772(m, g+32, e9)
	a = m.M
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bX
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = bX
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = bW
	gV = *(*int64)(unsafe.Add(a, uint32(g)+52))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = gV
	fa = *(*int32)(unsafe.Add(a, uint32(g)+60))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = fa
	bY = g + 16
	Fn545(m, b+376, bY)
	a = m.M
	Fn418(m, bY)
	a = m.M
	m.G0 = g + 64
	Fn623(m, l0, b+376)
	a = m.M
	goto O
S:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+87)))
	if eS&16 != 0 {
		goto a2
	}
	eT = m.G6
	bM = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < bM {
		goto a3
	}
	eU = m.G6
	*(*int32)(unsafe.Add(a, uint32(eU))) = bM + 1
a3:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN + 1
a4:
	ac = m.Env.Malloc(m, int32(8))
	a = m.M
	if ac == 0 {
		goto aP
	}
	eV = m.G6
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = eV
	*(*int32)(unsafe.Add(a, uint32(ac))) = c
	eW = m.G1
	ad = 0
	ae = ac
	af = 1
	ag = eW + 526372
	ah = aP & -256
	aG = 0
	ai = aQ
s:
	*(*uint8)(unsafe.Add(a, uint32(b)+404)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ah
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	*(*uint16)(unsafe.Add(a, uint32(b)+405)) = uint16(eX)
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+407)) = uint8(eY)
	Fn623(m, l0, b+376)
	a = m.M
	goto f
a5:
	H = *(*int32)(unsafe.Add(a, uint32(b)+376))
	bR = Fn570(m, l1+8, A, H)
	a = m.M
	if bR == 0 {
		goto aZ
	}
	aj = *(*int32)(unsafe.Add(a, uint32(bR)))
	if uint32(aN) <= uint32(aj) {
		goto aO
	}
	f = c
	I = bG + aj*36
	bS = aj
	bT = H
	bU = A
	p = A
	q = H
	goto aA
a2:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bO + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 0
	A = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+376)
	a = m.M
	if A != 0 {
		goto a5
	}
	Fn239(m, b+520)
	a = m.M
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+548)))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+544))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+540))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+536))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+528))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+524))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+520))
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		ad = aR
		ae = aT
		af = aU
		ag = aS
		ah = aW
		aG = bn
		ai = aV
		goto s
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		ad = aR
		ae = aT
		af = aU
		ag = aS
		ah = aW
		aG = bn
		ai = aV
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = aR
	ae = aT
	af = aU
	ag = aS
	ah = aW
	aG = bn
	ai = aV
	goto s
a0:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bZ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
a7:
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b0
	fb = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = fb + 53
	Fn704(m, b+376, l1, b+424, b+420, l3, S, Z, b+216)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if fc != -1 {
		fd = *(*int32)(unsafe.Add(a, uint32(b)+384))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fd
		gW = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(l0))) = gW
		Fn575(m, b+440)
		a = m.M
		goto O
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = b0
	if ak == 0 {
		goto t
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b1 {
		goto t
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b2
	if b2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
t:
	n = c
	s = aa
	t = G
	u = A
	v = H
	goto d
a8:
	fy = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(fy)
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = b7
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = b6
	if ap == 0 {
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cy {
		goto u
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cz
	if cz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	if ao == 0 {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cA {
		goto v
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cB
	if cB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
v:
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = b5
	if aq == 0 {
		n = f
		s = C
		t = B
		u = p
		v = q
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cC {
		n = f
		s = C
		t = B
		u = p
		v = q
		goto d
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cD
	if cD != 0 {
		n = f
		s = C
		t = B
		u = p
		v = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	n = f
	s = C
	t = B
	u = p
	v = q
	goto d
aQ:
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[2])))
	if 0 < fx {
		goto a9
	}
	Fn224(m, f)
	a = m.M
w:
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto X
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		J = C
		U = B
		K = p
		V = q
		goto g
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx == 0 {
		cM = C
		cN = B
		cO = p
		cP = q
		goto T
	}
	J = C
	U = B
	K = p
	V = q
	goto g
aS:
	b8 = 0
	goto aT
aU:
	ca = fi
	goto aV
aW:
	cb = b8
	goto aX
V:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+380))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gX
	*(*int32)(unsafe.Add(a, uint32(l0))) = cl
	al = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = b6
	am = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = b7
	if al == 0 {
		goto x
	}
	cm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cm {
		goto x
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cn
	if cn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	if am == 0 {
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < co {
		goto y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cp
	if cp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	an = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = b5
	if an == 0 {
		o = f
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cq {
		o = f
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cr
	if cr != 0 {
		o = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	o = f
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a2 + 2
	fu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fv = 8250
	*(*uint16)(unsafe.Add(a, uint32(fu+a2))) = uint16(fv)
	Fn618(m, b+376, fg+8, b+420, j, l3)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if ck == -1 {
		goto a8
	}
	cl = ck
	goto V
ba:
	ft = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a2 = ft
	goto W
aY:
	ch = *(*int32)(unsafe.Add(a, uint32(j)))
	fo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ci = 8
	cj = ch << 1
	if uint32(aZ) < uint32(cj) {
		goto bb
	}
	a0 = aZ
bc:
	if uint32(a0) < uint32(ci) {
		goto bd
	}
	a1 = a0
be:
	Fn259(m, D+4, ch, fo, a1, cf, cf)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if fp != 1 {
		goto bf
	}
	fq = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn257(m, fq, fr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	a0 = cj
	goto bc
bd:
	a1 = ci
	goto be
bf:
	fs = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = fs
	m.G0 = D + 16
	goto ba
a9:
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cs {
		goto w
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ct
	if ct != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto w
aM:
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto r
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto r
at:
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cT {
		goto f
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cU
	if cU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
bg:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	bi = m.G1
	gw = m.G0
	l = gw - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(l))) = bi + 461777
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bi + 495332
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 559
	dK = m.G2
	ef = 32
	dL = 8
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(dK+28)<<(uint(ef)%64) | base.I64_extend_i32_u(l+dL)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(dK+dL)<<(uint(ef)%64) | base.I64_extend_i32_u(l)
	gx = m.G1
	Fn217(m, gx+3518, l+16, bi+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	dJ = m.G1
	Fn217(m, dJ+211140, 81, dJ+517260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dI = b + 224
	gv = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	Fn578(m, dI, c0, a3, k, gv)
	a = m.M
	Fn623(m, l0, dI)
	a = m.M
	goto J
aq:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if fK != 1 {
		goto Y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c3
	if a5 == c3 {
		goto Y
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	at = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if at == 0 {
		goto z
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c5 {
		goto z
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c6
	if c6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a5
	goto j
Y:
	Fn590(m, b, b+248)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(b)))
	w = fL
	d = fM
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = w
	gb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+87)))
	if gc&16 != 0 {
		goto bj
	}
	gd = m.G6
	dm = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < dm {
		goto bk
	}
	ge = m.G6
	*(*int32)(unsafe.Add(a, uint32(ge))) = dm + 1
bk:
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dn {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dn + 1
bl:
	az = m.Env.Malloc(m, int32(8))
	a = m.M
	if az == 0 {
		goto bg
	}
	gf = m.G6
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = gf
	*(*int32)(unsafe.Add(a, uint32(az))) = d
	gg = m.G1
	do = 0
	dt = do
	du = do
	dv = az
	dw = gg + 526372
	dx = ar
	dy = 1
	dz = as
	ee = 0
bm:
	*(*uint8)(unsafe.Add(a, uint32(b)+404)) = uint8(du)
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dz
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(c1))))
	*(*uint16)(unsafe.Add(a, uint32(b)+405)) = uint16(gm)
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+407)) = uint8(gn)
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dx<<8 | dt
	Fn623(m, l0, b+376)
	a = m.M
	goto e
L:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dd&1 != 0 {
		goto bi
	}
	if dd&65280 == 0 {
		goto Z
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+220))
	W = e + 12
	fR = *(*int32)(unsafe.Add(a, uint32(W)+8))
	a6 = fR + -1
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = a6
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(W)+12)))
	if fS != 0 {
		goto bn
	}
	fT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = fT
A:
	f2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if f2 != N {
		bf = N
		goto bo
	}
	be = 1
	Fn255(m, e, N, be, be, be)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = f3
bo:
	f4 = 255
	*(*uint8)(unsafe.Add(a, uint32(b+424))) = uint8(f4)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bf + 1
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f6 = 125
	*(*uint8)(unsafe.Add(a, uint32(f5+bf))) = uint8(f6)
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	if f7 == 255 {
		goto Z
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 4294967296
	f8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = f8 + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 376
	f9 = Fn753(m, b+440, b+224)
	a = m.M
	if f9 != 0 {
		goto bh
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+380))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if bo&255 != 3 {
		goto bp
	}
	dl = base.I32_wrap_i64(int64(uint64(bo) >> 32))
	ga = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	m.T0[ga].(func(*base.Module, int32))(m, dl)
	a = m.M
bp:
	if dk != -1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = g3
		*(*int32)(unsafe.Add(a, uint32(l0))) = dk
		goto a
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
bn:
	fU = *(*int32)(unsafe.Add(a, uint32(e)))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fU != a7 {
		a9 = a7
		goto bq
	}
	a8 = 1
	Fn255(m, e, a7, a8, a8, a8)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = fV
bq:
	ax = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ax
	de = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fW = 10
	*(*uint8)(unsafe.Add(a, uint32(de+a9))) = uint8(fW)
	if a6 == 0 {
		N = ax
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if L == 0 {
		N = ax
		goto A
	}
	fX = *(*int32)(unsafe.Add(a, uint32(W)))
	fY = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = fY
	df = a6
	ay = ax
	dg = de
br:
	if uint32(L) <= uint32(ba-ay) {
		di = ba
		bb = ay
		bc = dg
		goto bs
	}
	dh = 1
	Fn255(m, e, ay, L, dh, dh)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(e)))
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	di = f0
	bb = f1
	bc = fZ
bs:
	if L == 0 {
		goto bt
	}
	base.MemoryCopy(m, bc+bb, fX, L)
bt:
	bd = bb + L
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bd
	dj = df + -1
	if dj != 0 {
		ba = di
		df = dj
		ay = bd
		dg = bc
		goto br
	}
	N = bd
	goto A
bu:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = bg
	Fn704(m, b+424, l1, b+440, b+420, l3, S, Z, b+216)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if gp == -1 {
		goto bv
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gq
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g5
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[2])))
	if 0 < gs {
		goto bw
	}
	Fn224(m, d)
	a = m.M
	goto e
bj:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dp + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 0
	bg = m.Env.PyUnicode_AsUTF8AndSize(m, d, b+376)
	a = m.M
	if bg != 0 {
		goto bu
	}
	Fn239(m, b+480)
	a = m.M
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+508)))
	gi = *(*int32)(unsafe.Add(a, uint32(b)+504))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+500))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+496))
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+484))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+480))
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dr {
		goto aa
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ds
	if ds != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	dt = dq & 255
	du = gh
	dv = gj
	dw = gi
	dx = int32(uint32(dq) >> 8)
	dy = gk
	dz = gl
	ee = g4
	goto bm
bv:
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[2])))
	if 0 < gu {
		goto by
	}
	Fn224(m, d)
	a = m.M
B:
	dE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dE {
		goto ab
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dF
	if dF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	bh = int32(uint32(bg) >> 8)
	dG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dG {
		ar = bh
		as = aA
		goto j
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dH
	if dH != 0 {
		ar = bh
		as = aA
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ar = bh
	as = aA
	goto j
bw:
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		goto e
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dB
	if dB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
by:
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dC {
		goto B
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dD
	if dD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto B
E:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = bk + 1
	gG = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	O = gG + bk*36
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = bj
	d6 = 14
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = d6
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = d6
	*(*int32)(unsafe.Add(a, uint32(O))) = 2
	goto h
al:
	bm = d5
	goto am
an:
	gF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bm
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = gF
	m.G0 = E + 16
	goto E
aj:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
}
func Fn719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var X, eg, b, eh, F, x, h, k, bp, bq, ei, ej, aH, Y, ek, y int32
	var aI, br, bs, el, bt, bu, aJ, aK, em, en, eo, ep, eq, aL, er, es int32
	var aM, et, eu, z, ev, ew, ex, Q, bv, bw, ey, ez, eA, R, bx, by int32
	var bz, bA, bB, bC, eB, eC, eD, S, eE, eF, bD, eG, eH, Z, bE, eI int32
	var bF, eJ, eK, bG, aN, eL, bH, aO, aa, G, aP, aQ, eM, eN, bI, bJ int32
	var i, c, T, ab, bK, eO, bL, eP, eQ, eR, eS, eT, bM, eU, bN, ac int32
	var eV, eW, bO, A, aR, aS, aT, aU, aV, aW, bP, bQ, ad, ae, af, ag int32
	var ah, ai, eX, eY, H, bR, aj, f, I, bS, bT, bU, p, q, eZ, e0 int32
	var e1, e2, e3, g, e4, e5, e6, aX, bV, e7, e8, bW, e9, bX, fa, bY int32
	var bZ, b0, fb, fc, fd, ak, b1, b2, B, C, b3, fe, ff, b4, b5, b6 int32
	var b7, fg, fh, b8, fi, b9, ca, cb, cc, fj, fk, cd, fl, j, fm, aY int32
	var ce, cf, fn, D, aZ, cg, ch, fo, ci, cj, a0, a1, fp, fq, fr, fs int32
	var ft, a2, fu, fv, ck, cl, al, am, cm, cn, co, cp, an, cq, cr, fw int32
	var fx, cs, ct, cu, cv, cw, cx, fy, ao, ap, cy, cz, cA, cB, aq, cC int32
	var cD, fz, fA, cE, r, fB, fC, cF, n, s, t, u, v, fD, fE, cG int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, J, U, K, V, cQ, fF, cR int32
	var cS, o, fG, fH, cT, cU, cV, cW, cX, cY, a3, cZ, fI, c0, c1, a4 int32
	var ar, as, c2, fJ, fK, a5, c3, c4, at, c5, c6, fL, fM, w, d, fN int32
	var au, c7, c8, av, c9, da, aw, db, dc, fO, fP, fQ, dd, e, W, fR int32
	var a6, fS, fT, fU, a7, a8, fV, a9, ax, de, fW, L, fX, fY, ba, df int32
	var ay, dg, dh, fZ, f0, f1, di, bb, bc, bd, dj, N, f2, be, f3, bf int32
	var f4, f5, f6, f7, f8, f9, dk, dl, ga, gb, gc, gd, dm, ge, dn, az int32
	var gf, gg, do, dp, bg, gh, gi, gj, gk, gl, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, gm, gn, aA, gp, gq, gr, gs, dA, dB, gt, gu, dC int32
	var dD, dE, dF, bh, dG, dH, dI, gv, dJ, bi, gw, l, dK, dL, gx, dM int32
	var dN, dO, dP, dQ, dR, gy, aB, dS, dT, aC, dU, dV, aD, dW, dX, dY int32
	var dZ, d0, d1, bj, aE, d2, d3, bk, gz, aF, gA, E, bl, d4, gB, d5 int32
	var bm, gC, gD, gE, gF, gG, O, d6, d7, P, d8, gH, d9, gI, ea, eb int32
	var ec, gJ, gK int32
	var gL, gM, gN, gO, gP, gQ, bn, aG, gR, gS, gT, gU, gV, gW, gX, ed int64
	var gY, gZ, g0, g1, g2, bo, g3, g4, ee, g5, ef, g6, g7, g8 int64
	X = 0
	eg = m.G0
	b = eg - 560
	m.G0 = b
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn587(m, b+16, eh, F)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if x == X {
		goto ac
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l3)+208))
	if k == 0 {
		goto ad
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= bp {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bp + 1
ae:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn588(m, b+32, x)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l4)+24)) = uint8(bq)
	ei = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = ei + 1
	ej = *(*int32)(unsafe.Add(a, uint32(l4)))
	aH = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ej != aH {
		aL = aH
		goto C
	}
	Y = 1
	ek = m.G0
	y = ek - 16
	m.G0 = y
	aI = Y + aH
	if uint32(Y) <= uint32(aI) {
		goto af
	}
	br = 0
	Fn257(m, br, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn194(m, 1, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 560
	return
h:
	d7 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	P = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d8 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = d8 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	gH = Fn314(m, d7, l2, b+32)
	a = m.M
	d9 = gH & 255
	if d9 != 39 {
		ea = d9
		goto ai
	}
	gI = Fn315(m, d7, l2)
	a = m.M
	ea = gI & 255
ai:
	eb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eb {
		goto D
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ec
	if ec != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
D:
	Fn723(m, b+224, ea, l2, l4, l3)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if gJ == -1 {
		goto aj
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gK
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g8
	goto b
l:
	aE = m.Env.Malloc(m, int32(14))
	a = m.M
	if aE == 0 {
		goto ag
	}
	d2 = m.G1
	g6 = *(*int64)(unsafe.Add(a, uint32(d2)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(aE)+6)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(d2)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(aE))) = g7
	d3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741824 <= d3 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = d3 + 1
ak:
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	gz = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if bk != gz {
		goto E
	}
	aF = l3 + 144
	gA = m.G0
	E = gA - 16
	m.G0 = E
	bl = 4
	d4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	gB = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	d5 = d4 << 1
	if uint32(bl) < uint32(d5) {
		goto al
	}
	bm = bl
am:
	Fn259(m, E+bl, d4, gB, bm, 4, 36)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if gC != 1 {
		goto an
	}
	gD = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn257(m, gD, gE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
a:
	dY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dY {
		goto G
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dZ
	if dZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	d0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d0 {
		goto b
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d1
	if d1 != 0 {
		goto b
	}
	goto F
e:
	dO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dO {
		goto H
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dP
	if dP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	dQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dQ {
		goto I
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dR
	if dR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if gy == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if aB == 0 {
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dS {
		goto i
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dT
	if dT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
i:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aC == 0 {
		goto m
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dU {
		goto m
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dV
	if dV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if aD == 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dW {
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dX
	if dX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto a
J:
	if h == 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dM {
		goto a
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dN
	if dN != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
K:
	Fn589(m, b+224)
	a = m.M
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if fI == 0 {
		goto ao
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if uint32(a3) < uint32(c0) {
		goto ap
	}
ao:
	c1 = b + 509
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 1
	ar = a4
	as = cZ
j:
	Fn590(m, b+8, b+232)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c2 == 0 {
		goto aq
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = fJ
	d = c2
ar:
	if d != 0 {
		goto as
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if fN == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if au == 0 {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c7 {
		goto k
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c8
	if c8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if av == 0 {
		goto n
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c9 {
		goto n
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = da
	if da != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if aw == 0 {
		goto o
	}
	db = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < db {
		goto o
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dc
	if dc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	fO = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if fO == -1 {
		goto L
	}
	Fn744(m, b+224, l1+80, b+28, b+216, l1, l3, S)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if fP == -1 {
		goto L
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fQ
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g2
	goto a
f:
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cV {
		goto M
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cW
	if cW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto N
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	if cY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	Fn589(m, b+224)
	a = m.M
	goto J
c:
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[2])))
	if 0 < fH {
		goto at
	}
	Fn224(m, o)
	a = m.M
	goto f
O:
	o = c
	goto c
au:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g1
	Fn623(m, l0, b+376)
	a = m.M
	if h == 0 {
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cR {
		goto p
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cS
	if cS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	Fn589(m, b+32)
	a = m.M
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(Q))) = bv + 1
	bj = Q
	goto l
P:
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if eE == 0 {
		goto Q
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if eF&1 != 0 {
		goto Q
	}
	Z = l1 + 72
R:
	base.MemoryCopy(m, b+224, b+32, int32(144))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+360))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if bE == eI {
		a3 = 0
		cZ = X
		goto K
	}
	bF = b + 549
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	bH = 0
	aO = bE
	aa = bH
	G = bH
	aP = X
	aQ = X
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = aO + 1
	eM = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if 16 < uint32(eN) {
		goto ax
	}
	bI = b + 228
ay:
	bJ = bI + aO<<3
	i = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	c = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = i
	if uint32(aN) <= uint32(G) {
		goto S
	}
	T = bG + G*36
	ab = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if ab != c {
		goto S
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741824 <= bK {
		bL = ab
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bK + 1
	eO = *(*int32)(unsafe.Add(a, uint32(T)+20))
	bL = eO
az:
	eP = *(*int32)(unsafe.Add(a, uint32(T)+28))
	eQ = *(*int32)(unsafe.Add(a, uint32(T)+24))
	f = bL
	I = T
	bS = G
	bT = eP
	bU = eQ
	p = aP
	q = aQ
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = f
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+33)))
	e0 = *(*int32)(unsafe.Add(a, uint32(S)))
	Fn571(m, b+376, eK, eJ, b+372, i, I, l3, e0)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if e1 == 0 {
		goto aB
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+384))
	gS = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gR
	Fn623(m, l0, b+440)
	a = m.M
	o = f
	goto c
aC:
	eB = m.G1
	Fn450(m, b+224, eB+604404, b+376)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if eC != 0 {
		goto au
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+228))
	S = eD
	goto P
aD:
	R = m.G1
	gM = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(z)+31)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(z))) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 167503724544
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = -4294967257
	bx = b + 184
	by = b + 224
	Fn545(m, bx, by)
	a = m.M
	Fn418(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 1
	Fn623(m, l0, bx)
	a = m.M
	if h == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bB {
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bC
	if bC == 0 {
		goto F
	}
	goto b
ac:
	ev = m.G15
	if F == ev {
		goto h
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if ew != 0 {
		goto aE
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if ex == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	if Q != 0 {
		goto aF
	}
	bj = 0
	goto l
ad:
	z = m.Env.Malloc(m, int32(39))
	a = m.M
	if z != 0 {
		goto aD
	}
	Fn194(m, 1, 39)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = aL + 1
	er = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	es = 123
	*(*uint8)(unsafe.Add(a, uint32(er+aL))) = uint8(es)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_extend_i32_u(l4)<<32 | 256
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = 7
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = aM + 55071
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = aM + 55058
	et = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b + 440
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = b + 424
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = b + 559
	if et != 2 {
		goto aC
	}
	eu = m.G1
	S = eu + 604408
	goto P
aG:
	eq = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aL = eq
	goto C
af:
	bs = *(*int32)(unsafe.Add(a, uint32(l4)))
	el = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bt = 8
	bu = bs << 1
	if uint32(aI) < uint32(bu) {
		goto aH
	}
	aJ = aI
aI:
	if uint32(aJ) < uint32(bt) {
		goto aJ
	}
	aK = aJ
aK:
	Fn259(m, y+4, bs, el, aK, Y, Y)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if em != 1 {
		goto aL
	}
	en = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn257(m, en, eo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	aJ = bu
	goto aI
aJ:
	aK = bt
	goto aK
aL:
	ep = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aK
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ep
	m.G0 = y + 16
	goto aG
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 40
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = bw + 54681
	ey = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(ey+8)<<32 | base.I64_extend_i32_u(b+376)
	Fn214(m, b+224, bw+3861, b+32)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ez == -1 {
		goto h
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eA
	gL = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gL
	goto b
aF:
	bv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bv < 1073741824 {
		goto av
	}
	bj = Q
	goto l
Q:
	bD = m.G1
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[9]))))
	if eG == 3 {
		Z = bD + 604512
		goto R
	}
	eH = m.G1
	Fn402(m)
	a = m.M
	Z = eH + 604512
	goto R
ax:
	bI = eM
	goto ay
g:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+360))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if cQ != fF {
		aO = cQ
		aa = J
		G = U
		aP = K
		aQ = V
		goto aw
	}
	a3 = J
	cZ = K
	goto K
T:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	J = cM
	U = cN
	K = cO
	V = cP
	goto g
d:
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[2])))
	if 0 < fE {
		goto aM
	}
	Fn224(m, n)
	a = m.M
r:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto U
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cK {
		J = s
		U = t
		K = u
		V = v
		goto g
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		J = s
		U = t
		K = u
		V = v
		goto g
	}
	cM = s
	cN = t
	cO = u
	cP = v
	goto T
aN:
	cF = m.G1
	Fn217(m, cF+211140, 81, cF+494224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	fz = m.G1
	fA = m.G0
	cE = 32
	r = fA - cE
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aj
	fB = m.G2
	ed = base.I64_extend_i32_u(fB+cE) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ed | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = ed | base.I64_extend_i32_u(r+12)
	fC = m.G1
	Fn217(m, fC+1375, r+16, fz+494352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	B = bS + 1
	C = aa + eZ
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if b3 == 0 {
		goto aQ
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+388))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+384))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= b4 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b4 + 1
aR:
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = f
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = ff
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = fe
	fg = *(*int32)(unsafe.Add(a, uint32(b3)))
	fh = *(*int32)(unsafe.Add(a, uint32(I)))
	if fh != 0 {
		goto aS
	}
	b8 = 20
aT:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(I)+32)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+199)))
	if b9 == 2 {
		goto aU
	}
	ca = b9
aV:
	if ca&1 != 0 {
		goto aW
	}
	cb = 20
aX:
	cc = I + cb
	fj = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	Fn733(m, b+376, b+216, fj, fk)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if cd != -1 {
		cl = cd
		goto V
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+216)))
	if fl == 1 {
		goto aN
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+220))
	fm = *(*int32)(unsafe.Add(a, uint32(j)))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 < uint32(fm-aY) {
		a2 = aY
		goto W
	}
	ce = 2
	cf = 1
	fn = m.G0
	D = fn - 16
	m.G0 = D
	aZ = ce + aY
	if uint32(ce) <= uint32(aZ) {
		goto aY
	}
	cg = 0
	Fn257(m, cg, cg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = c
	if eL&255 == 2 {
		goto a0
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if e2 != 1 {
		n = c
		s = aa
		t = G
		u = A
		v = H
		goto d
	}
	e3 = m.G0
	g = e3 - 64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b + 424
	e4 = m.G2
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(e4+45)<<32 | base.I64_extend_i32_u(g+12)
	e5 = m.G1
	Fn214(m, g+52, e5+29878, g+16)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(e6)))
	bV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bV {
		bW = aX
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bV + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	bW = e8
a1:
	e9 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	Fn772(m, g+32, e9)
	a = m.M
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bX
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = bX
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = bW
	gV = *(*int64)(unsafe.Add(a, uint32(g)+52))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = gV
	fa = *(*int32)(unsafe.Add(a, uint32(g)+60))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = fa
	bY = g + 16
	Fn545(m, b+376, bY)
	a = m.M
	Fn418(m, bY)
	a = m.M
	m.G0 = g + 64
	Fn623(m, l0, b+376)
	a = m.M
	goto O
S:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+87)))
	if eS&16 != 0 {
		goto a2
	}
	eT = m.G6
	bM = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < bM {
		goto a3
	}
	eU = m.G6
	*(*int32)(unsafe.Add(a, uint32(eU))) = bM + 1
a3:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN + 1
a4:
	ac = m.Env.Malloc(m, int32(8))
	a = m.M
	if ac == 0 {
		goto aP
	}
	eV = m.G6
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = eV
	*(*int32)(unsafe.Add(a, uint32(ac))) = c
	eW = m.G1
	ad = 0
	ae = ac
	af = 1
	ag = eW + 526372
	ah = aP & -256
	aG = 0
	ai = aQ
s:
	*(*uint8)(unsafe.Add(a, uint32(b)+404)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ah
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	*(*uint16)(unsafe.Add(a, uint32(b)+405)) = uint16(eX)
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+407)) = uint8(eY)
	Fn623(m, l0, b+376)
	a = m.M
	goto f
a5:
	H = *(*int32)(unsafe.Add(a, uint32(b)+376))
	bR = Fn570(m, l1+8, A, H)
	a = m.M
	if bR == 0 {
		goto aZ
	}
	aj = *(*int32)(unsafe.Add(a, uint32(bR)))
	if uint32(aN) <= uint32(aj) {
		goto aO
	}
	f = c
	I = bG + aj*36
	bS = aj
	bT = H
	bU = A
	p = A
	q = H
	goto aA
a2:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bO + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 0
	A = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+376)
	a = m.M
	if A != 0 {
		goto a5
	}
	Fn239(m, b+520)
	a = m.M
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+548)))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+544))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+540))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+536))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+528))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+524))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+520))
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		ad = aR
		ae = aT
		af = aU
		ag = aS
		ah = aW
		aG = bn
		ai = aV
		goto s
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		ad = aR
		ae = aT
		af = aU
		ag = aS
		ah = aW
		aG = bn
		ai = aV
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = aR
	ae = aT
	af = aU
	ag = aS
	ah = aW
	aG = bn
	ai = aV
	goto s
a0:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bZ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
a7:
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b0
	fb = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = fb + 53
	Fn732(m, b+376, l1, b+424, b+420, l3, S, Z, b+216)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if fc != -1 {
		fd = *(*int32)(unsafe.Add(a, uint32(b)+384))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fd
		gW = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(l0))) = gW
		Fn575(m, b+440)
		a = m.M
		goto O
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = b0
	if ak == 0 {
		goto t
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b1 {
		goto t
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b2
	if b2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
t:
	n = c
	s = aa
	t = G
	u = A
	v = H
	goto d
a8:
	fy = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(fy)
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = b7
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = b6
	if ap == 0 {
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cy {
		goto u
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cz
	if cz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	if ao == 0 {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cA {
		goto v
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cB
	if cB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
v:
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = b5
	if aq == 0 {
		n = f
		s = C
		t = B
		u = p
		v = q
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cC {
		n = f
		s = C
		t = B
		u = p
		v = q
		goto d
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cD
	if cD != 0 {
		n = f
		s = C
		t = B
		u = p
		v = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	n = f
	s = C
	t = B
	u = p
	v = q
	goto d
aQ:
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[2])))
	if 0 < fx {
		goto a9
	}
	Fn224(m, f)
	a = m.M
w:
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto X
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		J = C
		U = B
		K = p
		V = q
		goto g
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx == 0 {
		cM = C
		cN = B
		cO = p
		cP = q
		goto T
	}
	J = C
	U = B
	K = p
	V = q
	goto g
aS:
	b8 = 0
	goto aT
aU:
	ca = fi
	goto aV
aW:
	cb = b8
	goto aX
V:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+380))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gX
	*(*int32)(unsafe.Add(a, uint32(l0))) = cl
	al = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = b6
	am = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = b7
	if al == 0 {
		goto x
	}
	cm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cm {
		goto x
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cn
	if cn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	if am == 0 {
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < co {
		goto y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cp
	if cp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	an = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = b5
	if an == 0 {
		o = f
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cq {
		o = f
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cr
	if cr != 0 {
		o = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	o = f
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a2 + 2
	fu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fv = 8250
	*(*uint16)(unsafe.Add(a, uint32(fu+a2))) = uint16(fv)
	Fn619(m, b+376, fg+8, b+420, j, l3)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if ck == -1 {
		goto a8
	}
	cl = ck
	goto V
ba:
	ft = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a2 = ft
	goto W
aY:
	ch = *(*int32)(unsafe.Add(a, uint32(j)))
	fo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ci = 8
	cj = ch << 1
	if uint32(aZ) < uint32(cj) {
		goto bb
	}
	a0 = aZ
bc:
	if uint32(a0) < uint32(ci) {
		goto bd
	}
	a1 = a0
be:
	Fn259(m, D+4, ch, fo, a1, cf, cf)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if fp != 1 {
		goto bf
	}
	fq = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn257(m, fq, fr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	a0 = cj
	goto bc
bd:
	a1 = ci
	goto be
bf:
	fs = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = fs
	m.G0 = D + 16
	goto ba
a9:
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cs {
		goto w
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ct
	if ct != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto w
aM:
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto r
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto r
at:
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cT {
		goto f
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cU
	if cU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
bg:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	bi = m.G1
	gw = m.G0
	l = gw - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(l))) = bi + 461777
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bi + 495332
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 559
	dK = m.G2
	ef = 32
	dL = 8
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(dK+28)<<(uint(ef)%64) | base.I64_extend_i32_u(l+dL)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(dK+dL)<<(uint(ef)%64) | base.I64_extend_i32_u(l)
	gx = m.G1
	Fn217(m, gx+3518, l+16, bi+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	dJ = m.G1
	Fn217(m, dJ+211140, 81, dJ+517260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dI = b + 224
	gv = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	Fn578(m, dI, c0, a3, k, gv)
	a = m.M
	Fn623(m, l0, dI)
	a = m.M
	goto J
aq:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if fK != 1 {
		goto Y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c3
	if a5 == c3 {
		goto Y
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	at = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if at == 0 {
		goto z
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c5 {
		goto z
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c6
	if c6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a5
	goto j
Y:
	Fn590(m, b, b+248)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(b)))
	w = fL
	d = fM
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = w
	gb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+87)))
	if gc&16 != 0 {
		goto bj
	}
	gd = m.G6
	dm = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < dm {
		goto bk
	}
	ge = m.G6
	*(*int32)(unsafe.Add(a, uint32(ge))) = dm + 1
bk:
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dn {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dn + 1
bl:
	az = m.Env.Malloc(m, int32(8))
	a = m.M
	if az == 0 {
		goto bg
	}
	gf = m.G6
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = gf
	*(*int32)(unsafe.Add(a, uint32(az))) = d
	gg = m.G1
	do = 0
	dt = do
	du = do
	dv = az
	dw = gg + 526372
	dx = ar
	dy = 1
	dz = as
	ee = 0
bm:
	*(*uint8)(unsafe.Add(a, uint32(b)+404)) = uint8(du)
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dz
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(c1))))
	*(*uint16)(unsafe.Add(a, uint32(b)+405)) = uint16(gm)
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+407)) = uint8(gn)
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dx<<8 | dt
	Fn623(m, l0, b+376)
	a = m.M
	goto e
L:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dd&1 != 0 {
		goto bi
	}
	if dd&65280 == 0 {
		goto Z
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+220))
	W = e + 12
	fR = *(*int32)(unsafe.Add(a, uint32(W)+8))
	a6 = fR + -1
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = a6
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(W)+12)))
	if fS != 0 {
		goto bn
	}
	fT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = fT
A:
	f2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if f2 != N {
		bf = N
		goto bo
	}
	be = 1
	Fn255(m, e, N, be, be, be)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = f3
bo:
	f4 = 255
	*(*uint8)(unsafe.Add(a, uint32(b+424))) = uint8(f4)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bf + 1
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f6 = 125
	*(*uint8)(unsafe.Add(a, uint32(f5+bf))) = uint8(f6)
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	if f7 == 255 {
		goto Z
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 4294967296
	f8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = f8 + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 376
	f9 = Fn753(m, b+440, b+224)
	a = m.M
	if f9 != 0 {
		goto bh
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+380))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if bo&255 != 3 {
		goto bp
	}
	dl = base.I32_wrap_i64(int64(uint64(bo) >> 32))
	ga = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	m.T0[ga].(func(*base.Module, int32))(m, dl)
	a = m.M
bp:
	if dk != -1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = g3
		*(*int32)(unsafe.Add(a, uint32(l0))) = dk
		goto a
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
bn:
	fU = *(*int32)(unsafe.Add(a, uint32(e)))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fU != a7 {
		a9 = a7
		goto bq
	}
	a8 = 1
	Fn255(m, e, a7, a8, a8, a8)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = fV
bq:
	ax = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ax
	de = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fW = 10
	*(*uint8)(unsafe.Add(a, uint32(de+a9))) = uint8(fW)
	if a6 == 0 {
		N = ax
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if L == 0 {
		N = ax
		goto A
	}
	fX = *(*int32)(unsafe.Add(a, uint32(W)))
	fY = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = fY
	df = a6
	ay = ax
	dg = de
br:
	if uint32(L) <= uint32(ba-ay) {
		di = ba
		bb = ay
		bc = dg
		goto bs
	}
	dh = 1
	Fn255(m, e, ay, L, dh, dh)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(e)))
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	di = f0
	bb = f1
	bc = fZ
bs:
	if L == 0 {
		goto bt
	}
	base.MemoryCopy(m, bc+bb, fX, L)
bt:
	bd = bb + L
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bd
	dj = df + -1
	if dj != 0 {
		ba = di
		df = dj
		ay = bd
		dg = bc
		goto br
	}
	N = bd
	goto A
bu:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = bg
	Fn732(m, b+424, l1, b+440, b+420, l3, S, Z, b+216)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if gp == -1 {
		goto bv
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gq
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g5
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[2])))
	if 0 < gs {
		goto bw
	}
	Fn224(m, d)
	a = m.M
	goto e
bj:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dp + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 0
	bg = m.Env.PyUnicode_AsUTF8AndSize(m, d, b+376)
	a = m.M
	if bg != 0 {
		goto bu
	}
	Fn239(m, b+480)
	a = m.M
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+508)))
	gi = *(*int32)(unsafe.Add(a, uint32(b)+504))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+500))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+496))
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+484))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+480))
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dr {
		goto aa
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ds
	if ds != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	dt = dq & 255
	du = gh
	dv = gj
	dw = gi
	dx = int32(uint32(dq) >> 8)
	dy = gk
	dz = gl
	ee = g4
	goto bm
bv:
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[2])))
	if 0 < gu {
		goto by
	}
	Fn224(m, d)
	a = m.M
B:
	dE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dE {
		goto ab
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dF
	if dF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	bh = int32(uint32(bg) >> 8)
	dG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dG {
		ar = bh
		as = aA
		goto j
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dH
	if dH != 0 {
		ar = bh
		as = aA
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ar = bh
	as = aA
	goto j
bw:
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		goto e
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dB
	if dB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
by:
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dC {
		goto B
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dD
	if dD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto B
E:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = bk + 1
	gG = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	O = gG + bk*36
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = bj
	d6 = 14
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = d6
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = d6
	*(*int32)(unsafe.Add(a, uint32(O))) = 2
	goto h
al:
	bm = d5
	goto am
an:
	gF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bm
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = gF
	m.G0 = E + 16
	goto E
aj:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
}
func Fn1279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cb, b, cc, aq, aQ, cd, ce, cf, cg, ch, c, aR, p, x, ci, cj int32
	var ck, ar, cl, cm, cn, co, cp, aS, as, aT, aU, Q, cq, R, S, cr int32
	var cs, ct, cu, cv, T, aV, cw, aW, d, cx, at, cy, i, aX, aY, cz int32
	var t, U, cA, y, au, aZ, cB, K, cC, cD, a0, a1, av, a2, n, j int32
	var a3, q, V, cE, cF, cG, cH, cI, W, a4, cJ, a5, e, cK, a6, cL int32
	var cM, cN, cO, cP, cQ, cR, a7, X, Y, Z, z, a8, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, a9, ba, c1, bb, aw, c2, c3, c4, bc, c5, bd int32
	var c6, f, be, c7, c8, bf, A, ax, bg, c9, da, db, bh, bi, bj, dc int32
	var bk, dd, de, bl, B, ay, bm, df, dg, dh, bn, az, bo, di, C, aa int32
	var dj, bp, dk, bq, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, ab, dz, u, aA, br, dA, bs, aB, dB, dC, dD, dE, dF, L int32
	var g, dG, dH, dI, dJ, dK, ac, bt, bu, ad, bv, bw, dL, r, dM, bx int32
	var dN, v, aC, by, dO, dP, dQ, aD, ae, dR, w, dS, bz, dT, dU, dV int32
	var dW, dX, dY, dZ, bA, d0, d1, d2, d3, d4, d5, d6, d7, d8, bB, bC int32
	var d9, ea, eb, ec, ed, af, ag, ah, ee, bD, bE, ef, ai, eg, eh, ei int32
	var aj, ej, ek, aE, el, bF, aF, bG, bH, em, s, en, bI, eo, ep, aG int32
	var aH, bJ, bK, eq, bL, er, es, et, aI, aJ, aK, aL, aM, eu, ev, bM int32
	var bN, D, E, F, G, H, bO, bP, ak, al, am, an, ao, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, ew, ex, ey, ez, eA, eB, eC, eD, N, O, P int32
	var eE, eF, bY, bZ, b0, b1, b2, o, k, l, h, eG, eH, b3, eI, I int32
	var eJ, b4, eK, aN, aO, b5, eL int32
	var b6, eM, eN, eO, eP, eQ, eR, eS, eT, eU, b7, eV, eW, eX, eY, eZ int64
	var e0, e1, e2, e3, e4, e5, b8, b9, e6, e7, e8, e9, fa, fb, fc, fd int64
	var fe, ff, fg, fh, fi, aP, J, ap, ca int64
	cb = m.G0
	b = cb - 512
	m.G0 = b
	cc = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[2])))
	if aq <= -1 {
		goto v
	}
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[2]))) = aq + 1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[10]))))
	if cd == 0 {
		goto w
	}
	Fn186(m)
	a = m.M
w:
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b6
	ce = m.G1
	Fn232(m, b+304, ce+496940, l1, l2, b+8, 4)
	a = m.M
	eM = *(*int64)(unsafe.Add(a, uint32(b)+304))
	if eM != 1 {
		goto x
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+336))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+332))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+328))
	o = ch
	k = cg
	l = b
	h = cf
b:
	if o != 1 {
		goto y
	}
	if k != 0 {
		goto z
	}
	m.Env.PyErr_SetRaisedException(m, h)
	a = m.M
	aN = l
	aO = 0
h:
	b5 = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[2]))) = eL + -1
	m.G0 = aN + 512
	return aO
i:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = b0
	k = b1
	l = b
	h = b2
	goto b
j:
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[2])))
	if 0 < eF {
		goto A
	}
	Fn224(m, c)
	a = m.M
	o = N
	k = O
	l = b
	h = P
	goto b
k:
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(bT)
	ew = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+305)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(b)+187))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ex
	*(*uint8)(unsafe.Add(a, uint32(b)+332)) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ca
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	*(*uint16)(unsafe.Add(a, uint32(b)+333)) = uint16(ey)
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(ez)
	eA = m.G1
	Fn265(m, b+72, eA+53114, 11, b+304)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	N = eD
	O = eC
	P = eB
	goto j
l:
	bS = 0
	bT = bS
	bU = bQ
	bV = bR
	bW = 1
	bX = bS
	ca = 0
	goto k
c:
	Fn978(m, b+204)
	a = m.M
	bT = ak
	bU = al
	bV = am
	bW = an
	bX = ao
	ca = ap
	goto k
d:
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		ak = D
		al = E
		am = F
		an = G
		ao = H
		ap = J
		goto c
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		ak = D
		al = E
		am = F
		an = G
		ao = H
		ap = J
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ak = D
	al = E
	am = F
	an = G
	ao = H
	ap = J
	goto c
m:
	Fn1284(m, b+256, bJ, bK)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(Y)+3))
	*(*int32)(unsafe.Add(a, uint32(b)+379)) = eq
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = bL
	er = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	*(*uint16)(unsafe.Add(a, uint32(b)+372)) = uint16(er)
	es = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+374)) = uint8(es)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bL
	et = *(*int32)(unsafe.Add(a, uint32(b)+379))
	*(*int32)(unsafe.Add(a, uint32(b)+187)) = et
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+256)))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+272))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+276))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+280))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+284)))
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+372)))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(eu)
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(b)+374)))
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(ev)
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		D = aI
		E = aK
		F = aL
		G = aJ
		H = aM
		J = aP
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		D = aI
		E = aK
		F = aL
		G = aJ
		H = aM
		J = aP
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = aI
	E = aK
	F = aL
	G = aJ
	H = aM
	J = aP
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = -2
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aG
	bJ = aG
	bK = aH
	goto m
B:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ep = m.G1
	Fn225(m, b+472, ep+40859, 11)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	eo = m.G1
	Fn225(m, b+472, eo+40859, 11)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn193(m, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn194(m, 8, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bI = m.G1
	Fn217(m, bI+201954, 35, bI+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn193(m, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bH = m.G1
	em = m.G0
	s = em - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bH + 202213
	en = 1
	*(*uint16)(unsafe.Add(a, uint32(s)+28)) = uint16(en)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = bH + 523636
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = s + 12
	Fn2771(m, s+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ek = m.G0
	aE = ek - 16
	m.G0 = aE
	if aq != -1 {
		goto K
	}
	el = m.G2
	bF = 8
	aF = m.G1
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = base.I64_extend_i32_u(el+bF)<<32 | base.I64_extend_i32_u(aF+525684)
	Fn217(m, aF+3861, aE+bF, aF+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == 0 {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
L:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == 0 {
		goto M
	}
	x = b + 461
	ci = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+87)))
	if cj&16 != 0 {
		goto N
	}
	ck = m.Env.PySequence_Check(m, p)
	a = m.M
	if ck != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 15
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ar + 202308
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ar + 202323
	cl = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b + 464
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b + 204
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b + 511
	if cl != 2 {
		goto P
	}
	cm = m.G1
	aS = cm + 604720
Q:
	as = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aT {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aT + 1
R:
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aU + 1
S:
	Q = m.Env.Malloc(m, int32(8))
	a = m.M
	if Q == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(Q))) = p
	cq = m.G1
	bQ = Q
	bR = cq + 526372
	goto l
T:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+308))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(aj)+52)) = ej
	fh = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(aj)+44)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(aj)+36)) = fi
	aN = b
	aO = aj
	goto h
o:
	eg = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	eh = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	ei = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	Fn978(m, b+24)
	a = m.M
	N = ei
	O = eh
	P = eg
	goto j
U:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fg
	ef = m.G1
	Fn265(m, b+112, ef+53125, 10, b+256)
	a = m.M
	ai = b + 104
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	by = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if by == 0 {
		goto V
	}
	Fn310(m, b+304, by)
	a = m.M
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	if dO != 0 {
		goto W
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+305)))
	aD = dP
X:
	*(*uint8)(unsafe.Add(a, uint32(b)+145)) = uint8(aD)
	ae = b + 304
	dR = m.G0
	w = dR - 16
	m.G0 = w
	switch aC + -4 {
	case 0:
		goto Y
	default:
	case 2:
		goto Z
	}
q:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	dZ = m.G2
	bA = 8
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_u(dZ+bA)<<32 | base.I64_extend_i32_u(w)
	d0 = m.G1
	Fn807(m, b+312, d0+3084, w+bA)
	a = m.M
	d1 = 1
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(d1)
e:
	m.G0 = w + 16
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	if d3 != 1 {
		goto aa
	}
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	d8 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[2])))
	if 0 < d8 {
		goto ab
	}
	Fn224(m, c)
	a = m.M
f:
	Fn978(m, b+24)
	a = m.M
	o = d7
	k = d6
	l = b
	h = d5
	goto b
ac:
	bx = 6
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	dN = m.G1
	v = dN + 43019
	aC = bx
	goto p
M:
	bw = m.G1
	dL = m.G0
	r = dL - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bw + 202213
	dM = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+28)) = uint16(dM)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = bw + 523636
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 12
	Fn2771(m, r+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ad = m.Env.Malloc(m, int32(8))
	a = m.M
	if ad == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 28
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bv + 203225
	bQ = ad
	bR = bv + 493472
	goto l
a:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = n
	q = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if q != 0 {
		goto ad
	}
	V = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if V == 0 {
		goto ae
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[12])))
	if cG == 2 {
		goto af
	}
	Fn187(m, b+511)
	a = m.M
af:
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[13])))
	if cF == cI {
		goto E
	}
	W = b + 432
	a4 = 0
	cJ = m.G0
	a5 = 48
	e = cJ - a5
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(a4)
	cK = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(cK)
	Fn3039(m, e+36, e+47)
	a = m.M
	eV = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(W))) = eY
	m.G0 = e + a5
ag:
	a6 = b + 433
	cL = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(a6)+3))
	*(*int32)(unsafe.Add(a, uint32(b)+187)) = cM
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+460)))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+456))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+452))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+448))
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+432)))
	ak = cR
	al = cP
	am = cO
	an = cQ
	ao = cN
	ap = eZ
	goto c
ah:
	if 38347923 <= uint32(R) {
		goto G
	}
	av = R * 56
	if av != 0 {
		goto ai
	}
	n = 0
	j = 8
	goto a
r:
	t = 8
	U = 0
	cA = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if cA == U {
		n = U
		j = t
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+416))
	au = *(*int32)(unsafe.Add(a, uint32(b)+412))
	if au == 0 {
		goto aj
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if aZ == 0 {
		goto ak
	}
	m.T0[aZ].(func(*base.Module, int32))(m, au)
	a = m.M
ak:
	cB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if cB == 0 {
		n = U
		j = t
		goto a
	}
	m.Env.Free(m, au)
	a = m.M
	n = U
	j = t
	goto a
al:
	Fn189(m, b+392)
	a = m.M
	goto r
am:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eU
	at = m.G1
	cy = m.G0
	i = cy - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(i))) = at + 475794
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = at + 492608
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 256
	aX = m.G2
	b7 = 32
	aY = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(aX+28)<<(uint(b7)%64) | base.I64_extend_i32_u(i+aY)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(aX+aY)<<(uint(b7)%64) | base.I64_extend_i32_u(i)
	cz = m.G1
	Fn217(m, cz+3518, i+16, at+523668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	R = m.Env.PyObject_Size(m, p)
	a = m.M
	if -1 < R {
		goto ah
	}
	S = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if S == 0 {
		goto al
	}
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[12])))
	if ct == 2 {
		goto an
	}
	Fn187(m, b+511)
	a = m.M
an:
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[13])))
	if cs == cv {
		goto I
	}
	T = b + 392
	aV = 0
	cw = m.G0
	aW = 48
	d = cw - aW
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aV)
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(cx)
	Fn3039(m, d+36, d+47)
	a = m.M
	eN = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(T))) = eQ
	m.G0 = d + aW
	goto r
P:
	cn = m.G1
	Fn446(m, b+304, cn+604716, b+256)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if co != 0 {
		goto am
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+308))
	aS = cp
	goto Q
aj:
	K = 0
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[2])))
	if !(K < cD) {
		Fn224(m, y)
		a = m.M
		n = K
		j = t
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		n = K
		j = t
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		n = K
		j = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = K
	j = t
	goto a
ai:
	a2 = m.Env.Malloc(m, av)
	a = m.M
	if a2 == 0 {
		goto F
	}
	n = R
	j = a2
	goto a
ad:
	a7 = b + 288
	X = b + 285
	Y = b + 256 | 1
	Z = j
	z = a3
g:
	Fn297(m, b+216, q)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if a8 == 2 {
		goto ao
	}
	if a8&1 == 0 {
		goto ap
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+253)))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(cS)
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+255)))
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(cT)
	cU = *(*int32)(unsafe.Add(a, uint32(b)+225))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+187)) = cV
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+240))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+244))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	D = cW
	E = cY
	F = cZ
	G = cX
	H = c0
	J = e0
	goto d
ae:
	Fn189(m, b+432)
	a = m.M
	goto ag
ap:
	f = *(*int32)(unsafe.Add(a, uint32(b)+220))
	be = m.G1
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[14]))))
	if c7 != 3 {
		goto aq
	}
	bh = be + 512832
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bi == bj {
		goto s
	}
	dc = m.Env.PyType_IsSubtype(m, bi, bj)
	a = m.M
	if dc != 0 {
		goto s
	}
	bk = m.G1
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[14]))))
	if dd != 3 {
		goto as
	}
	bn = bk + 512832
at:
	az = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bo {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bo + 1
au:
	aG = f
	aH = az
	goto n
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a9 {
		goto t
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ba
	if ba != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+187)) = c1
	bb = *(*int32)(unsafe.Add(a, uint32(b)+209))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bb
	aw = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aw
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(c2)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+187))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+73)) = bb
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e1
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c4
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bc == 0 {
		goto ac
	}
	Fn311(m, b+304, bc)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if c5 != 0 {
		goto U
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	v = c6
	aC = bd
	goto p
aq:
	c8 = m.G0
	bf = 16
	A = c8 - bf
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	ax = m.G1
	bg = ax + 67804
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bg
	c9 = m.G2
	Fn196(m, b+464, ax+512792, c9+152, ax+40859, 11, A+4)
	a = m.M
	m.G0 = A + bf
	da = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if da != 0 {
		goto D
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+468))
	bh = db
	goto ar
s:
	di = *(*int32)(unsafe.Add(a, uint32(f)+64))
	C = di
av:
	if C != -1 {
		goto aw
	}
	aG = 0
	aH = C
	goto n
as:
	de = m.G0
	bl = 16
	B = de - bl
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 0
	ay = m.G1
	bm = ay + 67804
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bm
	df = m.G2
	Fn196(m, b+464, ay+512792, df+152, ay+40859, 11, B+4)
	a = m.M
	m.G0 = B + bl
	dg = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if dg != 0 {
		goto C
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+468))
	bn = dh
	goto at
ax:
	Fn1281(m, b+304, f+8)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = dk + -1
	bq = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if bq != -2 {
		goto ay
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+308))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+304))
	bJ = dm
	bK = dl
	goto m
aw:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+64))
	dj = base.B2i32(aa == C)
	if aa == C {
		goto az
	}
	bp = aa
aA:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = bp
	if dj == 0 {
		C = aa
		goto av
	}
	goto ax
az:
	bp = C + 1
	goto aA
ay:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dn
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e5
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b9
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	do = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(Y)+3))
	*(*int32)(unsafe.Add(a, uint32(b)+379)) = dp
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+284)))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+280))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+276))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+272))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+374)) = uint8(du)
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	*(*uint16)(unsafe.Add(a, uint32(b)+372)) = uint16(dv)
	dw = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dw
	e7 = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e7
	dx = base.I32_wrap_i64(b9)
	dy = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if z != dy {
		L = Z
		goto u
	}
	ab = b + 204
	dz = m.G0
	u = dz - 16
	m.G0 = u
	aA = 4
	br = *(*int32)(unsafe.Add(a, uint32(ab)))
	dA = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bs = br << 1
	if uint32(aA) < uint32(bs) {
		goto aB
	}
	aB = aA
aC:
	Fn259(m, u+aA, br, dA, aB, 8, 56)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if dB != 1 {
		goto aD
	}
	dC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn257(m, dC, dD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	g = L + z*56
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dx)
	dG = *(*int32)(unsafe.Add(a, uint32(b)+379))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(dq)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(g)+1)) = dH
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = dr
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ds
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dt
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+374)))
	*(*uint8)(unsafe.Add(a, uint32(g)+31)) = uint8(dI)
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+372)))
	*(*uint16)(unsafe.Add(a, uint32(g)+29)) = uint16(dJ)
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = e8
	dK = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = dK
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = bq
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = e6
	ac = z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ac
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		Z = L
		z = ac
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		Z = L
		z = ac
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	Z = L
	z = ac
	goto g
aE:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+208))
	L = dF
	goto u
aB:
	aB = bs
	goto aC
aD:
	dE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = dE
	m.G0 = u + 16
	goto aE
V:
	aD = 0
	goto X
W:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fc
	dQ = m.G1
	Fn265(m, b+152, dQ+53135, 10, b+256)
	a = m.M
	ai = b + 144
	goto o
aF:
	d2 = 512
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(d2)
	goto e
aG:
	dX = *(*int32)(unsafe.Add(a, uint32(v)))
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	if dX^1769108595|(dY^26478) == 0 {
		goto aF
	}
	goto q
Y:
	dV = *(*int32)(unsafe.Add(a, uint32(v)))
	if dV != 1852797802 {
		goto q
	}
	dW = 256
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(dW)
	goto e
Z:
	dS = *(*int32)(unsafe.Add(a, uint32(v)))
	bz = v + 4
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	if dS^1752463728|(dT^28271) != 0 {
		goto aG
	}
	dU = 0
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(dU)
	goto e
aa:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+305)))
	*(*uint8)(unsafe.Add(a, uint32(b)+273)) = uint8(d9)
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aw
	ea = m.G9
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	Fn222(m, b+304, eb, l0)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if ec != 1 {
		goto T
	}
	ed = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(b)+336))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+332))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn978(m, b+256)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[2])))
	if 0 < ee {
		goto aH
	}
	Fn224(m, c)
	a = m.M
	o = ah
	k = ag
	l = b
	h = af
	goto b
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto f
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
aH:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		o = ah
		k = ag
		l = b
		h = af
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE == 0 {
		b0 = ah
		b1 = ag
		b2 = af
		goto i
	}
	o = ah
	k = ag
	l = b
	h = af
	goto b
K:
	bG = m.G1
	Fn217(m, bG+205296, 125, bG+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		o = N
		k = O
		l = b
		h = P
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		o = N
		k = O
		l = b
		h = P
		goto b
	}
	b0 = N
	b1 = O
	b2 = P
	goto i
y:
	b3 = m.G1
	eI = m.G0
	I = eI - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(I))) = b3 + 205095
	eJ = m.G2
	b4 = 8
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = base.I64_extend_i32_u(eJ+b4)<<32 | base.I64_extend_i32_u(I)
	eK = m.G1
	Fn217(m, eK+3861, I+b4, b3+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	eG = *(*int32)(unsafe.Add(a, uint32(h+4)))
	eH = *(*int32)(unsafe.Add(a, uint32(h+12)))
	Fn190(m, k, eG, eH)
	a = m.M
	aN = l
	aO = 0
	goto h
}
func Fn1620(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, cw, b, ah, cx, cy, cz, aO, n, cA, cB, C, ai, cC, cD, cE int32
	var aP, aQ, cF, aj, cG, cH, cI, G, ak, cJ, cK, cL, aR, al, cM, cN int32
	var cO, aS, cP, cQ, cR, am, cS, cT, cU, cV, aT, H, cW, an, aU, cX int32
	var cY, cZ, aV, c0, aW, aX, g, c1, aY, aZ, a0, c2, a1, a2, I, a3 int32
	var a4, c, J, c3, s, c4, c5, a5, c6, h, c7, ao, c8, c9, K, da int32
	var t, db, dc, a6, dd, L, de, u, df, dg, a7, dh, N, o, di, v int32
	var dj, dk, a8, dl, dm, p, dn, a9, ba, bb, bc, bd, be, ap, aq, ar int32
	var bf, bg, bh, bi, O, P, Q, do, dp, dq, dr, bj, R, S, as, ds int32
	var bk, bl, D, bm, bn, bo, bp, bq, br, dt, at, du, dv, e, bs, f int32
	var bt, dw, dx, dy, bu, dz, dA, au, bv, bw, T, dB, w, dC, dD, bx int32
	var U, dE, dF, by, V, bz, dG, x, dH, dI, bA, dJ, dK, bB, W, dL int32
	var dM, y, dN, dO, bC, dP, dQ, bD, dR, bE, z, dS, A, dT, dU, dV int32
	var B, dW, dX, bF, dY, bG, bH, bI, bJ, dZ, d0, d1, d2, d3, bK, d4 int32
	var d5, bL, d6, d7, av, d8, d9, ea, bM, eb, q, ec, bN, bO, ed, i int32
	var aw, ee, ef, eg, bP, eh, ei, bQ, ax, ej, bR, ek, el, em, bS, en int32
	var j, eo, bT, ay, bU, ep, eq, er, X, az, es, et, eu, bV, ev, ew int32
	var ex, ey, bW, aA, aB, aC, Y, Z, aD, E, aE, aF, ez, eA, bX, bY int32
	var F, bZ, b0, b1, b2, b3, b4, b5, aG, aH, aa, ab, ac, ad, ae, aI int32
	var eB, aJ, eC, af, eD, r, aK, b6, eE, b7, aL, eF, eG, eH, eI, eJ int32
	var d, eK, b8, b9, ca, cb, cc, cd, eL, ce, eM, cf, eN, k, eO, eP int32
	var eQ, cg, ch, ci, cj, ck, cl, cm, aM, cn, co, cp, ag, cq, cr int32
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int64
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm int64
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int64
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int64
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int64
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, cs, gj, gk, gl, gm, gn int64
	var gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE int64
	var gF, gG, gH, gI, gJ, gK, gL, aN, ct, cu, cv int64
	_, _ = dU, dX
	l = 0
	cw = m.G0
	b = cw - 608
	m.G0 = b
	ah = m.G1
	eR = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = eR
	cx = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b + 607
	if cx != 2 {
		goto E
	}
	aO = ah + 504364
F:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	cA = *(*int32)(unsafe.Add(a, uint32(aO)))
	Fn960(m, b+128, n, cA)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cB != 1 {
		goto G
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	m.G0 = b + 608
	return
E:
	cy = m.G1
	cz = Fn272(m, cy+504360, b+528)
	a = m.M
	aO = cz
	goto F
G:
	C = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	ai = m.G1
	eW = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = eW
	cC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 607
	if cC != 2 {
		goto H
	}
	aP = ai + 502348
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	Fn971(m, b+128, n, aQ)
	a = m.M
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if cF != 1 {
		goto J
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e0
K:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+78)) = aN
	ct = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+14)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+22)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+30)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+38)) = aN
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aN
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cv
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cu
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if ag == 0 {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cq {
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cr
	if cr != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto c
H:
	cD = m.G1
	cE = Fn272(m, cD+502344, b+128)
	a = m.M
	aP = cE
	goto I
J:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	if C == 0 {
		G = aj
		goto l
	}
	if aj&255 != 2 {
		G = aj
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn971(m, b+528, cG, aQ)
	a = m.M
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+528)))
	if cH != 0 {
		goto K
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+529)))
	G = cI
l:
	ak = m.G1
	e1 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = e1
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 607
	if cJ != 2 {
		goto L
	}
	aR = ak + 504540
M:
	al = m.G1
	e2 = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = e2
	cM = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 607
	if cM != 2 {
		goto N
	}
	aS = al + 504380
O:
	cP = *(*int32)(unsafe.Add(a, uint32(aS)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	Fn971(m, b+128, n, cQ)
	a = m.M
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if cR != 1 {
		goto P
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e6
Q:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
L:
	cK = m.G1
	cL = Fn272(m, cK+504536, b+128)
	a = m.M
	aR = cL
	goto M
N:
	cN = m.G1
	cO = Fn272(m, cN+504376, b+128)
	a = m.M
	aS = cO
	goto O
P:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	if C == 0 {
		goto R
	}
	if am&255 == 2 {
		goto S
	}
R:
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+248)) = uint8(cS)
	*(*uint8)(unsafe.Add(a, uint32(b)+249)) = uint8(am)
	aT = am
T:
	if C != 0 {
		goto U
	}
	H = 0
V:
	Fn1108(m, b+288, l1, H, 2)
	a = m.M
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if cW != 1 {
		goto W
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fa
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
S:
	cT = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn971(m, b+248, cT, cP)
	a = m.M
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+248)))
	if cU != 0 {
		goto Q
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+249)))
	aT = cV
	goto T
U:
	H = b
	goto V
W:
	an = m.G1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+289)))
	fb = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = fb
	cX = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 607
	if cX != 2 {
		goto X
	}
	aV = an + 504396
Y:
	c0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = aW
	aX = m.Env.PyDict_GetItemRef(m, n, c0, b+528)
	a = m.M
	if aX < aW {
		goto Z
	}
	if aX == 0 {
		goto aa
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if aU&255 == 0 {
		goto ab
	}
	c1 = m.G1
	Fn973(m, b+128, c1+59412, 109)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fc = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ff
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
X:
	cY = m.G1
	cZ = Fn272(m, cY+504392, b+128)
	a = m.M
	aV = cZ
	goto Y
e:
	J = m.G1
	c3 = m.G0
	s = c3 - 16
	m.G0 = s
	ft = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = ft
	c4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(s))) = s + 15
	if c4 != 2 {
		goto ac
	}
	a5 = J + 504412
ad:
	m.G0 = s + 16
	Fn1047(m, b+128, n, a5)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c6 == 0 {
		goto ae
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fx
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
f:
	if c == 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cp + -1
	if cp != 1 {
		goto a
	}
	Fn1372(m, b+4)
	a = m.M
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = g
	Fn1426(m, b+128, b+528, H, l2)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c2 != 1 {
		goto af
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fs
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
aa:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	c = a0
	goto e
Z:
	Fn286(m, b+128)
	a = m.M
	fg = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if fg != 1 {
		goto ag
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fk
ah:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fo
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
ag:
	Fn189(m, b+568)
	a = m.M
	goto ah
af:
	I = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		c = I
		goto e
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		c = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = I
	goto e
ac:
	c5 = Fn272(m, J+504408, s)
	a = m.M
	a5 = c5
	goto ad
ae:
	h = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn358(m, b+128, c7, 76)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c8 == 1 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ao
	K = m.G1
	da = m.G0
	t = da - 16
	m.G0 = t
	fy = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = fy
	db = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(t))) = t + 15
	if db != 2 {
		goto aj
	}
	a6 = K + 504428
ak:
	m.G0 = t + 16
	Fn1091(m, b+8, n, a6)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dd != 1 {
		goto al
	}
	L = m.G1
	de = m.G0
	u = de - 16
	m.G0 = u
	fz = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = fz
	df = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(u))) = u + 15
	if df != 2 {
		goto am
	}
	a7 = L + 504444
an:
	m.G0 = u + 16
	Fn967(m, b+48, n, a7)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dh != 0 {
		goto ao
	}
	N = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	di = m.G0
	v = di - 16
	m.G0 = v
	fA = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = fA
	dj = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(v))) = v + 15
	if dj != 2 {
		goto ap
	}
	a8 = N + 504460
aq:
	m.G0 = v + 16
	dl = *(*int32)(unsafe.Add(a, uint32(a8)))
	Fn385(m, b+128, o, dl)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dm != 1 {
		goto ar
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fE
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
j:
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	Fn1019(m, b+8)
	a = m.M
	Fn1424(m, b+236)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto f
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto f
n:
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	ds = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if as != ds {
		goto o
	}
	if G&255 == 2 {
		goto as
	}
	bk = G
at:
	bl = b + 328 | 4
	D = b + 336
	bm = h
	bn = l
	bo = l
	bp = l
	bq = l
	br = l
au:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dt == -1 {
		goto av
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = at
	du = m.Env.PyDict_Next(m, bm, b+92, b+528, b+128)
	a = m.M
	if du == at {
		goto aw
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dv + -1
	e = *(*int32)(unsafe.Add(a, uint32(b)+528))
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bs + 1
ax:
	f = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bt + 1
ay:
	dw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+87)))
	if dx&32 != 0 {
		goto az
	}
	dy = m.G14
	bu = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < bu {
		goto aA
	}
	dz = m.G14
	*(*int32)(unsafe.Add(a, uint32(dz))) = bu + 1
aA:
	dA = m.G14
	Fn274(m, b+128, f, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fM
p:
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto q
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto r
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cm
	if cm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cn = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cn {
		goto s
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = co
	if co != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
s:
	if 4294967293 < uint32(S+-1) {
		goto aB
	}
	m.Env.Free(m, R)
	a = m.M
aB:
	Fn1424(m, b+236)
	a = m.M
	goto f
al:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bj = dp
	R = dq
	S = dr
	goto n
ai:
	do = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ao == 0 {
		goto aC
	}
	Fn194(m, ao, do)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	dc = Fn272(m, K+504424, t)
	a = m.M
	a6 = dc
	goto ak
am:
	dg = Fn272(m, L+504440, u)
	a = m.M
	a7 = dg
	goto an
g:
	Fn1019(m, b+8)
	a = m.M
	bj = O
	R = P
	S = Q
	goto n
ao:
	Fn437(m, b+48)
	a = m.M
	O = l
	P = l
	Q = -1
	goto g
ap:
	dk = Fn272(m, N+504456, v)
	a = m.M
	a8 = dk
	goto aq
aD:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+540))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+536))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+532))
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto t
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bh {
		O = ap
		P = aq
		Q = ar
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bi
	if bi != 0 {
		O = ap
		P = aq
		Q = ar
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	O = ap
	P = aq
	Q = ar
	goto g
ar:
	p = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn431(m, b+528, p)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if dn != 1 {
		goto aD
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fI
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto j
aC:
	Fn256(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1424(m, b+236)
	a = m.M
	if 4294967293 < uint32(S+-1) {
		goto a
	}
	m.Env.Free(m, R)
	a = m.M
	goto a
h:
	Fn683(m, b+104)
	a = m.M
	goto p
k:
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ch {
		goto h
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ci
	if ci != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto h
d:
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cg + -1
	if cg != 1 {
		goto k
	}
	Fn1372(m, b+124)
	a = m.M
	goto k
aE:
	eP = m.G1
	eQ = m.G1
	Fn217(m, eQ+206009, 145, eP+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cf = m.G1
	eN = m.G0
	k = eN - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cf + 50068
	eO = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(eO)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = cf + 495428
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2771(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	bk = 0
	goto at
i:
	az = m.G1
	gB = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = gB
	es = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b + 607
	if es != 2 {
		goto aF
	}
	bV = az + 504508
aG:
	ev = *(*int32)(unsafe.Add(a, uint32(bV)))
	Fn1688(m, b+128, f, ev)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ew == 0 {
		goto aH
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	gD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	gE = *(*int64)(unsafe.Add(a, uint32(b)+152))
	gF = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gF
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gE
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gD
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
u:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(i+42))))
	if ep != 1 {
		X = bU
		goto i
	}
	eq = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = base.I64_extend_i32_u(eq+33)<<32 | base.I64_extend_i32_u(b+104)
	er = m.G1
	Fn973(m, b+128, er+27931, b+528)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gx = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gA
	goto d
v:
	if bT != 55 {
		X = ay
		goto i
	}
	bU = ay
	goto u
av:
	bS = m.G1
	en = m.G0
	j = en - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bS + 50028
	eo = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(eo)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bS + 495412
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2771(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+87)))
	if d2&16 != 0 {
		goto aI
	}
	d3 = m.G6
	bK = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bK {
		goto aJ
	}
	d4 = m.G6
	*(*int32)(unsafe.Add(a, uint32(d4))) = bK + 1
aJ:
	d5 = m.G6
	Fn274(m, D, e, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 1
aK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	f5 = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f8
	goto p
aw:
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bv = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bv {
		goto w
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bw
	if bw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = c
	T = m.G1
	dB = m.G0
	w = dB - 16
	m.G0 = w
	fN = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = fN
	dC = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(w))) = w + 15
	if dC != 2 {
		goto aL
	}
	bx = T + 504524
aM:
	m.G0 = w + 16
	if C == 0 {
		goto aN
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	dE = *(*int32)(unsafe.Add(a, uint32(bx)))
	Fn971(m, b+408, U, dE)
	a = m.M
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+408)))
	if dF != 1 {
		goto aO
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if c == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = by + -1
	if by != 1 {
		goto b
	}
x:
	Fn1372(m, b+528)
	a = m.M
	goto b
aL:
	dD = Fn272(m, T+504520, w)
	a = m.M
	bx = dD
	goto aM
y:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dZ
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = f4
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(bH)
	*(*uint8)(unsafe.Add(a, uint32(b)+163)) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(b)+162)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(b)+161)) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 3
	d0 = Fn1052(m, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d0
	Fn319(m, bI)
	a = m.M
	goto c
aN:
	z = m.G1
	dS = m.G0
	A = dS - 16
	m.G0 = A
	f2 = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = f2
	dT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(A))) = A + 15
	if dT != 2 {
		goto aP
	}
aQ:
	m.G0 = A + 16
	dV = m.G0
	B = dV - 16
	m.G0 = B
	f3 = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = f3
	dW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(B))) = B + 15
	if dW != 2 {
		goto aR
	}
aS:
	m.G0 = B + 16
	bF = 2
	dY = *(*int32)(unsafe.Add(a, uint32(b)))
	bG = bF
	bH = bF
	bI = dY
	bJ = 1
	goto y
aO:
	V = m.G1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+409)))
	dG = m.G0
	x = dG - 16
	m.G0 = x
	fS = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = fS
	dH = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(x))) = x + 15
	if dH != 2 {
		goto aT
	}
	bA = V + 504556
aU:
	m.G0 = x + 16
	dJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	Fn971(m, b+448, U, dJ)
	a = m.M
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+448)))
	if dK != 1 {
		goto aV
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if c == 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + -1
	if bB == 1 {
		goto x
	}
	goto b
aT:
	dI = Fn272(m, V+504552, x)
	a = m.M
	bA = dI
	goto aU
aV:
	W = m.G1
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+449)))
	dM = m.G0
	y = dM - 16
	m.G0 = y
	fX = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = fX
	dN = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(y))) = y + 15
	if dN != 2 {
		goto aW
	}
	bC = W + 504572
aX:
	m.G0 = y + 16
	dP = *(*int32)(unsafe.Add(a, uint32(bC)))
	Fn971(m, b+488, U, dP)
	a = m.M
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+488)))
	if dQ != 0 {
		goto aY
	}
	if bz == 2 {
		goto aZ
	}
	bD = bz
a0:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+489)))
	bG = dL
	bH = dR
	bI = U
	bJ = bD
	goto y
aW:
	dO = Fn272(m, W+504568, y)
	a = m.M
	bC = dO
	goto aX
aY:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if c == 0 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bE + -1
	if bE != 1 {
		goto b
	}
	goto x
aZ:
	bD = 1
	goto a0
aP:
	dU = Fn272(m, z+504552, A)
	a = m.M
	goto aQ
aR:
	dX = Fn272(m, z+504568, B)
	a = m.M
	goto aS
a1:
	d7 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d7
	f9 = *(*int64)(unsafe.Add(a, uint32(bl)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f9
	av = m.G1
	ga = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = ga
	d8 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b + 607
	if d8 != 2 {
		goto a2
	}
	bM = av + 504476
a3:
	Fn1112(m, b+128, f, bM)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if eb != 1 {
		goto a4
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ge
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto h
aI:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bL + 1
a5:
	Fn569(m, b+328, e)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if d6 != 1 {
		goto a1
	}
	goto aK
a2:
	d9 = m.G1
	ea = Fn272(m, d9+504472, b+528)
	a = m.M
	bM = ea
	goto a3
a4:
	q = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	Fn1426(m, b+128, b+120, H, l2)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ec == 1 {
		gf = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = gf
		gg = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = gg
		gh = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = gh
		gi = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = gi
		bN = m.G2
		cs = 32
		bO = b + 48
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(bN+59)<<(uint(cs)%64) | base.I64_extend_i32_u(bO)
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(bN+33)<<(uint(cs)%64) | base.I64_extend_i32_u(b+104)
		ed = m.G1
		Fn973(m, b+528, ed+3815, b+8)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		gj = *(*int64)(unsafe.Add(a, uint32(b)+552))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gj
		gk = *(*int64)(unsafe.Add(a, uint32(b)+544))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gk
		gl = *(*int64)(unsafe.Add(a, uint32(b)+536))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gl
		gm = *(*int64)(unsafe.Add(a, uint32(b)+528))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gm
		Fn656(m, bO)
		a = m.M
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	aw = m.G1
	gn = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = gn
	ee = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 607
	if ee != 2 {
		goto a6
	}
	bP = aw + 504492
a7:
	eh = *(*int32)(unsafe.Add(a, uint32(bP)))
	Fn971(m, b+368, f, eh)
	a = m.M
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(b)+368)))
	if ei != 1 {
		goto a8
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gs
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
a6:
	ef = m.G1
	eg = Fn272(m, ef+504488, b+128)
	a = m.M
	bP = eg
	goto a7
a8:
	bQ = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+369)))
	switch ax {
	case 0:
		X = bQ
		goto i
	default:
	case 2:
		goto a9
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bR == 55 {
		goto ba
	}
	bT = bR
	ay = ax
	goto v
a9:
	if aT&255 == 0 {
		X = bQ
		goto i
	}
	ej = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bT = ej
	ay = 1
	goto v
ba:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(i+24))))
	if ek == 0 {
		bU = ax
		goto u
	}
	el = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = base.I64_extend_i32_u(el+33)<<32 | base.I64_extend_i32_u(b+104)
	em = m.G1
	Fn973(m, b+128, em+28890, b+528)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gt = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gw
	goto d
aF:
	et = m.G1
	eu = Fn272(m, et+504504, b+528)
	a = m.M
	bV = eu
	goto aG
aH:
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[2])))
	if ey <= 0 {
		goto aE
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	E = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF + 1
bb:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E != -1 {
		goto bc
	}
	bZ = aF
	b0 = 0
	b1 = bn
	b2 = bo
	b3 = bp
	b4 = bq
	b5 = br
bd:
	aG = bZ
	aH = b0
	aa = b1
	ab = b2
	ac = b3
	ad = b4
	ae = b5
	aI = 0
z:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eB
	gG = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gG
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if aJ != eC {
		goto A
	}
	af = b + 236
	eD = m.G0
	r = eD - 16
	m.G0 = r
	aK = 4
	b6 = *(*int32)(unsafe.Add(a, uint32(af)))
	eE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	b7 = b6 << 1
	if uint32(aK) < uint32(b7) {
		goto be
	}
	aL = aK
bf:
	Fn259(m, r+aK, b6, eE, aL, 4, 76)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if eF != 1 {
		goto bg
	}
	eG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn257(m, eG, eH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	bX = 1
	bY = 2
	if uint32(E) < uint32(bY) {
		goto bh
	}
	F = E + -2
bi:
	switch F {
	default:
		aG = F
		aH = bX
		aa = 4
		ab = Y
		ac = Z
		ad = aD
		ae = F
		aI = F
		goto z
	case 1:
		goto bj
	case 2:
		goto bk
	}
bh:
	F = bY
	goto bi
bj:
	bZ = Y
	b0 = bX
	b1 = Z
	b2 = aA
	b3 = aB
	b4 = aC
	b5 = aD
	goto bd
bk:
	if E != 2 {
		aG = Y
		aH = bW
		aa = Z
		ab = aA
		ac = aB
		ad = aC
		ae = aD
		aI = E
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bW
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
A:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	d = eJ + aJ*76
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ez
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eA
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	gH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = gH
	eK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = eK
	*(*uint8)(unsafe.Add(a, uint32(d)+72)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aJ + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		goto B
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto C
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		goto D
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eM = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	if eL == eM {
		bm = ce
		bn = aa
		bo = ab
		bp = ac
		bq = ad
		br = ae
		goto au
	}
	goto o
be:
	aL = b7
	goto bf
bg:
	eI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(af))) = aL
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = eI
	m.G0 = r + 16
	goto A
}
func Fn2294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ak, bD, b, q, bE, bF, bG, y, bH, bI, bJ, bK, g, al, E, T int32
	var z, bL, am, U, bM, bN, bO, bP, bQ, an, bR, ao, bS, bT, F, bU int32
	var bV, bW, bX, bY, G, ap, bZ, aq, d, b0, b1, ar, s, as, b2, b3 int32
	var b4, b5, at, b6, t, au, b7, av, aw, ax, ay, b8, b9, V, az, ca int32
	var W, aA, cb, X, aB, cc, cd, ce, u, r, cf, c, l, H, Y, I int32
	var cg, v, Z, aC, ch, A, ci, cj, aD, aE, ck, w, aa, aF, cl, cm int32
	var cn, aG, aH, aI, co, cp, n, o, p, aJ, cq, ab, ac, ad, x, aK int32
	var h, ae, aL, aM, cr, cs, ct, aN, J, i, K, cu, cv, cw, cx, cy int32
	var L, aO, cz, aP, e, cA, N, cB, cC, cD, aQ, aR, O, cE, aS, aT int32
	var aU, aV, aW, cF, cG, aX, cH, cI, cJ, cK, cL, aY, cM, af, cN, j int32
	var aZ, a0, cO, P, B, Q, cP, cQ, cR, cS, cT, R, a1, cU, a2, f int32
	var cV, S, a3, a4, cW, cX, cY, a5, a6, cZ, c0, a7, c1, c2, c3, c4 int32
	var c5, c6, ag, c7, k, a8, a9, c8, ah, C, ba, bb, c9, da, db, bc int32
	var dc, dd, de, df, ai, D, bd, be, dg, dh, di, dj, dk, dl, dm, aj int32
	var dn, do, dp, dq, dr, ds, dt, bf, bg int32
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef int64
	var eg, eh, ei, ej, ek, el, em, en, bh, bi, bj, bk, eo, ep, eq, er int64
	var es, et, bl, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG int64
	var eH, eI, eJ, eK, bm, bn, bo, bp, eL, eM, eN, eO, eP, eQ, bq, eR int64
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var br, bs, bt, bu, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int64
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, bv, bw, bx, by, fv int64
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, bz, bA, bB int64
	var bC, fJ, fK, fL, fM, fN, fO int64
	ak = 0
	bD = m.G0
	b = bD - 448
	m.G0 = b
	q = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if q == ak {
		goto x
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+87)))
	if bF&16 != 0 {
		goto y
	}
	bG = m.G6
	y = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < y {
		goto d
	}
	bH = m.G6
	*(*int32)(unsafe.Add(a, uint32(bH))) = y + 1
	if y == 1073741823 {
		goto d
	}
	bI = m.G6
	*(*int32)(unsafe.Add(a, uint32(bI))) = y
	if y != 0 {
		goto d
	}
	bJ = m.G6
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
d:
	am = 8
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U + 43632
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = U + 43641
	bM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 328
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = b + am
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b + 447
	if bM != 2 {
		goto z
	}
	bN = m.G1
	an = bN + 604244
A:
	bR = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = m.Env.PyObject_CallOneArg(m, bR, q)
	a = m.M
	if ao == 0 {
		goto B
	}
	x = 0
	aK = ak
	h = ao
	ae = -1
C:
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if ae == -1 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aK
	dW = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dY
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	cr = int32(uint32(x) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0+11))) = uint8(cr)
	cs = int32(uint32(x) >> 8)
	*(*uint16)(unsafe.Add(a, uint32(l0)+9)) = uint16(cs)
e:
	m.G0 = b + 448
	return
g:
	x = ab
	aK = ac
	h = 1
	ae = ad
	goto C
E:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bL = m.G1
	Fn167(m, bL+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bK = Fn1805(m, q)
	a = m.M
	if bK == 0 {
		goto d
	}
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto F
	}
	al = 1
	if l3 == 0 {
		T = al
		goto i
	}
	E = m.Env.Malloc(m, l3)
	a = m.M
	if E == 0 {
		goto E
	}
	if l3 == 0 {
		T = E
		goto i
	}
	base.MemoryCopy(m, E, l2, l3)
	T = E
i:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = -1
	z = m.G1
	du = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = dy
	ab = g
	ac = al
	ad = 0
	goto g
B:
	F = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if F == 0 {
		goto G
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[12])))
	if bW == 2 {
		goto H
	}
	Fn187(m, b+447)
	a = m.M
H:
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[13])))
	if bV == bY {
		goto I
	}
	G = b + 408
	ap = 0
	bZ = m.G0
	aq = 48
	d = bZ - aq
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ap)
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(b0)
	Fn3039(m, d+36, d+47)
	a = m.M
	dC = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(G))) = dF
	m.G0 = d + aq
	dG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dJ
J:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	b1 = m.G7
	ar = Fn439(m)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b1)))
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = as + 1
K:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+396)))
	if b2 == 3 {
		goto L
	}
	b3 = Fn612(m, b+368)
	a = m.M
	at = b3
M:
	b6 = *(*int32)(unsafe.Add(a, uint32(at)))
	t = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = au + 1
N:
	b7 = m.Env.PyErr_GivenExceptionMatches(m, t, s)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	b8 = m.G1
	if b7 == 0 {
		goto O
	}
	u = b8 + 42728
P:
	r = *(*int32)(unsafe.Add(a, uint32(b)+364))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+360))
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto Q
	}
	l = 1
	if r == 0 {
		Y = l
		goto l
	}
	H = m.Env.Malloc(m, r)
	a = m.M
	if H == 0 {
		goto R
	}
	if r == 0 {
		Y = H
		goto l
	}
	base.MemoryCopy(m, H, cf, r)
	Y = H
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	dO = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dS
	I = 0
	cg = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if cg == I {
		n = c
		o = l
		p = I
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if Z == 0 {
		goto S
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if aC == 0 {
		goto T
	}
	m.T0[aC].(func(*base.Module, int32))(m, Z)
	a = m.M
T:
	ch = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ch == 0 {
		n = c
		o = l
		p = I
		goto c
	}
	m.Env.Free(m, Z)
	a = m.M
	n = c
	o = l
	p = I
c:
	if ar == 2 {
		goto U
	}
	m.Env.PyGILState_Release(m, ar)
	a = m.M
U:
	aJ = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[2]))) = cq + -1
	ab = n
	ac = o
	ad = p
	goto g
V:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dB
	bS = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+408))
	ab = bT
	ac = bS
	ad = 1
	goto g
z:
	bO = m.G1
	Fn446(m, b+400, bO+604240, b+360)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if bP != 0 {
		goto V
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+404))
	an = bQ
	goto A
b:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dV
	co = *(*int32)(unsafe.Add(a, uint32(b)+372))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+368))
	n = cp
	o = co
	p = 1
	goto c
R:
	Fn194(m, 1, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aI = m.G1
	Fn217(m, aI+211140, 81, aI+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn193(m, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn189(m, b+328)
	a = m.M
	goto J
L:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if b4 != 1 {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if b5 != 0 {
		goto m
	}
	at = b + 392
	goto M
W:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if ck == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+432))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if aa == 0 {
		goto X
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if aF == 0 {
		goto Y
	}
	m.T0[aF].(func(*base.Module, int32))(m, aa)
	a = m.M
Y:
	cl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if cl == 0 {
		goto b
	}
	m.Env.Free(m, aa)
	a = m.M
	goto b
O:
	b9 = m.G9
	V = *(*int32)(unsafe.Add(a, uint32(b9)))
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = az + 1
Z:
	ca = m.G39
	W = *(*int32)(unsafe.Add(a, uint32(ca)))
	aA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aA {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aA + 1
aa:
	cb = m.G40
	X = *(*int32)(unsafe.Add(a, uint32(cb)))
	aB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aB {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aB + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = V
	Fn1806(m, b+400, b+368, b+328)
	a = m.M
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+400)))
	if cc != 0 {
		goto W
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+401)))
	if cd == 0 {
		goto b
	}
	ce = m.G1
	u = ce + 41496
	goto P
S:
	A = 0
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[2])))
	if !(A < cj) {
		Fn224(m, v)
		a = m.M
		n = c
		o = l
		p = A
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		n = c
		o = l
		p = A
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		n = c
		o = l
		p = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = c
	o = l
	p = A
	goto c
X:
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[2])))
	if !(0 < cn) {
		Fn224(m, w)
		a = m.M
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
D:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch ct {
	default:
	case 1:
		goto ac
	case 2:
		aN = x
		goto n
	}
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J == 0 {
		goto f
	}
	i = m.Env.PyNumber_Remainder(m, h, J)
	a = m.M
	if i != 0 {
		goto ad
	}
	K = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if K == 0 {
		goto ae
	}
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[12])))
	if cw == 2 {
		goto af
	}
	Fn187(m, b+447)
	a = m.M
af:
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[13])))
	if cv == cy {
		goto ag
	}
	L = b + 232
	aO = 0
	cz = m.G0
	aP = 48
	e = cz - aP
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aO)
	cA = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(cA)
	Fn3039(m, e+36, e+47)
	a = m.M
	dZ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(L))) = d2
	m.G0 = e + aP
ah:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	N = b + 232
	d3 = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(N)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ea
	cB = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cB
a:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto e
n:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(aN)
	goto o
ac:
	if x&255 != 0 {
		goto o
	}
	aN = 0
	goto n
f:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if P == 0 {
		goto p
	}
	B = m.Env.PyObject_RichCompare(m, h, P, int32(1))
	a = m.M
	if B != 0 {
		goto ai
	}
	Q = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if Q == 0 {
		goto aj
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[12])))
	if cR == 2 {
		goto ak
	}
	Fn187(m, b+447)
	a = m.M
ak:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[13])))
	if cQ == cT {
		goto al
	}
	R = b + 272
	a1 = 0
	cU = m.G0
	a2 = 48
	f = cU - a2
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(a1)
	cV = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(cV)
	Fn3039(m, f+36, f+47)
	a = m.M
	eu = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(R))) = ex
	m.G0 = f + a2
am:
	S = b + 272
	ey = *(*int64)(unsafe.Add(a, uint32(S)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eB
an:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	eC = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eJ
	cX = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cX
	goto a
ao:
	af = m.G1
	cN = m.G0
	j = cN - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(j))) = af + 461777
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = af + 495332
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 447
	aZ = m.G2
	bl = 32
	a0 = 8
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(aZ+28)<<(uint(bl)%64) | base.I64_extend_i32_u(j+a0)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(aZ+a0)<<(uint(bl)%64) | base.I64_extend_i32_u(j)
	cO = m.G1
	Fn217(m, cO+3518, j+16, af+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn193(m, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn2017(m, b+24, i)
	a = m.M
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if cC != 1 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	eb = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ei
	cD = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cD
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
ae:
	Fn189(m, b+232)
	a = m.M
	goto ah
ap:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if cE != 0 {
		goto aq
	}
	if 1073741823 < O {
		goto q
	}
	aS = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	aU = Fn439(m)
	a = m.M
	aV = m.Env.PyObject_Str(m, J)
	a = m.M
	if aV != 0 {
		goto ar
	}
	Fn239(m, b+408)
	a = m.M
	ej = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = em
	aW = 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = aW
	cF = m.G1
	cG = Fn422(m, J, b+360, b+8, cF+517956)
	a = m.M
	if aU == 2 {
		goto at
	}
	m.Env.PyGILState_Release(m, aU)
	a = m.M
at:
	aX = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[2]))) = cH + -1
	if cG != 0 {
		goto ao
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cI
	en = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 11
	cJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = cJ + 42389
	Fn2010(m, b+400, b+360)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if cK != 0 {
		bh = *(*int64)(unsafe.Add(a, uint32(b)+432))
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = bh
		bi = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = bi
		bj = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = bj
		bk = *(*int64)(unsafe.Add(a, uint32(b)+408))
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = bk
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+404)) = bk
		eo = *(*int64)(unsafe.Add(a, uint32(b)+400))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eo
		*(*int64)(unsafe.Add(a, uint32(b)+412)) = bj
		ep = *(*int64)(unsafe.Add(a, uint32(b)+408))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ep
		*(*int64)(unsafe.Add(a, uint32(b)+420)) = bi
		eq = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eq
		*(*int64)(unsafe.Add(a, uint32(b)+428)) = bh
		er = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = er
		cL = *(*int32)(unsafe.Add(a, uint32(b)+432))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cL
		Fn982(m, b+328)
		a = m.M
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+404))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cM
	es = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = -2147483625
	Fn2345(m, l0, b+360, l2, l3)
	a = m.M
	goto a
aq:
	if 1073741823 < O {
		goto f
	}
	aY = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = aV
	aW = aT
	goto as
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto r
	}
	C = m.Env.PyObject_RichCompare(m, h, ah, int32(0))
	a = m.M
	if C != 0 {
		goto au
	}
	Fn286(m, b+400)
	a = m.M
	eR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	if eR != 1 {
		goto av
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eV
aw:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eZ
ax:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = e7
	da = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = da
	goto a
ay:
	ag = m.G1
	c7 = m.G0
	k = c7 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + 461777
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ag + 495332
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 447
	a8 = m.G2
	bq = 32
	a9 = 8
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(a8+28)<<(uint(bq)%64) | base.I64_extend_i32_u(k+a9)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(a8+a9)<<(uint(bq)%64) | base.I64_extend_i32_u(k)
	c8 = m.G1
	Fn217(m, c8+3518, k+16, ag+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn193(m, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if cY != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 4294967296
	a5 = Fn439(m)
	a = m.M
	a6 = b + 400
	Fn341(m, a6, P)
	a = m.M
	cZ = m.G1
	c0 = Fn422(m, P, a6, b+328, cZ+517956)
	a = m.M
	if a5 == 2 {
		goto aA
	}
	m.Env.PyGILState_Release(m, a5)
	a = m.M
aA:
	a7 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[2]))) = c1 + -1
	if c0 != 0 {
		goto ay
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c2
	eK = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l1 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 2
	c3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c3 + 330745
	Fn2010(m, b+400, b+328)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if c4 != 1 {
		goto aB
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = bp
	eL = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = bo
	eM = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = bn
	eN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = bm
	eO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eO
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c5
	Fn982(m, b+8)
	a = m.M
	goto a
ai:
	Fn602(m, b+64, B)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto s
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if cW == 0 {
		goto az
	}
	goto an
aj:
	Fn189(m, b+272)
	a = m.M
	goto am
aB:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+404))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = c6
	eP = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = -2147483626
	Fn2345(m, l0, b+360, l2, l3)
	a = m.M
	goto a
r:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ai == 0 {
		goto t
	}
	D = m.Env.PyObject_RichCompare(m, h, ai, int32(5))
	a = m.M
	if D != 0 {
		goto aC
	}
	Fn286(m, b+400)
	a = m.M
	fe = *(*int64)(unsafe.Add(a, uint32(b)+400))
	if fe != 1 {
		goto aD
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fi
aE:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fm
aF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fn = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fu
	dh = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dh
	goto a
aG:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if db != 0 {
		goto r
	}
	bc = 8
	Fn2013(m, b+bc|4, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l1 + bc
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 2
	dc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dc + 326518
	Fn2010(m, b+400, b+328)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if dd != 1 {
		goto aH
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bu
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = bu
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = bt
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = bs
	fa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = br
	fb = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fb
	de = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = de
	Fn982(m, b+8)
	a = m.M
	goto a
au:
	Fn602(m, b+104, C)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if c9 == 0 {
		goto aG
	}
	goto ax
av:
	Fn189(m, b+360)
	a = m.M
	goto aw
aH:
	df = *(*int32)(unsafe.Add(a, uint32(b)+404))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = df
	fc = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = -2147483627
	Fn2345(m, l0, b+360, l2, l3)
	a = m.M
	goto a
t:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aj == 0 {
		goto v
	}
	Fn2016(m, b+184, h, aj)
	a = m.M
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if dn == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fB = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fI
	do = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = do
	goto a
aJ:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b)+145)))
	if di != 0 {
		goto t
	}
	Fn2013(m, b+8|4, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 2
	dj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dj + 42400
	Fn2010(m, b+400, b+328)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if dk != 1 {
		goto aK
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = by
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = by
	fv = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = bx
	fw = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = bw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = bv
	fy = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fy
	dl = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dl
	Fn982(m, b+8)
	a = m.M
	goto a
aC:
	Fn602(m, b+144, D)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		goto w
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if dg == 0 {
		goto aJ
	}
	goto aF
aD:
	Fn189(m, b+360)
	a = m.M
	goto aE
aK:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+404))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dm
	fz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = -2147483628
	Fn2345(m, l0, b+360, l2, l3)
	a = m.M
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	goto e
aI:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	if dp != 0 {
		goto v
	}
	Fn2013(m, b+8|4, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l1 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 2
	dq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dq + 42402
	Fn2010(m, b+400, b+328)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if dr == 1 {
		bz = *(*int64)(unsafe.Add(a, uint32(b)+432))
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = bz
		bA = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = bA
		bB = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = bB
		bC = *(*int64)(unsafe.Add(a, uint32(b)+408))
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = bC
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+404)) = bC
		fJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fJ
		*(*int64)(unsafe.Add(a, uint32(b)+412)) = bB
		fK = *(*int64)(unsafe.Add(a, uint32(b)+408))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fK
		*(*int64)(unsafe.Add(a, uint32(b)+420)) = bA
		fL = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fL
		*(*int64)(unsafe.Add(a, uint32(b)+428)) = bz
		fM = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fM
		ds = *(*int32)(unsafe.Add(a, uint32(b)+432))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ds
		Fn982(m, b+8)
		a = m.M
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+404))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dt
	fN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = -2147483629
	Fn2345(m, l0, b+360, l2, l3)
	a = m.M
	goto a
}
func Fn2333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dq, b, bj, dr, ds, bk, q, aK, dt, aL, ax, bl, G, ae, du, bm int32
	var aM, dv, bn, dw, S, H, r, s, aN, af, dx, bo, aO, dy, bp, dz int32
	var T, I, bq, ay, J, f, br, aP, bs, t, bt, ag, dA, bu, aQ, bv int32
	var dB, bw, dC, ah, y, bx, U, V, az, by, i, W, l, dD, dE, K int32
	var dF, ai, bz, aA, bA, bB, bC, bD, dG, bE, bF, bG, dH, aR, aS, bH int32
	var bI, dI, d, aj, dJ, bJ, aT, dK, bK, dL, L, X, bL, u, aU, ak int32
	var dM, bM, aV, dN, bN, dO, N, Y, bO, dP, bP, Z, n, c, dQ, dR int32
	var al, bQ, bR, aW, aX, am, dS, dT, dU, dV, dW, bS, dX, dY, dZ, d0 int32
	var bT, aa, o, d1, d2, bU, an, ao, v, e, bV, w, ap, aq, d3, bW int32
	var aY, bX, d4, bY, d5, ar, z, bZ, as, at, aB, aZ, d6, d7, d8, d9 int32
	var ea, b0, eb, ec, ed, ee, b1, ab, p, ef, eg, eh, aC, ei, O, a0 int32
	var b2, ej, b3, a1, ek, el, em, en, eo, a2, b4, b5, au, av, aD, g int32
	var A, ep, eq, b6, b7, b8, er, b9, B, ca, cb, es, cc, cd, ce, et int32
	var C, D, eu, ev, cf, ew, cg, aE, ch, a3, ci, ex, cj, ey, ck, cl int32
	var cm, ez, cn, E, co, cp, eA, cq, cr, cs, eB, j, P, a4, eC, eD int32
	var eE, eF, eG, eH, eI, ct, eJ, eK, eL, eM, cu, Q, cv, eN, cw, cx int32
	var eO, cy, eP, cz, eQ, a5, a6, eR, cA, cB, cC, eS, cD, F, cE, cF int32
	var eT, cG, cH, cI, eU, eV, eW, eX, eY, eZ, a7, e0, e1, e2, e3, aw int32
	var cJ, cK, cL, e4, e5, ac, a8, e6, e7, e8, e9, fa, cM, fb, fc, fd int32
	var cN, fe, ff, fg, fh, cO, fi, fj, fk, k, a9, fl, h, ba, fm, bb int32
	var cP, cQ, fn, cR, ad, aF, fo, fp, fq, cS, fr, fs, ft, cT, fu, fv int32
	var cU, fw, aG, cV, cW, fx, R, cX, fy, cY, cZ, bc, bd, fz, fA, fB int32
	var fC, fD, c0, aH, aI, fE, x, be, fF, aJ, c1, c2, c3, c4, c5, c6 int32
	var bf, bg, bh, bi int32
	var fG, fH, fI, fJ, c7, fK, fL, fM, fN, fO, c8, c9, da, db, dc, fP int64
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int64
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, f6, f7, f8, f9, ga, gb int64
	var gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs int64
	var gt, gu, gv, dn, do, dp int64
	_ = dF
	dq = m.G0
	b = dq - 608
	m.G0 = b
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	ds = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ds != 1 {
		goto v
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(l3) <= uint32(bk) {
		goto v
	}
	q = m.Env.Malloc(m, int32(72))
	a = m.M
	if q == 0 {
		goto U
	}
	aK = m.Env.Malloc(m, l3)
	a = m.M
	if aK != 0 {
		goto V
	}
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 608
	return
k:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dp
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dn
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = do
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dp
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(l0))) = bh
	goto a
w:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gv
	bf = c3
	bg = c4
	bh = c5
	bi = c6
	goto k
x:
	*(*int32)(unsafe.Add(a, uint32(aJ)+56)) = -1
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+32)) = c1
	c2 = 1
	c3 = aJ
	c4 = c2
	c5 = c1
	c6 = c2
	goto w
c:
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+596)) = 4294967296
	aG = b + 596
	cV = 27
	cW = 1
	fx = m.G0
	R = fx - 16
	m.G0 = R
	cX = *(*int32)(unsafe.Add(a, uint32(aG)))
	fy = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	cY = 8
	cZ = cX << 1
	if uint32(cV) < uint32(cZ) {
		goto W
	}
	bc = cV
X:
	if uint32(bc) < uint32(cY) {
		goto Y
	}
	bd = bc
Z:
	Fn259(m, R+4, cX, fy, bd, cW, cW)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if fz != 1 {
		goto aa
	}
	fA = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn257(m, fA, fB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if 128 <= uint32(J) {
		goto ab
	}
	aP = 1
z:
	bs = aP + f
	if uint32(J&2097119+-65) < 26 {
		goto l
	}
	if uint32(J+-48) < 10 {
		goto l
	}
	switch J + -43 {
	case 0, 2, 3:
		goto l
	default:
		goto c
	case 15:
		i = ay
		W = bs
		goto A
	}
ac:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn194(m, 1, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if l3 == 0 {
		goto ae
	}
	base.MemoryCopy(m, aK, l2, l3)
ae:
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = bk
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = 2147483747
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(q))) = -2147483643
	bq = 1
	bf = q
	bg = bq
	bh = 0
	bi = bq
	goto k
v:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+114)))
	if bj == 2 {
		goto af
	}
	aL = bj
ag:
	*(*uint8)(unsafe.Add(a, uint32(b)+219)) = uint8(aL)
	if l3 != 0 {
		goto ah
	}
	ax = m.Env.Malloc(m, int32(14))
	a = m.M
	if ax == 0 {
		goto ad
	}
	bl = m.G1
	fG = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(ax)+6)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(ax))) = fH
	G = m.Env.Malloc(m, int32(72))
	a = m.M
	if G == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = 14
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = ax
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = 62277025889
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(G))) = 2147483653
	aJ = G
	goto x
af:
	aL = dr
	goto ag
ah:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if -1 < ae {
		goto ai
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	bm = du & 63
	aM = ae & 31
	if 4294967264 <= uint32(ae) {
		goto aj
	}
	S = l2 + 2
	H = aM<<6 | bm
m:
	r = l2 + l3
	if 13 < uint32(H) {
		goto ak
	}
	if int32(1)<<(uint(H)%32)&9728 != 0 {
		goto al
	}
ak:
	if 32 < uint32(H) {
		ay = S
		J = H
		f = 0
		goto y
	}
al:
	if S == r {
		goto c
	}
	s = S
	aN = 1
am:
	af = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if af <= -1 {
		goto an
	}
	T = s + 1
	I = af & 255
n:
	if 13 < uint32(I) {
		goto ao
	}
	if int32(1)<<(uint(I)%32)&9728 != 0 {
		goto ap
	}
ao:
	if 32 < uint32(I) {
		ay = T
		J = I
		f = aN
		goto y
	}
ap:
	if T != r {
		s = T
		aN = aN + 1
		goto am
	}
	goto c
ai:
	S = l2 + 1
	H = ae & 255
	goto m
aj:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	bn = bm<<6 | dv&63
	if !(4294967280 <= uint32(ae)) {
		S = l2 + 3
		H = bn | aM<<12
		goto m
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	S = l2 + 4
	H = bn<<6 | dw&63 | aM<<18&1835008
	goto m
an:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	bo = dx & 63
	aO = af & 31
	if !(4294967263 < uint32(af)) {
		T = s + 2
		I = aO<<6 | bo
		goto n
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	bp = bo<<6 | dy&63
	if !(4294967280 <= uint32(af)) {
		T = s + 3
		I = bp | aO<<12
		goto n
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	T = s + 4
	I = bp<<6 | dz&63 | aO<<18&1835008
	goto n
ab:
	if !(2048 <= uint32(J)) {
		aP = 2
		goto z
	}
	if uint32(J) < 65536 {
		goto aq
	}
	br = 4
ar:
	aP = br
	goto z
aq:
	br = 3
	goto ar
A:
	l = W + -1
	if uint32(l) <= uint32(f) {
		goto c
	}
	if uint32(l3) < uint32(l) {
		goto o
	}
	if f == l3 {
		goto B
	}
	if f == 0 {
		goto as
	}
	dD = int32(*(*int8)(unsafe.Add(a, uint32(l2+f))))
	if dD <= -65 {
		goto o
	}
as:
	if l == l3 {
		goto B
	}
	dE = int32(*(*int8)(unsafe.Add(a, uint32(l2+l))))
	if dE <= -65 {
		goto o
	}
B:
	K = l - f
	if K <= -1 {
		goto at
	}
	dF = base.B2i32(l == f)
	if l == f {
		d = 1
		goto C
	}
	ai = Fn252(m, K, 1)
	a = m.M
	if ai == 0 {
		goto au
	}
	bz = l2 + f
	if W+-2 == f {
		aS = 0
		goto av
	}
	aA = 0
aw:
	bA = ai + aA
	bB = bz + aA
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if uint32((bC+-65)&255) < 26 {
		goto ax
	}
	bD = 0
ay:
	dG = bD | bC
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(dG)
	bE = 1
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bB+bE))))
	if uint32((bF+-65)&255) < 26 {
		goto az
	}
	bG = 0
aA:
	dH = bG | bF
	*(*uint8)(unsafe.Add(a, uint32(bA+bE))) = uint8(dH)
	aR = aA + 2
	if K&2147483646 != aR {
		aA = aR
		goto aw
	}
	if K&1 == 0 {
		d = ai
		goto C
	}
	aS = aR
av:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bz+aS))))
	if uint32((bH+-65)&255) < 26 {
		goto aB
	}
	bI = 0
aC:
	dI = bI | bH
	*(*uint8)(unsafe.Add(a, uint32(ai+aS))) = uint8(dI)
	d = ai
C:
	if i != r {
		goto aD
	}
	Z = i
	n = -1
	c = W
h:
	if c == 0 {
		goto D
	}
	if uint32(c) < uint32(l3) {
		goto aE
	}
	if c != l3 {
		goto E
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l2
	al = m.Env.Malloc(m, int32(24))
	a = m.M
	if al != 0 {
		goto aF
	}
	Fn194(m, 4, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if ay == r {
		goto c
	}
	t = ay
	bt = bs
aG:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if -1 < ag {
		goto aH
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	bu = dA & 63
	aQ = ag & 31
	if 4294967263 < uint32(ag) {
		goto aI
	}
	ah = t + 2
	y = aQ<<6 | bu
F:
	if 128 <= uint32(y) {
		goto aJ
	}
	U = ah
	V = y
	az = 1
p:
	by = az + bt
	if uint32(V&2097119+-65) < 26 {
		goto q
	}
	if uint32(V+-48) < 10 {
		goto q
	}
	switch V + -43 {
	case 0, 2, 3:
		goto q
	default:
		goto c
	case 15:
		i = U
		W = by
		goto A
	}
aI:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	bw = bu<<6 | dB&63
	if 4294967280 <= uint32(ag) {
		goto aK
	}
	ah = t + 3
	y = bw | aQ<<12
	goto F
aH:
	bv = 1
	U = t + bv
	V = ag & 255
	az = bv
	goto p
aK:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	ah = t + 4
	y = bw<<6 | dC&63 | aQ<<18&1835008
	goto F
aJ:
	if !(2048 <= uint32(y)) {
		U = ah
		V = y
		az = 2
		goto p
	}
	if uint32(y) < 65536 {
		goto aL
	}
	bx = 4
aM:
	U = ah
	V = y
	az = bx
	goto p
aL:
	bx = 3
	goto aM
q:
	if U != r {
		t = U
		bt = by
		goto aG
	}
	goto c
au:
	Fn194(m, 1, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	bP = m.G1
	Fn217(m, bP+201954, 35, bP+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dP = m.G1
	Fn2784(m, l2, l3, f, l, dP+493640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	bD = 32
	goto ay
az:
	bG = 32
	goto aA
aB:
	bI = 32
	goto aC
aD:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if -1 < aj {
		goto aN
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	bJ = dJ & 63
	aT = aj & 31
	if 4294967264 <= uint32(aj) {
		goto aO
	}
	L = i + 2
	X = aT<<6 | bJ
r:
	if X == 92 {
		goto aP
	}
	if X != 47 {
		Z = L
		n = X
		c = W
		goto h
	}
aP:
	bL = W + 1
	if L != r {
		goto aQ
	}
	Z = L
	n = -1
	c = bL
	goto h
aN:
	L = i + 1
	X = aj & 255
	goto r
aO:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	bK = bJ<<6 | dK&63
	if !(4294967280 <= uint32(aj)) {
		L = i + 3
		X = bK | aT<<12
		goto r
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	L = i + 4
	X = bK<<6 | dL&63 | aT<<18&1835008
	goto r
aQ:
	u = L
	aU = bL
aR:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if ak <= -1 {
		goto aS
	}
	N = u + 1
	Y = ak & 255
s:
	if Y == 47 {
		goto aT
	}
	if Y != 92 {
		Z = N
		n = Y
		c = aU
		goto h
	}
aT:
	bO = aU + 1
	if N != r {
		u = N
		aU = bO
		goto aR
	}
	Z = N
	n = -1
	c = bO
	goto h
aS:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	bM = dM & 63
	aV = ak & 31
	if !(4294967263 < uint32(ak)) {
		N = u + 2
		Y = aV<<6 | bM
		goto s
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	bN = bM<<6 | dN&63
	if !(4294967280 <= uint32(ak)) {
		N = u + 3
		Y = bN | aV<<12
		goto s
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	N = u + 4
	Y = bN<<6 | dO&63 | aV<<18&1835008
	goto s
E:
	dR = m.G1
	Fn2784(m, l2, l3, 0, c, dR+493656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(l2+c))))
	if -65 < dQ {
		goto D
	}
	goto E
aF:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 3
	if n == -1 {
		g = c
		A = bQ
		goto d
	}
	if 128 <= uint32(n) {
		goto aU
	}
	aW = 1
G:
	aX = aW + c
	am = 0
	switch n + -35 {
	case 0, 12, 28:
		g = c
		A = am
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		an = c
		ao = am
		goto i
	case 9:
		goto aV
	default:
	}
	if n != 92 {
		an = c
		ao = am
		goto i
	}
	switch K + -2 {
	case 0:
		goto aW
	case 1:
		goto aX
	case 2:
		goto aY
	case 3:
		goto aZ
	default:
		bT = 0
	}
a0:
	aa = bT
e:
	if aa == 0 {
		an = c
		ao = am
		goto i
	}
	g = c
	A = am
d:
	if g == 0 {
		goto H
	}
	if uint32(g) < uint32(l3) {
		goto a1
	}
	if l3 != g {
		goto I
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = l3 - g
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = l2 + g
	ev = m.G2
	cf = 8
	c7 = base.I64_extend_i32_u(ev+cf) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c7 | base.I64_extend_i32_u(b+376)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c7 | base.I64_extend_i32_u(b+220)
	ew = m.G1
	Fn214(m, b+240, ew+300, b+cf)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn2357(m, b+520, aE, ch, l2, l3, aL&1)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if a3 != 2 {
		goto a2
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 2
a3:
	if cg == 0 {
		goto J
	}
	m.Env.Free(m, aE)
	a = m.M
J:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if eY == 0 {
		goto a4
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	m.Env.Free(m, eZ)
	a = m.M
a4:
	if l == f {
		goto K
	}
a5:
	m.Env.Free(m, d)
	a = m.M
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if a7 != 2 {
		goto a6
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+428))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	c3 = e1
	c4 = e0
	c5 = e3
	c6 = e2
	goto w
b:
	eu = m.G1
	Fn2784(m, l2, l3, D, C, eu+493672)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	b6 = 4
	b7 = b + 8 | b6
	b8 = 0
	er = m.G0
	b9 = 16
	B = er - b9
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = b8
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = 4294967296
	ca = 10
	cb = 1
	Fn255(m, B+b6, b8, ca, cb, cb)
	a = m.M
	fI = *(*int64)(unsafe.Add(a, uint32(B)+4))
	*(*int64)(unsafe.Add(a, uint32(b7))) = fI
	es = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cd = es + cc
	ce = m.G1
	fJ = *(*int64)(unsafe.Add(a, uint32(ce)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(cd))) = fJ
	et = int32(*(*uint16)(unsafe.Add(a, uint32(ce)+uint32(_consts[54]))))
	*(*uint16)(unsafe.Add(a, uint32(cd)+8)) = uint16(et)
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = cc + ca
	m.G0 = B + b9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn2345(m, b+424, b+8, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 2
	goto J
aU:
	if !(2048 <= uint32(n)) {
		aW = 2
		goto G
	}
	if uint32(n) < 65536 {
		goto a7
	}
	bR = 4
a8:
	aW = bR
	goto G
a7:
	bR = 3
	goto a8
i:
	if Z == r {
		g = an
		A = ao
		goto d
	}
	v = Z
	e = an
	bV = aX
	w = ao
	ap = al
a9:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if -1 < aq {
		goto ba
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	bW = d3 & 63
	aY = aq & 31
	if 4294967263 < uint32(aq) {
		goto bb
	}
	ar = v + 2
	z = aY<<6 | bW
M:
	if 128 <= uint32(z) {
		goto bc
	}
	as = ar
	at = z
	aB = 1
t:
	aZ = aB + bV
	switch at + -35 {
	case 0, 12, 28:
		g = e
		A = w
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		au = e
		av = w
		aD = ap
		goto j
	case 9:
		goto bd
	default:
	}
	if at != 92 {
		au = e
		av = w
		aD = ap
		goto j
	}
	switch K + -2 {
	case 0:
		goto be
	case 1:
		goto bf
	case 2:
		goto bg
	case 3:
		goto bh
	default:
		b1 = 0
	}
bi:
	ab = b1
f:
	if ab == 0 {
		au = e
		av = w
		aD = ap
		goto j
	}
	g = e
	A = w
	goto d
aV:
	o = aX + -1
	if o == c {
		goto L
	}
	if uint32(o) < uint32(c) {
		C = o
		D = c
		goto b
	}
	if uint32(l3) < uint32(o) {
		C = o
		D = c
		goto b
	}
	if c == l3 {
		goto N
	}
	if c == 0 {
		goto bj
	}
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(l2+c))))
	if d1 < -64 {
		C = o
		D = c
		goto b
	}
bj:
	if o == l3 {
		goto N
	}
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(l2+o))))
	if d2 < -64 {
		C = o
		D = c
		goto b
	}
N:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = o - c
	*(*int32)(unsafe.Add(a, uint32(al))) = l2 + c
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bU
	an = aX
	ao = bU
	goto i
bk:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)))
	bT = base.B2i32(d0 == 1701603686)
	goto a0
aX:
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	bS = d + 2
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if (dW^29559|(dX^115))&65535 != 0 {
		goto bl
	}
	aa = 1
	goto e
aW:
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	aa = base.B2i32(dV == 29559)
	goto e
aZ:
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aa = base.B2i32(dT^1886680168|(dU^115) == 0)
	goto e
aY:
	dS = *(*int32)(unsafe.Add(a, uint32(d)))
	if dS != 1886680168 {
		goto bk
	}
	aa = 1
	goto e
bl:
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	aa = base.B2i32((dY^29798|(dZ^112))&65535 == 0)
	goto e
bm:
	g = au
	A = av
	goto d
bb:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	bY = bW<<6 | d4&63
	if 4294967280 <= uint32(aq) {
		goto bn
	}
	ar = v + 3
	z = bY | aY<<12
	goto M
ba:
	bX = 1
	as = v + bX
	at = aq & 255
	aB = bX
	goto t
bn:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	ar = v + 4
	z = bY<<6 | d5&63 | aY<<18&1835008
	goto M
bc:
	if !(2048 <= uint32(z)) {
		as = ar
		at = z
		aB = 2
		goto t
	}
	if uint32(z) < 65536 {
		goto bo
	}
	bZ = 4
bp:
	as = ar
	at = z
	aB = bZ
	goto t
bo:
	bZ = 3
	goto bp
j:
	if as != r {
		v = as
		e = au
		bV = aZ
		w = av
		ap = aD
		goto a9
	}
	goto bm
bd:
	p = aZ + -1
	if p == e {
		goto L
	}
	if uint32(p) < uint32(e) {
		C = p
		D = e
		goto b
	}
	if uint32(l3) < uint32(p) {
		C = p
		D = e
		goto b
	}
	if e == l3 {
		goto O
	}
	if e == 0 {
		goto bq
	}
	ef = int32(*(*int8)(unsafe.Add(a, uint32(l2+e))))
	if ef <= -65 {
		C = p
		D = e
		goto b
	}
bq:
	if p == l3 {
		goto O
	}
	eg = int32(*(*int8)(unsafe.Add(a, uint32(l2+p))))
	if eg <= -65 {
		C = p
		D = e
		goto b
	}
O:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if w != eh {
		a2 = ap
		goto P
	}
	aC = b + 228
	ei = m.G0
	O = ei - 16
	m.G0 = O
	a0 = 4
	b2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	ej = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	b3 = b2 << 1
	if uint32(a0) < uint32(b3) {
		goto br
	}
	a1 = a0
bs:
	Fn2967(m, O+a0, b2, ej, a1, 4, 8)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if ek != 1 {
		goto bt
	}
	el = *(*int32)(unsafe.Add(a, uint32(O)+8))
	em = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn257(m, el, em)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	ee = *(*int32)(unsafe.Add(a, uint32(d)))
	b1 = base.B2i32(ee == 1701603686)
	goto bi
bf:
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	b0 = d + 2
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if (ea^29559|(eb^115))&65535 != 0 {
		goto bv
	}
	ab = 1
	goto f
be:
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	ab = base.B2i32(d9 == 29559)
	goto f
bh:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	ab = base.B2i32(d7^1886680168|(d8^115) == 0)
	goto f
bg:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d6 != 1886680168 {
		goto bu
	}
	ab = 1
	goto f
bv:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	ab = base.B2i32((ec^29798|(ed^112))&65535 == 0)
	goto f
P:
	b4 = a2 + w<<3
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = p - e
	*(*int32)(unsafe.Add(a, uint32(b4))) = l2 + e
	b5 = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b5
	au = aZ
	av = b5
	aD = a2
	goto j
bw:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+232))
	a2 = eo
	goto P
br:
	a1 = b3
	goto bs
bt:
	en = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(aC))) = a1
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = en
	m.G0 = O + 16
	goto bw
I:
	eq = m.G1
	Fn2784(m, l2, l3, g, l3, eq+493688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	ep = int32(*(*int8)(unsafe.Add(a, uint32(l2+g))))
	if -65 < ep {
		goto H
	}
	goto I
a2:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ci
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+556))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+548))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+540))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+532))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+524))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ci
	fP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fR
	ex = Fn2086(m, b+240, aE, ch, dt&1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(ex)
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(cj)
	fS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fU
	if A == cj {
		goto bx
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if ey != 0 {
		goto by
	}
	ck = 4
	cl = b + 376 | ck
	cm = 0
	ez = m.G0
	cn = 16
	E = ez - cn
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cm
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = 4294967296
	co = 10
	cp = 1
	Fn255(m, E+ck, cm, co, cp, cp)
	a = m.M
	fV = *(*int64)(unsafe.Add(a, uint32(E)+4))
	*(*int64)(unsafe.Add(a, uint32(cl))) = fV
	eA = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cr = eA + cq
	cs = m.G1
	fW = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(cr))) = fW
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(cs)+uint32(_consts[54]))))
	*(*uint16)(unsafe.Add(a, uint32(cr)+8)) = uint16(eB)
	*(*int32)(unsafe.Add(a, uint32(cl)+8)) = cq + co
	m.G0 = E + cn
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	Fn2345(m, b+424, b+376, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 2
Q:
	Fn2092(m, b+8)
	a = m.M
	goto a3
R:
	if cg == 0 {
		goto bz
	}
	m.Env.Free(m, aE)
	a = m.M
bz:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if eW == 0 {
		goto bA
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+232))
	m.Env.Free(m, eX)
	a = m.M
bA:
	if l == f {
		goto K
	}
	goto a5
u:
	switch P + -2 {
	case 0:
		goto bB
	case 1:
		goto bC
	case 2:
		goto bD
	case 3:
		goto bE
	default:
		cu = 0
	}
bF:
	Q = cu
g:
	if Q != 0 {
		goto bG
	}
	cv = 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cv
	eN = m.G1
	if Q != 0 {
		goto bI
	}
	cw = eN + 40958
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l2
	cx = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cx + A<<3
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = b + 219
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b + 312
	Fn2358(m, b+376, b+352)
	a = m.M
	fX = *(*int64)(unsafe.Add(a, uint32(b)+380))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fX
	eO = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eO
	cy = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if cy == -1 {
		goto bK
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = f1
	eP = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 2
	goto Q
bx:
	base.MemoryCopy(m, b+416, b+8, int32(92))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = -1
	goto R
by:
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if P == 0 {
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(P) < uint32(a4) {
		goto bL
	}
	if P == a4 {
		goto u
	}
bM:
	eD = m.G1
	Fn2784(m, j, a4, 0, P, eD+595832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	eC = int32(*(*int8)(unsafe.Add(a, uint32(j+P))))
	if -65 < eC {
		goto u
	}
	goto bM
bN:
	eM = *(*int32)(unsafe.Add(a, uint32(j)))
	cu = base.B2i32(eM == 1701603686)
	goto bF
bC:
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	ct = j + 2
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if (eI^29559|(eJ^115))&65535 != 0 {
		goto bO
	}
	Q = 1
	goto g
bB:
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	Q = base.B2i32(eH == 29559)
	goto g
bE:
	eF = *(*int32)(unsafe.Add(a, uint32(j)))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	Q = base.B2i32(eF^1886680168|(eG^115) == 0)
	goto g
bD:
	eE = *(*int32)(unsafe.Add(a, uint32(j)))
	if eE != 1886680168 {
		goto bN
	}
	Q = 1
	goto g
bO:
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	Q = base.B2i32((eK^29798|(eL^112))&65535 == 0)
	goto g
bG:
	cv = P
	goto bH
bI:
	cw = j
	goto bJ
bK:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f2
	cz = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cz
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	a5 = cz * 72
	a6 = eQ
bP:
	if a5 == 0 {
		goto bQ
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(a6+52))))
	if eR != 0 {
		a5 = a5 + -72
		a6 = a6 + 72
		goto bP
	}
	cA = 4
	cB = b + 376 | cA
	cC = 0
	eS = m.G0
	cD = 16
	F = eS - cD
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cC
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = 4294967296
	cE = 10
	cF = 1
	Fn255(m, F+cA, cC, cE, cF, cF)
	a = m.M
	f3 = *(*int64)(unsafe.Add(a, uint32(F)+4))
	*(*int64)(unsafe.Add(a, uint32(cB))) = f3
	eT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cH = eT + cG
	cI = m.G1
	f4 = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(cH))) = f4
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(cI)+uint32(_consts[54]))))
	*(*uint16)(unsafe.Add(a, uint32(cH)+8)) = uint16(eU)
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = cG + cE
	m.G0 = F + cD
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	Fn2345(m, b+424, b+376, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 2
	Fn2091(m, b+320)
	a = m.M
	goto Q
bQ:
	base.MemoryCopy(m, b+416, b+8, int32(92))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = eV
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+508)) = f5
	goto R
a6:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+436))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+432))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+428))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+424))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	base.MemoryCopy(m, b+136, b+440, int32(80))
	if a7 == -1 {
		bf = cJ
		bg = aw
		bh = cL
		bi = cK
		goto k
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dm
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if e5 == -1 {
		goto bR
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ac == 0 {
		goto S
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(ac) < uint32(a8) {
		goto bS
	}
	if ac != a8 {
		goto T
	}
S:
	e8 = Fn606(m, l1+8, aw, ac)
	a = m.M
	if e8 == 0 {
		goto bT
	}
bR:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+113)))
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if fa == -1 {
		goto bU
	}
	cM = l1 + 84
bV:
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+108)))
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+110)))
	fd = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if fd == -1 {
		goto bW
	}
	cN = l1 + 96
bX:
	Fn2094(m, b+520, b+8, e9, cM, fb, fc, cN)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if fe != -1 {
		goto bY
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 253 < uint32((ff+-1)&255) {
		goto bZ
	}
	fg = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(fg)
bZ:
	base.MemoryCopy(m, b+416, b+8, int32(104))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if fh == 2 {
		goto b0
	}
	cO = m.G1
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[55]))))
	if fi != 3 {
		goto b1
	}
	cS = cO + 513064
b2:
	fr = *(*int32)(unsafe.Add(a, uint32(cS)))
	fs = m.G8
	Fn222(m, b+136, fs, fr)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ft != 0 {
		goto b3
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+140))
	base.MemoryCopy(m, cT+8, b+416, int32(104))
	cU = cT
b4:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cU
	goto a
b5:
	fw = m.G1
	Fn225(m, b+144, fw+40634, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+420))
	cU = fv
	goto b4
b1:
	fn = m.G0
	cR = 16
	ad = fn - cR
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = 0
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aF + 514036
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aF + 67804
	fo = m.G2
	Fn196(m, b+136, aF+513024, fo+2, aF+40634, 12, ad+4)
	a = m.M
	m.G0 = ad + cR
	fp = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if fp != 0 {
		goto b5
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cS = fq
	goto b2
bY:
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto b7
	}
	ba = Fn252(m, l3, 1)
	a = m.M
	if ba == 0 {
		goto b6
	}
	if l3 == 0 {
		goto ca
	}
	base.MemoryCopy(m, ba, l2, l3)
ca:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = gb
	fm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fm != 2 {
		goto cb
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cP {
		goto a
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = cQ
	if cQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	goto a
bT:
	fj = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	fk = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	Fn1289(m, b+416, fj, fk)
	a = m.M
	k = m.Env.Malloc(m, int32(72))
	a = m.M
	if k == 0 {
		goto b9
	}
	a9 = Fn252(m, l3, 1)
	a = m.M
	if a9 == 0 {
		goto b8
	}
	if l3 == 0 {
		goto cc
	}
	base.MemoryCopy(m, a9, l2, l3)
cc:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -2147483548
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(k))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 0
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = f6
	fl = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = fl
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	Fn2095(m, b+8)
	a = m.M
	goto a
T:
	e7 = m.G1
	Fn2784(m, aw, a8, 0, ac, e7+595832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	e6 = int32(*(*int8)(unsafe.Add(a, uint32(aw+ac))))
	if -65 < e6 {
		goto S
	}
	goto T
bU:
	cM = 0
	goto bV
bW:
	cN = 0
	goto bX
cb:
	Fn2095(m, b+8)
	a = m.M
	goto a
b3:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gf
	Fn2095(m, b+416)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gg = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gn
	fu = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fu
	goto a
cd:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+600))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+604))
	aH = fD + c0
	aI = m.G1
	gp = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(aH))) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(aH)+16)) = gr
	fE = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(aH)+23)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = c0 + 27
	x = m.Env.Malloc(m, int32(72))
	a = m.M
	if x == 0 {
		goto ce
	}
	be = m.Env.Malloc(m, l3)
	a = m.M
	if be == 0 {
		goto cf
	}
	if l3 == 0 {
		goto cg
	}
	base.MemoryCopy(m, be, l2, l3)
cg:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(x))) = -2147483643
	gs = *(*int64)(unsafe.Add(a, uint32(b)+596))
	*(*int64)(unsafe.Add(a, uint32(x)+20)) = gs
	fF = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = fF
	aJ = x
	goto x
W:
	bc = cZ
	goto X
Y:
	bd = cY
	goto Z
aa:
	fC = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bd
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = fC
	m.G0 = R + 16
	goto cd
cf:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2734(m *base.Module, l0 int32) {
	m.Env.Free(m, l0)
	return
}
func Fn3159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f0, K, c0, c1, N, ar, c2, aR, c3, J, bp, f1, f2, c4, aG, c5 int32
	var O, c6, c7, aE, f3, aS, c8, f4, as, bq, c9, br, da, f5, db, bs int32
	var bt, f6, f7, f8, f9, ga, gb, aT, bu, dc, dd, de, df, bv, dg, dh int32
	var gc, aU, gd, ge, di, bw, gf, gg, gh, aV, gi, gj, bx, dj, gk, gl int32
	var aW, z, dk, by, L, bz, dl, aX, gm, dm, gn, p, dn, C, gp, bA int32
	var gq, gr, gs, gt, bB, bC, gu, gv, at, bD, do, gw, dp, bE, gx, gy int32
	var gz, gA, bF, dq, bG, dr, ds, aY, aZ, bH, bI, aH, gB, gC, dt, bJ int32
	var du, dv, e, dw, c, a0, f, gD, dx, dy, dz, dA, gE, E, gF, gG int32
	var gH, dB, R, gI, gJ, gK, dC, gL, gM, gN, gO, gP, bK, aI, gQ, dD int32
	var gR, gS, dE, bL, gT, dF, A, gU, bM, gV, gW, gX, dG, S, gY, gZ int32
	var g0, dH, g1, g2, g3, dI, T, g4, g5, g6, bN, g7, g8, dJ, g9, ha int32
	var hb, hc, hd, he, hf, hg, dK, U, hh, hi, bO, hj, hk, dL, hl, hm int32
	var hn, bP, ho, hp, hq, hr, hs, dM, V, ht, hu, hv, hw, hx, hy, hz int32
	var bQ, hA, hB, hC, dN, hD, hE, bR, hF, hG, hH, hI, hJ, hK, dO, hL int32
	var hM, bS, hN, hO, hP, hQ, hR, hS, hT, hU, F, bT, P, aJ, a1, bU int32
	var dP, dQ, hV, hW, hX, bV, dR, dS, hY, dT, hZ, h0, h1, dU, h2, h3 int32
	var au, bW, h4, h5, h6, h7, dV, W, h8, h9, ia, ib, ic, id, dW, X int32
	var ie, ig, dX, bX, ih, dY, a2, bY, ii, ij, av, bZ, dZ, b0, d0, ik int32
	var d1, b1, b2, il, im, in, io, ip, aK, b3, d2, d3, b4, d4, b5, d5 int32
	var b6, iq, b7, d6, d7, a3, H, aL, d8, ir, d9, a4, is, it, b8, iu int32
	var ea, a5, eb, b9, ec, iv, iw, ix, aw, ca, ed, iy, ee, cb, iz, iA int32
	var iB, iC, iD, cc, cd, ce, ef, iE, iF, iG, iH, ax, cf, eg, iI, eh int32
	var cg, iJ, iK, iL, iM, ei, ej, ch, iN, iO, iP, ek, Y, iQ, iR, iS int32
	var iT, el, Z, iU, iV, iW, iX, em, aa, iY, iZ, i0, i1, en, ab, i2 int32
	var i3, q, u, r, v, i4, eo, ci, ep, eq, er, i5, i6, es, ac, i7 int32
	var i8, i9, ja, et, ad, jb, jc, h, k, eu, ev, ew, jd, je, jf, jg int32
	var cj, ck, jh, ji, ay, cl, ex, jj, ey, cm, jk, jl, jm, jn, cn, ez int32
	var a6, co, i, cp, D, eA, a7, a8, a9, ba, aM, jo, jp, eB, cq, eC int32
	var eD, eE, b, d, bb, g, jq, cr, eF, eG, eH, jr, y, js, jt, ju int32
	var eI, ae, jv, jw, jx, eJ, jy, jz, jA, jB, jC, eK, cs, az, jD, jE int32
	var jF, eL, ct, jG, eM, B, jH, aN, jI, jJ, jK, eN, af, jL, jM, jN int32
	var bc, jO, jP, jQ, eO, ag, jR, jS, jT, cu, jU, jV, bd, jW, jX, jY int32
	var jZ, j0, j1, j2, j3, eP, ah, j4, j5, cv, j6, j7, be, j8, j9, ka int32
	var bf, kb, kc, kd, ke, kf, eQ, ai, kg, kh, ki, kj, eR, eS, kk, bg int32
	var kl, cw, km, eT, kn, ko, cx, kp, kq, kr, ks, kt, ku, bh, kv, kw int32
	var bi, kx, ky, kz, kA, kB, kC, kD, kE, G, cy, Q, aO, bj, cz, eU int32
	var eV, kF, kG, kH, cA, eW, eX, kI, eY, kJ, kK, kL, eZ, kM, kN, aA int32
	var bk, kO, kP, kQ, kR, e0, aj, kS, kT, kU, kV, kW, kX, e1, ak, kY int32
	var kZ, e2, cB, k0, e3, bl, cC, k1, k2, aB, cD, e4, cE, e5, k3, e6 int32
	var cF, cG, k4, k5, k6, k7, k8, aP, cH, e7, e8, cI, e9, cJ, fa, cK int32
	var k9, cL, fb, fc, bm, I, aQ, fd, la, fe, bn, lb, lc, cM, ld, ff int32
	var bo, fg, cN, fh, le, lf, lg, aC, cO, fi, lh, fj, cP, li, lj, lk int32
	var ll, lm, cQ, cR, cS, fk, ln, lo, lp, lq, aD, cT, fl, lr, fm, cU int32
	var ls, lt, lu, lv, fn, fo, cV, lw, lx, ly, lz, fp, al, lA, lB, lC int32
	var lD, fq, am, lE, lF, lG, lH, fr, an, lI, lJ, lK, lL, fs, ao, lM int32
	var lN, s, w, t, x, lO, ft, cW, fu, fv, fw, lP, lQ, fx, ap, lR int32
	var lS, lT, lU, fy, aq, lV, lW, l, n, j, o, cX, cY, cZ, aF int32
	var lX, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int64
	var fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int64
	f0 = m.G0
	K = f0 - 256
	m.G0 = K
	if l5 == 0 {
		goto k
	}
	c0 = l5 << 2
	if c0 == 0 {
		goto k
	}
	base.MemoryFill(m, l4, int32(0), c0)
k:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = c1
	N = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	c2 = N - ar
	if uint32(N) < uint32(c2) {
		goto F
	}
	aR = c2
G:
	c3 = aR + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = c3
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	lX = int64(*(*uint32)(unsafe.Add(a, uint32(J)+336)))
	fz = lX * base.I64_extend_i32_u(c3)
	if base.I32_wrap_i64(int64(uint64(fz)>>32)) != 0 {
		goto H
	}
	bp = base.I32_wrap_i64(fz)
	f1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f2 != 0 {
		goto I
	}
	c4 = 2097152
J:
	if uint32(c4) < uint32(bp) {
		goto K
	}
	aG = int32(uint32(bp)>>5) + base.B2i32(bp&31 != 0)
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(c5) < uint32(aG) {
		O = c5
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = aG
	O = aG
L:
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if O == 0 {
		goto l
	}
	c7 = O << 2
	if c7 == 0 {
		goto l
	}
	base.MemoryFill(m, c6, int32(0), c7)
l:
	if uint32(aG) <= uint32(O) {
		dh = O
		goto m
	}
	aE = aG - O
	f3 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(aE) <= uint32(f3-O) {
		aT = O
		bu = c6
		goto n
	}
	aS = l2 + 12
	c8 = 4
	f4 = m.G0
	as = f4 - 16
	m.G0 = as
	bq = aE + O
	if uint32(aE) <= uint32(bq) {
		goto M
	}
	c9 = 0
	Fn257(m, c9, c9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aR = c1
	goto G
e:
	m.G0 = aF + 256
	return
j:
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	jh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ck != jh {
		goto o
	}
	ji = m.G0
	ay = ji - 16
	m.G0 = ay
	cl = 4
	ex = *(*int32)(unsafe.Add(a, uint32(l2)))
	jj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ey = ex << 1
	if uint32(cl) < uint32(ey) {
		goto N
	}
	cm = cl
O:
	Fn3157(m, ay+cl, ex, jj, cm, 4, 12)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if jk != 1 {
		goto P
	}
	jl = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	jm = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	Fn257(m, jl, jm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	jg = *(*int32)(unsafe.Add(a, uint32(J+304)))
	cj = jg
	goto j
R:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	aF = K
	goto e
S:
	ew = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(J)+348))
	if uint32(ew) < uint32(jd) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	aF = K
	goto e
U:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bw = *(*int32)(unsafe.Add(a, uint32(J)+304))
	gf = *(*int32)(unsafe.Add(a, uint32(J)+308))
	if bw == gf {
		cj = bw
		goto j
	}
	gg = m.G1
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if gh == 255 {
		goto W
	}
	aV = l1 + 8
X:
	gi = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(aV)))
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(N) < uint32(bx) {
		goto Y
	}
	dj = bx
Z:
	gk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+12)))
	aW = l0
	z = l2
	dk = l4
	by = l5
	L = K
	bz = N
	dl = ar
	aX = J
	gm = bw
	dm = gi
	gn = gj
	p = bx
	dn = dj
	C = gk
	gp = base.B2i32(gl&255 == 2)
	bA = ar
aa:
	if gp != 0 {
		bB = bA
		goto ab
	}
	gq = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(dm)+20))
	m.T0[gr].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, L, gn+(gq+-1)&-8+8, C, p, bA, bz)
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(L)))
	if gs == 0 {
		ev = L
		goto p
	}
	gt = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bB = gt
ab:
	bC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(z)))
	if bC != gu {
		goto q
	}
	gv = m.G0
	at = gv - 16
	m.G0 = at
	bD = 4
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	gw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dp = do << 1
	if uint32(bD) < uint32(dp) {
		goto ac
	}
	bE = bD
ad:
	Fn3157(m, at+bD, do, gw, bE, 4, 12)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if gx != 1 {
		goto ae
	}
	gy = *(*int32)(unsafe.Add(a, uint32(at)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(at)+12))
	Fn257(m, gy, gz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = di
	aF = K
	goto e
H:
	ge = Fn3160(m, aR)
	a = m.M
	di = ge
	goto r
K:
	aU = m.Env.Malloc(m, int32(12))
	a = m.M
	if aU == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aR
	gd = 2
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(gd)
	di = aU
	goto r
I:
	c4 = f1 << 3
	goto J
m:
	if uint32(N) < uint32(ar) {
		goto R
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch gc {
	default:
		goto V
	case 1:
		goto Q
	case 2:
		goto S
	}
n:
	dc = 2
	dd = bu + aT<<(uint(dc)%32)
	if uint32(aE) < uint32(dc) {
		bv = aT
		dg = dd
		goto af
	}
	de = aE<<2 + -4
	if de == 0 {
		goto ag
	}
	base.MemoryFill(m, dd, int32(0), de)
ag:
	df = aT + aE
	bv = df + -1
	dg = bu + df<<2 + -4
af:
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = bv + 1
	dh = bv
	goto m
ah:
	ga = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	aT = gb
	bu = ga
	goto n
M:
	br = 4
	da = *(*int32)(unsafe.Add(a, uint32(aS)))
	f5 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	db = da << 1
	if uint32(bq) < uint32(db) {
		goto ai
	}
	bs = bq
aj:
	if uint32(bs) < uint32(br) {
		goto ak
	}
	bt = bs
al:
	Fn3157(m, as+br, da, f5, bt, c8, c8)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if f6 != 1 {
		goto am
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	Fn257(m, f7, f8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bs = db
	goto aj
ak:
	bt = br
	goto al
am:
	f9 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bt
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = f9
	m.G0 = as + 16
	goto ah
W:
	aV = gg + 207252
	goto X
Y:
	dj = N
	goto Z
p:
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aF = ev
	goto e
an:
	ev = L
	goto p
q:
	bF = bC + 1
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bF
	dq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bG = dq + bC*12
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = gm
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(bG))) = dr
	if bF == dr {
		goto ao
	}
	ds = bF
	aY = dq
ap:
	aZ = ds + -1
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aZ
	bH = aY + aZ*12
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(bH)))
	if gB != 1 {
		goto aq
	}
	if uint32(by) <= uint32(aH) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(dk+aH<<2))) = bI
	h = aZ
	k = aY
a:
	if h != 0 {
		ds = h
		aY = k
		goto ap
	}
ao:
	eu = bB + 1
	if uint32(eu) <= uint32(bz) {
		bA = eu
		goto aa
	}
	goto an
ac:
	bE = dp
	goto ad
ae:
	gA = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = bE
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = gA
	m.G0 = at + 16
	goto q
ar:
	i9 = m.G1
	ja = m.G0
	et = 32
	ad = ja - et
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aH
	jb = m.G2
	fM = base.I64_extend_i32_u(jb+et) << 32
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = fM | base.I64_extend_i32_u(ad+8)
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = fM | base.I64_extend_i32_u(ad+12)
	jc = m.G1
	Fn217(m, jc+1375, ad+16, i9+529848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	gC = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dt = gC*aH + (bI - dl)
	bJ = int32(uint32(dt) >> 5)
	du = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if uint32(du) <= uint32(bJ) {
		eq = bJ
		er = du
		goto as
	}
	dv = bJ
	e = bI
	dw = dt
	c = aZ
	a0 = aH
	f = aY
at:
	gD = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dx = gD + dv<<2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = int32(1) << (uint(dw) % 32)
	if dy&dz != 0 {
		h = c
		k = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = int32(int64(dy) | int64(dz))
	dA = *(*int32)(unsafe.Add(a, uint32(aX)+336))
	if uint32(dA) <= uint32(a0) {
		goto au
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aX)+332))
	E = gE + a0*20
	gF = *(*int32)(unsafe.Add(a, uint32(E)))
	switch gF {
	default:
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	case 4:
		goto ay
	case 5:
		goto az
	case 6:
		goto aA
	case 7:
		h = c
		k = f
		goto a
	case 8:
		goto aB
	}
	if uint32(dn) <= uint32(e) {
		h = c
		k = f
		goto a
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(C+e))))
	if uint32(dC) < uint32(gK) {
		h = c
		k = f
		goto a
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if uint32(gL) < uint32(dC) {
		h = c
		k = f
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(E)+4))
	q = e + 1
	u = c
	r = gM
	v = f
c:
	i4 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	eo = i4*r + (q - dl)
	ci = int32(uint32(eo) >> 5)
	ep = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if uint32(ci) < uint32(ep) {
		dv = ci
		e = q
		dw = eo
		c = u
		a0 = r
		f = v
		goto at
	}
	eq = ci
	er = ep
as:
	i5 = m.G1
	i6 = m.G0
	es = 32
	ac = i6 - es
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = er
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = eq
	i7 = m.G2
	fL = base.I64_extend_i32_u(i7+es) << 32
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = fL | base.I64_extend_i32_u(ac+8)
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = fL | base.I64_extend_i32_u(ac+12)
	i8 = m.G1
	Fn217(m, i8+1375, ac+16, i5+530824)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	i0 = m.G1
	i1 = m.G0
	en = 32
	ab = i1 - en
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = dE
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bL
	i2 = m.G2
	fK = base.I64_extend_i32_u(i2+en) << 32
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = fK | base.I64_extend_i32_u(ab+8)
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = fK | base.I64_extend_i32_u(ab+12)
	i3 = m.G1
	Fn217(m, i3+1375, ab+16, i0+530712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	iW = m.G1
	iX = m.G0
	em = 32
	aa = iX - em
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bS
	iY = m.G2
	fJ = base.I64_extend_i32_u(iY+em) << 32
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = fJ | base.I64_extend_i32_u(aa+8)
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = fJ | base.I64_extend_i32_u(aa+12)
	iZ = m.G1
	Fn217(m, iZ+1375, aa+16, iW+529144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	iS = m.G1
	iT = m.G0
	el = 32
	Z = iT - el
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bR
	iU = m.G2
	fI = base.I64_extend_i32_u(iU+el) << 32
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = fI | base.I64_extend_i32_u(Z+8)
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = fI | base.I64_extend_i32_u(Z+12)
	iV = m.G1
	Fn217(m, iV+1375, Z+16, iS+529096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	iO = m.G1
	iP = m.G0
	ek = 32
	Y = iP - ek
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bQ
	iQ = m.G2
	fH = base.I64_extend_i32_u(iQ+ek) << 32
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = fH | base.I64_extend_i32_u(Y+8)
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = fH | base.I64_extend_i32_u(Y+12)
	iR = m.G1
	Fn217(m, iR+1375, Y+16, iO+529112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(aW))) = 1
	iN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = iN
	aF = L
	goto e
aG:
	if e == p {
		q = p
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
az:
	iE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(z)))
	if c != iG {
		goto s
	}
	iH = m.G0
	ax = iH - 16
	m.G0 = ax
	cf = 4
	eg = *(*int32)(unsafe.Add(a, uint32(z)))
	iI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eh = eg << 1
	if uint32(cf) < uint32(eh) {
		goto aH
	}
	cg = cf
aI:
	Fn3157(m, ax+cf, eg, iI, cg, 4, 12)
	a = m.M
	iJ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if iJ != 1 {
		goto aJ
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	Fn257(m, iK, iL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	eb = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if uint32(by) <= uint32(b9) {
		q = e
		u = c
		r = eb
		v = f
		goto c
	}
	ec = dk + b9<<2
	iv = *(*int32)(unsafe.Add(a, uint32(ec)))
	iw = *(*int32)(unsafe.Add(a, uint32(z)))
	if c != iw {
		cc = f
		goto t
	}
	ix = m.G0
	aw = ix - 16
	m.G0 = aw
	ca = 4
	ed = *(*int32)(unsafe.Add(a, uint32(z)))
	iy = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ee = ed << 1
	if uint32(ca) < uint32(ee) {
		goto aK
	}
	cb = ca
aL:
	Fn3157(m, aw+ca, ed, iy, cb, 4, 12)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if iz != 1 {
		goto aM
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	iB = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	Fn257(m, iA, iB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	dX = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if dX == 0 {
		h = c
		k = f
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(bX)))
	dY = 2
	a2 = dX << (uint(dY) % 32)
	bY = int32(uint32(a2+-4) >> (uint(dY) % 32))
	ii = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bY) <= uint32(ii-c) {
		aK = c
		goto u
	}
	ij = m.G0
	av = ij - 16
	m.G0 = av
	bZ = bY + c
	if uint32(bY) <= uint32(bZ) {
		goto aN
	}
	dZ = 0
	Fn257(m, dZ, dZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	A = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	switch base.I32_ctz(gU) {
	default:
	case 1:
		goto aG
	case 2:
		goto aO
	case 3:
		goto aP
	case 4:
		goto aQ
	case 5:
		goto aR
	case 6:
		goto aS
	case 7:
		goto aT
	case 8:
		goto aU
	case 9:
		goto aV
	case 10:
		goto aW
	case 11:
		goto aX
	case 12:
		goto aY
	case 13:
		goto aZ
	case 14:
		goto a0
	case 15:
		goto a1
	case 16:
		goto a2
	case 17:
		goto a3
	}
	if e != 0 {
		h = c
		k = f
		goto a
	}
	q = 0
	u = c
	r = A
	v = f
	goto c
aw:
	if uint32(bz) <= uint32(e) {
		h = c
		k = f
		goto a
	}
	if uint32(p) <= uint32(e) {
		h = c
		k = f
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(E+8)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(C+e))))
	if uint32(dE) <= uint32(bL) {
		goto aC
	}
	gT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(gT+bL<<2)))
	if dF == 0 {
		h = c
		k = f
		goto a
	}
	q = e + 1
	u = c
	r = dF
	v = f
	goto c
av:
	if uint32(dn) <= uint32(e) {
		h = c
		k = f
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(E+8)))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(C+e))))
	bK = gO << 3
	aI = gN + 5
a4:
	if bK == 0 {
		h = c
		k = f
		goto a
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+-1))))
	dD = gP & 255
	if uint32(dD) < uint32(gQ) {
		h = c
		k = f
		goto a
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if uint32(gR) < uint32(dD) {
		bK = bK + -8
		aI = aI + 8
		goto a4
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aI+-5)))
	q = e + 1
	u = c
	r = gS
	v = f
	goto c
au:
	gG = m.G1
	gH = m.G0
	dB = 32
	R = gH - dB
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = dA
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = a0
	gI = m.G2
	fA = base.I64_extend_i32_u(gI+dB) << 32
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = fA | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = fA | base.I64_extend_i32_u(R+12)
	gJ = m.G1
	Fn217(m, gJ+1375, R+16, gG+528584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	if dJ&1 == 0 {
		h = c
		k = f
		goto a
	}
	q = e
	u = c
	r = A
	v = f
	goto c
a6:
	if uint32(p) <= uint32(e) {
		goto a7
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(C+e))))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+352)))
	if ia == ib {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
a8:
	bW = e + -1
	if uint32(p) <= uint32(bW) {
		goto a9
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(C+bW))))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+352)))
	if h4 == h5 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
a3:
	hU = m.G0
	F = hU - 32
	m.G0 = F
	if uint32(p) <= uint32(e) {
		goto h
	}
	bT = C + e
	P = int32(*(*int8)(unsafe.Add(a, uint32(bT))))
	if P <= -1 {
		goto ba
	}
	dU = P & 255
bb:
	h2 = Fn3155(m, dU)
	a = m.M
	au = h2&255 ^ 1
f:
	m.G0 = F + 32
	if au&255 != 0 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
a2:
	hT = Fn3151(m, C, p, e)
	a = m.M
	if hT&255 != 0 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
a1:
	if uint32(p) <= uint32(e) {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	hQ = m.G1
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(C+e))))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(hQ+206968+hR))))
	if hS == 0 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
a0:
	if e != 0 {
		goto bc
	}
	q = 0
	u = c
	r = A
	v = f
	goto c
aZ:
	hM = Fn3150(m, C, p, e)
	a = m.M
	if hM&255 != 0 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
aY:
	hL = Fn3149(m, C, p, e)
	a = m.M
	if hL&255 != 0 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
aX:
	if e == 0 {
		h = c
		k = f
		goto a
	}
	bR = e + -1
	if uint32(p) <= uint32(bR) {
		goto aE
	}
	hF = m.G1
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(C+bR))))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(hF+206968+hG))))
	if uint32(p) <= uint32(e) {
		dO = 1
		goto bd
	}
	hI = m.G1
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(C+e))))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(hI+206968+hJ))))
	dO = hK ^ 1
bd:
	if hH&1 == 0 {
		h = c
		k = f
		goto a
	}
	if dO&1 != 0 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
aW:
	if e != 0 {
		goto be
	}
	if p == 0 {
		h = c
		k = f
		goto a
	}
	hx = m.G1
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	base.MemoryCopy(m, L, hx+206968, int32(256))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(L+hy))))
	if hz == 0 {
		h = c
		k = f
		goto a
	}
	q = 0
	u = c
	r = A
	v = f
	goto c
aV:
	hw = Fn3148(m, C, p, e)
	a = m.M
	if hw&255 != 0 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
aU:
	hv = Fn3147(m, C, p, e)
	a = m.M
	if hv&255 != 0 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
aT:
	if e == 0 {
		goto bf
	}
	bO = e + -1
	if uint32(p) <= uint32(bO) {
		goto bg
	}
	hj = m.G1
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(C+bO))))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(hj+206968+hk))))
	if uint32(p) <= uint32(e) {
		goto bh
	}
	hl = m.G1
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(C+e))))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(hl+206968+hm))))
	if dL&255 == hn {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
aS:
	if e == 0 {
		goto bi
	}
	bN = e + -1
	if uint32(p) <= uint32(bN) {
		goto bj
	}
	g7 = m.G1
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(C+bN))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(g7+206968+g8))))
	if uint32(p) <= uint32(e) {
		goto a5
	}
	g9 = m.G1
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(C+e))))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(g9+206968+ha))))
	if dJ&255 != hb {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
aR:
	if e != p {
		goto bk
	}
	q = p
	u = c
	r = A
	v = f
	goto c
aQ:
	if e != 0 {
		goto bl
	}
	q = 0
	u = c
	r = A
	v = f
	goto c
aP:
	if e != p {
		goto a6
	}
	q = p
	u = c
	r = A
	v = f
	goto c
aO:
	if e != 0 {
		goto a8
	}
	q = 0
	u = c
	r = A
	v = f
	goto c
bl:
	bM = e + -1
	if uint32(p) <= uint32(bM) {
		goto bm
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(C+bM))))
	switch gV + -10 {
	case 0:
		q = e
		u = c
		r = A
		v = f
		goto c
	default:
		h = c
		k = f
		goto a
	case 3:
	}
	if uint32(p) <= uint32(e) {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(C+e))))
	if g0 != 10 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
bm:
	gW = m.G1
	gX = m.G0
	dG = 32
	S = gX - dG
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bM
	gY = m.G2
	fB = base.I64_extend_i32_u(gY+dG) << 32
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = fB | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = fB | base.I64_extend_i32_u(S+12)
	gZ = m.G1
	Fn217(m, gZ+1375, S+16, gW+529016)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	if uint32(p) <= uint32(e) {
		goto bn
	}
	dH = C + e
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	switch g1 + -10 {
	case 0:
	default:
		h = c
		k = f
		goto a
	case 3:
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	if e != 0 {
		goto bo
	}
	q = 0
	u = c
	r = A
	v = f
	goto c
bn:
	g2 = m.G1
	g3 = m.G0
	dI = 32
	T = g3 - dI
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = e
	g4 = m.G2
	fC = base.I64_extend_i32_u(g4+dI) << 32
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = fC | base.I64_extend_i32_u(T+8)
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = fC | base.I64_extend_i32_u(T+12)
	g5 = m.G1
	Fn217(m, g5+1375, T+16, g2+529000)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(dH+-1))))
	if g6 != 13 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
bj:
	hf = m.G1
	hg = m.G0
	dK = 32
	U = hg - dK
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bN
	hh = m.G2
	fD = base.I64_extend_i32_u(hh+dK) << 32
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = fD | base.I64_extend_i32_u(U+8)
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = fD | base.I64_extend_i32_u(U+12)
	hi = m.G1
	Fn217(m, hi+1375, U+16, hf+529032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	if p == 0 {
		h = c
		k = f
		goto a
	}
	hc = m.G1
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(hc+206968+hd))))
	if he == 0 {
		h = c
		k = f
		goto a
	}
	q = 0
	u = c
	r = A
	v = f
	goto c
bh:
	if dL&1 == 0 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
bg:
	hr = m.G1
	hs = m.G0
	dM = 32
	V = hs - dM
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bO
	ht = m.G2
	fE = base.I64_extend_i32_u(ht+dM) << 32
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = fE | base.I64_extend_i32_u(V+8)
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = fE | base.I64_extend_i32_u(V+12)
	hu = m.G1
	Fn217(m, hu+1375, V+16, hr+529032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	bP = 0
	if p == bP {
		q = bP
		u = c
		r = A
		v = f
		goto c
	}
	ho = m.G1
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(ho+206968+hp))))
	if hq == 0 {
		q = bP
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
be:
	bQ = e + -1
	if uint32(p) <= uint32(bQ) {
		goto aF
	}
	if uint32(p) <= uint32(e) {
		h = c
		k = f
		goto a
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(C+e))))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(C+bQ))))
	hC = m.G1
	dN = hC + 206968
	base.MemoryCopy(m, L, dN, int32(256))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(dN+hB))))
	if hD != 0 {
		h = c
		k = f
		goto a
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(L+hA))))
	if hE&1 != 0 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
bc:
	bS = e + -1
	if uint32(p) <= uint32(bS) {
		goto aD
	}
	hN = m.G1
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(C+bS))))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(hN+206968+hO))))
	if hP == 0 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
h:
	au = 1
	goto f
bp:
	h3 = m.G1
	Fn247(m, h3+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	aJ = 0
	if uint32(P) < 4294967232 {
		au = aJ
		goto f
	}
	a1 = p - e
	if 4294967264 <= uint32(P) {
		goto bq
	}
	bU = 2
br:
	if uint32(bU) <= uint32(a1) {
		dQ = bU
		goto v
	}
	au = aJ
	goto f
v:
	Fn459(m, F+12, bT, dQ)
	a = m.M
	hV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if hV != 0 {
		au = aJ
		goto f
	}
	hW = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if hW == 0 {
		goto bs
	}
	if 4294967264 <= uint32(P) {
		goto bt
	}
	bV = 2
bu:
	if uint32(bV) <= uint32(a1) {
		dS = bV
		goto w
	}
	goto h
bv:
	if 4294967287 < uint32(P) {
		au = aJ
		goto f
	}
	dP = 4
	if uint32(a1) < uint32(dP) {
		au = aJ
		goto f
	}
	dQ = dP
	goto v
bq:
	if 4294967280 <= uint32(P) {
		goto bv
	}
	bU = 3
	goto br
w:
	Fn459(m, F+12, bT, dS)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if hY != 0 {
		goto h
	}
	dT = *(*int32)(unsafe.Add(a, uint32(F)+16))
	hZ = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = dT + hZ
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = dT
	Fn3156(m, F, F+24)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if h0 != 1 {
		goto bp
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dU = h1
	goto bb
bw:
	if 4294967287 < uint32(P) {
		goto h
	}
	dR = 4
	if uint32(a1) < uint32(dR) {
		goto h
	}
	dS = dR
	goto w
bt:
	if 4294967280 <= uint32(P) {
		goto bw
	}
	bV = 3
	goto bu
bs:
	hX = m.G1
	Fn247(m, hX+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	h6 = m.G1
	h7 = m.G0
	dV = 32
	W = h7 - dV
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bW
	h8 = m.G2
	fF = base.I64_extend_i32_u(h8+dV) << 32
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = fF | base.I64_extend_i32_u(W+8)
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = fF | base.I64_extend_i32_u(W+12)
	h9 = m.G1
	Fn217(m, h9+1375, W+16, h6+529064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	ic = m.G1
	id = m.G0
	dW = 32
	X = id - dW
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = e
	ie = m.G2
	fG = base.I64_extend_i32_u(ie+dW) << 32
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = fG | base.I64_extend_i32_u(X+8)
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = fG | base.I64_extend_i32_u(X+12)
	ig = m.G1
	Fn217(m, ig+1375, X+16, ic+529080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if a2 == 4 {
		a5 = aK
		goto x
	}
	d2 = bX + a2
	d3 = a2 + -8
	b4 = (int32(uint32(d3)>>2) + 1) & 3
	if b4 == 0 {
		d7 = d2
		a3 = aK
		goto bx
	}
	d4 = 12
	b5 = 0
	d5 = d2
by:
	b6 = d5 + -4
	iq = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = b3 + aK*d4 + b5
	*(*int32)(unsafe.Add(a, uint32(b7+8))) = e
	*(*int32)(unsafe.Add(a, uint32(b7+4))) = iq
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	d6 = b5 + 12
	if b4*d4 != d6 {
		b5 = d6
		d5 = b6
		goto by
	}
	d7 = b6
	a3 = aK + b4
bx:
	if uint32(d3) < 12 {
		a5 = a3
		goto x
	}
	H = b3 + a3*12
	aL = d7
	d8 = a3
bz:
	ir = *(*int32)(unsafe.Add(a, uint32(aL+-4)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = e
	d9 = 4
	*(*int32)(unsafe.Add(a, uint32(H+d9))) = ir
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	is = *(*int32)(unsafe.Add(a, uint32(aL+-8)))
	*(*int32)(unsafe.Add(a, uint32(H+20))) = e
	*(*int32)(unsafe.Add(a, uint32(H+16))) = is
	*(*int32)(unsafe.Add(a, uint32(H+12))) = a4
	it = *(*int32)(unsafe.Add(a, uint32(aL+-12)))
	*(*int32)(unsafe.Add(a, uint32(H+32))) = e
	*(*int32)(unsafe.Add(a, uint32(H+28))) = it
	*(*int32)(unsafe.Add(a, uint32(H+24))) = a4
	b8 = aL + -16
	iu = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(H+44))) = e
	*(*int32)(unsafe.Add(a, uint32(H+40))) = iu
	*(*int32)(unsafe.Add(a, uint32(H+36))) = a4
	ea = d8 + d9
	if b8 != bX+4 {
		H = H + 48
		aL = b8
		d8 = ea
		goto bz
	}
	a5 = ea
x:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = a5
	q = e
	u = a5
	r = ih
	v = b3
	goto c
bA:
	ip = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aK = ip
	goto u
aN:
	b0 = 4
	d0 = *(*int32)(unsafe.Add(a, uint32(z)))
	ik = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d1 = d0 << 1
	if uint32(bZ) < uint32(d1) {
		goto bB
	}
	b1 = bZ
bC:
	if uint32(b1) < uint32(b0) {
		goto bD
	}
	b2 = b1
bE:
	Fn3157(m, av+b0, d0, ik, b2, 4, 12)
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if il != 1 {
		goto bF
	}
	im = *(*int32)(unsafe.Add(a, uint32(av)+8))
	in = *(*int32)(unsafe.Add(a, uint32(av)+12))
	Fn257(m, im, in)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	b1 = d1
	goto bC
bD:
	b2 = b0
	goto bE
bF:
	io = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = b2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = io
	m.G0 = av + 16
	goto bA
t:
	cd = cc + c*12
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = iv
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = b9
	ce = 1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	*(*int32)(unsafe.Add(a, uint32(ec))) = e + ce
	ef = c + ce
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ef
	q = e
	u = ef
	r = eb
	v = cc
	goto c
bG:
	iD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cc = iD
	goto t
aK:
	cb = ee
	goto aL
aM:
	iC = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = cb
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = iC
	m.G0 = aw + 16
	goto bG
s:
	ei = c + 1
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ch = ej + c*12
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = iE
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	q = e
	u = ei
	r = iF
	v = ej
	goto c
aH:
	cg = eh
	goto aI
aJ:
	iM = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = cg
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = iM
	m.G0 = ax + 16
	goto s
T:
	je = *(*int32)(unsafe.Add(a, uint32(J)+344))
	jf = *(*int32)(unsafe.Add(a, uint32(je+ew<<2)))
	cj = jf
	goto j
o:
	cn = ck + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cn
	ez = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a6 = ez + ck*12
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = cj
	co = 0
	*(*int32)(unsafe.Add(a, uint32(a6))) = co
	if cn == co {
		cX = a6
		cY = dh
		cZ = co
		goto y
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(N) < uint32(i) {
		goto bH
	}
	cp = i
bI:
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eA = cn
	a7 = ez
bJ:
	a8 = eA + -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = a8
	a9 = a7 + a8*12
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(a9)))
	if jo != 1 {
		goto bK
	}
	if uint32(l5) <= uint32(aM) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l4+aM<<2))) = ba
	l = a9
	n = ba
	j = a8
	o = a7
b:
	if j != 0 {
		eA = j
		a7 = o
		goto bJ
	}
	cX = l
	cY = n
	cZ = 0
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(l0))) = cZ
	aF = K
	goto e
N:
	cm = ey
	goto O
P:
	jn = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cm
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = jn
	m.G0 = ay + 16
	goto o
bH:
	cp = N
	goto bI
bL:
	lT = m.G1
	lU = m.G0
	fy = 32
	aq = lU - fy
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = aM
	lV = m.G2
	fZ = base.I64_extend_i32_u(lV+fy) << 32
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = fZ | base.I64_extend_i32_u(aq+8)
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = fZ | base.I64_extend_i32_u(aq+12)
	lW = m.G1
	Fn217(m, lW+1375, aq+16, lT+529848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	jp = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	eB = jp*aM + (ba - ar)
	cq = int32(uint32(eB) >> 5)
	eC = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(eC) <= uint32(cq) {
		fv = cq
		fw = eC
		goto bM
	}
	eD = cq
	eE = eB
	b = ba
	d = a8
	bb = aM
	g = a7
bN:
	jq = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cr = jq + eD<<2
	eF = *(*int32)(unsafe.Add(a, uint32(cr)))
	eG = int32(1) << (uint(eE) % 32)
	if eF&eG != 0 {
		l = cr
		n = b
		j = d
		o = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = int32(int64(eF) | int64(eG))
	eH = *(*int32)(unsafe.Add(a, uint32(J)+336))
	if uint32(eH) <= uint32(bb) {
		goto bO
	}
	jr = *(*int32)(unsafe.Add(a, uint32(J)+332))
	y = jr + bb*20
	js = *(*int32)(unsafe.Add(a, uint32(y)))
	switch js {
	default:
	case 1:
		goto bP
	case 2:
		goto bQ
	case 3:
		goto bR
	case 4:
		goto bS
	case 5:
		goto bT
	case 6:
		goto bU
	case 7:
		l = y
		n = b
		j = d
		o = g
		goto b
	case 8:
		goto bV
	}
	if uint32(cp) <= uint32(b) {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(D+b))))
	if uint32(eJ) < uint32(jx) {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if uint32(jy) < uint32(eJ) {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	jz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	s = b + 1
	w = d
	t = jz
	x = g
d:
	lO = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ft = lO*t + (s - ar)
	cW = int32(uint32(ft) >> 5)
	fu = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(cW) < uint32(fu) {
		eD = cW
		eE = ft
		b = s
		d = w
		bb = t
		g = x
		goto bN
	}
	fv = cW
	fw = fu
bM:
	lP = m.G1
	lQ = m.G0
	fx = 32
	ap = lQ - fx
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = fw
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = fv
	lR = m.G2
	fY = base.I64_extend_i32_u(lR+fx) << 32
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = fY | base.I64_extend_i32_u(ap+8)
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = fY | base.I64_extend_i32_u(ap+12)
	lS = m.G1
	Fn217(m, lS+1375, ap+16, lP+530824)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	lK = m.G1
	lL = m.G0
	fs = 32
	ao = lL - fs
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = eL
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = ct
	lM = m.G2
	fX = base.I64_extend_i32_u(lM+fs) << 32
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = fX | base.I64_extend_i32_u(ao+8)
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = fX | base.I64_extend_i32_u(ao+12)
	lN = m.G1
	Fn217(m, lN+1375, ao+16, lK+530712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	lG = m.G1
	lH = m.G0
	fr = 32
	an = lH - fr
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bi
	lI = m.G2
	fW = base.I64_extend_i32_u(lI+fr) << 32
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = fW | base.I64_extend_i32_u(an+8)
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = fW | base.I64_extend_i32_u(an+12)
	lJ = m.G1
	Fn217(m, lJ+1375, an+16, lG+529144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	lC = m.G1
	lD = m.G0
	fq = 32
	am = lD - fq
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = cx
	lE = m.G2
	fV = base.I64_extend_i32_u(lE+fq) << 32
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = fV | base.I64_extend_i32_u(am+8)
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = fV | base.I64_extend_i32_u(am+12)
	lF = m.G1
	Fn217(m, lF+1375, am+16, lC+529096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	ly = m.G1
	lz = m.G0
	fp = 32
	al = lz - fp
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bg
	lA = m.G2
	fU = base.I64_extend_i32_u(lA+fp) << 32
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = fU | base.I64_extend_i32_u(al+8)
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = fU | base.I64_extend_i32_u(al+12)
	lB = m.G1
	Fn217(m, lB+1375, al+16, ly+529112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	lx = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cX = lx
	cY = b
	cZ = 1
	goto y
b0:
	lw = base.B2i32(b == i)
	if b == i {
		s = i
		w = d
		t = B
		x = g
		goto d
	}
	l = lw
	n = i
	j = d
	o = g
	goto b
bT:
	ln = *(*int32)(unsafe.Add(a, uint32(y)+8))
	lo = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d != lp {
		goto z
	}
	lq = m.G0
	aD = lq - 16
	m.G0 = aD
	cT = 4
	fl = *(*int32)(unsafe.Add(a, uint32(l2)))
	lr = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fm = fl << 1
	if uint32(cT) < uint32(fm) {
		goto b1
	}
	cU = cT
b2:
	Fn3157(m, aD+cT, fl, lr, cU, 4, 12)
	a = m.M
	ls = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if ls != 1 {
		goto b3
	}
	lt = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	Fn257(m, lt, lu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	fg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if uint32(l5) <= uint32(cN) {
		s = b
		w = d
		t = fg
		x = g
		goto d
	}
	fh = l4 + cN<<2
	le = *(*int32)(unsafe.Add(a, uint32(fh)))
	lf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d != lf {
		cQ = g
		goto A
	}
	lg = m.G0
	aC = lg - 16
	m.G0 = aC
	cO = 4
	fi = *(*int32)(unsafe.Add(a, uint32(l2)))
	lh = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fj = fi << 1
	if uint32(cO) < uint32(fj) {
		goto b4
	}
	cP = cO
b5:
	Fn3157(m, aC+cO, fi, lh, cP, 4, 12)
	a = m.M
	li = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if li != 1 {
		goto b6
	}
	lj = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	lk = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	Fn257(m, lj, lk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	e2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if e2 == 0 {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(cB)))
	e3 = 2
	bl = e2 << (uint(e3) % 32)
	cC = int32(uint32(bl+-4) >> (uint(e3) % 32))
	k1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(cC) <= uint32(k1-d) {
		aP = d
		goto B
	}
	k2 = m.G0
	aB = k2 - 16
	m.G0 = aB
	cD = cC + d
	if uint32(cC) <= uint32(cD) {
		goto b7
	}
	e4 = 0
	Fn257(m, e4, e4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	B = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	switch base.I32_ctz(jH) {
	default:
	case 1:
		goto b0
	case 2:
		goto b8
	case 3:
		goto b9
	case 4:
		goto ca
	case 5:
		goto cb
	case 6:
		goto cc
	case 7:
		goto cd
	case 8:
		goto ce
	case 9:
		goto cf
	case 10:
		goto cg
	case 11:
		goto ch
	case 12:
		goto ci
	case 13:
		goto cj
	case 14:
		goto ck
	case 15:
		goto cl
	case 16:
		goto cm
	case 17:
		goto cn
	}
	if b != 0 {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	s = 0
	w = d
	t = B
	x = g
	goto d
bQ:
	if uint32(N) <= uint32(b) {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	if uint32(i) <= uint32(b) {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(y+8)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(D+b))))
	if uint32(eL) <= uint32(ct) {
		goto bW
	}
	jG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(jG+ct<<2)))
	if eM == 0 {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	s = b + 1
	w = d
	t = eM
	x = g
	goto d
bP:
	if uint32(cp) <= uint32(b) {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	jA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(y+8)))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(D+b))))
	eK = jC & 255
	cs = jB << 3
	az = jA + 5
co:
	if cs == 0 {
		l = az
		n = b
		j = d
		o = g
		goto b
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(az+-1))))
	if uint32(eK) < uint32(jD) {
		l = az
		n = b
		j = d
		o = g
		goto b
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if uint32(jE) < uint32(eK) {
		cs = cs + -8
		az = az + 8
		goto co
	}
	jF = *(*int32)(unsafe.Add(a, uint32(az+-5)))
	s = b + 1
	w = d
	t = jF
	x = g
	goto d
bO:
	jt = m.G1
	ju = m.G0
	eI = 32
	ae = ju - eI
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = eH
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bb
	jv = m.G2
	fN = base.I64_extend_i32_u(jv+eI) << 32
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = fN | base.I64_extend_i32_u(ae+8)
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = fN | base.I64_extend_i32_u(ae+12)
	jw = m.G1
	Fn217(m, jw+1375, ae+16, jt+528584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	if bd&1 == 0 {
		l = bd
		n = b
		j = d
		o = g
		goto b
	}
	s = b
	w = d
	t = B
	x = g
	goto d
cq:
	if uint32(i) <= uint32(b) {
		goto cr
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(D+b))))
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(J)+352)))
	if kU == kV {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = y
	n = b
	j = d
	o = g
	goto b
cs:
	bk = b + -1
	if uint32(i) <= uint32(bk) {
		goto ct
	}
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(D+bk))))
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(J)+352)))
	if kO == kP {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = bk
	n = b
	j = d
	o = g
	goto b
cn:
	kE = m.G0
	G = kE - 32
	m.G0 = G
	if uint32(i) <= uint32(b) {
		goto i
	}
	cy = D + b
	Q = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	if Q <= -1 {
		goto cu
	}
	eZ = Q & 255
cv:
	kM = Fn3155(m, eZ)
	a = m.M
	aA = kM&255 ^ 1
g:
	m.G0 = G + 32
	if aA&255 != 0 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = y
	n = b
	j = d
	o = g
	goto b
cm:
	kD = Fn3151(m, D, i, b)
	a = m.M
	if kD&255 != 0 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = y
	n = b
	j = d
	o = g
	goto b
cl:
	if uint32(i) <= uint32(b) {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	kA = m.G1
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(D+b))))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(kA+206968+kB))))
	if kC == 0 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = y
	n = b
	j = d
	o = g
	goto b
ck:
	if b != 0 {
		goto cw
	}
	s = 0
	w = d
	t = B
	x = g
	goto d
cj:
	kw = Fn3150(m, D, i, b)
	a = m.M
	if kw&255 != 0 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = y
	n = b
	j = d
	o = g
	goto b
ci:
	kv = Fn3149(m, D, i, b)
	a = m.M
	if kv&255 != 0 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = y
	n = b
	j = d
	o = g
	goto b
ch:
	if b == 0 {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	cx = b + -1
	if uint32(i) <= uint32(cx) {
		goto bY
	}
	kp = m.G1
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(D+cx))))
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(kp+206968+kq))))
	if uint32(i) <= uint32(b) {
		bh = 1
		goto cx
	}
	ks = m.G1
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(D+b))))
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(ks+206968+kt))))
	bh = ku ^ 1
cx:
	if kr&1 == 0 {
		l = bh
		n = b
		j = d
		o = g
		goto b
	}
	if bh&1 != 0 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = bh
	n = b
	j = d
	o = g
	goto b
cg:
	if b != 0 {
		goto cy
	}
	if i == 0 {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	eR = m.G1
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	base.MemoryCopy(m, K, eR+206968, int32(256))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(K+eS))))
	if kk == 0 {
		l = eR
		n = eS
		j = d
		o = g
		goto b
	}
	s = 0
	w = d
	t = B
	x = g
	goto d
cf:
	kj = Fn3148(m, D, i, b)
	a = m.M
	if kj&255 != 0 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = y
	n = b
	j = d
	o = g
	goto b
ce:
	ki = Fn3147(m, D, i, b)
	a = m.M
	if ki&255 != 0 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = y
	n = b
	j = d
	o = g
	goto b
cd:
	if b == 0 {
		goto cz
	}
	cv = b + -1
	if uint32(i) <= uint32(cv) {
		goto cA
	}
	j6 = m.G1
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(D+cv))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(j6+206968+j7))))
	if uint32(i) <= uint32(b) {
		goto cB
	}
	j8 = m.G1
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(D+b))))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(j8+206968+j9))))
	if be&255 == ka {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = be
	n = b
	j = d
	o = g
	goto b
cc:
	if b == 0 {
		goto cC
	}
	cu = b + -1
	if uint32(i) <= uint32(cu) {
		goto cD
	}
	jU = m.G1
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(D+cu))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(jU+206968+jV))))
	if uint32(i) <= uint32(b) {
		goto cp
	}
	jW = m.G1
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(D+b))))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(jW+206968+jX))))
	if bd&255 != jY {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = bd
	n = b
	j = d
	o = g
	goto b
cb:
	if b != i {
		goto cE
	}
	s = i
	w = d
	t = B
	x = g
	goto d
ca:
	if b != 0 {
		goto cF
	}
	s = 0
	w = d
	t = B
	x = g
	goto d
b9:
	if b != i {
		goto cq
	}
	s = i
	w = d
	t = B
	x = g
	goto d
b8:
	if b != 0 {
		goto cs
	}
	s = 0
	w = d
	t = B
	x = g
	goto d
cF:
	aN = b + -1
	if uint32(i) <= uint32(aN) {
		goto cG
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(D+aN))))
	switch jI + -10 {
	case 0:
		s = b
		w = d
		t = B
		x = g
		goto d
	default:
		l = aN
		n = b
		j = d
		o = g
		goto b
	case 3:
	}
	if uint32(i) <= uint32(b) {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(D+b))))
	if jN != 10 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = aN
	n = b
	j = d
	o = g
	goto b
cG:
	jJ = m.G1
	jK = m.G0
	eN = 32
	af = jK - eN
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aN
	jL = m.G2
	fO = base.I64_extend_i32_u(jL+eN) << 32
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = fO | base.I64_extend_i32_u(af+8)
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = fO | base.I64_extend_i32_u(af+12)
	jM = m.G1
	Fn217(m, jM+1375, af+16, jJ+529016)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	if uint32(i) <= uint32(b) {
		goto cH
	}
	bc = D + b
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	switch jO + -10 {
	case 0:
	default:
		l = bc
		n = b
		j = d
		o = g
		goto b
	case 3:
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	if b != 0 {
		goto cI
	}
	s = 0
	w = d
	t = B
	x = g
	goto d
cH:
	jP = m.G1
	jQ = m.G0
	eO = 32
	ag = jQ - eO
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = b
	jR = m.G2
	fP = base.I64_extend_i32_u(jR+eO) << 32
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = fP | base.I64_extend_i32_u(ag+8)
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = fP | base.I64_extend_i32_u(ag+12)
	jS = m.G1
	Fn217(m, jS+1375, ag+16, jP+529000)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(bc+-1))))
	if jT != 13 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = bc
	n = b
	j = d
	o = g
	goto b
cD:
	j2 = m.G1
	j3 = m.G0
	eP = 32
	ah = j3 - eP
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = cu
	j4 = m.G2
	fQ = base.I64_extend_i32_u(j4+eP) << 32
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = fQ | base.I64_extend_i32_u(ah+8)
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = fQ | base.I64_extend_i32_u(ah+12)
	j5 = m.G1
	Fn217(m, j5+1375, ah+16, j2+529032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	if i == 0 {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	jZ = m.G1
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(jZ+206968+j0))))
	if j1 == 0 {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	s = 0
	w = d
	t = B
	x = g
	goto d
cB:
	if be&1 == 0 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = be
	n = b
	j = d
	o = g
	goto b
cA:
	ke = m.G1
	kf = m.G0
	eQ = 32
	ai = kf - eQ
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = cv
	kg = m.G2
	fR = base.I64_extend_i32_u(kg+eQ) << 32
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = fR | base.I64_extend_i32_u(ai+8)
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = fR | base.I64_extend_i32_u(ai+12)
	kh = m.G1
	Fn217(m, kh+1375, ai+16, ke+529032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	bf = 0
	if i == bf {
		s = bf
		w = d
		t = B
		x = g
		goto d
	}
	kb = m.G1
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(kb+206968+kc))))
	if kd == 0 {
		s = bf
		w = d
		t = B
		x = g
		goto d
	}
	l = y
	n = bf
	j = d
	o = g
	goto b
cy:
	bg = b + -1
	if uint32(i) <= uint32(bg) {
		goto bZ
	}
	if uint32(i) <= uint32(b) {
		l = bg
		n = b
		j = d
		o = g
		goto b
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(D+b))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(D+bg))))
	km = m.G1
	eT = km + 206968
	base.MemoryCopy(m, K, eT, int32(256))
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(eT+cw))))
	if kn != 0 {
		l = cw
		n = b
		j = d
		o = g
		goto b
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(K+kl))))
	if ko&1 != 0 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = cw
	n = b
	j = d
	o = g
	goto b
cw:
	bi = b + -1
	if uint32(i) <= uint32(bi) {
		goto bX
	}
	kx = m.G1
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(D+bi))))
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(kx+206968+ky))))
	if kz == 0 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = bi
	n = b
	j = d
	o = g
	goto b
i:
	aA = 1
	goto g
cJ:
	kN = m.G1
	Fn247(m, kN+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	aO = 0
	if uint32(Q) < 4294967232 {
		aA = aO
		goto g
	}
	bj = i - b
	if 4294967264 <= uint32(Q) {
		goto cK
	}
	cz = 2
cL:
	if uint32(cz) <= uint32(bj) {
		eV = cz
		goto C
	}
	aA = aO
	goto g
C:
	Fn459(m, G+12, cy, eV)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if kF != 0 {
		aA = aO
		goto g
	}
	kG = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if kG == 0 {
		goto cM
	}
	if 4294967264 <= uint32(Q) {
		goto cN
	}
	cA = 2
cO:
	if uint32(cA) <= uint32(bj) {
		eX = cA
		goto D
	}
	goto i
cP:
	if 4294967287 < uint32(Q) {
		aA = aO
		goto g
	}
	eU = 4
	if uint32(bj) < uint32(eU) {
		aA = aO
		goto g
	}
	eV = eU
	goto C
cK:
	if 4294967280 <= uint32(Q) {
		goto cP
	}
	cz = 3
	goto cL
D:
	Fn459(m, G+12, cy, eX)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if kI != 0 {
		goto i
	}
	eY = *(*int32)(unsafe.Add(a, uint32(G)+16))
	kJ = *(*int32)(unsafe.Add(a, uint32(G)+20))
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = eY + kJ
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = eY
	Fn3156(m, G, G+24)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(G)))
	if kK != 1 {
		goto cJ
	}
	kL = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eZ = kL
	goto cv
cQ:
	if 4294967287 < uint32(Q) {
		goto i
	}
	eW = 4
	if uint32(bj) < uint32(eW) {
		goto i
	}
	eX = eW
	goto D
cN:
	if 4294967280 <= uint32(Q) {
		goto cQ
	}
	cA = 3
	goto cO
cM:
	kH = m.G1
	Fn247(m, kH+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	kQ = m.G1
	kR = m.G0
	e0 = 32
	aj = kR - e0
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bk
	kS = m.G2
	fS = base.I64_extend_i32_u(kS+e0) << 32
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = fS | base.I64_extend_i32_u(aj+8)
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = fS | base.I64_extend_i32_u(aj+12)
	kT = m.G1
	Fn217(m, kT+1375, aj+16, kQ+529064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	kW = m.G1
	kX = m.G0
	e1 = 32
	ak = kX - e1
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = b
	kY = m.G2
	fT = base.I64_extend_i32_u(kY+e1) << 32
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = fT | base.I64_extend_i32_u(ak+8)
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = fT | base.I64_extend_i32_u(ak+12)
	kZ = m.G1
	Fn217(m, kZ+1375, ak+16, kW+529080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bl == 4 {
		bo = aP
		goto E
	}
	e7 = cB + bl
	e8 = bl + -8
	cI = (int32(uint32(e8)>>2) + 1) & 3
	if cI == 0 {
		fc = e7
		bm = aP
		goto cR
	}
	e9 = 12
	cJ = 0
	fa = e7
cS:
	cK = fa + -4
	k9 = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = cH + aP*e9 + cJ
	*(*int32)(unsafe.Add(a, uint32(cL+8))) = b
	*(*int32)(unsafe.Add(a, uint32(cL+4))) = k9
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	fb = cJ + 12
	if cI*e9 != fb {
		cJ = fb
		fa = cK
		goto cS
	}
	fc = cK
	bm = aP + cI
cR:
	if uint32(e8) < 12 {
		bo = bm
		goto E
	}
	I = cH + bm*12
	aQ = fc
	fd = bm
cT:
	la = *(*int32)(unsafe.Add(a, uint32(aQ+-4)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = b
	fe = 4
	*(*int32)(unsafe.Add(a, uint32(I+fe))) = la
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	lb = *(*int32)(unsafe.Add(a, uint32(aQ+-8)))
	*(*int32)(unsafe.Add(a, uint32(I+20))) = b
	*(*int32)(unsafe.Add(a, uint32(I+16))) = lb
	*(*int32)(unsafe.Add(a, uint32(I+12))) = bn
	lc = *(*int32)(unsafe.Add(a, uint32(aQ+-12)))
	*(*int32)(unsafe.Add(a, uint32(I+32))) = b
	*(*int32)(unsafe.Add(a, uint32(I+28))) = lc
	*(*int32)(unsafe.Add(a, uint32(I+24))) = bn
	cM = aQ + -16
	ld = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(I+44))) = b
	*(*int32)(unsafe.Add(a, uint32(I+40))) = ld
	*(*int32)(unsafe.Add(a, uint32(I+36))) = bn
	ff = fd + fe
	if cM != cB+4 {
		I = I + 48
		aQ = cM
		fd = ff
		goto cT
	}
	bo = ff
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bo
	s = b
	w = bo
	t = k0
	x = cH
	goto d
cU:
	k8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aP = k8
	goto B
b7:
	cE = 4
	e5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	k3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e6 = e5 << 1
	if uint32(cD) < uint32(e6) {
		goto cV
	}
	cF = cD
cW:
	if uint32(cF) < uint32(cE) {
		goto cX
	}
	cG = cF
cY:
	Fn3157(m, aB+cE, e5, k3, cG, 4, 12)
	a = m.M
	k4 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if k4 != 1 {
		goto cZ
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	k6 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	Fn257(m, k5, k6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	cF = e6
	goto cW
cX:
	cG = cE
	goto cY
cZ:
	k7 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cG
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = k7
	m.G0 = aB + 16
	goto cU
A:
	cR = cQ + d*12
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = le
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = cN
	cS = 1
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	*(*int32)(unsafe.Add(a, uint32(fh))) = b + cS
	fk = d + cS
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = fk
	s = b
	w = fk
	t = fg
	x = cQ
	goto d
c0:
	lm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cQ = lm
	goto A
b4:
	cP = fj
	goto b5
b6:
	ll = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cP
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ll
	m.G0 = aC + 16
	goto c0
z:
	fn = d + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cV = fo + d*12
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = ln
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	s = b
	w = fn
	t = lo
	x = fo
	goto d
b1:
	cU = fm
	goto b2
b3:
	lv = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cU
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = lv
	m.G0 = aD + 16
	goto z
}
func Fn3701(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, gt, b, bZ, gu, aS, b0, p, gv, E, aT, gw, aU, g, aV, b1 int32
	var gx, b2, b3, gy, gz, gA, gB, gC, gD, gE, aW, gF, gG, q, aX, F int32
	var r, b4, gH, e, gI, gJ, gK, gL, gM, gN, gO, gP, b5, gQ, gR, b6 int32
	var gS, gT, gU, G, H, b7, gV, gW, gX, gY, gZ, b8, b9, g0, ca, g1 int32
	var cb, g2, aY, cc, g3, g4, f, g5, cd, g6, g7, ce, g8, cf, g9, ha int32
	var cg, hb, ch, ci, hc, hd, he, aZ, a0, a1, a2, a3, a4, hf, hg, hh int32
	var u, hi, hj, hk, h, I, cj, hl, c, d, a5, v, J, ck, hm, cl int32
	var K, L, cm, cn, co, hn, cp, N, O, cq, cr, ho, cs, ct, cu, cv int32
	var cw, cx, a6, cy, s, cz, cA, hp, a7, cB, cC, cD, a8, cE, cF, cG int32
	var hq, a9, cH, cI, cJ, ba, bb, cK, cL, hr, bc, cM, cN, cO, bd, cP int32
	var cQ, cR, hs, be, cS, cT, cU, bf, cV, cW, cX, ht, bg, cY, cZ, c0 int32
	var bh, c1, c2, c3, hu, bi, c4, c5, c6, c7, c8, P, hv, bj, c9, hw int32
	var da, w, db, Q, dc, R, dd, S, de, T, U, V, df, dg, dh, W int32
	var X, di, dj, bk, dk, dl, dm, dn, Y, Z, do, dp, hx, hy, bl, x int32
	var aa, dq, hz, dr, ab, ac, ds, dt, du, hA, dv, ad, ae, dw, dx, hB int32
	var dy, dz, dA, dB, dC, dD, bm, dE, i, dF, dG, hC, bn, dH, dI, dJ int32
	var bo, dK, dL, dM, hD, bp, dN, dO, dP, bq, dQ, dR, dS, hE, br, dT int32
	var dU, dV, bs, dW, dX, dY, hF, bt, dZ, d0, d1, bu, d2, d3, d4, hG int32
	var bv, d5, d6, d7, bw, d8, d9, ea, hH, bx, eb, ec, ed, by, ee, ef int32
	var eg, hI, bz, eh, ei, ej, ek, el, af, hJ, bA, em, hK, en, y, eo int32
	var ag, ep, ah, eq, ai, er, aj, ak, al, es, et, eu, am, an, ev, ew int32
	var bB, ex, ey, ez, eA, ao, ap, eB, eC, hL, hM, B, C, hN, hO, hP int32
	var bC, hQ, hR, hS, hT, eD, aq, j, eE, eF, D, eG, ar, eH, as, eI int32
	var at, au, av, eJ, eK, eL, aw, ax, eM, eN, bD, eO, eP, eQ, eR, ay int32
	var az, eS, eT, bE, eU, bF, hU, k, hV, aA, hW, aB, aC, eV, hX, hY int32
	var eW, hZ, h0, eX, eY, eZ, h1, aD, h2, t, bG, e0, bH, e1, h3, e2 int32
	var bI, bJ, h4, h5, h6, h7, h8, bK, h9, ia, e3, e4, e5, bL, e6, e7 int32
	var bM, e8, ib, z, e9, fa, ic, bN, fb, fc, fd, fe, bO, ff, fg, fh int32
	var id, bP, fi, fj, fk, fl, bQ, fm, fn, fo, ie, bR, fp, fq, fr, fs int32
	var bS, ft, fu, fv, ig, bT, fw, fx, fy, fz, bU, fA, fB, fC, ih, bV int32
	var fD, fE, fF, fG, aE, fH, aF, ii, fI, fJ, fK, ij, fL, aG, fM, aH int32
	var fN, aI, fO, aJ, fP, aK, aL, aM, fQ, fR, fS, aN, aO, fT, fU, bW int32
	var fV, fW, fX, fY, aP, aQ, fZ, f0, ik, il, im, in, io, ip, iq, bX int32
	var ir, is, f1, bY, aR, f2, it, f3, iu, iv, f4, iw, ix, iy, f5, l int32
	var iz, iA int32
	var iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ int64
	var iR, f6, n, f7, f8, f9, ga, gb, gc, gd, ge, gf, o, gg, gh, gi int64
	var gj, gk, gl, gm, gn, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2 int64
	var i3, i4, i5, i6, i7, gp, gq, gr, i8, i9, gs, ja, jb, jc, jd, je int64
	A = 0
	gt = m.G0
	b = gt - 144
	m.G0 = b
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+20)))
	if gu == A {
		goto y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aS < 0 {
		goto z
	}
	b0 = 2
A:
	switch b0 {
	default:
	case 1:
		goto B
	case 2:
		goto C
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if uint32(g) < 128 {
		goto D
	}
	aV = g&63 | -128
	b1 = int32(uint32(g) >> 6)
	if 2048 <= uint32(g) {
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+113)) = uint8(aV)
	gx = b1 | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(gx)
	h = 2
g:
	I = m.Env.Malloc(m, h)
	a = m.M
	if I == 0 {
		goto F
	}
	if h == 0 {
		goto G
	}
	base.MemoryCopy(m, I, b+112, h)
G:
	Fn3750(m, b+68, I, h)
	a = m.M
	m.Env.Free(m, I)
	a = m.M
c:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cj != -1 {
		goto H
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(hl)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
a:
	im = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	in = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn3758(m, b+8, im, in, l2+28, b+48)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if io != -1 {
		goto l
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+52)))
	bX = b + 12
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+16)))
	if ir&1 == 0 {
		goto m
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if is != 0 {
		goto m
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f1 == 0 {
		goto I
	}
	bY = 4
	aR = 0
J:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(f2) <= uint32(aR) {
		goto K
	}
	it = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f3 = it + bY
	iu = *(*int32)(unsafe.Add(a, uint32(f3+-4)))
	iv = *(*int32)(unsafe.Add(a, uint32(f3)))
	Fn3215(m, iu, iv, bX)
	a = m.M
	f4 = aR + 1
	if f1 != f4 {
		bY = bY + 8
		aR = f4
		goto J
	}
I:
	Fn3211(m, bX)
	a = m.M
	iw = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(iw)
m:
	if (base.B2i32(-1 < aS)&base.B2i32(ip == 2)^iq)&1 == 0 {
		goto l
	}
	Fn3710(m, bX)
	a = m.M
l:
	ja = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = je
L:
	m.G0 = b + 144
	return
n:
	e6 = 1
	if uint32(e6) < uint32(bL) {
		goto M
	}
	e7 = e6
N:
	if 0 < e7 {
		goto O
	}
	bM = 18
P:
	e8 = bM | 9
	ib = m.G1
	z = ib + 590532
	e9 = 4
	fa = z + e8<<(uint(e9)%32)
	ic = *(*int32)(unsafe.Add(a, uint32(fa)))
	bN = *(*int32)(unsafe.Add(a, uint32(fa+e9)))
	fb = 14
	if uint32(bN) < uint32(fb) {
		goto Q
	}
	fc = fb
R:
	fd = m.Env.Memcmp(m, ic, d, fc)
	a = m.M
	if fd != 0 {
		goto S
	}
	fe = bN + -14
T:
	if 0 < fe {
		goto U
	}
	bO = e8
V:
	ff = bO + 5
	fg = 4
	fh = z + ff<<(uint(fg)%32)
	id = *(*int32)(unsafe.Add(a, uint32(fh)))
	bP = *(*int32)(unsafe.Add(a, uint32(fh+fg)))
	fi = 14
	if uint32(bP) < uint32(fi) {
		goto W
	}
	fj = fi
X:
	fk = m.Env.Memcmp(m, id, d, fj)
	a = m.M
	if fk != 0 {
		goto Y
	}
	fl = bP + -14
Z:
	if 0 < fl {
		goto aa
	}
	bQ = ff
ab:
	fm = bQ + 2
	fn = 4
	fo = z + fm<<(uint(fn)%32)
	ie = *(*int32)(unsafe.Add(a, uint32(fo)))
	bR = *(*int32)(unsafe.Add(a, uint32(fo+fn)))
	fp = 14
	if uint32(bR) < uint32(fp) {
		goto ac
	}
	fq = fp
ad:
	fr = m.Env.Memcmp(m, ie, d, fq)
	a = m.M
	if fr != 0 {
		goto ae
	}
	fs = bR + -14
af:
	if 0 < fs {
		goto ag
	}
	bS = fm
ah:
	ft = bS + 1
	fu = 4
	fv = z + ft<<(uint(fu)%32)
	ig = *(*int32)(unsafe.Add(a, uint32(fv)))
	bT = *(*int32)(unsafe.Add(a, uint32(fv+fu)))
	fw = 14
	if uint32(bT) < uint32(fw) {
		goto ai
	}
	fx = fw
aj:
	fy = m.Env.Memcmp(m, ig, d, fx)
	a = m.M
	if fy != 0 {
		goto ak
	}
	fz = bT + -14
al:
	if 0 < fz {
		goto am
	}
	bU = ft
an:
	fA = bU + 1
	fB = 4
	fC = z + fA<<(uint(fB)%32)
	ih = *(*int32)(unsafe.Add(a, uint32(fC)))
	bV = *(*int32)(unsafe.Add(a, uint32(fC+fB)))
	fD = 14
	if uint32(bV) < uint32(fD) {
		goto ao
	}
	fE = fD
ap:
	fF = m.Env.Memcmp(m, ih, d, fE)
	a = m.M
	if fF != 0 {
		goto aq
	}
	fG = bV + -14
ar:
	if 0 < fG {
		goto as
	}
	aE = fA
at:
	fH = 4
	aF = z + aE<<(uint(fH)%32)
	ii = *(*int32)(unsafe.Add(a, uint32(aF)))
	fI = *(*int32)(unsafe.Add(a, uint32(aF+fH)))
	fJ = 14
	if uint32(fI) < uint32(fJ) {
		goto au
	}
	fK = fJ
av:
	ij = m.Env.Memcmp(m, ii, d, fK)
	a = m.M
	if ij != 0 {
		goto o
	}
	gr = base.I64_extend_i32_u(aE)
	if base.I32_wrap_i64(int64(base.Ui64(int64(8384))>>(uint(gr)%64)))&1 == 0 {
		goto o
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	fM = aG << 3
	aH = Fn252(m, fM, 4)
	a = m.M
	if aH == 0 {
		goto aw
	}
	switch aE + -13 {
	case 0, 14:
		fV = 0
		goto ax
	default:
	}
	fN = 0
	aI = fN
	fO = fN
ay:
	aJ = aH + aI
	fP = 4
	aK = fL + aI
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aK+fP)))
	if uint32(aM) < uint32(aL) {
		goto az
	}
	fQ = aM
aA:
	*(*int32)(unsafe.Add(a, uint32(aJ+fP))) = fQ
	if uint32(aL) < uint32(aM) {
		goto aB
	}
	fR = aM
aC:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fR
	fS = 12
	aN = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	aO = *(*int32)(unsafe.Add(a, uint32(aK+fS)))
	if uint32(aO) < uint32(aN) {
		goto aD
	}
	fT = aO
aE:
	*(*int32)(unsafe.Add(a, uint32(aJ+fS))) = fT
	if uint32(aN) < uint32(aO) {
		goto aF
	}
	fU = aO
aG:
	*(*int32)(unsafe.Add(a, uint32(aJ+8))) = fU
	bW = fO + 2
	if aG&-2 != bW {
		aI = aI + 16
		fO = bW
		goto ay
	}
	if int64(1)<<(uint(gr)%64)&31705813294 != 0 {
		goto aH
	}
	fV = bW
ax:
	fW = fV << 3
	fX = aH + fW
	fY = fL + fW
	aP = *(*int32)(unsafe.Add(a, uint32(fY)))
	aQ = *(*int32)(unsafe.Add(a, uint32(fY+4)))
	if uint32(aQ) < uint32(aP) {
		goto aI
	}
	fZ = aQ
aJ:
	*(*int32)(unsafe.Add(a, uint32(fX)+4)) = fZ
	if uint32(aP) < uint32(aQ) {
		goto aK
	}
	f0 = aQ
aL:
	*(*int32)(unsafe.Add(a, uint32(fX))) = f0
aH:
	ik = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(ik)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	Fn3211(m, b+68)
	a = m.M
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i9
	goto a
p:
	if uint64(gp) < uint64(gq) {
		goto aM
	}
	e5 = 1
aN:
	bL = e5
	goto n
aO:
	Fn194(m, 4, eF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn194(m, 4, eo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn194(m, 4, 568)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn194(m, 4, db)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn194(m, 4, 568)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn194(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(u)
	hi = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if hi == 0 {
		goto aT
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	m.Env.Free(m, hj)
	a = m.M
aT:
	hk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if hk == 0 {
		goto c
	}
	m.Env.Free(m, aW)
	a = m.M
	goto c
e:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	u = hh
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	hf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if hf == 0 {
		goto aU
	}
	m.Env.Free(m, a2)
	a = m.M
aU:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if hg == 0 {
		goto c
	}
	m.Env.Free(m, aW)
	a = m.M
	goto c
D:
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(g)
	h = 1
	goto g
aV:
	Fn194(m, 1, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	hd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	he = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn3750(m, b+68, hd, he)
	a = m.M
	goto c
C:
	gB = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	gC = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	gD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn3744(m, b+88, gD, gE)
	a = m.M
	Fn3744(m, b+100, gC, gB)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn3745(m, b+112, aW, gF)
	a = m.M
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if gG == 1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q != 0 {
		goto aW
	}
	u = 0
	goto b
y:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p != 0 {
		goto aX
	}
	aT = 1
q:
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(gw)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	aU = l2 + 28
	iB = *(*int64)(unsafe.Add(a, uint32(aU)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = iD
	goto L
z:
	b0 = aS ^ -2147483648
	goto A
aX:
	gv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = m.Env.Malloc(m, p)
	a = m.M
	if E == 0 {
		goto aV
	}
	if p == 0 {
		aT = E
		goto q
	}
	base.MemoryCopy(m, E, gv, p)
	aT = E
	goto q
E:
	b2 = int32(uint32(g) >> 12)
	b3 = b1&63 | -128
	if !(65535 < uint32(g)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+114)) = uint8(aV)
		*(*uint8)(unsafe.Add(a, uint32(b)+113)) = uint8(b3)
		gy = b2 | 224
		*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(gy)
		h = 3
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+115)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(b)+114)) = uint8(b3)
	gz = b2&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+113)) = uint8(gz)
	gA = int32(uint32(g)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(gA)
	h = 4
	goto g
aW:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch aX + -6 {
	case 0:
		goto aY
	default:
	case 10:
		goto aZ
	}
r:
	Fn3747(m, b+112, q, aX)
	a = m.M
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if gZ != 0 {
		goto e
	}
	b8 = 1
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b9 == 0 {
		u = b8
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn3748(m, b, b9, g0, ca, g1)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(b)))
	if cb == 0 {
		u = b8
		goto b
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = 3
	a0 = q
	a1 = aX
	a2 = ca
	a3 = cb
	a4 = g2
	goto h
a0:
	ch = 1
	ci = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ci == 0 {
		u = ch
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aZ = ch
	a0 = ci
	a1 = hc
	a2 = r
	a3 = A
	a4 = A
	goto h
a1:
	aY = b + 112
	cc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g4 = m.G0
	f = g4 - 32
	m.G0 = f
	g5 = m.G1
	Fn3747(m, f+20, g5+211600, 6)
	a = m.M
	cd = 1
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if g6 != cd {
		goto a2
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	*(*uint8)(unsafe.Add(a, uint32(aY)+1)) = uint8(g7)
	cf = cd
a3:
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(cf)
	m.G0 = f + 32
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if ha != 0 {
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cg == 0 {
		goto a4
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aZ = 2
	a0 = cg
	a1 = hb
	a2 = cc
	a3 = A
	a4 = A
	goto h
aY:
	gX = *(*int32)(unsafe.Add(a, uint32(q)))
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(q+4))))
	if gX^1769104211|(gY^29808) == 0 {
		goto a1
	}
	goto r
aZ:
	iE = *(*int64)(unsafe.Add(a, uint32(q)))
	iF = *(*int64)(unsafe.Add(a, uint32(q+8)))
	if iE^6875977875043804487|(iF^8751179515808735555) != 0 {
		goto r
	}
	F = b + 112
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gH = m.G0
	e = gH - 32
	m.G0 = e
	switch b4 + -3 {
	case 0:
		goto a5
	default:
	case 2:
		goto a6
	case 5:
		goto a7
	}
i:
	gP = m.G1
	Fn3747(m, e+20, gP+211584, 16)
	a = m.M
	b5 = 1
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if gQ != b5 {
		goto a8
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	*(*uint8)(unsafe.Add(a, uint32(F)+1)) = uint8(gR)
	b7 = b5
a9:
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(b7)
	m.G0 = e + 32
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if gW == 0 {
		goto a0
	}
	goto e
ba:
	gV = m.G1
	Fn247(m, gV+571876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = G
	b7 = 0
	goto a9
a6:
	gM = *(*int32)(unsafe.Add(a, uint32(r)))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(r+4))))
	gO = m.G1
	if gM^1768125281|(gN^105) != 0 {
		goto i
	}
	G = gO + 225403
	H = 5
	goto f
a7:
	gL = m.G1
	iG = *(*int64)(unsafe.Add(a, uint32(r)))
	if iG != 7234309766870430561 {
		goto i
	}
	G = gL + 225408
	H = 8
	goto f
a5:
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	gK = m.G1
	if (gI^28257|(gJ^121))&65535 != 0 {
		goto i
	}
	G = gK + 225416
	H = 3
	goto f
a8:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if b6 == 0 {
		goto ba
	}
	gS = *(*int32)(unsafe.Add(a, uint32(e)+28))
	Fn3748(m, e+8, b6, gS, r, b4)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = gU
	H = gT
	goto f
bb:
	g9 = m.G1
	Fn247(m, g9+571892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	ce = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ce == 0 {
		goto bb
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	Fn3748(m, f+8, ce, g8, cc, g3)
	a = m.M
	iH = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(aY)+4)) = iH
	cf = 0
	goto a3
a4:
	u = 1
	goto b
H:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	switch cj {
	default:
	case 1:
		goto bc
	case 2:
		goto bd
	case 3:
		goto be
	}
	switch c + -11 {
	case 0:
		goto bf
	default:
	case 3:
		goto bg
	}
s:
	ct = m.G1
	cu = 11
	if uint32(c) < uint32(cu) {
		goto bh
	}
	cv = cu
bi:
	cw = m.Env.Memcmp(m, ct+276028, d, cv)
	a = m.M
	if cw != 0 {
		goto bj
	}
	cx = 11 - c
bk:
	if 0 < cx {
		goto bl
	}
	a6 = 32
bm:
	cy = a6 | 16
	s = ct + 572020
	cz = 4
	cA = s + cy<<(uint(cz)%32)
	hp = *(*int32)(unsafe.Add(a, uint32(cA)))
	a7 = *(*int32)(unsafe.Add(a, uint32(cA+cz)))
	if uint32(a7) < uint32(c) {
		goto bn
	}
	cB = c
bo:
	cC = m.Env.Memcmp(m, hp, d, cB)
	a = m.M
	if cC != 0 {
		goto bp
	}
	cD = a7 - c
bq:
	if 0 < cD {
		goto br
	}
	a8 = cy
bs:
	cE = a8 | 8
	cF = 4
	cG = s + cE<<(uint(cF)%32)
	hq = *(*int32)(unsafe.Add(a, uint32(cG)))
	a9 = *(*int32)(unsafe.Add(a, uint32(cG+cF)))
	if uint32(a9) < uint32(c) {
		goto bt
	}
	cH = c
bu:
	cI = m.Env.Memcmp(m, hq, d, cH)
	a = m.M
	if cI != 0 {
		goto bv
	}
	cJ = a9 - c
bw:
	if 0 < cJ {
		goto bx
	}
	ba = cE
by:
	bb = 4
	cK = ba | bb
	cL = s + cK<<(uint(bb)%32)
	hr = *(*int32)(unsafe.Add(a, uint32(cL)))
	bc = *(*int32)(unsafe.Add(a, uint32(cL+bb)))
	if uint32(bc) < uint32(c) {
		goto bz
	}
	cM = c
bA:
	cN = m.Env.Memcmp(m, hr, d, cM)
	a = m.M
	if cN != 0 {
		goto bB
	}
	cO = bc - c
bC:
	if 0 < cO {
		goto bD
	}
	bd = cK
bE:
	cP = bd + 2
	cQ = 4
	cR = s + cP<<(uint(cQ)%32)
	hs = *(*int32)(unsafe.Add(a, uint32(cR)))
	be = *(*int32)(unsafe.Add(a, uint32(cR+cQ)))
	if uint32(be) < uint32(c) {
		goto bF
	}
	cS = c
bG:
	cT = m.Env.Memcmp(m, hs, d, cS)
	a = m.M
	if cT != 0 {
		goto bH
	}
	cU = be - c
bI:
	if 0 < cU {
		goto bJ
	}
	bf = cP
bK:
	cV = bf + 1
	cW = 4
	cX = s + cV<<(uint(cW)%32)
	ht = *(*int32)(unsafe.Add(a, uint32(cX)))
	bg = *(*int32)(unsafe.Add(a, uint32(cX+cW)))
	if uint32(bg) < uint32(c) {
		goto bL
	}
	cY = c
bM:
	cZ = m.Env.Memcmp(m, ht, d, cY)
	a = m.M
	if cZ != 0 {
		goto bN
	}
	c0 = bg - c
bO:
	if 0 < c0 {
		goto bP
	}
	bh = cV
bQ:
	c1 = bh + 1
	c2 = 4
	c3 = s + c1<<(uint(c2)%32)
	hu = *(*int32)(unsafe.Add(a, uint32(c3)))
	bi = *(*int32)(unsafe.Add(a, uint32(c3+c2)))
	if uint32(bi) < uint32(c) {
		goto bR
	}
	c4 = c
bS:
	c5 = m.Env.Memcmp(m, hu, d, c4)
	a = m.M
	if c5 != 0 {
		goto bT
	}
	c6 = bi - c
bU:
	if 0 < c6 {
		goto bV
	}
	c7 = c1
bW:
	c8 = 4
	P = s + c7<<(uint(c8)%32)
	hv = *(*int32)(unsafe.Add(a, uint32(P)))
	bj = *(*int32)(unsafe.Add(a, uint32(P+c8)))
	if uint32(bj) < uint32(c) {
		goto bX
	}
	c9 = c
bY:
	hw = m.Env.Memcmp(m, hv, d, c9)
	a = m.M
	if bj != c {
		goto t
	}
	if hw != 0 {
		goto t
	}
	da = *(*int32)(unsafe.Add(a, uint32(P)+8))
	w = *(*int32)(unsafe.Add(a, uint32(P)+12))
	db = w << 3
	Q = m.Env.Malloc(m, db)
	a = m.M
	if Q == 0 {
		goto aR
	}
	if w == 1 {
		dk = 0
		goto bZ
	}
	dc = 0
	R = dc
	dd = dc
b0:
	S = Q + R
	de = 4
	T = da + R
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(T+de)))
	if uint32(V) < uint32(U) {
		goto b1
	}
	df = V
b2:
	*(*int32)(unsafe.Add(a, uint32(S+de))) = df
	if uint32(U) < uint32(V) {
		goto b3
	}
	dg = V
b4:
	*(*int32)(unsafe.Add(a, uint32(S))) = dg
	dh = 12
	W = *(*int32)(unsafe.Add(a, uint32(T+8)))
	X = *(*int32)(unsafe.Add(a, uint32(T+dh)))
	if uint32(X) < uint32(W) {
		goto b5
	}
	di = X
b6:
	*(*int32)(unsafe.Add(a, uint32(S+dh))) = di
	if uint32(W) < uint32(X) {
		goto b7
	}
	dj = X
b8:
	*(*int32)(unsafe.Add(a, uint32(S+8))) = dj
	bk = dd + 2
	if w&-2 != bk {
		R = R + 16
		dd = bk
		goto b0
	}
	if w&1 == 0 {
		goto b9
	}
	dk = bk
bZ:
	dl = dk << 3
	dm = Q + dl
	dn = da + dl
	Y = *(*int32)(unsafe.Add(a, uint32(dn)))
	Z = *(*int32)(unsafe.Add(a, uint32(dn+4)))
	if uint32(Z) < uint32(Y) {
		goto ca
	}
	do = Z
cb:
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = do
	if uint32(Y) < uint32(Z) {
		goto cc
	}
	dp = Z
cd:
	*(*int32)(unsafe.Add(a, uint32(dm))) = dp
b9:
	hx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(hx)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	Fn3211(m, b+68)
	a = m.M
	iO = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iP
	goto a
be:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	switch c + -3 {
	case 0:
		goto ce
	default:
	case 7:
		goto cf
	case 11:
		goto cg
	case 14:
		goto ch
	case 19:
		goto ci
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	hT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(hT)
	goto a
bd:
	dz = m.G1
	dA = 10
	if uint32(c) < uint32(dA) {
		goto cj
	}
	dB = dA
ck:
	dC = m.Env.Memcmp(m, dz+329015, d, dB)
	a = m.M
	if dC != 0 {
		goto cl
	}
	dD = 10 - c
cm:
	if 0 < dD {
		goto cn
	}
	bm = 85
co:
	dE = bm | 42
	i = dz + 591124
	dF = 4
	dG = i + dE<<(uint(dF)%32)
	hC = *(*int32)(unsafe.Add(a, uint32(dG)))
	bn = *(*int32)(unsafe.Add(a, uint32(dG+dF)))
	if uint32(bn) < uint32(c) {
		goto cp
	}
	dH = c
cq:
	dI = m.Env.Memcmp(m, hC, d, dH)
	a = m.M
	if dI != 0 {
		goto cr
	}
	dJ = bn - c
cs:
	if 0 < dJ {
		goto ct
	}
	bo = dE
cu:
	dK = bo + 21
	dL = 4
	dM = i + dK<<(uint(dL)%32)
	hD = *(*int32)(unsafe.Add(a, uint32(dM)))
	bp = *(*int32)(unsafe.Add(a, uint32(dM+dL)))
	if uint32(bp) < uint32(c) {
		goto cv
	}
	dN = c
cw:
	dO = m.Env.Memcmp(m, hD, d, dN)
	a = m.M
	if dO != 0 {
		goto cx
	}
	dP = bp - c
cy:
	if 0 < dP {
		goto cz
	}
	bq = dK
cA:
	dQ = bq + 11
	dR = 4
	dS = i + dQ<<(uint(dR)%32)
	hE = *(*int32)(unsafe.Add(a, uint32(dS)))
	br = *(*int32)(unsafe.Add(a, uint32(dS+dR)))
	if uint32(br) < uint32(c) {
		goto cB
	}
	dT = c
cC:
	dU = m.Env.Memcmp(m, hE, d, dT)
	a = m.M
	if dU != 0 {
		goto cD
	}
	dV = br - c
cE:
	if 0 < dV {
		goto cF
	}
	bs = dQ
cG:
	dW = bs + 5
	dX = 4
	dY = i + dW<<(uint(dX)%32)
	hF = *(*int32)(unsafe.Add(a, uint32(dY)))
	bt = *(*int32)(unsafe.Add(a, uint32(dY+dX)))
	if uint32(bt) < uint32(c) {
		goto cH
	}
	dZ = c
cI:
	d0 = m.Env.Memcmp(m, hF, d, dZ)
	a = m.M
	if d0 != 0 {
		goto cJ
	}
	d1 = bt - c
cK:
	if 0 < d1 {
		goto cL
	}
	bu = dW
cM:
	d2 = bu + 3
	d3 = 4
	d4 = i + d2<<(uint(d3)%32)
	hG = *(*int32)(unsafe.Add(a, uint32(d4)))
	bv = *(*int32)(unsafe.Add(a, uint32(d4+d3)))
	if uint32(bv) < uint32(c) {
		goto cN
	}
	d5 = c
cO:
	d6 = m.Env.Memcmp(m, hG, d, d5)
	a = m.M
	if d6 != 0 {
		goto cP
	}
	d7 = bv - c
cQ:
	if 0 < d7 {
		goto cR
	}
	bw = d2
cS:
	d8 = bw + 1
	d9 = 4
	ea = i + d8<<(uint(d9)%32)
	hH = *(*int32)(unsafe.Add(a, uint32(ea)))
	bx = *(*int32)(unsafe.Add(a, uint32(ea+d9)))
	if uint32(bx) < uint32(c) {
		goto cT
	}
	eb = c
cU:
	ec = m.Env.Memcmp(m, hH, d, eb)
	a = m.M
	if ec != 0 {
		goto cV
	}
	ed = bx - c
cW:
	if 0 < ed {
		goto cX
	}
	by = d8
cY:
	ee = by + 1
	ef = 4
	eg = i + ee<<(uint(ef)%32)
	hI = *(*int32)(unsafe.Add(a, uint32(eg)))
	bz = *(*int32)(unsafe.Add(a, uint32(eg+ef)))
	if uint32(bz) < uint32(c) {
		goto cZ
	}
	eh = c
c0:
	ei = m.Env.Memcmp(m, hI, d, eh)
	a = m.M
	if ei != 0 {
		goto c1
	}
	ej = bz - c
c2:
	if 0 < ej {
		goto c3
	}
	ek = ee
c4:
	el = 4
	af = i + ek<<(uint(el)%32)
	hJ = *(*int32)(unsafe.Add(a, uint32(af)))
	bA = *(*int32)(unsafe.Add(a, uint32(af+el)))
	if uint32(bA) < uint32(c) {
		goto c5
	}
	em = c
c6:
	hK = m.Env.Memcmp(m, hJ, d, em)
	a = m.M
	if bA != c {
		goto u
	}
	if hK != 0 {
		goto u
	}
	en = *(*int32)(unsafe.Add(a, uint32(af)+8))
	y = *(*int32)(unsafe.Add(a, uint32(af)+12))
	eo = y << 3
	ag = m.Env.Malloc(m, eo)
	a = m.M
	if ag == 0 {
		goto aP
	}
	if y == 1 {
		ex = 0
		goto c7
	}
	ep = 0
	ah = ep
	eq = ep
c8:
	ai = ag + ah
	er = 4
	aj = en + ah
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(aj+er)))
	if uint32(al) < uint32(ak) {
		goto c9
	}
	es = al
da:
	*(*int32)(unsafe.Add(a, uint32(ai+er))) = es
	if uint32(ak) < uint32(al) {
		goto db
	}
	et = al
dc:
	*(*int32)(unsafe.Add(a, uint32(ai))) = et
	eu = 12
	am = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	an = *(*int32)(unsafe.Add(a, uint32(aj+eu)))
	if uint32(an) < uint32(am) {
		goto dd
	}
	ev = an
de:
	*(*int32)(unsafe.Add(a, uint32(ai+eu))) = ev
	if uint32(am) < uint32(an) {
		goto df
	}
	ew = an
dg:
	*(*int32)(unsafe.Add(a, uint32(ai+8))) = ew
	bB = eq + 2
	if y&-2 != bB {
		ah = ah + 16
		eq = bB
		goto c8
	}
	if y&1 == 0 {
		goto dh
	}
	ex = bB
c7:
	ey = ex << 3
	ez = ag + ey
	eA = en + ey
	ao = *(*int32)(unsafe.Add(a, uint32(eA)))
	ap = *(*int32)(unsafe.Add(a, uint32(eA+4)))
	if uint32(ap) < uint32(ao) {
		goto di
	}
	eB = ap
dj:
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = eB
	if uint32(ao) < uint32(ap) {
		goto dk
	}
	eC = ap
dl:
	*(*int32)(unsafe.Add(a, uint32(ez))) = eC
dh:
	hL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(hL)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	Fn3211(m, b+68)
	a = m.M
	iU = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iV
	goto a
bc:
	if c == 14 {
		goto dm
	}
	Fn3752(m, b+48, d, c)
	a = m.M
	goto a
dn:
	Fn3751(m, b+48)
	a = m.M
	goto a
bf:
	iM = *(*int64)(unsafe.Add(a, uint32(d)))
	iN = *(*int64)(unsafe.Add(a, uint32(d+3)))
	if iM^8093917844664313943|(iN^7305790155588068724) == 0 {
		goto dn
	}
	goto s
bg:
	iI = *(*int64)(unsafe.Add(a, uint32(d)))
	iJ = *(*int64)(unsafe.Add(a, uint32(d+6)))
	if iI^6875977853635355972|(iJ^8243102915230588780) != 0 {
		goto s
	}
	a5 = m.Env.Malloc(m, int32(568))
	a = m.M
	if a5 == 0 {
		goto aS
	}
	v = -560
do:
	J = a5 + v
	ck = 564
	hm = m.G1
	cl = hm + 225552 + v
	K = *(*int32)(unsafe.Add(a, uint32(cl+560)))
	L = *(*int32)(unsafe.Add(a, uint32(cl+ck)))
	if uint32(L) < uint32(K) {
		goto dp
	}
	cm = L
dq:
	*(*int32)(unsafe.Add(a, uint32(J+ck))) = cm
	if uint32(K) < uint32(L) {
		goto dr
	}
	cn = L
ds:
	*(*int32)(unsafe.Add(a, uint32(J+560))) = cn
	if v == 0 {
		goto dt
	}
	co = 572
	hn = m.G1
	cp = hn + 225552 + v
	N = *(*int32)(unsafe.Add(a, uint32(cp+568)))
	O = *(*int32)(unsafe.Add(a, uint32(cp+co)))
	if uint32(O) < uint32(N) {
		goto du
	}
	cq = O
dv:
	*(*int32)(unsafe.Add(a, uint32(J+co))) = cq
	if uint32(N) < uint32(O) {
		goto dw
	}
	cr = O
dx:
	*(*int32)(unsafe.Add(a, uint32(J+568))) = cr
	v = v + 16
	goto do
dt:
	ho = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(ho)
	cs = 71
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cs
	Fn3211(m, b+68)
	a = m.M
	iK = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iL
	goto a
dp:
	cm = K
	goto dq
dr:
	cn = K
	goto ds
du:
	cq = N
	goto dv
dw:
	cr = N
	goto dx
bh:
	cv = c
	goto bi
bj:
	cx = cw
	goto bk
bl:
	a6 = 0
	goto bm
bn:
	cB = a7
	goto bo
bp:
	cD = cC
	goto bq
br:
	a8 = a6
	goto bs
bt:
	cH = a9
	goto bu
bv:
	cJ = cI
	goto bw
bx:
	ba = a8
	goto by
bz:
	cM = bc
	goto bA
bB:
	cO = cN
	goto bC
bD:
	bd = ba
	goto bE
bF:
	cS = be
	goto bG
bH:
	cU = cT
	goto bI
bJ:
	bf = bd
	goto bK
bL:
	cY = bg
	goto bM
bN:
	c0 = cZ
	goto bO
bP:
	bh = bf
	goto bQ
bR:
	c4 = bi
	goto bS
bT:
	c6 = c5
	goto bU
bV:
	c7 = bh
	goto bW
bX:
	c9 = bj
	goto bY
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	hy = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(hy)
	goto a
b1:
	df = U
	goto b2
b3:
	dg = U
	goto b4
b5:
	di = W
	goto b6
b7:
	dj = W
	goto b8
ca:
	do = Y
	goto cb
cc:
	dp = Y
	goto cd
dm:
	iQ = *(*int64)(unsafe.Add(a, uint32(d)))
	iR = *(*int64)(unsafe.Add(a, uint32(d+6)))
	if iQ^6875977853635355972|(iR^8243102915230588780) == 0 {
		goto dy
	}
	f6 = 5579788867187860850
	n = *(*int64)(unsafe.Add(a, uint32(d)))
	f7 = 56
	f8 = 65280
	f9 = 40
	ga = 16711680
	gb = 24
	gc = 4278190080
	gd = 8
	ge = n<<(uint(f7)%64) | n&f8<<(uint(f9)%64) | (n&ga<<(uint(gb)%64) | n&gc<<(uint(gd)%64)) | (int64(uint64(n)>>(uint(gd)%64))&gc | int64(uint64(n)>>(uint(gb)%64))&ga | (int64(uint64(n)>>(uint(f9)%64))&f8 | int64(uint64(n)>>(uint(f7)%64))))
	if ge != f6 {
		gp = f6
		gq = ge
		goto p
	}
	gf = 7310009957299872367
	o = *(*int64)(unsafe.Add(a, uint32(d+6)))
	gg = 56
	gh = 65280
	gi = 40
	gj = 16711680
	gk = 24
	gl = 4278190080
	gm = 8
	gn = o<<(uint(gg)%64) | o&gh<<(uint(gi)%64) | (o&gj<<(uint(gk)%64) | o&gl<<(uint(gm)%64)) | (int64(uint64(o)>>(uint(gm)%64))&gl | int64(uint64(o)>>(uint(gk)%64))&gj | (int64(uint64(o)>>(uint(gi)%64))&gh | int64(uint64(o)>>(uint(gg)%64))))
	if gn != gf {
		gp = gf
		gq = gn
		goto p
	}
	bL = 0
	goto n
dy:
	bl = m.Env.Malloc(m, int32(568))
	a = m.M
	if bl == 0 {
		goto aQ
	}
	x = -560
dz:
	aa = bl + x
	dq = 564
	hz = m.G1
	dr = hz + 225552 + x
	ab = *(*int32)(unsafe.Add(a, uint32(dr+560)))
	ac = *(*int32)(unsafe.Add(a, uint32(dr+dq)))
	if uint32(ac) < uint32(ab) {
		goto dA
	}
	ds = ac
dB:
	*(*int32)(unsafe.Add(a, uint32(aa+dq))) = ds
	if uint32(ab) < uint32(ac) {
		goto dC
	}
	dt = ac
dD:
	*(*int32)(unsafe.Add(a, uint32(aa+560))) = dt
	if x == 0 {
		goto dE
	}
	du = 572
	hA = m.G1
	dv = hA + 225552 + x
	ad = *(*int32)(unsafe.Add(a, uint32(dv+568)))
	ae = *(*int32)(unsafe.Add(a, uint32(dv+du)))
	if uint32(ae) < uint32(ad) {
		goto dF
	}
	dw = ae
dG:
	*(*int32)(unsafe.Add(a, uint32(aa+du))) = dw
	if uint32(ad) < uint32(ae) {
		goto dH
	}
	dx = ae
dI:
	*(*int32)(unsafe.Add(a, uint32(aa+568))) = dx
	x = x + 16
	goto dz
dE:
	hB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(hB)
	dy = 71
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dy
	Fn3211(m, b+112)
	a = m.M
	iS = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iT
	goto a
dA:
	ds = ab
	goto dB
dC:
	dt = ab
	goto dD
dF:
	dw = ad
	goto dG
dH:
	dx = ad
	goto dI
cj:
	dB = c
	goto ck
cl:
	dD = dC
	goto cm
cn:
	bm = 0
	goto co
cp:
	dH = bn
	goto cq
cr:
	dJ = dI
	goto cs
ct:
	bo = bm
	goto cu
cv:
	dN = bp
	goto cw
cx:
	dP = dO
	goto cy
cz:
	bq = bo
	goto cA
cB:
	dT = br
	goto cC
cD:
	dV = dU
	goto cE
cF:
	bs = bq
	goto cG
cH:
	dZ = bt
	goto cI
cJ:
	d1 = d0
	goto cK
cL:
	bu = bs
	goto cM
cN:
	d5 = bv
	goto cO
cP:
	d7 = d6
	goto cQ
cR:
	bw = bu
	goto cS
cT:
	eb = bx
	goto cU
cV:
	ed = ec
	goto cW
cX:
	by = bw
	goto cY
cZ:
	eh = bz
	goto c0
c1:
	ej = ei
	goto c2
c3:
	ek = by
	goto c4
c5:
	em = bA
	goto c6
u:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	hM = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(hM)
	goto a
c9:
	es = ak
	goto da
db:
	et = ak
	goto dc
dd:
	ev = am
	goto de
df:
	ew = am
	goto dg
di:
	eB = ao
	goto dj
dk:
	eC = ao
	goto dl
dJ:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bC == eD {
		goto v
	}
	aq = bC
dK:
	j = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if j == 0 {
		bE = 4
		goto w
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	eF = j << 3
	D = m.Env.Malloc(m, eF)
	a = m.M
	if D == 0 {
		goto aO
	}
	if j == 1 {
		eO = 0
		goto dL
	}
	eG = 0
	ar = eG
	eH = eG
dM:
	as = D + ar
	eI = 4
	at = eE + ar
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(at+eI)))
	if uint32(av) < uint32(au) {
		goto dN
	}
	eJ = av
dO:
	*(*int32)(unsafe.Add(a, uint32(as+eI))) = eJ
	if uint32(au) < uint32(av) {
		goto dP
	}
	eK = av
dQ:
	*(*int32)(unsafe.Add(a, uint32(as))) = eK
	eL = 12
	aw = *(*int32)(unsafe.Add(a, uint32(at+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(at+eL)))
	if uint32(ax) < uint32(aw) {
		goto dR
	}
	eM = ax
dS:
	*(*int32)(unsafe.Add(a, uint32(as+eL))) = eM
	if uint32(aw) < uint32(ax) {
		goto dT
	}
	eN = ax
dU:
	*(*int32)(unsafe.Add(a, uint32(as+8))) = eN
	bD = eH + 2
	if j&-2 != bD {
		ar = ar + 16
		eH = bD
		goto dM
	}
	if j&1 == 0 {
		bE = D
		goto w
	}
	eO = bD
dL:
	eP = eO << 3
	eQ = D + eP
	eR = eE + eP
	ay = *(*int32)(unsafe.Add(a, uint32(eR)))
	az = *(*int32)(unsafe.Add(a, uint32(eR+4)))
	if uint32(az) < uint32(ay) {
		goto dV
	}
	eS = az
dW:
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = eS
	if uint32(ay) < uint32(az) {
		goto dX
	}
	eT = az
dY:
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eT
	bE = D
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	eU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(base.B2i32(j == eU))
	Fn3211(m, b+68)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == eU {
		goto j
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aA != k {
		goto k
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aB = hW
	aC = bF
	eV = k
dZ:
	hX = *(*int32)(unsafe.Add(a, uint32(aB)))
	hY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if hX != hY {
		goto k
	}
	eW = 4
	hZ = *(*int32)(unsafe.Add(a, uint32(aB+eW)))
	h0 = *(*int32)(unsafe.Add(a, uint32(aC+eW)))
	if hZ != h0 {
		goto k
	}
	eX = 8
	eY = eV + -1
	if eY == 0 {
		goto j
	}
	aB = aB + eX
	aC = aC + eX
	eV = eY
	goto dZ
d0:
	Fn3757(m, b+48, C, B)
	a = m.M
	goto a
cf:
	i4 = *(*int64)(unsafe.Add(a, uint32(d)))
	i5 = int64(*(*uint16)(unsafe.Add(a, uint32(d+8))))
	if i4^7309978122650283863|(i5^27489) == 0 {
		goto d0
	}
	goto d
cg:
	i2 = *(*int64)(unsafe.Add(a, uint32(d)))
	i3 = *(*int64)(unsafe.Add(a, uint32(d+6)))
	if i2^7305804402549220691|(i3^7737577176213448035) != 0 {
		goto d
	}
	Fn3756(m, b+48, C, B)
	a = m.M
	goto a
ci:
	iZ = *(*int64)(unsafe.Add(a, uint32(d)))
	i0 = *(*int64)(unsafe.Add(a, uint32(d+8)))
	i1 = *(*int64)(unsafe.Add(a, uint32(d+14)))
	if iZ^7308609269528621639|(i0^8243122732211651423)|(i1^7737577176213451365) != 0 {
		goto d
	}
	Fn3755(m, b+48, C, B)
	a = m.M
	goto a
ch:
	iW = *(*int64)(unsafe.Add(a, uint32(d)))
	iX = *(*int64)(unsafe.Add(a, uint32(d+8)))
	iY = int64(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if iW^4998842137558803283|(iX^7957695011081254008)|(iY^115) != 0 {
		goto d
	}
	Fn3754(m, b+48, C, B)
	a = m.M
	goto a
ce:
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if (hN^26433|(hO^101))&65535 != 0 {
		goto d
	}
	hP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(hP)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 17179869184
	Fn3211(m, b+128)
	a = m.M
	Fn3753(m, b+68, C, B)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bC != 0 {
		goto dJ
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(hQ)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	hR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if hR == 0 {
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)+132))
	m.Env.Free(m, hS)
	a = m.M
	goto a
v:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i7
	goto a
dN:
	eJ = au
	goto dO
dP:
	eK = au
	goto dQ
dR:
	eM = aw
	goto dS
dT:
	eN = aw
	goto dU
dV:
	eS = ay
	goto dW
dX:
	eT = ay
	goto dY
j:
	if hU == 0 {
		goto d1
	}
	m.Env.Free(m, bF)
	a = m.M
d1:
	e4 = aq + 16
	if e4 != eD {
		aq = e4
		goto dK
	}
	goto v
k:
	eZ = k << 3
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if uint32(k) <= uint32(h1-aA) {
		bK = aA
		goto x
	}
	aD = b + 128
	h2 = m.G0
	t = h2 - 16
	m.G0 = t
	bG = k + aA
	if uint32(k) <= uint32(bG) {
		goto d2
	}
	e0 = 0
	Fn257(m, e0, e0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if eZ == 0 {
		goto d3
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	base.MemoryCopy(m, h9+bK<<3, bF, eZ)
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bK + k
	Fn3211(m, b+128)
	a = m.M
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if ia != 0 {
		goto d4
	}
	e3 = 0
d5:
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(e3)
	goto j
d6:
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bK = h8
	goto x
d2:
	bH = 4
	e1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	h3 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	e2 = e1 << 1
	if uint32(bG) < uint32(e2) {
		goto d7
	}
	bI = bG
d8:
	if uint32(bI) < uint32(bH) {
		goto d9
	}
	bJ = bI
ea:
	Fn3691(m, t+bH, e1, h3, bJ, 4, 8)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if h4 != 1 {
		goto eb
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn257(m, h5, h6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	bI = e2
	goto d8
d9:
	bJ = bH
	goto ea
eb:
	h7 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bJ
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = h7
	m.G0 = t + 16
	goto d6
d4:
	e3 = hV
	goto d5
aM:
	e5 = -1
	goto aN
M:
	e7 = bL
	goto N
O:
	bM = 0
	goto P
Q:
	fc = bN
	goto R
S:
	fe = fd
	goto T
U:
	bO = bM
	goto V
W:
	fj = bP
	goto X
Y:
	fl = fk
	goto Z
aa:
	bQ = bO
	goto ab
ac:
	fq = bR
	goto ad
ae:
	fs = fr
	goto af
ag:
	bS = bQ
	goto ah
ai:
	fx = bT
	goto aj
ak:
	fz = fy
	goto al
am:
	bU = bS
	goto an
o:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	il = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(il)
	goto a
ao:
	fE = bV
	goto ap
aq:
	fG = fF
	goto ar
as:
	aE = bU
	goto at
au:
	fK = fI
	goto av
aw:
	Fn194(m, 4, fM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	fQ = aL
	goto aA
aB:
	fR = aL
	goto aC
aD:
	fT = aN
	goto aE
aF:
	fU = aN
	goto aG
aI:
	fZ = aP
	goto aJ
aK:
	f0 = aP
	goto aL
K:
	ix = m.G1
	iy = m.G0
	f5 = 32
	l = iy - f5
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f2
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aR
	iz = m.G2
	gs = base.I64_extend_i32_u(iz+f5) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = gs | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gs | base.I64_extend_i32_u(l+12)
	iA = m.G1
	Fn217(m, iA+1375, l+16, ix+534524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3923(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ey, iu, b, k, x, iv, ez, iw, ix, iy, u, p, eA, y, eB, o int32
	var d, aW, aX, aA, aY, eC, eD, eE, ca, eF, eG, cb, eH, iz, q, iA int32
	var iB, cc, iC, cd, eI, aZ, iD, ce, cf, iE, iF, a0, a1, a2, iG, iH int32
	var a3, iI, cg, iJ, eJ, iK, iL, eK, iM, eL, ch, z, A, a4, ag, ah int32
	var r, eM, ci, eN, cj, a5, iN, eO, eP, eQ, aB, ck, cl, cm, l, aC int32
	var aD, eR, iO, iP, iQ, a6, eS, iR, H, cn, eT, eU, iS, eV, co, eW int32
	var cp, iT, iU, iV, iW, iX, iY, eX, f, e, cq, aE, eY, iZ, eZ, e0 int32
	var e1, B, e2, C, e3, cr, a7, i0, I, cs, e4, e5, i1, e6, ct, e7 int32
	var cu, i2, i3, i4, i5, i6, i7, a8, cv, i8, cw, cx, e8, aF, cy, e9 int32
	var cz, ai, fa, i9, aG, a9, ja, J, cA, fb, fc, jb, fd, cB, fe, cC int32
	var jc, jd, je, jf, jg, ff, fg, jh, fh, ji, fi, cD, fj, jj, aj, cE int32
	var cF, fk, jk, fl, cG, aH, fm, jl, fn, fo, fp, ba, jm, bb, jn, g int32
	var jo, jp, jq, jr, js, jt, ju, bc, jv, bd, jw, h, jx, jy, jz, jA int32
	var jB, jC, jD, D, fq, E, fr, cH, be, jE, K, cI, fs, ft, jF, fu int32
	var cJ, fv, cK, jG, jH, jI, jJ, jK, jL, bf, cL, jM, cM, cN, fw, aI int32
	var cO, fx, cP, ak, fy, jN, aJ, bg, jO, L, cQ, fz, fA, jP, fB, cR int32
	var fC, cS, jQ, jR, jS, jT, jU, fD, fE, jV, fF, jW, fG, cT, fH, jX int32
	var jY, bh, jZ, N, cU, fI, fJ, j0, fK, cV, fL, cW, j1, j2, j3, j4 int32
	var j5, bi, j6, cX, fM, j7, bj, j8, O, cY, fN, fO, j9, fP, cZ, fQ int32
	var c0, ka, kb, kc, kd, ke, bk, kf, c1, fR, bl, kg, bm, kh, i, ki int32
	var kj, kk, kl, km, kn, ko, bn, kp, bo, kq, j, kr, ks, kt, ku, kv int32
	var kw, kx, c2, aK, c3, fS, s, ky, fT, al, kz, bp, kA, P, c4, fU int32
	var fV, kB, fW, c5, fX, c6, kC, kD, kE, kF, kG, t, c7, fY, kH, fZ int32
	var f0, kI, kJ, kK, c8, f1, bq, kL, br, f2, kM, Q, c9, f3, f4, kN int32
	var f5, da, f6, db, kO, kP, kQ, kR, kS, dc, f7, f8, am, dd, f9, de int32
	var df, ga, kT, bs, gb, kU, R, dg, gc, gd, kV, ge, dh, gf, di, kW int32
	var kX, kY, kZ, k0, dj, gg, gh, S, bt, an, gi, dk, gj, k1, bu, gk int32
	var k2, T, dl, gl, gm, k3, gn, dm, gp, dn, k4, k5, k6, k7, k8, do int32
	var k9, gq, dp, gr, gs, gt, F, gu, gv, dq, dr, ds, bv, bw, gw, gx int32
	var bx, dt, gy, gz, ao, gA, by, du, gB, bz, dv, gC, bA, dw, gD, bB int32
	var dx, gE, bC, dy, gF, gG, dz, gH, bD, dA, gI, dB, gJ, ap, bE, U int32
	var bF, dC, bG, gK, gL, aL, gM, gN, gO, gP, dD, aM, aN, aO, gQ, gR int32
	var gS, gT, bH, dE, la, lb, gU, lc, ld, bI, gV, le, V, dF, gW, gX int32
	var lf, gY, dG, gZ, dH, lg, lh, li, lj, lk, bJ, dI, g0, dJ, g1, aP int32
	var bK, g2, g3, ll, lm, bL, g4, ln, W, dK, g5, g6, lo, g7, dL, g8 int32
	var dM, lp, lq, lr, ls, lt, dN, g9, ha, dO, hb, hc, lu, dP, lv, lw int32
	var dQ, hd, he, hf, dR, hg, lx, bM, dS, dT, bN, dU, hh, dV, hi, ly int32
	var lz, lA, dW, lB, G, lC, bO, lD, X, dX, hj, hk, lE, hl, dY, hm int32
	var dZ, lF, lG, lH, lI, lJ, aQ, lK, bP, hn, aq, ar, aR, bQ, bR, lL int32
	var lM, ho, lN, lO, lP, lQ, hp, lR, lS, lT, hq, Y, Z, n, aa, as int32
	var ab, ac, at, au, ad, lU, lV, lW, lX, lY, lZ, l2, l3, l4, l5, l6 int32
	var l7, l8, l9, ma, d0, d1, bS, d2, hr, d3, hs, ht, d4, mb, mc, v int32
	var bT, c, bU, w, bV, av, bW, hu, d5, hv, hw, hx, hy, hz, d6, d7 int32
	var bX, md, me, mf, hA, d8, hB, hC, mg, aS, hD, aw, d9, hE, hF, mh int32
	var mi, bY, hG, mj, ae, ea, hH, eb, hI, mk, hJ, ec, ed, ml, mm, mn int32
	var mo, mp, ee, hK, hL, ef, eg, ax, mq, eh, ei, hM, bZ, ej, ek, hN int32
	var mr, ms, mt, mu, mv, b0, mw, af, el, hO, mx, hP, em, my, mz, mA int32
	var mB, mC, en, eo, hQ, mD, mE, b1, aT, hR, ep, hS, b2, b3, hT, hU int32
	var hV, hW, ay, hX, hY, mF, hZ, mG, h0, mH, h1, mI, eq, h2, er, h3 int32
	var h4, h5, es, et, h6, h7, mJ, h8, h9, aU, ia, ib, mK, mL, mM, ic int32
	var mN, az, mO, id, mP, mQ, ie, b4, mR, eu, b5, ev, ew, ig, ex, ih int32
	var ii, ij, ik, aV int32
	var mS, il, b6, im, in, b7, io, ip, b8, iq, ir, b9, is, it, mT, mU int64
	var mV, mW, mX, mY, mZ int64
	_, _, _, _, _, _ = iB, iD, iI, iL, i9, jN
	ey = 0
	iu = m.G0
	b = iu - 1472
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == ey {
		goto aa
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if iv == 91 {
		goto ab
	}
aa:
	Fn2824(m, b+56, k, k+x)
	a = m.M
	ez = 1
	iw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if iw != -1 {
		u = ez
		goto p
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ix == -1 {
		goto ac
	}
	iy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iy
	mS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mS
	u = 0
p:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = p
	eA = 65
	*(*uint8)(unsafe.Add(a, uint32(b)+242)) = uint8(eA)
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(eA)
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = p
	il = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = il
	y = m.G1
	eB = y + 523240
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = y + 523384
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = y + 523336
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = y + 523288
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = y + 522940
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = y + 522892
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y + 522840
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y + 522916
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = 4294967296
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = p
	if d == p {
		eF = p
		eG = ey
		goto ad
	}
	aW = b + 1364
	aX = b + 340
	aA = p
	aY = o
ae:
	eC = o + aA
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	if uint32((eD+-97)&255) < 26 {
		eE = aY
		goto af
	}
	if eD&255 != 46 {
		goto ag
	}
	eE = eC + 1
af:
	ca = aA + 1
	if d != ca {
		aA = ca
		aY = eE
		goto ae
	}
	eF = ca
	eG = aW
ad:
	Y = l0
	Z = l1
	n = b
	aa = k
	as = eF
	ab = u
	ac = o
	at = d
	au = eG
	ad = 0
b:
	lU = *(*int32)(unsafe.Add(a, uint32(n)+1460))
	if uint32(lU) < 9 {
		goto ah
	}
	lV = *(*int32)(unsafe.Add(a, uint32(n)+1368))
	m.Env.Free(m, lV)
	a = m.M
ah:
	lW = *(*int32)(unsafe.Add(a, uint32(n)+1352))
	if uint32(lW) < 254 {
		goto ai
	}
	lX = *(*int32)(unsafe.Add(a, uint32(n)+344))
	m.Env.Free(m, lX)
	a = m.M
	if ad != 0 {
		goto q
	}
aj:
	l2 = *(*int32)(unsafe.Add(a, uint32(n)+56))
	l3 = *(*int32)(unsafe.Add(a, uint32(n)+324))
	if l3 == 0 {
		goto ak
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(n)+328))
	m.Env.Free(m, l4)
	a = m.M
ak:
	v = Y
	bT = Z
	c = n
	bU = aa
	w = at
	bV = ab
	av = ac
	bW = l2
al:
	if w != 0 {
		goto am
	}
	b4 = 0
g:
	mR = 255
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(mR)
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(b4)
	if bW < 1 {
		eu = bT
		b5 = c
		ev = bU
		ew = bV
		goto r
	}
	m.Env.Free(m, av)
	a = m.M
	eu = bT
	b5 = c
	ev = bU
	ew = bV
r:
	ig = *(*int32)(unsafe.Add(a, uint32(eu)))
	if ew^1|base.B2i32(ig == -1) != 0 {
		aV = b5
		goto c
	}
	ex = b5
	ih = ev
	ii = ig
an:
	if ii == 0 {
		aV = ex
		goto c
	}
	ij = ex
	ik = ih
ao:
	m.Env.Free(m, ik)
	a = m.M
	aV = ij
c:
	m.G0 = aV + 1472
	return
s:
	mb = *(*int32)(unsafe.Add(a, uint32(bS)+56))
	if mb <= 0 {
		goto ap
	}
	m.Env.Free(m, hs)
	a = m.M
ap:
	if d4 != -2 {
		v = d0
		bT = d1
		c = bS
		bU = d2
		w = hr
		bV = d3
		av = ht
		bW = d4
		goto al
	}
	mc = 511
	*(*uint16)(unsafe.Add(a, uint32(d0))) = uint16(mc)
	eu = d1
	b5 = bS
	ev = d2
	ew = d3
	goto r
aq:
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+1460))
	if uint32(l5) < 9 {
		goto ar
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	m.Env.Free(m, l6)
	a = m.M
ar:
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if uint32(l7) < 254 {
		goto as
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	m.Env.Free(m, l8)
	a = m.M
as:
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	ma = *(*int32)(unsafe.Add(a, uint32(b)+328))
	d0 = l0
	d1 = l1
	bS = b
	d2 = k
	hr = aR
	d3 = u
	hs = o
	ht = ma
	d4 = l9
	goto s
ab:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(k+x+-1))))
	if lL == 93 {
		goto at
	}
	lM = 1279
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(lM)
t:
	hq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if hq == -1 {
		aV = b
		goto c
	}
	ex = b
	ih = k
	ii = hq
	goto an
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	u = ez
	goto p
ag:
	Fn2848(m, b+1464, b+68, d, b+336, b+1360, aY, o+d-aY)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(b)+1464))
	eH = base.B2i32(cb != d)
	if cb == d {
		Y = l0
		Z = l1
		n = b
		aa = k
		as = aA
		ab = u
		ac = o
		at = d
		au = aW
		ad = eH
		goto b
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1469)))
	if iz&1 != 0 {
		Y = l0
		Z = l1
		n = b
		aa = k
		as = aA
		ab = u
		ac = o
		at = d
		au = aW
		ad = eH
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	iA = *(*int32)(unsafe.Add(a, uint32(b)+340))
	iB = base.B2i32(uint32(q) < 254)
	if uint32(q) < 254 {
		goto au
	}
	cc = iA
av:
	if cc == 0 {
		goto aw
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if uint32(q) < 254 {
		goto ax
	}
	cd = iC
ay:
	eI = cc + -1
	aZ = *(*int32)(unsafe.Add(a, uint32(cd+eI<<2)))
	iD = base.B2i32(aZ == 46)
	if aZ == 46 {
		goto az
	}
	ce = aX
aA:
	if aZ == 46 {
		goto aB
	}
	cf = q
aC:
	if aZ == 46 {
		a0 = cf
		a1 = ce
		goto h
	}
	if 254 <= uint32(q) {
		goto u
	}
	a0 = cf
	a1 = ce
h:
	a2 = a0 << 2
aD:
	if a2 == 0 {
		goto aE
	}
	iG = *(*int32)(unsafe.Add(a, uint32(a1+-4+a2)))
	if iG != 46 {
		a2 = a2 + -4
		goto aD
	}
aE:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+1460))
	iI = base.B2i32(8 < uint32(a3))
	if 8 < uint32(a3) {
		goto aF
	}
	cg = aW
aG:
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+1364))
	if 8 < uint32(a3) {
		goto aH
	}
	eJ = a3
aI:
	iK = *(*int32)(unsafe.Add(a, uint32(b)+340))
	iL = base.B2i32(uint32(q) < 254)
	if uint32(q) < 254 {
		goto aJ
	}
	eK = iK
aK:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if uint32(q) < 254 {
		goto aL
	}
	eL = iM
aM:
	ch = 0
	z = ch
	A = ch
	a4 = cb
	ag = cg
	ah = eK
	r = eL
	eM = ch
aN:
	ci = 0
	if ah == ci {
		aB = ci
		ck = ci
		cl = r
		cm = 1
		goto v
	}
	eN = 0
	cj = eN
	a5 = eN
aO:
	iN = *(*int32)(unsafe.Add(a, uint32(r+cj)))
	if iN == 46 {
		goto aP
	}
	eO = 1
	eP = cj + 4
	if ah<<2 != eP {
		cj = eP
		a5 = a5 + eO
		goto aO
	}
	aB = ah
	ck = ah
	cl = r
	cm = eO
v:
	if ag == cg+eJ*12 {
		goto aQ
	}
	l = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if eM&1 == 0 {
		f = z
		e = a4
		goto i
	}
	if A&1 != 0 {
		goto aR
	}
	eR = a4 + 1
	if eR != d {
		f = z
		e = eR
		goto i
	}
	Y = l0
	Z = l1
	n = b
	aa = k
	as = z
	ab = u
	ac = o
	at = d
	au = aD
	ad = 0
	goto b
u:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+340))
	iF = *(*int32)(unsafe.Add(a, uint32(b)+344))
	a0 = iE
	a1 = iF
	goto h
aw:
	if uint32(q) < 254 {
		a0 = q
		a1 = aX
		goto h
	}
	goto u
au:
	cc = q
	goto av
ax:
	cd = aX
	goto ay
az:
	ce = cd
	goto aA
aB:
	cf = eI
	goto aC
aF:
	cg = iH
	goto aG
aH:
	eJ = iJ
	goto aI
aJ:
	eK = q
	goto aK
aL:
	eL = aX
	goto aM
aP:
	eQ = a5 + 1
	aB = a5
	ck = ah - eQ
	cl = r + eQ<<2
	cm = 0
	goto v
i:
	if aD != 0 {
		goto aS
	}
	if l == 0 {
		goto aT
	}
	cq = l
	aE = 0
aU:
	eY = aC + aE
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	if uint32((iZ+-65)&255) < 26 {
		goto aV
	}
	eZ = aE + 1
	if l != eZ {
		cq = cq + -1
		aE = eZ
		goto aU
	}
aT:
	if A&1 != 0 {
		goto aW
	}
	e0 = 0
	e1 = e + l
	if e1 != d {
		aR = f
		bQ = e0
		bR = e1
		goto d
	}
	Y = l0
	Z = l1
	n = b
	aa = k
	as = f
	ab = u
	ac = o
	at = d
	au = aD
	ad = e0
	goto b
aR:
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if iQ != z {
		goto w
	}
	a6 = b + 324
	eS = 1
	iR = m.G0
	H = iR - 16
	m.G0 = H
	cn = eS + z
	if uint32(eS) <= uint32(cn) {
		goto aX
	}
	eT = 0
	Fn257(m, eT, eT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	iO = m.G1
	iP = m.G1
	Fn296(m, iP+76155, 43, iO+523032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iX = *(*int32)(unsafe.Add(a, uint32(b)+328))
	iY = 46
	*(*uint8)(unsafe.Add(a, uint32(iX+z))) = uint8(iY)
	eX = z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eX
	f = eX
	e = a4
	goto i
aX:
	eU = *(*int32)(unsafe.Add(a, uint32(a6)))
	iS = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	eV = eU << 1
	if uint32(cn) < uint32(eV) {
		goto aY
	}
	co = cn
aZ:
	eW = 8
	if uint32(eW) < uint32(co) {
		goto a0
	}
	cp = eW
a1:
	Fn2860(m, H+4, eU, iS, cp)
	a = m.M
	iT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if iT != 1 {
		goto a2
	}
	iU = *(*int32)(unsafe.Add(a, uint32(H)+8))
	iV = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn257(m, iU, iV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	co = eV
	goto aZ
a0:
	cp = co
	goto a1
a2:
	iW = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cp
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = iW
	m.G0 = H + 16
	goto w
d:
	if cm != 0 {
		goto aq
	}
	z = aR
	A = bQ
	a4 = bR
	ag = ag + 12
	ah = ck
	r = cl
	eM = 1
	goto aN
a:
	aR = aq
	bQ = 1
	bR = ar
	goto d
e:
	hn = bP + l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hn
	aq = hn
	ar = e
	goto a
j:
	if l == 0 {
		bP = aQ
		goto e
	}
	lK = *(*int32)(unsafe.Add(a, uint32(b)+328))
	base.MemoryCopy(m, lK+aQ, aC, l)
	bP = aQ
	goto e
x:
	bO = b + 324
	lD = m.G0
	X = lD - 16
	m.G0 = X
	dX = l + f
	if uint32(l) <= uint32(dX) {
		goto a3
	}
	hj = 0
	Fn257(m, hj, hj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	kL = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if 3 < uint32(kL-bq) {
		dc = bq
		goto z
	}
	br = b + 324
	f2 = 4
	kM = m.G0
	Q = kM - 16
	m.G0 = Q
	c9 = f2 + bq
	if uint32(f2) <= uint32(c9) {
		goto a4
	}
	f3 = 0
	Fn257(m, f3, f3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if aB == 0 {
		aq = c2
		ar = e
		goto a
	}
	aK = c2
	c3 = r
	fS = aj
a5:
	s = *(*int32)(unsafe.Add(a, uint32(c3)))
	ky = base.B2i32(uint32(s) < 128)
	if ky == 0 {
		goto a6
	}
	al = 1
B:
	kz = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(al) <= uint32(kz-aK) {
		goto C
	}
	bp = b + 324
	kA = m.G0
	P = kA - 16
	m.G0 = P
	c4 = al + aK
	if uint32(al) <= uint32(c4) {
		goto a7
	}
	fU = 0
	Fn257(m, fU, fU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	bn = 0
	kp = m.G1
	bo = kp + 522984
	kq = m.G0
	j = kq - 32
	m.G0 = j
	if uint32(d) < uint32(bn) {
		goto a9
	}
	if uint32(d) < uint32(D) {
		goto ba
	}
	kr = m.G2
	b9 = base.I64_extend_i32_u(kr+32) << 32
	if uint32(bn) <= uint32(D) {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = b9 | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = b9 | base.I64_extend_i32_u(j+8)
	ks = m.G1
	Fn217(m, ks+1206, j+16, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	bl = 0
	kg = m.G1
	bm = kg + 522968
	kh = m.G0
	i = kh - 32
	m.G0 = i
	if uint32(d) < uint32(bl) {
		goto bd
	}
	if uint32(d) < uint32(B) {
		goto be
	}
	ki = m.G2
	b8 = base.I64_extend_i32_u(ki+32) << 32
	if uint32(bl) <= uint32(B) {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = b8 | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = b8 | base.I64_extend_i32_u(i+8)
	kj = m.G1
	Fn217(m, kj+1206, i+16, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	aj = aB << 2
	if aB == 0 {
		goto D
	}
	cE = r + aj
	cF = r
	fk = aj
bg:
	jk = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 128 <= uint32(jk) {
		goto bh
	}
	fl = fk + -4
	if fl == 0 {
		goto D
	}
	cF = cF + 4
	fk = fl
	goto bg
aW:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(jj-f) < uint32(l) {
		goto x
	}
	if l != 0 {
		aQ = f
		goto j
	}
	bP = f
	goto e
aV:
	if A&1 != 0 {
		e2 = aC
		C = aE
		e3 = e
		goto bi
	}
	B = aE + e
	if uint32(d) < uint32(B) {
		goto bc
	}
	e2 = o
	C = B
	e3 = B
bi:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(C) <= uint32(cr-f) {
		goto bj
	}
	a7 = b + 324
	i0 = m.G0
	I = i0 - 16
	m.G0 = I
	cs = C + f
	if uint32(C) <= uint32(cs) {
		goto bk
	}
	e4 = 0
	Fn257(m, e4, e4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e8 = cw + C
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e8
	aF = e8
	cy = eY
	e9 = cq
	cz = cx
bl:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	if uint32((ai+-65)&255) < 26 {
		goto bm
	}
	fa = 0
bn:
	i9 = base.B2i32(-1 < ai)
	if -1 < ai {
		goto bo
	}
	aG = 2
bp:
	if uint32(aG) <= uint32(cz-aF) {
		ff = cz
		goto E
	}
	a9 = b + 324
	ja = m.G0
	J = ja - 16
	m.G0 = J
	cA = aG + aF
	if uint32(aG) <= uint32(cA) {
		goto bq
	}
	fb = 0
	Fn257(m, fb, fb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if C == 0 {
		cw = a8
		cx = cv
		goto k
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	base.MemoryCopy(m, i8+a8, e2, C)
	cw = a8
	cx = cv
	goto k
bj:
	if C == 0 {
		cw = f
		cx = cr
		goto k
	}
	a8 = f
	cv = cr
	goto F
br:
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	a8 = i7
	cv = i6
	goto F
bk:
	e5 = *(*int32)(unsafe.Add(a, uint32(a7)))
	i1 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	e6 = e5 << 1
	if uint32(cs) < uint32(e6) {
		goto bs
	}
	ct = cs
bt:
	e7 = 8
	if uint32(e7) < uint32(ct) {
		goto bu
	}
	cu = e7
bv:
	Fn2860(m, I+4, e5, i1, cu)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if i2 != 1 {
		goto bw
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn257(m, i3, i4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	ct = e6
	goto bt
bu:
	cu = ct
	goto bv
bw:
	i5 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(a7))) = cu
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = i5
	m.G0 = I + 16
	goto br
bm:
	fa = 32
	goto bn
E:
	fg = fa | ai
	jh = *(*int32)(unsafe.Add(a, uint32(b)+328))
	fh = jh + aF
	if -1 < ai {
		fi = fg
		goto bx
	}
	ji = fg & 191
	*(*uint8)(unsafe.Add(a, uint32(fh)+1)) = uint8(ji)
	fi = int32(uint32(ai&192)>>6) | -64
bx:
	*(*uint8)(unsafe.Add(a, uint32(fh))) = uint8(fi)
	cD = aG + aF
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cD
	fj = e9 + -1
	if fj != 0 {
		aF = cD
		cy = cy + 1
		e9 = fj
		cz = ff
		goto bl
	}
	aq = cD
	ar = e3
	goto a
bo:
	aG = 1
	goto bp
by:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+324))
	ff = jg
	goto E
bq:
	fc = *(*int32)(unsafe.Add(a, uint32(a9)))
	jb = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	fd = fc << 1
	if uint32(cA) < uint32(fd) {
		goto bz
	}
	cB = cA
bA:
	fe = 8
	if uint32(fe) < uint32(cB) {
		goto bB
	}
	cC = fe
bC:
	Fn2860(m, J+4, fc, jb, cC)
	a = m.M
	jc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if jc != 1 {
		goto bD
	}
	jd = *(*int32)(unsafe.Add(a, uint32(J)+8))
	je = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn257(m, jd, je)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	cB = fd
	goto bA
bB:
	cC = cB
	goto bC
bD:
	jf = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(a9))) = cC
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = jf
	m.G0 = J + 16
	goto by
bE:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(e) <= uint32(j7-f) {
		goto bF
	}
	bj = b + 324
	j8 = m.G0
	O = j8 - 16
	m.G0 = O
	cY = e + f
	if uint32(e) <= uint32(cY) {
		goto bG
	}
	fN = 0
	Fn257(m, fN, fN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(e) <= uint32(jY-f) {
		goto bI
	}
	bh = b + 324
	jZ = m.G0
	N = jZ - 16
	m.G0 = N
	cU = e + f
	if uint32(e) <= uint32(cU) {
		goto bJ
	}
	fI = 0
	Fn257(m, fI, fI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	jX = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(jX-f) < uint32(l) {
		goto x
	}
	if l != 0 {
		aQ = f
		goto j
	}
	bP = f
	goto e
bL:
	if A&1 != 0 {
		fq = aC
		E = aH
		fr = e
		goto bM
	}
	D = aH + e
	if uint32(d) < uint32(D) {
		goto a8
	}
	fq = o
	E = D
	fr = D
bM:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(E) <= uint32(cH-f) {
		goto bN
	}
	be = b + 324
	jE = m.G0
	K = jE - 16
	m.G0 = K
	cI = E + f
	if uint32(E) <= uint32(cI) {
		goto bO
	}
	fs = 0
	Fn257(m, fs, fs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	if A&1 != 0 {
		bq = f
		goto y
	}
	if uint32(e) <= uint32(d) {
		goto bH
	}
	bc = 0
	jv = m.G1
	bd = jv + 523000
	jw = m.G0
	h = jw - 32
	m.G0 = h
	if uint32(d) < uint32(bc) {
		goto bQ
	}
	if uint32(d) < uint32(e) {
		goto bR
	}
	jx = m.G2
	b7 = base.I64_extend_i32_u(jx+32) << 32
	if uint32(bc) <= uint32(e) {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = b7 | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = b7 | base.I64_extend_i32_u(h+8)
	jy = m.G1
	Fn217(m, jy+1206, h+16, bd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if A&1 != 0 {
		c2 = f
		goto A
	}
	if uint32(e) <= uint32(d) {
		goto bE
	}
	ba = 0
	jm = m.G1
	bb = jm + 523016
	jn = m.G0
	g = jn - 32
	m.G0 = g
	if uint32(d) < uint32(ba) {
		goto bT
	}
	if uint32(d) < uint32(e) {
		goto bU
	}
	jo = m.G2
	b6 = base.I64_extend_i32_u(jo+32) << 32
	if uint32(ba) <= uint32(e) {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = b6 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = b6 | base.I64_extend_i32_u(g+8)
	jp = m.G1
	Fn217(m, jp+1206, g+16, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	if aD != 1 {
		goto bP
	}
	if l == 0 {
		goto bW
	}
	cG = l
	aH = 0
bX:
	fm = aC + aH
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	if uint32((jl+-65)&255) < 26 {
		goto bL
	}
	fn = aH + 1
	if l != fn {
		cG = cG + -1
		aH = fn
		goto bX
	}
bW:
	if A&1 != 0 {
		goto bK
	}
	fo = 0
	fp = e + l
	if fp != d {
		aR = f
		bQ = fo
		bR = fp
		goto d
	}
	Y = l0
	Z = l1
	n = b
	aa = k
	as = f
	ab = u
	ac = o
	at = d
	au = aD
	ad = fo
	goto b
bV:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = b6 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = b6 | base.I64_extend_i32_u(g+8)
	ju = m.G1
	Fn217(m, ju+1881, g+16, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	js = m.G2
	in = base.I64_extend_i32_u(js+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = in | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = in | base.I64_extend_i32_u(g+8)
	jt = m.G1
	Fn217(m, jt+1881, g+16, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	jq = m.G2
	im = base.I64_extend_i32_u(jq+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = im | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = im | base.I64_extend_i32_u(g+8)
	jr = m.G1
	Fn217(m, jr+1824, g+16, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = b7 | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = b7 | base.I64_extend_i32_u(h+8)
	jD = m.G1
	Fn217(m, jD+1881, h+16, bd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	jB = m.G2
	ip = base.I64_extend_i32_u(jB+32) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ip | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ip | base.I64_extend_i32_u(h+8)
	jC = m.G1
	Fn217(m, jC+1881, h+16, bd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	jz = m.G2
	io = base.I64_extend_i32_u(jz+32) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = io | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = io | base.I64_extend_i32_u(h+8)
	jA = m.G1
	Fn217(m, jA+1824, h+16, bd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fw = cM + E
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fw
	aI = fw
	cO = fm
	fx = cG
	cP = cN
bY:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(cO))))
	if uint32((ak+-65)&255) < 26 {
		goto bZ
	}
	fy = 0
b0:
	jN = base.B2i32(-1 < ak)
	if -1 < ak {
		goto b1
	}
	aJ = 2
b2:
	if uint32(aJ) <= uint32(cP-aI) {
		fD = cP
		goto G
	}
	bg = b + 324
	jO = m.G0
	L = jO - 16
	m.G0 = L
	cQ = aJ + aI
	if uint32(aJ) <= uint32(cQ) {
		goto b3
	}
	fz = 0
	Fn257(m, fz, fz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if E == 0 {
		cM = bf
		cN = cL
		goto l
	}
	jM = *(*int32)(unsafe.Add(a, uint32(b)+328))
	base.MemoryCopy(m, jM+bf, fq, E)
	cM = bf
	cN = cL
	goto l
bN:
	if E == 0 {
		cM = f
		cN = cH
		goto l
	}
	bf = f
	cL = cH
	goto H
b4:
	jK = *(*int32)(unsafe.Add(a, uint32(b)+324))
	jL = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bf = jL
	cL = jK
	goto H
bO:
	ft = *(*int32)(unsafe.Add(a, uint32(be)))
	jF = *(*int32)(unsafe.Add(a, uint32(be)+4))
	fu = ft << 1
	if uint32(cI) < uint32(fu) {
		goto b5
	}
	cJ = cI
b6:
	fv = 8
	if uint32(fv) < uint32(cJ) {
		goto b7
	}
	cK = fv
b8:
	Fn2860(m, K+4, ft, jF, cK)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if jG != 1 {
		goto b9
	}
	jH = *(*int32)(unsafe.Add(a, uint32(K)+8))
	jI = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn257(m, jH, jI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	cJ = fu
	goto b6
b7:
	cK = cJ
	goto b8
b9:
	jJ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(be))) = cK
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = jJ
	m.G0 = K + 16
	goto b4
bZ:
	fy = 32
	goto b0
G:
	fE = fy | ak
	jV = *(*int32)(unsafe.Add(a, uint32(b)+328))
	fF = jV + aI
	if -1 < ak {
		fG = fE
		goto ca
	}
	jW = fE & 191
	*(*uint8)(unsafe.Add(a, uint32(fF)+1)) = uint8(jW)
	fG = int32(uint32(ak&192)>>6) | -64
ca:
	*(*uint8)(unsafe.Add(a, uint32(fF))) = uint8(fG)
	cT = aJ + aI
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cT
	fH = fx + -1
	if fH == 0 {
		aq = cT
		ar = fr
		goto a
	}
	aI = cT
	cO = cO + 1
	fx = fH
	cP = fD
	goto bY
b1:
	aJ = 1
	goto b2
cb:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+324))
	fD = jU
	goto G
b3:
	fA = *(*int32)(unsafe.Add(a, uint32(bg)))
	jP = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	fB = fA << 1
	if uint32(cQ) < uint32(fB) {
		goto cc
	}
	cR = cQ
cd:
	fC = 8
	if uint32(fC) < uint32(cR) {
		goto ce
	}
	cS = fC
cf:
	Fn2860(m, L+4, fA, jP, cS)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if jQ != 1 {
		goto cg
	}
	jR = *(*int32)(unsafe.Add(a, uint32(L)+8))
	jS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn257(m, jR, jS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	cR = fB
	goto cd
ce:
	cS = cR
	goto cf
cg:
	jT = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(bg))) = cS
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = jT
	m.G0 = L + 16
	goto cb
m:
	fM = cX + e
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fM
	bq = fM
	goto y
I:
	if e == 0 {
		cX = bi
		goto m
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	base.MemoryCopy(m, j6+bi, o, e)
	cX = bi
	goto m
bI:
	if e == 0 {
		cX = f
		goto m
	}
	bi = f
	goto I
ch:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bi = j5
	goto I
bJ:
	fJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	j0 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	fK = fJ << 1
	if uint32(cU) < uint32(fK) {
		goto ci
	}
	cV = cU
cj:
	fL = 8
	if uint32(fL) < uint32(cV) {
		goto ck
	}
	cW = fL
cl:
	Fn2860(m, N+4, fJ, j0, cW)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if j1 != 1 {
		goto cm
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	j3 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn257(m, j2, j3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	cV = fK
	goto cj
ck:
	cW = cV
	goto cl
cm:
	j4 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(bh))) = cW
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = j4
	m.G0 = N + 16
	goto ch
n:
	fR = c1 + e
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fR
	c2 = fR
	goto A
J:
	if e == 0 {
		c1 = bk
		goto n
	}
	kf = *(*int32)(unsafe.Add(a, uint32(b)+328))
	base.MemoryCopy(m, kf+bk, o, e)
	c1 = bk
	goto n
bF:
	if e == 0 {
		c1 = f
		goto n
	}
	bk = f
	goto J
cn:
	ke = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bk = ke
	goto J
bG:
	fO = *(*int32)(unsafe.Add(a, uint32(bj)))
	j9 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	fP = fO << 1
	if uint32(cY) < uint32(fP) {
		goto co
	}
	cZ = cY
cp:
	fQ = 8
	if uint32(fQ) < uint32(cZ) {
		goto cq
	}
	c0 = fQ
cr:
	Fn2860(m, O+4, fO, j9, c0)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if ka != 1 {
		goto cs
	}
	kb = *(*int32)(unsafe.Add(a, uint32(O)+8))
	kc = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn257(m, kb, kc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
co:
	cZ = fP
	goto cp
cq:
	c0 = cZ
	goto cr
cs:
	kd = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(bj))) = c0
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = kd
	m.G0 = O + 16
	goto cn
bf:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = b8 | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = b8 | base.I64_extend_i32_u(i+8)
	ko = m.G1
	Fn217(m, ko+1881, i+16, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	km = m.G2
	ir = base.I64_extend_i32_u(km+32) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ir | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ir | base.I64_extend_i32_u(i+8)
	kn = m.G1
	Fn217(m, kn+1881, i+16, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	kk = m.G2
	iq = base.I64_extend_i32_u(kk+32) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = iq | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = iq | base.I64_extend_i32_u(i+8)
	kl = m.G1
	Fn217(m, kl+1824, i+16, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = b9 | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = b9 | base.I64_extend_i32_u(j+8)
	kx = m.G1
	Fn217(m, kx+1881, j+16, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	kv = m.G2
	it = base.I64_extend_i32_u(kv+32) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = it | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = it | base.I64_extend_i32_u(j+8)
	kw = m.G1
	Fn217(m, kw+1881, j+16, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	kt = m.G2
	is = base.I64_extend_i32_u(kt+32) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = is | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = is | base.I64_extend_i32_u(j+8)
	ku = m.G1
	Fn217(m, ku+1824, j+16, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	if !(2048 <= uint32(s)) {
		al = 2
		goto B
	}
	if uint32(s) < 65536 {
		goto ct
	}
	fT = 4
cu:
	al = fT
	goto B
ct:
	fT = 3
	goto cu
C:
	kG = *(*int32)(unsafe.Add(a, uint32(b)+328))
	t = kG + aK
	if uint32(s) < 128 {
		goto cv
	}
	c7 = s&63 | -128
	fY = int32(uint32(s) >> 6)
	if 2048 <= uint32(s) {
		goto cw
	}
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(c7)
	kH = fY | 192
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(kH)
o:
	c8 = al + aK
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = c8
	f1 = fS + -4
	if f1 == 0 {
		aq = c8
		ar = e
		goto a
	}
	aK = c8
	c3 = c3 + 4
	fS = f1
	goto a5
a7:
	fV = *(*int32)(unsafe.Add(a, uint32(bp)))
	kB = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	fW = fV << 1
	if uint32(c4) < uint32(fW) {
		goto cx
	}
	c5 = c4
cy:
	fX = 8
	if uint32(fX) < uint32(c5) {
		goto cz
	}
	c6 = fX
cA:
	Fn2860(m, P+4, fV, kB, c6)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if kC != 1 {
		goto cB
	}
	kD = *(*int32)(unsafe.Add(a, uint32(P)+8))
	kE = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn257(m, kD, kE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	c5 = fW
	goto cy
cz:
	c6 = c5
	goto cA
cB:
	kF = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(bp))) = c6
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = kF
	m.G0 = P + 16
	goto C
cv:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(s)
	goto o
cw:
	fZ = int32(uint32(s) >> 12)
	f0 = fY&63 | -128
	if !(65535 < uint32(s)) {
		*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(c7)
		*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(f0)
		kI = fZ | 224
		*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(kI)
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(t)+3)) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(f0)
	kJ = fZ&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(kJ)
	kK = int32(uint32(s)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(kK)
	goto o
z:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(f7+dc))) = 757952120
	f8 = dc + 4
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = f8
	am = f8
	dd = r
	f9 = aj
	de = f7
	df = 0
cC:
	ga = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 128 <= uint32(ga) {
		S = am
		bt = de
		an = df
		goto K
	}
	kT = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if kT != am {
		dj = de
		goto L
	}
	bs = b + 324
	gb = 1
	kU = m.G0
	R = kU - 16
	m.G0 = R
	dg = gb + am
	if uint32(gb) <= uint32(dg) {
		goto cD
	}
	gc = 0
	Fn257(m, gc, gc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	kS = *(*int32)(unsafe.Add(a, uint32(b)+332))
	dc = kS
	goto z
a4:
	f4 = *(*int32)(unsafe.Add(a, uint32(br)))
	kN = *(*int32)(unsafe.Add(a, uint32(br)+4))
	f5 = f4 << 1
	if uint32(c9) < uint32(f5) {
		goto cF
	}
	da = c9
cG:
	f6 = 8
	if uint32(f6) < uint32(da) {
		goto cH
	}
	db = f6
cI:
	Fn2860(m, Q+4, f4, kN, db)
	a = m.M
	kO = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if kO != 1 {
		goto cJ
	}
	kP = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	kQ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Fn257(m, kP, kQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	da = f5
	goto cG
cH:
	db = da
	goto cI
cJ:
	kR = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(br))) = db
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = kR
	m.G0 = Q + 16
	goto cE
cK:
	dk = aj + -4
	if 15412 < uint32(dk) {
		goto cL
	}
	gj = int32(uint32(dk) >> 2)
	if an == 0 {
		dp = S
		gr = bt
		goto M
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if k1 != S {
		do = bt
		goto N
	}
	bu = b + 324
	gk = 1
	k2 = m.G0
	T = k2 - 16
	m.G0 = T
	dl = gk + S
	if uint32(gk) <= uint32(dl) {
		goto cM
	}
	gl = 0
	Fn257(m, gl, gl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	gi = f9 + -4
	if gi != 0 {
		am = S
		dd = dd + 4
		f9 = gi
		de = bt
		df = an
		goto cC
	}
	goto cK
L:
	*(*uint8)(unsafe.Add(a, uint32(dj+am))) = uint8(ga)
	gg = 1
	gh = am + gg
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gh
	S = gh
	bt = dj
	an = df + gg
	goto K
cN:
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	dj = k0
	goto L
cD:
	gd = *(*int32)(unsafe.Add(a, uint32(bs)))
	kV = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	ge = gd << 1
	if uint32(dg) < uint32(ge) {
		goto cO
	}
	dh = dg
cP:
	gf = 8
	if uint32(gf) < uint32(dh) {
		goto cQ
	}
	di = gf
cR:
	Fn2860(m, R+4, gd, kV, di)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if kW != 1 {
		goto cS
	}
	kX = *(*int32)(unsafe.Add(a, uint32(R)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn257(m, kX, kY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	dh = ge
	goto cP
cQ:
	di = dh
	goto cR
cS:
	kZ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(bs))) = di
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = kZ
	m.G0 = R + 16
	goto cN
cL:
	lA = m.G2
	dW = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = base.I64_extend_i32_u(lA+8)<<32 | base.I64_extend_i32_u(dW+523480)
	lB = m.G0
	G = lB - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = b + 1464
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = dW + 3107
	lC = 1
	*(*uint16)(unsafe.Add(a, uint32(G)+28)) = uint16(lC)
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = dW + 523488
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = G + 12
	Fn2771(m, G+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if uint32(gj) < uint32(an) {
		aq = dp
		ar = e
		goto a
	}
	gs = dp
	gt = 72
	F = 128
	gu = gr
	gv = 0
	dq = an
cT:
	dr = aj
	ds = r
	bv = r + 4
	bw = dk
cU:
	if dr == 0 {
		goto cV
	}
	gw = -4
	gx = 4
	bx = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = ds + gx
	if uint32(bx) < uint32(F) {
		dr = dr + gw
		ds = dt
		bv = bv + gx
		bw = bw + gw
		goto cU
	}
	if dt == cE {
		ap = bx
		goto O
	}
	gy = cE - dt
	if uint32(gy) < 16 {
		gF = 0
		gG = bx
		goto cW
	}
	gz = 2
	ao = bv
	gA = 0
	by = bx
cX:
	du = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(by) < uint32(du) {
		goto cY
	}
	gB = du
cZ:
	if uint32(du) < uint32(F) {
		goto c0
	}
	bz = gB
c1:
	dv = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	if uint32(bz) < uint32(dv) {
		goto c2
	}
	gC = dv
c3:
	if uint32(dv) < uint32(F) {
		goto c4
	}
	bA = gC
c5:
	dw = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	if uint32(bA) < uint32(dw) {
		goto c6
	}
	gD = dw
c7:
	if uint32(dw) < uint32(F) {
		goto c8
	}
	bB = gD
c9:
	dx = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	if uint32(bB) < uint32(dx) {
		goto da
	}
	gE = dx
db:
	if uint32(dx) < uint32(F) {
		goto dc
	}
	bC = gE
dd:
	dy = gA + 4
	if int32(uint32(bw)>>(uint(gz)%32))&1073741820 != dy {
		ao = ao + 16
		gA = dy
		by = bC
		goto cX
	}
	if int32(uint32(gy)>>(uint(gz)%32))&3 == 0 {
		ap = bC
		goto O
	}
	gF = dy
	gG = bC
cW:
	dz = bv + gF<<2
	gH = bw & 12
	bD = gG
de:
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	if uint32(bD) < uint32(dA) {
		goto df
	}
	gI = dA
dg:
	if uint32(dA) < uint32(F) {
		goto dh
	}
	dB = gI
di:
	gJ = gH + -4
	if gJ != 0 {
		dz = dz + 4
		gH = gJ
		bD = dB
		goto de
	}
	ap = dB
O:
	bE = gs
	U = gt
	bF = gu
	dC = r
	bG = dq
	gK = (ap-F)*(dq+1) + gv
dj:
	gL = *(*int32)(unsafe.Add(a, uint32(dC)))
	aL = gK + base.B2i32(uint32(gL) < uint32(ap))
	if gL != ap {
		bM = bE
		dS = U
		dT = bF
		bN = bG
		dU = aL
		goto P
	}
	gM = 36
	gN = 26
	gO = U + gN
	if uint32(gM) < uint32(gO) {
		goto dk
	}
	gP = gN
dl:
	if uint32(U) < 36 {
		goto dm
	}
	dD = 1
dn:
	if uint32(dD) <= uint32(aL) {
		goto do
	}
	aP = bE
	bK = aL
	g2 = bF
dp:
	if 26 <= uint32(bK) {
		goto dq
	}
	g3 = 97
dr:
	ll = g3 + bK
	lm = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if lm != aP {
		dN = g2
		goto Q
	}
	bL = b + 324
	g4 = 1
	ln = m.G0
	W = ln - 16
	m.G0 = W
	dK = g4 + aP
	if uint32(g4) <= uint32(dK) {
		goto ds
	}
	g5 = 0
	Fn257(m, g5, g5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	k9 = 45
	*(*uint8)(unsafe.Add(a, uint32(do+S))) = uint8(k9)
	gq = S + 1
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gq
	dp = gq
	gr = do
	goto M
dt:
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	do = k8
	goto N
cM:
	gm = *(*int32)(unsafe.Add(a, uint32(bu)))
	k3 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	gn = gm << 1
	if uint32(dl) < uint32(gn) {
		goto du
	}
	dm = dl
dv:
	gp = 8
	if uint32(gp) < uint32(dm) {
		goto dw
	}
	dn = gp
dx:
	Fn2860(m, T+4, gm, k3, dn)
	a = m.M
	k4 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if k4 != 1 {
		goto dy
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	k6 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Fn257(m, k5, k6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
du:
	dm = gn
	goto dv
dw:
	dn = dm
	goto dx
dy:
	k7 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(bu))) = dn
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = k7
	m.G0 = T + 16
	goto dt
cV:
	ly = m.G1
	lz = m.G1
	Fn296(m, lz+76155, 43, ly+523064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	hi = m.G1
	Fn217(m, hi+140821, 29, hi+523096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	gB = by
	goto cZ
c0:
	bz = by
	goto c1
c2:
	gC = bz
	goto c3
c4:
	bA = bz
	goto c5
c6:
	gD = bA
	goto c7
c8:
	bB = bA
	goto c9
da:
	gE = bB
	goto db
dc:
	bC = bB
	goto dd
df:
	gI = bD
	goto dg
dh:
	dB = bD
	goto di
dA:
	dV = 1
	if uint32(gj) < uint32(bN) {
		aR = bM
		bQ = dV
		bR = e
		goto d
	}
	gs = bM
	gt = dS
	F = ap + dV
	gu = dT
	gv = dU + dV
	dq = bN
	goto cT
P:
	hh = dC + 4
	if hh != cE {
		bE = bM
		U = dS
		bF = dT
		dC = hh
		bG = bN
		gK = dU
		goto dj
	}
	goto dA
do:
	aM = bE
	aN = dD
	aO = 72
	gQ = aL
	gR = bF
dB:
	if aN == 36 {
		goto dC
	}
	gS = gQ - aN
	gT = 36 - aN
	bH = base.I32_div_u_s(gS, gT)
	dE = gS - bH*gT + aN
	if 26 <= uint32(dE) {
		goto dD
	}
	gU = 97
dE:
	lc = gU + dE
	ld = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if aM != ld {
		bJ = gR
		goto R
	}
	bI = b + 324
	gV = 1
	le = m.G0
	V = le - 16
	m.G0 = V
	dF = gV + aM
	if uint32(gV) <= uint32(dF) {
		goto dF
	}
	gW = 0
	Fn257(m, gW, gW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	gP = gM - U
	goto dl
dm:
	dD = gP
	goto dn
dG:
	g1 = m.G1
	Fn217(m, g1+140821, 29, g1+523096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	if 36 <= uint32(dE) {
		goto dG
	}
	gU = 22
	goto dE
dC:
	la = m.G1
	lb = m.G1
	Fn217(m, lb+76458, 115, la+523080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*uint8)(unsafe.Add(a, uint32(bJ+aM))) = uint8(lc)
	dI = aM + 1
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dI
	if uint32(aO) < uint32(gO) {
		goto dH
	}
	g0 = 26
dI:
	if uint32(U) < uint32(aO) {
		goto dJ
	}
	dJ = 1
dK:
	if uint32(bH) < uint32(dJ) {
		aP = dI
		bK = bH
		g2 = bJ
		goto dp
	}
	aM = dI
	aN = dJ
	aO = aO + 36
	gQ = bH
	gR = bJ
	goto dB
dL:
	lk = *(*int32)(unsafe.Add(a, uint32(b)+328))
	bJ = lk
	goto R
dF:
	gX = *(*int32)(unsafe.Add(a, uint32(bI)))
	lf = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	gY = gX << 1
	if uint32(dF) < uint32(gY) {
		goto dM
	}
	dG = dF
dN:
	gZ = 8
	if uint32(gZ) < uint32(dG) {
		goto dO
	}
	dH = gZ
dP:
	Fn2860(m, V+4, gX, lf, dH)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if lg != 1 {
		goto dQ
	}
	lh = *(*int32)(unsafe.Add(a, uint32(V)+8))
	li = *(*int32)(unsafe.Add(a, uint32(V)+12))
	Fn257(m, lh, li)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	dG = gY
	goto dN
dO:
	dH = dG
	goto dP
dQ:
	lj = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(bI))) = dH
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = lj
	m.G0 = V + 16
	goto dL
dH:
	g0 = 0 - U + aO
	goto dI
dJ:
	dJ = g0
	goto dK
dq:
	if 36 <= uint32(bK) {
		goto dz
	}
	g3 = 22
	goto dr
Q:
	*(*uint8)(unsafe.Add(a, uint32(dN+aP))) = uint8(ll)
	g9 = 1
	ha = aP + g9
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ha
	dO = bG + g9
	if dO == 0 {
		goto dR
	}
	if bG == an {
		goto dS
	}
	hb = 2
dT:
	hc = base.I32_div_u_s(aL, hb)
	lu = base.I32_div_u_s(hc, dO)
	dP = hc + lu
	if 456 <= uint32(dP) {
		goto dU
	}
	dR = dP
	hg = 0
dV:
	lx = base.I32_div_u_s(dR*36&65532, (dR+38)&65535)
	bM = ha
	dS = hg + lx
	dT = dN
	bN = dO
	dU = 0
	goto P
dW:
	lt = *(*int32)(unsafe.Add(a, uint32(b)+328))
	dN = lt
	goto Q
ds:
	g6 = *(*int32)(unsafe.Add(a, uint32(bL)))
	lo = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	g7 = g6 << 1
	if uint32(dK) < uint32(g7) {
		goto dX
	}
	dL = dK
dY:
	g8 = 8
	if uint32(g8) < uint32(dL) {
		goto dZ
	}
	dM = g8
d0:
	Fn2860(m, W+4, g6, lo, dM)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if lp != 1 {
		goto d1
	}
	lq = *(*int32)(unsafe.Add(a, uint32(W)+8))
	lr = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn257(m, lq, lr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	dL = g7
	goto dY
dZ:
	dM = dL
	goto d0
d1:
	ls = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(bL))) = dM
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = ls
	m.G0 = W + 16
	goto dW
dU:
	dQ = dP
	hd = 0
d2:
	he = hd + 36
	hf = base.I32_div_u_s(dQ, int32(35))
	if 15959 < uint32(dQ) {
		dQ = hf
		hd = he
		goto d2
	}
	dR = hf
	hg = he
	goto dV
dR:
	lv = m.G1
	lw = m.G1
	Fn217(m, lw+203491, 51, lv+523464)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	hb = 700
	goto dT
d3:
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	aQ = lJ
	goto j
a3:
	hk = *(*int32)(unsafe.Add(a, uint32(bO)))
	lE = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	hl = hk << 1
	if uint32(dX) < uint32(hl) {
		goto d4
	}
	dY = dX
d5:
	hm = 8
	if uint32(hm) < uint32(dY) {
		goto d6
	}
	dZ = hm
d7:
	Fn2860(m, X+4, hk, lE, dZ)
	a = m.M
	lF = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if lF != 1 {
		goto d8
	}
	lG = *(*int32)(unsafe.Add(a, uint32(X)+8))
	lH = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Fn257(m, lG, lH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	dY = hl
	goto d5
d6:
	dZ = dY
	goto d7
d8:
	lI = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(bO))) = dZ
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = lI
	m.G0 = X + 16
	goto d3
at:
	ho = x + -1
	if ho == 0 {
		goto d9
	}
	lN = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	if lN <= -65 {
		goto ea
	}
	Fn3935(m, b+336, k+1, x+-2)
	a = m.M
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+336)))
	if lO == 0 {
		goto eb
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+337)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(lP)
	lQ = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(lQ)
	goto t
ea:
	lT = m.G1
	Fn2784(m, k, x, 1, ho, lT+595944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	lS = m.G1
	Fn2784(m, k, x, 1, 0, lS+595944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	hp = b + 337
	mT = *(*int64)(unsafe.Add(a, uint32(hp)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+9)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(hp)))
	*(*int64)(unsafe.Add(a, uint32(l0)+1)) = mU
	lR = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(lR)
	goto t
q:
	lY = *(*int32)(unsafe.Add(a, uint32(n)+324))
	if lY == 0 {
		goto ec
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(n)+328))
	m.Env.Free(m, lZ)
	a = m.M
ec:
	d0 = Y
	d1 = Z
	bS = n
	d2 = aa
	hr = as
	d3 = ab
	hs = ac
	ht = au
	d4 = -2
	goto s
ai:
	if ad == 0 {
		goto aj
	}
	goto q
am:
	hu = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+372)) = uint16(hu)
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = w
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = d5
	*(*uint8)(unsafe.Add(a, uint32(c)+360)) = uint8(hu)
	hv = 46
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = hv
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = d5
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = hv
	Fn3936(m, c+48, c+336)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if hw == d5 {
		goto ed
	}
	hx = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if hx != 0 {
		d6 = hw
		d7 = hx
		goto ee
	}
	Fn3936(m, c+40, c+336)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if hy == 0 {
		goto S
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if hz == 0 {
		goto S
	}
	d6 = hy
	d7 = hz
ee:
	bX = 0
ef:
	if d7 == bX {
		goto T
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(d6+bX))))
	if uint32((md+-48)&255) < 10 {
		bX = bX + 1
		goto ef
	}
	Fn3937(m, c+32, d6, d7)
	a = m.M
	me = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if me != 2 {
		goto T
	}
S:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bW
	mf = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(mf)
U:
	mQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	ie = 0
	if bV&base.B2i32(ie < mQ) == ie {
		aV = c
		goto c
	}
	ij = c
	ik = bU
	goto ao
eg:
	if eg == 0 {
		b4 = ef
		goto g
	}
	m.Env.Free(m, ax)
	a = m.M
	b4 = ef
	goto g
V:
	ic = m.G1
	mN = m.G0
	az = mN - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 27
	*(*int32)(unsafe.Add(a, uint32(az))) = ic + 476230
	mO = m.G2
	id = 8
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = base.I64_extend_i32_u(mO+id)<<32 | base.I64_extend_i32_u(az)
	mP = m.G1
	Fn217(m, mP+3861, az+id, ic+596680)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	mL = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if mL == 0 {
		goto eh
	}
	mM = *(*int32)(unsafe.Add(a, uint32(c)+340))
	m.Env.Free(m, mM)
	a = m.M
eh:
	b4 = 3
	goto g
W:
	if eg == 0 {
		goto ei
	}
	m.Env.Free(m, ax)
	a = m.M
ei:
	if b1 == 0 {
		goto V
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+340))
	hR = -1
	ep = b1 + hR
	hS = ep << 2
	b2 = *(*int32)(unsafe.Add(a, uint32(aT+hS)))
	if uint32(int32(uint32(hR)>>(uint(ep<<3)%32))) < uint32(b2) {
		goto f
	}
	b3 = 0
ej:
	if hS != b3 {
		goto ek
	}
	if ep == 0 {
		aU = b2
		goto X
	}
	hT = (b1 + 1073741822) & 1073741823
	hU = hT + 1
	hV = 3
	hW = hU & hV
	if uint32(hV) <= uint32(hT) {
		goto el
	}
	h3 = aT
	h4 = 0
	h5 = b2
em:
	es = h3
	et = 24 - h4<<3
	h6 = hW
	h7 = h5
en:
	mJ = *(*int32)(unsafe.Add(a, uint32(es)))
	h8 = int32(int64(mJ<<(uint(et&24)%32)) + int64(h7))
	h9 = h6 + -1
	if h9 != 0 {
		es = es + 4
		et = et + -8
		h6 = h9
		h7 = h8
		goto en
	}
	aU = h8
X:
	m.Env.Free(m, aT)
	a = m.M
	ia = 1
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ia)
	ib = 8
	*(*int32)(unsafe.Add(a, uint32(v)+1)) = int32(uint32((aU^base.I32_rotr(aU, int32(16)))&-16711936)>>(uint(ib)%32)) ^ base.I32_rotr(aU, ib)
	if bW < ia {
		goto U
	}
	m.Env.Free(m, av)
	a = m.M
	goto U
eo:
	Fn194(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	mD = m.G1
	mE = m.G1
	Fn296(m, mE+76155, 43, mD+596744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	hA = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+104)) = uint16(hA)
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = w
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = d8
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(hA)
	hB = 46
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = hB
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d8
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = hB
	Fn994(m, c+24, c+68)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if hC == d8 {
		goto V
	}
	mg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aS = m.Env.Malloc(m, int32(32))
	a = m.M
	if aS == 0 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = mg
	*(*int32)(unsafe.Add(a, uint32(aS))) = hC
	hD = 1
	*(*int32)(unsafe.Add(a, uint32(c)+1368)) = hD
	*(*int32)(unsafe.Add(a, uint32(c)+1364)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+1360)) = 4
	mV = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = mZ
	aw = hD
	d9 = 12
	hE = aS
ep:
	Fn994(m, c+16, c+336)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if hF == 0 {
		goto eq
	}
	mh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mi = *(*int32)(unsafe.Add(a, uint32(c)+1360))
	if aw != mi {
		ee = hE
		goto Y
	}
	bY = c + 1360
	hG = 1
	mj = m.G0
	ae = mj - 16
	m.G0 = ae
	ea = hG + aw
	if uint32(hG) <= uint32(ea) {
		goto er
	}
	hH = 0
	Fn257(m, hH, hH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eq:
	ef = 3
	eg = *(*int32)(unsafe.Add(a, uint32(c)+1360))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+1364))
	mq = *(*int32)(unsafe.Add(a, uint32(ax+aw<<(uint(ef)%32)+-4)))
	eh = aw - base.B2i32(mq == 0)
	if 4 < uint32(eh) {
		goto eg
	}
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = ei
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = 17179869184
	if eh == ei {
		b1 = ei
		goto W
	}
	hM = 0
	bZ = ax
	ej = hM
	ek = hM
	hN = 4
es:
	mr = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ms = *(*int32)(unsafe.Add(a, uint32(bZ+4)))
	Fn3937(m, c+8, mr, ms)
	a = m.M
	mt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch mt {
	case 0, 2:
		goto et
	default:
	}
	mu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mv = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if ej != mv {
		en = hN
		goto Z
	}
	b0 = c + 336
	mw = m.G0
	af = mw - 16
	m.G0 = af
	el = 4
	hO = *(*int32)(unsafe.Add(a, uint32(b0)))
	mx = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	hP = hO << 1
	if uint32(el) < uint32(hP) {
		goto eu
	}
	em = el
ev:
	Fn2826(m, af+el, hO, mx, em)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if my != 1 {
		goto ew
	}
	mz = *(*int32)(unsafe.Add(a, uint32(af)+8))
	mA = *(*int32)(unsafe.Add(a, uint32(af)+12))
	Fn257(m, mz, mA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	hK = ee + d9
	*(*int32)(unsafe.Add(a, uint32(hK))) = mh
	*(*int32)(unsafe.Add(a, uint32(hK+-4))) = hF
	hL = aw + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1368)) = hL
	aw = hL
	d9 = d9 + 8
	hE = ee
	goto ep
ex:
	mp = *(*int32)(unsafe.Add(a, uint32(c)+1364))
	ee = mp
	goto Y
er:
	eb = 4
	hI = *(*int32)(unsafe.Add(a, uint32(bY)))
	mk = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	hJ = hI << 1
	if uint32(ea) < uint32(hJ) {
		goto ey
	}
	ec = ea
ez:
	if uint32(ec) < uint32(eb) {
		goto eA
	}
	ed = ec
eB:
	Fn3910(m, ae+eb, hI, mk, ed, 4, 8)
	a = m.M
	ml = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if ml != 1 {
		goto eC
	}
	mm = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	mn = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	Fn257(m, mm, mn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	ec = hJ
	goto ez
eA:
	ed = eb
	goto eB
eC:
	mo = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(bY))) = ed
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = mo
	m.G0 = ae + 16
	goto ex
et:
	if eg == 0 {
		goto f
	}
	m.Env.Free(m, ax)
	a = m.M
	goto f
Z:
	*(*int32)(unsafe.Add(a, uint32(en+ek))) = mu
	eo = ej + 1
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = eo
	hQ = bZ + 8
	if hQ != ax+eh<<3 {
		bZ = hQ
		ej = eo
		ek = ek + 4
		hN = en
		goto es
	}
	b1 = eo
	goto W
eD:
	mC = *(*int32)(unsafe.Add(a, uint32(c)+340))
	en = mC
	goto Z
eu:
	em = hP
	goto ev
ew:
	mB = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(b0))) = em
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = mB
	m.G0 = af + 16
	goto eD
ek:
	mK = *(*int32)(unsafe.Add(a, uint32(aT+b3)))
	if uint32(mK) <= 255 {
		b3 = b3 + 4
		goto ej
	}
	goto f
el:
	ay = aT
	hX = 0
	hY = b2
eE:
	mF = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	hZ = 8
	mG = *(*int32)(unsafe.Add(a, uint32(ay+hZ)))
	h0 = 4
	mH = *(*int32)(unsafe.Add(a, uint32(ay+h0)))
	h1 = 16
	mI = *(*int32)(unsafe.Add(a, uint32(ay)))
	eq = mF + (mG<<(uint(hZ)%32) + (mH<<(uint(h1)%32) + (mI<<24 + hY)))
	h2 = ay + h1
	er = hX + h0
	if hU&2147483644 != er {
		ay = h2
		hX = er
		hY = eq
		goto eE
	}
	if hW == 0 {
		aU = eq
		goto X
	}
	h3 = h2
	h4 = er
	h5 = eq
	goto em
}
