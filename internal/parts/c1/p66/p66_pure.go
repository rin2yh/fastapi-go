//go:build !arm64 && !amd64

package p66

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p65"
	"unsafe"
)

func Fn951(m *base.Module) int32 {
	a := m.M
	var aI, b, S, c, F, aJ, aK, aL, aM, aN, T, G, aO, aP, aQ, aR int32
	var aS, U, n, aT, aU, aV, aW, aX, aY, aZ, a0, V, o, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, W, p, a9, ba, bb, bc, bd, be, bf, bg, X int32
	var z, bh, bi, bj, bk, bl, bm, Y, A, bn, bo, bp, bq, br, bs, Z int32
	var B, bt, bu, bv, bw, bx, by, aa, H, bz, bA, bB, bC, bD, ab, q int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, ac, I, bM, bN, bO, bP, bQ, ad int32
	var l, bR, bS, bT, bU, bV, bW, bX, bY, ae, e, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, af, g, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, ag, J, co, cp, cq, cr, cs, ah, v, ct int32
	var cu, O, cv, cw, cx, cy, ai, C, cz, cA, cB, cC, cD, cE, aj, h int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, ak, d, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, P, al, am, c4, c5 int32
	var c6, c7, an, D, c8, c9, da, db, dc, dd, ao, i, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, ap, r, dp, dq, dr, ds, dt, du, dv int32
	var aq, E, dw, dx, dy, dz, dA, dB, ar, s, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, as, f, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, at, j, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, au, K, d7 int32
	var d8, d9, ea, eb, av, L, ec, ed, ee, ef, eg, aw, k, eh, ei, ej int32
	var ek, el, em, en, eo, ep, eq, ax, w, er, es, et, eu, ev, ew, ex int32
	var ay, t, ey, ez, eA, eB, eC, eD, eE, eF, az, x, eG, eH, eI, eJ int32
	var eK, eL, eM, aA, y, eN, eO, eP, eQ, eR, eS, eT, aB, u, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, aC, aD, aE, Q, aF, R, aG, aH, N int32
	var e2, e3, e4, e5 int64
	aI = m.G0
	b = aI - 256
	m.G0 = b
	S = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		N = S
		goto b
	}
	F = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2])))
	aM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3])))
	aN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	T = Fn970(m, b+140, b+144, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[5]))) = T
	if T == 0 {
		goto a
	}
	G = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2])))
	aR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3])))
	aS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8])))
	U = Fn970(m, b+136, b+144, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[9]))) = U
	if U == 0 {
		goto a
	}
	n = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16])))
	V = Fn970(m, b+132, b+144, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17]))) = V
	if V == 0 {
		goto a
	}
	o = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[23])))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24])))
	W = Fn970(m, b+128, b+144, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[25]))) = W
	if W == 0 {
		goto a
	}
	p = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[29])))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[30])))
	X = Fn970(m, b+124, b+144, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[31]))) = X
	if X == 0 {
		goto a
	}
	z = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2])))
	bl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34])))
	bm = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[35])))
	Y = Fn970(m, b+120, b+144, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[36]))) = Y
	if Y == 0 {
		goto a
	}
	A = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2])))
	br = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[39])))
	bs = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[40])))
	Z = Fn970(m, b+116, b+144, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[41]))) = Z
	if Z == 0 {
		goto a
	}
	B = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	bx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	by = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[45])))
	aa = Fn970(m, b+112, b+144, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[46]))) = aa
	if aa == 0 {
		goto a
	}
	H = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[2])))
	bC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[48])))
	bD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[49])))
	ab = Fn970(m, b+108, b+144, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[50]))) = ab
	if ab == 0 {
		goto a
	}
	q = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[2])))
	bK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[55])))
	bL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[56])))
	ac = Fn970(m, b+104, b+144, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[57]))) = ac
	if ac == 0 {
		goto a
	}
	I = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2])))
	bP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[59])))
	bQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[60])))
	ad = Fn970(m, b+100, b+144, bO, bP, bQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[61]))) = ad
	if ad == 0 {
		goto a
	}
	l = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bR
	e2 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = e2
	bS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	bX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[66])))
	bY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	ae = Fn970(m, b+96, b+144, bW, bX, bY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68]))) = ae
	if ae == 0 {
		goto a
	}
	e = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	af = Fn970(m, b+92, b+144, b9, ca, cb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79]))) = af
	if af == 0 {
		goto a
	}
	g = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	cl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	cn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cn
	ag = Fn970(m, b+88, b+144, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83]))) = ag
	if ag == 0 {
		goto a
	}
	J = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[2])))
	cr = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[85])))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[86])))
	ah = Fn970(m, b+84, b+144, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[87]))) = ah
	if ah == 0 {
		goto a
	}
	v = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cu
	O = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	cv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[91])))
	cy = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[92])))
	ai = Fn970(m, b+80, b+144, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[93]))) = ai
	if ai == 0 {
		goto a
	}
	C = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2])))
	cD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[97])))
	cE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[98])))
	aj = Fn970(m, b+76, b+144, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[99]))) = aj
	if aj == 0 {
		goto a
	}
	h = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	cO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cP
	ak = Fn970(m, b+72, b+144, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108]))) = ak
	if ak == 0 {
		goto a
	}
	d = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cW
	e3 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = e3
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c3
	e4 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e4
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = P
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = P
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = am
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	an = Fn970(m, b+68, b+144, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127]))) = an
	if an == 0 {
		goto a
	}
	D = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = da
	db = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[2])))
	dc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[130])))
	dd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[131])))
	ao = Fn970(m, b+64, b+144, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[132]))) = ao
	if ao == 0 {
		goto a
	}
	i = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = de
	df = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	dm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[137])))
	dn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[138])))
	do = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do
	ap = Fn970(m, b+60, b+144, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140]))) = ap
	if ap == 0 {
		goto a
	}
	r = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ds
	e5 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = base.I64_rotl(e5, int64(32))
	dt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	du = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[144])))
	dv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[145])))
	aq = Fn970(m, b+56, b+144, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[146]))) = aq
	if aq == 0 {
		goto a
	}
	E = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[2])))
	dA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[149])))
	dB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[150])))
	ar = Fn970(m, b+52, b+144, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[151]))) = ar
	if ar == 0 {
		goto a
	}
	s = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[156])))
	dJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[157])))
	as = Fn970(m, b+48, b+144, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[158]))) = as
	if as == 0 {
		goto a
	}
	f = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	dV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	dW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	at = Fn970(m, b+44, b+144, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166]))) = at
	if at == 0 {
		goto a
	}
	j = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[171])))
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[172])))
	au = Fn970(m, b+40, b+144, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173]))) = au
	if au == 0 {
		goto a
	}
	K = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	ea = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[175])))
	eb = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[176])))
	av = Fn970(m, b+36, b+144, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[177]))) = av
	if av == 0 {
		goto a
	}
	L = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[2])))
	ef = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[179])))
	eg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[180])))
	aw = Fn970(m, b+32, b+144, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[181]))) = aw
	if aw == 0 {
		goto a
	}
	k = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = el
	em = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = em
	en = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	ep = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[187])))
	eq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[188])))
	ax = Fn970(m, b+28, b+144, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189]))) = ax
	if ax == 0 {
		goto a
	}
	w = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = er
	es = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = es
	et = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	ew = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[191])))
	ex = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[192])))
	ay = Fn970(m, b+24, b+144, ev, ew, ex, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[193]))) = ay
	if ay == 0 {
		goto a
	}
	t = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[2])))
	eE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[196])))
	eF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[197])))
	az = Fn970(m, b+20, b+144, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[198]))) = az
	if az == 0 {
		goto a
	}
	x = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	eL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[201])))
	eM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[202])))
	aA = Fn970(m, b+16, b+144, eK, eL, eM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[203]))) = aA
	if aA == 0 {
		goto a
	}
	y = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	eS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[205])))
	eT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[206])))
	aB = Fn970(m, b+12, b+144, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[207]))) = aB
	if aB == 0 {
		goto a
	}
	u = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[213])))
	e1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[214])))
	aC = Fn970(m, b+8, b+144, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[215]))) = aC
	if aC == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		N = 0
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	Q = 0
	if aE == Q {
		aH = Q
		goto c
	}
	N = Q
b:
	m.G0 = b + 256
	return N
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	N = aH
	goto b
a:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		N = S
		goto b
	}
	R = -1
	aG = aF + R
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		N = R
		goto b
	}
	aH = R
	goto c
}
func Fn2136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cO, b, aE, cP, aj, aF, cQ, cR, c, o, aG, aH, cS, cT, cU, cV int32
	var cW, aI, aJ, ak, cX, cY, cZ, c0, c1, aK, c2, aL, c3, c4, A, aM int32
	var al, c5, c6, c7, c8, aN, c9, da, aO, am, R, db, dc, dd, d, aP int32
	var de, an, df, I, aQ, aR, dg, dh, di, aS, p, dj, aT, dk, aU, dl int32
	var dm, q, ao, aV, aW, dn, aX, do, aY, dp, dq, B, aZ, a0, a1, a2 int32
	var a3, dr, a4, ds, a5, dt, du, i, ap, dv, dw, a6, S, a7, dx, a8 int32
	var dy, dz, dA, aq, T, a9, ba, bb, bc, bd, dB, ar, dC, J, be, bf int32
	var dD, dE, dF, bg, r, dG, bh, dH, bi, dI, dJ, s, as, bj, bk, dK int32
	var bl, dL, bm, dM, dN, C, bn, bo, bp, bq, br, dO, bs, dP, bt, dQ int32
	var dR, j, at, dS, dT, bu, U, bv, dU, bw, dV, dW, dX, au, V, bx int32
	var by, bz, bA, bB, dY, av, dZ, K, bC, bD, d0, d1, d2, bE, t, d3 int32
	var bF, d4, bG, d5, d6, u, aw, bH, bI, d7, bJ, d8, bK, d9, ea, D int32
	var bL, bM, bN, bO, bP, bQ, eb, bR, ec, bS, ed, ee, k, ax, ef, eg int32
	var bT, W, bU, eh, bV, ei, ej, ek, ay, X, bW, bX, bY, bZ, el, em int32
	var E, az, en, eo, w, ep, b0, eq, b1, er, es, v, b2, b3, et, b4 int32
	var eu, b5, ev, ew, F, b6, b7, b8, b9, ca, cb, ex, cc, ey, cd, ez int32
	var eA, l, ce, aA, eB, cf, cg, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, Y, eN, Z, aB, ch, x, eO, eP, L, ci, cj, N, eQ, eR int32
	var ck, cl, y, z, eS, cm, eT, cn, eU, eV, n, aC, eW, eX, co, aa int32
	var cp, eY, cq, eZ, e0, e1, aD, ab, cr, cs, ct, cu, ac, cv, cw, cx int32
	var cy, ad, ae, cz, af, cA, cB, f, g, h, e, cC, O, P, cD, cE int32
	var G, H, cF, cG, ag, cH, cI, ah, cJ, cK, ai, cL, cM, cN, Q int32
	var e2 int64
	_, _, _ = cW, c0, dd
	cO = m.G0
	b = cO - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aE = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cP
	e2 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e2
	if l3 == 0 {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto d
	}
	if aj == 0 {
		goto s
	}
	if l2 != 0 {
		goto t
	}
	aF = 0
	cQ = m.G1
	cR = Fn2072(m, l3, l1+l2<<2, b+56, b+72, aF, aj, cQ+23617)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cR < aF {
		goto V
	}
	if c != 0 {
		goto W
	}
	aG = b + 56
X:
	aH = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aG)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH + 23617
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cT
	cU = m.G10
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, aH+84514, b+48)
	a = m.M
V:
	if c == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai == 0 {
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cL {
		goto n
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cM
	if cM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	cN = m.G1
	Fn1806(m, cN+23590, 677, cN+2056)
	a = m.M
	Q = 0
f:
	m.G0 = b + 80
	return Q
g:
	if H == 0 {
		goto o
	}
	cF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cF {
		goto o
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cG
	if cG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah == 0 {
		Q = G
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cJ {
		Q = G
		goto f
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cK
	if cK != 0 {
		Q = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	Q = G
	goto f
q:
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cD {
		G = O
		H = P
		goto g
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cE
	if cE != 0 {
		G = O
		H = P
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	G = O
	H = P
	goto g
a:
	Fn1763(m, f)
	a = m.M
	Fn1763(m, g)
	a = m.M
	cC = m.G1
	Fn1806(m, cC+23590, h, cC+2056)
	a = m.M
	if A == 0 {
		G = aM
		H = e
		goto g
	}
	O = aM
	P = e
	goto q
u:
	aP = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[219])))
	an = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[220])))
	df = *(*int32)(unsafe.Add(a, uint32(an)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, de, an, df)
	a = m.M
	if I == 0 {
		goto Y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		p = I
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ + 1
	p = I
v:
	dj = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[221])))
	dk = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if aU == 0 {
		goto Z
	}
	dl = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, p, aT)
	a = m.M
	q = dl
aa:
	ao = 680
	if q == 0 {
		y = p
		z = ao
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	dn = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[222])))
	do = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if aY == 0 {
		goto ab
	}
	dp = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, q, aX)
	a = m.M
	B = dp
ac:
	if B == 0 {
		ad = q
		ae = ao
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto x
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	a1 = Fn2087(m, d, B)
	a = m.M
	if a1 < 0 {
		y = B
		z = ao
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if a1 == 0 {
		goto ad
	}
	dr = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[223])))
	ds = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if a5 == 0 {
		goto ae
	}
	dt = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, o, a4)
	a = m.M
	i = dt
af:
	ap = 681
	if i == 0 {
		af = ap
		goto i
	}
	dv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dw = m.G30
	if dv != dw {
		goto ag
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if a6 <= S {
		goto z
	}
	if S <= a6>>1 {
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = S + 1
	dx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(dx+S<<2))) = c
j:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc == 0 {
		ac = i
		goto k
	}
c:
	cv = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < cw {
		O = cv
		P = d
		goto q
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = cw + 1
	O = cx
	P = d
	goto q
t:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 23617
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R + 24961
	db = m.G10
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, R+94797, b+16)
	a = m.M
	goto d
ai:
	c1 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[224])))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if aL == 0 {
		goto aj
	}
	c3 = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	A = c3
ak:
	aM = 0
	if A != 0 {
		goto al
	}
	al = 0
	f = al
	g = al
	h = 678
	e = al
	goto a
s:
	if l2 != 0 {
		goto t
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 23617
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cX
	cY = m.G10
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, ak+84514, b)
	a = m.M
	goto d
W:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o != 0 {
		goto ai
	}
	aG = b + 56 | 4
	goto X
aj:
	c4 = m.Env.PyObject_GetAttr(m, c, aK)
	a = m.M
	A = c4
	goto ak
al:
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[225])))
	c7 = m.Env.PyObject_GetOptionalAttr(m, A, c6, b+56)
	a = m.M
	if c7 != 0 {
		goto am
	}
	c8 = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < aN {
		goto an
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = aN + 1
an:
	da = m.G5
	d = da
	goto u
am:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aO != 0 {
		d = aO
		goto u
	}
	am = 0
	f = am
	g = am
	h = 679
	e = am
	goto a
A:
	cB = 0
	f = cB
	g = cB
	h = 680
	e = d
	goto a
Y:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto ao
	}
	dg = m.G15
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, aR, dh)
	a = m.M
	if di == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aS = Fn1813(m, an)
	a = m.M
	if aS == 0 {
		goto A
	}
	p = aS
	goto v
Z:
	dm = m.Env.PyObject_GetAttr(m, p, aT)
	a = m.M
	q = dm
	goto aa
i:
	cA = 0
	f = cA
	g = cA
	h = af
	e = d
	goto a
B:
	cz = 0
	f = cz
	g = cz
	h = 682
	e = d
	goto a
h:
	f = 0
	g = ad
	h = ae
	e = d
	goto a
C:
	cy = 0
	f = cy
	g = cy
	h = 684
	e = d
	goto a
k:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto c
D:
	eS = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[226])))
	eT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if cn == 0 {
		goto ap
	}
	eU = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, o, cm)
	a = m.M
	n = eU
aq:
	aC = 690
	if n == 0 {
		af = aC
		goto i
	}
	eW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eX = m.G30
	if eW != eX {
		goto ar
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if co <= aa {
		goto E
	}
	if aa <= co>>1 {
		goto E
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cp + 1
as:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aa + 1
	eY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(eY+aa<<2))) = c
e:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		goto c
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		goto c
	}
	ac = n
	goto k
b:
	f = y
	g = 0
	h = z
	e = d
	goto a
ab:
	dq = m.Env.PyObject_GetAttr(m, q, aX)
	a = m.M
	B = dq
	goto ac
ad:
	bd = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[219])))
	ar = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[220])))
	dC = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dB, ar, dC)
	a = m.M
	if J == 0 {
		goto at
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		r = J
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = be + 1
	r = J
F:
	dG = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[221])))
	dH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bi == 0 {
		goto au
	}
	dI = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, r, bh)
	a = m.M
	s = dI
av:
	as = 682
	if s == 0 {
		y = r
		z = as
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	dK = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[227])))
	dL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bm == 0 {
		goto aw
	}
	dM = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, s, bl)
	a = m.M
	C = dM
ax:
	if C == 0 {
		ad = s
		ae = as
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto H
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	bp = Fn2087(m, d, C)
	a = m.M
	if bp < 0 {
		y = C
		z = as
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	if bp == 0 {
		goto ay
	}
	dO = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[228])))
	dP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if bt == 0 {
		goto az
	}
	dQ = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, o, bs)
	a = m.M
	j = dQ
aA:
	at = 683
	if j == 0 {
		af = at
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dT = m.G30
	if dS != dT {
		goto aB
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bu <= U {
		goto J
	}
	if U <= bu>>1 {
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bv + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = U + 1
	dU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(dU+U<<2))) = c
l:
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA == 0 {
		ac = j
		goto k
	}
	goto c
ae:
	du = m.Env.PyObject_GetAttr(m, o, a4)
	a = m.M
	i = du
	goto af
ag:
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	aq = 0
	T = m.Env.PyObject_VectorcallMethod(m, dA, b+56, int32(-2147483646), aq)
	a = m.M
	if T == aq {
		f = i
		g = aq
		h = ap
		e = d
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto j
z:
	a8 = 0
	dy = m.Env.PyList_Append(m, i, c)
	a = m.M
	if a8 <= dy {
		goto j
	}
	f = i
	g = a8
	h = ap
	e = d
	goto a
at:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aD
	}
	dD = m.G15
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bf, dE)
	a = m.M
	if dF == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bg = Fn1813(m, ar)
	a = m.M
	if bg == 0 {
		goto B
	}
	r = bg
	goto F
au:
	dJ = m.Env.PyObject_GetAttr(m, r, bh)
	a = m.M
	s = dJ
	goto av
aw:
	dN = m.Env.PyObject_GetAttr(m, s, bl)
	a = m.M
	C = dN
	goto ax
ay:
	bB = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[219])))
	av = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[220])))
	dZ = *(*int32)(unsafe.Add(a, uint32(av)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dY, av, dZ)
	a = m.M
	if K == 0 {
		goto aE
	}
	bC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bC {
		t = K
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bC + 1
	t = K
K:
	d3 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[221])))
	d4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bG == 0 {
		goto aF
	}
	d5 = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, t, bF)
	a = m.M
	u = d5
aG:
	aw = 684
	if u == 0 {
		y = t
		z = aw
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	d7 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[230])))
	d8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bK == 0 {
		goto aH
	}
	d9 = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, u, bJ)
	a = m.M
	D = d9
aI:
	if D == 0 {
		ad = u
		ae = aw
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		goto M
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	bN = 0
	bO = Fn2087(m, d, D)
	a = m.M
	if bO < bN {
		f = D
		g = bN
		h = aw
		e = d
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	if bO == 0 {
		goto aJ
	}
	eb = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[231])))
	ec = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bS == 0 {
		goto aK
	}
	ed = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, o, bR)
	a = m.M
	k = ed
aL:
	ax = 685
	if k == 0 {
		af = ax
		goto i
	}
	ef = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eg = m.G30
	if ef != eg {
		goto aM
	}
	bT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bT <= W {
		goto O
	}
	if W <= bT>>1 {
		goto O
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bU + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = W + 1
	eh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(eh+W<<2))) = c
m:
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bY {
		goto c
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ
	if bZ == 0 {
		ac = k
		goto k
	}
	goto c
az:
	dR = m.Env.PyObject_GetAttr(m, o, bs)
	a = m.M
	j = dR
	goto aA
aB:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	au = 0
	V = m.Env.PyObject_VectorcallMethod(m, dX, b+56, int32(-2147483646), au)
	a = m.M
	if V == au {
		f = j
		g = au
		h = at
		e = d
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto l
J:
	bw = 0
	dV = m.Env.PyList_Append(m, j, c)
	a = m.M
	if dV < bw {
		f = j
		g = bw
		h = at
		e = d
		goto a
	}
	goto l
aE:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto aO
	}
	d0 = m.G15
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, bD, d1)
	a = m.M
	if d2 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bE = Fn1813(m, av)
	a = m.M
	if bE == 0 {
		goto C
	}
	t = bE
	goto K
aF:
	d6 = m.Env.PyObject_GetAttr(m, t, bF)
	a = m.M
	u = d6
	goto aG
aH:
	ea = m.Env.PyObject_GetAttr(m, u, bJ)
	a = m.M
	D = ea
	goto aI
aJ:
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[232])))
	if em == 0 {
		goto D
	}
	E = 687
	az = 0
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[220])))
	w = Fn1801(m, eo)
	a = m.M
	if w == az {
		ad = az
		ae = E
		goto h
	}
	ep = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[221])))
	eq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if b1 == 0 {
		goto aP
	}
	er = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, w, b0)
	a = m.M
	v = er
aQ:
	if v == 0 {
		f = w
		g = az
		h = E
		e = d
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b2 {
		goto P
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b3
	if b3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	et = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[233])))
	eu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if b5 == 0 {
		goto aR
	}
	ev = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, v, b4)
	a = m.M
	F = ev
aS:
	if F != 0 {
		goto aT
	}
	f = 0
	g = v
	h = E
	e = d
	goto a
aK:
	ee = m.Env.PyObject_GetAttr(m, o, bR)
	a = m.M
	k = ee
	goto aL
aM:
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	ay = 0
	X = m.Env.PyObject_VectorcallMethod(m, ek, b+56, int32(-2147483646), ay)
	a = m.M
	if X == ay {
		f = k
		g = ay
		h = ax
		e = d
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bW {
		goto m
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bX
	if bX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto m
O:
	bV = 0
	ei = m.Env.PyList_Append(m, k, c)
	a = m.M
	if ei < bV {
		f = k
		g = bV
		h = ax
		e = d
		goto a
	}
	goto m
aP:
	es = m.Env.PyObject_GetAttr(m, w, b0)
	a = m.M
	v = es
	goto aQ
aR:
	ew = m.Env.PyObject_GetAttr(m, v, b4)
	a = m.M
	F = ew
	goto aS
aT:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b6 {
		goto Q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	b8 = 0
	b9 = Fn2087(m, d, F)
	a = m.M
	if b9 < b8 {
		f = F
		g = b8
		h = E
		e = d
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	if b9 != 0 {
		goto D
	}
	ex = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[234])))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if cd == 0 {
		goto aU
	}
	ez = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	l = ez
aV:
	ce = 0
	if l != 0 {
		goto aW
	}
	f = 0
	g = ce
	h = 688
	e = d
	goto a
aU:
	eA = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	l = eA
	goto aV
aW:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eB = m.G20
	if aA != eB {
		goto aX
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	if cf <= 1073741823 {
		goto aY
	}
	x = l
r:
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[235])))
	L = m.Env.PyUnicode_Concat(m, eP, x)
	a = m.M
	if L != 0 {
		goto aZ
	}
	f = 0
	g = x
	h = 688
	e = d
	goto a
S:
	if 1073741823 < aB {
		x = Z
		goto r
	}
	ch = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ch
	if ch != 0 {
		x = Z
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	x = Z
	goto r
aX:
	eC = m.G34
	if aA != eC {
		goto a0
	}
	eD = m.G34
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+44))
	eF = m.T0[eE].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	Y = eF
T:
	if Y != 0 {
		goto a1
	}
	f = l
	g = ce
	h = 688
	e = d
	goto a
aY:
	cg = cf + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	Z = l
	aB = cg
	goto S
a0:
	eG = m.G33
	if aA == eG {
		eH = m.G33
		eI = *(*int32)(unsafe.Add(a, uint32(eH)+44))
		eJ = m.T0[eI].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		Y = eJ
		goto T
	}
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[236])))
	eM = m.Env.PyObject_Format(m, l, eL)
	a = m.M
	Y = eM
	goto T
a1:
	eN = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = Y
	aB = eN
	goto S
aZ:
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	N = 0
	eQ = m.G51
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	Fn1840(m, eR, L, N, N)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ck {
		y = N
		z = E
		goto b
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cl
	if cl != 0 {
		y = N
		z = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	y = N
	z = E
	goto b
ap:
	eV = m.Env.PyObject_GetAttr(m, o, cm)
	a = m.M
	n = eV
	goto aq
ar:
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	aD = 0
	ab = m.Env.PyObject_VectorcallMethod(m, e1, b+56, int32(-2147483646), aD)
	a = m.M
	if ab == aD {
		f = n
		g = aD
		h = aC
		e = d
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		goto e
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
E:
	cq = 0
	eZ = m.Env.PyList_Append(m, n, c)
	a = m.M
	if eZ < cq {
		f = n
		g = cq
		h = aC
		e = d
		goto a
	}
	goto e
	goto e
}
func Fn5386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cN, b, Z, cO, F, aK, aa, aL, ab, aM, ac, aN, ad, aO, ae, cP int32
	var cQ, af, aP, ag, aQ, ah, aR, ai, aS, G, cR, cS, cT, aj, cU, cV int32
	var aT, aU, ak, aV, al, cW, aW, aX, am, p, q, cX, cY, cZ, c0, aY int32
	var aZ, a0, H, an, ao, ap, aq, a1, c1, a2, a3, I, c2, c3, a4, a5 int32
	var a6, a7, a8, c, a9, ba, bb, bc, r, t, c4, c5, c6, c7, bd, c8 int32
	var c9, J, da, db, u, ar, be, bf, dc, dd, bg, bh, de, as, df, v int32
	var bi, bj, dg, dh, di, bk, at, bl, dj, au, bm, dk, dl, bn, dm, av int32
	var bo, dn, do, bp, dp, bq, dq, dr, ds, br, aw, dt, bs, du, dv, ax int32
	var dw, bt, ay, dx, bu, dy, dz, az, bv, dA, aA, dB, w, bw, bx, dC int32
	var dD, dE, by, h, dF, dG, aB, aC, bz, bA, bB, bC, bD, s, x, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, g, aD, bM, dH, bN, bO, aE, bP, dI int32
	var dJ, bQ, y, dK, K, dL, bR, dM, dN, bS, bT, bU, bV, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, bW, bX, dW, z, bY, bZ, dX, dY, dZ, d0, b0 int32
	var aF, A, d1, d2, d3, d4, b1, d5, d6, aG, b2, b3, b4, b5, d7, b6 int32
	var b7, d8, b8, f, b9, B, d9, ea, eb, ec, k, ca, C, ed, ee, ef int32
	var eg, l, eh, cb, ei, cc, ej, ek, cd, el, ce, em, cf, en, eo, cg int32
	var ch, ci, L, N, cj, ep, aH, aI, aJ, ck, O, P, cl, cm, n, o int32
	var cn, co, cp, cq, cr, d, e, cs, j, i, ct, cu, Q, cv, cw, R int32
	var cx, cy, S, cz, cA, T, cB, cC, D, U, eq, er, es, V, cD, cE int32
	var W, cF, cG, X, cH, cI, Y, cJ, cK, cL, E int32
	var cM, et, eu int64
	var ev float64
	_, _, _, _ = cT, c2, dS, es
	cN = m.G0
	b = cN - 128
	m.G0 = b
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cM
	Z = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cO
	et = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eu
	if l3 == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto r
	}
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G + 35961
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + 24961
	cR = m.G10
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, G+94797, b+16)
	a = m.M
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if W == 0 {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cF {
		goto h
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cG
	if cG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if X == 0 {
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cH {
		goto i
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cI
	if cI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Y == 0 {
		goto j
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cJ {
		goto j
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cK
	if cK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	cL = m.G1
	Fn5134(m, cL+35951, 604, cL+2003)
	a = m.M
	E = 0
f:
	m.G0 = b + 128
	return E
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if V == 0 {
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cD {
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cE
	if cE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 35961
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U + 24961
	eq = m.G10
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, U+94797, b+48)
	a = m.M
	goto d
O:
	D = q + 2
	goto b
P:
	D = q + 3
	goto b
g:
	a0 = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[240])))
	an = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[241])))
	if a1 < 1 {
		goto v
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if c1 != 80 {
		goto v
	}
	a2 = m.G1
	a3 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[241]))) = a3
	I = *(*int32)(unsafe.Add(a, uint32(a2+855796+a3<<2)+2724))
	base.MemoryFill(m, I, int32(0), int32(80))
	c2 = m.Env.PyObject_Init(m, I, H)
	a = m.M
	m.Env.PyObject_GC_Track(m, I)
	a = m.M
	c = I
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aq
	a9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a9 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a9 + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ap
	ba = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ba {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ba + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ao
	bb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bb {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bb + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an
	bc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bc {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bc + 1
U:
	r = *(*int32)(unsafe.Add(a, uint32(c)+76))
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	if t < 1073741824 {
		goto V
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+64))
	if c5 == 0 {
		goto w
	}
W:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[242])))
	bg = Fn5122(m, dd, b+84, -2147483648)
	a = m.M
	if bg != 0 {
		goto X
	}
	d = c
	e = 609
a:
	cs = m.G1
	Fn5134(m, cs+35951, e, cs+2003)
	a = m.M
	j = d
	i = 0
c:
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		goto x
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cu
	if cu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto k
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cv {
		goto k
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cw
	if cw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if R == 0 {
		goto l
	}
	cx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cx {
		goto l
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cy
	if cy != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if S == 0 {
		goto m
	}
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cz {
		goto m
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cA
	if cA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if T == 0 {
		E = i
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cB {
		E = i
		goto f
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cC
	if cC != 0 {
		E = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	E = i
	goto f
y:
	aT = 0
	aU = (aT - l2) & 3
	if aU == aT {
		am = l2
		goto Y
	}
	ak = b + 112 + l2<<2
	aV = aU
	al = l2
Z:
	cW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cW == 0 {
		D = al
		goto b
	}
	aW = al + 1
	aX = aV + -1
	if aX != 0 {
		ak = ak + 4
		aV = aX
		al = aW
		goto Z
	}
	am = aW
Y:
	if uint32(l2+-1) < 3 {
		goto g
	}
	p = b + 112 + am<<2
	q = am
aa:
	cX = *(*int32)(unsafe.Add(a, uint32(p)))
	if cX == 0 {
		D = q
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cY != 0 {
		goto ab
	}
	D = q + 1
	goto b
L:
	aj = 0
	cU = m.G1
	cV = Fn5294(m, l3, aK, b+80, aj, b+112, l2, F, cU+35961, aj)
	a = m.M
	if cV < aj {
		goto d
	}
	goto y
r:
	if l2 != 4 {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aP {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aP + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aQ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aR {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aR + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aS {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aS + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	goto g
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aO {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = 0
	cP = m.G1
	cQ = Fn5294(m, l3, aK, b+80, ae, b+112, l2, F, cP+35961, ae)
	a = m.M
	if cQ < ae {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto y
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	goto s
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aM {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aM + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	goto t
M:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	goto u
ab:
	cZ = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cZ == 0 {
		goto O
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if c0 == 0 {
		goto P
	}
	aY = 4
	aZ = q + aY
	if aZ != aY {
		p = p + 16
		q = aZ
		goto aa
	}
	goto g
v:
	c3 = *(*int32)(unsafe.Add(a, uint32(H)+152))
	a4 = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, H, 0)
	a = m.M
	if a4 != 0 {
		c = a4
		goto Q
	}
	a5 = 604
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		d = a6
		e = a5
		goto a
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	d = a8
	e = a5
	goto a
w:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9
	J = 606
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	u = Fn5122(m, db, b+84, -2147483647)
	a = m.M
	if u == bd {
		d = c
		e = J
		goto a
	}
	ar = 0
	Fn5167(m, u, ar, ar, ar)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		d = c
		e = J
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		d = c
		e = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = c
	e = J
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+64))
	if t == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	if t != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if c7 != 0 {
		goto W
	}
	goto w
X:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bg
	bh = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[244])))
	as = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[245])))
	df = *(*int32)(unsafe.Add(a, uint32(as)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, de, as, df)
	a = m.M
	if v == 0 {
		goto ak
	}
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		at = v
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bi + 1
	at = v
A:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967298
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl != 0 {
		goto al
	}
	d = c
	e = 613
	goto a
ak:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto B
	}
	dg = m.G15
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bj, dh)
	a = m.M
	if di != 0 {
		goto am
	}
	d = c
	e = 610
	goto a
B:
	bk = Fn5132(m, as)
	a = m.M
	if bk != 0 {
		at = bk
		goto A
	}
	d = c
	e = 610
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
al:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bl
	dj = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[246])))
	bm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bm {
		bn = au
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bm + 1
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[246])))
	bn = dl
an:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bn
	dm = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[246])))
	bo = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bo {
		bp = av
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bo + 1
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[246])))
	bp = do
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bp
	dp = m.G11
	bq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < bq {
		goto ap
	}
	dq = m.G11
	*(*int32)(unsafe.Add(a, uint32(dq))) = bq + 1
ap:
	dr = m.G11
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dr
	ds = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[247])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dt = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bs == 0 {
		goto aq
	}
	du = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, aw, br)
	a = m.M
	ax = du
ar:
	if ax != 0 {
		goto as
	}
	d = c
	e = 616
	goto a
aq:
	dv = m.Env.PyObject_GetAttr(m, aw, br)
	a = m.M
	ax = dv
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ax
	dw = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[248])))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dx = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bu == 0 {
		goto at
	}
	dy = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, ay, bt)
	a = m.M
	az = dy
au:
	if az != 0 {
		goto av
	}
	d = c
	e = 617
	goto a
at:
	dz = m.Env.PyObject_GetAttr(m, ay, bt)
	a = m.M
	az = dz
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = az
	bv = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[244])))
	aA = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[249])))
	dB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, dA, aA, dB)
	a = m.M
	if w == 0 {
		goto aw
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bw {
		h = w
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bw + 1
	h = w
C:
	dF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dG = m.G21
	if dF == dG {
		goto ax
	}
	bD = b + 84
	s = 0
	x = h
	bE = -2147483648
ay:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	bG = Fn5122(m, x, bD, bE)
	a = m.M
	if s == bF {
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto n
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto D
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	if bG != 0 {
		goto az
	}
	d = c
	e = 618
	goto a
aw:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto E
	}
	dC = m.G15
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bx, dD)
	a = m.M
	if dE != 0 {
		goto aA
	}
	d = c
	e = 618
	goto a
E:
	by = Fn5132(m, aA)
	a = m.M
	if by != 0 {
		h = by
		goto C
	}
	d = c
	e = 618
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ax:
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bz {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bz + 1
aB:
	bA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bA {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bA + 1
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto F
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bD = b + 80
	s = aC
	x = aB
	bE = 1
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bG
	bL = m.Env.PyList_New(m, int32(0))
	a = m.M
	if bL == 0 {
		d = c
		e = 619
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bL
	g = m.Env.PyList_New(m, int32(4))
	a = m.M
	if g == 0 {
		d = c
		e = 620
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bM = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bM {
		bN = aD
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bM + 1
	dH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bN = dH
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN
	aE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bP {
		bQ = aE
		y = bO
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bP + 1
	dI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bQ = dJ
	y = dI
aE:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bQ
	dK = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(dK)))
	if K < 1073741824 {
		goto aF
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = dL
G:
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = dN
	bS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+56))
	if bU == 0 {
		goto aG
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if bV != 0 {
		goto aH
	}
aG:
	dO = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dO
	dP = m.G1
	dQ = m.G10
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, dP+9506, b)
	a = m.M
aI:
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cp {
		goto H
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	cr = m.G1
	Fn5134(m, cr+35951, 620, cr+2003)
	a = m.M
	j = c
	i = 0
	goto c
aF:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(bR))) = K + 1
	if K == 1073741823 {
		goto G
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = K + 2
	goto G
aH:
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[250])))
	dV = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, bS, dU, g)
	a = m.M
	if dV < 0 {
		goto aI
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	dW = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bY = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[246])))
	if z == bY {
		goto aJ
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dX = m.G34
	if bZ != dX {
		goto aK
	}
	dY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aF = dY & 1
J:
	if aF == 0 {
		goto aL
	}
aJ:
	A = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[251])))
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[252])))
	d3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[244])))
	d4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[253])))
	b1 = Fn5118(m, A+716468, 0, d1, c, d2, d3, d4)
	a = m.M
	if b1 != 0 {
		f = b1
		goto o
	}
	d = c
	e = 624
	goto a
o:
	b9 = 0
	B = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[254])))
	ea = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[252])))
	eb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[244])))
	ec = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[255])))
	k = Fn5118(m, B+716516, b9, d9, c, ea, eb, ec)
	a = m.M
	if k != 0 {
		goto aM
	}
	L = 0
	N = 718
p:
	cj = m.G1
	Fn5134(m, cj+35951, N, cj+2003)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = L
	aI = b9
	aJ = ep
aN:
	if 1073741823 < aJ {
		goto K
	}
	ck = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if k == 0 {
		n = aH
		o = aI
		goto q
	}
	O = aH
	P = aI
aO:
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		n = O
		o = P
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		n = O
		o = P
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = O
	o = P
q:
	if n == 0 {
		j = c
		i = o
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		j = c
		i = o
		goto c
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = co
	if co != 0 {
		j = c
		i = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = c
	i = o
	goto c
aL:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d6 = m.G5
	aG = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[244])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[252])))
	b4 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[251])))
	if d5 != d6 {
		goto aP
	}
	b5 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[256])))
	b6 = Fn5118(m, b5+716484, 0, b4, c, b3, b2, d7)
	a = m.M
	if b6 != 0 {
		f = b6
		goto o
	}
	d = c
	e = 634
	goto a
aK:
	dZ = m.G33
	if bZ == dZ {
		ev = *(*float64)(unsafe.Add(a, uint32(z)+8))
		aF = base.F64_eq(ev, float64(0))
		goto J
	}
	d0 = m.Env.PyObject_RichCompare(m, z, bY, int32(2))
	a = m.M
	b0 = Fn5358(m, d0)
	a = m.M
	if 0 <= b0 {
		aF = b0
		goto J
	}
	d = c
	e = 622
	goto a
aP:
	b7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[257])))
	b8 = Fn5118(m, b7+716500, 0, b4, c, b3, b2, d8)
	a = m.M
	if b8 != 0 {
		f = b8
		goto o
	}
	d = c
	e = 650
	goto a
aM:
	ca = 0
	C = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[258])))
	ee = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[252])))
	ef = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[244])))
	eg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[259])))
	l = Fn5118(m, C+716532, ca, ed, c, ee, ef, eg)
	a = m.M
	if l == 0 {
		L = ca
		N = 723
		goto p
	}
	eh = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[260])))
	ei = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ei)+76))
	if cc == 0 {
		goto aQ
	}
	ej = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, f, cb, k)
	a = m.M
	cd = ej
aR:
	if 0 <= cd {
		goto aS
	}
	L = l
	N = 733
	goto p
aQ:
	ek = m.Env.PyObject_SetAttr(m, f, cb, k)
	a = m.M
	cd = ek
	goto aR
aS:
	el = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[261])))
	em = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(em)+76))
	if cf == 0 {
		goto aT
	}
	en = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, f, ce, l)
	a = m.M
	cg = en
aU:
	if 0 <= cg {
		goto aV
	}
	L = l
	N = 734
	goto p
aT:
	eo = m.Env.PyObject_SetAttr(m, f, ce, l)
	a = m.M
	cg = eo
	goto aU
aV:
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ch <= 1073741823) {
		O = l
		P = f
		goto aO
	}
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	aH = l
	aI = f
	aJ = ci
	goto aN
}
func Fn5432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c5, b, ak, c6, O, aO, al, aP, am, aQ, an, aR, ao, aS, ap, c7 int32
	var c8, aq, aT, ar, aU, as, aV, at, aW, P, c9, da, db, au, dc, dd int32
	var aX, aY, av, aZ, aw, de, a0, a1, ax, E, F, df, dg, dh, di, a2 int32
	var a3, dj, a4, a5, ay, k, c, dk, a6, dl, dm, a7, a8, dn, a9, do int32
	var ba, dp, dq, g, dr, bb, ds, bc, dt, du, l, bd, be, dv, bf, dw int32
	var bg, dx, dy, bh, bi, bj, bk, dz, bl, dA, bm, dB, dC, bn, dD, bo int32
	var dE, bp, dF, dG, bq, dH, br, dI, bs, dJ, dK, d, dL, bt, dM, az int32
	var dN, H, bu, bv, dO, dP, dQ, bw, r, bx, by, bz, bA, aA, bB, bC int32
	var aB, bD, bE, bF, bG, dR, h, dS, bH, dT, bI, dU, dV, bJ, bK, bL int32
	var s, dW, aC, t, dX, bM, aD, bN, aE, bO, dY, u, f, i, dZ, bP int32
	var d0, bQ, d1, d2, j, d3, bR, d4, bS, d5, d6, bT, Q, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, I, d7, v, n, d8, b2, d9, ea, eb, ec, ed int32
	var aF, b3, b4, aG, ee, b5, aH, b6, ef, eg, aI, eh, R, b7, S, b8 int32
	var b9, ca, T, cb, cc, cd, ce, cf, cg, G, ei, aJ, w, ej, ch, aK int32
	var ci, aL, cj, ek, x, y, z, el, ck, em, cl, en, eo, o, ep, cm int32
	var eq, cn, er, es, co, cp, cq, cr, cs, ct, cu, cv, cw, et, eu, ev int32
	var U, cx, cy, cz, cA, cB, cC, V, W, X, cD, cE, aM, cF, cG, Y int32
	var Z, aa, cH, cI, A, p, cJ, aN, B, C, D, cK, cL, J, cM, e int32
	var q, ab, cN, cO, ac, cP, cQ, ad, cR, cS, ae, cT, cU, K, af, ew int32
	var ex, ey, ag, cV, cW, ah, cX, cY, ai, cZ, c0, aj, c1, c2, c3, L int32
	var N int32
	var c4, ez, eA int64
	_, _ = db, ey
	c5 = m.G0
	b = c5 - 112
	m.G0 = b
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c4
	ak = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c6
	ez = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eA
	if l3 == 0 {
		goto E
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto d
	}
	if O == 0 {
		goto E
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 24961
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, P+94797, b)
	a = m.M
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ah == 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cX {
		goto o
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cY
	if cY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ai == 0 {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cZ {
		goto p
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c0
	if c0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aj == 0 {
		goto q
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c1 {
		goto q
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c2
	if c2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	c3 = m.G1
	Fn5134(m, c3+70238, 1055, c3+2003)
	a = m.M
	L = b
	N = 0
f:
	m.G0 = L + 112
	return N
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ag == 0 {
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cV {
		goto e
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cW
	if cW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 24961
	ew = m.G10
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, af+94797, b+32)
	a = m.M
	goto d
aa:
	K = F + 2
	goto c
ab:
	K = F + 3
	goto c
g:
	dj = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[265])))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dk)+76))
	if a6 == 0 {
		goto ac
	}
	dl = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, k)
	a = m.M
	a7 = dl
ad:
	a8 = 0
	if a8 <= a7 {
		goto ae
	}
	J = 1056
h:
	cM = m.G1
	Fn5134(m, cM+70238, J, cM+2003)
	a = m.M
	e = b
	q = a8
i:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if ab == 0 {
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cN {
		goto r
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cO
	if cO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if ac == 0 {
		goto s
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cP {
		goto s
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cQ
	if cQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
s:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if ad == 0 {
		goto t
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cR {
		goto t
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cS
	if cS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
t:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if ae == 0 {
		L = e
		N = q
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cT {
		L = e
		N = q
		goto f
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cU
	if cU != 0 {
		L = e
		N = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	L = e
	N = q
	goto f
I:
	aX = 0
	aY = (aX - l2) & 3
	if aY == aX {
		ax = l2
		goto af
	}
	av = b + 96 + l2<<2
	aZ = aY
	aw = l2
ag:
	de = *(*int32)(unsafe.Add(a, uint32(av)))
	if de == 0 {
		K = aw
		goto c
	}
	a0 = aw + 1
	a1 = aZ + -1
	if a1 != 0 {
		av = av + 4
		aZ = a1
		aw = a0
		goto ag
	}
	ax = a0
af:
	if uint32(l2+-1) < 3 {
		goto g
	}
	E = b + 96 + ax<<2
	F = ax
ah:
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if df == 0 {
		K = F
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if dg != 0 {
		goto ai
	}
	K = F + 1
	goto c
X:
	au = 0
	dc = m.G1
	dd = Fn5294(m, l3, aO, b+64, au, b+96, l2, O, dc+74495, au)
	a = m.M
	if dd < au {
		goto d
	}
	goto I
E:
	if l2 != 4 {
		goto Z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aU {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aU + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aV {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aV + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aW {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aW + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	goto g
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aS + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = 0
	c7 = m.G1
	c8 = Fn5294(m, l3, aO, b+64, ap, b+96, l2, O, c7+74495, ap)
	a = m.M
	if c8 < ap {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto I
G:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aR {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aR + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	goto F
H:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aQ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	goto G
Y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aP + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	goto H
ai:
	dh = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if dh == 0 {
		goto aa
	}
	di = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if di == 0 {
		goto ab
	}
	a2 = 4
	a3 = F + a2
	if a3 != a2 {
		E = E + 16
		F = a3
		goto ah
	}
	goto g
ac:
	dm = m.Env.PyObject_SetAttr(m, c, a4, k)
	a = m.M
	a7 = dm
	goto ad
ae:
	dn = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[266])))
	do = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if ba == 0 {
		goto ar
	}
	dp = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, k, a9)
	a = m.M
	g = dp
as:
	if g != 0 {
		goto at
	}
	J = 1057
	goto h
ar:
	dq = m.Env.PyObject_GetAttr(m, k, a9)
	a = m.M
	g = dq
	goto as
at:
	dr = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[267])))
	ds = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bc == 0 {
		goto au
	}
	dt = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, g, bb)
	a = m.M
	l = dt
av:
	if l != 0 {
		goto aw
	}
	Y = 1057
	Z = g
	aa = 0
ax:
	cH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cH {
		A = Y
		p = aa
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cI
	if cI != 0 {
		A = Y
		p = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	A = Y
	p = aa
a:
	cJ = m.G1
	Fn5134(m, cJ+70238, A, cJ+2003)
	a = m.M
	aN = 0
	if p == aN {
		e = b
		q = aN
		goto i
	}
	B = b
	C = aN
	D = p
j:
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cK {
		e = B
		q = C
		goto i
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cL
	if cL != 0 {
		e = B
		q = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	e = B
	q = C
	goto i
au:
	du = m.Env.PyObject_GetAttr(m, g, bb)
	a = m.M
	l = du
	goto av
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	dv = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[268])))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dw)+76))
	if bg == 0 {
		goto ay
	}
	dx = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, c, bf, l)
	a = m.M
	bh = dx
az:
	bi = 0
	if bi <= bh {
		goto aA
	}
	V = 1057
	W = l
	X = bi
aB:
	cD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cD {
		A = V
		p = X
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cE
	if cE != 0 {
		A = V
		p = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	A = V
	p = X
	goto a
ay:
	dy = m.Env.PyObject_SetAttr(m, c, bf, l)
	a = m.M
	bh = dy
	goto az
aC:
	cG = m.G1
	Fn5134(m, cG+70238, 1066, cG+2003)
	a = m.M
	B = b
	C = 0
	D = d
	goto j
k:
	Fn5125(m, s, f, u, i)
	a = m.M
	A = 1069
	p = d
	goto a
u:
	cF = m.G1
	Fn5134(m, cF+70238, aM, cF+2003)
	a = m.M
	B = b
	C = 0
	D = d
	goto j
aD:
	Fn5125(m, G, x, y, z)
	a = m.M
	aM = 1073
	goto u
aA:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	dz = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[269])))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dA)+76))
	if bm == 0 {
		goto aE
	}
	dB = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, c, bl, ay)
	a = m.M
	bn = dB
aF:
	if 0 <= bn {
		goto aG
	}
	J = 1058
	goto h
aE:
	dC = m.Env.PyObject_SetAttr(m, c, bl, ay)
	a = m.M
	bn = dC
	goto aF
aG:
	dD = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[270])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dE)+76))
	if bp == 0 {
		goto aH
	}
	dF = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, c, bo, a5)
	a = m.M
	bq = dF
aI:
	if 0 <= bq {
		goto aJ
	}
	J = 1059
	goto h
aH:
	dG = m.Env.PyObject_SetAttr(m, c, bo, a5)
	a = m.M
	bq = dG
	goto aI
aJ:
	dH = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[271])))
	dI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bs == 0 {
		goto aK
	}
	dJ = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, k, br)
	a = m.M
	d = dJ
aL:
	if d != 0 {
		goto aM
	}
	J = 1062
	goto h
aK:
	dK = m.Env.PyObject_GetAttr(m, k, br)
	a = m.M
	d = dK
	goto aL
aM:
	dL = m.G5
	if ay != dL {
		goto L
	}
	bt = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[244])))
	az = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[272])))
	dN = *(*int32)(unsafe.Add(a, uint32(az)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dM, az, dN)
	a = m.M
	if H == 0 {
		goto aN
	}
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bu {
		r = H
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bu + 1
	r = H
M:
	bx = m.Env.PyObject_IsInstance(m, d, r)
	a = m.M
	if bx != -1 {
		goto aO
	}
	Y = 1066
	Z = r
	aa = d
	goto ax
v:
	dS = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[273])))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dT)+76))
	if bI == 0 {
		goto aP
	}
	dU = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, c, bH, h)
	a = m.M
	bJ = dU
aQ:
	if bJ < 0 {
		goto aR
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		goto N
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(s)+92))
	aC = dW
aS:
	t = *(*int32)(unsafe.Add(a, uint32(aC)))
	if t == 0 {
		goto aT
	}
	dX = m.G5
	if t != dX {
		goto aU
	}
aT:
	bM = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bM != 0 {
		aC = bM
		goto aS
	}
	aD = 0
	u = aD
	f = aD
	i = aD
aV:
	dZ = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[274])))
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bQ == 0 {
		goto aW
	}
	d1 = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, d, bP)
	a = m.M
	j = d1
aX:
	if j == 0 {
		goto l
	}
	d3 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[274])))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(d4)+76))
	if bS == 0 {
		goto aY
	}
	d5 = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, c, bR, j)
	a = m.M
	bT = d5
aZ:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if bT < 0 {
		goto a0
	}
	if 1073741823 < Q {
		goto O
	}
	bU = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	if f == 0 {
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto w
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if u == 0 {
		goto x
	}
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bX {
		goto x
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bY
	if bY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	if i == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 == 0 {
		goto P
	}
b:
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aJ = ei
a1:
	w = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if w == 0 {
		goto a2
	}
	ej = m.G5
	if w != ej {
		goto a3
	}
a2:
	ch = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if ch != 0 {
		aJ = ch
		goto a1
	}
	aK = 0
	x = aK
	y = aK
	z = aK
a4:
	el = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[275])))
	em = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if cl == 0 {
		goto a5
	}
	en = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, d, ck)
	a = m.M
	o = en
a6:
	if o == 0 {
		goto Q
	}
	ep = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[275])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eq)+76))
	if cn == 0 {
		goto a7
	}
	er = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, c, cm, o)
	a = m.M
	co = er
a8:
	if co < 0 {
		goto Q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		goto R
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	if cq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	if x == 0 {
		goto y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cr {
		goto y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cs
	if cs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if y == 0 {
		goto z
	}
	ct = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ct {
		goto z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cu
	if cu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if z == 0 {
		goto m
	}
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cv {
		goto m
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cw
	if cw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	cA = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < cB {
		B = b
		C = cA
		D = d
		goto j
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB + 1
	B = b
	C = cC
	D = d
	goto j
S:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG + 1
	dR = *(*int32)(unsafe.Add(a, uint32(bE)))
	h = dR
	goto v
L:
	bC = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[246])))
	bD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bD {
		h = aB
		goto v
	}
	bE = bC + 858356
	bF = aB
	bG = bD
	goto S
aN:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto T
	}
	dO = m.G15
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, bv, dP)
	a = m.M
	if dQ != 0 {
		goto a9
	}
	aM = 1066
	goto u
T:
	bw = Fn5132(m, az)
	a = m.M
	if bw != 0 {
		r = bw
		goto M
	}
	aM = 1066
	goto u
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aO:
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < by {
		goto U
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	if bz != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if bx == 0 {
		goto L
	}
	bA = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[276])))
	bB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741824 <= bB {
		h = aA
		goto v
	}
	bE = bA + 858360
	bF = aA
	bG = bB
	goto S
aP:
	dV = m.Env.PyObject_SetAttr(m, c, bH, h)
	a = m.M
	bJ = dV
	goto aQ
aR:
	if h == 0 {
		goto aC
	}
	V = 1066
	W = h
	X = d
	goto aB
aU:
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bN + 1
ba:
	aE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bO {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bO + 1
bb:
	dY = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	u = t
	f = aE
	i = dY
	goto aV
aW:
	d2 = m.Env.PyObject_GetAttr(m, d, bP)
	a = m.M
	j = d2
	goto aX
P:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
l:
	I = *(*int32)(unsafe.Add(a, uint32(s)+88))
	d7 = m.G4
	if I == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(I)+4))
	n = *(*int32)(unsafe.Add(a, uint32(d7)))
	if v != n {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = 0
	S = I
bd:
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b8 {
		goto A
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b9
	if b9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	ca = *(*int32)(unsafe.Add(a, uint32(s)+92))
	T = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = u
	if T == 0 {
		goto B
	}
	cb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cb {
		goto B
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cc
	if cc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	if f == 0 {
		goto C
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto C
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if i == 0 {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		goto b
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		goto b
	}
	goto P
aY:
	d6 = m.Env.PyObject_SetAttr(m, c, bR, j)
	a = m.M
	bT = d6
	goto aZ
a0:
	if 1073741823 < Q {
		goto l
	}
	b1 = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto l
bc:
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(d8)+84))
	if b2&67108864 == 0 {
		goto be
	}
	d9 = Fn5141(m, v, n)
	a = m.M
	aI = d9
V:
	if aI == 0 {
		goto k
	}
	eh = *(*int32)(unsafe.Add(a, uint32(s)+88))
	R = eh
W:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = b7
	if R == b7 {
		goto A
	}
	S = R
	goto bd
be:
	ea = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+84))
	if -1 < eb {
		goto n
	}
	if -1 < b2 {
		goto n
	}
	ec = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if ec&1073741824 == 0 {
		goto n
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if ed&64 == 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if aF == 0 {
		goto bf
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if b3 < 1 {
		goto k
	}
	b4 = b3
	aG = aF + 16
bg:
	ee = *(*int32)(unsafe.Add(a, uint32(aG)))
	if ee == n {
		R = I
		goto W
	}
	b5 = b4 + -1
	if b5 == 0 {
		goto k
	}
	b4 = b5
	aG = aG + 4
	goto bg
n:
	eg = m.Env.PyErr_GivenExceptionMatches(m, v, n)
	a = m.M
	aI = eg
	goto V
bf:
	aH = v
bh:
	if aH == 0 {
		goto bi
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)+128))
	if b6 != n {
		aH = b6
		goto bh
	}
	R = I
	goto W
bi:
	ef = m.G18
	aI = base.B2i32(n == ef)
	goto V
a3:
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ci {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ci + 1
bj:
	aL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cj {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cj + 1
bk:
	ek = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = aL
	y = w
	z = ek
	goto a4
a5:
	eo = m.Env.PyObject_GetAttr(m, d, ck)
	a = m.M
	o = eo
	goto a6
Q:
	Fn5093(m, o)
	a = m.M
	et = m.G4
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = Fn5124(m, G, eu)
	a = m.M
	if ev == 0 {
		goto aD
	}
	U = *(*int32)(unsafe.Add(a, uint32(G)+88))
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = cx
	if U == cx {
		goto D
	}
	cy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cy {
		goto D
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cz
	if cz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	Fn5125(m, G, x, y, z)
	a = m.M
	goto m
a7:
	es = m.Env.PyObject_SetAttr(m, c, cm, o)
	a = m.M
	co = es
	goto a8
}
func Fn6542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cF, b, r, cG, aC, an, ao, aD, ap, aE, aq, aF, ar, cH, cI, aG int32
	var cJ, aH, cK, aI, y, aJ, z, aK, A, aL, cL, aM, cM, aN, B, aO int32
	var cN, aP, cO, aQ, C, aR, cP, D, aS, E, aT, cQ, aU, cR, aV, F int32
	var cS, as, cT, G, aW, at, au, aX, av, aY, cU, aZ, cV, a0, a1, H int32
	var a2, cW, I, cX, a3, cY, cZ, c0, J, a4, c1, a5, c2, K, s, c3 int32
	var a6, a7, c4, c5, c6, d, L, N, O, P, Q, c7, i, a8, a9, c8 int32
	var aw, c9, t, ba, bb, da, db, dc, bc, k, bd, be, R, ax, dd, de int32
	var df, bf, bg, dg, dh, c, bh, bi, S, bj, di, j, bk, dj, dk, T int32
	var bl, bm, bn, bo, bp, bq, br, bs, dl, bt, dm, ay, dn, u, bu, bv int32
	var do, dp, dq, dr, ds, bw, bx, az, by, bz, bA, bB, e, dt, bC, du int32
	var bD, dv, dw, l, dx, dy, aA, aB, bE, bF, bG, bH, bI, n, v, bJ int32
	var bK, U, bL, bM, bN, bO, bP, bQ, dz, dA, bR, dB, bS, dC, f, dD int32
	var bT, dE, bU, dF, dG, bV, bW, bX, bY, bZ, dH, b0, dI, b1, b2, b3 int32
	var g, h, o, p, b4, w, q, b5, b6, V, b7, b8, W, b9, ca, X int32
	var cb, cc, Y, cd, ce, Z, cf, cg, aa, ch, ci, ab, cj, ck, ac, cl int32
	var cm, cn, ad, dJ, dK, dL, ae, co, cp, af, cq, cr, ag, cs, ct, ah int32
	var cu, cv, ai, cw, cx, aj, cy, cz, ak, cA, cB, al, cC, cD, cE, x int32
	var am, dM, dN, dO, dP int64
	_, _, _ = c3, c6, dL
	cF = m.G0
	b = cF - 144
	m.G0 = b
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	r = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cG
	dM = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dP
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto g
	}
	if an == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 24961
	c3 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto V
	}
	a6 = s + 7248
W:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	if l2 < 2 {
		goto X
	}
	a7 = 3
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	c4 = m.G10
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, s+94797, b)
	a = m.M
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if af == 0 {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cq {
		goto h
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cr
	if cr != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ag == 0 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cs {
		goto i
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ct
	if ct != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah == 0 {
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cu {
		goto j
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cv
	if cv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ai == 0 {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cw {
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cx
	if cx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aj == 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cy {
		goto l
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cz
	if cz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
l:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ak == 0 {
		goto m
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cA {
		goto m
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cB
	if cB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
m:
	al = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if al == 0 {
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cC {
		goto n
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cD
	if cD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	cE = m.G1
	Fn6298(m, cE+72439, 1521, cE+1266)
	a = m.M
	x = 0
d:
	m.G0 = b + 144
	return x
g:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ae == 0 {
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < co {
		goto c
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cp
	if cp != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 24961
	dJ = m.G10
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ad+94797, b+32)
	a = m.M
	goto g
e:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a8 + 1
Z:
	a9 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[283])))
	aw = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[284])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, c8, aw, c9)
	a = m.M
	if t == 0 {
		goto aa
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		k = t
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ba + 1
	k = t
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bd = b + 68
	be = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[285])))
	ax = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[286])))
	if ax != dd {
		goto ab
	}
	bf = 24
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(R+bf)))
	if bg == 0 {
		goto C
	}
	dg = m.T0[bg].(func(*base.Module, int32, int32, int32, int32) int32)(m, R, bd, -2147483646, 0)
	a = m.M
	c = dg
ad:
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	S = 1525
	if c == 0 {
		g = d
		h = S
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bj + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	di = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[287])))
	if j == 0 {
		goto af
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bk + 1
ag:
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[288])))
	T = m.Env.PyObject_VectorcallMethod(m, dk, b+64, int32(-2147483643), j)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto F
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if T == 0 {
		g = d
		h = S
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
H:
	dl = m.G5
	if d != dl {
		f = d
		goto f
	}
	bt = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[283])))
	ay = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[289])))
	dn = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, dm, ay, dn)
	a = m.M
	if u == 0 {
		goto ah
	}
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		e = u
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bu + 1
	e = u
I:
	dt = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[290])))
	du = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bD == 0 {
		goto ai
	}
	dv = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, i, bC)
	a = m.M
	l = dv
aj:
	if l == 0 {
		goto ak
	}
	dx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dy = m.G21
	if dx == dy {
		goto al
	}
	bI = b + 68
	n = 0
	v = e
	bJ = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	bK = 0
	U = Fn6282(m, v, bI, bJ, bK)
	a = m.M
	if n == bK {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		goto o
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	if bM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto J
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bO
	if bO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		goto K
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	if bQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	dz = m.G5
	if U != 0 {
		goto an
	}
	o = dz
	p = 1530
b:
	b4 = m.G1
	Fn6298(m, b4+72439, p, b4+1266)
	a = m.M
	w = o
	q = 0
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b5 {
		goto M
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b6
	if b6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if V == 0 {
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b7 {
		goto p
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b8
	if b8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	W = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if W == 0 {
		goto q
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b9 {
		goto q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ca
	if ca != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	X = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if X == 0 {
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cb {
		goto r
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cc
	if cc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Y == 0 {
		goto s
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		goto s
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if Z == 0 {
		goto t
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		goto t
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cg
	if cg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aa == 0 {
		goto u
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ch {
		goto u
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ci
	if ci != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
u:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ab == 0 {
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cj {
		goto v
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ck
	if ck != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ac == 0 {
		x = q
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cl {
		x = q
		goto d
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cm
	if cm != 0 {
		x = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	x = q
	goto d
w:
	switch l2 + -2 {
	case 0:
		at = 0
		goto N
	case 1:
		goto ao
	default:
		goto U
	}
x:
	ar = 0
	cH = m.G1
	cI = Fn6398(m, l3, l1+l2<<2, b+64, ar, b+112, l2, an, cH+74495, ar)
	a = m.M
	if cI < ar {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG != 0 {
		y = aG
		goto ap
	}
	cJ = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aH {
		goto aq
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aH + 1
aq:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	y = aI
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ != 0 {
		A = aJ
		goto ar
	}
	z = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aK + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	A = z
ar:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aL != 0 {
		B = aL
		goto at
	}
	cL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aM {
		goto au
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aM + 1
au:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aN
	B = aN
at:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aO != 0 {
		C = aO
		goto av
	}
	cN = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aP {
		goto aw
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = aP + 1
aw:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	C = aQ
av:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aR != 0 {
		E = aR
		goto ax
	}
	cP = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[282])))
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aS + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = D
	E = D
ax:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aT != 0 {
		F = aT
		goto az
	}
	cQ = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aU {
		goto aA
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = aU + 1
aA:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aV
	F = aV
az:
	if 1 < uint32(l2) {
		d = C
		L = y
		N = A
		O = E
		P = B
		Q = F
		goto e
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if cS == 0 {
		cn = l2
		goto A
	}
	as = l2 + 1
	if as == 2 {
		d = C
		L = y
		N = A
		O = E
		P = B
		Q = F
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b+112+as<<2)))
	if cT == 0 {
		cn = as
		goto A
	}
	d = C
	L = y
	N = A
	O = E
	P = B
	Q = F
	goto e
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aF {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aF + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	goto x
z:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aE {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aE + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	goto y
T:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aD {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aD + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	goto z
N:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aX {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aX + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aY {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aY + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	if at != 0 {
		a1 = at
		goto aG
	}
	cU = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < aZ {
		goto aH
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = aZ + 1
aH:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	a1 = a0
aG:
	H = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a2 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a2 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	cW = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(cW)))
	if I < 1073741824 {
		goto aJ
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cX
O:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cZ
	c0 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[282])))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a4 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = J
	c1 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < a5 {
		goto aL
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = a5 + 1
aL:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	d = K
	L = a1
	N = H
	O = J
	P = K
	Q = K
	goto e
ao:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aW {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aW + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	at = G
	goto N
aJ:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a3
	if I == 1073741823 {
		goto O
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = I + 2
	goto O
V:
	a6 = s + 7675
	goto W
X:
	a7 = 2
	goto Y
a:
	o = g
	p = h
	goto b
P:
	g = d
	h = 1525
	goto a
aa:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto aN
	}
	da = m.G15
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bb, db)
	a = m.M
	if dc == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bc = Fn6301(m, aw)
	a = m.M
	if bc == 0 {
		goto P
	}
	k = bc
	goto B
C:
	dh = m.Env.PyObject_VectorcallDict(m, R, bd, int32(-2147483646), int32(0))
	a = m.M
	c = dh
	goto ad
ab:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+85)))
	if de&8 == 0 {
		goto C
	}
	df = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	bf = df
	goto ac
Q:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	g = d
	h = b3
	goto a
ak:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	dH = m.G5
	if bZ <= 1073741823 {
		goto aO
	}
	o = dH
	p = 1530
	goto b
f:
	dD = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[291])))
	dE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dE)+76))
	if bU == 0 {
		goto aP
	}
	dF = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, i, bT, f)
	a = m.M
	bV = dF
aQ:
	if 0 <= bV {
		goto aR
	}
	g = f
	h = 1531
	goto a
af:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		g = d
		h = S
		goto a
	}
	az = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		bz = az
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		g = d
		h = S
		goto a
	}
	bz = by
aS:
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	bB = 1525
	if bA == 0 {
		b2 = c
		b3 = bB
		goto Q
	}
	g = d
	h = bB
	goto a
ah:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto R
	}
	do = m.G15
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.G5
	dr = m.Env.PyErr_GivenExceptionMatches(m, bv, dp)
	a = m.M
	if dr != 0 {
		goto aT
	}
	o = dq
	p = 1530
	goto b
R:
	ds = m.G5
	bw = Fn6301(m, ay)
	a = m.M
	if bw != 0 {
		e = bw
		goto I
	}
	o = ds
	p = 1530
	goto b
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
ai:
	dw = m.Env.PyObject_GetAttr(m, i, bC)
	a = m.M
	l = dw
	goto aj
al:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bE {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bE + 1
aU:
	bF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bF {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bF + 1
aV:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto S
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	bI = b + 64
	n = aB
	v = aA
	bJ = 2
	goto am
an:
	dA = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < bR {
		f = U
		goto f
	}
	dB = m.G5
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = bS
	if bS != 0 {
		f = U
		goto f
	}
	dC = m.G5
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	f = U
	goto f
aP:
	dG = m.Env.PyObject_SetAttr(m, i, bT, f)
	a = m.M
	bV = dG
	goto aQ
aR:
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if !(bX <= 1073741823) {
		w = f
		q = bW
		goto L
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = bX + 1
	w = f
	q = bY
	goto L
aO:
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	dI = m.G5
	b1 = 1530
	if b0 != 0 {
		o = dI
		p = b1
		goto b
	}
	b2 = e
	b3 = b1
	goto Q
}
func Fn7335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cM, b, aw, cN, G, ax, aa, ay, ab, az, ac, cO, cP, ad, aA, ae int32
	var aB, H, cQ, cR, cS, af, cT, cU, aC, ag, ah, aD, cV, aE, aF, ai int32
	var r, s, cW, cX, cY, cZ, aG, c0, aj, I, aH, c1, ak, c2, A, aI int32
	var aJ, c3, c4, c5, aK, i, c6, c7, al, am, aL, aM, aN, aO, t, aP int32
	var B, aQ, c8, c9, da, db, dc, dd, de, df, dg, dh, aR, di, aS, aT int32
	var aU, aV, k, dj, aW, aX, l, dk, aY, aZ, a0, c, dl, a1, a2, n int32
	var a3, a4, a5, J, dm, a6, o, dn, K, an, a7, a8, a9, ba, u, C int32
	var bb, bc, ao, L, bd, be, bf, bg, bh, bi, bj, bk, bl, D, do, ap int32
	var p, dp, bm, aq, bn, ar, bo, dq, N, e, f, dr, bp, ds, bq, dt int32
	var du, g, br, dv, dw, d, bs, as, bt, bu, bv, bw, bx, dx, q, by int32
	var dy, dz, O, bz, bA, bB, bC, bD, bE, bF, bG, P, bH, bI, bJ, bK int32
	var bL, bM, dA, bN, dB, bO, dC, bP, at, bQ, bR, bS, bT, v, w, x int32
	var y, dD, bU, dE, dF, dG, bV, dH, dI, dJ, dK, h, bW, bX, bY, bZ int32
	var dL, dM, dN, dO, dP, au, b0, b1, dQ, av, b2, Q, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, R, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, dR, dS, cp, dT, dU, dV, dW, z, cq, cr, cs, ct, dX int32
	var dY, cu, cv, dZ, d0, S, cw, cx, T, cy, cz, U, cA, cB, cC, j int32
	var V, cD, cE, W, cF, cG, E, X, d1, d2, d3, Y, cH, cI, Z, cJ int32
	var cK, cL, F int32
	var d4 int64
	_, _ = cS, d3
	cM = m.G0
	b = cM - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aw = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cN
	d4 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d4
	if l3 == 0 {
		goto E
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto e
	}
	if G == 0 {
		goto E
	}
	ax = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto F
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 6886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 24961
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, H+94797, b)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto j
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cJ {
		goto j
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cK
	if cK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
j:
	cL = m.G1
	Fn7008(m, cL+6721, 1020, cL+4278)
	a = m.M
	F = 0
g:
	m.G0 = b + 112
	return F
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cH {
		goto f
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cI
	if cI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 6886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 24961
	d1 = m.G10
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, X+94797, b+32)
	a = m.M
	goto e
ad:
	E = r + 2
	goto c
ae:
	E = r + 3
	goto c
h:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	aH = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[294])))
	ak = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[295])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c1, ak, c2)
	a = m.M
	if A == I {
		goto af
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		i = A
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aI + 1
	i = A
G:
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c7 = m.G21
	if c6 == c7 {
		goto ag
	}
	t = 0
	aP = -2147483643
	B = i
	aQ = b + 64 | 4
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	c8 = m.G72
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	da = m.G73
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = db
	dc = m.G46
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dd
	de = m.G74
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = df
	dg = m.G75
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dh
	aR = 0
	di = Fn7000(m, B, aQ, aP, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	if t == aR {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if k == 0 {
		goto i
	}
	dj = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[296])))
	l = m.Env.X_PyType_Lookup(m, aW, aX)
	a = m.M
	if l == 0 {
		goto ai
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dk)+136))
	if aY != 0 {
		goto aj
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		c = l
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ + 1
	c = l
I:
	dl = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[297])))
	n = m.Env.X_PyType_Lookup(m, a1, a2)
	a = m.M
	if n == 0 {
		goto ak
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+136))
	if a4 != 0 {
		goto al
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a5 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	a6 = a3
	o = n
an:
	dn = m.G21
	if a6 == dn {
		goto ao
	}
	u = 0
	C = o
	bb = b + 68
	bc = -2147483648
ap:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	L = Fn7000(m, C, bb, bc, ao)
	a = m.M
	if u == ao {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	if L == bh {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto L
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ap = do
aq:
	p = *(*int32)(unsafe.Add(a, uint32(ap)))
	if p == 0 {
		goto ar
	}
	dp = m.G5
	if p != dp {
		goto as
	}
ar:
	bm = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if bm != 0 {
		ap = bm
		goto aq
	}
	aq = 0
	N = aq
	e = aq
	f = aq
at:
	dr = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[298])))
	ds = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bq == 0 {
		goto au
	}
	dt = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, aj, bp)
	a = m.M
	g = dt
av:
	if g == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = br + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c0
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = m.Env.PyObject_VectorcallMethod(m, dw, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto n
	}
	as = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		bu = as
		goto ax
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt
ax:
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if d == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bw + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bx = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dx
	q = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[301])))
	if q == 0 {
		goto az
	}
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < by {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = by + 1
aA:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[302])))
	O = m.Env.PyObject_VectorcallMethod(m, dz, b+64, int32(-2147483647), q)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bF
	if O != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
b:
	bT = m.G1
	Fn7008(m, bT+6721, 1028, bT+4278)
	a = m.M
	Fn7209(m, D, b+108, b+104, b+100)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if y == 0 {
		goto o
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dD)+64))
	if bU != 0 {
		goto aC
	}
	dE = m.Env.PyObject_Call(m, c, y, int32(0))
	a = m.M
	h = dE
P:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto Q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	bY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bY {
		goto R
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bZ
	if bZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	if h == 0 {
		goto o
	}
	dL = m.G12
	if h == dL {
		goto S
	}
	dM = m.G11
	if h == dM {
		goto S
	}
	dN = m.G5
	if h != dN {
		goto aD
	}
S:
	dO = m.G12
	au = base.B2i32(h == dO)
aE:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	if au < 0 {
		goto o
	}
	if au != 0 {
		goto aF
	}
	dQ = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn7032(m, dQ, v, w, x)
	a = m.M
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
o:
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = N
	if Q == 0 {
		goto p
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b3 {
		goto p
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4
	if b4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	if e == 0 {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if f == 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S == 0 {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cw {
		goto i
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cx
	if cx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if T == 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cy {
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cz
	if cz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
r:
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if U == 0 {
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cA {
		goto s
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cB
	if cB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	cC = m.G1
	Fn7008(m, cC+6721, 1021, cC+4278)
	a = m.M
	j = 0
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cD {
		goto t
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cE
	if cE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		F = j
		goto g
	}
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cF {
		F = j
		goto g
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cG
	if cG != 0 {
		F = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	F = j
	goto g
U:
	aC = (2 - l2) & 3
	if aC == 0 {
		ai = l2
		goto aG
	}
	ag = l2
	ah = b + 56 + l2<<2
	aD = aC
aH:
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cV == 0 {
		E = ag
		goto c
	}
	aE = ag + 1
	aF = aD + -1
	if aF != 0 {
		ag = aE
		ah = ah + 4
		aD = aF
		goto aH
	}
	ai = aE
aG:
	if uint32(l2+1) < 3 {
		goto h
	}
	r = ai
	s = b + 56 + ai<<2
aI:
	cW = *(*int32)(unsafe.Add(a, uint32(s)))
	if cW == 0 {
		E = r
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if cX != 0 {
		goto aJ
	}
	E = r + 1
	goto c
aa:
	af = 0
	cT = m.G1
	cU = Fn7196(m, l3, ax, b+64, af, b+56, l2, G, cT+6886, af)
	a = m.M
	if cU < af {
		goto e
	}
	goto U
E:
	if l2 != 2 {
		goto ac
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	goto h
F:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = 0
	cO = m.G1
	cP = Fn7196(m, l3, ax, b+64, ac, b+56, l2, G, cO+6886, ac)
	a = m.M
	if cP < ac {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto U
ab:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto F
aJ:
	cY = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if cY == 0 {
		goto ad
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if cZ == 0 {
		goto ae
	}
	aG = r + 4
	if aG != 2 {
		r = aG
		s = s + 16
		goto aI
	}
	goto h
af:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto aO
	}
	c3 = m.G15
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, aJ, c4)
	a = m.M
	if c5 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	aK = Fn7015(m, ak)
	a = m.M
	if aK == 0 {
		goto a
	}
	i = aK
	goto G
ag:
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aL {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aL + 1
aP:
	aM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aM {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aM + 1
aQ:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto V
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	t = am
	aP = 6
	B = al
	aQ = b + 64
	goto ah
ai:
	dZ = m.G4
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	m.Env.PyErr_SetObject(m, d0, aX)
	a = m.M
	goto a
aj:
	a0 = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, l, k, aW)
	a = m.M
	if a0 == 0 {
		goto a
	}
	c = a0
	goto I
m:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
ak:
	dX = m.G4
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	m.Env.PyErr_SetObject(m, dY, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto m
al:
	J = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, n, k, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	if J == 0 {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(J)+4))
	a6 = dm
	o = J
	goto an
ao:
	K = *(*int32)(unsafe.Add(a, uint32(o)+8))
	an = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a7 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a7 + 1
aR:
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a8 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a8 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto W
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	u = an
	C = K
	bb = b + 64
	bc = 1
	goto ap
as:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bn + 1
aT:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bo {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bo + 1
aU:
	dq = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	N = p
	e = ar
	f = dq
	goto at
au:
	du = m.Env.PyObject_GetAttr(m, aj, bp)
	a = m.M
	g = du
	goto av
u:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto X
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	if z == 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cs {
		j = O
		goto d
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ct
	if ct != 0 {
		j = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = O
	goto d
aV:
	dR = m.G1
	dS = m.Env.Py_EnterRecursiveCall(m, dR+12646)
	a = m.M
	if dS != 0 {
		goto Y
	}
	cp = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, bN, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cp != 0 {
		z = cp
		goto u
	}
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT != 0 {
		goto Y
	}
	dU = m.G1
	dV = m.G14
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	m.Env.PyErr_SetString(m, dW, dU+45831)
	a = m.M
Y:
	z = 0
	goto u
az:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto b
	}
	at = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		bR = at
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto b
	}
	bR = bQ
aW:
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
aB:
	bG = *(*int32)(unsafe.Add(a, uint32(D)+92))
	P = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = N
	if P == 0 {
		goto v
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto v
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto w
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		goto x
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	dA = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[303])))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dB)+64))
	if bO != 0 {
		goto aV
	}
	dC = m.Env.PyObject_Call(m, c, bN, int32(0))
	a = m.M
	z = dC
	goto u
aF:
	if v == 0 {
		goto y
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b9 {
		goto y
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ca
	if ca != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if w == 0 {
		goto z
	}
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cb {
		goto z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cc
	if cc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if x == 0 {
		goto A
	}
	cd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cd {
		goto A
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ce
	if ce != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	cf = *(*int32)(unsafe.Add(a, uint32(D)+92))
	R = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = N
	if R == 0 {
		goto B
	}
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cg {
		goto B
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ch
	if ch != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto C
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	if cj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto D
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		j = cm
		goto d
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	j = co
	goto d
aC:
	dF = m.G1
	dG = m.Env.Py_EnterRecursiveCall(m, dF+12646)
	a = m.M
	if dG != 0 {
		goto Z
	}
	bV = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, c, y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bV != 0 {
		h = bV
		goto P
	}
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH != 0 {
		goto Z
	}
	dI = m.G1
	dJ = m.G14
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	m.Env.PyErr_SetString(m, dK, dI+45831)
	a = m.M
Z:
	h = 0
	goto P
aD:
	dP = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	au = dP
	goto aE
}
func Fn8014(m *base.Module, l0 int32) int32 {
	a := m.M
	var cK, e, cL, aM, cM, cN, cO, aN, aO, T, ai, aP, aQ, aR, aS, aT int32
	var aU, aj, cP, cQ, cR, cS, ak, aV, al, aW, cT, aX, am, cU, aY, cV int32
	var aZ, a0, a1, a2, an, a3, a4, ao, U, ap, aq, a5, cW, a6, a7, V int32
	var cX, W, cY, a8, f, g, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, ar, dQ, dR, dS, dT int32
	var as, dU, dV, a9, dW, dX, C, dY, dZ, D, ba, d0, d1, d2, bb, bc int32
	var E, d3, d4, F, bd, d5, d6, d7, be, bf, at, d8, j, d9, ea, t int32
	var bg, eb, bh, G, ec, ed, ee, bi, bj, bk, bl, u, ef, eg, n, eh int32
	var bm, ei, bn, ej, ek, k, bo, bp, el, em, o, en, bq, eo, br, ep int32
	var eq, v, bs, bt, er, es, L, H, bu, bv, bw, bx, by, bz, bA, bB int32
	var et, eu, ev, bC, bD, I, bE, bF, ew, ex, ey, bG, bH, X, bI, bJ int32
	var N, bK, bL, bM, bN, bO, bP, p, w, q, bQ, bR, Y, bS, bT, bU int32
	var c, b, ez, eA, eB, eC, eD, O, P, eE, Z, bV, eF, aa, au, Q int32
	var av, aw, ax, eG, eH, eI, eJ, eK, bW, bX, ay, bY, eL, ab, bZ, l int32
	var az, x, b0, i, b1, b2, aA, b3, b4, b5, b6, b7, b8, eM, eN, b9 int32
	var ca, cb, J, d, K, ac, cc, cd, ce, cf, cg, ch, eO, y, ad, ci int32
	var cj, eP, r, ck, eQ, ae, aB, R, aC, aD, aE, eR, cl, cm, S, aF int32
	var eS, aG, cn, co, cp, z, eT, eU, cq, aH, aI, eV, s, af, aJ, ag int32
	var cr, cs, aK, A, ct, cu, cv, cw, cx, eW, eX, cy, eY, cz, cA, h int32
	var eZ, e0, cB, B, e1, cC, cD, cE, cF, cG, e2, ah, e3, cH, cI, e4 int32
	var e5, cJ, aL int32
	var e6, e7, e8, e9, fa int64
	_, _, _ = cT, eN, e1
	cK = m.G0
	e = cK - 240
	m.G0 = e
	cL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[304])))
	if aM == 0 {
		goto L
	}
	if aM != l0 {
		goto M
	}
	aL = 0
m:
	m.G0 = e + 240
	return aL
L:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aN {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN + 1
N:
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[304]))) = l0
	T = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[305]))) = T
	ai = 0
	if T != 0 {
		goto O
	}
	c = ai
	b = 1
a:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[304])))
	if eA == 0 {
		goto P
	}
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[305])))
	if c^1|base.B2i32(eC == 0) != 0 {
		goto c
	}
	eD = m.G1
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[306])))
	if P == 0 {
		goto g
	}
	eE = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[307])))
	if Z < 1 {
		goto n
	}
	bV = Z + -1
	eF = *(*int32)(unsafe.Add(a, uint32(P+bV<<3)+4))
	if eF < b {
		goto g
	}
	if Z == 1 {
		goto n
	}
	aa = 0
	au = bV
Q:
	Q = int32(uint32(au-aa)>>1) + aa
	av = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+4))
	if b < av {
		aw = aa
		ax = Q
		goto R
	}
	if b <= av {
		ay = Q
		goto S
	}
	aw = Q + 1
	ax = au
R:
	if aw < ax {
		aa = aw
		au = ax
		goto Q
	}
	bW = Q
	bX = av
T:
	ay = bW + base.B2i32(bX < b)
S:
	if Z <= ay {
		goto g
	}
	bY = P + ay<<3
	eL = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if eL != b {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bZ {
		h = ab
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bZ + 1
	h = ab
b:
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[305])))
	cB = 0
	B = m.Env.PyFrame_New(m, O, h, e0, cB)
	a = m.M
	if B == cB {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = b
	e1 = m.Env.PyTraceBack_Here(m, B)
	a = m.M
U:
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if B == 0 {
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cE {
		goto c
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cF
	if cF != 0 {
		goto c
	}
	cG = B
V:
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
c:
	e2 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[304])))
	if ah == 0 {
		goto d
	}
	e3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[304]))) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cH {
		goto d
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cI
	if cI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
d:
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[304])))
	if e5 != 0 {
		goto W
	}
	cJ = -1
X:
	aL = cJ
	goto m
M:
	cM = m.G1
	cN = m.G6
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	m.Env.PyErr_SetString(m, cO, cM+92811)
	a = m.M
	aL = -1
	goto m
O:
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aP {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aP + 1
Y:
	aQ = m.G1
	aR = m.Env.PyImport_AddModuleRef(m, aQ+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[308]))) = aR
	if aR == 0 {
		c = ai
		b = 1
		goto a
	}
	aS = m.G1
	aT = m.Env.PyImport_AddModuleRef(m, aS+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[309]))) = aT
	if aT == 0 {
		c = ai
		b = 1
		goto a
	}
	aU = 0
	aj = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[304])))
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[308])))
	cR = m.Env.PyObject_SetAttrString(m, cP, aj+76223, cQ)
	a = m.M
	if !(aU <= cR) {
		c = aU
		b = 1
		goto a
	}
	cS = m.G7
	ak = *(*int32)(unsafe.Add(a, uint32(cS)))
	if ak&-65536 == 51314688 {
		goto Z
	}
	aV = 16
	*(*int32)(unsafe.Add(a, uint32(e+aV))) = int32(uint32(ak) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(ak)>>(uint(aV)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al + 50404
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = al + 49329
	aW = e + 32
	cT = m.Env.PyOS_snprintf(m, aW, int32(200), al+66380, e)
	a = m.M
	aX = 1
	am = 0
	cU = m.Env.PyErr_WarnEx(m, am, aW, aX)
	a = m.M
	if cU < am {
		c = am
		b = aX
		goto a
	}
Z:
	aY = 0
	cV = m.G1
	aZ = m.Env.PyTuple_New(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[310]))) = aZ
	if aZ == 0 {
		c = aY
		b = 1
		goto a
	}
	a0 = 0
	a1 = m.G1
	a2 = m.Env.PyBytes_FromStringAndSize(m, a1+95378, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[311]))) = a2
	if a2 == 0 {
		c = a0
		b = 1
		goto a
	}
	an = 0
	a3 = m.G1
	a4 = m.Env.PyUnicode_FromStringAndSize(m, a3+95378, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[312]))) = a4
	if a4 == an {
		c = an
		b = 1
		goto a
	}
	ao = 0
	U = ao
	ap = ao
	aq = ao
aa:
	a5 = m.G1
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(a5+418096+U))))
	a6 = cW & 31
	a7 = 0
	V = m.Env.PyUnicode_DecodeUTF8(m, a5+418176+ap, a6, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = V
	if V == a7 {
		W = V
		goto p
	}
	if uint32(aq) < 3 {
		W = V
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(e)+32))
	W = cX
p:
	if W == 0 {
		goto ab
	}
	cY = m.G1
	*(*int32)(unsafe.Add(a, uint32(cY+897412+U+24))) = W
	a8 = aq + 1
	if a8 != 17 {
		U = U + 4
		ap = ap + a6
		aq = a8
		goto aa
	}
	f = 1
	g = 0
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[313])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = g
		b = f
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[314])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = g
		b = f
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[315])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = g
		b = f
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[316])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = g
		b = f
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[317])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = g
		b = f
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[318])))
	dg = m.Env.PyObject_Hash(m, df)
	a = m.M
	if dg == -1 {
		c = g
		b = f
		goto a
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[319])))
	dj = m.Env.PyObject_Hash(m, di)
	a = m.M
	if dj == -1 {
		c = g
		b = f
		goto a
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[320])))
	dm = m.Env.PyObject_Hash(m, dl)
	a = m.M
	if dm == -1 {
		c = g
		b = f
		goto a
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[321])))
	dp = m.Env.PyObject_Hash(m, do)
	a = m.M
	if dp == -1 {
		c = g
		b = f
		goto a
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[322])))
	ds = m.Env.PyObject_Hash(m, dr)
	a = m.M
	if ds == -1 {
		c = g
		b = f
		goto a
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[323])))
	dv = m.Env.PyObject_Hash(m, du)
	a = m.M
	if dv == -1 {
		c = g
		b = f
		goto a
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[324])))
	dy = m.Env.PyObject_Hash(m, dx)
	a = m.M
	if dy == -1 {
		c = g
		b = f
		goto a
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[325])))
	dB = m.Env.PyObject_Hash(m, dA)
	a = m.M
	if dB == -1 {
		c = g
		b = f
		goto a
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[326])))
	dE = m.Env.PyObject_Hash(m, dD)
	a = m.M
	if dE == -1 {
		c = g
		b = f
		goto a
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[327])))
	dH = m.Env.PyObject_Hash(m, dG)
	a = m.M
	if dH == -1 {
		c = g
		b = f
		goto a
	}
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[328])))
	dK = m.Env.PyObject_Hash(m, dJ)
	a = m.M
	if dK == -1 {
		c = g
		b = f
		goto a
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[329])))
	dN = m.Env.PyObject_Hash(m, dM)
	a = m.M
	if dN == -1 {
		c = g
		b = f
		goto a
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[330])))
	if dP == 0 {
		goto ac
	}
	ar = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[304])))
	dR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[319])))
	dS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[317])))
	dT = m.Env.PyObject_SetAttr(m, dQ, dR, dS)
	a = m.M
	if dT < 0 {
		goto e
	}
ac:
	as = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if as == 0 {
		goto e
	}
	dU = m.G1
	dV = m.Env.PyDict_GetItemString(m, as, dU+50404)
	a = m.M
	if dV != 0 {
		goto ad
	}
	a9 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[304])))
	dX = m.Env.PyDict_SetItemString(m, as, a9+50404, dW)
	a = m.M
	if dX < 0 {
		goto e
	}
ad:
	C = 0
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[325])))
	D = Fn8015(m, dZ, C, C, C, C)
	a = m.M
	if D == C {
		goto e
	}
	ba = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[305])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[325])))
	d2 = m.Env.PyDict_SetItem(m, d0, d1, D)
	a = m.M
	if d2 < 0 {
		bO = D
		bP = C
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto r
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	E = 0
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[329])))
	F = Fn8015(m, d4, E, E, E, E)
	a = m.M
	if F != 0 {
		goto ae
	}
	c = 1
	b = 2
	goto a
e:
	bU = 1
	c = bU
	b = bU
	goto a
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto s
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	Y = 1
	if q == 0 {
		c = Y
		b = p
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		c = Y
		b = p
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		c = Y
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = Y
	b = p
	goto a
q:
	p = 1
	w = bO
	q = bP
	goto f
ab:
	c = 0
	b = 1
	goto a
ae:
	bd = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[305])))
	d6 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[329])))
	d7 = m.Env.PyDict_SetItem(m, d5, d6, F)
	a = m.M
	if !(0 <= d7) {
		p = 2
		w = F
		q = E
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	at = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = d8
	j = 1
	d9 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[322])))
	ea = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[315])))
	t = Fn8015(m, d9, e+32, j, ea, j)
	a = m.M
	if t == 0 {
		c = j
		b = 4
		goto a
	}
	bg = 4
	eb = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[316])))
	G = Fn8016(m, t, bh)
	a = m.M
	if G == 0 {
		p = bg
		w = t
		q = E
		goto f
	}
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[305])))
	ee = m.Env.PyDict_SetItem(m, ed, bh, G)
	a = m.M
	if !(0 <= ee) {
		p = bg
		w = t
		q = G
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto u
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bk {
		goto v
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	if bl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	u = 6
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[325])))
	n = Fn8017(m, eg)
	a = m.M
	if n == 0 {
		c = j
		b = u
		goto a
	}
	eh = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[327])))
	ei = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bn == 0 {
		goto af
	}
	ej = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, n, bm)
	a = m.M
	k = ej
ag:
	if k == 0 {
		X = n
		goto w
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto x
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[329])))
	o = Fn8017(m, em)
	a = m.M
	if o == 0 {
		goto y
	}
	en = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[323])))
	eo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	br = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if br == 0 {
		goto ah
	}
	ep = m.T0[br].(func(*base.Module, int32, int32) int32)(m, o, bq)
	a = m.M
	v = ep
ai:
	if v == 0 {
		X = o
		goto w
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto z
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[316])))
	L = Fn8017(m, es)
	a = m.M
	if L == 0 {
		N = v
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = v
	H = Fn8018(m, k, e+36)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto B
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		goto C
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto D
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if H == 0 {
		c = j
		b = u
		goto a
	}
	bA = 0
	bB = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[305])))
	eu = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[326])))
	ev = m.Env.PyDict_SetItem(m, et, eu, H)
	a = m.M
	if bA <= ev {
		goto aj
	}
	p = 6
	w = H
	q = bA
	goto f
af:
	ek = m.Env.PyObject_GetAttr(m, n, bm)
	a = m.M
	k = ek
	goto ag
A:
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		goto E
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	if bL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	if N == 0 {
		c = j
		b = u
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bM {
		c = j
		b = u
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bN
	if bN != 0 {
		c = j
		b = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	c = j
	b = u
	goto a
y:
	N = 0
	goto A
w:
	bI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bI {
		goto F
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bJ
	if bJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	if k == 0 {
		c = j
		b = u
		goto a
	}
	goto y
ah:
	eq = m.Env.PyObject_GetAttr(m, o, bq)
	a = m.M
	v = eq
	goto ai
aj:
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		goto e
	}
	bE = 0
	bF = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[305])))
	ex = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[321])))
	ey = m.Env.PyDict_SetItem(m, ew, ex, I)
	a = m.M
	if ey < bE {
		bO = I
		bP = bE
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
g:
	l = *(*int32)(unsafe.Add(a, uint32(O)+88))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = az
	if l == az {
		goto ak
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b0 + 1
al:
	i = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if i == 0 {
		goto H
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b1 + 1
H:
	b2 = m.G1
	aA = m.Env.PyCode_NewEmpty(m, b2+3041, b2+50399, b)
	a = m.M
	if aA != 0 {
		goto am
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b3 {
		goto I
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b4
	if b4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto J
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	if i == 0 {
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 == 0 {
		cG = i
		goto V
	}
	goto c
n:
	eK = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bW = 0
	bX = eK
	goto T
P:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG != 0 {
		goto d
	}
	eH = m.G1
	eI = m.G3
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	m.Env.PyErr_SetString(m, eJ, eH+50399)
	a = m.M
	goto d
h:
	ac = *(*int32)(unsafe.Add(a, uint32(O)+88))
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = l
	if ac == 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cc {
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cd
	if cd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	if K == 0 {
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ce {
		goto j
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cf
	if cf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	if J == 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto k
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ch
	if ch != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	eO = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[306])))
	if y != 0 {
		goto an
	}
	ad = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if ad == 0 {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(ad))) = d
	ci = m.G1
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[306]))) = ad
	*(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[307]))) = 274877906945
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj + 1
	h = d
	goto b
ak:
	b9 = 0
	ca = m.G1
	cb = m.Env.PyCode_NewEmpty(m, ca+3041, ca+50399, b)
	a = m.M
	if cb == b9 {
		goto c
	}
	J = b9
	d = cb
	K = az
	goto h
am:
	eM = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if eM == i {
		J = i
		d = aA
		K = x
		goto h
	}
	eN = m.Env.PyException_SetTraceback(m, l, i)
	a = m.M
	J = i
	d = aA
	K = x
	goto h
an:
	eP = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[307])))
	if r < 1 {
		goto K
	}
	ck = r + -1
	eQ = *(*int32)(unsafe.Add(a, uint32(y+ck<<3)+4))
	if eQ < b {
		z = r
		goto l
	}
	if r == 1 {
		goto K
	}
	ae = 0
	aB = ck
ao:
	R = int32(uint32(aB-ae)>>1) + ae
	aC = *(*int32)(unsafe.Add(a, uint32(y+R<<3)+4))
	if b < aC {
		aD = ae
		aE = R
		goto ap
	}
	if b <= aC {
		S = R
		goto aq
	}
	aD = R + 1
	aE = aB
ap:
	if aD < aE {
		ae = aD
		aB = aE
		goto ao
	}
	cl = R
	cm = aC
ar:
	S = cl + base.B2i32(cm < b)
aq:
	if r <= S {
		z = S
		goto l
	}
	aF = y + S<<3
	eS = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if eS != b {
		z = S
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = d
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cn + 1
as:
	co = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < co {
		h = d
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cp
	if cp != 0 {
		h = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	h = d
	goto b
l:
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[331])))
	if r != eU {
		s = r
		af = y
		goto at
	}
	cq = r + 64
	aH = m.Env.PyMem_Realloc(m, y, cq<<3)
	a = m.M
	if aH == 0 {
		h = d
		goto b
	}
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[331]))) = cq
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[306]))) = aH
	eV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[307])))
	s = eV
	af = aH
at:
	if s <= z {
		cy = s
		goto au
	}
	aJ = (s - z) & 3
	if aJ == 0 {
		aK = s
		goto av
	}
	ag = s<<3 + af + -8
	cr = aJ
aw:
	e6 = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(ag+8))) = e6
	cs = cr + -1
	if cs != 0 {
		ag = ag + -8
		cr = cs
		goto aw
	}
	aK = s - aJ
av:
	if 4294967292 < uint32(z-s) {
		goto ax
	}
	A = aK<<3 + af + -32
	ct = aK
ay:
	cu = A + 24
	e7 = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(A+32))) = e7
	cv = A + 16
	e8 = *(*int64)(unsafe.Add(a, uint32(cv)))
	cw = A + 8
	e9 = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(cv))) = e9
	*(*int64)(unsafe.Add(a, uint32(cu))) = e8
	fa = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(cw))) = fa
	cx = ct + -4
	if z < cx {
		A = A + -32
		ct = cx
		goto ay
	}
ax:
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[307])))
	cy = eX
au:
	eY = m.G1
	*(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[307]))) = cy + 1
	cz = af + z<<3
	*(*int32)(unsafe.Add(a, uint32(cz))) = d
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = b
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cA + 1
	h = d
	goto b
K:
	eR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cl = 0
	cm = eR
	goto ar
W:
	cJ = 0
	goto X
}
func Fn8473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cU, b, aB, cV, O, aC, ai, aD, aj, aE, cW, cX, ak, aF, al, aG int32
	var P, cY, cZ, c0, c1, c2, aH, am, an, aI, c3, aJ, aK, ao, B, C int32
	var c4, c5, c6, c7, aL, c, g, aM, aN, aO, c8, c9, Q, aP, aQ, aR int32
	var aS, da, aT, db, aU, dc, dd, aV, de, aW, df, aX, dg, dh, di, dj int32
	var aY, aZ, a0, a1, a2, a3, dk, dl, R, a4, a5, a6, a7, dm, a8, dn int32
	var a9, do, dp, ba, u, bb, dq, bc, dr, ds, bd, dt, be, du, dv, bf int32
	var bg, bh, bi, dw, bj, dx, bk, dy, dz, dA, dB, bl, bm, bn, bo, dC int32
	var bp, bq, d, br, dD, dE, bs, dF, dG, i, dH, ap, aq, S, dI, dJ int32
	var dK, bt, D, dL, dM, F, bu, bv, dN, dO, ar, as, bw, bx, by, bz int32
	var bA, at, bB, G, H, bC, bD, bE, bF, T, au, bG, bH, bI, dP, dQ int32
	var e, bJ, bK, bL, dR, dS, bM, bN, U, bO, dT, bP, av, bQ, bR, I int32
	var dU, dV, dW, dX, bS, bT, bU, dY, dZ, d0, V, bV, aw, bW, ax, bX int32
	var bY, J, K, bZ, b0, f, b1, b2, d1, ay, j, v, W, d2, d3, X int32
	var b3, b4, b5, b6, k, l, b7, b8, d4, b9, d5, ca, d6, d7, cb, cc int32
	var cd, ce, d8, d9, w, cf, cg, ea, ch, eb, ci, ec, ed, cj, ck, cl int32
	var cm, cn, co, az, cp, cq, cr, cs, ee, ct, cu, ef, eg, eh, aA, cv int32
	var n, r, s, o, cw, cx, cy, cz, Y, Z, aa, cA, cB, ab, ac, cC int32
	var t, x, E, cD, cE, cF, cG, p, q, cH, y, z, cI, cJ, A, cK int32
	var h, ad, cL, cM, ae, cN, cO, L, af, ei, ej, ek, ag, cP, cQ, ah int32
	var cR, cS, cT, N int32
	var el int64
	_, _, _, _, _ = c0, dX, d0, eh, ek
	cU = m.G0
	b = cU - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aB = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cV
	el = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = el
	if l3 == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto h
	}
	if O == 0 {
		goto q
	}
	aC = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto r
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 24961
	cY = m.G10
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, P+94797, b+48)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	cT = m.G1
	Fn8063(m, cT+70516, 1921, cT+1558)
	a = m.M
	N = 0
j:
	m.G0 = b + 128
	return N
h:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag == 0 {
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cP {
		goto i
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cQ
	if cQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af + 24961
	ei = m.G10
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, af+94797, b+80)
	a = m.M
	goto h
X:
	L = B + 2
	goto f
Y:
	L = B + 3
	goto f
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if aN&16777216 == 0 {
		goto Z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, c9, b+112, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if Q != 0 {
		goto ab
	}
	A = 1940
d:
	cK = m.G1
	Fn8063(m, cK+70516, A, cK+1558)
	a = m.M
	h = 0
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad == 0 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cL {
		goto o
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cM
	if cM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		N = h
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cN {
		N = h
		goto j
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cO
	if cO != 0 {
		N = h
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	N = h
	goto j
t:
	aH = (2 - l2) & 3
	if aH == 0 {
		ao = l2
		goto ac
	}
	am = l2
	an = b + 104 + l2<<2
	aI = aH
ad:
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if c3 == 0 {
		L = am
		goto f
	}
	aJ = am + 1
	aK = aI + -1
	if aK != 0 {
		am = aJ
		an = an + 4
		aI = aK
		goto ad
	}
	ao = aJ
ac:
	if uint32(l2+1) < 3 {
		goto k
	}
	B = ao
	C = b + 104 + ao<<2
ae:
	c4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if c4 == 0 {
		L = B
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if c5 != 0 {
		goto af
	}
	L = B + 1
	goto f
U:
	c1 = m.G1
	c2 = Fn8248(m, l3, aC, b+112, b+104, l2, O, c1+74495)
	a = m.M
	if c2 < 0 {
		goto h
	}
	goto t
q:
	if l2 != 2 {
		goto W
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aG + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	goto k
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aE {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aE + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	cW = m.G1
	cX = Fn8248(m, l3, aC, b+112, b+104, l2, O, cW+74495)
	a = m.M
	if cX < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto t
V:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	goto r
af:
	c6 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if c6 == 0 {
		goto X
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if c7 == 0 {
		goto Y
	}
	aL = B + 4
	if aL != 2 {
		B = aL
		C = C + 16
		goto ae
	}
	goto k
Z:
	if aN&134217728 == 0 {
		goto ak
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	a3 = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	R = m.Env.PyObject_VectorcallMethod(m, dl, b+112, int32(-2147483645), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto u
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if R != 0 {
		goto am
	}
	A = 1947
	goto d
ab:
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aR {
		goto v
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	da = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[337])))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(db)+76))
	if aU == 0 {
		goto an
	}
	dc = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, aT, g)
	a = m.M
	aV = dc
ao:
	if 0 <= aV {
		goto ap
	}
	A = 1941
	goto d
an:
	dd = m.Env.PyObject_SetAttr(m, c, aT, g)
	a = m.M
	aV = dd
	goto ao
ap:
	de = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[338])))
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(df)+76))
	if aX == 0 {
		goto aq
	}
	dg = m.G5
	dh = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, dg)
	a = m.M
	aY = dh
ar:
	if 0 <= aY {
		goto as
	}
	A = 1942
	goto d
aq:
	di = m.G5
	dj = m.Env.PyObject_SetAttr(m, c, aW, di)
	a = m.M
	aY = dj
	goto ar
as:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		h = aZ
		goto b
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	h = a1
	goto b
g:
	cI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cI {
		h = z
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cJ
	if cJ != 0 {
		h = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	h = z
	goto b
a:
	cH = m.G1
	Fn8063(m, cH+70516, q, cH+1558)
	a = m.M
	y = p
	z = br
	goto g
e:
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cD {
		goto w
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cE
	if cE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	cF = m.G1
	Fn8063(m, cF+70516, E, cF+1558)
	a = m.M
	cG = 0
	if x != 0 {
		y = x
		z = cG
		goto g
	}
	h = cG
	goto b
ak:
	dC = m.G20
	if aM != dC {
		goto at
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		d = g
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bp + 1
	d = g
x:
	br = 0
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[339])))
	bs = m.Env.PySequence_Contains(m, d, dE)
	a = m.M
	if br <= bs {
		goto au
	}
	p = d
	q = 1955
	goto a
am:
	a6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a6 {
		goto y
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a7
	if a7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	dm = m.G34
	a8 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < a8 {
		goto av
	}
	dn = m.G34
	*(*int32)(unsafe.Add(a, uint32(dn))) = a8 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	a9 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[341])))
	ba = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	u = m.Env.PyObject_VectorcallMethod(m, dp, b+112, int32(-2147483645), int32(0))
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		goto z
	}
	dq = m.G34
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = bc
	if bc != 0 {
		goto z
	}
	dr = m.G34
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
z:
	if u == 0 {
		A = 1948
		goto d
	}
	ds = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[337])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dt)+76))
	if be == 0 {
		goto aw
	}
	du = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, u)
	a = m.M
	bf = du
ax:
	bg = 0
	if bg <= bf {
		goto ay
	}
	t = u
	x = bg
	E = 1948
	goto e
aw:
	dv = m.Env.PyObject_SetAttr(m, c, bd, u)
	a = m.M
	bf = dv
	goto ax
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto A
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bi
	if bi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	dw = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[338])))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dx)+76))
	if bk == 0 {
		goto az
	}
	dy = m.G5
	dz = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, bj, dy)
	a = m.M
	bl = dz
aA:
	if 0 <= bl {
		goto aB
	}
	A = 1949
	goto d
az:
	dA = m.G5
	dB = m.Env.PyObject_SetAttr(m, c, bj, dA)
	a = m.M
	bl = dB
	goto aA
aB:
	bm = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		h = bm
		goto b
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn + 1
	h = bo
	goto b
at:
	bq = m.Env.PyObject_Str(m, g)
	a = m.M
	if bq != 0 {
		d = bq
		goto x
	}
	A = 1954
	goto d
au:
	if bs != 1 {
		goto aC
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[342])))
	i = Fn8058(m, dG)
	a = m.M
	if i != 0 {
		goto aD
	}
	p = d
	q = 1956
	goto a
l:
	cC = m.G1
	Fn8063(m, cC+70516, ac, cC+1558)
	a = m.M
	y = ab
	z = 0
	goto g
B:
	cA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cA {
		ab = Y
		ac = Z
		goto l
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cB
	if cB != 0 {
		ab = Y
		ac = Z
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ab = Y
	ac = Z
	goto l
c:
	cw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cw {
		goto C
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cx
	if cx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if n == 0 {
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cy {
		goto p
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cz
	if cz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if s == 0 {
		ab = d
		ac = r
		goto l
	}
	Y = d
	Z = r
	aa = s
	goto B
aC:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bI + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	e = m.Env.PyObject_VectorcallMethod(m, dQ, b+112, int32(-2147483646), int32(0))
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto D
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if e != 0 {
		goto aF
	}
	p = d
	q = 1957
	goto a
aD:
	dH = m.G1
	ap = 0
	aq = 1956
	S = m.Env.PyObject_Repr(m, g)
	a = m.M
	if S == 0 {
		n = 0
		r = aq
		s = ap
		o = i
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[344])))
	dJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dK = m.G20
	if dJ == dK {
		D = S
		goto E
	}
	bt = Fn8249(m, S, dI)
	a = m.M
	if bt != 0 {
		D = bt
		goto E
	}
	n = 0
	r = aq
	s = ap
	o = i
	goto c
E:
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[345])))
	F = m.Env.PyUnicode_Concat(m, dM, D)
	a = m.M
	if F == 0 {
		n = D
		r = aq
		s = ap
		o = i
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	dN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dO = m.G21
	if dN == dO {
		goto aG
	}
	bA = b + 116
	at = 0
	bB = -2147483647
	G = i
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	H = Fn8056(m, G, bA, bB)
	a = m.M
	Fn8022(m, at)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bE {
		goto H
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	T = 1956
	if H == 0 {
		p = d
		q = T
		goto a
	}
	au = 0
	Fn8097(m, H, au, au, au)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		p = d
		q = T
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		p = d
		q = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	p = d
	q = T
	goto a
aG:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bw + 1
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bx {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bx + 1
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bA = b + 112
	at = as
	bB = 2
	G = ar
	goto aH
aF:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dR = m.G31
	if bL == dR {
		goto aK
	}
	dS = m.G30
	if bL != dS {
		goto aL
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bM != 2 {
		I = bM
		goto J
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bO {
		bP = bN
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bO + 1
	dT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bP = dT
aM:
	av = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if bQ <= 1073741823 {
		ax = av
		bX = U
		bY = bQ
		goto K
	}
	J = av
	K = U
L:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		k = J
		l = K
		goto m
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 == 0 {
		b4 = e
		b5 = J
		b6 = K
		goto M
	}
	k = J
	l = K
m:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto N
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	d4 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[338])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(d5)+76))
	if ca == 0 {
		goto aN
	}
	d6 = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, c, b9, k)
	a = m.M
	cb = d6
aO:
	if 0 <= cb {
		goto aP
	}
	Y = l
	Z = 1957
	aa = k
	goto B
O:
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cr {
		goto P
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	if cs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	ee = Fn8323(m)
	a = m.M
	if ee != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cq
	ct = m.G1
	if j != 0 {
		goto aR
	}
	cu = 24961
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ct + cu
	ef = m.G24
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, ct+48057, b+32)
	a = m.M
aQ:
	aA = 0
	cv = 1957
	if j == aA {
		p = d
		q = cv
		goto a
	}
	n = aA
	r = cv
	s = aA
	o = j
	goto c
aT:
	az = 1957
	if 1073741823 < X {
		n = W
		r = az
		s = v
		o = j
		goto c
	}
	cp = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	if cp != 0 {
		n = W
		r = az
		s = v
		o = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = W
	r = az
	s = v
	o = j
	goto c
M:
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	k = b5
	l = b6
	goto m
aL:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f != 0 {
		goto aU
	}
	t = e
	x = d
	E = 1957
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bY + 1
	J = ax
	K = bX
	goto L
aV:
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bV + 1
aW:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741824 <= bW {
		J = aw
		K = V
		goto L
	}
	ax = aw
	bX = V
	bY = bW
	goto K
J:
	if I < 3 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dU = m.G1
	dV = m.G24
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, dU+94881, b)
	a = m.M
	t = e
	x = d
	E = 1957
	goto e
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bR == 2 {
		goto aV
	}
	I = bR
	goto J
aX:
	bS = 1957
	if I < 0 {
		t = e
		x = d
		E = bS
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	bT = m.G1
	if I == 1 {
		goto aY
	}
	bU = 24961
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bT + bU
	dY = m.G24
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, bT+48057, b+16)
	a = m.M
	t = e
	x = d
	E = bS
	goto e
aY:
	bU = 95378
	goto aZ
aU:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(d1)+112))
	j = m.T0[ay].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if j == 0 {
		cq = 0
		goto O
	}
	v = m.T0[ay].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if v == 0 {
		cq = 1
		goto O
	}
	W = 0
	d2 = m.T0[ay].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	d3 = Fn8324(m, d2, 2)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if d3 < W {
		goto aT
	}
	if 1073741823 < X {
		k = v
		l = j
		goto m
	}
	b3 = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		k = v
		l = j
		goto m
	}
	b4 = f
	b5 = v
	b6 = j
	goto M
aN:
	d7 = m.Env.PyObject_SetAttr(m, c, b9, k)
	a = m.M
	cb = d7
	goto aO
aP:
	cc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cc {
		goto R
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cd
	if cd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ce + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	w = m.Env.PyObject_VectorcallMethod(m, d9, b+112, int32(-2147483646), int32(0))
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto S
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if w == 0 {
		p = l
		q = 1959
		goto a
	}
	ea = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[337])))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eb)+76))
	if ci == 0 {
		goto a1
	}
	ec = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, c, ch, w)
	a = m.M
	cj = ec
a2:
	if 0 <= cj {
		goto a3
	}
	t = w
	x = l
	E = 1959
	goto e
a1:
	ed = m.Env.PyObject_SetAttr(m, c, ch, w)
	a = m.M
	cj = ed
	goto a2
a3:
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ck {
		goto T
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	if cl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if !(cn <= 1073741823) {
		y = l
		z = cm
		goto g
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	y = l
	z = co
	goto g
aR:
	cu = 95378
	goto aS
}
func Fn8816(m *base.Module, l0 int32) int32 {
	a := m.M
	var cN, b, cO, aQ, cP, cQ, cR, aR, aS, O, P, aT, aU, aV, aW, aX int32
	var aY, ah, cS, cT, cU, cV, ai, aZ, aj, a0, cW, a1, ak, cX, al, cY int32
	var a2, am, a3, a4, an, a5, a6, H, a7, cZ, a8, c0, Q, ao, a9, c1 int32
	var ba, bb, bc, bd, c2, be, ap, c3, c4, c5, bf, c6, c7, aq, c8, c9 int32
	var da, db, h, ar, dc, dd, bg, de, df, R, as, at, au, av, u, S int32
	var bh, bi, bj, bk, bl, dg, dh, di, bm, bn, d, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, C, bo, du, dv, dw, bp, bq, T, dx, dy int32
	var dz, D, br, dA, dB, dC, bs, bt, dD, dE, i, dF, dG, bu, bv, bw int32
	var dH, aw, U, bx, n, dI, by, dJ, bz, dK, dL, v, bA, bB, bC, dM int32
	var dN, dO, bD, bE, dP, dQ, j, dR, dS, bF, bG, bH, dT, ax, V, bI int32
	var o, dU, bJ, dV, bK, dW, dX, w, bL, bM, bN, dY, dZ, d0, bO, bP int32
	var E, bQ, d1, d2, d3, bR, bS, W, X, bT, bU, p, q, bV, bW, bX int32
	var k, f, c, d4, d5, d6, d7, d8, I, J, d9, Y, bY, ea, Z, ay int32
	var K, az, aA, aB, eb, ec, ed, ee, ef, bZ, b0, aC, b1, eg, aa, b2 int32
	var r, aD, x, b3, l, b4, b5, aE, b6, b7, b8, b9, ca, cb, eh, ei int32
	var cc, cd, ce, F, e, G, ab, cf, cg, ch, ci, cj, ck, ej, y, ac int32
	var cl, cm, ek, s, cn, el, ad, aF, L, aG, aH, aI, em, co, cp, N int32
	var aJ, en, aK, cq, cr, cs, z, eo, ep, ct, aL, aM, eq, t, ae, aN int32
	var af, cu, cv, aO, A, cw, cx, cy, cz, cA, er, es, cB, et, cC, cD int32
	var g, eu, ev, cE, B, ew, cF, cG, cH, cI, cJ, ex, ag, ey, cK, cL int32
	var ez, eA, cM, aP int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, eS int64
	_, _, _ = cW, ei, ew
	cN = m.G0
	b = cN - 240
	m.G0 = b
	cO = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[347])))
	if aQ == 0 {
		goto F
	}
	if aQ != l0 {
		goto G
	}
	aP = 0
p:
	m.G0 = b + 240
	return aP
F:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aR {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aR + 1
H:
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[347]))) = l0
	O = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[348]))) = O
	P = 0
	if O == P {
		k = P
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aT {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aT + 1
I:
	aU = m.G1
	aV = m.Env.PyImport_AddModuleRef(m, aU+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[349]))) = aV
	if aV == 0 {
		k = P
		goto b
	}
	aW = m.G1
	aX = m.Env.PyImport_AddModuleRef(m, aW+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[350]))) = aX
	if aX == 0 {
		k = P
		goto b
	}
	aY = 0
	ah = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[347])))
	cT = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[349])))
	cU = m.Env.PyObject_SetAttrString(m, cS, ah+76223, cT)
	a = m.M
	if cU < aY {
		k = aY
		goto b
	}
	cV = m.G7
	ai = *(*int32)(unsafe.Add(a, uint32(cV)))
	if ai&-65536 == 51314688 {
		goto J
	}
	aZ = 16
	*(*int32)(unsafe.Add(a, uint32(b+aZ))) = int32(uint32(ai) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(ai)>>(uint(aZ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj + 61219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 49329
	a0 = b + 32
	cW = m.Env.PyOS_snprintf(m, a0, int32(200), aj+66380, b)
	a = m.M
	a1 = 1
	ak = 0
	cX = m.Env.PyErr_WarnEx(m, ak, a0, a1)
	a = m.M
	if cX < ak {
		f = ak
		c = a1
		goto a
	}
J:
	al = 0
	cY = m.G1
	a2 = m.Env.PyTuple_New(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[351]))) = a2
	if a2 == al {
		k = al
		goto b
	}
	am = 0
	a3 = m.G1
	a4 = m.Env.PyBytes_FromStringAndSize(m, a3+95378, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[352]))) = a4
	if a4 == am {
		k = am
		goto b
	}
	an = 0
	a5 = m.G1
	a6 = m.Env.PyUnicode_FromStringAndSize(m, a5+95378, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[353]))) = a6
	if a6 == an {
		f = an
		c = 1
		goto a
	}
	H = 0
	a7 = 1
	cZ = m.G1
	a8 = m.Env.PyUnicode_DecodeUTF8(m, cZ+480720, a7, H)
	a = m.M
	if a8 == H {
		k = H
		goto b
	}
	c0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[354]))) = a8
	Q = 28
	ao = a7
K:
	a9 = m.G1
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(a9+480496+Q+-24))))
	ba = c1 & 31
	bb = 0
	bc = m.Env.PyUnicode_DecodeUTF8(m, a9+480720+ao, ba, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	if bc == bb {
		k = H
		goto b
	}
	m.Env.PyUnicode_InternInPlace(m, b+32)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bd == 0 {
		k = H
		goto b
	}
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c2+904260+Q))) = bd
	be = Q + 4
	if be != 240 {
		Q = be
		ao = ao + ba
		goto K
	}
	ap = 24
L:
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+904260+ap)))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		goto M
	}
	bf = ap + 4
	if bf == 240 {
		goto N
	}
	ap = bf
	goto L
G:
	cP = m.G1
	cQ = m.G6
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.Env.PyErr_SetString(m, cR, cP+93685)
	a = m.M
	aP = -1
	goto p
d:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[347])))
	if eA != 0 {
		goto O
	}
	cM = -1
P:
	aP = cM
	goto p
a:
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[347])))
	if d5 == 0 {
		goto Q
	}
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[348])))
	if f^1|base.B2i32(d7 == 0) != 0 {
		goto e
	}
	d8 = m.G1
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[355])))
	if J == 0 {
		goto g
	}
	d9 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[356])))
	if Y < 1 {
		goto q
	}
	bY = Y + -1
	ea = *(*int32)(unsafe.Add(a, uint32(J+bY<<3)+4))
	if ea < c {
		goto g
	}
	if Y == 1 {
		goto q
	}
	Z = 0
	ay = bY
R:
	K = int32(uint32(ay-Z)>>1) + Z
	az = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+4))
	if c < az {
		aA = Z
		aB = K
		goto S
	}
	if c <= az {
		aC = K
		goto T
	}
	aA = K + 1
	aB = ay
S:
	if aA < aB {
		Z = aA
		ay = aB
		goto R
	}
	bZ = K
	b0 = az
U:
	aC = bZ + base.B2i32(b0 < c)
T:
	if Y <= aC {
		goto g
	}
	b1 = J + aC<<3
	eg = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if eg != c {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b2 {
		g = aa
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b2 + 1
	g = aa
c:
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[348])))
	cE = 0
	B = m.Env.PyFrame_New(m, I, g, ev, cE)
	a = m.M
	if B == cE {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = c
	ew = m.Env.PyTraceBack_Here(m, B)
	a = m.M
V:
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cF {
		goto r
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	if cG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if B == 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cH {
		goto e
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cI
	if cI != 0 {
		goto e
	}
	cJ = B
W:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
e:
	ex = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[347])))
	if ag == 0 {
		goto d
	}
	ey = m.G1
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[347]))) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cK {
		goto d
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL
	if cL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto d
b:
	f = k
	c = 1
	goto a
N:
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[357])))
	if c7 == 0 {
		goto X
	}
	aq = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[347])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[358])))
	da = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[359])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if db < 0 {
		goto h
	}
X:
	h = 1
	ar = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ar == 0 {
		k = h
		goto b
	}
	dc = m.G1
	dd = m.Env.PyDict_GetItemString(m, ar, dc+61219)
	a = m.M
	if dd != 0 {
		goto Y
	}
	bg = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[347])))
	df = m.Env.PyDict_SetItemString(m, ar, bg+61219, de)
	a = m.M
	if df < 0 {
		goto h
	}
Y:
	R = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[360])))
	at = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[361])))
	au = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[362])))
	av = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[363])))
	u = m.Env.PyList_New(m, int32(4))
	a = m.M
	if u != 0 {
		goto Z
	}
	f = h
	c = 16
	goto a
M:
	k = 0
	goto b
h:
	bX = 1
	f = bX
	c = bX
	goto a
Z:
	S = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(S))) = av
	bh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bh {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bh + 1
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bi {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bi + 1
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bj + 1
ac:
	bk = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bk {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bk + 1
ad:
	bl = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[348])))
	dh = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[364])))
	di = m.Env.PyDict_SetItem(m, dg, dh, u)
	a = m.M
	if 0 <= di {
		goto ae
	}
	p = 16
	q = u
f:
	bV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bV {
		f = h
		c = p
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bW
	if bW != 0 {
		f = h
		c = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = h
	c = p
	goto a
ae:
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto s
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	d = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dj
	eB = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[366])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[367])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = eE
	dk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dk
	eF = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eG
	dl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dm
	eH = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eK
	dn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dr
	eL = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = eL
	ds = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dt
	eM = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = eM
	C = Fn8817(m, b+32, 35)
	a = m.M
	if C == 0 {
		f = h
		c = 18
		goto a
	}
	bo = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[348])))
	dv = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[361])))
	dw = m.Env.PyDict_SetItem(m, du, dv, C)
	a = m.M
	if !(0 <= dw) {
		p = 18
		q = C
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	T = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dy
	eN = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eN
	dz = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dz
	D = Fn8817(m, b+32, 5)
	a = m.M
	if D == 0 {
		f = h
		c = 56
		goto a
	}
	br = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[348])))
	dB = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[360])))
	dC = m.Env.PyDict_SetItem(m, dA, dB, D)
	a = m.M
	if !(0 <= dC) {
		p = 56
		q = D
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[361])))
	i = Fn8818(m, dE)
	a = m.M
	if i == 0 {
		f = h
		c = 64
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dG = m.G48
	if dF != dG {
		goto af
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if bu <= 1073741823 {
		goto ag
	}
	n = i
i:
	dI = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[392])))
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bz == 0 {
		goto ah
	}
	dK = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, n, by)
	a = m.M
	v = dK
ai:
	if v != 0 {
		goto aj
	}
	W = 64
	X = n
ak:
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bT {
		f = h
		c = W
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bU
	if bU != 0 {
		f = h
		c = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	f = h
	c = W
	goto a
v:
	if 1073741823 < aw {
		n = U
		goto i
	}
	bx = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		n = U
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = U
	goto i
af:
	bw = m.Env.PyFrozenSet_New(m, i)
	a = m.M
	if bw != 0 {
		goto al
	}
	p = 64
	q = i
	goto f
ag:
	bv = bu + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	aw = bv
	U = i
	goto v
al:
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = dH
	U = bw
	goto v
ah:
	dL = m.Env.PyObject_GetAttr(m, n, by)
	a = m.M
	v = dL
	goto ai
aj:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto w
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	bC = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[348])))
	dN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[363])))
	dO = m.Env.PyDict_SetItem(m, dM, dN, v)
	a = m.M
	if !(0 <= dO) {
		p = 64
		q = v
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto x
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[360])))
	j = Fn8818(m, dQ)
	a = m.M
	if j == 0 {
		f = h
		c = 65
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dS = m.G48
	if dR != dS {
		goto am
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if bF <= 1073741823 {
		goto an
	}
	o = j
j:
	dU = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[392])))
	dV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bK == 0 {
		goto ao
	}
	dW = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, o, bJ)
	a = m.M
	w = dW
ap:
	if w != 0 {
		goto aq
	}
	W = 65
	X = o
	goto ak
y:
	if 1073741823 < ax {
		o = V
		goto j
	}
	bI = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		o = V
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = V
	goto j
am:
	bH = m.Env.PyFrozenSet_New(m, j)
	a = m.M
	if bH != 0 {
		goto ar
	}
	p = 65
	q = j
	goto f
an:
	bG = bF + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	ax = bG
	V = j
	goto y
ar:
	dT = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = dT
	V = bH
	goto y
ao:
	dX = m.Env.PyObject_GetAttr(m, o, bJ)
	a = m.M
	w = dX
	goto ap
aq:
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bL {
		goto z
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	bN = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[348])))
	dZ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[362])))
	d0 = m.Env.PyDict_SetItem(m, dY, dZ, w)
	a = m.M
	if !(0 <= d0) {
		p = 65
		q = w
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bO {
		goto A
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bP
	if bP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		goto h
	}
	bQ = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[348])))
	d2 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[393])))
	d3 = m.Env.PyDict_SetItem(m, d1, d2, E)
	a = m.M
	if !(0 <= d3) {
		p = 1
		q = E
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
g:
	r = *(*int32)(unsafe.Add(a, uint32(I)+88))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = aD
	if r == aD {
		goto as
	}
	x = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b3 + 1
at:
	l = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if l == 0 {
		goto B
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b4 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b4 + 1
B:
	b5 = m.G1
	aE = m.Env.PyCode_NewEmpty(m, b5+3247, b5+61214, c)
	a = m.M
	if aE != 0 {
		goto au
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b6 {
		goto C
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b7
	if b7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b8 {
		goto D
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	if b9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if l == 0 {
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb == 0 {
		cJ = l
		goto W
	}
	goto e
q:
	ef = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bZ = 0
	b0 = ef
	goto U
Q:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb != 0 {
		goto d
	}
	ec = m.G1
	ed = m.G3
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	m.Env.PyErr_SetString(m, ee, ec+61214)
	a = m.M
	goto d
k:
	ab = *(*int32)(unsafe.Add(a, uint32(I)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = r
	if ab == 0 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cf {
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg
	if cg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	if G == 0 {
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ch {
		goto m
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ci
	if ci != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	if F == 0 {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cj {
		goto n
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ck
	if ck != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	ej = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[355])))
	if y != 0 {
		goto av
	}
	ac = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if ac == 0 {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ac))) = e
	cl = m.G1
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[355]))) = ac
	*(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[356]))) = 274877906945
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
	g = e
	goto c
as:
	cc = 0
	cd = m.G1
	ce = m.Env.PyCode_NewEmpty(m, cd+3247, cd+61214, c)
	a = m.M
	if ce == cc {
		goto e
	}
	F = cc
	e = ce
	G = aD
	goto k
au:
	eh = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if eh == l {
		F = l
		e = aE
		G = x
		goto k
	}
	ei = m.Env.PyException_SetTraceback(m, r, l)
	a = m.M
	F = l
	e = aE
	G = x
	goto k
av:
	ek = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[356])))
	if s < 1 {
		goto E
	}
	cn = s + -1
	el = *(*int32)(unsafe.Add(a, uint32(y+cn<<3)+4))
	if el < c {
		z = s
		goto o
	}
	if s == 1 {
		goto E
	}
	ad = 0
	aF = cn
aw:
	L = int32(uint32(aF-ad)>>1) + ad
	aG = *(*int32)(unsafe.Add(a, uint32(y+L<<3)+4))
	if c < aG {
		aH = ad
		aI = L
		goto ax
	}
	if c <= aG {
		N = L
		goto ay
	}
	aH = L + 1
	aI = aF
ax:
	if aH < aI {
		ad = aH
		aF = aI
		goto aw
	}
	co = L
	cp = aG
az:
	N = co + base.B2i32(cp < c)
ay:
	if s <= N {
		z = N
		goto o
	}
	aJ = y + N<<3
	en = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if en != c {
		z = N
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
aA:
	cr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cr {
		g = e
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cs
	if cs != 0 {
		g = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	g = e
	goto c
o:
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[394])))
	if s != ep {
		t = s
		ae = y
		goto aB
	}
	ct = s + 64
	aL = m.Env.PyMem_Realloc(m, y, ct<<3)
	a = m.M
	if aL == 0 {
		g = e
		goto c
	}
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[394]))) = ct
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[355]))) = aL
	eq = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[356])))
	t = eq
	ae = aL
aB:
	if t <= z {
		cB = t
		goto aC
	}
	aN = (t - z) & 3
	if aN == 0 {
		aO = t
		goto aD
	}
	af = t<<3 + ae + -8
	cu = aN
aE:
	eO = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(af+8))) = eO
	cv = cu + -1
	if cv != 0 {
		af = af + -8
		cu = cv
		goto aE
	}
	aO = t - aN
aD:
	if 4294967292 < uint32(z-t) {
		goto aF
	}
	A = aO<<3 + ae + -32
	cw = aO
aG:
	cx = A + 24
	eP = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(A+32))) = eP
	cy = A + 16
	eQ = *(*int64)(unsafe.Add(a, uint32(cy)))
	cz = A + 8
	eR = *(*int64)(unsafe.Add(a, uint32(cz)))
	*(*int64)(unsafe.Add(a, uint32(cy))) = eR
	*(*int64)(unsafe.Add(a, uint32(cx))) = eQ
	eS = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(cz))) = eS
	cA = cw + -4
	if z < cA {
		A = A + -32
		cw = cA
		goto aG
	}
aF:
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[356])))
	cB = es
aC:
	et = m.G1
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[356]))) = cB + 1
	cC = ae + z<<3
	*(*int32)(unsafe.Add(a, uint32(cC))) = e
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = c
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cD + 1
	g = e
	goto c
E:
	em = *(*int32)(unsafe.Add(a, uint32(y)+4))
	co = 0
	cp = em
	goto az
O:
	cM = 0
	goto P
}
func Fn8933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ca, c, aB, cb, F, aC, W, aD, X, aE, cc, cd, Y, aF, Z, aG int32
	var G, ce, cf, cg, ch, ci, aH, aa, ab, aI, cj, aJ, aK, ac, l, n int32
	var ck, cl, cm, cn, aL, b, f, u, co, aM, cp, cq, cr, ad, cs, ct int32
	var cu, aN, cv, cw, cx, aO, cy, v, ae, aP, af, aQ, cz, aR, aS, aT int32
	var w, aU, ag, ah, ai, cA, cB, aj, aV, cC, ak, cD, cE, cF, aW, cG int32
	var cH, cI, cJ, cK, aX, cL, cM, cN, aY, cO, aZ, cP, H, al, I, cQ int32
	var cR, cS, am, a0, cT, J, cU, a1, cV, cW, cX, a2, cY, cZ, c0, c1 int32
	var c2, c3, c4, a3, x, a4, a5, c5, c6, o, a6, d, y, c7, a7, c8 int32
	var c9, da, an, db, dc, dd, a8, de, df, dg, a9, dh, z, ao, di, ba int32
	var ap, bb, bc, bd, be, A, bf, aq, ar, as, dj, dk, at, bg, dl, au int32
	var dm, dn, do, bh, dp, dq, dr, ds, dt, bi, du, dv, dw, bj, dx, bk int32
	var dy, K, av, L, dz, dA, dB, aw, bl, dC, N, dD, bm, dE, dF, dG int32
	var bn, dH, dI, dJ, dK, dL, dM, dN, bo, bp, B, bq, br, dO, dP, p int32
	var bs, e, bt, dQ, O, dR, dS, dT, bu, dU, bv, bw, dV, dW, dX, dY int32
	var bx, by, dZ, bz, bA, d0, bB, d1, bC, d2, bD, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, eb, ec, ax, ed, bE, bF, ee, bG, bH, ef, eg, eh, bI int32
	var ei, bJ, bK, ej, ek, bL, el, em, bM, bN, en, bO, eo, bP, ep, bQ int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, g, eB, P, Q, ay int32
	var bR, j, bS, bT, h, bU, bV, bW, bX, bY, k, i, R, bZ, b0, S int32
	var b1, b2, C, T, eC, eD, eE, U, b3, b4, V, b5, b6, b7, D, E int32
	var eF int64
	var eG, eH, q, r, eI, eJ, s, t, eK, eL, b8, az, eM, b9, aA, eN float64
	_, _, _, _ = cg, eb, ey, eE
	ca = m.G0
	c = ca - 112
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	aB = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cb
	eF = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[396])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = eF
	if l3 == 0 {
		goto F
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto l
	}
	if F == 0 {
		goto F
	}
	aC = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto G
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G + 45655
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G + 24961
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, G+94797, c+32)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if V == 0 {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b5 {
		goto t
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b6
	if b6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	b7 = m.G1
	Fn8838(m, b7+45648, 32, b7+3178)
	a = m.M
	D = 0
	E = c
n:
	m.G0 = E + 112
	return D
l:
	U = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if U == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(c+80))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = T + 45655
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = T + 24961
	eC = m.G10
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, T+94797, c+64)
	a = m.M
	goto l
T:
	C = l + 2
	goto j
U:
	C = l + 3
	goto j
o:
	b = *(*int32)(unsafe.Add(a, uint32(c)+108))
	f = *(*int32)(unsafe.Add(a, uint32(c)+104))
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	co = m.G33
	if u != co {
		goto V
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cp = m.G33
	if aM != cp {
		goto W
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+8))
	eH = *(*float64)(unsafe.Add(a, uint32(f)+8))
	cq = m.G12
	if base.F64_gt(eH, eG) == 0 {
		goto c
	}
	d = cq
a:
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c7 = m.G33
	if y != c7 {
		goto X
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c8 = m.G33
	if a7 != c8 {
		goto Y
	}
	eI = *(*float64)(unsafe.Add(a, uint32(b)+8))
	eJ = *(*float64)(unsafe.Add(a, uint32(f)+8))
	c9 = m.G12
	if base.F64_lt(eJ, eI) == 0 {
		goto d
	}
	e = c9
b:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dQ = m.G33
	if bt != dQ {
		goto Z
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dR = m.G33
	if O != dR {
		goto aa
	}
	eK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	eL = *(*float64)(unsafe.Add(a, uint32(e)+8))
	dS = m.Env.PyFloat_FromDouble(m, base.F64_sub(eK, eL))
	a = m.M
	g = dS
g:
	if g != 0 {
		goto ab
	}
	h = e
h:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto H
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if h == 0 {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto k
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	bY = m.G1
	Fn8838(m, bY+45648, 36, bY+3178)
	a = m.M
	k = 0
	i = c
u:
	R = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if R == 0 {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bZ {
		goto v
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b0
	if b0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	S = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if S == 0 {
		D = k
		E = i
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b1 {
		D = k
		E = i
		goto n
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b2
	if b2 != 0 {
		D = k
		E = i
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	D = k
	E = i
	goto n
I:
	aH = (2 - l2) & 3
	if aH == 0 {
		ac = l2
		goto ac
	}
	aa = l2
	ab = c + 104 + l2<<2
	aI = aH
ad:
	cj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cj == 0 {
		C = aa
		goto j
	}
	aJ = aa + 1
	aK = aI + -1
	if aK != 0 {
		aa = aJ
		ab = ab + 4
		aI = aK
		goto ad
	}
	ac = aJ
ac:
	if uint32(l2+1) < 3 {
		goto o
	}
	l = ac
	n = c + 104 + ac<<2
ae:
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if ck == 0 {
		C = l
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if cl != 0 {
		goto af
	}
	C = l + 1
	goto j
Q:
	ch = m.G1
	ci = Fn8934(m, l3, aC, c+88, c+104, l2, F, ch+45655)
	a = m.M
	if ci < 0 {
		goto l
	}
	goto I
F:
	if l2 != 2 {
		goto S
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = Z
	goto o
G:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aE {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aE + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = X
	cc = m.G1
	cd = Fn8934(m, l3, aC, c+88, c+104, l2, F, cc+45655)
	a = m.M
	if cd < 0 {
		goto l
	}
	if 1 < uint32(l2) {
		goto o
	}
	goto I
R:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = W
	goto G
af:
	cm = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if cm == 0 {
		goto T
	}
	cn = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if cn == 0 {
		goto U
	}
	aL = l + 4
	if aL != 2 {
		l = aL
		n = n + 16
		goto ae
	}
	goto o
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		d = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a6 + 1
	d = o
	goto a
p:
	c6 = m.G11
	o = c6
	goto w
J:
	c5 = m.G12
	if 0 < a5 {
		o = c5
		goto w
	}
	goto p
x:
	if x == 0 {
		goto p
	}
	if v&2 != 0 {
		goto ak
	}
	a4 = x
al:
	a5 = a4
	goto J
e:
	a3 = m.Env.PyObject_RichCompare(m, f, b, int32(4))
	a = m.M
	if a3 != 0 {
		d = a3
		goto a
	}
	goto k
c:
	c4 = m.G11
	d = c4
	goto a
V:
	cx = m.G34
	if u != cx {
		goto am
	}
	if f == b {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cy = m.G34
	if aO != cy {
		goto an
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != ae {
		goto ao
	}
	w = int32(uint32(v) >> 3)
ap:
	if w == 0 {
		goto p
	}
	if w == 1 {
		goto aq
	}
	aU = w<<2 + 8
	ag = w
	ah = f + aU
	ai = b + aU
ar:
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	cB = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = cA - cB
	if uint32(ag) < 2 {
		x = aj
		goto x
	}
	aV = -4
	if aj == 0 {
		ag = ag + -1
		ah = ah + aV
		ai = ai + aV
		goto ar
	}
	x = aj
	goto x
W:
	cr = m.G34
	if aM != cr {
		goto e
	}
	q = *(*float64)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(ad) {
		goto as
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ct = m.G12
	if base.F64_gt(q, base.F64_convert_i32_s(cs*(1-ad&3))) == 0 {
		goto c
	}
	d = ct
	goto a
as:
	if uint64(base.I64_reinterpret_f64(q)<<1) < 18437736874454810624 {
		goto at
	}
	cu = m.G12
	if base.F64_gt(q, float64(0)) == 0 {
		goto c
	}
	d = cu
	goto a
at:
	aN = ad & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto au
	}
	cv = m.G12
	if 1 < uint32(aN) {
		d = cv
		goto a
	}
	if base.F64_lt(q, float64(1.073741824e+09)) == 0 {
		goto e
	}
	goto c
au:
	if aN == 0 {
		goto c
	}
	cw = m.G12
	if base.F64_gt(q, float64(-1.073741824e+09)) == 0 {
		goto e
	}
	d = cw
	goto a
aq:
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = c2 - c3
	goto x
am:
	cI = m.G20
	if u != cI {
		goto av
	}
	if f == b {
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cK = m.G20
	if cJ != cK {
		goto e
	}
	aX = m.Env.PyUnicode_Compare(m, f, b)
	a = m.M
	if aX != -1 {
		goto aw
	}
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL != 0 {
		goto k
	}
aw:
	cM = m.G11
	cN = m.G12
	if 0 < aX {
		goto ax
	}
	aY = cM
ay:
	d = aY
	goto a
an:
	cC = m.G33
	if aO != cC {
		goto e
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(ak) {
		goto az
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cE = m.G12
	if base.F64_lt(r, base.F64_convert_i32_s(cD*(1-ak&3))) == 0 {
		goto c
	}
	d = cE
	goto a
ao:
	aP = 3
	af = v & aP
	aQ = ae & aP
	if uint32(aQ) < uint32(af) {
		goto p
	}
	cz = m.G12
	if uint32(af) < uint32(aQ) {
		o = cz
		goto w
	}
	aR = 3
	aS = int32(uint32(v) >> (uint(aR) % 32))
	aT = (aS - int32(uint32(ae)>>(uint(aR)%32))) * (1 - af)
	if aT != 0 {
		a5 = aT
		goto J
	}
	w = aS
	goto ap
az:
	if uint64(base.I64_reinterpret_f64(r)<<1) < 18437736874454810624 {
		goto aA
	}
	cF = m.G12
	if base.F64_lt(r, float64(0)) == 0 {
		goto c
	}
	d = cF
	goto a
aA:
	aW = ak & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto aB
	}
	if 1 < uint32(aW) {
		goto c
	}
	cG = m.G12
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		d = cG
		goto a
	}
	goto e
aB:
	cH = m.G12
	if aW == 0 {
		d = cH
		goto a
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto e
	}
	goto c
av:
	cO = m.G35
	if u != cO {
		goto aC
	}
	if f == b {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cP = m.G35
	if aZ != cP {
		goto aD
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H < al {
		goto aE
	}
	I = al
aF:
	if I != 0 {
		goto aG
	}
	cQ = m.G12
	if H == 0 {
		goto c
	}
	d = cQ
	goto a
ax:
	aY = cN
	goto ay
aC:
	cX = m.G36
	if u != cX {
		goto e
	}
	if f == b {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cY = m.G36
	if a2 != cY {
		goto aH
	}
	cZ = Fn8936(m, f, b)
	a = m.M
	d = cZ
	goto a
aD:
	cV = m.G36
	if aZ != cV {
		goto e
	}
	cW = Fn8935(m, f, b)
	a = m.M
	d = cW
	goto a
aG:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	am = cR - cS
	if I < 2 {
		J = am
		goto K
	}
	if am != 0 {
		J = am
		goto K
	}
	a0 = 16
	cT = m.Env.Memcmp(m, f+a0, b+a0, I)
	a = m.M
	J = cT
K:
	cU = m.G12
	if J != 0 {
		goto aI
	}
	a1 = H - al
aJ:
	if 0 < a1 {
		d = cU
		goto a
	}
	goto c
aE:
	I = H
	goto aF
aI:
	a1 = J
	goto aJ
aH:
	c0 = m.G35
	if a2 != c0 {
		goto e
	}
	c1 = Fn8937(m, f, b)
	a = m.M
	d = c1
	goto a
ak:
	a4 = 0 - x
	goto al
y:
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		e = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bs + 1
	e = p
	goto b
q:
	dP = m.G11
	p = dP
	goto y
L:
	dO = m.G12
	if br < 0 {
		p = dO
		goto y
	}
	goto q
z:
	if B == 0 {
		goto q
	}
	if z&2 != 0 {
		goto aK
	}
	bq = B
aL:
	br = bq
	goto L
f:
	bo = 0
	bp = m.Env.PyObject_RichCompare(m, f, b, bo)
	a = m.M
	if bp != 0 {
		e = bp
		goto b
	}
	h = bo
	goto h
d:
	dN = m.G11
	e = dN
	goto b
X:
	dg = m.G34
	if y != dg {
		goto aM
	}
	if f == b {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dh = m.G34
	if a9 != dh {
		goto aN
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z != ao {
		goto aO
	}
	A = int32(uint32(z) >> 3)
aP:
	if A == 0 {
		goto q
	}
	if A == 1 {
		goto aQ
	}
	bf = A<<2 + 8
	aq = A
	ar = b + bf
	as = f + bf
aR:
	dj = *(*int32)(unsafe.Add(a, uint32(as)))
	dk = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = dj - dk
	if uint32(aq) < 2 {
		B = at
		goto z
	}
	bg = -4
	if at == 0 {
		aq = aq + -1
		ar = ar + bg
		as = as + bg
		goto aR
	}
	B = at
	goto z
Y:
	da = m.G34
	if a7 != da {
		goto f
	}
	s = *(*float64)(unsafe.Add(a, uint32(f)+8))
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(an) {
		goto aS
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dc = m.G12
	if base.F64_lt(s, base.F64_convert_i32_s(db*(1-an&3))) == 0 {
		goto d
	}
	e = dc
	goto b
aS:
	if uint64(base.I64_reinterpret_f64(s)<<1) < 18437736874454810624 {
		goto aT
	}
	dd = m.G12
	if base.F64_lt(s, float64(0)) == 0 {
		goto d
	}
	e = dd
	goto b
aT:
	a8 = an & 3
	if base.F64_ge(s, float64(0)) == 0 {
		goto aU
	}
	if 1 < uint32(a8) {
		goto d
	}
	de = m.G12
	if base.F64_lt(s, float64(1.073741824e+09)) == 0 {
		goto f
	}
	e = de
	goto b
aU:
	df = m.G12
	if a8 == 0 {
		e = df
		goto b
	}
	if base.F64_gt(s, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	goto d
aQ:
	dL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = dL - dM
	goto z
aM:
	dr = m.G20
	if y != dr {
		goto aV
	}
	if f == b {
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dt = m.G20
	if ds != dt {
		goto f
	}
	bi = m.Env.PyUnicode_Compare(m, f, b)
	a = m.M
	if bi != -1 {
		goto M
	}
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto M
	}
	h = 0
	goto h
aN:
	dl = m.G33
	if a9 != dl {
		goto f
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(au) {
		goto aW
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dn = m.G12
	if base.F64_gt(t, base.F64_convert_i32_s(dm*(1-au&3))) == 0 {
		goto d
	}
	e = dn
	goto b
aO:
	di = m.G12
	ba = 3
	ap = z & ba
	bb = ao & ba
	if uint32(bb) < uint32(ap) {
		p = di
		goto y
	}
	if uint32(ap) < uint32(bb) {
		goto q
	}
	bc = 3
	bd = int32(uint32(z) >> (uint(bc) % 32))
	be = (bd - int32(uint32(ao)>>(uint(bc)%32))) * (1 - ap)
	if be != 0 {
		br = be
		goto L
	}
	A = bd
	goto aP
aW:
	if uint64(base.I64_reinterpret_f64(t)<<1) < 18437736874454810624 {
		goto aX
	}
	do = m.G12
	if base.F64_gt(t, float64(0)) == 0 {
		goto d
	}
	e = do
	goto b
aX:
	bh = au & 3
	if base.F64_ge(t, float64(0)) == 0 {
		goto aY
	}
	dp = m.G12
	if 1 < uint32(bh) {
		e = dp
		goto b
	}
	if base.F64_lt(t, float64(1.073741824e+09)) != 0 {
		goto d
	}
	goto f
aY:
	if bh == 0 {
		goto d
	}
	dq = m.G12
	if base.F64_gt(t, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	e = dq
	goto b
aV:
	dx = m.G35
	if y != dx {
		goto aZ
	}
	if f == b {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dy = m.G35
	if bk != dy {
		goto a0
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if K < av {
		goto a1
	}
	L = av
a2:
	if L != 0 {
		goto a3
	}
	dz = m.G12
	if K != 0 {
		goto d
	}
	e = dz
	goto b
M:
	dv = m.G11
	dw = m.G12
	if bi < 0 {
		goto a4
	}
	bj = dv
a5:
	e = bj
	goto b
a4:
	bj = dw
	goto a5
aZ:
	dG = m.G36
	if y != dG {
		goto f
	}
	if f == b {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dH = m.G36
	if bn != dH {
		goto a6
	}
	dI = Fn8939(m, f, b)
	a = m.M
	e = dI
	goto b
a0:
	dE = m.G36
	if bk != dE {
		goto f
	}
	dF = Fn8938(m, f, b)
	a = m.M
	e = dF
	goto b
a3:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	aw = dA - dB
	if L < 2 {
		N = aw
		goto N
	}
	if aw != 0 {
		N = aw
		goto N
	}
	bl = 16
	dC = m.Env.Memcmp(m, f+bl, b+bl, L)
	a = m.M
	N = dC
N:
	dD = m.G12
	if N != 0 {
		goto a7
	}
	bm = K - av
a8:
	if bm < 0 {
		e = dD
		goto b
	}
	goto d
a1:
	L = K
	goto a2
a7:
	bm = N
	goto a8
a6:
	dJ = m.G35
	if bn != dJ {
		goto f
	}
	dK = Fn8940(m, f, b)
	a = m.M
	e = dK
	goto b
aK:
	bq = 0 - B
	goto aL
i:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		k = j
		i = c
		goto u
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		k = j
		i = c
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = j
	i = c
	goto u
O:
	if 1073741823 < ay {
		j = Q
		goto i
	}
	bR = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		j = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = Q
	goto i
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	Q = d
	ay = P
	goto O
Z:
	ec = m.G34
	if bt != ec {
		goto a9
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ed = m.G34
	if ax != ed {
		goto ba
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bE) {
		goto bb
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(bF) {
		goto P
	}
	ee = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bG = ee * (1 - bF&3)
	if bG != 0 {
		goto bc
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if bH <= 1073741823 {
		goto bd
	}
	j = d
	goto i
aa:
	dT = m.G34
	if O != dT {
		goto be
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(bu) {
		goto bf
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bv = dU * (1 - bu&3)
	if bv != 0 {
		goto bg
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if bw <= 1073741823 {
		goto bh
	}
	j = d
	goto i
be:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if dX&1 == 0 {
		goto B
	}
	dY = m.G33
	bx = *(*int32)(unsafe.Add(a, uint32(dY)+48))
	if bx == 0 {
		goto B
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if by == 0 {
		goto B
	}
	dZ = m.T0[by].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	g = dZ
	goto g
C:
	eM = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dW = m.Env.PyFloat_FromDouble(m, base.F64_sub(eM, az))
	a = m.M
	g = dW
	goto g
bg:
	az = base.F64_convert_i32_s(bv)
	goto C
bf:
	b8 = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(b8, float64(-1)) != 0 {
		az = b8
		goto C
	}
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		az = float64(-1)
		goto C
	}
	h = e
	goto h
bh:
	P = bw + 1
	goto A
B:
	bz = *(*int32)(unsafe.Add(a, uint32(O)+48))
	if bz == 0 {
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if bA == 0 {
		goto r
	}
	d0 = m.G38
	bB = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	if d0 != bB {
		g = bB
		goto g
	}
	d1 = m.G38
	bC = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bC {
		goto r
	}
	d2 = m.G38
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = bD
	if bD != 0 {
		goto r
	}
	d3 = m.G38
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 45
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d5
	d8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 88
	d9 = m.G10
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, d8+95158, c)
	a = m.M
	h = e
	goto h
D:
	eN = *(*float64)(unsafe.Add(a, uint32(e)+8))
	eA = m.Env.PyFloat_FromDouble(m, base.F64_sub(aA, eN))
	a = m.M
	g = eA
	goto g
a9:
	ez = m.Env.PyNumber_Subtract(m, d, e)
	a = m.M
	g = ez
	goto g
E:
	bM = *(*int32)(unsafe.Add(a, uint32(ax)+48))
	if bM == 0 {
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if bN == 0 {
		goto s
	}
	en = m.G38
	bO = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	if en != bO {
		g = bO
		goto g
	}
	eo = m.G38
	bP = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < bP {
		goto s
	}
	ep = m.G38
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = bQ
	if bQ != 0 {
		goto s
	}
	eq = m.G38
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 45
	er = *(*int32)(unsafe.Add(a, uint32(e)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+12))
	et = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eu
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = es
	ev = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 88
	ew = m.G10
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ev+95158, c+16)
	a = m.M
	h = e
	goto h
ba:
	ek = m.G33
	if ax != ek {
		goto E
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bL) {
		goto bi
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = base.F64_convert_i32_s(el * (1 - bL&3))
	goto D
P:
	ei = m.G34
	bJ = *(*int32)(unsafe.Add(a, uint32(ei)+48))
	if bJ == 0 {
		goto E
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if bK == 0 {
		goto E
	}
	ej = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	g = ej
	goto g
bb:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if eh&1 == 0 {
		goto P
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if bI <= 1073741823 {
		goto bj
	}
	j = d
	goto i
bc:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eg = m.Env.PyLong_FromSsize_t(m, ef*(1-bE&3)-bG)
	a = m.M
	g = eg
	goto g
bd:
	P = bH + 1
	goto A
bj:
	P = bI + 1
	goto A
bi:
	b9 = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(b9, float64(-1)) != 0 {
		aA = b9
		goto D
	}
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em == 0 {
		aA = float64(-1)
		goto D
	}
	h = e
	goto h
ab:
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = g
	ay = eB
	goto O
}
func Fn9716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dG, b, aF, dH, bd, aG, aH, be, aI, bf, aJ, bg, aK, bh, dI, dJ int32
	var bi, dK, bj, dL, bk, ag, bl, ah, bm, ai, dM, aL, dN, aM, aj, bn int32
	var bo, ak, bp, aN, aO, aP, bq, aQ, br, dO, bs, dP, bt, aR, al, bu int32
	var R, dQ, bv, bw, dR, dS, dT, f, S, bx, dU, e, dV, aS, dW, T int32
	var by, bz, dX, dY, dZ, bA, h, d0, d1, aT, aU, bB, bC, bD, bE, bF int32
	var y, p, bG, d2, q, bH, c, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var U, d3, d4, d5, d6, bR, bS, bT, bU, bV, bW, bX, bY, bZ, d7, aV int32
	var d8, V, b0, b1, d9, ea, eb, b2, d, b3, ec, aW, ed, W, b4, b5 int32
	var ee, ef, eg, b6, i, eh, ei, aX, aY, b7, b8, b9, ca, X, cb, z int32
	var cc, j, cd, ce, cf, cg, ej, ch, ek, ci, el, em, k, aZ, a0, en int32
	var cj, eo, ck, ep, eq, n, cl, er, cm, es, cn, et, eu, r, ev, ew int32
	var a1, a2, co, cp, cq, cr, s, A, cs, ct, ex, t, cu, B, cv, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, C, cJ, cK, cL int32
	var cM, cN, cO, a3, a4, a5, a6, a7, a8, a9, ba, D, E, F, G, H int32
	var I, J, K, cP, cQ, Y, Z, u, aa, ab, ac, ad, cR, cS, ey, ez int32
	var g, cT, cU, eA, eB, cV, eC, cW, eD, cX, eE, eF, L, eG, eH, am int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, an, ao, c7, c8, bb, ap, aq int32
	var ar, as, at, au, c9, da, av, ae, v, w, x, db, dc, dd, de, df int32
	var dg, dh, bc, N, O, di, o, l, P, dj, dk, dl, dm, Q, aw, dn int32
	var do, ax, dp, dq, ay, dr, ds, az, dt, du, dv, aA, eI, eJ, eK, aB int32
	var dw, dx, aC, dy, dz, aD, dA, dB, aE, dC, dD, dE, af int32
	var dF, eL, eM int64
	_, _, _ = dQ, dT, eK
	dG = m.G0
	b = dG - 112
	m.G0 = b
	dF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dF
	aF = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dH
	eL = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eM
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto g
	}
	if aG == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 12537
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 24961
	dQ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ah
	}
	bv = R + 7248
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	if l2 < 2 {
		goto aj
	}
	bw = 4
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bw
	dR = m.G10
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, R+94797, b)
	a = m.M
e:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aC == 0 {
		goto h
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dy {
		goto h
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dz
	if dz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
h:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aD == 0 {
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dA {
		goto i
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dB
	if dB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
i:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aE == 0 {
		goto j
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dC {
		goto j
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dD
	if dD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
j:
	dE = m.G1
	Fn9582(m, dE+12451, 186, dE+3834)
	a = m.M
	af = 0
f:
	m.G0 = b + 112
	return af
g:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aB == 0 {
		goto e
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dw {
		goto e
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dx
	if dx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 12537
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 24961
	eI = m.G10
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, aA+94797, b+32)
	a = m.M
	goto g
c:
	bx = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dV = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[400])))
	aS = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[401])))
	dW = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aS, dW)
	a = m.M
	if T == 0 {
		goto al
	}
	by = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < by {
		h = T
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = by + 1
	h = T
F:
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d1 = m.G21
	if d0 == d1 {
		goto am
	}
	bF = b + 84
	y = h
	p = 0
	bG = -2147483648
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	d2 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[402])))
	if q == 0 {
		bP = y
		bQ = p
		goto ao
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bH + 1
ap:
	c = m.Env.PyObject_Vectorcall(m, y, bF, bG, q)
	a = m.M
	if p == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bK {
		goto G
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bL
	if bL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bM {
		goto H
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	if bN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	if c != 0 {
		goto aq
	}
	bO = 0
	bP = bO
	bQ = bO
ao:
	U = 0
	a3 = 197
	a4 = U
	a5 = bP
	a6 = U
	a7 = bQ
	a8 = U
	a9 = U
	ba = U
ar:
	if a7 == 0 {
		Y = a3
		Z = a4
		u = a5
		aa = a6
		ab = a8
		ac = a9
		ad = ba
		goto l
	}
	D = a3
	E = a4
	F = a5
	G = a6
	H = a7
	I = a8
	J = a9
	K = ba
m:
	cP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cP {
		Y = D
		Z = E
		u = F
		aa = G
		ab = I
		ac = J
		ad = K
		goto l
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cQ
	if cQ != 0 {
		Y = D
		Z = E
		u = F
		aa = G
		ab = I
		ac = J
		ad = K
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	Y = D
	Z = E
	u = F
	aa = G
	ab = I
	ac = J
	ad = K
l:
	if u == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	if aa == 0 {
		av = Y
		ae = Z
		v = ab
		w = ac
		x = ad
		goto o
	}
	ap = Y
	aq = Z
	ar = aa
	as = ab
	at = ac
	au = ad
as:
	c9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c9 {
		av = ap
		ae = aq
		v = as
		w = at
		x = au
		goto o
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = da
	if da != 0 {
		av = ap
		ae = aq
		v = as
		w = at
		x = au
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	av = ap
	ae = aq
	v = as
	w = at
	x = au
o:
	if w == 0 {
		goto p
	}
	db = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < db {
		goto p
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dc
	if dc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	dd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dd {
		goto q
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = de
	if de != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if x == 0 {
		goto r
	}
	df = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < df {
		goto r
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dg
	if dg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	dh = m.G1
	Fn9582(m, dh+12451, av, dh+3834)
	a = m.M
	bc = 0
	if ae != 0 {
		o = ae
		l = bc
		P = bc
		goto a
	}
	Q = bc
I:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aw == 0 {
		goto s
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dn {
		goto s
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = do
	if do != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
s:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ax == 0 {
		goto t
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dp {
		goto t
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dq
	if dq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay == 0 {
		goto u
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dr {
		goto u
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ds
	if ds != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
u:
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az == 0 {
		af = Q
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dt {
		af = Q
		goto f
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = du
	if du != 0 {
		af = Q
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	af = Q
	goto f
z:
	aM = 0
	switch l2 + -2 {
	case 0:
		aN = aM
		aO = aM
		goto J
	case 1:
		bo = aM
		goto K
	case 2:
		goto at
	default:
		goto ag
	}
A:
	dI = m.G1
	dJ = Fn9680(m, l3, l1+l2<<2, b+80, b+64, l2, aG, dI+12537)
	a = m.M
	if dJ < 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bi != 0 {
		ag = bi
		goto au
	}
	dK = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bj {
		goto av
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = bj + 1
av:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	ag = bk
au:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bl != 0 {
		ai = bl
		goto aw
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bm {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bm + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	ai = ah
aw:
	if 1 < uint32(l2) {
		f = ai
		S = ag
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if dM == 0 {
		dv = l2
		goto E
	}
	aL = l2 + 1
	if aL == 2 {
		f = ai
		S = ag
		goto c
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b+64+aL<<2)))
	if dN == 0 {
		dv = aL
		goto E
	}
	f = ai
	S = ag
	goto c
B:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bh {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bh + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	goto A
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bg {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bg + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	goto B
D:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bf {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bf + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	goto C
af:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	be = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < be {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = be + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	goto D
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bq {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bq + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < br {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = br + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	if aO != 0 {
		aR = aO
		goto aE
	}
	dO = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bs {
		goto aF
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = bs + 1
aF:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	aR = bt
aE:
	if aN != 0 {
		f = aN
		S = aR
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bu {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bu + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	f = al
	S = aR
	goto c
K:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bp {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bp + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	aN = bo
	aO = ak
	goto J
at:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bn {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bn + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	bo = aj
	goto K
ah:
	bv = R + 7675
	goto ai
aj:
	bw = 2
	goto ak
a:
	dj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dj {
		goto L
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dk
	if dk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	if l == 0 {
		goto v
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dl {
		goto v
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dm
	if dm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	Q = P
	goto I
b:
	di = m.G1
	Fn9582(m, di+12451, O, di+3834)
	a = m.M
	o = c
	l = N
	P = 0
	goto a
M:
	N = 0
	O = 202
	goto b
w:
	bb = 0
	ap = 203
	aq = c
	ar = d
	as = bb
	at = bb
	au = bb
	goto as
aJ:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[404])))
	g = m.Env.PyUnicode_Join(m, ez, B)
	a = m.M
	if g != 0 {
		goto aK
	}
	an = 201
	ao = B
aL:
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c7 {
		N = g
		O = an
		goto b
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c8
	if c8 != 0 {
		N = g
		O = an
		goto b
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	N = g
	O = an
	goto b
N:
	if bU != 0 {
		goto aM
	}
	bV = 0
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < bX {
		o = c
		l = bV
		P = bW
		goto a
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = bX + 1
	o = c
	l = bV
	P = bY
	goto a
O:
	bT = m.G1
	Fn9582(m, bT+12451, 197, bT+3834)
	a = m.M
	Q = 0
	goto I
al:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aN
	}
	dX = m.G15
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, bz, dY)
	a = m.M
	if dZ == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bA = Fn9585(m, aS)
	a = m.M
	if bA == 0 {
		goto O
	}
	h = bA
	goto F
am:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bB {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bB + 1
aO:
	bC = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bC {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bC + 1
aP:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	bF = b + 80
	y = aT
	p = aU
	bG = 1
	goto an
aq:
	d3 = m.G12
	if c == d3 {
		goto Q
	}
	d4 = m.G11
	if c == d4 {
		goto Q
	}
	d5 = m.G5
	if c != d5 {
		goto aQ
	}
Q:
	d6 = m.G12
	bU = base.B2i32(c == d6)
	goto N
aQ:
	bR = 0
	bS = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bR <= bS {
		bU = bS
		goto N
	}
	N = bR
	O = 198
	goto b
aM:
	bZ = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[400])))
	aV = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[403])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, d7, aV, d8)
	a = m.M
	if V == 0 {
		goto aR
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b0 {
		d = V
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b0 + 1
	d = V
R:
	b3 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[400])))
	aW = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[405])))
	ed = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aW, ed)
	a = m.M
	if W == 0 {
		goto aS
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b4 {
		i = W
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b4 + 1
	i = W
S:
	eh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ei = m.G21
	if eh == ei {
		goto aT
	}
	X = i
	cb = b + 84
	z = 0
	cc = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	j = Fn9572(m, X, cb, cc)
	a = m.M
	if z == 0 {
		goto x
	}
	cd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cd {
		goto x
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ce
	if ce != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cf {
		goto T
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cg
	if cg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
T:
	if j == 0 {
		goto w
	}
	ej = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[406])))
	ek = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if ci == 0 {
		goto aV
	}
	el = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, e, ch)
	a = m.M
	k = el
aW:
	aZ = 0
	if k != 0 {
		goto aX
	}
	a0 = 0
	D = 204
	E = c
	F = aZ
	G = d
	H = j
	I = a0
	J = a0
	K = a0
	goto m
aR:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto aY
	}
	d9 = m.G15
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, b1, ea)
	a = m.M
	if eb == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	b2 = Fn9585(m, aV)
	a = m.M
	if b2 == 0 {
		goto M
	}
	d = b2
	goto R
aS:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto aZ
	}
	ee = m.G15
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, b5, ef)
	a = m.M
	if eg == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	b6 = Fn9585(m, aW)
	a = m.M
	if b6 == 0 {
		goto w
	}
	i = b6
	goto S
aT:
	aX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < b7 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = b7 + 1
a0:
	b8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < b8 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = b8 + 1
a1:
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	X = aX
	cb = b + 80
	z = aY
	cc = 2
	goto aU
aV:
	em = m.Env.PyObject_GetAttr(m, e, ch)
	a = m.M
	k = em
	goto aW
aX:
	en = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[407])))
	eo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if ck == 0 {
		goto a2
	}
	ep = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, e, cj)
	a = m.M
	n = ep
a3:
	if n != 0 {
		goto a4
	}
	cl = 0
	D = 205
	E = c
	F = aZ
	G = d
	H = j
	I = k
	J = cl
	K = cl
	goto m
a2:
	eq = m.Env.PyObject_GetAttr(m, e, cj)
	a = m.M
	n = eq
	goto a3
a4:
	er = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[408])))
	es = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if cn == 0 {
		goto a5
	}
	et = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, e, cm)
	a = m.M
	r = et
a6:
	if r != 0 {
		goto a7
	}
	D = 206
	E = c
	F = aZ
	G = d
	H = j
	I = k
	J = n
	K = 0
	goto m
a5:
	eu = m.Env.PyObject_GetAttr(m, e, cm)
	a = m.M
	r = eu
	goto a6
a7:
	ev = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ew = m.G21
	if ev == ew {
		goto a8
	}
	s = 0
	A = d
	cs = b + 80 | 4
	ct = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ex = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[409])))
	if t == 0 {
		cJ = s
		cK = A
		cL = j
		cM = k
		cN = n
		cO = r
		goto ba
	}
	cu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cu {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cu + 1
bb:
	B = m.Env.PyObject_Vectorcall(m, A, cs, ct, t)
	a = m.M
	if s == 0 {
		goto y
	}
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	cx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cx {
		goto V
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cy
	if cy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cz {
		goto W
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	cB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cB {
		goto X
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cC
	if cC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cD {
		goto Y
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cE
	if cE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		goto Z
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cH {
		goto aa
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cI
	if cI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	if B != 0 {
		goto aJ
	}
	C = 0
	cJ = C
	cK = C
	cL = C
	cM = C
	cN = C
	cO = C
ba:
	a3 = 202
	a4 = c
	a5 = cJ
	a6 = cK
	a7 = cL
	a8 = cM
	a9 = cN
	ba = cO
	goto ar
a8:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	co = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < co {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = co + 1
bc:
	cp = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cp {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cp + 1
bd:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto ab
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	s = a2
	A = a1
	cs = b + 80
	ct = 2
	goto a9
aK:
	cT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cT {
		goto ac
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cU
	if cU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	eA = m.G5
	if g == eA {
		goto d
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eB == 0 {
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cV {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cV + 1
be:
	eC = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[410])))
	eD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if cX == 0 {
		goto bf
	}
	eE = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, e, cW)
	a = m.M
	L = eE
bg:
	if L != 0 {
		goto bh
	}
	an = 211
	ao = f
	goto aL
d:
	c4 = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < c5 {
		o = c
		l = g
		P = c4
		goto a
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = c5 + 1
	o = c
	l = g
	P = c6
	goto a
bf:
	eF = m.Env.PyObject_GetAttr(m, e, cW)
	a = m.M
	L = eF
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dU
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	am = m.Env.PyObject_VectorcallMethod(m, eH, b+80, int32(-2147483644), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cY {
		goto ad
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ
	if cZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	c0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c0 {
		goto ae
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c1
	if c1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	if am == 0 {
		N = g
		O = 211
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c2 {
		goto d
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c3
	if c3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto d
}
func Fn9721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, dM, b, d, ay, dN, dO, bk, az, dP, dQ, dR, bl, h, dS, bm int32
	var dT, dU, dV, bn, dW, dX, bo, dY, bp, bq, br, bs, y, bt, bu, dZ int32
	var d0, aA, aB, bv, bw, d1, Z, aa, aC, J, aD, bx, by, bz, aE, d2 int32
	var d3, d4, bA, bB, bC, bD, aF, bE, bF, c, aG, aH, bG, d5, d6, d7 int32
	var d8, bH, d9, aI, bI, ea, bJ, aJ, bK, eb, bL, bM, ec, aK, ed, aL int32
	var bN, ee, aM, ef, eg, aN, bO, aO, bP, bQ, e, eh, ei, bR, aP, bS int32
	var aQ, bT, bU, bV, ej, ab, aR, aS, bW, ek, ac, el, bX, bY, ad, em int32
	var bZ, b0, aT, b1, en, aU, eo, K, b2, b3, ep, eq, er, b4, i, es int32
	var et, G, L, b5, b6, aV, aW, b7, b8, ae, z, af, ag, eu, ev, ah int32
	var b9, ca, cb, cc, cd, ce, A, ew, ex, ey, ez, cf, cg, eA, ai, ch int32
	var ci, cj, ck, cl, eB, aX, eC, N, cm, cn, eD, eE, eF, co, aY, B int32
	var eG, cp, eH, cq, eI, eJ, j, cr, cs, ct, cu, eK, eL, O, P, cv int32
	var cw, aZ, a0, cx, cy, l, C, aj, ak, eM, eN, eO, eP, cz, cA, cB int32
	var cC, al, cD, cE, H, eQ, eR, cF, a1, cG, cH, cI, cJ, cK, f, eS int32
	var k, am, cL, an, cM, cN, a2, eT, eU, eV, eW, eX, eY, eZ, a3, e0 int32
	var e1, cO, cP, cQ, cR, e2, a4, e3, e4, a5, cS, e5, e6, a6, g, a7 int32
	var cT, cU, cV, cW, e7, a8, e8, Q, cX, cY, e9, fa, fb, cZ, a9, n int32
	var I, fc, fd, c0, c1, D, fe, ff, ao, ba, c2, c3, c4, c5, R, c6 int32
	var E, c7, c8, fg, F, c9, fh, da, db, dc, dd, de, df, dg, dh, bb int32
	var di, dj, dk, dl, dm, dn, bc, do, dp, fi, dq, fj, ap, dr, ds, dt int32
	var du, dv, bd, o, p, q, dw, S, T, U, V, W, be, bf, dx, aq int32
	var ar, as, at, au, dy, dz, bg, bh, dA, r, s, t, u, av, dB, dC int32
	var X, v, w, x, aw, dD, dE, dF, dG, dH, dI, dJ, dK, bi, fk, dL int32
	var ax, bj int32
	_ = dV
	Y = 0
	dM = m.G0
	b = dM - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	ay = b + 8
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dN {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
		bj = Y
	}
C:
	m.G0 = b + 32
	return bj
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9593(m, l0)
	a = m.M
	bj = ax
	goto C
c:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aw == 0 {
		goto i
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dD {
		goto i
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dE
	if dE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	dF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dF {
		goto j
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dG
	if dG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if x == 0 {
		goto k
	}
	dH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dH {
		goto k
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dI
	if dI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if w == 0 {
		goto l
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dJ {
		goto l
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dK
	if dK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	bi = 0
	fk = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fk == bi {
		ax = bi
		goto e
	}
	dL = m.G1
	Fn9693(m)
	a = m.M
	Fn9582(m, dL+16474, X, dL+3834)
	a = m.M
	ax = bi
	goto e
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if av == 0 {
		X = r
		v = s
		w = t
		x = u
		goto c
	}
	dB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dB {
		X = r
		v = s
		w = t
		x = u
		goto c
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dC
	if dC != 0 {
		X = r
		v = s
		w = t
		x = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	X = r
	v = s
	w = t
	x = u
	goto c
m:
	dA = 0
	r = bg
	s = bh
	t = dA
	u = dA
	goto d
D:
	dy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dy {
		r = aq
		s = ar
		t = at
		u = au
		goto d
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dz
	if dz != 0 {
		r = aq
		s = ar
		t = at
		u = au
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	r = aq
	s = ar
	t = at
	u = au
	goto d
n:
	dx = 0
	aq = be
	ar = bf
	as = c
	at = dx
	au = dx
	goto D
f:
	if U == 0 {
		r = S
		s = T
		t = V
		u = W
		goto d
	}
	aq = S
	ar = T
	as = U
	at = V
	au = W
	goto D
a:
	dw = 0
	S = o
	T = dw
	U = p
	V = q
	W = dw
	goto f
E:
	o = 237
	p = c
	q = 0
	goto a
o:
	o = bd
	p = c
	q = 0
	goto a
F:
	o = 240
	p = du
	q = dv
	goto a
G:
	aH = bE
	bG = bF
H:
	switch aH {
	case 0:
		goto al
	default:
	}
	if aF == 0 {
		goto am
	}
	d5 = m.Env.PyDict_Size(m, c)
	a = m.M
	if aG == d5 {
		goto an
	}
	d6 = m.G1
	d7 = m.G6
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	m.Env.PyErr_SetString(m, d8, d6+42663)
	a = m.M
	ab = -1
p:
	aR = 0
	switch ab + 1 {
	case 0:
		S = 236
		T = aR
		U = c
		V = aR
		W = aR
		goto f
	case 1:
		goto q
	default:
	}
I:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	el = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = el
	if ac == 0 {
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bX {
		goto r
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bY
	if bY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	em = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = em
	if ad == 0 {
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bZ {
		goto s
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b0
	if b0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	b1 = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[400])))
	aU = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[412])))
	eo = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, en, aU, eo)
	a = m.M
	if K == aT {
		goto ao
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b2 {
		i = K
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b2 + 1
	i = K
J:
	es = *(*int32)(unsafe.Add(a, uint32(i)+4))
	et = m.G21
	if es == et {
		goto ap
	}
	ae = -2147483647
	z = i
	af = 0
	ag = ay
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	eu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eu
	ev = Fn9572(m, z, ag, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ev
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ah == 0 {
		goto u
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b9 {
		goto u
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ca
	if ca != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
u:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cc {
		goto K
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cd
	if cd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	ce = 237
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if A == 0 {
		o = ce
		p = c
		q = cb
		goto a
	}
	ew = m.G12
	if A == ew {
		goto L
	}
	ex = m.G11
	if A == ex {
		goto L
	}
	ey = m.G5
	if A != ey {
		goto aq
	}
L:
	ez = m.G12
	ai = A
	ch = base.B2i32(A != ez)
ar:
	ci = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ci {
		goto M
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cj
	if cj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
M:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ck
	if ch == ck {
		goto as
	}
	cl = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[400])))
	aX = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[413])))
	eC = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aX, eC)
	a = m.M
	if N == 0 {
		goto at
	}
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cm {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cm + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	B = N
av:
	eG = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[414])))
	eH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if cq == 0 {
		goto aw
	}
	eI = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, B, cp)
	a = m.M
	j = eI
ax:
	cr = 238
	if j == 0 {
		bd = cr
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cs {
		goto N
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ct
	if ct != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cu
	eK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eL = m.G21
	if eK == eL {
		goto ay
	}
	l = cu
	C = j
	aj = -2147483646
	ak = ay
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	eM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eM
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eO
	eP = Fn9572(m, C, ak, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eP
	if l == 0 {
		goto w
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto w
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	cB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cB {
		goto O
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cC
	if cC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if al == 0 {
		bd = cr
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cD {
		goto P
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cE
	if cE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
P:
	aH = 0
	bG = b + 16
	goto H
Q:
	aF = bA
	bE = 0
	bF = bB
	c = bC
	aG = bD
	goto G
R:
	bA = 0
	bB = b + 20
	bC = y
	bD = bs
	goto Q
ak:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aE
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d2
	if l2 == aE {
		du = bz
		dv = aE
		goto F
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aF = d3
	bE = 1
	bF = Y
	c = bz
	aG = d4
	goto G
aj:
	dO = m.G5
	if l2 == dO {
		goto az
	}
	bk = 232
	az = 0
	if l2 == az {
		bg = bk
		bh = az
		goto m
	}
	dP = m.G1
	dQ = m.G10
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	m.Env.PyErr_SetString(m, dR, dP+32934)
	a = m.M
	bg = bk
	bh = az
	goto m
az:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bl
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dS = m.G5
	if h == dS {
		bm = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bm + 18391
		dT = m.G4
		dU = *(*int32)(unsafe.Add(a, uint32(dT)))
		dV = m.Env.PyErr_Format(m, dU, bm+95018, b)
		a = m.M
		bg = 236
		bh = bl
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dW = m.G9
	dX = m.G1
	if bn == dW {
		goto aA
	}
	bo = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[416])))
	dY = m.G32
	if bn != dY {
		goto aB
	}
aA:
	bp = m.Env.PyDict_Size(m, h)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		aC = 1
		J = h
		aD = bp
		goto S
	}
	br = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq + br
	aC = br
	J = h
	aD = bp
S:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	if J != 0 {
		bA = aC
		bB = b + 20
		bC = J
		bD = aD
		goto Q
	}
	bx = 0
aC:
	by = 0
	X = 236
	v = by
	w = bx
	x = by
	goto c
aB:
	if bo == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	bs = 0
	y = m.Env.PyObject_VectorcallMethod(m, bo, b+4, int32(-2147483647), bs)
	a = m.M
	if y != 0 {
		goto aE
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bt
	bx = bt
	goto aC
g:
	aC = 0
	J = Z
	aD = aa
	goto S
aD:
	d1 = m.Env.PyObject_GetIter(m, h)
	a = m.M
	Z = d1
	aa = 0
	goto g
aE:
	bu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dZ = m.G31
	if bu == dZ {
		goto R
	}
	d0 = m.G30
	if bu == d0 {
		goto R
	}
	aA = m.Env.PyObject_GetIter(m, y)
	a = m.M
	aB = 0
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		Z = aA
		aa = aB
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		Z = aA
		aa = aB
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	Z = aA
	aa = aB
	goto g
x:
	du = c
	dv = 0
	goto F
aF:
	eS = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[417])))
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if am != 0 {
		goto aG
	}
	cL = *(*int32)(unsafe.Add(a, uint32(k)))
	if cL < 1073741824 {
		cN = cL
		a2 = k
		goto T
	}
	g = k
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cT {
		goto U
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = cU
	if cU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
U:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cV
	cW = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[400])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[418])))
	e8 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, e7, a8, e8)
	a = m.M
	if Q == cV {
		goto aH
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cX {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cX + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	n = Q
aJ:
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fd = m.G20
	if fc != fd {
		goto aK
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c0 {
		D = I
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c0 + 1
	D = I
V:
	fe = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ff = m.G21
	if fe == ff {
		goto aL
	}
	R = n
	c6 = ay
	E = 0
	c7 = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	c8 = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fg
	F = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[420])))
	if F == 0 {
		dj = E
		dk = D
		goto aN
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c9 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = c9 + 1
aO:
	fh = m.Env.PyObject_Vectorcall(m, R, c6, c7, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fh
	if E == 0 {
		goto y
	}
	da = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < da {
		goto y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = db
	if db != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
y:
	dc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dc {
		goto W
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dd
	if dd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	de = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < de {
		goto X
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = df
	if df != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	dg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dg {
		goto Y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dh
	if dh != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb
	di = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if di != 0 {
		goto aP
	}
	dj = bb
	dk = bb
aN:
	S = 240
	T = dj
	U = c
	V = dk
	W = g
	goto f
al:
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	aH = 1
	goto H
Z:
	goto aF
q:
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto aa
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	cI = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < cJ {
		ax = cI
		goto e
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = cJ + 1
	ax = cK
	goto e
ao:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto aQ
	}
	ep = m.G15
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, b3, eq)
	a = m.M
	if er == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	b4 = Fn9585(m, aU)
	a = m.M
	if b4 == 0 {
		goto E
	}
	i = b4
	goto J
aR:
	be = 236
	bf = 0
	goto n
aS:
	ek = Fn9723(m, e, b+20, b+16)
	a = m.M
	if ek != 0 {
		goto aR
	}
	goto I
aT:
	aS = 0
	bW = 236
	if bR < aS {
		be = bW
		bf = aS
		goto n
	}
	Fn9722(m, e)
	a = m.M
	be = bW
	bf = aS
	goto n
am:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = m.G31
	if bM != ec {
		goto aU
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ed <= aK {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK + 1
	aL = *(*int32)(unsafe.Add(a, uint32(c+aK<<2+16)))
	bN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if bN < 1073741824 {
		aO = aL
		bP = bN
		goto ab
	}
	e = aL
z:
	eh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+87)))
	if ei&4 == 0 {
		goto aS
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bR != 2 {
		goto aT
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bS {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bS + 1
aV:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bT {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bT + 1
aW:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto ac
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP
	goto I
an:
	bH = 0
	d9 = m.Env.PyDict_Next(m, c, b+24, b+4, b+28)
	a = m.M
	if d9 == bH {
		ab = bH
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bI {
		bJ = aI
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bI + 1
	ea = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bJ = ea
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bJ
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bK {
		bL = aJ
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bK + 1
	eb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bL = eb
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bL
	ab = 1
	goto p
aZ:
	ej = Fn9710(m)
	a = m.M
	ab = ej
	goto p
a0:
	bQ = m.Env.PyIter_Next(m, c)
	a = m.M
	if bQ == 0 {
		goto aZ
	}
	e = bQ
	goto z
ab:
	*(*int32)(unsafe.Add(a, uint32(aO))) = bP + 1
	e = aO
	goto z
aU:
	ee = m.G30
	if bM != ee {
		goto a0
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ef <= aM {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM + 1
	eg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(eg+aM<<2)))
	bO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741824 <= bO {
		e = aN
		goto z
	}
	aO = aN
	bP = bO
	goto ab
ap:
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b5 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b5 + 1
a1:
	b6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b6 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b6 + 1
a2:
	aV = 2
	aW = b + 4
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		ae = aV
		z = L
		af = G
		ag = aW
		goto t
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 != 0 {
		ae = aV
		z = L
		af = G
		ag = aW
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ae = aV
	z = L
	af = G
	ag = aW
	goto t
aq:
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if cg < cf {
		o = ce
		p = c
		q = cf
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = eA
	ch = base.B2i32(cg == 0)
	goto ar
as:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eR = m.G20
	if eQ != eR {
		goto a3
	}
	cF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cF {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cF + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	f = H
	goto Z
aw:
	eJ = m.Env.PyObject_GetAttr(m, B, cp)
	a = m.M
	j = eJ
	goto ax
a5:
	o = 238
	p = c
	q = 0
	goto a
at:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto ad
	}
	eD = m.G15
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, cn, eE)
	a = m.M
	if eF != 0 {
		goto a6
	}
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = co
	o = 238
	p = c
	q = co
	goto a
ad:
	aY = Fn9585(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	if aY == 0 {
		goto a5
	}
	B = aY
	goto av
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
ay:
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	P = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cv {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cv + 1
a7:
	cw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cw {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cw + 1
a8:
	aZ = 3
	a0 = b + 4
	cx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cx {
		l = P
		C = O
		aj = aZ
		ak = a0
		goto v
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cy
	if cy != 0 {
		l = P
		C = O
		aj = aZ
		ak = a0
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = P
	C = O
	aj = aZ
	ak = a0
	goto v
a3:
	a1 = m.Env.PyObject_Str(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	if a1 != 0 {
		f = a1
		goto Z
	}
	goto x
a9:
	if am <= an^2147483647 {
		goto ba
	}
	eT = m.G1
	eU = m.G28
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	m.Env.PyErr_SetString(m, eV, eT+13424)
	a = m.M
	goto x
T:
	*(*int32)(unsafe.Add(a, uint32(a2))) = cN + 1
	g = a2
	goto h
aG:
	an = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if an != 0 {
		goto a9
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= cM {
		g = f
		goto h
	}
	cN = cM
	a2 = f
	goto T
ba:
	if f == k {
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(f)))
	if eW != 1 {
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eX != -1 {
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eZ = m.G20
	if eY != eZ {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if a3&3 != 0 {
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e1 = m.G20
	if e0 != e1 {
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cP = 2
	cQ = 7
	if uint32(int32(uint32(a3)>>(uint(cP)%32))&cQ) < uint32(int32(uint32(cO)>>(uint(cP)%32))&cQ) {
		goto b
	}
	if a3&64 == 0 {
		goto bb
	}
	if cO&64 == 0 {
		goto b
	}
bb:
	cR = 240
	e2 = m.Env.PyUnicode_Resize(m, b+16, an+am)
	a = m.M
	if e2 != 0 {
		bd = cR
		goto o
	}
	a4 = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e4 = m.Env.PyUnicode_CopyCharacters(m, e3, am, k, a4, an)
	a = m.M
	if e4 < a4 {
		o = cR
		p = c
		q = a4
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cS {
		g = a5
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cS + 1
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a6 = e5
bc:
	if a6 == 0 {
		goto x
	}
	g = a6
	goto h
b:
	e6 = m.Env.PyUnicode_Concat(m, f, k)
	a = m.M
	a6 = e6
	goto bc
ae:
	S = 240
	T = 0
	U = c
	V = dt
	W = g
	goto f
A:
	dt = 0
	goto ae
aH:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto af
	}
	e9 = m.G15
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, cY, fa)
	a = m.M
	if fb != 0 {
		goto bd
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cZ
	dt = cZ
	goto ae
af:
	a9 = Fn9585(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	if a9 == 0 {
		goto A
	}
	n = a9
	goto aJ
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
aK:
	c1 = m.Env.PyObject_Str(m, I)
	a = m.M
	if c1 == 0 {
		goto A
	}
	D = c1
	goto V
aL:
	ao = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < c2 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = c2 + 1
be:
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c3 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = c3 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c4 {
		goto ag
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c5
	if c5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	R = ao
	c6 = b + 4
	E = ba
	c7 = 2
	goto aM
aP:
	dl = m.Env.PyNumber_Add(m, g, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dl
	if dl == 0 {
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dm {
		goto ah
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dn
	if dn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	do = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < do {
		goto ai
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dp
	if dp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aG
	fi = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fi
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dq
	fj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap == dq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dr {
		goto B
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ds
	if ds != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bj = fj
	goto C
}
func Fn11172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var de, b, P, df, Q, at, au, bb, av, bc, aw, bd, ax, be, ay, bf int32
	var az, bg, dg, dh, bh, R, bi, s, bj, S, bk, t, di, aA, dj, aB int32
	var dk, aC, dl, aD, T, bl, bm, U, bn, aE, aF, aG, bo, aH, bp, aI int32
	var bq, aJ, br, V, bs, aK, W, bt, v, dm, bu, bv, dn, do, dp, f int32
	var j, aL, w, x, dq, bw, bx, dr, by, ds, aM, dt, y, bz, bA, du int32
	var dv, dw, dx, dy, bB, bC, z, dz, bD, dA, bE, dB, k, dC, bF, dD int32
	var aN, dE, A, bG, bH, dF, dG, dH, dI, dJ, bI, aO, dK, bJ, dL, bK int32
	var dM, u, bL, dN, aP, dO, B, bM, bN, dP, dQ, dR, bO, l, aQ, d int32
	var dS, dT, dU, dV, dW, bP, bQ, bR, dX, aR, dY, C, bS, bT, dZ, d0 int32
	var d1, bU, o, X, bV, bW, c, bX, bY, d2, d3, d4, d5, bZ, b0, b1 int32
	var p, b2, b3, d6, aS, d7, D, b4, b5, d8, d9, ea, b6, n, b7, b8 int32
	var e, eb, ec, ed, ee, ef, b9, ca, cb, eg, aT, eh, E, cc, cd, ei int32
	var ej, ek, ce, q, Y, cf, cg, g, ch, ci, F, aU, h, el, cj, em int32
	var en, i, ck, cl, cm, cn, co, cp, cq, eo, ep, cr, cs, ct, eq, cu int32
	var er, cv, cw, cx, cy, aV, aW, aX, cz, aY, aZ, G, a0, a1, cA, cB int32
	var a2, a3, a4, a5, H, I, J, K, cC, cD, Z, r, L, cE, cF, cG int32
	var a6, aa, ab, cH, cI, ac, cJ, a7, a8, a9, cK, ad, N, ae, cL, cM int32
	var cN, cO, af, cP, cQ, ag, cR, cS, ah, cT, cU, ai, cV, cW, aj, cX int32
	var cY, ak, cZ, c0, al, am, es, et, eu, an, c1, c2, ao, c3, c4, ap int32
	var c5, c6, aq, c7, c8, ar, c9, da, as, db, dc, dd, O int32
	var ba, ev, ew, ex int64
	_, _, _ = dm, dp, eu
	de = m.G0
	b = de - 128
	m.G0 = b
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	P = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = df
	ev = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[422])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ex
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto y
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at < 0 {
		goto i
	}
	if at == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 6:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 68530
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24961
	dm = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto am
	}
	bu = v + 7248
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	if l2 < 4 {
		goto ao
	}
	bv = 6
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv
	dn = m.G10
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, v+94797, b)
	a = m.M
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao == 0 {
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c3 {
		goto j
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c4
	if c4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto k
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c5 {
		goto k
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c6
	if c6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c7 {
		goto l
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c8
	if c8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar == 0 {
		goto m
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c9 {
		goto m
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = da
	if da != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if as == 0 {
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < db {
		goto n
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dc
	if dc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
n:
	dd = m.G1
	Fn11033(m, dd+68302, 453, dd+2830)
	a = m.M
	O = 0
d:
	m.G0 = b + 128
	return O
i:
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if an == 0 {
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c1 {
		goto c
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c2
	if c2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 68530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 24961
	es = m.G10
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, am+94797, b+32)
	a = m.M
	goto i
a:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bw + 1
aq:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bx + 1
ar:
	dr = m.G5
	if j != dr {
		k = j
		goto o
	}
	by = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[425])))
	aM = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[429])))
	dt = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aM, dt)
	a = m.M
	if y == 0 {
		goto as
	}
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bz {
		z = y
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bz + 1
	z = y
F:
	dz = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < bD {
		k = z
		goto o
	}
	dA = m.G5
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = bE
	if bE != 0 {
		k = z
		goto o
	}
	dB = m.G5
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	k = z
o:
	dC = m.G5
	if f != dC {
		u = f
		goto at
	}
	bF = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[425])))
	aN = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[430])))
	dE = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, dD, aN, dE)
	a = m.M
	if A == 0 {
		goto au
	}
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bG {
		aO = A
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bG + 1
	aO = A
G:
	dK = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bJ {
		goto H
	}
	dL = m.G5
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = bK
	if bK != 0 {
		goto H
	}
	dM = m.G5
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
H:
	u = aO
at:
	bL = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[425])))
	aP = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[426])))
	dO = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, dN, aP, dO)
	a = m.M
	if B == 0 {
		goto av
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		l = B
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bM + 1
	l = B
I:
	aQ = 467
	d = Fn11173(m, l, x)
	a = m.M
	if d != 0 {
		goto aw
	}
	aV = 0
	aW = l
	aX = aQ
J:
	cz = 0
	aY = aV
	aZ = cz
	G = aW
	a0 = aX
	a1 = cz
K:
	cA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cA {
		goto L
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cB
	if cB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	a2 = aY
	a3 = a0
	a4 = a1
	a5 = aZ
ax:
	if a2 == 0 {
		Z = a3
		r = a4
		L = a5
		goto p
	}
	H = a2
	I = a3
	J = a4
	K = a5
M:
	cC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cC {
		Z = I
		r = J
		L = K
		goto p
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cD
	if cD != 0 {
		Z = I
		r = J
		L = K
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	Z = I
	r = J
	L = K
p:
	if r == 0 {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cE {
		goto q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	cG = m.G1
	Fn11033(m, cG+68302, Z, cG+2830)
	a = m.M
	a6 = 0
	if L == a6 {
		ac = a6
		goto r
	}
	aa = a6
	ab = L
ay:
	cH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cH {
		ac = aa
		goto r
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cI
	if cI != 0 {
		ac = aa
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	ac = aa
r:
	ad = k
	N = ac
	ae = u
az:
	cL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cL {
		goto N
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cM
	if cM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
N:
	cN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cN {
		goto O
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cO
	if cO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
O:
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if af == 0 {
		goto s
	}
	cP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cP {
		goto s
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cQ
	if cQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
s:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ag == 0 {
		goto t
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cR {
		goto t
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cS
	if cS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ah == 0 {
		goto u
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto u
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
u:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai == 0 {
		goto v
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cV {
		goto v
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cW
	if cW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aj == 0 {
		goto w
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cX {
		goto w
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cY
	if cY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
w:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ak == 0 {
		O = N
		goto d
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cZ {
		O = N
		goto d
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c0
	if c0 != 0 {
		O = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	O = N
	goto d
y:
	aD = 0
	switch l2 + -4 {
	case 0:
		aE = aD
		aF = aD
		goto P
	case 1:
		bm = aD
		goto Q
	case 2:
		goto aA
	default:
		goto al
	}
z:
	dg = m.G1
	dh = Fn11118(m, l3, l1+l2<<2, b+64, b+96, l2, at, dg+68530)
	a = m.M
	if dh < 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bh != 0 {
		s = bh
		goto aB
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bi + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	s = R
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bj != 0 {
		t = bj
		goto aD
	}
	S = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bk {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bk + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	t = S
aD:
	if 3 < uint32(l2) {
		f = t
		j = s
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if di != 0 {
		goto aF
	}
	al = l2
	goto e
A:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bg {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bg + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	goto z
B:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bf {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bf + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	goto A
C:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < be {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = be + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	goto B
D:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bd {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bd + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	goto C
E:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bc {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bc + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	goto D
ak:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bb {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bb + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	goto E
aF:
	aA = l2 + 1
	if aA == 4 {
		f = t
		j = s
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b+96+aA<<2)))
	if dj == 0 {
		al = aA
		goto e
	}
	aB = l2 + 2
	if aB == 4 {
		f = t
		j = s
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b+96+aB<<2)))
	if dk == 0 {
		al = aB
		goto e
	}
	aC = l2 + 3
	if aC == 4 {
		f = t
		j = s
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b+96+aC<<2)))
	if dl == 0 {
		al = aC
		goto e
	}
	f = t
	j = s
	goto a
P:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bo {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bo + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bp {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bp + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bq {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bq + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < br {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = br + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	if aF != 0 {
		aK = aF
		goto aQ
	}
	V = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bs {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bs + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	aK = V
aQ:
	if aE != 0 {
		f = aE
		j = aK
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bt {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bt + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	f = W
	j = aK
	goto a
Q:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bn {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bn + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	aE = bm
	aF = U
	goto P
aA:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bl {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bl + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	bm = T
	goto Q
am:
	bu = v + 7675
	goto an
ao:
	bv = 4
	goto ap
x:
	cK = m.G1
	Fn11033(m, cK+68302, a8, cK+2830)
	a = m.M
	ad = a7
	N = 0
	ae = a9
	goto az
as:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aV
	}
	du = m.G15
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.G5
	dx = m.Env.PyErr_GivenExceptionMatches(m, bA, dv)
	a = m.M
	if dx == 0 {
		bC = dw
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	dy = m.G5
	bB = Fn11036(m, aM)
	a = m.M
	if bB != 0 {
		z = bB
		goto F
	}
	bC = dy
aW:
	a7 = bC
	a8 = 462
	a9 = f
	goto x
R:
	a7 = k
	a8 = 464
	a9 = cJ
	goto x
au:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aX
	}
	dF = m.G15
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.G5
	dI = m.Env.PyErr_GivenExceptionMatches(m, bH, dG)
	a = m.M
	if dI == 0 {
		cJ = dH
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	dJ = m.G5
	bI = Fn11036(m, aN)
	a = m.M
	if bI == 0 {
		cJ = dJ
		goto R
	}
	aO = bI
	goto G
f:
	a7 = k
	a8 = 467
	a9 = u
	goto x
av:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aY
	}
	dP = m.G15
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bN, dQ)
	a = m.M
	if dR == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bO = Fn11036(m, aP)
	a = m.M
	if bO == 0 {
		goto f
	}
	l = bO
	goto I
aw:
	dS = m.G12
	if d == dS {
		goto S
	}
	dT = m.G11
	if d == dT {
		goto S
	}
	dU = m.G5
	if d != dU {
		goto aZ
	}
S:
	dV = m.G12
	if d == dV {
		goto T
	}
	c = d
g:
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bX {
		goto U
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bY
	if bY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	d2 = m.G12
	if c == d2 {
		goto V
	}
	d3 = m.G11
	if c == d3 {
		goto V
	}
	d4 = m.G5
	if c != d4 {
		goto a0
	}
V:
	d5 = m.G12
	b1 = base.B2i32(c == d5)
a1:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if b1 == 0 {
		goto a2
	}
	if 1073741823 < p {
		goto W
	}
	b2 = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	b3 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[425])))
	aS = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[431])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aS, d7)
	a = m.M
	if D == 0 {
		goto a3
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b4 {
		n = D
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = b4 + 1
	n = D
X:
	b7 = 467
	b8 = 0
	e = Fn11173(m, n, w)
	a = m.M
	if e != 0 {
		goto a4
	}
	H = n
	I = b7
	J = 0
	K = b8
	goto M
Y:
	aV = d
	aW = l
	aX = aQ
	goto J
T:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto Z
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	bR = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[425])))
	aR = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[427])))
	dY = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aR, dY)
	a = m.M
	if C == 0 {
		goto a5
	}
	bS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bS {
		o = C
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bS + 1
	o = C
aa:
	X = Fn11174(m, x, o)
	a = m.M
	if X != 0 {
		goto a6
	}
	aY = 0
	aZ = 0
	G = l
	a0 = aQ
	a1 = o
	goto K
aZ:
	dW = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dW == 0 {
		c = d
		goto g
	}
	goto T
a5:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto a7
	}
	dZ = m.G15
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, bT, d0)
	a = m.M
	if d1 == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	bU = Fn11036(m, aR)
	a = m.M
	if bU == 0 {
		goto Y
	}
	o = bU
	goto aa
a6:
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		c = X
		goto g
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		c = X
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = X
	goto g
a0:
	bZ = 0
	b0 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bZ <= b0 {
		b1 = b0
		goto a1
	}
	a2 = c
	a3 = 467
	a4 = 0
	a5 = bZ
	goto ax
ab:
	aV = n
	aW = e
	aX = 467
	goto J
b:
	el = m.G31
	cj = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < cj {
		goto a8
	}
	em = m.G31
	*(*int32)(unsafe.Add(a, uint32(em))) = cj + 1
a8:
	en = m.G31
	i = m.Env.PyTuple_New(m, int32(6))
	a = m.M
	if i != 0 {
		goto a9
	}
	ck = 0
	aY = ck
	aZ = h
	G = en
	a0 = 472
	a1 = ck
	goto K
ac:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	h = aU
	goto b
a2:
	if 1073741823 < p {
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	if p == 1073741823 {
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p == 0 {
		aU = c
		goto ac
	}
	h = c
	goto b
a3:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto ba
	}
	d8 = m.G15
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, b5, d9)
	a = m.M
	if ea == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	b6 = Fn11036(m, aS)
	a = m.M
	if b6 == 0 {
		goto f
	}
	n = b6
	goto X
a4:
	eb = m.G12
	if e == eb {
		goto ad
	}
	ec = m.G11
	if e == ec {
		goto ad
	}
	ed = m.G5
	if e != ed {
		goto bb
	}
ad:
	ee = m.G12
	if e == ee {
		goto ae
	}
	g = e
h:
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto af
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 1
	if F == 1073741823 {
		h = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		h = g
		goto b
	}
	aU = g
	goto ac
ae:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto ag
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	cb = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[425])))
	aT = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[432])))
	eh = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aT, eh)
	a = m.M
	if E == 0 {
		goto bc
	}
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cc {
		q = E
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cc + 1
	q = E
ah:
	Y = Fn11174(m, w, q)
	a = m.M
	if Y != 0 {
		goto bd
	}
	H = n
	I = b7
	J = q
	K = b8
	goto M
bb:
	ef = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ef != 0 {
		goto ae
	}
	g = e
	goto h
bc:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto be
	}
	ei = m.G15
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, cd, ej)
	a = m.M
	if ek == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	ce = Fn11036(m, aT)
	a = m.M
	if ce == 0 {
		goto ab
	}
	q = ce
	goto ah
bd:
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cf {
		g = Y
		goto h
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cg
	if cg != 0 {
		g = Y
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = Y
	goto h
a9:
	cl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cl {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cl + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	cm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cm {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cm + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	cn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cn {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cn + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aL
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = co + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = k
	cp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cp {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cp + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = u
	cq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cq {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cq + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dq
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[428])))
	cr = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
	cs = m.Env.PyObject_VectorcallMethod(m, ep, b+64, int32(-2147483645), int32(0))
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ct {
		goto ai
	}
	eq = m.G31
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = cu
	if cu != 0 {
		goto ai
	}
	er = m.G31
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
ai:
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cv {
		goto aj
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	if cw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	if cs != 0 {
		cy = cs
		goto bl
	}
	cx = m.G1
	Fn11033(m, cx+68302, 470, cx+2830)
	a = m.M
	cy = 0
bl:
	aa = cy
	ab = h
	goto ay
}
func Fn11561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c4, b, f, c5, c6, aP, c7, c8, c9, da, u, aQ, db, dc, dd int32
	var aR, aS, de, df, r, aT, aU, aV, E, dg, aW, aX, y, dh, aY, aZ int32
	var di, dj, a0, g, dk, a1, a2, z, a3, a4, a5, W, dl, a6, A, dm int32
	var X, ai, a7, a8, a9, ba, F, O, bb, bc, bd, P, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, dn, aj, B, do, bn, ak, bo, al, bp, dp, l int32
	var n, o, dq, dr, bq, ds, dt, du, Q, dv, p, br, dw, am, dx, bs int32
	var dy, dz, an, dA, dB, dC, dD, ao, c, bt, bu, dE, ap, dF, dG, dH int32
	var dI, dJ, dK, bv, bw, dL, bx, by, bz, bA, dM, dN, dO, dP, bB, dQ int32
	var dR, Y, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, aq int32
	var ar, as, at, bC, bD, bE, bF, bG, bH, d5, d6, bI, bJ, h, d7, au int32
	var d8, d9, ea, eb, ec, av, bK, bL, ed, ee, ef, eg, eh, ei, aw, bM int32
	var bN, d, ej, bO, ek, el, em, en, eo, ep, bP, bQ, eq, bR, bS, R int32
	var bT, bU, er, bV, es, bW, bX, et, eu, Z, bY, bZ, b0, G, e, ax int32
	var b1, b2, ev, ew, aa, b3, b4, ex, ay, H, az, s, I, b5, ab, b6 int32
	var b7, b8, b9, ca, cb, cc, ey, cd, ez, ce, eA, cf, eB, eC, eD, cg int32
	var eE, eF, eG, eH, J, ch, ci, cj, ck, v, C, w, q, x, D, cl int32
	var cm, eI, eJ, eK, S, t, cn, co, cp, cq, eL, eM, eN, eO, eP, aA int32
	var cr, cs, eQ, eR, eS, eT, aB, eU, aC, eV, eW, ct, cu, eX, k, ac int32
	var cv, cw, ad, cx, cy, ae, cz, cA, eY, cB, cC, eZ, i, e0, j, e1 int32
	var e2, e3, e4, cD, e5, cE, aD, cF, aE, aF, cG, cH, aG, cI, e6, T int32
	var cJ, aH, aI, cK, e7, cL, aJ, K, e8, e9, fa, af, aK, cM, aL, cN int32
	var fb, cO, aM, cP, fc, cQ, U, aN, fd, aO, ag, cR, cS, ah, cT, cU int32
	var cV, fe, ff, L, V, cW, cX, fg, fh, cY, cZ, c0, c1, fi, c2 int32
	var c3 int64
	_, _, _, _ = dd, du, d4, ec
	N = 0
	c4 = m.G0
	b = c4 - 112
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c5 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
		c2 = N
	}
ac:
	m.G0 = b + 112
	return c2
A:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c2 = fi
	goto ac
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11454(m, l0)
	a = m.M
	goto A
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ac == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		goto m
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cx {
		goto m
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cy
	if cy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		goto n
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eY == 0 {
		goto f
	}
	cB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+88))
	if cC != 0 {
		goto ad
	}
	i = 0
ae:
	e0 = m.G25
	j = *(*int32)(unsafe.Add(a, uint32(e0)))
	if i == j {
		goto af
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+84))
	if -1 < e2 {
		goto o
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if e3&64 == 0 {
		goto o
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(e4)+84))
	if -1 < cD {
		goto B
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if e5&64 == 0 {
		goto B
	}
	cE = 1
	if i == j {
		T = cE
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if aD == 0 {
		goto ag
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if 1 <= cF {
		goto ah
	}
	cJ = 0
ai:
	aO = cJ
C:
	if aO == 0 {
		goto d
	}
af:
	Fn11553(m, cB, b+76, b+108, b+104)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cR {
		goto p
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cS
	if cS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ah == 0 {
		goto q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
q:
	cV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cV + 42710
	fe = m.G6
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	L = m.Env.PyObject_CallFunction(m, ff, cV+24961, b)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if L != 0 {
		goto aj
	}
	if V == 0 {
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cW {
		goto d
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cX
	if cX == 0 {
		c0 = V
		goto D
	}
d:
	c1 = m.G1
	Fn11441(m, c1+36108, k, c1+2497)
	a = m.M
	goto f
c:
	Fn11421(m, C)
	a = m.M
	cl = 0
	Fn11421(m, cl)
	a = m.M
	Fn11421(m, D)
	a = m.M
	cm = m.G1
	Fn11441(m, cm+36045, 54, cm+2497)
	a = m.M
	Fn11553(m, l1, b+92, b+96, b+88)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eK
	S = m.Env.PyTuple_FromArray(m, b+76, int32(3))
	a = m.M
	if S == cl {
		goto r
	}
	t = Fn11477(m, q, S, 0)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cn {
		goto E
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = co
	if co != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	cp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cp {
		goto F
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cq
	if cq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	if t == 0 {
		goto r
	}
	eL = m.G12
	if t == eL {
		goto G
	}
	eM = m.G11
	if t == eM {
		goto G
	}
	eN = m.G5
	if t != eN {
		goto ak
	}
G:
	eO = m.G12
	aA = base.B2i32(t == eO)
al:
	cr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cr {
		goto H
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cs
	if cs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	if aA < 0 {
		goto r
	}
	if aA != 0 {
		goto am
	}
	eQ = m.Env.PyThreadState_Get(m)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11470(m, eQ, eR, eS, eT)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
r:
	Fn11552(m, l1, v, w, x)
	a = m.M
	k = 53
	goto b
s:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = az
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	if ab == b6 {
		goto t
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b7 {
		goto t
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b8
	if b8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
t:
	if H == 0 {
		goto u
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b9 {
		goto u
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ca
	if ca != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	if I == 0 {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cb {
		goto v
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cc
	if cc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cd
	if s == cd {
		goto j
	}
	ez = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[433])))
	eA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eA)+64))
	if cf != 0 {
		goto an
	}
	eB = m.Env.PyObject_Call(m, s, ce, int32(0))
	a = m.M
	J = eB
I:
	ch = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ch {
		goto J
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ci
	if ci != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	if J != 0 {
		goto ao
	}
	k = 53
	goto b
a:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b1 {
		goto K
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b2
	if b2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
K:
	if e == 1 {
		goto ap
	}
	if e == 0 {
		goto aq
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+96))
	v = l
	C = ew
	w = n
	q = g
	x = o
	D = ev
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G
	e = 1
	goto a
w:
	ej = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[434])))
	if bO != ek {
		goto ar
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if el == 0 {
		goto as
	}
	em = m.G1
	en = m.G6
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	m.Env.PyErr_SetString(m, eo, em+5149)
	a = m.M
	R = -1
L:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		e = R
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU == 0 {
		b0 = R
		goto M
	}
	e = R
	goto a
k:
	if h != 0 {
		goto at
	}
	Fn11562(m, c)
	a = m.M
	e = -1
	goto a
x:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		k = E
		goto b
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		k = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = E
	goto b
au:
	d5 = m.G4
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	m.Env.PyErr_SetObject(m, d6, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto x
av:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bH {
		ay = l2
		H = aq
		az = at
		s = ar
		I = as
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bH + 1
	ay = l2
	H = aq
	az = at
	s = ar
	I = as
	goto s
N:
	bG = 0
	v = bC
	C = bG
	w = bD
	q = bE
	x = bF
	D = bG
	goto c
ab:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = c3
	as = *(*int32)(unsafe.Add(a, uint32(f)+32))
	at = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = c3
	if l2 != 0 {
		goto av
	}
	bC = aq
	bD = at
	bE = ar
	bF = as
	goto N
aa:
	c6 = m.G5
	if l2 == c6 {
		goto aw
	}
	aP = 51
	if l2 == 0 {
		k = aP
		goto b
	}
	c7 = m.G1
	c8 = m.G10
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	m.Env.PyErr_SetString(m, c9, c7+56311)
	a = m.M
	k = aP
	goto b
aw:
	da = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = *(*int32)(unsafe.Add(a, uint32(da)+12))
	if u == 0 {
		aQ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ + 51033
		db = m.G16
		dc = *(*int32)(unsafe.Add(a, uint32(db)))
		dd = m.Env.PyErr_Format(m, dc, aQ+55760, b+16)
		a = m.M
		k = 53
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aR + 1
ax:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	r = m.Env.PyObject_VectorcallMethod(m, df, b+76, int32(-2147483647), aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		goto O
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	E = 53
	if r == aV {
		k = E
		goto b
	}
	dg = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[436])))
	y = m.Env.X_PyType_Lookup(m, aW, aX)
	a = m.M
	if y == 0 {
		goto ay
	}
	dh = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dh)+136))
	if aY != 0 {
		goto az
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		g = y
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ + 1
	g = y
P:
	dk = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[437])))
	z = m.Env.X_PyType_Lookup(m, a1, a2)
	a = m.M
	if z == 0 {
		goto au
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+136))
	if a4 != 0 {
		goto aA
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a5 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	a6 = a3
	A = z
aC:
	dm = m.G21
	if a6 == dm {
		goto aD
	}
	F = 0
	O = A
	bb = b + 80
	bc = -2147483648
aE:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	P = Fn11433(m, O, bb, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	if F == bd {
		goto y
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto y
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bg {
		goto Q
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bh
	if bh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	if P == bi {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bj {
		goto R
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bk
	if bk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bl {
		goto S
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bm
	if bm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aj = dn
aF:
	B = *(*int32)(unsafe.Add(a, uint32(aj)))
	if B == 0 {
		goto aG
	}
	do = m.G5
	if B != do {
		goto aH
	}
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if bn != 0 {
		aj = bn
		goto aF
	}
	ak = 0
	l = ak
	n = ak
	o = ak
aI:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	if dr != 0 {
		goto aJ
	}
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq + 66733
	ds = m.G16
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, bq+55760, b+32)
	a = m.M
	bC = l
	bD = n
	bE = g
	bF = o
	goto N
az:
	a0 = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, y, r, aW)
	a = m.M
	if a0 == 0 {
		k = E
		goto b
	}
	g = a0
	goto P
ay:
	di = m.G4
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	m.Env.PyErr_SetObject(m, dj, aX)
	a = m.M
	k = E
	goto b
aA:
	W = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, z, r, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	if W == 0 {
		goto x
	}
	dl = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a6 = dl
	A = W
	goto aC
aD:
	X = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a7 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a7 + 1
aK:
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a8 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a8 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto T
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	F = ai
	O = X
	bb = b + 76
	bc = 1
	goto aE
aH:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bo + 1
aM:
	al = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bp {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bp + 1
aN:
	dp = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	l = al
	n = B
	o = dp
	goto aI
aJ:
	Q = 0
	dv = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = m.Env.PyDict_Copy(m, dv)
	a = m.M
	if p == 0 {
		v = l
		C = 0
		w = n
		q = g
		x = o
		D = Q
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dx)+64))
	if bs == 0 {
		goto aO
	}
	dy = m.G1
	dz = m.Env.Py_EnterRecursiveCall(m, dy+12646)
	a = m.M
	if dz != 0 {
		v = l
		C = p
		w = n
		q = g
		x = o
		D = Q
		goto c
	}
	an = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, am, br, p)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if an == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	c = an
aQ:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto U
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	dE = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[434])))
	if ap != dF {
		goto aR
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dG == 0 {
		goto aS
	}
	dH = m.G1
	dI = m.G6
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	m.Env.PyErr_SetString(m, dJ, dH+5149)
	a = m.M
	e = -1
	goto a
aO:
	ao = m.Env.PyObject_Call(m, am, br, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	if ao == 0 {
		v = l
		C = p
		w = n
		q = g
		x = o
		D = Q
		goto c
	}
	c = ao
	goto aQ
aP:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA != 0 {
		v = l
		C = p
		w = n
		q = g
		x = o
		D = Q
		goto c
	}
	dB = m.G1
	dC = m.G14
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+45831)
	a = m.M
	v = l
	C = p
	w = n
	q = g
	x = o
	D = Q
	goto c
aR:
	bz = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	if bz == 0 {
		goto V
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if bA == 0 {
		goto V
	}
	dM = m.T0[bA].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	h = dM
	goto k
aS:
	dK = m.G5
	bv = Fn11459(m, c, dK, b+100)
	a = m.M
	if bv != 1 {
		e = bv
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
aT:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dL)+40))
	if bx == 0 {
		G = c
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if by == 0 {
		G = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = by
	G = c
	goto e
V:
	dN = m.G44
	if ap != dN {
		goto W
	}
	dO = m.Env.PyGen_GetCode(m, c)
	a = m.M
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+25)))
	if dP&1 == 0 {
		goto W
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bB {
		d = c
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
	d = c
	goto w
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[438])))
	Y = m.Env.PyObject_VectorcallMethod(m, dR, b+76, int32(-2147483647), int32(0))
	a = m.M
	if Y != 0 {
		h = Y
		goto k
	}
	dS = m.G4
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_ExceptionMatches(m, dT)
	a = m.M
	if dU == 0 {
		h = Y
		goto k
	}
	dV = m.G1
	dW = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[438])))
	dY = m.Env.PyObject_HasAttr(m, c, dX)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, dW)
	a = m.M
	if dY != 0 {
		h = Y
		goto k
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d0
	d1 = m.G1
	d2 = m.G10
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, d1+43064, b+64)
	a = m.M
	e = -1
	goto a
at:
	d7 = m.Env.PyIter_Check(m, h)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if d7 != 0 {
		goto aU
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d8
	d9 = m.G1
	ea = m.G10
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, d9+95107, b+48)
	a = m.M
	av = -1
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		e = av
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		e = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = av
	goto a
aU:
	ed = m.G45
	ee = m.G1
	if au == ed {
		goto aV
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[434])))
	if au != ef {
		d = h
		goto w
	}
aV:
	eg = m.G1
	eh = m.G10
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	m.Env.PyErr_SetString(m, ei, eg+56438)
	a = m.M
	aw = -1
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		e = aw
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		e = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = aw
	goto a
M:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = b0
	goto a
ar:
	er = *(*int32)(unsafe.Add(a, uint32(bO)+112))
	bV = m.T0[er].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bV
	if bV == 0 {
		goto aW
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(es)+40))
	if bW == 0 {
		G = d
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	if bX == 0 {
		G = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bX
	G = d
	goto e
as:
	ep = m.G5
	bP = Fn11459(m, d, ep, b+100)
	a = m.M
	if bP != 1 {
		R = bP
		goto L
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ + 1
aX:
	eq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eq)+40))
	if bR == 0 {
		goto X
	}
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if bS == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bS
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	R = 1
	goto L
aW:
	et = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eu = Fn11474(m, et, b+100)
	a = m.M
	if eu != 0 {
		goto aY
	}
	Z = 0
aZ:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		e = Z
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		e = Z
		goto a
	}
	b0 = Z
	goto M
aY:
	Z = -1
	goto aZ
aq:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ay = ex
	H = l
	az = n
	s = g
	I = o
	goto s
ap:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b3 {
		goto z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4
	if b4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto A
j:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ey
	goto f
an:
	eC = m.G1
	eD = m.Env.Py_EnterRecursiveCall(m, eC+12646)
	a = m.M
	if eD != 0 {
		goto Y
	}
	cg = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, s, ce, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cg != 0 {
		J = cg
		goto I
	}
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE != 0 {
		goto Y
	}
	eF = m.G1
	eG = m.G14
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	m.Env.PyErr_SetString(m, eH, eF+45831)
	a = m.M
Y:
	J = 0
	goto I
ao:
	cj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cj {
		goto j
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ck
	if ck != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto j
am:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn11421(m, eU)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	eV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn11421(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	eW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11421(m, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	Fn11552(m, l1, v, w, x)
	a = m.M
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < cu {
		goto f
	}
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = cu + 1
	goto f
ak:
	eP = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	aA = eP
	goto al
ad:
	eZ = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	i = eZ
	goto ae
o:
	fd = m.Env.PyErr_GivenExceptionMatches(m, i, j)
	a = m.M
	aO = fd
	goto C
B:
	if cD&67108864 == 0 {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= aH {
		goto a0
	}
	aN = 0
Z:
	aO = aN
	goto C
g:
	cJ = T
	goto ai
ag:
	aG = i
a1:
	if aG == 0 {
		goto a2
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if cI != j {
		aG = cI
		goto a1
	}
	T = cE
	goto g
ah:
	aE = aD + 16
	aF = cF + -1
a3:
	cG = *(*int32)(unsafe.Add(a, uint32(aE)))
	cH = base.B2i32(cG == j)
	if cG == j {
		T = cH
		goto g
	}
	if aF != 0 {
		aE = aE + 4
		aF = aF + -1
		goto a3
	}
	T = cH
	goto g
a2:
	e6 = m.G18
	T = base.B2i32(j == e6)
	goto g
a0:
	aI = j + 16
	cK = aH
a4:
	e7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if i == e7 {
		goto a5
	}
	cL = cK + -1
	if cL != 0 {
		aI = aI + 4
		cK = cL
		goto a4
	}
	aJ = 0
a6:
	K = *(*int32)(unsafe.Add(a, uint32(j+16+aJ<<2)))
	e8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+84))
	if -1 < e9 {
		goto h
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if fa&64 == 0 {
		goto h
	}
	af = 1
	if i == K {
		U = af
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if aK == 0 {
		goto a7
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if cM < 1 {
		goto h
	}
	aL = aK + 16
	cN = cM
a8:
	fb = *(*int32)(unsafe.Add(a, uint32(aL)))
	if fb == K {
		U = af
		goto i
	}
	cO = cN + -1
	if cO == 0 {
		goto h
	}
	aL = aL + 4
	cN = cO
	goto a8
a5:
	aN = 1
	goto Z
i:
	aN = U
	goto Z
a9:
	U = 0
	goto i
h:
	cQ = aJ + 1
	if cQ != aH {
		aJ = cQ
		goto a6
	}
	goto a9
a7:
	aM = i
ba:
	if aM == 0 {
		goto bb
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if cP != K {
		aM = cP
		goto ba
	}
	U = af
	goto i
bb:
	fc = m.G18
	if K == fc {
		U = af
		goto i
	}
	goto h
D:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	goto d
aj:
	m.Env.PyException_SetCause(m, L, V)
	a = m.M
	fg = m.G6
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	m.Env.PyErr_SetObject(m, fh, L)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cY {
		goto d
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cZ
	if cZ != 0 {
		goto d
	}
	c0 = L
	goto D
}
