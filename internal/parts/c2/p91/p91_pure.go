//go:build !arm64 && !amd64

package p91

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p90"
	"unsafe"
)

func Fn237(m *base.Module) int32 {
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
	P = Fn260(m, b+124, b+128, aI, aJ, aK, c)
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
	Q = Fn260(m, b+120, b+128, aP, aQ, aR, c)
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
	R = Fn260(m, b+116, b+128, aV, aW, aX, c)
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
	S = Fn260(m, b+112, b+128, a0, a1, a2, c)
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
	U = Fn260(m, b+108, b+128, a4, a5, a6, c)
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
	V = Fn260(m, b+104, b+128, ba, bb, bc, c)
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
	W = Fn260(m, b+100, b+128, bf, bg, bh, c)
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
	X = Fn260(m, b+96, b+128, bt, bu, bv, c)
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
	Y = Fn260(m, b+92, b+128, bB, bC, bD, c)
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
	Z = Fn260(m, b+88, b+128, bL, bM, bN, c)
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
	aa = Fn260(m, b+84, b+128, bV, bW, bX, c)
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
	ab = Fn260(m, b+80, b+128, b8, b9, ca, c)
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
	ac = Fn260(m, b+76, b+128, cm, cn, co, c)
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
	ad = Fn260(m, b+72, b+128, cr, cs, ct, c)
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
	ae = Fn260(m, b+68, b+128, cz, cA, cB, c)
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
	af = Fn260(m, b+64, b+128, cG, cH, cI, c)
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
	ag = Fn260(m, b+60, b+128, cM, cN, cO, c)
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
	ah = Fn260(m, b+56, b+128, cR, cS, cT, c)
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
	ai = Fn260(m, b+52, b+128, cW, cX, cY, c)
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
	aj = Fn260(m, b+48, b+128, c4, c5, c6, c)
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
	ak = Fn260(m, b+44, b+128, dc, dd, de, c)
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
	al = Fn260(m, b+40, b+128, dp, dq, dr, c)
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
	am = Fn260(m, b+36, b+128, dx, dy, dz, c)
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
	an = Fn260(m, b+32, b+128, dG, dH, dI, c)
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
	ao = Fn260(m, b+28, b+128, dL, dM, dN, c)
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
	ap = Fn260(m, b+24, b+128, dW, dX, dY, c)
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
	aq = Fn260(m, b+20, b+128, d3, d4, d5, c)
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
	ar = Fn260(m, b+16, b+128, d9, ea, eb, c)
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
	at = Fn260(m, b+12, b+128, ed, ee, ef, c)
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
	au = Fn260(m, b+8, b+128, ek, el, em, c)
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
	av = Fn260(m, b+4, b+128, eq, er, es, c)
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
	ax = Fn260(m, b, b+128, ez, eA, eB, c)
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
func Fn883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, cD, b, aE, N, aF, af, aG, ag, aH, ah, aI, cE, cF, ai, aJ int32
	var aj, aK, ak, aL, O, cG, cH, cI, cJ, cK, aM, aN, al, am, cL, an int32
	var ao, v, w, cM, cN, cO, cP, aO, cQ, aP, cR, ap, c, cS, aQ, cT int32
	var cU, o, P, aR, aS, aT, cV, Q, cW, aU, cX, cY, p, aV, cZ, aW int32
	var aX, c0, aY, c1, c2, x, aZ, a0, a1, c3, c4, a2, c5, a3, c6, c7 int32
	var q, a4, a5, a6, f, c8, a7, c9, a8, da, db, g, a9, dc, ba, bb int32
	var dd, B, aq, bc, ar, bd, be, bf, bg, C, bh, as, at, au, de, df int32
	var av, bi, dg, dh, di, dj, aw, dk, dl, D, bj, R, E, bk, bl, bm int32
	var bn, dm, bo, dn, bp, do, dp, h, dq, dr, ds, dt, bq, br, bs, bt int32
	var du, bu, dv, bv, dw, dx, dy, dz, bw, bx, dA, ax, dB, F, by, bz int32
	var dC, dD, dE, bA, j, dF, bB, dG, bC, dH, dI, k, S, bD, dJ, dK int32
	var ay, az, bE, bF, bG, bH, G, y, bI, bJ, dL, dM, T, bK, bL, bM int32
	var bN, bO, bP, dN, bQ, dO, bR, dP, dQ, e, bS, dR, dS, z, aA, bT int32
	var bU, bV, dT, dU, dV, dW, dX, dY, dZ, d0, bW, bX, bY, bZ, d1, A int32
	var l, b0, b1, d2, b2, d3, b3, d4, d5, b4, b5, b6, b7, b8, b9, d6 int32
	var ca, d7, cb, d8, d9, r, ea, cc, cd, ce, cf, cg, U, V, ch, ci int32
	var s, t, u, cj, ck, H, I, W, X, cl, cm, aB, aC, d, cn, n int32
	var i, Y, co, cp, Z, cq, cr, aa, cs, ct, J, ab, eb, ec, ed, ac int32
	var cu, cv, ad, cw, cx, ae, cy, cz, cA, K, L int32
	var ee, ef, eg, eh, cB, cC int64
	var ei float64
	_, _ = cI, ed
	aD = 0
	cD = m.G0
	b = cD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aE = m.G1
	ee = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ef
	if l3 == aD {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto u
	}
	aF = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 71653
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 27538
	cG = m.G15
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, O+124398, b)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cw {
		goto n
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cx
	if cx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cy {
		goto o
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cz
	if cz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	cA = m.G1
	Fn761(m, cA+71610, 206, cA+3916)
	a = m.M
	K = 0
	L = b
g:
	m.G0 = L + 96
	return K
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cu {
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cv
	if cv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 71653
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 27538
	eb = m.G15
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, ab+124398, b+32)
	a = m.M
	goto e
V:
	J = w + 2
	goto b
W:
	J = w + 3
	goto b
X:
	J = l2 + am
	goto b
h:
	cQ = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[200])))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if aQ == 0 {
		goto Y
	}
	cT = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	o = cT
Z:
	if o != 0 {
		goto aa
	}
	d = 207
a:
	cn = m.G1
	Fn761(m, cn+71610, d, cn+3916)
	a = m.M
	n = 0
	i = b
i:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+80))
	if Y == 0 {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < co {
		goto p
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp
	if cp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if Z == 0 {
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto q
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if aa == 0 {
		K = n
		L = i
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cs {
		K = n
		L = i
		goto g
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ct
	if ct != 0 {
		K = n
		L = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	K = n
	L = i
	goto g
x:
	aM = 3
	aN = l2 & aM
	if aN == aM {
		ao = l2
		goto ab
	}
	al = b + 80 + l2<<2
	am = 0
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(al)))
	if cL == 0 {
		goto X
	}
	an = am + 1
	if aN^an != 3 {
		al = al + 4
		am = an
		goto ac
	}
	ao = l2 + an
ab:
	if uint32(l2) < 3 {
		goto h
	}
	v = b + 80 + ao<<2
	w = ao
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if cM == 0 {
		J = w
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cN != 0 {
		goto ae
	}
	J = w + 1
	goto b
S:
	cJ = m.G1
	cK = Fn848(m, l3, aF, b+64, b+80, l2, N, cJ+71653)
	a = m.M
	if cK < 0 {
		goto e
	}
	goto x
u:
	if l2 != 3 {
		goto U
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aK {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aK + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aL {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aL + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	goto h
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	cE = m.G1
	cF = Fn848(m, l3, aF, b+64, b+80, l2, N, cE+71653)
	a = m.M
	if cF < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto x
w:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	goto v
T:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	goto w
ae:
	cO = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cO == 0 {
		goto V
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cP == 0 {
		goto W
	}
	aO = w + 4
	if aO != 3 {
		v = v + 16
		w = aO
		goto ad
	}
	goto h
Y:
	cU = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	o = cU
	goto Z
aa:
	P = 0
	aR = m.Env.PySequence_Contains(m, o, ap)
	a = m.M
	if P <= aR {
		goto al
	}
	s = o
	t = P
	u = 207
j:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		H = t
		I = u
		goto r
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	if ck != 0 {
		H = t
		I = u
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	H = t
	I = u
r:
	if H == 0 {
		d = I
		goto a
	}
	W = H
	X = I
am:
	cl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cl {
		d = X
		goto a
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cm
	if cm != 0 {
		d = X
		goto a
	}
	aB = W
	aC = X
y:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	d = aC
	goto a
al:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aR != 1 {
		goto an
	}
	cW = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[200])))
	if Q == 0 {
		goto ao
	}
	cX = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	p = cX
ap:
	if p != 0 {
		goto aq
	}
	d = 208
	goto a
A:
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		d = V
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ci
	if ci == 0 {
		aB = U
		aC = V
		goto y
	}
	d = V
	goto a
c:
	d6 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[200])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if cb == 0 {
		goto ar
	}
	d8 = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	r = d8
as:
	if r != 0 {
		goto at
	}
	d = 218
	goto a
an:
	c0 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[201])))
	if Q == 0 {
		goto au
	}
	c1 = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	x = c1
av:
	aZ = 209
	if x == 0 {
		d = aZ
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	c3 = m.G5
	if x == c3 {
		goto c
	}
	c4 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[200])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a3 == 0 {
		goto aw
	}
	c6 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, a2)
	a = m.M
	q = c6
ax:
	if q == 0 {
		d = aZ
		goto a
	}
	a4 = m.Env.PyObject_Size(m, q)
	a = m.M
	if a4 != -1 {
		goto ay
	}
	s = q
	t = P
	u = 209
	goto j
ao:
	cY = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	p = cY
	goto ap
aq:
	aV = 0
	cZ = m.Env.PyObject_DelItem(m, p, ap)
	a = m.M
	if !(aV <= cZ) {
		s = p
		t = aV
		u = 208
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
au:
	c2 = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	x = c2
	goto av
aw:
	c7 = m.Env.PyObject_GetAttr(m, c, a2)
	a = m.M
	q = c7
	goto ax
ay:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	f = m.Env.PyLong_FromSsize_t(m, a4)
	a = m.M
	if f == 0 {
		d = 209
		goto a
	}
	c8 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[201])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if a8 == 0 {
		goto az
	}
	da = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, a7)
	a = m.M
	g = da
aA:
	a9 = 209
	if g == 0 {
		s = f
		t = P
		u = a9
		goto j
	}
	dc = m.G5
	if f == dc {
		goto D
	}
	ba = 1
	if f == g {
		E = ba
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dd = m.G26
	if bb != dd {
		goto aB
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if B != aq {
		goto aC
	}
	C = int32(uint32(B) >> 3)
aD:
	if C == 0 {
		E = ba
		goto k
	}
	if C == 1 {
		goto aE
	}
	bh = C<<2 + 8
	as = C
	at = f + bh
	au = g + bh
aF:
	de = *(*int32)(unsafe.Add(a, uint32(at)))
	df = *(*int32)(unsafe.Add(a, uint32(au)))
	av = de - df
	if uint32(as) < 2 {
		D = av
		goto E
	}
	bi = -4
	if av == 0 {
		as = as + -1
		at = at + bi
		au = au + bi
		goto aF
	}
	D = av
E:
	if D != 0 {
		goto aG
	}
	E = 1
k:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto F
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	if E == 0 {
		goto c
	}
	dm = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[202])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bp == 0 {
		goto aH
	}
	do = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, c, bo)
	a = m.M
	h = do
aI:
	if h != 0 {
		goto aJ
	}
	d = 210
	goto a
az:
	db = m.Env.PyObject_GetAttr(m, c, a7)
	a = m.M
	g = db
	goto aA
l:
	E = int32(uint32(R^-1) >> 31)
	goto k
aE:
	dk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	D = dk - dl
	goto E
H:
	if 0 <= aw {
		E = aw
		goto k
	}
	s = f
	t = g
	u = a9
	goto j
D:
	di = m.Env.PyObject_RichCompare(m, f, g, int32(5))
	a = m.M
	dj = Fn862(m, di)
	a = m.M
	aw = dj
	goto H
aB:
	dg = m.G10
	if bb != dg {
		goto D
	}
	dh = Fn884(m, f, g)
	a = m.M
	aw = dh
	goto H
aC:
	bc = 3
	ar = B & bc
	bd = aq & bc
	if !(uint32(ar) <= uint32(bd)) {
		R = -1
		goto l
	}
	if !(uint32(bd) <= uint32(ar)) {
		R = 1
		goto l
	}
	be = 3
	bf = int32(uint32(B) >> (uint(be) % 32))
	bg = (bf - int32(uint32(aq)>>(uint(be)%32))) * (1 - ar)
	if bg != 0 {
		R = bg
		goto l
	}
	C = bf
	goto aD
aG:
	if B&2 != 0 {
		goto aK
	}
	bj = D
aL:
	R = bj
	goto l
aK:
	bj = 0 - D
	goto aL
aH:
	dp = m.Env.PyObject_GetAttr(m, c, bo)
	a = m.M
	h = dp
	goto aI
aJ:
	dq = m.G18
	if h == dq {
		goto I
	}
	dr = m.G17
	if h == dr {
		goto I
	}
	ds = m.G5
	if h != ds {
		goto aM
	}
I:
	dt = m.G18
	br = base.B2i32(h == dt)
aN:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto J
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if br != 0 {
		goto m
	}
	du = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[202])))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dv)+76))
	if bv == 0 {
		goto aO
	}
	dw = m.G18
	dx = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, dw)
	a = m.M
	bw = dx
aP:
	if 0 <= bw {
		goto aQ
	}
	d = 211
	goto a
aM:
	bq = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bq {
		br = bq
		goto aN
	}
	H = h
	I = 210
	goto r
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto K
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	d2 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[203])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(d3)+76))
	if b3 == 0 {
		goto aR
	}
	d4 = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, c, b2, l)
	a = m.M
	b4 = d4
aS:
	if 0 <= b4 {
		goto aT
	}
	U = l
	V = 215
	goto A
d:
	if A != 0 {
		l = A
		goto s
	}
	W = e
	X = 215
	goto am
aU:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bU != 0 {
		goto aV
	}
	bZ = bY
aW:
	d1 = m.Env.PyLong_FromLong(m, bZ+1)
	a = m.M
	A = d1
	goto d
aX:
	if S <= 1073741823 {
		goto aY
	}
	d = 212
	goto a
m:
	dN = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[203])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bR == 0 {
		goto aZ
	}
	dP = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	e = dP
a0:
	if e != 0 {
		goto a1
	}
	d = 215
	goto a
aO:
	dy = m.G18
	dz = m.Env.PyObject_SetAttr(m, c, bu, dy)
	a = m.M
	bw = dz
	goto aP
aQ:
	bx = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[204])))
	ax = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[205])))
	dB = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dA, ax, dB)
	a = m.M
	if F == 0 {
		goto a2
	}
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		j = F
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = by + 1
	j = F
L:
	dF = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[206])))
	dG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bC == 0 {
		goto a3
	}
	dH = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, j, bB)
	a = m.M
	k = dH
a4:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto aX
	}
	if 1073741823 < S {
		goto M
	}
	bD = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	dJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dK = m.G12
	if dJ == dK {
		goto a5
	}
	G = k
	y = 0
	bI = b + 68
	bJ = -2147483647
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dM
	T = Fn754(m, G, bI, bJ)
	a = m.M
	if y == 0 {
		goto t
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bK {
		goto t
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bL
	if bL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bM {
		goto N
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bN
	if bN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	if T != 0 {
		goto a7
	}
	d = 212
	goto a
a2:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto O
	}
	dC = m.G22
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bz, dD)
	a = m.M
	if dE != 0 {
		goto a8
	}
	d = 212
	goto a
O:
	bA = Fn764(m, ax)
	a = m.M
	if bA != 0 {
		j = bA
		goto L
	}
	d = 212
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
a3:
	dI = m.Env.PyObject_GetAttr(m, j, bB)
	a = m.M
	k = dI
	goto a4
a5:
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bE {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bE + 1
a9:
	bF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bF {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bF + 1
ba:
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto P
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	G = ay
	y = az
	bI = b + 64
	bJ = 2
	goto a6
a7:
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto m
aZ:
	dQ = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	e = dQ
	goto a0
a1:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dR = m.G26
	dS = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[208])))
	if bS != dR {
		goto bb
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aA&1 == 0 {
		goto bc
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		l = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bT + 1
	l = z
	goto s
bb:
	dY = m.G10
	if bS != dY {
		goto bd
	}
	ei = *(*float64)(unsafe.Add(a, uint32(e)+8))
	dZ = m.Env.PyFloat_FromDouble(m, base.F64_add(ei, float64(1)))
	a = m.M
	A = dZ
	goto d
bc:
	bU = aA & 2
	bV = int32(uint32(aA) >> 3)
	if bV == 1 {
		goto aU
	}
	if bV != 2 {
		goto be
	}
	eg = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	eh = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	cB = eg<<30 | eh
	if bU != 0 {
		goto bf
	}
	cC = cB
bg:
	dT = m.Env.PyLong_FromLongLong(m, cC+1)
	a = m.M
	A = dT
	goto d
be:
	dU = m.G26
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+48))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, e, z)
	a = m.M
	A = dX
	goto d
bf:
	cC = 0 - cB
	goto bg
bd:
	d0 = m.Env.PyNumber_InPlaceAdd(m, e, z)
	a = m.M
	A = d0
	goto d
aY:
	bW = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	bX = 212
	if bW != 0 {
		d = bX
		goto a
	}
	aB = j
	aC = bX
	goto y
aV:
	bZ = 0 - bY
	goto aW
aR:
	d5 = m.Env.PyObject_SetAttr(m, c, b2, l)
	a = m.M
	b4 = d5
	goto aS
aT:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto Q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	b7 = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < b8 {
		n = b7
		i = b
		goto i
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8 + 1
	n = b9
	i = b
	goto i
ar:
	d9 = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	r = d9
	goto as
at:
	ea = m.Env.PyObject_SetItem(m, r, ap, cR)
	a = m.M
	if !(0 <= ea) {
		U = r
		V = 218
		goto A
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		goto R
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	ce = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < cf {
		n = ce
		i = b
		goto i
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = cf + 1
	n = cg
	i = b
	goto i
}
func Fn3679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eA = *(*int64)(unsafe.Add(a, uint32(dc)+uint32(_consts[209])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 52443
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 124857
	dl = m.G15
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, U+124398, b)
	a = m.M
d:
	da = m.G1
	Fn3445(m, da+52405, 710, da+4445)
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
	Fn3445(m, c1+52405, p, c1+4445)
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
	aS = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[210])))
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
	de = Fn3571(m, l3, l1+l2<<2, b+56, al, b+52, l2, aj, dd+52443, al)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 52443
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 124857
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, S+124398, b+32)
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
	Fn3445(m, c5+52405, aN, c5+4445)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[210])))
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
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[211])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[212])))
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
	dE = Fn3462(m, v, r)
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
	dW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[213])))
	au = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[214])))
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
	bN = Fn3464(m, au)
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
	z = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[215])))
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
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[216])))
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
	d8 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[213])))
	aA = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[217])))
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
	cK = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[218])))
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
	Fn3445(m, cY+52405, 723, cY+4445)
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
	cJ = Fn3464(m, aA)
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
	cR = Fn3456(m, C, ag, af, cQ)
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
func Fn3708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cC
	dM = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[220])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 65131
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 27538
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, U+124398, b)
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
	Fn3445(m, cA+65118, 950, cA+4445)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 65131
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 27538
	dJ = m.G15
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ao+124398, b+32)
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
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[221])))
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
	I = cR + 4445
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
	Fn3445(m, dI+65118, J, K)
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
	cJ = Fn3571(m, l3, aK, b+56, aw, b+72, l2, T, cI+65131, aw)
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
	cE = Fn3571(m, l3, aK, b+56, at, b+72, l2, T, cD+65131, at)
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
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[221])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[222])))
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
	ce = dl + 4445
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
	E = cY + 4445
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
	W = cX + 4445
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
	c1 = Fn3462(m, u, o)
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
	Fn3445(m, da+65118, V, W)
	a = m.M
	Fn3446(m, L, b+92, b+88, b+84)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bl + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[223])))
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
	E = dd + 4445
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
	E = c6 + 4445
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
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[221])))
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
		E = dg + 4445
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
	bW = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[222])))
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
	K = dq + 4445
	goto c
aN:
	dp = m.Env.PyObject_GetAttr(m, c, bW)
	a = m.M
	p = dp
	goto aO
aP:
	dr = m.G1
	d = Fn3607(m, v, p)
	a = m.M
	if d == 0 {
		ac = p
		ad = c
		ae = 0
		af = 959
		ag = dr + 4445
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
	b5 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[224])))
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
	ce = dB + 4445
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
	I = dw + 4445
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aj = c
	ak = P
	al = b
	goto aa
aV:
	dC = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[224])))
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
	K = dG + 4445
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
	j = Fn3607(m, q, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	dH = m.G1
	if j == 0 {
		F = c
		G = q
		H = 960
		I = dH + 4445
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
func Fn4066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dc = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dc
	ep = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[226])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 54114
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 27538
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, al+124398, b)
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
	Fn3922(m, da+54086, 264, da+2454)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 54114
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 27538
	em = m.G15
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, aB+124398, b+32)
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
	bd = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[227])))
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
	du = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[229])))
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
	R = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[228])))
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
	dI = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[230])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[231])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[227])))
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
	Fn3922(m, cV+54086, ay, cV+2454)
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
	dj = Fn4005(m, l3, a3, b+64, aJ, b+56, l2, ak, di+54114, aJ)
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
	de = Fn4005(m, l3, a3, b+64, aG, b+56, l2, ak, dd+54114, aG)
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
	Fn3922(m, bm+54086, 269, bm+2454)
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
	Fn3922(m, cM+54086, cJ, cM+2454)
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
	bt = Fn3929(m, aQ)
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
	bz = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[232])))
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
	y = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[233])))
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
	Fn3922(m, bS+54086, 270, bS+2454)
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
	bU = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[227])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[234])))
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
	A = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[235])))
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
	ea = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[230])))
	aU = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[236])))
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
	V = Fn3921(m, U, cl, cm, cn)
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
	Y = Fn3921(m, B, am, an, cw)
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
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[237])))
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
	cg = Fn3929(m, aU)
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
func Fn4294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cT = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cT
	d1 = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[239])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 46012
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 27538
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, N+124398, b)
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
	Fn4106(m, cR+45996, 886, cR+3479)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 46012
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 27538
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, ac+124398, b+32)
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
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[240])))
	if c7 == a1 {
		goto B
	}
	c8 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[241])))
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
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[242])))
	a5 = Fn4277(m, i, dd)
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
	de = m.G57
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	ao = 0
	Fn4154(m, df, ao, ao, ao)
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
	Fn4106(m, cG+45996, Y, cG+3479)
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
	c0 = Fn4198(m, l3, aR, b+64, b+56, l2, L, cZ+46012)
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
	cV = Fn4198(m, l3, aR, b+64, b+56, l2, L, cU+46012)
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
	bc = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[243])))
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
	bg = Fn4216(m, h, k)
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
	dh = m.G26
	if dg == dh {
		h = O
		goto ax
	}
	j = 0
	di = Fn4290(m, b+76)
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
	ba = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[244])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[245])))
	aw = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[246])))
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
	dx = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[245])))
	ax = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[247])))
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
	dD = m.G12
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
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dF
	u = Fn4115(m, D, bw, bx)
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
	E = Fn4217(m, e, u, aB)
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
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[249])))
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
	dI = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[245])))
	aC = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[246])))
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
	dN = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[245])))
	aE = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[247])))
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
	dT = m.G12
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
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dV
	w = Fn4115(m, H, b0, b1)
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
	x = Fn4217(m, S, w, aH)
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
	I = Fn4217(m, x, am, 0)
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
	du = m.G22
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bm, dv)
	a = m.M
	if dw == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bn = Fn4119(m, aw)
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
	dz = m.G22
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, bq, dA)
	a = m.M
	if dB == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	br = Fn4119(m, ax)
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
	dK = m.G22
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
	bR = Fn4119(m, aC)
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
	dP = m.G22
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bU, dQ)
	a = m.M
	if dR == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bV = Fn4119(m, aE)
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
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[250])))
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
func Fn4423(m *base.Module) int32 {
	a := m.M
	var s, b, i, d, c, t, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, H, j, k, f, I, J, K, L, l, n, o, g, p int32
	var h, q, r, e int32
	s = m.G0
	b = s - 64
	m.G0 = b
	i = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		e = i
		goto a
	}
	c = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[263])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[264])))
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[265])))
	j = Fn4432(m, b+12, b+16, F, G, H, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[266]))) = j
	if j == 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	f = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[263])))
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[268])))
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[269])))
	l = Fn4432(m, b+8, b+16, J, K, L, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[270]))) = l
	if l == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		e = 0
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	g = 0
	if o == g {
		r = g
		goto c
	}
	e = g
a:
	m.G0 = b + 64
	return e
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = r
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		e = i
		goto a
	}
	h = -1
	q = p + h
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		e = h
		goto a
	}
	r = h
	goto c
}
func Fn4985(m *base.Module) int32 {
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
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aL
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[278])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[279])))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[280])))
	S = Fn5003(m, b+124, b+128, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[281]))) = S
	if S == 0 {
		goto a
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	L = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[278])))
	aU = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[283])))
	aV = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[284])))
	U = Fn5003(m, b+120, b+128, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[285]))) = U
	if U == T {
		goto a
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = V
	N = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[278])))
	aY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[287])))
	aZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[288])))
	W = Fn5003(m, b+116, b+128, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[289]))) = W
	if W == V {
		goto a
	}
	G = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[278])))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[292])))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[293])))
	X = Fn5003(m, b+112, b+128, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[294]))) = X
	if X == 0 {
		goto a
	}
	t = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[278])))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[299])))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[300])))
	Y = Fn5003(m, b+108, b+128, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[301]))) = Y
	if Y == 0 {
		goto a
	}
	k = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[278])))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[306])))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[307])))
	Z = Fn5003(m, b+104, b+128, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[308]))) = Z
	if Z == 0 {
		goto a
	}
	A = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bk
	ew = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = ew
	bl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[278])))
	bn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[311])))
	bo = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[312])))
	aa = Fn5003(m, b+100, b+128, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[313]))) = aa
	if aa == 0 {
		goto a
	}
	u = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[278])))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[316])))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[317])))
	ab = Fn5003(m, b+96, b+128, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[318]))) = ab
	if ab == 0 {
		goto a
	}
	B = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[278])))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[320])))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[321])))
	ac = Fn5003(m, b+92, b+128, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[322]))) = ac
	if ac == 0 {
		goto a
	}
	f = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[278])))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[328])))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[329])))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bM
	ad = Fn5003(m, b+88, b+128, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[331]))) = ad
	if ad == 0 {
		goto a
	}
	v = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[278])))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[334])))
	bT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[335])))
	ae = Fn5003(m, b+84, b+128, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[336]))) = ae
	if ae == 0 {
		goto a
	}
	H = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[278])))
	bX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[339])))
	bY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[340])))
	af = Fn5003(m, b+80, b+128, bW, bX, bY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[341]))) = af
	if af == 0 {
		goto a
	}
	C = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[278])))
	b3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[344])))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[345])))
	ag = Fn5003(m, b+76, b+128, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[346]))) = ag
	if ag == 0 {
		goto a
	}
	l = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b5
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[278])))
	ca = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[349])))
	cb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[350])))
	ai = Fn5003(m, b+72, b+128, b9, ca, cb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[351]))) = ai
	if ai == 0 {
		goto a
	}
	n = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ce
	ex = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = ex
	cf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[278])))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[353])))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[354])))
	aj = Fn5003(m, b+68, b+128, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[355]))) = aj
	if aj == 0 {
		goto a
	}
	w = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[278])))
	co = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[357])))
	cp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[358])))
	ak = Fn5003(m, b+64, b+128, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[359]))) = ak
	if ak == 0 {
		goto a
	}
	d = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	ey = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ey
	cs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cs
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = al
	ct = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cz
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[369])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[370])))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[328])))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[278])))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cD
	am = Fn5003(m, b+60, b+128, cC, cB, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[372]))) = am
	if am == 0 {
		goto a
	}
	o = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[278])))
	cK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[377])))
	cL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[378])))
	an = Fn5003(m, b+56, b+128, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[379]))) = an
	if an == 0 {
		goto a
	}
	p = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[278])))
	cS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[383])))
	cT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[384])))
	ao = Fn5003(m, b+52, b+128, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[385]))) = ao
	if ao == 0 {
		goto a
	}
	e = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cY
	ez = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = ez
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[389])))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[390])))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[278])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c4
	ap = Fn5003(m, b+48, b+128, c3, c2, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[392]))) = ap
	if ap == 0 {
		goto a
	}
	i = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = da
	db = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[278])))
	dc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[399])))
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[400])))
	aq = Fn5003(m, b+44, b+128, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[401]))) = aq
	if aq == 0 {
		goto a
	}
	g = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = de
	df = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[278])))
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[406])))
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[407])))
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = do
	ar = Fn5003(m, b+40, b+128, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[409]))) = ar
	if ar == 0 {
		goto a
	}
	q = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[278])))
	dv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[411])))
	dw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[412])))
	as = Fn5003(m, b+36, b+128, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[413]))) = as
	if as == 0 {
		goto a
	}
	r = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[278])))
	dD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[415])))
	dE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[416])))
	at = Fn5003(m, b+32, b+128, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[417]))) = at
	if at == 0 {
		goto a
	}
	F = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[278])))
	dJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[419])))
	dK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[420])))
	au = Fn5003(m, b+28, b+128, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[421]))) = au
	if au == 0 {
		goto a
	}
	x = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[278])))
	dQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[424])))
	dR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[425])))
	av = Fn5003(m, b+24, b+128, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[426]))) = av
	if av == 0 {
		goto a
	}
	I = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[278])))
	dV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[428])))
	dW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[429])))
	aw = Fn5003(m, b+20, b+128, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[430]))) = aw
	if aw == 0 {
		goto a
	}
	y = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[278])))
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[432])))
	d3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[433])))
	ax = Fn5003(m, b+16, b+128, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[434]))) = ax
	if ax == 0 {
		goto a
	}
	s = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[278])))
	ea = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[439])))
	eb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[440])))
	ay = Fn5003(m, b+12, b+128, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[441]))) = ay
	if ay == 0 {
		goto a
	}
	j = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[278])))
	ej = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[448])))
	ek = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[449])))
	az = Fn5003(m, b+8, b+128, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[450]))) = az
	if az == 0 {
		goto a
	}
	z = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = el
	em = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = em
	aA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	en = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[278])))
	ep = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[453])))
	eq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[454])))
	aB = Fn5003(m, b+4, b+128, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[455]))) = aB
	if aB == 0 {
		goto a
	}
	J = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = er
	es = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b))) = es
	et = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[278])))
	eu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[457])))
	ev = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[458])))
	aC = Fn5003(m, b, b+128, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[459]))) = aC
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
func Fn6624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dU = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[461])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 101340
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 27538
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, O+124398, b)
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
	Fn6524(m, ct+101226, 62, ct+2958)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 101340
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 27538
	dR = m.G15
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, aa+124398, b+32)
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
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[462])))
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
	cK = m.G18
	if d == cK {
		goto x
	}
	cL = m.G17
	if d == cL {
		goto x
	}
	cM = m.G5
	if d != cM {
		goto ac
	}
x:
	cN = m.G18
	aU = base.B2i32(d == cN)
ad:
	if aU == 0 {
		goto b
	}
	if aP == d {
		goto b
	}
	aV = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[463])))
	aq = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[464])))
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
	cT = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[463])))
	ar = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[465])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[466])))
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
	Fn6524(m, ce+101226, c, ce+2958)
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
	cB = Fn6625(m, l3, aE, b+80, al, b+56, l2, N, cA+101340, al)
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
	cw = Fn6625(m, l3, aE, b+80, ah, b+56, l2, N, cv+101340, ah)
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
	Fn6524(m, aT+101226, 63, aT+2958)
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
	m.Env.PyErr_SetString(m, dJ, dH+51173)
	a = m.M
	c = 70
	goto a
ae:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto E
	}
	cQ = m.G22
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, aX, cR)
	a = m.M
	if cS != 0 {
		goto ay
	}
	c = 64
	goto a
E:
	aY = Fn6527(m, aq)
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
	cV = m.G22
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, a3, cW)
	a = m.M
	if cX != 0 {
		goto az
	}
	c = 65
	goto a
F:
	a4 = Fn6527(m, ar)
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
	c2 = m.G27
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
	bc = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[467])))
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
	be = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[468])))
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
	dm = m.G27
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
	dz = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[471])))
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
	y = Fn6626(m, b+80, 5, dC+dD+46, bm<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bm)>>(uint(bp)%32))&bq|(bl<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bl)>>(uint(bp)%32))&bq))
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
	dF = m.G12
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
	dG = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dG
	q = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[473])))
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
	c3 = m.G26
	if au != c3 {
		goto aL
	}
	c4 = m.G26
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
	c7 = m.G10
	if au == c7 {
		c8 = m.G10
		c9 = *(*int32)(unsafe.Add(a, uint32(c8)+44))
		da = m.T0[c9].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		Q = da
		goto O
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[474])))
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
	dn = m.G26
	if av != dn {
		goto aM
	}
	do = m.G26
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
	dr = m.G10
	if av == dr {
		ds = m.G10
		dt = *(*int32)(unsafe.Add(a, uint32(ds)+44))
		du = m.T0[dt].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		S = du
		goto Q
	}
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[474])))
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
	V = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[475])))
	aA = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[476])))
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
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[477])))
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
func Fn7299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cJ
	ev = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[479])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 57395
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 27538
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, Z+124398, b)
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
	Fn7238(m, cH+57365, 57, cH+2193)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 57395
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 27538
	es = m.G15
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, au+124398, b+32)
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
	cX = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[480])))
	aF = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[481])))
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
	c3 = m.G27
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
	Fn7238(m, cu+57365, J, cu+2193)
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
	cQ = Fn7284(m, l3, aX, b+64, b+56, l2, Y, cP+57395)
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
	cL = Fn7284(m, l3, aX, b+64, b+56, l2, Y, cK+57395)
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
	cZ = m.G22
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, bc, c0)
	a = m.M
	if c1 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	bd = Fn7240(m, aF)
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
	bg = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[482])))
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
	c9 = m.G12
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
	aJ = Fn7235(m, L, bn, bo)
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
	aK = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[483])))
	bx = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bx {
		ac = aK
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bx + 1
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[483])))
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
	dh = m.G27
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
	bB = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[484])))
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
	di = m.G26
	if aL != di {
		goto aF
	}
	dj = m.G26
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
	dm = m.G10
	if aL == dm {
		dn = m.G10
		do = *(*int32)(unsafe.Add(a, uint32(dn)+44))
		dp = m.T0[do].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ad = dp
		goto O
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[485])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	g = Fn7235(m, dL, b+68, -2147483647)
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
	dx = m.G27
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
	dy = m.G26
	if aM != dy {
		goto aK
	}
	dz = m.G26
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
	dC = m.G10
	if aM == dC {
		dD = m.G10
		dE = *(*int32)(unsafe.Add(a, uint32(dD)+44))
		dF = m.T0[dE].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ae = dF
		goto Q
	}
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[485])))
	dI = m.Env.PyObject_Format(m, f, dH)
	a = m.M
	ae = dI
	goto Q
aG:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dM = m.G27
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
	dZ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[480])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[487])))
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
	d4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[480])))
	aR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[488])))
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
	G = Fn7235(m, p, b+68, -2147483647)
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
	h = Fn7235(m, l, b+68, -2147483647)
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
	dN = m.G26
	if aO != dN {
		goto aQ
	}
	dO = m.G26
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
	dR = m.G10
	if aO == dR {
		dS = m.G10
		dT = *(*int32)(unsafe.Add(a, uint32(dS)+44))
		dU = m.T0[dT].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ag = dU
		goto V
	}
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[485])))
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
	d1 = m.G22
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
	bP = Fn7240(m, aQ)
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
	d6 = m.G22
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
	bT = Fn7240(m, aR)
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
	d9 = m.G27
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
	em = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = em
	en = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[490])))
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
	an = Fn7286(m, b+64, 6, eo+ep+eq+er+P, b6<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(b6)>>(uint(P)%32))&am|(b5<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(b5)>>(uint(P)%32))&am)|(b7<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(b7)>>(uint(P)%32))&am)|(b8<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(b8)>>(uint(P)%32))&am))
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
	ea = m.G26
	if aT != ea {
		goto aW
	}
	eb = m.G26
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
	ee = m.G10
	if aT == ee {
		ef = m.G10
		eg = *(*int32)(unsafe.Add(a, uint32(ef)+44))
		eh = m.T0[eg].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		ai = eh
		goto Z
	}
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[485])))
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
func Fn8505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dK = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[491])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 86338
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z + 124857
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, Z+124398, c)
	a = m.M
b:
	cq = m.G1
	Fn8298(m, cq+86262, 1760, cq+2515)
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
	Fn8298(m, cn+86262, U, cn+2515)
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
	aw = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[492])))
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
	cu = Fn8423(m, l3, l1+l2<<2, c+64, ai, c+60, l2, ag, ct+86338, ai)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X + 86338
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = X + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X + 124857
	cv = m.G15
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, X+124398, c+32)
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
	aA = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[493])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[494])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[495])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[496])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[497])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[498])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[499])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[500])))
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
	aQ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[501])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[501])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[502])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[503])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[503])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[504])))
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
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[502])))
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
	O = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[505])))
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
func Fn8679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ef = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[506])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af + 73764
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af + 124857
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, af+124398, b+64)
	a = m.M
b:
	cR = m.G1
	Fn8545(m, cR+73639, 503, cR+1635)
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
	Fn8545(m, cM+73639, ai, cM+1635)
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
	aN = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[509])))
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
	Fn8545(m, cJ+73639, Y, cJ+1635)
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
	aM = Fn8548(m, am)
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
	cZ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[507])))
	am = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[508])))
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
	cV = Fn8649(m, l3, l1+l2<<2, b+128, b+124, l2, ak, cU+73764)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad + 73764
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad + 124857
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, ad+124398, b+96)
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
	d = Fn8538(m, G, aV, aW)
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
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[510])))
	o = Fn8532(m, di)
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
	dl = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dm
	u = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[513])))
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
	Fn8518(m, ag)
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
	Fn8580(m, H, bh, bh)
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
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[507])))
	at = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[508])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[514])))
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
	bo = Fn8548(m, at)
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
	p = Fn8538(m, J, bx, by)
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
	dy = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[507])))
	aw = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[508])))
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
	bJ = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[515])))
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
	bI = Fn8548(m, aw)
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
		*(*int32)(unsafe.Add(a, uint32(b))) = bO + 26918
		dI = m.G11
		dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
		dK = m.Env.PyErr_Format(m, dJ, bO+62460, b)
		a = m.M
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if dL == 0 {
		bP = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = bP + 66754
		dM = m.G11
		dN = *(*int32)(unsafe.Add(a, uint32(dM)))
		dO = m.Env.PyErr_Format(m, dN, bP+62460, b+16)
		a = m.M
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dP == 0 {
		bQ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = bQ + 26309
		dQ = m.G11
		dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
		dS = m.Env.PyErr_Format(m, dR, bQ+62460, b+32)
		a = m.M
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if dT == 0 {
		bR = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = bR + 61285
		dU = m.G11
		dV = *(*int32)(unsafe.Add(a, uint32(dU)))
		dW = m.Env.PyErr_Format(m, dV, bR+62460, b+48)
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
	w = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[516])))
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
	d4 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[507])))
	az = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[508])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[517])))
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
	Fn8545(m, co+73639, 518, co+1635)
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
	b8 = Fn8548(m, az)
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
	cj = Fn8538(m, O, ch, ci)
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
func Fn9046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cE
	dH = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[519])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 19044
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27538
	cH = m.G15
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, K+124398, b)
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
	Fn8736(m, cC+19004, 2529, cC+3760)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 19044
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 27538
	dE = m.G15
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, af+124398, b+32)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[520])))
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
	dg = m.G36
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
	di = Fn8912(m, s, p)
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
	Fn8736(m, bG+19004, i, bG+3760)
	a = m.M
	Fn8888(m, z, b+92, b+84, b+88)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bH + 1
am:
	bI = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[522])))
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
	Fn8736(m, cr+19004, t, cr+3760)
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
	cL = Fn8873(m, l3, aD, b+72, b+64, l2, J, cK+19044)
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
	cG = Fn8873(m, l3, aD, b+72, b+64, l2, J, cF+19044)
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
	aX = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[523])))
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
		c0 = Fn8740(m, h, l)
		a = m.M
		c = c0
		goto N
	}
aC:
	c1 = Fn8741(m, h, l)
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
	a2 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[523])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[524])))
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
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[525])))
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
	F = Fn8724(m, o, c)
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
	Fn8771(m, F, P, P, P)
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
	do = m.G24
	ay = base.B2i32(p == do)
	goto H
an:
	ds = m.G18
	if j == ds {
		goto T
	}
	dt = m.G17
	if j == dt {
		goto T
	}
	du = m.G5
	if j != du {
		goto aT
	}
T:
	dv = m.G18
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
func Fn9736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dc = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[526])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dc
	ej = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[527])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[528])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[529])))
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
	de = Fn9730(m, l3, l1+l2<<2, b+32, b+64, aE, ag, dd+7560)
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
	dB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[530])))
	aq = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[531])))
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
	dH = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[530])))
	ar = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[532])))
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
	bs = Fn9612(m, G, br, bq)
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
	dO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[530])))
	au = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[533])))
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
	bE = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[534])))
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
	Fn9626(m, cY+7545, D, cY+2429)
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
	Fn9626(m, bd+7545, 157, bd+2429)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 7560
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 27538
	dy = m.G15
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, R+124398, b)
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
	bh = Fn9629(m, aq)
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
	bl = Fn9629(m, ar)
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
	bD = Fn9629(m, au)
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
	o = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[535])))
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
	d1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[530])))
	ax = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[533])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[536])))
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
	b3 = Fn9629(m, ax)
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
	cf = Fn9612(m, J, cd, ce)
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
		eh = Fn9634(m, d, e)
		a = m.M
		v = eh
		goto X
	}
a4:
	ei = Fn9635(m, d, e)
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
func Fn10528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b5, b, g, aD, b6, J, aE, ai, aF, aj, aG, b7, b8, ak, aH int32
	var al, aI, K, b9, ca, cb, cc, cd, aJ, am, an, aK, ce, aL, aM, ao int32
	var t, u, cf, cg, ch, ci, aN, cj, d, c, ck, cl, cm, aO, aP, ap int32
	var aQ, B, cn, aR, co, cp, aq, cq, aS, i, cr, cs, ct, cu, cv, L int32
	var aT, aU, cw, aV, cx, N, ar, aW, aX, aY, aZ, C, a0, as, at, au int32
	var cy, cz, a1, a2, cA, av, cB, a3, j, cC, cD, cE, cF, cG, O, a4 int32
	var a5, cH, cI, cJ, cK, cL, a6, cM, cN, cO, cP, cQ, a7, cR, cS, cT int32
	var cU, k, cV, cW, cX, cY, cZ, P, a8, a9, aw, ax, n, c0, c1, ba int32
	var Q, bb, bc, ay, bd, v, o, c2, c3, c4, be, bf, e, bg, bh, c5 int32
	var c6, c7, c8, c9, da, db, dc, R, bi, bj, bk, dd, S, bl, bm, bn int32
	var f, D, p, de, df, dg, bo, bp, l, bq, br, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, bs, bt, E, w, dw, dx int32
	var bu, dy, h, bv, bw, bx, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, by, bz, bA, dO, dP, dQ, bB, bC, bD, dR, bE int32
	var dS, dT, az, dU, dV, bF, dW, bG, dX, dY, dZ, d0, aA, aB, aC, bH int32
	var x, y, T, U, V, bI, bJ, W, X, Y, bK, bL, r, s, Z, aa int32
	var bM, bN, z, bO, ab, bP, bQ, q, bR, A, ac, bS, bT, ad, bU, bV int32
	var bW, bX, F, ae, d1, d2, d3, af, bY, bZ, ag, b0, b1, b2, b3, b4 int32
	var G int32
	var d4 int64
	var d5, d6, H, I float64
	_, _, _, _ = cb, dv, dN, d3
	ah = 0
	b5 = m.G0
	b = b5 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == ah {
		G = ah
		goto k
	}
	aD = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b6
	d4 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[538])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d4
	if l3 == 0 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto l
	}
	if J == 0 {
		goto u
	}
	aE = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto v
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 55882
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 27538
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, K+124398, b+32)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ag == 0 {
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b0 {
		goto o
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b1
	if b1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= b2 {
		goto w
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	b4 = m.G1
	Fn10467(m, b4+55863, 169, b4+3285)
	a = m.M
	G = ah
k:
	m.G0 = b + 112
	return G
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bY {
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bZ
	if bZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae + 55882
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae + 27538
	d1 = m.G15
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, ae+124398, b+64)
	a = m.M
	goto l
T:
	F = t + 2
	goto h
U:
	F = t + 3
	goto h
n:
	cj = m.G18
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cj == c {
		goto x
	}
	ck = m.G17
	if c == ck {
		goto x
	}
	cl = m.G5
	if c != cl {
		goto V
	}
x:
	cm = m.G18
	aP = base.B2i32(c == cm)
W:
	if aP != 0 {
		goto X
	}
	ap = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ap != 0 {
		goto Y
	}
	q = 171
c:
	bR = m.G1
	Fn10467(m, bR+55863, q, bR+3285)
	a = m.M
	A = 0
p:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ac == 0 {
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bS {
		goto q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bT
	if bT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		goto r
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bU {
		goto r
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bV
	if bV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= bW {
		G = A
		goto k
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		G = A
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	G = A
	goto k
y:
	aJ = (2 - l2) & 3
	if aJ == 0 {
		ao = l2
		goto Z
	}
	am = l2
	an = b + 88 + l2<<2
	aK = aJ
aa:
	ce = *(*int32)(unsafe.Add(a, uint32(an)))
	if ce == 0 {
		F = am
		goto h
	}
	aL = am + 1
	aM = aK + -1
	if aM != 0 {
		am = aL
		an = an + 4
		aK = aM
		goto aa
	}
	ao = aL
Z:
	if uint32(l2+1) < 3 {
		goto n
	}
	t = ao
	u = b + 88 + ao<<2
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(u)))
	if cf == 0 {
		F = t
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cg != 0 {
		goto ac
	}
	F = t + 1
	goto h
Q:
	cc = m.G1
	cd = Fn10509(m, l3, aE, b+96, g, b+88, l2, J, cc+55882, 1)
	a = m.M
	if cd < 0 {
		goto l
	}
	goto y
u:
	if l2 != 2 {
		goto S
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aH + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aI + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	goto n
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	b7 = m.G1
	b8 = Fn10509(m, l3, aE, b+96, g, b+88, l2, J, b7+55882, 1)
	a = m.M
	if b8 < 0 {
		goto l
	}
	if 1 < uint32(l2) {
		goto n
	}
	goto y
R:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	goto v
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ch == 0 {
		goto T
	}
	ci = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if ci == 0 {
		goto U
	}
	aN = t + 4
	if aN != 2 {
		t = aN
		u = u + 16
		goto ab
	}
	goto n
V:
	aO = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aO {
		aP = aO
		goto W
	}
	q = 170
	goto c
s:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o != 0 {
		goto ah
	}
	z = 178
i:
	bO = m.G1
	Fn10467(m, bO+55863, z, bO+3285)
	a = m.M
	ab = 0
ai:
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		A = ab
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	if bQ != 0 {
		A = ab
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	A = ab
	goto p
X:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = m.G10
	if B != cn {
		goto aj
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G10
	if aR != co {
		goto ak
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	d6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_eq(d5, d6) != 0 {
		goto b
	}
a:
	Q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Q != 0 {
		goto al
	}
	q = 175
	goto c
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = d
	v = ap
	goto s
b:
	ay = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ay != 0 {
		goto an
	}
	q = 173
	goto c
z:
	if ba != 0 {
		goto b
	}
	goto a
ao:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c0-c1 == 0 {
		goto b
	}
	goto a
d:
	if 0 <= n {
		ba = n
		goto z
	}
	q = 172
	goto c
t:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	n = ax
	goto d
e:
	k = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if k != 0 {
		goto ap
	}
	q = 172
	goto c
aj:
	cw = m.G26
	if B != cw {
		goto aq
	}
	if c == d {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = m.G26
	if aV != cx {
		goto ar
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N != ar {
		goto as
	}
	C = int32(uint32(N) >> 3)
at:
	if C == 0 {
		goto b
	}
	if C == 1 {
		goto ao
	}
	a0 = C<<2 + 8
	as = C
	at = d + a0
	au = c + a0
au:
	cy = *(*int32)(unsafe.Add(a, uint32(au)))
	cz = *(*int32)(unsafe.Add(a, uint32(at)))
	a1 = cy - cz
	if uint32(as) < 2 {
		goto av
	}
	a2 = -4
	if a1 == 0 {
		as = as + -1
		at = at + a2
		au = au + a2
		goto au
	}
av:
	if a1 == 0 {
		goto b
	}
	goto a
ak:
	cp = m.G26
	if aR != cp {
		goto e
	}
	H = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aq) {
		goto aw
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_eq(H, base.F64_convert_i32_s(cq*(1-aq&3))) != 0 {
		goto b
	}
	goto a
aw:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(H)<<1) {
		goto a
	}
	aS = aq & 3
	if base.F64_ge(H, float64(0)) == 0 {
		goto ax
	}
	if 1 < uint32(aS) {
		goto a
	}
	if base.F64_lt(H, float64(1.073741824e+09)) != 0 {
		goto a
	}
ay:
	i = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if i != 0 {
		goto az
	}
	q = 172
	goto c
ax:
	if aS == 0 {
		goto a
	}
	if base.F64_gt(H, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto ay
az:
	cr = m.G18
	if i == cr {
		goto A
	}
	cs = m.G17
	if i == cs {
		goto A
	}
	ct = m.G5
	if i != ct {
		goto aA
	}
A:
	cu = m.G18
	L = base.B2i32(i == cu)
aB:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		n = L
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU == 0 {
		aw = i
		ax = L
		goto t
	}
	n = L
	goto d
aA:
	cv = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	L = cv
	goto aB
aq:
	cH = m.G27
	if B != cH {
		goto aC
	}
	if c == d {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = m.G27
	if cI != cJ {
		goto e
	}
	cK = m.Env.PyUnicode_Equal(m, c, d)
	a = m.M
	if cK != 0 {
		goto b
	}
	goto a
ar:
	cA = m.G10
	if aV != cA {
		goto e
	}
	I = *(*float64)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(av) {
		goto aD
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(I, base.F64_convert_i32_s(cB*(1-av&3))) != 0 {
		goto a
	}
	goto b
as:
	aW = 3
	aX = N & aW
	if aX != ar&aW {
		goto a
	}
	aY = 3
	aZ = int32(uint32(N) >> (uint(aY) % 32))
	if base.B2i32(aZ-int32(uint32(ar)>>(uint(aY)%32)) != 0)&base.B2i32(aX != 1) != 0 {
		goto a
	}
	C = aZ
	goto at
aD:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(I)<<1) {
		goto a
	}
	a3 = av & 3
	if base.F64_ge(I, float64(0)) == 0 {
		goto aE
	}
	if 1 < uint32(a3) {
		goto a
	}
	if base.F64_lt(I, float64(1.073741824e+09)) != 0 {
		goto a
	}
aF:
	j = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if j != 0 {
		goto aG
	}
	q = 172
	goto c
aE:
	if a3 == 0 {
		goto a
	}
	if base.F64_gt(I, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aF
aG:
	cC = m.G18
	if j == cC {
		goto B
	}
	cD = m.G17
	if j == cD {
		goto B
	}
	cE = m.G5
	if j != cE {
		goto aH
	}
B:
	cF = m.G18
	O = base.B2i32(j == cF)
aI:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		n = O
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	if a5 == 0 {
		aw = j
		ax = O
		goto t
	}
	n = O
	goto d
aH:
	cG = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	O = cG
	goto aI
aC:
	cL = m.G31
	if B != cL {
		goto aJ
	}
	if c == d {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cM = m.G31
	if a6 != cM {
		goto aK
	}
	cN = Fn10529(m, c, d)
	a = m.M
	if cN != 0 {
		goto b
	}
	goto a
aJ:
	cQ = m.G32
	if B != cQ {
		goto e
	}
	if c == d {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cR = m.G32
	if a7 != cR {
		goto aL
	}
	cS = Fn10531(m, c, d)
	a = m.M
	if cS != 0 {
		goto b
	}
	goto a
aK:
	cO = m.G32
	if a6 != cO {
		goto e
	}
	cP = Fn10530(m, c, d)
	a = m.M
	if cP != 0 {
		goto b
	}
	goto a
aL:
	cT = m.G31
	if a7 != cT {
		goto e
	}
	cU = Fn10532(m, c, d)
	a = m.M
	ba = cU
	goto z
ap:
	cV = m.G18
	if k == cV {
		goto C
	}
	cW = m.G17
	if k == cW {
		goto C
	}
	cX = m.G5
	if k != cX {
		goto aM
	}
C:
	cY = m.G18
	P = base.B2i32(k == cY)
aN:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		n = P
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		n = P
		goto d
	}
	aw = k
	ax = P
	goto t
aM:
	cZ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	P = cZ
	goto aN
al:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bb + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = c
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bc + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = d
	v = Q
	goto s
an:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = c
	v = ay
	goto s
ah:
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[539])))
	c4 = m.Env.PyObject_GetOptionalAttr(m, d, c3, b+96)
	a = m.M
	if c4 != 0 {
		goto aR
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = be + 1
aS:
	e = o
aT:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	c5 = m.G5
	if e != c5 {
		goto aU
	}
	c6 = m.G1
	c7 = m.G15
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	m.Env.PyErr_SetString(m, c8, c6+62359)
	a = m.M
	c9 = m.G5
	Z = c9
	aa = 178
aV:
	bM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bM {
		z = aa
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bN
	if bN != 0 {
		z = aa
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	z = aa
	goto i
f:
	if r == 0 {
		z = s
		goto i
	}
	Z = r
	aa = s
	goto aV
E:
	bK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bK {
		r = X
		s = Y
		goto f
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bL
	if bL != 0 {
		r = X
		s = Y
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	r = X
	s = Y
	goto f
aR:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bf != 0 {
		e = bf
		goto aT
	}
	W = o
	X = 0
	Y = 178
	goto E
aU:
	da = *(*int32)(unsafe.Add(a, uint32(e)+4))
	db = m.G16
	if da != db {
		goto aW
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if dc != 1 {
		goto aX
	}
	f = e
j:
	D = 179
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		bH = D
		goto F
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[539])))
	dg = m.Env.PyObject_GetOptionalAttr(m, c, df, b+96)
	a = m.M
	if dg != 0 {
		goto aY
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bo + 1
aZ:
	l = p
a0:
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto G
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	dh = m.G5
	if l != dh {
		goto a1
	}
	di = m.G1
	dj = m.G15
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	m.Env.PyErr_SetString(m, dk, di+62359)
	a = m.M
	dl = m.G5
	T = dl
	U = 0
	V = D
H:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto I
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if T == 0 {
		r = U
		s = V
		goto f
	}
	W = T
	X = U
	Y = V
	goto E
J:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = bn
	goto j
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	dd = m.G16
	S = Fn10462(m, dd, b+100, -2147483647, bk)
	a = m.M
	if S != 0 {
		goto a2
	}
	r = e
	s = 177
	goto f
aX:
	R = m.Env.PyDict_Copy(m, e)
	a = m.M
	if R == 0 {
		r = e
		s = 178
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		f = R
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj == 0 {
		bn = R
		goto J
	}
	f = R
	goto j
a2:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		f = S
		goto j
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		f = S
		goto j
	}
	bn = S
	goto J
g:
	T = 0
	U = x
	V = y
	goto H
F:
	x = 0
	y = bH
	goto g
aY:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bp == 0 {
		x = p
		y = D
		goto g
	}
	l = bp
	goto a0
a1:
	dm = m.Env.PyDict_Update(m, f, l)
	a = m.M
	if -1 < dm {
		goto a3
	}
	dn = m.G4
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_ExceptionMatches(m, do)
	a = m.M
	if dp == 0 {
		aB = l
		aC = D
		goto K
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dr
	ds = m.G1
	dt = m.G15
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, ds+55268, b)
	a = m.M
	aB = l
	aC = D
K:
	T = aB
	U = 0
	V = aC
	goto H
a3:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	E = 180
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		bH = E
		goto F
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[539])))
	bu = m.Env.PyDict_GetItemWithError(m, g, dx)
	a = m.M
	if bu != 0 {
		h = bu
		goto a4
	}
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy != 0 {
		aB = w
		aC = E
		goto K
	}
	h = w
a4:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bv + 1
a5:
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	dz = m.G5
	if h == dz {
		dA = m.G1
		dB = m.G15
		dC = *(*int32)(unsafe.Add(a, uint32(dB)))
		m.Env.PyErr_SetString(m, dC, dA+62359)
		a = m.M
		dD = m.G5
		x = dD
		y = E
		goto g
	}
	dE = m.Env.PyDict_Update(m, f, h)
	a = m.M
	if -1 < dE {
		goto a6
	}
	dF = m.G4
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_ExceptionMatches(m, dG)
	a = m.M
	if dH == 0 {
		x = h
		y = E
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dJ
	dK = m.G1
	dL = m.G15
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, dK+55268, b+16)
	a = m.M
	x = h
	y = E
	goto g
a6:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	bA = 0
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[539])))
	dQ = m.Env.PyDict_SetItem(m, g, dP, f)
	a = m.M
	if !(bA <= dQ) {
		x = bA
		y = 177
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	bD = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[540])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dR
	bE = b + 96 | 4
	dS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[541])))
	dT = m.G8
	az = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	if dS != az {
		goto a7
	}
	bF = 24
a8:
	dW = m.G8
	bG = *(*int32)(unsafe.Add(a, uint32(dW+bF)))
	if bG == 0 {
		goto P
	}
	dX = m.G8
	dY = m.T0[bG].(func(*base.Module, int32, int32, int32, int32) int32)(m, dX, bE, -2147483645, 0)
	a = m.M
	aA = dY
a9:
	if aA != 0 {
		ab = aA
		goto ai
	}
	z = 183
	goto i
P:
	dZ = m.G8
	d0 = m.Env.PyObject_VectorcallDict(m, dZ, bE, int32(-2147483645), int32(0))
	a = m.M
	aA = d0
	goto a9
a7:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(az)+85)))
	if dU&8 == 0 {
		goto P
	}
	dV = *(*int32)(unsafe.Add(a, uint32(az)+28))
	bF = dV
	goto a8
}
func Fn11641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eY = *(*int64)(unsafe.Add(a, uint32(dH)+uint32(_consts[542])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak + 96454
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak + 124857
	dP = m.G15
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, ak+124398, b+64)
	a = m.M
b:
	bv = m.G1
	Fn11507(m, bv+96327, 180, bv+2541)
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
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[543])))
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
	Fn11507(m, dx+96327, aF, dx+2541)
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
	Fn11507(m, bx+96327, aL, bx+2541)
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
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[544])))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[545])))
	if bl < 1 {
		goto E
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if dN != 12 {
		goto E
	}
	bm = m.G1
	bn = bl + -1
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[545]))) = bn
	J = *(*int32)(unsafe.Add(a, uint32(bm+1059076+bn<<2)+2464))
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
	dJ = Fn11625(m, l3, l1+l2<<2, b+128, aK, b+140, l2, aI, dI+96454, aK)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah + 96454
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah + 124857
	dK = m.G15
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, ah+124398, b+96)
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
	bz = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[546])))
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
		m.Env.PyErr_SetString(m, d4, d2+62359)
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
	bD = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[547])))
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
	Fn11507(m, da+96327, c8, da+2541)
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
	ef = m.Env.PyErr_Format(m, ee, ec+55268, b)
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
	an = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[548])))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[549])))
	if bG < 1 {
		goto H
	}
	ek = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if ek != 32 {
		goto H
	}
	bH = m.G1
	bI = bG + -1
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[549]))) = bI
	x = *(*int32)(unsafe.Add(a, uint32(bH+1059076+bI<<2)+2500))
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
	eo = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[550])))
	ep = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[551])))
	eq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[552])))
	er = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[553])))
	es = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[554])))
	j = Fn11643(m, eo, en+6321, ep, s, eq, er, es)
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
	Fn11507(m, bU+35291, bT, bU+2541)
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
	eU = Fn11646(m)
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
	eB = Fn11531(m, b8, eA)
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
	eI = m.Env.PyErr_Format(m, eH, eF+124482, b+16)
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
	co = 27538
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cn + co
	eJ = m.G9
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, cn+52812, b+32)
	a = m.M
	y = c
	z = aV
	goto a
aP:
	co = 124857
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
	eO = Fn11644(m, eN)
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
	cK = Fn11645(m, e, u)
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
	cY = 27538
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cX + cY
	eV = m.G9
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, cX+52812, b+48)
	a = m.M
	y = a2
	z = t
	goto a
aW:
	cY = 124857
	goto aX
}
