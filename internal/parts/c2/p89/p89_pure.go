//go:build !arm64 && !amd64

package p89

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p88"
	"unsafe"
)

func Fn238(m *base.Module) int32 {
	a := m.M
	var aD, b, O, c, s, aE, aF, aG, aH, aI, aJ, aK, P, t, aL, aM int32
	var aN, aO, aP, aQ, aR, Q, w, aS, aT, aU, aV, aW, aX, R, C, aY int32
	var aZ, a0, a1, a2, S, T, J, a3, a4, a5, a6, U, x, a7, a8, a9 int32
	var ba, bb, bc, V, D, bd, be, bf, bg, bh, W, e, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, X, n, bw, bx, by, bz int32
	var bA, bB, bC, bD, Y, i, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var Z, j, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, aa, f, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, ab, d, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, ac, E, cp, cq, cr int32
	var cs, ct, ad, o, cu, cv, cw, cx, cy, cz, cA, cB, ae, u, cC, cD int32
	var cE, cF, cG, cH, cI, af, y, cJ, cK, cL, cM, cN, cO, ag, F, cP int32
	var cQ, cR, cS, cT, ah, G, cU, cV, cW, cX, cY, ai, p, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, aj, q, c7, c8, c9, da, db, dc, dd, de, ak int32
	var g, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, al, r int32
	var ds, dt, du, dv, dw, dx, dy, dz, am, l, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, an, H, dJ, dK, dL, dM, dN, ao, h, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, ap, z, d0, d1, d2, d3, d4, d5 int32
	var aq, A, d6, d7, d8, d9, ea, eb, ar, as, K, ec, ed, ee, ef, at int32
	var v, eg, eh, ei, ej, ek, el, em, au, B, en, eo, ep, eq, er, es int32
	var av, k, et, aw, eu, ev, ew, ex, ey, ez, eA, eB, ax, ay, az, L int32
	var aA, N, aB, aC, I int32
	var eC, eD int64
	aD = m.G0
	b = aD - 176
	m.G0 = b
	O = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		I = O
		goto b
	}
	s = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
	P = Fn261(m, b+124, b+128, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7]))) = P
	if P == 0 {
		goto a
	}
	t = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[12])))
	aR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[13])))
	Q = Fn261(m, b+120, b+128, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[14]))) = Q
	if Q == 0 {
		goto a
	}
	w = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	aW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[18])))
	aX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[19])))
	R = Fn261(m, b+116, b+128, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[20]))) = R
	if R == 0 {
		goto a
	}
	C = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[23])))
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[24])))
	S = Fn261(m, b+112, b+128, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[25]))) = S
	if S == 0 {
		goto a
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	J = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4])))
	a5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[27])))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[28])))
	U = Fn261(m, b+108, b+128, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[29]))) = U
	if U == T {
		goto a
	}
	x = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	bb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[33])))
	bc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
	V = Fn261(m, b+104, b+128, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[35]))) = V
	if V == 0 {
		goto a
	}
	D = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	bg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[27])))
	bh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[38])))
	W = Fn261(m, b+100, b+128, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[39]))) = W
	if W == 0 {
		goto a
	}
	e = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	X = Fn261(m, b+96, b+128, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))) = X
	if X == 0 {
		goto a
	}
	n = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[55])))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[56])))
	Y = Fn261(m, b+92, b+128, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[57]))) = Y
	if Y == 0 {
		goto a
	}
	i = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	Z = Fn261(m, b+88, b+128, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[64]))) = Z
	if Z == 0 {
		goto a
	}
	j = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	bX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	aa = Fn261(m, b+84, b+128, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71]))) = aa
	if aa == 0 {
		goto a
	}
	f = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b3
	eC = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eC
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4])))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	ab = Fn261(m, b+80, b+128, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83]))) = ab
	if ab == 0 {
		goto a
	}
	d = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	eD = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_rotl(eD, int64(32))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	co = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	ac = Fn261(m, b+76, b+128, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94]))) = ac
	if ac == 0 {
		goto a
	}
	E = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	cs = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[96])))
	ct = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[97])))
	ad = Fn261(m, b+72, b+128, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[98]))) = ad
	if ad == 0 {
		goto a
	}
	o = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	cA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[103])))
	cB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[104])))
	ae = Fn261(m, b+68, b+128, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[105]))) = ae
	if ae == 0 {
		goto a
	}
	u = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	cH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[107])))
	cI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[108])))
	af = Fn261(m, b+64, b+128, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[109]))) = af
	if af == 0 {
		goto a
	}
	y = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	cN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[112])))
	cO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[113])))
	ag = Fn261(m, b+60, b+128, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[114]))) = ag
	if ag == 0 {
		goto a
	}
	F = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	cS = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[116])))
	cT = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[117])))
	ah = Fn261(m, b+56, b+128, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[118]))) = ah
	if ah == 0 {
		goto a
	}
	G = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	cX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[121])))
	cY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[122])))
	ai = Fn261(m, b+52, b+128, cW, cX, cY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[123]))) = ai
	if ai == 0 {
		goto a
	}
	p = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[129])))
	c6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[130])))
	aj = Fn261(m, b+48, b+128, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[131]))) = aj
	if aj == 0 {
		goto a
	}
	q = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = da
	db = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4])))
	dd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[135])))
	de = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[136])))
	ak = Fn261(m, b+44, b+128, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[137]))) = ak
	if ak == 0 {
		goto a
	}
	g = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	dq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	dr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	al = Fn261(m, b+40, b+128, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145]))) = al
	if al == 0 {
		goto a
	}
	r = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	dy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[147])))
	dz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[148])))
	am = Fn261(m, b+36, b+128, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[149]))) = am
	if am == 0 {
		goto a
	}
	l = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	dH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153])))
	dI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[154])))
	an = Fn261(m, b+32, b+128, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155]))) = an
	if an == 0 {
		goto a
	}
	H = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	dM = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[158])))
	dN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[159])))
	ao = Fn261(m, b+28, b+128, dL, dM, dN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[160]))) = ao
	if ao == 0 {
		goto a
	}
	h = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	dX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	dY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dZ
	ap = Fn261(m, b+24, b+128, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168]))) = ap
	if ap == 0 {
		goto a
	}
	z = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	d4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[170])))
	d5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[171])))
	aq = Fn261(m, b+20, b+128, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[172]))) = aq
	if aq == 0 {
		goto a
	}
	A = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	ea = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[33])))
	eb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[175])))
	ar = Fn261(m, b+16, b+128, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[176]))) = ar
	if ar == 0 {
		goto a
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	K = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	ee = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[178])))
	ef = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[179])))
	at = Fn261(m, b+12, b+128, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[180]))) = at
	if at == as {
		goto a
	}
	v = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	el = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[185])))
	em = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[186])))
	au = Fn261(m, b+8, b+128, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[187]))) = au
	if au == 0 {
		goto a
	}
	B = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	er = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[185])))
	es = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[189])))
	av = Fn261(m, b+4, b+128, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[190]))) = av
	if av == 0 {
		goto a
	}
	k = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = et
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aw
	eu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	eA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[195])))
	eB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[196])))
	ax = Fn261(m, b, b+128, ez, eA, eB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[197]))) = ax
	if ax == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		I = 0
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	L = 0
	if az == L {
		aC = L
		goto c
	}
	I = L
b:
	m.G0 = b + 176
	return I
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = aC
	goto b
a:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		I = O
		goto b
	}
	N = -1
	aB = aA + N
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		I = N
		goto b
	}
	aC = N
	goto c
}
func Fn345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cb = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cb
	eF = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[199])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G + 51391
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G + 27635
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, G+124861, c+32)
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
	Fn249(m, b7+51384, 32, b7+3523)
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
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = T + 51391
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = T + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = T + 27635
	eC = m.G15
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, T+124861, c+64)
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
	co = m.G10
	if u != co {
		goto V
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cp = m.G10
	if aM != cp {
		goto W
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+8))
	eH = *(*float64)(unsafe.Add(a, uint32(f)+8))
	cq = m.G18
	if base.F64_gt(eH, eG) == 0 {
		goto c
	}
	d = cq
a:
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c7 = m.G10
	if y != c7 {
		goto X
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c8 = m.G10
	if a7 != c8 {
		goto Y
	}
	eI = *(*float64)(unsafe.Add(a, uint32(b)+8))
	eJ = *(*float64)(unsafe.Add(a, uint32(f)+8))
	c9 = m.G18
	if base.F64_lt(eJ, eI) == 0 {
		goto d
	}
	e = c9
b:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dQ = m.G10
	if bt != dQ {
		goto Z
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dR = m.G10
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
	Fn249(m, bY+51384, 36, bY+3523)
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
	ci = Fn346(m, l3, aC, c+88, c+104, l2, F, ch+51391)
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
	cd = Fn346(m, l3, aC, c+88, c+104, l2, F, cc+51391)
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
	c6 = m.G17
	o = c6
	goto w
J:
	c5 = m.G18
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
	c4 = m.G17
	d = c4
	goto a
V:
	cx = m.G26
	if u != cx {
		goto am
	}
	if f == b {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cy = m.G26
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
	cr = m.G26
	if aM != cr {
		goto e
	}
	q = *(*float64)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(ad) {
		goto as
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ct = m.G18
	if base.F64_gt(q, base.F64_convert_i32_s(cs*(1-ad&3))) == 0 {
		goto c
	}
	d = ct
	goto a
as:
	if uint64(base.I64_reinterpret_f64(q)<<1) < 18437736874454810624 {
		goto at
	}
	cu = m.G18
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
	cv = m.G18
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
	cw = m.G18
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
	cI = m.G27
	if u != cI {
		goto av
	}
	if f == b {
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cK = m.G27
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
	cM = m.G17
	cN = m.G18
	if 0 < aX {
		goto ax
	}
	aY = cM
ay:
	d = aY
	goto a
an:
	cC = m.G10
	if aO != cC {
		goto e
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(ak) {
		goto az
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cE = m.G18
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
	cz = m.G18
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
	cF = m.G18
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
	cG = m.G18
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		d = cG
		goto a
	}
	goto e
aB:
	cH = m.G18
	if aW == 0 {
		d = cH
		goto a
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto e
	}
	goto c
av:
	cO = m.G31
	if u != cO {
		goto aC
	}
	if f == b {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cP = m.G31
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
	cQ = m.G18
	if H == 0 {
		goto c
	}
	d = cQ
	goto a
ax:
	aY = cN
	goto ay
aC:
	cX = m.G32
	if u != cX {
		goto e
	}
	if f == b {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cY = m.G32
	if a2 != cY {
		goto aH
	}
	cZ = Fn348(m, f, b)
	a = m.M
	d = cZ
	goto a
aD:
	cV = m.G32
	if aZ != cV {
		goto e
	}
	cW = Fn347(m, f, b)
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
	cU = m.G18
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
	c0 = m.G31
	if a2 != c0 {
		goto e
	}
	c1 = Fn349(m, f, b)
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
	dP = m.G17
	p = dP
	goto y
L:
	dO = m.G18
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
	dN = m.G17
	e = dN
	goto b
X:
	dg = m.G26
	if y != dg {
		goto aM
	}
	if f == b {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dh = m.G26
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
	da = m.G26
	if a7 != da {
		goto f
	}
	s = *(*float64)(unsafe.Add(a, uint32(f)+8))
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(an) {
		goto aS
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dc = m.G18
	if base.F64_lt(s, base.F64_convert_i32_s(db*(1-an&3))) == 0 {
		goto d
	}
	e = dc
	goto b
aS:
	if uint64(base.I64_reinterpret_f64(s)<<1) < 18437736874454810624 {
		goto aT
	}
	dd = m.G18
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
	de = m.G18
	if base.F64_lt(s, float64(1.073741824e+09)) == 0 {
		goto f
	}
	e = de
	goto b
aU:
	df = m.G18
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
	dr = m.G27
	if y != dr {
		goto aV
	}
	if f == b {
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dt = m.G27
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
	dl = m.G10
	if a9 != dl {
		goto f
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(au) {
		goto aW
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dn = m.G18
	if base.F64_gt(t, base.F64_convert_i32_s(dm*(1-au&3))) == 0 {
		goto d
	}
	e = dn
	goto b
aO:
	di = m.G18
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
	do = m.G18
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
	dp = m.G18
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
	dq = m.G18
	if base.F64_gt(t, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	e = dq
	goto b
aV:
	dx = m.G31
	if y != dx {
		goto aZ
	}
	if f == b {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dy = m.G31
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
	dz = m.G18
	if K != 0 {
		goto d
	}
	e = dz
	goto b
M:
	dv = m.G17
	dw = m.G18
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
	dG = m.G32
	if y != dG {
		goto f
	}
	if f == b {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dH = m.G32
	if bn != dH {
		goto a6
	}
	dI = Fn351(m, f, b)
	a = m.M
	e = dI
	goto b
a0:
	dE = m.G32
	if bk != dE {
		goto f
	}
	dF = Fn350(m, f, b)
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
	dD = m.G18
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
	dJ = m.G31
	if bn != dJ {
		goto f
	}
	dK = Fn352(m, f, b)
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
	ec = m.G26
	if bt != ec {
		goto a9
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ed = m.G26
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
	dT = m.G26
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
	dY = m.G10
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
	d0 = m.G33
	bB = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	if d0 != bB {
		g = bB
		goto g
	}
	d1 = m.G33
	bC = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bC {
		goto r
	}
	d2 = m.G33
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = bD
	if bD != 0 {
		goto r
	}
	d3 = m.G33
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
	d9 = m.G15
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, d8+125165, c)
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
	en = m.G33
	bO = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	if en != bO {
		g = bO
		goto g
	}
	eo = m.G33
	bP = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < bP {
		goto s
	}
	ep = m.G33
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = bQ
	if bQ != 0 {
		goto s
	}
	eq = m.G33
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
	ew = m.G15
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ev+125165, c+16)
	a = m.M
	h = e
	goto h
ba:
	ek = m.G10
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
	ei = m.G26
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
func Fn383(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn2591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	df = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = df
	ev = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[203])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 87172
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27635
	dm = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto am
	}
	bu = v + 6745
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	if l2 < 4 {
		goto ao
	}
	bv = 6
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv
	dn = m.G15
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, v+124861, b)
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
	Fn2451(m, dd+86851, 453, dd+3214)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 87172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 27635
	es = m.G15
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, am+124861, b+32)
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
	ds = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[204])))
	aM = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[208])))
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
	dD = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[204])))
	aN = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[209])))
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
	dN = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[204])))
	aP = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[205])))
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
	d = Fn2592(m, l, x)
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
	Fn2451(m, cG+86851, Z, cG+3214)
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
	dh = Fn2537(m, l3, l1+l2<<2, b+64, b+96, l2, at, dg+87172)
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
	bu = v + 7219
	goto an
ao:
	bv = 4
	goto ap
x:
	cK = m.G1
	Fn2451(m, cK+86851, a8, cK+3214)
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
	du = m.G22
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
	bB = Fn2454(m, aM)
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
	dF = m.G22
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
	bI = Fn2454(m, aN)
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
	dP = m.G22
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bN, dQ)
	a = m.M
	if dR == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bO = Fn2454(m, aP)
	a = m.M
	if bO == 0 {
		goto f
	}
	l = bO
	goto I
aw:
	dS = m.G18
	if d == dS {
		goto S
	}
	dT = m.G17
	if d == dT {
		goto S
	}
	dU = m.G5
	if d != dU {
		goto aZ
	}
S:
	dV = m.G18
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
	d2 = m.G18
	if c == d2 {
		goto V
	}
	d3 = m.G17
	if c == d3 {
		goto V
	}
	d4 = m.G5
	if c != d4 {
		goto a0
	}
V:
	d5 = m.G18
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
	d6 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[204])))
	aS = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[210])))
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
	e = Fn2592(m, n, w)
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
	dX = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[204])))
	aR = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[206])))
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
	X = Fn2593(m, x, o)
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
	dZ = m.G22
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, bT, d0)
	a = m.M
	if d1 == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	bU = Fn2454(m, aR)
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
	el = m.G13
	cj = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < cj {
		goto a8
	}
	em = m.G13
	*(*int32)(unsafe.Add(a, uint32(em))) = cj + 1
a8:
	en = m.G13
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
	d8 = m.G22
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, b5, d9)
	a = m.M
	if ea == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	b6 = Fn2454(m, aS)
	a = m.M
	if b6 == 0 {
		goto f
	}
	n = b6
	goto X
a4:
	eb = m.G18
	if e == eb {
		goto ad
	}
	ec = m.G17
	if e == ec {
		goto ad
	}
	ed = m.G5
	if e != ed {
		goto bb
	}
ad:
	ee = m.G18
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
	eg = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[204])))
	aT = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[211])))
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
	Y = Fn2593(m, w, q)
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
	ei = m.G22
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, cd, ej)
	a = m.M
	if ek == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	ce = Fn2454(m, aT)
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
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[207])))
	cr = m.G13
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
	cs = m.Env.PyObject_VectorcallMethod(m, ep, b+64, int32(-2147483645), int32(0))
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ct {
		goto ai
	}
	eq = m.G13
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = cu
	if cu != 0 {
		goto ai
	}
	er = m.G13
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
	Fn2451(m, cx+86851, 470, cx+3214)
	a = m.M
	cy = 0
bl:
	aa = cy
	ab = h
	goto ay
}
func Fn3683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, dk, b, dl, aG, aH, bc, aI, dm, dn, p, ao, do, dp, dq, ap int32
	var bd, c, aq, dr, ds, i, dt, aJ, be, du, dv, E, bf, aK, dw, dx int32
	var q, bg, dy, dz, ar, bh, bi, bj, bk, as, at, dA, dB, dC, bl, bm int32
	var bn, bo, bp, r, dD, dE, j, bq, br, dF, dG, dH, dI, bs, bt, N int32
	var bu, bv, bw, bx, au, dJ, dK, av, dL, dM, O, F, by, bz, dN, bA int32
	var dO, bB, dP, dQ, d, bC, bD, dR, aw, f, dS, bE, aL, dT, dU, dV int32
	var dW, P, aM, bF, bG, dX, bH, dY, dZ, d0, d1, d2, bI, d3, bJ, d4 int32
	var Q, bK, d5, bL, R, bM, bN, d6, d7, G, bO, aN, d8, d9, s, bP int32
	var bQ, bR, bS, bT, ea, eb, ec, ed, ee, ef, eg, ax, bU, bV, eh, ei int32
	var ej, ek, bW, bX, bY, el, aO, bZ, em, en, aP, b0, aQ, eo, ep, b1 int32
	var b2, b3, eq, aR, b4, er, es, ay, et, eu, b5, b6, b7, b8, b9, g int32
	var h, ca, ev, ew, H, ex, ey, e, S, cb, cc, cd, ce, ez, aS, eA int32
	var T, cf, cg, eB, eC, eD, ch, k, eE, ci, eF, cj, eG, eH, l, ck int32
	var cl, cm, eI, eJ, aT, aU, cn, co, cp, cq, I, U, cr, cs, ct, V int32
	var cu, cv, cw, cx, eK, eL, W, X, cy, cz, aV, aW, cA, cB, n, az int32
	var aA, t, cC, J, cD, cE, cF, cG, cH, cI, aB, cJ, cK, aX, aY, Y int32
	var aC, Z, aa, ab, ac, ad, cL, cM, cN, cO, cP, aD, cQ, cR, cS, ae int32
	var af, ag, ah, cT, cU, cV, aE, cW, cX, cY, cZ, c0, c1, aZ, a0, a1 int32
	var a2, a3, ai, aj, ak, al, am, c2, a4, a5, c3, K, L, a6, u, v int32
	var w, x, y, c4, a7, a8, a9, ba, z, A, B, C, D, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, o, aF, dh, di, dj, an int32
	var eM int64
	_, _, _ = dq, dC, ee
	bb = 0
	dk = m.G0
	b = dk - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	dl = m.G1
	eM = *(*int64)(unsafe.Add(a, uint32(dl)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eM
	if l3 == bb {
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto b
	}
	if aG == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at + 53196
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at + 125320
	dA = m.G15
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, at+124861, b+16)
	a = m.M
b:
	dj = m.G1
	Fn3457(m, dj+53159, 522, dj+4472)
	a = m.M
	an = 0
g:
	m.G0 = b + 96
	return an
d:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aF == 0 {
		an = o
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dh {
		an = o
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = di
	if di != 0 {
		an = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	an = o
	goto g
h:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c5 {
		goto z
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c6
	if c6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if E == 0 {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c7 {
		goto k
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c8
	if c8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if A == 0 {
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c9 {
		goto l
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = da
	if da != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	if D == 0 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < db {
		goto m
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dc
	if dc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	if B == 0 {
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dd {
		goto n
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = de
	if de != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if C == 0 {
		o = z
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < df {
		o = z
		goto d
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dg
	if dg != 0 {
		o = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = z
	goto d
o:
	z = 0
	A = a7
	B = a8
	C = a9
	D = ba
	goto h
a:
	c4 = m.G1
	Fn3457(m, c4+53159, y, c4+4472)
	a = m.M
	a7 = u
	a8 = v
	a9 = w
	ba = x
	goto o
c:
	a6 = 0
	u = a6
	v = a6
	w = K
	x = a6
	y = L
	goto a
p:
	c3 = 0
	u = d
	v = a4
	w = c3
	x = c3
	y = a5
	goto a
e:
	c2 = m.G1
	Fn3457(m, c2+53159, ak, c2+4472)
	a = m.M
	a7 = ai
	a8 = aj
	a9 = al
	ba = am
	goto o
q:
	ai = aZ
	aj = a3
	ak = a0
	al = a1
	am = a2
	goto e
A:
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	aZ = cX
	a0 = cY
	a1 = cZ
	a2 = c0
	a3 = c1
	goto q
r:
	cT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cT <= 1073741823 {
		goto ae
	}
	cU = 0
	ai = af
	aj = cU
	ak = ag
	al = cU
	am = ah
	goto e
B:
	ae = s
	af = d
	ag = 535
	ah = G
	goto r
C:
	cQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cQ {
		goto D
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cR
	if cR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
D:
	cS = m.G1
	Fn3457(m, cS+53159, cP, cS+4472)
	a = m.M
	a7 = d
	a8 = g
	a9 = e
	ba = h
	goto o
E:
	cL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cL {
		goto F
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cM
	if cM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
F:
	if Y == 0 {
		aZ = Z
		a0 = aa
		a1 = ab
		a2 = ac
		a3 = ad
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cN {
		aZ = Z
		a0 = aa
		a1 = ab
		a2 = ac
		a3 = ad
		goto q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cO
	if cO != 0 {
		ai = Z
		aj = ad
		ak = aa
		al = ab
		am = ac
		goto e
	}
	cW = Y
	cX = Z
	cY = aa
	cZ = ab
	c0 = ac
	c1 = ad
	goto A
G:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto H
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if bv != 0 {
		goto af
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dK
	av = 529
	dL = m.G9
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	O = Fn3468(m, dM, b+84, -2147483647, au)
	a = m.M
	if O == au {
		K = au
		L = av
		goto c
	}
	F = 0
	Fn3505(m, O, F, F, F)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		K = F
		L = av
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		K = F
		L = av
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	K = F
	L = av
	goto c
ag:
	bu = m.G1
	Fn3457(m, bu+53159, 524, bu+4472)
	a = m.M
	o = aq
	goto d
ah:
	N = 0
	Y = N
	aC = i
	Z = N
	aa = 527
	ab = N
	ac = N
	ad = N
	goto E
ai:
	bn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
I:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
aj:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	j = m.Env.PyObject_VectorcallMethod(m, dE, b+80, int32(-2147483647), r)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if j != 0 {
		goto ak
	}
	K = r
	L = 528
	goto c
al:
	if p == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
s:
	aq = 0
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[213])))
	i = Fn3452(m, ds, aq, aq)
	a = m.M
	if i == aq {
		goto ag
	}
	dt = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[214])))
	be = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < be {
		E = aJ
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = be + 1
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[214])))
	E = dv
am:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bf + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	aK = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dx
	q = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[217])))
	if q == 0 {
		goto ah
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bg + 1
ao:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[220])))
	ar = m.Env.PyObject_VectorcallMethod(m, dz, b+80, int32(-2147483645), q)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bj {
		goto L
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	if bk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	if ar != 0 {
		goto ai
	}
	as = 0
	ai = as
	aj = as
	ak = 527
	al = as
	am = as
	goto e
x:
	if l2 != 1 {
		goto ad
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bd {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bd + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	c = ap
	goto s
y:
	aI = 0
	dm = m.G1
	dn = Fn3584(m, l3, l1+l2<<2, b+80, aI, b+76, l2, aG, dm+53196, aI)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dn < aI {
		goto al
	}
	if l2 != 0 {
		c = p
		goto s
	}
	if p != 0 {
		c = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao + 53196
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao + 125320
	do = m.G15
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, ao+124861, b+48)
	a = m.M
	goto b
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bc {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bc + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	goto y
ak:
	dF = m.G18
	if j == dF {
		goto M
	}
	dG = m.G17
	if j == dG {
		goto M
	}
	dH = m.G5
	if j != dH {
		goto ar
	}
M:
	dI = m.G18
	bv = base.B2i32(j == dI)
	goto G
ar:
	bs = 0
	bt = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bs <= bt {
		bv = bt
		goto G
	}
	ae = j
	af = bs
	ag = 528
	ah = 0
	goto r
af:
	dN = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[221])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bB == 0 {
		goto as
	}
	dP = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	d = dP
at:
	if d != 0 {
		goto au
	}
	K = r
	L = 531
	goto c
as:
	dQ = m.Env.PyObject_GetAttr(m, c, bA)
	a = m.M
	d = dQ
	goto at
au:
	bC = 532
	bD = 0
	dR = m.Env.PyObject_Size(m, d)
	a = m.M
	switch dR + 1 {
	case 0:
		u = d
		v = bD
		w = r
		x = bD
		y = bC
		goto a
	default:
	case 3:
		goto av
	}
aw:
	eh = m.G18
	if d == eh {
		goto N
	}
	ei = m.G17
	if d == ei {
		goto N
	}
	ej = m.G5
	if d != ej {
		goto ax
	}
N:
	ek = m.G18
	bY = base.B2i32(d == ek)
ay:
	if bY == 0 {
		goto az
	}
	el = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[222])))
	bZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bZ {
		aP = aO
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bZ + 1
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[222])))
	aP = en
aA:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b0 + 1
aB:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	b1 = m.Env.PyObject_VectorcallMethod(m, ep, b+80, int32(-2147483647), aQ)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	if b1 == 0 {
		goto aC
	}
	g = b1
	h = aP
f:
	ca = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[225])))
	H = Fn3452(m, ew, b+80, 1)
	a = m.M
	if H != 0 {
		goto aD
	}
	u = d
	v = g
	w = r
	x = h
	y = 544
	goto a
P:
	u = d
	v = b7
	w = 0
	x = b8
	y = b9
	goto a
av:
	aw = 0
	f = Fn3601(m, d, 1, aw)
	a = m.M
	if f == aw {
		a4 = aw
		a5 = bC
		goto p
	}
	dS = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[226])))
	if f == bE {
		goto Q
	}
	aL = 0
	dT = m.G5
	if f == dT {
		R = aL
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dV = m.G27
	if dU != dV {
		goto aE
	}
	dW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dW != 1 {
		R = aL
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aM = P & 32
	bF = int32(uint32(P)>>2) & 7
	if bF == 1 {
		goto aF
	}
	if bF != 2 {
		goto aG
	}
	if aM == 0 {
		goto aH
	}
	if P&64 != 0 {
		goto aI
	}
	bG = 28
aJ:
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(f+bG))))
	Q = dX
j:
	if Q == 58 {
		goto Q
	}
	R = aL
i:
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
	if R == 0 {
		goto aw
	}
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[227])))
	G = m.Env.PyNumber_Add(m, d7, d)
	a = m.M
	if G != 0 {
		goto aK
	}
	a4 = aw
	a5 = 534
	goto p
Q:
	R = 1
	goto i
aE:
	bK = 0
	d5 = m.Env.PyObject_RichCompare(m, f, bE, int32(2))
	a = m.M
	bL = Fn3592(m, d5)
	a = m.M
	if bK <= bL {
		R = bL
		goto i
	}
	ae = f
	af = d
	ag = 532
	ah = bK
	goto r
aG:
	if aM == 0 {
		goto aL
	}
	if P&64 != 0 {
		goto aM
	}
	bI = 28
aN:
	bJ = f + bI
aO:
	d4 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	Q = d4
	goto j
aH:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(d1))))
	Q = d2
	goto j
aF:
	if aM == 0 {
		goto aP
	}
	if P&64 != 0 {
		goto aQ
	}
	bH = 28
aR:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(f+bH))))
	Q = dY
	goto j
aI:
	bG = 20
	goto aJ
aP:
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	Q = d0
	goto j
aQ:
	bH = 20
	goto aR
aL:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bJ = d3
	goto aO
aM:
	bI = 20
	goto aN
aK:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bO + 1
aS:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	s = m.Env.PyObject_VectorcallMethod(m, d9, b+80, int32(-2147483647), aN)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto S
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if s == 0 {
		b7 = aN
		b8 = G
		b9 = 535
		goto P
	}
	bR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+56))
	if bS == 0 {
		goto aT
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT != 0 {
		goto aU
	}
aT:
	ea = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ea
	eb = m.G1
	ec = m.G15
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, eb+65850, b)
	a = m.M
	goto B
aU:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[228])))
	ax = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, s, eg)
	a = m.M
	if ax == 0 {
		goto B
	}
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bU {
		g = ax
		h = G
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bV
	if bV != 0 {
		g = ax
		h = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = ax
	h = G
	goto f
ax:
	bW = 0
	bX = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if bW <= bX {
		bY = bX
		goto ay
	}
	a4 = bW
	a5 = 536
	goto p
aC:
	b7 = aQ
	b8 = aP
	b9 = 539
	goto P
az:
	eq = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[229])))
	b4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b4 {
		ay = aR
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = b4 + 1
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[229])))
	ay = es
aV:
	et = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = m.G27
	if et != eu {
		goto aW
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b5 + 1
aX:
	g = c
	h = ay
	goto f
aW:
	b6 = m.Env.PyObject_Str(m, c)
	a = m.M
	if b6 != 0 {
		g = b6
		h = ay
		goto f
	}
	u = d
	v = 0
	w = r
	x = ay
	y = 543
	goto a
aD:
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[224])))
	e = Fn3454(m, H, ey)
	a = m.M
	if e == 0 {
		cP = 544
		aD = H
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
	if S == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cd + 1
aY:
	ce = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[230])))
	aS = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[231])))
	eA = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aS, eA)
	a = m.M
	if T == 0 {
		goto aZ
	}
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		k = T
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cf + 1
	k = T
U:
	eE = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[232])))
	eF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if cj == 0 {
		goto a0
	}
	eG = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, k, ci)
	a = m.M
	l = eG
a1:
	ck = 545
	if l == 0 {
		aX = k
		aY = ck
		goto V
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		goto W
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	eI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eJ = m.G12
	if eI == eJ {
		goto a2
	}
	I = 0
	U = l
	cr = b + 84
	cs = -2147483647
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	ct = 0
	V = Fn3468(m, U, cr, cs, ct)
	a = m.M
	if I == ct {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cu {
		goto u
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cv
	if cv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	cw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cw {
		goto X
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cx
	if cx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
X:
	if V != 0 {
		goto a4
	}
	aX = 0
	aY = ck
V:
	Y = aX
	aC = e
	Z = d
	aa = aY
	ab = e
	ac = h
	ad = g
	goto E
Y:
	aX = 0
	aY = 545
	goto V
aZ:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto a5
	}
	eB = m.G22
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, cg, eC)
	a = m.M
	if eD == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	ch = Fn3476(m, aS)
	a = m.M
	if ch == 0 {
		goto Y
	}
	k = ch
	goto U
a0:
	eH = m.Env.PyObject_GetAttr(m, k, ci)
	a = m.M
	l = eH
	goto a1
a2:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cn {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cn + 1
a6:
	co = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < co {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = co + 1
a7:
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cp {
		goto Z
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	if cq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	I = aU
	U = aT
	cr = b + 80
	cs = 2
	goto a3
a4:
	eK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eL = m.G12
	if eK == eL {
		goto a8
	}
	n = 0
	az = b + 84
	aA = -2147483647
	t = e
v:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	cC = 0
	J = Fn3468(m, t, az, aA, cC)
	a = m.M
	if n == cC {
		goto w
	}
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cD {
		goto w
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cE
	if cE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	cF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cF {
		goto aa
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cG
	if cG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aa:
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cH {
		goto ab
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cI
	if cI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	if J != 0 {
		goto a9
	}
	u = d
	v = g
	w = e
	x = h
	y = 545
	goto a
a8:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cy {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cy + 1
ba:
	cz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cz {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cz + 1
bb:
	aV = 2
	aW = b + 80
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		n = X
		az = aW
		aA = aV
		t = W
		goto v
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB != 0 {
		n = X
		az = aW
		aA = aV
		t = W
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = X
	az = aW
	aA = aV
	t = W
	goto v
a9:
	aB = Fn3648(m, h, J)
	a = m.M
	if aB == 0 {
		cP = 545
		aD = J
		goto C
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cJ {
		z = aB
		A = d
		B = g
		C = e
		D = h
		goto h
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cK
	if cK != 0 {
		z = aB
		A = d
		B = g
		C = e
		D = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = aB
	A = d
	B = g
	C = e
	D = h
	goto h
ae:
	cV = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cV
	aE = 0
	if cV != 0 {
		ai = af
		aj = aE
		ak = ag
		al = aE
		am = ah
		goto e
	}
	cW = ae
	cX = af
	cY = ag
	cZ = aE
	c0 = ah
	c1 = aE
	goto A
}
func Fn5926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cW, b, Z, cX, aa, ab, aB, ac, aC, ad, aD, ae, aE, cY, cZ, aF int32
	var c0, aG, c1, aH, L, aI, c2, aJ, c3, aK, N, c4, af, c5, ag, O int32
	var aL, aM, P, aN, ah, ai, aj, aO, ak, aP, c6, aQ, c7, aR, al, c8 int32
	var aS, c9, aT, z, da, aU, aV, db, dc, dd, e, t, aW, de, d, df int32
	var am, dg, A, aX, aY, dh, di, dj, aZ, g, dk, dl, an, ao, a0, a1 int32
	var a2, a3, a4, B, u, a5, n, a6, a7, a8, a9, dm, ba, dn, bb, do int32
	var dp, bc, bd, be, dq, dr, ds, dt, bf, bg, bh, bi, du, ap, dv, C int32
	var bj, bk, dw, dx, dy, bl, h, dz, dA, aq, ar, bm, bn, bo, bp, v int32
	var D, bq, br, bs, i, bt, bu, bv, bw, E, f, dB, bx, dC, by, dD int32
	var dE, bz, bA, bB, dF, bC, dG, bD, dH, dI, bE, bF, dJ, as, dK, F int32
	var bG, bH, dL, dM, dN, bI, j, dO, dP, at, au, bJ, bK, bL, bM, bN int32
	var w, bO, G, bP, o, bQ, bR, bS, bT, dQ, bU, dR, bV, dS, dT, bW int32
	var bX, bY, bZ, dU, av, dV, H, b0, b1, dW, dX, dY, b2, k, dZ, d0 int32
	var aw, ax, b3, b4, b5, b6, b7, x, b8, I, b9, p, ca, cb, cc, cd int32
	var d1, ce, d2, cf, d3, d4, cg, ch, ci, cj, d5, d6, l, d7, d8, ay int32
	var az, ck, cl, cm, cn, co, aA, J, cp, q, cq, cr, d9, cs, ea, ct int32
	var eb, ec, cu, cv, cw, cx, cy, cz, r, s, cA, cB, c, cC, y, Q int32
	var cD, cE, R, cF, cG, S, cH, cI, T, cJ, cK, cL, U, ed, ee, ef int32
	var V, cM, cN, W, cO, cP, X, cQ, cR, Y, cS, cT, cU, K int32
	var cV, eg, eh int64
	_, _, _ = da, dd, ef
	cW = m.G0
	b = cW - 112
	m.G0 = b
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cV
	Z = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cX
	eg = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eh
	if l3 == 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto g
	}
	if aa == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 27635
	da = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aa
	}
	aU = z + 6745
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	if l2 < 2 {
		goto ac
	}
	aV = 4
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	db = m.G15
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, z+124861, b)
	a = m.M
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W == 0 {
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cO {
		goto h
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cP
	if cP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X == 0 {
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cQ {
		goto i
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cR
	if cR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y == 0 {
		goto j
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cS {
		goto j
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cT
	if cT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	cU = m.G1
	Fn5700(m, cU+93876, 408, cU+3818)
	a = m.M
	K = 0
e:
	m.G0 = b + 112
	return K
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if V == 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cM {
		goto d
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cN
	if cN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 27635
	ed = m.G15
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, U+124861, b+32)
	a = m.M
	goto g
b:
	aW = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	df = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[236])))
	am = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[237])))
	dg = *(*int32)(unsafe.Add(a, uint32(am)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, df, am, dg)
	a = m.M
	if A == 0 {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		g = A
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aX + 1
	g = A
x:
	dk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dl = m.G12
	if dk == dl {
		goto af
	}
	a4 = b + 68
	B = g
	u = 0
	a5 = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	n = Fn5687(m, B, a4, a5)
	a = m.M
	if u == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if n != 0 {
		goto ah
	}
	c = 415
a:
	cC = m.G1
	Fn5700(m, cC+93876, c, cC+3818)
	a = m.M
	y = 0
z:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Q == 0 {
		goto l
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cD {
		goto l
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cE
	if cE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
l:
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if R == 0 {
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cF {
		goto m
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cG
	if cG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S == 0 {
		goto n
	}
	cH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cH {
		goto n
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cI
	if cI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T == 0 {
		K = y
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cJ {
		K = y
		goto e
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cK
	if cK != 0 {
		K = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	K = y
	goto e
r:
	ag = 0
	switch l2 + -2 {
	case 0:
		ah = ag
		ai = ag
		goto A
	case 1:
		aM = ag
		goto B
	case 2:
		goto ai
	default:
		goto Z
	}
s:
	cY = m.G1
	cZ = Fn5903(m, l3, l1+l2<<2, b+64, b+96, l2, aa, cY+94045)
	a = m.M
	if cZ < 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aF != 0 {
		L = aF
		goto aj
	}
	c0 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aG {
		goto ak
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aG + 1
ak:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	L = aH
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aI != 0 {
		N = aI
		goto al
	}
	c2 = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < aJ {
		goto am
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = aJ + 1
am:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	N = aK
al:
	if 1 < uint32(l2) {
		e = L
		t = N
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if c4 == 0 {
		cL = l2
		goto w
	}
	af = l2 + 1
	if af == 2 {
		e = L
		t = N
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b+96+af<<2)))
	if c5 == 0 {
		cL = af
		goto w
	}
	e = L
	t = N
	goto b
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	goto s
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aD {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aD + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	goto t
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	goto u
Y:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	goto v
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aO {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aO + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aP {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aP + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	if ah != 0 {
		al = ah
		goto at
	}
	c6 = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < aQ {
		goto au
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = aQ + 1
au:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	al = aR
at:
	if ai != 0 {
		e = al
		t = ai
		goto b
	}
	c8 = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < aS {
		goto av
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = aS + 1
av:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	e = al
	t = aT
	goto b
B:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aN {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aN + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	ah = P
	ai = aM
	goto A
ai:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aL {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aL + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	aM = O
	goto B
aa:
	aU = z + 7219
	goto ab
ac:
	aV = 2
	goto ad
ae:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto C
	}
	dh = m.G22
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, aY, di)
	a = m.M
	if dj != 0 {
		goto ay
	}
	c = 415
	goto a
C:
	aZ = Fn5703(m, am)
	a = m.M
	if aZ != 0 {
		g = aZ
		goto x
	}
	c = 415
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
af:
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a0 + 1
az:
	a1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a1 + 1
aA:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	a4 = b + 64
	B = an
	u = ao
	a5 = 2
	goto ag
ah:
	dm = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[238])))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dn)+76))
	if bb == 0 {
		goto aB
	}
	do = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, d, ba, n)
	a = m.M
	bc = do
aC:
	if 0 <= bc {
		goto aD
	}
	r = n
	s = 415
f:
	cA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cA {
		c = s
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cB
	if cB != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = s
	goto a
aB:
	dp = m.Env.PyObject_SetAttr(m, d, ba, n)
	a = m.M
	bc = dp
	goto aC
aD:
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto E
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	dq = m.G18
	if e == dq {
		goto F
	}
	dr = m.G17
	if e == dr {
		goto F
	}
	ds = m.G5
	if e != ds {
		goto aE
	}
F:
	dt = m.G18
	bg = base.B2i32(e == dt)
aF:
	if bg == 0 {
		goto aG
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bh + 1
	f = e
c:
	dB = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[240])))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dC)+76))
	if by == 0 {
		goto aH
	}
	dD = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, d, bx, f)
	a = m.M
	bz = dD
aI:
	if 0 <= bz {
		goto aJ
	}
	r = f
	s = 416
	goto f
aE:
	bf = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bf {
		bg = bf
		goto aF
	}
	c = 416
	goto a
aG:
	bi = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[236])))
	ap = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[239])))
	dv = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, du, ap, dv)
	a = m.M
	if C == 0 {
		goto aK
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		h = C
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bj + 1
	h = C
G:
	dz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dA = m.G12
	if dz == dA {
		goto aL
	}
	v = 0
	D = h
	bq = -2147483648
	br = b + 68
aM:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	i = Fn5687(m, D, br, bq)
	a = m.M
	if v == bs {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		goto H
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	if i != 0 {
		goto aN
	}
	c = 416
	goto a
aK:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto I
	}
	dw = m.G22
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bk, dx)
	a = m.M
	if dy != 0 {
		goto aO
	}
	c = 416
	goto a
I:
	bl = Fn5703(m, ap)
	a = m.M
	if bl != 0 {
		h = bl
		goto G
	}
	c = 416
	goto a
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aL:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bm {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bm + 1
aP:
	bn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bn {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bn + 1
aQ:
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	v = ar
	D = aq
	bq = 1
	br = b + 64
	goto aM
aN:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
	if E == 1073741823 {
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		f = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = i
	goto c
aH:
	dE = m.Env.PyObject_SetAttr(m, d, bx, f)
	a = m.M
	bz = dE
	goto aI
aJ:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	dF = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[241])))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dG)+76))
	if bD == 0 {
		goto aR
	}
	dH = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, d, bC, t)
	a = m.M
	bE = dH
aS:
	if 0 <= bE {
		goto aT
	}
	c = 417
	goto a
aR:
	dI = m.Env.PyObject_SetAttr(m, d, bC, t)
	a = m.M
	bE = dI
	goto aS
aT:
	bF = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[236])))
	as = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[242])))
	dK = *(*int32)(unsafe.Add(a, uint32(as)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, as, dK)
	a = m.M
	if F == 0 {
		goto aU
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		j = F
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bG + 1
	j = F
L:
	dO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dP = m.G12
	if dO == dP {
		goto aV
	}
	bN = b + 68
	w = 0
	bO = -2147483648
	G = j
aW:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	o = Fn5687(m, G, bN, bO)
	a = m.M
	if w == bP {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto p
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	if o != 0 {
		goto aX
	}
	c = 418
	goto a
aU:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto N
	}
	dL = m.G22
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, bH, dM)
	a = m.M
	if dN != 0 {
		goto aY
	}
	c = 418
	goto a
N:
	bI = Fn5703(m, as)
	a = m.M
	if bI != 0 {
		j = bI
		goto L
	}
	c = 418
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aV:
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bJ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bJ + 1
aZ:
	bK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bK {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bK + 1
a0:
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		goto O
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	bN = b + 64
	w = au
	bO = 1
	G = at
	goto aW
aX:
	dQ = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[243])))
	dR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dR)+76))
	if bV == 0 {
		goto a1
	}
	dS = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, d, bU, o)
	a = m.M
	bW = dS
a2:
	if 0 <= bW {
		goto a3
	}
	r = o
	s = 418
	goto f
a1:
	dT = m.Env.PyObject_SetAttr(m, d, bU, o)
	a = m.M
	bW = dT
	goto a2
a3:
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto P
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	bZ = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[236])))
	av = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[244])))
	dV = *(*int32)(unsafe.Add(a, uint32(av)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dU, av, dV)
	a = m.M
	if H == 0 {
		goto a4
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b0 {
		k = H
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b0 + 1
	k = H
Q:
	dZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d0 = m.G12
	if dZ == d0 {
		goto a5
	}
	b7 = b + 68
	x = 0
	b8 = -2147483648
	I = k
a6:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	p = Fn5687(m, I, b7, b8)
	a = m.M
	if x == b9 {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ca {
		goto q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cb
	if cb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	cc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cc {
		goto R
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cd
	if cd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	if p != 0 {
		goto a7
	}
	c = 419
	goto a
a4:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto S
	}
	dW = m.G22
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, b1, dX)
	a = m.M
	if dY != 0 {
		goto a8
	}
	c = 419
	goto a
S:
	b2 = Fn5703(m, av)
	a = m.M
	if b2 != 0 {
		k = b2
		goto Q
	}
	c = 419
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
a5:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b3 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b3 + 1
a9:
	b4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b4 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b4 + 1
ba:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto T
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	b7 = b + 64
	x = ax
	b8 = 1
	I = aw
	goto a6
a7:
	d1 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[245])))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(d2)+76))
	if cf == 0 {
		goto bb
	}
	d3 = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, d, ce, p)
	a = m.M
	cg = d3
bc:
	if 0 <= cg {
		goto bd
	}
	r = p
	s = 419
	goto f
bb:
	d4 = m.Env.PyObject_SetAttr(m, d, ce, p)
	a = m.M
	cg = d4
	goto bc
bd:
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ch {
		goto U
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ci
	if ci != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	cj = 420
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[246])))
	l = Fn5681(m, d6)
	a = m.M
	if l == 0 {
		c = cj
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d8 = m.G12
	if d7 == d8 {
		goto be
	}
	co = b + 68
	aA = 0
	J = l
	cp = -2147483648
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	q = Fn5687(m, J, co, cp)
	a = m.M
	Fn5650(m, aA)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cq {
		goto V
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cr
	if cr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
V:
	if q == 0 {
		c = cj
		goto a
	}
	d9 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[247])))
	ea = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ea)+76))
	if ct == 0 {
		goto bg
	}
	eb = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, d, cs, q)
	a = m.M
	cu = eb
bh:
	if 0 <= cu {
		goto bi
	}
	r = q
	s = 420
	goto f
be:
	ay = *(*int32)(unsafe.Add(a, uint32(l)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ck {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ck + 1
bj:
	cl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cl {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cl + 1
bk:
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cm {
		goto W
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	if cn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	co = b + 64
	aA = az
	J = ay
	cp = 1
	goto bf
bg:
	ec = m.Env.PyObject_SetAttr(m, d, cs, q)
	a = m.M
	cu = ec
	goto bh
bi:
	cv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cv {
		goto X
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cw
	if cw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	cx = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		y = cx
		goto z
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	y = cz
	goto z
}
func Fn8076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ds, b, aU, dt, aB, aC, aV, du, dv, aW, dw, aX, dx, aY, aD, dy int32
	var ao, dz, dA, dB, ap, aZ, a0, aE, a1, dC, a2, dD, a3, t, a4, c int32
	var dE, aF, dF, T, a5, aq, dG, dH, dI, ar, a6, a7, a8, a9, dJ, dK int32
	var dL, ba, h, dM, bb, dN, bc, dO, dP, k, E, dQ, bd, dR, be, dS int32
	var dT, j, bf, bg, dU, bh, dV, bi, dW, dX, l, dY, bj, dZ, bk, d0 int32
	var d1, p, bl, bm, d2, bn, d3, bo, d4, d5, n, d6, bp, d7, bq, d8 int32
	var d9, F, br, bs, ea, eb, aG, aH, bt, bu, bv, bw, bx, U, G, by int32
	var f, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, ec, ed, bK, bL int32
	var as, bM, ee, aI, at, bN, ef, bO, aJ, bP, bQ, V, eg, eh, ei, ej int32
	var aK, bR, bS, bT, ek, el, em, au, bU, av, bV, aL, bW, bX, bY, bZ int32
	var aM, W, X, Y, b0, b1, i, b2, b3, en, eo, aw, u, b4, ep, H int32
	var eq, Z, b5, er, es, b6, b7, b8, b9, ca, cb, d, g, e, et, eu int32
	var cc, ev, cd, ew, ex, o, ey, ce, ez, cf, eA, eB, I, cg, ch, ci int32
	var cj, eC, aa, ck, cl, cm, cn, co, eD, eE, aN, cp, cq, ab, cr, cs int32
	var ct, eF, eG, eH, cu, cv, cw, cx, cy, eI, eJ, aO, cz, cA, ac, cB int32
	var cC, cD, ad, cE, cF, cG, v, J, cH, ax, aP, aQ, cI, cJ, eK, eL int32
	var eM, eN, eO, cK, aR, aS, cL, ae, af, ag, ah, ai, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, K, w, q, L, r, cW, cX, cY, cZ, c0 int32
	var c1, c2, x, c3, c4, c5, c6, ay, c7, c8, c9, N, O, P, Q, R int32
	var da, db, dc, dd, de, df, dg, y, S, z, A, dh, aT, aj, ak, al int32
	var am, di, dj, B, C, D, dk, dl, dm, dn, s, az, do, dp, aA, dq int32
	var dr, an int32
	var eP int64
	_, _, _, _, _ = dB, dI, ej, em, eO
	ds = m.G0
	b = ds - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aU = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dt
	eP = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eP
	if l3 == 0 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto j
	}
	if aB == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq + 64999
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq + 125320
	dG = m.G15
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, aq+124861, b+48)
	a = m.M
f:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
k:
	a8 = m.G1
	Fn7921(m, a8+64941, 202, a8+2740)
	a = m.M
	an = 0
g:
	m.G0 = b + 128
	return an
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto l
	}
	do = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < do {
		goto l
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dp
	if dp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
l:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		an = s
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dq {
		an = s
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dr
	if dr != 0 {
		an = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	an = s
	goto g
h:
	if C == 0 {
		goto m
	}
	dk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dk {
		goto m
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dl
	if dl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if D == 0 {
		s = B
		goto d
	}
	dm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dm {
		s = B
		goto d
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dn
	if dn != 0 {
		s = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	s = B
	goto d
n:
	di = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < di {
		B = ak
		C = al
		D = am
		goto h
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dj
	if dj != 0 {
		B = ak
		C = al
		D = am
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	B = ak
	C = al
	D = am
	goto h
a:
	dh = m.G1
	Fn7921(m, dh+64941, S, dh+2740)
	a = m.M
	aT = 0
	if y == aT {
		B = aT
		C = z
		D = A
		goto h
	}
	aj = y
	ak = aT
	al = z
	am = A
	goto n
A:
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
	y = dd
	S = de
	z = df
	A = dg
	goto a
o:
	if N == 0 {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < da {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = db
	if db != 0 {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	dc = N
	dd = O
	de = P
	df = Q
	dg = R
	goto A
B:
	c8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c8 {
		goto C
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c9
	if c9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
C:
	N = c3
	O = c4
	P = c6
	Q = c5
	R = c7
	goto o
e:
	cW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cW {
		goto D
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cX
	if cX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if q == 0 {
		goto p
	}
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cY {
		goto p
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c0 {
		goto q
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c1
	if c1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	c2 = 219
	x = 0
	if L == x {
		N = K
		O = x
		P = c2
		Q = x
		R = x
		goto o
	}
	c3 = K
	c4 = x
	c5 = x
	c6 = c2
	ay = L
	c7 = x
	goto B
E:
	cV = 0
	K = cS
	w = cT
	q = cV
	L = cV
	r = cU
	goto e
F:
	cS = cQ
	cT = cR
	cU = 0
	goto E
G:
	K = E
	w = h
	q = cO
	L = 0
	r = cP
	goto e
r:
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cM {
		y = af
		S = ag
		z = ah
		A = ai
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN
	if cN != 0 {
		y = af
		S = ag
		z = ah
		A = ai
		goto a
	}
	dc = ae
	dd = af
	de = ag
	df = ah
	dg = ai
	goto A
s:
	cL = 0
	ae = f
	af = aR
	ag = aS
	ah = cL
	ai = cL
	goto r
t:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto H
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	eK = Fn7931(m)
	a = m.M
	if eK != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	eL = m.G1
	eM = m.G9
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, eL+53039, b+32)
	a = m.M
ad:
	if u != 0 {
		cQ = ax
		cR = u
		goto F
	}
	cK = 0
	N = ax
	O = cK
	P = 219
	Q = 0
	R = cK
	goto o
b:
	cH = m.G1
	Fn7921(m, cH+64941, J, cH+2740)
	a = m.M
	aj = d
	ak = 0
	al = g
	am = e
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = g
	aj = d
	ak = v
	al = g
	am = e
	goto n
I:
	if cw == 0 {
		goto ae
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cx + 1
af:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aO = m.Env.PyObject_VectorcallMethod(m, eJ, b+112, int32(-2147483647), cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto J
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if aO != 0 {
		goto ag
	}
	J = 226
	goto b
u:
	cv = m.G1
	Fn7921(m, cv+64941, 219, cv+2740)
	a = m.M
	s = 0
	goto d
v:
	dM = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[252])))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bc == 0 {
		goto ah
	}
	dO = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	k = dO
ai:
	E = 0
	if k == E {
		cQ = E
		cR = h
		goto F
	}
	dQ = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[253])))
	dR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if be == 0 {
		goto aj
	}
	dS = m.T0[be].(func(*base.Module, int32, int32) int32)(m, k, bd)
	a = m.M
	j = dS
ak:
	if j != 0 {
		goto al
	}
	cO = k
	cP = 0
	goto G
am:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto an
	}
	dJ = m.G22
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, a9, dK)
	a = m.M
	if dL == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	ba = Fn7926(m, aF)
	a = m.M
	if ba == 0 {
		goto u
	}
	h = ba
	goto v
w:
	a4 = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dE = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[250])))
	aF = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[251])))
	dF = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aF, dF)
	a = m.M
	if T == 0 {
		goto am
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a5 {
		h = T
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a5 + 1
	h = T
	goto v
y:
	if l2 != 1 {
		goto ac
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a1 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	dC = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < a2 {
		goto ap
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = a2 + 1
ap:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	t = a3
	goto w
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto f
z:
	du = m.G1
	dv = Fn8050(m, l3, l1+l2<<2, b+112, b+104, l2, aB, du+64999)
	a = m.M
	if dv < 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aW != 0 {
		aD = aW
		goto aq
	}
	dw = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < aX {
		goto ar
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = aX + 1
ar:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	aD = aY
aq:
	if l2 != 0 {
		t = aD
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dy != 0 {
		t = aD
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao + 64999
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao + 125320
	dz = m.G15
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, ao+124861, b+80)
	a = m.M
	goto j
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aV {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aV + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	goto z
ah:
	dP = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	k = dP
	goto ai
aj:
	dT = m.Env.PyObject_GetAttr(m, k, bd)
	a = m.M
	j = dT
	goto ak
al:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	dU = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[252])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bi == 0 {
		goto at
	}
	dW = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, c, bh)
	a = m.M
	l = dW
au:
	if l == 0 {
		cS = E
		cT = h
		cU = j
		goto E
	}
	dY = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[255])))
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if bk == 0 {
		goto av
	}
	d0 = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, l, bj)
	a = m.M
	p = d0
aw:
	if p == 0 {
		cO = l
		cP = j
		goto G
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	d2 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[252])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bo == 0 {
		goto ax
	}
	d4 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	n = d4
ay:
	if n != 0 {
		goto az
	}
	K = E
	w = h
	q = 0
	L = p
	r = j
	goto e
at:
	dX = m.Env.PyObject_GetAttr(m, c, bh)
	a = m.M
	l = dX
	goto au
av:
	d1 = m.Env.PyObject_GetAttr(m, l, bj)
	a = m.M
	p = d1
	goto aw
ax:
	d5 = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	n = d5
	goto ay
az:
	d6 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[256])))
	d7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bq == 0 {
		goto aA
	}
	d8 = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, n, bp)
	a = m.M
	F = d8
aB:
	if F == 0 {
		K = E
		w = h
		q = n
		L = p
		r = j
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	ea = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eb = m.G12
	if ea == eb {
		goto aC
	}
	bx = b + 112 | 4
	U = h
	G = 0
	by = -2147483645
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	f = Fn7914(m, U, bx, by)
	a = m.M
	if G == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	bF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bF {
		goto P
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
P:
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bH {
		goto Q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bI
	if bI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Q:
	if f == 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ec = m.G13
	if bJ == ec {
		goto aE
	}
	ed = m.G14
	if bJ != ed {
		goto aF
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bK != 3 {
		V = bK
		goto R
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bM {
		aI = bL
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bM + 1
	ee = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = ee
aG:
	at = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bN {
		bO = aI
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bN + 1
	ef = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bO = ef
aH:
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bP <= 1073741823 {
		bX = as
		bY = bP
		bZ = at
		aM = aJ
		goto S
	}
	W = as
	X = at
	Y = aJ
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		d = W
		g = X
		e = Y
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 == 0 {
		b8 = f
		b9 = W
		ca = X
		cb = Y
		goto U
	}
	d = W
	g = X
	e = Y
i:
	et = m.G5
	if t != et {
		goto aI
	}
	eu = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[252])))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if cd == 0 {
		goto aJ
	}
	ew = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	o = ew
aK:
	if o != 0 {
		goto aL
	}
	J = 221
	goto b
aA:
	d9 = m.Env.PyObject_GetAttr(m, n, bp)
	a = m.M
	F = d9
	goto aB
aC:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bt {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bt + 1
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bu + 1
aN:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto V
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	bx = b + 112
	U = aG
	G = aH
	by = 4
	goto aD
U:
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	d = b9
	g = ca
	e = cb
	goto i
aO:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto W
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(eo)+112))
	u = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if u != 0 {
		goto aP
	}
	b4 = 0
	ax = b4
	aP = en + 27635
	aQ = b4
	goto t
X:
	aR = 0
	aS = 219
	goto s
aF:
	i = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if i != 0 {
		goto aO
	}
	goto X
S:
	*(*int32)(unsafe.Add(a, uint32(aM))) = bY + 1
	W = bX
	X = bZ
	Y = aM
	goto T
aQ:
	au = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bU {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bU + 1
aR:
	av = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bV {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bV + 1
aS:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741824 <= bW {
		W = au
		X = av
		Y = aL
		goto T
	}
	bX = au
	bY = bW
	bZ = av
	aM = aL
	goto S
R:
	if V < 4 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	eg = m.G1
	eh = m.G9
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, eg+124945, b)
	a = m.M
	goto X
aE:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bQ == 3 {
		goto aQ
	}
	V = bQ
	goto R
aT:
	aK = 0
	bR = 219
	if V < aK {
		aR = aK
		aS = bR
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	bS = m.G1
	if V == 1 {
		goto aU
	}
	bT = 27635
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS + bT
	ek = m.G9
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, bS+53039, b+16)
	a = m.M
	aR = aK
	aS = bR
	goto s
aU:
	bT = 125320
	goto aV
aP:
	ep = m.G1
	H = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if H == 0 {
		ax = 0
		aP = ep + 125320
		aQ = 1
		goto t
	}
	eq = m.G1
	Z = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Z == 0 {
		ax = H
		aP = eq + 27635
		aQ = 2
		goto t
	}
	b5 = 0
	er = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	es = Fn8074(m, er, 3)
	a = m.M
	if !(b5 <= es) {
		K = H
		w = u
		q = b5
		L = Z
		r = i
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		d = u
		g = H
		e = Z
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		d = u
		g = H
		e = Z
		goto i
	}
	b8 = i
	b9 = u
	ca = H
	cb = Z
	goto U
aI:
	eF = m.G18
	if t == eF {
		goto aW
	}
	eG = m.G17
	if t != eG {
		goto aX
	}
aW:
	eH = m.G18
	cw = base.B2i32(t == eH)
	goto I
aJ:
	ex = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	o = ex
	goto aK
aL:
	ey = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[257])))
	ez = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if cf == 0 {
		goto aY
	}
	eA = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, o, ce)
	a = m.M
	I = eA
aZ:
	if I != 0 {
		goto a0
	}
	ae = o
	af = d
	ag = 221
	ah = g
	ai = e
	goto r
aY:
	eB = m.Env.PyObject_GetAttr(m, o, ce)
	a = m.M
	I = eB
	goto aZ
a0:
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto Y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		goto Z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	if cj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	eC = m.G5
	if I != eC {
		goto a1
	}
	aa = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aa != 0 {
		goto a2
	}
	J = 222
	goto b
a1:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
a3:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aN = m.Env.PyObject_VectorcallMethod(m, eE, b+112, int32(-2147483647), co)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto aa
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if cq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if aN != 0 {
		goto a4
	}
	J = 224
	goto b
a2:
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ck + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = d
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = e
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		v = aa
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cm + 1
	v = aa
	goto c
a4:
	ab = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if ab == 0 {
		c3 = 0
		c4 = d
		c5 = g
		c6 = 224
		ay = aN
		c7 = e
		goto B
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cr + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = d
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cs + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = e
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ct {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ct + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = aN
	v = ab
	goto c
aX:
	cu = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= cu {
		cw = cu
		goto I
	}
	J = 225
	goto b
ae:
	ad = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ad != 0 {
		goto ba
	}
	J = 229
	goto b
ag:
	ac = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if ac == 0 {
		ae = aO
		af = d
		ag = 226
		ah = g
		ai = e
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cB + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = d
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cC + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = e
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cD {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cD + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = aO
	v = ac
	goto c
ba:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cE + 1
be:
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = d
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cF + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = e
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cG {
		v = ad
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cG + 1
	v = ad
	goto c
}
func Fn8495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dj, b, as, dk, at, au, aT, av, aU, aw, aV, ax, aW, ay, dl, dm int32
	var aX, dn, aY, do, aZ, Y, a0, dp, a1, dq, a2, Z, dr, az, ds, aA int32
	var aa, a3, a4, ab, a5, aB, aC, aD, a6, aE, a7, dt, a8, du, a9, aF int32
	var dv, ba, dw, bb, C, dx, bc, bd, dy, dz, dA, D, E, be, dB, e int32
	var dC, aG, dD, F, bf, bg, dE, dF, dG, bh, j, dH, bi, dI, bj, dJ int32
	var dK, i, bk, bl, bm, dL, bn, dM, bo, dN, dO, u, dP, dQ, aH, aI int32
	var bp, bq, br, bs, G, v, bt, bu, bv, f, bw, bx, by, bz, bA, bB int32
	var bC, dR, aJ, dS, H, bD, bE, dT, dU, dV, bF, k, dW, bG, dX, bH int32
	var dY, dZ, l, bI, bJ, d0, d1, aK, aL, bK, bL, bM, bN, w, I, bO int32
	var bP, bQ, c, bR, bS, bT, bU, bV, d2, d3, bW, bX, ac, bY, d4, bZ int32
	var aM, b0, b1, J, d5, d6, d7, d8, aN, b2, b3, b4, d9, ea, eb, ad int32
	var b5, aO, b6, b7, aP, b8, K, L, b9, ca, h, cb, cc, ec, aQ, n int32
	var N, ed, ee, cd, ce, cf, cg, ch, d, g, ci, cj, ef, ck, eg, cl int32
	var eh, ei, cm, ej, ek, el, em, cn, co, cp, en, cq, eo, cr, ep, eq int32
	var er, es, cs, et, ct, eu, cu, ev, ew, o, ex, cv, ey, cw, ez, eA int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, eB, cG, cH, eC, eD, eE, cI int32
	var cJ, cK, aR, aS, cL, cM, cN, O, P, Q, R, cO, cP, S, T, U int32
	var ae, af, ag, cQ, cR, ah, V, cS, ai, x, y, z, A, cT, cU, p int32
	var q, r, cV, W, s, t, cW, cX, cY, cZ, B, aj, c0, c1, ak, c2 int32
	var c3, al, c4, c5, am, c6, c7, c8, an, eF, eG, eH, ao, c9, da, ap int32
	var db, dc, aq, dd, de, ar, df, dg, dh, X int32
	var di, eI, eJ int64
	_, _, _, _, _, _ = dx, dA, d8, eb, eE, eH
	dj = m.G0
	b = dj - 160
	m.G0 = b
	di = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = di
	as = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dk
	eI = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eJ
	if l3 == 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at < 0 {
		goto i
	}
	if at == 0 {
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
		goto A
	case 4:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 45722
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 27635
	dx = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto af
	}
	bc = C + 6745
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	if l2 < 2 {
		goto ah
	}
	bd = 4
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	dy = m.G15
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, C+124861, b)
	a = m.M
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ap == 0 {
		goto j
	}
	db = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < db {
		goto j
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dc
	if dc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aq == 0 {
		goto k
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dd {
		goto k
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = de
	if de != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
k:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ar == 0 {
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < df {
		goto l
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dg
	if dg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	dh = m.G1
	Fn8325(m, dh+45696, 950, dh+2515)
	a = m.M
	X = 0
d:
	m.G0 = b + 160
	return X
i:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ao == 0 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c9 {
		goto c
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = da
	if da != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an + 45722
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an + 27635
	eF = m.G15
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, an+124861, b+80)
	a = m.M
	goto i
b:
	be = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	e = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dC = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[261])))
	aG = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[262])))
	dD = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dC, aG, dD)
	a = m.M
	if F == 0 {
		goto aj
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		j = F
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bf + 1
	j = F
C:
	dH = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[263])))
	dI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bj == 0 {
		goto ak
	}
	dJ = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, j, bi)
	a = m.M
	i = dJ
al:
	if i != 0 {
		goto am
	}
	bk = 0
	O = j
	P = bk
	Q = 971
	R = bk
D:
	cO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cO {
		S = P
		T = Q
		U = R
		goto m
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cP
	if cP != 0 {
		S = P
		T = Q
		U = R
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	S = P
	T = Q
	U = R
m:
	if S == 0 {
		ah = T
		V = U
		goto n
	}
	ae = S
	af = T
	ag = U
an:
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cQ {
		ah = af
		V = ag
		goto n
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cR
	if cR != 0 {
		ah = af
		V = ag
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ah = af
	V = ag
n:
	cS = m.G1
	Fn8325(m, cS+45696, ah, cS+2515)
	a = m.M
	ai = 0
	if V == ai {
		B = ai
		goto E
	}
	W = ai
	s = ai
	t = V
e:
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cW {
		goto F
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cX
	if cX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	if s == 0 {
		goto o
	}
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cY {
		goto o
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cZ
	if cZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	B = W
E:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aj == 0 {
		goto p
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c0 {
		goto p
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c1
	if c1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
p:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ak == 0 {
		goto q
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c2 {
		goto q
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3
	if c3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	al = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if al == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am == 0 {
		X = B
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c6 {
		X = B
		goto d
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c7
	if c7 != 0 {
		X = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	X = B
	goto d
w:
	aA = 0
	switch l2 + -2 {
	case 0:
		aB = aA
		aC = aA
		goto G
	case 1:
		a4 = aA
		goto H
	case 2:
		goto ao
	default:
		goto ae
	}
x:
	ay = 0
	dl = m.G1
	dm = Fn8451(m, l3, l1+l2<<2, b+112, ay, b+144, l2, at, dl+45722, ay)
	a = m.M
	if dm < ay {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aX != 0 {
		Y = aX
		goto ap
	}
	dn = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < aY {
		goto aq
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = aY + 1
aq:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aZ
	Y = aZ
ap:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a0 != 0 {
		Z = a0
		goto ar
	}
	dp = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < a1 {
		goto as
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = a1 + 1
as:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a2
	Z = a2
ar:
	if 1 < uint32(l2) {
		D = Y
		E = Z
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if dr == 0 {
		c8 = l2
		goto B
	}
	az = l2 + 1
	if az == 2 {
		D = Y
		E = Z
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b+144+az<<2)))
	if ds == 0 {
		c8 = az
		goto B
	}
	D = Y
	E = Z
	goto b
y:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aW {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aW + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ax
	goto x
z:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aV + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aw
	goto y
A:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aU {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aU + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = av
	goto z
ad:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aT + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = au
	goto A
G:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a6 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a6 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a7 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aE
	if aB != 0 {
		aF = aB
		goto az
	}
	dt = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < a8 {
		goto aA
	}
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(du))) = a8 + 1
aA:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a9
	aF = a9
az:
	if aC != 0 {
		D = aF
		E = aC
		goto b
	}
	dv = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < ba {
		goto aB
	}
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw))) = ba + 1
aB:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bb
	D = aF
	E = bb
	goto b
H:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a5 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a5 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	aB = ab
	aC = a4
	goto G
ao:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a3 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	a4 = aa
	goto H
af:
	bc = C + 7219
	goto ag
ah:
	bd = 2
	goto ai
a:
	cV = m.G1
	Fn8325(m, cV+45696, p, cV+2515)
	a = m.M
	W = 0
	s = q
	t = r
	goto e
s:
	p = 972
	q = 0
	r = f
	goto a
f:
	cT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cT {
		p = x
		q = y
		r = z
		goto a
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cU
	if cU != 0 {
		p = x
		q = y
		r = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = x
	q = y
	r = z
	goto a
I:
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cL {
		goto J
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cM
	if cM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	cN = 972
	if aR == 0 {
		S = aS
		T = cN
		U = f
		goto m
	}
	O = aR
	P = aS
	Q = cN
	R = f
	goto D
K:
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cE {
		goto L
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	if cF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	eB = Fn8461(m)
	a = m.M
	if eB != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cD
	cG = m.G1
	if n != 0 {
		goto aF
	}
	cH = 27635
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG + cH
	eC = m.G9
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, cG+53039, b+64)
	a = m.M
aE:
	cI = 0
	if n != 0 {
		aR = cI
		aS = cI
		goto I
	}
	cJ = m.G1
	Fn8325(m, cJ+45696, 972, cJ+2515)
	a = m.M
	cK = 0
	W = cK
	s = cK
	t = f
	goto e
M:
	if cp != 0 {
		goto g
	}
	en = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[265])))
	eo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(eo)+76))
	if cr == 0 {
		goto aH
	}
	ep = m.G17
	eq = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, e, cq, ep)
	a = m.M
	cs = eq
aI:
	if 0 <= cs {
		goto aJ
	}
	p = 975
	q = d
	r = g
	goto a
t:
	co = m.G1
	Fn8325(m, co+45696, 971, co+2515)
	a = m.M
	B = 0
	goto E
aj:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aK
	}
	dE = m.G22
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_GivenExceptionMatches(m, bg, dF)
	a = m.M
	if dG == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bh = Fn8328(m, aG)
	a = m.M
	if bh == 0 {
		goto t
	}
	j = bh
	goto C
ak:
	dK = m.Env.PyObject_GetAttr(m, j, bi)
	a = m.M
	i = dK
	goto al
am:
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
	dL = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[264])))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bo == 0 {
		goto aL
	}
	dN = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, e, bn)
	a = m.M
	u = dN
aM:
	if u != 0 {
		goto aN
	}
	ae = i
	af = 971
	ag = 0
	goto an
aL:
	dO = m.Env.PyObject_GetAttr(m, e, bn)
	a = m.M
	u = dO
	goto aM
aN:
	dP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dQ = m.G12
	if dP == dQ {
		goto aO
	}
	G = i
	v = 0
	bt = b + 116
	bu = -2147483646
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	bv = 0
	f = Fn8310(m, G, bt, bu, bv)
	a = m.M
	if v == bv {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	by = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < by {
		goto O
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bz
	if bz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto P
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	if bB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
P:
	if f == 0 {
		goto t
	}
	bC = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[261])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[266])))
	dS = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aJ, dS)
	a = m.M
	if H == 0 {
		goto aQ
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		k = H
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bD + 1
	k = H
Q:
	dW = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[267])))
	dX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bH == 0 {
		goto aR
	}
	dY = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, k, bG)
	a = m.M
	l = dY
aS:
	if l != 0 {
		goto aT
	}
	O = k
	P = 0
	Q = 972
	R = f
	goto D
aO:
	aH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bp {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bp + 1
aU:
	bq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bq {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bq + 1
aV:
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto R
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	G = aH
	v = aI
	bt = b + 112
	bu = 3
	goto aP
aQ:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aW
	}
	dT = m.G22
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, bE, dU)
	a = m.M
	if dV == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bF = Fn8328(m, aJ)
	a = m.M
	if bF == 0 {
		goto s
	}
	k = bF
	goto Q
aR:
	dZ = m.Env.PyObject_GetAttr(m, k, bG)
	a = m.M
	l = dZ
	goto aS
aT:
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		goto S
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	d0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d1 = m.G12
	if d0 == d1 {
		goto aX
	}
	w = 0
	I = l
	bO = b + 112 | 4
	bP = -2147483645
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	bQ = 0
	c = Fn8310(m, I, bO, bP, bQ)
	a = m.M
	if w == bQ {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto v
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	if c == 0 {
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = m.G13
	if bV == d2 {
		goto aZ
	}
	d3 = m.G14
	if bV != d3 {
		goto a0
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bW != 2 {
		J = bW
		goto U
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bY {
		bZ = bX
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bY + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bZ = d4
a1:
	aM = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if b0 <= 1073741823 {
		b7 = b0
		aP = aM
		b8 = ac
		goto V
	}
	K = aM
	L = ac
W:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		d = K
		g = L
		goto h
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca == 0 {
		cf = K
		cg = c
		ch = L
		goto X
	}
	d = K
	g = L
h:
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ci {
		goto Y
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cj
	if cj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	ef = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[264])))
	eg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(eg)+76))
	if cl == 0 {
		goto a2
	}
	eh = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, e, ck, g)
	a = m.M
	cm = eh
a3:
	if 0 <= cm {
		goto a4
	}
	p = 973
	q = d
	r = g
	goto a
aX:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bK {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bK + 1
a5:
	bL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bL {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bL + 1
a6:
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto Z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	w = aL
	I = aK
	bO = b + 112
	bP = 4
	goto aY
X:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	d = cf
	g = ch
	goto h
a7:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto aa
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	ec = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ec)+112))
	n = m.T0[aQ].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if n != 0 {
		goto a8
	}
	cD = 0
	goto K
ab:
	x = 972
	y = 0
	z = f
	A = c
	goto f
a0:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h != 0 {
		goto a7
	}
	goto ab
V:
	*(*int32)(unsafe.Add(a, uint32(aP))) = b7 + 1
	K = aP
	L = b8
	goto W
a9:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b5 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b5 + 1
ba:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741824 <= b6 {
		K = aO
		L = ad
		goto W
	}
	b7 = b6
	aP = aO
	b8 = ad
	goto V
U:
	if J < 3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	d5 = m.G1
	d6 = m.G9
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, d5+124945, b+32)
	a = m.M
	goto ab
aZ:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b1 == 2 {
		goto a9
	}
	J = b1
	goto U
bb:
	aN = 0
	b2 = 972
	if J < aN {
		x = b2
		y = aN
		z = f
		A = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	b3 = m.G1
	if J == 1 {
		goto bc
	}
	b4 = 27635
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3 + b4
	d9 = m.G9
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, b3+53039, b+48)
	a = m.M
	x = b2
	y = aN
	z = f
	A = c
	goto f
bc:
	b4 = 125320
	goto bd
a8:
	N = m.T0[aQ].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if N == 0 {
		cD = 1
		goto K
	}
	ed = m.T0[aQ].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ee = Fn8465(m, ed, 2)
	a = m.M
	if ee < 0 {
		aR = h
		aS = N
		goto I
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		d = N
		g = n
		goto h
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		d = N
		g = n
		goto h
	}
	cf = N
	cg = h
	ch = n
	goto X
a2:
	ei = m.Env.PyObject_SetAttr(m, e, ck, g)
	a = m.M
	cm = ei
	goto a3
a4:
	ej = m.G18
	if d == ej {
		goto ac
	}
	ek = m.G17
	if d == ek {
		goto ac
	}
	el = m.G5
	if d != el {
		goto be
	}
ac:
	em = m.G18
	cp = base.B2i32(d == em)
	goto M
be:
	cn = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cn {
		cp = cn
		goto M
	}
	p = 974
	q = d
	r = g
	goto a
g:
	cA = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if cB <= 1073741823 {
		goto bf
	}
	W = cA
	s = d
	t = g
	goto e
aH:
	er = m.G17
	es = m.Env.PyObject_SetAttr(m, e, cq, er)
	a = m.M
	cs = es
	goto aI
aJ:
	et = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[264])))
	eu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if cu == 0 {
		goto bg
	}
	ev = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, e, ct)
	a = m.M
	o = ev
bh:
	if o != 0 {
		goto bi
	}
	p = 976
	q = d
	r = g
	goto a
bg:
	ew = m.Env.PyObject_GetAttr(m, e, ct)
	a = m.M
	o = ew
	goto bh
bi:
	ex = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[268])))
	ey = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ey)+76))
	if cw == 0 {
		goto bj
	}
	ez = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, e, cv, o)
	a = m.M
	cx = ez
bk:
	if 0 <= cx {
		goto bl
	}
	x = 976
	y = d
	z = g
	A = o
	goto f
bj:
	eA = m.Env.PyObject_SetAttr(m, e, cv, o)
	a = m.M
	cx = eA
	goto bk
bl:
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		goto g
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cz
	if cz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto g
bf:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB + 1
	W = cC
	s = d
	t = g
	goto e
aF:
	cH = 125320
	goto aG
}
func Fn8514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, cj, b, d, ck, c, n, o, p, aR, cl, cm, cn, q, aS, co int32
	var r, aT, cp, s, aU, cq, t, aV, cr, u, aW, cs, v, aX, ct, w int32
	var aY, cu, x, aZ, cv, y, a0, cw, z, a1, cx, A, a2, cy, B, a3 int32
	var cz, C, a4, cA, D, a5, cB, E, a6, cC, F, a7, cD, G, a8, cE int32
	var H, a9, cF, I, ba, cG, J, bb, cH, K, bc, cI, L, bd, cJ, N int32
	var be, cK, O, bf, cL, P, bg, cM, Q, bh, cN, R, bi, cO, S, bj int32
	var cP, T, bk, cQ, U, bl, cR, V, bm, cS, W, bn, cT, X, bo, cU int32
	var Y, bp, cV, Z, bq, br, i, bs, aa, bt, ab, bu, ac, bv, ad, cW int32
	var ae, bw, cX, af, bx, cY, ag, by, cZ, ah, bz, c0, ai, bA, c1, aj int32
	var bB, c2, ak, bC, c3, al, bD, c4, am, bE, c5, an, bF, c6, ao, bG int32
	var c7, ap, bH, c8, aq, bI, c9, ar, bJ, da, as, bK, db, at, bL, dc int32
	var au, bM, dd, av, bN, de, aw, bO, df, ax, bP, dg, ay, bQ, dh, az int32
	var bR, di, aA, bS, dj, aB, bT, dk, aC, bU, dl, aD, bV, dm, aE, bW int32
	var dn, aF, bX, do, aG, bY, dp, aH, bZ, dq, aI, b0, dr, aJ, b1, ds int32
	var aK, b2, dt, aL, b3, b4, j, b5, e, du, b6, b7, dv, dw, dx, aM int32
	var aN, k, b8, b9, ca, cb, cc, cd, f, aO, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, aP, aQ, l int32
	var ce, cf, cg, ch, ci, g int32
	_ = dx
	h = 0
	cj = m.G0
	b = cj - 336
	m.G0 = b
	base.MemoryFill(m, b+192, h, int32(144))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == h {
		g = h
		goto a
	}
	ck = m.G1
	base.MemoryCopy(m, b+32, ck+893744, int32(148))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto g
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < n {
		aM = n
		goto h
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 70634
	du = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = du
	if -1 < l2 {
		goto n
	}
	b6 = e + 7219
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	if -1 < l2 {
		goto p
	}
	b7 = e + 27635
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b7
	dv = m.G15
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, e+124861, b)
	a = m.M
	aM = 0
h:
	aN = aM
r:
	k = *(*int32)(unsafe.Add(a, uint32(b+192+aN)))
	if k == 0 {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto c
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c:
	ca = aN + 4
	if ca != 144 {
		aN = ca
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		goto j
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	cd = m.G1
	Fn8325(m, cd+70593, 1327, cd+2515)
	a = m.M
	g = h
a:
	m.G0 = b + 336
	return g
d:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+196))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+208))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+212))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+216))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+220))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+224))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+228))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+232))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+244))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+260))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+272))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+276))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+280))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+284))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+288))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+292))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+296))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	aP = Fn8515(m, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, aO, d)
	a = m.M
	aQ = 0
s:
	l = *(*int32)(unsafe.Add(a, uint32(b+192+aQ)))
	if l == 0 {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	cg = aQ + 4
	if cg != 144 {
		aQ = cg
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ch {
		g = aP
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ci
	if ci != 0 {
		g = aP
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = aP
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = f
	aO = f
	goto d
g:
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		goto m
	}
i:
	cl = m.G1
	cm = Fn8451(m, l3, l1+l2<<2, b+32, d, b+192, l2, o, cl+70634, 1)
	a = m.M
	if cm < 0 {
		aM = n
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cn != 0 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aS + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = q
v:
	co = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if co != 0 {
		goto x
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aT + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = r
x:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cp != 0 {
		goto z
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aU + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = s
z:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cq != 0 {
		goto B
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aV + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = t
B:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cr != 0 {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aW {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aW + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = u
D:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cs != 0 {
		goto F
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aX + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = v
F:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if ct != 0 {
		goto H
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aY + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = w
H:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cu != 0 {
		goto J
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = x
J:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cv != 0 {
		goto L
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a0 + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = y
L:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cw != 0 {
		goto N
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a1 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = z
N:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cx != 0 {
		goto P
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a2 + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = A
P:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cy != 0 {
		goto R
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a3 + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = B
R:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cz != 0 {
		goto T
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a4 + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = C
T:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cA != 0 {
		goto V
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a5 + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = D
V:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cB != 0 {
		goto X
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+64))
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a6 + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = E
X:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cC != 0 {
		goto Z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+68))
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a7 + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = F
Z:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cD != 0 {
		goto ab
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+72))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a8 + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = G
ab:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cE != 0 {
		goto ad
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+76))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a9 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = H
ad:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cF != 0 {
		goto af
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ba + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = I
af:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cG != 0 {
		goto ah
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = J
ah:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cH != 0 {
		goto aj
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bc {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bc + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = K
aj:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cI != 0 {
		goto al
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bd {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bd + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = L
al:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cJ != 0 {
		goto an
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+96))
	be = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < be {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = be + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = N
an:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cK != 0 {
		goto ap
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bf + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = O
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cL != 0 {
		goto ar
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bg {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bg + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = P
ar:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cM != 0 {
		goto at
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = Q
at:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cN != 0 {
		goto av
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bi + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = R
av:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cO != 0 {
		goto ax
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bj {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bj + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = S
ax:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cP != 0 {
		goto az
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bk = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bk {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bk + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = T
az:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cQ != 0 {
		goto aB
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bl {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bl + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = U
aB:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cR != 0 {
		goto aD
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bm {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bm + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = V
aD:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if cS != 0 {
		goto aF
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bn {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bn + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = W
aF:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if cT != 0 {
		goto aH
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bo {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bo + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = X
aH:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if cU != 0 {
		goto aJ
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bp {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bp + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Y
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if cV != 0 {
		goto aL
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bq {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bq + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Z
aL:
	br = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if br != 0 {
		aO = br
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bs + 1
	f = i
	goto b
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aR + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = p
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ad
	cW = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cW != 0 {
		goto aO
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bw {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bw + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ae
aO:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cX != 0 {
		goto aQ
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bx {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bx + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = af
aQ:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cY != 0 {
		goto aS
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	by = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < by {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = by + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ag
aS:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cZ != 0 {
		goto aU
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bz {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bz + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ah
aU:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c0 != 0 {
		goto aW
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bA {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bA + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ai
aW:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if c1 != 0 {
		goto aY
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bB {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bB + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aj
aY:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if c2 != 0 {
		goto a0
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bC {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bC + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ak
a0:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if c3 != 0 {
		goto a2
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bD {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bD + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = al
a2:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if c4 != 0 {
		goto a4
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bE {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bE + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = am
a4:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if c5 != 0 {
		goto a6
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bF {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bF + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = an
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if c6 != 0 {
		goto a8
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bG {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bG + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ao
a8:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if c7 != 0 {
		goto ba
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bH {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bH + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ap
ba:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c8 != 0 {
		goto bc
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bI {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bI + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aq
bc:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if c9 != 0 {
		goto be
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bJ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bJ + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ar
be:
	da = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if da != 0 {
		goto bg
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bK {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bK + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = as
bg:
	db = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if db != 0 {
		goto bi
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bL {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bL + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = at
bi:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dc != 0 {
		goto bk
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bM {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bM + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = au
bk:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dd != 0 {
		goto bm
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bN + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = av
bm:
	de = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if de != 0 {
		goto bo
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bO {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bO + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aw
bo:
	df = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if df != 0 {
		goto bq
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bP {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bP + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ax
bq:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dg != 0 {
		goto bs
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bQ {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bQ + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ay
bs:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dh != 0 {
		goto bu
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bR {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bR + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = az
bu:
	di = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if di != 0 {
		goto bw
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bS {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bS + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aA
bw:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dj != 0 {
		goto by
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bT {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bT + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aB
by:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if dk != 0 {
		goto bA
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bU {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bU + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aC
bA:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if dl != 0 {
		goto bC
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bV {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bV + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aD
bC:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dm != 0 {
		goto bE
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bW {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bW + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aE
bE:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dn != 0 {
		goto bG
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bX {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bX + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aF
bG:
	do = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if do != 0 {
		goto bI
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bY {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bY + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aG
bI:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dp != 0 {
		goto bK
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bZ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bZ + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aH
bK:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dq != 0 {
		goto bM
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+132))
	b0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b0 + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aI
bM:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dr != 0 {
		goto bO
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+136))
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b1 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b1 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aJ
bO:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if ds != 0 {
		goto bQ
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+140))
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b2 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b2 + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aK
bQ:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if dt != 0 {
		goto bS
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+144))
	b3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b3 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b3 + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aL
bS:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if b4 != 0 {
		aO = b4
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+148))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b5 {
		f = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b5 + 1
	f = j
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(ac))) = bv + 1
	ad = ac
	goto f
t:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bu {
		ad = ab
		goto f
	}
	ac = ab
	bv = bu
	goto k
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bt < 1073741824 {
		ac = aa
		bv = bt
		goto k
	}
	ad = aa
	goto f
n:
	b6 = e + 6745
	goto o
p:
	b7 = e + 125320
	goto q
}
func Fn9075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dP, b, bv, dQ, ab, bw, aV, bx, aW, by, dR, dS, aX, bz, aY, bA int32
	var ac, dT, dU, dV, dW, dX, bB, aZ, a0, bC, dY, bD, bE, a1, D, E int32
	var dZ, d0, d1, d2, bF, f, bG, s, bH, d3, d4, bI, bJ, bK, bL, a2 int32
	var d5, d6, c, bM, bN, bO, bP, bQ, bR, d7, a3, d8, K, bS, bT, d9 int32
	var ea, eb, bU, k, bV, ec, ed, bW, ee, ef, eg, F, bX, eh, ei, a4 int32
	var a5, bY, bZ, b0, b1, L, G, b2, b3, N, b4, b5, b6, b7, b8, b9 int32
	var ej, ek, h, ca, cb, cc, cd, ce, el, ad, em, en, a6, eo, ep, i int32
	var cf, cg, ae, af, ag, ah, eq, er, es, ch, ci, cj, ai, et, a7, l int32
	var ck, O, g, eu, cl, aj, t, u, a8, cm, ev, d, cn, co, ew, ex int32
	var cp, cq, ak, cr, ey, cs, a9, ct, cu, P, ez, eA, eB, eC, ba, cv int32
	var cw, cx, eD, eE, eF, al, cy, bb, cz, cA, bc, cB, Q, R, cC, cD int32
	var am, j, cE, cF, eG, bd, q, S, cG, eH, eI, cH, cI, cJ, cK, cL int32
	var e, n, cM, cN, cO, cP, eJ, T, eK, eL, be, eM, eN, eO, eP, cQ int32
	var o, eQ, eR, eS, eT, eU, bf, cR, cS, cT, cU, bg, bh, cV, cW, cX int32
	var cY, cZ, eV, eW, eX, eY, r, c0, c1, c2, c3, c4, c5, eZ, U, V int32
	var c6, e0, an, ao, c7, c8, v, ap, aq, ar, c9, da, db, dc, dd, e1 int32
	var de, df, e2, e3, e4, H, I, J, bi, bj, bk, bl, bm, bn, dg, as int32
	var at, au, av, aw, ax, W, ay, dh, di, dj, bo, bp, X, az, aA, aB int32
	var aC, aD, aE, aF, aG, dk, dl, w, x, aH, aI, aJ, aK, y, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, bq, br, bs, bt, bu, aL int32
	var aM, aN, aO, aP, dy, dz, z, A, p, B, C, dA, dB, dC, dD, dE int32
	var dF, aQ, dG, dH, aR, dI, dJ, Y, aS, e5, e6, e7, aT, dK, dL, aU int32
	var dM, dN, dO, Z, aa int32
	var e8 int64
	_, _, _, _, _ = dV, eC, eF, e4, e7
	dP = m.G0
	b = dP - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	bv = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dQ
	e8 = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e8
	if l3 == 0 {
		goto D
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto e
	}
	if ab == 0 {
		goto D
	}
	bw = l1 + l2<<2
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto E
	case 2:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 25624
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 27635
	dT = m.G15
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, ac+124861, b+48)
	a = m.M
f:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aU == 0 {
		goto n
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dM {
		goto n
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dN
	if dN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
n:
	dO = m.G1
	Fn8765(m, dO+25584, 2502, dO+3787)
	a = m.M
	Z = b
	aa = 0
g:
	m.G0 = Z + 128
	return aa
e:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aT == 0 {
		goto f
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dK {
		goto f
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dL
	if dL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS + 25624
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS + 27635
	e5 = m.G15
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, aS+124861, b+80)
	a = m.M
	goto e
am:
	Y = D + 2
	goto c
an:
	Y = D + 3
	goto c
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bG + 1
ao:
	s = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bH = 0
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[271])))
	bI = m.Env.PySequence_Contains(m, f, d4)
	a = m.M
	if bH <= bI {
		goto ap
	}
	bJ = 0
	ae = f
	af = bJ
	ag = bJ
	ah = 2511
o:
	ds = ae
	dt = af
	du = 0
	dv = ag
	dw = ah
aq:
	dx = m.G1
	Fn8765(m, dx+25584, dw, dx+3787)
	a = m.M
	bq = ds
	br = dt
	bs = du
	bt = dv
	bu = bH
ar:
	if bt == 0 {
		z = bq
		A = br
		p = b
		B = bs
		C = bu
		goto p
	}
	aL = bq
	aM = br
	aN = bs
	aO = bt
	aP = bu
as:
	dy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dy {
		z = aL
		A = aM
		p = b
		B = aN
		C = aP
		goto p
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dz
	if dz != 0 {
		z = aL
		A = aM
		p = b
		B = aN
		C = aP
		goto p
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	z = aL
	A = aM
	p = b
	B = aN
	C = aP
p:
	if A == 0 {
		goto q
	}
	dA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dA {
		goto q
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dB
	if dB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	if B == 0 {
		goto r
	}
	dC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dC {
		goto r
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dD
	if dD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if z == 0 {
		goto s
	}
	dE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dE {
		goto s
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dF
	if dF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+120))
	if aQ == 0 {
		goto t
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dG {
		goto t
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dH
	if dH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
t:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+124))
	if aR == 0 {
		Z = p
		aa = C
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dI {
		Z = p
		aa = C
		goto g
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dJ
	if dJ != 0 {
		Z = p
		aa = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	Z = p
	aa = C
	goto g
F:
	bB = (2 - l2) & 3
	if bB == 0 {
		a1 = l2
		goto at
	}
	aZ = l2
	a0 = b + 120 + l2<<2
	bC = bB
au:
	dY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if dY == 0 {
		Y = aZ
		goto c
	}
	bD = aZ + 1
	bE = bC + -1
	if bE != 0 {
		aZ = bD
		a0 = a0 + 4
		bC = bE
		goto au
	}
	a1 = bD
at:
	if uint32(l2+1) < 3 {
		goto h
	}
	D = a1
	E = b + 120 + a1<<2
av:
	dZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if dZ == 0 {
		Y = D
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if d0 != 0 {
		goto aw
	}
	Y = D + 1
	goto c
aj:
	dW = m.G1
	dX = Fn8903(m, l3, bw, b+104, b+120, l2, ab, dW+25624)
	a = m.M
	if dX < 0 {
		goto e
	}
	goto F
D:
	if l2 != 2 {
		goto al
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bz {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bz + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bA {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bA + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	goto h
E:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < by {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = by + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	dR = m.G1
	dS = Fn8903(m, l3, bw, b+104, b+120, l2, ab, dR+25624)
	a = m.M
	if dS < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto F
ak:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bx {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bx + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	goto E
aw:
	d1 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if d1 == 0 {
		goto am
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if d2 == 0 {
		goto an
	}
	bF = D + 4
	if bF != 2 {
		D = bF
		E = E + 16
		goto av
	}
	goto h
i:
	if w == 0 {
		goto u
	}
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dm {
		goto u
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dn
	if dn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if x == 0 {
		goto v
	}
	do = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < do {
		goto v
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dp
	if dp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if y == 0 {
		goto w
	}
	dq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dq {
		goto w
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dr
	if dr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	ds = c
	dt = aK
	du = aI
	dv = aH
	dw = aJ
	goto aq
G:
	dk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dk {
		w = az
		x = aB
		aH = aC
		aI = aD
		aJ = aE
		aK = aF
		y = aG
		goto i
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dl
	if dl != 0 {
		w = az
		x = aB
		aH = aC
		aI = aD
		aJ = aE
		aK = aF
		y = aG
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	w = az
	x = aB
	aH = aC
	aI = aD
	aJ = aE
	aK = aF
	y = aG
	goto i
x:
	X = 0
	az = X
	aA = s
	aB = bo
	aC = X
	aD = X
	aE = bp
	aF = X
	aG = X
	goto G
H:
	bo = 0
	bp = 2515
	goto x
I:
	aL = c
	aM = 0
	aN = 0
	aO = dj
	aP = c
	goto as
y:
	dh = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dh {
		goto J
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = di
	if di != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	if at == 0 {
		w = as
		x = au
		aH = h
		aI = av
		aJ = aw
		aK = ax
		y = ay
		goto i
	}
	az = as
	aA = at
	aB = au
	aC = h
	aD = av
	aE = aw
	aF = ax
	aG = ay
	goto G
z:
	dg = 0
	as = bi
	at = bj
	au = dg
	av = bk
	aw = bl
	ax = bm
	W = bn
	ay = dg
	goto y
a:
	bi = H
	bj = I
	bk = u
	bl = J
	bm = t
	bn = g
	goto z
K:
	db = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < db {
		goto L
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dc
	if dc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	dd = 0
	e1 = Fn8926(m)
	a = m.M
	if e1 != 0 {
		H = dd
		I = q
		J = am
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = da
	de = m.G1
	if q != 0 {
		goto aB
	}
	df = 27635
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = de + df
	e2 = m.G9
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, de+53039, b+32)
	a = m.M
	H = dd
	I = q
	J = am
	goto a
j:
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c9 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = c9 + 1
aD:
	bq = v
	br = ap
	bs = aq
	bt = ar
	bu = v
	goto ar
aE:
	eq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	er = m.G14
	if eq != er {
		goto M
	}
	es = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, i)
	a = m.M
	if es == 0 {
		goto M
	}
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	if ch <= 1073741823 {
		goto aF
	}
	g = i
k:
	eu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= eu {
		goto aG
	}
	cl = 0
	an = cl
	ao = cl
aH:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c7 {
		v = c
		ap = an
		aq = ao
		ar = h
		goto j
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c8
	if c8 != 0 {
		v = c
		ap = an
		aq = ao
		ar = h
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	v = c
	ap = an
	aq = ao
	ar = h
	goto j
ap:
	if bI != 1 {
		bK = 0
		v = f
		ap = bK
		aq = 0
		ar = bK
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bL + 1
aI:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	c = m.Env.PyObject_VectorcallMethod(m, d6, b+104, int32(-2147483647), a2)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto N
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if c == 0 {
		ae = f
		af = 0
		ag = a2
		ah = 2513
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto O
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bQ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bQ + 1
aJ:
	bR = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[273])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[274])))
	d8 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d7, a3, d8)
	a = m.M
	if K == 0 {
		goto aK
	}
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		k = K
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bS + 1
	k = K
P:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = m.G16
	ed = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[271])))
	if bV == ec {
		goto aL
	}
	ee = m.G35
	if bV != ee {
		goto aM
	}
aL:
	ef = Fn8924(m, c, bW)
	a = m.M
	F = ef
aN:
	bX = 2515
	if F == 0 {
		bo = k
		bp = bX
		goto x
	}
	eh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ei = m.G12
	if eh == ei {
		goto aO
	}
	L = k
	G = 0
	b2 = b + 108
	b3 = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	N = Fn8758(m, L, b2, b3)
	a = m.M
	if G == 0 {
		goto A
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b4 {
		goto A
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b5
	if b5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	b6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b6 {
		goto Q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
R:
	if N != 0 {
		goto aQ
	}
	bo = 0
	bp = bX
	goto x
aK:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aR
	}
	d9 = m.G22
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bT, ea)
	a = m.M
	if eb == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bU = Fn8768(m, a3)
	a = m.M
	if bU == 0 {
		goto H
	}
	k = bU
	goto P
aM:
	eg = m.Env.PyObject_GetItem(m, c, bW)
	a = m.M
	F = eg
	goto aN
aO:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bY {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bY + 1
aS:
	bZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bZ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bZ + 1
aT:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	L = a4
	G = a5
	b2 = b + 104
	b3 = 2
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	h = m.Env.PyObject_VectorcallMethod(m, ek, b+104, int32(-2147483646), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		goto T
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	cc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cc {
		goto U
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cd
	if cd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	if h == 0 {
		ce = 0
		ae = c
		af = ce
		ag = ce
		ah = 2515
		goto o
	}
	el = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != el {
		goto aU
	}
	em = m.G5
	if 1073741823 < ad {
		dj = em
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
	en = m.G5
	dj = en
	goto I
aU:
	if 1073741823 < ad {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
aV:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	i = m.Env.PyObject_VectorcallMethod(m, ep, b+104, int32(-2147483647), a6)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	if i != 0 {
		goto aE
	}
	ae = c
	af = a6
	ag = h
	ah = 2521
	goto o
W:
	if 1073741823 < a7 {
		goto X
	}
	ck = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		g = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O + 1
	if O == 1073741823 {
		g = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		g = l
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = l
	goto k
M:
	cj = m.Env.PySequence_List(m, i)
	a = m.M
	if cj != 0 {
		goto aW
	}
	ai = 0
	bi = ai
	bj = ai
	bk = ai
	bl = 2521
	bm = ai
	bn = i
	goto z
aF:
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ci
	a7 = ci
	l = i
	goto W
aW:
	et = *(*int32)(unsafe.Add(a, uint32(i)))
	a7 = et
	l = cj
	goto W
aG:
	aj = 0
	t = aj
	u = aj
	a8 = aj
	cm = aj
aX:
	ev = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = *(*int32)(unsafe.Add(a, uint32(ev+a8)))
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cn + 1
aY:
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ew = m.G13
	if co == ew {
		goto aZ
	}
	ex = m.G14
	if co != ex {
		goto a0
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cp != 2 {
		P = cp
		goto Y
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cr {
		cs = cq
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cr + 1
	ey = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = ey
a1:
	a9 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ct <= 1073741823 {
		cA = ak
		bc = a9
		cB = ct
		goto Z
	}
	Q = ak
	R = a9
aa:
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cC {
		e = Q
		n = R
		goto l
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cD
	if cD == 0 {
		cJ = d
		cK = Q
		cL = R
		goto ab
	}
	e = Q
	n = R
l:
	if t == 0 {
		goto B
	}
	cM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cM {
		goto B
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cN
	if cN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	if u == 0 {
		goto C
	}
	cO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cO {
		goto C
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cP
	if cP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	eJ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[271])))
	eK = m.G5
	if T != eK {
		goto a2
	}
	eL = m.G5
	if e != eL {
		goto m
	}
b:
	c6 = cm + 1
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c6 < e0 {
		t = e
		u = n
		a8 = a8 + 4
		cm = c6
		goto aX
	}
	an = e
	ao = n
	goto aH
ab:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	e = cK
	n = cL
	goto l
a0:
	am = 2521
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto a3
	}
	H = d
	I = 0
	J = am
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(bc))) = cB + 1
	Q = cA
	R = bc
	goto aa
a4:
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cy {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cy + 1
a5:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741824 <= cz {
		Q = al
		R = bb
		goto aa
	}
	cA = al
	bc = bb
	cB = cz
	goto Z
Y:
	if P < 3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ez = m.G1
	eA = m.G9
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, ez+124945, b)
	a = m.M
	H = d
	I = 0
	J = 2521
	goto a
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cu == 2 {
		goto a4
	}
	P = cu
	goto Y
a6:
	ba = 0
	cv = 2521
	if P < ba {
		H = d
		I = ba
		J = cv
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	cw = m.G1
	if P == 1 {
		goto a7
	}
	cx = 27635
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cw + cx
	eD = m.G9
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, cw+53039, b+16)
	a = m.M
	H = d
	I = ba
	J = cv
	goto a
a7:
	cx = 125320
	goto a8
a3:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto ac
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	eG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(eG)+112))
	q = m.T0[bd].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if q == 0 {
		da = 0
		goto K
	}
	S = m.T0[bd].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if S == 0 {
		da = 1
		goto K
	}
	cG = 0
	eH = m.T0[bd].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	eI = Fn8930(m, eH, 2)
	a = m.M
	if !(cG <= eI) {
		as = cG
		at = q
		au = S
		av = u
		aw = am
		ax = t
		W = g
		ay = j
		goto y
	}
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		e = q
		n = S
		goto l
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI != 0 {
		e = q
		n = S
		goto l
	}
	cJ = j
	cK = q
	cL = S
	goto ab
d:
	bi = U
	bj = 0
	bk = n
	bl = V
	bm = e
	bn = g
	goto z
ad:
	if cU != 0 {
		goto b
	}
	bg = 0
	bh = 2524
	cV = m.Env.PySequence_Contains(m, h, e)
	a = m.M
	if cV < bg {
		U = bg
		V = bh
		goto d
	}
	if cV != 1 {
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+52))
	cY = *(*int32)(unsafe.Add(a, uint32(cW)+56))
	if cY == 0 {
		goto ae
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if cZ == 0 {
		goto ae
	}
	eV = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, h, e)
	a = m.M
	r = eV
af:
	if r == 0 {
		U = bg
		V = bh
		goto d
	}
	c0 = 0
	c1 = Fn8904(m, r, n)
	a = m.M
	if c0 <= c1 {
		goto a9
	}
	c2 = 0
	as = r
	at = c2
	au = c2
	av = n
	aw = bh
	ax = e
	W = g
	ay = c0
	goto y
m:
	cQ = 2522
	o = m.Env.PyObject_RichCompare(m, e, T, int32(2))
	a = m.M
	if o != 0 {
		goto ba
	}
	U = 0
	V = cQ
	goto d
a2:
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eM = m.G10
	if be == eM {
		goto m
	}
	eN = m.G26
	if be != eN {
		goto bb
	}
	if e == T {
		goto b
	}
	goto m
bb:
	eO = m.G27
	if be != eO {
		goto m
	}
	if e == T {
		goto b
	}
	eP = m.Env.PyUnicode_Equal(m, e, T)
	a = m.M
	cU = base.B2i32(eP != 0)
	goto ad
ba:
	eQ = m.G18
	if o == eQ {
		goto ag
	}
	eR = m.G17
	if o == eR {
		goto ag
	}
	eS = m.G5
	if o != eS {
		goto bc
	}
ag:
	eT = m.G18
	bf = base.B2i32(o == eT)
bd:
	cR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cR {
		goto ah
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cS
	if cS != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	cT = 0
	if bf < cT {
		U = cT
		V = cQ
		goto d
	}
	cU = bf
	goto ad
bc:
	eU = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bf = eU
	goto bd
ae:
	if cX == 0 {
		goto be
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	if eW != 0 {
		eX = Fn8769(m, h, e)
		a = m.M
		r = eX
		goto af
	}
be:
	eY = Fn8770(m, h, e)
	a = m.M
	r = eY
	goto af
a9:
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c3 {
		goto ai
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c4
	if c4 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	if c1 == 0 {
		goto b
	}
	c5 = 0
	eZ = m.Env.PyObject_DelItem(m, c, e)
	a = m.M
	if c5 <= eZ {
		goto b
	}
	U = c5
	V = 2525
	goto d
aB:
	df = 125320
	goto aC
}
func Fn9323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, b, aX, de, O, aY, ar, aZ, as, a0, df, dg, at, a1, au, a2 int32
	var P, dh, di, dj, dk, dl, a3, av, aw, a4, dm, a5, a6, ax, x, y int32
	var dn, do, dp, dq, a7, a8, a9, n, dr, ay, s, ds, ba, az, bb, aA int32
	var bc, dt, Q, e, f, bd, be, du, aB, dv, D, bf, bg, dw, dx, dy int32
	var aC, o, dz, dA, R, S, bh, bi, bj, bk, z, E, bl, bm, A, bn int32
	var bo, bp, bq, br, T, bs, bt, bu, bv, bw, bx, U, by, bz, bA, V int32
	var bB, bC, aD, F, dB, t, p, dC, bD, dD, dE, dF, dG, dH, aE, bE int32
	var aF, bF, dI, bG, aG, bH, dJ, dK, aH, dL, W, bI, X, bJ, bK, bL int32
	var Y, bM, bN, bO, bP, bQ, bR, G, dM, aI, u, dN, bS, aJ, bT, Z int32
	var bU, bV, bW, bX, aK, bY, bZ, b0, aL, b1, b2, aM, b3, dO, aN, j int32
	var k, b4, b5, dP, aO, dQ, H, b6, b7, dR, dS, dT, aP, q, dU, dV int32
	var aa, ab, b8, b9, ca, cb, B, I, cc, cd, C, ce, cf, cg, ch, ci int32
	var ac, cj, ck, cl, cm, cn, co, ad, cp, cq, l, ae, cr, cs, ct, cu int32
	var dW, af, v, r, dX, cv, dY, dZ, d0, d1, d2, aQ, cw, aR, cx, d3 int32
	var cy, aS, cz, d4, d5, aT, ag, d6, aU, d7, J, cA, cB, d8, d9, ea int32
	var cC, g, eb, cD, ec, cE, aV, ed, ee, cF, ef, eg, eh, ei, cG, K int32
	var cH, cI, ah, aW, cJ, cK, c, d, cL, ai, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, i, w, aj, cV, cW, ak, cX, cY, al, cZ, c0, c1, c2 int32
	var c3, h, am, c4, c5, an, c6, c7, L, ao, ej, ek, el, ap, c8, c9 int32
	var aq, da, db, dc, N int32
	var em int64
	_, _ = dj, el
	dd = m.G0
	b = dd - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aX = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	em = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = em
	if l3 == 0 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto g
	}
	if O == 0 {
		goto K
	}
	aY = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto L
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 87172
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 27635
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, P+124861, b)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto n
	}
	da = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < da {
		goto n
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = db
	if db != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	dc = m.G1
	Fn9155(m, dc+86896, 1227, dc+2093)
	a = m.M
	N = 0
i:
	m.G0 = b + 96
	return N
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c8 {
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 87172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 27635
	ej = m.G15
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ao+124861, b+32)
	a = m.M
	goto g
ac:
	L = x + 2
	goto f
ad:
	L = x + 3
	goto f
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a9 = b + 60
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ay = dr
ae:
	s = *(*int32)(unsafe.Add(a, uint32(ay)))
	if s == 0 {
		goto af
	}
	ds = m.G5
	if s != ds {
		goto ag
	}
af:
	ba = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if ba != 0 {
		ay = ba
		goto ae
	}
	az = 0
	Q = az
	e = az
	f = az
ah:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	be = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[279])))
	aB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[280])))
	dv = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, du, aB, dv)
	a = m.M
	if D == bd {
		goto ai
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bf + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	o = D
ak:
	dz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dA = m.G12
	if dz == dA {
		goto al
	}
	z = 0
	E = o
	bl = -2147483647
	bm = a9
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = Fn9148(m, E, bm, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	if z == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	if A == 0 {
		goto an
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)+92))
	T = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = Q
	if T == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if e == 0 {
		h = A
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		h = A
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		h = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = A
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		N = h
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c6 {
		N = h
		goto i
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c7
	if c7 != 0 {
		N = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	N = h
	goto i
N:
	a3 = (2 - l2) & 3
	if a3 == 0 {
		ax = l2
		goto ao
	}
	av = l2
	aw = b + 72 + l2<<2
	a4 = a3
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dm == 0 {
		L = av
		goto f
	}
	a5 = av + 1
	a6 = a4 + -1
	if a6 != 0 {
		av = a5
		aw = aw + 4
		a4 = a6
		goto ap
	}
	ax = a5
ao:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = ax
	y = b + 72 + ax<<2
aq:
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if dn == 0 {
		L = x
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if do != 0 {
		goto ar
	}
	L = x + 1
	goto f
Z:
	dk = m.G1
	dl = Fn9212(m, l3, aY, b+56, b+72, l2, O, dk+87172)
	a = m.M
	if dl < 0 {
		goto g
	}
	goto N
K:
	if l2 != 2 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a2 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a2 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto j
L:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	df = m.G1
	dg = Fn9212(m, l3, aY, b+56, b+72, l2, O, df+87172)
	a = m.M
	if dg < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto N
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto L
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if dp == 0 {
		goto ac
	}
	dq = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dq == 0 {
		goto ad
	}
	a7 = x + 4
	if a7 != 2 {
		x = a7
		y = y + 16
		goto aq
	}
	goto j
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bb + 1
aw:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bc {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bc + 1
ax:
	dt = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	Q = s
	e = dt
	f = aA
	goto ah
d:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == bA {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	F = *(*int32)(unsafe.Add(a, uint32(n)+88))
	dB = m.G9
	if F == aD {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p = *(*int32)(unsafe.Add(a, uint32(dB)))
	if t != p {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = 0
	X = F
az:
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	bL = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = Q
	if Y == 0 {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if f == 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto v
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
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
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aI = dM
aA:
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	if u == 0 {
		goto aB
	}
	dN = m.G5
	if u != dN {
		goto aC
	}
aB:
	bS = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bS != 0 {
		aI = bS
		goto aA
	}
	aJ = 0
	aN = aJ
	j = aJ
	k = aJ
aD:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	b5 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[279])))
	aO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[281])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dP, aO, dQ)
	a = m.M
	if H == b4 {
		goto aE
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	q = H
aG:
	dU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dV = m.G12
	if dU == dV {
		goto aH
	}
	B = 0
	I = q
	cc = -2147483647
	cd = a9
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = Fn9148(m, I, cd, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	if B == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cg {
		goto O
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ch
	if ch != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if C == 0 {
		goto aJ
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aN
	if ac == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if k == 0 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if j == 0 {
		h = C
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		h = C
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		h = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = C
	goto b
ai:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aK
	}
	dw = m.G22
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bg, dx)
	a = m.M
	if dy == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aC = Fn9158(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	if aC == 0 {
		goto d
	}
	o = aC
	goto ak
al:
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bh {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bh + 1
aL:
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bi {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bi + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto P
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	z = R
	E = S
	bl = 2
	bm = b + 56
	goto am
an:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if U == 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	if bz != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj == 0 {
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		goto A
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	if cW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		goto C
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	c3 = m.G1
	Fn9155(m, c3+86896, w, c3+2093)
	a = m.M
	h = 0
	goto b
Q:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	i = cS
	w = cU
	goto c
aC:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b2 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b2 + 1
aN:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b3 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b3 + 1
aO:
	dO = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	aN = u
	j = dO
	k = aM
	goto aD
k:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = Q
	if Z == 0 {
		goto E
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bU {
		goto E
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bV
	if bV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto F
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aK = 0
	bY = 1230
	if e == aK {
		i = aK
		w = bY
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		i = aK
		w = bY
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	aL = 0
	b1 = 1230
	if b0 == aL {
		cS = aL
		cT = e
		cU = b1
		goto Q
	}
	i = aL
	w = b1
	goto c
ay:
	dC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dC)+84))
	if bD&67108864 == 0 {
		goto aP
	}
	dD = Fn9306(m, t, p)
	a = m.M
	aH = dD
R:
	if aH == 0 {
		goto k
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n)+88))
	W = dL
S:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = bI
	if W == bI {
		goto t
	}
	X = W
	goto az
aP:
	dE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+84))
	if -1 < dF {
		goto l
	}
	if -1 < bD {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if dG&1073741824 == 0 {
		goto l
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dH&64 == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if aE == 0 {
		goto aQ
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if bE < 1 {
		goto k
	}
	aF = aE + 16
	bF = bE
aR:
	dI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dI == p {
		W = F
		goto S
	}
	bG = bF + -1
	if bG == 0 {
		goto k
	}
	aF = aF + 4
	bF = bG
	goto aR
l:
	dK = m.Env.PyErr_GivenExceptionMatches(m, t, p)
	a = m.M
	aH = dK
	goto R
aQ:
	aG = t
aS:
	if aG == 0 {
		goto aT
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if bH != p {
		aG = bH
		goto aS
	}
	W = F
	goto S
aT:
	dJ = m.G24
	aH = base.B2i32(p == dJ)
	goto R
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == l {
		goto G
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		goto G
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(G)+88))
	dW = m.G9
	af = 1235
	if cu == ct {
		c = l
		d = af
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	r = *(*int32)(unsafe.Add(a, uint32(dW)))
	if v == r {
		goto H
	}
	dX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(dX)+84))
	if cv&67108864 == 0 {
		goto aU
	}
	dY = Fn9306(m, v, r)
	a = m.M
	aT = dY
T:
	if aT == 0 {
		c = l
		d = af
		goto a
	}
H:
	ag = m.G1
	Fn9155(m, ag+86896, 1235, ag+2093)
	a = m.M
	Fn9307(m, G, b+92, b+88, b+84)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[279])))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[282])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aU, d7)
	a = m.M
	if J == 0 {
		goto aV
	}
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cA {
		g = J
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cA + 1
	g = J
U:
	eb = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[283])))
	ec = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ec)+64))
	if cE == 0 {
		goto aW
	}
	aV = 1237
	ed = m.G1
	ee = m.Env.Py_EnterRecursiveCall(m, ed+12782)
	a = m.M
	if ee == 0 {
		goto aX
	}
	c = g
	d = aV
a:
	cL = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aN
	if ai == 0 {
		goto I
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		goto I
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	if k == 0 {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cO {
		goto J
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cP
	if cP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if j == 0 {
		i = c
		w = d
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cQ {
		i = c
		w = d
		goto c
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	if cR != 0 {
		i = c
		w = d
		goto c
	}
	cS = c
	cT = j
	cU = d
	goto Q
aE:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aY
	}
	dR = m.G22
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, b7, dS)
	a = m.M
	if dT == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	aP = Fn9158(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	if aP == 0 {
		goto e
	}
	q = aP
	goto aG
aH:
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b8 + 1
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	B = aa
	I = ab
	cc = 2
	cd = b + 56
	goto aI
aJ:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto e
aU:
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+84))
	if -1 < d0 {
		goto m
	}
	if -1 < cv {
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if d1&1073741824 == 0 {
		goto m
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if d2&64 == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if aQ == 0 {
		goto a1
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if cw < 1 {
		c = l
		d = af
		goto a
	}
	aR = aQ + 16
	cx = cw
a2:
	d3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if d3 == r {
		goto H
	}
	cy = cx + -1
	if cy == 0 {
		c = l
		d = af
		goto a
	}
	aR = aR + 4
	cx = cy
	goto a2
m:
	d5 = m.Env.PyErr_GivenExceptionMatches(m, v, r)
	a = m.M
	aT = d5
	goto T
a1:
	aS = v
a3:
	if aS == 0 {
		goto a4
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if cz != r {
		aS = cz
		goto a3
	}
	goto H
a4:
	d4 = m.G24
	aT = base.B2i32(r == d4)
	goto T
aV:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto W
	}
	d8 = m.G22
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, cB, d9)
	a = m.M
	if ea != 0 {
		goto a5
	}
	c = l
	d = 1237
	goto a
W:
	cC = Fn9158(m, aU)
	a = m.M
	if cC != 0 {
		g = cC
		goto U
	}
	c = l
	d = 1237
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
X:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto Y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	ah = 0
	Fn9224(m, K, ah)
	a = m.M
	aW = 1237
	cJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cJ {
		c = ah
		d = aW
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cK
	if cK != 0 {
		c = ah
		d = aW
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	c = ah
	d = aW
	goto a
aW:
	cG = m.Env.PyObject_Call(m, g, cD, int32(0))
	a = m.M
	if cG != 0 {
		K = cG
		goto X
	}
	c = g
	d = 1237
	goto a
aX:
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, g, cD, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cF != 0 {
		K = cF
		goto X
	}
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef != 0 {
		c = g
		d = aV
		goto a
	}
	eg = m.G1
	eh = m.G20
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	m.Env.PyErr_SetString(m, ei, eg+51519)
	a = m.M
	c = g
	d = aV
	goto a
}
func Fn9327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, b, aX, de, O, aY, ar, aZ, as, a0, df, dg, at, a1, au, a2 int32
	var P, dh, di, dj, dk, dl, a3, av, aw, a4, dm, a5, a6, ax, x, y int32
	var dn, do, dp, dq, a7, a8, a9, n, dr, ay, s, ds, ba, az, bb, aA int32
	var bc, dt, Q, e, f, bd, be, du, aB, dv, D, bf, bg, dw, dx, dy int32
	var aC, o, dz, dA, R, S, bh, bi, bj, bk, z, E, bl, bm, A, bn int32
	var bo, bp, bq, br, T, bs, bt, bu, bv, bw, bx, U, by, bz, bA, V int32
	var bB, bC, aD, F, dB, t, p, dC, bD, dD, dE, dF, dG, dH, aE, bE int32
	var aF, bF, dI, bG, aG, bH, dJ, dK, aH, dL, W, bI, X, bJ, bK, bL int32
	var Y, bM, bN, bO, bP, bQ, bR, G, dM, aI, u, dN, bS, aJ, bT, Z int32
	var bU, bV, bW, bX, aK, bY, bZ, b0, aL, b1, b2, aM, b3, dO, aN, j int32
	var k, b4, b5, dP, aO, dQ, H, b6, b7, dR, dS, dT, aP, q, dU, dV int32
	var aa, ab, b8, b9, ca, cb, B, I, cc, cd, C, ce, cf, cg, ch, ci int32
	var ac, cj, ck, cl, cm, cn, co, ad, cp, cq, l, ae, cr, cs, ct, cu int32
	var dW, af, v, r, dX, cv, dY, dZ, d0, d1, d2, aQ, cw, aR, cx, d3 int32
	var cy, aS, cz, d4, d5, aT, ag, d6, aU, d7, J, cA, cB, d8, d9, ea int32
	var cC, g, eb, cD, ec, cE, aV, ed, ee, cF, ef, eg, eh, ei, cG, K int32
	var cH, cI, ah, aW, cJ, cK, c, d, cL, ai, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, i, w, aj, cV, cW, ak, cX, cY, al, cZ, c0, c1, c2 int32
	var c3, h, am, c4, c5, an, c6, c7, L, ao, ej, ek, el, ap, c8, c9 int32
	var aq, da, db, dc, N int32
	var em int64
	_, _ = dj, el
	dd = m.G0
	b = dd - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aX = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	em = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = em
	if l3 == 0 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto g
	}
	if O == 0 {
		goto K
	}
	aY = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto L
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 87172
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 27635
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, P+124861, b)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto n
	}
	da = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < da {
		goto n
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = db
	if db != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	dc = m.G1
	Fn9155(m, dc+87138, 1266, dc+2093)
	a = m.M
	N = 0
i:
	m.G0 = b + 96
	return N
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c8 {
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 87172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 27635
	ej = m.G15
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ao+124861, b+32)
	a = m.M
	goto g
ac:
	L = x + 2
	goto f
ad:
	L = x + 3
	goto f
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a9 = b + 60
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ay = dr
ae:
	s = *(*int32)(unsafe.Add(a, uint32(ay)))
	if s == 0 {
		goto af
	}
	ds = m.G5
	if s != ds {
		goto ag
	}
af:
	ba = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if ba != 0 {
		ay = ba
		goto ae
	}
	az = 0
	Q = az
	e = az
	f = az
ah:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	be = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[279])))
	aB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[284])))
	dv = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, du, aB, dv)
	a = m.M
	if D == bd {
		goto ai
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bf + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	o = D
ak:
	dz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dA = m.G12
	if dz == dA {
		goto al
	}
	z = 0
	E = o
	bl = -2147483647
	bm = a9
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = Fn9148(m, E, bm, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	if z == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	if A == 0 {
		goto an
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)+92))
	T = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = Q
	if T == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if e == 0 {
		h = A
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		h = A
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		h = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = A
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		N = h
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c6 {
		N = h
		goto i
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c7
	if c7 != 0 {
		N = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	N = h
	goto i
N:
	a3 = (2 - l2) & 3
	if a3 == 0 {
		ax = l2
		goto ao
	}
	av = l2
	aw = b + 72 + l2<<2
	a4 = a3
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dm == 0 {
		L = av
		goto f
	}
	a5 = av + 1
	a6 = a4 + -1
	if a6 != 0 {
		av = a5
		aw = aw + 4
		a4 = a6
		goto ap
	}
	ax = a5
ao:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = ax
	y = b + 72 + ax<<2
aq:
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if dn == 0 {
		L = x
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if do != 0 {
		goto ar
	}
	L = x + 1
	goto f
Z:
	dk = m.G1
	dl = Fn9212(m, l3, aY, b+56, b+72, l2, O, dk+87172)
	a = m.M
	if dl < 0 {
		goto g
	}
	goto N
K:
	if l2 != 2 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a2 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a2 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto j
L:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	df = m.G1
	dg = Fn9212(m, l3, aY, b+56, b+72, l2, O, df+87172)
	a = m.M
	if dg < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto N
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto L
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if dp == 0 {
		goto ac
	}
	dq = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dq == 0 {
		goto ad
	}
	a7 = x + 4
	if a7 != 2 {
		x = a7
		y = y + 16
		goto aq
	}
	goto j
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bb + 1
aw:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bc {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bc + 1
ax:
	dt = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	Q = s
	e = dt
	f = aA
	goto ah
d:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == bA {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	F = *(*int32)(unsafe.Add(a, uint32(n)+88))
	dB = m.G9
	if F == aD {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p = *(*int32)(unsafe.Add(a, uint32(dB)))
	if t != p {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = 0
	X = F
az:
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	bL = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = Q
	if Y == 0 {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if f == 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto v
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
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
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aI = dM
aA:
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	if u == 0 {
		goto aB
	}
	dN = m.G5
	if u != dN {
		goto aC
	}
aB:
	bS = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bS != 0 {
		aI = bS
		goto aA
	}
	aJ = 0
	aN = aJ
	j = aJ
	k = aJ
aD:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	b5 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[279])))
	aO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[285])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dP, aO, dQ)
	a = m.M
	if H == b4 {
		goto aE
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	q = H
aG:
	dU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dV = m.G12
	if dU == dV {
		goto aH
	}
	B = 0
	I = q
	cc = -2147483647
	cd = a9
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = Fn9148(m, I, cd, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	if B == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cg {
		goto O
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ch
	if ch != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if C == 0 {
		goto aJ
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aN
	if ac == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if k == 0 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if j == 0 {
		h = C
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		h = C
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		h = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = C
	goto b
ai:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aK
	}
	dw = m.G22
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bg, dx)
	a = m.M
	if dy == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aC = Fn9158(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	if aC == 0 {
		goto d
	}
	o = aC
	goto ak
al:
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bh {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bh + 1
aL:
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bi {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bi + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto P
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	z = R
	E = S
	bl = 2
	bm = b + 56
	goto am
an:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if U == 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	if bz != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj == 0 {
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		goto A
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	if cW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		goto C
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	c3 = m.G1
	Fn9155(m, c3+87138, w, c3+2093)
	a = m.M
	h = 0
	goto b
Q:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	i = cS
	w = cU
	goto c
aC:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b2 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b2 + 1
aN:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b3 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b3 + 1
aO:
	dO = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	aN = u
	j = dO
	k = aM
	goto aD
k:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = Q
	if Z == 0 {
		goto E
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bU {
		goto E
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bV
	if bV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto F
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aK = 0
	bY = 1269
	if e == aK {
		i = aK
		w = bY
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		i = aK
		w = bY
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	aL = 0
	b1 = 1269
	if b0 == aL {
		cS = aL
		cT = e
		cU = b1
		goto Q
	}
	i = aL
	w = b1
	goto c
ay:
	dC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dC)+84))
	if bD&67108864 == 0 {
		goto aP
	}
	dD = Fn9306(m, t, p)
	a = m.M
	aH = dD
R:
	if aH == 0 {
		goto k
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n)+88))
	W = dL
S:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = bI
	if W == bI {
		goto t
	}
	X = W
	goto az
aP:
	dE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+84))
	if -1 < dF {
		goto l
	}
	if -1 < bD {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if dG&1073741824 == 0 {
		goto l
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dH&64 == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if aE == 0 {
		goto aQ
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if bE < 1 {
		goto k
	}
	aF = aE + 16
	bF = bE
aR:
	dI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dI == p {
		W = F
		goto S
	}
	bG = bF + -1
	if bG == 0 {
		goto k
	}
	aF = aF + 4
	bF = bG
	goto aR
l:
	dK = m.Env.PyErr_GivenExceptionMatches(m, t, p)
	a = m.M
	aH = dK
	goto R
aQ:
	aG = t
aS:
	if aG == 0 {
		goto aT
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if bH != p {
		aG = bH
		goto aS
	}
	W = F
	goto S
aT:
	dJ = m.G24
	aH = base.B2i32(p == dJ)
	goto R
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == l {
		goto G
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		goto G
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(G)+88))
	dW = m.G9
	af = 1274
	if cu == ct {
		c = l
		d = af
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	r = *(*int32)(unsafe.Add(a, uint32(dW)))
	if v == r {
		goto H
	}
	dX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(dX)+84))
	if cv&67108864 == 0 {
		goto aU
	}
	dY = Fn9306(m, v, r)
	a = m.M
	aT = dY
T:
	if aT == 0 {
		c = l
		d = af
		goto a
	}
H:
	ag = m.G1
	Fn9155(m, ag+87138, 1274, ag+2093)
	a = m.M
	Fn9307(m, G, b+92, b+88, b+84)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[279])))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[282])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aU, d7)
	a = m.M
	if J == 0 {
		goto aV
	}
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cA {
		g = J
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cA + 1
	g = J
U:
	eb = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[286])))
	ec = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ec)+64))
	if cE == 0 {
		goto aW
	}
	aV = 1276
	ed = m.G1
	ee = m.Env.Py_EnterRecursiveCall(m, ed+12782)
	a = m.M
	if ee == 0 {
		goto aX
	}
	c = g
	d = aV
a:
	cL = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aN
	if ai == 0 {
		goto I
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		goto I
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	if k == 0 {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cO {
		goto J
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cP
	if cP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if j == 0 {
		i = c
		w = d
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cQ {
		i = c
		w = d
		goto c
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	if cR != 0 {
		i = c
		w = d
		goto c
	}
	cS = c
	cT = j
	cU = d
	goto Q
aE:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aY
	}
	dR = m.G22
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, b7, dS)
	a = m.M
	if dT == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	aP = Fn9158(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	if aP == 0 {
		goto e
	}
	q = aP
	goto aG
aH:
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b8 + 1
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	B = aa
	I = ab
	cc = 2
	cd = b + 56
	goto aI
aJ:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto e
aU:
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+84))
	if -1 < d0 {
		goto m
	}
	if -1 < cv {
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if d1&1073741824 == 0 {
		goto m
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if d2&64 == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if aQ == 0 {
		goto a1
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if cw < 1 {
		c = l
		d = af
		goto a
	}
	aR = aQ + 16
	cx = cw
a2:
	d3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if d3 == r {
		goto H
	}
	cy = cx + -1
	if cy == 0 {
		c = l
		d = af
		goto a
	}
	aR = aR + 4
	cx = cy
	goto a2
m:
	d5 = m.Env.PyErr_GivenExceptionMatches(m, v, r)
	a = m.M
	aT = d5
	goto T
a1:
	aS = v
a3:
	if aS == 0 {
		goto a4
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if cz != r {
		aS = cz
		goto a3
	}
	goto H
a4:
	d4 = m.G24
	aT = base.B2i32(r == d4)
	goto T
aV:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto W
	}
	d8 = m.G22
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, cB, d9)
	a = m.M
	if ea != 0 {
		goto a5
	}
	c = l
	d = 1276
	goto a
W:
	cC = Fn9158(m, aU)
	a = m.M
	if cC != 0 {
		g = cC
		goto U
	}
	c = l
	d = 1276
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
X:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto Y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	ah = 0
	Fn9224(m, K, ah)
	a = m.M
	aW = 1276
	cJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cJ {
		c = ah
		d = aW
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cK
	if cK != 0 {
		c = ah
		d = aW
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	c = ah
	d = aW
	goto a
aW:
	cG = m.Env.PyObject_Call(m, g, cD, int32(0))
	a = m.M
	if cG != 0 {
		K = cG
		goto X
	}
	c = g
	d = 1276
	goto a
aX:
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, g, cD, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cF != 0 {
		K = cF
		goto X
	}
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef != 0 {
		c = g
		d = aV
		goto a
	}
	eg = m.G1
	eh = m.G20
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	m.Env.PyErr_SetString(m, ei, eg+51519)
	a = m.M
	c = g
	d = aV
	goto a
}
func Fn9331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, b, aX, de, O, aY, ar, aZ, as, a0, df, dg, at, a1, au, a2 int32
	var P, dh, di, dj, dk, dl, a3, av, aw, a4, dm, a5, a6, ax, x, y int32
	var dn, do, dp, dq, a7, a8, a9, n, dr, ay, s, ds, ba, az, bb, aA int32
	var bc, dt, Q, e, f, bd, be, du, aB, dv, D, bf, bg, dw, dx, dy int32
	var aC, o, dz, dA, R, S, bh, bi, bj, bk, z, E, bl, bm, A, bn int32
	var bo, bp, bq, br, T, bs, bt, bu, bv, bw, bx, U, by, bz, bA, V int32
	var bB, bC, aD, F, dB, t, p, dC, bD, dD, dE, dF, dG, dH, aE, bE int32
	var aF, bF, dI, bG, aG, bH, dJ, dK, aH, dL, W, bI, X, bJ, bK, bL int32
	var Y, bM, bN, bO, bP, bQ, bR, G, dM, aI, u, dN, bS, aJ, bT, Z int32
	var bU, bV, bW, bX, aK, bY, bZ, b0, aL, b1, b2, aM, b3, dO, aN, j int32
	var k, b4, b5, dP, aO, dQ, H, b6, b7, dR, dS, dT, aP, q, dU, dV int32
	var aa, ab, b8, b9, ca, cb, B, I, cc, cd, C, ce, cf, cg, ch, ci int32
	var ac, cj, ck, cl, cm, cn, co, ad, cp, cq, l, ae, cr, cs, ct, cu int32
	var dW, af, v, r, dX, cv, dY, dZ, d0, d1, d2, aQ, cw, aR, cx, d3 int32
	var cy, aS, cz, d4, d5, aT, ag, d6, aU, d7, J, cA, cB, d8, d9, ea int32
	var cC, g, eb, cD, ec, cE, aV, ed, ee, cF, ef, eg, eh, ei, cG, K int32
	var cH, cI, ah, aW, cJ, cK, c, d, cL, ai, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, i, w, aj, cV, cW, ak, cX, cY, al, cZ, c0, c1, c2 int32
	var c3, h, am, c4, c5, an, c6, c7, L, ao, ej, ek, el, ap, c8, c9 int32
	var aq, da, db, dc, N int32
	var em int64
	_, _ = dj, el
	dd = m.G0
	b = dd - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aX = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	em = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = em
	if l3 == 0 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto g
	}
	if O == 0 {
		goto K
	}
	aY = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto L
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 87172
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 27635
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, P+124861, b)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto n
	}
	da = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < da {
		goto n
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = db
	if db != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	dc = m.G1
	Fn9155(m, dc+86998, 1305, dc+2093)
	a = m.M
	N = 0
i:
	m.G0 = b + 96
	return N
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c8 {
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 87172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 27635
	ej = m.G15
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ao+124861, b+32)
	a = m.M
	goto g
ac:
	L = x + 2
	goto f
ad:
	L = x + 3
	goto f
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a9 = b + 60
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ay = dr
ae:
	s = *(*int32)(unsafe.Add(a, uint32(ay)))
	if s == 0 {
		goto af
	}
	ds = m.G5
	if s != ds {
		goto ag
	}
af:
	ba = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if ba != 0 {
		ay = ba
		goto ae
	}
	az = 0
	Q = az
	e = az
	f = az
ah:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	be = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[279])))
	aB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[287])))
	dv = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, du, aB, dv)
	a = m.M
	if D == bd {
		goto ai
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bf + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	o = D
ak:
	dz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dA = m.G12
	if dz == dA {
		goto al
	}
	z = 0
	E = o
	bl = -2147483647
	bm = a9
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = Fn9148(m, E, bm, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	if z == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	if A == 0 {
		goto an
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)+92))
	T = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = Q
	if T == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if e == 0 {
		h = A
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		h = A
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		h = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = A
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		N = h
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c6 {
		N = h
		goto i
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c7
	if c7 != 0 {
		N = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	N = h
	goto i
N:
	a3 = (2 - l2) & 3
	if a3 == 0 {
		ax = l2
		goto ao
	}
	av = l2
	aw = b + 72 + l2<<2
	a4 = a3
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dm == 0 {
		L = av
		goto f
	}
	a5 = av + 1
	a6 = a4 + -1
	if a6 != 0 {
		av = a5
		aw = aw + 4
		a4 = a6
		goto ap
	}
	ax = a5
ao:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = ax
	y = b + 72 + ax<<2
aq:
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if dn == 0 {
		L = x
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if do != 0 {
		goto ar
	}
	L = x + 1
	goto f
Z:
	dk = m.G1
	dl = Fn9212(m, l3, aY, b+56, b+72, l2, O, dk+87172)
	a = m.M
	if dl < 0 {
		goto g
	}
	goto N
K:
	if l2 != 2 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a2 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a2 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto j
L:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	df = m.G1
	dg = Fn9212(m, l3, aY, b+56, b+72, l2, O, df+87172)
	a = m.M
	if dg < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto N
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto L
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if dp == 0 {
		goto ac
	}
	dq = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dq == 0 {
		goto ad
	}
	a7 = x + 4
	if a7 != 2 {
		x = a7
		y = y + 16
		goto aq
	}
	goto j
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bb + 1
aw:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bc {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bc + 1
ax:
	dt = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	Q = s
	e = dt
	f = aA
	goto ah
d:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == bA {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	F = *(*int32)(unsafe.Add(a, uint32(n)+88))
	dB = m.G9
	if F == aD {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p = *(*int32)(unsafe.Add(a, uint32(dB)))
	if t != p {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = 0
	X = F
az:
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	bL = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = Q
	if Y == 0 {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if f == 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto v
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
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
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aI = dM
aA:
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	if u == 0 {
		goto aB
	}
	dN = m.G5
	if u != dN {
		goto aC
	}
aB:
	bS = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bS != 0 {
		aI = bS
		goto aA
	}
	aJ = 0
	aN = aJ
	j = aJ
	k = aJ
aD:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	b5 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[279])))
	aO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[288])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dP, aO, dQ)
	a = m.M
	if H == b4 {
		goto aE
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	q = H
aG:
	dU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dV = m.G12
	if dU == dV {
		goto aH
	}
	B = 0
	I = q
	cc = -2147483647
	cd = a9
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = Fn9148(m, I, cd, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	if B == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cg {
		goto O
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ch
	if ch != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if C == 0 {
		goto aJ
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aN
	if ac == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if k == 0 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if j == 0 {
		h = C
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		h = C
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		h = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = C
	goto b
ai:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aK
	}
	dw = m.G22
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bg, dx)
	a = m.M
	if dy == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aC = Fn9158(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	if aC == 0 {
		goto d
	}
	o = aC
	goto ak
al:
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bh {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bh + 1
aL:
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bi {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bi + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto P
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	z = R
	E = S
	bl = 2
	bm = b + 56
	goto am
an:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if U == 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	if bz != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj == 0 {
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		goto A
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	if cW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		goto C
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	c3 = m.G1
	Fn9155(m, c3+86998, w, c3+2093)
	a = m.M
	h = 0
	goto b
Q:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	i = cS
	w = cU
	goto c
aC:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b2 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b2 + 1
aN:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b3 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b3 + 1
aO:
	dO = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	aN = u
	j = dO
	k = aM
	goto aD
k:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = Q
	if Z == 0 {
		goto E
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bU {
		goto E
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bV
	if bV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto F
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aK = 0
	bY = 1310
	if e == aK {
		i = aK
		w = bY
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		i = aK
		w = bY
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	aL = 0
	b1 = 1310
	if b0 == aL {
		cS = aL
		cT = e
		cU = b1
		goto Q
	}
	i = aL
	w = b1
	goto c
ay:
	dC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dC)+84))
	if bD&67108864 == 0 {
		goto aP
	}
	dD = Fn9306(m, t, p)
	a = m.M
	aH = dD
R:
	if aH == 0 {
		goto k
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n)+88))
	W = dL
S:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = bI
	if W == bI {
		goto t
	}
	X = W
	goto az
aP:
	dE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+84))
	if -1 < dF {
		goto l
	}
	if -1 < bD {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if dG&1073741824 == 0 {
		goto l
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dH&64 == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if aE == 0 {
		goto aQ
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if bE < 1 {
		goto k
	}
	aF = aE + 16
	bF = bE
aR:
	dI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dI == p {
		W = F
		goto S
	}
	bG = bF + -1
	if bG == 0 {
		goto k
	}
	aF = aF + 4
	bF = bG
	goto aR
l:
	dK = m.Env.PyErr_GivenExceptionMatches(m, t, p)
	a = m.M
	aH = dK
	goto R
aQ:
	aG = t
aS:
	if aG == 0 {
		goto aT
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if bH != p {
		aG = bH
		goto aS
	}
	W = F
	goto S
aT:
	dJ = m.G24
	aH = base.B2i32(p == dJ)
	goto R
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == l {
		goto G
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		goto G
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(G)+88))
	dW = m.G9
	af = 1315
	if cu == ct {
		c = l
		d = af
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	r = *(*int32)(unsafe.Add(a, uint32(dW)))
	if v == r {
		goto H
	}
	dX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(dX)+84))
	if cv&67108864 == 0 {
		goto aU
	}
	dY = Fn9306(m, v, r)
	a = m.M
	aT = dY
T:
	if aT == 0 {
		c = l
		d = af
		goto a
	}
H:
	ag = m.G1
	Fn9155(m, ag+86998, 1315, ag+2093)
	a = m.M
	Fn9307(m, G, b+92, b+88, b+84)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[279])))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[282])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aU, d7)
	a = m.M
	if J == 0 {
		goto aV
	}
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cA {
		g = J
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cA + 1
	g = J
U:
	eb = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[289])))
	ec = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ec)+64))
	if cE == 0 {
		goto aW
	}
	aV = 1317
	ed = m.G1
	ee = m.Env.Py_EnterRecursiveCall(m, ed+12782)
	a = m.M
	if ee == 0 {
		goto aX
	}
	c = g
	d = aV
a:
	cL = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aN
	if ai == 0 {
		goto I
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		goto I
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	if k == 0 {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cO {
		goto J
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cP
	if cP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if j == 0 {
		i = c
		w = d
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cQ {
		i = c
		w = d
		goto c
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	if cR != 0 {
		i = c
		w = d
		goto c
	}
	cS = c
	cT = j
	cU = d
	goto Q
aE:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aY
	}
	dR = m.G22
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, b7, dS)
	a = m.M
	if dT == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	aP = Fn9158(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	if aP == 0 {
		goto e
	}
	q = aP
	goto aG
aH:
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b8 + 1
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	B = aa
	I = ab
	cc = 2
	cd = b + 56
	goto aI
aJ:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto e
aU:
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+84))
	if -1 < d0 {
		goto m
	}
	if -1 < cv {
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if d1&1073741824 == 0 {
		goto m
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if d2&64 == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if aQ == 0 {
		goto a1
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if cw < 1 {
		c = l
		d = af
		goto a
	}
	aR = aQ + 16
	cx = cw
a2:
	d3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if d3 == r {
		goto H
	}
	cy = cx + -1
	if cy == 0 {
		c = l
		d = af
		goto a
	}
	aR = aR + 4
	cx = cy
	goto a2
m:
	d5 = m.Env.PyErr_GivenExceptionMatches(m, v, r)
	a = m.M
	aT = d5
	goto T
a1:
	aS = v
a3:
	if aS == 0 {
		goto a4
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if cz != r {
		aS = cz
		goto a3
	}
	goto H
a4:
	d4 = m.G24
	aT = base.B2i32(r == d4)
	goto T
aV:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto W
	}
	d8 = m.G22
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, cB, d9)
	a = m.M
	if ea != 0 {
		goto a5
	}
	c = l
	d = 1317
	goto a
W:
	cC = Fn9158(m, aU)
	a = m.M
	if cC != 0 {
		g = cC
		goto U
	}
	c = l
	d = 1317
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
X:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto Y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	ah = 0
	Fn9224(m, K, ah)
	a = m.M
	aW = 1317
	cJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cJ {
		c = ah
		d = aW
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cK
	if cK != 0 {
		c = ah
		d = aW
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	c = ah
	d = aW
	goto a
aW:
	cG = m.Env.PyObject_Call(m, g, cD, int32(0))
	a = m.M
	if cG != 0 {
		K = cG
		goto X
	}
	c = g
	d = 1317
	goto a
aX:
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, g, cD, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cF != 0 {
		K = cF
		goto X
	}
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef != 0 {
		c = g
		d = aV
		goto a
	}
	eg = m.G1
	eh = m.G20
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	m.Env.PyErr_SetString(m, ei, eg+51519)
	a = m.M
	c = g
	d = aV
	goto a
}
func Fn9903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, dn, b, a4, ab, a5, aB, a6, aC, a7, aD, a8, do, dp, aE, a9 int32
	var aF, ba, aG, bb, ac, dq, dr, ds, dt, du, bc, bd, aH, aI, dv, aJ int32
	var aK, B, C, dw, dx, dy, dz, be, h, bf, dA, i, dB, dC, aL, aM int32
	var bg, bh, bi, bj, N, D, bk, bl, n, bm, bn, bo, bp, bq, dD, aN int32
	var dE, O, br, bs, dF, dG, dH, bt, bu, e, bv, dI, dJ, bw, dK, dL int32
	var dM, o, bx, by, dN, bz, dO, bA, dP, dQ, j, bB, bC, dR, bD, dS int32
	var bE, dT, dU, E, bF, bG, dV, dW, aO, aP, bH, bI, bJ, bK, F, P int32
	var bL, bM, dX, dY, ad, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var dZ, aQ, d0, Q, bY, bZ, d1, d2, d3, b0, k, d4, b1, d5, b2, d6 int32
	var d7, c, b3, b4, b5, d8, b6, d9, b7, ea, eb, d, aR, b8, ec, aS int32
	var ed, R, b9, ca, ee, ef, eg, cb, l, eh, cc, ei, cd, ej, ek, f int32
	var ae, ce, cf, el, cg, em, ch, en, eo, r, ep, eq, aT, aU, ci, cj int32
	var ck, cl, s, cm, G, cn, er, t, co, u, cp, cq, cr, cs, ct, cu int32
	var cv, cw, aV, es, et, aW, aX, cx, cy, cz, cA, cB, v, p, cC, eu int32
	var w, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, aY, cP, af int32
	var ag, S, ah, ai, aj, cQ, cR, ak, al, am, an, ao, cS, cT, T, U int32
	var V, W, X, cU, cV, cW, H, q, I, J, K, L, cX, cY, Y, aZ int32
	var a0, a1, a2, cZ, c0, ap, aq, ar, as, c1, c2, x, y, z, c3, c4 int32
	var c5, c6, g, c7, at, c8, c9, A, au, da, db, av, dc, dd, aw, de int32
	var df, Z, ax, ev, ew, ex, ay, dg, dh, az, di, dj, aA, dk, dl, dm int32
	var aa int32
	var ey, ez int64
	_, _ = ds, ex
	a3 = 0
	dn = m.G0
	b = dn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a4 = m.G1
	ey = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ez
	if l3 == a3 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto d
	}
	if ab == 0 {
		goto u
	}
	a5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 27635
	dq = m.G15
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, ac+124861, b)
	a = m.M
e:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az == 0 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < di {
		goto h
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dj
	if dj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA == 0 {
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dk {
		goto i
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dl
	if dl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
i:
	dm = m.G1
	Fn9657(m, dm+108118, 2693, dm+2429)
	a = m.M
	aa = 0
f:
	m.G0 = b + 96
	return aa
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay == 0 {
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dg {
		goto e
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dh
	if dh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 27635
	ev = m.G15
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, ax+124861, b+32)
	a = m.M
	goto d
ae:
	Z = C + 2
	goto b
af:
	Z = C + 3
	goto b
ag:
	Z = l2 + aI
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bf + 1
ah:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dC = m.G12
	if dB == dC {
		goto ai
	}
	N = h
	D = 0
	bk = b + 84
	bl = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	n = Fn9643(m, N, bk, bl)
	a = m.M
	if D == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		goto x
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bp
	if bp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	if n == 0 {
		goto ak
	}
	bq = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[292])))
	aN = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[293])))
	dE = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dD, aN, dE)
	a = m.M
	if O == 0 {
		goto al
	}
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		e = O
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = br + 1
	e = O
y:
	bv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dI = m.G16
	dJ = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[294])))
	if bv == dI {
		goto am
	}
	dK = m.G35
	if bv != dK {
		goto an
	}
am:
	dL = Fn9790(m, n, bw)
	a = m.M
	o = dL
ao:
	bx = 2695
	by = 0
	if o != 0 {
		goto ap
	}
	bB = 0
aq:
	bC = 0
	af = bC
	ag = bB
	S = e
	ah = bC
	ai = by
	aj = bx
z:
	cQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if ai == 0 {
		T = af
		U = ag
		V = ah
		W = aj
		goto k
	}
	ak = af
	al = ag
	am = ah
	an = ai
	ao = aj
ar:
	cS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cS {
		T = ak
		U = al
		V = am
		W = ao
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cT
	if cT != 0 {
		T = ak
		U = al
		V = am
		W = ao
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	T = ak
	U = al
	V = am
	W = ao
k:
	X = 0
	if U == X {
		Y = T
		aZ = V
		a0 = X
		a1 = X
		a2 = W
		goto as
	}
	H = T
	q = U
	I = X
	J = V
	K = X
	L = W
c:
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	Y = H
	aZ = J
	a0 = I
	a1 = K
	a2 = L
as:
	if Y == 0 {
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		goto l
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
l:
	if aZ == 0 {
		x = a0
		y = a1
		z = a2
		goto m
	}
	ap = aZ
	aq = a0
	ar = a1
	as = a2
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c1 {
		x = aq
		y = ar
		z = as
		goto m
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c2
	if c2 != 0 {
		x = aq
		y = ar
		z = as
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	x = aq
	y = ar
	z = as
m:
	if x == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c4
	if c4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if y == 0 {
		g = z
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c5 {
		g = z
		goto a
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c6
	if c6 != 0 {
		g = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g = z
a:
	c7 = m.G1
	Fn9657(m, c7+108118, g, c7+2429)
	a = m.M
	at = 0
au:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		A = at
		goto o
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c9
	if c9 != 0 {
		A = at
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	A = at
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < da {
		goto p
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = db
	if db != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto q
	}
	dc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dc {
		goto q
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dd
	if dd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		aa = A
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < de {
		aa = A
		goto f
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = df
	if df != 0 {
		aa = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aa = A
	goto f
C:
	bc = 3
	bd = l2 & bc
	if bd == bc {
		aK = l2
		goto av
	}
	aH = b + 64 + l2<<2
	aI = 0
aw:
	dv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dv == 0 {
		goto ag
	}
	aJ = aI + 1
	if bd^aJ != 3 {
		aH = aH + 4
		aI = aJ
		goto aw
	}
	aK = l2 + aJ
av:
	if uint32(l2) < 3 {
		goto g
	}
	B = b + 64 + aK<<2
	C = aK
ax:
	dw = *(*int32)(unsafe.Add(a, uint32(B)))
	if dw == 0 {
		Z = C
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dx != 0 {
		goto ay
	}
	Z = C + 1
	goto b
ab:
	dt = m.G1
	du = Fn9762(m, l3, a5, b+80, b+64, l2, ab, dt+109833)
	a = m.M
	if du < 0 {
		goto d
	}
	goto C
u:
	if l2 != 3 {
		goto ad
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a9 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a9 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ba {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ba + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bb {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bb + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	goto g
v:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	do = m.G1
	dp = Fn9762(m, l3, a5, b+80, b+64, l2, ab, do+109833)
	a = m.M
	if dp < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto C
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a7 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	goto v
ac:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a6 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a6 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	goto w
ay:
	dy = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if dy == 0 {
		goto ae
	}
	dz = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dz == 0 {
		goto af
	}
	be = C + 4
	if be != 3 {
		B = B + 16
		C = be
		goto ax
	}
	goto g
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bg + 1
aF:
	bh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bh + 1
aG:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	N = aL
	D = aM
	bk = b + 80
	bl = 2
	goto aj
ak:
	bu = m.G1
	Fn9657(m, bu+108118, 2694, bu+2429)
	a = m.M
	A = 0
	goto o
al:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto E
	}
	dF = m.G22
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, bs, dG)
	a = m.M
	if dH != 0 {
		goto aH
	}
	g = 2695
	goto a
E:
	bt = Fn9660(m, aN)
	a = m.M
	if bt != 0 {
		e = bt
		goto y
	}
	g = 2695
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
an:
	dM = m.Env.PyObject_GetItem(m, n, bw)
	a = m.M
	o = dM
	goto ao
F:
	cW = 0
	H = aR
	q = c
	I = cW
	J = cU
	K = cW
	L = cV
	goto c
G:
	cU = d
	cV = 2699
	goto F
aI:
	dR = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[295])))
	dS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bE == 0 {
		goto aJ
	}
	dT = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, j, bD)
	a = m.M
	E = dT
aK:
	if E != 0 {
		goto aL
	}
	af = j
	ag = o
	S = e
	ah = 0
	ai = by
	aj = bx
	goto z
ap:
	dN = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[296])))
	dO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bA == 0 {
		goto aM
	}
	dP = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, i, bz)
	a = m.M
	j = dP
aN:
	if j != 0 {
		goto aI
	}
	bB = o
	goto aq
aM:
	dQ = m.Env.PyObject_GetAttr(m, i, bz)
	a = m.M
	j = dQ
	goto aN
aJ:
	dU = m.Env.PyObject_GetAttr(m, j, bD)
	a = m.M
	E = dU
	goto aK
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto H
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	if bG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	dV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dW = m.G12
	if dV == dW {
		goto aO
	}
	F = 0
	P = e
	bL = b + 80 | 4
	bM = -2147483645
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dY
	ad = Fn9643(m, P, bL, bM)
	a = m.M
	if F == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		goto I
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto J
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	bT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	if ad != 0 {
		goto aQ
	}
	g = 2695
	goto a
aO:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bH {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bH + 1
aR:
	bI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bI {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bI + 1
aS:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	F = aP
	P = aO
	bL = b + 80
	bM = 4
	goto aP
aQ:
	bV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
M:
	bX = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[292])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[298])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aQ, d0)
	a = m.M
	if Q == 0 {
		goto aT
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		k = Q
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY + 1
	k = Q
N:
	d4 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[299])))
	d5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if b2 == 0 {
		goto aU
	}
	d6 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, k, b1)
	a = m.M
	c = d6
aV:
	if c != 0 {
		goto aW
	}
	b3 = 0
	ap = k
	aq = b3
	ar = b3
	as = 2696
	goto at
aT:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto O
	}
	d1 = m.G22
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bZ, d2)
	a = m.M
	if d3 != 0 {
		goto aX
	}
	g = 2696
	goto a
O:
	b0 = Fn9660(m, aQ)
	a = m.M
	if b0 != 0 {
		k = b0
		goto N
	}
	g = 2696
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aU:
	d7 = m.Env.PyObject_GetAttr(m, k, b1)
	a = m.M
	c = d7
	goto aV
aW:
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	d8 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[300])))
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if b7 == 0 {
		goto aY
	}
	ea = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, i, b6)
	a = m.M
	d = ea
aZ:
	aR = 0
	if d != 0 {
		goto a0
	}
	cU = 0
	cV = 2697
	goto F
aY:
	eb = m.Env.PyObject_GetAttr(m, i, b6)
	a = m.M
	d = eb
	goto aZ
a0:
	b8 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[292])))
	aS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[298])))
	ed = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aS, ed)
	a = m.M
	if R == 0 {
		goto a1
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b9 {
		l = R
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b9 + 1
	l = R
Q:
	eh = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[301])))
	ei = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if cd == 0 {
		goto a2
	}
	ej = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, l, cc)
	a = m.M
	f = ej
a3:
	ae = 2699
	if f != 0 {
		goto a4
	}
	H = aR
	q = c
	I = l
	J = d
	K = 0
	L = ae
	goto c
a1:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto a5
	}
	ee = m.G22
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, ca, ef)
	a = m.M
	if eg == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cb = Fn9660(m, aS)
	a = m.M
	if cb == 0 {
		goto G
	}
	l = cb
	goto Q
a2:
	ek = m.Env.PyObject_GetAttr(m, l, cc)
	a = m.M
	f = ek
	goto a3
a4:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto R
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	el = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[302])))
	em = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if ch == 0 {
		goto a6
	}
	en = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, i, cg)
	a = m.M
	r = en
a7:
	if r != 0 {
		goto a8
	}
	H = aR
	q = c
	I = 0
	J = d
	K = f
	L = ae
	goto c
a6:
	eo = m.Env.PyObject_GetAttr(m, i, cg)
	a = m.M
	r = eo
	goto a7
a8:
	ep = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eq = m.G12
	if ep == eq {
		goto a9
	}
	s = 0
	cm = b + 84
	G = f
	cn = -2147483648
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	er = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[303])))
	if t == 0 {
		H = s
		q = c
		I = r
		J = d
		K = G
		L = ae
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < co {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = co + 1
bb:
	u = m.Env.PyObject_Vectorcall(m, G, cm, cn, t)
	a = m.M
	if s == 0 {
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cp {
		goto s
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cq
	if cq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cr {
		goto S
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cs
	if cs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	ct = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ct {
		goto T
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cu
	if cu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	cv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cv {
		goto U
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cw
	if cw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	if u != 0 {
		goto bc
	}
	aV = 0
	H = aV
	q = c
	I = aV
	J = d
	K = aV
	L = ae
	goto c
a9:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ci {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ci + 1
bd:
	cj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cj {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cj + 1
be:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	s = aU
	cm = b + 80
	G = aT
	cn = 1
	goto ba
bc:
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = m.G12
	if es == et {
		goto bf
	}
	cB = b + 80 | 4
	v = c
	p = 0
	cC = -2147483648
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	eu = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[304])))
	if w == 0 {
		goto bh
	}
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cD {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cD + 1
bi:
	cE = m.Env.PyObject_Vectorcall(m, v, cB, cC, w)
	a = m.M
	if p == 0 {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto t
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	if cG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cH {
		goto W
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	if cI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cJ {
		goto X
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cK
	if cK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	cN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cN {
		goto Z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cO
	if cO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	if cE != 0 {
		at = cE
		goto au
	}
	g = 2696
	goto a
bf:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cx {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cx + 1
bj:
	cy = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cy {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cy + 1
bk:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	cB = b + 80
	v = aW
	p = aX
	cC = 1
	goto bg
bh:
	aY = 0
	cP = 2696
	if p == aY {
		ak = aY
		al = v
		am = d
		an = u
		ao = cP
		goto ar
	}
	af = aY
	ag = v
	S = p
	ah = d
	ai = u
	aj = cP
	goto z
}
func Fn10442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ds, b, aU, dt, aB, aC, aV, du, dv, aW, dw, aX, dx, aY, aD, dy int32
	var ao, dz, dA, dB, ap, aZ, a0, aE, a1, dC, a2, dD, a3, t, a4, c int32
	var dE, aF, dF, T, a5, aq, dG, dH, dI, ar, a6, a7, a8, a9, dJ, dK int32
	var dL, ba, h, dM, bb, dN, bc, dO, dP, k, E, dQ, bd, dR, be, dS int32
	var dT, j, bf, bg, dU, bh, dV, bi, dW, dX, l, dY, bj, dZ, bk, d0 int32
	var d1, p, bl, bm, d2, bn, d3, bo, d4, d5, n, d6, bp, d7, bq, d8 int32
	var d9, F, br, bs, ea, eb, aG, aH, bt, bu, bv, bw, bx, U, G, by int32
	var f, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, ec, ed, bK, bL int32
	var as, bM, ee, aI, at, bN, ef, bO, aJ, bP, bQ, V, eg, eh, ei, ej int32
	var aK, bR, bS, bT, ek, el, em, au, bU, av, bV, aL, bW, bX, bY, bZ int32
	var aM, W, X, Y, b0, b1, i, b2, b3, en, eo, aw, u, b4, ep, H int32
	var eq, Z, b5, er, es, b6, b7, b8, b9, ca, cb, d, g, e, et, eu int32
	var cc, ev, cd, ew, ex, o, ey, ce, ez, cf, eA, eB, I, cg, ch, ci int32
	var cj, eC, aa, ck, cl, cm, cn, co, eD, eE, aN, cp, cq, ab, cr, cs int32
	var ct, eF, eG, eH, cu, cv, cw, cx, cy, eI, eJ, aO, cz, cA, ac, cB int32
	var cC, cD, ad, cE, cF, cG, v, J, cH, ax, aP, aQ, cI, cJ, eK, eL int32
	var eM, eN, eO, cK, aR, aS, cL, ae, af, ag, ah, ai, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, K, w, q, L, r, cW, cX, cY, cZ, c0 int32
	var c1, c2, x, c3, c4, c5, c6, ay, c7, c8, c9, N, O, P, Q, R int32
	var da, db, dc, dd, de, df, dg, y, S, z, A, dh, aT, aj, ak, al int32
	var am, di, dj, B, C, D, dk, dl, dm, dn, s, az, do, dp, aA, dq int32
	var dr, an int32
	var eP int64
	_, _, _, _, _ = dB, dI, ej, em, eO
	ds = m.G0
	b = ds - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aU = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dt
	eP = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eP
	if l3 == 0 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto j
	}
	if aB == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq + 64999
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq + 125320
	dG = m.G15
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, aq+124861, b+48)
	a = m.M
f:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
k:
	a8 = m.G1
	Fn10282(m, a8+64975, 164, a8+2765)
	a = m.M
	an = 0
g:
	m.G0 = b + 128
	return an
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto l
	}
	do = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < do {
		goto l
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dp
	if dp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
l:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		an = s
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dq {
		an = s
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dr
	if dr != 0 {
		an = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	an = s
	goto g
h:
	if C == 0 {
		goto m
	}
	dk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dk {
		goto m
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dl
	if dl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if D == 0 {
		s = B
		goto d
	}
	dm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dm {
		s = B
		goto d
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dn
	if dn != 0 {
		s = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	s = B
	goto d
n:
	di = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < di {
		B = ak
		C = al
		D = am
		goto h
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dj
	if dj != 0 {
		B = ak
		C = al
		D = am
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	B = ak
	C = al
	D = am
	goto h
a:
	dh = m.G1
	Fn10282(m, dh+64975, S, dh+2765)
	a = m.M
	aT = 0
	if y == aT {
		B = aT
		C = z
		D = A
		goto h
	}
	aj = y
	ak = aT
	al = z
	am = A
	goto n
A:
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
	y = dd
	S = de
	z = df
	A = dg
	goto a
o:
	if N == 0 {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < da {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = db
	if db != 0 {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	dc = N
	dd = O
	de = P
	df = Q
	dg = R
	goto A
B:
	c8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c8 {
		goto C
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c9
	if c9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
C:
	N = c3
	O = c4
	P = c6
	Q = c5
	R = c7
	goto o
e:
	cW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cW {
		goto D
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cX
	if cX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if q == 0 {
		goto p
	}
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cY {
		goto p
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c0 {
		goto q
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c1
	if c1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	c2 = 176
	x = 0
	if L == x {
		N = K
		O = x
		P = c2
		Q = x
		R = x
		goto o
	}
	c3 = K
	c4 = x
	c5 = x
	c6 = c2
	ay = L
	c7 = x
	goto B
E:
	cV = 0
	K = cS
	w = cT
	q = cV
	L = cV
	r = cU
	goto e
F:
	cS = cQ
	cT = cR
	cU = 0
	goto E
G:
	K = E
	w = h
	q = cO
	L = 0
	r = cP
	goto e
r:
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cM {
		y = af
		S = ag
		z = ah
		A = ai
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN
	if cN != 0 {
		y = af
		S = ag
		z = ah
		A = ai
		goto a
	}
	dc = ae
	dd = af
	de = ag
	df = ah
	dg = ai
	goto A
s:
	cL = 0
	ae = f
	af = aR
	ag = aS
	ah = cL
	ai = cL
	goto r
t:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto H
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	eK = Fn10292(m)
	a = m.M
	if eK != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	eL = m.G1
	eM = m.G9
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, eL+53039, b+32)
	a = m.M
ad:
	if u != 0 {
		cQ = ax
		cR = u
		goto F
	}
	cK = 0
	N = ax
	O = cK
	P = 176
	Q = 0
	R = cK
	goto o
b:
	cH = m.G1
	Fn10282(m, cH+64975, J, cH+2765)
	a = m.M
	aj = d
	ak = 0
	al = g
	am = e
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = g
	aj = d
	ak = v
	al = g
	am = e
	goto n
I:
	if cw == 0 {
		goto ae
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cx + 1
af:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aO = m.Env.PyObject_VectorcallMethod(m, eJ, b+112, int32(-2147483647), cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto J
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if aO != 0 {
		goto ag
	}
	J = 183
	goto b
u:
	cv = m.G1
	Fn10282(m, cv+64975, 176, cv+2765)
	a = m.M
	s = 0
	goto d
v:
	dM = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[309])))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bc == 0 {
		goto ah
	}
	dO = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	k = dO
ai:
	E = 0
	if k == E {
		cQ = E
		cR = h
		goto F
	}
	dQ = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[310])))
	dR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if be == 0 {
		goto aj
	}
	dS = m.T0[be].(func(*base.Module, int32, int32) int32)(m, k, bd)
	a = m.M
	j = dS
ak:
	if j != 0 {
		goto al
	}
	cO = k
	cP = 0
	goto G
am:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto an
	}
	dJ = m.G22
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, a9, dK)
	a = m.M
	if dL == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	ba = Fn10285(m, aF)
	a = m.M
	if ba == 0 {
		goto u
	}
	h = ba
	goto v
w:
	a4 = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dE = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[307])))
	aF = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[308])))
	dF = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aF, dF)
	a = m.M
	if T == 0 {
		goto am
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a5 {
		h = T
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a5 + 1
	h = T
	goto v
y:
	if l2 != 1 {
		goto ac
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a1 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	dC = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < a2 {
		goto ap
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = a2 + 1
ap:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	t = a3
	goto w
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto f
z:
	du = m.G1
	dv = Fn10416(m, l3, l1+l2<<2, b+112, b+104, l2, aB, du+64999)
	a = m.M
	if dv < 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aW != 0 {
		aD = aW
		goto aq
	}
	dw = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < aX {
		goto ar
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = aX + 1
ar:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	aD = aY
aq:
	if l2 != 0 {
		t = aD
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dy != 0 {
		t = aD
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao + 64999
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao + 125320
	dz = m.G15
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, ao+124861, b+80)
	a = m.M
	goto j
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aV {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aV + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	goto z
ah:
	dP = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	k = dP
	goto ai
aj:
	dT = m.Env.PyObject_GetAttr(m, k, bd)
	a = m.M
	j = dT
	goto ak
al:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	dU = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[309])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bi == 0 {
		goto at
	}
	dW = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, c, bh)
	a = m.M
	l = dW
au:
	if l == 0 {
		cS = E
		cT = h
		cU = j
		goto E
	}
	dY = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[312])))
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if bk == 0 {
		goto av
	}
	d0 = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, l, bj)
	a = m.M
	p = d0
aw:
	if p == 0 {
		cO = l
		cP = j
		goto G
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	d2 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[309])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bo == 0 {
		goto ax
	}
	d4 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	n = d4
ay:
	if n != 0 {
		goto az
	}
	K = E
	w = h
	q = 0
	L = p
	r = j
	goto e
at:
	dX = m.Env.PyObject_GetAttr(m, c, bh)
	a = m.M
	l = dX
	goto au
av:
	d1 = m.Env.PyObject_GetAttr(m, l, bj)
	a = m.M
	p = d1
	goto aw
ax:
	d5 = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	n = d5
	goto ay
az:
	d6 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[313])))
	d7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bq == 0 {
		goto aA
	}
	d8 = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, n, bp)
	a = m.M
	F = d8
aB:
	if F == 0 {
		K = E
		w = h
		q = n
		L = p
		r = j
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	ea = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eb = m.G12
	if ea == eb {
		goto aC
	}
	bx = b + 112 | 4
	U = h
	G = 0
	by = -2147483645
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	f = Fn10275(m, U, bx, by)
	a = m.M
	if G == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	bF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bF {
		goto P
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
P:
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bH {
		goto Q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bI
	if bI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Q:
	if f == 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ec = m.G13
	if bJ == ec {
		goto aE
	}
	ed = m.G14
	if bJ != ed {
		goto aF
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bK != 3 {
		V = bK
		goto R
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bM {
		aI = bL
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bM + 1
	ee = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = ee
aG:
	at = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bN {
		bO = aI
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bN + 1
	ef = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bO = ef
aH:
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bP <= 1073741823 {
		bX = as
		bY = bP
		bZ = at
		aM = aJ
		goto S
	}
	W = as
	X = at
	Y = aJ
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		d = W
		g = X
		e = Y
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 == 0 {
		b8 = f
		b9 = W
		ca = X
		cb = Y
		goto U
	}
	d = W
	g = X
	e = Y
i:
	et = m.G5
	if t != et {
		goto aI
	}
	eu = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[309])))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if cd == 0 {
		goto aJ
	}
	ew = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	o = ew
aK:
	if o != 0 {
		goto aL
	}
	J = 178
	goto b
aA:
	d9 = m.Env.PyObject_GetAttr(m, n, bp)
	a = m.M
	F = d9
	goto aB
aC:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bt {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bt + 1
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bu + 1
aN:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto V
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	bx = b + 112
	U = aG
	G = aH
	by = 4
	goto aD
U:
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	d = b9
	g = ca
	e = cb
	goto i
aO:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto W
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(eo)+112))
	u = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if u != 0 {
		goto aP
	}
	b4 = 0
	ax = b4
	aP = en + 27635
	aQ = b4
	goto t
X:
	aR = 0
	aS = 176
	goto s
aF:
	i = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if i != 0 {
		goto aO
	}
	goto X
S:
	*(*int32)(unsafe.Add(a, uint32(aM))) = bY + 1
	W = bX
	X = bZ
	Y = aM
	goto T
aQ:
	au = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bU {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bU + 1
aR:
	av = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bV {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bV + 1
aS:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741824 <= bW {
		W = au
		X = av
		Y = aL
		goto T
	}
	bX = au
	bY = bW
	bZ = av
	aM = aL
	goto S
R:
	if V < 4 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	eg = m.G1
	eh = m.G9
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, eg+124945, b)
	a = m.M
	goto X
aE:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bQ == 3 {
		goto aQ
	}
	V = bQ
	goto R
aT:
	aK = 0
	bR = 176
	if V < aK {
		aR = aK
		aS = bR
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	bS = m.G1
	if V == 1 {
		goto aU
	}
	bT = 27635
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS + bT
	ek = m.G9
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, bS+53039, b+16)
	a = m.M
	aR = aK
	aS = bR
	goto s
aU:
	bT = 125320
	goto aV
aP:
	ep = m.G1
	H = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if H == 0 {
		ax = 0
		aP = ep + 125320
		aQ = 1
		goto t
	}
	eq = m.G1
	Z = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Z == 0 {
		ax = H
		aP = eq + 27635
		aQ = 2
		goto t
	}
	b5 = 0
	er = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	es = Fn10440(m, er, 3)
	a = m.M
	if !(b5 <= es) {
		K = H
		w = u
		q = b5
		L = Z
		r = i
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		d = u
		g = H
		e = Z
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		d = u
		g = H
		e = Z
		goto i
	}
	b8 = i
	b9 = u
	ca = H
	cb = Z
	goto U
aI:
	eF = m.G18
	if t == eF {
		goto aW
	}
	eG = m.G17
	if t != eG {
		goto aX
	}
aW:
	eH = m.G18
	cw = base.B2i32(t == eH)
	goto I
aJ:
	ex = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	o = ex
	goto aK
aL:
	ey = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[314])))
	ez = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if cf == 0 {
		goto aY
	}
	eA = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, o, ce)
	a = m.M
	I = eA
aZ:
	if I != 0 {
		goto a0
	}
	ae = o
	af = d
	ag = 178
	ah = g
	ai = e
	goto r
aY:
	eB = m.Env.PyObject_GetAttr(m, o, ce)
	a = m.M
	I = eB
	goto aZ
a0:
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto Y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		goto Z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	if cj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	eC = m.G5
	if I != eC {
		goto a1
	}
	aa = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aa != 0 {
		goto a2
	}
	J = 179
	goto b
a1:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
a3:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aN = m.Env.PyObject_VectorcallMethod(m, eE, b+112, int32(-2147483647), co)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto aa
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if cq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if aN != 0 {
		goto a4
	}
	J = 181
	goto b
a2:
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ck + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = d
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = e
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		v = aa
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cm + 1
	v = aa
	goto c
a4:
	ab = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if ab == 0 {
		c3 = 0
		c4 = d
		c5 = g
		c6 = 181
		ay = aN
		c7 = e
		goto B
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cr + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = d
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cs + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = e
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ct {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ct + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = aN
	v = ab
	goto c
aX:
	cu = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= cu {
		cw = cu
		goto I
	}
	J = 182
	goto b
ae:
	ad = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ad != 0 {
		goto ba
	}
	J = 186
	goto b
ag:
	ac = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if ac == 0 {
		ae = aO
		af = d
		ag = 183
		ah = g
		ai = e
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cB + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = d
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cC + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = e
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cD {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cD + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = aO
	v = ac
	goto c
ba:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cE + 1
be:
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = d
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cF + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = e
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cG {
		v = ad
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cG + 1
	v = ad
	goto c
}
