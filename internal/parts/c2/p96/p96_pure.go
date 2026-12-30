//go:build !arm64 && !amd64

package p96

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p95"
	"unsafe"
)

func Fn633(m *base.Module) int32 {
	a := m.M
	var am, b, F, c, G, C, an, ao, ap, aq, H, d, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, I, o, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, J, h, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, K, u, aY, aZ, a0, a1, a2, a3, a4, L, e, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, N, p, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, O, i, bo, bp, bq, br, bs, bt, bu, bv, bw, P, v, bx, by int32
	var bz, bA, bB, bC, bD, Q, f, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, R, q, bO, bP, bQ, bR, bS, bT, bU, bV, bW, S, r, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, T, y, b6, b7, b8, b9, ca, U, j int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, V, w, ck, cl, cm, cn, co int32
	var cp, cq, W, g, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, X, s int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, Y, k, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, Z, l, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, aa, n, c4, c5, c6, c7, c8, c9, da, db, dc, dd, ab, z, de int32
	var df, dg, dh, di, ac, x, ad, dj, dk, dl, dm, dn, ae, A, do, dp int32
	var dq, dr, ds, af, t, dt, du, dv, dw, dx, dy, dz, dA, dB, ag, ah int32
	var ai, D, aj, E, ak, al, B int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int64
	var dS, dT, dU int64
	am = m.G0
	b = am - 144
	m.G0 = b
	F = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		B = F
		goto b
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	C = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[1])))
	ap = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2])))
	aq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	H = Fn647(m, b+92, b+96, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4]))) = H
	if H == G {
		goto a
	}
	d = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	I = Fn647(m, b+88, b+96, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))) = I
	if I == 0 {
		goto a
	}
	o = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[1])))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24])))
	J = Fn647(m, b+84, b+96, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[25]))) = J
	if J == 0 {
		goto a
	}
	h = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	dC = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dD
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aT
	dE = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_rotl(dE, int64(32))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[1])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	K = Fn647(m, b+80, b+96, aW, aV, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30]))) = K
	if K == 0 {
		goto a
	}
	u = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[1])))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[28])))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[33])))
	L = Fn647(m, b+76, b+96, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34]))) = L
	if L == 0 {
		goto a
	}
	e = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a9
	dF = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dG
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ba
	dH = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = base.I64_rotl(dH, int64(32))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1])))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	N = Fn647(m, b+72, b+96, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))) = N
	if N == 0 {
		goto a
	}
	p = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[1])))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39])))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40])))
	O = Fn647(m, b+68, b+96, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[41]))) = O
	if O == 0 {
		goto a
	}
	i = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	dI = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dJ
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bs
	dK = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_rotl(dK, int64(32))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[1])))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	P = Fn647(m, b+64, b+96, bv, bu, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43]))) = P
	if P == 0 {
		goto a
	}
	v = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[1])))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[28])))
	bD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[33])))
	Q = Fn647(m, b+60, b+96, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[45]))) = Q
	if Q == 0 {
		goto a
	}
	f = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bI
	dL = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dM
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bJ
	dN = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = base.I64_rotl(dN, int64(32))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[1])))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	R = Fn647(m, b+56, b+96, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48]))) = R
	if R == 0 {
		goto a
	}
	q = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[1])))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[39])))
	bW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	S = Fn647(m, b+52, b+96, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[51]))) = S
	if S == 0 {
		goto a
	}
	r = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[1])))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[53])))
	T = Fn647(m, b+48, b+96, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54]))) = T
	if T == 0 {
		goto a
	}
	y = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[1])))
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[56])))
	ca = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[57])))
	U = Fn647(m, b+44, b+96, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[58]))) = U
	if U == 0 {
		goto a
	}
	j = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	dO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dP
	cf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cf
	dQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_rotl(dQ, int64(32))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[1])))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cj
	V = Fn647(m, b+40, b+96, ci, ch, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60]))) = V
	if V == 0 {
		goto a
	}
	w = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[1])))
	cp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[28])))
	cq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[33])))
	W = Fn647(m, b+36, b+96, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[62]))) = W
	if W == 0 {
		goto a
	}
	g = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cv
	dR = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dS
	cw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cw
	dT = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = base.I64_rotl(dT, int64(32))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[1])))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	cA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64])))
	X = Fn647(m, b+32, b+96, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65]))) = X
	if X == 0 {
		goto a
	}
	s = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[1])))
	cI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[39])))
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[67])))
	Y = Fn647(m, b+28, b+96, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[68]))) = Y
	if Y == 0 {
		goto a
	}
	k = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[1])))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[70])))
	cT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71])))
	Z = Fn647(m, b+24, b+96, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72]))) = Z
	if Z == 0 {
		goto a
	}
	l = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[1])))
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[74])))
	aa = Fn647(m, b+20, b+96, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[75]))) = aa
	if aa == 0 {
		goto a
	}
	n = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = da
	db = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[1])))
	dc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[70])))
	dd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77])))
	ab = Fn647(m, b+16, b+96, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78]))) = ab
	if ab == 0 {
		goto a
	}
	z = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = de
	df = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[1])))
	dh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[81])))
	di = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[82])))
	ac = Fn647(m, b+12, b+96, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[83]))) = ac
	if ac == 0 {
		goto a
	}
	x = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	dj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dk
	dU = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_rotl(dU, int64(32))
	dl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[1])))
	dm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[87])))
	dn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[88])))
	ae = Fn647(m, b+8, b+96, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[89]))) = ae
	if ae == 0 {
		goto a
	}
	A = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[1])))
	dr = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[91])))
	ds = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[92])))
	af = Fn647(m, b+4, b+96, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[93]))) = af
	if af == 0 {
		goto a
	}
	t = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[1])))
	dA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[70])))
	dB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[95])))
	ag = Fn647(m, b, b+96, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[96]))) = ag
	if ag == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		B = 0
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	D = 0
	if ai == D {
		al = D
		goto c
	}
	B = D
b:
	m.G0 = b + 144
	return B
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = al
	goto b
a:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		B = F
		goto b
	}
	E = -1
	ak = aj + E
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		B = E
		goto b
	}
	al = E
	goto c
}
func Fn2912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, N, b, O, o, p, t, q, P, Q, d, h, R, S, T, i int32
	var u, c, U, v, V, w, W, j, X, Y, Z, x, y, aa, e, k int32
	var ab, z, ac, A, ad, ae, f, B, C, r, D, E, F, G, H, I int32
	var l, n, J, K, L, g int32
	var af int64
	_, _ = T, Z
	s = 0
	N = m.G0
	b = N - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	O = m.G1
	af = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	if l3 == s {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 38837
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 122704
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+122245, b)
	a = m.M
a:
	L = m.G1
	Fn2709(m, L+38785, 370, L+4148)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
f:
	k = 0
	if e == k {
		r = k
		goto g
	}
	ab = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[99])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	if A == 0 {
		goto m
	}
	ad = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	f = ad
n:
	B = 0
	if f == B {
		r = B
		goto g
	}
	C = Fn2899(m, e, f)
	a = m.M
	if C != 0 {
		goto o
	}
	r = f
g:
	Fn2690(m, e)
	a = m.M
	Fn2690(m, r)
	a = m.M
	D = m.G1
	Fn2709(m, D+38785, 373, D+4148)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E != 0 {
		l = E
		n = k
		goto h
	}
	g = k
	goto b
p:
	aa = m.Env.PyObject_GetAttr(m, c, v)
	a = m.M
	e = aa
	goto f
q:
	if d == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	U = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[98])))
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(V)+72))
	if w == 0 {
		goto p
	}
	W = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	e = W
	goto f
d:
	if l2 != 1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	c = i
	goto c
e:
	q = 0
	P = m.G1
	Q = Fn2835(m, l3, l1+l2<<2, b+64, q, b+76, l2, o, P+38837, q)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q < q {
		goto q
	}
	if l2 != 0 {
		c = d
		goto c
	}
	if d != 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 38837
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 122704
	R = m.G10
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+122245, b+32)
	a = m.M
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < t {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = t + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto e
h:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		g = n
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = n
	goto b
o:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	l = c
	n = C
	goto h
m:
	ae = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	f = ae
	goto n
}
func Fn3013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, cb, b, am, U, V, an, W, ao, X, ap, Y, cc, cd, aq, ce int32
	var ar, cf, as, G, cg, Z, ch, H, at, aa, ab, au, ac, av, ci, aw int32
	var cj, ax, w, ck, ay, az, cl, cm, cn, g, aA, h, aB, co, ad, cp int32
	var x, aC, aD, cq, cr, cs, aE, i, ct, aF, cu, aG, cv, cw, c, aH int32
	var aI, aJ, cx, ae, cy, y, aK, aL, cz, cA, cB, aM, e, aN, aO, cC int32
	var cD, z, aP, aQ, aR, cE, cF, af, ag, aS, aT, aU, aV, A, p, aW int32
	var aX, aY, B, aZ, a0, a1, a2, a3, a4, cG, cH, ah, ai, a5, a6, a7 int32
	var a8, q, C, a9, ba, bb, I, bc, bd, be, bf, bg, bh, bi, bj, cI int32
	var cJ, cK, cL, bk, bl, bm, cM, aj, cN, D, bn, bo, cO, cP, cQ, bp int32
	var f, cR, bq, cS, br, cT, cU, j, J, cV, cW, ak, al, bs, bt, bu int32
	var bv, l, k, bw, bx, cX, cY, n, by, K, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, o, r, s, bO, bP, bQ, bR int32
	var t, E, u, bS, bT, bU, bV, d, bW, v, L, bX, bY, N, bZ, b0 int32
	var O, b1, b2, b3, P, cZ, c0, c1, Q, b4, b5, R, b6, b7, S, b8 int32
	var b9, ca, F int32
	var c2, c3 int64
	_, _, _ = ck, cn, c1
	T = 0
	cb = m.G0
	b = cb - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	am = m.G1
	c2 = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c3
	if l3 == T {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto g
	}
	if U == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 52195
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27185
	ck = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto U
	}
	ay = w + 6388
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	if l2 < 2 {
		goto W
	}
	az = 3
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, w+122245, b)
	a = m.M
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b6 {
		goto h
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b7
	if b7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b8 {
		goto i
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b9
	if b9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	ca = m.G1
	Fn2709(m, ca+52182, 1367, ca+4148)
	a = m.M
	F = 0
d:
	m.G0 = b + 96
	return F
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b4 {
		goto c
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b5
	if b5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 52195
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 27185
	cZ = m.G10
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, P+122245, b+32)
	a = m.M
	goto g
b:
	aA = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	co = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[102])))
	ad = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[103])))
	cp = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, co, ad, cp)
	a = m.M
	if x == 0 {
		goto Y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		i = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aC + 1
	i = x
t:
	ct = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[104])))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aG == 0 {
		goto Z
	}
	cv = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, i, aF)
	a = m.M
	c = cv
aa:
	if c != 0 {
		goto ab
	}
	o = i
	r = 0
	s = 1368
e:
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bO {
		goto u
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bP
	if bP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if r == 0 {
		d = s
		goto a
	}
	bQ = r
	bR = s
ac:
	t = 0
	E = bQ
	u = bR
v:
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bS {
		goto w
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bT
	if bT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	if t == 0 {
		d = u
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		d = u
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		d = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = u
a:
	bW = m.G1
	Fn2709(m, bW+52182, d, bW+4148)
	a = m.M
	v = 0
x:
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		F = v
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b1 {
		F = v
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b2
	if b2 != 0 {
		F = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	F = v
	goto d
o:
	switch l2 + -2 {
	case 0:
		aa = T
		goto y
	case 1:
		goto ad
	default:
		goto T
	}
p:
	Y = 0
	cc = m.G1
	cd = Fn2835(m, l3, l1+l2<<2, b+80, Y, b+64, l2, U, cc+52195, Y)
	a = m.M
	if cd < Y {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq != 0 {
		G = aq
		goto ae
	}
	ce = m.G21
	ar = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ar {
		goto af
	}
	cf = m.G21
	*(*int32)(unsafe.Add(a, uint32(cf))) = ar + 1
af:
	as = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	G = as
ae:
	if 1 < uint32(l2) {
		g = G
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cg == 0 {
		b3 = l2
		goto s
	}
	Z = l2 + 1
	if Z == 2 {
		g = G
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b+64+Z<<2)))
	if ch == 0 {
		b3 = Z
		goto s
	}
	g = G
	goto b
q:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	goto p
r:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto q
S:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	goto r
y:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < au {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = au + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = av + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	if aa != 0 {
		g = aa
		goto b
	}
	ci = m.G21
	aw = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aw {
		goto al
	}
	cj = m.G21
	*(*int32)(unsafe.Add(a, uint32(cj))) = aw + 1
al:
	ax = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	g = ax
	goto b
ad:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < at {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = at + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	aa = H
	goto y
U:
	ay = w + 6849
	goto V
W:
	az = 2
	goto X
Y:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto z
	}
	cq = m.G13
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, aD, cr)
	a = m.M
	if cs != 0 {
		goto an
	}
	d = 1368
	goto a
z:
	aE = Fn2728(m, ad)
	a = m.M
	if aE != 0 {
		i = aE
		goto t
	}
	d = 1368
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
Z:
	cw = m.Env.PyObject_GetAttr(m, i, aF)
	a = m.M
	c = cw
	goto aa
A:
	t = 0
	E = c
	u = 1368
	goto v
ab:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto B
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	aJ = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[102])))
	ae = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[105])))
	cy = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cx, ae, cy)
	a = m.M
	if y == 0 {
		goto ao
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		e = y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	e = y
C:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aN + 1
ap:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	z = m.Env.PyObject_VectorcallMethod(m, cD, b+80, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	aR = 1368
	if z == 0 {
		t = e
		E = c
		u = aR
		goto v
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cF = m.G27
	if cE == cF {
		goto aq
	}
	A = e
	p = 0
	aW = b + 84
	aX = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	aY = 0
	B = Fn2720(m, A, aW, aX, aY)
	a = m.M
	if p == aY {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if B == 0 {
		bQ = c
		bR = aR
		goto ac
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = m.G27
	if cG == cH {
		goto as
	}
	q = 0
	C = c
	a9 = b + 84
	ba = -2147483646
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	bb = 0
	I = Fn2720(m, C, a9, ba, bb)
	a = m.M
	if q == bb {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	if I != 0 {
		goto au
	}
	d = 1368
	goto a
ao:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto av
	}
	cz = m.G13
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aL, cA)
	a = m.M
	if cB == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aM = Fn2728(m, ae)
	a = m.M
	if aM == 0 {
		goto A
	}
	e = aM
	goto C
aq:
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aS {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aS + 1
aw:
	aT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aT {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aT + 1
ax:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto I
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	A = af
	p = ag
	aW = b + 80
	aX = 2
	goto ar
as:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5 + 1
ay:
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a6 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a6 + 1
az:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto J
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	q = ai
	C = ah
	a9 = b + 80
	ba = 3
	goto at
au:
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
K:
	cI = m.G22
	if g == cI {
		goto L
	}
	cJ = m.G21
	if g == cJ {
		goto L
	}
	cK = m.G5
	if g != cK {
		goto aA
	}
L:
	cL = m.G22
	bl = base.B2i32(g == cL)
aB:
	if bl == 0 {
		goto f
	}
	bm = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[102])))
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[107])))
	cN = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cM, aj, cN)
	a = m.M
	if D == 0 {
		goto aC
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		f = D
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bn + 1
	f = D
M:
	cR = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[108])))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if br == 0 {
		goto aD
	}
	cT = m.T0[br].(func(*base.Module, int32, int32) int32)(m, h, bq)
	a = m.M
	j = cT
aE:
	J = 1370
	if j != 0 {
		goto aF
	}
	o = f
	r = 0
	s = J
	goto e
aA:
	bk = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bk {
		bl = bk
		goto aB
	}
	d = 1369
	goto a
aG:
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		o = l
		r = k
		s = J
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	if bN != 0 {
		o = l
		r = k
		s = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = l
	r = k
	s = J
	goto e
f:
	bJ = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
		v = bJ
		goto x
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK + 1
	v = bL
	goto x
aC:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto N
	}
	cO = m.G13
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_GivenExceptionMatches(m, bo, cP)
	a = m.M
	if cQ != 0 {
		goto aH
	}
	d = 1370
	goto a
N:
	bp = Fn2728(m, aj)
	a = m.M
	if bp != 0 {
		f = bp
		goto M
	}
	d = 1370
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aD:
	cU = m.Env.PyObject_GetAttr(m, h, bq)
	a = m.M
	j = cU
	goto aE
aF:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cW = m.G27
	if cV == cW {
		goto aI
	}
	l = f
	k = 0
	bw = b + 80 | 4
	bx = -2147483646
aJ:
	cX = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	cY = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[109])))
	if n == 0 {
		goto aG
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = by + 1
aK:
	K = m.Env.PyObject_Vectorcall(m, l, bw, bx, n)
	a = m.M
	if k == 0 {
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		goto n
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bA
	if bA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto Q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if K != 0 {
		goto aL
	}
	d = 1370
	goto a
aI:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bs {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bs + 1
aM:
	bt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bt {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bt + 1
aN:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto R
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	l = ak
	k = al
	bw = b + 80
	bx = 3
	goto aJ
aL:
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	if bI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto f
}
func Fn3501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bV, b, am, bW, I, an, R, ao, S, ap, bX, bY, T, aq, U, ar int32
	var J, bZ, b0, b1, b2, b3, as, V, W, at, b4, au, av, X, s, t int32
	var b5, b6, b7, b8, aw, b9, ax, ay, c, ca, az, cb, cc, e, Y, cd int32
	var ce, cf, cg, aA, aB, aC, aD, aE, ch, aF, ci, aG, cj, ck, f, aH int32
	var aI, cl, cm, d, aJ, Z, aK, aL, aM, cn, p, co, cp, aa, cq, cr int32
	var cs, aN, ab, ct, cu, cv, aO, aP, cw, aQ, h, cx, cy, cz, cA, cB int32
	var ac, aR, aS, aT, k, aU, aV, A, cC, cD, l, cE, cF, ad, ae, aW int32
	var aX, aY, aZ, a0, a1, B, af, cG, cH, C, a2, a3, ag, a4, a5, a6 int32
	var cI, cJ, n, a7, a8, i, a9, ba, bb, u, bc, bd, be, cK, cL, ah int32
	var bf, cM, ai, cN, D, bg, bh, cO, cP, cQ, bi, g, cR, bj, cS, bk int32
	var cT, cU, j, K, bl, cV, cW, aj, ak, bm, bn, bo, bp, E, bq, v int32
	var br, q, bs, bt, bu, bv, cX, bw, cY, bx, cZ, c0, by, bz, bA, bB int32
	var bC, bD, bE, bF, w, bG, r, x, F, bH, bI, bJ, al, y, z, bK int32
	var bL, o, L, bM, bN, N, bO, bP, G, O, c1, c2, c3, P, bQ, bR int32
	var Q, bS, bT, bU, H int32
	var c4 int64
	_, _ = b1, c3
	bV = m.G0
	b = bV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	am = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bW
	c4 = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c4
	if l3 == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto f
	}
	if I == 0 {
		goto q
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto r
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 62786
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 27185
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, J+122245, b)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	bU = m.G1
	Fn3370(m, bU+62740, 319, bU+3301)
	a = m.M
	H = 0
h:
	m.G0 = b + 80
	return H
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bQ {
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bR
	if bR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 62786
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 27185
	c1 = m.G10
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, O+122245, b+32)
	a = m.M
	goto f
P:
	G = s + 2
	goto d
Q:
	G = s + 3
	goto d
i:
	b9 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[112])))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if az == 0 {
		goto R
	}
	cb = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	e = cb
S:
	Y = 320
	if e == 0 {
		i = Y
		goto a
	}
	cd = m.G22
	if e == cd {
		goto s
	}
	ce = m.G21
	if e == ce {
		goto s
	}
	cf = m.G5
	if e != cf {
		goto T
	}
s:
	cg = m.G22
	aC = base.B2i32(e == cg)
U:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if aC == 0 {
		goto u
	}
	ch = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[112])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aG == 0 {
		goto V
	}
	cj = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	f = cj
W:
	if f == 0 {
		i = Y
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
X:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	d = m.Env.PyObject_VectorcallMethod(m, cm, b+56, int32(-2147483647), aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto n
	}
	Z = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		aL = Z
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK
Y:
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if d == 0 {
		i = Y
		goto a
	}
	cn = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[114])))
	co = m.G5
	if p != co {
		goto Z
	}
	cp = m.G5
	if d != cp {
		goto j
	}
	k = 0
b:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if k == 0 {
		goto u
	}
	A = 321
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[115])))
	l = Fn3367(m, cD)
	a = m.M
	if l == 0 {
		i = A
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cF = m.G27
	if cE == cF {
		goto aa
	}
	a0 = b + 60
	a1 = -2147483647
	B = l
	af = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cH
	C = Fn3379(m, B, a0, a1)
	a = m.M
	Fn3355(m, af)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto w
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if C == 0 {
		i = A
		goto a
	}
	ag = 0
	Fn3418(m, C, ag, ag, ag)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		i = A
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		i = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	i = A
a:
	a9 = m.G1
	Fn3370(m, a9+62740, i, a9+3301)
	a = m.M
	o = 0
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bM {
		goto o
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bN
	if bN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		H = o
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		H = o
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	if bP != 0 {
		H = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	H = o
	goto h
x:
	as = (2 - l2) & 3
	if as == 0 {
		X = l2
		goto ac
	}
	V = l2
	W = b + 72 + l2<<2
	at = as
ad:
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if b4 == 0 {
		G = V
		goto d
	}
	au = V + 1
	av = at + -1
	if av != 0 {
		V = au
		W = W + 4
		at = av
		goto ad
	}
	X = au
ac:
	if uint32(l2+1) < 3 {
		goto i
	}
	s = X
	t = b + 72 + X<<2
ae:
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if b5 == 0 {
		G = s
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if b6 != 0 {
		goto af
	}
	G = s + 1
	goto d
M:
	b2 = m.G1
	b3 = Fn3462(m, l3, an, b+56, b+72, l2, I, b2+62786)
	a = m.M
	if b3 < 0 {
		goto f
	}
	goto x
q:
	if l2 != 2 {
		goto O
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ar + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto i
r:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	bX = m.G1
	bY = Fn3462(m, l3, an, b+56, b+72, l2, I, bX+62786)
	a = m.M
	if bY < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto x
N:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto r
af:
	b7 = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if b7 == 0 {
		goto P
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if b8 == 0 {
		goto Q
	}
	aw = s + 4
	if aw != 2 {
		s = aw
		t = t + 16
		goto ae
	}
	goto i
R:
	cc = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	e = cc
	goto S
l:
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		o = y
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		o = y
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	o = y
	goto k
e:
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bH {
		goto y
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	bJ = m.G1
	Fn3370(m, bJ+62740, F, bJ+3301)
	a = m.M
	al = 0
	if x == al {
		o = al
		goto k
	}
	y = al
	z = x
	goto l
ak:
	ba = 324
	bb = m.Env.PyObject_Size(m, n)
	a = m.M
	if bb == -1 {
		w = ba
		goto c
	}
	u = m.Env.PyLong_FromSsize_t(m, bb)
	a = m.M
	if u == 0 {
		w = ba
		goto c
	}
	bc = Fn3490(m, u, ay)
	a = m.M
	if 0 <= bc {
		goto al
	}
	r = u
	x = n
	F = 324
	goto e
T:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aA <= aB {
		aC = aB
		goto U
	}
	r = e
	x = aA
	F = 320
	goto e
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, cJ, b+56, int32(-2147483646), int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if n != 0 {
		goto ak
	}
	i = 323
	goto a
V:
	ck = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	f = ck
	goto W
j:
	aQ = 320
	h = m.Env.PyObject_RichCompare(m, d, p, int32(3))
	a = m.M
	if h != 0 {
		goto an
	}
	r = d
	x = 0
	F = aQ
	goto e
Z:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cq = m.G25
	if aa == cq {
		goto j
	}
	cr = m.G24
	if aa != cr {
		goto ao
	}
	if d != p {
		goto j
	}
	k = 0
	goto b
ao:
	cs = m.G30
	if aa != cs {
		goto j
	}
	if d == p {
		k = 0
		goto b
	}
	aN = 1
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ab != ct {
		k = aN
		goto b
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if cu != cv {
		k = aN
		goto b
	}
	aO = 1
	if ab == aO {
		goto ap
	}
	aP = 16
	cw = m.Env.Memcmp(m, d+aP, p+aP, ab)
	a = m.M
	if cw != 0 {
		k = aO
		goto b
	}
ap:
	k = 0
	goto b
an:
	cx = m.G22
	if h == cx {
		goto A
	}
	cy = m.G21
	if h == cy {
		goto A
	}
	cz = m.G5
	if h != cz {
		goto aq
	}
A:
	cA = m.G22
	ac = base.B2i32(h == cA)
ar:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	aT = 0
	if ac < aT {
		r = d
		x = aT
		F = aQ
		goto e
	}
	k = ac
	goto b
aq:
	cB = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	ac = cB
	goto ar
aa:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aW + 1
as:
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aX + 1
at:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	a0 = b + 56
	a1 = 2
	B = ad
	af = ae
	goto ab
D:
	y = 0
	z = n
	goto l
c:
	bG = m.G1
	Fn3370(m, bG+62740, w, bG+3301)
	a = m.M
	goto D
al:
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto E
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	if bc != 0 {
		cK = m.G54
		cL = *(*int32)(unsafe.Add(a, uint32(cK)))
		ah = 0
		Fn3418(m, cL, ah, ah, ah)
		a = m.M
		w = 325
		goto c
	}
	bf = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[118])))
	ai = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[119])))
	cN = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cM, ai, cN)
	a = m.M
	if D == 0 {
		goto au
	}
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bg {
		g = D
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bg + 1
	g = D
F:
	cR = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[120])))
	cS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if bk == 0 {
		goto av
	}
	cT = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, g, bj)
	a = m.M
	j = cT
aw:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 0 {
		goto ax
	}
	if 1073741823 < K {
		goto G
	}
	bl = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	cV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cW = m.G27
	if cV == cW {
		goto ay
	}
	E = j
	bq = b + 60
	v = 0
	br = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	q = Fn3379(m, E, bq, br)
	a = m.M
	if v == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	if q != 0 {
		goto aA
	}
	w = 326
	goto c
au:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto I
	}
	cO = m.G13
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_GivenExceptionMatches(m, bh, cP)
	a = m.M
	if cQ != 0 {
		goto aB
	}
	w = 326
	goto c
I:
	bi = Fn3383(m, ai)
	a = m.M
	if bi != 0 {
		g = bi
		goto F
	}
	w = 326
	goto c
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
av:
	cU = m.Env.PyObject_GetAttr(m, g, bj)
	a = m.M
	j = cU
	goto aw
ax:
	if 1073741823 < K {
		goto J
	}
	bE = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	bF = m.G1
	Fn3370(m, bF+62740, 326, bF+3301)
	a = m.M
	goto D
ay:
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bm {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bm + 1
aC:
	bn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bn {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bn + 1
aD:
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	E = aj
	bq = b + 56
	v = ak
	br = 2
	goto az
aA:
	cX = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[112])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(cY)+76))
	if bx == 0 {
		goto aE
	}
	cZ = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, c, bw, q)
	a = m.M
	by = cZ
aF:
	if 0 <= by {
		goto aG
	}
	r = q
	x = n
	F = 326
	goto e
aE:
	c0 = m.Env.PyObject_SetAttr(m, c, bw, q)
	a = m.M
	by = c0
	goto aF
aG:
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		goto L
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		y = bB
		z = n
		goto l
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	y = bD
	z = n
	goto l
}
func Fn3606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b6, b, b7, V, W, an, b8, b9, o, L, ca, cb, cc, N, ao int32
	var c, ap, cd, X, ce, t, aq, O, cf, cg, ch, ar, as, at, ci, cj int32
	var ck, au, f, av, aw, cl, cm, ax, u, ay, az, cn, co, Y, Z, aA int32
	var aB, aC, aD, aE, v, r, aF, cp, cq, d, aG, aH, aI, aJ, aK, aL int32
	var aM, cr, cs, aN, ct, aa, aO, aP, ab, cu, cv, cw, cx, aQ, aR, aS int32
	var cy, cz, cA, aT, ac, aU, ad, aV, w, aW, aX, e, aY, aZ, a0, cB int32
	var a1, x, cC, cD, a2, a3, a4, a5, a6, a7, cE, a8, cF, cG, cH, a9 int32
	var P, y, ba, bb, bc, bd, be, h, bf, cI, cJ, bg, z, cK, cL, j int32
	var cM, cN, ae, af, bh, bi, bj, bk, A, ag, bl, bm, cO, cP, B, bn int32
	var bo, C, ah, bp, bq, br, cQ, cR, bs, D, bt, bu, bv, cS, ai, cT int32
	var E, bw, bx, cU, cV, cW, by, i, cX, cY, aj, ak, bz, bA, bB, bC int32
	var bD, F, s, bE, g, bF, bG, bH, bI, cZ, c0, bJ, Q, bK, c1, c2 int32
	var c3, c4, bL, R, bM, bN, bO, bP, bQ, bR, bS, bT, G, S, T, al int32
	var bU, bV, bW, bX, k, l, bY, H, I, J, bZ, b0, p, q, b1, b2 int32
	var n, U, b3, b4, b5, K int32
	var c5 int64
	_, _, _, _, _ = cc, ch, cx, cA, cH
	am = 0
	b6 = m.G0
	b = b6 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	b7 = m.G1
	c5 = *(*int64)(unsafe.Add(a, uint32(b7)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c5
	if l3 == am {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto b
	}
	if V == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O + 111100
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O + 122704
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, O+122245, b+48)
	a = m.M
b:
	b5 = m.G1
	Fn3370(m, b5+111082, 1438, b5+3301)
	a = m.M
	K = 0
f:
	m.G0 = b + 128
	return K
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U == 0 {
		K = n
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b3 {
		K = n
		goto f
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b4
	if b4 != 0 {
		K = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	K = n
	goto f
g:
	if q == 0 {
		n = p
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b1 {
		n = p
		goto c
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b2
	if b2 != 0 {
		n = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	n = p
	goto c
i:
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bZ {
		p = I
		q = J
		goto g
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b0
	if b0 != 0 {
		p = I
		q = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	p = I
	q = J
	goto g
a:
	bY = m.G1
	Fn3370(m, bY+111082, k, bY+3301)
	a = m.M
	H = h
	I = bf
	J = l
	goto i
j:
	k = 1444
	l = D
	goto a
k:
	bU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bU {
		goto t
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bV
	if bV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	bW = m.G1
	Fn3370(m, bW+111082, al, bW+3301)
	a = m.M
	bX = 0
	if S != 0 {
		H = S
		I = bX
		J = T
		goto i
	}
	p = bX
	q = T
	goto g
d:
	bf = 0
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[124])))
	bg = Fn3487(m, h, cJ)
	a = m.M
	if bf <= bg {
		goto S
	}
	k = 1440
	l = 0
	goto a
u:
	n = 0
	goto c
v:
	ba = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ba {
		goto w
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bb
	if bb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
w:
	if y == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	be = m.G1
	Fn3370(m, be+111082, 1439, be+3301)
	a = m.M
	goto u
e:
	a9 = m.G1
	Fn3370(m, a9+111082, 1439, a9+3301)
	a = m.M
	goto u
m:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
T:
	aw = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	ax = 0
	u = m.Env.PyObject_VectorcallMethod(m, cm, b+112, int32(-2147483646), ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto x
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if u == 0 {
		P = f
		y = ax
		goto v
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	co = m.G27
	if cn == co {
		goto U
	}
	aE = b + 116
	v = f
	r = 0
	aF = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cq
	d = Fn3379(m, v, aE, aF)
	a = m.M
	if r == 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if d == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cr = m.G29
	if aM == cr {
		goto W
	}
	cs = m.G28
	if aM != cs {
		goto X
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aN != 1 {
		ab = aN
		goto A
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(ct)))
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aO <= 1073741823 {
		ad = aa
		aV = aO
		goto B
	}
	w = aa
C:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		h = w
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX == 0 {
		a4 = d
		a5 = w
		goto D
	}
	h = w
	goto d
Y:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto Z
	}
	ci = m.G13
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, at, cj)
	a = m.M
	if ck == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	au = Fn3383(m, X)
	a = m.M
	if au == 0 {
		goto e
	}
	f = au
	goto m
aa:
	if o == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
o:
	ap = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[118])))
	X = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[122])))
	ce = *(*int32)(unsafe.Add(a, uint32(X)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cd, X, ce)
	a = m.M
	if t == 0 {
		goto Y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		f = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aq + 1
	f = t
	goto m
r:
	if l2 != 1 {
		goto R
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	c = N
	goto o
s:
	b8 = m.G1
	b9 = Fn3462(m, l3, l1+l2<<2, b+112, b+108, l2, V, b8+111100)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b9 < 0 {
		goto aa
	}
	if l2 != 0 {
		c = o
		goto o
	}
	if o != 0 {
		c = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L + 111100
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L + 122704
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, L+122245, b+80)
	a = m.M
	goto b
Q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = an + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	goto s
U:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aB {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aB + 1
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto E
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	aE = b + 112
	v = Y
	r = Z
	aF = 3
	goto V
af:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	cE = Fn3511(m)
	a = m.M
	if cE != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8 + 27185
	cF = m.G17
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, a8+52540, b+32)
	a = m.M
	goto e
D:
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	h = a5
	goto d
ag:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto G
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	cB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cB)+112))
	x = m.T0[a1].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if x == 0 {
		goto af
	}
	cC = m.T0[a1].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cD = Fn3516(m, cC, 1)
	a = m.M
	if cD < 0 {
		P = x
		y = e
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		h = x
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		h = x
		goto d
	}
	a4 = e
	a5 = x
	goto D
H:
	aY = 0
	G = d
	S = aY
	T = aY
	al = 1439
	goto k
X:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e != 0 {
		goto ag
	}
	goto H
B:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV + 1
	w = ad
	goto C
ah:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741824 <= aU {
		w = ac
		goto C
	}
	ad = ac
	aV = aU
	goto B
A:
	if ab < 2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	cu = m.G1
	cv = m.G17
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, cu+122329, b)
	a = m.M
	goto H
W:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aP == 1 {
		goto ah
	}
	ab = aP
	goto A
ai:
	aQ = 0
	if ab < aQ {
		aT = aQ
		goto aj
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS + 27185
	cy = m.G17
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, aS+52540, b+16)
	a = m.M
	aT = aR
aj:
	G = d
	S = aT
	T = 0
	al = 1439
	goto k
S:
	if bg == 0 {
		goto ak
	}
	z = 1442
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[115])))
	j = Fn3367(m, cL)
	a = m.M
	if j != 0 {
		goto al
	}
	k = z
	l = 0
	goto a
ak:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bs = 0
	D = m.Env.PyObject_VectorcallMethod(m, cR, b+112, int32(-2147483646), bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if D != 0 {
		goto an
	}
	k = 1443
	l = bs
	goto a
al:
	cM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cN = m.G27
	if cM == cN {
		goto ao
	}
	A = j
	ag = 0
	bl = b + 116
	bm = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cP
	B = Fn3379(m, A, bl, bm)
	a = m.M
	Fn3355(m, ag)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	C = 0
	if B == C {
		k = z
		l = C
		goto a
	}
	ah = 0
	Fn3418(m, B, ah, ah, ah)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		k = z
		l = C
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		k = z
		l = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = z
	l = C
	goto a
ao:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bh {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bh + 1
aq:
	bi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bi {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bi + 1
ar:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	A = ae
	ag = af
	bl = b + 112
	bm = 2
	goto ap
an:
	bv = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[118])))
	ai = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[127])))
	cT = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cS, ai, cT)
	a = m.M
	if E == 0 {
		goto as
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		i = E
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bw + 1
	i = E
L:
	cX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cY = m.G27
	if cX == cY {
		goto at
	}
	bD = b + 116
	F = i
	s = 0
	bE = -2147483647
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	g = Fn3379(m, F, bD, bE)
	a = m.M
	if s == 0 {
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto p
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bG
	if bG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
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
	if g == 0 {
		goto j
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = m.G28
	if cZ != c0 {
		goto av
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bJ <= Q {
		goto N
	}
	if Q <= bJ>>1 {
		goto N
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bK + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q + 1
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c1+Q<<2))) = g
h:
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto O
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	bQ = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < bR {
		bT = bQ
		goto ax
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR + 1
	bT = bS
ax:
	H = h
	I = bT
	J = D
	goto i
as:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto ay
	}
	cU = m.G13
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_GivenExceptionMatches(m, bx, cV)
	a = m.M
	if cW == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	by = Fn3383(m, ai)
	a = m.M
	if by == 0 {
		goto j
	}
	i = by
	goto L
at:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bz {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bz + 1
az:
	bA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bA {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bA + 1
aA:
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto P
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bC
	if bC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	bD = b + 112
	F = aj
	s = ak
	bE = 2
	goto au
q:
	G = g
	S = h
	T = D
	al = 1444
	goto k
av:
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bL = 0
	R = m.Env.PyObject_VectorcallMethod(m, c4, b+112, int32(-2147483646), bL)
	a = m.M
	if R == bL {
		goto q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		goto h
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto h
N:
	c2 = m.Env.PyList_Append(m, c, g)
	a = m.M
	if 0 <= c2 {
		goto h
	}
	goto q
	goto q
}
func Fn4535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, cz, b, aT, aB, aC, aU, aD, aV, aE, aW, cA, cB, aX, cC, aY int32
	var cD, aZ, Y, cE, aF, cF, Z, a0, aG, aH, a1, aI, a2, cG, a3, cH int32
	var cI, cJ, cK, F, cL, a4, a5, cM, cN, cO, G, cP, aa, ab, ac, cQ int32
	var a6, a7, ad, aJ, aK, aL, cR, aM, a8, cS, cT, cU, cV, cW, a9, ba int32
	var D, cX, cY, ae, H, bb, bc, d, n, c, I, bd, cZ, c0, be, c1 int32
	var c2, c3, e, bf, c4, bg, c5, bh, c6, c7, E, aN, c8, c9, J, bi int32
	var bj, bk, bl, bm, bn, da, db, dc, dd, g, de, df, dg, f, bo, dh int32
	var bp, di, bq, dj, dk, k, dl, af, aO, dm, ag, dn, do, dp, dq, dr int32
	var br, l, bs, bt, ds, dt, bu, bv, du, dv, dw, bw, bx, by, bz, o int32
	var bA, bB, bC, bD, dx, dy, aP, aQ, bE, bF, bG, bH, K, bI, bJ, p int32
	var bK, dz, q, bL, L, bM, bN, bO, bP, bQ, bR, dA, bS, dB, bT, bU int32
	var bV, bW, dC, dD, bX, bY, bZ, aR, b0, b1, ah, ai, N, aj, ak, al int32
	var am, b2, b3, aS, r, s, t, u, v, w, x, b4, b5, O, P, Q int32
	var R, S, T, an, ao, ap, aq, ar, as, b6, b7, y, z, A, B, C int32
	var b8, b9, ca, cb, cc, cd, ce, cf, h, i, j, cg, U, V, W, ch int32
	var ci, cj, ck, at, cl, cm, au, cn, co, av, cp, cq, cr, aw, dE, dF int32
	var dG, ax, cs, ct, ay, cu, cv, az, cw, cx, cy, X int32
	var dH, dI int64
	_, _, _ = cL, cO, dG
	aA = 0
	cz = m.G0
	b = cz - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aT = m.G1
	dH = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dI
	if l3 == aA {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto i
	}
	if aB == 0 {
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
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 66583
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 27185
	cL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Q
	}
	a4 = F + 6388
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	if l2 < 2 {
		goto S
	}
	a5 = 3
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	cM = m.G10
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, F+122245, b)
	a = m.M
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ay == 0 {
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cu {
		goto j
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cv
	if cv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if az == 0 {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cw {
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cx
	if cx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
k:
	cy = m.G1
	Fn4444(m, cy+66515, 396, cy+2932)
	a = m.M
	X = 0
e:
	m.G0 = b + 112
	return X
i:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax == 0 {
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cs {
		goto d
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ct
	if ct != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 66583
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 27185
	dE = m.G10
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, aw+122245, b+32)
	a = m.M
	goto i
w:
	if W == 0 {
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto l
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	if V == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
n:
	au = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if au == 0 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if av == 0 {
		X = U
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cp {
		X = U
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cq
	if cq != 0 {
		X = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	X = U
	goto e
a:
	cg = m.G1
	Fn4444(m, cg+66515, j, cg+2932)
	a = m.M
	U = 0
	V = h
	W = i
	goto w
x:
	h = 0
	i = c
	j = 403
	goto a
y:
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	h = cc
	i = cd
	j = ce
	goto a
f:
	if y == 0 {
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b8 {
		goto p
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	if C == 0 {
		h = z
		i = A
		j = B
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ca {
		h = z
		i = A
		j = B
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cb
	if cb != 0 {
		h = z
		i = A
		j = B
		goto a
	}
	cc = z
	cd = A
	ce = B
	cf = C
	goto y
z:
	b6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b6 {
		y = an
		z = ao
		A = ap
		B = aq
		C = ar
		goto f
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = b7
	if b7 != 0 {
		y = an
		z = ao
		A = ap
		B = aq
		C = ar
		goto f
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	y = an
	z = ao
	A = ap
	B = aq
	C = ar
	goto f
g:
	if T == 0 {
		y = O
		z = P
		A = Q
		B = R
		C = S
		goto f
	}
	an = O
	ao = P
	ap = Q
	aq = R
	ar = S
	as = T
	goto z
b:
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b4 {
		O = r
		P = t
		Q = u
		R = v
		S = w
		T = x
		goto g
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		O = r
		P = t
		Q = u
		R = v
		S = w
		T = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	O = r
	P = t
	Q = u
	R = v
	S = w
	T = x
	goto g
q:
	b2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b2 {
		goto A
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b3
	if b3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	aS = 0
	if ai == aS {
		O = ah
		P = aj
		Q = ak
		R = al
		S = aS
		T = am
		goto g
	}
	r = ah
	s = ai
	t = aj
	u = ak
	v = al
	w = aS
	x = am
	goto b
c:
	bd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cZ = m.G9
	c0 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[132])))
	if bd == cZ {
		goto U
	}
	c1 = m.G33
	if bd != c1 {
		goto V
	}
U:
	c2 = Fn4498(m, n, be)
	a = m.M
	e = c2
W:
	if e == 0 {
		goto x
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bf + 1
X:
	c4 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[133])))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bh == 0 {
		goto Y
	}
	c6 = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, d, bg)
	a = m.M
	E = c6
Z:
	if E != 0 {
		goto aa
	}
	aN = 0
	ah = aN
	ai = e
	N = e
	aj = aN
	ak = c
	al = 403
	am = aN
	goto q
ab:
	cU = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[134])))
	cV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cW = m.G26
	if cV == cW {
		D = ad
		goto ac
	}
	a9 = 0
	ba = Fn4486(m, ad, cU)
	a = m.M
	if ba == a9 {
		h = a9
		i = a7
		j = a6
		goto a
	}
	D = ba
ac:
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[135])))
	ae = m.Env.PyUnicode_Concat(m, cY, D)
	a = m.M
	if ae != 0 {
		goto ad
	}
	H = 0
	ah = H
	ai = H
	N = D
	aj = H
	ak = H
	al = 402
	am = H
	goto q
B:
	cR = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[131])))
	a8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < a8 {
		d = aJ
		n = aK
		c = aM
		I = aL
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = a8 + 1
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[131])))
	d = aJ
	n = aK
	c = cT
	I = aL
	goto c
h:
	cP = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ac = b + 104
	if G == cP {
		aJ = ab
		aK = aa
		aL = ac
		goto B
	}
	cQ = m.G1
	a6 = 402
	a7 = 0
	ad = m.Env.PyObject_Repr(m, G)
	a = m.M
	if ad != 0 {
		goto ab
	}
	h = 0
	i = a7
	j = a6
	goto a
r:
	switch l2 + -2 {
	case 0:
		aG = aA
		goto C
	case 1:
		goto ae
	default:
		goto P
	}
s:
	cA = m.G1
	cB = Fn4485(m, l3, l1+l2<<2, b+64, b+88, l2, aB, cA+66583)
	a = m.M
	if cB < 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aX != 0 {
		Y = aX
		goto af
	}
	cC = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aY {
		goto ag
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aY + 1
ag:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	Y = aZ
af:
	if 1 < uint32(l2) {
		G = Y
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if cE == 0 {
		cr = l2
		goto v
	}
	aF = l2 + 1
	if aF == 2 {
		G = Y
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b+88+aF<<2)))
	if cF == 0 {
		cr = aF
		goto v
	}
	G = Y
	goto h
t:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aW {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = aW + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	goto s
u:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aV {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = aV + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD
	goto t
O:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aU {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aU + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	goto u
C:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a1 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a1 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a2 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	if aG != 0 {
		G = aG
		goto h
	}
	cG = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < a3 {
		goto am
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = a3 + 1
am:
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aJ = cJ
	aK = cK
	aL = b + 104
	goto B
ae:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a0 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	aG = Z
	goto C
Q:
	a4 = F + 6849
	goto R
S:
	a5 = 2
	goto T
ad:
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		d = ab
		n = aa
		c = ae
		I = ac
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		d = ab
		n = aa
		c = ae
		I = ac
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d = ab
	n = aa
	c = ae
	I = ac
	goto c
V:
	c3 = m.Env.PyObject_GetItem(m, n, be)
	a = m.M
	e = c3
	goto W
Y:
	c7 = m.Env.PyObject_GetAttr(m, d, bg)
	a = m.M
	E = c7
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	J = m.Env.PyObject_VectorcallMethod(m, c9, b+100, int32(-2147483646), int32(0))
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if J == 0 {
		goto x
	}
	da = m.G5
	if J != da {
		goto ao
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[137])))
	dd = m.G5
	g = Fn4437(m, dc)
	a = m.M
	if g != 0 {
		goto ap
	}
	h = dd
	i = c
	j = 405
	goto a
aq:
	aR = 0
	b0 = 405
	b1 = m.G5
	if K == aR {
		an = o
		ao = b1
		ap = c
		aq = b0
		ar = aR
		as = p
		goto z
	}
	ah = o
	ai = aR
	N = K
	aj = b1
	ak = c
	al = b0
	am = p
	goto q
ao:
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bW + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	bX = m.Env.PyObject_VectorcallMethod(m, dD, b+100, int32(-2147483645), int32(0))
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto G
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if bX != 0 {
		U = bX
		V = J
		W = c
		goto w
	}
	h = J
	i = c
	j = 408
	goto a
ap:
	de = m.G5
	if c != de {
		f = c
		goto as
	}
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[139])))
	f = dg
as:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
at:
	dh = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[133])))
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bq == 0 {
		goto au
	}
	dj = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, d, bp)
	a = m.M
	k = dj
av:
	dl = m.G5
	af = 406
	aO = 0
	if k != 0 {
		goto aw
	}
	r = 0
	s = f
	t = dl
	u = c
	v = af
	w = aO
	x = g
	goto b
au:
	dk = m.Env.PyObject_GetAttr(m, d, bp)
	a = m.M
	k = dk
	goto av
aw:
	dm = m.G1
	ag = m.Env.PyObject_Repr(m, k)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[134])))
	do = m.G5
	if ag == 0 {
		r = k
		s = f
		t = do
		u = c
		v = af
		w = aO
		x = g
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dq = m.G26
	if dp == dq {
		l = ag
		goto ax
	}
	dr = m.G5
	br = Fn4486(m, ag, dn)
	a = m.M
	if br == 0 {
		r = k
		s = f
		t = dr
		u = c
		v = af
		w = aO
		x = g
		goto b
	}
	l = br
ax:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto H
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bu = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	bv = *(*int32)(unsafe.Add(a, uint32(l)+16))
	du = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dw = m.G5
	bw = 25
	bx = 31
	by = 2
	bz = 7
	o = Fn4523(m, b+64, 3, dv+du+37, bv<<(uint(bw)%32)>>(uint(bx)%32)+int32(uint32(bv)>>(uint(by)%32))&bz|(bu<<(uint(bw)%32)>>(uint(bx)%32)+int32(uint32(bu)>>(uint(by)%32))&bz))
	a = m.M
	if o == 0 {
		r = 0
		s = f
		t = dw
		u = c
		v = af
		w = l
		x = g
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto I
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	dx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dy = m.G27
	if dx == dy {
		goto ay
	}
	K = 0
	bI = -2147483647
	bJ = I
	p = g
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	bK = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dz
	q = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[142])))
	if q == 0 {
		goto aq
	}
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bL + 1
aA:
	L = m.Env.PyObject_Vectorcall(m, p, bJ, bI, q)
	a = m.M
	Fn4428(m, K)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bM {
		goto K
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bN
	if bN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto L
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto M
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	dA = m.G5
	if L != 0 {
		goto aB
	}
	h = dA
	i = c
	j = 405
	goto a
ay:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bE {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bE + 1
aC:
	bF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bF {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bF + 1
aD:
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	K = aQ
	bI = 2
	bJ = b + 100
	p = aP
	goto az
aB:
	Fn4495(m, L)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	dB = m.G5
	if !(bS <= 1073741823) {
		h = dB
		i = c
		j = 405
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bT
	bU = 405
	bV = m.G5
	if bT == 0 {
		cc = bV
		cd = c
		ce = bU
		cf = L
		goto y
	}
	h = bV
	i = c
	j = bU
	goto a
}
func Fn4536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, cz, b, aT, aB, aC, aU, aD, aV, aE, aW, cA, cB, aX, cC, aY int32
	var cD, aZ, Y, cE, aF, cF, Z, a0, aG, aH, a1, aI, a2, cG, a3, cH int32
	var cI, cJ, cK, F, cL, a4, a5, cM, cN, cO, G, cP, aa, ab, ac, cQ int32
	var a6, a7, ad, aJ, aK, aL, cR, aM, a8, cS, cT, cU, cV, cW, a9, ba int32
	var D, cX, cY, ae, H, bb, bc, d, n, c, I, bd, cZ, c0, be, c1 int32
	var c2, c3, e, bf, c4, bg, c5, bh, c6, c7, E, aN, c8, c9, J, bi int32
	var bj, bk, bl, bm, bn, da, db, dc, dd, g, de, df, dg, f, bo, dh int32
	var bp, di, bq, dj, dk, k, dl, af, aO, dm, ag, dn, do, dp, dq, dr int32
	var br, l, bs, bt, ds, dt, bu, bv, du, dv, dw, bw, bx, by, bz, o int32
	var bA, bB, bC, bD, dx, dy, aP, aQ, bE, bF, bG, bH, K, bI, bJ, p int32
	var bK, dz, q, bL, L, bM, bN, bO, bP, bQ, bR, dA, bS, dB, bT, bU int32
	var bV, bW, dC, dD, bX, bY, bZ, aR, b0, b1, ah, ai, N, aj, ak, al int32
	var am, b2, b3, aS, r, s, t, u, v, w, x, b4, b5, O, P, Q int32
	var R, S, T, an, ao, ap, aq, ar, as, b6, b7, y, z, A, B, C int32
	var b8, b9, ca, cb, cc, cd, ce, cf, h, i, j, cg, U, V, W, ch int32
	var ci, cj, ck, at, cl, cm, au, cn, co, av, cp, cq, cr, aw, dE, dF int32
	var dG, ax, cs, ct, ay, cu, cv, az, cw, cx, cy, X int32
	var dH, dI int64
	_, _, _ = cL, cO, dG
	aA = 0
	cz = m.G0
	b = cz - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aT = m.G1
	dH = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dI
	if l3 == aA {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto i
	}
	if aB == 0 {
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
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 66925
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 27185
	cL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Q
	}
	a4 = F + 6388
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	if l2 < 2 {
		goto S
	}
	a5 = 3
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	cM = m.G10
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, F+122245, b)
	a = m.M
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ay == 0 {
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cu {
		goto j
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cv
	if cv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if az == 0 {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cw {
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cx
	if cx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
k:
	cy = m.G1
	Fn4444(m, cy+66857, 410, cy+2932)
	a = m.M
	X = 0
e:
	m.G0 = b + 112
	return X
i:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax == 0 {
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cs {
		goto d
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ct
	if ct != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 66925
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 27185
	dE = m.G10
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, aw+122245, b+32)
	a = m.M
	goto i
w:
	if W == 0 {
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto l
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	if V == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
n:
	au = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if au == 0 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if av == 0 {
		X = U
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cp {
		X = U
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cq
	if cq != 0 {
		X = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	X = U
	goto e
a:
	cg = m.G1
	Fn4444(m, cg+66857, j, cg+2932)
	a = m.M
	U = 0
	V = h
	W = i
	goto w
x:
	h = 0
	i = c
	j = 414
	goto a
y:
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	h = cc
	i = cd
	j = ce
	goto a
f:
	if y == 0 {
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b8 {
		goto p
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	if C == 0 {
		h = z
		i = A
		j = B
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ca {
		h = z
		i = A
		j = B
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cb
	if cb != 0 {
		h = z
		i = A
		j = B
		goto a
	}
	cc = z
	cd = A
	ce = B
	cf = C
	goto y
z:
	b6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b6 {
		y = an
		z = ao
		A = ap
		B = aq
		C = ar
		goto f
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = b7
	if b7 != 0 {
		y = an
		z = ao
		A = ap
		B = aq
		C = ar
		goto f
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	y = an
	z = ao
	A = ap
	B = aq
	C = ar
	goto f
g:
	if T == 0 {
		y = O
		z = P
		A = Q
		B = R
		C = S
		goto f
	}
	an = O
	ao = P
	ap = Q
	aq = R
	ar = S
	as = T
	goto z
b:
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b4 {
		O = r
		P = t
		Q = u
		R = v
		S = w
		T = x
		goto g
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		O = r
		P = t
		Q = u
		R = v
		S = w
		T = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	O = r
	P = t
	Q = u
	R = v
	S = w
	T = x
	goto g
q:
	b2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b2 {
		goto A
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b3
	if b3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	aS = 0
	if ai == aS {
		O = ah
		P = aj
		Q = ak
		R = al
		S = aS
		T = am
		goto g
	}
	r = ah
	s = ai
	t = aj
	u = ak
	v = al
	w = aS
	x = am
	goto b
c:
	bd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cZ = m.G9
	c0 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[132])))
	if bd == cZ {
		goto U
	}
	c1 = m.G33
	if bd != c1 {
		goto V
	}
U:
	c2 = Fn4498(m, n, be)
	a = m.M
	e = c2
W:
	if e == 0 {
		goto x
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bf + 1
X:
	c4 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[133])))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bh == 0 {
		goto Y
	}
	c6 = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, d, bg)
	a = m.M
	E = c6
Z:
	if E != 0 {
		goto aa
	}
	aN = 0
	ah = aN
	ai = e
	N = e
	aj = aN
	ak = c
	al = 414
	am = aN
	goto q
ab:
	cU = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[134])))
	cV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cW = m.G26
	if cV == cW {
		D = ad
		goto ac
	}
	a9 = 0
	ba = Fn4486(m, ad, cU)
	a = m.M
	if ba == a9 {
		h = a9
		i = a7
		j = a6
		goto a
	}
	D = ba
ac:
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[144])))
	ae = m.Env.PyUnicode_Concat(m, cY, D)
	a = m.M
	if ae != 0 {
		goto ad
	}
	H = 0
	ah = H
	ai = H
	N = D
	aj = H
	ak = H
	al = 413
	am = H
	goto q
B:
	cR = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[143])))
	a8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < a8 {
		d = aJ
		n = aK
		c = aM
		I = aL
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = a8 + 1
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[143])))
	d = aJ
	n = aK
	c = cT
	I = aL
	goto c
h:
	cP = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ac = b + 104
	if G == cP {
		aJ = ab
		aK = aa
		aL = ac
		goto B
	}
	cQ = m.G1
	a6 = 413
	a7 = 0
	ad = m.Env.PyObject_Repr(m, G)
	a = m.M
	if ad != 0 {
		goto ab
	}
	h = 0
	i = a7
	j = a6
	goto a
r:
	switch l2 + -2 {
	case 0:
		aG = aA
		goto C
	case 1:
		goto ae
	default:
		goto P
	}
s:
	cA = m.G1
	cB = Fn4485(m, l3, l1+l2<<2, b+64, b+88, l2, aB, cA+66925)
	a = m.M
	if cB < 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aX != 0 {
		Y = aX
		goto af
	}
	cC = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aY {
		goto ag
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aY + 1
ag:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	Y = aZ
af:
	if 1 < uint32(l2) {
		G = Y
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if cE == 0 {
		cr = l2
		goto v
	}
	aF = l2 + 1
	if aF == 2 {
		G = Y
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b+88+aF<<2)))
	if cF == 0 {
		cr = aF
		goto v
	}
	G = Y
	goto h
t:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aW {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = aW + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	goto s
u:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aV {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = aV + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD
	goto t
O:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aU {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aU + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	goto u
C:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a1 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a1 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a2 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	if aG != 0 {
		G = aG
		goto h
	}
	cG = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < a3 {
		goto am
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = a3 + 1
am:
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aJ = cJ
	aK = cK
	aL = b + 104
	goto B
ae:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a0 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	aG = Z
	goto C
Q:
	a4 = F + 6849
	goto R
S:
	a5 = 2
	goto T
ad:
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		d = ab
		n = aa
		c = ae
		I = ac
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		d = ab
		n = aa
		c = ae
		I = ac
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d = ab
	n = aa
	c = ae
	I = ac
	goto c
V:
	c3 = m.Env.PyObject_GetItem(m, n, be)
	a = m.M
	e = c3
	goto W
Y:
	c7 = m.Env.PyObject_GetAttr(m, d, bg)
	a = m.M
	E = c7
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	J = m.Env.PyObject_VectorcallMethod(m, c9, b+100, int32(-2147483646), int32(0))
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if J == 0 {
		goto x
	}
	da = m.G5
	if J != da {
		goto ao
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[137])))
	dd = m.G5
	g = Fn4437(m, dc)
	a = m.M
	if g != 0 {
		goto ap
	}
	h = dd
	i = c
	j = 416
	goto a
aq:
	aR = 0
	b0 = 416
	b1 = m.G5
	if K == aR {
		an = o
		ao = b1
		ap = c
		aq = b0
		ar = aR
		as = p
		goto z
	}
	ah = o
	ai = aR
	N = K
	aj = b1
	ak = c
	al = b0
	am = p
	goto q
ao:
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bW + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	bX = m.Env.PyObject_VectorcallMethod(m, dD, b+100, int32(-2147483645), int32(0))
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto G
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if bX != 0 {
		U = bX
		V = J
		W = c
		goto w
	}
	h = J
	i = c
	j = 419
	goto a
ap:
	de = m.G5
	if c != de {
		f = c
		goto as
	}
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[139])))
	f = dg
as:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
at:
	dh = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[133])))
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bq == 0 {
		goto au
	}
	dj = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, d, bp)
	a = m.M
	k = dj
av:
	dl = m.G5
	af = 417
	aO = 0
	if k != 0 {
		goto aw
	}
	r = 0
	s = f
	t = dl
	u = c
	v = af
	w = aO
	x = g
	goto b
au:
	dk = m.Env.PyObject_GetAttr(m, d, bp)
	a = m.M
	k = dk
	goto av
aw:
	dm = m.G1
	ag = m.Env.PyObject_Repr(m, k)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[134])))
	do = m.G5
	if ag == 0 {
		r = k
		s = f
		t = do
		u = c
		v = af
		w = aO
		x = g
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dq = m.G26
	if dp == dq {
		l = ag
		goto ax
	}
	dr = m.G5
	br = Fn4486(m, ag, dn)
	a = m.M
	if br == 0 {
		r = k
		s = f
		t = dr
		u = c
		v = af
		w = aO
		x = g
		goto b
	}
	l = br
ax:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto H
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bu = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	bv = *(*int32)(unsafe.Add(a, uint32(l)+16))
	du = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dw = m.G5
	bw = 25
	bx = 31
	by = 2
	bz = 7
	o = Fn4523(m, b+64, 3, dv+du+37, bv<<(uint(bw)%32)>>(uint(bx)%32)+int32(uint32(bv)>>(uint(by)%32))&bz|(bu<<(uint(bw)%32)>>(uint(bx)%32)+int32(uint32(bu)>>(uint(by)%32))&bz))
	a = m.M
	if o == 0 {
		r = 0
		s = f
		t = dw
		u = c
		v = af
		w = l
		x = g
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto I
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	dx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dy = m.G27
	if dx == dy {
		goto ay
	}
	K = 0
	bI = -2147483647
	bJ = I
	p = g
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	bK = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dz
	q = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[142])))
	if q == 0 {
		goto aq
	}
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bL + 1
aA:
	L = m.Env.PyObject_Vectorcall(m, p, bJ, bI, q)
	a = m.M
	Fn4428(m, K)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bM {
		goto K
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bN
	if bN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto L
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto M
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	dA = m.G5
	if L != 0 {
		goto aB
	}
	h = dA
	i = c
	j = 416
	goto a
ay:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bE {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bE + 1
aC:
	bF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bF {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bF + 1
aD:
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	K = aQ
	bI = 2
	bJ = b + 100
	p = aP
	goto az
aB:
	Fn4495(m, L)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	dB = m.G5
	if !(bS <= 1073741823) {
		h = dB
		i = c
		j = 416
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bT
	bU = 416
	bV = m.G5
	if bT == 0 {
		cc = bV
		cd = c
		ce = bU
		cf = L
		goto y
	}
	h = bV
	i = c
	j = bU
	goto a
}
func Fn4542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, cB, b, aN, S, aO, am, aP, an, aQ, ao, aR, cC, cD, ap, aS int32
	var aq, aT, ar, aU, T, cE, cF, cG, cH, cI, aV, aW, as, at, cJ, au int32
	var av, A, B, cK, cL, cM, cN, aX, aY, f, H, aZ, cO, cP, a0, a1 int32
	var U, a2, cQ, a3, aw, a4, d, ax, a5, h, g, e, cR, cS, a6, cT int32
	var ay, a7, az, a8, a9, aA, aB, ba, bb, cU, cV, cW, bc, bd, be, bf int32
	var bg, c, I, bh, bi, cX, bj, cY, bk, cZ, c0, n, bl, bm, bn, bo int32
	var bp, c1, V, c2, W, c3, c4, i, bq, br, bs, bt, bu, bv, c5, c6 int32
	var c7, c8, k, bw, bx, by, bz, C, bA, c9, aC, X, da, db, dc, bB int32
	var j, dd, bC, de, bD, df, dg, o, dh, Y, di, dj, dk, bE, l, bF int32
	var bG, aD, dl, dm, dn, bH, do, dp, bI, bJ, bK, bL, bM, J, bN, bO int32
	var bP, bQ, bR, bS, bT, K, dq, dr, L, bU, bV, Z, bW, bX, ds, dt int32
	var p, bY, bZ, du, aE, b0, b1, b2, q, r, b3, b4, b5, b6, aa, ab int32
	var ac, ad, ae, aF, aG, aH, aI, aJ, aK, aL, s, t, u, v, w, D int32
	var x, y, z, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, N int32
	var O, P, cj, E, F, G, ck, cl, cm, cn, af, co, cp, ag, cq, cr int32
	var ah, cs, ct, Q, ai, dv, dw, dx, aj, cu, cv, ak, cw, cx, al, cy int32
	var cz, cA, R int32
	var dy, dz int64
	_, _ = cG, dx
	aM = 0
	cB = m.G0
	b = cB - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aN = m.G1
	dy = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dz
	if l3 == aM {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto c
	}
	if S == 0 {
		goto x
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 22499
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 27185
	cE = m.G10
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, T+122245, b)
	a = m.M
d:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ak == 0 {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cw {
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cx
	if cx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al == 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cy {
		goto l
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cz
	if cz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	cA = m.G1
	Fn4444(m, cA+22431, 494, cA+2932)
	a = m.M
	R = 0
e:
	m.G0 = b + 112
	return R
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aj == 0 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cu {
		goto d
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cv
	if cv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 22499
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 27185
	dv = m.G10
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, ai+122245, b+32)
	a = m.M
	goto c
V:
	Q = B + 2
	goto b
W:
	Q = B + 3
	goto b
X:
	Q = l2 + at
	goto b
f:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cO = m.G28
	if aZ == cO {
		goto Y
	}
	cP = m.G29
	if aZ != cP {
		goto Z
	}
Y:
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		a1 = 0
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a0 + 1
	a1 = 0
aa:
	a4 = 0
	d = H
	ax = a1
ab:
	a5 = 0
	h = a4
	g = a5
	e = a5
g:
	if ax != 0 {
		goto ac
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cS = m.G28
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cR != cS {
		goto ad
	}
	if a6 <= h {
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(cT+h<<2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if a7 < 1073741824 {
		a9 = a7
		aA = ay
		goto A
	}
	aB = ay
B:
	c = aB
	I = h + 1
ae:
	if g == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	cX = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[147])))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if bk == 0 {
		goto af
	}
	cZ = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, f, bj)
	a = m.M
	n = cZ
ag:
	bl = 499
	if n == 0 {
		b6 = bl
		goto C
	}
	bm = 0
	bn = m.Env.PySequence_Contains(m, n, c)
	a = m.M
	if bn < bm {
		b3 = n
		b4 = bl
		b5 = bm
		goto D
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	c1 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[147])))
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if bn != 1 {
		goto ah
	}
	if W == 0 {
		goto ai
	}
	c3 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, f, V)
	a = m.M
	i = c3
aj:
	bq = 0
	br = 503
	if i != 0 {
		goto ak
	}
	aF = 0
	aG = c
	aH = d
	aI = e
	aJ = br
	aK = bq
F:
	aL = 0
	s = aF
	t = aL
	u = aL
	v = aL
	w = aG
	D = aH
	x = aI
	y = aJ
	z = aK
n:
	b7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b7 {
		goto G
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b8
	if b8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	if s == 0 {
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto o
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if t == 0 {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cb {
		goto p
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cc
	if cc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	if u == 0 {
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cd {
		goto q
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ce
	if ce != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if v == 0 {
		goto r
	}
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cf {
		goto r
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cg
	if cg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	if z == 0 {
		N = w
		O = x
		P = y
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ch {
		N = w
		O = x
		P = y
		goto i
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ci
	if ci != 0 {
		N = w
		O = x
		P = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	N = w
	O = x
	P = y
i:
	cj = m.G1
	Fn4444(m, cj+22431, P, cj+2932)
	a = m.M
	E = 0
	F = N
	G = O
H:
	if F == 0 {
		goto s
	}
	ck = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ck {
		goto s
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cl
	if cl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	if G == 0 {
		goto t
	}
	cm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cm {
		goto t
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cn
	if cn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if af == 0 {
		goto u
	}
	co = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < co {
		goto u
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cp
	if cp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag == 0 {
		goto v
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cq {
		goto v
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cr
	if cr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
v:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ah == 0 {
		R = E
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cs {
		R = E
		goto e
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct
	if ct != 0 {
		R = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	R = E
	goto e
I:
	aV = 3
	aW = l2 & aV
	if aW == aV {
		av = l2
		goto al
	}
	as = b + 56 + l2<<2
	at = 0
am:
	cJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if cJ == 0 {
		goto X
	}
	au = at + 1
	if aW^au != 3 {
		as = as + 4
		at = au
		goto am
	}
	av = l2 + au
al:
	if uint32(l2) < 3 {
		goto f
	}
	A = b + 56 + av<<2
	B = av
an:
	cK = *(*int32)(unsafe.Add(a, uint32(A)))
	if cK == 0 {
		Q = B
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if cL != 0 {
		goto ao
	}
	Q = B + 1
	goto b
S:
	cH = m.G1
	cI = Fn4485(m, l3, aO, b+80, b+56, l2, S, cH+22499)
	a = m.M
	if cI < 0 {
		goto c
	}
	goto I
x:
	if l2 != 3 {
		goto U
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aU {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aU + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	goto f
y:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	cC = m.G1
	cD = Fn4485(m, l3, aO, b+80, b+56, l2, S, cC+22499)
	a = m.M
	if cD < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto I
z:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aQ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aQ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	goto y
T:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aP {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aP + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	goto z
ao:
	cM = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if cM == 0 {
		goto V
	}
	cN = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if cN == 0 {
		goto W
	}
	aX = B + 4
	if aX != 3 {
		A = A + 16
		B = aX
		goto an
	}
	goto f
j:
	aF = aa
	aG = ab
	aH = ac
	aI = ad
	aJ = ae
	aK = 0
	goto F
Z:
	U = m.Env.PyObject_GetIter(m, H)
	a = m.M
	if U == 0 {
		a2 = 0
		N = a2
		O = a2
		P = 498
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cQ)+112))
	if a3 != 0 {
		a4 = -1
		d = U
		ax = a3
		goto ab
	}
	aw = 0
	aa = aw
	ab = aw
	ac = U
	ad = aw
	ae = 498
	goto j
C:
	aa = 0
	ab = c
	ac = d
	ad = e
	ae = b6
	goto j
D:
	aF = b3
	aG = c
	aH = d
	aI = e
	aJ = b4
	aK = b5
	goto F
a:
	aa = q
	ab = c
	ac = d
	ad = k
	ae = r
	goto j
av:
	b2 = 0
	s = C
	t = b2
	u = j
	v = o
	w = c
	D = d
	x = k
	y = 507
	z = b2
	goto n
h:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	be = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bf {
		E = be
		F = g
		G = e
		goto H
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf + 1
	E = bg
	F = g
	G = e
	goto H
ac:
	ba = m.T0[ax].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ba != 0 {
		c = ba
		I = h
		goto ae
	}
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto h
	}
	cU = m.G18
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = Fn4501(m, bb, cV)
	a = m.M
	if cW != 0 {
		goto aw
	}
	aa = 0
	ab = g
	ac = d
	ad = e
	ae = 498
	goto j
A:
	*(*int32)(unsafe.Add(a, uint32(aA))) = a9 + 1
	aB = aA
	goto B
ad:
	if a6 <= h {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a8 {
		aB = az
		goto B
	}
	a9 = a8
	aA = az
	goto A
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
af:
	c0 = m.Env.PyObject_GetAttr(m, f, bj)
	a = m.M
	n = c0
	goto ag
K:
	goto av
ah:
	if W == 0 {
		goto ax
	}
	ds = m.T0[W].(func(*base.Module, int32, int32) int32)(m, f, V)
	a = m.M
	p = ds
ay:
	bY = 510
	if p == 0 {
		b6 = bY
		goto C
	}
	bZ = 0
	du = m.Env.PyObject_SetItem(m, p, c, aY)
	a = m.M
	if bZ <= du {
		goto az
	}
	aE = 0
	s = bZ
	t = p
	u = aE
	v = aE
	w = c
	D = d
	x = e
	y = bY
	z = aE
	goto n
ai:
	c4 = m.Env.PyObject_GetAttr(m, f, V)
	a = m.M
	i = c4
	goto aj
ak:
	bs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+52))
	bu = *(*int32)(unsafe.Add(a, uint32(bs)+56))
	if bu == 0 {
		goto L
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if bv == 0 {
		goto L
	}
	c5 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, i, c)
	a = m.M
	k = c5
M:
	if k == 0 {
		b3 = i
		b4 = br
		b5 = bq
		goto D
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	if e == 0 {
		goto w
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto w
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	C = 0
	bA = Fn4504(m, k, aY)
	a = m.M
	if C <= bA {
		goto aA
	}
	q = C
	r = 504
	goto a
L:
	if bt == 0 {
		goto aB
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if c6 != 0 {
		c7 = Fn4499(m, i, c)
		a = m.M
		k = c7
		goto M
	}
aB:
	c8 = Fn4500(m, i, c)
	a = m.M
	k = c8
	goto M
aA:
	if bA == 0 {
		h = I
		g = c
		e = k
		goto g
	}
	c9 = m.G1
	aC = 506
	X = m.Env.PyObject_Repr(m, c)
	a = m.M
	if X == 0 {
		q = C
		r = aC
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[134])))
	db = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dc = m.G26
	if db == dc {
		j = X
		goto aC
	}
	bB = Fn4486(m, X, da)
	a = m.M
	if bB == 0 {
		q = C
		r = aC
		goto a
	}
	j = bB
aC:
	dd = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[133])))
	de = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if bD == 0 {
		goto aD
	}
	df = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, f, bC)
	a = m.M
	o = df
aE:
	if o != 0 {
		goto aF
	}
	bN = 507
	bO = 0
aG:
	bP = 0
	s = C
	t = bP
	u = j
	v = bP
	w = c
	D = d
	x = k
	y = bN
	z = bO
	goto n
aD:
	dg = m.Env.PyObject_GetAttr(m, f, bC)
	a = m.M
	o = dg
	goto aE
aH:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto P
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	dq = m.G10
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	L = Fn4447(m, dr, b+76, -2147483647)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	Z = 505
	if L == 0 {
		q = K
		r = Z
		goto a
	}
	Fn4495(m, L)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bW {
		q = K
		r = Z
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bX
	if bX != 0 {
		q = K
		r = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	q = K
	r = Z
	goto a
aF:
	dh = m.G1
	Y = m.Env.PyObject_Repr(m, o)
	a = m.M
	if Y == 0 {
		goto K
	}
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[134])))
	dj = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dk = m.G26
	if dj == dk {
		l = Y
		goto aI
	}
	bE = Fn4486(m, Y, di)
	a = m.M
	if bE == 0 {
		goto K
	}
	l = bE
aI:
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bF {
		goto R
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	aD = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	bH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	do = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bJ = 25
	bK = 31
	bL = 2
	bM = 7
	J = Fn4523(m, b+80, 5, do+dp+52, bI<<(uint(bJ)%32)>>(uint(bK)%32)+int32(uint32(bI)>>(uint(bL)%32))&bM|(bH<<(uint(bJ)%32)>>(uint(bK)%32)+int32(uint32(bH)>>(uint(bL)%32))&bM))
	a = m.M
	if J != 0 {
		goto aH
	}
	bN = aC
	bO = l
	goto aG
ax:
	dt = m.Env.PyObject_GetAttr(m, f, V)
	a = m.M
	p = dt
	goto ay
az:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		h = I
		g = c
		goto g
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1
	if b1 != 0 {
		h = I
		g = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = I
	g = c
	goto g
}
func Fn5266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b4, b, au, b5, A, av, S, aw, T, ax, b6, b7, U, ay, V, az int32
	var B, b8, b9, ca, cb, cc, aA, W, X, aB, cd, aC, aD, Y, n, o int32
	var ce, cf, cg, ch, aE, Z, aF, ci, cj, ck, aG, cl, aa, cm, s, aH int32
	var aI, cn, co, cp, ab, cq, ac, cr, t, aJ, aK, cs, ct, cu, aL, e int32
	var cv, aM, cw, aN, cx, cy, ad, aO, aP, ae, cz, cA, af, u, aQ, aR int32
	var ag, ah, ai, aS, aT, g, C, D, cB, aU, aV, aW, aj, aX, aY, j int32
	var cC, aZ, cD, a0, cE, cF, c, a1, a2, a3, cG, E, cH, cI, cJ, a4 int32
	var cK, cL, k, ak, a5, a6, a7, a8, cM, al, cN, F, a9, ba, cO, cP int32
	var cQ, bb, cR, cS, am, an, bc, bd, be, bf, bg, v, p, bh, cT, G int32
	var bi, bj, bk, bl, ao, bm, bn, bo, bp, bq, br, bs, cU, ap, cV, w int32
	var bt, bu, cW, cX, cY, aq, H, cZ, bv, c0, bw, c1, c2, f, bx, ar int32
	var by, bz, c3, c4, as, at, bA, bB, bC, bD, x, bE, bF, q, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, I, J, K, L, bO, bP, h, l, i, bQ int32
	var bR, bS, bT, d, bU, r, N, bV, bW, O, bX, bY, y, P, c5, c6 int32
	var c7, Q, bZ, b0, R, b1, b2, b3, z int32
	var c8 int64
	_, _ = ca, c7
	b4 = m.G0
	b = b4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	au = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b5
	c8 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c8
	if l3 == 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto q
	}
	av = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto r
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 81686
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27185
	b8 = m.G10
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, B+122245, b)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b1 {
		goto i
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b2
	if b2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	b3 = m.G1
	Fn4944(m, b3+81635, 778, b3+3579)
	a = m.M
	z = 0
e:
	m.G0 = b + 80
	return z
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Q == 0 {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bZ {
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b0
	if b0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 81686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 27185
	c5 = m.G10
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, P+122245, b+32)
	a = m.M
	goto c
P:
	y = n + 2
	goto b
Q:
	y = n + 3
	goto b
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	ci = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+84))
	ck = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[153])))
	if cj < aF {
		goto R
	}
	cl = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[154])))
	cm = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aG, aa, cm)
	a = m.M
	if s == 0 {
		goto S
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aH + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	j = s
U:
	cC = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[155])))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a0 == 0 {
		goto V
	}
	cE = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, j, aZ)
	a = m.M
	c = cE
W:
	a1 = 780
	if c == 0 {
		I = a1
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto s
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	cG = m.G1
	E = m.Env.PyObject_Repr(m, Z)
	a = m.M
	if E != 0 {
		goto X
	}
	bM = 0
	bN = 781
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	h = bM
	l = c
	i = bN
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		goto t
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bR
	if bR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if h == 0 {
		d = i
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		d = i
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		d = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = i
a:
	bU = m.G1
	Fn4944(m, bU+81635, d, bU+3579)
	a = m.M
	r = 0
u:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if N == 0 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bW
	if bW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		z = r
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		z = r
		goto e
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bY
	if bY != 0 {
		z = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	z = r
	goto e
v:
	aA = (2 - l2) & 3
	if aA == 0 {
		Y = l2
		goto Z
	}
	W = l2
	X = b + 56 + l2<<2
	aB = aA
aa:
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	if cd == 0 {
		y = W
		goto b
	}
	aC = W + 1
	aD = aB + -1
	if aD != 0 {
		W = aC
		X = X + 4
		aB = aD
		goto aa
	}
	Y = aC
Z:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = Y
	o = b + 56 + Y<<2
ab:
	ce = *(*int32)(unsafe.Add(a, uint32(o)))
	if ce == 0 {
		y = n
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cf != 0 {
		goto ac
	}
	y = n + 1
	goto b
M:
	cb = m.G1
	cc = Fn5146(m, l3, av, b+64, b+56, l2, A, cb+81686)
	a = m.M
	if cc < 0 {
		goto c
	}
	goto v
q:
	if l2 != 2 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < az {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = az + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto f
r:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	b6 = m.G1
	b7 = Fn5146(m, l3, av, b+64, b+56, l2, A, b6+81686)
	a = m.M
	if b7 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
N:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aw {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aw + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto r
ac:
	cg = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cg == 0 {
		goto P
	}
	ch = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if ch == 0 {
		goto Q
	}
	aE = n + 4
	if aE != 2 {
		n = aE
		o = o + 16
		goto ab
	}
	goto f
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bO {
		goto l
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bP
	if bP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	if J == 0 {
		d = K
		goto a
	}
	h = 0
	l = J
	i = K
	goto h
R:
	cq = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[156])))
	cr = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, aG, ac, cr)
	a = m.M
	if t == 0 {
		goto ah
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		e = t
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ + 1
	e = t
w:
	cv = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[157])))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aN == 0 {
		goto ai
	}
	cx = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	ad = cx
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	if ad != 0 {
		goto ak
	}
	h = 0
	l = e
	i = 788
	goto h
S:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto x
	}
	cn = m.G13
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aI, co)
	a = m.M
	if cp != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	d = 780
	goto a
x:
	ab = Fn4947(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	if ab != 0 {
		j = ab
		goto U
	}
	d = 780
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
y:
	J = 0
	K = 788
	goto k
ah:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto am
	}
	cs = m.G13
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aK, ct)
	a = m.M
	if cu == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aL = Fn4947(m, ac)
	a = m.M
	if aL == 0 {
		goto y
	}
	e = aL
	goto w
ai:
	cy = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	ad = cy
	goto aj
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cz = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cA = m.G27
	if cz == cA {
		goto an
	}
	g = 0
	C = -2147483647
	D = b + 68
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	cB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aU = Fn4931(m, cB, D, C)
	a = m.M
	if g == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if aU != 0 {
		r = aU
		goto u
	}
	d = 788
	goto a
an:
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	u = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ + 1
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
ap:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	ah = 2
	ai = b + 64
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aS {
		g = u
		C = ah
		D = ai
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aT
	if aT != 0 {
		g = u
		C = ah
		D = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	g = u
	C = ah
	D = ai
	goto m
V:
	cF = m.Env.PyObject_GetAttr(m, j, aZ)
	a = m.M
	c = cF
	goto W
g:
	J = 0
	K = I
	goto k
X:
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[158])))
	cI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cJ = m.G26
	if cI != cJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
ar:
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[159])))
	k = Fn5268(m, b+76, cL)
	a = m.M
	if k != 0 {
		goto as
	}
	J = c
	K = 781
	goto k
aq:
	a4 = Fn5267(m, E, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	if a4 != 0 {
		goto ar
	}
	h = 0
	l = c
	i = 781
	goto h
as:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
B:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a7
	a8 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[153])))
	al = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[160])))
	cN = *(*int32)(unsafe.Add(a, uint32(al)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cM, al, cN)
	a = m.M
	if F == a7 {
		goto at
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a9 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
av:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = m.G27
	if cR == cS {
		goto aw
	}
	bg = b + 68
	v = c
	p = 0
	bh = -2147483646
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	cT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cT
	G = Fn4931(m, v, bg, bh)
	a = m.M
	if p == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bm {
		goto D
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bn
	if bn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	if G == 0 {
		I = a1
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	bs = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[153])))
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[156])))
	cV = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cU, ap, cV)
	a = m.M
	if w == 0 {
		goto ay
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bt {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bt + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	H = w
aA:
	cZ = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[161])))
	c0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if bw == 0 {
		goto aB
	}
	c1 = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, H, bv)
	a = m.M
	f = c1
aC:
	bx = 787
	if f == 0 {
		I = bx
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	by = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c4 = m.G27
	if c3 == c4 {
		goto aD
	}
	x = f
	bE = -2147483648
	bF = b + 68
	q = 0
aE:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	bH = Fn4931(m, x, bF, bE)
	a = m.M
	if q == bG {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	if bH == 0 {
		I = bx
		goto g
	}
	r = bH
	goto u
at:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto I
	}
	cO = m.G13
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_GivenExceptionMatches(m, ba, cP)
	a = m.M
	if cQ != 0 {
		goto aF
	}
	bM = k
	bN = 785
	goto Y
I:
	bb = Fn4947(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	if bb != 0 {
		goto av
	}
	h = k
	l = c
	i = 785
	goto h
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aw:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bc + 1
aG:
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bd {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bd + 1
aH:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bg = b + 64
	v = am
	p = an
	bh = 3
	goto ax
ay:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto K
	}
	cW = m.G13
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, bu, cX)
	a = m.M
	if cY != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	d = 787
	goto a
K:
	aq = Fn4947(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	if aq != 0 {
		H = aq
		goto aA
	}
	d = 787
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aB:
	c2 = m.Env.PyObject_GetAttr(m, H, bv)
	a = m.M
	f = c2
	goto aC
aD:
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bA {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bA + 1
aJ:
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bB {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bB + 1
aK:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	x = as
	bE = 1
	bF = b + 64
	q = at
	goto aE
}
func Fn5361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, b, aA, cl, Q, aB, ae, aC, af, aD, cm, cn, ag, aE, ah, aF int32
	var R, co, cp, cq, cr, cs, aG, ai, aj, aH, ct, aI, aJ, ak, n, o int32
	var cu, cv, cw, cx, aK, aL, cy, d, cz, al, cA, t, aM, aN, cB, cC int32
	var cD, aO, f, cE, cF, am, an, aP, aQ, aR, aS, u, aT, p, aU, aV int32
	var v, aW, aX, aY, aZ, a0, cG, cH, l, a1, cI, cJ, q, a2, a3, a4 int32
	var a5, e, S, a6, a7, cK, cL, g, c, a8, a9, ba, cM, cN, bb, ao int32
	var bc, bd, be, bf, ap, bg, bh, cO, cP, cQ, T, bi, bj, bk, bl, bm int32
	var cR, cS, cT, aq, bn, bo, cU, ar, as, w, bp, i, cV, j, bq, br int32
	var bs, cW, bt, cX, at, cY, x, bu, bv, cZ, c0, c1, bw, h, c2, c3 int32
	var au, av, bx, by, bz, bA, y, r, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, aw, bK, c4, c5, bL, ax, z, bM, bN, bO, bP, s, ay, az, bQ int32
	var bR, bS, A, B, C, D, E, F, bT, bU, G, H, bV, bW, bX, bY int32
	var bZ, U, V, W, X, Y, b0, I, J, K, L, N, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, k, Z, cb, cc, aa, cd, ce, O, ab, c6 int32
	var c7, c8, ac, cf, cg, ad, ch, ci, cj, P int32
	var c9 int64
	_, _, _ = cq, cT, c8
	ck = m.G0
	b = ck - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aA = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cl
	c9 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c9
	if l3 == 0 {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto d
	}
	if Q == 0 {
		goto u
	}
	aB = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto v
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 83972
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R + 27185
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, R+122245, b+16)
	a = m.M
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ch {
		goto j
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ci
	if ci != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
j:
	cj = m.G1
	Fn4944(m, cj+83921, 2328, cj+3579)
	a = m.M
	P = 0
f:
	m.G0 = b + 96
	return P
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cf {
		goto e
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cg
	if cg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab + 83972
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab + 27185
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, ab+122245, b+48)
	a = m.M
	goto d
S:
	O = n + 2
	goto a
T:
	O = n + 3
	goto a
g:
	aL = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cz = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[153])))
	al = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[164])))
	cA = *(*int32)(unsafe.Add(a, uint32(al)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cz, al, cA)
	a = m.M
	if t == 0 {
		goto U
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		f = t
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aM + 1
	f = t
w:
	cE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cF = m.G27
	if cE == cF {
		goto V
	}
	u = f
	aT = b + 84
	p = 0
	aU = -2147483648
W:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	v = Fn4931(m, u, aT, aU)
	a = m.M
	if p == aV {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	if v == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a0 + 1
X:
	cG = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	cH = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[165])))
	if l == 0 {
		goto Y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a1 + 1
Z:
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[166])))
	q = m.Env.PyObject_VectorcallMethod(m, cJ, b+80, int32(-2147483646), l)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if q == 0 {
		goto A
	}
	e = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if e != 0 {
		goto aa
	}
	S = 0
	A = S
	B = S
	C = q
	D = S
	E = 2331
	F = S
B:
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	if bT <= 1073741823 {
		goto ab
	}
	U = A
	V = B
	W = D
	X = E
	Y = F
m:
	b0 = m.G1
	Fn4944(m, b0+83921, X, b0+3579)
	a = m.M
	I = U
	J = V
	K = W
	L = 0
	N = Y
ac:
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b1 {
		goto C
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b2
	if b2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if N == 0 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	if I == 0 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	if K == 0 {
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b7 {
		goto p
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b8
	if b8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	if J == 0 {
		k = L
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b9 {
		k = L
		goto h
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ca
	if ca != 0 {
		k = L
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	k = L
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z == 0 {
		goto q
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cb {
		goto q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cc
	if cc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == 0 {
		P = k
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		P = k
		goto f
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce
	if ce != 0 {
		P = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	P = k
	goto f
D:
	aG = (2 - l2) & 3
	if aG == 0 {
		ak = l2
		goto ad
	}
	ai = l2
	aj = b + 72 + l2<<2
	aH = aG
ae:
	ct = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ct == 0 {
		O = ai
		goto a
	}
	aI = ai + 1
	aJ = aH + -1
	if aJ != 0 {
		ai = aI
		aj = aj + 4
		aH = aJ
		goto ae
	}
	ak = aI
ad:
	if uint32(l2+1) < 3 {
		goto g
	}
	n = ak
	o = b + 72 + ak<<2
af:
	cu = *(*int32)(unsafe.Add(a, uint32(o)))
	if cu == 0 {
		O = n
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cv != 0 {
		goto ag
	}
	O = n + 1
	goto a
P:
	cr = m.G1
	cs = Fn5146(m, l3, aB, b+80, b+72, l2, Q, cr+83972)
	a = m.M
	if cs < 0 {
		goto d
	}
	goto D
u:
	if l2 != 2 {
		goto R
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aF {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aF + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	goto g
v:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aD + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	cm = m.G1
	cn = Fn5146(m, l3, aB, b+80, b+72, l2, Q, cm+83972)
	a = m.M
	if cn < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto D
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aC {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aC + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	goto v
ag:
	cw = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cw == 0 {
		goto S
	}
	cx = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cx == 0 {
		goto T
	}
	aK = n + 4
	if aK != 2 {
		n = aK
		o = o + 16
		goto af
	}
	goto g
E:
	U = bW
	V = 0
	W = bX
	X = bY
	Y = bZ
	goto m
b:
	bV = 0
	bW = bV
	bX = bV
	bY = G
	bZ = H
	goto E
A:
	G = 2331
	H = 0
	goto b
r:
	A = c
	B = j
	C = c
	D = i
	E = 2340
	F = g
	goto B
l:
	bS = m.G1
	Fn4944(m, bS+83921, 2330, bS+3579)
	a = m.M
	k = 0
	goto h
U:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto al
	}
	cB = m.G13
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aN, cC)
	a = m.M
	if cD == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aO = Fn4947(m, al)
	a = m.M
	if aO == 0 {
		goto l
	}
	f = aO
	goto w
V:
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aP {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aP + 1
am:
	aQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aQ + 1
an:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto F
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	u = am
	aT = b + 80
	p = an
	aU = 1
	goto W
i:
	ay = 2331
	az = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bQ {
		G = ay
		H = az
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bR
	if bR != 0 {
		G = ay
		H = az
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	G = ay
	H = az
	goto b
Y:
	s = d
	goto i
aa:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a6 {
		goto G
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a7
	if a7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	cK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+112))
	g = m.T0[cL].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if g == 0 {
		goto ao
	}
	c = m.Env.PySequence_List(m, e)
	a = m.M
	if c == 0 {
		goto ap
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bb = 0
	ao = m.Env.PyObject_VectorcallMethod(m, cN, b+80, int32(-2147483645), bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto I
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if ao != 0 {
		goto ar
	}
	bW = c
	bX = bb
	bY = 2335
	bZ = g
	goto E
ap:
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		s = e
		goto i
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		s = e
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = e
	goto i
ar:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		bo = aq
		goto as
	}
	bn = aq + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	bo = bn
as:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= cU {
		goto at
	}
	bL = 0
	ax = bo
	z = ao
au:
	if 1073741823 < ax {
		goto J
	}
	bM = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bN + 1
av:
	I = c
	J = bL
	K = z
	L = z
	N = g
	goto ac
ao:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto K
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	ap = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	if bg == 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if bh == 0 {
		goto c
	}
	cO = m.G18
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = Fn4968(m, bh, cP)
	a = m.M
	if cQ == 0 {
		goto A
	}
	T = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+88)) = bi
	if T == bi {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bj {
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bk
	if bk != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
c:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm + 27185
	cR = m.G17
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, bm+52540, b)
	a = m.M
	G = 2331
	H = bl
	goto b
at:
	ar = 0
	as = ar
	w = ar
	bp = ar
	i = ao
aw:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(cV+as)))
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bq + 1
ax:
	if w == 0 {
		goto s
	}
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		goto s
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	cW = m.Env.PyObject_IsInstance(m, j, v)
	a = m.M
	switch cW + 1 {
	case 0:
		A = c
		B = j
		C = c
		D = i
		E = 2339
		F = g
		goto B
	case 1:
		aw = i
		goto ay
	default:
	}
	bt = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[153])))
	at = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[168])))
	cY = *(*int32)(unsafe.Add(a, uint32(at)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cX, at, cY)
	a = m.M
	if x == 0 {
		goto az
	}
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bu {
		h = x
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bu + 1
	h = x
L:
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c3 = m.G27
	if c2 == c3 {
		goto aA
	}
	y = h
	r = 0
	bB = -2147483646
	bC = b + 84
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	bD = Fn4931(m, y, bC, bB)
	a = m.M
	if r == 0 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bE {
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bF
	if bF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	if bD == 0 {
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	aw = bD
ay:
	bK = bp + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bK < c4 {
		as = as + 4
		w = j
		bp = bK
		i = aw
		goto aw
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	bL = j
	ax = c5
	z = aw
	goto au
az:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto aC
	}
	cZ = m.G13
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, bv, c0)
	a = m.M
	if c1 == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	bw = Fn4947(m, at)
	a = m.M
	if bw == 0 {
		goto r
	}
	h = bw
	goto L
aA:
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bx {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bx + 1
aD:
	by = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < by {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = by + 1
aE:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto O
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	y = au
	r = av
	bB = 3
	bC = b + 80
	goto aB
ab:
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bU
	if bU != 0 {
		U = A
		V = B
		W = D
		X = E
		Y = F
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	U = A
	V = B
	W = D
	X = E
	Y = F
	goto m
}
func Fn5371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, bP, b, bQ, V, W, aq, bR, bS, r, H, bT, bU, bV, I, ar int32
	var J, bW, c, B, K, bX, bY, bZ, as, at, b0, au, b1, f, b2, b3 int32
	var b4, X, Y, av, aw, ax, ay, az, C, v, aA, b5, aB, aC, aD, aE int32
	var aF, b6, L, aG, b7, n, b8, b9, Z, aa, aH, aI, aJ, aK, aL, D int32
	var w, aM, g, aN, aO, aP, aQ, ca, h, aR, aS, aT, cb, cc, cd, aU int32
	var aV, ce, cf, cg, ch, s, aW, ci, cj, o, aX, aY, aZ, a0, a1, a2 int32
	var ck, p, a3, a4, a5, cl, cm, cn, co, cp, a6, N, a7, a8, a9, ba int32
	var d, bb, cq, ab, cr, E, bc, bd, cs, ct, cu, be, i, cv, bf, cw int32
	var cx, cy, cz, cA, ac, ad, bg, bh, bi, bj, bk, F, x, bl, cB, e int32
	var bm, bn, bo, bp, cC, cD, q, cE, cF, bq, O, br, cG, cH, cI, cJ int32
	var P, bs, bt, bu, bv, y, z, A, ae, bw, bx, by, cK, cL, cM, af int32
	var bz, Q, bA, bB, bC, ag, bD, ah, ai, aj, ak, cN, cO, cP, cQ, j int32
	var k, l, bE, al, bF, cR, am, R, an, S, bG, t, T, bH, bI, bJ int32
	var bK, bL, cS, cT, cU, cV, ao, bM, u, U, bN, bO, G int32
	var cW int64
	_, _, _, _, _, _, _, _, _ = bV, bZ, cd, cg, cn, cy, cM, cQ, cV
	ap = 0
	bP = m.G0
	b = bP - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ap
	bQ = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cW
	if l3 == ap {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto b
	}
	if V == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K + 41781
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K + 122704
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, K+122245, b+112)
	a = m.M
b:
	bJ = m.G1
	Fn4944(m, bJ+41704, 2531, bJ+3579)
	a = m.M
	G = 0
d:
	m.G0 = b + 192
	return G
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if U == 0 {
		G = u
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		G = u
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bO
	if bO != 0 {
		G = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	G = u
	goto d
i:
	bM = m.G1
	Fn4944(m, bM+41704, ao, bM+3579)
	a = m.M
	u = 0
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = bK
	cS = m.G1
	cT = m.G11
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, cS+61685, b)
	a = m.M
	ao = bL
	goto i
L:
	b0 = m.G5
	if B == b0 {
		goto M
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < au {
		f = B
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = au + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = b1
N:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if b2 == 0 {
		goto O
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b4 = m.G27
	if b3 == b4 {
		goto P
	}
	az = b + 180
	C = f
	v = 0
	aA = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = v
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b5
	aB = Fn4931(m, C, az, aA)
	a = m.M
	if v == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	if aB != 0 {
		d = aB
		goto f
	}
	ao = 2533
	goto i
R:
	if r == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
k:
	bW = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B != 0 {
		goto L
	}
	bK = bW + 74782
	bL = 2532
	goto s
q:
	if l2 != 1 {
		goto K
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ar {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ar + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = I
	J = I
	goto k
r:
	bR = m.G1
	bS = Fn5146(m, l3, l1+l2<<2, b+176, b+172, l2, V, bR+41781)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bS < 0 {
		goto R
	}
	if l2 != 0 {
		J = r
		goto k
	}
	if r != 0 {
		J = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H + 41781
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = H + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H + 122704
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, H+122245, b+144)
	a = m.M
	goto b
J:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = W
	goto r
g:
	if t == 0 {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = T
	goto e
u:
	if 1073741823 < an {
		t = R
		T = S
		goto g
	}
	bG = an + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bG
	if bG != 0 {
		t = R
		T = S
		goto g
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	t = R
	T = S
	goto g
v:
	cR = *(*int32)(unsafe.Add(a, uint32(al)))
	am = al
	R = bF
	an = cR
	S = 0
	goto u
a:
	bE = m.G1
	Fn4944(m, bE+41704, l, bE+3579)
	a = m.M
	al = j
	bF = k
	goto v
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	cN = m.G1
	cO = m.G11
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, cN+61685, b+16)
	a = m.M
	j = ah
	k = ai
	l = aj
	goto a
n:
	j = d
	k = 0
	l = 2543
	goto a
U:
	bD = m.G1
	Fn4944(m, bD+41704, 2533, bD+3579)
	a = m.M
	u = 0
	goto e
w:
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bA {
		goto x
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bB
	if bB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	bC = m.G1
	Fn4944(m, bC+41704, bz, bC+3579)
	a = m.M
	ag = 0
	if af == ag {
		u = ag
		goto e
	}
	al = af
	bF = ag
	goto v
O:
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = by + 77163
	cK = m.G11
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, by+61685, b+96)
	a = m.M
	if f == 0 {
		goto U
	}
	af = 0
	bz = 2533
	Q = f
	goto w
h:
	ae = 0
	bw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bw {
		j = y
		k = ae
		l = z
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bx
	if bx != 0 {
		j = y
		k = ae
		l = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	j = y
	k = ae
	l = z
	goto a
V:
	y = g
	z = 2536
	A = h
	goto h
f:
	bb = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[153])))
	ab = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[173])))
	cr = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cq, ab, cr)
	a = m.M
	if E == 0 {
		goto W
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		i = E
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bc + 1
	i = E
y:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cv != 0 {
		goto X
	}
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf + 48097
	cw = m.G11
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, bf+61685, b+80)
	a = m.M
	y = d
	z = 2543
	A = i
	goto h
M:
	b6 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if L != 0 {
		goto Y
	}
	bK = b6 + 77163
	bL = 2535
	goto s
P:
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aw + 1
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	az = b + 176
	C = X
	v = Y
	aA = 3
	goto Q
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aG {
		n = L
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aG + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n = b7
ab:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b9 = m.G27
	if b8 == b9 {
		goto ac
	}
	aL = b + 180
	D = n
	w = 0
	aM = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = w
	g = Fn4931(m, D, aL, aM)
	a = m.M
	if w == 0 {
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto o
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if g != 0 {
		goto ae
	}
	ao = 2535
	goto i
ac:
	Z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aH + 1
af:
	aI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aI + 1
ag:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	aL = b + 176
	D = Z
	w = aa
	aM = 2
	goto ad
ae:
	ca = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if h == 0 {
		ah = g
		ai = 0
		aj = 2536
		ak = ca + 56383
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aR + 1
ah:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aS == 0 {
		aT = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT + 48097
		cb = m.G11
		cc = *(*int32)(unsafe.Add(a, uint32(cb)))
		cd = m.Env.PyErr_Format(m, cc, aT+61685, b+32)
		a = m.M
		y = g
		z = 2538
		A = h
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aU == 0 {
		aV = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV + 23202
		ce = m.G11
		cf = *(*int32)(unsafe.Add(a, uint32(ce)))
		cg = m.Env.PyErr_Format(m, cf, aV+61685, b+48)
		a = m.M
		y = g
		z = 2539
		A = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	ch = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[170])))
	if s == 0 {
		goto V
	}
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aW + 1
ai:
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[171])))
	o = m.Env.PyObject_VectorcallMethod(m, cj, b+176, int32(-2147483645), s)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	if o == 0 {
		j = g
		k = 0
		l = 2536
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	ck = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if p == 0 {
		ah = o
		ai = 0
		aj = 2541
		ak = ck + 56383
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a3 + 1
aj:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4 == 0 {
		a5 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5 + 48097
		cl = m.G11
		cm = *(*int32)(unsafe.Add(a, uint32(cl)))
		cn = m.Env.PyErr_Format(m, cm, a5+61685, b+64)
		a = m.M
		af = o
		bz = 2541
		Q = p
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = o
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = p
	a6 = 0
	N = m.Env.PyObject_VectorcallMethod(m, cp, b+176, int32(-2147483645), a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if N == 0 {
		j = o
		k = a6
		l = 2541
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		d = N
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		d = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = N
	goto f
W:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto ak
	}
	cs = m.G13
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, bd, ct)
	a = m.M
	if cu == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	be = Fn4947(m, ab)
	a = m.M
	if be == 0 {
		goto n
	}
	i = be
	goto y
X:
	cz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cA = m.G27
	if cz == cA {
		goto al
	}
	bk = b + 180
	F = i
	x = 0
	bl = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = x
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cB
	e = Fn4931(m, F, bk, bl)
	a = m.M
	if x == 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	if e == 0 {
		goto n
	}
	cC = m.G5
	if e == cC {
		goto c
	}
	cD = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q != 0 {
		goto an
	}
	ah = d
	ai = e
	aj = 2545
	ak = cD + 19146
	goto m
al:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bg {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bg + 1
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bh {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bh + 1
ap:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bk = b + 176
	F = ac
	x = ad
	bl = 2
	goto am
c:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if bu <= 1073741823 {
		goto aq
	}
	t = e
	T = d
	goto g
an:
	cE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cF = m.G28
	if cE != cF {
		goto ar
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)+16))
	O = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bq <= O {
		goto I
	}
	if O <= bq>>1 {
		goto I
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = br + 1
as:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = O + 1
	cG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(cG+O<<2))) = e
	goto c
ar:
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = q
	P = m.Env.PyObject_VectorcallMethod(m, cJ, b+176, int32(-2147483646), int32(0))
	a = m.M
	if P != 0 {
		goto at
	}
	j = d
	k = e
	l = 2545
	goto a
I:
	cH = m.Env.PyList_Append(m, q, e)
	a = m.M
	if 0 <= cH {
		goto c
	}
	j = d
	k = e
	l = 2545
	goto a
at:
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bs {
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bt
	if bt != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
aq:
	bv = bu + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	am = d
	R = e
	an = bv
	S = d
	goto u
}
func Fn6706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b3, b, aq, J, ar, V, as, W, at, X, au, Y, b4, b5, Z int32
	var av, aa, aw, ab, ax, K, b6, b7, b8, ac, b9, ca, ay, az, ad, ae int32
	var cb, af, ag, r, s, cc, cd, ce, cf, aA, cg, ch, t, aB, aC, ci int32
	var ah, cj, A, aD, aE, ck, cl, cm, aF, g, cn, aG, co, aH, cp, cq int32
	var c, aI, aJ, aK, aL, cr, aM, cs, aN, ct, cu, h, cv, aO, cw, aP int32
	var cx, cy, k, aQ, aR, aS, cz, L, cA, cB, cC, aT, i, aU, aV, aW int32
	var cD, cE, cF, aX, l, aY, aZ, a0, cG, ai, cH, B, a1, a2, cI, cJ int32
	var cK, a3, n, cL, cM, aj, ak, a4, a5, a6, a7, u, e, a8, a9, ba int32
	var cN, o, bb, N, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var cO, bo, cP, bp, cQ, cR, d, al, bq, cS, cT, j, br, am, bs, bt int32
	var bu, cU, cV, an, ao, bv, bw, bx, by, bz, v, C, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, w, D, E, F, bJ, bK, x, y, z, bL, bM int32
	var p, q, bN, bO, f, bP, G, O, bQ, bR, P, bS, bT, Q, bU, bV int32
	var H, R, cW, cX, cY, S, bW, bX, T, bY, bZ, U, b0, b1, b2, I int32
	var cZ, c0 int64
	_, _ = b8, cY
	ap = 0
	b3 = m.G0
	b = b3 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aq = m.G1
	cZ = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c0
	if l3 == ap {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto c
	}
	if J == 0 {
		goto s
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto N
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 92794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27185
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, K+122245, b)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bY {
		goto h
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bZ
	if bZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b0 {
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b1
	if b1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	b2 = m.G1
	Fn6592(m, b2+92576, 425, b2+1845)
	a = m.M
	I = 0
e:
	m.G0 = b + 112
	return I
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto d
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bX
	if bX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 92794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 27185
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, R+122245, b+32)
	a = m.M
	goto c
Q:
	H = s + 2
	goto b
R:
	H = s + 3
	goto b
S:
	H = l2 + ae
	goto b
f:
	cg = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cg == aB {
		goto g
	}
	aC = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[177])))
	ah = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[178])))
	cj = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ci, ah, cj)
	a = m.M
	if A == 0 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		g = A
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aD + 1
	g = A
v:
	cn = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[179])))
	co = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aH == 0 {
		goto U
	}
	cp = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, g, aG)
	a = m.M
	c = cp
V:
	aI = 427
	if c != 0 {
		goto W
	}
	aJ = 0
	w = g
	D = aJ
	E = aI
	F = aJ
j:
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bJ {
		goto w
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bK
	if bK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if D == 0 {
		p = E
		q = F
		goto k
	}
	x = D
	y = E
	z = F
l:
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		p = y
		q = z
		goto k
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bM
	if bM != 0 {
		p = y
		q = z
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = y
	q = z
k:
	if q == 0 {
		f = p
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		f = p
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		f = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = p
a:
	bP = m.G1
	Fn6592(m, bP+92576, f, bP+1845)
	a = m.M
	G = 0
X:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		goto n
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		I = G
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bU {
		I = G
		goto e
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bV
	if bV != 0 {
		I = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	I = G
	goto e
x:
	ay = 3
	az = l2 & ay
	if az == ay {
		ag = l2
		goto Y
	}
	ad = b + 64 + l2<<2
	ae = 0
Z:
	cb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cb == 0 {
		goto S
	}
	af = ae + 1
	if az^af != 3 {
		ad = ad + 4
		ae = af
		goto Z
	}
	ag = l2 + af
Y:
	if uint32(l2) < 3 {
		goto f
	}
	r = b + 64 + ag<<2
	s = ag
aa:
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if cc == 0 {
		H = s
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cd != 0 {
		goto ab
	}
	H = s + 1
	goto b
N:
	ac = 0
	b9 = m.G1
	ca = Fn6643(m, l3, ar, b+80, ac, b+64, l2, J, b9+92794, ac)
	a = m.M
	if ca < ac {
		goto c
	}
	goto x
s:
	if l2 != 3 {
		goto P
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ax + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	goto f
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	Y = 0
	b4 = m.G1
	b5 = Fn6643(m, l3, ar, b+80, Y, b+64, l2, J, b4+92794, Y)
	a = m.M
	if b5 < Y {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto x
u:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto t
O:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < as {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	goto u
ab:
	ce = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if ce == 0 {
		goto Q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cf == 0 {
		goto R
	}
	aA = s + 4
	if aA != 3 {
		r = r + 16
		s = aA
		goto aa
	}
	goto f
y:
	x = c
	y = 428
	z = k
	goto l
z:
	x = c
	y = 430
	z = l
	goto l
ai:
	if e == 0 {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto o
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	w = n
	D = u
	E = aI
	F = l
	goto j
g:
	cO = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[180])))
	cP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if bp == 0 {
		goto aj
	}
	cQ = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, t, bo)
	a = m.M
	d = cQ
ak:
	al = 433
	if d == 0 {
		f = al
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bq + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	j = m.Env.PyObject_VectorcallMethod(m, cT, b+80, int32(-2147483645), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto p
	}
	am = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		bt = am
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs
am:
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if j == 0 {
		f = al
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cV = m.G27
	if cU == cV {
		goto an
	}
	bz = b + 84
	v = 0
	C = j
	bA = -2147483648
ao:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	bC = Fn6585(m, C, bz, bA)
	a = m.M
	if v == bB {
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bF {
		goto A
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bG
	if bG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	if bC == 0 {
		f = al
		goto a
	}
	G = bC
	goto X
T:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto B
	}
	ck = m.G13
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, aE, cl)
	a = m.M
	if cm != 0 {
		goto ap
	}
	f = 427
	goto a
B:
	aF = Fn6594(m, ah)
	a = m.M
	if aF != 0 {
		g = aF
		goto v
	}
	f = 427
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
U:
	cq = m.Env.PyObject_GetAttr(m, g, aG)
	a = m.M
	c = cq
	goto V
W:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto C
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	cr = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[180])))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aN == 0 {
		goto aq
	}
	ct = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, t, aM)
	a = m.M
	h = ct
ar:
	if h != 0 {
		goto as
	}
	x = c
	y = 428
	z = 0
	goto l
aq:
	cu = m.Env.PyObject_GetAttr(m, t, aM)
	a = m.M
	h = cu
	goto ar
as:
	cv = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[182])))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aP == 0 {
		goto at
	}
	cx = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, h, aO)
	a = m.M
	k = cx
au:
	aQ = 0
	if k != 0 {
		goto av
	}
	w = h
	D = c
	E = 428
	F = aQ
	goto j
at:
	cy = m.Env.PyObject_GetAttr(m, h, aO)
	a = m.M
	k = cy
	goto au
av:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	cz = m.G1
	L = m.Env.PyObject_Repr(m, k)
	a = m.M
	if L == 0 {
		goto y
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[183])))
	cB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cC = m.G26
	if cB == cC {
		i = L
		goto aw
	}
	aT = Fn6696(m, L, cA)
	a = m.M
	if aT == 0 {
		goto y
	}
	i = aT
aw:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto E
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	aW = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	cF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	l = Fn6685(m, b+100, 3, cF+119, aX<<25>>31+int32(uint32(aX)>>2)&7)
	a = m.M
	if l == 0 {
		w = i
		D = c
		E = 428
		F = aQ
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	a0 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[177])))
	ai = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[186])))
	cH = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cG, ai, cH)
	a = m.M
	if B == 0 {
		goto ax
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		n = B
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a1 + 1
	n = B
G:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = m.G27
	if cL == cM {
		goto ay
	}
	u = c
	e = 0
	a8 = b + 80 | 4
	a9 = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	ba = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cN
	o = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[188])))
	if o == 0 {
		goto ai
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bb + 1
aA:
	N = m.Env.PyObject_Vectorcall(m, u, a8, a9, o)
	a = m.M
	if e == 0 {
		goto r
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto r
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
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
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto K
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if N != 0 {
		goto aB
	}
	f = 427
	goto a
ax:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto aC
	}
	cI = m.G13
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, a2, cJ)
	a = m.M
	if cK == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	a3 = Fn6594(m, ai)
	a = m.M
	if a3 == 0 {
		goto z
	}
	n = a3
	goto G
ay:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a4 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a4 + 1
aD:
	a5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a5 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a5 + 1
aE:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto L
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	u = aj
	e = ak
	a8 = b + 80
	a9 = 2
	goto az
aB:
	bm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bm {
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bn
	if bn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto g
aj:
	cR = m.Env.PyObject_GetAttr(m, t, bo)
	a = m.M
	d = cR
	goto ak
an:
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bv {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bv + 1
aF:
	bw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bw {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bw + 1
aG:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto M
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	bz = b + 80
	v = ao
	C = an
	bA = 1
	goto ao
}
func Fn6816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b9, b, ca, W, X, av, Y, aw, cb, cc, cd, P, ce, cf, cg, Q int32
	var ax, ay, Z, az, aa, aA, e, aB, ab, aC, ch, i, o, q, R, ci int32
	var cj, ck, S, aD, aE, aF, cl, aG, cm, cn, co, aH, cp, cq, aI, aJ int32
	var aK, ac, cr, cs, j, ad, l, ct, aL, cu, aM, cv, cw, y, cx, cy int32
	var cz, B, aN, aO, aP, aQ, ae, aR, aS, aT, af, aU, aV, aW, cA, cB int32
	var ag, ah, aX, aY, aZ, a0, a1, ai, F, a2, a3, cC, cD, G, a4, a5 int32
	var a6, a7, aj, ak, a8, a9, ba, bb, cE, bc, bd, be, d, bf, cF, cG int32
	var al, am, bg, bh, bi, bj, C, H, bk, bl, c, bm, bn, bo, bp, cH int32
	var bq, cI, cJ, br, cK, cL, cM, bs, bt, bu, bv, cN, an, cO, I, bw int32
	var bx, cP, cQ, cR, by, p, cS, cT, ao, ap, bz, bA, bB, bC, bD, J int32
	var D, bE, n, bF, bG, bH, bI, cU, cV, cW, cX, bJ, bK, bL, bM, cY int32
	var cZ, bN, bO, bP, bQ, k, c0, bR, aq, c1, c2, bS, c3, c4, c5, c6 int32
	var bT, T, bU, bV, r, s, t, u, bW, bX, ar, as, at, au, f, g int32
	var h, bY, v, w, x, K, L, N, bZ, b0, E, z, A, b1, b2, b3 int32
	var b4, U, b5, b6, V, b7, b8, O int32
	var c7 int64
	_, _ = cg, ck
	b9 = m.G0
	b = b9 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ca = m.G1
	c7 = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c7
	if l3 == 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto g
	}
	if W == 0 {
		goto p
	}
	switch l2 + -1 {
	case 0:
		goto q
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 37987
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 27185
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, R+122245, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	aF = m.G1
	Fn6726(m, aF+37956, 28, aF+1482)
	a = m.M
	O = 0
e:
	m.G0 = b + 80
	return O
f:
	if z == 0 {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b1 {
		goto i
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b2
	if b2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		goto r
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b4
	if b4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		O = A
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b7 {
		O = A
		goto e
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b8
	if b8 != 0 {
		O = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	O = A
	goto e
k:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		E = K
		z = L
		A = N
		goto f
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		E = K
		z = L
		A = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	E = K
	z = L
	A = N
	goto f
b:
	if i == 0 {
		E = v
		z = w
		A = x
		goto f
	}
	K = v
	L = w
	N = x
	goto k
a:
	bY = m.G1
	Fn6726(m, bY+37956, g, bY+1482)
	a = m.M
	v = f
	w = h
	x = 0
	goto b
Q:
	cl = m.G26
	aG = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aG {
		goto R
	}
	cm = m.G26
	*(*int32)(unsafe.Add(a, uint32(cm))) = aG + 1
R:
	cn = m.G26
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = cn
	co = m.G30
	aH = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aH {
		goto S
	}
	cp = m.G30
	*(*int32)(unsafe.Add(a, uint32(cp))) = aH + 1
S:
	cq = m.G30
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = cq
	aI = m.Env.PyObject_IsSubclass(m, i, q)
	a = m.M
	if aI != -1 {
		goto T
	}
	r = q
	s = e
	t = 38
	u = 0
c:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		f = s
		g = t
		h = u
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		f = s
		g = t
		h = u
		goto a
	}
	ar = r
	as = s
	at = t
	au = u
s:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	f = as
	g = at
	h = au
	goto a
l:
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aB + 1
U:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aC {
		i = ab
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC + 1
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = ch
V:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if q != 0 {
		goto Q
	}
	f = e
	g = 38
	h = 0
	goto a
p:
	if l2 != 2 {
		goto P
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto l
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Q == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	cb = m.G1
	cc = Fn6817(m, l3, l1+l2<<2, b+64, b+56|4, l2+-1, W, cb+37987)
	a = m.M
	if cc < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cd != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 37987
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 27185
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, P+122245, b+32)
	a = m.M
	goto g
O:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	goto q
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if aI == 0 {
		goto aa
	}
	ac = 39
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[192])))
	j = Fn6722(m, cs)
	a = m.M
	if j != 0 {
		goto ab
	}
	f = e
	g = ac
	h = 0
	goto a
aa:
	cE = m.G29
	if i != cE {
		d = e
		goto u
	}
	bc = m.Env.PySequence_List(m, e)
	a = m.M
	if bc != 0 {
		goto ac
	}
	f = e
	g = 51
	h = 0
	goto a
ab:
	ad = 0
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == ad {
		B = ad
		goto v
	}
	ct = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[193])))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aM == 0 {
		goto ad
	}
	cv = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, i, aL)
	a = m.M
	y = cv
ae:
	if y == 0 {
		B = ad
		goto v
	}
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[194])))
	cz = m.Env.PyDict_SetItem(m, l, cy, y)
	a = m.M
	if 0 <= cz {
		goto af
	}
	B = y
v:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if l == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	ae = 0
	aR = 42
	if B == ae {
		f = e
		g = aR
		h = ae
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		f = e
		g = aR
		h = ae
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	af = 0
	aU = 42
	if aT == af {
		ar = B
		as = e
		at = aU
		au = af
		goto s
	}
	f = e
	g = aU
	h = af
	goto a
af:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	cA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cB = m.G27
	if cA == cB {
		goto ag
	}
	a1 = b + 64 | 4
	ai = 0
	F = j
	a2 = -2147483645
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	a3 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	G = Fn6723(m, F, a1, a2)
	a = m.M
	Fn6709(m, ai)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a6 {
		goto z
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a7
	if a7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	aj = 0
	if G == aj {
		f = e
		g = ac
		h = aj
		goto a
	}
	ak = 0
	Fn6759(m, G, ak, ak, ak)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		f = e
		g = ac
		h = aj
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	ba = 0
	bb = 39
	if a9 != 0 {
		f = e
		g = bb
		h = ba
		goto a
	}
	ar = G
	as = e
	at = bb
	au = ba
	goto s
ad:
	cw = m.Env.PyObject_GetAttr(m, i, aL)
	a = m.M
	y = cw
	goto ae
ag:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aX {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aX + 1
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aY {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aY + 1
aj:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto A
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	a1 = b + 64
	ai = ah
	F = ag
	a2 = 4
	goto ah
u:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bf {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bf + 1
ak:
	cF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cG = m.G27
	if cF == cG {
		goto al
	}
	C = 0
	H = o
	bk = b + 68
	bl = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	c = Fn6723(m, H, bk, bl)
	a = m.M
	if C == 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto n
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		goto B
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	if c != 0 {
		goto an
	}
	f = d
	g = 53
	h = 0
	goto a
ac:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	d = bc
	goto u
al:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bg {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bg + 1
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bh {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bh + 1
ap:
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	C = am
	H = al
	bk = b + 64
	bl = 2
	goto am
an:
	cH = m.G28
	if i != cH {
		goto aq
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq < 1073741824 {
		bt = bq
		goto E
	}
F:
	K = d
	L = c
	N = c
	goto k
ar:
	bv = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[190])))
	an = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[191])))
	cO = *(*int32)(unsafe.Add(a, uint32(an)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, cN, an, cO)
	a = m.M
	if I == 0 {
		goto as
	}
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		p = I
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bw + 1
	p = I
G:
	cS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cT = m.G27
	if cS == cT {
		goto at
	}
	bD = b + 68
	J = p
	D = 0
	bE = -2147483647
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	n = Fn6723(m, J, bD, bE)
	a = m.M
	if D == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto H
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	if n != 0 {
		goto av
	}
	f = d
	g = 63
	h = c
	goto a
aw:
	bu = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if bu == 0 {
		goto ax
	}
	K = d
	L = c
	N = bu
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = bt + 1
	goto F
aq:
	cI = m.G50
	cJ = m.Env.PyObject_IsSubclass(m, i, cI)
	a = m.M
	switch cJ + 1 {
	case 0:
		f = d
		g = 58
		h = c
		goto a
	case 1:
		goto ay
	default:
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if br <= 1073741823 {
		goto az
	}
	v = d
	w = c
	x = c
	goto b
ay:
	cK = m.G29
	if i != cK {
		goto ar
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = m.G29
	if cL != cM {
		goto aw
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bs {
		goto F
	}
	bt = bs
	goto E
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
	v = d
	w = c
	x = c
	goto b
ax:
	f = d
	g = 62
	h = c
	goto a
as:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto I
	}
	cP = m.G13
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, bx, cQ)
	a = m.M
	if cR != 0 {
		goto aA
	}
	f = d
	g = 63
	h = c
	goto a
I:
	by = Fn6733(m, an)
	a = m.M
	if by != 0 {
		p = by
		goto G
	}
	f = d
	g = 63
	h = c
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
at:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bz {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bz + 1
aB:
	bA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bA {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bA + 1
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bB {
		goto J
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	bD = b + 64
	J = ao
	D = ap
	bE = 2
	goto au
av:
	cU = m.G22
	if n == cU {
		goto K
	}
	cV = m.G21
	if n == cV {
		goto K
	}
	cW = m.G5
	if n != cW {
		goto aD
	}
K:
	cX = m.G22
	bK = base.B2i32(n == cX)
aE:
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	if bK == 0 {
		goto aF
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = m.G29
	if cY != cZ {
		goto aG
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		k = c
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN + 1
	k = c
M:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(c0)+64))
	if bR == 0 {
		goto aH
	}
	aq = 64
	c1 = m.G1
	c2 = m.Env.Py_EnterRecursiveCall(m, c1+12537)
	a = m.M
	if c2 != 0 {
		r = k
		s = d
		t = aq
		u = c
		goto c
	}
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, i, k, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bS != 0 {
		T = bS
		goto N
	}
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 != 0 {
		r = k
		s = d
		t = aq
		u = c
		goto c
	}
	c4 = m.G1
	c5 = m.G16
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	m.Env.PyErr_SetString(m, c6, c4+50997)
	a = m.M
	r = k
	s = d
	t = aq
	u = c
	goto c
aD:
	bJ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bJ {
		bK = bJ
		goto aE
	}
	r = n
	s = d
	t = 63
	u = c
	goto c
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = Fn6723(m, i, b+68, -2147483647)
	a = m.M
	if bQ == bP {
		goto aI
	}
	v = d
	w = c
	x = bQ
	goto b
aG:
	bO = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if bO != 0 {
		k = bO
		goto M
	}
	f = d
	g = 64
	h = c
	goto a
aI:
	f = d
	g = 67
	h = c
	goto a
N:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if bU <= 1073741823 {
		goto aJ
	}
	v = d
	w = c
	x = T
	goto b
aH:
	bT = m.Env.PyObject_Call(m, i, k, int32(0))
	a = m.M
	if bT != 0 {
		T = bT
		goto N
	}
	r = k
	s = d
	t = 64
	u = c
	goto c
aJ:
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		v = d
		w = c
		x = T
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	v = d
	w = c
	x = T
	goto b
}
func Fn8198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, cn, b, aE, ak, al, aF, am, aG, an, aH, co, cp, aI, cq, aJ int32
	var cr, aK, N, cs, ao, ct, O, aL, ap, aq, aM, ar, aN, cu, aO, cv int32
	var aP, B, cw, aQ, aR, cx, cy, cz, c, h, o, j, aS, aT, C, cA int32
	var cB, e, aU, aV, as, aW, P, cC, D, cD, cE, at, cF, cG, cH, cI int32
	var aX, k, cJ, cK, cL, cM, cN, au, aY, aZ, a0, a1, cO, cP, E, cQ int32
	var cR, av, cS, cT, cU, a2, l, cV, cW, cX, cY, cZ, aw, a3, a4, a5 int32
	var c0, F, a6, a7, y, a8, c1, a9, ba, bb, G, bc, bd, be, d, bf int32
	var c2, c3, bg, bh, bi, Q, c4, bj, f, ax, R, i, n, c5, c6, bk int32
	var c7, ay, bl, az, bm, aA, bn, aB, bo, bp, c8, c9, da, bq, br, bs int32
	var bt, g, S, bu, bv, bw, bx, by, bz, bA, db, dc, dd, de, p, aC int32
	var bB, df, r, bC, dg, dh, z, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, di, bN, bO, H, I, J, K, bP, bQ, bR, bS, bT, bU, s, T int32
	var U, A, t, V, u, bV, bW, bX, bY, bZ, b0, b1, b2, W, X, Y int32
	var b3, dj, Z, aa, ab, aD, b4, v, w, x, b5, b6, b7, b8, q, ac int32
	var b9, ca, ad, cb, cc, ae, cd, ce, cf, af, dk, dl, dm, ag, cg, ch int32
	var ah, ci, cj, ai, ck, cl, cm, L int32
	var dn, do int64
	_, _, _ = cw, cz, dm
	aj = 0
	cn = m.G0
	b = cn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aE = m.G1
	dn = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = do
	if l3 == aj {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto k
	}
	if ak == 0 {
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
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 6898
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27185
	cw = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ab
	}
	aQ = B + 6388
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	if l2 < 2 {
		goto ad
	}
	aR = 3
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, B+122245, b)
	a = m.M
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == 0 {
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ci {
		goto l
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cj
	if cj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		goto m
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ck {
		goto m
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cl
	if cl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
m:
	cm = m.G1
	Fn8000(m, cm+6858, 593, cm+3548)
	a = m.M
	L = 0
e:
	m.G0 = b + 96
	return L
k:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ag == 0 {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cg {
		goto d
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ch
	if ch != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 6898
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 27185
	dk = m.G10
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, af+122245, b+32)
	a = m.M
	goto k
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto af
	}
	aS = m.G1
	Fn8000(m, aS+6858, 599, aS+3548)
	a = m.M
	q = 0
f:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b9 {
		goto n
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ca
	if ca != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cb {
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cc
	if cc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		L = q
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cd {
		L = q
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ce
	if ce != 0 {
		L = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	L = q
	goto e
z:
	switch l2 + -2 {
	case 0:
		ap = aj
		goto E
	case 1:
		goto ag
	default:
		goto aa
	}
A:
	co = m.G1
	cp = Fn8137(m, l3, l1+l2<<2, b+64, b+80, l2, ak, co+6898)
	a = m.M
	if cp < 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aI != 0 {
		N = aI
		goto ah
	}
	cq = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aJ {
		goto ai
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aJ + 1
ai:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	N = aK
ah:
	if 1 < uint32(l2) {
		c = N
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if cs == 0 {
		cf = l2
		goto D
	}
	ao = l2 + 1
	if ao == 2 {
		c = N
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b+80+ao<<2)))
	if ct == 0 {
		cf = ao
		goto D
	}
	c = N
	goto a
B:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aH {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aH + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	goto A
C:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aG + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	goto B
Z:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aF {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aF + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	goto C
E:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aM {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aM + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	if ap != 0 {
		c = ap
		goto a
	}
	cu = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aO {
		goto ao
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aO + 1
ao:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	c = aP
	goto a
ag:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aL {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aL + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	ap = O
	goto E
ab:
	aQ = B + 6849
	goto ac
ad:
	aR = 2
	goto ae
af:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aT + 1
aq:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	e = m.Env.PyObject_VectorcallMethod(m, cB, b+64, int32(-2147483647), C)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if e != 0 {
		goto ar
	}
	W = C
	X = 0
	Y = 600
p:
	b3 = m.G1
	Fn8000(m, b3+6858, Y, b3+3548)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = W
	aa = 0
	ab = X
	aD = dj
as:
	if 1073741823 < aD {
		v = Z
		w = aa
		x = ab
		goto q
	}
	b4 = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b4
	if b4 != 0 {
		v = Z
		w = aa
		x = ab
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = Z
	w = aa
	x = ab
q:
	if x == 0 {
		goto r
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b5 {
		goto r
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b6
	if b6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if v == 0 {
		q = w
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b7 {
		q = w
		goto f
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b8
	if b8 != 0 {
		q = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	goto f
ar:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		P = as
		goto at
	}
	aW = as + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	P = aW
at:
	cC = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[200])))
	cD = m.G5
	if D != cD {
		goto au
	}
	cE = m.G5
	if c != cE {
		goto g
	}
	G = P
s:
	if G <= 1073741823 {
		goto av
	}
	d = e
b:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c2 = m.G28
	if bf == c2 {
		goto aw
	}
	c3 = m.G29
	if bf != c3 {
		goto ax
	}
aw:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		f = d
		ax = bg
		R = bg
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bh + 1
	bi = 0
	f = d
	ax = bi
	R = bi
G:
	i = 0
	n = ax
t:
	if R != 0 {
		goto ay
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c6 = m.G28
	bk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c5 != c6 {
		goto az
	}
	if bk <= n {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c7+n<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bl < 1073741824 {
		aA = ay
		bn = bl
		goto H
	}
	aB = ay
I:
	g = aB
	S = n + 1
aA:
	if i == 0 {
		goto u
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bw {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bw + 1
aB:
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+52))
	bz = *(*int32)(unsafe.Add(a, uint32(bx)+56))
	if bz == 0 {
		goto J
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if bA == 0 {
		goto J
	}
	db = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, h, g)
	a = m.M
	p = db
K:
	aC = 604
	bB = 0
	if p != 0 {
		goto aC
	}
	s = 0
	T = g
	U = d
	A = f
	t = o
	V = aC
	u = bB
v:
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bV {
		goto L
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bW
	if bW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if u == 0 {
		goto w
	}
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bX {
		goto w
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bY
	if bY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	if t == 0 {
		goto x
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bZ {
		goto x
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b0
	if b0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if s == 0 {
		goto y
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto y
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	W = T
	X = U
	Y = V
	goto p
M:
	bU = 0
	s = bU
	T = bP
	U = bQ
	A = bR
	t = bU
	V = bS
	u = bT
	goto v
c:
	bP = H
	bQ = I
	bR = J
	bS = K
	bT = 0
	goto M
N:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	d = be
	goto b
O:
	H = 0
	I = e
	J = c
	K = bb
	goto c
P:
	if a1 != 0 {
		goto aD
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	G = cO
	goto s
g:
	aX = 601
	k = m.Env.PyObject_RichCompare(m, c, D, int32(3))
	a = m.M
	if k == 0 {
		bb = aX
		goto O
	}
	cJ = m.G22
	if k == cJ {
		goto Q
	}
	cK = m.G21
	if k == cK {
		goto Q
	}
	cL = m.G5
	if k != cL {
		goto aE
	}
Q:
	cM = m.G22
	au = base.B2i32(k == cM)
aF:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto R
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	a0 = 0
	if au < a0 {
		H = a0
		I = e
		J = c
		K = aX
		goto c
	}
	a1 = au
	goto P
au:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = m.G25
	if at == cF {
		goto g
	}
	cG = m.G24
	if at != cG {
		goto aG
	}
	if c == D {
		G = P
		goto s
	}
	goto g
aG:
	cH = m.G26
	if at != cH {
		goto g
	}
	if c == D {
		G = P
		goto s
	}
	cI = m.Env.PyUnicode_Equal(m, c, D)
	a = m.M
	a1 = base.B2i32(cI == 0)
	goto P
aE:
	cN = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	au = cN
	goto aF
aD:
	cP = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[201])))
	cQ = m.G5
	if E != cQ {
		goto aH
	}
	cR = m.G5
	if c != cR {
		goto i
	}
	F = 0
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto S
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if F != 0 {
		goto aI
	}
	d = e
	goto b
aJ:
	c0 = m.Env.PyUnicode_Equal(m, c, E)
	a = m.M
	F = base.B2i32(c0 == 0)
	goto j
i:
	a2 = 601
	l = m.Env.PyObject_RichCompare(m, c, E, int32(3))
	a = m.M
	if l == 0 {
		bb = a2
		goto O
	}
	cV = m.G22
	if l == cV {
		goto T
	}
	cW = m.G21
	if l == cW {
		goto T
	}
	cX = m.G5
	if l != cX {
		goto aK
	}
T:
	cY = m.G22
	aw = base.B2i32(l == cY)
aL:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto U
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	a5 = 0
	if aw < a5 {
		H = a5
		I = e
		J = c
		K = a2
		goto c
	}
	F = aw
	goto j
aH:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = m.G25
	if av == cS {
		goto i
	}
	cT = m.G24
	if av != cT {
		goto aM
	}
	if c != E {
		goto i
	}
	F = 0
	goto j
aM:
	cU = m.G26
	if av != cU {
		goto i
	}
	if c != E {
		goto aJ
	}
	F = 0
	goto j
aK:
	cZ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aw = cZ
	goto aL
aI:
	y = m.Env.PySequence_List(m, e)
	a = m.M
	if y == 0 {
		W = C
		X = e
		Y = 602
		goto p
	}
	a8 = 0
	c1 = m.Env.PyList_Sort(m, y)
	a = m.M
	if !(a8 <= c1) {
		H = a8
		I = e
		J = y
		K = 602
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		d = y
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba == 0 {
		bd = e
		be = y
		goto N
	}
	d = y
	goto b
av:
	bc = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		d = e
		goto b
	}
	bd = c
	be = e
	goto N
ax:
	Q = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if Q == 0 {
		W = C
		X = d
		Y = 603
		goto p
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(c4)+112))
	if bj != 0 {
		f = Q
		ax = -1
		R = bj
		goto G
	}
	H = 0
	I = d
	J = Q
	K = 603
	goto c
h:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto V
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if bs <= 1073741823 {
		goto aN
	}
	v = i
	w = j
	x = d
	goto q
ay:
	bo = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if bo != 0 {
		g = bo
		S = n
		goto aA
	}
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto h
	}
	c8 = m.G18
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = Fn8024(m, bp, c9)
	a = m.M
	if da != 0 {
		goto aO
	}
	bP = i
	bQ = d
	bR = f
	bS = 603
	bT = 0
	goto M
H:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bn + 1
	aB = aA
	goto I
az:
	if bk <= n {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(f+16+n<<2)))
	bm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bm {
		aB = az
		goto I
	}
	aA = az
	bn = bm
	goto H
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aN:
	bt = bs + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	Z = i
	aa = j
	ab = d
	aD = bt
	goto as
J:
	if by == 0 {
		goto aP
	}
	dc = *(*int32)(unsafe.Add(a, uint32(by)+12))
	if dc != 0 {
		dd = Fn8004(m, h, g)
		a = m.M
		p = dd
		goto K
	}
aP:
	de = Fn8005(m, h, g)
	a = m.M
	p = de
	goto K
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	df = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[202])))
	if r == 0 {
		bK = p
		bL = o
		goto aQ
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bC + 1
aR:
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[203])))
	z = m.Env.PyObject_VectorcallMethod(m, dh, b+64, int32(-2147483646), r)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		goto W
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	bF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bF {
		goto X
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bG
	if bG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bH {
		goto Y
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	if z != 0 {
		goto aS
	}
	bJ = 0
	bK = bJ
	bL = bJ
aQ:
	s = bK
	T = g
	U = d
	A = f
	t = bL
	V = aC
	u = bB
	goto v
aS:
	bM = 0
	di = m.Env.PyDict_SetItem(m, j, g, z)
	a = m.M
	if !(bM <= di) {
		s = bM
		T = g
		U = d
		A = f
		t = 0
		V = aC
		u = z
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		i = g
		n = S
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bO
	if bO != 0 {
		i = g
		n = S
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	i = g
	n = S
	goto t
}
func Fn9107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b2, b, aq, C, ar, V, as, W, at, X, au, b3, b4, Y, av int32
	var Z, aw, aa, ax, D, b5, b6, b7, b8, b9, ay, az, ab, ac, ca, ad int32
	var ae, l, n, cb, cc, cd, ce, aA, E, aB, aC, cf, af, cg, s, aD int32
	var aE, ch, ci, cj, aF, e, ck, aG, cl, aH, cm, cn, f, F, aI, co int32
	var cp, G, t, aJ, aK, aL, aM, aN, cq, aO, ag, aP, cr, aQ, u, i int32
	var v, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, g, a1, cs, ct, ah int32
	var ai, a2, a3, a4, a5, w, o, a6, a7, c, a8, a9, ba, bb, bc, cu int32
	var aj, cv, x, bd, be, cw, cx, cy, bf, bg, bh, d, bi, cz, cA, bj int32
	var cB, cC, cD, j, cE, bk, cF, bl, cG, cH, p, cI, cJ, ak, al, bm int32
	var bn, bo, bp, y, q, bq, br, cK, cL, H, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, cM, cN, cO, bD, bE, I, J, K, L, bF, bG int32
	var k, r, z, bH, bI, bJ, bK, bL, am, cP, N, an, ao, bM, bN, bO int32
	var h, O, bP, bQ, P, bR, bS, Q, bT, bU, A, R, cQ, cR, cS, S int32
	var bV, bW, T, bX, bY, U, bZ, b0, b1, B int32
	var cT, cU int64
	_, _ = b7, cS
	ap = 0
	b2 = m.G0
	b = b2 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aq = m.G1
	cT = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cU
	if l3 == ap {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto s
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 27185
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, D+122245, b)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bX {
		goto h
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bY
	if bY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bZ {
		goto i
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b0
	if b0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	b1 = m.G1
	Fn8890(m, b1+107050, 2249, b1+2197)
	a = m.M
	B = 0
f:
	m.G0 = b + 96
	return B
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 27185
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, R+122245, b+32)
	a = m.M
	goto d
S:
	A = n + 2
	goto a
T:
	A = n + 3
	goto a
U:
	A = l2 + ac
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E != aB {
		goto V
	}
	aC = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[206])))
	af = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[207])))
	cg = *(*int32)(unsafe.Add(a, uint32(af)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cf, af, cg)
	a = m.M
	if s == 0 {
		goto W
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		e = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aD + 1
	e = s
v:
	ck = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[208])))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aH == 0 {
		goto X
	}
	cm = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, aG)
	a = m.M
	f = cm
Y:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto Z
	}
	if 1073741823 < F {
		goto w
	}
	aI = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	co = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cp = m.G27
	if co != cp {
		goto aa
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ + 1
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aK + 1
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	aN = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cq
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[210])))
	if aO == 0 {
		goto ad
	}
	u = t
	i = aO
	v = G
	aR = b + 80
	aS = 1
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aT + 1
af:
	aU = m.Env.PyObject_Vectorcall(m, v, aR, aS, i)
	a = m.M
	if u == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if aU == 0 {
		goto k
	}
	h = aU
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bP {
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bQ
	if bQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		B = h
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bT {
		B = h
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU
	if bU != 0 {
		B = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	B = h
	goto f
A:
	ay = 3
	az = l2 & ay
	if az == ay {
		ae = l2
		goto ag
	}
	ab = b + 64 + l2<<2
	ac = 0
ah:
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ca == 0 {
		goto U
	}
	ad = ac + 1
	if az^ad != 3 {
		ab = ab + 4
		ac = ad
		goto ah
	}
	ae = l2 + ad
ag:
	if uint32(l2) < 3 {
		goto g
	}
	l = b + 64 + ae<<2
	n = ae
ai:
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if cb == 0 {
		A = n
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if cc != 0 {
		goto aj
	}
	A = n + 1
	goto a
P:
	b8 = m.G1
	b9 = Fn8994(m, l3, ar, b+80, b+64, l2, C, b8+107534)
	a = m.M
	if b9 < 0 {
		goto d
	}
	goto A
s:
	if l2 != 3 {
		goto R
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	goto g
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	b3 = m.G1
	b4 = Fn8994(m, l3, ar, b+80, b+64, l2, C, b3+107534)
	a = m.M
	if b4 < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto A
u:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto t
Q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < as {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	goto u
aj:
	cd = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if cd == 0 {
		goto S
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if ce == 0 {
		goto T
	}
	aA = n + 4
	if aA != 3 {
		l = l + 16
		n = aA
		goto ai
	}
	goto g
n:
	h = 0
	goto b
B:
	bO = m.G1
	Fn8890(m, bO+107050, bN, bO+2197)
	a = m.M
	goto n
k:
	bN = 2255
	goto B
C:
	if 1073741823 < an {
		h = N
		goto b
	}
	bM = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bM
	if bM != 0 {
		h = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	h = N
	goto b
D:
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	N = 0
	an = cP
	ao = am
	goto C
E:
	bL = m.G1
	Fn8890(m, bL+107050, bK, bL+2197)
	a = m.M
	am = c
	goto D
o:
	bK = 2258
	goto E
c:
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto F
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	bJ = m.G1
	Fn8890(m, bJ+107050, z, bJ+2197)
	a = m.M
	if r != 0 {
		am = r
		goto D
	}
	goto n
G:
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		k = I
		r = K
		z = L
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bG
	if bG != 0 {
		k = I
		r = K
		z = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	k = I
	r = K
	z = L
	goto c
p:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = m.G9
	cA = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[211])))
	if bi == cz {
		goto aq
	}
	cB = m.G33
	if bi != cB {
		goto ar
	}
aq:
	cC = Fn9022(m, c, bj)
	a = m.M
	j = cC
as:
	if j != 0 {
		goto at
	}
	k = d
	r = c
	z = 2258
	goto c
au:
	k = f
	r = 0
	z = 2255
	goto c
Z:
	if 1073741823 < F {
		goto H
	}
	bg = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	bh = m.G1
	Fn8890(m, bh+107050, 2255, bh+2197)
	a = m.M
	goto n
ad:
	I = G
	J = t
	K = 0
	L = 2255
	goto G
V:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
av:
	cs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ct = m.G27
	if cs == ct {
		goto aw
	}
	w = g
	o = 0
	a6 = b + 84
	a7 = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	c = Fn8876(m, w, a6, a7)
	a = m.M
	if o == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto I
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if c != 0 {
		goto ay
	}
	bN = 2257
	goto B
W:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto az
	}
	ch = m.G13
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, aE, ci)
	a = m.M
	if cj == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	aF = Fn8893(m, af)
	a = m.M
	if aF == 0 {
		goto k
	}
	e = aF
	goto v
X:
	cn = m.Env.PyObject_GetAttr(m, e, aG)
	a = m.M
	f = cn
	goto Y
aa:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	aP = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cr
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[210])))
	if aQ == ag {
		goto au
	}
	u = ag
	i = aQ
	v = f
	aR = b + 84
	aS = -2147483648
	goto ae
aw:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a2 + 1
aA:
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a3 + 1
aB:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto J
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	w = ah
	o = ai
	a6 = b + 80
	a7 = 2
	goto ax
ay:
	bc = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[206])))
	aj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[212])))
	cv = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cu, aj, cv)
	a = m.M
	if x == 0 {
		goto aC
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bd {
		d = x
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bd + 1
	d = x
	goto p
aC:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto aD
	}
	cw = m.G13
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, be, cx)
	a = m.M
	if cy == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bf = Fn8893(m, aj)
	a = m.M
	if bf != 0 {
		d = bf
		goto p
	}
	goto o
ar:
	cD = m.Env.PyObject_GetItem(m, c, bj)
	a = m.M
	j = cD
	goto as
at:
	cE = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[213])))
	cF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if bl == 0 {
		goto aE
	}
	cG = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, E, bk)
	a = m.M
	p = cG
aF:
	if p != 0 {
		goto aG
	}
	I = d
	J = j
	K = c
	L = 2258
	goto G
aE:
	cH = m.Env.PyObject_GetAttr(m, E, bk)
	a = m.M
	p = cH
	goto aF
aG:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = m.G27
	if cI == cJ {
		goto aH
	}
	y = d
	q = 0
	bq = b + 80 | 4
	br = -2147483645
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cL
	H = Fn8876(m, y, bq, br)
	a = m.M
	if q == 0 {
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto r
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	if H == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	bC = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[215])))
	cN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[209])))
	cO = m.Env.PyObject_SetItem(m, c, cM, cN)
	a = m.M
	if 0 <= cO {
		goto aJ
	}
	bK = 2259
	goto E
aH:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bm {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bm + 1
aK:
	bn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bn {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bn + 1
aL:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto O
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	y = ak
	q = al
	bq = b + 80
	br = 4
	goto aI
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bD <= 1073741823) {
		h = c
		goto b
	}
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	N = c
	an = bE
	ao = c
	goto C
}
func Fn9109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b2, b, aq, C, ar, V, as, W, at, X, au, b3, b4, Y, av int32
	var Z, aw, aa, ax, D, b5, b6, b7, b8, b9, ay, az, ab, ac, ca, ad int32
	var ae, l, n, cb, cc, cd, ce, aA, E, aB, aC, cf, af, cg, s, aD int32
	var aE, ch, ci, cj, aF, e, ck, aG, cl, aH, cm, cn, f, F, aI, co int32
	var cp, G, t, aJ, aK, aL, aM, aN, cq, aO, ag, aP, cr, aQ, u, i int32
	var v, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, g, a1, cs, ct, ah int32
	var ai, a2, a3, a4, a5, w, o, a6, a7, c, a8, a9, ba, bb, bc, cu int32
	var aj, cv, x, bd, be, cw, cx, cy, bf, bg, bh, d, bi, cz, cA, bj int32
	var cB, cC, cD, j, cE, bk, cF, bl, cG, cH, p, cI, cJ, ak, al, bm int32
	var bn, bo, bp, y, q, bq, br, cK, cL, H, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, cM, cN, cO, bD, bE, I, J, K, L, bF, bG int32
	var k, r, z, bH, bI, bJ, bK, bL, am, cP, N, an, ao, bM, bN, bO int32
	var h, O, bP, bQ, P, bR, bS, Q, bT, bU, A, R, cQ, cR, cS, S int32
	var bV, bW, T, bX, bY, U, bZ, b0, b1, B int32
	var cT, cU int64
	_, _ = b7, cS
	ap = 0
	b2 = m.G0
	b = b2 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aq = m.G1
	cT = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cU
	if l3 == ap {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto s
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 27185
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, D+122245, b)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bX {
		goto h
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bY
	if bY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bZ {
		goto i
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b0
	if b0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	b1 = m.G1
	Fn8890(m, b1+107103, 2268, b1+2197)
	a = m.M
	B = 0
f:
	m.G0 = b + 96
	return B
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 27185
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, R+122245, b+32)
	a = m.M
	goto d
S:
	A = n + 2
	goto a
T:
	A = n + 3
	goto a
U:
	A = l2 + ac
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E != aB {
		goto V
	}
	aC = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[206])))
	af = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[207])))
	cg = *(*int32)(unsafe.Add(a, uint32(af)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cf, af, cg)
	a = m.M
	if s == 0 {
		goto W
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		e = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aD + 1
	e = s
v:
	ck = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[208])))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aH == 0 {
		goto X
	}
	cm = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, aG)
	a = m.M
	f = cm
Y:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto Z
	}
	if 1073741823 < F {
		goto w
	}
	aI = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	co = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cp = m.G27
	if co != cp {
		goto aa
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ + 1
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aK + 1
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	aN = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cq
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[210])))
	if aO == 0 {
		goto ad
	}
	u = t
	i = aO
	v = G
	aR = b + 80
	aS = 1
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aT + 1
af:
	aU = m.Env.PyObject_Vectorcall(m, v, aR, aS, i)
	a = m.M
	if u == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if aU == 0 {
		goto k
	}
	h = aU
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bP {
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bQ
	if bQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		B = h
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bT {
		B = h
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU
	if bU != 0 {
		B = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	B = h
	goto f
A:
	ay = 3
	az = l2 & ay
	if az == ay {
		ae = l2
		goto ag
	}
	ab = b + 64 + l2<<2
	ac = 0
ah:
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ca == 0 {
		goto U
	}
	ad = ac + 1
	if az^ad != 3 {
		ab = ab + 4
		ac = ad
		goto ah
	}
	ae = l2 + ad
ag:
	if uint32(l2) < 3 {
		goto g
	}
	l = b + 64 + ae<<2
	n = ae
ai:
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if cb == 0 {
		A = n
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if cc != 0 {
		goto aj
	}
	A = n + 1
	goto a
P:
	b8 = m.G1
	b9 = Fn8994(m, l3, ar, b+80, b+64, l2, C, b8+107534)
	a = m.M
	if b9 < 0 {
		goto d
	}
	goto A
s:
	if l2 != 3 {
		goto R
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	goto g
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	b3 = m.G1
	b4 = Fn8994(m, l3, ar, b+80, b+64, l2, C, b3+107534)
	a = m.M
	if b4 < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto A
u:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto t
Q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < as {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	goto u
aj:
	cd = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if cd == 0 {
		goto S
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if ce == 0 {
		goto T
	}
	aA = n + 4
	if aA != 3 {
		l = l + 16
		n = aA
		goto ai
	}
	goto g
n:
	h = 0
	goto b
B:
	bO = m.G1
	Fn8890(m, bO+107103, bN, bO+2197)
	a = m.M
	goto n
k:
	bN = 2274
	goto B
C:
	if 1073741823 < an {
		h = N
		goto b
	}
	bM = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bM
	if bM != 0 {
		h = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	h = N
	goto b
D:
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	N = 0
	an = cP
	ao = am
	goto C
E:
	bL = m.G1
	Fn8890(m, bL+107103, bK, bL+2197)
	a = m.M
	am = c
	goto D
o:
	bK = 2277
	goto E
c:
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto F
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	bJ = m.G1
	Fn8890(m, bJ+107103, z, bJ+2197)
	a = m.M
	if r != 0 {
		am = r
		goto D
	}
	goto n
G:
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		k = I
		r = K
		z = L
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bG
	if bG != 0 {
		k = I
		r = K
		z = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	k = I
	r = K
	z = L
	goto c
p:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = m.G9
	cA = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[211])))
	if bi == cz {
		goto aq
	}
	cB = m.G33
	if bi != cB {
		goto ar
	}
aq:
	cC = Fn9022(m, c, bj)
	a = m.M
	j = cC
as:
	if j != 0 {
		goto at
	}
	k = d
	r = c
	z = 2277
	goto c
au:
	k = f
	r = 0
	z = 2274
	goto c
Z:
	if 1073741823 < F {
		goto H
	}
	bg = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	bh = m.G1
	Fn8890(m, bh+107103, 2274, bh+2197)
	a = m.M
	goto n
ad:
	I = G
	J = t
	K = 0
	L = 2274
	goto G
V:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
av:
	cs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ct = m.G27
	if cs == ct {
		goto aw
	}
	w = g
	o = 0
	a6 = b + 84
	a7 = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	c = Fn8876(m, w, a6, a7)
	a = m.M
	if o == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto I
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if c != 0 {
		goto ay
	}
	bN = 2276
	goto B
W:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto az
	}
	ch = m.G13
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, aE, ci)
	a = m.M
	if cj == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	aF = Fn8893(m, af)
	a = m.M
	if aF == 0 {
		goto k
	}
	e = aF
	goto v
X:
	cn = m.Env.PyObject_GetAttr(m, e, aG)
	a = m.M
	f = cn
	goto Y
aa:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	aP = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cr
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[210])))
	if aQ == ag {
		goto au
	}
	u = ag
	i = aQ
	v = f
	aR = b + 84
	aS = -2147483648
	goto ae
aw:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a2 + 1
aA:
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a3 + 1
aB:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto J
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	w = ah
	o = ai
	a6 = b + 80
	a7 = 2
	goto ax
ay:
	bc = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[206])))
	aj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[212])))
	cv = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cu, aj, cv)
	a = m.M
	if x == 0 {
		goto aC
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bd {
		d = x
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bd + 1
	d = x
	goto p
aC:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto aD
	}
	cw = m.G13
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, be, cx)
	a = m.M
	if cy == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bf = Fn8893(m, aj)
	a = m.M
	if bf != 0 {
		d = bf
		goto p
	}
	goto o
ar:
	cD = m.Env.PyObject_GetItem(m, c, bj)
	a = m.M
	j = cD
	goto as
at:
	cE = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[213])))
	cF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if bl == 0 {
		goto aE
	}
	cG = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, E, bk)
	a = m.M
	p = cG
aF:
	if p != 0 {
		goto aG
	}
	I = d
	J = j
	K = c
	L = 2277
	goto G
aE:
	cH = m.Env.PyObject_GetAttr(m, E, bk)
	a = m.M
	p = cH
	goto aF
aG:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = m.G27
	if cI == cJ {
		goto aH
	}
	y = d
	q = 0
	bq = b + 80 | 4
	br = -2147483645
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cL
	H = Fn8876(m, y, bq, br)
	a = m.M
	if q == 0 {
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto r
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	if H == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	bC = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[215])))
	cN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[216])))
	cO = m.Env.PyObject_SetItem(m, c, cM, cN)
	a = m.M
	if 0 <= cO {
		goto aJ
	}
	bK = 2278
	goto E
aH:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bm {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bm + 1
aK:
	bn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bn {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bn + 1
aL:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto O
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	y = ak
	q = al
	bq = b + 80
	br = 4
	goto aI
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bD <= 1073741823) {
		h = c
		goto b
	}
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	N = c
	an = bE
	ao = c
	goto C
}
func Fn9111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, cy, b, T, U, az, cz, cA, o, cB, aA, cC, aB, V, aC, cD int32
	var aD, cE, aE, W, aF, cF, aG, cG, aH, X, aI, cH, aJ, cI, aK, Y int32
	var aL, cJ, aM, cK, aN, cL, e, cM, aO, cN, aP, cO, aQ, cP, aR, cQ int32
	var p, H, cR, cS, cT, aS, aT, I, aU, aV, J, aW, aX, K, aY, aZ int32
	var L, a0, a1, a2, Z, N, aa, ab, ac, a3, cU, ad, cV, u, a4, a5 int32
	var cW, cX, cY, a6, c, a7, cZ, ae, c0, v, a8, a9, c1, c2, c3, ba int32
	var f, c4, bb, c5, af, c6, w, bc, bd, c7, c8, c9, be, g, da, db int32
	var ag, ah, bf, bg, bh, bi, x, bj, q, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, j, bt, dc, ai, dd, y, bu, bv, de, df, dg, bw, h, dh int32
	var bx, di, by, dj, dk, i, aj, ak, bz, bA, dl, dm, al, am, bB, bC int32
	var bD, bE, r, k, bF, bG, dn, l, bH, an, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, d, bQ, bR, bS, bT, do, dp, dq, dr, s, ao, bU, bV, bW int32
	var bX, ap, aq, ar, as, at, bY, bZ, b0, au, av, aw, ax, b1, b2, b3 int32
	var b4, b5, b6, b7, z, A, B, C, D, E, F, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, t, cm, n, O, cn, co, P int32
	var cp, cq, Q, cr, cs, R, ct, cu, S, cv, cw, G int32
	var cx, ds, dt, du int64
	_ = cT
	ay = 0
	cy = m.G0
	b = cy - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	T = m.G1
	ds = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = du
	if l3 == ay {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U <= -1 {
		goto a
	}
	if U == 0 {
		goto v
	}
	if l2 != 0 {
		goto w
	}
	az = 0
	cz = m.G1
	cA = Fn8994(m, l3, l1+l2<<2, b+32, b+64, az, U, cz+59496)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cA < az {
		goto U
	}
	if o != 0 {
		V = o
		goto V
	}
	cB = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aA {
		goto W
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aA + 1
W:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	V = aB
V:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aC != 0 {
		W = aC
		goto X
	}
	cD = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aD {
		goto Y
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aD + 1
Y:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	W = aE
X:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF != 0 {
		X = aF
		goto Z
	}
	cF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aG {
		goto aa
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aG + 1
aa:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	X = aH
Z:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aI != 0 {
		Y = aI
		goto ab
	}
	cH = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aJ {
		goto ac
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aJ + 1
ac:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	Y = aK
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aL != 0 {
		Z = aL
		N = V
		aa = W
		ab = X
		ac = Y
		goto x
	}
	cJ = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aM {
		goto ad
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aM + 1
ad:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	Z = aN
	N = V
	aa = W
	ab = X
	ac = Y
x:
	a3 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[206])))
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[220])))
	cV = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cU, ad, cV)
	a = m.M
	if u == 0 {
		goto ae
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		c = u
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a4 + 1
	c = u
y:
	a7 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[206])))
	ae = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[214])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, ae, c0)
	a = m.M
	if v == 0 {
		goto af
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		f = v
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a8 + 1
	f = v
z:
	c4 = m.G5
	if N == c4 {
		goto ag
	}
	bb = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[206])))
	af = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[221])))
	c6 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, c5, af, c6)
	a = m.M
	if w == 0 {
		goto ah
	}
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		g = w
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bc + 1
	g = w
A:
	da = *(*int32)(unsafe.Add(a, uint32(g)+4))
	db = m.G27
	if da == db {
		goto ai
	}
	x = g
	bj = -2147483647
	q = 0
	bk = b + 36
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	bl = Fn8876(m, x, bk, bj)
	a = m.M
	if q == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto B
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	if bl == 0 {
		goto e
	}
	j = bl
C:
	bt = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[206])))
	ai = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[222])))
	dd = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, dc, ai, dd)
	a = m.M
	if y == 0 {
		goto ak
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		h = y
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bu + 1
	h = y
D:
	dh = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[223])))
	di = *(*int32)(unsafe.Add(a, uint32(h)+4))
	by = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if by == 0 {
		goto al
	}
	dj = m.T0[by].(func(*base.Module, int32, int32) int32)(m, h, bx)
	a = m.M
	i = dj
am:
	aj = 2308
	if i != 0 {
		goto an
	}
	ak = 0
	z = ak
	A = h
	B = ak
	C = aj
	D = f
	E = ak
	F = j
ao:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto E
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if D == 0 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ca {
		goto f
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cb
	if cb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	if F == 0 {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cc {
		goto g
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cd
	if cd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	if z == 0 {
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ce {
		goto h
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cf
	if cf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	if A == 0 {
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cg {
		goto i
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ch
	if ch != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	if E == 0 {
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ci {
		goto j
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cj
	if cj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	if B == 0 {
		t = C
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ck {
		t = C
		goto b
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cl
	if cl != 0 {
		t = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = C
b:
	cm = m.G1
	Fn8890(m, cm+59481, t, cm+2197)
	a = m.M
	n = 0
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cn {
		goto l
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = co
	if co != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		goto m
	}
	cp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cp {
		goto m
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cq
	if cq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cr {
		goto n
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cs
	if cs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
n:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ct {
		goto o
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cu
	if cu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if S == 0 {
		G = n
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cv {
		G = n
		goto c
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cw
	if cw != 0 {
		G = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	G = n
c:
	m.G0 = b + 96
	return G
a:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aU {
		goto p
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aV
	if aV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aY {
		goto r
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aZ
	if aZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a0 {
		goto s
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a1
	if a1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	a2 = m.G1
	Fn8890(m, a2+59481, 2285, a2+2197)
	a = m.M
	G = 0
	goto c
U:
	if o == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 59496
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 27185
	cR = m.G10
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, H+122245, b)
	a = m.M
	goto a
v:
	if l2 != 0 {
		goto w
	}
	cL = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(cL)))
	if e < 1073741824 {
		goto ap
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cM
aq:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
ar:
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cO
as:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cP
F:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	Z = p
	N = p
	aa = p
	ab = p
	ac = p
	goto x
at:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = e + 4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	if 1073741819 < e {
		goto F
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = e + 5
	goto F
au:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e + 3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	if e != 1073741821 {
		goto at
	}
	goto as
av:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	if e < 1073741822 {
		goto au
	}
	goto ar
ap:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	if e != 1073741823 {
		goto av
	}
	goto aq
ae:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto G
	}
	cW = m.G13
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, a5, cX)
	a = m.M
	if cY != 0 {
		goto aw
	}
	t = 2305
	goto b
G:
	a6 = Fn8893(m, ad)
	a = m.M
	if a6 != 0 {
		c = a6
		goto y
	}
	t = 2305
	goto b
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
H:
	z = b2
	A = 0
	B = b3
	C = b4
	D = b5
	E = b6
	F = b7
	goto ao
t:
	b1 = 0
	b2 = au
	b3 = b1
	b4 = av
	b5 = aw
	b6 = b1
	b7 = ax
	goto H
I:
	b0 = 0
	au = b0
	av = bY
	aw = bZ
	ax = b0
	goto t
J:
	bY = 2306
	bZ = 0
	goto I
af:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto ax
	}
	c1 = m.G13
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, a9, c2)
	a = m.M
	if c3 == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	ba = Fn8893(m, ae)
	a = m.M
	if ba == 0 {
		goto J
	}
	f = ba
	goto z
e:
	bY = 2307
	bZ = f
	goto I
ag:
	bq = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < br {
		j = bq
		goto C
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = br + 1
	j = bs
	goto C
ah:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto ay
	}
	c7 = m.G13
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, bd, c8)
	a = m.M
	if c9 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	be = Fn8893(m, af)
	a = m.M
	if be == 0 {
		goto e
	}
	g = be
	goto A
ai:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bf {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bf + 1
az:
	bg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bg + 1
aA:
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	x = ag
	bj = 2
	q = ah
	bk = b + 32
	goto aj
L:
	au = 0
	av = 2308
	aw = f
	ax = j
	goto t
ak:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto aB
	}
	de = m.G13
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, bv, df)
	a = m.M
	if dg == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bw = Fn8893(m, ai)
	a = m.M
	if bw == 0 {
		goto L
	}
	h = bw
	goto D
al:
	dk = m.Env.PyObject_GetAttr(m, h, bx)
	a = m.M
	i = dk
	goto am
an:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	dl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dm = m.G27
	if dl == dm {
		goto aC
	}
	r = i
	k = 0
	bF = b + 32 | 4
	bG = -2147483648
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	dn = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[224])))
	if l == 0 {
		ap = r
		aq = aj
		ar = f
		as = k
		at = j
		goto N
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bH + 1
aE:
	an = m.Env.PyObject_Vectorcall(m, r, bF, bG, l)
	a = m.M
	if k == 0 {
		goto u
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		goto u
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bM {
		goto P
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	if an != 0 {
		goto aF
	}
	bO = 0
	ap = bO
	aq = aj
	ar = f
	as = bO
	at = j
N:
	b2 = 0
	b3 = ap
	b4 = aq
	b5 = ar
	b6 = as
	b7 = at
	goto H
aC:
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bB {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bB + 1
aG:
	bC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bC {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bC + 1
aH:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto Q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	r = al
	k = am
	bF = b + 32
	bG = 1
	goto aD
aF:
	bP = 2305
	d = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if d == 0 {
		au = an
		av = bP
		aw = f
		ax = j
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+52))
	bS = *(*int32)(unsafe.Add(a, uint32(bQ)+56))
	if bS == 0 {
		goto R
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT == 0 {
		goto R
	}
	do = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	s = do
S:
	if s != 0 {
		goto aI
	}
	ao = 0
	ap = d
	aq = bP
	ar = ao
	as = ao
	at = ao
	goto N
R:
	if bR == 0 {
		goto aJ
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if dp != 0 {
		dq = Fn8898(m, c, d)
		a = m.M
		s = dq
		goto S
	}
aJ:
	dr = Fn8899(m, c, d)
	a = m.M
	s = dr
	goto S
aI:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto T
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		n = s
		goto k
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		n = s
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = s
	goto k
}
func Fn9112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b2, b, aq, C, ar, V, as, W, at, X, au, b3, b4, Y, av int32
	var Z, aw, aa, ax, D, b5, b6, b7, b8, b9, ay, az, ab, ac, ca, ad int32
	var ae, l, n, cb, cc, cd, ce, aA, E, aB, aC, cf, af, cg, s, aD int32
	var aE, ch, ci, cj, aF, e, ck, aG, cl, aH, cm, cn, f, F, aI, co int32
	var cp, G, t, aJ, aK, aL, aM, aN, cq, aO, ag, aP, cr, aQ, u, i int32
	var v, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, g, a1, cs, ct, ah int32
	var ai, a2, a3, a4, a5, w, o, a6, a7, c, a8, a9, ba, bb, bc, cu int32
	var aj, cv, x, bd, be, cw, cx, cy, bf, bg, bh, d, bi, cz, cA, bj int32
	var cB, cC, cD, j, cE, bk, cF, bl, cG, cH, p, cI, cJ, ak, al, bm int32
	var bn, bo, bp, y, q, bq, br, cK, cL, H, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, cM, cN, cO, bD, bE, I, J, K, L, bF, bG int32
	var k, r, z, bH, bI, bJ, bK, bL, am, cP, N, an, ao, bM, bN, bO int32
	var h, O, bP, bQ, P, bR, bS, Q, bT, bU, A, R, cQ, cR, cS, S int32
	var bV, bW, T, bX, bY, U, bZ, b0, b1, B int32
	var cT, cU int64
	_, _ = b7, cS
	ap = 0
	b2 = m.G0
	b = b2 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aq = m.G1
	cT = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cU
	if l3 == ap {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto s
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 27185
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, D+122245, b)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bX {
		goto h
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bY
	if bY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bZ {
		goto i
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b0
	if b0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	b1 = m.G1
	Fn8890(m, b1+107385, 2325, b1+2197)
	a = m.M
	B = 0
f:
	m.G0 = b + 96
	return B
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 27185
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, R+122245, b+32)
	a = m.M
	goto d
S:
	A = n + 2
	goto a
T:
	A = n + 3
	goto a
U:
	A = l2 + ac
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E != aB {
		goto V
	}
	aC = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[206])))
	af = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[207])))
	cg = *(*int32)(unsafe.Add(a, uint32(af)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cf, af, cg)
	a = m.M
	if s == 0 {
		goto W
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		e = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aD + 1
	e = s
v:
	ck = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[225])))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aH == 0 {
		goto X
	}
	cm = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, aG)
	a = m.M
	f = cm
Y:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto Z
	}
	if 1073741823 < F {
		goto w
	}
	aI = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	co = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cp = m.G27
	if co != cp {
		goto aa
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ + 1
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aK + 1
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	aN = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cq
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[227])))
	if aO == 0 {
		goto ad
	}
	u = t
	i = aO
	v = G
	aR = b + 80
	aS = 1
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aT + 1
af:
	aU = m.Env.PyObject_Vectorcall(m, v, aR, aS, i)
	a = m.M
	if u == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if aU == 0 {
		goto k
	}
	h = aU
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bP {
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bQ
	if bQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		B = h
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bT {
		B = h
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU
	if bU != 0 {
		B = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	B = h
	goto f
A:
	ay = 3
	az = l2 & ay
	if az == ay {
		ae = l2
		goto ag
	}
	ab = b + 64 + l2<<2
	ac = 0
ah:
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ca == 0 {
		goto U
	}
	ad = ac + 1
	if az^ad != 3 {
		ab = ab + 4
		ac = ad
		goto ah
	}
	ae = l2 + ad
ag:
	if uint32(l2) < 3 {
		goto g
	}
	l = b + 64 + ae<<2
	n = ae
ai:
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if cb == 0 {
		A = n
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if cc != 0 {
		goto aj
	}
	A = n + 1
	goto a
P:
	b8 = m.G1
	b9 = Fn8994(m, l3, ar, b+80, b+64, l2, C, b8+107534)
	a = m.M
	if b9 < 0 {
		goto d
	}
	goto A
s:
	if l2 != 3 {
		goto R
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	goto g
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	b3 = m.G1
	b4 = Fn8994(m, l3, ar, b+80, b+64, l2, C, b3+107534)
	a = m.M
	if b4 < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto A
u:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto t
Q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < as {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	goto u
aj:
	cd = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if cd == 0 {
		goto S
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if ce == 0 {
		goto T
	}
	aA = n + 4
	if aA != 3 {
		l = l + 16
		n = aA
		goto ai
	}
	goto g
n:
	h = 0
	goto b
B:
	bO = m.G1
	Fn8890(m, bO+107385, bN, bO+2197)
	a = m.M
	goto n
k:
	bN = 2331
	goto B
C:
	if 1073741823 < an {
		h = N
		goto b
	}
	bM = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bM
	if bM != 0 {
		h = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	h = N
	goto b
D:
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	N = 0
	an = cP
	ao = am
	goto C
E:
	bL = m.G1
	Fn8890(m, bL+107385, bK, bL+2197)
	a = m.M
	am = c
	goto D
o:
	bK = 2334
	goto E
c:
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto F
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	bJ = m.G1
	Fn8890(m, bJ+107385, z, bJ+2197)
	a = m.M
	if r != 0 {
		am = r
		goto D
	}
	goto n
G:
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		k = I
		r = K
		z = L
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bG
	if bG != 0 {
		k = I
		r = K
		z = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	k = I
	r = K
	z = L
	goto c
p:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = m.G9
	cA = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[211])))
	if bi == cz {
		goto aq
	}
	cB = m.G33
	if bi != cB {
		goto ar
	}
aq:
	cC = Fn9022(m, c, bj)
	a = m.M
	j = cC
as:
	if j != 0 {
		goto at
	}
	k = d
	r = c
	z = 2334
	goto c
au:
	k = f
	r = 0
	z = 2331
	goto c
Z:
	if 1073741823 < F {
		goto H
	}
	bg = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	bh = m.G1
	Fn8890(m, bh+107385, 2331, bh+2197)
	a = m.M
	goto n
ad:
	I = G
	J = t
	K = 0
	L = 2331
	goto G
V:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
av:
	cs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ct = m.G27
	if cs == ct {
		goto aw
	}
	w = g
	o = 0
	a6 = b + 84
	a7 = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	c = Fn8876(m, w, a6, a7)
	a = m.M
	if o == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto I
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if c != 0 {
		goto ay
	}
	bN = 2333
	goto B
W:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto az
	}
	ch = m.G13
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, aE, ci)
	a = m.M
	if cj == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	aF = Fn8893(m, af)
	a = m.M
	if aF == 0 {
		goto k
	}
	e = aF
	goto v
X:
	cn = m.Env.PyObject_GetAttr(m, e, aG)
	a = m.M
	f = cn
	goto Y
aa:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	aP = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cr
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[227])))
	if aQ == ag {
		goto au
	}
	u = ag
	i = aQ
	v = f
	aR = b + 84
	aS = -2147483648
	goto ae
aw:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a2 + 1
aA:
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a3 + 1
aB:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto J
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	w = ah
	o = ai
	a6 = b + 80
	a7 = 2
	goto ax
ay:
	bc = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[206])))
	aj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[212])))
	cv = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cu, aj, cv)
	a = m.M
	if x == 0 {
		goto aC
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bd {
		d = x
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bd + 1
	d = x
	goto p
aC:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto aD
	}
	cw = m.G13
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, be, cx)
	a = m.M
	if cy == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bf = Fn8893(m, aj)
	a = m.M
	if bf != 0 {
		d = bf
		goto p
	}
	goto o
ar:
	cD = m.Env.PyObject_GetItem(m, c, bj)
	a = m.M
	j = cD
	goto as
at:
	cE = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[213])))
	cF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if bl == 0 {
		goto aE
	}
	cG = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, E, bk)
	a = m.M
	p = cG
aF:
	if p != 0 {
		goto aG
	}
	I = d
	J = j
	K = c
	L = 2334
	goto G
aE:
	cH = m.Env.PyObject_GetAttr(m, E, bk)
	a = m.M
	p = cH
	goto aF
aG:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = m.G27
	if cI == cJ {
		goto aH
	}
	y = d
	q = 0
	bq = b + 80 | 4
	br = -2147483645
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cL
	H = Fn8876(m, y, bq, br)
	a = m.M
	if q == 0 {
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto r
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	if H == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	bC = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[229])))
	cN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[226])))
	cO = m.Env.PyObject_SetItem(m, c, cM, cN)
	a = m.M
	if 0 <= cO {
		goto aJ
	}
	bK = 2335
	goto E
aH:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bm {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bm + 1
aK:
	bn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bn {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bn + 1
aL:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto O
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	y = ak
	q = al
	bq = b + 80
	br = 4
	goto aI
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bD <= 1073741823) {
		h = c
		goto b
	}
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	N = c
	an = bE
	ao = c
	goto C
}
func Fn9114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b2, b, aq, C, ar, V, as, W, at, X, au, b3, b4, Y, av int32
	var Z, aw, aa, ax, D, b5, b6, b7, b8, b9, ay, az, ab, ac, ca, ad int32
	var ae, l, n, cb, cc, cd, ce, aA, E, aB, aC, cf, af, cg, s, aD int32
	var aE, ch, ci, cj, aF, e, ck, aG, cl, aH, cm, cn, f, F, aI, co int32
	var cp, G, t, aJ, aK, aL, aM, aN, cq, aO, ag, aP, cr, aQ, u, i int32
	var v, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, g, a1, cs, ct, ah int32
	var ai, a2, a3, a4, a5, w, o, a6, a7, c, a8, a9, ba, bb, bc, cu int32
	var aj, cv, x, bd, be, cw, cx, cy, bf, bg, bh, d, bi, cz, cA, bj int32
	var cB, cC, cD, j, cE, bk, cF, bl, cG, cH, p, cI, cJ, ak, al, bm int32
	var bn, bo, bp, y, q, bq, br, cK, cL, H, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, cM, cN, cO, bD, bE, I, J, K, L, bF, bG int32
	var k, r, z, bH, bI, bJ, bK, bL, am, cP, N, an, ao, bM, bN, bO int32
	var h, O, bP, bQ, P, bR, bS, Q, bT, bU, A, R, cQ, cR, cS, S int32
	var bV, bW, T, bX, bY, U, bZ, b0, b1, B int32
	var cT, cU int64
	_, _ = b7, cS
	ap = 0
	b2 = m.G0
	b = b2 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aq = m.G1
	cT = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cU
	if l3 == ap {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto s
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 27185
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, D+122245, b)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bX {
		goto h
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bY
	if bY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bZ {
		goto i
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b0
	if b0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	b1 = m.G1
	Fn8890(m, b1+107268, 2344, b1+2197)
	a = m.M
	B = 0
f:
	m.G0 = b + 96
	return B
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 27185
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, R+122245, b+32)
	a = m.M
	goto d
S:
	A = n + 2
	goto a
T:
	A = n + 3
	goto a
U:
	A = l2 + ac
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E != aB {
		goto V
	}
	aC = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[206])))
	af = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[207])))
	cg = *(*int32)(unsafe.Add(a, uint32(af)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cf, af, cg)
	a = m.M
	if s == 0 {
		goto W
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		e = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aD + 1
	e = s
v:
	ck = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[225])))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aH == 0 {
		goto X
	}
	cm = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, aG)
	a = m.M
	f = cm
Y:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto Z
	}
	if 1073741823 < F {
		goto w
	}
	aI = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	co = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cp = m.G27
	if co != cp {
		goto aa
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ + 1
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aK + 1
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	aN = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cq
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[227])))
	if aO == 0 {
		goto ad
	}
	u = t
	i = aO
	v = G
	aR = b + 80
	aS = 1
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aT + 1
af:
	aU = m.Env.PyObject_Vectorcall(m, v, aR, aS, i)
	a = m.M
	if u == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if aU == 0 {
		goto k
	}
	h = aU
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bP {
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bQ
	if bQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		B = h
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bT {
		B = h
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU
	if bU != 0 {
		B = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	B = h
	goto f
A:
	ay = 3
	az = l2 & ay
	if az == ay {
		ae = l2
		goto ag
	}
	ab = b + 64 + l2<<2
	ac = 0
ah:
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ca == 0 {
		goto U
	}
	ad = ac + 1
	if az^ad != 3 {
		ab = ab + 4
		ac = ad
		goto ah
	}
	ae = l2 + ad
ag:
	if uint32(l2) < 3 {
		goto g
	}
	l = b + 64 + ae<<2
	n = ae
ai:
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if cb == 0 {
		A = n
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if cc != 0 {
		goto aj
	}
	A = n + 1
	goto a
P:
	b8 = m.G1
	b9 = Fn8994(m, l3, ar, b+80, b+64, l2, C, b8+107534)
	a = m.M
	if b9 < 0 {
		goto d
	}
	goto A
s:
	if l2 != 3 {
		goto R
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	goto g
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	b3 = m.G1
	b4 = Fn8994(m, l3, ar, b+80, b+64, l2, C, b3+107534)
	a = m.M
	if b4 < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto A
u:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto t
Q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < as {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	goto u
aj:
	cd = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if cd == 0 {
		goto S
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if ce == 0 {
		goto T
	}
	aA = n + 4
	if aA != 3 {
		l = l + 16
		n = aA
		goto ai
	}
	goto g
n:
	h = 0
	goto b
B:
	bO = m.G1
	Fn8890(m, bO+107268, bN, bO+2197)
	a = m.M
	goto n
k:
	bN = 2350
	goto B
C:
	if 1073741823 < an {
		h = N
		goto b
	}
	bM = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bM
	if bM != 0 {
		h = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	h = N
	goto b
D:
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	N = 0
	an = cP
	ao = am
	goto C
E:
	bL = m.G1
	Fn8890(m, bL+107268, bK, bL+2197)
	a = m.M
	am = c
	goto D
o:
	bK = 2353
	goto E
c:
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto F
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	bJ = m.G1
	Fn8890(m, bJ+107268, z, bJ+2197)
	a = m.M
	if r != 0 {
		am = r
		goto D
	}
	goto n
G:
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		k = I
		r = K
		z = L
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bG
	if bG != 0 {
		k = I
		r = K
		z = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	k = I
	r = K
	z = L
	goto c
p:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = m.G9
	cA = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[211])))
	if bi == cz {
		goto aq
	}
	cB = m.G33
	if bi != cB {
		goto ar
	}
aq:
	cC = Fn9022(m, c, bj)
	a = m.M
	j = cC
as:
	if j != 0 {
		goto at
	}
	k = d
	r = c
	z = 2353
	goto c
au:
	k = f
	r = 0
	z = 2350
	goto c
Z:
	if 1073741823 < F {
		goto H
	}
	bg = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	bh = m.G1
	Fn8890(m, bh+107268, 2350, bh+2197)
	a = m.M
	goto n
ad:
	I = G
	J = t
	K = 0
	L = 2350
	goto G
V:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
av:
	cs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ct = m.G27
	if cs == ct {
		goto aw
	}
	w = g
	o = 0
	a6 = b + 84
	a7 = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	c = Fn8876(m, w, a6, a7)
	a = m.M
	if o == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto I
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if c != 0 {
		goto ay
	}
	bN = 2352
	goto B
W:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto az
	}
	ch = m.G13
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, aE, ci)
	a = m.M
	if cj == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	aF = Fn8893(m, af)
	a = m.M
	if aF == 0 {
		goto k
	}
	e = aF
	goto v
X:
	cn = m.Env.PyObject_GetAttr(m, e, aG)
	a = m.M
	f = cn
	goto Y
aa:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	aP = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cr
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[227])))
	if aQ == ag {
		goto au
	}
	u = ag
	i = aQ
	v = f
	aR = b + 84
	aS = -2147483648
	goto ae
aw:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a2 + 1
aA:
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a3 + 1
aB:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto J
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	w = ah
	o = ai
	a6 = b + 80
	a7 = 2
	goto ax
ay:
	bc = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[206])))
	aj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[212])))
	cv = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cu, aj, cv)
	a = m.M
	if x == 0 {
		goto aC
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bd {
		d = x
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bd + 1
	d = x
	goto p
aC:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto aD
	}
	cw = m.G13
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, be, cx)
	a = m.M
	if cy == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bf = Fn8893(m, aj)
	a = m.M
	if bf != 0 {
		d = bf
		goto p
	}
	goto o
ar:
	cD = m.Env.PyObject_GetItem(m, c, bj)
	a = m.M
	j = cD
	goto as
at:
	cE = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[213])))
	cF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if bl == 0 {
		goto aE
	}
	cG = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, E, bk)
	a = m.M
	p = cG
aF:
	if p != 0 {
		goto aG
	}
	I = d
	J = j
	K = c
	L = 2353
	goto G
aE:
	cH = m.Env.PyObject_GetAttr(m, E, bk)
	a = m.M
	p = cH
	goto aF
aG:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = m.G27
	if cI == cJ {
		goto aH
	}
	y = d
	q = 0
	bq = b + 80 | 4
	br = -2147483645
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cL
	H = Fn8876(m, y, bq, br)
	a = m.M
	if q == 0 {
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto r
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	if H == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	bC = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[229])))
	cN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[230])))
	cO = m.Env.PyObject_SetItem(m, c, cM, cN)
	a = m.M
	if 0 <= cO {
		goto aJ
	}
	bK = 2354
	goto E
aH:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bm {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bm + 1
aK:
	bn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bn {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bn + 1
aL:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto O
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	y = ak
	q = al
	bq = b + 80
	br = 4
	goto aI
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bD <= 1073741823) {
		h = c
		goto b
	}
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	N = c
	an = bE
	ao = c
	goto C
}
