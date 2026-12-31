//go:build !arm64 && !amd64

package p110

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p109"
	"unsafe"
)

func Fn1649(m *base.Module) int32 {
	a := m.M
	var ab, b, z, c, q, ac, ad, ae, af, ag, A, r, ah, ai, aj, ak int32
	var al, B, s, am, an, ao, ap, aq, C, o, ar, as, at, au, av, aw int32
	var ax, D, k, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, E, p, aI int32
	var aJ, aK, aL, aM, aN, aO, F, l, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, G, g, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, H, n, bc, bd, be, bf, bg, bh, bi, bj, I, t, bk, bl, bm int32
	var bn, bo, J, u, bp, bq, br, bs, bt, K, v, bu, bv, bw, bx, by int32
	var L, i, bz, bA, bB, bC, bD, N, bE, bF, bG, bH, bI, O, j, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, P, d, bU, bV, bW, bX int32
	var bY, Q, R, bZ, b0, b1, b2, b3, b4, b5, b6, S, e, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, T, h, cl, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, U, f, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, V, W, X, x, Y, y int32
	var Z, aa, w int32
	var cM, cN int64
	ab = m.G0
	b = ab - 144
	m.G0 = b
	z = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		w = z
		goto b
	}
	q = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[2])))
	af = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[3])))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4])))
	A = Fn1660(m, b+76, b+80, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5]))) = A
	if A == 0 {
		goto a
	}
	r = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	al = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	B = Fn1660(m, b+72, b+80, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9]))) = B
	if B == 0 {
		goto a
	}
	s = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[12])))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13])))
	C = Fn1660(m, b+68, b+80, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14]))) = C
	if C == 0 {
		goto a
	}
	o = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	at = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[18])))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	D = Fn1660(m, b+64, b+80, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20]))) = D
	if D == 0 {
		goto a
	}
	k = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	E = Fn1660(m, b+60, b+80, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[29]))) = E
	if E == 0 {
		goto a
	}
	p = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	F = Fn1660(m, b+56, b+80, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[34]))) = F
	if F == 0 {
		goto a
	}
	l = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[38])))
	G = Fn1660(m, b+52, b+80, aW, aX, aY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[39]))) = G
	if G == 0 {
		goto a
	}
	g = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	H = Fn1660(m, b+48, b+80, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49]))) = H
	if H == 0 {
		goto a
	}
	n = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54])))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[55])))
	I = Fn1660(m, b+44, b+80, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[56]))) = I
	if I == 0 {
		goto a
	}
	t = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[2])))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[58])))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[59])))
	J = Fn1660(m, b+40, b+80, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[60]))) = J
	if J == 0 {
		goto a
	}
	u = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[62])))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[63])))
	K = Fn1660(m, b+36, b+80, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[64]))) = K
	if K == 0 {
		goto a
	}
	v = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[66])))
	by = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[67])))
	L = Fn1660(m, b+32, b+80, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[68]))) = L
	if L == 0 {
		goto a
	}
	i = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	N = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	bG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bI
	O = Fn1660(m, b+28, b+80, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77]))) = O
	if O == 0 {
		goto a
	}
	j = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	bR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84])))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bT
	P = Fn1660(m, b+24, b+80, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86]))) = P
	if P == 0 {
		goto a
	}
	d = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bY
	cM = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cM
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	S = Fn1660(m, b+20, b+80, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98]))) = S
	if S == 0 {
		goto a
	}
	e = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b7
	cN = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = cN
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	T = Fn1660(m, b+16, b+80, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104]))) = T
	if T == 0 {
		goto a
	}
	h = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108])))
	U = Fn1660(m, b+12, b+80, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109]))) = U
	if U == 0 {
		goto a
	}
	f = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	V = Fn1660(m, b+8, b+80, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113]))) = V
	if V == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		w = 0
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	x = 0
	if X == x {
		aa = x
		goto c
	}
	w = x
b:
	m.G0 = b + 144
	return w
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = aa
	goto b
a:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		w = z
		goto b
	}
	y = -1
	Z = Y + y
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		w = y
		goto b
	}
	aa = y
	goto c
}
func Fn2431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, b, K, bA, q, L, N, ad, O, ae, P, af, Q, ag, R, bB int32
	var bC, ah, r, ai, S, aj, s, ak, T, al, bD, am, bE, an, U, bF int32
	var t, bG, bH, bI, u, ao, ap, h, v, aq, ar, w, as, at, au, x int32
	var av, V, W, X, Y, aw, y, ax, Z, z, ay, aa, bJ, az, bK, aA int32
	var f, l, n, d, aB, g, bL, aC, bM, aD, bN, i, bO, aE, aF, aG int32
	var bP, bQ, bR, A, aH, aI, B, aJ, aK, C, aL, aM, aN, bS, aO, D int32
	var aP, bT, aQ, bU, aR, bV, bW, aS, bX, aT, bY, aU, bZ, b0, aV, b1 int32
	var b2, b3, b4, aW, aX, aY, aZ, b5, a0, b6, a1, b7, b8, c, E, a2 int32
	var a3, b9, ab, ca, o, a4, a5, cb, cc, cd, a6, j, ce, cf, F, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, ac, bj, bk, bl, bm int32
	var bn, bo, e, bp, k, G, bq, br, H, bs, bt, I, bu, bv, J, bw int32
	var bx, p int32
	var by, cg, ch int64
	_, _, _ = bI, bO, bR
	bz = m.G0
	b = bz - 112
	m.G0 = b
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	K = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	cg = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto e
	}
	if L == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 86993
	bO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto H
	}
	aE = i + 7696
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	if l2 < 1 {
		goto J
	}
	aF = 4
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	if l2 < 1 {
		goto L
	}
	aG = i + 29060
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	bP = m.G16
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, i+106516, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	aN = m.G1
	Fn2266(m, aN+82684, 578, aN+777)
	a = m.M
	p = 0
c:
	m.G0 = b + 112
	return p
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto j
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		p = k
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		p = k
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	if bx != 0 {
		p = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	p = k
	goto c
a:
	bp = m.G1
	Fn2266(m, bp+82684, e, bp+777)
	a = m.M
	k = 0
	goto i
s:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if aO < 0 {
		goto N
	}
	if 1073741823 < D {
		goto t
	}
	aP = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bT = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[118])))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bU)+76))
	if aR == 0 {
		goto O
	}
	bV = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, d, aQ, n)
	a = m.M
	aS = bV
P:
	if 0 <= aS {
		goto Q
	}
	e = 591
	goto a
R:
	bS = m.Env.PyObject_SetAttr(m, d, aC, g)
	a = m.M
	aO = bS
	goto s
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aB = 590
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		e = aB
		goto a
	}
	bL = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[117])))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bM)+76))
	if aD == 0 {
		goto R
	}
	bN = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, d, aC, g)
	a = m.M
	aO = bN
	goto s
n:
	h = 0
	switch l2 + -1 {
	case 0:
		V = h
		W = h
		X = h
		goto u
	case 1:
		at = h
		au = h
		goto v
	case 2:
		ar = h
		goto w
	case 3:
		goto S
	default:
		goto G
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
o:
	R = 0
	bB = m.G1
	bC = Fn2356(m, l3, l1+l2<<2, b+64, R, b+96, l2, L, bB+86993, R)
	a = m.M
	if bC < R {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ah != 0 {
		S = ah
		goto T
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	S = r
T:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		T = aj
		goto V
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	T = s
V:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al != 0 {
		U = al
		goto X
	}
	bD = m.G26
	am = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < am {
		goto Y
	}
	bE = m.G26
	*(*int32)(unsafe.Add(a, uint32(bE))) = am + 1
Y:
	an = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	U = an
X:
	if l2 != 0 {
		f = U
		l = T
		n = S
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bF != 0 {
		f = U
		l = T
		n = S
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107136
	bG = m.G16
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, t+106516, b+32)
	a = m.M
	goto e
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto o
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto p
r:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto q
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto r
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	if X != 0 {
		Z = X
		goto ae
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	Z = y
ae:
	if W != 0 {
		aa = W
		goto ag
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ay + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	aa = z
ag:
	if V != 0 {
		f = V
		l = aa
		n = Z
		goto d
	}
	bJ = m.G26
	az = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < az {
		goto ai
	}
	bK = m.G26
	*(*int32)(unsafe.Add(a, uint32(bK))) = az + 1
ai:
	aA = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	f = aA
	l = aa
	n = Z
	goto d
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = av + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	V = at
	W = au
	X = x
	goto u
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = as + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	at = ar
	au = w
	goto v
S:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aq + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	ar = v
	goto w
H:
	aE = i + 8377
	goto I
J:
	aF = 1
	goto K
L:
	aG = i + 107136
	goto M
x:
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	e = bo
	goto a
y:
	if aZ == 0 {
		goto m
	}
	b5 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[117])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if a1 == 0 {
		goto am
	}
	b7 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, d, a0)
	a = m.M
	c = b7
an:
	E = 594
	if c == 0 {
		e = E
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
ao:
	a3 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[119])))
	ab = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[120])))
	ca = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, b9, ab, ca)
	a = m.M
	if o == 0 {
		goto ap
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		j = o
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a4 + 1
	j = o
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, cf, b+64, int32(-2147483646), int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto A
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto B
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto C
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if F == 0 {
		e = E
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		k = bf
		goto i
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	k = bh
	goto i
N:
	if 1073741823 < D {
		e = aB
		goto a
	}
	aX = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	aY = 590
	if aX == 0 {
		bn = g
		bo = aY
		goto x
	}
	e = aY
	goto a
O:
	bW = m.Env.PyObject_SetAttr(m, d, aQ, n)
	a = m.M
	aS = bW
	goto P
Q:
	bX = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[122])))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bY)+76))
	if aU == 0 {
		goto aq
	}
	bZ = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, d, aT, l)
	a = m.M
	aV = bZ
ar:
	if 0 <= aV {
		goto as
	}
	e = 592
	goto a
aq:
	b0 = m.Env.PyObject_SetAttr(m, d, aT, l)
	a = m.M
	aV = b0
	goto ar
as:
	b1 = m.G26
	if f == b1 {
		goto D
	}
	b2 = m.G14
	if f == b2 {
		goto D
	}
	b3 = m.G5
	if f != b3 {
		goto at
	}
D:
	b4 = m.G26
	aZ = base.B2i32(f == b4)
	goto y
at:
	aW = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aW {
		aZ = aW
		goto y
	}
	e = 593
	goto a
E:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		e = E
		goto a
	}
	ac = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		bk = ac
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		e = E
		goto a
	}
	bk = bj
au:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	bm = 594
	if bl != 0 {
		e = bm
		goto a
	}
	bn = c
	bo = bm
	goto x
am:
	b8 = m.Env.PyObject_GetAttr(m, d, a0)
	a = m.M
	c = b8
	goto an
ap:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto av
	}
	cb = m.G20
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, a5, cc)
	a = m.M
	if cd == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	a6 = Fn2273(m, ab)
	a = m.M
	if a6 == 0 {
		goto E
	}
	j = a6
	goto z
}
func Fn3035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bm, b, ac, y, ad, I, ae, J, af, K, ag, L, bn, bo, N int32
	var ah, O, ai, P, aj, z, bp, bq, br, Q, bs, bt, ak, al, R, S int32
	var bu, T, U, k, l, bv, bw, bx, by, am, c, an, bz, bA, bB, ao int32
	var bC, ap, bD, bE, d, n, bF, q, bG, bH, bI, V, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, aq, ar, g, as, at, bR, h, au, bS, bT, f, av int32
	var aw, ax, ay, az, aA, aB, bU, aC, bV, aD, bW, bX, e, bY, bZ, b0 int32
	var b1, aE, aF, r, s, W, aG, aH, t, i, A, j, aI, aJ, aK, aL int32
	var aM, X, aN, aO, aP, aQ, Y, aR, aS, Z, aT, aU, aV, aW, b2, u int32
	var aX, aY, b3, b4, aZ, a0, a1, a2, a3, a4, v, o, aa, a5, a6, a7 int32
	var a8, p, B, a9, ba, C, bb, bc, D, bd, be, w, E, b5, b6, b7 int32
	var F, bf, bg, G, bh, bi, H, bj, bk, bl, x int32
	var b8, b9 int64
	_, _ = br, b7
	ab = 0
	bm = m.G0
	b = bm - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	if l3 == ab {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto r
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 563
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 29060
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, z+106516, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	bl = m.G1
	Fn2925(m, bl+462, 193, bl+873)
	a = m.M
	x = 0
d:
	m.G0 = b + 96
	return x
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if F == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 563
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 29060
	b5 = m.G16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, E+106516, b+32)
	a = m.M
	goto b
K:
	w = l + 2
	goto a
L:
	w = l + 3
	goto a
M:
	w = l2 + S
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
N:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bB = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[125])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ap == 0 {
		goto O
	}
	bD = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	d = bD
P:
	n = 0
	if d == n {
		r = n
		s = n
		goto k
	}
	bF = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[126])))
	bG = m.G5
	if q != bG {
		goto Q
	}
	bH = m.G5
	bI = m.G26
	if d != bH {
		goto f
	}
	g = bI
g:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bR = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[127])))
	if h == 0 {
		goto R
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = au + 1
S:
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[128])))
	f = m.Env.PyObject_VectorcallMethod(m, bT, b+80, int32(-2147483645), h)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if f != 0 {
		goto T
	}
	aB = m.G1
	Fn2925(m, aB+462, 207, aB+873)
	a = m.M
	p = 0
y:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		x = p
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		x = p
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		x = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	x = p
	goto d
z:
	ak = 3
	al = l2 & ak
	if al == ak {
		U = l2
		goto U
	}
	R = b + 64 + l2<<2
	S = 0
V:
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if bu == 0 {
		goto M
	}
	T = S + 1
	if al^T != 3 {
		R = R + 4
		S = T
		goto V
	}
	U = l2 + T
U:
	if uint32(l2) < 3 {
		goto e
	}
	k = b + 64 + U<<2
	l = U
W:
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if bv == 0 {
		w = l
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bw != 0 {
		goto X
	}
	w = l + 1
	goto a
H:
	Q = 0
	bs = m.G1
	bt = Fn3010(m, l3, ad, b+80, Q, b+64, l2, y, bs+563, Q)
	a = m.M
	if bt < Q {
		goto b
	}
	goto z
r:
	if l2 != 3 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	goto e
s:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = 0
	bn = m.G1
	bo = Fn3010(m, l3, ad, b+80, L, b+64, l2, y, bn+563, L)
	a = m.M
	if bo < L {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto z
t:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	goto s
I:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	goto t
X:
	bx = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bx == 0 {
		goto K
	}
	by = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if by == 0 {
		goto L
	}
	am = l + 4
	if am != 3 {
		k = k + 16
		l = am
		goto W
	}
	goto e
O:
	bE = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	d = bE
	goto P
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if o == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	p = aa
	goto y
B:
	a4 = m.G1
	Fn2925(m, a4+462, a2, a4+873)
	a = m.M
	v = f
	o = a3
	aa = 0
	goto n
C:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if aN == 0 {
		goto ae
	}
	aQ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[129])))
	aR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741824 <= aR {
		u = Y
		goto E
	}
	aU = aR
	aV = Y
	aW = aQ + 931692
af:
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	u = b2
E:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aX + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	aY = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aZ = m.Env.PyObject_VectorcallMethod(m, b4, b+80, int32(-2147483645), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if aZ == 0 {
		goto ah
	}
	v = f
	o = u
	aa = aZ
	goto n
h:
	if i == 0 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto p
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto q
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	aM = m.G1
	Fn2925(m, aM+462, A, aM+873)
	a = m.M
	X = 0
	if t != 0 {
		v = t
		o = X
		aa = X
		goto n
	}
	p = X
	goto y
k:
	W = 207
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		t = n
		i = r
		A = W
		j = s
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		t = n
		i = r
		A = W
		j = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = n
	i = r
	A = W
	j = s
	goto h
f:
	ar = m.Env.PyObject_RichCompare(m, d, q, int32(2))
	a = m.M
	if ar != 0 {
		g = ar
		goto g
	}
	r = d
	s = 0
	goto k
Q:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = m.G25
	if V == bJ {
		goto f
	}
	bK = m.G27
	if V != bK {
		goto ai
	}
	bL = m.G26
	if d == q {
		g = bL
		goto g
	}
	goto f
ai:
	bM = m.G33
	if V != bM {
		goto f
	}
	bN = m.G26
	if d == q {
		g = bN
		goto g
	}
	bO = m.G14
	bP = m.G26
	bQ = m.Env.PyUnicode_Equal(m, d, q)
	a = m.M
	if bQ != 0 {
		goto aj
	}
	aq = bO
ak:
	g = aq
	goto g
aj:
	aq = bP
	goto ak
R:
	r = 0
	s = g
	goto k
T:
	bU = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[129])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aD == 0 {
		goto al
	}
	bW = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	e = bW
am:
	if e != 0 {
		goto an
	}
	a2 = 208
	a3 = 0
	goto B
al:
	bX = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	e = bX
	goto am
an:
	bY = m.G26
	if e == bY {
		goto G
	}
	bZ = m.G14
	if e == bZ {
		goto G
	}
	b0 = m.G5
	if e != b0 {
		goto ao
	}
G:
	b1 = m.G26
	aN = base.B2i32(e == b1)
	goto C
ao:
	aE = 0
	aF = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aE <= aF {
		aN = aF
		goto C
	}
	t = f
	i = e
	A = 208
	j = aE
	goto h
ae:
	aS = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[132])))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aT {
		u = Z
		goto E
	}
	aU = aT
	aV = Z
	aW = aS + 931432
	goto af
ah:
	a2 = 209
	a3 = u
	goto B
}
func Fn3671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, b, h, bo, Q, R, Z, S, aa, bp, bq, ab, br, ac, bs, ad int32
	var l, ae, bt, af, bu, ag, n, ah, bv, ai, bw, aj, o, ak, bx, al int32
	var by, am, p, an, bz, ao, bA, ap, q, aq, bB, ar, bC, as, r, bD int32
	var T, bE, U, at, V, au, bF, s, bG, av, bH, bI, bJ, aw, bK, bL int32
	var bM, f, bN, ax, bO, ay, bP, t, az, bQ, u, bR, bS, bT, d, v int32
	var w, x, y, z, bU, aA, i, g, bV, aB, bW, bX, c, W, aC, X int32
	var bY, e, aD, bZ, b0, aE, aF, aG, aH, aI, aJ, aK, Y, aL, aM, aN int32
	var aO, j, aP, aQ, aR, aS, aT, aU, A, aV, aW, B, aX, aY, C, aZ int32
	var a0, D, a1, a2, E, a3, a4, a5, F, b1, b2, b3, G, a6, a7, H int32
	var a8, a9, I, ba, bb, J, bc, bd, K, be, bf, L, bg, bh, N, bi int32
	var bj, O, bk, bl, bm, k int32
	var P, b4, b5, b6, b7 int64
	_, _ = bT, b3
	bn = m.G0
	b = bn - 144
	m.G0 = b
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	h = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	b4 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto e
	}
	if Q == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 47486
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29060
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, u+106516, b)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if H == 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a9
	if a9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if I == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if J == 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bc {
		goto h
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bd
	if bd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if K == 0 {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if L == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if N == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if O == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	bm = m.G1
	Fn3552(m, bm+47456, 218, bm+3459)
	a = m.M
	k = 0
c:
	m.G0 = b + 144
	return k
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a6 {
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a7
	if a7 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 47486
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 29060
	b1 = m.G16
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, F+106516, b+32)
	a = m.M
	goto e
d:
	bU = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[138])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+116))
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aB == 0 {
		goto E
	}
	bW = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, g, aA)
	a = m.M
	c = bW
F:
	if c == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		X = W
		goto G
	}
	aC = W + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	X = aC
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bY = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[139])))
	if e == 0 {
		goto H
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aD + 1
I:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[140])))
	aE = m.Env.PyObject_VectorcallMethod(m, b0, b+64, int32(-2147483646), e)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if aE == 0 {
		goto a
	}
	j = aE
J:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if i == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	A = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if A == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if B == 0 {
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto o
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if C == 0 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	D = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if D == 0 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if E == 0 {
		k = j
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		k = j
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	k = j
	goto c
r:
	if l2 != 2 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = at + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	bF = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(bF)))
	if s < 1073741824 {
		goto M
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
A:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bI
	bJ = m.G26
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aw {
		goto N
	}
	bK = m.G26
	*(*int32)(unsafe.Add(a, uint32(bK))) = aw + 1
N:
	bL = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL
	bM = m.G14
	f = *(*int32)(unsafe.Add(a, uint32(bM)))
	if f < 1073741824 {
		goto O
	}
	bN = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bN
P:
	bO = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bO
B:
	t = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t
	az = m.G5
	bQ = m.G26
	d = az
	v = t
	w = az
	x = bQ
	y = t
	z = t
	goto d
s:
	bp = m.G1
	bq = Fn3650(m, l3, l1+l2<<2, b+64, b+112, l2, Q, bp+47486)
	a = m.M
	if bq < 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ab != 0 {
		l = ab
		goto Q
	}
	br = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ac {
		goto R
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = ac + 1
R:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	l = ad
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ae != 0 {
		n = ae
		goto S
	}
	bt = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < af {
		goto T
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = af + 1
T:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	n = ag
S:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ah != 0 {
		o = ah
		goto U
	}
	bv = m.G26
	ai = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ai {
		goto V
	}
	bw = m.G26
	*(*int32)(unsafe.Add(a, uint32(bw))) = ai + 1
V:
	aj = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aj
	o = aj
U:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ak != 0 {
		p = ak
		goto W
	}
	bx = m.G14
	al = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < al {
		goto X
	}
	by = m.G14
	*(*int32)(unsafe.Add(a, uint32(by))) = al + 1
X:
	am = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	p = am
W:
	an = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if an != 0 {
		q = an
		goto Y
	}
	bz = m.G14
	ao = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ao {
		goto Z
	}
	bA = m.G14
	*(*int32)(unsafe.Add(a, uint32(bA))) = ao + 1
Z:
	ap = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	q = ap
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aq != 0 {
		r = aq
		goto aa
	}
	bB = m.G14
	ar = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ar {
		goto ab
	}
	bC = m.G14
	*(*int32)(unsafe.Add(a, uint32(bC))) = ar + 1
ab:
	as = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = as
	r = as
aa:
	if 1 < uint32(l2) {
		d = l
		v = r
		w = n
		x = o
		y = p
		z = q
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bD == 0 {
		a5 = l2
		goto u
	}
	T = l2 + 1
	if T == 2 {
		d = l
		v = r
		w = n
		x = o
		y = p
		z = q
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+112+T<<2)))
	if bE == 0 {
		a5 = T
		goto u
	}
	d = l
	v = r
	w = n
	x = o
	y = p
	z = q
	goto d
t:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aa {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aa + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	goto s
C:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Z {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = Z + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	goto t
M:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	if s == 1073741823 {
		goto A
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = s + 2
	goto A
ae:
	ay = m.G14
	*(*int32)(unsafe.Add(a, uint32(ay))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ay
	if 1073741821 < f {
		goto B
	}
	bP = m.G14
	*(*int32)(unsafe.Add(a, uint32(bP))) = f + 3
	goto B
O:
	ax = m.G14
	*(*int32)(unsafe.Add(a, uint32(ax))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ax
	if f != 1073741823 {
		goto ae
	}
	goto P
E:
	bX = m.Env.PyObject_GetAttr(m, g, aA)
	a = m.M
	c = bX
	goto F
a:
	aO = m.G1
	Fn3552(m, aO+47456, 234, aO+3459)
	a = m.M
	j = 0
	goto J
H:
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		aM = Y
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL
af:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn4466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bi, b, ac, w, ad, K, ae, L, af, N, ag, bj, bk, O, ah int32
	var P, ai, Q, aj, x, bl, bm, bn, bo, bp, ak, al, R, S, bq, T int32
	var U, h, i, br, bs, bt, bu, am, an, y, bv, V, bw, l, ao, ap int32
	var bx, by, bz, aq, e, ar, z, as, f, W, bA, at, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, n, g, bN, bO, o, A, au, bP int32
	var bQ, p, av, aw, ax, ay, az, aA, aB, aC, bR, X, bS, q, aD, aE int32
	var bT, bU, bV, aF, aG, aH, aI, aJ, d, aK, bW, Y, bX, r, aL, aM int32
	var bY, bZ, b0, aN, j, b1, b2, Z, aa, aO, aP, aQ, aR, s, k, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, B, C, c, a4, t int32
	var D, a5, a6, E, a7, a8, F, a9, ba, u, G, b3, b4, b5, H, bb int32
	var bc, I, bd, be, J, bf, bg, bh, v int32
	var b6, b7 int64
	_, _ = bn, b5
	ab = 0
	bi = m.G0
	b = bi - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ac = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == ab {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto o
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 63671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 29060
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, x+106516, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bh = m.G1
	Fn4343(m, bh+63637, 132, bh+2051)
	a = m.M
	v = 0
e:
	m.G0 = b + 96
	return v
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bc
	if bc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 63671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29060
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, G+106516, b+32)
	a = m.M
	goto c
H:
	u = i + 2
	goto b
I:
	u = i + 3
	goto b
J:
	u = l2 + S
	goto b
f:
	an = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bv = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[143])))
	V = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[144])))
	bw = *(*int32)(unsafe.Add(a, uint32(V)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bv, V, bw)
	a = m.M
	if l == 0 {
		goto K
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		e = l
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ao + 1
	e = l
r:
	ar = m.Env.PyObject_IsInstance(m, y, e)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == -1 {
		goto L
	}
	if 1073741823 < z {
		goto s
	}
	as = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if ar != 0 {
		goto M
	}
	f = *(*int32)(unsafe.Add(a, uint32(y)+4))
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bA = m.G33
	if W != bA {
		goto N
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		g = f
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
	bB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n = bB
j:
	if n != 0 {
		g = n
		goto t
	}
	c = 135
a:
	a4 = m.G1
	Fn4343(m, a4+63637, c, a4+2051)
	a = m.M
	t = 0
O:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		v = t
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		v = t
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		v = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = t
	goto e
u:
	ak = 3
	al = l2 & ak
	if al == ak {
		U = l2
		goto P
	}
	R = b + 80 + l2<<2
	S = 0
Q:
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	if bq == 0 {
		goto J
	}
	T = S + 1
	if al^T != 3 {
		R = R + 4
		S = T
		goto Q
	}
	U = l2 + T
P:
	if uint32(l2) < 3 {
		goto f
	}
	h = b + 80 + U<<2
	i = U
R:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if br == 0 {
		u = i
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bs != 0 {
		goto S
	}
	u = i + 1
	goto b
E:
	bo = m.G1
	bp = Fn4449(m, l3, ad, b+64, b+80, l2, w, bo+63671)
	a = m.M
	if bp < 0 {
		goto c
	}
	goto u
o:
	if l2 != 3 {
		goto G
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	goto f
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	bj = m.G1
	bk = Fn4449(m, l3, ad, b+64, b+80, l2, w, bj+63671)
	a = m.M
	if bk < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto p
F:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto q
S:
	bt = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bt == 0 {
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bu == 0 {
		goto I
	}
	am = i + 4
	if am != 3 {
		h = h + 16
		i = am
		goto R
	}
	goto f
K:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto v
	}
	bx = m.G20
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, ap, by)
	a = m.M
	if bz != 0 {
		goto Z
	}
	c = 134
	goto a
v:
	aq = Fn4346(m, V)
	a = m.M
	if aq != 0 {
		e = aq
		goto r
	}
	c = 134
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
g:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = C
	goto a
m:
	aK = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[143])))
	Y = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[145])))
	bX = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bW, Y, bX)
	a = m.M
	if r == 0 {
		goto aa
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		j = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aL + 1
	j = r
w:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b2 = m.G32
	if b1 == b2 {
		goto ab
	}
	s = d
	k = 0
	aS = b + 68
	aT = -2147483646
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aU = Fn4342(m, s, aS, aT)
	a = m.M
	if k == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto x
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto y
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if aU != 0 {
		t = aU
		goto O
	}
	c = 136
	goto a
ad:
	if A <= 1073741823 {
		goto ae
	}
	c = 135
	goto a
L:
	if z <= 1073741823 {
		goto af
	}
	c = 134
	goto a
M:
	aC = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[143])))
	X = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[146])))
	bS = *(*int32)(unsafe.Add(a, uint32(X)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bR, X, bS)
	a = m.M
	if q == 0 {
		goto ag
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		d = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aD + 1
	d = q
	goto m
t:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[147])))
	o = m.Env.PyUnicode_Concat(m, bO, g)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if o == 0 {
		goto ad
	}
	if 1073741823 < A {
		goto z
	}
	au = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	bP = m.G34
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	p = Fn4342(m, bQ, b+68, -2147483647)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto A
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	ax = 135
	if p == 0 {
		c = ax
		goto a
	}
	ay = 0
	Fn4375(m, p, ay, ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		c = ax
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	aB = 135
	if aA == 0 {
		B = p
		C = aB
		goto g
	}
	c = aB
	goto a
N:
	bC = m.G27
	if W == bC {
		bD = m.G27
		bE = *(*int32)(unsafe.Add(a, uint32(bD)+44))
		bF = m.T0[bE].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		n = bF
		goto j
	}
	bG = m.G25
	if W == bG {
		bH = m.G25
		bI = *(*int32)(unsafe.Add(a, uint32(bH)+44))
		bJ = m.T0[bI].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		n = bJ
		goto j
	}
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[148])))
	bM = m.Env.PyObject_Format(m, f, bL)
	a = m.M
	n = bM
	goto j
ag:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto B
	}
	bT = m.G20
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aE, bU)
	a = m.M
	if bV != 0 {
		goto ah
	}
	c = 136
	goto a
B:
	aF = Fn4346(m, X)
	a = m.M
	if aF != 0 {
		d = aF
		goto m
	}
	c = 136
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
af:
	aG = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	aH = 134
	if aG == 0 {
		B = e
		C = aH
		goto g
	}
	c = aH
	goto a
ae:
	aI = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	aJ = 135
	if aI != 0 {
		c = aJ
		goto a
	}
	B = g
	C = aJ
	goto g
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a1 <= 1073741823 {
		goto ai
	}
	c = 136
	goto a
aa:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto aj
	}
	bY = m.G20
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aM, bZ)
	a = m.M
	if b0 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aN = Fn4346(m, Y)
	a = m.M
	if aN == 0 {
		goto C
	}
	j = aN
	goto w
ab:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aO + 1
ak:
	aP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aP {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aP + 1
al:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto D
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	s = Z
	k = aa
	aS = b + 64
	aT = 3
	goto ac
ai:
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	a3 = 136
	if a2 != 0 {
		c = a3
		goto a
	}
	B = d
	C = a3
	goto g
}
func Fn4951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, bH, b, bI, T, U, al, bJ, bK, r, J, bL, bM, bN, K, am int32
	var s, an, c, ao, L, bO, bP, bQ, ap, aq, ar, bR, bS, as, at, N int32
	var au, bT, av, aw, ax, d, V, ay, az, i, h, f, bU, bV, aA, bW int32
	var W, aB, X, aC, Y, aD, Z, aE, aF, bX, bY, bZ, aG, aH, aI, aJ int32
	var e, A, aK, aL, aM, b0, aa, b1, B, aN, aO, b2, b3, b4, aP, j int32
	var b5, b6, ab, ac, aQ, aR, aS, aT, C, aU, x, aV, aW, g, aX, aY int32
	var aZ, a0, ad, a1, a2, a3, a4, a5, b7, a6, b8, ae, b9, D, a7, a8 int32
	var ca, cb, cc, a9, k, cd, ce, af, ag, ba, bb, bc, bd, be, E, bf int32
	var y, bg, z, bh, bi, bj, bk, bl, cf, bm, bn, bo, O, bp, cg, ch int32
	var ci, ah, ai, bq, br, bs, bt, l, n, t, o, p, bu, bv, bw, bx int32
	var F, G, H, by, cj, aj, P, Q, R, bz, u, v, w, bA, bB, bC int32
	var bD, q, S, bE, bF, bG, I int32
	var ck int64
	_, _ = bN, bQ
	ak = 0
	bH = m.G0
	b = bH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	bI = m.G1
	ck = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ck
	if l3 == ak {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto a
	}
	if T == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 21326
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 107136
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, L+106516, b)
	a = m.M
a:
	bG = m.G1
	Fn4659(m, bG+21299, 227, bG+1823)
	a = m.M
	I = 0
c:
	m.G0 = b + 64
	return I
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if S == 0 {
		I = q
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		I = q
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		I = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	I = q
	goto c
J:
	ar = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bR = m.G11
	if ar == bR {
		goto K
	}
	bS = m.G13
	if ar != bS {
		goto L
	}
K:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		at = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = as + 1
	at = 0
M:
	ax = 0
	d = s
	V = at
N:
	ay = b + 60
	az = 0
	i = ax
	h = az
	f = az
d:
	if V != 0 {
		goto O
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G11
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bU != bV {
		goto P
	}
	if aA <= i {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(bW+i<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(W)))
	if aB < 1073741824 {
		Y = W
		aD = aB
		goto r
	}
	Z = W
s:
	e = Z
	A = i + 1
Q:
	if h == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	aM = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[150])))
	aa = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[151])))
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, b0, aa, b1)
	a = m.M
	if B == 0 {
		goto R
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		j = B
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aN + 1
	j = B
t:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b6 = m.G32
	if b5 == b6 {
		goto S
	}
	C = j
	aU = -2147483647
	x = 0
	aV = ay
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aW = 0
	g = Fn4655(m, C, aV, aU, aW)
	a = m.M
	if x == aW {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto u
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	ad = 0
	if g != 0 {
		goto U
	}
	l = ad
	n = e
	t = d
	o = 230
	p = f
f:
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bu {
		goto v
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	if bv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	if l == 0 {
		F = n
		G = o
		H = p
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		F = n
		G = o
		H = p
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		F = n
		G = o
		H = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	F = n
	G = o
	H = p
g:
	by = m.G1
	Fn4659(m, by+21299, G, by+1823)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = cj
	P = 0
	Q = F
	R = H
V:
	if 1073741823 < aj {
		u = P
		v = Q
		w = R
		goto j
	}
	bz = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		u = P
		v = Q
		w = R
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = P
	v = Q
	w = R
j:
	if v == 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bA {
		goto k
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bB
	if bB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	if w == 0 {
		q = u
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		q = u
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		q = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = u
	goto b
W:
	if r == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
l:
	an = 0
	c = m.Env.PyList_New(m, an)
	a = m.M
	if c != 0 {
		goto J
	}
	ao = m.G1
	Fn4659(m, ao+21299, 228, ao+1823)
	a = m.M
	q = an
	goto b
p:
	if l2 != 1 {
		goto I
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	s = K
	goto l
q:
	bJ = m.G1
	bK = Fn4926(m, l3, l1+l2<<2, b+56, b+52, l2, T, bJ+21326)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bK < 0 {
		goto W
	}
	if l2 != 0 {
		s = r
		goto l
	}
	if r != 0 {
		s = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 21326
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 107136
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, J+106516, b+32)
	a = m.M
	goto a
H:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	goto q
w:
	l = 0
	n = bq
	t = br
	o = bs
	p = bt
	goto f
L:
	N = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if N == 0 {
		au = 0
		F = au
		G = 229
		H = au
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bT)+112))
	if av != 0 {
		ax = -1
		d = N
		V = av
		goto N
	}
	aw = 0
	bq = aw
	br = N
	bs = 229
	bt = aw
	goto w
x:
	l = 0
	n = e
	t = d
	o = 230
	p = f
	goto f
m:
	l = ah
	n = e
	t = d
	o = ai
	p = g
	goto f
y:
	ah = ad
	ai = 231
	goto m
Z:
	l = ad
	n = e
	t = d
	o = 233
	p = ci
	goto f
e:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI <= 1073741823 {
		goto aa
	}
	u = c
	v = h
	w = f
	goto j
O:
	aE = m.T0[V].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aE != 0 {
		e = aE
		A = i
		goto Q
	}
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto e
	}
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = Fn4694(m, aF, bY)
	a = m.M
	if bZ != 0 {
		goto ab
	}
	bq = h
	br = d
	bs = 229
	bt = f
	goto w
r:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aD + 1
	Z = Y
	goto s
P:
	if aA <= i {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+16+i<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aC {
		Z = X
		goto s
	}
	Y = X
	aD = aC
	goto r
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
aa:
	aJ = aI + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	aj = aJ
	P = c
	Q = h
	R = f
	goto V
R:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto ac
	}
	b2 = m.G20
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aO, b3)
	a = m.M
	if b4 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aP = Fn4666(m, aa)
	a = m.M
	if aP == 0 {
		goto x
	}
	j = aP
	goto t
S:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
ad:
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aR {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aR + 1
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	C = ab
	aU = 2
	x = ac
	aV = b + 56
	goto T
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
af:
	if f == 0 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	b7 = m.G5
	if g == b7 {
		goto ag
	}
	a6 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[150])))
	ae = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[152])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, b8, ae, b9)
	a = m.M
	if D == 0 {
		goto ah
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		k = D
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a7 + 1
	k = D
C:
	cd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ce = m.G32
	if cd == ce {
		goto ai
	}
	be = -2147483647
	E = k
	bf = ay
	y = 0
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	bg = 0
	z = Fn4655(m, E, bf, be, bg)
	a = m.M
	if y == bg {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	bl = 231
	if z != 0 {
		goto ak
	}
	ah = 0
	ai = bl
	goto m
E:
	ch = m.Env.PyList_Append(m, c, e)
	a = m.M
	ci = m.G5
	if ch != -1 {
		i = A
		h = e
		f = g
		goto d
	}
	goto Z
F:
	i = A
	h = e
	f = g
	goto d
ag:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bo <= O {
		goto E
	}
	if O <= bo>>1 {
		goto E
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bp + 1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O + 1
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cg+O<<2))) = e
	goto F
ah:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto am
	}
	ca = m.G20
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, a8, cb)
	a = m.M
	if cc == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	a9 = Fn4666(m, ae)
	a = m.M
	if a9 == 0 {
		goto y
	}
	k = a9
	goto C
ai:
	af = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ba {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ba + 1
an:
	bb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bb {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bb + 1
ao:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	be = 2
	E = af
	bf = b + 56
	y = ag
	goto aj
ak:
	cf = m.Env.PyList_Extend(m, c, z)
	a = m.M
	if cf == -1 {
		ah = z
		ai = bl
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		i = A
		h = e
		f = g
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		i = A
		h = e
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto F
}
func Fn5139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bH, b, bI, Q, R, aj, bJ, bK, o, B, bL, bM, bN, C, ak int32
	var d, al, am, bO, S, bP, u, an, D, bQ, bR, bS, ao, ap, aq, bT int32
	var bU, bV, ar, T, as, f, bW, bX, E, F, at, au, av, aw, ax, v int32
	var r, ay, bY, c, az, aA, aB, aC, aD, aE, aF, aG, aH, bZ, aI, b0 int32
	var b1, b2, aJ, b3, b4, aK, b5, aL, aM, aN, aO, p, aP, aQ, aR, b6 int32
	var b7, U, V, aS, aT, b8, G, H, w, W, X, g, aU, aV, s, h int32
	var i, b9, x, aW, aX, e, aY, aZ, a0, a1, a2, a3, a4, ca, cb, cc int32
	var cd, j, q, a5, t, a6, a7, a8, a9, ba, ce, bb, bc, bd, be, bf int32
	var bg, bh, bi, Y, Z, bj, bk, bl, bm, bn, bo, bp, aa, ab, ac, ad int32
	var y, ae, af, I, bq, z, J, br, bs, K, bt, bu, bv, bw, bx, by int32
	var bz, cf, ag, ah, L, N, O, bA, k, l, n, bB, bC, bD, bE, P int32
	var bF, bG, A int32
	var cg int64
	_, _, _ = bN, bS, b2
	ai = 0
	bH = m.G0
	b = bH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	bI = m.G1
	cg = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cg
	if l3 == ai {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto a
	}
	if Q == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D + 26184
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D + 107136
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, D+106516, b+16)
	a = m.M
a:
	as = m.G1
	Fn5071(m, as+26167, 115, as+1482)
	a = m.M
	A = 0
c:
	m.G0 = b + 96
	return A
b:
	if l == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bB {
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bC
	if bC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if n == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		A = k
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		A = k
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		A = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	A = k
	goto c
s:
	if 1073741823 < ah {
		k = L
		l = N
		n = O
		goto b
	}
	bA = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bA
	if bA != 0 {
		k = L
		l = N
		n = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	k = L
	l = N
	n = O
	goto b
t:
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J == 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto g
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	if y == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	if z == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	bz = m.G1
	Fn5071(m, bz+26167, bq, bz+1482)
	a = m.M
	if I != 0 {
		goto O
	}
	k = 0
	l = ae
	n = af
	goto b
k:
	ad = 0
	y = ad
	ae = aa
	af = ad
	I = ab
	bq = ac
	z = ad
	goto t
P:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	bZ = m.G5
	if d != bZ {
		goto Q
	}
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI + 21168
	b0 = m.G4
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, aI+106776, b)
	a = m.M
	aQ = aH
R:
	aa = aQ
	ab = c
	ac = 121
	goto k
u:
	aa = 0
	ab = aF
	ac = aG
	goto k
v:
	aF = aE
	aG = 118
	goto u
w:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bX = m.G32
	if bW == bX {
		goto S
	}
	ax = b + 76
	v = f
	r = 0
	ay = -2147483647
T:
	bY = m.G13
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	c = Fn5078(m, v, ax, ay)
	a = m.M
	if r == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if c != 0 {
		goto P
	}
	aE = aB
	goto v
U:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto y
	}
	bT = m.G20
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aq, bU)
	a = m.M
	if bV != 0 {
		goto V
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	aE = ar
	goto v
W:
	if o == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
m:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	am = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[154])))
	S = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[155])))
	bP = *(*int32)(unsafe.Add(a, uint32(S)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bO, S, bP)
	a = m.M
	if u == al {
		goto U
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	f = u
	goto w
q:
	if l2 != 1 {
		goto N
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ak + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	d = C
	goto m
r:
	bJ = m.G1
	bK = Fn5123(m, l3, l1+l2<<2, b+72, b+68, l2, Q, bJ+26184)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bK < 0 {
		goto W
	}
	if l2 != 0 {
		d = o
		goto m
	}
	if o != 0 {
		d = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B + 26184
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B + 107136
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, B+106516, b+48)
	a = m.M
	goto a
M:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto r
y:
	T = Fn5086(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	if T != 0 {
		f = T
		goto w
	}
	aF = 0
	aG = 118
	goto u
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
S:
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = at + 1
aa:
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = au + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	ax = b + 72
	v = F
	r = E
	ay = 2
	goto T
A:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	h = s
	i = s
ac:
	b9 = Fn5140(m, g, aU, b+84, b+88, b+92, aV)
	a = m.M
	switch b9 + 1 {
	case 0:
		bj = 0
		bk = h
		bl = i
		bm = 121
		bn = s
		goto ad
	case 1:
		goto ae
	default:
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if h == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if i == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a0 + 1
af:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+56))
	if a3 == 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if a4 == 0 {
		goto B
	}
	ca = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	j = ca
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	if j == 0 {
		goto D
	}
	q = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if q == 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a5 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = x
	t = m.Env.PyNumber_InPlaceAdd(m, j, q)
	a = m.M
	if t == 0 {
		Y = q
		Z = s
		goto E
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	ba = 0
	ce = m.Env.PyObject_SetItem(m, c, e, t)
	a = m.M
	if ba <= ce {
		goto ah
	}
	Y = ba
	Z = t
E:
	bj = Y
	bk = x
	bl = e
	bm = 122
	bn = Z
ad:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	y = bj
	ae = bk
	af = bl
	I = c
	bq = bm
	z = bn
	goto t
I:
	g = p
	aU = 0
	aV = aO
	goto A
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	if w != 0 {
		g = w
		aU = W
		aV = X
		goto A
	}
	aa = 0
	ab = c
	ac = 121
	goto k
d:
	w = G
	W = H
	X = 0
	goto p
ai:
	b8 = m.Env.PyObject_GetIter(m, d)
	a = m.M
	G = b8
	H = 0
	goto d
aj:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b6 = m.G13
	if aR == b6 {
		goto I
	}
	b7 = m.G11
	if aR == b7 {
		goto I
	}
	U = m.Env.PyObject_GetIter(m, p)
	a = m.M
	V = 0
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		G = U
		H = V
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		G = U
		H = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	G = U
	H = V
	goto d
Q:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = m.G9
	b4 = m.G1
	if aJ == b3 {
		goto ak
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[156])))
	b5 = m.G10
	if aJ != b5 {
		goto al
	}
ak:
	aL = m.Env.PyDict_Size(m, d)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		w = d
		W = aL
		X = 1
		goto p
	}
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM + aN
	w = d
	W = aL
	X = aN
	goto p
al:
	if aK == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	aO = 0
	p = m.Env.PyObject_VectorcallMethod(m, aK, b+72, int32(-2147483647), aO)
	a = m.M
	if p != 0 {
		goto aj
	}
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = aP
	goto R
D:
	Y = 0
	Z = s
	goto E
ae:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if bh <= 1073741823 {
		goto am
	}
	k = c
	l = h
	n = i
	goto b
B:
	if a2 == 0 {
		goto an
	}
	cb = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if cb != 0 {
		cc = Fn5141(m, c, e)
		a = m.M
		j = cc
		goto C
	}
an:
	cd = Fn5142(m, c, e)
	a = m.M
	j = cd
	goto C
ah:
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bb {
		goto K
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bc
	if bc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto L
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	h = x
	i = e
	goto ac
am:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	ag = c
	ah = bi
	L = c
	N = h
	O = i
	goto s
O:
	cf = *(*int32)(unsafe.Add(a, uint32(I)))
	ag = I
	ah = cf
	L = 0
	N = ae
	O = af
	goto s
}
func Fn6450(m *base.Module, l0 int32) {
	a := m.M
	var bs, bt, bu, bv, bw, bx, by, b, U, V, c, W, X, d, Y, Z int32
	var e, aa, ab, f, ac, ad, g, ae, af, h, ag, ah, i, ai, aj, j int32
	var ak, al, k, am, an, l, ao, ap, n, aq, ar, o, as, at, p, au int32
	var av, q, aw, ax, r, ay, az, s, aA, aB, t, aC, aD, u, aE, aF int32
	var v, aG, aH, w, aI, aJ, x, aK, aL, y, aM, aN, z, aO, aP, A int32
	var aQ, aR, B, aS, aT, C, aU, aV, D, aW, aX, E, aY, aZ, F, a0 int32
	var a1, G, a2, a3, H, a4, a5, I, a6, a7, J, a8, a9, K, ba, bb int32
	var L, bc, bd, N, be, bf, O, bg, bh, P, bi, bj, Q, bk, bl, R int32
	var bm, bn, S, bo, bp, bz, bq, T, bA, br, bB int32
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+196))
	if bt == 0 {
		goto a
	}
	bu = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if bu != 0 {
		goto a
	}
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+24))
	if bx != bv+3428 {
		goto a
	}
	by = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if by != 0 {
		goto R
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if G == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto G
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		goto H
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if J == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto I
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if K == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto J
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if L == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bc {
		goto K
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bd
	if bd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if N == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < be {
		goto L
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bf
	if bf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if O == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bg {
		goto M
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bh
	if bh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if P == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bi {
		goto N
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bj
	if bj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if Q == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bk {
		goto O
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bl
	if bl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if R == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bm {
		goto P
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bn
	if bn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if S == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bo {
		goto Q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bp
	if bp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	bz = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[157])))
	if 7 < T {
		goto S
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	if bA != 176 {
		goto S
	}
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[157]))) = T + 1
	*(*int32)(unsafe.Add(a, uint32(br+960100+T<<2)+uint32(_consts[158]))) = l0
	return
R:
	return
S:
	bB = *(*int32)(unsafe.Add(a, uint32(bq)+160))
	m.T0[bB].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto R
}
func Fn6619(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, D, E, by, F, G, c, H, I, bz, J, K, d, L, N, bA int32
	var O, P, e, Q, R, bB, S, T, f, U, V, bC, W, X, g, Y int32
	var Z, bD, aa, ab, h, ac, ad, bE, ae, af, i, ag, ah, bF, ai, aj int32
	var j, ak, al, bG, am, an, k, ao, ap, bH, aq, ar, l, as, at, bI int32
	var au, av, n, aw, ax, bJ, ay, az, o, aA, aB, bK, aC, aD, p, aE int32
	var aF, bL, aG, aH, q, aI, aJ, bM, aK, aL, r, aM, aN, bN, aO, aP int32
	var s, aQ, aR, bO, aS, aT, t, aU, aV, bP, aW, aX, u, aY, aZ, bQ int32
	var a0, a1, v, a2, a3, bR, a4, a5, w, a6, a7, bS, a8, a9, x, ba int32
	var bb, bT, bc, bd, y, be, bf, bU, bg, bh, z, bi, bj, bV, bk, bl int32
	var A, bm, bn, bW, bo, bp, B, bq, br, bX, bs, bt, C, bu, bv, bY int32
	var bw, bx int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
	} else {
		by = m.G5
		*(*int32)(unsafe.Add(a, uint32(by))) = E + 1
	}
	if b == 0 {
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = G
			if G != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
	} else {
		bz = m.G5
		*(*int32)(unsafe.Add(a, uint32(bz))) = I + 1
	}
	if c == 0 {
	} else {
		J = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < J {
		} else {
			K = J + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = K
			if K != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = L
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
	} else {
		bA = m.G5
		*(*int32)(unsafe.Add(a, uint32(bA))) = N + 1
	}
	if d == 0 {
	} else {
		O = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < O {
		} else {
			P = O + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = P
			if P != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
	} else {
		bB = m.G5
		*(*int32)(unsafe.Add(a, uint32(bB))) = R + 1
	}
	if e == 0 {
	} else {
		S = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < S {
		} else {
			T = S + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = T
			if T != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = U
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
	} else {
		bC = m.G5
		*(*int32)(unsafe.Add(a, uint32(bC))) = V + 1
	}
	if f == 0 {
	} else {
		W = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < W {
		} else {
			X = W + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = X
			if X != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
	} else {
		bD = m.G5
		*(*int32)(unsafe.Add(a, uint32(bD))) = Z + 1
	}
	if g == 0 {
	} else {
		aa = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < aa {
		} else {
			ab = aa + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = ab
			if ab != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
	} else {
		bE = m.G5
		*(*int32)(unsafe.Add(a, uint32(bE))) = ad + 1
	}
	if h == 0 {
	} else {
		ae = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < ae {
		} else {
			af = ae + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = af
			if af != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
	} else {
		bF = m.G5
		*(*int32)(unsafe.Add(a, uint32(bF))) = ah + 1
	}
	if i == 0 {
	} else {
		ai = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < ai {
		} else {
			aj = ai + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = aj
			if aj != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
	} else {
		bG = m.G5
		*(*int32)(unsafe.Add(a, uint32(bG))) = al + 1
	}
	if j == 0 {
	} else {
		am = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < am {
		} else {
			an = am + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = an
			if an != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
	} else {
		bH = m.G5
		*(*int32)(unsafe.Add(a, uint32(bH))) = ap + 1
	}
	if k == 0 {
	} else {
		aq = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < aq {
		} else {
			ar = aq + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = ar
			if ar != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = as
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
	} else {
		bI = m.G5
		*(*int32)(unsafe.Add(a, uint32(bI))) = at + 1
	}
	if l == 0 {
	} else {
		au = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < au {
		} else {
			av = au + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = av
			if av != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
	} else {
		bJ = m.G5
		*(*int32)(unsafe.Add(a, uint32(bJ))) = ax + 1
	}
	if n == 0 {
	} else {
		ay = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < ay {
		} else {
			az = ay + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = az
			if az != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
	} else {
		bK = m.G5
		*(*int32)(unsafe.Add(a, uint32(bK))) = aB + 1
	}
	if o == 0 {
	} else {
		aC = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < aC {
		} else {
			aD = aC + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = aD
			if aD != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
	} else {
		bL = m.G5
		*(*int32)(unsafe.Add(a, uint32(bL))) = aF + 1
	}
	if p == 0 {
	} else {
		aG = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < aG {
		} else {
			aH = aG + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aH
			if aH != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
	} else {
		bM = m.G5
		*(*int32)(unsafe.Add(a, uint32(bM))) = aJ + 1
	}
	if q == 0 {
	} else {
		aK = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < aK {
		} else {
			aL = aK + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = aL
			if aL != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, q)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
	} else {
		bN = m.G5
		*(*int32)(unsafe.Add(a, uint32(bN))) = aN + 1
	}
	if r == 0 {
	} else {
		aO = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aO {
		} else {
			aP = aO + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aP
			if aP != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, r)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < aR {
	} else {
		bO = m.G5
		*(*int32)(unsafe.Add(a, uint32(bO))) = aR + 1
	}
	if s == 0 {
	} else {
		aS = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < aS {
		} else {
			aT = aS + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = aT
			if aT != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, s)
				a = m.M
			}
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
	} else {
		bP = m.G5
		*(*int32)(unsafe.Add(a, uint32(bP))) = aV + 1
	}
	if t == 0 {
	} else {
		aW = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < aW {
		} else {
			aX = aW + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = aX
			if aX != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, t)
				a = m.M
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
	} else {
		bQ = m.G5
		*(*int32)(unsafe.Add(a, uint32(bQ))) = aZ + 1
	}
	if u == 0 {
	} else {
		a0 = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < a0 {
		} else {
			a1 = a0 + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = a1
			if a1 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, u)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
	} else {
		bR = m.G5
		*(*int32)(unsafe.Add(a, uint32(bR))) = a3 + 1
	}
	if v == 0 {
	} else {
		a4 = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < a4 {
		} else {
			a5 = a4 + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = a5
			if a5 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, v)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
	} else {
		bS = m.G5
		*(*int32)(unsafe.Add(a, uint32(bS))) = a7 + 1
	}
	if w == 0 {
	} else {
		a8 = *(*int32)(unsafe.Add(a, uint32(w)))
		if 1073741823 < a8 {
		} else {
			a9 = a8 + -1
			*(*int32)(unsafe.Add(a, uint32(w))) = a9
			if a9 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, w)
				a = m.M
			}
		}
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
	} else {
		bT = m.G5
		*(*int32)(unsafe.Add(a, uint32(bT))) = bb + 1
	}
	if x == 0 {
	} else {
		bc = *(*int32)(unsafe.Add(a, uint32(x)))
		if 1073741823 < bc {
		} else {
			bd = bc + -1
			*(*int32)(unsafe.Add(a, uint32(x))) = bd
			if bd != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, x)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bf {
	} else {
		bU = m.G5
		*(*int32)(unsafe.Add(a, uint32(bU))) = bf + 1
	}
	if y == 0 {
	} else {
		bg = *(*int32)(unsafe.Add(a, uint32(y)))
		if 1073741823 < bg {
		} else {
			bh = bg + -1
			*(*int32)(unsafe.Add(a, uint32(y))) = bh
			if bh != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, y)
				a = m.M
			}
		}
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bj {
	} else {
		bV = m.G5
		*(*int32)(unsafe.Add(a, uint32(bV))) = bj + 1
	}
	if z == 0 {
	} else {
		bk = *(*int32)(unsafe.Add(a, uint32(z)))
		if 1073741823 < bk {
		} else {
			bl = bk + -1
			*(*int32)(unsafe.Add(a, uint32(z))) = bl
			if bl != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, z)
				a = m.M
			}
		}
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
	} else {
		bW = m.G5
		*(*int32)(unsafe.Add(a, uint32(bW))) = bn + 1
	}
	if A == 0 {
	} else {
		bo = *(*int32)(unsafe.Add(a, uint32(A)))
		if 1073741823 < bo {
		} else {
			bp = bo + -1
			*(*int32)(unsafe.Add(a, uint32(A))) = bp
			if bp != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, A)
				a = m.M
			}
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < br {
	} else {
		bX = m.G5
		*(*int32)(unsafe.Add(a, uint32(bX))) = br + 1
	}
	if B == 0 {
	} else {
		bs = *(*int32)(unsafe.Add(a, uint32(B)))
		if 1073741823 < bs {
		} else {
			bt = bs + -1
			*(*int32)(unsafe.Add(a, uint32(B))) = bt
			if bt != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, B)
				a = m.M
			}
		}
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < bv {
	} else {
		bY = m.G5
		*(*int32)(unsafe.Add(a, uint32(bY))) = bv + 1
	}
	if C == 0 {
	} else {
		bw = *(*int32)(unsafe.Add(a, uint32(C)))
		if 1073741823 < bw {
		} else {
			bx = bw + -1
			*(*int32)(unsafe.Add(a, uint32(C))) = bx
			if bx != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, C)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bn, b, bo, L, N, aa, O, bp, bq, o, D, br, bs, bt, E int32
	var ab, l, ac, F, ad, bu, ae, af, t, bv, G, bw, bx, by, ag, ah int32
	var bz, ai, aj, ak, al, am, an, c, ao, bA, P, bB, u, ap, aq, bC int32
	var bD, bE, ar, k, bF, bG, Q, R, as, at, au, av, v, aw, q, ax int32
	var ay, g, az, aA, aB, aC, H, bH, bI, bJ, bK, aD, aE, aF, aG, aH int32
	var aI, bL, S, bM, w, aJ, aK, bN, bO, bP, aL, aM, aN, i, bQ, aO int32
	var bR, aP, bS, bT, h, I, aQ, aR, bU, T, bV, x, aS, aT, bW, bX int32
	var bY, aU, r, bZ, b0, U, V, aV, aW, aX, aY, y, s, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, W, a9, X, ba, bb, Y, J, f, bc int32
	var b1, b2, b3, bd, b4, b5, b6, be, b7, b8, b9, bf, ca, cb, cc, z int32
	var cd, ce, cf, cg, j, A, B, bg, bh, d, e, bi, n, p, bj, bk int32
	var K, bl, bm, C int32
	var ch int64
	_, _, _ = bt, bv, by
	Z = 0
	bn = m.G0
	b = bn - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	bo = m.G1
	ch = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	if l3 == Z {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 65296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 107136
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, G+106516, b)
	a = m.M
b:
	an = m.G1
	Fn6255(m, an+65280, 161, an+2714)
	a = m.M
	C = 0
e:
	m.G0 = b + 80
	return C
c:
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto m
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bk
	if bk != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		C = n
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bl {
		C = n
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bm
	if bm != 0 {
		C = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	C = n
	goto e
a:
	bi = m.G1
	Fn6255(m, bi+65280, e, bi+2714)
	a = m.M
	n = 0
	p = d
	goto c
n:
	ao = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[162])))
	P = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[163])))
	bB = *(*int32)(unsafe.Add(a, uint32(P)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bA, P, bB)
	a = m.M
	if u == 0 {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		k = u
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ap + 1
	k = u
o:
	bF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bG = m.G32
	if bF == bG {
		goto G
	}
	v = k
	aw = b + 68
	q = 0
	ax = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	ay = 0
	g = Fn6235(m, v, aw, ax, ay)
	a = m.M
	if q == ay {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	H = 170
	if g == 0 {
		d = c
		e = H
		goto a
	}
	bH = m.G26
	if g == bH {
		goto q
	}
	bI = m.G14
	if g == bI {
		goto q
	}
	bJ = m.G5
	if g != bJ {
		goto I
	}
q:
	bK = m.G26
	aE = base.B2i32(g == bK)
J:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto r
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if aE == 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		Y = l
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aH + 1
	Y = l
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	J = 174
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		d = c
		e = J
		goto a
	}
	bc = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[166])))
	b2 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[167])))
	b3 = m.Env.PyDict_SetItem(m, f, b1, b2)
	a = m.M
	if b3 < 0 {
		goto d
	}
	bd = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[168])))
	b5 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[169])))
	b6 = m.Env.PyDict_SetItem(m, f, b4, b5)
	a = m.M
	if b6 < 0 {
		goto d
	}
	be = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[170])))
	b8 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[171])))
	b9 = m.Env.PyDict_SetItem(m, f, b7, b8)
	a = m.M
	if b9 < 0 {
		goto d
	}
	bf = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[172])))
	cb = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[173])))
	cc = m.Env.PyDict_SetItem(m, f, ca, cb)
	a = m.M
	if cc < 0 {
		goto d
	}
	z = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[174])))
	ce = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[175])))
	cf = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[162])))
	cg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[176])))
	j = Fn6233(m, z+816968, 8, cd, c, ce, cf, cg)
	a = m.M
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = f
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
	if A == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= B {
		n = j
		p = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = B + 1
	if B == 1073741823 {
		n = j
		p = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	if B != 0 {
		n = j
		p = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = j
	p = c
	goto c
t:
	bz = *(*int32)(unsafe.Add(a, uint32(F)+152))
	ai = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if ai != 0 {
		c = ai
		goto n
	}
	aj = 161
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		d = ak
		e = aj
		goto a
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	d = am
	e = aj
	goto a
L:
	if o == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
h:
	ac = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[160])))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[161])))
	if ad < 1 {
		goto t
	}
	bu = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bu != 12 {
		goto t
	}
	ae = m.G1
	af = ad + -1
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[161]))) = af
	t = *(*int32)(unsafe.Add(a, uint32(ae+960100+af<<2)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	bv = m.Env.PyObject_Init(m, t, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	c = t
	goto n
k:
	if l2 != 1 {
		goto E
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	l = E
	goto h
l:
	O = 0
	bp = m.G1
	bq = Fn6687(m, l3, l1+l2<<2, b+64, O, b+60, l2, L, bp+65296, O)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bq < O {
		goto L
	}
	if l2 != 0 {
		l = o
		goto h
	}
	if o != 0 {
		l = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 65296
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 107136
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, D+106516, b+32)
	a = m.M
	goto b
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto l
F:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto u
	}
	bC = m.G20
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, aq, bD)
	a = m.M
	if bE != 0 {
		goto O
	}
	d = c
	e = 170
	goto a
u:
	ar = Fn6258(m, P)
	a = m.M
	if ar != 0 {
		k = ar
		goto o
	}
	d = c
	e = 170
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
G:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+8))
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
P:
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
Q:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	v = Q
	aw = b + 64
	q = R
	ax = 2
	goto H
i:
	bQ = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[165])))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aP == 0 {
		goto R
	}
	bS = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, i, aO)
	a = m.M
	h = bS
S:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if h == 0 {
		goto T
	}
	if 1073741823 < I {
		goto w
	}
	aQ = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	aR = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[162])))
	T = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[178])))
	bV = *(*int32)(unsafe.Add(a, uint32(T)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bU, T, bV)
	a = m.M
	if x == 0 {
		goto U
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		r = x
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aS + 1
	r = x
x:
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b0 = m.G32
	if bZ == b0 {
		goto V
	}
	y = h
	s = 0
	aZ = b + 68
	a0 = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	a1 = 0
	a2 = Fn6235(m, y, aZ, a0, a1)
	a = m.M
	if s == a1 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if a2 != 0 {
		Y = a2
		goto s
	}
	d = c
	e = 171
	goto a
X:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		d = c
		e = H
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		d = c
		e = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	e = H
	goto a
I:
	aD = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aD < 0 {
		goto X
	}
	aE = aD
	goto J
K:
	aI = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[162])))
	S = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[164])))
	bM = *(*int32)(unsafe.Add(a, uint32(S)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bL, S, bM)
	a = m.M
	if w == 0 {
		goto Y
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		i = w
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ + 1
	i = w
	goto i
Y:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto A
	}
	bN = m.G20
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, aK, bO)
	a = m.M
	if bP != 0 {
		goto Z
	}
	d = c
	e = 171
	goto a
A:
	aL = Fn6258(m, S)
	a = m.M
	if aL != 0 {
		i = aL
		goto i
	}
	d = c
	e = 171
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
R:
	bT = m.Env.PyObject_GetAttr(m, i, aO)
	a = m.M
	h = bT
	goto S
B:
	X = 171
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		d = c
		e = X
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		d = c
		e = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = c
	e = X
	goto a
T:
	W = 171
	if 1073741823 < I {
		d = c
		e = W
		goto a
	}
	a9 = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		d = c
		e = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = c
	e = W
	goto a
U:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto aa
	}
	bW = m.G20
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, aT, bX)
	a = m.M
	if bY == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aU = Fn6258(m, T)
	a = m.M
	if aU == 0 {
		goto B
	}
	r = aU
	goto x
V:
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aV {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aV + 1
ab:
	aW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aW {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aW + 1
ac:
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
	y = U
	s = V
	aZ = b + 64
	a0 = 3
	goto W
d:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		d = c
		e = J
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		d = c
		e = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = c
	e = J
	goto a
}
func Fn6922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, b, ah, bB, B, ai, S, aj, T, ak, U, bC, bD, V, al, W int32
	var am, C, bE, bF, bG, X, bH, bI, an, Y, Z, ao, bJ, ap, aq, aa int32
	var l, n, bK, bL, bM, bN, ar, bO, h, as, at, bP, i, au, bQ, bR int32
	var c, av, aw, ax, ay, az, aA, bS, bT, aB, aC, D, aD, bU, ab, E int32
	var aE, bV, aF, ac, aG, aH, q, bW, bX, bY, bZ, aI, aJ, b0, b1, b2 int32
	var F, aK, G, aL, ad, aM, ae, aN, aO, aP, r, s, t, aQ, aR, d int32
	var aS, aT, b3, b4, H, j, aU, b5, o, b6, u, b7, b8, aV, aW, aX int32
	var aY, aZ, a0, k, e, f, p, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var af, I, ag, ba, bb, b9, ca, cb, cc, cd, J, K, v, bc, L, bd int32
	var be, bf, bg, w, x, y, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var g, N, br, bs, O, bt, bu, z, P, ce, cf, cg, Q, bv, bw, R int32
	var bx, by, bz, A int32
	var ch int64
	_, _, _, _, _ = bG, bZ, b2, cd, cg
	bA = m.G0
	b = bA - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	ah = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bB
	ch = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ch
	if l3 == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto o
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto p
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 27298
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C + 29060
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, C+106516, b+48)
	a = m.M
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R == 0 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		goto i
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = by
	if by != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	bz = m.G1
	Fn6255(m, bz+27148, 2516, bz+2714)
	a = m.M
	A = 0
d:
	m.G0 = b + 128
	return A
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Q == 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bv {
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bw
	if bw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P + 27298
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P + 29060
	ce = m.G16
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, P+106516, b+80)
	a = m.M
	goto b
H:
	z = l + 2
	goto a
I:
	z = l + 3
	goto a
e:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = as + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	at = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bP
	i = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[182])))
	if i == 0 {
		az = h
		goto K
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = au + 1
L:
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[183])))
	c = m.Env.PyObject_VectorcallMethod(m, bR, b+112, int32(-2147483646), i)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if c != 0 {
		goto M
	}
	az = 0
K:
	J = az
	K = 0
s:
	v = 0
	if J == v {
		w = v
		x = v
		y = K
		goto N
	}
	bc = v
	L = J
	bd = K
	be = v
O:
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		goto t
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bg
	if bg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	w = be
	x = bc
	y = bd
N:
	if y == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	if x == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bj {
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bk
	if bk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if w == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	bn = m.G1
	Fn6255(m, bn+27148, 2517, bn+2714)
	a = m.M
	g = 0
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		A = g
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		A = g
		goto d
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		A = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	A = g
	goto d
u:
	an = (2 - l2) & 3
	if an == 0 {
		aa = l2
		goto P
	}
	Y = l2
	Z = b + 104 + l2<<2
	ao = an
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bJ == 0 {
		z = Y
		goto a
	}
	ap = Y + 1
	aq = ao + -1
	if aq != 0 {
		Y = ap
		Z = Z + 4
		ao = aq
		goto Q
	}
	aa = ap
P:
	if uint32(l2+1) < 3 {
		goto e
	}
	l = aa
	n = b + 104 + aa<<2
R:
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if bK == 0 {
		z = l
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bL != 0 {
		goto S
	}
	z = l + 1
	goto a
E:
	X = 0
	bH = m.G1
	bI = Fn6687(m, l3, ai, b+112, X, b+104, l2, B, bH+27298, X)
	a = m.M
	if bI < X {
		goto b
	}
	goto u
o:
	if l2 != 2 {
		goto G
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < am {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = am + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	goto e
p:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	U = 0
	bC = m.G1
	bD = Fn6687(m, l3, ai, b+112, U, b+104, l2, B, bC+27298, U)
	a = m.M
	if bD < U {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto u
F:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	goto p
S:
	bM = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bM == 0 {
		goto H
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bN == 0 {
		goto I
	}
	ar = l + 4
	if ar != 2 {
		l = ar
		n = n + 16
		goto R
	}
	goto e
g:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto v
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	bq = m.G1
	Fn6255(m, bq+27148, 2517, bq+2714)
	a = m.M
	g = 0
	goto f
M:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = m.G13
	if aA == bS {
		goto X
	}
	bT = m.G11
	if aA != bT {
		goto Y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aB != 3 {
		q = aB
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		ab = aC
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aD + 1
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = bU
Z:
	E = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aE {
		aF = ab
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aE + 1
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = bV
aa:
	ac = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aG <= 1073741823 {
		ae = ac
		aN = E
		aO = D
		aP = aG
		goto x
	}
	r = ac
	s = E
	t = D
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		k = r
		e = s
		f = t
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR == 0 {
		aX = c
		aY = r
		aZ = s
		a0 = t
		goto z
	}
	k = r
	e = s
	f = t
h:
	p = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if p == 0 {
		goto ab
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a1 + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = f
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = e
ae:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		g = p
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		g = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = p
	goto f
n:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	b9 = Fn6738(m)
	a = m.M
	if b9 != 0 {
		J = I
		K = j
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	ca = m.G1
	cb = m.G34
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, ca+55638, b+32)
	a = m.M
	J = I
	K = j
	goto s
z:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	k = aY
	e = aZ
	f = a0
	goto h
Y:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(b4)+112))
	j = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if j != 0 {
		goto af
	}
	aU = 0
	af = b3 + 29060
	I = aU
	ag = aU
	goto n
x:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aP + 1
	r = ae
	s = aN
	t = aO
	goto y
ag:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aK {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aK + 1
ah:
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aL {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aL + 1
ai:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741824 <= aM {
		r = ad
		s = G
		t = F
		goto y
	}
	ae = ad
	aN = G
	aO = F
	aP = aM
	goto x
w:
	if q < 4 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	bW = m.G1
	bX = m.G34
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, bW+106600, b)
	a = m.M
	goto g
X:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH == 3 {
		goto ag
	}
	q = aH
	goto w
aj:
	if q < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	aI = m.G1
	if q == 1 {
		goto ak
	}
	aJ = 29060
al:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI + aJ
	b0 = m.G34
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, aI+55638, b+16)
	a = m.M
	goto g
ak:
	aJ = 107136
	goto al
af:
	b5 = m.G1
	o = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if o == 0 {
		af = b5 + 107136
		I = 0
		ag = 1
		goto n
	}
	b6 = m.G1
	u = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if u == 0 {
		af = b6 + 29060
		I = o
		ag = 2
		goto n
	}
	b7 = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b8 = Fn6741(m, b7, 3)
	a = m.M
	if b8 < 0 {
		bc = u
		L = o
		bd = j
		be = d
		goto O
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		k = u
		e = o
		f = j
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		k = u
		e = o
		f = j
		goto h
	}
	aX = d
	aY = u
	aZ = o
	a0 = j
	goto z
ab:
	a3 = m.G1
	Fn6255(m, a3+27148, 2518, a3+2714)
	a = m.M
	goto ae
}
func Fn8398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bQ, b, d, bR, bS, bT, bU, bV, i, at, bW, bX, bY, H, bZ, b0 int32
	var au, av, I, b1, aw, J, K, ab, ax, ay, b2, ac, g, j, b3, az int32
	var b4, ad, aA, ae, aB, af, aC, ag, q, aD, ah, aE, aF, b5, b6, b7 int32
	var r, aG, aH, aI, aJ, aK, c, h, aL, aM, aN, b8, b9, aO, aP, L int32
	var aQ, ca, aR, ai, aS, aT, u, cb, cc, cd, ce, aj, aU, aV, cf, cg int32
	var ch, N, aW, ak, aX, al, aY, aZ, v, w, a0, a1, e, a2, a3, ci int32
	var am, k, x, a4, cj, ck, a5, a6, a7, a8, a9, y, z, O, ba, bb int32
	var P, bc, bd, s, be, an, cl, cm, f, bf, bg, bh, bi, cn, co, bj int32
	var Q, bk, ao, bl, bm, bn, t, bo, bp, cp, cq, ap, aq, bq, br, R int32
	var S, bs, bt, T, U, bu, bv, bw, bx, cr, by, bz, cs, ct, cu, bA int32
	var bB, bC, bD, A, B, bE, C, D, E, F, G, V, W, X, Y, Z int32
	var bF, bG, l, n, o, p, bH, bI, bJ, bK, bL, bM, bN, bO, ar, cv int32
	var bP, aa, as int32
	_, _, _, _ = bY, ce, ch, cu
	bQ = m.G0
	b = bQ - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bR {
	case 0:
		goto H
	case 1:
		goto I
	default:
		as = 0
	}
q:
	m.G0 = b + 64
	return as
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8172(m, l0)
	a = m.M
	as = aa
	goto q
a:
	ar = 0
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cv == ar {
		aa = ar
		goto c
	}
	bP = m.G1
	Fn8364(m)
	a = m.M
	Fn8161(m, bP+37159, 266, bP+1010)
	a = m.M
	aa = ar
	goto c
d:
	if l == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if o == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		goto k
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	if bM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if p == 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bN {
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bO
	if bO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
r:
	bF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bF {
		l = V
		n = W
		o = Y
		p = Z
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bG
	if bG != 0 {
		l = V
		n = W
		o = Y
		p = Z
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	l = V
	n = W
	o = Y
	p = Z
	goto d
e:
	if E == 0 {
		l = C
		n = D
		o = F
		p = G
		goto d
	}
	V = C
	W = D
	X = E
	Y = F
	Z = G
	goto r
b:
	bE = 0
	C = A
	D = bE
	E = h
	F = bE
	G = B
	goto e
s:
	C = 0
	D = bA
	E = bB
	F = bC
	G = bD
	goto e
t:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	cr = Fn8372(m)
	a = m.M
	if cr != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	by = m.G1
	if k != 0 {
		goto K
	}
	bz = 29060
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = by + bz
	cs = m.G34
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, by+55638, b+48)
	a = m.M
J:
	bA = 0
	bB = h
	bC = k
	bD = 0
	goto s
f:
	bu = 0
	bA = bu
	bB = T
	bC = bu
	bD = U
	goto s
v:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = m.G13
	if aN == b8 {
		goto M
	}
	b9 = m.G11
	if aN != b9 {
		goto N
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != 2 {
		u = aO
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aQ {
		aR = aP
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ + 1
	ca = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = ca
O:
	ai = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aS <= 1073741823 {
		al = ai
		aY = L
		aZ = aS
		goto x
	}
	v = ai
	w = L
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		y = v
		z = w
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 == 0 {
		a7 = c
		a8 = v
		a9 = w
		goto z
	}
	y = v
	z = w
g:
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	if O == 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bb
	if bb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	if P == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = be + 1
P:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	f = m.Env.PyObject_VectorcallMethod(m, cm, b+56, int32(-2147483647), an)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bf {
		goto A
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	if bg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	if f == 0 {
		T = h
		U = an
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bh + 1
Q:
	bi = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	bj = 0
	Q = m.Env.PyObject_VectorcallMethod(m, co, b+56, int32(-2147483646), bj)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto n
	}
	ao = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		bm = ao
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl
R:
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if Q == 0 {
		T = h
		U = bj
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bo + 1
S:
	bp = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	ap = 0
	aq = m.Env.PyObject_VectorcallMethod(m, cq, b+56, int32(-2147483646), ap)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto B
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	if aq == 0 {
		A = Q
		B = ap
		goto b
	}
	R = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if R != 0 {
		goto T
	}
	C = Q
	D = 0
	E = h
	F = aq
	G = ap
	goto e
h:
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto C
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		aa = aI
		goto c
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	aa = aK
	goto c
D:
	aE = m.T0[ah].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aE != 0 {
		c = aE
		h = q
		aL = aD
		aM = ah
		goto v
	}
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		r = q
		goto h
	}
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = Fn8195(m, aF, b6)
	a = m.M
	if b7 != 0 {
		goto U
	}
	T = q
	U = 0
	goto f
o:
	b3 = m.G11
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ac != b3 {
		goto V
	}
	if az <= j {
		r = g
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(b4+j<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aA < 1073741824 {
		af = ad
		aC = aA
		goto E
	}
	ag = ad
F:
	c = ag
	h = g
	aL = j + 1
	aM = 0
	goto v
I:
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ab
	if l2 == ab {
		T = K
		U = ab
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ay != 0 {
		q = K
		aD = ax
		ah = ay
		goto D
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ac = b2
	g = K
	j = ax
	goto o
H:
	bS = m.G5
	if l2 == bS {
		goto W
	}
	if l2 == 0 {
		goto a
	}
	bT = m.G1
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	m.Env.PyErr_SetString(m, bV, bT+38801)
	a = m.M
	goto a
W:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		at = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = at + 98326
		bW = m.G43
		bX = *(*int32)(unsafe.Add(a, uint32(bW)))
		bY = m.Env.PyErr_Format(m, bX, at+10539, b)
		a = m.M
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bZ = m.G11
	if H == bZ {
		goto X
	}
	b0 = m.G13
	if H != b0 {
		goto Y
	}
X:
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		ac = H
		g = i
		j = au
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = av + 1
	ac = H
	g = i
	j = au
	goto o
Y:
	I = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if I == 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b1)+112))
	if aw != 0 {
		q = I
		aD = -1
		ah = aw
		goto D
	}
	J = 0
	V = J
	W = J
	X = I
	Y = J
	Z = J
	goto r
E:
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
	ag = af
	goto F
V:
	if az <= j {
		r = g
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g+j<<2+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		ag = ae
		goto F
	}
	af = ae
	aC = aB
	goto E
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	r = q
	goto h
z:
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	y = a8
	z = a9
	goto g
N:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto Z
	}
	A = c
	B = 0
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(al))) = aZ + 1
	v = al
	w = aY
	goto y
aa:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741824 <= aX {
		v = ak
		w = N
		goto y
	}
	al = ak
	aY = N
	aZ = aX
	goto x
w:
	if u < 3 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	cb = m.G1
	cc = m.G34
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, cb+106600, b+16)
	a = m.M
	A = c
	B = 0
	goto b
M:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aT == 2 {
		goto aa
	}
	u = aT
	goto w
ac:
	aj = 0
	if u < aj {
		A = c
		B = aj
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	aU = m.G1
	if u == 1 {
		goto ad
	}
	aV = 29060
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU + aV
	cf = m.G34
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, aU+55638, b+32)
	a = m.M
	A = c
	B = aj
	goto b
ad:
	aV = 107136
	goto ae
Z:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(ci)+112))
	k = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if k == 0 {
		bv = 0
		goto t
	}
	x = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if x == 0 {
		bv = 1
		goto t
	}
	a4 = 0
	cj = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ck = Fn8369(m, cj, 2)
	a = m.M
	if ck < a4 {
		C = a4
		D = x
		E = h
		F = k
		G = e
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		y = x
		z = k
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		y = x
		z = k
		goto g
	}
	a7 = e
	a8 = x
	a9 = k
	goto z
T:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aL
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	as = R
	goto q
K:
	bz = 107136
	goto L
}
func Fn8522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, b, Z, bq, y, aa, K, ab, L, ac, br, bs, N, ad, O, ae int32
	var z, bt, bu, bv, bw, bx, af, P, Q, ag, by, ah, ai, R, o, p int32
	var bz, bA, bB, bC, aj, c, j, ak, al, am, bD, S, bE, r, an, ao int32
	var bF, bG, bH, ap, f, bI, aq, bJ, ar, bK, bL, d, A, as, at, bM int32
	var bN, g, au, T, av, aw, ax, ay, az, aA, bO, U, bP, s, aB, aC int32
	var bQ, bR, bS, aD, aE, aF, h, bT, aG, bU, aH, bV, bW, e, B, aI int32
	var aJ, bX, bY, C, aK, V, aL, aM, aN, aO, aP, aQ, bZ, W, b0, t int32
	var aR, aS, b1, b2, b3, aT, i, b4, b5, X, Y, aU, aV, aW, aX, u int32
	var aY, q, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, k, l int32
	var n, bb, D, v, E, bc, bd, be, bf, F, bg, bh, G, bi, bj, w int32
	var H, b6, b7, b8, I, bk, bl, J, bm, bn, bo, x int32
	var b9 int64
	_, _ = bv, b8
	bp = m.G0
	b = bp - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	b9 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	if l3 == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto n
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto o
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 57669
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 29060
	bt = m.G16
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, z+106516, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bn
	if bn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	bo = m.G1
	Fn8447(m, bo+57648, 22, bo+2696)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 57669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 29060
	b6 = m.G16
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, H+106516, b+32)
	a = m.M
	goto c
H:
	w = o + 2
	goto b
I:
	w = o + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
J:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
K:
	am = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[189])))
	S = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[190])))
	bE = *(*int32)(unsafe.Add(a, uint32(S)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bD, S, bE)
	a = m.M
	if r == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		f = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	f = r
p:
	bI = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[191])))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if ar == 0 {
		goto M
	}
	bK = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, f, aq)
	a = m.M
	d = bK
N:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto O
	}
	if 1073741823 < A {
		goto q
	}
	as = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	g = m.Env.PyObject_VectorcallMethod(m, bN, b+64, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto i
	}
	T = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		aw = T
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto i
	}
	aw = av
Q:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if g == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	aA = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[189])))
	U = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[190])))
	bP = *(*int32)(unsafe.Add(a, uint32(U)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bO, U, bP)
	a = m.M
	if s == 0 {
		goto R
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		h = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aB + 1
	h = s
s:
	bT = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[191])))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aH == 0 {
		goto S
	}
	bV = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, h, aG)
	a = m.M
	e = bV
T:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		goto U
	}
	if 1073741823 < B {
		goto t
	}
	aI = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	C = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483646), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto j
	}
	V = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		aM = V
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL
W:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if C != 0 {
		goto X
	}
	k = 38
	l = g
	n = c
a:
	bb = m.G1
	Fn8447(m, bb+57648, k, bb+2696)
	a = m.M
	D = l
	v = 0
	E = n
Y:
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto u
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto v
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto k
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		x = v
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		x = v
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		x = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = v
	goto e
w:
	af = (2 - l2) & 3
	if af == 0 {
		R = l2
		goto Z
	}
	P = l2
	Q = b + 56 + l2<<2
	ag = af
aa:
	by = *(*int32)(unsafe.Add(a, uint32(Q)))
	if by == 0 {
		w = P
		goto b
	}
	ah = P + 1
	ai = ag + -1
	if ai != 0 {
		P = ah
		Q = Q + 4
		ag = ai
		goto aa
	}
	R = ah
Z:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = R
	p = b + 56 + R<<2
ab:
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	if bz == 0 {
		w = o
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bA != 0 {
		goto ac
	}
	w = o + 1
	goto b
E:
	bw = m.G1
	bx = Fn8523(m, l3, aa, b+64, b+56, l2, y, bw+57669)
	a = m.M
	if bx < 0 {
		goto c
	}
	goto w
n:
	if l2 != 2 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto f
o:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	br = m.G1
	bs = Fn8523(m, l3, aa, b+64, b+56, l2, y, br+57669)
	a = m.M
	if bs < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
F:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto o
ac:
	bB = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bB == 0 {
		goto H
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bC == 0 {
		goto I
	}
	aj = o + 4
	if aj != 2 {
		o = aj
		p = p + 16
		goto ab
	}
	goto f
x:
	k = ba
	l = j
	n = c
	goto a
g:
	ba = 37
	goto x
L:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto ah
	}
	bF = m.G20
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, ao, bG)
	a = m.M
	if bH == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	ap = Fn8453(m, S)
	a = m.M
	if ap == 0 {
		goto g
	}
	f = ap
	goto p
M:
	bL = m.Env.PyObject_GetAttr(m, f, aq)
	a = m.M
	d = bL
	goto N
l:
	k = 39
	l = g
	n = C
	goto a
y:
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	k = a7
	l = a8
	n = c
	goto a
O:
	if 1073741823 < A {
		goto g
	}
	aE = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	aF = 37
	if aE == 0 {
		a7 = aF
		a8 = j
		a9 = f
		goto y
	}
	ba = aF
	goto x
R:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto z
	}
	bQ = m.G20
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aC, bR)
	a = m.M
	if bS != 0 {
		goto ai
	}
	k = 38
	l = g
	n = c
	goto a
z:
	aD = Fn8453(m, U)
	a = m.M
	if aD != 0 {
		h = aD
		goto s
	}
	k = 38
	l = g
	n = c
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
S:
	bW = m.Env.PyObject_GetAttr(m, h, aG)
	a = m.M
	e = bW
	goto T
U:
	if B <= 1073741823 {
		goto aj
	}
	k = 38
	l = g
	n = c
	goto a
X:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aQ = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[189])))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[193])))
	b0 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, W, b0)
	a = m.M
	if t == 0 {
		goto ak
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		i = t
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aR + 1
	i = t
B:
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b5 = m.G32
	if b4 == b5 {
		goto al
	}
	u = i
	aY = b + 68
	q = 0
	aZ = -2147483646
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	a0 = Fn8446(m, u, aY, aZ)
	a = m.M
	if q == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if a0 == 0 {
		goto l
	}
	D = g
	v = a0
	E = C
	goto Y
ak:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto an
	}
	b1 = m.G20
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aS, b2)
	a = m.M
	if b3 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aT = Fn8453(m, W)
	a = m.M
	if aT == 0 {
		goto l
	}
	i = aT
	goto B
al:
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aU {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU + 1
ao:
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aV {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aV + 1
ap:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	u = X
	aY = b + 64
	q = Y
	aZ = 3
	goto am
aj:
	a5 = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	a6 = 38
	if a5 != 0 {
		k = a6
		l = g
		n = c
		goto a
	}
	a7 = a6
	a8 = g
	a9 = h
	goto y
}
func Fn9533(m *base.Module) int32 {
	a := m.M
	var ae, b, C, c, d, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, D, r, aw, ax, ay, az, aA, aB, E, k int32
	var aC, aD, aE, aF, aG, aH, aI, F, l, aJ, aK, aL, aM, aN, aO, aP int32
	var G, s, aQ, aR, aS, aT, aU, aV, H, n, aW, aX, aY, aZ, a0, a1 int32
	var a2, I, o, a3, a4, a5, a6, a7, a8, a9, J, p, ba, bb, bc, bd int32
	var be, bf, bg, K, t, bh, bi, bj, bk, bl, bm, L, u, bn, bo, bp int32
	var bq, br, bs, N, q, bt, bu, bv, bw, bx, by, bz, O, i, bA, bB int32
	var bC, bD, bE, bF, bG, bH, P, g, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, Q, j, bT, bU, bV, bW, bX, bY, bZ, b0, R, h, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, S, e, cc, cd, ce, cf int32
	var cg, ch, ci, cj, y, ck, w, T, U, cl, cm, cn, co, V, f, cp int32
	var cq, cr, cs, ct, cu, cv, cw, z, cx, x, W, X, cy, cz, cA, cB int32
	var Y, Z, aa, A, ab, B, ac, ad, v int32
	var cC, cD, cE int64
	ae = m.G0
	b = ae - 176
	m.G0 = b
	C = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		v = C
		goto b
	}
	d = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	cC = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = cC
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	D = Fn9547(m, b+76, b+80, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212]))) = D
	if D == 0 {
		goto a
	}
	r = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[209])))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[216])))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[217])))
	E = Fn9547(m, b+72, b+80, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[218]))) = E
	if E == 0 {
		goto a
	}
	k = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209])))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[222])))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[223])))
	F = Fn9547(m, b+68, b+80, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[224]))) = F
	if F == 0 {
		goto a
	}
	l = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[209])))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[226])))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[227])))
	G = Fn9547(m, b+64, b+80, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[228]))) = G
	if G == 0 {
		goto a
	}
	s = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[209])))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[230])))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[231])))
	H = Fn9547(m, b+60, b+80, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[232]))) = H
	if H == 0 {
		goto a
	}
	n = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[209])))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[237])))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[238])))
	I = Fn9547(m, b+56, b+80, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[239]))) = I
	if I == 0 {
		goto a
	}
	o = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[209])))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[241])))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[242])))
	J = Fn9547(m, b+52, b+80, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[243]))) = J
	if J == 0 {
		goto a
	}
	p = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[209])))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[245])))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[246])))
	K = Fn9547(m, b+48, b+80, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[247]))) = K
	if K == 0 {
		goto a
	}
	t = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[209])))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[249])))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[250])))
	L = Fn9547(m, b+44, b+80, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[251]))) = L
	if L == 0 {
		goto a
	}
	u = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[209])))
	br = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[253])))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[254])))
	N = Fn9547(m, b+40, b+80, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[255]))) = N
	if N == 0 {
		goto a
	}
	q = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[209])))
	by = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[257])))
	bz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[258])))
	O = Fn9547(m, b+36, b+80, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[259]))) = O
	if O == 0 {
		goto a
	}
	i = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bE
	cD = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_rotl(cD, int64(32))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[209])))
	bG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[265])))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[266])))
	P = Fn9547(m, b+32, b+80, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[267]))) = P
	if P == 0 {
		goto a
	}
	g = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[209])))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[271])))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[272])))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bS
	Q = Fn9547(m, b+28, b+80, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[274]))) = Q
	if Q == 0 {
		goto a
	}
	j = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bX
	cE = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_rotl(cE, int64(32))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[209])))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[276])))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[277])))
	R = Fn9547(m, b+24, b+80, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[278]))) = R
	if R == 0 {
		goto a
	}
	h = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[279])))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[280])))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb
	S = Fn9547(m, b+20, b+80, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[282]))) = S
	if S == 0 {
		goto a
	}
	e = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cj
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = y
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ck
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = w
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[290])))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[291])))
	co = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = co
	V = Fn9547(m, b+16, b+80, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[293]))) = V
	if V == 0 {
		goto a
	}
	f = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cw
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = z
	cx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cx
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = x
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[294])))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[295])))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cB
	Y = Fn9547(m, b+12, b+80, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[297]))) = Y
	if Y == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		v = 0
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	A = 0
	if aa == A {
		ad = A
		goto c
	}
	v = A
b:
	m.G0 = b + 176
	return v
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	v = ad
	goto b
a:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		v = C
		goto b
	}
	B = -1
	ac = ab + B
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		v = B
		goto b
	}
	ad = B
	goto c
}
func Fn10263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bF, b, ah, bG, A, ai, R, aj, S, ak, T, bH, bI, U, al, V int32
	var am, B, bJ, bK, bL, W, bM, bN, an, X, Y, ao, bO, ap, aq, Z int32
	var o, p, bP, bQ, bR, bS, ar, as, at, bT, aa, bU, u, au, av, bV int32
	var bW, bX, aw, g, bY, ax, bZ, ay, b0, b1, h, az, aA, aB, b2, b3 int32
	var ab, ac, aC, aD, aE, aF, q, aG, v, aH, aI, c, aJ, aK, aL, aM int32
	var b4, b5, b6, b7, aN, aO, b8, aP, C, b9, ca, cb, aQ, f, cc, aR int32
	var cd, aS, ce, cf, j, ad, ae, r, aT, aU, cg, D, ch, ci, cj, aV int32
	var i, aW, aX, af, ck, cl, cm, aY, cn, co, aZ, a0, a1, a2, a3, w int32
	var a4, a5, a6, a7, a8, cp, cq, x, a9, ba, bb, ag, bc, bd, be, bf int32
	var bg, bh, bi, bj, E, F, G, bk, bl, H, I, J, K, bm, bn, k int32
	var l, n, bo, bp, bq, br, bs, d, e, bt, s, t, bu, bv, L, bw int32
	var bx, N, by, bz, y, O, cr, cs, ct, P, bA, bB, Q, bC, bD, bE int32
	var z int32
	var cu int64
	_, _ = bL, ct
	bF = m.G0
	b = bF - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ah = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bG
	cu = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cu
	if l3 == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto m
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto n
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 74774
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 29060
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, B+106516, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q == 0 {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	bE = m.G1
	Fn10030(m, bE+74747, 1329, bE+1036)
	a = m.M
	z = 0
e:
	m.G0 = b + 112
	return z
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if P == 0 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bA {
		goto d
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 74774
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 29060
	cr = m.G16
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, O+106516, b+32)
	a = m.M
	goto c
G:
	y = o + 2
	goto b
H:
	y = o + 3
	goto b
f:
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bT = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[300])))
	aa = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[301])))
	bU = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bT, aa, bU)
	a = m.M
	if u == 0 {
		goto I
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		g = u
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
	g = u
o:
	bY = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[302])))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if ay == 0 {
		goto J
	}
	b0 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, g, ax)
	a = m.M
	h = b0
K:
	if h != 0 {
		goto L
	}
	az = 0
	H = g
	I = az
	J = az
	K = 1332
M:
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		k = I
		l = J
		n = K
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		k = I
		l = J
		n = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	k = I
	l = J
	n = K
h:
	if k == 0 {
		d = l
		e = n
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		d = l
		e = n
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		d = l
		e = n
		goto a
	}
	bq = k
	br = l
	bs = n
N:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	d = br
	e = bs
a:
	bt = m.G1
	Fn10030(m, bt+74747, e, bt+1036)
	a = m.M
	s = 0
	t = d
p:
	if t == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		z = s
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		z = s
		goto e
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		z = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	z = s
	goto e
q:
	an = (2 - l2) & 3
	if an == 0 {
		Z = l2
		goto O
	}
	X = l2
	Y = b + 64 + l2<<2
	ao = an
P:
	bO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bO == 0 {
		y = X
		goto b
	}
	ap = X + 1
	aq = ao + -1
	if aq != 0 {
		X = ap
		Y = Y + 4
		ao = aq
		goto P
	}
	Z = ap
O:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = Z
	p = b + 64 + Z<<2
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if bP == 0 {
		y = o
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bQ != 0 {
		goto R
	}
	y = o + 1
	goto b
D:
	W = 0
	bM = m.G1
	bN = Fn10131(m, l3, ai, b+80, W, b+64, l2, A, bM+74774, W)
	a = m.M
	if bN < W {
		goto c
	}
	goto q
m:
	if l2 != 2 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < am {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = am + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	goto f
n:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ak + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	T = 0
	bH = m.G1
	bI = Fn10131(m, l3, ai, b+80, T, b+64, l2, A, bH+74774, T)
	a = m.M
	if bI < T {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto n
R:
	bR = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bR == 0 {
		goto G
	}
	bS = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bS == 0 {
		goto H
	}
	ar = o + 4
	if ar != 2 {
		o = ar
		p = p + 16
		goto Q
	}
	goto f
k:
	d = 0
	e = 1332
	goto a
I:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto W
	}
	bV = m.G20
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, av, bW)
	a = m.M
	if bX == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aw = Fn10033(m, aa)
	a = m.M
	if aw == 0 {
		goto k
	}
	g = aw
	goto o
J:
	b1 = m.Env.PyObject_GetAttr(m, g, ax)
	a = m.M
	h = b1
	goto K
L:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b3 = m.G32
	if b2 == b3 {
		goto X
	}
	q = 0
	aG = b + 84
	v = h
	aH = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	aI = 0
	c = Fn10014(m, v, aG, aH, aI)
	a = m.M
	if q == aI {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if c == 0 {
		goto k
	}
	b4 = m.G26
	if c == b4 {
		goto t
	}
	b5 = m.G14
	if c == b5 {
		goto t
	}
	b6 = m.G5
	if c != b6 {
		goto Z
	}
t:
	b7 = m.G26
	aO = base.B2i32(c == b7)
aa:
	if aO == 0 {
		goto ab
	}
	b8 = m.G1
	aP = 1335
	C = m.Env.PyObject_Repr(m, at)
	a = m.M
	if C == 0 {
		d = c
		e = aP
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[303])))
	ca = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cb = m.G33
	if ca == cb {
		f = C
		goto ac
	}
	aQ = Fn10133(m, C, b9)
	a = m.M
	if aQ == 0 {
		d = c
		e = aP
		goto a
	}
	f = aQ
ac:
	cc = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[304])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aS == 0 {
		goto ad
	}
	ce = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, c, aR)
	a = m.M
	j = ce
ae:
	ad = 1336
	if j != 0 {
		goto af
	}
	bi = 0
	bj = ad
ag:
	E = bi
	F = 0
	G = bj
u:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto v
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if E == 0 {
		k = F
		l = c
		n = G
		goto h
	}
	H = E
	I = F
	J = c
	K = G
	goto M
X:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aD + 1
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	q = ac
	aG = b + 80
	v = ab
	aH = 2
	goto Y
Z:
	aN = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aN {
		aO = aN
		goto aa
	}
	d = c
	e = 1333
	goto a
x:
	E = 0
	F = r
	G = ad
	goto u
ab:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		s = bf
		t = c
		goto p
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	s = bh
	t = c
	goto p
ad:
	cf = m.Env.PyObject_GetAttr(m, c, aR)
	a = m.M
	j = cf
	goto ae
af:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ae = 0
	r = Fn10014(m, j, b+80|4, -2147483648, ae)
	a = m.M
	if r == ae {
		E = j
		F = ae
		G = ad
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cg = m.G1
	D = m.Env.PyObject_Repr(m, r)
	a = m.M
	if D == 0 {
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[303])))
	ci = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cj = m.G33
	if ci == cj {
		i = D
		goto aj
	}
	aV = Fn10133(m, D, ch)
	a = m.M
	if aV == 0 {
		goto x
	}
	i = aV
aj:
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	af = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	cn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	co = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a0 = 25
	a1 = 31
	a2 = 2
	a3 = 7
	w = Fn10134(m, b+80, 5, cn+co+59, aZ<<(uint(a0)%32)>>(uint(a1)%32)+int32(uint32(aZ)>>(uint(a2)%32))&a3|(aY<<(uint(a0)%32)>>(uint(a1)%32)+int32(uint32(aY)>>(uint(a2)%32))&a3))
	a = m.M
	if w == 0 {
		bi = i
		bj = 1335
		goto ag
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	cp = m.G34
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	x = Fn10014(m, cq, b+76, -2147483647, a8)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	bb = 1334
	if x == 0 {
		d = c
		e = bb
		goto a
	}
	ag = 0
	Fn10067(m, x, ag, ag, ag)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		d = c
		e = bb
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	be = 1334
	if bd != 0 {
		d = c
		e = be
		goto a
	}
	bq = x
	br = c
	bs = be
	goto N
}
func Fn10281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, b, aa, bt, C, ab, N, ac, O, ad, P, bu, bv, Q, ae, R int32
	var af, D, bw, bx, by, S, bz, bA, ag, T, U, ah, bB, ai, aj, V int32
	var p, q, bC, bD, bE, bF, ak, al, bG, bH, bI, W, bJ, u, am, an int32
	var bK, bL, bM, ao, e, bN, ap, bO, aq, bP, bQ, d, ar, r, as, at int32
	var au, bR, X, bS, v, av, aw, bT, bU, bV, ax, c, ay, bW, az, aA int32
	var aB, E, bX, bY, aC, aD, bZ, b0, b1, b2, i, b3, b4, f, aE, aF int32
	var aG, aH, b5, F, b6, b7, b8, aI, g, aJ, b9, ca, aK, cb, cc, aL int32
	var aM, aN, aO, aP, w, aQ, aR, aS, aT, cd, ce, Y, Z, aU, aV, aW int32
	var aX, aY, s, x, aZ, a0, G, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, h, j, k, bc, bd, y, z, be, bf, l, n, bg, bh, o int32
	var bi, t, H, bj, bk, I, bl, bm, A, J, cf, cg, ch, K, bn, bo int32
	var L, bp, bq, br, B int32
	var ci int64
	_, _ = by, ch
	bs = m.G0
	b = bs - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aa = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	ci = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ci
	if l3 == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto n
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto o
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 29060
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, D+106516, b)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		goto h
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	br = m.G1
	Fn10030(m, br+85721, 1604, br+1036)
	a = m.M
	B = 0
f:
	m.G0 = b + 96
	return B
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto e
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bo
	if bo != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 29060
	cf = m.G16
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, J+106516, b+32)
	a = m.M
	goto d
K:
	A = p + 2
	goto b
L:
	A = p + 3
	goto b
g:
	al = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bI = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[300])))
	W = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[310])))
	bJ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bI, W, bJ)
	a = m.M
	if u == 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		e = u
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = am + 1
	e = u
p:
	bN = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[311])))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aq == 0 {
		goto N
	}
	bP = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	d = bP
O:
	ar = 1605
	r = 0
	if d == r {
		h = e
		j = ar
		k = r
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	au = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[300])))
	X = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[312])))
	bS = *(*int32)(unsafe.Add(a, uint32(X)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bR, X, bS)
	a = m.M
	if v == 0 {
		goto P
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		c = v
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = av + 1
	c = v
r:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+87)))
	if bW&1 == 0 {
		goto Q
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		i = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
	i = c
i:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[313])))
	f = m.Env.PyObject_Format(m, i, b4)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if f != 0 {
		goto R
	}
	h = c
	j = 1606
	k = r
c:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto t
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if d == 0 {
		l = j
		n = k
		goto j
	}
	y = j
	z = k
u:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		l = y
		n = z
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		l = y
		n = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = y
	n = z
j:
	if n == 0 {
		o = l
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		o = l
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		o = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = l
a:
	bi = m.G1
	Fn10030(m, bi+85721, o, bi+1036)
	a = m.M
	t = 0
v:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		B = t
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		B = t
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		B = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	B = t
	goto f
w:
	ag = (2 - l2) & 3
	if ag == 0 {
		V = l2
		goto S
	}
	T = l2
	U = b + 56 + l2<<2
	ah = ag
T:
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	if bB == 0 {
		A = T
		goto b
	}
	ai = T + 1
	aj = ah + -1
	if aj != 0 {
		T = ai
		U = U + 4
		ah = aj
		goto T
	}
	V = ai
S:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = V
	q = b + 56 + V<<2
U:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if bC == 0 {
		A = p
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bD != 0 {
		goto V
	}
	A = p + 1
	goto b
H:
	S = 0
	bz = m.G1
	bA = Fn10131(m, l3, ab, b+80, S, b+56, l2, C, bz+86993, S)
	a = m.M
	if bA < S {
		goto d
	}
	goto w
n:
	if l2 != 2 {
		goto J
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto g
o:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	P = 0
	bu = m.G1
	bv = Fn10131(m, l3, ab, b+80, P, b+56, l2, C, bu+86993, P)
	a = m.M
	if bv < P {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto w
I:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto o
V:
	bE = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bE == 0 {
		goto K
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bF == 0 {
		goto L
	}
	ak = p + 4
	if ak != 2 {
		p = ak
		q = q + 16
		goto U
	}
	goto g
M:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto x
	}
	bK = m.G20
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, an, bL)
	a = m.M
	if bM != 0 {
		goto aa
	}
	o = 1605
	goto a
x:
	ao = Fn10033(m, W)
	a = m.M
	if ao != 0 {
		e = ao
		goto p
	}
	o = 1605
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
N:
	bQ = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	d = bQ
	goto O
y:
	y = 1606
	z = 0
	goto u
P:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ab
	}
	bT = m.G20
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aw, bU)
	a = m.M
	if bV == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	ax = Fn10033(m, X)
	a = m.M
	if ax == 0 {
		goto y
	}
	c = ax
	goto r
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+48))
	if aA == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if aB == 0 {
		goto l
	}
	E = m.T0[aB].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if E == 0 {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bY = m.G27
	if bX == bY {
		i = E
		goto i
	}
	aC = Fn10242(m, E)
	a = m.M
	if aC != 0 {
		i = aC
		goto i
	}
	h = c
	j = 1606
	k = r
	goto c
l:
	aD = 1606
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ != 0 {
		h = c
		j = aD
		k = r
		goto c
	}
	b0 = m.G1
	b1 = m.G16
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	m.Env.PyErr_SetString(m, b2, b0+77377)
	a = m.M
	h = c
	j = aD
	k = r
	goto c
R:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	b5 = m.G1
	F = m.Env.PyObject_Str(m, bG)
	a = m.M
	if F == 0 {
		goto A
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[303])))
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b8 = m.G33
	if b7 == b8 {
		g = F
		goto ac
	}
	aI = Fn10133(m, F, b6)
	a = m.M
	if aI == 0 {
		goto A
	}
	g = aI
ac:
	aJ = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	cb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aM = 25
	aN = 31
	aO = 2
	aP = 7
	w = Fn10134(m, b+80, 4, cb+cc+34, aL<<(uint(aM)%32)>>(uint(aN)%32)+int32(uint32(aL)>>(uint(aO)%32))&aP|(aK<<(uint(aM)%32)>>(uint(aN)%32)+int32(uint32(aK)>>(uint(aO)%32))&aP))
	a = m.M
	if w != 0 {
		goto ad
	}
	h = g
	j = ar
	k = f
	goto c
A:
	y = 1606
	z = f
	goto u
ad:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = m.G32
	if cd == ce {
		goto ae
	}
	aY = b + 72
	s = 0
	x = d
	aZ = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	a0 = 0
	G = Fn10014(m, x, aY, aZ, a0)
	a = m.M
	if s == a0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	if G != 0 {
		goto ag
	}
	o = 1605
	goto a
ae:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aU {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU + 1
ah:
	aV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aV {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aV + 1
ai:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto F
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	aY = b + 68
	s = Z
	x = Y
	aZ = 3
	goto af
ag:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	a9 = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ba {
		t = a9
		goto v
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba + 1
	t = bb
	goto v
}
func Fn10456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, D, bj, q, U, E, V, F, W, G, X, H, Y, bk, bl int32
	var I, Z, J, aa, K, ab, L, ac, r, bm, bn, bo, bp, bq, ad, ae int32
	var N, af, O, br, ag, ah, P, g, h, bs, bt, bu, bv, ai, aj, d int32
	var ak, bw, bx, Q, al, by, R, bz, j, am, an, bA, bB, bC, ao, e int32
	var bD, bE, S, T, ap, aq, ar, as, k, at, i, au, av, l, aw, ax int32
	var ay, az, bF, bG, c, aA, aB, aC, aD, aE, bH, bI, s, aF, aG, aH int32
	var aI, bJ, aJ, bK, bL, bM, aK, t, aL, bN, aM, bO, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, n, aY, aZ, f, u, a0, a1, v, a2 int32
	var a3, w, a4, a5, x, a6, a7, o, y, bP, bQ, bR, z, a8, a9, A int32
	var ba, bb, B, bc, bd, C, be, bf, bg, p int32
	var bh, bS, bT int64
	_, _ = bo, bR
	bi = m.G0
	b = bi - 112
	m.G0 = b
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	D = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	bS = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	if l3 == 0 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto o
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 12874
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29060
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, r+106516, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ba {
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bb
	if bb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	bg = m.G1
	Fn10311(m, bg+12850, 517, bg+2132)
	a = m.M
	p = 0
d:
	m.G0 = b + 112
	return p
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	if a9 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 12874
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29060
	bP = m.G16
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, y+106516, b+32)
	a = m.M
	goto b
I:
	o = h + 2
	goto a
J:
	o = h + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
K:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	al = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[319])))
	R = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[320])))
	bz = *(*int32)(unsafe.Add(a, uint32(R)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, by, R, bz)
	a = m.M
	if j == 0 {
		goto L
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		e = j
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = am + 1
	e = j
s:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = m.G32
	if bD == bE {
		goto M
	}
	k = e
	at = b + 68
	i = 0
	au = -2147483648
N:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	l = Fn10303(m, k, at, au)
	a = m.M
	if i == av {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if l == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, bG, b+64, int32(-2147483645), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if c == 0 {
		goto O
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bI, b+64, int32(-2147483644), int32(0))
	a = m.M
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
	if s != 0 {
		goto Q
	}
	aW = 520
R:
	aX = m.G1
	Fn10311(m, aX+12850, aW, aX+2132)
	a = m.M
	n = 0
x:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		f = n
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		f = n
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = n
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		p = f
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		p = f
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = f
	goto d
y:
	ad = 0
	ae = (ad - l2) & 3
	if ae == ad {
		P = l2
		goto S
	}
	N = b + 96 + l2<<2
	af = ae
	O = l2
T:
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	if br == 0 {
		o = O
		goto a
	}
	ag = O + 1
	ah = af + -1
	if ah != 0 {
		N = N + 4
		af = ah
		O = ag
		goto T
	}
	P = ag
S:
	if uint32(l2+-1) < 3 {
		goto e
	}
	g = b + 96 + P<<2
	h = P
U:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if bs == 0 {
		o = h
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bt != 0 {
		goto V
	}
	o = h + 1
	goto a
F:
	bp = m.G1
	bq = Fn10403(m, l3, U, b+64, b+96, l2, q, bp+12874)
	a = m.M
	if bq < 0 {
		goto b
	}
	goto y
o:
	if l2 != 4 {
		goto H
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	goto e
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	bk = m.G1
	bl = Fn10403(m, l3, U, b+64, b+96, l2, q, bk+12874)
	a = m.M
	if bl < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto y
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	goto p
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	goto q
G:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto r
V:
	bu = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bu == 0 {
		goto I
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bv == 0 {
		goto J
	}
	ai = 4
	aj = h + ai
	if aj != ai {
		g = g + 16
		h = aj
		goto U
	}
	goto e
z:
	f = 0
	goto k
O:
	aV = m.G1
	Fn10311(m, aV+12850, 519, aV+2132)
	a = m.M
	goto z
j:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aU = m.G1
	Fn10311(m, aU+12850, 519, aU+2132)
	a = m.M
	goto z
L:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto ae
	}
	bA = m.G20
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, an, bB)
	a = m.M
	if bC == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	ao = Fn10304(m, R)
	a = m.M
	if ao == 0 {
		goto j
	}
	e = ao
	goto s
M:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
af:
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
ag:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto B
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	k = S
	at = b + 64
	i = T
	au = 1
	goto N
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto C
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	bJ = m.G9
	aJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aJ {
		goto ah
	}
	bK = m.G9
	*(*int32)(unsafe.Add(a, uint32(bK))) = aJ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[323])))
	aK = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	t = m.Env.PyObject_VectorcallMethod(m, bM, b+64, int32(-2147483644), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		goto D
	}
	bN = m.G9
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = aM
	if aM != 0 {
		goto D
	}
	bO = m.G9
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
D:
	if t == 0 {
		aW = 521
		goto R
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		n = aP
		goto x
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	n = aR
	goto x
}
func Fn10693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, b, ar, bC, G, as, W, at, X, au, bD, bE, Y, av, Z, aw int32
	var H, bF, bG, bH, bI, bJ, ax, aa, ab, ay, bK, az, aA, ac, t, u int32
	var bL, bM, bN, bO, aB, ad, c, aC, bP, bQ, aD, j, aE, aF, bR, bS int32
	var aG, aH, aI, aJ, aK, k, bT, ae, l, bU, aL, af, aM, ag, aN, bV int32
	var n, d, e, aO, bW, bX, o, aP, aQ, bY, aR, aS, aT, aU, aV, aW int32
	var y, bZ, p, h, b0, aX, b1, b2, b3, b4, b5, ah, aY, ai, aZ, b6 int32
	var a0, aj, a1, b7, b8, ak, b9, I, a2, J, a3, a4, ca, al, a5, cb int32
	var cc, z, a6, K, a7, a8, a9, ba, bb, bc, bd, L, be, bf, bg, bh int32
	var A, B, C, bi, bj, bk, g, bl, cd, ce, bm, bn, bo, cf, v, w int32
	var x, cg, am, N, an, ao, ch, O, ap, P, Q, aq, bp, q, r, s int32
	var bq, br, i, f, R, bs, bt, S, bu, bv, D, T, ci, cj, ck, U int32
	var bw, bx, V, by, bz, bA, E, F int32
	var cl int64
	_, _ = bH, ck
	bB = m.G0
	b = bB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ar = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	cl = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	if l3 == 0 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto u
	}
	as = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto v
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 73469
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 29060
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, H+106516, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	bA = m.G1
	Fn10620(m, bA+73439, 172, bA+3015)
	a = m.M
	E = 0
	F = b
f:
	m.G0 = F + 80
	return E
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bw {
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bx
	if bx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 73469
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 29060
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, T+106516, b+32)
	a = m.M
	goto d
F:
	D = t + 2
	goto b
G:
	D = t + 3
	goto b
g:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aD = 0
	j = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483646), aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bR = m.G1
	if j != 0 {
		goto I
	}
	v = 178
	w = aD
	x = bR + 3015
c:
	cg = m.G1
	Fn10620(m, cg+73439, v, x)
	a = m.M
	am = 0
	N = j
	an = w
	ao = b
J:
	if N == 0 {
		q = am
		r = an
		s = ao
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	O = am
	ap = N
	P = an
	Q = ao
	aq = ch
K:
	if 1073741823 < aq {
		q = O
		r = P
		s = Q
		goto l
	}
	bp = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bp
	if bp != 0 {
		q = O
		r = P
		s = Q
		goto l
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	q = O
	r = P
	s = Q
l:
	if r == 0 {
		i = q
		f = s
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		i = q
		f = s
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = br
	if br != 0 {
		i = q
		f = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = q
	f = s
h:
	R = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if R == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	S = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if S == 0 {
		E = i
		F = f
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bu {
		E = i
		F = f
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bv
	if bv != 0 {
		E = i
		F = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	E = i
	F = f
	goto f
x:
	ax = (2 - l2) & 3
	if ax == 0 {
		ac = l2
		goto L
	}
	aa = l2
	ab = b + 56 + l2<<2
	ay = ax
M:
	bK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bK == 0 {
		D = aa
		goto b
	}
	az = aa + 1
	aA = ay + -1
	if aA != 0 {
		aa = az
		ab = ab + 4
		ay = aA
		goto M
	}
	ac = az
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	t = ac
	u = b + 56 + ac<<2
N:
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if bL == 0 {
		D = t
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if bM != 0 {
		goto O
	}
	D = t + 1
	goto b
C:
	bI = m.G1
	bJ = Fn10676(m, l3, as, b+64, b+56, l2, G, bI+73469)
	a = m.M
	if bJ < 0 {
		goto d
	}
	goto x
u:
	if l2 != 2 {
		goto E
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto g
v:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	bD = m.G1
	bE = Fn10676(m, l3, as, b+64, b+56, l2, G, bD+73469)
	a = m.M
	if bE < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto x
D:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto v
O:
	bN = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if bN == 0 {
		goto F
	}
	bO = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if bO == 0 {
		goto G
	}
	aB = t + 4
	if aB != 2 {
		t = aB
		u = u + 16
		goto N
	}
	goto g
I:
	bS = m.G5
	if j != bS {
		goto T
	}
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		i = aG
		f = b
		goto h
	}
	aI = m.G5
	aJ = aH + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	O = aI
	ap = j
	P = 0
	Q = b
	aq = aJ
	goto K
T:
	if j != 0 {
		goto U
	}
	aK = 178
V:
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(k)+92))
	ae = bT
W:
	l = *(*int32)(unsafe.Add(a, uint32(ae)))
	if l == 0 {
		goto X
	}
	bU = m.G5
	if l != bU {
		goto Y
	}
X:
	aL = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aL != 0 {
		ae = aL
		goto W
	}
	af = 0
	n = af
	d = af
	e = af
Z:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	o = m.Env.PyObject_VectorcallMethod(m, bX, b+64, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bY = m.G1
	if o == 0 {
		goto ab
	}
	if d == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if n == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e == 0 {
		g = o
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		g = o
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		g = o
		goto a
	}
	bk = o
ac:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = bk
a:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bl + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bm = m.Env.PyObject_VectorcallMethod(m, ce, b+64, int32(-2147483644), int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	cf = m.G1
	if bm != 0 {
		am = bm
		N = j
		an = g
		ao = b
		goto J
	}
	v = 185
	w = g
	x = cf + 3015
	goto c
U:
	aK = 0
	goto V
Y:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aM + 1
ae:
	ag = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aN {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aN + 1
af:
	bV = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	n = l
	d = ag
	e = bV
	goto Z
ab:
	y = *(*int32)(unsafe.Add(a, uint32(k)+88))
	bZ = m.G3
	if y == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if p != h {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = 0
	J = y
ah:
	a3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a4
	if a4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	ca = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[329])))
	a5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a5 {
		z = al
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a5 + 1
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[329])))
	z = cc
ai:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+92))
	K = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = n
	if K == 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a7 {
		goto q
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a8
	if a8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto r
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if e == 0 {
		g = z
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		g = z
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc == 0 {
		bk = z
		goto ac
	}
	g = z
	goto a
i:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = n
	if L == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < be {
		goto s
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bf
	if bf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	if d == 0 {
		goto t
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto t
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if o != 0 {
		goto aj
	}
	A = 182
ak:
	if o != 0 {
		goto al
	}
	B = bY + 3015
am:
	C = 0
	if e == C {
		v = A
		w = C
		x = B
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		v = A
		w = C
		x = B
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		v = A
		w = C
		x = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	v = A
	w = C
	x = B
	goto c
ag:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	if aX&67108864 == 0 {
		goto an
	}
	b1 = Fn10635(m, p, h)
	a = m.M
	ak = b1
A:
	if ak == 0 {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+88))
	I = b9
B:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = a2
	if I == a2 {
		goto p
	}
	J = I
	goto ah
an:
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+84))
	if -1 < b3 {
		goto j
	}
	if -1 < aX {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if b4&1073741824 == 0 {
		goto j
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if b5&64 == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if ah == 0 {
		goto ao
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if aY < 1 {
		goto i
	}
	ai = ah + 16
	aZ = aY
ap:
	b6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if b6 == h {
		I = y
		goto B
	}
	a0 = aZ + -1
	if a0 == 0 {
		goto i
	}
	ai = ai + 4
	aZ = a0
	goto ap
j:
	b8 = m.Env.PyErr_GivenExceptionMatches(m, p, h)
	a = m.M
	ak = b8
	goto A
ao:
	aj = p
aq:
	if aj == 0 {
		goto ar
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aj)+128))
	if a1 != h {
		aj = a1
		goto aq
	}
	I = y
	goto B
ar:
	b7 = m.G23
	ak = base.B2i32(h == b7)
	goto A
aj:
	A = aK
	goto ak
al:
	B = 0
	goto am
}
func Fn10955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, bj, b, c, bk, P, Q, V, bl, bm, j, B, bn, bo, bp, C int32
	var W, k, X, D, Y, bq, Z, aa, t, br, E, bs, bt, bu, ab, ac int32
	var bv, ad, ae, af, ag, ah, ai, aj, ak, d, al, F, am, l, bw, bx int32
	var G, an, ao, ap, aq, ar, H, as, by, at, au, h, bz, bA, av, aw int32
	var ax, ay, i, az, aA, bB, u, bC, bD, bE, bF, bG, v, aB, aC, aD int32
	var bH, R, bI, w, aE, x, I, aF, aG, aH, aI, bJ, bK, bL, aJ, e int32
	var bM, aK, bN, aL, bO, bP, g, J, aM, bQ, n, bR, S, bS, aN, bT int32
	var T, bU, bV, bW, bX, bY, bZ, b0, b1, y, b2, aO, aP, b3, b4, b5 int32
	var aQ, aR, b6, aS, f, aT, aU, K, U, b7, b8, b9, aV, aW, ca, cb int32
	var o, aX, aY, aZ, a0, a1, cc, cd, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var L, ba, bb, p, q, bc, r, s, bd, be, N, bf, bg, bh, bi, z int32
	var ce, O int64
	_, _, _, _ = bp, br, bu, bz
	A = 0
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == A {
		z = A
		goto e
	}
	bk = m.G1
	ce = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ce
	if l3 == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto b
	}
	if P == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 27298
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 107136
	bs = m.G16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, E+106516, b)
	a = m.M
b:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto l
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	ak = m.G1
	Fn10742(m, ak+27036, 255, ak+3421)
	a = m.M
	z = A
e:
	m.G0 = b + 80
	return z
f:
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		z = s
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		z = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = s
	goto e
c:
	bc = m.G1
	Fn10742(m, bc+27036, q, bc+3421)
	a = m.M
	r = p
	s = 0
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		l = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = al + 1
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < am {
		l = F
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = am + 1
	l = F
o:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	G = m.Env.PyObject_VectorcallMethod(m, bx, b+64, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if G != 0 {
		goto E
	}
	p = d
	q = 275
	goto c
q:
	bv = *(*int32)(unsafe.Add(a, uint32(D)+152))
	ad = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, D, 0)
	a = m.M
	if ad != 0 {
		d = ad
		goto n
	}
	ae = 255
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		p = af
		q = ae
		goto c
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	p = ah
	q = ae
	goto c
F:
	if j == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
h:
	X = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[331])))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[332])))
	if Y < 1 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bq != 12 {
		goto q
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[332]))) = aa
	t = *(*int32)(unsafe.Add(a, uint32(Z+1017588+aa<<2)+3472))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	br = m.Env.PyObject_Init(m, t, D)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	d = t
	goto n
j:
	if l2 != 1 {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	k = C
	goto h
k:
	bl = m.G1
	bm = Fn10931(m, l3, l1+l2<<2, b+64, c, b+60, l2, P, bl+27298, 1)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bm < 0 {
		goto F
	}
	if l2 != 0 {
		k = j
		goto h
	}
	if j != 0 {
		k = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 27298
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 107136
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, B+106516, b+32)
	a = m.M
	goto b
C:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto k
E:
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	ar = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[334])))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[335])))
	if as < 1 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if by != 36 {
		goto s
	}
	at = m.G1
	au = as + -1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[335]))) = au
	h = *(*int32)(unsafe.Add(a, uint32(at+1017588+au<<2)+3508))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	O = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(h))) = O
	bz = m.Env.PyObject_Init(m, h, H)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	i = h
I:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
J:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
K:
	bB = m.G2
	u = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[336])))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[337])))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[338])))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[339])))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[340])))
	v = Fn10942(m, bC, bB+6095, bD, i, bE, bF, bG)
	a = m.M
	if v == 0 {
		x = i
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aD = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[341])))
	R = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[342])))
	bI = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bH, R, bI)
	a = m.M
	if w == 0 {
		goto L
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		e = w
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aE + 1
	e = w
u:
	bM = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[343])))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aL == 0 {
		goto M
	}
	bO = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, e, aK)
	a = m.M
	g = bO
N:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto O
	}
	if 1073741823 < J {
		goto v
	}
	aM = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	bQ = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[344])))
	if n == 0 {
		goto w
	}
	bR = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[345])))
	if S == 4 {
		goto P
	}
	switch S + -128 {
	case 0:
		goto Q
	case 1:
		goto w
	case 2:
		goto R
	default:
	}
	switch S + -1 {
	case 0:
		goto S
	default:
	case 2:
		goto T
	}
w:
	b1 = m.G0
	y = b1 - 16
	m.G0 = y
	b2 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[346])))
	if aO != 0 {
		aQ = aO
		goto U
	}
	aP = 0
	b3 = Fn10958(m)
	a = m.M
	if b3 < aP {
		aS = aP
		goto V
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[346])))
	aQ = b5
U:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aR
	b6 = Fn10734(m, aQ, y+12, -2147483647, aR)
	a = m.M
	aS = b6
V:
	m.G0 = y + 16
	f = aS
d:
	if f == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aT = b + 64 | 4
	aU = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[347])))
	U = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[348])))
	if U != b7 {
		goto X
	}
	aV = 24
Y:
	aW = *(*int32)(unsafe.Add(a, uint32(K+aV)))
	if aW == 0 {
		goto x
	}
	ca = m.T0[aW].(func(*base.Module, int32, int32, int32, int32) int32)(m, K, aT, -2147483645, 0)
	a = m.M
	o = ca
Z:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if o == 0 {
		goto a
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	a2 = Fn10734(m, cd, b+68, -2147483647, a1)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if a2 == 0 {
		goto a
	}
	L = a2
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		r = d
		s = L
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		r = d
		s = L
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = d
	s = L
	goto f
a:
	a9 = m.G1
	Fn10742(m, a9+27036, 277, a9+3421)
	a = m.M
	L = 0
	goto aa
L:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto ab
	}
	bJ = m.G20
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, aI, bK)
	a = m.M
	if bL == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aJ = Fn10749(m, R)
	a = m.M
	if aJ == 0 {
		goto a
	}
	e = aJ
	goto u
i:
	I = 276
	aF = m.G1
	Fn10742(m, aF+34868, I, aF+3421)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		p = d
		q = I
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		p = d
		q = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = d
	q = I
	goto c
s:
	bA = *(*int32)(unsafe.Add(a, uint32(H)+152))
	av = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, H, 0)
	a = m.M
	if av != 0 {
		i = av
		goto I
	}
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		x = aw
		goto i
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	x = ay
	goto i
M:
	bP = m.Env.PyObject_GetAttr(m, e, aK)
	a = m.M
	g = bP
	goto N
B:
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto a
W:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto a
	}
	a8 = g
	goto B
O:
	if 1073741823 < J {
		goto a
	}
	a5 = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 == 0 {
		a8 = e
		goto B
	}
	goto a
S:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[350])))
	b0 = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	f = b0
	goto d
T:
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[350])))
	bX = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, c, bW, 0)
	a = m.M
	f = bX
	goto d
R:
	T = 0
	bU = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, T, T, T)
	a = m.M
	f = bU
	goto d
Q:
	aN = 0
	bT = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, aN)
	a = m.M
	f = bT
	goto d
P:
	bS = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	f = bS
	goto d
x:
	cb = m.Env.PyObject_VectorcallDict(m, K, aT, int32(-2147483645), int32(0))
	a = m.M
	o = cb
	goto Z
X:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+85)))
	if b8&8 == 0 {
		goto x
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(U)+28))
	aV = b9
	goto Y
}
func Fn10986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bn, b, ab, v, ac, K, ad, L, ae, N, af, O, bo, bp, P int32
	var ag, Q, ah, R, ai, w, bq, br, bs, S, bt, bu, aj, ak, T, U int32
	var bv, V, W, j, k, bw, bx, by, bz, al, am, x, X, bA, c, an int32
	var bB, ao, ap, n, bC, bD, aq, ar, as, at, au, d, av, y, bE, bF int32
	var e, aw, ax, ay, z, az, bG, aA, aB, g, bH, bI, aC, aD, aE, aF int32
	var f, aG, aH, bJ, o, bK, bL, bM, bN, bO, p, aI, aJ, aK, aL, bP int32
	var bQ, q, aM, aN, aO, aP, aQ, A, aR, aS, Y, Z, aT, aU, aV, aW int32
	var r, aX, l, aY, aZ, a0, a1, a2, a3, a4, a5, a6, h, i, a7, s int32
	var B, a8, a9, C, ba, bb, D, bc, bd, E, be, bf, t, F, bR, bS int32
	var bT, G, bg, bh, H, bi, bj, I, bk, bl, bm, u int32
	var bU, bV, J int64
	_, _, _, _ = bs, bC, bH, bT
	aa = 0
	bn = m.G0
	b = bn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ab = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	if l3 == aa {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto n
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 39649
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 29060
	bq = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, w+106516, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bm = m.G1
	Fn10742(m, bm+39618, 361, bm+3421)
	a = m.M
	u = 0
e:
	m.G0 = b + 96
	return u
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bg {
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 39649
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 29060
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, F+106516, b+32)
	a = m.M
	goto c
F:
	t = k + 2
	goto b
G:
	t = k + 3
	goto b
H:
	t = l2 + U
	goto b
f:
	am = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[353])))
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[354])))
	if an < 1 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bB != 12 {
		goto q
	}
	ao = m.G1
	ap = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[354]))) = ap
	n = *(*int32)(unsafe.Add(a, uint32(ao+1017588+ap<<2)+3616))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	bC = m.Env.PyObject_Init(m, n, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	d = n
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
J:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	if y == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 2
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, bF, b+64, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if e == 0 {
		goto g
	}
	ay = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[356])))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[357])))
	if az < 1 {
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bG != 32 {
		goto t
	}
	aA = m.G1
	aB = az + -1
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[357]))) = aB
	g = *(*int32)(unsafe.Add(a, uint32(aA+1017588+aB<<2)+3652))
	J = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(g))) = J
	bH = m.Env.PyObject_Init(m, g, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	f = g
K:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
L:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1
M:
	bJ = m.G2
	o = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[336])))
	bL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[358])))
	bM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[338])))
	bN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[359])))
	bO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[340])))
	p = Fn10942(m, bK, bJ+6097, bL, f, bM, bN, bO)
	a = m.M
	if p == 0 {
		q = f
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G32
	if bP == bQ {
		goto N
	}
	r = c
	aX = b + 68
	l = 0
	aY = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aZ = 0
	a0 = Fn10734(m, r, aX, aY, aZ)
	a = m.M
	if l == aZ {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if a0 != 0 {
		s = a0
		B = d
		goto P
	}
	h = 363
	i = d
a:
	a7 = m.G1
	Fn10742(m, a7+39618, h, a7+3421)
	a = m.M
	s = 0
	B = i
P:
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
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		u = s
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		u = s
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		u = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = s
	goto e
z:
	aj = 3
	ak = l2 & aj
	if ak == aj {
		W = l2
		goto Q
	}
	T = b + 80 + l2<<2
	U = 0
R:
	bv = *(*int32)(unsafe.Add(a, uint32(T)))
	if bv == 0 {
		goto H
	}
	V = U + 1
	if ak^V != 3 {
		T = T + 4
		U = V
		goto R
	}
	W = l2 + V
Q:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + W<<2
	k = W
S:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if bw == 0 {
		t = k
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bx != 0 {
		goto T
	}
	t = k + 1
	goto b
C:
	S = 0
	bt = m.G1
	bu = Fn10931(m, l3, ac, b+64, S, b+80, l2, v, bt+39649, S)
	a = m.M
	if bu < S {
		goto c
	}
	goto z
n:
	if l2 != 3 {
		goto E
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	goto f
o:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = 0
	bo = m.G1
	bp = Fn10931(m, l3, ac, b+64, O, b+80, l2, v, bo+39649, O)
	a = m.M
	if bp < O {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto z
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto o
D:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto p
T:
	by = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if by == 0 {
		goto F
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bz == 0 {
		goto G
	}
	al = k + 4
	if al != 3 {
		j = j + 16
		k = al
		goto S
	}
	goto f
q:
	bD = *(*int32)(unsafe.Add(a, uint32(x)+152))
	aq = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if aq != 0 {
		d = aq
		goto I
	}
	ar = 361
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		h = ar
		i = as
		goto a
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	h = ar
	i = au
	goto a
N:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aT {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aT + 1
aa:
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aU {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU + 1
ab:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	r = Y
	aX = b + 64
	l = Z
	aY = 2
	goto O
g:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	A = 363
	if e == 0 {
		h = A
		i = d
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		h = A
		i = d
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		h = A
		i = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = A
	i = d
	goto a
j:
	aM = m.G1
	Fn10742(m, aM+35109, 363, aM+3421)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto g
t:
	bI = *(*int32)(unsafe.Add(a, uint32(z)+152))
	aC = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if aC != 0 {
		f = aC
		goto K
	}
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		q = aD
		goto j
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	q = aF
	goto j
}
func Fn10993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bL, b, aq, bM, D, ar, U, as, V, at, W, bN, bO, X, au, Y int32
	var av, E, bP, bQ, bR, Z, bS, bT, aw, aa, ab, ax, bU, ay, az, ac int32
	var k, l, bV, bW, bX, bY, aA, n, aB, o, aC, bZ, b0, c, aD, aE int32
	var aF, aG, b1, b2, aH, aI, F, aJ, b3, ad, G, aK, b4, aL, ae, aM int32
	var aN, q, b5, b6, b7, b8, aO, aP, b9, ca, cb, H, aQ, I, aR, af int32
	var aS, aT, aU, ag, aV, r, s, t, aW, aX, d, aY, aZ, cc, cd, J int32
	var i, a0, ce, p, cf, u, cg, ch, a1, a2, a3, a4, a5, a6, h, f int32
	var e, ci, a7, cj, a8, ck, cl, a9, ba, bb, bc, cm, bd, cn, be, co int32
	var cp, bf, bg, bh, bi, bj, bk, bl, K, ah, ai, bm, bn, cq, cr, cs int32
	var ct, cu, v, aj, w, ak, al, bo, bp, x, am, an, bq, br, ao, L int32
	var N, O, bs, bt, y, j, bu, bv, bw, ap, z, A, bx, by, bz, bA int32
	var bB, g, P, bC, bD, Q, bE, bF, B, R, cv, cw, cx, S, bG, bH int32
	var T, bI, bJ, bK, C int32
	var cy int64
	_, _, _, _, _ = bR, b8, cb, cu, cx
	bL = m.G0
	b = bL - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aq = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bM
	cy = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cy
	if l3 == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto p
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto q
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E + 29060
	bP = m.G16
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, E+106516, b+48)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if T == 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bJ
	if bJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	bK = m.G1
	Fn10742(m, bK+85684, 392, bK+3421)
	a = m.M
	C = 0
e:
	m.G0 = b + 128
	return C
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if S == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R + 29060
	cv = m.G16
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, R+106516, b+80)
	a = m.M
	goto c
J:
	B = k + 2
	goto a
K:
	B = k + 3
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aB + 1
L:
	o = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aC = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	c = m.Env.PyObject_VectorcallMethod(m, b0, b+104, int32(-2147483646), int32(0))
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if c != 0 {
		goto M
	}
	aF = m.G1
	Fn10742(m, aF+85684, 393, aF+3421)
	a = m.M
	g = 0
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if P == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Q == 0 {
		C = g
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bE {
		C = g
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bF
	if bF != 0 {
		C = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	C = g
	goto e
s:
	aw = (2 - l2) & 3
	if aw == 0 {
		ac = l2
		goto N
	}
	aa = l2
	ab = b + 120 + l2<<2
	ax = aw
O:
	bU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bU == 0 {
		B = aa
		goto a
	}
	ay = aa + 1
	az = ax + -1
	if az != 0 {
		aa = ay
		ab = ab + 4
		ax = az
		goto O
	}
	ac = ay
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = ac
	l = b + 120 + ac<<2
P:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if bV == 0 {
		B = k
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bW != 0 {
		goto Q
	}
	B = k + 1
	goto a
G:
	Z = 0
	bS = m.G1
	bT = Fn10931(m, l3, ar, b+104, Z, b+120, l2, D, bS+86993, Z)
	a = m.M
	if bT < Z {
		goto c
	}
	goto s
p:
	if l2 != 2 {
		goto I
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	goto f
q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	W = 0
	bN = m.G1
	bO = Fn10931(m, l3, ar, b+104, W, b+120, l2, D, bN+86993, W)
	a = m.M
	if bO < W {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
H:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	goto q
Q:
	bX = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bX == 0 {
		goto J
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bY == 0 {
		goto K
	}
	aA = k + 4
	if aA != 2 {
		k = aA
		l = l + 16
		goto P
	}
	goto f
M:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G13
	if aG == b1 {
		goto V
	}
	b2 = m.G11
	if aG != b2 {
		goto W
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH != 3 {
		q = aH
		goto t
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aJ {
		ad = aI
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aJ + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = b3
X:
	G = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		aL = ad
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aK + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = b4
Y:
	ae = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aM <= 1073741823 {
		aT = G
		aU = F
		ag = ae
		aV = aM
		goto u
	}
	r = G
	s = F
	t = ae
v:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		h = r
		f = s
		e = t
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX == 0 {
		a3 = r
		a4 = s
		a5 = c
		a6 = t
		goto w
	}
	h = r
	f = s
	e = t
g:
	ci = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[364])))
	cj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if a8 == 0 {
		goto Z
	}
	ck = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, o, a7, f)
	a = m.M
	a9 = ck
aa:
	ba = 0
	if a9 < ba {
		aj = h
		w = f
		ak = e
		al = ba
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto x
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	cm = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[365])))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if be == 0 {
		goto ab
	}
	co = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, o, bd, e)
	a = m.M
	bf = co
ac:
	bg = 0
	if bf < bg {
		L = h
		N = bg
		O = e
		goto y
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		goto z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		z = h
		A = bj
		goto A
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	z = h
	A = bl
A:
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		g = A
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		g = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	g = A
	goto b
h:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto B
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bB = m.G1
	Fn10742(m, bB+85684, 393, bB+3421)
	a = m.M
	g = 0
	goto b
i:
	if j == 0 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto m
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	bw = m.G1
	Fn10742(m, bw+85684, 393, bw+3421)
	a = m.M
	ap = 0
	if y == ap {
		g = ap
		goto b
	}
	z = y
	A = ap
	goto A
y:
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bs {
		y = L
		j = N
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bt
	if bt != 0 {
		y = L
		j = N
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	y = L
	j = N
	goto i
C:
	if x == 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	ao = 0
	if an == ao {
		y = ao
		j = am
		goto i
	}
	L = ao
	N = am
	O = an
	goto y
l:
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	x = aj
	am = al
	an = ak
	goto C
o:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto E
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cq = Fn10939(m)
	a = m.M
	if cq != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	cr = m.G1
	cs = m.G34
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, cr+55638, b+32)
	a = m.M
ad:
	v = 0
	if i == v {
		x = K
		am = v
		an = v
		goto C
	}
	aj = K
	w = i
	ak = v
	al = v
	goto l
w:
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	h = a3
	f = a4
	e = a6
	goto g
W:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(cd)+112))
	i = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if i != 0 {
		goto ae
	}
	a0 = 0
	K = a0
	ah = cc + 29060
	ai = a0
	goto o
u:
	*(*int32)(unsafe.Add(a, uint32(ag))) = aV + 1
	r = aT
	s = aU
	t = ag
	goto v
af:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aQ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aQ + 1
ag:
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aR + 1
ah:
	af = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741824 <= aS {
		r = I
		s = H
		t = af
		goto v
	}
	aT = I
	aU = H
	ag = af
	aV = aS
	goto u
t:
	if q < 4 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	b5 = m.G1
	b6 = m.G34
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, b5+106600, b)
	a = m.M
	goto h
V:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aN == 3 {
		goto af
	}
	q = aN
	goto t
ai:
	if q < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	aO = m.G1
	if q == 1 {
		goto aj
	}
	aP = 29060
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO + aP
	b9 = m.G34
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, aO+55638, b+16)
	a = m.M
	goto h
aj:
	aP = 107136
	goto ak
ae:
	ce = m.G1
	p = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if p == 0 {
		K = 0
		ah = ce + 107136
		ai = 1
		goto o
	}
	cf = m.G1
	u = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if u == 0 {
		K = p
		ah = cf + 29060
		ai = 2
		goto o
	}
	cg = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ch = Fn10938(m, cg, 3)
	a = m.M
	if ch < 0 {
		aj = p
		w = i
		ak = u
		al = d
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		h = p
		f = i
		e = u
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		h = p
		f = i
		e = u
		goto g
	}
	a3 = p
	a4 = i
	a5 = d
	a6 = u
	goto w
Z:
	cl = m.Env.PyObject_SetAttr(m, o, a7, f)
	a = m.M
	a9 = cl
	goto aa
ab:
	cp = m.Env.PyObject_SetAttr(m, o, bd, e)
	a = m.M
	bf = cp
	goto ac
}
func Fn11039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, b, af, bw, C, ag, R, ah, S, ai, T, bx, by, U, aj, V int32
	var ak, D, bz, bA, bB, W, bC, bD, al, X, Y, am, bE, an, ao, Z int32
	var o, p, bF, bG, bH, bI, ap, bJ, bK, q, r, bL, g, aq, bM, aa int32
	var bN, u, ar, as, bO, bP, bQ, at, au, d, bR, av, bS, aw, bT, bU int32
	var s, bV, bW, ab, ac, ax, ay, az, aA, t, v, aB, aC, aD, c, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, bX, bY, aM, e, aN, aO, ad, w, bZ int32
	var b0, b1, b2, h, b3, b4, E, i, aP, aQ, aR, aS, b5, aT, ae, b6 int32
	var aU, j, aV, x, y, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, F, z, G, bd, be, H, I, J, bf, bg int32
	var k, l, bh, bi, f, bj, K, bk, bl, n, L, bm, bn, N, bo, bp int32
	var A, O, b7, b8, b9, P, bq, br, Q, bs, bt, bu, B int32
	var ca int64
	_, _ = bB, b9
	bv = m.G0
	b = bv - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	af = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bw
	ca = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[367])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	if l3 == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto m
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto n
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 47570
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 29060
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+106516, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bs {
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bt
	if bt != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	bu = m.G1
	Fn10742(m, bu+47538, 732, bu+3421)
	a = m.M
	B = 0
e:
	m.G0 = b + 80
	return B
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 47570
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 29060
	b7 = m.G16
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, O+106516, b+32)
	a = m.M
	goto c
H:
	A = o + 2
	goto b
I:
	A = o + 3
	goto b
f:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = 0
	bL = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[368])))
	g = Fn10727(m, bL, r, r, r, r)
	a = m.M
	if g == r {
		goto J
	}
	aq = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[341])))
	aa = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[369])))
	bN = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bM, aa, bN)
	a = m.M
	if u == 0 {
		goto K
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		d = u
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ar + 1
	d = u
o:
	bR = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[370])))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aw == 0 {
		goto L
	}
	bT = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, g, av)
	a = m.M
	s = bT
M:
	if s != 0 {
		goto N
	}
	H = 0
	I = d
	J = 736
O:
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		k = H
		l = J
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		k = H
		l = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	k = H
	l = J
h:
	if k == 0 {
		f = l
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		f = l
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = l
a:
	bj = m.G1
	Fn10742(m, bj+47538, f, bj+3421)
	a = m.M
	K = 0
P:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		n = K
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		n = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = K
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		B = n
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		B = n
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bp
	if bp != 0 {
		B = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	B = n
	goto e
p:
	al = (2 - l2) & 3
	if al == 0 {
		Z = l2
		goto Q
	}
	X = l2
	Y = b + 56 + l2<<2
	am = al
R:
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bE == 0 {
		A = X
		goto b
	}
	an = X + 1
	ao = am + -1
	if ao != 0 {
		X = an
		Y = Y + 4
		am = ao
		goto R
	}
	Z = an
Q:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = Z
	p = b + 56 + Z<<2
S:
	bF = *(*int32)(unsafe.Add(a, uint32(p)))
	if bF == 0 {
		A = o
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bG != 0 {
		goto T
	}
	A = o + 1
	goto b
E:
	W = 0
	bC = m.G1
	bD = Fn10931(m, l3, ag, b+64, W, b+56, l2, C, bC+47570, W)
	a = m.M
	if bD < W {
		goto c
	}
	goto p
m:
	if l2 != 2 {
		goto G
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ak + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto f
n:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = 0
	bx = m.G1
	by = Fn10931(m, l3, ag, b+64, T, b+56, l2, C, bx+47570, T)
	a = m.M
	if by < T {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
F:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto n
T:
	bH = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bH == 0 {
		goto H
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bI == 0 {
		goto I
	}
	ap = o + 4
	if ap != 2 {
		o = ap
		p = p + 16
		goto S
	}
	goto f
J:
	au = m.G1
	Fn10742(m, au+47538, 734, au+3421)
	a = m.M
	n = r
	goto i
K:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto q
	}
	bO = m.G20
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, as, bP)
	a = m.M
	if bQ != 0 {
		goto Y
	}
	f = 736
	goto a
q:
	at = Fn10749(m, aa)
	a = m.M
	if at != 0 {
		d = at
		goto o
	}
	f = 736
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
L:
	bU = m.Env.PyObject_GetAttr(m, g, av)
	a = m.M
	s = bU
	goto M
N:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = m.G32
	if bV == bW {
		goto Z
	}
	t = 0
	v = d
	aB = b + 68
	aC = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	aD = 0
	c = Fn10734(m, v, aB, aC, aD)
	a = m.M
	if t == aD {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto s
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	aK = 736
	if c == 0 {
		f = aK
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aL + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	aM = 0
	e = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483646), aM)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if e != 0 {
		goto ac
	}
	F = aM
	z = c
	G = 737
u:
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		goto v
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if e == 0 {
		k = F
		l = G
		goto h
	}
	H = F
	I = e
	J = G
	goto O
Z:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ax {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ax + 1
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
ae:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	t = ac
	v = ab
	aB = b + 64
	aC = 2
	goto aa
ac:
	ad = 0
	w = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[372])))
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[340])))
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[341])))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[373])))
	h = Fn10733(m, w+884064, ad, bZ, ad, b0, b1, b2)
	a = m.M
	if h == 0 {
		F = ad
		z = c
		G = 738
		goto u
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = m.G32
	if b3 != b4 {
		goto af
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP + 1
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ + 1
ah:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	b5 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[374])))
	if aT == 0 {
		goto ai
	}
	j = aT
	aV = b + 64
	x = E
	y = i
	aW = 2
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aX + 1
ak:
	aY = m.Env.PyObject_Vectorcall(m, x, aV, aW, j)
	a = m.M
	if y == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto y
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	if aY == 0 {
		f = aK
		goto a
	}
	K = aY
	goto P
C:
	F = h
	z = bb
	G = bc
	goto u
al:
	bb = c
	bc = 736
	goto C
ai:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bb = E
	bc = 736
	goto C
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	b6 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[374])))
	if aU == ae {
		goto al
	}
	j = aU
	aV = b + 68
	x = c
	y = ae
	aW = -2147483647
	goto aj
}
func Fn11433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, bo, b, e, U, V, h, W, X, bp, L, N, Y, Z, aa, bq int32
	var br, i, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, D, al, E, bs int32
	var bt, bu, x, am, y, bv, O, bw, z, an, ao, bx, by, bz, ap, f int32
	var bA, aq, bB, ar, bC, bD, d, F, as, bE, bF, bG, P, Q, at, au int32
	var av, aw, ax, v, A, ay, bH, B, az, aA, aB, aC, G, aD, bI, bJ int32
	var bK, aE, bL, j, bM, bN, R, S, aF, aG, aH, aI, C, aJ, w, aK int32
	var c, aL, aM, aN, aO, H, aP, bO, bP, bQ, bR, aQ, bS, aR, bT, bU int32
	var l, bV, aS, aT, g, bW, aU, T, bX, bY, aV, bZ, b0, b1, b2, aW int32
	var I, aX, aY, aZ, a0, a1, b3, b4, b5, a2, a3, a4, n, o, a5, a6 int32
	var p, q, a7, r, s, a8, a9, ba, bb, t, J, bc, bd, be, bf, bg int32
	var bh, bi, K, b6, b7, b8, bj, bk, bl, bm, bn, u int32
	var b9 int64
	_, _, _, _, _ = bu, bK, bQ, b5, b8
	k = 0
	bo = m.G0
	b = bo - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == k {
		u = k
		goto b
	}
	U = 1
	if U < l2 {
		goto C
	}
	V = U
D:
	h = m.Env.PyTuple_FromArray(m, l1+4, V+-1)
	a = m.M
	if h != 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		u = k
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X == 0 {
		bi = k
		goto l
	}
	u = k
b:
	m.G0 = b + 128
	return u
a:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto m
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bn = m.G1
	Fn11366(m, bn+41856, 77, bn+1730)
	a = m.M
	u = k
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K + 41899
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K + 107136
	b6 = m.G16
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, K+106516, b+80)
	a = m.M
	goto a
l:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = bi
	goto b
E:
	bp = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	if l3 == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto a
	}
	if L == 0 {
		goto p
	}
	if l2 == 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Y {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Y + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
F:
	Z = 1
	if l2 < Z {
		goto H
	}
	aa = Z
I:
	bq = m.G1
	br = Fn11427(m, l3, l1+l2<<2, b+112, e, b+108, aa, L, bq+41899, 1)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if br < 0 {
		goto J
	}
	if 0 < l2 {
		x = i
		goto g
	}
	ab = (1 - l2) & 7
	if ab == 0 {
		ag = l2
		goto K
	}
	ac = l2
	ad = ab
L:
	if i == 0 {
		goto o
	}
	ae = ac + 1
	af = ad + -1
	if af != 0 {
		ac = ae
		ad = af
		goto L
	}
	ag = ae
K:
	if uint32(l2+6) < 7 {
		x = i
		goto g
	}
	ah = ag + -1
M:
	if i == 0 {
		goto o
	}
	ai = ah + 8
	if ai != 0 {
		ah = ai
		goto M
	}
	x = i
g:
	am = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bv = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[376])))
	O = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[377])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bv, O, bw)
	a = m.M
	if z == 0 {
		goto N
	}
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		f = z
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = an + 1
	f = z
q:
	bA = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[378])))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ar == 0 {
		goto O
	}
	bC = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, f, aq)
	a = m.M
	d = bC
P:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto Q
	}
	if 1073741823 < F {
		goto r
	}
	as = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bE == 0 {
		goto R
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = m.G32
	if bF == bG {
		goto S
	}
	ax = -2147483646
	v = 0
	A = d
	ay = b + 116
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	bH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	B = Fn11365(m, A, ay, ax)
	a = m.M
	if v == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if B == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if G != 0 {
		goto U
	}
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD + 41521
	bI = m.G17
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, aD+67619, b+48)
	a = m.M
V:
	p = 80
	q = 0
d:
	a7 = m.G1
	Fn11366(m, a7+41856, p, a7+1730)
	a = m.M
	r = q
	s = 0
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if r == 0 {
		t = s
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ba {
		t = s
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bb
	if bb != 0 {
		t = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	t = s
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto u
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		u = t
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		u = t
		goto b
	}
	bi = t
	goto l
C:
	V = l2
	goto D
p:
	if l2 < 1 {
		goto W
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	x = D
	goto g
H:
	aa = l2
	goto I
J:
	if i == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 41899
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 107136
	bs = m.G16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, E+106516, b)
	a = m.M
	goto a
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		p = n
		q = c
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		p = n
		q = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = n
	q = c
	goto d
v:
	t = 0
	goto f
R:
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + 74934
	b3 = m.G17
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, a1+67619, b+32)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto w
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	a4 = m.G1
	Fn11366(m, a4+41856, 79, a4+1730)
	a = m.M
	goto v
c:
	a0 = m.G1
	Fn11366(m, a0+41856, 79, a0+1730)
	a = m.M
	goto v
N:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto Y
	}
	bx = m.G20
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, ao, by)
	a = m.M
	if bz == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	ap = Fn11373(m, O)
	a = m.M
	if ap == 0 {
		goto c
	}
	f = ap
	goto q
O:
	bD = m.Env.PyObject_GetAttr(m, f, aq)
	a = m.M
	d = bD
	goto P
Q:
	if 1073741823 < F {
		goto c
	}
	aZ = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto c
S:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
Z:
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
aa:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	ax = 3
	v = Q
	A = P
	ay = b + 112
	goto T
ab:
	H = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if H != 0 {
		goto ac
	}
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP + 74934
	bO = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aP+67619, b+64)
	a = m.M
	p = 81
	q = c
	goto d
U:
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aE {
		j = G
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aE + 1
	bL = *(*int32)(unsafe.Add(a, uint32(y)+8))
	j = bL
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bN = m.G32
	if bM == bN {
		goto ae
	}
	C = j
	aJ = b + 116
	w = 0
	aK = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	c = Fn11365(m, C, aJ, aK)
	a = m.M
	if w == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	if c != 0 {
		goto ab
	}
	goto V
ae:
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aF + 1
ag:
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aG + 1
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	C = R
	aJ = b + 112
	w = S
	aK = 2
	goto af
ac:
	bR = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[379])))
	bS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aR == 0 {
		goto ai
	}
	bT = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, H, aQ)
	a = m.M
	l = bT
aj:
	if l != 0 {
		goto ak
	}
	p = 81
	q = c
	goto d
ai:
	bU = m.Env.PyObject_GetAttr(m, H, aQ)
	a = m.M
	l = bU
	goto aj
ak:
	bV = m.Env.PyObject_SetAttr(m, x, l, c)
	a = m.M
	if bV == -1 {
		n = 81
		o = l
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	g = m.Env.PyDict_Copy(m, e)
	a = m.M
	if g == 0 {
		p = 82
		q = c
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bW)+64))
	if aU == 0 {
		goto al
	}
	T = 82
	bX = m.G1
	bY = m.Env.Py_EnterRecursiveCall(m, bX+14034)
	a = m.M
	if bY != 0 {
		n = T
		o = g
		goto e
	}
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, h, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aV != 0 {
		I = aV
		goto B
	}
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ != 0 {
		n = T
		o = g
		goto e
	}
	b0 = m.G1
	b1 = m.G24
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	m.Env.PyErr_SetString(m, b2, b0+53068)
	a = m.M
	n = T
	o = g
	goto e
B:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		r = c
		s = I
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		r = c
		s = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = c
	s = I
	goto i
al:
	aW = m.Env.PyObject_Call(m, c, h, g)
	a = m.M
	if aW != 0 {
		I = aW
		goto B
	}
	n = 82
	o = g
	goto e
}
func Fn11579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, by, b, e, bz, bA, ah, bB, bC, bD, bE, ai, S, bF, aj, bG int32
	var bH, f, ak, bI, bJ, al, am, an, ao, F, bK, ap, bL, T, G, H int32
	var I, aq, J, c, C, i, bM, bN, ar, bO, U, as, V, at, W, au int32
	var X, av, aw, bP, bQ, bR, ax, ay, bS, az, Y, bT, aA, bU, bV, g int32
	var Z, aB, aC, bW, bX, o, aD, aa, aE, aF, aG, bY, aH, K, bZ, aI int32
	var l, b0, b1, aJ, b2, b3, L, aK, aL, b4, aM, aN, n, aO, aP, ab int32
	var aQ, aR, N, aS, aT, aU, D, O, aV, aW, u, aX, b5, b6, b7, aY int32
	var aZ, a0, ac, P, a1, a2, v, a3, b8, b9, ca, j, a4, a5, cb, cc int32
	var cd, ce, a6, a7, a8, a9, cf, ba, ad, cg, bb, ch, ci, k, ae, bc int32
	var bd, be, bf, cj, ck, cl, cm, d, bg, bh, cn, co, E, bi, Q, bj int32
	var cp, cq, cr, cs, R, bk, bl, bm, bn, bo, bp, ct, w, x, y, af int32
	var bq, br, z, A, B, p, q, r, bs, bt, s, t, bu, bv, h, cu int32
	var bw, cv, bx int32
	ag = 0
	by = m.G0
	b = by - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bz {
	case 0:
		goto G
	case 1:
		goto H
	default:
		bx = ag
	}
I:
	m.G0 = b + 16
	return bx
q:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bx = cv
	goto I
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11467(m, l0)
	a = m.M
	goto q
a:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cu == 0 {
		goto e
	}
	bw = m.G1
	Fn11561(m)
	a = m.M
	Fn11457(m, bw+91229, h, bw+1690)
	a = m.M
	goto e
f:
	if s == 0 {
		h = t
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		h = t
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		h = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = t
	goto a
c:
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		s = p
		t = q
		goto f
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		s = p
		t = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	s = p
	t = q
	goto f
d:
	if B == 0 {
		s = z
		t = A
		goto f
	}
	p = z
	q = A
	r = B
	goto c
g:
	af = 0
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bq {
		z = af
		A = x
		B = y
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	if br != 0 {
		z = af
		A = x
		B = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	z = af
	A = x
	B = y
	goto d
h:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
		goto e
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = bp + 1
	goto e
H:
	if l2 != 0 {
		goto h
	}
	h = 165
	goto a
G:
	bA = m.G5
	if l2 == bA {
		goto J
	}
	ah = 159
	if l2 == 0 {
		h = ah
		goto a
	}
	bB = m.G1
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	m.Env.PyErr_SetString(m, bD, bB+38801)
	a = m.M
	h = ah
	goto a
J:
	bE = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[380])))
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aj == 0 {
		goto K
	}
	bG = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, S, ai)
	a = m.M
	f = bG
L:
	if f != 0 {
		goto M
	}
	h = 160
	goto a
K:
	bH = m.Env.PyObject_GetAttr(m, S, ai)
	a = m.M
	f = bH
	goto L
M:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bI = m.G11
	if ak == bI {
		goto N
	}
	bJ = m.G13
	if ak != bJ {
		goto O
	}
N:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if al <= 1073741823 {
		goto P
	}
	J = 0
	c = f
	C = 0
l:
	i = J
i:
	if C != 0 {
		goto Q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = m.G11
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bM != bN {
		goto R
	}
	if ar <= i {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bO+i<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if as < 1073741824 {
		W = U
		au = as
		goto r
	}
	X = U
s:
	aU = X
	D = i + 1
S:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aU
	if O == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aX + 1
T:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b5
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	aY = m.Env.PyObject_VectorcallMethod(m, b7, b+8, int32(-2147483646), int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto t
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	ac = 0
	if aY != 0 {
		goto U
	}
	p = ac
	q = 161
	r = c
	goto c
u:
	if 1073741823 < T {
		J = G
		c = H
		C = I
		goto l
	}
	aq = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		J = G
		c = H
		C = I
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	J = G
	c = H
	C = I
	goto l
O:
	ao = 160
	F = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if F != 0 {
		goto V
	}
	w = f
	x = ao
	y = 0
	goto g
P:
	am = al + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	an = 0
	T = am
	G = an
	H = f
	I = an
	goto u
V:
	bK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bK)+112))
	if ap == 0 {
		w = f
		x = ao
		y = F
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	T = bL
	G = -1
	H = F
	I = ap
	goto u
j:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	bS = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[382])))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aA == 0 {
		goto W
	}
	bU = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, Y, az)
	a = m.M
	g = bU
X:
	Z = 165
	if g == 0 {
		h = Z
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + 1
Y:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	o = m.Env.PyObject_VectorcallMethod(m, bX, b+8, int32(-2147483647), aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto n
	}
	aa = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		aF = aa
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE
Z:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if o == 0 {
		h = Z
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bY)+108))
	if aH == 0 {
		goto aa
	}
	K = m.T0[aH].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if K != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	n = -1
b:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if n == 1 {
		goto ac
	}
	if n != 0 {
		h = Z
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto h
Q:
	av = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if av != 0 {
		aU = av
		D = i
		goto S
	}
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto j
	}
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = Fn11481(m, aw, bQ)
	a = m.M
	if bR != 0 {
		goto ad
	}
	p = 0
	q = 160
	r = c
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
	X = W
	goto s
R:
	if ar <= i {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+16+i<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		X = V
		goto s
	}
	W = V
	au = at
	goto r
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
W:
	bV = m.Env.PyObject_GetAttr(m, Y, az)
	a = m.M
	g = bV
	goto X
x:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+112))
	aJ = m.T0[b1].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	if aJ != 0 {
		goto ae
	}
	b2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b3 = Fn11478(m, b2, b+4)
	a = m.M
	if b3 != 0 {
		goto af
	}
	L = 0
ag:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= aK {
		n = L
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		n = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = L
	goto b
aa:
	aI = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if aI != 0 {
		l = aI
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	n = -1
	goto b
ab:
	bZ = m.Env.PyIter_Check(m, K)
	a = m.M
	if bZ != 0 {
		l = K
		goto x
	}
	Fn11580(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	n = -1
	goto b
ae:
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b4)+40))
	if aM == 0 {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if aN == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aN
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	n = 1
	goto b
af:
	L = -1
	goto ag
ac:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aT
	if aT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto q
U:
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aY
	if P == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a3 + 1
ah:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b8
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	j = m.Env.PyObject_VectorcallMethod(m, ca, b+8, int32(-2147483646), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if j == 0 {
		p = ac
		q = 162
		r = c
		goto c
	}
	cb = m.G26
	if j == cb {
		goto A
	}
	cc = m.G14
	if j == cc {
		goto A
	}
	cd = m.G5
	if j != cd {
		goto ai
	}
A:
	ce = m.G26
	a7 = base.B2i32(j == ce)
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if a7 == 0 {
		i = D
		goto i
	}
	cf = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[382])))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if bb == 0 {
		goto ak
	}
	ch = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, ad, ba)
	a = m.M
	k = ch
al:
	if k != 0 {
		goto am
	}
	p = ac
	q = 163
	r = c
	goto c
ai:
	a6 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= a6 {
		a7 = a6
		goto aj
	}
	w = j
	x = 162
	y = c
	goto g
ak:
	ci = m.Env.PyObject_GetAttr(m, ad, ba)
	a = m.M
	k = ci
	goto al
am:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+52))
	be = *(*int32)(unsafe.Add(a, uint32(bc)+56))
	if be == 0 {
		goto C
	}
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if bf == 0 {
		goto C
	}
	cj = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, k, ae)
	a = m.M
	d = cj
D:
	if d != 0 {
		goto an
	}
	w = k
	x = 163
	y = c
	goto g
C:
	if bd == 0 {
		goto ao
	}
	ck = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if ck != 0 {
		cl = Fn11570(m, k, ae)
		a = m.M
		d = cl
		goto D
	}
ao:
	cm = Fn11571(m, k, ae)
	a = m.M
	d = cm
	goto D
an:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto E
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G11
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cn != co {
		goto ap
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bi <= Q {
		goto F
	}
	if Q <= bi>>1 {
		goto F
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bj + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q + 1
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cp+Q<<2))) = E
k:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		i = D
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		i = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = D
	goto i
ap:
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	R = m.Env.PyObject_VectorcallMethod(m, cs, b+8, int32(-2147483646), int32(0))
	a = m.M
	if R != 0 {
		goto ar
	}
	z = d
	A = 163
	B = c
	goto d
F:
	cq = m.Env.PyList_Append(m, d, E)
	a = m.M
	if 0 <= cq {
		goto k
	}
	z = d
	A = 163
	B = c
	goto d
ar:
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bk {
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bl
	if bl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto k
}
