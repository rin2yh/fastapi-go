//go:build !arm64 && !amd64

package p80

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p79"
	"unsafe"
)

func Fn1618(m *base.Module) int32 {
	a := m.M
	var aC, b, L, c, F, aD, aE, aF, aG, N, d, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, O, aT, aU, aV, P, k, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, Q, B, a5, a6, a7, a8, a9, R, r, ba int32
	var bb, bc, bd, be, bf, bg, S, x, bh, bi, bj, bk, bl, bm, T, s int32
	var bn, bo, bp, bq, br, bs, bt, U, o, bu, bv, bw, bx, by, bz, bA int32
	var bB, V, p, bC, bD, bE, bF, bG, bH, bI, bJ, W, g, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, X, G, bX, bY, bZ, b0 int32
	var Y, l, b1, b2, b3, b4, b5, b6, b7, b8, b9, Z, h, ca, cb, cc int32
	var cd, ce, cf, cg, ch, aa, ci, cj, ck, ab, t, cl, cm, cn, co, cp int32
	var cq, cr, ac, C, cs, ad, ct, cu, cv, ae, u, cw, cx, cy, cz, cA int32
	var cB, cC, af, v, cD, cE, cF, cG, cH, cI, cJ, ag, n, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, ah, y, cT, cU, cV, cW, cX, cY, ai, f int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, aj, i int32
	var dd, de, df, dg, ak, al, am, dh, di, dj, an, w, dk, dl, dm, dn int32
	var do, dp, dq, ao, q, dr, ds, dt, du, dv, dw, dx, dy, ap, j, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, aq, z, dJ, dK, dL, dM, dN int32
	var dO, ar, A, dP, dQ, dR, dS, dT, dU, as, H, dV, dW, dX, dY, at int32
	var D, dZ, d0, d1, d2, d3, au, E, d4, d5, d6, d7, d8, av, e, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, aw, ax int32
	var ay, J, az, K, aA, aB, I int32
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD int64
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int64
	aC = m.G0
	b = aC - 304
	m.G0 = b
	L = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		I = L
		goto b
	}
	F = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aD
	eo = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eo
	aE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2])))
	aF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3])))
	aG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	N = Fn1640(m, b+232, b+240, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[5]))) = N
	if N == 0 {
		goto a
	}
	d = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aL
	ep = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = ep
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aS
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = O
	eq = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eq
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	P = Fn1640(m, b+224, b+240, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22]))) = P
	if P == 0 {
		goto a
	}
	k = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = a1
	er = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = er
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	Q = Fn1640(m, b+216, b+240, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31]))) = Q
	if Q == 0 {
		goto a
	}
	B = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a6
	es = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = es
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[34])))
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[35])))
	R = Fn1640(m, b+208, b+240, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[36]))) = R
	if R == 0 {
		goto a
	}
	r = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bd
	et = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = et
	be = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[39])))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	S = Fn1640(m, b+200, b+240, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[40]))) = S
	if S == 0 {
		goto a
	}
	x = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bj
	eu = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eu
	bk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	bl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[44])))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[35])))
	T = Fn1640(m, b+192, b+240, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[45]))) = T
	if T == 0 {
		goto a
	}
	s = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bq
	ev = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ev
	br = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	bs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[51])))
	bt = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
	U = Fn1640(m, b+184, b+240, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53]))) = U
	if U == 0 {
		goto a
	}
	o = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = by
	ew = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ew
	bz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	bA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58])))
	V = Fn1640(m, b+176, b+240, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[59]))) = V
	if V == 0 {
		goto a
	}
	p = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bG
	ex = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ex
	bH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64])))
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[65])))
	W = Fn1640(m, b+168, b+240, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[66]))) = W
	if W == 0 {
		goto a
	}
	g = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bT
	ey = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ey
	bU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	X = Fn1640(m, b+160, b+240, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80]))) = X
	if X == 0 {
		goto a
	}
	G = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bX
	ez = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ez
	bY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2])))
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[83])))
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[84])))
	Y = Fn1640(m, b+152, b+240, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[85]))) = Y
	if Y == 0 {
		goto a
	}
	l = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b6
	eA = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eA
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92])))
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[93])))
	Z = Fn1640(m, b+144, b+240, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[94]))) = Z
	if Z == 0 {
		goto a
	}
	h = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ch
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aa
	eB = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eB
	ci = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	cj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	ck = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	ab = Fn1640(m, b+136, b+240, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105]))) = ab
	if ab == 0 {
		goto a
	}
	t = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = co
	eC = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eC
	cp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[2])))
	cq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[109])))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[110])))
	ac = Fn1640(m, b+128, b+240, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[111]))) = ac
	if ac == 0 {
		goto a
	}
	C = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cs
	ad = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ad
	eD = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eD
	ct = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2])))
	cu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[113])))
	cv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[114])))
	ae = Fn1640(m, b+120, b+240, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[115]))) = ae
	if ae == 0 {
		goto a
	}
	u = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cz
	eE = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eE
	cA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	cB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[118])))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[119])))
	af = Fn1640(m, b+112, b+240, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[120]))) = af
	if af == 0 {
		goto a
	}
	v = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cG
	eF = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eF
	cH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	cI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[125])))
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[126])))
	ag = Fn1640(m, b+104, b+240, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[127]))) = ag
	if ag == 0 {
		goto a
	}
	n = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cP
	eG = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eG
	cQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	cR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	cS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[134])))
	ah = Fn1640(m, b+96, b+240, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[135]))) = ah
	if ah == 0 {
		goto a
	}
	y = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cV
	eH = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eH
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[139])))
	cY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[140])))
	ai = Fn1640(m, b+88, b+240, cW, cX, cY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[141]))) = ai
	if ai == 0 {
		goto a
	}
	f = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c9
	eI = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eI
	da = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	db = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	dc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	aj = Fn1640(m, b+80, b+240, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149]))) = aj
	if aj == 0 {
		goto a
	}
	i = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = de
	df = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dg
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = al
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = am
	dh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	eJ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eJ
	an = Fn1640(m, b+72, b+240, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155]))) = an
	if an == 0 {
		goto a
	}
	w = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dn
	eK = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eK
	do = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	dp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[160])))
	dq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[161])))
	ao = Fn1640(m, b+64, b+240, do, dp, dq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[162]))) = ao
	if ao == 0 {
		goto a
	}
	q = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dv
	eL = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eL
	dw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[2])))
	dx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[164])))
	dy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[165])))
	ap = Fn1640(m, b+56, b+240, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[166]))) = ap
	if ap == 0 {
		goto a
	}
	j = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	dH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[164])))
	dI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[169])))
	eM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eM
	aq = Fn1640(m, b+48, b+240, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[171]))) = aq
	if aq == 0 {
		goto a
	}
	z = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dL
	eN = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eN
	dM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2])))
	dN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[174])))
	dO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[175])))
	ar = Fn1640(m, b+40, b+240, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[176]))) = ar
	if ar == 0 {
		goto a
	}
	A = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dR
	eO = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eO
	dS = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2])))
	dT = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[174])))
	dU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[179])))
	as = Fn1640(m, b+32, b+240, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[180]))) = as
	if as == 0 {
		goto a
	}
	H = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dV
	eP = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eP
	dW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[2])))
	dX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[182])))
	dY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[183])))
	at = Fn1640(m, b+24, b+240, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[184]))) = at
	if at == 0 {
		goto a
	}
	D = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d0
	eQ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eQ
	d1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[2])))
	d2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[186])))
	d3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[187])))
	au = Fn1640(m, b+16, b+240, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[188]))) = au
	if au == 0 {
		goto a
	}
	E = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d5
	eR = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eR
	d6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[2])))
	d7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[192])))
	d8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[193])))
	av = Fn1640(m, b+8, b+240, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[194]))) = av
	if av == 0 {
		goto a
	}
	e = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ek
	eS = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b))) = eS
	el = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	em = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	en = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	aw = Fn1640(m, b, b+240, el, em, en, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204]))) = aw
	if aw == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		I = 0
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	J = 0
	if ay == J {
		aB = J
		goto c
	}
	I = J
b:
	m.G0 = b + 304
	return I
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = aB
	goto b
a:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		I = L
		goto b
	}
	K = -1
	aA = az + K
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		I = K
		goto b
	}
	aB = K
	goto c
}
func Fn2485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cW, b, aB, cX, R, aC, ag, aD, ah, aE, ai, cY, cZ, aj, aF, ak int32
	var aG, S, c0, c1, c2, al, c3, c4, aH, am, an, aI, c5, aJ, aK, ao int32
	var v, w, c6, c7, c8, c9, aL, da, i, db, dc, d, aM, dd, aN, aO int32
	var de, df, g, aP, dg, aQ, dh, aR, di, dj, h, aS, T, dk, dl, dm int32
	var dn, aT, aU, aV, aW, do, dp, j, aX, k, dq, dr, ds, dt, du, ap int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, dv, a8, a9, ba, dw, U int32
	var dx, l, bb, bc, dy, dz, dA, bd, be, bf, dB, dC, dD, bg, n, dE int32
	var bh, dF, bi, dG, dH, e, V, bj, dI, bk, dJ, bl, dK, dL, x, dM int32
	var dN, aq, ar, bm, bn, bo, bp, bq, H, y, br, bs, W, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, o, dO, bG, dP, bH, dQ int32
	var dR, p, bI, bJ, dS, dT, as, at, bK, bL, bM, bN, I, bO, z, bP int32
	var au, t, bQ, bR, bS, bT, dU, bU, dV, bV, dW, dX, bW, bX, bY, bZ int32
	var b0, dY, av, dZ, J, b1, b2, d0, d1, d2, b3, q, d3, b4, d4, b5 int32
	var d5, d6, f, b6, b7, b8, b9, ca, cb, cc, d7, aw, d8, K, cd, ce int32
	var d9, ea, eb, cf, r, ec, cg, ed, ch, ee, ef, A, ci, cj, eg, eh int32
	var ax, ay, ck, cl, cm, cn, co, L, B, cp, cq, X, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, ei, cA, ej, cB, ek, el, cC, cD, cE, cF, C int32
	var D, u, E, cG, cH, Y, Z, aa, cI, cJ, N, O, F, G, cK, cL int32
	var az, aA, c, cM, s, ab, cN, cO, ac, cP, cQ, P, ad, em, en, eo int32
	var ae, cR, cS, af, cT, cU, cV, Q int32
	var ep int64
	_, _ = c2, eo
	cW = m.G0
	b = cW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aB = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cX
	ep = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ep
	if l3 == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto d
	}
	if R == 0 {
		goto q
	}
	aC = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto r
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 53607
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 24710
	c0 = m.G10
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, S+98279, b)
	a = m.M
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cT {
		goto j
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cU
	if cU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
j:
	cV = m.G1
	Fn1958(m, cV+53573, 2076, cV+1003)
	a = m.M
	Q = 0
f:
	m.G0 = b + 80
	return Q
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == 0 {
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cR {
		goto e
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cS
	if cS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 53607
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 24710
	em = m.G10
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, ad+98279, b+32)
	a = m.M
	goto d
aa:
	P = v + 2
	goto b
ab:
	P = v + 3
	goto b
g:
	da = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	db = m.G30
	dc = m.G31
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aM = base.B2i32(i == dc) | (base.B2i32(i == db) | base.B2i32(i == da))
	if aM != 1 {
		goto ac
	}
	dd = m.G31
	aO = base.B2i32(i == dd)
ad:
	de = m.G30
	df = m.G31
	if aO != 0 {
		goto ae
	}
	g = de
af:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aP + 1
ag:
	dg = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[207])))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if aR == 0 {
		goto ah
	}
	di = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, d, aQ)
	a = m.M
	h = di
ai:
	aS = 0
	T = 2077
	if h != 0 {
		goto aj
	}
	C = 0
	D = aS
	u = g
	E = T
h:
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cG {
		goto s
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cH
	if cH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if C == 0 {
		N = D
		O = E
		goto k
	}
	Y = C
	Z = D
	aa = E
ak:
	cI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cI {
		N = Z
		O = aa
		goto k
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cJ
	if cJ != 0 {
		N = Z
		O = aa
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	N = Z
	O = aa
k:
	if N == 0 {
		c = O
		goto a
	}
	F = N
	G = O
l:
	cK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cK {
		c = G
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cL
	if cL != 0 {
		c = G
		goto a
	}
	az = F
	aA = G
t:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	c = aA
a:
	cM = m.G1
	Fn1958(m, cM+53573, c, cM+1003)
	a = m.M
	s = 0
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto m
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cN {
		goto m
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cO
	if cO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		Q = s
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cP {
		Q = s
		goto f
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cQ
	if cQ != 0 {
		Q = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	Q = s
	goto f
u:
	aH = (2 - l2) & 3
	if aH == 0 {
		ao = l2
		goto al
	}
	am = l2
	an = b + 72 + l2<<2
	aI = aH
am:
	c5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if c5 == 0 {
		P = am
		goto b
	}
	aJ = am + 1
	aK = aI + -1
	if aK != 0 {
		am = aJ
		an = an + 4
		aI = aK
		goto am
	}
	ao = aJ
al:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = ao
	w = b + 72 + ao<<2
an:
	c6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if c6 == 0 {
		P = v
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if c7 != 0 {
		goto ao
	}
	P = v + 1
	goto b
X:
	al = 0
	c3 = m.G1
	c4 = Fn2256(m, l3, aC, b+56, al, b+72, l2, R, c3+53607, al)
	a = m.M
	if c4 < al {
		goto d
	}
	goto u
q:
	if l2 != 2 {
		goto Z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aG {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aG + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	goto g
r:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aE {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aE + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = 0
	cY = m.G1
	cZ = Fn2256(m, l3, aC, b+56, ai, b+72, l2, R, cY+53607, ai)
	a = m.M
	if cZ < ai {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
Y:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	goto r
ao:
	c8 = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if c8 == 0 {
		goto aa
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if c9 == 0 {
		goto ab
	}
	aL = v + 4
	if aL != 2 {
		v = aL
		w = w + 16
		goto an
	}
	goto g
ac:
	aN = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aN {
		aO = aN
		goto ad
	}
	c = 2077
	goto a
ae:
	g = df
	goto af
ah:
	dj = m.Env.PyObject_GetAttr(m, d, aQ)
	a = m.M
	h = dj
	goto ai
aj:
	dk = m.G31
	if h == dk {
		goto v
	}
	dl = m.G30
	if h == dl {
		goto v
	}
	dm = m.G5
	if h != dm {
		goto at
	}
v:
	dn = m.G31
	aU = base.B2i32(h == dn)
au:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	do = m.G30
	dp = m.G31
	if aU != 0 {
		goto av
	}
	j = do
aw:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aX + 1
ax:
	k = m.Env.PyObject_RichCompare(m, g, j, int32(2))
	a = m.M
	if k == 0 {
		C = j
		D = aS
		u = g
		E = T
		goto h
	}
	dq = m.G31
	if k == dq {
		goto x
	}
	dr = m.G30
	if k == dr {
		goto x
	}
	ds = m.G5
	if k != ds {
		goto ay
	}
x:
	dt = m.G31
	ap = base.B2i32(k == dt)
az:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	a0 = 0
	if ap < a0 {
		C = j
		D = a0
		u = g
		E = T
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto z
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if ap == 0 {
		goto aA
	}
	a5 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
		s = a5
		goto i
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 + 1
	s = a7
	goto i
c:
	ei = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[207])))
	ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(ej)+76))
	if cB == 0 {
		goto aB
	}
	ek = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, d, cA, i)
	a = m.M
	cC = ek
aC:
	if 0 <= cC {
		goto aD
	}
	c = 2089
	goto a
B:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	goto c
aE:
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto C
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	cc = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[208])))
	aw = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[209])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d7, aw, d8)
	a = m.M
	if K == 0 {
		goto aF
	}
	cd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cd {
		r = K
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cd + 1
	r = K
D:
	ec = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[210])))
	ed = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if ch == 0 {
		goto aG
	}
	ee = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, r, cg)
	a = m.M
	A = ee
aH:
	if A != 0 {
		goto aI
	}
	C = b6
	D = f
	u = r
	E = 2084
	goto h
E:
	C = b7
	D = 0
	u = b8
	E = b9
	goto h
at:
	aT = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aT < 0 {
		b7 = h
		b8 = g
		b9 = T
		goto E
	}
	aU = aT
	goto au
av:
	j = dp
	goto aw
ay:
	du = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	ap = du
	goto az
aA:
	if aM == 0 {
		goto aJ
	}
	dv = m.G31
	a9 = base.B2i32(i == dv)
aK:
	ba = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[208])))
	U = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[211])))
	dx = *(*int32)(unsafe.Add(a, uint32(U)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, dw, U, dx)
	a = m.M
	if a9 == 0 {
		goto aL
	}
	if l == 0 {
		goto aM
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		o = l
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bb + 1
	o = l
F:
	dO = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[212])))
	dP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if bH == 0 {
		goto aN
	}
	dQ = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, o, bG)
	a = m.M
	p = dQ
aO:
	if p != 0 {
		goto aP
	}
	F = o
	G = 2082
	goto l
aJ:
	a8 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= a8 {
		a9 = a8
		goto aK
	}
	c = 2080
	goto a
aL:
	if l == 0 {
		goto aQ
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = be + 1
aR:
	n = l
aS:
	dE = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[213])))
	dF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bi == 0 {
		goto aT
	}
	dG = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, n, bh)
	a = m.M
	e = dG
aU:
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if e == 0 {
		goto aV
	}
	if 1073741823 < V {
		goto G
	}
	bj = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	dI = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[214])))
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bl == 0 {
		goto aW
	}
	dK = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, d, bk)
	a = m.M
	x = dK
aX:
	if x == 0 {
		goto aY
	}
	dM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dN = m.G43
	if dM == dN {
		goto aZ
	}
	bq = b + 60
	H = e
	y = 0
	br = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	bs = 0
	W = Fn1968(m, H, bq, br, bs)
	a = m.M
	if y == bs {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bv {
		goto H
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bw
	if bw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bx {
		goto I
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = by
	if by != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	if W != 0 {
		goto a1
	}
	c = 2086
	goto a
aM:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto J
	}
	dy = m.G11
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bc, dz)
	a = m.M
	if dA != 0 {
		goto a2
	}
	c = 2082
	goto a
J:
	bd = Fn1978(m, U)
	a = m.M
	if bd != 0 {
		o = bd
		goto F
	}
	c = 2082
	goto a
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aQ:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto K
	}
	dB = m.G11
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bf, dC)
	a = m.M
	if dD != 0 {
		goto a3
	}
	c = 2086
	goto a
K:
	bg = Fn1978(m, U)
	a = m.M
	if bg != 0 {
		n = bg
		goto aS
	}
	c = 2086
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aT:
	dH = m.Env.PyObject_GetAttr(m, n, bh)
	a = m.M
	e = dH
	goto aU
aV:
	if V <= 1073741823 {
		goto a4
	}
	c = 2086
	goto a
aW:
	dL = m.Env.PyObject_GetAttr(m, d, bk)
	a = m.M
	x = dL
	goto aX
aY:
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if bB <= 1073741823 {
		goto a5
	}
	c = 2087
	goto a
aZ:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bm {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bm + 1
a6:
	bn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bn {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bn + 1
a7:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto L
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	bq = b + 56
	H = aq
	y = ar
	br = 2
	goto a0
a1:
	bz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bz {
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bA
	if bA != 0 {
		goto c
	}
	cz = W
	goto B
a5:
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	bD = 2087
	if bC == 0 {
		az = e
		aA = bD
		goto t
	}
	c = bD
	goto a
a4:
	bE = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	bF = 2086
	if bE != 0 {
		c = bF
		goto a
	}
	az = n
	aA = bF
	goto t
aN:
	dR = m.Env.PyObject_GetAttr(m, o, bG)
	a = m.M
	p = dR
	goto aO
aP:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	dS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dT = m.G43
	if dS == dT {
		goto a8
	}
	I = p
	bO = b + 60
	z = 0
	bP = -2147483648
a9:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	t = Fn1968(m, I, bO, bP, au)
	a = m.M
	if z == au {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bQ {
		goto o
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bR
	if bR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	if t != 0 {
		goto ba
	}
	c = 2082
	goto a
a8:
	as = *(*int32)(unsafe.Add(a, uint32(p)+8))
	at = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bK {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bK + 1
bb:
	bL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bL {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bL + 1
bc:
	bM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	I = as
	bO = b + 56
	z = at
	bP = 1
	goto a9
ba:
	dU = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[214])))
	dV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dV)+76))
	if bV == 0 {
		goto bd
	}
	dW = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, d, bU, t)
	a = m.M
	bW = dW
be:
	bX = 0
	if bX <= bW {
		goto bf
	}
	Y = t
	Z = bX
	aa = 2081
	goto ak
bd:
	dX = m.Env.PyObject_SetAttr(m, d, bU, t)
	a = m.M
	bW = dX
	goto be
bf:
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bY {
		goto P
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bZ
	if bZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	b0 = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[208])))
	av = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[211])))
	dZ = *(*int32)(unsafe.Add(a, uint32(av)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dY, av, dZ)
	a = m.M
	if J == 0 {
		goto bg
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		q = J
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = b1 + 1
	q = J
Q:
	d3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[213])))
	d4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if b5 == 0 {
		goto bh
	}
	d5 = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, q, b4)
	a = m.M
	f = d5
bi:
	b6 = 0
	if f != 0 {
		goto aE
	}
	b7 = b6
	b8 = q
	b9 = 2083
	goto E
bg:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto R
	}
	d0 = m.G11
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, b2, d1)
	a = m.M
	if d2 != 0 {
		goto bj
	}
	c = 2083
	goto a
R:
	b3 = Fn1978(m, av)
	a = m.M
	if b3 != 0 {
		q = b3
		goto Q
	}
	c = 2083
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
bh:
	d6 = m.Env.PyObject_GetAttr(m, q, b4)
	a = m.M
	f = d6
	goto bi
aF:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto S
	}
	d9 = m.G11
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, ce, ea)
	a = m.M
	if eb != 0 {
		goto bk
	}
	F = f
	G = 2084
	goto l
S:
	cf = Fn1978(m, aw)
	a = m.M
	if cf != 0 {
		r = cf
		goto D
	}
	F = f
	G = 2084
	goto l
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aG:
	ef = m.Env.PyObject_GetAttr(m, r, cg)
	a = m.M
	A = ef
	goto aH
aI:
	ci = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ci {
		goto T
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cj
	if cj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	eg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eh = m.G43
	if eg == eh {
		goto bl
	}
	co = b + 60
	L = f
	B = 0
	cp = -2147483647
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	cq = 0
	X = Fn1968(m, L, co, cp, cq)
	a = m.M
	if B == cq {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cr {
		goto p
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cs
	if cs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	ct = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ct {
		goto U
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cu
	if cu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
U:
	cv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cv {
		goto V
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cw
	if cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	if X != 0 {
		goto bn
	}
	c = 2083
	goto a
bl:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ck {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ck + 1
bo:
	cl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cl {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cl + 1
bp:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto W
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	co = b + 56
	L = ax
	B = ay
	cp = 2
	goto bm
bn:
	cx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cx {
		goto c
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cy
	if cy != 0 {
		goto c
	}
	cz = X
	goto B
aB:
	el = m.Env.PyObject_SetAttr(m, d, cA, i)
	a = m.M
	cC = el
	goto aC
aD:
	cD = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < cE {
		s = cD
		goto i
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = cE + 1
	s = cF
	goto i
}
func Fn2775(m *base.Module, l0 int32) int32 {
	a := m.M
	var cy, d, cz, aC, cA, cB, cC, aD, aE, P, ab, aF, aG, aH, aI, aJ int32
	var aK, ac, cD, cE, cF, cG, ad, aL, ae, aM, cH, aN, af, cI, aO, cJ int32
	var aP, aQ, aR, aS, aT, aU, aV, ag, f, F, aW, aX, ah, cK, cL, t int32
	var Q, n, cM, cN, aY, aZ, cO, a0, a1, ai, G, cP, cQ, aj, R, ak int32
	var al, S, T, am, U, an, ao, cR, cS, a2, a3, V, cT, W, a4, a5 int32
	var cU, a6, a7, cV, X, a8, cW, a9, cX, ba, cY, bb, bc, bd, ap, be int32
	var cZ, c0, c1, bf, H, c2, bg, aq, c3, bh, c4, bi, c5, bj, I, bk int32
	var bl, bm, bn, c6, c7, bo, c8, c9, da, db, ar, dc, dd, de, df, as int32
	var dg, dh, bp, di, dj, dk, dl, dm, dn, u, do, dp, v, bq, dq, dr int32
	var ds, br, bs, bt, J, dt, du, w, bu, dv, dw, dx, bv, bw, x, dy int32
	var dz, y, bx, dA, dB, dC, by, bz, at, dD, au, dE, dF, o, bA, dG int32
	var bB, z, dH, dI, dJ, bC, bD, bE, bF, av, dK, e, dL, dM, p, bG int32
	var dN, bH, A, dO, dP, dQ, bI, bJ, bK, bL, K, dR, dS, dT, dU, q int32
	var dV, bM, bN, dW, dX, dY, bO, bP, j, dZ, d0, k, d1, bQ, d2, bR int32
	var d3, d4, B, Y, bS, l, bT, bU, L, d5, d6, d7, d8, C, d9, D int32
	var bV, bW, bX, bY, bZ, b0, ea, eb, ec, b1, b2, N, ed, ee, ef, eg int32
	var r, eh, b3, b4, ei, ej, ek, b5, b6, O, el, em, en, eo, s, ep int32
	var b7, b8, eq, er, es, b9, ca, E, cb, cc, et, eu, ev, cd, ce, cf int32
	var cg, ch, ci, cj, g, i, h, ck, cl, Z, cm, cn, co, aw, ax, cp int32
	var cq, ew, ex, ey, ay, az, cr, cs, b, c, ez, ct, eA, eB, aA, cu int32
	var aa, eC, cv, cw, eD, eE, eF, eG, eH, eI, cx, aB int32
	_, _, _, _, _ = cH, dV, d9, eh, ep
	cy = m.G0
	d = cy - 256
	m.G0 = d
	cz = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[215])))
	if aC == 0 {
		goto C
	}
	if aC != l0 {
		goto D
	}
	aB = 0
f:
	m.G0 = d + 256
	return aB
C:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aD {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aD + 1
E:
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[215]))) = l0
	P = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[216]))) = P
	ab = 0
	if P != 0 {
		goto F
	}
	b = ab
	c = 1
a:
	ez = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[215])))
	if ct == 0 {
		goto G
	}
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[216])))
	if b^1|base.B2i32(eB == 0) != 0 {
		aa = ct
		goto H
	}
	aA = m.G1
	Fn2786(m, aA+21665, c, aA+1396)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[215])))
	if cu == 0 {
		goto d
	}
	aa = cu
H:
	eC = m.G1
	*(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[215]))) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cv {
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cw
	if cw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
d:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[215])))
	if eI != 0 {
		goto I
	}
	cx = -1
J:
	aB = cx
	goto f
D:
	cA = m.G1
	cB = m.G6
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	m.Env.PyErr_SetString(m, cC, cA+95115)
	a = m.M
	aB = -1
	goto f
F:
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aF {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aF + 1
K:
	aG = m.G1
	aH = m.Env.PyImport_AddModuleRef(m, aG+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[217]))) = aH
	if aH == 0 {
		b = ab
		c = 1
		goto a
	}
	aI = m.G1
	aJ = m.Env.PyImport_AddModuleRef(m, aI+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[218]))) = aJ
	if aJ == 0 {
		b = ab
		c = 1
		goto a
	}
	aK = 0
	ac = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[215])))
	cE = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[217])))
	cF = m.Env.PyObject_SetAttrString(m, cD, ac+83040, cE)
	a = m.M
	if !(aK <= cF) {
		b = aK
		c = 1
		goto a
	}
	cG = m.G7
	ad = *(*int32)(unsafe.Add(a, uint32(cG)))
	if ad&-65536 == 51314688 {
		goto L
	}
	aL = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ad) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ad)>>(uint(aL)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ae + 21670
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ae + 50801
	aM = d + 48
	cH = m.Env.PyOS_snprintf(m, aM, int32(200), ae+74492, d+aL)
	a = m.M
	aN = 1
	af = 0
	cI = m.Env.PyErr_WarnEx(m, af, aM, aN)
	a = m.M
	if cI < af {
		b = af
		c = aN
		goto a
	}
L:
	aO = 0
	cJ = m.G1
	aP = m.Env.PyTuple_New(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[219]))) = aP
	if aP == 0 {
		b = aO
		c = 1
		goto a
	}
	aQ = 0
	aR = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aR+98896, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[220]))) = aS
	if aS == 0 {
		b = aQ
		c = 1
		goto a
	}
	aT = 0
	aU = m.G1
	aV = m.Env.PyUnicode_FromStringAndSize(m, aU+98896, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[221]))) = aV
	if aV == 0 {
		b = aT
		c = 1
		goto a
	}
	ag = 0
	f = m.Env.PyBytes_FromStringAndSize(m, ag, int32(1385))
	a = m.M
	if f == ag {
		b = ag
		c = 1
		goto a
	}
	F = f + 16
	aW = 0
	aX = aW
	ah = aW
M:
	cK = m.G1
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK+297456+ah))))
	t = aX
	Q = cL | 65280
	n = ah + 1
N:
	if Q&1 == 0 {
		goto O
	}
	cM = m.G1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM+297456+n))))
	*(*uint8)(unsafe.Add(a, uint32(F+t))) = uint8(cN)
	aY = 1
	S = t + aY
	T = n + aY
P:
	if 1385 <= uint32(S) {
		goto Q
	}
	if Q&512 == 0 {
		aX = S
		ah = T
		goto M
	}
	t = S
	Q = int32(uint32(Q) >> 1)
	n = T
	goto N
Q:
	if T != 1089 {
		goto R
	}
	am = 0
	U = am
	an = am
	ao = am
S:
	cR = m.G1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR+297104+U))))
	a2 = cS & 31
	a3 = 0
	V = m.Env.PyUnicode_DecodeUTF8(m, F+an, a2, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = V
	if V == a3 {
		W = V
		goto g
	}
	if uint32(ao) < 16 {
		W = V
		goto g
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(d)+48))
	W = cT
g:
	if W != 0 {
		goto T
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	b = 0
	c = 1
	goto a
O:
	aZ = n + 2
	cO = m.G1
	a0 = cO + 297456 + n
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	ai = a1 & 255
	G = int32(*(*uint8)(unsafe.Add(a, uint32(a0+1))))
	if a1 <= -1 {
		goto U
	}
	aj = aZ
	R = G
	ak = ai
i:
	al = R + 3
	if al == 0 {
		goto V
	}
	base.MemoryCopy(m, F+t, F+(t-(ak+R))+-3, al)
V:
	S = al + t
	T = aj
	goto P
U:
	if !(base.I32_extend8_s(G) < 0) {
		aj = aZ
		R = G & 31
		ak = G<<2&384 + ai
		goto i
	}
	cP = m.G1
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP+297456+n+2))))
	aj = n + 3
	R = cQ
	ak = G<<7&16256 + ai
	goto i
R:
	ew = m.G1
	ex = m.G6
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	m.Env.PyErr_SetString(m, ey, ew+73750)
	a = m.M
	ay = 0
	az = 1
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cr {
		b = ay
		c = az
		goto a
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	if cs != 0 {
		b = ay
		c = az
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = ay
	c = az
	goto a
W:
	cV = m.G1
	X = F + a6
	a8 = m.Env.PyBytes_FromStringAndSize(m, X, int32(130))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[222]))) = a8
	if a8 == 0 {
		goto e
	}
	cW = m.G1
	a9 = m.Env.PyBytes_FromStringAndSize(m, X+130, int32(219))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[223]))) = a9
	if a9 == 0 {
		goto e
	}
	cX = m.G1
	ba = m.Env.PyBytes_FromStringAndSize(m, X+349, int32(239))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[224]))) = ba
	if ba == 0 {
		goto e
	}
	cY = m.G1
	bb = m.Env.PyBytes_FromStringAndSize(m, X+588, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[225]))) = bb
	if bb == 0 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ap = 112
X:
	be = 1
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ+795796+ap)))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		goto Y
	}
	bf = ap + 4
	if bf != 480 {
		ap = bf
		goto X
	}
	H = 0
	c2 = m.G1
	bg = m.Env.PyLong_FromLong(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[226]))) = bg
	if bg == H {
		b = H
		c = be
		goto a
	}
	aq = 1
	c3 = m.G1
	bh = m.Env.PyLong_FromLong(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[227]))) = bh
	if bh == 0 {
		b = H
		c = aq
		goto a
	}
	c4 = m.G1
	bi = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[228]))) = bi
	if bi == 0 {
		b = H
		c = aq
		goto a
	}
	c5 = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = c5
	bj = 1
	I = m.Env.PyTuple_Pack(m, bj, d)
	a = m.M
	if I == 0 {
		goto Z
	}
	bk = m.G1
	bl = Fn2776(m, 0, bk+656384, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[229]))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		bo = bl
		goto aa
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ab:
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[229])))
	bo = c7
aa:
	if bo != 0 {
		goto k
	}
Z:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto k
	}
	b = 1
	c = bj
	goto a
T:
	cU = m.G1
	*(*int32)(unsafe.Add(a, uint32(cU+795796+U+112))) = W
	a6 = an + a2
	a7 = ao + 1
	if a7 != 88 {
		U = U + 4
		an = a6
		ao = a7
		goto S
	}
	goto W
e:
	aw = 0
	ax = 1
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		b = aw
		c = ax
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cq
	if cq != 0 {
		b = aw
		c = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = aw
	c = ax
	goto a
c:
	co = 1
	b = co
	c = co
	goto a
b:
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ck {
		goto l
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cl
	if cl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	Z = 1
	if h == 0 {
		b = Z
		c = g
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cm {
		b = Z
		c = g
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		b = Z
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = Z
	c = g
	goto a
m:
	g = 1
	i = ci
	h = cj
	goto b
Y:
	b = 0
	c = be
	goto a
k:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 != 0 {
		goto c
	}
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[230])))
	if db == 0 {
		goto ac
	}
	ar = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[215])))
	dd = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[231])))
	de = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[232])))
	df = m.Env.PyObject_SetAttr(m, dc, dd, de)
	a = m.M
	if df < 0 {
		goto c
	}
ac:
	as = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if as == 0 {
		goto c
	}
	dg = m.G1
	dh = m.Env.PyDict_GetItemString(m, as, dg+21670)
	a = m.M
	if dh != 0 {
		goto ad
	}
	bp = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[215])))
	dj = m.Env.PyDict_SetItemString(m, as, bp+21670, di)
	a = m.M
	if dj < 0 {
		goto c
	}
ad:
	dk = Fn2777(m)
	a = m.M
	if dk < 0 {
		goto c
	}
	dl = Fn2778(m)
	a = m.M
	if dl < 0 {
		goto c
	}
	dm = Fn2779(m)
	a = m.M
	if dm < 0 {
		goto c
	}
	dn = Fn2780(m)
	a = m.M
	if dn < 0 {
		goto c
	}
	u = 0
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[233])))
	v = Fn2781(m, dp, u, u, u, u)
	a = m.M
	if v == u {
		goto c
	}
	bq = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[216])))
	dr = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[233])))
	ds = m.Env.PyDict_SetItem(m, dq, dr, v)
	a = m.M
	if ds < 0 {
		ci = v
		cj = u
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto n
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	bt = 1
	J = 0
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[234])))
	w = Fn2781(m, du, J, J, J, J)
	a = m.M
	if w == 0 {
		b = bt
		c = 2
		goto a
	}
	bu = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[216])))
	dw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[234])))
	dx = m.Env.PyDict_SetItem(m, dv, dw, w)
	a = m.M
	if !(0 <= dx) {
		g = 2
		i = w
		h = J
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	x = 0
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[235])))
	y = Fn2781(m, dz, x, x, x, x)
	a = m.M
	if y == 0 {
		b = bt
		c = 3
		goto a
	}
	bx = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[216])))
	dB = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[235])))
	dC = m.Env.PyDict_SetItem(m, dA, dB, y)
	a = m.M
	if !(0 <= dC) {
		g = 3
		i = y
		h = x
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	at = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dD
	au = 1
	dE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[237])))
	dF = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[238])))
	o = Fn2781(m, dE, d+48, au, dF, au)
	a = m.M
	if o == 0 {
		b = au
		c = 5
		goto a
	}
	bA = 5
	dG = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[236])))
	z = Fn2782(m, o, bB)
	a = m.M
	if z == 0 {
		g = bA
		i = o
		h = x
		goto b
	}
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[216])))
	dJ = m.Env.PyDict_SetItem(m, dI, bB, z)
	a = m.M
	if !(0 <= dJ) {
		g = bA
		i = o
		h = z
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bE {
		goto r
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bF
	if bF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	av = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dK
	e = 1
	dL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[237])))
	dM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[238])))
	p = Fn2781(m, dL, d+48, e, dM, e)
	a = m.M
	if p == 0 {
		b = e
		c = 6
		goto a
	}
	bG = 6
	dN = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[239])))
	A = Fn2782(m, p, bH)
	a = m.M
	if A == 0 {
		g = bG
		i = p
		h = 0
		goto b
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[216])))
	dQ = m.Env.PyDict_SetItem(m, dP, bH, A)
	a = m.M
	if dQ < 0 {
		g = bG
		i = p
		h = A
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bI {
		goto s
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ
	if bJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	bK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bK {
		goto t
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bL
	if bL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	K = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[240])))
	dS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[241])))
	dT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[216])))
	dU = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[242])))
	q = Fn2783(m, K+656320, dR, dS, dT, dU)
	a = m.M
	if q == 0 {
		b = e
		c = 9
		goto a
	}
	dV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	bM = 0
	bN = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[216])))
	dX = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[240])))
	dY = m.Env.PyDict_SetItem(m, dW, dX, q)
	a = m.M
	if !(bM <= dY) {
		g = 9
		i = q
		h = bM
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto u
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	j = 28
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[234])))
	k = Fn2784(m, d0)
	a = m.M
	if k == 0 {
		b = e
		c = j
		goto a
	}
	d1 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[243])))
	d2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bR == 0 {
		goto ae
	}
	d3 = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, k, bQ)
	a = m.M
	B = d3
af:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if B == 0 {
		goto ag
	}
	if 1073741823 < Y {
		goto v
	}
	bS = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	l = Fn2785(m, B, d+52, -2147483648)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if l == 0 {
		b = e
		c = j
		goto a
	}
	L = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[244])))
	d6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[241])))
	d7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[216])))
	d8 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[245])))
	C = Fn2783(m, L+656336, d5, d6, d7, d8)
	a = m.M
	if C == 0 {
		goto ah
	}
	d9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	D = Fn2785(m, l, d+52, -2147483647)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bV {
		goto x
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bW
	if bW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bX {
		goto y
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bY
	if bY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if D == 0 {
		b = e
		c = j
		goto a
	}
	bZ = 0
	b0 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[216])))
	eb = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[244])))
	ec = m.Env.PyDict_SetItem(m, ea, eb, D)
	a = m.M
	if bZ <= ec {
		goto ai
	}
	g = 28
	i = D
	h = bZ
	goto b
ae:
	d4 = m.Env.PyObject_GetAttr(m, k, bQ)
	a = m.M
	B = d4
	goto af
ag:
	if 1073741823 < Y {
		b = e
		c = j
		goto a
	}
	ch = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		b = e
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = e
	c = j
	goto a
ah:
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cf {
		b = e
		c = j
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	if cg != 0 {
		b = e
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = e
	c = j
	goto a
ai:
	b1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b1 {
		goto z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b2
	if b2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	N = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[246])))
	ee = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[241])))
	ef = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[216])))
	eg = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[247])))
	r = Fn2783(m, N+656352, ed, ee, ef, eg)
	a = m.M
	if r == 0 {
		b = e
		c = 34
		goto a
	}
	eh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	b3 = 0
	b4 = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[216])))
	ej = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[246])))
	ek = m.Env.PyDict_SetItem(m, ei, ej, r)
	a = m.M
	if !(b3 <= ek) {
		g = 34
		i = r
		h = b3
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b5 {
		goto A
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b6
	if b6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	O = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[248])))
	em = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[241])))
	en = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[216])))
	eo = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[249])))
	s = Fn2783(m, O+656368, el, em, en, eo)
	a = m.M
	if s == 0 {
		b = e
		c = 69
		goto a
	}
	ep = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	b7 = 0
	b8 = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[216])))
	er = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[248])))
	es = m.Env.PyDict_SetItem(m, eq, er, s)
	a = m.M
	if !(b7 <= es) {
		g = 69
		i = s
		h = b7
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto B
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		goto c
	}
	cb = 0
	cc = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[216])))
	eu = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[250])))
	ev = m.Env.PyDict_SetItem(m, et, eu, E)
	a = m.M
	if ev < cb {
		ci = E
		cj = cb
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cd {
		goto d
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ce
	if ce != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
G:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD != 0 {
		goto d
	}
	eE = m.G1
	eF = m.G3
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	m.Env.PyErr_SetString(m, eG, eE+21665)
	a = m.M
	goto d
I:
	cx = 0
	goto J
}
func Fn3296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, cY, b, c, cZ, c0, aC, c1, c2, c3, c4, aD, ag, c5, aE, c6 int32
	var c7, p, c8, aF, aG, v, c9, aH, aI, aJ, q, da, aK, aL, w, aM int32
	var aN, aO, O, db, x, aP, dc, P, ah, aQ, aR, aS, aT, I, C, aU int32
	var aV, aW, D, aX, aY, aZ, a0, a1, a2, a3, a4, a5, dd, Q, a6, a7 int32
	var ai, de, a8, a9, aj, ak, R, ba, e, al, bb, bc, df, am, y, dg int32
	var bd, an, be, ao, bf, dh, h, i, j, bg, di, ap, dj, J, bh, bi int32
	var dk, dl, dm, bj, bk, dn, do, dp, aq, ar, as, bl, bm, bn, dq, dr int32
	var z, at, bo, bp, ds, dt, l, du, bq, dv, br, dw, dx, r, S, bs int32
	var bt, dy, bu, au, dz, bv, dA, dB, bw, bx, by, bz, dC, bA, av, dD int32
	var bB, dE, dF, g, bC, bD, bE, dG, dH, K, bF, aw, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, ax, bT, s, T, bU, bV, U int32
	var bW, bX, bY, dI, dJ, dK, E, dL, bZ, dM, dN, dO, b0, dP, dQ, dR int32
	var dS, A, b1, b2, b3, b4, b5, b6, b7, dT, b8, b9, dU, dV, dW, k int32
	var L, F, t, u, dX, dY, dZ, d0, d1, ay, ca, cb, d2, d3, d4, d5 int32
	var az, G, n, o, cc, V, cd, ce, cf, cg, W, ch, ci, X, cj, ck int32
	var cl, Y, cm, cn, co, Z, cp, cq, cr, aa, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, f, d6, cB, d7, cC, d8, d9, ea, cD, eb, ec, ed, ee int32
	var B, cE, cF, cG, cH, cI, cJ, cK, ef, ab, cL, cM, aA, aB, cN, cO int32
	var cP, eg, d, ac, cQ, cR, N, ad, cS, cT, ae, cU, cV, eh, cW, ei int32
	var cX int32
	var af int64
	H = 0
	cY = m.G0
	b = cY - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cZ {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	default:
		cX = H
	}
af:
	m.G0 = b + 32
	return cX
h:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cX = ei
	goto af
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3044(m, l0)
	a = m.M
	goto h
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ad == 0 {
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cS {
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cT
	if cT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ae == 0 {
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cU {
		goto l
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cV
	if cV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eh == 0 {
		goto i
	}
	cW = m.G1
	Fn3213(m)
	a = m.M
	Fn3033(m, cW+8785, N, cW+1449)
	a = m.M
	goto i
a:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ac == 0 {
		N = d
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cQ {
		N = d
		goto e
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cR
	if cR != 0 {
		N = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	N = d
	goto e
f:
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < cP {
		goto i
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = cP + 1
	goto i
D:
	if 1073741823 < aB {
		goto f
	}
	cN = aB + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cN
	if cN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto f
c:
	if f == 0 {
		goto f
	}
	d6 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[251])))
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(d7)+64))
	if cC != 0 {
		goto ag
	}
	d8 = m.Env.PyObject_Call(m, f, cB, int32(0))
	a = m.M
	B = d8
E:
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cE {
		goto F
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cF
	if cF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	cG = 598
	if B == 0 {
		d = cG
		goto a
	}
	cH = Fn3212(m, l0, B, b+28)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cI {
		goto G
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cJ
	if cJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	if cH == 1 {
		goto ah
	}
	if cH != 0 {
		d = cG
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(cK)))
	aA = cK
	aB = ef
	goto D
H:
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	f = cz
	goto c
ai:
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if X == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
m:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cl
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Y == cl {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		goto n
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cn
	if cn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = co
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Z == co {
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cp {
		goto o
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cq
	if cq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = L
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cs
	if aa == cs {
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ct {
		goto p
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cu
	if cu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
p:
	if t == 0 {
		goto q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cv {
		goto q
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cw
	if cw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if u == 0 {
		f = F
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cx {
		f = F
		goto c
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cy
	if cy != 0 {
		f = F
		goto c
	}
	cz = F
	cA = u
	goto H
d:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	V = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = G
	if V == 0 {
		goto r
	}
	cd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cd {
		goto r
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ce
	if ce != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
r:
	if n == 0 {
		goto s
	}
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		goto s
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	W = 598
	if o == 0 {
		d = W
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		d = W
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		d = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = W
	goto a
t:
	dX = m.G31
	if k == dX {
		goto I
	}
	dY = m.G30
	if k == dY {
		goto I
	}
	dZ = m.G5
	if k != dZ {
		goto aj
	}
I:
	d0 = m.G31
	ay = base.B2i32(k == d0)
ak:
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto J
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cb
	if cb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if ay < 0 {
		G = L
		n = t
		o = u
		goto d
	}
	if ay != 0 {
		goto ai
	}
	d2 = m.Env.PyThreadState_Get(m)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn3061(m, d2, d3, d4, d5)
	a = m.M
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	G = L
	n = t
	o = u
	goto d
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if T == 0 {
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bU {
		goto u
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bV
	if bV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
u:
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if U == 0 {
		goto v
	}
	bW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bW {
		goto v
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bX
	if bX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	bY = m.G1
	Fn3033(m, bY+8763, s, bY+1449)
	a = m.M
	Fn3215(m, l1, b+20, b+16, b+24)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dK
	E = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	if E == 0 {
		G = h
		n = i
		o = j
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dL)+64))
	if bZ != 0 {
		goto al
	}
	dM = m.Env.PyObject_Call(m, e, E, int32(0))
	a = m.M
	A = dM
K:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto L
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if b2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		goto M
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b4
	if b4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	if A == 0 {
		G = h
		n = i
		o = j
		goto d
	}
	b5 = Fn3212(m, l0, A, b+28)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b6 {
		goto N
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b7
	if b7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
N:
	if b5 == 1 {
		goto am
	}
	if b5 != 0 {
		G = h
		n = i
		o = j
		goto d
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b8
	k = dT
	L = h
	F = b8
	t = i
	u = j
	goto t
O:
	du = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[252])))
	dv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if br == 0 {
		goto an
	}
	dw = m.T0[br].(func(*base.Module, int32, int32) int32)(m, l, bq)
	a = m.M
	r = dw
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if r == 0 {
		goto ap
	}
	if 1073741823 < S {
		goto P
	}
	bs = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bt
	dy = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[253])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dz)+76))
	if bv == bt {
		goto aq
	}
	dA = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, au, bu, r)
	a = m.M
	bw = dA
ar:
	if 0 <= bw {
		goto as
	}
	s = 599
	goto b
w:
	d = 598
	goto a
at:
	ds = m.G4
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	m.Env.PyErr_SetObject(m, dt, aG)
	a = m.M
	goto w
g:
	at = 598
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		d = at
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bp
	if bp != 0 {
		d = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d = at
	goto a
au:
	dq = m.G4
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	m.Env.PyErr_SetObject(m, dr, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	z = q
	goto g
ae:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	if l2 == 0 {
		goto w
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bm {
		goto f
	}
	bn = bm + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bn
	aA = l2
	aB = bn
	goto D
ad:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = af
	do = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = af
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = af
	as = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = do
	if l2 == 0 {
		G = aq
		n = ar
		o = as
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bl {
		k = l2
		L = aq
		F = bk
		t = ar
		u = as
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bl + 1
	k = l2
	L = aq
	F = bk
	t = ar
	u = as
	goto t
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bb {
		goto Q
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bc
	if bc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	am = df
av:
	y = *(*int32)(unsafe.Add(a, uint32(am)))
	if y == 0 {
		goto aw
	}
	dg = m.G5
	if y != dg {
		goto ax
	}
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if bd != 0 {
		am = bd
		goto av
	}
	an = 0
	h = an
	i = an
	j = an
ay:
	bg = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[254])))
	ap = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[255])))
	dj = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, di, ap, dj)
	a = m.M
	if J == 0 {
		goto az
	}
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bh {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bh + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	l = J
	goto O
R:
	if 1073741823 < ak {
		e = R
		goto j
	}
	ba = ak + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ba
	if ba != 0 {
		e = R
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	e = R
	goto j
ac:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	de = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = de
	if l2 == 0 {
		z = ai
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a8 {
		e = ai
		goto j
	}
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = a9
	aj = l2
	ak = a9
	R = ai
	goto R
ab:
	c0 = m.G5
	if l2 == c0 {
		goto aB
	}
	aC = 592
	if l2 == 0 {
		d = aC
		goto a
	}
	c1 = m.G1
	c2 = m.G10
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	m.Env.PyErr_SetString(m, c3, c1+64609)
	a = m.M
	d = aC
	goto a
aB:
	c4 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[256])))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if aE == 0 {
		goto aC
	}
	c6 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, ag, aD)
	a = m.M
	p = c6
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p != 0 {
		goto aE
	}
	N = 598
	goto e
aC:
	c7 = m.Env.PyObject_GetAttr(m, ag, aD)
	a = m.M
	p = c7
	goto aD
aE:
	c8 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[257])))
	v = m.Env.X_PyType_Lookup(m, aF, aG)
	a = m.M
	if v == 0 {
		goto at
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(c9)+136))
	if aH != 0 {
		goto aF
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		q = v
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aI + 1
	q = v
S:
	da = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[258])))
	w = m.Env.X_PyType_Lookup(m, aK, aL)
	a = m.M
	if w == 0 {
		goto au
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+136))
	if aN != 0 {
		goto aG
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aO + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	x = w
	aP = aM
aI:
	dc = m.G43
	if aP == dc {
		goto aJ
	}
	I = x
	C = 0
	aU = b + 8
	aV = -2147483648
aK:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = Fn3032(m, I, aU, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	if C == aW {
		goto x
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto x
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aZ {
		goto T
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a0
	if a0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	if D == a1 {
		z = q
		goto g
	}
	a2 = Fn3212(m, l0, D, b+28)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto U
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if a2 == 1 {
		goto aL
	}
	if a2 != 0 {
		z = q
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(a5)))
	aj = a5
	ak = dd
	R = q
	goto R
aF:
	aJ = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, v, p, aF)
	a = m.M
	if aJ == 0 {
		goto w
	}
	q = aJ
	goto S
aG:
	O = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, w, p, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	if O == 0 {
		z = q
		goto g
	}
	db = *(*int32)(unsafe.Add(a, uint32(O)+4))
	x = O
	aP = db
	goto aI
aJ:
	P = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aQ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aQ + 1
aM:
	aR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aR {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aR + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto V
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	I = P
	C = ah
	aU = b + 4
	aV = 1
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a6 {
		goto y
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a7
	if a7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
ax:
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < be {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = be + 1
aO:
	ao = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bf {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bf + 1
aP:
	dh = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	h = y
	i = ao
	j = dh
	goto ay
az:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto W
	}
	dk = m.G11
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, bi, dl)
	a = m.M
	if dm != 0 {
		goto aQ
	}
	s = 599
	goto b
W:
	bj = Fn3040(m, ap)
	a = m.M
	if bj != 0 {
		l = bj
		goto O
	}
	s = 599
	goto b
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
an:
	dx = m.Env.PyObject_GetAttr(m, l, bq)
	a = m.M
	r = dx
	goto ao
ap:
	ax = 599
	if 1073741823 < S {
		s = ax
		goto b
	}
	bT = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		s = ax
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	s = ax
	goto b
aq:
	dB = m.Env.PyObject_SetAttr(m, au, bu, r)
	a = m.M
	bw = dB
	goto ar
as:
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		goto X
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bz
	dC = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[256])))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bB == bz {
		goto aR
	}
	dE = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, av, bA)
	a = m.M
	g = dE
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	bC = 600
	if g == 0 {
		s = bC
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bD + 1
aT:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	K = m.Env.PyObject_VectorcallMethod(m, dH, b+4, int32(-2147483647), bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if bF < 1073741824 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
z:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	if K == bJ {
		s = bC
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bK {
		goto Y
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bL
	if bL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Y:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bM
	if i == bM {
		goto A
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bN {
		goto A
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bO
	if bO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if h == 0 {
		goto B
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bP {
		goto B
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	if bQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	if j == 0 {
		f = e
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		f = e
		goto c
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS == 0 {
		cz = e
		cA = j
		goto H
	}
	f = e
	goto c
aR:
	dF = m.Env.PyObject_GetAttr(m, av, bA)
	a = m.M
	g = dF
	goto aS
aU:
	aw = bF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bH = aw
aW:
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	if bI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto z
aV:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto z
	}
	bH = bG
	goto aW
al:
	dN = m.G1
	dO = m.Env.Py_EnterRecursiveCall(m, dN+15237)
	a = m.M
	if dO != 0 {
		goto Z
	}
	b0 = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, e, E, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b0 != 0 {
		A = b0
		goto K
	}
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP != 0 {
		goto Z
	}
	dQ = m.G1
	dR = m.G12
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	m.Env.PyErr_SetString(m, dS, dQ+46857)
	a = m.M
Z:
	A = 0
	goto K
am:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b9
	dU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dV
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b9
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	dW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dW
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto h
aj:
	d1 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	ay = d1
	goto ak
ag:
	d9 = m.G1
	ea = m.Env.Py_EnterRecursiveCall(m, d9+15237)
	a = m.M
	if ea != 0 {
		goto aa
	}
	cD = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, f, cB, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cD != 0 {
		B = cD
		goto E
	}
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb != 0 {
		goto aa
	}
	ec = m.G1
	ed = m.G12
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	m.Env.PyErr_SetString(m, ee, ec+46857)
	a = m.M
aa:
	B = 0
	goto E
ah:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cL {
		goto C
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cM
	if cM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto h
}
func Fn4008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, c6, b, d, c7, c8, aK, c9, da, db, aL, dc, al, dd, G, aM int32
	var aN, de, df, dg, aO, aP, n, dh, aQ, di, aR, dj, dk, o, aS, aT int32
	var aU, dl, dm, am, an, aV, aW, aX, aY, H, z, aZ, a0, dn, Q, a1 int32
	var a2, a3, a4, a5, a6, do, a7, ao, dp, a8, dq, dr, i, I, ds, dt int32
	var du, dv, a9, ba, bb, bc, A, bd, be, dw, dx, k, bf, bg, dy, bh int32
	var bi, dz, dA, dB, dC, bj, R, bk, bl, bm, dD, dE, S, dF, dG, J int32
	var ap, bn, bo, dH, aq, r, dI, bp, ar, bq, as, br, dJ, T, f, g int32
	var B, bs, dK, dL, dM, bt, bu, bv, U, bw, bx, by, V, bz, bA, bB int32
	var bC, bD, bE, bF, dN, e, dO, s, dP, j, dQ, dR, dS, K, at, au int32
	var bG, bH, av, aw, bI, ax, dT, ay, bJ, dU, bK, az, bL, aA, aB, bM int32
	var bN, aC, bO, dV, h, W, dW, dX, bP, X, bQ, bR, bS, bT, Y, bU int32
	var bV, bW, bX, bY, bZ, C, b0, b1, dY, dZ, b2, b3, b4, b5, Z, b6 int32
	var b7, b8, b9, aa, ca, cb, D, cc, cd, d0, d1, aD, ce, cf, ab, cg int32
	var d2, ch, d3, d4, ac, ci, cj, p, ck, d5, ad, d6, cl, d7, cm, d8 int32
	var d9, E, ea, eb, ec, ed, ee, ef, cn, co, cp, t, cq, cr, eg, eh int32
	var q, ei, cs, ej, ct, ek, el, l, cu, cv, em, cw, aE, en, cx, eo int32
	var ep, u, eq, er, aF, aG, cy, cz, cA, cB, ae, F, cC, cD, es, et int32
	var eu, v, cE, L, cF, cG, cH, cI, cJ, cK, aH, ev, ew, af, cL, cM int32
	var cN, cO, ex, cP, ag, cQ, cR, aI, cS, cT, cU, N, O, P, cV, cW int32
	var cX, ah, ai, aj, ak, cY, cZ, w, x, y, c0, c1, c2, c3, c, ey int32
	var c4, ez, c5 int32
	var eA float64
	aJ = 0
	c6 = m.G0
	b = c6 - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c7 {
	case 0:
		goto V
	case 1:
		goto W
	default:
		c5 = aJ
	}
X:
	m.G0 = b + 32
	return c5
u:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c5 = ez
	goto X
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3821(m, l0)
	a = m.M
	goto u
a:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ey == 0 {
		goto c
	}
	c4 = m.G1
	Fn3993(m)
	a = m.M
	Fn3792(m, c4+4231, c, c4+969)
	a = m.M
	goto c
e:
	dh = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[260])))
	di = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if aR == 0 {
		goto Y
	}
	dj = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, n, aQ)
	a = m.M
	o = dj
Z:
	if o != 0 {
		goto aa
	}
	aS = 0
	ah = aS
	ai = n
	aj = 378
	ak = aS
ab:
	cY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cY {
		w = ah
		x = aj
		y = ak
		goto f
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cZ
	if cZ != 0 {
		w = ah
		x = aj
		y = ak
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	w = ah
	x = aj
	y = ak
f:
	if w == 0 {
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c0 {
		goto g
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c1
	if c1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	if y == 0 {
		c = x
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c2 {
		c = x
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c3
	if c3 != 0 {
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = x
	goto a
W:
	if l2 != 0 {
		goto ac
	}
	c = 391
	goto a
V:
	c8 = m.G5
	if l2 == c8 {
		goto ad
	}
	aK = 371
	if l2 == 0 {
		c = aK
		goto a
	}
	c9 = m.G1
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	m.Env.PyErr_SetString(m, db, c9+64609)
	a = m.M
	c = aK
	goto a
ad:
	aL = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[261])))
	al = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[262])))
	dd = *(*int32)(unsafe.Add(a, uint32(al)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dc, al, dd)
	a = m.M
	if G == 0 {
		goto ae
	}
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aM {
		n = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aM + 1
	n = G
	goto e
ae:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto v
	}
	de = m.G11
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, aN, df)
	a = m.M
	if dg != 0 {
		goto af
	}
	c = 378
	goto a
v:
	aO = Fn3813(m, al)
	a = m.M
	if aO != 0 {
		n = aO
		goto e
	}
	c = 378
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aP + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
Y:
	dk = m.Env.PyObject_GetAttr(m, n, aQ)
	a = m.M
	o = dk
	goto Z
aa:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dm = m.G43
	if dl == dm {
		goto ah
	}
	H = o
	z = 0
	aZ = b + 4
	a0 = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	dn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dn
	Q = Fn3797(m, H, aZ, a0)
	a = m.M
	if z == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	if Q != 0 {
		goto aj
	}
	c = 378
	goto a
ah:
	am = *(*int32)(unsafe.Add(a, uint32(o)+8))
	an = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aV {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aV + 1
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aW + 1
al:
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	H = am
	z = an
	aZ = b
	a0 = 2
	goto ai
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a5 {
		goto z
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a6
	if a6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	do = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[263])))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if a8 == 0 {
		goto am
	}
	dq = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, ao, a7)
	a = m.M
	i = dq
an:
	I = 379
	if i == 0 {
		c = I
		goto a
	}
	ds = m.G31
	if i == ds {
		goto A
	}
	dt = m.G30
	if i == dt {
		goto A
	}
	du = m.G5
	if i != du {
		goto ao
	}
A:
	dv = m.G31
	ba = base.B2i32(i == dv)
ap:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto B
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if ba == 0 {
		goto C
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bd + 1
aq:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	k = m.Env.PyObject_VectorcallMethod(m, dx, b, int32(-2147483647), be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		goto D
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	if bg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	if k == 0 {
		c = I
		goto a
	}
	dy = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[265])))
	if k != bh {
		goto ar
	}
	R = 0
i:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	if R == 0 {
		goto C
	}
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	S = 380
	dF = m.G25
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	J = Fn3797(m, dG, b+4, -2147483647)
	a = m.M
	if J == bm {
		c = S
		goto a
	}
	ap = 0
	Fn3842(m, J, ap, ap, ap)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bn {
		c = S
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		c = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = S
	goto a
am:
	dr = m.Env.PyObject_GetAttr(m, ao, a7)
	a = m.M
	i = dr
	goto an
d:
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cV {
		goto F
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cW
	if cW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	cX = 390
	if O == 0 {
		w = N
		x = cX
		y = P
		goto f
	}
	ah = N
	ai = O
	aj = cX
	ak = P
	goto ab
G:
	N = cU
	O = cr
	P = 0
	goto d
as:
	aI = 388
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		c = aI
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cT
	if cT != 0 {
		c = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = aI
	goto a
H:
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		c = I
		goto a
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	if cR != 0 {
		c = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	c = I
	goto a
ao:
	a9 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if a9 < 0 {
		ag = i
		goto H
	}
	ba = a9
	goto ap
C:
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aq = dH
at:
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	if r == 0 {
		goto au
	}
	dI = m.G5
	if r != dI {
		goto av
	}
au:
	bp = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bp != 0 {
		aq = bp
		goto at
	}
	ar = 0
	T = ar
	f = ar
	g = ar
aw:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bs + 1
ax:
	dK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dK
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	bt = m.Env.PyObject_VectorcallMethod(m, dM, b, int32(-2147483646), int32(0))
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	if bt == 0 {
		goto ay
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bt
	if U == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	V = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = T
	if V == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dz = m.G36
	if bi == dz {
		dA = *(*int32)(unsafe.Add(a, uint32(k)+8))
		R = (dA ^ -1) & 1
		goto i
	}
	dB = m.G35
	if bi == dB {
		eA = *(*float64)(unsafe.Add(a, uint32(k)+8))
		R = base.F64_ne(eA, float64(0))
		goto i
	}
	dC = m.Env.PyObject_RichCompare(m, k, bh, int32(3))
	a = m.M
	bj = Fn3988(m, dC)
	a = m.M
	if bj < 0 {
		ag = k
		goto H
	}
	R = bj
	goto i
av:
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bq + 1
az:
	as = *(*int32)(unsafe.Add(a, uint32(r)+4))
	br = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < br {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = br + 1
aA:
	dJ = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	T = r
	f = as
	g = dJ
	goto aw
ay:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bF != 0 {
		goto aB
	}
	e = 0
aC:
	dO = m.G77
	s = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = m.G76
	if e == s {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(dP)))
	if e == j {
		goto m
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+84))
	if -1 < dR {
		goto J
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if dS&64 == 0 {
		goto J
	}
	if s == 0 {
		goto aD
	}
	K = 1
	if e == s {
		h = K
		goto b
	}
	if e == j {
		h = K
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if at != 0 {
		goto aE
	}
	au = e
aF:
	if au == 0 {
		goto aG
	}
	bG = *(*int32)(unsafe.Add(a, uint32(au)+128))
	if bG != s {
		au = bG
		goto aF
	}
	h = K
b:
	W = h
n:
	bP = W
aH:
	if bP == 0 {
		goto aI
	}
m:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bQ
	if X == bQ {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto o
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = T
	if Y == 0 {
		goto p
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bU {
		goto p
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bV
	if bV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto r
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b0 + 1
aJ:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	b2 = m.Env.PyObject_VectorcallMethod(m, dZ, b, int32(-2147483647), b1)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b3 {
		goto K
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b4
	if b4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	if b2 != 0 {
		goto aK
	}
	c = 385
	goto a
aB:
	dN = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	e = dN
	goto aC
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b2
	D = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cc + 1
aL:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	aD = m.Env.PyObject_VectorcallMethod(m, d1, b, int32(-2147483647), cd)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ce {
		goto L
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cf
	if cf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	if aD != 0 {
		goto aM
	}
	c = 386
	goto a
aI:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = T
	if Z == 0 {
		goto s
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	if f == 0 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aa = 382
	if g == 0 {
		c = aa
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		c = aa
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		c = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = aa
	goto a
J:
	dW = m.Env.PyErr_GivenExceptionMatches(m, e, s)
	a = m.M
	if dW != 0 {
		goto m
	}
	dX = m.Env.PyErr_GivenExceptionMatches(m, e, j)
	a = m.M
	bP = dX
	goto aH
aD:
	bK = 1
	if e == j {
		h = bK
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if az == 0 {
		goto aN
	}
	bL = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if 1 <= bL {
		goto aO
	}
	W = 0
	goto n
aG:
	dT = m.G14
	if s == dT {
		h = K
		goto b
	}
	ay = e
aP:
	if ay == 0 {
		goto aQ
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bJ != j {
		ay = bJ
		goto aP
	}
	h = K
	goto b
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if !(1 <= bH) {
		W = 0
		goto n
	}
	av = at + 16
	aw = bH + -1
aR:
	bI = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = base.B2i32(bI == s) | base.B2i32(bI == j)
	if ax != 0 {
		h = ax
		goto b
	}
	if aw != 0 {
		av = av + 4
		aw = aw + -1
		goto aR
	}
	h = ax
	goto b
aQ:
	dU = m.G14
	W = base.B2i32(j == dU)
	goto n
aN:
	aC = e
aS:
	if aC == 0 {
		goto aT
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	if bO != j {
		aC = bO
		goto aS
	}
	h = bK
	goto b
aO:
	aA = az + 16
	aB = bL + -1
aU:
	bM = *(*int32)(unsafe.Add(a, uint32(aA)))
	bN = base.B2i32(bM == j)
	if bM == j {
		h = bN
		goto b
	}
	if aB != 0 {
		aA = aA + 4
		aB = aB + -1
		goto aU
	}
	h = bN
	goto b
aT:
	dV = m.G14
	h = base.B2i32(j == dV)
	goto b
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aD
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cg {
		ch = aD
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ch = d2
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[270])))
	ac = m.Env.PyObject_VectorcallMethod(m, d4, b, int32(-2147483646), int32(0))
	a = m.M
	Fn3770(m, ab)
	a = m.M
	if ac == 0 {
		c = 387
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ci {
		goto M
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cj
	if cj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
M:
	p = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ck {
		ad = p
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ck + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ad = d5
aW:
	d6 = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[271])))
	d7 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if cm == 0 {
		goto aX
	}
	d8 = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, ad, cl)
	a = m.M
	E = d8
aY:
	if E == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	ea = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ea
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	cn = m.Env.PyObject_VectorcallMethod(m, ef, b, int32(-2147483642), int32(0))
	a = m.M
	Fn3770(m, p)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < co {
		goto N
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cp
	if cp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	if cn != 0 {
		goto aZ
	}
	c = 388
	goto a
aX:
	d9 = m.Env.PyObject_GetAttr(m, ad, cl)
	a = m.M
	E = d9
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cn
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cq + 1
a0:
	cr = 0
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[273])))
	q = Fn3796(m, eh)
	a = m.M
	if q == 0 {
		cU = 0
		goto G
	}
	ei = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[274])))
	ej = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if ct == 0 {
		goto a1
	}
	ek = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, q, cs)
	a = m.M
	l = ek
a2:
	if l == 0 {
		cU = q
		goto G
	}
	cu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cu {
		goto O
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	if cv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	em = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[275])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	en = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if cx == 0 {
		goto a3
	}
	eo = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, aE, cw)
	a = m.M
	u = eo
a4:
	if u != 0 {
		goto a5
	}
	N = 0
	O = cr
	P = l
	goto d
a1:
	el = m.Env.PyObject_GetAttr(m, q, cs)
	a = m.M
	l = el
	goto a2
a3:
	ep = m.Env.PyObject_GetAttr(m, aE, cw)
	a = m.M
	u = ep
	goto a4
a5:
	eq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	er = m.G43
	if eq == er {
		goto a6
	}
	ae = 0
	F = l
	cC = -2147483646
	cD = b | 4
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	es = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = es
	et = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = et
	eu = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[276])))
	if v == 0 {
		N = u
		O = ae
		P = F
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cE {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cE + 1
a8:
	L = m.Env.PyObject_Vectorcall(m, F, cD, cC, v)
	a = m.M
	Fn3770(m, ae)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cF {
		goto P
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cG
	if cG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto Q
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	cJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cJ {
		goto R
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cK
	if cK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	if L != 0 {
		goto a9
	}
	aH = 0
	N = aH
	O = aH
	P = aH
	goto d
a6:
	aF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cy {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cy + 1
ba:
	cz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cz {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cz + 1
bb:
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cA {
		goto S
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cB
	if cB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	ae = aG
	F = aF
	cC = 3
	cD = b
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	af = m.Env.PyObject_VectorcallMethod(m, ew, b, int32(-2147483646), int32(0))
	a = m.M
	Fn3770(m, t)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cL {
		goto T
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cM
	if cM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	if af == 0 {
		c = 389
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cN {
		goto U
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cO
	if cO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	ex = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cP = Fn3992(m, l0, ex, b+28)
	a = m.M
	if cP == 1 {
		goto bc
	}
	if cP == 0 {
		goto c
	}
	c = 391
	goto a
bc:
	Fn3831(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto u
}
func Fn4012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, c6, b, d, c7, c8, aK, c9, da, db, aL, dc, al, dd, G, aM int32
	var aN, de, df, dg, aO, aP, n, dh, aQ, di, aR, dj, dk, o, aS, aT int32
	var aU, dl, dm, am, an, aV, aW, aX, aY, H, z, aZ, a0, dn, Q, a1 int32
	var a2, a3, a4, a5, a6, do, a7, ao, dp, a8, dq, dr, i, I, ds, dt int32
	var du, dv, a9, ba, bb, bc, A, bd, be, dw, dx, k, bf, bg, dy, bh int32
	var bi, dz, dA, dB, dC, bj, R, bk, bl, bm, dD, dE, S, dF, dG, J int32
	var ap, bn, bo, dH, aq, r, dI, bp, ar, bq, as, br, dJ, T, f, g int32
	var B, bs, dK, dL, dM, bt, bu, bv, U, bw, bx, by, V, bz, bA, bB int32
	var bC, bD, bE, bF, dN, e, dO, s, dP, j, dQ, dR, dS, K, at, au int32
	var bG, bH, av, aw, bI, ax, dT, ay, bJ, dU, bK, az, bL, aA, aB, bM int32
	var bN, aC, bO, dV, h, W, dW, dX, bP, X, bQ, bR, bS, bT, Y, bU int32
	var bV, bW, bX, bY, bZ, C, b0, b1, dY, dZ, b2, b3, b4, b5, Z, b6 int32
	var b7, b8, b9, aa, ca, cb, D, cc, cd, d0, d1, aD, ce, cf, ab, cg int32
	var d2, ch, d3, d4, ac, ci, cj, p, ck, d5, ad, d6, cl, d7, cm, d8 int32
	var d9, E, ea, eb, ec, ed, ee, ef, cn, co, cp, t, cq, cr, eg, eh int32
	var q, ei, cs, ej, ct, ek, el, l, cu, cv, em, cw, aE, en, cx, eo int32
	var ep, u, eq, er, aF, aG, cy, cz, cA, cB, ae, F, cC, cD, es, et int32
	var eu, v, cE, L, cF, cG, cH, cI, cJ, cK, aH, ev, ew, af, cL, cM int32
	var cN, cO, ex, cP, ag, cQ, cR, aI, cS, cT, cU, N, O, P, cV, cW int32
	var cX, ah, ai, aj, ak, cY, cZ, w, x, y, c0, c1, c2, c3, c, ey int32
	var c4, ez, c5 int32
	var eA float64
	aJ = 0
	c6 = m.G0
	b = c6 - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c7 {
	case 0:
		goto V
	case 1:
		goto W
	default:
		c5 = aJ
	}
X:
	m.G0 = b + 32
	return c5
u:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c5 = ez
	goto X
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3821(m, l0)
	a = m.M
	goto u
a:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ey == 0 {
		goto c
	}
	c4 = m.G1
	Fn3993(m)
	a = m.M
	Fn3792(m, c4+38647, c, c4+969)
	a = m.M
	goto c
e:
	dh = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[260])))
	di = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if aR == 0 {
		goto Y
	}
	dj = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, n, aQ)
	a = m.M
	o = dj
Z:
	if o != 0 {
		goto aa
	}
	aS = 0
	ah = aS
	ai = n
	aj = 419
	ak = aS
ab:
	cY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cY {
		w = ah
		x = aj
		y = ak
		goto f
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cZ
	if cZ != 0 {
		w = ah
		x = aj
		y = ak
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	w = ah
	x = aj
	y = ak
f:
	if w == 0 {
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c0 {
		goto g
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c1
	if c1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	if y == 0 {
		c = x
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c2 {
		c = x
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c3
	if c3 != 0 {
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = x
	goto a
W:
	if l2 != 0 {
		goto ac
	}
	c = 432
	goto a
V:
	c8 = m.G5
	if l2 == c8 {
		goto ad
	}
	aK = 413
	if l2 == 0 {
		c = aK
		goto a
	}
	c9 = m.G1
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	m.Env.PyErr_SetString(m, db, c9+64609)
	a = m.M
	c = aK
	goto a
ad:
	aL = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[261])))
	al = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[262])))
	dd = *(*int32)(unsafe.Add(a, uint32(al)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dc, al, dd)
	a = m.M
	if G == 0 {
		goto ae
	}
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aM {
		n = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aM + 1
	n = G
	goto e
ae:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto v
	}
	de = m.G11
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, aN, df)
	a = m.M
	if dg != 0 {
		goto af
	}
	c = 419
	goto a
v:
	aO = Fn3813(m, al)
	a = m.M
	if aO != 0 {
		n = aO
		goto e
	}
	c = 419
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aP + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
Y:
	dk = m.Env.PyObject_GetAttr(m, n, aQ)
	a = m.M
	o = dk
	goto Z
aa:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dm = m.G43
	if dl == dm {
		goto ah
	}
	H = o
	z = 0
	aZ = b + 4
	a0 = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	dn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dn
	Q = Fn3797(m, H, aZ, a0)
	a = m.M
	if z == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	if Q != 0 {
		goto aj
	}
	c = 419
	goto a
ah:
	am = *(*int32)(unsafe.Add(a, uint32(o)+8))
	an = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aV {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aV + 1
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aW + 1
al:
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	H = am
	z = an
	aZ = b
	a0 = 2
	goto ai
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a5 {
		goto z
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a6
	if a6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	do = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[263])))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if a8 == 0 {
		goto am
	}
	dq = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, ao, a7)
	a = m.M
	i = dq
an:
	I = 420
	if i == 0 {
		c = I
		goto a
	}
	ds = m.G31
	if i == ds {
		goto A
	}
	dt = m.G30
	if i == dt {
		goto A
	}
	du = m.G5
	if i != du {
		goto ao
	}
A:
	dv = m.G31
	ba = base.B2i32(i == dv)
ap:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto B
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if ba == 0 {
		goto C
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bd + 1
aq:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	k = m.Env.PyObject_VectorcallMethod(m, dx, b, int32(-2147483647), be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		goto D
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	if bg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	if k == 0 {
		c = I
		goto a
	}
	dy = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[265])))
	if k != bh {
		goto ar
	}
	R = 0
i:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	if R == 0 {
		goto C
	}
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	S = 421
	dF = m.G25
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	J = Fn3797(m, dG, b+4, -2147483647)
	a = m.M
	if J == bm {
		c = S
		goto a
	}
	ap = 0
	Fn3842(m, J, ap, ap, ap)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bn {
		c = S
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		c = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = S
	goto a
am:
	dr = m.Env.PyObject_GetAttr(m, ao, a7)
	a = m.M
	i = dr
	goto an
d:
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cV {
		goto F
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cW
	if cW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	cX = 431
	if O == 0 {
		w = N
		x = cX
		y = P
		goto f
	}
	ah = N
	ai = O
	aj = cX
	ak = P
	goto ab
G:
	N = cU
	O = cr
	P = 0
	goto d
as:
	aI = 429
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		c = aI
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cT
	if cT != 0 {
		c = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = aI
	goto a
H:
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		c = I
		goto a
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	if cR != 0 {
		c = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	c = I
	goto a
ao:
	a9 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if a9 < 0 {
		ag = i
		goto H
	}
	ba = a9
	goto ap
C:
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aq = dH
at:
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	if r == 0 {
		goto au
	}
	dI = m.G5
	if r != dI {
		goto av
	}
au:
	bp = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bp != 0 {
		aq = bp
		goto at
	}
	ar = 0
	T = ar
	f = ar
	g = ar
aw:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bs + 1
ax:
	dK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dK
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	bt = m.Env.PyObject_VectorcallMethod(m, dM, b, int32(-2147483646), int32(0))
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	if bt == 0 {
		goto ay
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bt
	if U == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	V = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = T
	if V == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dz = m.G36
	if bi == dz {
		dA = *(*int32)(unsafe.Add(a, uint32(k)+8))
		R = (dA ^ -1) & 1
		goto i
	}
	dB = m.G35
	if bi == dB {
		eA = *(*float64)(unsafe.Add(a, uint32(k)+8))
		R = base.F64_ne(eA, float64(0))
		goto i
	}
	dC = m.Env.PyObject_RichCompare(m, k, bh, int32(3))
	a = m.M
	bj = Fn3988(m, dC)
	a = m.M
	if bj < 0 {
		ag = k
		goto H
	}
	R = bj
	goto i
av:
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bq + 1
az:
	as = *(*int32)(unsafe.Add(a, uint32(r)+4))
	br = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < br {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = br + 1
aA:
	dJ = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	T = r
	f = as
	g = dJ
	goto aw
ay:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bF != 0 {
		goto aB
	}
	e = 0
aC:
	dO = m.G77
	s = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = m.G76
	if e == s {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(dP)))
	if e == j {
		goto m
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+84))
	if -1 < dR {
		goto J
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if dS&64 == 0 {
		goto J
	}
	if s == 0 {
		goto aD
	}
	K = 1
	if e == s {
		h = K
		goto b
	}
	if e == j {
		h = K
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if at != 0 {
		goto aE
	}
	au = e
aF:
	if au == 0 {
		goto aG
	}
	bG = *(*int32)(unsafe.Add(a, uint32(au)+128))
	if bG != s {
		au = bG
		goto aF
	}
	h = K
b:
	W = h
n:
	bP = W
aH:
	if bP == 0 {
		goto aI
	}
m:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bQ
	if X == bQ {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto o
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = T
	if Y == 0 {
		goto p
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bU {
		goto p
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bV
	if bV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto r
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b0 + 1
aJ:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	b2 = m.Env.PyObject_VectorcallMethod(m, dZ, b, int32(-2147483647), b1)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b3 {
		goto K
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b4
	if b4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	if b2 != 0 {
		goto aK
	}
	c = 426
	goto a
aB:
	dN = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	e = dN
	goto aC
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b2
	D = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cc + 1
aL:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	aD = m.Env.PyObject_VectorcallMethod(m, d1, b, int32(-2147483647), cd)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ce {
		goto L
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cf
	if cf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	if aD != 0 {
		goto aM
	}
	c = 427
	goto a
aI:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = T
	if Z == 0 {
		goto s
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	if f == 0 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aa = 423
	if g == 0 {
		c = aa
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		c = aa
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		c = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = aa
	goto a
J:
	dW = m.Env.PyErr_GivenExceptionMatches(m, e, s)
	a = m.M
	if dW != 0 {
		goto m
	}
	dX = m.Env.PyErr_GivenExceptionMatches(m, e, j)
	a = m.M
	bP = dX
	goto aH
aD:
	bK = 1
	if e == j {
		h = bK
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if az == 0 {
		goto aN
	}
	bL = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if 1 <= bL {
		goto aO
	}
	W = 0
	goto n
aG:
	dT = m.G14
	if s == dT {
		h = K
		goto b
	}
	ay = e
aP:
	if ay == 0 {
		goto aQ
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bJ != j {
		ay = bJ
		goto aP
	}
	h = K
	goto b
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if !(1 <= bH) {
		W = 0
		goto n
	}
	av = at + 16
	aw = bH + -1
aR:
	bI = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = base.B2i32(bI == s) | base.B2i32(bI == j)
	if ax != 0 {
		h = ax
		goto b
	}
	if aw != 0 {
		av = av + 4
		aw = aw + -1
		goto aR
	}
	h = ax
	goto b
aQ:
	dU = m.G14
	W = base.B2i32(j == dU)
	goto n
aN:
	aC = e
aS:
	if aC == 0 {
		goto aT
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	if bO != j {
		aC = bO
		goto aS
	}
	h = bK
	goto b
aO:
	aA = az + 16
	aB = bL + -1
aU:
	bM = *(*int32)(unsafe.Add(a, uint32(aA)))
	bN = base.B2i32(bM == j)
	if bM == j {
		h = bN
		goto b
	}
	if aB != 0 {
		aA = aA + 4
		aB = aB + -1
		goto aU
	}
	h = bN
	goto b
aT:
	dV = m.G14
	h = base.B2i32(j == dV)
	goto b
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aD
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cg {
		ch = aD
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = d2
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[270])))
	ac = m.Env.PyObject_VectorcallMethod(m, d4, b, int32(-2147483646), int32(0))
	a = m.M
	Fn3770(m, ab)
	a = m.M
	if ac == 0 {
		c = 428
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ci {
		goto M
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cj
	if cj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
M:
	p = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ck {
		ad = p
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ck + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ad = d5
aW:
	d6 = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[279])))
	d7 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if cm == 0 {
		goto aX
	}
	d8 = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, ad, cl)
	a = m.M
	E = d8
aY:
	if E == 0 {
		goto as
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eb
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	ed = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ed
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[272])))
	cn = m.Env.PyObject_VectorcallMethod(m, ef, b, int32(-2147483642), int32(0))
	a = m.M
	Fn3770(m, p)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < co {
		goto N
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cp
	if cp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	if cn != 0 {
		goto aZ
	}
	c = 429
	goto a
aX:
	d9 = m.Env.PyObject_GetAttr(m, ad, cl)
	a = m.M
	E = d9
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cn
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cq + 1
a0:
	cr = 0
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[273])))
	q = Fn3796(m, eh)
	a = m.M
	if q == 0 {
		cU = 0
		goto G
	}
	ei = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[274])))
	ej = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if ct == 0 {
		goto a1
	}
	ek = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, q, cs)
	a = m.M
	l = ek
a2:
	if l == 0 {
		cU = q
		goto G
	}
	cu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cu {
		goto O
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	if cv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	em = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[275])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	en = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if cx == 0 {
		goto a3
	}
	eo = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, aE, cw)
	a = m.M
	u = eo
a4:
	if u != 0 {
		goto a5
	}
	N = 0
	O = cr
	P = l
	goto d
a1:
	el = m.Env.PyObject_GetAttr(m, q, cs)
	a = m.M
	l = el
	goto a2
a3:
	ep = m.Env.PyObject_GetAttr(m, aE, cw)
	a = m.M
	u = ep
	goto a4
a5:
	eq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	er = m.G43
	if eq == er {
		goto a6
	}
	ae = 0
	F = l
	cC = -2147483646
	cD = b | 4
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	es = *(*int32)(unsafe.Add(a, uint32(d)+12))
	et = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = es
	eu = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[276])))
	if v == 0 {
		N = u
		O = ae
		P = F
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cE {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cE + 1
a8:
	L = m.Env.PyObject_Vectorcall(m, F, cD, cC, v)
	a = m.M
	Fn3770(m, ae)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cF {
		goto P
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cG
	if cG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto Q
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	cJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cJ {
		goto R
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cK
	if cK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	if L != 0 {
		goto a9
	}
	aH = 0
	N = aH
	O = aH
	P = aH
	goto d
a6:
	aF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cy {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cy + 1
ba:
	cz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cz {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cz + 1
bb:
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cA {
		goto S
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cB
	if cB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	ae = aG
	F = aF
	cC = 3
	cD = b
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	af = m.Env.PyObject_VectorcallMethod(m, ew, b, int32(-2147483646), int32(0))
	a = m.M
	Fn3770(m, t)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cL {
		goto T
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cM
	if cM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	if af == 0 {
		c = 430
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cN {
		goto U
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cO
	if cO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	ex = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cP = Fn3992(m, l0, ex, b+28)
	a = m.M
	if cP == 1 {
		goto bc
	}
	if cP == 0 {
		goto c
	}
	c = 432
	goto a
bc:
	Fn3831(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto u
}
func Fn4015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, c6, b, d, c7, c8, aK, c9, da, db, aL, dc, al, dd, G, aM int32
	var aN, de, df, dg, aO, aP, n, dh, aQ, di, aR, dj, dk, o, aS, aT int32
	var aU, dl, dm, am, an, aV, aW, aX, aY, H, z, aZ, a0, dn, Q, a1 int32
	var a2, a3, a4, a5, a6, do, a7, ao, dp, a8, dq, dr, i, I, ds, dt int32
	var du, dv, a9, ba, bb, bc, A, bd, be, dw, dx, k, bf, bg, dy, bh int32
	var bi, dz, dA, dB, dC, bj, R, bk, bl, bm, dD, dE, S, dF, dG, J int32
	var ap, bn, bo, dH, aq, r, dI, bp, ar, bq, as, br, dJ, T, f, g int32
	var B, bs, dK, dL, dM, bt, bu, bv, U, bw, bx, by, V, bz, bA, bB int32
	var bC, bD, bE, bF, dN, e, dO, s, dP, j, dQ, dR, dS, K, at, au int32
	var bG, bH, av, aw, bI, ax, dT, ay, bJ, dU, bK, az, bL, aA, aB, bM int32
	var bN, aC, bO, dV, h, W, dW, dX, bP, X, bQ, bR, bS, bT, Y, bU int32
	var bV, bW, bX, bY, bZ, C, b0, b1, dY, dZ, b2, b3, b4, b5, Z, b6 int32
	var b7, b8, b9, aa, ca, cb, D, cc, cd, d0, d1, aD, ce, cf, ab, cg int32
	var d2, ch, d3, d4, ac, ci, cj, p, ck, d5, ad, d6, cl, d7, cm, d8 int32
	var d9, E, ea, eb, ec, ed, ee, ef, cn, co, cp, t, cq, cr, eg, eh int32
	var q, ei, cs, ej, ct, ek, el, l, cu, cv, em, cw, aE, en, cx, eo int32
	var ep, u, eq, er, aF, aG, cy, cz, cA, cB, ae, F, cC, cD, es, et int32
	var eu, v, cE, L, cF, cG, cH, cI, cJ, cK, aH, ev, ew, af, cL, cM int32
	var cN, cO, ex, cP, ag, cQ, cR, aI, cS, cT, cU, N, O, P, cV, cW int32
	var cX, ah, ai, aj, ak, cY, cZ, w, x, y, c0, c1, c2, c3, c, ey int32
	var c4, ez, c5 int32
	var eA float64
	aJ = 0
	c6 = m.G0
	b = c6 - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c7 {
	case 0:
		goto V
	case 1:
		goto W
	default:
		c5 = aJ
	}
X:
	m.G0 = b + 32
	return c5
u:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c5 = ez
	goto X
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3821(m, l0)
	a = m.M
	goto u
a:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ey == 0 {
		goto c
	}
	c4 = m.G1
	Fn3993(m)
	a = m.M
	Fn3792(m, c4+44280, c, c4+969)
	a = m.M
	goto c
e:
	dh = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[260])))
	di = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if aR == 0 {
		goto Y
	}
	dj = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, n, aQ)
	a = m.M
	o = dj
Z:
	if o != 0 {
		goto aa
	}
	aS = 0
	ah = aS
	ai = n
	aj = 459
	ak = aS
ab:
	cY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cY {
		w = ah
		x = aj
		y = ak
		goto f
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cZ
	if cZ != 0 {
		w = ah
		x = aj
		y = ak
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	w = ah
	x = aj
	y = ak
f:
	if w == 0 {
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c0 {
		goto g
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c1
	if c1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	if y == 0 {
		c = x
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c2 {
		c = x
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c3
	if c3 != 0 {
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = x
	goto a
W:
	if l2 != 0 {
		goto ac
	}
	c = 472
	goto a
V:
	c8 = m.G5
	if l2 == c8 {
		goto ad
	}
	aK = 451
	if l2 == 0 {
		c = aK
		goto a
	}
	c9 = m.G1
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	m.Env.PyErr_SetString(m, db, c9+64609)
	a = m.M
	c = aK
	goto a
ad:
	aL = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[261])))
	al = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[262])))
	dd = *(*int32)(unsafe.Add(a, uint32(al)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dc, al, dd)
	a = m.M
	if G == 0 {
		goto ae
	}
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aM {
		n = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aM + 1
	n = G
	goto e
ae:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto v
	}
	de = m.G11
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, aN, df)
	a = m.M
	if dg != 0 {
		goto af
	}
	c = 459
	goto a
v:
	aO = Fn3813(m, al)
	a = m.M
	if aO != 0 {
		n = aO
		goto e
	}
	c = 459
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aP + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
Y:
	dk = m.Env.PyObject_GetAttr(m, n, aQ)
	a = m.M
	o = dk
	goto Z
aa:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dm = m.G43
	if dl == dm {
		goto ah
	}
	H = o
	z = 0
	aZ = b + 4
	a0 = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	dn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dn
	Q = Fn3797(m, H, aZ, a0)
	a = m.M
	if z == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	if Q != 0 {
		goto aj
	}
	c = 459
	goto a
ah:
	am = *(*int32)(unsafe.Add(a, uint32(o)+8))
	an = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aV {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aV + 1
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aW + 1
al:
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	H = am
	z = an
	aZ = b
	a0 = 2
	goto ai
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a5 {
		goto z
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a6
	if a6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	do = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[263])))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if a8 == 0 {
		goto am
	}
	dq = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, ao, a7)
	a = m.M
	i = dq
an:
	I = 460
	if i == 0 {
		c = I
		goto a
	}
	ds = m.G31
	if i == ds {
		goto A
	}
	dt = m.G30
	if i == dt {
		goto A
	}
	du = m.G5
	if i != du {
		goto ao
	}
A:
	dv = m.G31
	ba = base.B2i32(i == dv)
ap:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto B
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if ba == 0 {
		goto C
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bd + 1
aq:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	k = m.Env.PyObject_VectorcallMethod(m, dx, b, int32(-2147483647), be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		goto D
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	if bg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	if k == 0 {
		c = I
		goto a
	}
	dy = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[265])))
	if k != bh {
		goto ar
	}
	R = 0
i:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	if R == 0 {
		goto C
	}
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	S = 461
	dF = m.G25
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	J = Fn3797(m, dG, b+4, -2147483647)
	a = m.M
	if J == bm {
		c = S
		goto a
	}
	ap = 0
	Fn3842(m, J, ap, ap, ap)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bn {
		c = S
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		c = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = S
	goto a
am:
	dr = m.Env.PyObject_GetAttr(m, ao, a7)
	a = m.M
	i = dr
	goto an
d:
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cV {
		goto F
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cW
	if cW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	cX = 471
	if O == 0 {
		w = N
		x = cX
		y = P
		goto f
	}
	ah = N
	ai = O
	aj = cX
	ak = P
	goto ab
G:
	N = cU
	O = cr
	P = 0
	goto d
as:
	aI = 469
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		c = aI
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cT
	if cT != 0 {
		c = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = aI
	goto a
H:
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		c = I
		goto a
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	if cR != 0 {
		c = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	c = I
	goto a
ao:
	a9 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if a9 < 0 {
		ag = i
		goto H
	}
	ba = a9
	goto ap
C:
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aq = dH
at:
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	if r == 0 {
		goto au
	}
	dI = m.G5
	if r != dI {
		goto av
	}
au:
	bp = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bp != 0 {
		aq = bp
		goto at
	}
	ar = 0
	T = ar
	f = ar
	g = ar
aw:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bs + 1
ax:
	dK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dK
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	bt = m.Env.PyObject_VectorcallMethod(m, dM, b, int32(-2147483646), int32(0))
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	if bt == 0 {
		goto ay
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bt
	if U == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	V = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = T
	if V == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dz = m.G36
	if bi == dz {
		dA = *(*int32)(unsafe.Add(a, uint32(k)+8))
		R = (dA ^ -1) & 1
		goto i
	}
	dB = m.G35
	if bi == dB {
		eA = *(*float64)(unsafe.Add(a, uint32(k)+8))
		R = base.F64_ne(eA, float64(0))
		goto i
	}
	dC = m.Env.PyObject_RichCompare(m, k, bh, int32(3))
	a = m.M
	bj = Fn3988(m, dC)
	a = m.M
	if bj < 0 {
		ag = k
		goto H
	}
	R = bj
	goto i
av:
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bq + 1
az:
	as = *(*int32)(unsafe.Add(a, uint32(r)+4))
	br = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < br {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = br + 1
aA:
	dJ = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	T = r
	f = as
	g = dJ
	goto aw
ay:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bF != 0 {
		goto aB
	}
	e = 0
aC:
	dO = m.G77
	s = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = m.G76
	if e == s {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(dP)))
	if e == j {
		goto m
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+84))
	if -1 < dR {
		goto J
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if dS&64 == 0 {
		goto J
	}
	if s == 0 {
		goto aD
	}
	K = 1
	if e == s {
		h = K
		goto b
	}
	if e == j {
		h = K
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if at != 0 {
		goto aE
	}
	au = e
aF:
	if au == 0 {
		goto aG
	}
	bG = *(*int32)(unsafe.Add(a, uint32(au)+128))
	if bG != s {
		au = bG
		goto aF
	}
	h = K
b:
	W = h
n:
	bP = W
aH:
	if bP == 0 {
		goto aI
	}
m:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bQ
	if X == bQ {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto o
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = T
	if Y == 0 {
		goto p
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bU {
		goto p
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bV
	if bV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto r
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b0 + 1
aJ:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	b2 = m.Env.PyObject_VectorcallMethod(m, dZ, b, int32(-2147483647), b1)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b3 {
		goto K
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b4
	if b4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	if b2 != 0 {
		goto aK
	}
	c = 466
	goto a
aB:
	dN = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	e = dN
	goto aC
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b2
	D = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cc + 1
aL:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	aD = m.Env.PyObject_VectorcallMethod(m, d1, b, int32(-2147483647), cd)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ce {
		goto L
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cf
	if cf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	if aD != 0 {
		goto aM
	}
	c = 467
	goto a
aI:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = T
	if Z == 0 {
		goto s
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	if f == 0 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aa = 463
	if g == 0 {
		c = aa
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		c = aa
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		c = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = aa
	goto a
J:
	dW = m.Env.PyErr_GivenExceptionMatches(m, e, s)
	a = m.M
	if dW != 0 {
		goto m
	}
	dX = m.Env.PyErr_GivenExceptionMatches(m, e, j)
	a = m.M
	bP = dX
	goto aH
aD:
	bK = 1
	if e == j {
		h = bK
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if az == 0 {
		goto aN
	}
	bL = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if 1 <= bL {
		goto aO
	}
	W = 0
	goto n
aG:
	dT = m.G14
	if s == dT {
		h = K
		goto b
	}
	ay = e
aP:
	if ay == 0 {
		goto aQ
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bJ != j {
		ay = bJ
		goto aP
	}
	h = K
	goto b
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if !(1 <= bH) {
		W = 0
		goto n
	}
	av = at + 16
	aw = bH + -1
aR:
	bI = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = base.B2i32(bI == s) | base.B2i32(bI == j)
	if ax != 0 {
		h = ax
		goto b
	}
	if aw != 0 {
		av = av + 4
		aw = aw + -1
		goto aR
	}
	h = ax
	goto b
aQ:
	dU = m.G14
	W = base.B2i32(j == dU)
	goto n
aN:
	aC = e
aS:
	if aC == 0 {
		goto aT
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	if bO != j {
		aC = bO
		goto aS
	}
	h = bK
	goto b
aO:
	aA = az + 16
	aB = bL + -1
aU:
	bM = *(*int32)(unsafe.Add(a, uint32(aA)))
	bN = base.B2i32(bM == j)
	if bM == j {
		h = bN
		goto b
	}
	if aB != 0 {
		aA = aA + 4
		aB = aB + -1
		goto aU
	}
	h = bN
	goto b
aT:
	dV = m.G14
	h = base.B2i32(j == dV)
	goto b
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aD
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cg {
		ch = aD
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = d2
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[270])))
	ac = m.Env.PyObject_VectorcallMethod(m, d4, b, int32(-2147483646), int32(0))
	a = m.M
	Fn3770(m, ab)
	a = m.M
	if ac == 0 {
		c = 468
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ci {
		goto M
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cj
	if cj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
M:
	p = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ck {
		ad = p
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ck + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ad = d5
aW:
	d6 = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[281])))
	d7 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if cm == 0 {
		goto aX
	}
	d8 = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, ad, cl)
	a = m.M
	E = d8
aY:
	if E == 0 {
		goto as
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eb
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	ed = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ed
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[272])))
	cn = m.Env.PyObject_VectorcallMethod(m, ef, b, int32(-2147483642), int32(0))
	a = m.M
	Fn3770(m, p)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < co {
		goto N
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cp
	if cp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	if cn != 0 {
		goto aZ
	}
	c = 469
	goto a
aX:
	d9 = m.Env.PyObject_GetAttr(m, ad, cl)
	a = m.M
	E = d9
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cn
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cq + 1
a0:
	cr = 0
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[273])))
	q = Fn3796(m, eh)
	a = m.M
	if q == 0 {
		cU = 0
		goto G
	}
	ei = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[274])))
	ej = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if ct == 0 {
		goto a1
	}
	ek = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, q, cs)
	a = m.M
	l = ek
a2:
	if l == 0 {
		cU = q
		goto G
	}
	cu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cu {
		goto O
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	if cv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	em = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[275])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	en = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if cx == 0 {
		goto a3
	}
	eo = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, aE, cw)
	a = m.M
	u = eo
a4:
	if u != 0 {
		goto a5
	}
	N = 0
	O = cr
	P = l
	goto d
a1:
	el = m.Env.PyObject_GetAttr(m, q, cs)
	a = m.M
	l = el
	goto a2
a3:
	ep = m.Env.PyObject_GetAttr(m, aE, cw)
	a = m.M
	u = ep
	goto a4
a5:
	eq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	er = m.G43
	if eq == er {
		goto a6
	}
	ae = 0
	F = l
	cC = -2147483646
	cD = b | 4
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	es = *(*int32)(unsafe.Add(a, uint32(d)+12))
	et = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = es
	eu = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[276])))
	if v == 0 {
		N = u
		O = ae
		P = F
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cE {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cE + 1
a8:
	L = m.Env.PyObject_Vectorcall(m, F, cD, cC, v)
	a = m.M
	Fn3770(m, ae)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cF {
		goto P
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cG
	if cG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto Q
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	cJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cJ {
		goto R
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cK
	if cK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	if L != 0 {
		goto a9
	}
	aH = 0
	N = aH
	O = aH
	P = aH
	goto d
a6:
	aF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cy {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cy + 1
ba:
	cz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cz {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cz + 1
bb:
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cA {
		goto S
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cB
	if cB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	ae = aG
	F = aF
	cC = 3
	cD = b
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	af = m.Env.PyObject_VectorcallMethod(m, ew, b, int32(-2147483646), int32(0))
	a = m.M
	Fn3770(m, t)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cL {
		goto T
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cM
	if cM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	if af == 0 {
		c = 470
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cN {
		goto U
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cO
	if cO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	ex = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cP = Fn3992(m, l0, ex, b+28)
	a = m.M
	if cP == 1 {
		goto bc
	}
	if cP == 0 {
		goto c
	}
	c = 472
	goto a
bc:
	Fn3831(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto u
}
func Fn4016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dn, b, ax, do, V, a9, ay, ba, az, bb, aA, bc, aB, bd, dp, dq int32
	var aC, be, aD, bf, aE, bg, aF, bh, W, dr, ds, dt, du, dv, bi, bj int32
	var aG, bk, aH, dw, bl, bm, aI, z, A, dx, dy, dz, dA, bn, bo, dB int32
	var u, c, r, bp, bq, dC, dD, p, br, bs, bt, bu, dE, dF, dG, dH int32
	var aJ, bv, bw, bx, by, bz, bA, bB, l, dI, aK, v, dJ, bC, aL, bD int32
	var aM, bE, dK, f, s, g, bF, dL, dM, t, bG, bH, bI, dN, dO, bJ int32
	var I, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, X, J, dP, d int32
	var dQ, w, dR, n, dS, dT, dU, K, aN, aO, bV, bW, aP, aQ, bX, aR int32
	var dV, aS, bY, dW, bZ, aT, b0, aU, aV, b1, b2, aW, b3, dX, j, Y int32
	var dY, dZ, d0, d1, Z, b4, x, b5, b6, b7, d2, b8, d3, b9, aa, ca int32
	var cb, cc, cd, d4, ce, d5, cf, d6, d7, d8, e, d9, y, ea, o, eb int32
	var ec, ed, L, aX, aY, cg, ch, aZ, a0, ci, a1, ee, a2, cj, ef, ck int32
	var a3, cl, a4, a5, cm, cn, a6, co, eg, k, ab, eh, ei, cp, cq, cr int32
	var B, ac, ad, ej, ek, ae, cs, ct, cu, cv, af, N, ag, ah, ai, cw int32
	var cx, el, em, en, cy, h, cz, cA, eo, ep, aj, cB, cC, cD, cE, cF int32
	var cG, eq, cH, cI, cJ, er, ak, cK, cL, es, et, eu, ev, ew, ex, a7 int32
	var O, P, Q, R, S, a8, C, D, cM, al, cN, cO, cP, cQ, cR, cS int32
	var E, q, F, am, cT, cU, cV, cW, an, cX, cY, cZ, c0, c1, c2, G int32
	var H, c3, c4, i, ao, c5, c6, ap, c7, c8, aq, c9, da, ar, db, dc int32
	var T, as, ey, ez, eA, at, dd, de, au, df, dg, av, dh, di, aw, dj int32
	var dk, dl, U int32
	var dm, eB, eC int64
	_, _, _ = dt, ek, eA
	dn = m.G0
	b = dn - 160
	m.G0 = b
	dm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dm
	ax = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = do
	eB = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eC
	if l3 == 0 {
		goto H
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto g
	}
	if V == 0 {
		goto H
	}
	a9 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 44219
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 24710
	dr = m.G10
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, W+98279, b)
	a = m.M
h:
	au = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if au == 0 {
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < df {
		goto l
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dg
	if dg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av == 0 {
		goto m
	}
	dh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dh {
		goto m
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = di
	if di != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw == 0 {
		goto n
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dj {
		goto n
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dk
	if dk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	dl = m.G1
	Fn3792(m, dl+44173, 474, dl+969)
	a = m.M
	U = 0
i:
	m.G0 = b + 160
	return U
g:
	at = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if at == 0 {
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dd {
		goto h
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = de
	if de != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 44219
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 24710
	ey = m.G10
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, as+98279, b+32)
	a = m.M
	goto g
af:
	T = A + 2
	goto d
ag:
	T = A + 3
	goto d
j:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
ah:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	p = m.Env.PyObject_VectorcallMethod(m, dD, b+64, int32(-2147483647), bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = p
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto L
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bt
	bu = 478
	if p != 0 {
		goto ai
	}
	E = 0
	q = bt
	F = bu
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am == 0 {
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cT {
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cU
	if cU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	if q == 0 {
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cV {
		goto p
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cW
	if cW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if an == 0 {
		goto q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cX {
		goto q
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cY
	if cY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	cZ = m.G1
	Fn3792(m, cZ+44173, F, cZ+969)
	a = m.M
	G = 0
	H = E
M:
	if H == 0 {
		i = G
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c3 {
		i = G
		goto c
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c4
	if c4 != 0 {
		i = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	i = G
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ao == 0 {
		goto r
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c5 {
		goto r
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c6
	if c6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ap == 0 {
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c7 {
		goto s
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c8
	if c8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aq == 0 {
		goto t
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c9 {
		goto t
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = da
	if da != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
t:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar == 0 {
		U = i
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < db {
		U = i
		goto i
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dc
	if dc != 0 {
		U = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	U = i
	goto i
N:
	bi = 0
	bj = (bi - l2) & 3
	if bj == bi {
		aI = l2
		goto aj
	}
	aG = b + 96 + l2<<2
	bk = bj
	aH = l2
ak:
	dw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dw == 0 {
		T = aH
		goto d
	}
	bl = aH + 1
	bm = bk + -1
	if bm != 0 {
		aG = aG + 4
		bk = bm
		aH = bl
		goto ak
	}
	aI = bl
aj:
	if uint32(l2+-1) < 3 {
		goto j
	}
	z = b + 96 + aI<<2
	A = aI
al:
	dx = *(*int32)(unsafe.Add(a, uint32(z)))
	if dx == 0 {
		T = A
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if dy != 0 {
		goto am
	}
	T = A + 1
	goto d
ac:
	du = m.G1
	dv = Fn3958(m, l3, a9, b+64, b+96, l2, V, du+44219)
	a = m.M
	if dv < 0 {
		goto g
	}
	goto N
H:
	if l2 != 4 {
		goto ae
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < be {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = be + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bf {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bf + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bg {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bg + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bh {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bh + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	goto j
I:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bd {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bd + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	dp = m.G1
	dq = Fn3958(m, l3, a9, b+64, b+96, l2, V, dp+44219)
	a = m.M
	if dq < 0 {
		goto g
	}
	if 3 < uint32(l2) {
		goto j
	}
	goto N
J:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bc {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bc + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	goto I
K:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bb + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	goto J
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ba {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ba + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	goto K
am:
	dz = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if dz == 0 {
		goto af
	}
	dA = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if dA == 0 {
		goto ag
	}
	bn = 4
	bo = A + bn
	if bo != bn {
		z = z + 16
		A = bo
		goto al
	}
	goto j
f:
	c0 = m.G5
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < c1 {
		G = c0
		H = t
		goto M
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = c1 + 1
	G = c2
	H = t
	goto M
ai:
	dE = m.G31
	if p == dE {
		goto O
	}
	dF = m.G30
	if p == dF {
		goto O
	}
	dG = m.G5
	if p != dG {
		goto av
	}
O:
	dH = m.G31
	bw = base.B2i32(p == dH)
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bx {
		goto P
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	if bw == 0 {
		goto ax
	}
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		i = bz
		goto c
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	i = bB
	goto c
av:
	aJ = 0
	bv = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if bv < aJ {
		E = aJ
		q = aJ
		F = bu
		goto e
	}
	bw = bv
	goto aw
ax:
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(l)+92))
	aK = dI
ay:
	v = *(*int32)(unsafe.Add(a, uint32(aK)))
	if v == 0 {
		goto az
	}
	dJ = m.G5
	if v != dJ {
		goto aA
	}
az:
	bC = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if bC != 0 {
		aK = bC
		goto ay
	}
	aL = 0
	f = aL
	s = aL
	g = aL
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bF + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dB
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	t = m.Env.PyObject_VectorcallMethod(m, dM, b+64, int32(-2147483646), int32(0))
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	if t == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bI + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bJ = 0
	I = m.Env.PyObject_VectorcallMethod(m, dO, b+64, int32(-2147483646), bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto R
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if I != 0 {
		goto aF
	}
	C = bJ
	D = 489
S:
	cM = *(*int32)(unsafe.Add(a, uint32(l)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = s
	if al == 0 {
		goto u
	}
	cN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cN {
		goto u
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cO
	if cO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
u:
	if f == 0 {
		goto v
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cP {
		goto v
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cQ
	if cQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if g == 0 {
		E = t
		q = C
		F = D
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cR {
		E = t
		q = C
		F = D
		goto e
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	if cS != 0 {
		E = t
		q = C
		F = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	E = t
	q = C
	F = D
	goto e
aA:
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bD + 1
aG:
	aM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bE {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bE + 1
aH:
	dK = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	f = aM
	s = v
	g = dK
	goto aB
aD:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	J = *(*int32)(unsafe.Add(a, uint32(l)+88))
	if J == X {
		d = X
		goto aI
	}
	dP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d = dP
aI:
	dQ = m.G77
	w = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = m.G76
	if d == w {
		x = J
		goto w
	}
	n = *(*int32)(unsafe.Add(a, uint32(dR)))
	if d == n {
		x = J
		goto w
	}
	dS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+84))
	if -1 < dT {
		goto T
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if dU&64 == 0 {
		goto T
	}
	if w == 0 {
		goto aJ
	}
	K = 1
	if d == w {
		j = K
		goto a
	}
	if d == n {
		j = K
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aN != 0 {
		goto aK
	}
	aO = d
aL:
	if aO == 0 {
		goto aM
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aO)+128))
	if bV != w {
		aO = bV
		goto aL
	}
	j = K
a:
	Y = j
x:
	Z = J
	b4 = Y
aN:
	if b4 == 0 {
		goto aO
	}
	x = Z
w:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = b5
	if x == b5 {
		goto y
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b6 {
		goto y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	d2 = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < b8 {
		goto aP
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = b8 + 1
aP:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = s
	if aa == 0 {
		goto z
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ca {
		goto z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cb
	if cb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto A
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	d4 = m.G5
	if g == 0 {
		i = d4
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	d5 = m.G5
	if 1073741823 < ce {
		i = d5
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	d6 = m.G5
	if cf != 0 {
		i = d6
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d7 = m.G5
	i = d7
	goto c
aF:
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bM {
		goto U
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bN
	if bN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
U:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bO
	if f == bO {
		goto B
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto B
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if s == 0 {
		goto C
	}
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto C
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	if bS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if g == 0 {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bT {
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	if bU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto f
aO:
	if Z != 0 {
		goto aQ
	}
	e = 0
aR:
	d9 = m.G64
	y = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = m.G65
	if e == y {
		goto D
	}
	o = *(*int32)(unsafe.Add(a, uint32(ea)))
	if e == o {
		goto D
	}
	eb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+84))
	if -1 < ec {
		goto V
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ed&64 == 0 {
		goto V
	}
	if y == 0 {
		goto aS
	}
	L = 1
	if e == y {
		k = L
		goto b
	}
	if e == o {
		k = L
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aX != 0 {
		goto aT
	}
	aY = e
aU:
	if aY == 0 {
		goto aV
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aY)+128))
	if cg != y {
		aY = cg
		goto aU
	}
	k = L
b:
	ab = k
E:
	cp = ab
aW:
	if cp == 0 {
		goto aX
	}
D:
	cq = m.G1
	Fn3792(m, cq+44173, 481, cq+969)
	a = m.M
	Fn3793(m, l, b+156, b+152, b+148)
	a = m.M
	cr = m.Env.PyThreadState_Get(m)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ad == 0 {
		goto W
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if ej == B {
		goto W
	}
	ek = m.Env.PyException_SetTraceback(m, ad, B)
	a = m.M
W:
	ae = *(*int32)(unsafe.Add(a, uint32(cr)+88))
	*(*int32)(unsafe.Add(a, uint32(cr)+88)) = ad
	if ae == 0 {
		goto F
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cs {
		goto F
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ct
	if ct != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
F:
	if ac == 0 {
		goto G
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cu {
		goto G
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cv
	if cv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
G:
	af = 485
	N = 0
	ag = b + 148
	ah = b + 152
	ai = b + 156
	if B == N {
		O = N
		P = ag
		Q = af
		R = ah
		S = ai
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cw {
		O = N
		P = ag
		Q = af
		R = ah
		S = ai
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cx
	if cx != 0 {
		O = N
		P = ag
		Q = af
		R = ah
		S = ai
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	O = N
	P = ag
	Q = af
	R = ah
	S = ai
k:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = a8
	*(*int32)(unsafe.Add(a, uint32(S))) = a8
	*(*int32)(unsafe.Add(a, uint32(P))) = a8
	C = O
	D = Q
	goto S
T:
	dY = m.Env.PyErr_GivenExceptionMatches(m, d, w)
	a = m.M
	if dY == 0 {
		goto aY
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+88))
	x = dZ
	goto w
aJ:
	bZ = 1
	if d == n {
		j = bZ
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aT == 0 {
		goto aZ
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if 1 <= b0 {
		goto a0
	}
	Y = 0
	goto x
aM:
	dV = m.G14
	if w == dV {
		j = K
		goto a
	}
	aS = d
a1:
	if aS == 0 {
		goto a2
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if bY != n {
		aS = bY
		goto a1
	}
	j = K
	goto a
aK:
	bW = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if !(1 <= bW) {
		Y = 0
		goto x
	}
	aP = aN + 16
	aQ = bW + -1
a3:
	bX = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = base.B2i32(bX == w) | base.B2i32(bX == n)
	if aR != 0 {
		j = aR
		goto a
	}
	if aQ != 0 {
		aP = aP + 4
		aQ = aQ + -1
		goto a3
	}
	j = aR
	goto a
a2:
	dW = m.G14
	Y = base.B2i32(n == dW)
	goto x
aZ:
	aW = d
a4:
	if aW == 0 {
		goto a5
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aW)+128))
	if b3 != n {
		aW = b3
		goto a4
	}
	j = bZ
	goto a
a0:
	aU = aT + 16
	aV = b0 + -1
a6:
	b1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	b2 = base.B2i32(b1 == n)
	if b1 == n {
		j = b2
		goto a
	}
	if aV != 0 {
		aU = aU + 4
		aV = aV + -1
		goto a6
	}
	j = b2
	goto a
a5:
	dX = m.G14
	j = base.B2i32(n == dX)
	goto a
aY:
	d0 = m.Env.PyErr_GivenExceptionMatches(m, d, n)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+88))
	Z = d1
	b4 = d0
	goto aN
aQ:
	d8 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	e = d8
	goto aR
aX:
	el = m.G71
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = Fn3791(m, l, em)
	a = m.M
	if en != 0 {
		goto a7
	}
	C = 0
	D = 481
	goto S
V:
	eh = m.Env.PyErr_GivenExceptionMatches(m, e, y)
	a = m.M
	if eh != 0 {
		goto D
	}
	ei = m.Env.PyErr_GivenExceptionMatches(m, e, o)
	a = m.M
	cp = ei
	goto aW
aS:
	ck = 1
	if e == o {
		k = ck
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a3 == 0 {
		goto a8
	}
	cl = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if 1 <= cl {
		goto a9
	}
	ab = 0
	goto E
aV:
	ee = m.G14
	if y == ee {
		k = L
		goto b
	}
	a2 = e
ba:
	if a2 == 0 {
		goto bb
	}
	cj = *(*int32)(unsafe.Add(a, uint32(a2)+128))
	if cj != o {
		a2 = cj
		goto ba
	}
	k = L
	goto b
aT:
	ch = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if !(1 <= ch) {
		ab = 0
		goto E
	}
	aZ = aX + 16
	a0 = ch + -1
bc:
	ci = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = base.B2i32(ci == y) | base.B2i32(ci == o)
	if a1 != 0 {
		k = a1
		goto b
	}
	if a0 != 0 {
		aZ = aZ + 4
		a0 = a0 + -1
		goto bc
	}
	k = a1
	goto b
bb:
	ef = m.G14
	ab = base.B2i32(o == ef)
	goto E
a8:
	a6 = e
bd:
	if a6 == 0 {
		goto be
	}
	co = *(*int32)(unsafe.Add(a, uint32(a6)+128))
	if co != o {
		a6 = co
		goto bd
	}
	k = ck
	goto b
a9:
	a4 = a3 + 16
	a5 = cl + -1
bf:
	cm = *(*int32)(unsafe.Add(a, uint32(a4)))
	cn = base.B2i32(cm == o)
	if cm == o {
		k = cn
		goto b
	}
	if a5 != 0 {
		a4 = a4 + 4
		a5 = a5 + -1
		goto bf
	}
	k = cn
	goto b
be:
	eg = m.G14
	k = base.B2i32(o == eg)
	goto b
a7:
	cy = m.G1
	Fn3792(m, cy+44173, 481, cy+969)
	a = m.M
	Fn3793(m, l, b+148, b+152, b+156)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cz + 1
bg:
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cA {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cA + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, ep, b+64, int32(-2147483646), int32(0))
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto X
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	if cC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	if aj == 0 {
		goto bi
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cD {
		goto Y
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cE
	if cE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Y:
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		goto Z
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn3770(m, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cH {
		goto aa
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cI
	if cI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cJ
	er = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn3770(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cJ
	Fn3794(m, l, f, s, g)
	a = m.M
	goto f
bi:
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	Fn3987(m, ak, b+132, b+128, b+124)
	a = m.M
	Fn3793(m, ak, b+144, b+140, b+136)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cK {
		goto ab
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cL
	if cL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	es = *(*int32)(unsafe.Add(a, uint32(b)+132))
	et = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3794(m, ak, es, et, eu)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn3838(m, ak, ev, ew, ex)
	a = m.M
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	O = h
	P = b + 124
	Q = 487
	R = b + 128
	S = b + 132
	goto k
}
func Fn4030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, c6, b, d, c7, c8, aK, c9, da, db, aL, dc, al, dd, G, aM int32
	var aN, de, df, dg, aO, aP, n, dh, aQ, di, aR, dj, dk, o, aS, aT int32
	var aU, dl, dm, am, an, aV, aW, aX, aY, H, z, aZ, a0, dn, Q, a1 int32
	var a2, a3, a4, a5, a6, do, a7, ao, dp, a8, dq, dr, i, I, ds, dt int32
	var du, dv, a9, ba, bb, bc, A, bd, be, dw, dx, k, bf, bg, dy, bh int32
	var bi, dz, dA, dB, dC, bj, R, bk, bl, bm, dD, dE, S, dF, dG, J int32
	var ap, bn, bo, dH, aq, r, dI, bp, ar, bq, as, br, dJ, T, f, g int32
	var B, bs, dK, dL, bt, bu, bv, U, bw, bx, by, V, bz, bA, bB, bC int32
	var bD, bE, bF, dM, e, dN, s, dO, j, dP, dQ, dR, K, at, au, bG int32
	var bH, av, aw, bI, ax, dS, ay, bJ, dT, bK, az, bL, aA, aB, bM, bN int32
	var aC, bO, dU, h, W, dV, dW, bP, X, bQ, bR, bS, bT, Y, bU, bV int32
	var bW, bX, bY, bZ, C, b0, b1, dX, dY, b2, b3, b4, b5, Z, b6, b7 int32
	var b8, b9, aa, ca, cb, D, cc, cd, dZ, d0, aD, ce, cf, ab, cg, d1 int32
	var ch, d2, d3, ac, ci, cj, p, ck, d4, ad, d5, cl, d6, cm, d7, d8 int32
	var E, d9, ea, eb, ec, ed, ee, ef, cn, co, cp, t, cq, cr, eg, eh int32
	var q, ei, cs, ej, ct, ek, el, l, cu, cv, em, cw, aE, en, cx, eo int32
	var ep, u, eq, er, aF, aG, cy, cz, cA, cB, ae, F, cC, cD, es, et int32
	var eu, v, cE, L, cF, cG, cH, cI, cJ, cK, aH, ev, ew, af, cL, cM int32
	var cN, cO, ex, cP, ag, cQ, cR, aI, cS, cT, cU, N, O, P, cV, cW int32
	var cX, ah, ai, aj, ak, cY, cZ, w, x, y, c0, c1, c2, c3, c, ey int32
	var c4, ez, c5 int32
	var eA float64
	var eB int64
	aJ = 0
	c6 = m.G0
	b = c6 - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c7 {
	case 0:
		goto V
	case 1:
		goto W
	default:
		c5 = aJ
	}
X:
	m.G0 = b + 32
	return c5
u:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c5 = ez
	goto X
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3821(m, l0)
	a = m.M
	goto u
a:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ey == 0 {
		goto c
	}
	c4 = m.G1
	Fn3993(m)
	a = m.M
	Fn3792(m, c4+39037, c, c4+969)
	a = m.M
	goto c
e:
	dh = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[260])))
	di = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if aR == 0 {
		goto Y
	}
	dj = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, n, aQ)
	a = m.M
	o = dj
Z:
	if o != 0 {
		goto aa
	}
	aS = 0
	ah = aS
	ai = n
	aj = 593
	ak = aS
ab:
	cY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cY {
		w = ah
		x = aj
		y = ak
		goto f
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cZ
	if cZ != 0 {
		w = ah
		x = aj
		y = ak
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	w = ah
	x = aj
	y = ak
f:
	if w == 0 {
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c0 {
		goto g
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c1
	if c1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	if y == 0 {
		c = x
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c2 {
		c = x
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c3
	if c3 != 0 {
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = x
	goto a
W:
	if l2 != 0 {
		goto ac
	}
	c = 609
	goto a
V:
	c8 = m.G5
	if l2 == c8 {
		goto ad
	}
	aK = 587
	if l2 == 0 {
		c = aK
		goto a
	}
	c9 = m.G1
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	m.Env.PyErr_SetString(m, db, c9+64609)
	a = m.M
	c = aK
	goto a
ad:
	aL = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[261])))
	al = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[262])))
	dd = *(*int32)(unsafe.Add(a, uint32(al)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dc, al, dd)
	a = m.M
	if G == 0 {
		goto ae
	}
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aM {
		n = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aM + 1
	n = G
	goto e
ae:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto v
	}
	de = m.G11
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, aN, df)
	a = m.M
	if dg != 0 {
		goto af
	}
	c = 593
	goto a
v:
	aO = Fn3813(m, al)
	a = m.M
	if aO != 0 {
		n = aO
		goto e
	}
	c = 593
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aP + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
Y:
	dk = m.Env.PyObject_GetAttr(m, n, aQ)
	a = m.M
	o = dk
	goto Z
aa:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dm = m.G43
	if dl == dm {
		goto ah
	}
	H = o
	z = 0
	aZ = b + 4
	a0 = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	dn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dn
	Q = Fn3797(m, H, aZ, a0)
	a = m.M
	if z == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	if Q != 0 {
		goto aj
	}
	c = 593
	goto a
ah:
	am = *(*int32)(unsafe.Add(a, uint32(o)+8))
	an = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aV {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aV + 1
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aW + 1
al:
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	H = am
	z = an
	aZ = b
	a0 = 2
	goto ai
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a5 {
		goto z
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a6
	if a6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	do = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[263])))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dp = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if a8 == 0 {
		goto am
	}
	dq = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, ao, a7)
	a = m.M
	i = dq
an:
	I = 594
	if i == 0 {
		c = I
		goto a
	}
	ds = m.G31
	if i == ds {
		goto A
	}
	dt = m.G30
	if i == dt {
		goto A
	}
	du = m.G5
	if i != du {
		goto ao
	}
A:
	dv = m.G31
	ba = base.B2i32(i == dv)
ap:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto B
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if ba == 0 {
		goto C
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bd + 1
aq:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	k = m.Env.PyObject_VectorcallMethod(m, dx, b, int32(-2147483647), be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		goto D
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	if bg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	if k == 0 {
		c = I
		goto a
	}
	dy = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[265])))
	if k != bh {
		goto ar
	}
	R = 0
i:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	if R == 0 {
		goto C
	}
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	S = 595
	dF = m.G25
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	J = Fn3797(m, dG, b+4, -2147483647)
	a = m.M
	if J == bm {
		c = S
		goto a
	}
	ap = 0
	Fn3842(m, J, ap, ap, ap)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bn {
		c = S
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		c = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = S
	goto a
am:
	dr = m.Env.PyObject_GetAttr(m, ao, a7)
	a = m.M
	i = dr
	goto an
d:
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cV {
		goto F
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cW
	if cW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	cX = 608
	if O == 0 {
		w = N
		x = cX
		y = P
		goto f
	}
	ah = N
	ai = O
	aj = cX
	ak = P
	goto ab
G:
	N = cU
	O = cr
	P = 0
	goto d
as:
	aI = 605
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		c = aI
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cT
	if cT != 0 {
		c = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = aI
	goto a
H:
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		c = I
		goto a
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	if cR != 0 {
		c = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	c = I
	goto a
ao:
	a9 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if a9 < 0 {
		ag = i
		goto H
	}
	ba = a9
	goto ap
C:
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aq = dH
at:
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	if r == 0 {
		goto au
	}
	dI = m.G5
	if r != dI {
		goto av
	}
au:
	bp = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bp != 0 {
		aq = bp
		goto at
	}
	ar = 0
	T = ar
	f = ar
	g = ar
aw:
	B = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bs + 1
ax:
	eB = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(eB, int64(32))
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	bt = m.Env.PyObject_VectorcallMethod(m, dL, b, int32(-2147483645), int32(0))
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	if bt == 0 {
		goto ay
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bt
	if U == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	V = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = T
	if V == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dz = m.G36
	if bi == dz {
		dA = *(*int32)(unsafe.Add(a, uint32(k)+8))
		R = (dA ^ -1) & 1
		goto i
	}
	dB = m.G35
	if bi == dB {
		eA = *(*float64)(unsafe.Add(a, uint32(k)+8))
		R = base.F64_ne(eA, float64(0))
		goto i
	}
	dC = m.Env.PyObject_RichCompare(m, k, bh, int32(3))
	a = m.M
	bj = Fn3988(m, dC)
	a = m.M
	if bj < 0 {
		ag = k
		goto H
	}
	R = bj
	goto i
av:
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bq + 1
az:
	as = *(*int32)(unsafe.Add(a, uint32(r)+4))
	br = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < br {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = br + 1
aA:
	dJ = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	T = r
	f = as
	g = dJ
	goto aw
ay:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bF != 0 {
		goto aB
	}
	e = 0
aC:
	dN = m.G77
	s = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = m.G76
	if e == s {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(dO)))
	if e == j {
		goto m
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+84))
	if -1 < dQ {
		goto J
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if dR&64 == 0 {
		goto J
	}
	if s == 0 {
		goto aD
	}
	K = 1
	if e == s {
		h = K
		goto b
	}
	if e == j {
		h = K
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if at != 0 {
		goto aE
	}
	au = e
aF:
	if au == 0 {
		goto aG
	}
	bG = *(*int32)(unsafe.Add(a, uint32(au)+128))
	if bG != s {
		au = bG
		goto aF
	}
	h = K
b:
	W = h
n:
	bP = W
aH:
	if bP == 0 {
		goto aI
	}
m:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bQ
	if X == bQ {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto o
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = T
	if Y == 0 {
		goto p
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bU {
		goto p
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bV
	if bV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto r
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b0 + 1
aJ:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	b2 = m.Env.PyObject_VectorcallMethod(m, dY, b, int32(-2147483647), b1)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b3 {
		goto K
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b4
	if b4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	if b2 != 0 {
		goto aK
	}
	c = 601
	goto a
aB:
	dM = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	e = dM
	goto aC
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b2
	D = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cc + 1
aL:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	aD = m.Env.PyObject_VectorcallMethod(m, d0, b, int32(-2147483647), cd)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ce {
		goto L
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cf
	if cf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	if aD != 0 {
		goto aM
	}
	c = 602
	goto a
aI:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = T
	if Z == 0 {
		goto s
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	if f == 0 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aa = 597
	if g == 0 {
		c = aa
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		c = aa
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		c = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = aa
	goto a
J:
	dV = m.Env.PyErr_GivenExceptionMatches(m, e, s)
	a = m.M
	if dV != 0 {
		goto m
	}
	dW = m.Env.PyErr_GivenExceptionMatches(m, e, j)
	a = m.M
	bP = dW
	goto aH
aD:
	bK = 1
	if e == j {
		h = bK
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if az == 0 {
		goto aN
	}
	bL = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if 1 <= bL {
		goto aO
	}
	W = 0
	goto n
aG:
	dS = m.G14
	if s == dS {
		h = K
		goto b
	}
	ay = e
aP:
	if ay == 0 {
		goto aQ
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bJ != j {
		ay = bJ
		goto aP
	}
	h = K
	goto b
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if !(1 <= bH) {
		W = 0
		goto n
	}
	av = at + 16
	aw = bH + -1
aR:
	bI = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = base.B2i32(bI == s) | base.B2i32(bI == j)
	if ax != 0 {
		h = ax
		goto b
	}
	if aw != 0 {
		av = av + 4
		aw = aw + -1
		goto aR
	}
	h = ax
	goto b
aQ:
	dT = m.G14
	W = base.B2i32(j == dT)
	goto n
aN:
	aC = e
aS:
	if aC == 0 {
		goto aT
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	if bO != j {
		aC = bO
		goto aS
	}
	h = bK
	goto b
aO:
	aA = az + 16
	aB = bL + -1
aU:
	bM = *(*int32)(unsafe.Add(a, uint32(aA)))
	bN = base.B2i32(bM == j)
	if bM == j {
		h = bN
		goto b
	}
	if aB != 0 {
		aA = aA + 4
		aB = aB + -1
		goto aU
	}
	h = bN
	goto b
aT:
	dU = m.G14
	h = base.B2i32(j == dU)
	goto b
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aD
	ab = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cg {
		ch = aD
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ch = d1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[270])))
	ac = m.Env.PyObject_VectorcallMethod(m, d3, b, int32(-2147483646), int32(0))
	a = m.M
	Fn3770(m, ab)
	a = m.M
	if ac == 0 {
		c = 603
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ci {
		goto M
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cj
	if cj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
M:
	p = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ck {
		ad = p
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ck + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ad = d4
aW:
	d5 = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[289])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if cm == 0 {
		goto aX
	}
	d7 = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, ad, cl)
	a = m.M
	E = d7
aY:
	if E == 0 {
		goto as
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ec
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	ed = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ed
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[290])))
	cn = m.Env.PyObject_VectorcallMethod(m, ef, b, int32(-2147483641), int32(0))
	a = m.M
	Fn3770(m, p)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < co {
		goto N
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cp
	if cp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	if cn != 0 {
		goto aZ
	}
	c = 605
	goto a
aX:
	d8 = m.Env.PyObject_GetAttr(m, ad, cl)
	a = m.M
	E = d8
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cn
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cq + 1
a0:
	cr = 0
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[273])))
	q = Fn3796(m, eh)
	a = m.M
	if q == 0 {
		cU = 0
		goto G
	}
	ei = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[274])))
	ej = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if ct == 0 {
		goto a1
	}
	ek = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, q, cs)
	a = m.M
	l = ek
a2:
	if l == 0 {
		cU = q
		goto G
	}
	cu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cu {
		goto O
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	if cv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	em = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[291])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+28))
	en = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if cx == 0 {
		goto a3
	}
	eo = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, aE, cw)
	a = m.M
	u = eo
a4:
	if u != 0 {
		goto a5
	}
	N = 0
	O = cr
	P = l
	goto d
a1:
	el = m.Env.PyObject_GetAttr(m, q, cs)
	a = m.M
	l = el
	goto a2
a3:
	ep = m.Env.PyObject_GetAttr(m, aE, cw)
	a = m.M
	u = ep
	goto a4
a5:
	eq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	er = m.G43
	if eq == er {
		goto a6
	}
	ae = 0
	F = l
	cC = -2147483646
	cD = b | 4
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	es = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = es
	et = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = et
	eu = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[276])))
	if v == 0 {
		N = u
		O = ae
		P = F
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cE {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cE + 1
a8:
	L = m.Env.PyObject_Vectorcall(m, F, cD, cC, v)
	a = m.M
	Fn3770(m, ae)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cF {
		goto P
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cG
	if cG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto Q
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	cJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cJ {
		goto R
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cK
	if cK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	if L != 0 {
		goto a9
	}
	aH = 0
	N = aH
	O = aH
	P = aH
	goto d
a6:
	aF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cy {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cy + 1
ba:
	cz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cz {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cz + 1
bb:
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cA {
		goto S
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cB
	if cB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	ae = aG
	F = aF
	cC = 3
	cD = b
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	af = m.Env.PyObject_VectorcallMethod(m, ew, b, int32(-2147483646), int32(0))
	a = m.M
	Fn3770(m, t)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cL {
		goto T
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cM
	if cM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	if af == 0 {
		c = 607
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cN {
		goto U
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cO
	if cO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	ex = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cP = Fn3992(m, l0, ex, b+28)
	a = m.M
	if cP == 1 {
		goto bc
	}
	if cP == 0 {
		goto c
	}
	c = 609
	goto a
bc:
	Fn3831(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto u
}
func Fn4041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, cZ, b, c, c0, c1, aK, c2, c3, c4, c5, aL, at, c6, aM, c7 int32
	var c8, g, c9, aN, au, da, aO, db, dc, h, dd, aP, aQ, aR, aS, t int32
	var aT, aU, de, df, aV, aW, aX, u, aY, aZ, dg, dh, U, a0, a1, a2 int32
	var a3, v, a4, a5, di, dj, E, a6, a7, a8, a9, ba, bb, av, bc, bd int32
	var V, be, bf, bg, aw, ax, bh, bi, l, bj, dk, bk, ay, dl, bl, dm int32
	var dn, p, do, dp, dq, q, bm, dr, ds, F, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, dt, W, bw, bx, az, w, by, bz, du, dv, X, bA, bB int32
	var bC, bD, G, dw, dx, dy, dz, bE, bF, x, bG, bH, dA, dB, Y, bI int32
	var bJ, bK, bL, dC, bM, aA, dD, bN, dE, dF, n, dG, bO, aB, dH, bP int32
	var dI, dJ, r, dK, dL, bQ, bR, bS, bT, bU, y, z, f, Z, bV, bW int32
	var bX, bY, bZ, i, aC, dM, b0, b1, aD, b2, H, b3, aE, b4, j, k int32
	var aF, A, b5, aa, dN, dO, ab, b6, b7, b8, b9, I, dP, dQ, dR, dS int32
	var ca, cb, cc, B, cd, aG, dT, dU, ac, ce, cf, cg, ch, dV, ci, aH int32
	var dW, cj, dX, dY, o, aI, dZ, ck, aJ, d0, cl, d1, d2, s, d3, d4 int32
	var cm, cn, co, cp, cq, ad, cr, cs, ct, cu, cv, cw, C, ae, af, d5 int32
	var d6, ag, cx, cy, cz, cA, ah, cB, cC, cD, J, K, L, cE, ai, cF int32
	var cG, cH, cI, cJ, cK, aj, cL, cM, cN, ak, cO, cP, cQ, al, cR, cS int32
	var N, O, P, Q, am, an, ao, ap, cT, cU, R, S, T, aq, ar, as int32
	var cV, cW, d, e, d7, cX, d8, cY int32
	var d9 int64
	_ = d6
	D = 0
	cZ = m.G0
	b = cZ - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c0 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	default:
		cY = D
	}
ai:
	m.G0 = b + 48
	return cY
g:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cY = d8
	goto ai
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3821(m, l0)
	a = m.M
	goto g
a:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if d7 == 0 {
		goto h
	}
	cX = m.G1
	Fn3993(m)
	a = m.M
	Fn3792(m, cX+57055, e, cX+969)
	a = m.M
	goto h
B:
	cV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cV {
		d = aq
		e = ar
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cW
	if cW != 0 {
		d = aq
		e = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	d = aq
	e = ar
	goto a
b:
	if T == 0 {
		d = R
		e = S
		goto a
	}
	aq = R
	ar = S
	as = T
	goto B
C:
	cT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cT {
		R = am
		S = ao
		T = ap
		goto b
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cU
	if cU != 0 {
		R = am
		S = ao
		T = ap
		goto b
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	R = am
	S = ao
	T = ap
	goto b
c:
	if O == 0 {
		R = N
		S = P
		T = Q
		goto b
	}
	am = N
	an = O
	ao = P
	ap = Q
	goto C
i:
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	if z == Z {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	if bW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	if y == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bY
	if bY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+92))
	i = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aC
	if i == aC {
		goto aj
	}
	dM = m.G5
	if i != dM {
		goto ak
	}
aj:
	if i == 0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	b4 = 0
	j = b4
	k = b4
	aF = aC
al:
	Fn3793(m, f, b+40, b+36, b+32)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = b5 + 1
am:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	ab = m.Env.PyObject_VectorcallMethod(m, dO, b, int32(-2147483647), aa)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b6 {
		goto D
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b7
	if b7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	if ab != 0 {
		goto an
	}
	cD = 744
ao:
	J = 0
	K = cD
	L = aa
d:
	cE = *(*int32)(unsafe.Add(a, uint32(f)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aF
	if ai == 0 {
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cF {
		goto m
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cG
	if cG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	cH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cH {
		goto n
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cI
	if cI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cJ {
		goto o
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cK
	if cK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aj == 0 {
		goto p
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cL {
		goto p
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cM
	if cM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
p:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cN
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ak == cN {
		goto q
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cO {
		goto q
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cP
	if cP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cQ
	al = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if al == cQ {
		goto r
	}
	cR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cR {
		goto r
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cS
	if cS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	N = f
	O = J
	P = K
	Q = L
	goto c
s:
	bU = 0
	y = bU
	z = bU
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = by + 1
ap:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	X = m.Env.PyObject_VectorcallMethod(m, dv, b, int32(-2147483647), bz)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if X != 0 {
		goto aq
	}
	d = l1
	e = 744
	goto a
F:
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bj + 1
ar:
	dk = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[295])))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dl = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bl == 0 {
		goto as
	}
	dm = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, ay, bk)
	a = m.M
	p = dm
at:
	if p != 0 {
		goto au
	}
	y = 0
	z = l
	goto i
G:
	aw = 0
	ax = 736
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		N = l1
		O = h
		P = ax
		Q = aw
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		N = l1
		O = h
		P = ax
		Q = aw
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	N = l1
	O = h
	P = ax
	Q = aw
	goto c
ah:
	if l2 == 0 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bg {
		az = l2
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bg + 1
	az = l2
	goto t
ag:
	if l2 != 0 {
		goto F
	}
	d = l1
	e = 739
	goto a
af:
	c1 = m.G5
	if l2 == c1 {
		goto av
	}
	aK = 735
	if l2 == 0 {
		d = l1
		e = aK
		goto a
	}
	c2 = m.G1
	c3 = m.G10
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	m.Env.PyErr_SetString(m, c4, c2+64609)
	a = m.M
	d = l1
	e = aK
	goto a
av:
	c5 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[292])))
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if aM == 0 {
		goto aw
	}
	c7 = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, at, aL)
	a = m.M
	g = c7
ax:
	if g != 0 {
		goto ay
	}
	d = l1
	e = 736
	goto a
aw:
	c8 = m.Env.PyObject_GetAttr(m, at, aL)
	a = m.M
	g = c8
	goto ax
ay:
	c9 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[293])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	da = *(*int32)(unsafe.Add(a, uint32(au)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if aO == 0 {
		goto az
	}
	db = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, au, aN)
	a = m.M
	h = db
aA:
	if h == 0 {
		goto G
	}
	dd = m.Env.PyObject_DelItem(m, g, h)
	a = m.M
	if dd < 0 {
		goto G
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto H
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto I
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aT + 1
aB:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	aV = m.Env.PyObject_VectorcallMethod(m, df, b, int32(-2147483647), aU)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto J
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	if aV != 0 {
		goto aC
	}
	d = l1
	e = 737
	goto a
az:
	dc = m.Env.PyObject_GetAttr(m, au, aN)
	a = m.M
	h = dc
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aV
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aY + 1
aD:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	U = m.Env.PyObject_VectorcallMethod(m, dh, b, int32(-2147483647), aZ)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto K
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if U == 0 {
		d = l1
		e = 738
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a2 {
		goto L
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a3
	if a3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
L:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a4 + 1
aE:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	E = m.Env.PyObject_VectorcallMethod(m, dj, b, int32(-2147483647), a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto M
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	if a7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	a8 = 739
	if E == 0 {
		d = l1
		e = a8
		goto a
	}
	a9 = Fn3992(m, l0, E, b+44)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto N
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	if a9 == 1 {
		goto aF
	}
	if a9 != 0 {
		d = l1
		e = a8
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bc {
		goto O
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bd
	if bd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto F
aF:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if V == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < be {
		goto u
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bf
	if bf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
as:
	dn = m.Env.PyObject_GetAttr(m, ay, bk)
	a = m.M
	p = dn
	goto at
au:
	d9 = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	do = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dp = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = do
	dq = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[299])))
	if q == 0 {
		y = p
		z = l
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bm {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bm + 1
aG:
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[300])))
	F = m.Env.PyObject_VectorcallMethod(m, ds, b, int32(-2147483643), q)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bn {
		goto P
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	if bo != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto Q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto R
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	if F == 0 {
		goto s
	}
	bt = Fn3992(m, l0, F, b+44)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bu {
		goto S
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bv
	if bv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	if bt == 1 {
		goto aH
	}
	if bt != 0 {
		goto s
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	az = dt
	goto t
aH:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bw {
		goto v
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bx
	if bx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto g
aq:
	bC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bC {
		goto T
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bD
	if bD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
T:
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dw = m.G31
	if G == dw {
		goto U
	}
	dx = m.G30
	if G == dx {
		goto U
	}
	dy = m.G5
	if G != dy {
		goto aI
	}
U:
	dz = m.G31
	bF = base.B2i32(G == dz)
aJ:
	if bF == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bG {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bG + 1
aK:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Y = m.Env.PyObject_VectorcallMethod(m, dB, b, int32(-2147483647), bH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bI {
		goto V
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bJ
	if bJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	if Y != 0 {
		goto aL
	}
	d = l1
	e = 746
	goto a
aI:
	bE = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if 0 <= bE {
		bF = bE
		goto aJ
	}
	d = l1
	e = 745
	goto a
e:
	dC = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[292])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bN == 0 {
		goto aM
	}
	dE = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, aA, bM)
	a = m.M
	n = dE
aN:
	if n != 0 {
		goto aO
	}
	d = l1
	e = 747
	goto a
aL:
	bK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bK {
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bL
	if bL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto e
aM:
	dF = m.Env.PyObject_GetAttr(m, aA, bM)
	a = m.M
	n = dF
	goto aN
aO:
	dG = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[293])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dH = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bP == 0 {
		goto aP
	}
	dI = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, aB, bO)
	a = m.M
	r = dI
aQ:
	if r != 0 {
		goto aR
	}
	aq = l1
	ar = 747
	as = n
	goto B
aP:
	dJ = m.Env.PyObject_GetAttr(m, aB, bO)
	a = m.M
	r = dJ
	goto aQ
aR:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dL = m.Env.PyObject_SetItem(m, n, r, dK)
	a = m.M
	if !(0 <= dL) {
		am = l1
		an = r
		ao = 747
		ap = n
		goto C
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto W
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	if bR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bS {
		goto X
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bT
	if bT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	goto h
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b2 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b2 + 1
aS:
	H = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if H != 0 {
		goto aT
	}
	aE = 0
Y:
	j = aE
	k = aD
	aF = i
	goto al
aT:
	b3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b3 {
		aE = H
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b3 + 1
	aE = H
	goto Y
an:
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto Z
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dP = m.G31
	if I == dP {
		goto aa
	}
	dQ = m.G30
	if I == dQ {
		goto aa
	}
	dR = m.G5
	if I != dR {
		goto aU
	}
aa:
	dS = m.G31
	cc = base.B2i32(I == dS)
aV:
	if cc == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cd {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cd + 1
aW:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	ac = m.Env.PyObject_VectorcallMethod(m, dU, b, int32(-2147483647), aG)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto ab
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	if ac != 0 {
		goto aX
	}
	J = aG
	K = 746
	L = 0
	goto d
aU:
	ca = 0
	cb = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if ca <= cb {
		cc = cb
		goto aV
	}
	J = ca
	K = 745
	L = 0
	goto d
f:
	dV = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[292])))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dW = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if cj == 0 {
		goto aY
	}
	dX = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, aH, ci)
	a = m.M
	o = dX
aZ:
	aI = 747
	if o == 0 {
		cD = aI
		goto ao
	}
	dZ = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[293])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d0 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if cl == 0 {
		goto a0
	}
	d1 = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, aJ, ck)
	a = m.M
	s = d1
a1:
	if s == 0 {
		J = o
		K = aI
		L = aa
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d4 = m.Env.PyObject_SetItem(m, o, s, d3)
	a = m.M
	if 0 <= d4 {
		goto a2
	}
	J = o
	K = aI
	L = s
	goto d
aX:
	cg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cg {
		goto f
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ch
	if ch != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto f
aY:
	dY = m.Env.PyObject_GetAttr(m, aH, ci)
	a = m.M
	o = dY
	goto aZ
a0:
	d2 = m.Env.PyObject_GetAttr(m, aJ, ck)
	a = m.M
	s = d2
	goto a1
a2:
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cm {
		goto ac
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cn
	if cn != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ac:
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < co {
		goto ad
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cp
	if cp != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	cq = *(*int32)(unsafe.Add(a, uint32(f)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aF
	if ad == 0 {
		goto w
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cr {
		goto w
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cs
	if cs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	if k == 0 {
		goto x
	}
	ct = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ct {
		goto x
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cu
	if cu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if j == 0 {
		goto y
	}
	cv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cv {
		goto y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cw
	if cw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	af = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if af == 0 {
		goto ae
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if d5 == C {
		goto ae
	}
	d6 = m.Env.PyException_SetTraceback(m, af, C)
	a = m.M
ae:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = af
	if ag == 0 {
		goto z
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cx {
		goto z
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cy
	if cy != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	if ae == 0 {
		goto A
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		goto A
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	ah = 741
	if C == 0 {
		d = f
		e = ah
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cB {
		d = f
		e = ah
		goto a
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cC
	if cC != 0 {
		d = f
		e = ah
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = f
	e = ah
	goto a
}
func Fn5084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, c3, b, p, c4, c5, aI, c6, c7, c8, aJ, c9, af, da, N, aK int32
	var aL, db, dc, dd, aM, aN, s, de, aO, df, aP, dg, dh, t, aQ, aR int32
	var di, dj, ag, ah, aS, aT, aU, aV, O, E, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, dk, ai, dl, P, a5, a6, dm, dn, do, a7, q, dp, a8 int32
	var dq, a9, dr, ds, u, X, ba, dt, du, aj, ak, bb, bc, bd, be, Q int32
	var F, bf, bg, bh, bi, bj, bk, bl, bm, bn, dv, al, dw, R, bo, bp int32
	var dx, dy, dz, bq, am, br, v, dA, bs, dB, bt, dC, dD, h, bu, bv int32
	var dE, bw, an, dF, bx, dG, dH, Y, by, A, ao, bz, dI, bA, dJ, n int32
	var bB, bC, dK, r, dL, bD, dM, dN, bE, dO, dP, dQ, dR, bF, ap, bG int32
	var bH, bI, bJ, bK, bL, G, bM, dS, bN, dT, dU, dV, c, bO, bP, bQ int32
	var dW, aq, dX, dY, dZ, d0, d1, d2, bR, bS, d3, bT, bU, bV, bW, d4 int32
	var d5, d6, d7, bX, d8, d9, Z, ea, eb, ec, ed, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, g, en, ar, eo, ep, eq, er, es, as, bY, bZ, et int32
	var eu, ev, ew, ex, ey, at, b0, b1, e, ez, b2, eA, eB, eC, eD, eE int32
	var eF, b3, b4, eG, b5, b6, S, b7, b8, eH, b9, eI, ca, cb, eJ, eK int32
	var aa, cc, cd, ab, ac, f, ce, cf, ad, cg, ch, w, B, ci, cj, ck int32
	var H, I, J, cl, cm, C, D, cn, co, d, eL, T, au, eM, i, eN int32
	var j, eO, eP, eQ, eR, cp, eS, cq, av, cr, aw, ax, cs, ct, ay, cu int32
	var eT, U, cv, az, aA, cw, eU, cx, aB, K, eV, eW, eX, ae, aC, cy int32
	var aD, cz, eY, cA, aE, cB, eZ, cC, V, aF, e0, aG, e1, k, cD, cE int32
	var e2, cF, l, cG, o, cH, cI, cJ, cK, W, cL, cM, cN, cO, x, y int32
	var z, cP, cQ, cR, cS, cT, cU, cV, e3, e4, L, cW, cX, e5, e6, cY int32
	var cZ, c0, c1, e7, c2 int32
	_, _ = em, es
	aH = 0
	c3 = m.G0
	b = c3 - 64
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c4 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
		c2 = aH
	}
af:
	m.G0 = b + 64
	return c2
x:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c2 = e7
	goto af
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5004(m, l0)
	a = m.M
	goto x
a:
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eL == 0 {
		goto i
	}
	T = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(T)+88))
	if au != 0 {
		goto ag
	}
	i = 0
ah:
	eN = m.G22
	j = *(*int32)(unsafe.Add(a, uint32(eN)))
	if i == j {
		k = au
		goto ai
	}
	eO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+84))
	if -1 < eP {
		goto k
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if eQ&64 == 0 {
		goto k
	}
	eR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eR)+84))
	if -1 < cp {
		goto y
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if eS&64 == 0 {
		goto y
	}
	cq = 1
	if i == j {
		U = cq
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if av == 0 {
		goto aj
	}
	cr = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if 1 <= cr {
		goto ak
	}
	cv = 0
al:
	aG = cv
z:
	if aG == 0 {
		goto c
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(T)+88))
	k = e1
ai:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(T)+88)) = cD
	if k != 0 {
		goto am
	}
	cE = *(*int32)(unsafe.Add(a, uint32(T)+92))
	e2 = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	x = cD
	y = cF
	z = e2
f:
	if z == 0 {
		goto l
	}
	cP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cP {
		goto l
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cQ
	if cQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if x == 0 {
		goto m
	}
	cR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cR {
		goto m
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cS
	if cS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	if y == 0 {
		goto n
	}
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto n
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cU
	if cU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	cV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cV + 42082
	e3 = m.G6
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	L = m.Env.PyObject_CallFunction(m, e4, cV+24710, b)
	a = m.M
	if L != 0 {
		goto an
	}
	if k == 0 {
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cW {
		goto c
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cX
	if cX == 0 {
		c0 = k
		goto A
	}
c:
	c1 = m.G1
	Fn4996(m, c1+74238, d, c1+1645)
	a = m.M
	goto i
o:
	de = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[302])))
	df = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if aP == 0 {
		goto ao
	}
	dg = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, s, aO)
	a = m.M
	t = dg
ap:
	if t != 0 {
		goto aq
	}
	H = s
	I = 23
	J = 0
p:
	cl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cl {
		C = I
		D = J
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	if cm != 0 {
		C = I
		D = J
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	C = I
	D = J
q:
	if D == 0 {
		d = C
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cn {
		d = C
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = co
	if co != 0 {
		d = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d = C
	goto a
ae:
	if l2 != 0 {
		goto ar
	}
	d = 26
	goto a
ad:
	c5 = m.G5
	if l2 == c5 {
		goto as
	}
	aI = 12
	if l2 == 0 {
		d = aI
		goto a
	}
	c6 = m.G1
	c7 = m.G10
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	m.Env.PyErr_SetString(m, c8, c6+64609)
	a = m.M
	d = aI
	goto a
as:
	aJ = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[303])))
	af = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[304])))
	da = *(*int32)(unsafe.Add(a, uint32(af)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, c9, af, da)
	a = m.M
	if N == 0 {
		goto at
	}
	aK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aK {
		s = N
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aK + 1
	s = N
	goto o
at:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto B
	}
	db = m.G11
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, aL, dc)
	a = m.M
	if dd != 0 {
		goto au
	}
	d = 23
	goto a
B:
	aM = Fn5035(m, af)
	a = m.M
	if aM != 0 {
		s = aM
		goto o
	}
	d = 23
	goto a
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ar:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aN + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	goto i
ao:
	dh = m.Env.PyObject_GetAttr(m, s, aO)
	a = m.M
	t = dh
	goto ap
aq:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	di = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dj = m.G43
	if di == dj {
		goto aw
	}
	O = t
	E = 0
	aW = -2147483648
	aX = b + 52
ax:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	aZ = Fn5020(m, O, aX, aW)
	a = m.M
	if E == aY {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		goto r
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a1
	if a1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	if aZ != 0 {
		goto ay
	}
	d = 23
	goto a
aw:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aS {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aS + 1
az:
	aT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aT {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aT + 1
aA:
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto E
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	O = ag
	E = ah
	aW = 1
	aX = b + 48
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = aZ
	a4 = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[303])))
	ai = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[305])))
	dl = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dk, ai, dl)
	a = m.M
	if P == 0 {
		goto aB
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a5 {
		q = P
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a5 + 1
	q = P
F:
	dp = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[306])))
	dq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if a9 == 0 {
		goto aC
	}
	dr = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, q, a8)
	a = m.M
	u = dr
aD:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if u == 0 {
		goto aE
	}
	if 1073741823 < X {
		goto G
	}
	ba = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	dt = *(*int32)(unsafe.Add(a, uint32(u)+4))
	du = m.G43
	if dt == du {
		goto aF
	}
	Q = u
	F = 0
	bf = -2147483648
	bg = b + 52
aG:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	bi = Fn5020(m, Q, bg, bf)
	a = m.M
	if F == bh {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto s
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	if bi != 0 {
		goto aH
	}
	d = 24
	goto a
aB:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto I
	}
	dm = m.G11
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, a6, dn)
	a = m.M
	if do != 0 {
		goto aI
	}
	d = 24
	goto a
I:
	a7 = Fn5035(m, ai)
	a = m.M
	if a7 != 0 {
		q = a7
		goto F
	}
	d = 24
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aC:
	ds = m.Env.PyObject_GetAttr(m, q, a8)
	a = m.M
	u = ds
	goto aD
t:
	dA = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[307])))
	dB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bt == 0 {
		goto aJ
	}
	dC = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, v, bs)
	a = m.M
	h = dC
aK:
	if h != 0 {
		goto aL
	}
	w = v
	B = 0
d:
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ci {
		goto J
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cj
	if cj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	ck = 25
	if h == 0 {
		C = ck
		D = B
		goto q
	}
	H = h
	I = ck
	J = B
	goto p
aE:
	am = 24
	if 1073741823 < X {
		d = am
		goto a
	}
	br = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		d = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = am
	goto a
aF:
	aj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bb {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bb + 1
aM:
	bc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bc {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bc + 1
aN:
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto K
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	Q = aj
	F = ak
	bf = 1
	bg = b + 48
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bi
	bn = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[303])))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[308])))
	dw = *(*int32)(unsafe.Add(a, uint32(al)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dv, al, dw)
	a = m.M
	if R == 0 {
		goto aO
	}
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bo {
		v = R
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bo + 1
	v = R
	goto t
aO:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto L
	}
	dx = m.G11
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bp, dy)
	a = m.M
	if dz != 0 {
		goto aP
	}
	d = 25
	goto a
L:
	bq = Fn5035(m, al)
	a = m.M
	if bq != 0 {
		v = bq
		goto t
	}
	d = 25
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aJ:
	dD = m.Env.PyObject_GetAttr(m, v, bs)
	a = m.M
	h = dD
	goto aK
aL:
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto M
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	dE = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[309])))
	an = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bx == 0 {
		goto aQ
	}
	dG = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, an, bw)
	a = m.M
	Y = dG
aR:
	by = 25
	if Y != 0 {
		goto aS
	}
	H = h
	I = by
	J = 0
	goto p
aQ:
	dH = m.Env.PyObject_GetAttr(m, an, bw)
	a = m.M
	Y = dH
	goto aR
aS:
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A == 0 {
		w = Y
		B = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = Y
	ao = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bz {
		bA = ao
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bz + 1
	dI = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bA = dI
aT:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bA
	dJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	n = m.Env.PyNumber_Add(m, A, dJ)
	a = m.M
	if n == 0 {
		H = h
		I = by
		J = A
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
N:
	dK = *(*int32)(unsafe.Add(a, uint32(p)+24))
	r = m.Env.PyDict_Copy(m, dK)
	a = m.M
	if r == 0 {
		w = n
		B = 0
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dL)+64))
	if bD == 0 {
		goto aU
	}
	dM = m.G1
	dN = m.Env.Py_EnterRecursiveCall(m, dM+15237)
	a = m.M
	if dN != 0 {
		w = n
		B = r
		goto d
	}
	bE = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, h, n, r)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bE != 0 {
		ap = bE
		goto O
	}
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO != 0 {
		w = n
		B = r
		goto d
	}
	dP = m.G1
	dQ = m.G12
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	m.Env.PyErr_SetString(m, dR, dP+46857)
	a = m.M
	w = n
	B = r
	goto d
O:
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bG {
		goto P
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto Q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto R
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ap
	G = *(*int32)(unsafe.Add(a, uint32(p)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bM {
		bN = ap
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bM + 1
	dS = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bN = dS
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dT
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	c = m.Env.PyObject_VectorcallMethod(m, dV, b+48, int32(-2147483645), int32(0))
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bO {
		goto S
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	bQ = 26
	if c == 0 {
		d = bQ
		goto a
	}
	dW = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[311])))
	if aq != dX {
		goto aW
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dY == 0 {
		goto aX
	}
	dZ = m.G1
	d0 = m.G6
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	m.Env.PyErr_SetString(m, d1, dZ+2995)
	a = m.M
	f = -1
b:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto T
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if f == 1 {
		goto aY
	}
	if f != 0 {
		d = bQ
		goto a
	}
	goto i
aU:
	bF = m.Env.PyObject_Call(m, h, n, r)
	a = m.M
	if bF == 0 {
		w = n
		B = r
		goto d
	}
	ap = bF
	goto O
aW:
	bV = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	if bV == 0 {
		goto U
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if bW == 0 {
		goto U
	}
	d4 = m.T0[bW].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = d4
u:
	if g != 0 {
		goto aZ
	}
	Fn5085(m, c)
	a = m.M
	f = -1
	goto b
aX:
	d2 = m.G5
	bR = Fn5009(m, c, d2, b+60)
	a = m.M
	if bR != 1 {
		f = bR
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
a0:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(d3)+40))
	if bT == 0 {
		goto V
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	if bU == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bU
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	f = 1
	goto b
j:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	f = ac
	goto b
v:
	ez = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[311])))
	if b2 != eA {
		goto a1
	}
	eB = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if eB == 0 {
		goto a2
	}
	eC = m.G1
	eD = m.G6
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	m.Env.PyErr_SetString(m, eE, eC+2995)
	a = m.M
	S = -1
W:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		f = S
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 == 0 {
		ab = e
		ac = S
		goto j
	}
	f = S
	goto b
U:
	d5 = m.G67
	if aq != d5 {
		goto X
	}
	d6 = m.Env.PyGen_GetCode(m, c)
	a = m.M
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+25)))
	if d7&1 == 0 {
		goto X
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bX {
		e = c
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bX + 1
	e = c
	goto v
X:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[312])))
	Z = m.Env.PyObject_VectorcallMethod(m, d9, b+48, int32(-2147483647), int32(0))
	a = m.M
	if Z != 0 {
		g = Z
		goto u
	}
	ea = m.G4
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_ExceptionMatches(m, eb)
	a = m.M
	if ec == 0 {
		g = Z
		goto u
	}
	ed = m.G1
	ee = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[312])))
	eg = m.Env.PyObject_HasAttr(m, c, ef)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ee)
	a = m.M
	if eg != 0 {
		g = Z
		goto u
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ei
	ej = m.G1
	ek = m.G10
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, ej+42173, b+32)
	a = m.M
	f = -1
	goto b
aZ:
	en = m.Env.PyIter_Check(m, g)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if en != 0 {
		goto a3
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eo
	ep = m.G1
	eq = m.G10
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, ep+98628, b+16)
	a = m.M
	as = -1
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		f = as
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ == 0 {
		ab = g
		ac = as
		goto j
	}
	f = as
	goto b
a3:
	et = m.G68
	eu = m.G1
	if ar == et {
		goto a4
	}
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[311])))
	if ar != ev {
		e = g
		goto v
	}
a4:
	ew = m.G1
	ex = m.G10
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	m.Env.PyErr_SetString(m, ey, ew+64736)
	a = m.M
	at = -1
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		f = at
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b1
	if b1 == 0 {
		ab = g
		ac = at
		goto j
	}
	f = at
	goto b
a1:
	eH = *(*int32)(unsafe.Add(a, uint32(b2)+112))
	b9 = m.T0[eH].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b9
	if b9 == 0 {
		goto a5
	}
	eI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eI)+40))
	if ca == 0 {
		goto Y
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	if cb == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = cb
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	f = 1
	goto b
a2:
	eF = m.G5
	b3 = Fn5009(m, e, eF, b+60)
	a = m.M
	if b3 != 1 {
		S = b3
		goto W
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b4 + 1
a6:
	eG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eG)+40))
	if b5 == 0 {
		goto Z
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	if b6 == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b6
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	S = 1
	goto W
a5:
	eJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eK = Fn5025(m, eJ, b+60)
	a = m.M
	if eK != 0 {
		goto a7
	}
	aa = 0
a8:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		f = aa
		goto b
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd != 0 {
		f = aa
		goto b
	}
	ab = e
	ac = aa
	goto j
a7:
	aa = -1
	goto a8
aY:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cg {
		goto w
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ch
	if ch != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto x
ag:
	eM = *(*int32)(unsafe.Add(a, uint32(au)+4))
	i = eM
	goto ah
k:
	e0 = m.Env.PyErr_GivenExceptionMatches(m, i, j)
	a = m.M
	aG = e0
	goto z
y:
	if cp&67108864 == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= az {
		goto a9
	}
	aF = 0
aa:
	aG = aF
	goto z
e:
	cv = U
	goto al
aj:
	ay = i
ba:
	if ay == 0 {
		goto bb
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if cu != j {
		ay = cu
		goto ba
	}
	U = cq
	goto e
ak:
	aw = av + 16
	ax = cr + -1
bc:
	cs = *(*int32)(unsafe.Add(a, uint32(aw)))
	ct = base.B2i32(cs == j)
	if cs == j {
		U = ct
		goto e
	}
	if ax != 0 {
		aw = aw + 4
		ax = ax + -1
		goto bc
	}
	U = ct
	goto e
bb:
	eT = m.G14
	U = base.B2i32(j == eT)
	goto e
a9:
	aA = j + 16
	cw = az
bd:
	eU = *(*int32)(unsafe.Add(a, uint32(aA)))
	if i == eU {
		goto be
	}
	cx = cw + -1
	if cx != 0 {
		aA = aA + 4
		cw = cx
		goto bd
	}
	aB = 0
bf:
	K = *(*int32)(unsafe.Add(a, uint32(j+16+aB<<2)))
	eV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+84))
	if -1 < eW {
		goto g
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if eX&64 == 0 {
		goto g
	}
	ae = 1
	if i == K {
		V = ae
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if aC == 0 {
		goto bg
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if cy < 1 {
		goto g
	}
	aD = aC + 16
	cz = cy
bh:
	eY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if eY == K {
		V = ae
		goto h
	}
	cA = cz + -1
	if cA == 0 {
		goto g
	}
	aD = aD + 4
	cz = cA
	goto bh
be:
	aF = 1
	goto aa
h:
	aF = V
	goto aa
bi:
	V = 0
	goto h
g:
	cC = aB + 1
	if cC != az {
		aB = cC
		goto bf
	}
	goto bi
bg:
	aE = i
bj:
	if aE == 0 {
		goto bk
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aE)+128))
	if cB != K {
		aE = cB
		goto bj
	}
	V = ae
	goto h
bk:
	eZ = m.G14
	if K == eZ {
		V = ae
		goto h
	}
	goto g
am:
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cG {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cG + 1
bl:
	o = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	if o == 0 {
		goto ab
	}
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cH {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cH + 1
ab:
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cI + 1
bm:
	cJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cJ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cJ + 1
bn:
	cK = *(*int32)(unsafe.Add(a, uint32(T)+92))
	W = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = k
	cL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cL {
		goto ac
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cM
	if cM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	if o == 0 {
		x = l
		y = 0
		z = W
		goto f
	}
bo:
	cN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cN {
		x = l
		y = o
		z = W
		goto f
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cO
	if cO != 0 {
		x = l
		y = o
		z = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	x = l
	y = o
	z = W
	goto f
ac:
	if o != 0 {
		goto bo
	}
	x = l
	y = 0
	z = W
	goto f
A:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	goto c
an:
	m.Env.PyException_SetCause(m, L, k)
	a = m.M
	e5 = m.G6
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	m.Env.PyErr_SetObject(m, e6, L)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cY {
		goto c
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cZ
	if cZ != 0 {
		goto c
	}
	c0 = L
	goto A
}
func Fn5697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, cY, b, aQ, aR, h, aS, as, at, aT, au, aU, av, aV, aW, aX int32
	var cZ, aY, c0, aZ, a0, aw, ax, c1, ay, az, F, G, c2, c3, c4, c5 int32
	var a1, aA, a2, aB, a3, aC, a4, U, c6, c7, c8, a5, aD, V, k, c9 int32
	var aE, da, K, a6, a7, db, dc, dd, a8, l, de, a9, df, ba, dg, dh int32
	var n, bb, bc, bd, di, dj, aF, aG, be, bf, bg, bh, H, L, bi, bj int32
	var aH, g, bk, bl, bm, bn, bo, dk, aI, dl, N, bp, bq, dm, dn, do int32
	var br, o, dp, bs, dq, bt, dr, ds, c, W, bu, bv, dt, bw, du, bx int32
	var dv, dw, d, by, bz, bA, bB, bC, dx, bD, dy, bE, dz, dA, p, I int32
	var O, bF, bG, bH, e, bI, bJ, aJ, dB, bK, bL, dC, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, dL, dM, X, dN, Y, aK, bM, v, dO, dP, y, bN int32
	var bO, i, bP, bQ, bR, bS, dQ, dR, aL, aM, bT, bU, bV, bW, J, bX int32
	var bY, z, dS, dT, A, bZ, f, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, dU, cc, dV, cd, dW, dX, w, dY, Z, ce, cf, cg, dZ int32
	var d0, aa, ch, ci, cj, ck, cl, cm, cn, aN, co, ab, cp, d1, d2, d3 int32
	var d4, d5, cq, q, r, j, s, t, u, cr, cs, ac, ad, ae, af, ag int32
	var ah, ct, cu, B, C, P, ai, D, cv, cw, cx, cy, cz, cA, cB, aj int32
	var aO, aP, cC, Q, x, E, cD, cE, cF, cG, R, ak, cH, cI, al, cJ int32
	var cK, am, cL, cM, cN, cO, S, an, d6, d7, d8, ao, cP, cQ, ap, cR int32
	var cS, aq, cT, cU, cV, cW, cX, T int32
	var d9, ea int64
	_, _, _ = c8, d5, d8
	ar = 0
	cY = m.G0
	b = cY - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aQ = 3
	if aQ < l2 {
		goto W
	}
	aR = aQ
X:
	h = m.Env.PyTuple_FromArray(m, l1+12, aR+-3)
	a = m.M
	if h == 0 {
		T = ar
		goto b
	}
	aS = m.G1
	d9 = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ea
	if l3 == 0 {
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto x
	}
	if as == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	default:
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aT {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aT + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
aa:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aU {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aU + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
Z:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aV {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aV + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
Y:
	aW = 3
	if l2 < aW {
		goto ae
	}
	aX = aW
af:
	cZ = m.G1
	aY = 0
	c0 = Fn5575(m, l3, l1+l2<<2, b+96, 0, b+80, aX, as, cZ+34323, aY)
	a = m.M
	if c0 < aY {
		goto x
	}
	if 2 < l2 {
		goto c
	}
	aZ = 3
	a0 = l2 & aZ
	if a0 == aZ {
		az = l2
		goto ag
	}
	aw = b + 80 + l2<<2
	ax = 0
ah:
	c1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if c1 == 0 {
		goto ai
	}
	ay = ax + 1
	if a0^ay != 3 {
		aw = aw + 4
		ax = ay
		goto ah
	}
	az = l2 + ay
ag:
	if uint32(l2) < 3 {
		goto c
	}
	F = az
	G = b + 80 + az<<2
aj:
	c2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if c2 == 0 {
		S = F
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if c3 != 0 {
		goto ak
	}
	S = F + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an + 34323
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an + 24710
	d6 = m.G10
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, an+98279, b+48)
	a = m.M
x:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ao == 0 {
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cP {
		goto e
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cQ
	if cQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
e:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == 0 {
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cR {
		goto g
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cS
	if cS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq == 0 {
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cT {
		goto h
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cU
	if cU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
h:
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= cV {
		goto y
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cW
	if cW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	cX = m.G1
	Fn5456(m, cX+34281, 932, cX+939)
	a = m.M
	T = ar
b:
	m.G0 = b + 128
	return T
W:
	aR = l2
	goto X
al:
	S = F + 2
	goto d
am:
	S = F + 3
	goto d
ai:
	S = l2 + ax
	goto d
c:
	a5 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c9 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[315])))
	aE = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[316])))
	da = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, c9, aE, da)
	a = m.M
	if K == 0 {
		goto an
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		l = K
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a6 + 1
	l = K
z:
	de = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[317])))
	df = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if ba == 0 {
		goto ao
	}
	dg = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, l, a9)
	a = m.M
	n = dg
ap:
	if n != 0 {
		goto aq
	}
	bb = 0
	by = l
	bz = bb
	bA = bb
	bB = 933
ar:
	bC = 0
	ac = by
	ad = bC
	ae = bz
	af = bA
	ag = bB
	ah = bC
as:
	ct = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ct {
		B = ad
		C = ae
		P = af
		ai = ag
		D = ah
		goto i
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cu
	if cu != 0 {
		B = ad
		C = ae
		P = af
		ai = ag
		D = ah
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	B = ad
	C = ae
	P = af
	ai = ag
	D = ah
i:
	if D == 0 {
		goto j
	}
	cv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cv {
		goto j
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cw
	if cw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	if B == 0 {
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cx {
		goto k
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cy
	if cy != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	if C == 0 {
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cz {
		goto l
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cA
	if cA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	cB = m.G1
	Fn5456(m, cB+34281, ai, cB+939)
	a = m.M
	aj = 0
	if P == aj {
		R = aj
		goto A
	}
	Q = aj
	x = aj
	E = P
f:
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cD {
		goto B
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cE
	if cE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	if x == 0 {
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cF {
		goto m
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cG
	if cG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	R = Q
A:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak == 0 {
		goto n
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cH {
		goto n
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cI
	if cI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cJ {
		goto o
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cK
	if cK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am == 0 {
		goto p
	}
	cL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cL {
		goto p
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cM
	if cM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= cN {
		T = R
		goto b
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cO
	if cO != 0 {
		T = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	T = R
	goto b
w:
	if l2 < 3 {
		goto at
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a2 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a2 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a3 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a3 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a4 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a4 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	goto c
ae:
	aX = l2
	goto af
ak:
	c4 = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if c4 == 0 {
		goto al
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if c5 == 0 {
		goto am
	}
	a1 = F + 4
	if a1 != 3 {
		F = a1
		G = G + 16
		goto aj
	}
	goto c
at:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 34323
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 24710
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, U+98279, b)
	a = m.M
	goto e
q:
	cC = m.G1
	Fn5456(m, cC+34281, aO, cC+939)
	a = m.M
	Q = 0
	x = aP
	E = g
	goto f
C:
	aO = 934
	aP = 0
	goto q
a:
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		goto D
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	if cs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if q == 0 {
		B = r
		C = s
		P = g
		ai = t
		D = u
		goto i
	}
	ac = q
	ad = r
	ae = s
	af = g
	ag = t
	ah = u
	goto as
r:
	cq = m.G1
	Fn5456(m, cq+34281, 933, cq+939)
	a = m.M
	R = 0
	goto A
an:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto ax
	}
	db = m.G11
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, a7, dc)
	a = m.M
	if dd == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	a8 = Fn5459(m, aE)
	a = m.M
	if a8 == 0 {
		goto r
	}
	l = a8
	goto z
ao:
	dh = m.Env.PyObject_GetAttr(m, l, a9)
	a = m.M
	n = dh
	goto ap
ay:
	dx = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[318])))
	dy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bE == 0 {
		goto az
	}
	dz = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, k, bD)
	a = m.M
	p = dz
aA:
	I = 0
	O = 935
	if p != 0 {
		goto aB
	}
	bF = 0
	q = c
	r = bF
	j = d
	s = bF
	t = O
	u = I
	goto a
aq:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	di = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dj = m.G43
	if di == dj {
		goto aC
	}
	H = 0
	L = n
	bi = b + 100
	bj = -2147483648
aD:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	g = Fn5445(m, L, bi, bj, aH)
	a = m.M
	if H == aH {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	if g == 0 {
		goto r
	}
	bo = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[315])))
	aI = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[319])))
	dl = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dk, aI, dl)
	a = m.M
	if N == 0 {
		goto aE
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bp {
		o = N
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bp + 1
	o = N
G:
	dp = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[320])))
	dq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if bt == 0 {
		goto aF
	}
	dr = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, o, bs)
	a = m.M
	c = dr
aG:
	if c != 0 {
		goto aH
	}
	W = 0
	q = W
	r = W
	j = o
	s = W
	t = 934
	u = W
	goto a
aC:
	aF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	be = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < be {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = be + 1
aI:
	bf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bf {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bf + 1
aJ:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	H = aG
	L = aF
	bi = b + 96
	bj = 1
	goto aD
aE:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aK
	}
	dm = m.G11
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, bq, dn)
	a = m.M
	if do == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	br = Fn5459(m, aI)
	a = m.M
	if br == 0 {
		goto C
	}
	o = br
	goto G
aF:
	ds = m.Env.PyObject_GetAttr(m, o, bs)
	a = m.M
	c = ds
	goto aG
aH:
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	dt = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[321])))
	du = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bx == 0 {
		goto aL
	}
	dv = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, k, bw)
	a = m.M
	d = dv
aM:
	if d != 0 {
		goto ay
	}
	by = c
	bz = 0
	bA = g
	bB = 934
	goto ar
aL:
	dw = m.Env.PyObject_GetAttr(m, k, bw)
	a = m.M
	d = dw
	goto aM
az:
	dA = m.Env.PyObject_GetAttr(m, k, bD)
	a = m.M
	p = dA
	goto aA
aB:
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+112))
	if bH == 0 {
		goto aN
	}
	e = m.T0[bH].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if e != 0 {
		goto aO
	}
	Fn5698(m)
	a = m.M
	q = c
	r = p
	j = d
	s = 0
	t = O
	u = I
	goto a
aN:
	d1 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d1
	d2 = m.G1
	d3 = m.G10
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, d2+30277, b+32)
	a = m.M
	q = c
	r = p
	j = d
	s = 0
	t = O
	u = I
	goto a
aO:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bI {
		goto J
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	if bJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dB = m.G17
	if aJ != dB {
		goto aP
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if bK <= 1073741823 {
		goto aQ
	}
	v = e
t:
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[322])))
	y = m.Env.PyUnicode_Concat(m, dP, v)
	a = m.M
	if y != 0 {
		goto aR
	}
	q = c
	r = v
	j = d
	s = 0
	t = O
	u = I
	goto a
K:
	if 1073741823 < aK {
		v = Y
		goto t
	}
	bM = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		v = Y
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	v = Y
	goto t
aP:
	dC = m.G36
	if aJ != dC {
		goto aS
	}
	dD = m.G36
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+44))
	dF = m.T0[dE].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	X = dF
L:
	if X != 0 {
		goto aT
	}
	q = c
	r = 0
	j = d
	s = e
	t = O
	u = I
	goto a
aQ:
	bL = bK + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	Y = e
	aK = bL
	goto K
aS:
	dG = m.G35
	if aJ == dG {
		dH = m.G35
		dI = *(*int32)(unsafe.Add(a, uint32(dH)+44))
		dJ = m.T0[dI].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		X = dJ
		goto L
	}
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[323])))
	dM = m.Env.PyObject_Format(m, e, dL)
	a = m.M
	X = dM
	goto L
aT:
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = X
	aK = dN
	goto K
aR:
	bN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bN {
		goto M
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bO
	if bO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	i = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if i == 0 {
		q = c
		r = 0
		j = d
		s = y
		t = 936
		u = I
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bP + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = g
	bQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bQ + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = V
	bR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bR {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bR + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aD
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bS + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = h
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = m.G43
	if dQ == dR {
		goto aY
	}
	J = c
	bX = b + 96 | 4
	bY = -2147483648
	z = 0
aZ:
	dS = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	dT = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[324])))
	if A == 0 {
		goto a0
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bZ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bZ + 1
a1:
	f = m.Env.PyObject_Vectorcall(m, J, bX, bY, A)
	a = m.M
	if z == 0 {
		goto u
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		goto u
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto N
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b4 {
		goto O
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b5
	if b5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		goto P
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		goto Q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
R:
	if f != 0 {
		goto a2
	}
	ab = 934
v:
	cp = m.G1
	Fn5456(m, cp+34281, ab, cp+939)
	a = m.M
	Q = 0
	x = f
	E = g
	goto f
aY:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bT {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bT + 1
a3:
	bU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bU {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bU + 1
a4:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto S
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	J = aL
	bX = b + 96
	bY = 1
	z = aM
	goto aZ
a0:
	q = J
	r = i
	j = d
	s = y
	t = 934
	u = z
	goto a
a2:
	dU = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[325])))
	dV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if cd == 0 {
		goto a5
	}
	dW = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, k, cc)
	a = m.M
	w = dW
a6:
	if w != 0 {
		goto a7
	}
	aO = 938
	aP = f
	goto q
a5:
	dX = m.Env.PyObject_GetAttr(m, k, cc)
	a = m.M
	w = dX
	goto a6
a7:
	dY = m.Env.PyObject_SetItem(m, w, V, f)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if dY < 0 {
		goto a8
	}
	if 1073741823 < Z {
		goto T
	}
	ce = Z + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cf + 1
a9:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cg
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	aa = m.Env.PyObject_VectorcallMethod(m, d0, b+96, int32(-2147483647), cg)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		goto U
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	if aa != 0 {
		goto ba
	}
	aO = 939
	aP = f
	goto q
a8:
	aN = 938
	if 1073741823 < Z {
		ab = aN
		goto v
	}
	co = Z + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = co
	if co != 0 {
		ab = aN
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ab = aN
	goto v
ba:
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		goto V
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	cl = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < cm {
		Q = cl
		x = f
		E = g
		goto f
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = cm + 1
	Q = cn
	x = f
	E = g
	goto f
}
func Fn5829(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, ce, d, cf, aD, cg, ch, ci, aE, aF, P, aa, aG, aH, aI, aJ int32
	var aK, aL, ab, cj, ck, cl, cm, ac, aM, ad, aN, cn, aO, ae, co, aP int32
	var cp, aQ, aR, aS, aT, aU, aV, aW, af, e, B, aX, aY, ag, cq, cr int32
	var v, Q, u, cs, ct, aZ, a0, cu, a1, a2, ah, C, cv, cw, ai, R int32
	var aj, ak, S, T, al, U, am, an, cx, cy, a3, a4, V, cz, W, a5 int32
	var a6, cA, a7, a8, cB, X, a9, cC, ba, cD, bb, cE, bc, bd, be, ao int32
	var bf, cF, cG, cH, bg, D, cI, bh, ap, cJ, bi, cK, bj, cL, cM, bk int32
	var E, bl, bm, bn, bo, cN, cO, bp, cP, cQ, cR, cS, aq, cT, cU, cV int32
	var cW, ar, cX, cY, bq, cZ, c0, i, as, c1, c2, f, c3, j, br, c4 int32
	var c5, c6, c7, F, c8, c9, da, db, k, dc, dd, at, bs, G, bt, de int32
	var df, dg, bu, bv, l, bw, dh, di, dj, dk, H, dl, dm, dn, do, n int32
	var dp, dq, au, bx, I, by, dr, ds, dt, bz, bA, o, bB, du, dv, dw int32
	var dx, J, dy, dz, dA, dB, p, dC, dD, av, bC, K, bD, dE, dF, dG int32
	var bE, bF, q, bG, dH, dI, dJ, dK, L, dL, dM, dN, dO, r, dP, dQ int32
	var aw, bH, N, bI, dR, dS, dT, bJ, bK, w, bL, dU, dV, x, dW, bM int32
	var bN, dX, dY, dZ, d0, d1, d2, Y, bO, bP, bQ, d3, d4, d5, d6, d7 int32
	var y, bR, d8, d9, ea, bS, bT, eb, ec, z, bU, ed, ee, ef, bV, bW int32
	var A, bX, eg, eh, ei, bY, bZ, ej, ek, el, g, h, b0, b1, s, t int32
	var b2, b3, b4, ax, ay, b5, b6, em, en, eo, az, aA, b7, b8, b, c int32
	var ep, b9, eq, er, aB, ca, Z, es, cb, cc, et, eu, ev, ew, ex, ey int32
	var cd, aC int32
	_, _, _, _, _ = cn, dc, dp, dC, dP
	O = 0
	ce = m.G0
	d = ce - 272
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = O
	cf = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[327])))
	if aD == O {
		goto z
	}
	if aD == l0 {
		aC = O
		goto l
	}
	cg = m.G1
	ch = m.G6
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	m.Env.PyErr_SetString(m, ci, cg+93383)
	a = m.M
	aC = -1
l:
	m.G0 = d + 272
	return aC
z:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aE {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aE + 1
A:
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[327]))) = l0
	P = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[328]))) = P
	aa = 0
	if P != 0 {
		goto B
	}
	b = aa
	c = 1
a:
	ep = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[327])))
	if b9 == 0 {
		goto C
	}
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[328])))
	if b^1|base.B2i32(er == 0) != 0 {
		Z = b9
		goto D
	}
	aB = m.G1
	Fn5841(m, aB+14938, c, aB+847)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[327])))
	if ca == 0 {
		goto c
	}
	Z = ca
D:
	es = m.G1
	*(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[327]))) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cb {
		goto c
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cc
	if cc != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
c:
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[327])))
	if ey != 0 {
		goto E
	}
	cd = -1
F:
	aC = cd
	goto l
B:
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aG {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
G:
	aH = m.G1
	aI = m.Env.PyImport_AddModuleRef(m, aH+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[329]))) = aI
	if aI == 0 {
		b = aa
		c = 1
		goto a
	}
	aJ = m.G1
	aK = m.Env.PyImport_AddModuleRef(m, aJ+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[330]))) = aK
	if aK == 0 {
		b = aa
		c = 1
		goto a
	}
	aL = 0
	ab = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[327])))
	ck = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[329])))
	cl = m.Env.PyObject_SetAttrString(m, cj, ab+83040, ck)
	a = m.M
	if !(aL <= cl) {
		b = aL
		c = 1
		goto a
	}
	cm = m.G7
	ac = *(*int32)(unsafe.Add(a, uint32(cm)))
	if ac&-65536 == 51314688 {
		goto H
	}
	aM = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ac) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ac)>>(uint(aM)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ad + 14943
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ad + 50801
	aN = d + 64
	cn = m.Env.PyOS_snprintf(m, aN, int32(200), ad+74492, d+aM)
	a = m.M
	aO = 1
	ae = 0
	co = m.Env.PyErr_WarnEx(m, ae, aN, aO)
	a = m.M
	if co < ae {
		b = ae
		c = aO
		goto a
	}
H:
	aP = 0
	cp = m.G1
	aQ = m.Env.PyTuple_New(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[331]))) = aQ
	if aQ == 0 {
		b = aP
		c = 1
		goto a
	}
	aR = 0
	aS = m.G1
	aT = m.Env.PyBytes_FromStringAndSize(m, aS+98896, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[332]))) = aT
	if aT == 0 {
		b = aR
		c = 1
		goto a
	}
	aU = 0
	aV = m.G1
	aW = m.Env.PyUnicode_FromStringAndSize(m, aV+98896, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[333]))) = aW
	if aW == 0 {
		b = aU
		c = 1
		goto a
	}
	af = 0
	e = m.Env.PyBytes_FromStringAndSize(m, af, int32(768))
	a = m.M
	if e == af {
		b = af
		c = 1
		goto a
	}
	B = e + 16
	aX = 0
	aY = aX
	ag = aX
I:
	cq = m.G1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq+412928+ag))))
	v = aY
	Q = cr | 65280
	u = ag + 1
J:
	if Q&1 == 0 {
		goto K
	}
	cs = m.G1
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs+412928+u))))
	*(*uint8)(unsafe.Add(a, uint32(B+v))) = uint8(ct)
	aZ = 1
	S = v + aZ
	T = u + aZ
L:
	if 768 <= uint32(S) {
		goto M
	}
	if Q&512 == 0 {
		aY = S
		ag = T
		goto I
	}
	v = S
	Q = int32(uint32(Q) >> 1)
	u = T
	goto J
M:
	if T != 528 {
		goto N
	}
	al = 0
	U = al
	am = al
	an = al
O:
	cx = m.G1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx+412784+U))))
	a3 = cy & 31
	a4 = 0
	V = m.Env.PyUnicode_DecodeUTF8(m, B+am, a3, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = V
	if V == a4 {
		W = V
		goto m
	}
	if uint32(an) < 3 {
		W = V
		goto m
	}
	m.Env.PyUnicode_InternInPlace(m, d+64)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(d)+64))
	W = cz
m:
	if W != 0 {
		goto P
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	b = 0
	c = 1
	goto a
K:
	a0 = u + 2
	cu = m.G1
	a1 = cu + 412928 + u
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	ah = a2 & 255
	C = int32(*(*uint8)(unsafe.Add(a, uint32(a1+1))))
	if a2 <= -1 {
		goto Q
	}
	ai = a0
	R = C
	aj = ah
o:
	ak = R + 3
	if ak == 0 {
		goto R
	}
	base.MemoryCopy(m, B+v, B+(v-(aj+R))+-3, ak)
R:
	S = ak + v
	T = ai
	goto L
Q:
	if !(base.I32_extend8_s(C) < 0) {
		ai = a0
		R = C & 31
		aj = C<<2&384 + ah
		goto o
	}
	cv = m.G1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv+412928+u+2))))
	ai = u + 3
	R = cw
	aj = C<<7&16256 + ah
	goto o
N:
	em = m.G1
	en = m.G6
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	m.Env.PyErr_SetString(m, eo, em+73750)
	a = m.M
	az = 0
	aA = 1
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		b = az
		c = aA
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		b = az
		c = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = az
	c = aA
	goto a
S:
	cB = m.G1
	X = B + a7
	a9 = m.Env.PyBytes_FromStringAndSize(m, X, int32(69))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[334]))) = a9
	if a9 == 0 {
		goto f
	}
	cC = m.G1
	ba = m.Env.PyBytes_FromStringAndSize(m, X+69, int32(165))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[335]))) = ba
	if ba == 0 {
		goto f
	}
	cD = m.G1
	bb = m.Env.PyBytes_FromStringAndSize(m, X+234, int32(69))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[336]))) = bb
	if bb == 0 {
		goto f
	}
	cE = m.G1
	bc = m.Env.PyBytes_FromStringAndSize(m, X+303, int32(165))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[337]))) = bc
	if bc == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto p
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ao = 108
T:
	bf = 1
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF+819508+ao)))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		goto U
	}
	bg = ao + 4
	if bg != 260 {
		ao = bg
		goto T
	}
	D = 0
	cI = m.G1
	bh = m.Env.PyLong_FromLong(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[338]))) = bh
	if bh == D {
		b = D
		c = bf
		goto a
	}
	ap = 1
	cJ = m.G1
	bi = m.Env.PyLong_FromLong(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[339]))) = bi
	if bi == 0 {
		b = D
		c = ap
		goto a
	}
	cK = m.G1
	bj = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[340]))) = bj
	if bj == 0 {
		b = D
		c = ap
		goto a
	}
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL != 0 {
		goto d
	}
	cM = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = cM
	bk = 1
	E = m.Env.PyTuple_Pack(m, bk, d)
	a = m.M
	if E == 0 {
		goto V
	}
	bl = m.G1
	bm = Fn5830(m, 0, bl+705920, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[341]))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		bp = bm
		goto W
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[341])))
	bp = cO
W:
	if bp != 0 {
		goto q
	}
V:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto q
	}
	b = 1
	c = bk
	goto a
P:
	cA = m.G1
	*(*int32)(unsafe.Add(a, uint32(cA+819508+U+108))) = W
	a7 = am + a3
	a8 = an + 1
	if a8 != 34 {
		U = U + 4
		am = a7
		an = a8
		goto O
	}
	goto S
f:
	ax = 0
	ay = 1
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		b = ax
		c = ay
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		b = ax
		c = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = ax
	c = ay
	goto a
d:
	b4 = 1
	b = b4
	c = b4
	goto a
e:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b2 {
		b = f
		c = s
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b3
	if b3 != 0 {
		b = f
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	b = f
	c = s
	goto a
b:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		b = f
		c = g
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		b = f
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = f
	c = g
	goto a
Y:
	ej = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+56))
	el = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Fn5839(m, w, ej, ek, el)
	a = m.M
	b = f
	c = 112
	goto a
U:
	b = 0
	c = bf
	goto a
q:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ != 0 {
		goto d
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[342])))
	if cS == 0 {
		goto Z
	}
	aq = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[327])))
	cU = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[343])))
	cV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[344])))
	cW = m.Env.PyObject_SetAttr(m, cT, cU, cV)
	a = m.M
	if cW < 0 {
		goto d
	}
Z:
	ar = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ar == 0 {
		goto d
	}
	cX = m.G1
	cY = m.Env.PyDict_GetItemString(m, ar, cX+14943)
	a = m.M
	if cY != 0 {
		goto aa
	}
	bq = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[327])))
	c0 = m.Env.PyDict_SetItemString(m, ar, bq+14943, cZ)
	a = m.M
	if c0 < 0 {
		goto d
	}
aa:
	i = m.G1
	as = m.G9
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[345]))) = as
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[346]))) = as
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[347]))) = as
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[348]))) = i + 819744
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[349]))) = i + 819736
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[350]))) = i + 819720
	c1 = Fn5831(m)
	a = m.M
	if c1 < 0 {
		goto d
	}
	c2 = Fn5832(m)
	a = m.M
	if c2 < 0 {
		goto d
	}
	f = 1
	c3 = Fn5833(m)
	a = m.M
	if !(0 <= c3) {
		b = f
		c = 1
		goto a
	}
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		b = f
		c = 4
		goto a
	}
	br = 4
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[351])))
	c6 = m.G5
	c7 = m.Env.PyDict_SetItem(m, j, c5, c6)
	a = m.M
	if c7 < 0 {
		g = br
		h = j
		goto b
	}
	F = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[352])))
	c9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[353])))
	da = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[328])))
	db = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[354])))
	k = Fn5834(m, F+705856, c8, c9, da, db)
	a = m.M
	if k == 0 {
		g = br
		h = j
		goto b
	}
	dc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k)
	a = m.M
	dd = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = at
	bs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bs {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bs + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = j
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	if G == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	bt = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[328])))
	df = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[352])))
	dg = m.Env.PyDict_SetItem(m, de, df, k)
	a = m.M
	if !(0 <= dg) {
		s = 4
		t = k
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto r
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		b = f
		c = 21
		goto a
	}
	bw = 21
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[351])))
	dj = m.G5
	dk = m.Env.PyDict_SetItem(m, l, di, dj)
	a = m.M
	if dk < 0 {
		s = bw
		t = l
		goto e
	}
	H = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[356])))
	dm = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[353])))
	dn = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[328])))
	do = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[357])))
	n = Fn5834(m, H+705872, dl, dm, dn, do)
	a = m.M
	if n == 0 {
		s = bw
		t = l
		goto e
	}
	dp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	dq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = au
	bx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bx {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bx + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = l
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
	if I == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	by = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[328])))
	ds = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[356])))
	dt = m.Env.PyDict_SetItem(m, dr, ds, n)
	a = m.M
	if !(0 <= dt) {
		g = 21
		h = n
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bz {
		goto s
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
	if bA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		b = f
		c = 57
		goto a
	}
	bB = 57
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[351])))
	dw = m.G5
	dx = m.Env.PyDict_SetItem(m, o, dv, dw)
	a = m.M
	if dx < 0 {
		g = bB
		h = o
		goto b
	}
	J = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[358])))
	dz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[353])))
	dA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[328])))
	dB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[359])))
	p = Fn5834(m, J+705888, dy, dz, dA, dB)
	a = m.M
	if p == 0 {
		g = bB
		h = o
		goto b
	}
	dC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	dD = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = av
	bC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bC {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bC + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = o
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
	if K == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	bD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[328])))
	dF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[358])))
	dG = m.Env.PyDict_SetItem(m, dE, dF, p)
	a = m.M
	if !(0 <= dG) {
		s = 57
		t = p
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		b = f
		c = 74
		goto a
	}
	bG = 74
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[351])))
	dJ = m.G5
	dK = m.Env.PyDict_SetItem(m, q, dI, dJ)
	a = m.M
	if dK < 0 {
		s = bG
		t = q
		goto e
	}
	L = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[360])))
	dM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[353])))
	dN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[328])))
	dO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[361])))
	r = Fn5834(m, L+705904, dL, dM, dN, dO)
	a = m.M
	if r == 0 {
		s = bG
		t = q
		goto e
	}
	dP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	dQ = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = aw
	bH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bH + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(r)+68)) = q
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 1
	if N == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	bI = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[328])))
	dS = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[360])))
	dT = m.Env.PyDict_SetItem(m, dR, dS, r)
	a = m.M
	if !(0 <= dT) {
		g = 74
		h = r
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto u
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	if bK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5835(m, w, d+60, d+56, d+52)
	a = m.M
	bL = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[363])))
	x = Fn5836(m, dV, d+64)
	a = m.M
	if x == 0 {
		goto v
	}
	dW = Fn5837(m, x)
	a = m.M
	if dW < 0 {
		goto v
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		goto w
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bN
	if bN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	dX = *(*int32)(unsafe.Add(a, uint32(d)+60))
	Fn5828(m, dX)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(d)+56))
	Fn5828(m, dY)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Fn5828(m, dZ)
	a = m.M
af:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[356])))
	y = Fn5840(m, d7)
	a = m.M
	if y != 0 {
		goto ag
	}
	b = f
	c = 117
	goto a
v:
	Fn5828(m, x)
	a = m.M
	d0 = m.G3
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = Fn5838(m, w, d1)
	a = m.M
	if d2 == 0 {
		goto Y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w)+88))
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = bO
	if Y == bO {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bP {
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bQ
	if bQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Fn5839(m, w, d3, d4, d5)
	a = m.M
	goto af
ag:
	bR = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[328])))
	d9 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[353])))
	ea = m.Env.PyDict_SetItem(m, d8, d9, y)
	a = m.M
	if !(0 <= ea) {
		g = 117
		h = y
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto x
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[352])))
	z = Fn5840(m, ec)
	a = m.M
	if z == 0 {
		b = f
		c = 118
		goto a
	}
	bU = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[328])))
	ee = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[364])))
	ef = m.Env.PyDict_SetItem(m, ed, ee, z)
	a = m.M
	if !(0 <= ef) {
		g = 118
		h = z
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bV {
		goto y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	if bW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		goto d
	}
	bX = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[328])))
	eh = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[365])))
	ei = m.Env.PyDict_SetItem(m, eg, eh, A)
	a = m.M
	if !(0 <= ei) {
		g = 1
		h = A
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bY {
		goto c
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bZ
	if bZ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
C:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et != 0 {
		goto c
	}
	eu = m.G1
	ev = m.G3
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	m.Env.PyErr_SetString(m, ew, eu+14938)
	a = m.M
	goto c
E:
	cd = 0
	goto F
}
func Fn7406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, cN, b, aF, Q, aG, ae, aH, af, aI, ag, aJ, cO, cP, ah, aK int32
	var ai, aL, aj, aM, R, cQ, cR, cS, cT, cU, aN, aO, ak, al, cV, am int32
	var an, u, v, cW, cX, cY, cZ, aP, w, ao, ap, d, aQ, aR, aS, c0 int32
	var aq, c1, A, aT, aU, c2, c3, c4, aV, aW, e, c5, aX, c6, aY, c7 int32
	var c8, g, S, aZ, c9, da, ar, as, a0, a1, a2, a3, a4, B, x, a5 int32
	var y, a6, a7, a8, a9, ba, bb, bc, bd, db, at, dc, C, be, bf, dd int32
	var de, df, bg, bh, bi, h, dg, bj, dh, bk, di, dj, i, bl, bm, dk int32
	var dl, au, av, bn, bo, bp, bq, br, D, z, bs, o, bt, bu, bv, bw int32
	var aw, j, dm, dn, do, dp, dq, ax, bx, by, bz, bA, dr, bB, T, ds int32
	var dt, du, bC, f, dv, bD, U, dw, dx, dy, bE, n, bF, dz, dA, bG int32
	var dB, dC, bH, bI, bJ, bK, bL, E, bM, bN, bO, bP, dD, dE, F, bQ int32
	var bR, bS, bT, bU, bV, bW, dF, ay, dG, G, bX, bY, dH, dI, dJ, bZ int32
	var p, dK, b0, b1, b2, dL, az, dM, H, b3, b4, dN, dO, dP, b5, q int32
	var dQ, b6, b7, b8, dR, aA, dS, I, b9, ca, dT, dU, dV, cb, r, cc int32
	var cd, ce, cf, dW, aB, dX, J, cg, ch, dY, dZ, d0, ci, s, d1, cj int32
	var ck, cl, cm, cn, V, aC, aD, co, cp, K, L, cq, cr, W, cs, k int32
	var l, ct, cu, cv, cw, c, cx, N, cy, cz, t, X, cA, cB, Y, cC int32
	var cD, Z, cE, cF, O, aa, d2, d3, d4, ab, cG, cH, ac, cI, cJ, ad int32
	var cK, cL, cM, P int32
	var d5, d6 int64
	_, _ = cS, d4
	aE = 0
	cN = m.G0
	b = cN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aF = m.G1
	d5 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[366])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[367])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d6
	if l3 == aE {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto d
	}
	if Q == 0 {
		goto s
	}
	aG = l1 + l2<<2
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 42324
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 24710
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, R+98279, b)
	a = m.M
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cI {
		goto j
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cJ
	if cJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cK {
		goto k
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cL
	if cL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	cM = m.G1
	Fn7320(m, cM+42316, 196, cM+2004)
	a = m.M
	P = 0
f:
	m.G0 = b + 96
	return P
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab == 0 {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cG {
		goto e
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cH
	if cH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 42324
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 24710
	d2 = m.G10
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, aa+98279, b+32)
	a = m.M
	goto d
ah:
	O = v + 2
	goto c
ai:
	O = v + 3
	goto c
aj:
	O = l2 + al
	goto c
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto ak
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aQ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aQ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
am:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ao
	aS = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[368])))
	aq = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[369])))
	c1 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c0, aq, c1)
	a = m.M
	if A == 0 {
		goto an
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		e = A
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aT + 1
	e = A
v:
	c5 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[370])))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if aY == 0 {
		goto ao
	}
	c7 = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, e, aX)
	a = m.M
	g = c7
ap:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto aq
	}
	if 1073741823 < S {
		goto w
	}
	aZ = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	da = m.G43
	if c9 == da {
		goto ar
	}
	a4 = b + 84
	B = g
	x = 0
	a5 = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	y = Fn7319(m, B, a4, a5)
	a = m.M
	if x == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto x
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	if y != 0 {
		goto at
	}
	c = 199
a:
	cx = m.G1
	Fn7320(m, cx+42316, c, cx+2004)
	a = m.M
y:
	N = 0
z:
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		t = N
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		t = N
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = N
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cA {
		goto n
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cB
	if cB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		P = t
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cE {
		P = t
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cF
	if cF != 0 {
		P = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	P = t
	goto f
A:
	aN = 3
	aO = l2 & aN
	if aO == aN {
		an = l2
		goto au
	}
	ak = b + 56 + l2<<2
	al = 0
av:
	cV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cV == 0 {
		goto aj
	}
	am = al + 1
	if aO^am != 3 {
		ak = ak + 4
		al = am
		goto av
	}
	an = l2 + am
au:
	if uint32(l2) < 3 {
		goto g
	}
	u = b + 56 + an<<2
	v = an
aw:
	cW = *(*int32)(unsafe.Add(a, uint32(u)))
	if cW == 0 {
		O = v
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cX != 0 {
		goto ax
	}
	O = v + 1
	goto c
ae:
	cT = m.G1
	cU = Fn7360(m, l3, aG, b+80, b+56, l2, Q, cT+42324)
	a = m.M
	if cU < 0 {
		goto d
	}
	goto A
s:
	if l2 != 3 {
		goto ag
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aK {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aL + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aM {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aM + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	goto g
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aJ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aJ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	cO = m.G1
	cP = Fn7360(m, l3, aG, b+80, b+56, l2, Q, cO+42324)
	a = m.M
	if cP < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto A
u:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aI {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aI + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto t
af:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aH {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	goto u
ax:
	cY = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cY == 0 {
		goto ah
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cZ == 0 {
		goto ai
	}
	aP = v + 4
	if aP != 3 {
		u = u + 16
		v = aP
		goto aw
	}
	goto g
ak:
	aW = m.G1
	Fn7320(m, aW+42316, 198, aW+2004)
	a = m.M
	t = 0
	goto m
an:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto B
	}
	c2 = m.G11
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, aU, c3)
	a = m.M
	if c4 != 0 {
		goto aE
	}
	c = 199
	goto a
B:
	aV = Fn7326(m, aq)
	a = m.M
	if aV != 0 {
		e = aV
		goto v
	}
	c = 199
	goto a
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ao:
	c8 = m.Env.PyObject_GetAttr(m, e, aX)
	a = m.M
	g = c8
	goto ap
C:
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	c = cw
	goto a
b:
	ct = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ct {
		c = l
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cu
	if cu != 0 {
		c = l
		goto a
	}
	cv = k
	cw = l
	goto C
h:
	cs = m.G1
	Fn7320(m, cs+42316, W, cs+2004)
	a = m.M
	goto y
p:
	cq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cq {
		W = L
		goto h
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cr
	if cr != 0 {
		W = L
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	W = L
	goto h
D:
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		goto E
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cp
	if cp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	if aC == 0 {
		W = aD
		goto h
	}
	K = aC
	L = aD
	goto p
aF:
	bW = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[368])))
	ay = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[369])))
	dG = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dF, ay, dG)
	a = m.M
	if G == 0 {
		goto aG
	}
	bX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bX {
		p = G
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bX + 1
	p = G
F:
	dK = m.Env.PyObject_DelItem(m, p, d)
	a = m.M
	if 0 <= dK {
		goto aH
	}
	k = p
	l = 203
	goto b
G:
	dr = m.G1
	bB = 202
	T = m.Env.PyObject_Str(m, d)
	a = m.M
	if T == 0 {
		c = bB
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[371])))
	dt = *(*int32)(unsafe.Add(a, uint32(T)+4))
	du = m.G17
	if dt == du {
		f = T
		goto aI
	}
	bC = Fn7381(m, T, ds)
	a = m.M
	if bC == 0 {
		c = bB
		goto a
	}
	f = bC
aI:
	dv = m.G1
	bD = 202
	U = m.Env.PyObject_Str(m, w)
	a = m.M
	if U == 0 {
		K = f
		L = bD
		goto p
	}
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[371])))
	dx = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dy = m.G17
	if dx == dy {
		n = U
		goto aJ
	}
	bE = Fn7381(m, U, dw)
	a = m.M
	if bE == 0 {
		K = f
		L = bD
		goto p
	}
	n = bE
aJ:
	bF = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	bG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	dB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bI = 25
	bJ = 31
	bK = 2
	bL = 7
	E = Fn7382(m, b+80, 4, dB+dC+33, bH<<(uint(bI)%32)>>(uint(bJ)%32)+int32(uint32(bH)>>(uint(bK)%32))&bL|(bG<<(uint(bI)%32)>>(uint(bJ)%32)+int32(uint32(bG)>>(uint(bK)%32))&bL))
	a = m.M
	if E != 0 {
		goto aK
	}
	V = n
	aC = f
	aD = 201
	goto D
q:
	dg = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[370])))
	dh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bk == 0 {
		goto aL
	}
	di = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, h, bj)
	a = m.M
	i = di
aM:
	if i != 0 {
		goto aN
	}
	V = h
	aC = 0
	aD = 200
	goto D
aq:
	if 1073741823 < S {
		goto H
	}
	bh = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	bi = m.G1
	Fn7320(m, bi+42316, 199, bi+2004)
	a = m.M
	goto y
ar:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + 1
aO:
	a1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a1 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a1 + 1
aP:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	a4 = b + 80
	B = ar
	x = as
	a5 = 2
	goto as
at:
	ba = Fn7372(m, y, w)
	a = m.M
	if !(0 <= ba) {
		k = y
		l = 199
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		goto J
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	if ba != 0 {
		goto G
	}
	bd = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[368])))
	at = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[374])))
	dc = *(*int32)(unsafe.Add(a, uint32(at)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, db, at, dc)
	a = m.M
	if C == 0 {
		goto aQ
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		h = C
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = be + 1
	h = C
	goto q
aQ:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto K
	}
	dd = m.G11
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bf, de)
	a = m.M
	if df != 0 {
		goto aR
	}
	c = 200
	goto a
K:
	bg = Fn7326(m, at)
	a = m.M
	if bg != 0 {
		h = bg
		goto q
	}
	c = 200
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aL:
	dj = m.Env.PyObject_GetAttr(m, h, bj)
	a = m.M
	i = dj
	goto aM
aN:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	dk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dl = m.G43
	if dk == dl {
		goto aS
	}
	br = b + 84
	D = i
	z = 0
	bs = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	o = Fn7319(m, D, br, bs)
	a = m.M
	if z == 0 {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		goto M
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	aw = 200
	if o == 0 {
		c = aw
		goto a
	}
	j = m.Env.PyObject_RichCompare(m, o, d, int32(3))
	a = m.M
	if j == 0 {
		k = o
		l = aw
		goto b
	}
	dm = m.G31
	if j == dm {
		goto N
	}
	dn = m.G30
	if j == dn {
		goto N
	}
	do = m.G5
	if j != do {
		goto aU
	}
N:
	dp = m.G31
	ax = base.B2i32(j == dp)
aV:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto O
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	if ax < 0 {
		k = o
		l = aw
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	if ax == 0 {
		goto aF
	}
	goto G
aS:
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bn {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bn + 1
aW:
	bo = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bo {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bo + 1
aX:
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto Q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	br = b + 80
	D = au
	z = av
	bs = 2
	goto aT
aU:
	dq = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	ax = dq
	goto aV
aK:
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto S
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	dD = m.G25
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	F = Fn7319(m, dE, b+76, -2147483647)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bQ {
		goto T
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	if bR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	bS = 201
	if F == 0 {
		c = bS
		goto a
	}
	Fn7361(m, F, 0)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		c = bS
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bU
	bV = 201
	if bU != 0 {
		c = bV
		goto a
	}
	cv = F
	cw = bV
	goto C
aG:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto U
	}
	dH = m.G11
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, bY, dI)
	a = m.M
	if dJ != 0 {
		goto aY
	}
	c = 203
	goto a
U:
	bZ = Fn7326(m, ay)
	a = m.M
	if bZ != 0 {
		p = bZ
		goto F
	}
	c = 203
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aH:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		goto V
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1
	if b1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	b2 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[368])))
	az = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[374])))
	dM = *(*int32)(unsafe.Add(a, uint32(az)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dL, az, dM)
	a = m.M
	if H == 0 {
		goto aZ
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b3 {
		q = H
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b3 + 1
	q = H
W:
	dQ = m.Env.PyObject_DelItem(m, q, w)
	a = m.M
	if 0 <= dQ {
		goto a0
	}
	k = q
	l = 204
	goto b
aZ:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto X
	}
	dN = m.G11
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, b4, dO)
	a = m.M
	if dP != 0 {
		goto a1
	}
	c = 204
	goto a
X:
	b5 = Fn7326(m, az)
	a = m.M
	if b5 != 0 {
		q = b5
		goto W
	}
	c = 204
	goto a
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
a0:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b6 {
		goto Y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	if b7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	b8 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[368])))
	aA = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[375])))
	dS = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aA, dS)
	a = m.M
	if I == 0 {
		goto a2
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b9 {
		r = I
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b9 + 1
	r = I
Z:
	cc = m.Env.PySequence_Contains(m, r, w)
	a = m.M
	if 0 <= cc {
		goto a3
	}
	k = r
	l = 205
	goto b
a2:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto aa
	}
	dT = m.G11
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, ca, dU)
	a = m.M
	if dV != 0 {
		goto a4
	}
	c = 205
	goto a
aa:
	cb = Fn7326(m, aA)
	a = m.M
	if cb != 0 {
		r = cb
		goto Z
	}
	c = 205
	goto a
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
a3:
	cd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cd {
		goto ab
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ce
	if ce != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	if cc != 1 {
		goto i
	}
	cf = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[368])))
	aB = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[375])))
	dX = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dW, aB, dX)
	a = m.M
	if J == 0 {
		goto a5
	}
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		s = J
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cg + 1
	s = J
ac:
	d1 = m.Env.PyObject_DelItem(m, s, w)
	a = m.M
	if 0 <= d1 {
		goto a6
	}
	k = s
	l = 206
	goto b
i:
	cl = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < cm {
		N = cl
		goto z
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = cm + 1
	N = cn
	goto z
a5:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto ad
	}
	dY = m.G11
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, ch, dZ)
	a = m.M
	if d0 != 0 {
		goto a7
	}
	c = 206
	goto a
ad:
	ci = Fn7326(m, aB)
	a = m.M
	if ci != 0 {
		s = ci
		goto ac
	}
	c = 206
	goto a
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
a6:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	if ck != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto i
}
func Fn9073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, G, ay, n, H, u, I, v, J, w, az, aA, x, K, y int32
	var L, o, aB, aC, aD, z, aE, aF, N, A, B, O, aG, P, Q, C int32
	var h, i, aH, aI, aJ, aK, R, e, d, f, aL, aM, aN, S, T, U int32
	var p, D, aO, aP, aQ, V, W, aR, aS, c, X, Y, Z, aT, aU, q int32
	var aa, E, ab, ac, ad, ae, af, aV, ag, aW, ah, aX, aY, ai, aj, ak int32
	var al, am, an, F, j, ao, ap, g, aq, ar, k, r, aZ, a0, a1, s int32
	var as, at, t, au, av, aw, l int32
	var a2 int64
	_, _ = aD, a1
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	a2 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+98279, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	aw = m.G1
	Fn9025(m, aw+79422, 100, aw+1150)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 24710
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+98279, b+32)
	a = m.M
	goto b
t:
	k = h + 2
	goto a
u:
	k = h + 3
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto v
	}
	aL = m.G1
	aM = m.G6
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+46286)
	a = m.M
l:
	an = m.G1
	Fn9025(m, an+79422, 101, an+1150)
	a = m.M
	F = 0
	if d == F {
		g = F
		goto g
	}
	j = F
h:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		g = j
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		g = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = j
g:
	if e == 0 {
		l = g
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		l = g
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = g
	goto d
m:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto w
	}
	A = l2
	B = b + 56 + l2<<2
	O = N
x:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if aG == 0 {
		k = A
		goto a
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto x
	}
	C = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = C
	i = b + 56 + C<<2
y:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if aH == 0 {
		k = h
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aI != 0 {
		goto z
	}
	k = h + 1
	goto a
q:
	z = 0
	aE = m.G1
	aF = Fn9066(m, l3, H, b+64, z, b+56, l2, n, aE+81865, z)
	a = m.M
	if aF < z {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = 0
	az = m.G1
	aA = Fn9066(m, l3, H, b+64, w, b+56, l2, n, az+81865, w)
	a = m.M
	if aA < w {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto k
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aJ == 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aK == 0 {
		goto u
	}
	R = h + 4
	if R != 2 {
		h = R
		i = i + 16
		goto y
	}
	goto e
v:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	T = b + 68
	U = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[378])))
	D = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[379])))
	if D != aO {
		goto F
	}
	V = 24
G:
	W = *(*int32)(unsafe.Add(a, uint32(p+V)))
	if W == 0 {
		goto n
	}
	aR = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, T, -2147483646, 0)
	a = m.M
	c = aR
H:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if c == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto i
	}
	E = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		ac = E
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab
J:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if q == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	aV = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[381])))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if ah == 0 {
		goto K
	}
	aX = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, d, ag, e)
	a = m.M
	ai = aX
L:
	if -1 < ai {
		goto M
	}
	aj = m.G1
	Fn9025(m, aj+79422, 102, aj+1150)
	a = m.M
	j = 0
	goto h
n:
	aS = m.Env.PyObject_VectorcallDict(m, p, T, int32(-2147483646), int32(0))
	a = m.M
	c = aS
	goto H
F:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if aP&8 == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+28))
	V = aQ
	goto G
K:
	aY = m.Env.PyObject_SetAttr(m, d, ag, e)
	a = m.M
	ai = aY
	goto L
M:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		j = ak
		goto h
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	j = am
	goto h
}
