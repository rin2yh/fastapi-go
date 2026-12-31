//go:build !arm64 && !amd64

package p97

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p96"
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
func Fn1737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, cw, b, ab, D, aL, ac, aM, ad, aN, ae, aO, af, aP, ag, aQ int32
	var ah, cx, cy, ai, aR, aj, aS, ak, aT, al, aU, am, aV, E, cz, cA int32
	var cB, an, cC, cD, aW, ao, aX, ap, cE, aY, aZ, aq, p, q, cF, cG int32
	var cH, cI, a0, i, a1, ar, c, u, a2, a3, cJ, cK, cL, as, a4, cM int32
	var cN, F, cO, a5, cP, a6, cQ, h, cR, a7, cS, cT, cU, cV, a8, cW int32
	var at, cX, cY, j, a9, cZ, c0, G, ba, bb, bc, bd, be, bf, c1, bg int32
	var c2, c3, c4, c5, bh, bi, c6, c7, bj, c8, bk, bl, bm, bn, k, bo int32
	var bp, c9, da, au, av, bq, br, db, H, I, v, aw, ax, d, bs, bt int32
	var ay, e, f, dc, dd, de, df, dg, az, bu, dh, bv, aA, bw, di, bx int32
	var by, dj, aB, dk, aC, bz, dl, aD, dm, dn, aE, bA, aF, bB, bC, do int32
	var J, bD, bE, g, dp, dq, bF, aG, bG, aH, bH, bI, bJ, bK, dr, aI int32
	var bL, bM, aJ, bN, bO, bP, ds, dt, w, bQ, bR, l, n, o, bS, bT int32
	var bU, bV, x, y, bW, bX, bY, z, A, K, L, N, O, bZ, b0, P int32
	var b1, b2, b3, r, s, t, b4, b5, b6, b7, b8, b9, Q, ca, cb, R int32
	var cc, cd, S, ce, cf, T, cg, ch, U, ci, cj, B, V, du, dv, dw int32
	var W, ck, cl, X, cm, cn, Y, co, cp, Z, cq, cr, aa, cs, ct, cu int32
	var C int32
	var cv, dx, dy, dz int64
	_, _ = cB, dw
	aK = 0
	cw = m.G0
	b = cw - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cv
	ab = m.G1
	dx = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dz
	if l3 == aK {
		goto E
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto E
	}
	aL = l1 + l2<<2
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
		goto I
	case 5:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 12802
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 29040
	cz = m.G16
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, E+106331, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if X == 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		goto l
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	if cn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y == 0 {
		goto m
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < co {
		goto m
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp
	if cp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
m:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z == 0 {
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto n
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aa == 0 {
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cs {
		goto o
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ct
	if ct != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	cu = m.G1
	Fn1659(m, cu+12781, 115, cu+2352)
	a = m.M
	C = 0
d:
	m.G0 = b + 144
	return C
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if W == 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cl
	if cl != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 12802
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 29040
	du = m.G16
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, V+106331, b+32)
	a = m.M
	goto b
aa:
	B = q + 2
	goto a
ab:
	B = q + 3
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a3 + 1
ac:
	cJ = m.G5
	if u != cJ {
		h = u
		goto f
	}
	cK = m.G5
	if ar == cK {
		h = u
		goto f
	}
	cL = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[117])))
	a4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a4 {
		F = as
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a4 + 1
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[117])))
	F = cN
ad:
	cO = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < a5 {
		h = F
		goto f
	}
	cP = m.G5
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = a6
	if a6 != 0 {
		h = F
		goto f
	}
	cQ = m.G5
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	h = F
f:
	cR = m.G5
	if h == cR {
		goto J
	}
	a7 = 0
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[118])))
	cU = m.Env.PyObject_SetItem(m, c, cT, h)
	a = m.M
	if a7 <= cU {
		goto J
	}
	z = a7
	A = 119
g:
	K = z
	L = 0
	N = A
p:
	O = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if O == 0 {
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bZ {
		goto q
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b0
	if b0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	P = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if P == 0 {
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		goto r
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b2
	if b2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
r:
	b3 = m.G1
	Fn1659(m, b3+12781, N, b3+2352)
	a = m.M
	r = 0
	s = K
	t = L
K:
	if s == 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b4 {
		goto s
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if t == 0 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b6 {
		goto t
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b7
	if b7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		goto u
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Q == 0 {
		goto v
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ca {
		goto v
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cb
	if cb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if R == 0 {
		goto w
	}
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
x:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T == 0 {
		goto y
	}
	cg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cg {
		goto y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ch
	if ch != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
y:
	U = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if U == 0 {
		C = r
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ci {
		C = r
		goto d
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cj
	if cj != 0 {
		C = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	C = r
	goto d
L:
	aW = (1 - l2) & 3
	if aW == 0 {
		aq = l2
		goto ae
	}
	ao = b + 96 + l2<<2
	aX = aW
	ap = l2
af:
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cE == 0 {
		B = ap
		goto a
	}
	aY = ap + 1
	aZ = aX + -1
	if aZ != 0 {
		ao = ao + 4
		aX = aZ
		ap = aY
		goto af
	}
	aq = aY
ae:
	if uint32(l2+-2) < 3 {
		goto e
	}
	p = b + 96 + aq<<2
	q = aq
ag:
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if cF == 0 {
		B = q
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cG != 0 {
		goto ah
	}
	B = q + 1
	goto a
X:
	an = 0
	cC = m.G1
	cD = Fn1705(m, l3, aL, b+64, an, b+96, l2, D, cC+12802, an)
	a = m.M
	if cD < an {
		goto b
	}
	goto L
E:
	if l2 != 5 {
		goto Z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aS {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aT {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aU + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aV {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aV + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	goto e
F:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aQ + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = 0
	cx = m.G1
	cy = Fn1705(m, l3, aL, b+64, ah, b+96, l2, D, cx+12802, ah)
	a = m.M
	if cy < ah {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto L
G:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aP + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	goto F
H:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aO + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	goto G
I:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aN {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aN + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	goto H
Y:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aM {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aM + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	goto I
ah:
	cH = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cH == 0 {
		goto aa
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cI == 0 {
		goto ab
	}
	a0 = q + 4
	if a0 != 5 {
		p = p + 16
		q = a0
		goto ag
	}
	goto e
J:
	cV = m.G5
	if ar == cV {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	cW = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cW
	at = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cY
	j = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	if j == 0 {
		goto at
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a9 + 1
au:
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[120])))
	G = m.Env.PyObject_VectorcallMethod(m, c0, b+64, int32(-2147483645), j)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto M
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto N
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if G != 0 {
		goto av
	}
at:
	z = 0
	A = 121
	goto g
h:
	c1 = m.G5
	if a1 == c1 {
		goto O
	}
	bg = 0
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[121])))
	c4 = m.Env.PyObject_SetItem(m, c, c3, a1)
	a = m.M
	if bg <= c4 {
		goto O
	}
	z = bg
	A = 126
	goto g
av:
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto h
O:
	c5 = m.G5
	if i != c5 {
		goto aw
	}
	bh = 0
	x = bh
	y = bh
z:
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < bX {
		r = bW
		s = x
		t = y
		goto K
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = bX + 1
	r = bY
	s = x
	t = y
	goto K
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c6 = m.G9
	c7 = m.G1
	if bi == c6 {
		goto ax
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[122])))
	c8 = m.G10
	if bi != c8 {
		goto ay
	}
ax:
	bk = m.Env.PyDict_Size(m, i)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		v = i
		aw = bk
		ax = 1
		goto P
	}
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl + bm
	v = i
	aw = bk
	ax = bm
P:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	if v != 0 {
		d = v
		bs = aw
		bt = ax
		goto Q
	}
	z = 0
	A = 128
	goto g
Q:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	e = ay
	f = ay
az:
	if bt == 0 {
		goto aA
	}
	dc = m.Env.PyDict_Size(m, d)
	a = m.M
	if bs == dc {
		goto aB
	}
	dd = m.G1
	de = m.G6
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	m.Env.PyErr_SetString(m, df, dd+49159)
	a = m.M
	J = -1
A:
	switch J + 1 {
	case 0:
		l = e
		n = f
		o = 128
		goto i
	case 1:
		goto B
	default:
	}
R:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if e == 0 {
		goto C
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto C
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if f == 0 {
		goto D
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = m.Env.PyObject_VectorcallMethod(m, dt, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto S
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if w != 0 {
		goto aD
	}
	l = aI
	n = aJ
	o = 129
i:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		K = l
		L = n
		N = o
		goto p
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		K = l
		L = n
		N = o
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = l
	L = n
	N = o
	goto p
T:
	d = k
	bs = 0
	bt = bn
	goto Q
ay:
	if bj == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bn = 0
	k = m.Env.PyObject_VectorcallMethod(m, bj, b+64, int32(-2147483647), bn)
	a = m.M
	if k != 0 {
		goto aF
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	z = bo
	A = 128
	goto g
j:
	v = H
	aw = I
	ax = 0
	goto P
aE:
	db = m.Env.PyObject_GetIter(m, i)
	a = m.M
	H = db
	I = 0
	goto j
aF:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c9 = m.G13
	if bp == c9 {
		goto T
	}
	da = m.G11
	if bp == da {
		goto T
	}
	au = m.Env.PyObject_GetIter(m, k)
	a = m.M
	av = 0
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		H = au
		I = av
		goto j
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		H = au
		I = av
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	H = au
	I = av
	goto j
aD:
	bU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	e = aI
	f = aJ
	goto az
k:
	dp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+87)))
	if dq&4 == 0 {
		goto aG
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bF != 2 {
		goto aH
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bG {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bG + 1
aI:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bH {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bH + 1
aJ:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto V
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	goto R
B:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		x = e
		y = f
		goto z
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		x = e
		y = f
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	x = e
	y = f
	goto z
aA:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = m.G13
	if by != dj {
		goto aK
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dk <= aB {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aB + 1
	aC = *(*int32)(unsafe.Add(a, uint32(d+16+aB<<2)))
	bz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bz < 1073741824 {
		aF = aC
		bB = bz
		goto W
	}
	g = aC
	goto k
aB:
	dg = m.Env.PyDict_Next(m, d, b+128, b+64, b+140)
	a = m.M
	if dg == 0 {
		J = 0
		goto A
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bu {
		bv = az
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bu + 1
	dh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bv = dh
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bv
	aA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bw = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bw {
		bx = aA
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bw + 1
	di = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bx = di
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bx
	J = 1
	goto A
aN:
	bC = m.Env.PyIter_Next(m, d)
	a = m.M
	if bC != 0 {
		g = bC
		goto k
	}
	do = Fn1738(m)
	a = m.M
	J = do
	goto A
W:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bB + 1
	g = aF
	goto k
aK:
	dl = m.G11
	if by != dl {
		goto aN
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dm <= aD {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD + 1
	dn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(dn+aD<<2)))
	bA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741824 <= bA {
		g = aE
		goto k
	}
	aF = aE
	bB = bA
	goto W
aG:
	dr = Fn1740(m, g, b+132, b+136)
	a = m.M
	if dr == 0 {
		goto R
	}
	l = e
	n = f
	o = 128
	goto i
aH:
	bK = 128
	if bF < 0 {
		l = e
		n = f
		o = bK
		goto i
	}
	Fn1739(m, g)
	a = m.M
	l = e
	n = f
	o = bK
	goto i
}
func Fn2054(m *base.Module) int32 {
	a := m.M
	var ax, b, K, c, B, ay, az, aA, aB, aC, L, r, aD, aE, aF, aG int32
	var aH, aI, N, s, aJ, aK, aL, aM, aN, aO, O, d, aP, aQ, aR, aS int32
	var aT, aU, P, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, Q, h, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, R, i, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, S int32
	var j, bz, bA, bB, bC, bD, bE, bF, bG, bH, T, t, bI, bJ, bK, bL int32
	var bM, bN, U, k, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, V, u int32
	var bY, bZ, b0, b1, b2, b3, W, e, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, X, n, cn, co, cp int32
	var cq, cr, cs, ct, cu, Y, o, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var Z, v, cE, cF, cG, cH, cI, cJ, aa, C, cK, cL, cM, cN, cO, ab int32
	var w, cP, cQ, cR, cS, cT, cU, ac, D, cV, cW, cX, cY, cZ, ad, f int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, ae, l, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, af, g, dm, dn, do, dp, dq, dr int32
	var ds, dt, du, dv, dw, dx, ag, x, dy, dz, dA, dB, dC, dD, ah, p int32
	var dE, dF, dG, dH, dI, dJ, dK, ai, q, dL, dM, dN, dO, dP, dQ, dR int32
	var aj, E, dS, dT, dU, dV, dW, ak, y, dX, al, dY, dZ, d0, d1, am int32
	var z, d2, an, d3, d4, d5, d6, ao, A, d7, d8, d9, ea, eb, ec, ap int32
	var F, ed, ee, ef, eg, eh, aq, G, ei, ej, ek, el, em, ar, as, at int32
	var I, au, J, av, aw, H int32
	var en, eo, ep int64
	ax = m.G0
	b = ax - 224
	m.G0 = b
	K = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		H = K
		goto b
	}
	B = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[125])))
	aB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[126])))
	aC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[127])))
	L = Fn2072(m, b+124, b+128, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[128]))) = L
	if L == 0 {
		goto a
	}
	r = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[125])))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[132])))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[133])))
	N = Fn2072(m, b+120, b+128, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[134]))) = N
	if N == 0 {
		goto a
	}
	s = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[125])))
	aN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[132])))
	aO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[136])))
	O = Fn2072(m, b+116, b+128, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[137]))) = O
	if O == 0 {
		goto a
	}
	d = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = P
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = P
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bc
	Q = Fn2072(m, b+112, b+128, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162]))) = Q
	if Q == 0 {
		goto a
	}
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn
	R = Fn2072(m, b+108, b+128, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172]))) = R
	if R == 0 {
		goto a
	}
	i = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[174])))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[175])))
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = by
	S = Fn2072(m, b+104, b+128, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[177]))) = S
	if S == 0 {
		goto a
	}
	j = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bA
	en = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = en
	bB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	eo = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eo
	bD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183])))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	T = Fn2072(m, b+100, b+128, bG, bF, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185]))) = T
	if T == 0 {
		goto a
	}
	t = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[125])))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[188])))
	bN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[189])))
	U = Fn2072(m, b+96, b+128, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[190]))) = U
	if U == 0 {
		goto a
	}
	k = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[194])))
	bX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[195])))
	V = Fn2072(m, b+92, b+128, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[196]))) = V
	if V == 0 {
		goto a
	}
	u = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[125])))
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[198])))
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[199])))
	W = Fn2072(m, b+88, b+128, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[200]))) = W
	if W == 0 {
		goto a
	}
	e = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
	X = Fn2072(m, b+84, b+128, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211]))) = X
	if X == 0 {
		goto a
	}
	n = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = co
	ep = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ep
	cp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	ct = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[214])))
	cu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[215])))
	Y = Fn2072(m, b+80, b+128, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[216]))) = Y
	if Y == 0 {
		goto a
	}
	o = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	cC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[174])))
	cD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[220])))
	Z = Fn2072(m, b+76, b+128, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[221]))) = Z
	if Z == 0 {
		goto a
	}
	v = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[125])))
	cI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[223])))
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[224])))
	aa = Fn2072(m, b+72, b+128, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[225]))) = aa
	if aa == 0 {
		goto a
	}
	C = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[125])))
	cN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[183])))
	cO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[227])))
	ab = Fn2072(m, b+68, b+128, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[228]))) = ab
	if ab == 0 {
		goto a
	}
	w = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[125])))
	cT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[231])))
	cU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[232])))
	ac = Fn2072(m, b+64, b+128, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[233]))) = ac
	if ac == 0 {
		goto a
	}
	D = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[125])))
	cY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[235])))
	cZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[236])))
	ad = Fn2072(m, b+60, b+128, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[237]))) = ad
	if ad == 0 {
		goto a
	}
	f = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[241])))
	da = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[242])))
	db = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = db
	ae = Fn2072(m, b+56, b+128, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[244]))) = ae
	if ae == 0 {
		goto a
	}
	l = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = de
	df = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[125])))
	dk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[246])))
	dl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[247])))
	af = Fn2072(m, b+52, b+128, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[248]))) = af
	if af == 0 {
		goto a
	}
	g = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	dv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[253])))
	dw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[254])))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dx
	ag = Fn2072(m, b+48, b+128, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[256]))) = ag
	if ag == 0 {
		goto a
	}
	x = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[125])))
	dC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[174])))
	dD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[259])))
	ah = Fn2072(m, b+44, b+128, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[260]))) = ah
	if ah == 0 {
		goto a
	}
	p = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	dJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[262])))
	dK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[263])))
	ai = Fn2072(m, b+40, b+128, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[264]))) = ai
	if ai == 0 {
		goto a
	}
	q = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[125])))
	dQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[267])))
	dR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[268])))
	aj = Fn2072(m, b+36, b+128, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[269]))) = aj
	if aj == 0 {
		goto a
	}
	E = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[125])))
	dV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[271])))
	dW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[272])))
	ak = Fn2072(m, b+32, b+128, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[273]))) = ak
	if ak == 0 {
		goto a
	}
	y = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dX
	al = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = al
	dY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[125])))
	d0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[275])))
	d1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[276])))
	am = Fn2072(m, b+28, b+128, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[277]))) = am
	if am == 0 {
		goto a
	}
	z = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d2
	an = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = an
	d3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[125])))
	d5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[183])))
	d6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[279])))
	ao = Fn2072(m, b+24, b+128, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[280]))) = ao
	if ao == 0 {
		goto a
	}
	A = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[125])))
	eb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[283])))
	ec = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[284])))
	ap = Fn2072(m, b+20, b+128, ea, eb, ec, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[285]))) = ap
	if ap == 0 {
		goto a
	}
	F = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[125])))
	eg = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[287])))
	eh = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[288])))
	aq = Fn2072(m, b+16, b+128, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[289]))) = aq
	if aq == 0 {
		goto a
	}
	G = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[125])))
	el = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[291])))
	em = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[292])))
	ar = Fn2072(m, b+12, b+128, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[293]))) = ar
	if ar == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		H = 0
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	I = 0
	if at == I {
		aw = I
		goto c
	}
	H = I
b:
	m.G0 = b + 224
	return H
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = aw
	goto b
a:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		H = K
		goto b
	}
	J = -1
	av = au + J
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		H = J
		goto b
	}
	aw = J
	goto c
}
func Fn2385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, cx, b, cy, ah, ai, aC, aj, cz, cA, t, V, cB, cC, cD, W int32
	var aD, c, cE, aE, cF, aF, cG, X, cH, cI, cJ, aG, aH, cK, B, aI int32
	var aJ, aK, aL, cL, cM, aM, cN, aN, cO, cP, u, ak, aO, aP, aQ, cQ int32
	var aR, cR, aS, cS, cT, v, al, j, aT, aU, cU, cV, aV, aW, aX, cW int32
	var am, Y, aY, cX, aZ, cY, a0, cZ, c0, d, a1, a2, c1, an, c2, F int32
	var a3, a4, c3, c4, c5, a5, o, c6, a6, c7, a7, c8, c9, k, a8, a9 int32
	var ba, da, db, Z, l, bb, ao, bc, bd, be, dc, dd, de, df, bf, bg int32
	var bh, bi, bj, dg, ap, dh, G, bk, bl, di, dj, dk, bm, p, dl, bn int32
	var dm, bo, dn, do, q, bp, bq, dp, dq, aq, ar, br, bs, bt, bu, H int32
	var C, bv, bw, bx, aa, by, bz, bA, bB, bC, bD, h, dr, bE, ds, bF int32
	var dt, du, r, bG, ab, bH, dv, bI, bJ, I, dw, dx, bK, bL, bM, bN int32
	var w, bO, dy, J, dz, dA, dB, dC, dD, s, bP, bQ, bR, bS, dE, dF int32
	var as, dG, dH, dI, K, bT, bU, bV, bW, dJ, dK, bX, D, bY, bZ, b0 int32
	var dL, dM, i, b1, b2, dN, dO, dP, b3, dQ, dR, dS, dT, at, dU, b4 int32
	var b5, au, ac, b6, x, dV, E, b7, dW, dX, L, b8, b9, ca, dY, cb int32
	var cc, dZ, d0, d1, d2, N, O, P, Q, cd, ce, cf, ad, ae, af, cg int32
	var ch, av, y, z, A, ci, cj, ck, aw, ax, ay, az, aA, cl, e, f int32
	var g, cm, R, S, T, cn, co, cp, cq, cr, cs, n, ag, ct, cu, cv int32
	var U int32
	var d3, cw int64
	_, _, _, _, _ = cD, cJ, dw, dK, d2
	aB = 0
	cx = m.G0
	b = cx - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	cy = m.G1
	d3 = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d3
	if l3 == aB {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto b
	}
	if ah == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X + 89497
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X + 106951
	cH = m.G16
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, X+106331, b+16)
	a = m.M
b:
	cv = m.G1
	Fn2266(m, cv+89139, 135, cv+777)
	a = m.M
	U = 0
e:
	m.G0 = b + 96
	return U
q:
	aI = 136
	aJ = 0
	if B == aJ {
		aA = aI
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	cL = m.G5
	if B != cL {
		goto s
	}
	cM = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[296])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aN == 0 {
		goto U
	}
	cO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, aM)
	a = m.M
	u = cO
V:
	ak = 0
	if u == ak {
		e = ak
		f = ak
		g = aI
		goto a
	}
	aO = m.Env.PyObject_Size(m, u)
	a = m.M
	if aO != -1 {
		goto W
	}
	y = u
	z = 0
	A = 136
f:
	ci = *(*int32)(unsafe.Add(a, uint32(y)))
	if ci <= 1073741823 {
		goto X
	}
	e = 0
	f = z
	g = A
a:
	cm = m.G1
	Fn2266(m, cm+89139, g, cm+777)
	a = m.M
	R = e
	S = f
	T = aJ
Y:
	if S == 0 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto i
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	if R == 0 {
		n = T
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cp {
		n = T
		goto c
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	if cq != 0 {
		n = T
		goto c
	}
	cr = R
	cs = T
Z:
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	n = cs
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		U = n
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ct {
		U = n
		goto e
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cu
	if cu != 0 {
		U = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	U = n
	goto e
aa:
	cK = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	B = cK
	goto q
ab:
	if t == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
j:
	cE = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[295])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if aF == 0 {
		goto aa
	}
	cG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	B = cG
	goto q
o:
	if l2 != 1 {
		goto T
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	c = W
	goto j
p:
	aj = 0
	cz = m.G1
	cA = Fn2356(m, l3, l1+l2<<2, b+80, aj, b+76, l2, ah, cz+89497, aj)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cA < aj {
		goto ab
	}
	if l2 != 0 {
		c = t
		goto j
	}
	if t != 0 {
		c = t
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V + 89497
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V + 106951
	cB = m.G16
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, V+106331, b+48)
	a = m.M
	goto b
S:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aC {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aC + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	goto p
h:
	cl = 0
	e = cl
	f = cl
	g = aA
	goto a
k:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	e = aw
	f = ay
	g = az
	goto a
t:
	cg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cg <= 1073741823 {
		goto ae
	}
	e = 0
	f = ae
	g = af
	goto a
s:
	cX = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[295])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if a0 == 0 {
		goto af
	}
	cZ = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	d = cZ
ag:
	if d != 0 {
		goto ah
	}
	aA = 138
	goto h
U:
	cP = m.Env.PyObject_GetAttr(m, c, aM)
	a = m.M
	u = cP
	goto V
W:
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if aO != 1 {
		goto s
	}
	cQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[296])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if aS == 0 {
		goto ai
	}
	cS = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, c, aR)
	a = m.M
	v = cS
aj:
	if v != 0 {
		goto ak
	}
	aA = 137
	goto h
ai:
	cT = m.Env.PyObject_GetAttr(m, c, aR)
	a = m.M
	v = cT
	goto aj
ak:
	al = 0
	j = Fn2358(m, v, al, al)
	a = m.M
	if j == 0 {
		y = v
		z = al
		A = 137
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	cU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cV = m.G33
	if cU != cV {
		goto al
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if aV <= 1073741823 {
		goto am
	}
	n = j
	goto c
w:
	if 1073741823 < am {
		n = Y
		goto c
	}
	aY = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY == 0 {
		cr = j
		cs = Y
		goto Z
	}
	n = Y
	goto c
al:
	aX = m.Env.PyObject_Str(m, j)
	a = m.M
	if aX != 0 {
		goto an
	}
	ad = j
	ae = 0
	af = 137
	goto t
am:
	aW = aV + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	am = aW
	Y = j
	goto w
an:
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	am = cW
	Y = aX
	goto w
af:
	c0 = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	d = c0
	goto ag
ah:
	a1 = m.G5
	if d == a1 {
		h = a1
		goto d
	}
	a2 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[304])))
	an = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[305])))
	c2 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c1, an, c2)
	a = m.M
	if F == 0 {
		goto ao
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		o = F
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a3 + 1
	o = F
x:
	c6 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[306])))
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if a7 == 0 {
		goto ap
	}
	c8 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, o, a6)
	a = m.M
	k = c8
aq:
	if k != 0 {
		goto ar
	}
	N = 0
	O = o
	P = d
	Q = 139
y:
	cd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cd {
		e = N
		f = P
		g = Q
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ce
	if ce != 0 {
		e = N
		f = P
		g = Q
		goto a
	}
	aw = N
	ax = O
	ay = P
	az = Q
	goto k
z:
	e = 0
	f = d
	g = 139
	goto a
A:
	R = x
	S = h
	T = cf
	goto Y
d:
	dr = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[296])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bF == 0 {
		goto as
	}
	dt = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	r = dt
at:
	if r != 0 {
		goto au
	}
	e = 0
	f = h
	g = 141
	goto a
ao:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto av
	}
	c3 = m.G20
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, a4, c4)
	a = m.M
	if c5 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	a5 = Fn2273(m, an)
	a = m.M
	if a5 == 0 {
		goto z
	}
	o = a5
	goto x
ap:
	c9 = m.Env.PyObject_GetAttr(m, o, a6)
	a = m.M
	k = c9
	goto aq
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ba + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	Z = 0
	l = m.Env.PyObject_VectorcallMethod(m, db, b+80, int32(-2147483646), Z)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto l
	}
	ao = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		bd = ao
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc
ax:
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if l == 0 {
		e = Z
		f = d
		g = 139
		goto a
	}
	dc = m.G26
	if l == dc {
		goto C
	}
	dd = m.G14
	if l == dd {
		goto C
	}
	de = m.G5
	if l != de {
		goto ay
	}
C:
	df = m.G26
	bg = base.B2i32(l == df)
az:
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if bg == 0 {
		goto aA
	}
	h = d
	goto d
ay:
	bf = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bf {
		bg = bf
		goto az
	}
	y = l
	z = d
	A = 139
	goto f
aA:
	bj = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[304])))
	ap = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[305])))
	dh = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dg, ap, dh)
	a = m.M
	if G == 0 {
		goto aB
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		p = G
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bk + 1
	p = G
E:
	dl = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[308])))
	dm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bo == 0 {
		goto aC
	}
	dn = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, p, bn)
	a = m.M
	q = dn
aD:
	if q != 0 {
		goto aE
	}
	ad = p
	ae = d
	af = 140
	goto t
aB:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto F
	}
	di = m.G20
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bl, dj)
	a = m.M
	if dk != 0 {
		goto aF
	}
	e = Z
	f = d
	g = 140
	goto a
F:
	bm = Fn2273(m, ap)
	a = m.M
	if bm != 0 {
		p = bm
		goto E
	}
	e = Z
	f = d
	g = 140
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aC:
	do = m.Env.PyObject_GetAttr(m, p, bn)
	a = m.M
	q = do
	goto aD
aE:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	dp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dq = m.G32
	if dp == dq {
		goto aG
	}
	H = q
	C = 0
	bv = b + 84
	bw = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	bx = 0
	aa = Fn2257(m, H, bv, bw, bx)
	a = m.M
	if C == bx {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < by {
		goto m
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bz
	if bz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	if aa != 0 {
		goto aI
	}
	e = 0
	f = d
	g = 140
	goto a
aG:
	aq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < br {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = br + 1
aJ:
	bs = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bs {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bs + 1
aK:
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	H = aq
	C = ar
	bv = b + 80
	bw = 2
	goto aH
aI:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		h = aa
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		h = aa
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = aa
	goto d
as:
	du = m.Env.PyObject_GetAttr(m, c, bE)
	a = m.M
	r = du
	goto at
au:
	bG = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[297])))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[298])))
	if bH < 1 {
		goto J
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if dv != 16 {
		goto J
	}
	bI = m.G1
	bJ = bH + -1
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[298]))) = bJ
	I = *(*int32)(unsafe.Add(a, uint32(bI+924100+bJ<<2)+1668))
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = cw
	*(*int64)(unsafe.Add(a, uint32(I))) = cw
	dw = m.Env.PyObject_Init(m, I, ab)
	a = m.M
	m.Env.PyObject_GC_Track(m, I)
	a = m.M
	w = I
aL:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = r
	bO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bO {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bO + 1
aM:
	dy = m.G2
	J = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[299])))
	dA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[300])))
	dB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[301])))
	dC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[302])))
	dD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[303])))
	s = Fn2387(m, dz, dy+1108, dA, w, dB, dC, dD)
	a = m.M
	if s == 0 {
		K = w
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		goto K
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bR {
		goto L
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bS
	if bS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+60)))
	dF = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+60)) = uint8(dF)
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	if dE == as {
		goto aN
	}
	dG = m.G1
	dH = m.G34
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	m.Env.PyErr_SetString(m, dI, dG+57901)
	a = m.M
	bY = as
aO:
	N = bY
	O = s
	P = h
	Q = 141
	goto y
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bZ {
		goto M
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	if b0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[309])))
	i = m.Env.PyUnicode_Join(m, dM, D)
	a = m.M
	if i != 0 {
		goto aQ
	}
	y = D
	z = h
	A = 141
	goto f
aN:
	dJ = m.G5
	dK = Fn2282(m, s, dJ, b+80)
	a = m.M
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+60)) = uint8(bX)
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D != 0 {
		goto aP
	}
	bY = bX
	goto aO
n:
	bT = 141
	bU = m.G1
	Fn2266(m, bU+36898, bT, bU+777)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	y = r
	z = h
	A = bT
	goto f
J:
	dx = *(*int32)(unsafe.Add(a, uint32(ab)+152))
	bK = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, ab, 0)
	a = m.M
	if bK != 0 {
		w = bK
		goto aL
	}
	bL = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < bM {
		K = bL
		goto n
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = bM + 1
	K = bN
	goto n
aQ:
	b1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b1 {
		goto O
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b2
	if b2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	dN = m.G5
	if i == dN {
		goto P
	}
	dO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dO == 0 {
		goto P
	}
	dP = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[310])))
	dQ = m.G5
	if b3 != dQ {
		goto aR
	}
	dR = m.G5
	dS = m.Env.PyNumber_Add(m, dR, i)
	a = m.M
	at = dS
aS:
	if at != 0 {
		goto aT
	}
	e = i
	f = h
	g = 142
	goto a
g:
	dV = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[311])))
	b7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b7 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = b7 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	L = m.Env.PyObject_VectorcallMethod(m, dX, b+80, int32(-2147483645), int32(0))
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b8 {
		goto Q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b9
	if b9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	if L != 0 {
		goto aV
	}
	e = x
	f = h
	g = 143
	goto a
R:
	if 1073741823 < au {
		x = ac
		goto g
	}
	b6 = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	if b6 != 0 {
		x = ac
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	x = ac
	goto g
P:
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b4 <= 1073741823 {
		goto aW
	}
	x = i
	goto g
aR:
	dT = m.Env.PyUnicode_Concat(m, b3, i)
	a = m.M
	at = dT
	goto aS
aT:
	dU = *(*int32)(unsafe.Add(a, uint32(i)))
	au = dU
	ac = at
	goto R
aW:
	b5 = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = b5
	au = b5
	ac = i
	goto R
aV:
	ca = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dY = m.G33
	if ca == dY {
		cf = L
		goto A
	}
	cb = m.G5
	if L == cb {
		cf = cb
		goto A
	}
	cc = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cc + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dZ
	d0 = m.G16
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, cc+28805, b)
	a = m.M
	N = x
	O = L
	P = h
	Q = 143
	goto y
ae:
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ch
	av = 0
	if ch == av {
		aw = av
		ax = ad
		ay = ae
		az = af
		goto k
	}
	e = av
	f = ae
	g = af
	goto a
X:
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cj
	ck = 0
	if cj != 0 {
		e = ck
		f = z
		g = A
		goto a
	}
	aw = ck
	ax = y
	ay = z
	az = A
	goto k
}
func Fn3195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cI, b, aK, cJ, ah, ai, aL, cK, cL, aM, cM, aN, cN, aO, aj, cO int32
	var U, cP, cQ, cR, V, aP, aQ, ak, aR, cS, aS, cT, aT, u, c, aU int32
	var cU, cV, cW, cX, W, cY, cZ, c0, X, aV, aW, aX, aY, aZ, a0, a1 int32
	var c1, al, c2, F, a2, a3, c3, c4, c5, a4, n, c6, c7, am, an, a5 int32
	var a6, a7, a8, x, G, a9, ba, q, bb, bc, bd, be, c8, bf, c9, bg int32
	var da, db, h, bh, bi, dc, dd, de, df, bj, dg, dh, ao, bk, bl, bm int32
	var d, di, dj, dk, ap, bn, dl, dm, bo, dn, aq, do, H, bp, bq, dp int32
	var dq, dr, br, j, y, bs, ds, dt, du, I, J, bt, bu, ar, as, bv int32
	var bw, r, v, Y, Z, w, bx, by, bz, bA, bB, bC, bD, K, l, aa int32
	var bE, bF, bG, bH, dv, at, dw, L, bI, bJ, dx, dy, dz, bK, k, bL int32
	var dA, au, dB, N, bM, bN, dC, dD, dE, bO, o, dF, dG, av, aw, bP int32
	var bQ, bR, bS, z, O, bT, bU, s, bV, bW, bX, bY, dH, bZ, dI, b0 int32
	var dJ, dK, A, b1, b2, dL, dM, ax, ay, b3, b4, b5, b6, P, b7, B int32
	var b8, i, b9, ca, cb, cc, cd, ce, dN, dO, dP, dQ, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, dR, az, co, dS, dT, aA, cp, cq, dU, aB, cr int32
	var dV, dW, cs, ct, aC, aD, ab, aE, cu, cv, ac, ad, ae, cw, cx, cy int32
	var aF, aG, aH, aI, aJ, e, f, g, cz, C, D, E, Q, R, S, cA int32
	var cB, p, t, cC, cD, af, cE, cF, ag, cG, cH, T int32
	var dX int64
	_, _ = cR, c0
	cI = m.G0
	b = cI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aK = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cJ
	dX = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dX
	if l3 == 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto f
	}
	if ah == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 44593
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 106951
	cY = m.G16
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, W+106331, b)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	aX = m.G1
	Fn3061(m, aX+44581, 329, aX+1860)
	a = m.M
	T = 0
e:
	m.G0 = b + 80
	return T
b:
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cC {
		goto u
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cD
	if cD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cE {
		goto h
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cF
	if cF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		T = p
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cG {
		T = p
		goto e
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cH
	if cH != 0 {
		T = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	T = p
	goto e
i:
	cA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cA {
		p = Q
		t = S
		goto b
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cB
	if cB != 0 {
		p = Q
		t = S
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	p = Q
	t = S
	goto b
c:
	if D == 0 {
		p = C
		t = E
		goto b
	}
	Q = C
	R = D
	S = E
	goto i
a:
	cz = m.G1
	Fn3061(m, cz+44581, g, cz+1860)
	a = m.M
	C = 0
	D = e
	E = f
	goto c
v:
	if a0 != 0 {
		goto ab
	}
	a1 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[315])))
	al = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[317])))
	c2 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c1, al, c2)
	a = m.M
	if F == 0 {
		goto ac
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		n = F
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a2 + 1
	n = F
w:
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c7 = m.G32
	if c6 == c7 {
		goto ad
	}
	x = 0
	G = n
	a9 = b + 60
	ba = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	q = Fn3059(m, G, a9, ba)
	a = m.M
	if x == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto x
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	if q == 0 {
		goto k
	}
	c8 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[318])))
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if bg == 0 {
		goto af
	}
	da = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, q, bf)
	a = m.M
	h = da
ag:
	if h != 0 {
		goto ah
	}
	aC = 0
	aD = c
	ab = q
	aE = 339
ai:
	cu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cu {
		goto y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cv
	if cv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
y:
	if aC == 0 {
		aI = aD
		aJ = aE
		goto z
	}
	ac = aC
	ad = aD
	ae = aE
aj:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cx {
		e = cw
		f = ad
		g = ae
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cy
	if cy != 0 {
		e = cw
		f = ad
		g = ae
		goto a
	}
	aF = ac
	aG = ad
	aH = ae
A:
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aI = aG
	aJ = aH
z:
	e = 0
	f = aI
	g = aJ
	goto a
ak:
	aY = 0
	aZ = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if aY <= aZ {
		a0 = aZ
		goto v
	}
	e = aY
	f = c
	g = 338
	goto a
l:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
al:
	cU = m.G26
	if u == cU {
		goto B
	}
	cV = m.G14
	if u == cV {
		goto B
	}
	cW = m.G5
	if u != cW {
		goto ak
	}
B:
	cX = m.G26
	a0 = base.B2i32(u == cX)
	goto v
s:
	if l2 != 1 {
		goto aa
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aR + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	cS = m.G26
	aS = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < aS {
		goto an
	}
	cT = m.G26
	*(*int32)(unsafe.Add(a, uint32(cT))) = aS + 1
an:
	aT = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	u = aT
	goto l
f:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
t:
	cK = m.G1
	cL = Fn3150(m, l3, l1+l2<<2, b+56, b+72, l2, ah, cK+44593)
	a = m.M
	if cL < 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aM != 0 {
		aj = aM
		goto ao
	}
	cM = m.G26
	aN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aN {
		goto ap
	}
	cN = m.G26
	*(*int32)(unsafe.Add(a, uint32(cN))) = aN + 1
ap:
	aO = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	aj = aO
ao:
	if l2 != 0 {
		u = aj
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cO != 0 {
		u = aj
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 44593
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 106951
	cP = m.G16
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, U+106331, b+32)
	a = m.M
	goto f
Z:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	goto t
k:
	e = 0
	f = c
	g = 339
	goto a
C:
	if cq != 0 {
		goto ar
	}
	dU = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[319])))
	cr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cr {
		C = aB
		D = h
		E = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cr + 1
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[319])))
	C = dW
	D = h
	E = c
	goto c
ab:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+87)))
	if dh&2 == 0 {
		d = c
		goto D
	}
	ao = 0
	bk = Fn3182(m, c, ao, ao)
	a = m.M
	if bk != 0 {
		goto as
	}
	e = ao
	f = c
	g = 345
	goto a
ac:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto at
	}
	c3 = m.G20
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, a3, c4)
	a = m.M
	if c5 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	a4 = Fn3064(m, al)
	a = m.M
	if a4 == 0 {
		goto k
	}
	n = a4
	goto w
ad:
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a5 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a5 + 1
au:
	a6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a6 + 1
av:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	x = an
	G = am
	a9 = b + 56
	ba = 2
	goto ae
af:
	db = m.Env.PyObject_GetAttr(m, q, bf)
	a = m.M
	h = db
	goto ag
ah:
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto F
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	dc = m.G26
	if h == dc {
		goto G
	}
	dd = m.G14
	if h == dd {
		goto G
	}
	de = m.G5
	if h != de {
		goto aw
	}
G:
	df = m.G26
	cq = base.B2i32(h == df)
	goto C
aw:
	bj = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bj {
		cq = bj
		goto C
	}
	e = h
	f = c
	g = 340
	goto a
D:
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di)+87)))
	if dj&16 != 0 {
		goto ax
	}
	dk = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[319])))
	bn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bn {
		p = ap
		t = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bn + 1
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[319])))
	p = dm
	t = d
	goto b
as:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	d = bk
	goto D
ax:
	bo = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[315])))
	aq = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[316])))
	do = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dn, aq, do)
	a = m.M
	if H == 0 {
		goto ay
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		j = H
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bp + 1
	j = H
I:
	y = m.Env.PyList_New(m, int32(1))
	a = m.M
	if y == 0 {
		goto az
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bs + 1
aA:
	ds = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(ds))) = d
	dt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	du = m.G32
	if dt == du {
		goto aB
	}
	r = 0
	v = j
	Y = b + 60
	Z = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	w = Fn3059(m, v, Y, Z)
	a = m.M
	if r == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	bD = 350
	if w == 0 {
		aI = d
		aJ = bD
		goto z
	}
	K = 0
	l = Fn3182(m, w, K, K)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == K {
		goto aC
	}
	if 1073741823 < aa {
		goto L
	}
	bE = aa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto M
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bH = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[315])))
	at = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[320])))
	dw = *(*int32)(unsafe.Add(a, uint32(at)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dv, at, dw)
	a = m.M
	if L == 0 {
		goto aD
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		k = L
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bI + 1
	k = L
N:
	bL = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[315])))
	au = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[317])))
	dB = *(*int32)(unsafe.Add(a, uint32(au)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dA, au, dB)
	a = m.M
	if N == 0 {
		goto aE
	}
	bM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bM {
		o = N
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bM + 1
	o = N
O:
	dF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dG = m.G32
	if dF == dG {
		goto aF
	}
	z = 0
	O = o
	bT = b + 60
	bU = -2147483647
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	s = Fn3059(m, O, bT, bU)
	a = m.M
	if z == 0 {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bV {
		goto o
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	if bW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		goto P
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	if s == 0 {
		goto p
	}
	dH = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[318])))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if b0 == 0 {
		goto aH
	}
	dJ = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, s, bZ)
	a = m.M
	A = dJ
aI:
	if A != 0 {
		goto aJ
	}
	aC = k
	aD = l
	ab = s
	aE = 351
	goto ai
Q:
	e = 0
	f = d
	g = 350
	goto a
ay:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aK
	}
	dp = m.G20
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bq, dq)
	a = m.M
	if dr == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	br = Fn3064(m, aq)
	a = m.M
	if br == 0 {
		goto Q
	}
	j = br
	goto I
q:
	e = 0
	f = l
	g = 351
	goto a
p:
	ac = k
	ad = l
	ae = 351
	goto aj
aL:
	aA = 0
	cp = Fn3182(m, i, aA, aA)
	a = m.M
	if cp == aA {
		goto aM
	}
	Q = cp
	R = i
	S = l
	goto i
aN:
	*(*int32)(unsafe.Add(a, uint32(az))) = co + 1
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[319])))
	C = dT
	D = i
	E = l
	goto c
R:
	e = i
	f = l
	g = 353
	goto a
S:
	if cm == 0 {
		goto aO
	}
	cn = m.Env.PyObject_Size(m, i)
	a = m.M
	if cn == -1 {
		goto R
	}
	if cn < 2 {
		goto aL
	}
aO:
	dR = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[319])))
	co = *(*int32)(unsafe.Add(a, uint32(az)))
	if co <= 1073741823 {
		goto aN
	}
	C = az
	D = i
	E = l
	goto c
aC:
	if 1073741823 < aa {
		e = K
		f = d
		g = bD
		goto a
	}
	ck = aa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	cl = 350
	if ck != 0 {
		e = K
		f = d
		g = cl
		goto a
	}
	aF = w
	aG = d
	aH = cl
	goto A
az:
	cg = 0
	ch = *(*int32)(unsafe.Add(a, uint32(j)))
	if ch <= 1073741823 {
		goto aP
	}
	e = cg
	f = d
	g = 350
	goto a
aB:
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bt {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bt + 1
aQ:
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bu {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bu + 1
aR:
	ar = 2
	as = b + 56
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		r = J
		v = I
		Y = as
		Z = ar
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		r = J
		v = I
		Y = as
		Z = ar
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	r = J
	v = I
	Y = as
	Z = ar
	goto m
aD:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto aS
	}
	dx = m.G20
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bJ, dy)
	a = m.M
	if dz == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bK = Fn3064(m, at)
	a = m.M
	if bK == 0 {
		goto q
	}
	k = bK
	goto N
aE:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aT
	}
	dC = m.G20
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bN, dD)
	a = m.M
	if dE == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bO = Fn3064(m, au)
	a = m.M
	if bO == 0 {
		goto p
	}
	o = bO
	goto O
aF:
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bP + 1
aU:
	bQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bQ + 1
aV:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto T
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	z = aw
	O = av
	bT = b + 56
	bU = 2
	goto aG
aH:
	dK = m.Env.PyObject_GetAttr(m, s, bZ)
	a = m.M
	A = dK
	goto aI
aJ:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	dL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dM = m.G32
	if dL == dM {
		goto aW
	}
	P = k
	b7 = b + 60
	B = 0
	b8 = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	i = Fn3059(m, P, b7, b8)
	a = m.M
	if B == 0 {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto r
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	cb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cb {
		goto V
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cc
	if cc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cd {
		goto W
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ce
	if ce != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	if i == 0 {
		goto q
	}
	dN = m.G26
	if i == dN {
		goto X
	}
	dO = m.G14
	if i == dO {
		goto X
	}
	dP = m.G5
	if i != dP {
		goto aY
	}
X:
	dQ = m.G26
	cm = base.B2i32(i == dQ)
	goto S
aW:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b3 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = b3 + 1
aZ:
	b4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b4 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b4 + 1
a0:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto Y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	P = ax
	b7 = b + 56
	B = ay
	b8 = 2
	goto aX
aY:
	cf = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= cf {
		cm = cf
		goto S
	}
	goto R
aP:
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ci
	cj = 350
	if ci == 0 {
		aF = j
		aG = d
		aH = cj
		goto A
	}
	e = cg
	f = d
	g = cj
	goto a
aM:
	e = i
	f = l
	g = 356
	goto a
ar:
	cs = 0
	ct = Fn3182(m, h, cs, cs)
	a = m.M
	if ct != 0 {
		Q = ct
		R = h
		S = c
		goto i
	}
	e = h
	f = c
	g = 342
	goto a
}
func Fn3359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c4, b, c, c5, c6, aW, c7, c8, c9, da, aq, r, db, aX, ar int32
	var aY, as, aZ, dc, G, H, I, s, a0, dd, de, df, dg, dh, J, a1 int32
	var a2, a3, a4, a5, a6, at, a7, a8, Z, a9, ba, bb, bc, bd, v, au int32
	var w, p, av, be, x, bf, y, bg, i, d, bh, di, aw, dj, K, bi int32
	var bj, dk, dl, dm, bk, e, dn, do, dp, dq, bl, dr, bm, ax, bn, ay int32
	var az, bo, bp, aA, bq, ds, L, br, aB, aC, bs, dt, bt, aD, z, du int32
	var dv, dw, aa, aE, bu, aF, bv, dx, bw, aG, bx, dy, by, N, aH, dz int32
	var ab, bz, bA, dA, dB, ac, bB, bC, bD, bE, bF, bG, aI, bH, ad, bI int32
	var aJ, bJ, dC, dD, bK, dE, dF, dG, f, t, dH, O, dI, dJ, aK, dK int32
	var dL, dM, j, dN, dO, dP, dQ, dR, aL, bL, bM, dS, P, bN, bO, bP int32
	var dT, aM, dU, Q, bQ, bR, dV, dW, dX, bS, k, dY, dZ, aN, aO, bT int32
	var bU, bV, bW, bX, R, A, bY, d0, g, bZ, b0, b1, b2, aP, b3, d1 int32
	var d2, d3, d4, b4, b5, b6, b7, d5, S, b8, B, ae, d6, d7, af, b9 int32
	var ca, cb, cc, cd, ce, ag, cf, cg, d8, d9, ea, aQ, eb, ch, h, l int32
	var C, ah, ci, cj, ck, n, aR, ec, cl, cm, aS, cn, T, co, aT, cp int32
	var U, V, cq, aU, cr, cs, ct, cu, ai, cv, cw, cx, cy, cz, cA, D int32
	var aj, ak, ed, ee, al, cB, cC, cD, cE, cF, cG, aV, q, u, cH, am int32
	var cI, cJ, cK, cL, cM, cN, E, F, an, cO, cP, ao, cQ, cR, ap, cS int32
	var cT, ef, cU, W, X, Y, cV, cW, cX, cY, cZ, c0, c1, c2, eg, eh int32
	var c3 int32
	_, _, _, _ = dB, d7, ea, ee
	o = 0
	c4 = m.G0
	b = c4 - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c5 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
		c3 = o
	}
al:
	m.G0 = b + 64
	return c3
L:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c3 = eh
	goto al
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3243(m, l0)
	a = m.M
	goto L
M:
	if W == 0 {
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cV {
		goto i
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cW
	if cW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	if X == 0 {
		goto j
	}
	cX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cX {
		goto j
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cY
	if cY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	if Y == 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < c2 {
		goto f
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = c2 + 1
	goto f
b:
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an == 0 {
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cO {
		goto l
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cP
	if cP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao == 0 {
		goto m
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cQ {
		goto m
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cR
	if cR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
m:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ap == 0 {
		goto n
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cS {
		goto n
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cT
	if cT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
n:
	ef = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if ef == 0 {
		goto f
	}
	cU = m.G1
	Fn3340(m)
	a = m.M
	Fn3230(m, cU+94439, F, cU+1058)
	a = m.M
	goto f
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	if p != 0 {
		goto am
	}
	be = 0
	i = be
	d = be
p:
	bh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[321])))
	aw = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[322])))
	dj = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, di, aw, dj)
	a = m.M
	if K == 0 {
		goto an
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		e = K
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bi + 1
	e = K
N:
	if d == e {
		ab = 1
		goto q
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+84))
	if -1 < do {
		goto r
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if dp&64 == 0 {
		goto r
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dq)+84))
	if -1 < bl {
		goto O
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if dr&64 == 0 {
		goto O
	}
	bm = 1
	if d == e {
		L = bm
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ax == 0 {
		goto ao
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if 1 <= bn {
		goto ap
	}
	br = 0
aq:
	ab = br
q:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	if p == 0 {
		goto Q
	}
	dA = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if dA == i {
		goto Q
	}
	dB = m.Env.PyException_SetTraceback(m, p, i)
	a = m.M
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = p
	if ac == 0 {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
s:
	if d == 0 {
		goto t
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto t
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if i == 0 {
		goto u
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto u
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	if bG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	if ab != 0 {
		goto ar
	}
	q = l1
	u = 67
v:
	cH = *(*int32)(unsafe.Add(a, uint32(q)+92))
	am = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = au
	if am == 0 {
		goto w
	}
	cI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cI {
		goto w
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cJ
	if cJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	if v == 0 {
		goto x
	}
	cK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cK {
		goto x
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cL
	if cL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	if w == 0 {
		E = q
		F = u
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cM {
		E = q
		F = u
		goto b
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cN
	if cN != 0 {
		E = q
		F = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	E = q
	F = u
	goto b
ak:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	if l2 != 0 {
		W = bc
		X = bb
		Y = bd
		goto M
	}
	v = bc
	au = bb
	w = bd
	goto o
aj:
	c6 = m.G5
	if l2 == c6 {
		goto as
	}
	aW = 65
	if l2 == 0 {
		E = l1
		F = aW
		goto b
	}
	c7 = m.G1
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	m.Env.PyErr_SetString(m, c9, c7+67988)
	a = m.M
	E = l1
	F = aW
	goto b
as:
	da = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aq = da
at:
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	if r == 0 {
		goto au
	}
	db = m.G5
	if r != db {
		goto av
	}
au:
	aX = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if aX != 0 {
		aq = aX
		goto at
	}
	ar = 0
	G = ar
	H = ar
	I = ar
aw:
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a0 + 1
ax:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = de
	df = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = df
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	J = m.Env.PyObject_VectorcallMethod(m, dh, b+16, int32(-2147483644), int32(0))
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto R
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	if J == a3 {
		v = G
		au = H
		w = I
		goto o
	}
	a4 = Fn3360(m, l0, J, b+60)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		goto S
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a6
	if a6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if a4 == 1 {
		goto ay
	}
	if a4 != 0 {
		v = G
		au = H
		w = I
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a7 {
		goto T
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = a8
	if a8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	W = G
	X = H
	Y = I
	goto M
av:
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aY + 1
az:
	as = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aZ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aZ + 1
aA:
	dc = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	G = as
	H = r
	I = dc
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a9 {
		goto y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto L
am:
	x = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bf + 1
aB:
	y = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	if y == 0 {
		i = 0
		d = x
		goto p
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		i = y
		d = x
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bg + 1
	i = y
	d = x
	goto p
an:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto U
	}
	dk = m.G20
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, bj, dl)
	a = m.M
	if dm != 0 {
		goto aC
	}
	q = l1
	u = 68
	goto v
U:
	bk = Fn3233(m, aw)
	a = m.M
	if bk != 0 {
		e = bk
		goto N
	}
	q = l1
	u = 68
	goto v
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
r:
	dz = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	ab = dz
	goto q
O:
	if bl&67108864 == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= aB {
		goto aD
	}
	aH = 0
V:
	ab = aH
	goto q
c:
	br = L
	goto aq
ao:
	aA = d
aE:
	if aA == 0 {
		goto aF
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aA)+128))
	if bq != e {
		aA = bq
		goto aE
	}
	L = bm
	goto c
ap:
	ay = ax + 16
	az = bn + -1
aG:
	bo = *(*int32)(unsafe.Add(a, uint32(ay)))
	bp = base.B2i32(bo == e)
	if bo == e {
		L = bp
		goto c
	}
	if az != 0 {
		ay = ay + 4
		az = az + -1
		goto aG
	}
	L = bp
	goto c
aF:
	ds = m.G23
	L = base.B2i32(e == ds)
	goto c
aD:
	aC = e + 16
	bs = aB
aH:
	dt = *(*int32)(unsafe.Add(a, uint32(aC)))
	if d == dt {
		goto aI
	}
	bt = bs + -1
	if bt != 0 {
		aC = aC + 4
		bs = bt
		goto aH
	}
	aD = 0
aJ:
	z = *(*int32)(unsafe.Add(a, uint32(e+16+aD<<2)))
	du = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+84))
	if -1 < dv {
		goto d
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if dw&64 == 0 {
		goto d
	}
	aa = 1
	if d == z {
		N = aa
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aE == 0 {
		goto aK
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if bu < 1 {
		goto d
	}
	aF = aE + 16
	bv = bu
aL:
	dx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dx == z {
		N = aa
		goto e
	}
	bw = bv + -1
	if bw == 0 {
		goto d
	}
	aF = aF + 4
	bv = bw
	goto aL
aI:
	aH = 1
	goto V
e:
	aH = N
	goto V
aM:
	N = 0
	goto e
d:
	by = aD + 1
	if by != aB {
		aD = by
		goto aJ
	}
	goto aM
aK:
	aG = d
aN:
	if aG == 0 {
		goto aO
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if bx != z {
		aG = bx
		goto aN
	}
	N = aa
	goto e
aO:
	dy = m.G23
	if z == dy {
		N = aa
		goto e
	}
	goto d
ar:
	bH = m.G1
	Fn3230(m, bH+94155, 67, bH+1058)
	a = m.M
	Fn3341(m, l1, b+48, b+52, b+56)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bI {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bI + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dC = m.G9
	dD = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[324])))
	if bJ == dC {
		goto aQ
	}
	dE = m.G10
	if bJ != dE {
		goto aR
	}
aQ:
	dF = Fn3361(m, aJ, bK)
	a = m.M
	f = dF
aS:
	t = 69
	if f != 0 {
		goto aT
	}
	h = 0
	l = t
a:
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	if h == ah {
		goto z
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ci {
		goto z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	if cj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	ck = *(*int32)(unsafe.Add(a, uint32(C)+92))
	n = *(*int32)(unsafe.Add(a, uint32(ck)))
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(ck))) = aR
	if n == aR {
		goto aU
	}
	ec = m.G5
	if n != ec {
		goto aV
	}
aU:
	if n == 0 {
		goto A
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cl {
		goto A
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cm
	if cm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	cp = 0
	U = cp
	V = cp
	cq = aR
aW:
	Fn3341(m, C, b+44, b+40, b+36)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cr {
		goto W
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cs
	if cs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
W:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(C)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cq
	if ai == ct {
		goto B
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cv {
		goto B
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cw
	if cw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	if V == 0 {
		goto C
	}
	cx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cx {
		goto C
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cy
	if cy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	if U == 0 {
		goto D
	}
	cz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cz {
		goto D
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cA
	if cA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ak == 0 {
		goto X
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if ed == D {
		goto X
	}
	ee = m.Env.PyException_SetTraceback(m, ak, D)
	a = m.M
X:
	al = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = ak
	if al == 0 {
		goto E
	}
	cB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cB {
		goto E
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cC
	if cC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	if aj == 0 {
		goto F
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cD {
		goto F
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cE
	if cE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	if D == 0 {
		goto G
	}
	cF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cF {
		goto G
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cG
	if cG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV
	q = C
	u = l
	goto v
aR:
	dG = m.Env.PyObject_GetItem(m, aJ, bK)
	a = m.M
	f = dG
	goto aS
aT:
	dH = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[325])))
	dI = m.G5
	if O != dI {
		goto aX
	}
	dJ = m.G5
	if f != dJ {
		goto g
	}
	P = 1
h:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto Y
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	if P == 0 {
		S = ad
		goto aY
	}
	bP = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[321])))
	aM = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[326])))
	dU = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dT, aM, dU)
	a = m.M
	if Q == 0 {
		goto aZ
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bQ {
		k = Q
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ + 1
	k = Q
Z:
	dY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dZ = m.G32
	if dY == dZ {
		goto a0
	}
	bX = b + 20
	R = k
	A = 0
	bY = -2147483647
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d0
	g = Fn3260(m, R, bX, bY)
	a = m.M
	if A == 0 {
		goto H
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bZ {
		goto H
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b0
	if b0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b1 {
		goto aa
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b2
	if b2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aa:
	aP = 0
	if g == aP {
		h = aP
		l = t
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b3 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b3 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	d1 = m.G26
	if g == d1 {
		goto ab
	}
	d2 = m.G14
	if g == d2 {
		goto ab
	}
	d3 = m.G5
	if g != d3 {
		goto a3
	}
ab:
	d4 = m.G26
	b5 = base.B2i32(g == d4)
a4:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto ac
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	if b5 != 0 {
		goto a5
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	S = d5
aY:
	b8 = m.Env.PyThreadState_Get(m)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if S == 0 {
		goto ad
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if d6 == B {
		goto ad
	}
	d7 = m.Env.PyException_SetTraceback(m, S, B)
	a = m.M
ad:
	af = *(*int32)(unsafe.Add(a, uint32(b8)+88))
	*(*int32)(unsafe.Add(a, uint32(b8)+88)) = S
	if af == 0 {
		goto I
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b9 {
		goto I
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ca
	if ca != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
I:
	if ae == 0 {
		goto J
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cb {
		goto J
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cc
	if cc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
J:
	if B == 0 {
		goto K
	}
	cd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cd {
		goto K
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ce
	if ce != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	h = ag
	l = 71
	goto a
a6:
	dS = m.Env.PyUnicode_Equal(m, f, O)
	a = m.M
	P = base.B2i32(dS != 0)
	goto h
g:
	j = m.Env.PyObject_RichCompare(m, f, O, int32(2))
	a = m.M
	if j == 0 {
		h = f
		l = t
		goto a
	}
	dN = m.G26
	if j == dN {
		goto ae
	}
	dO = m.G14
	if j == dO {
		goto ae
	}
	dP = m.G5
	if j != dP {
		goto a7
	}
ae:
	dQ = m.G26
	aL = base.B2i32(j == dQ)
a8:
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		goto af
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	if 0 <= aL {
		P = aL
		goto h
	}
	h = f
	l = t
	goto a
aX:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dK = m.G25
	if aK == dK {
		goto g
	}
	dL = m.G27
	if aK != dL {
		goto a9
	}
	if f != O {
		goto g
	}
	P = 1
	goto h
a9:
	dM = m.G33
	if aK != dM {
		goto g
	}
	if f != O {
		goto a6
	}
	P = 1
	goto h
a7:
	dR = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	aL = dR
	goto a8
a5:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cf != 0 {
		goto ba
	}
	cg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cg + 39363
	d8 = m.G43
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, cg+10539, b)
	a = m.M
	ch = aP
bb:
	h = ch
	l = 70
	goto a
aZ:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto ag
	}
	dV = m.G20
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, bR, dW)
	a = m.M
	if dX != 0 {
		goto bc
	}
	h = 0
	l = t
	goto a
ag:
	bS = Fn3233(m, aM)
	a = m.M
	if bS != 0 {
		k = bS
		goto Z
	}
	h = 0
	l = t
	goto a
bc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
a0:
	aN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bT {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bT + 1
bd:
	bU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bU {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bU + 1
be:
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto ah
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ah:
	bX = b + 16
	R = aN
	A = aO
	bY = 2
	goto a1
a3:
	b4 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= b4 {
		b5 = b4
		goto a4
	}
	h = g
	l = t
	goto a
ba:
	aQ = 0
	eb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn3266(m, cf, aQ, aQ, eb)
	a = m.M
	ch = aQ
	goto bb
aV:
	aS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cn {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cn + 1
bf:
	T = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if T != 0 {
		goto bg
	}
	aT = 0
ai:
	U = aT
	V = aS
	cq = n
	goto aW
bg:
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < co {
		aT = T
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = co + 1
	aT = T
	goto ai
}
func Fn3690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cE, b, aA, cF, ai, aB, cG, cH, o, aC, aD, aj, aE, V, aF, i int32
	var cI, cJ, d, aG, aH, aI, ak, cK, cL, cM, cN, aJ, cO, al, cP, H int32
	var aK, aL, cQ, cR, cS, aM, am, W, cT, cU, cV, p, cW, cX, X, an int32
	var aN, aO, aP, aQ, I, aR, F, aS, aT, c, aU, aV, aW, aX, aY, ao int32
	var aZ, a0, a1, cY, ap, cZ, J, a2, a3, c0, c1, c2, a4, aq, q, c3 int32
	var c4, Y, ar, a5, a6, a7, a8, a9, K, G, ba, bb, r, bc, bd, be int32
	var bf, Z, bg, bh, c5, c6, bi, c7, c8, c9, e, bj, bk, bl, da, bm int32
	var db, dc, dd, bn, de, df, bo, dg, bp, bq, br, bs, y, bt, bu, dh int32
	var di, as, at, bv, bw, dj, aa, ab, L, au, av, aw, z, bx, by, bz int32
	var bA, ac, f, g, dk, ax, bB, bC, bD, ay, bE, bF, dl, bG, bH, dm int32
	var bI, dn, bJ, do, dp, h, bK, bL, bM, dq, dr, A, bN, az, bO, bP int32
	var bQ, bR, ds, bS, dt, bT, du, dv, bU, bV, bW, dw, bX, dx, bY, dy int32
	var dz, s, dA, bZ, dB, b0, dC, dD, b1, b2, b3, dE, b4, dF, b5, dG int32
	var dH, t, dI, b6, dJ, b7, dK, dL, b8, b9, ca, cb, B, C, D, E int32
	var cc, cd, N, O, P, j, k, l, n, ad, ce, cf, u, v, w, x int32
	var ae, cg, ch, ci, Q, R, S, T, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, af, ct, cu, ag, cv, cw, cx, cy, dM, dN, dO, dP, dQ, cz int32
	var cA, ah, cB, cC, cD, U int32
	var dR int64
	_, _, _, _ = cN, cV, dd, dQ
	cE = m.G0
	b = cE - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aA = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cF
	dR = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dR
	if l3 == 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto b
	}
	if ai == 0 {
		goto u
	}
	if l2 != 0 {
		goto v
	}
	aB = 0
	cG = m.G1
	cH = Fn3650(m, l3, l1+l2<<2, b+72, b+88, aB, ai, cG+47156)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cH < aB {
		goto R
	}
	if o != 0 {
		goto S
	}
	cx = b + 72
T:
	cy = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(cx)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cy + 47156
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dN
	dO = m.G16
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, cy+96443, b+48)
	a = m.M
R:
	if o == 0 {
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cz {
		goto b
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cA
	if cA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ah == 0 {
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cB {
		goto h
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cC
	if cC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
h:
	cD = m.G1
	Fn3552(m, cD+47137, 384, cD+3459)
	a = m.M
	U = 0
e:
	m.G0 = b + 112
	return U
w:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto x
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if d == 0 {
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto i
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if S == 0 {
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto j
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	if T == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	if Q == 0 {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cr {
		goto l
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cs
	if cs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ct {
		goto m
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cu
	if cu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ag == 0 {
		U = R
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cv {
		U = R
		goto e
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cw
	if cw != 0 {
		U = R
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	U = R
	goto e
a:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ae == 0 {
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		goto n
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	ci = m.G1
	Fn3552(m, ci+47137, v, ci+3459)
	a = m.M
	Q = u
	R = 0
	S = w
	T = x
	goto w
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ad == 0 {
		u = j
		v = k
		w = l
		x = n
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ce {
		u = j
		v = k
		w = l
		x = n
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cf
	if cf != 0 {
		u = j
		v = k
		w = l
		x = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	u = j
	v = k
	w = l
	x = n
	goto a
d:
	j = 0
	k = N
	l = O
	n = P
	goto c
U:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[329])))
	ap = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[330])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cY, ap, cZ)
	a = m.M
	if J == a0 {
		goto V
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a2 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a2 + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	q = J
X:
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c4 = m.G32
	if c3 == c4 {
		goto Y
	}
	a9 = b + 76
	K = q
	G = 0
	ba = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	bb = 0
	r = Fn3548(m, K, a9, ba, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	if G == bb {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		goto y
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	bg = 388
	if r == Z {
		N = bg
		O = c
		P = Z
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c5 = m.G9
	c6 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[331])))
	if bh == c5 {
		goto aa
	}
	c7 = m.G10
	if bh != c7 {
		goto ab
	}
aa:
	c8 = Fn3666(m, r, bi)
	a = m.M
	e = c8
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	if e == 0 {
		N = bg
		O = c
		P = Z
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto z
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	da = m.G5
	if e != da {
		goto ad
	}
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm + 21148
	db = m.G4
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, bm+106591, b+64)
	a = m.M
	aw = bl
A:
	u = aw
	v = 388
	w = c
	x = 0
	goto a
p:
	aZ = 0
	u = ao
	v = 387
	w = aZ
	x = aZ
	goto a
B:
	cW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cX = m.G32
	if cW == cX {
		goto ae
	}
	I = p
	aR = b + 76
	F = 0
	aS = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	aT = 0
	c = Fn3548(m, I, aR, aS, aT)
	a = m.M
	if F == aT {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		goto q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	if aV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	if c != 0 {
		goto U
	}
	ao = aY
	goto p
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W + 47156
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W + 29040
	cT = m.G16
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, W+106331, b+16)
	a = m.M
	goto b
ag:
	aJ = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[329])))
	al = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[332])))
	cP = *(*int32)(unsafe.Add(a, uint32(al)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cO, al, cP)
	a = m.M
	if H == 0 {
		goto ah
	}
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aK + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	p = H
	goto B
u:
	if l2 != 0 {
		goto v
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 47156
	cK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cK
	cL = m.G16
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, ak+96443, b)
	a = m.M
	goto b
S:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aC == 0 {
		cx = b + 72 | 4
		goto T
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741824 <= aE {
		i = aj
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aE + 1
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aF {
		i = V
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aF + 1
	i = V
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aC
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	d = m.Env.PyObject_VectorcallMethod(m, cJ, b+72, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto E
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if d != 0 {
		goto ag
	}
	aI = 0
	N = 386
	O = aI
	P = aI
	goto d
ah:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto F
	}
	cQ = m.G20
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, aL, cR)
	a = m.M
	if cS != 0 {
		goto aj
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	ao = aM
	goto p
F:
	am = Fn3555(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	if am != 0 {
		p = am
		goto B
	}
	ao = 0
	goto p
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ae:
	X = *(*int32)(unsafe.Add(a, uint32(p)+8))
	an = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aN + 1
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aO + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto G
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	I = X
	aR = b + 72
	F = an
	aS = 2
	goto af
V:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto H
	}
	c0 = m.G20
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, a3, c1)
	a = m.M
	if c2 != 0 {
		goto am
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	N = 388
	O = c
	P = a4
	goto d
H:
	aq = Fn3555(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	if aq != 0 {
		q = aq
		goto X
	}
	N = 388
	O = c
	P = 0
	goto d
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
Y:
	Y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a5 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a5 + 1
an:
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a6 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a6 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto I
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	a9 = b + 72
	K = Y
	G = ar
	ba = 2
	goto Z
ab:
	c9 = m.Env.PyObject_GetItem(m, r, bi)
	a = m.M
	e = c9
	goto ac
J:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto K
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	f = ac
	g = ac
ap:
	dk = Fn3677(m, z, bx, b+104, b+108, b+100, by)
	a = m.M
	switch dk + 1 {
	case 0:
		B = f
		C = 388
		D = g
		E = z
		goto f
	case 1:
		goto aq
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if g == 0 {
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto r
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bD
	ay = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if f == bD {
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto s
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dl = m.Env.PyObject_SetAttr(m, c, ax, ay)
	a = m.M
	if dl != -1 {
		f = ay
		g = ax
		goto ap
	}
	B = ay
	C = 389
	D = ax
	E = z
f:
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cc {
		j = B
		k = C
		l = c
		n = D
		goto c
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cd
	if cd != 0 {
		j = B
		k = C
		l = c
		n = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	j = B
	k = C
	l = c
	n = D
	goto c
L:
	z = y
	bx = 0
	by = bs
	goto J
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	de = m.G9
	df = m.G1
	if bn == de {
		goto ar
	}
	bo = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[335])))
	dg = m.G10
	if bn != dg {
		goto as
	}
ar:
	bp = m.Env.PyDict_Size(m, e)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if bq <= 1073741823 {
		goto at
	}
	L = e
	au = bp
	av = 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	if L != 0 {
		z = L
		bx = au
		by = av
		goto J
	}
	aw = 0
	goto A
as:
	if bo == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	bs = 0
	y = m.Env.PyObject_VectorcallMethod(m, bo, b+72, int32(-2147483647), bs)
	a = m.M
	if y != 0 {
		goto av
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	aw = bt
	goto A
at:
	br = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq + br
	L = e
	au = bp
	av = br
	goto M
g:
	L = aa
	au = ab
	av = 0
	goto M
au:
	dj = m.Env.PyObject_GetIter(m, e)
	a = m.M
	aa = dj
	ab = 0
	goto g
av:
	bu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dh = m.G13
	if bu == dh {
		goto L
	}
	di = m.G11
	if bu == di {
		goto L
	}
	as = m.Env.PyObject_GetIter(m, y)
	a = m.M
	at = 0
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		aa = as
		ab = at
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		aa = as
		ab = at
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	aa = as
	ab = at
	goto g
aq:
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	dm = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[336])))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bJ == 0 {
		goto aw
	}
	do = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, d, bI)
	a = m.M
	h = do
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	bK = 390
	if h == 0 {
		u = f
		v = bK
		w = c
		x = g
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bL + 1
ay:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	A = m.Env.PyObject_VectorcallMethod(m, dr, b+72, int32(-2147483647), bM)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if bN < 1073741824 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
t:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bR
	if A == bR {
		u = f
		v = bK
		w = c
		x = g
		goto a
	}
	ds = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[336])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dt)+76))
	if bT == 0 {
		goto aA
	}
	du = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, c, bS, A)
	a = m.M
	bU = du
aB:
	if 0 <= bU {
		goto aC
	}
	B = f
	C = 390
	D = g
	E = A
	goto f
aw:
	dp = m.Env.PyObject_GetAttr(m, d, bI)
	a = m.M
	h = dp
	goto ax
az:
	az = bN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bP = az
aE:
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	if bQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto t
aD:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		goto t
	}
	bP = bO
	goto aE
aA:
	dv = m.Env.PyObject_SetAttr(m, c, bS, A)
	a = m.M
	bU = dv
	goto aB
aC:
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	dw = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[337])))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bY == 0 {
		goto aF
	}
	dy = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, d, bX)
	a = m.M
	s = dy
aG:
	if s != 0 {
		goto aH
	}
	j = f
	k = 391
	l = c
	n = g
	goto c
aF:
	dz = m.Env.PyObject_GetAttr(m, d, bX)
	a = m.M
	s = dz
	goto aG
aH:
	dA = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[337])))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dB)+76))
	if b0 == 0 {
		goto aI
	}
	dC = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, c, bZ, s)
	a = m.M
	b1 = dC
aJ:
	if 0 <= b1 {
		goto aK
	}
	B = f
	C = 391
	D = g
	E = s
	goto f
aI:
	dD = m.Env.PyObject_SetAttr(m, c, bZ, s)
	a = m.M
	b1 = dD
	goto aJ
aK:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b2 {
		goto P
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b3
	if b3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	dE = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[338])))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if b5 == 0 {
		goto aL
	}
	dG = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, d, b4)
	a = m.M
	t = dG
aM:
	if t != 0 {
		goto aN
	}
	j = f
	k = 392
	l = c
	n = g
	goto c
aL:
	dH = m.Env.PyObject_GetAttr(m, d, b4)
	a = m.M
	t = dH
	goto aM
aN:
	dI = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[338])))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(dJ)+76))
	if b7 == 0 {
		goto aO
	}
	dK = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, c, b6, t)
	a = m.M
	b8 = dK
aP:
	if 0 <= b8 {
		goto aQ
	}
	B = f
	C = 392
	D = g
	E = t
	goto f
aO:
	dL = m.Env.PyObject_SetAttr(m, c, b6, t)
	a = m.M
	b8 = dL
	goto aP
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
aR:
	Q = f
	R = c
	S = c
	T = g
	goto w
}
func Fn5368(m *base.Module, l0 int32) int32 {
	a := m.M
	var cw, e, cx, aH, cy, cz, cA, aI, aJ, N, ac, aK, aL, aM, aN, aO int32
	var aP, ad, cB, cC, cD, cE, ae, aQ, af, aR, cF, aS, ag, cG, aT, cH int32
	var aU, aV, aW, aX, ah, aY, aZ, ai, a0, cI, a1, cJ, O, aj, a2, cK int32
	var a3, a4, a5, a6, cL, a7, g, h, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, ak, do int32
	var dp, dq, dr, al, ds, dt, a8, du, dv, a9, dw, P, l, ba, dx, bb int32
	var bc, bd, be, B, bf, bg, Q, dy, bh, R, bi, bj, p, C, bk, bl int32
	var bm, bn, am, bo, dz, an, ao, v, bp, dA, dB, dC, bq, br, D, E int32
	var dD, dE, j, dF, bs, dG, bt, dH, dI, w, S, bu, dJ, dK, x, bv int32
	var bw, bx, dL, dM, dN, by, bz, y, bA, dO, dP, dQ, bB, bC, bD, F int32
	var G, bE, bF, bG, c, b, dR, dS, dT, dU, dV, H, I, dW, T, bH int32
	var dX, U, ap, J, aq, ar, as, dY, dZ, d0, d1, d2, bI, bJ, at, bK int32
	var d3, V, bL, k, au, q, bM, i, bN, bO, av, bP, bQ, bR, bS, bT int32
	var bU, d4, d5, bV, bW, bX, z, d, A, W, bY, bZ, b0, b1, b2, b3 int32
	var d6, r, X, b4, b5, d7, n, b6, d8, Y, aw, K, ax, ay, az, d9 int32
	var b7, b8, L, aA, ea, aB, b9, ca, cb, s, eb, ec, cc, aC, aD, ed int32
	var o, Z, aE, aa, cd, ce, aF, t, cf, cg, ch, ci, cj, ee, ef, ck int32
	var eg, cl, cm, f, eh, ei, cn, u, ej, co, cp, cq, cr, cs, ek, ab int32
	var el, ct, cu, em, en, cv, aG int32
	var eo, ep, eq, er, es int64
	_, _, _ = cF, d5, ej
	cw = m.G0
	e = cw - 240
	m.G0 = e
	cx = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[339])))
	if aH == 0 {
		goto E
	}
	if aH != l0 {
		goto F
	}
	aG = 0
o:
	m.G0 = e + 240
	return aG
E:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aI {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI + 1
G:
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[339]))) = l0
	N = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[340]))) = N
	ac = 0
	if N != 0 {
		goto H
	}
	c = ac
	b = 1
a:
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[339])))
	if dS == 0 {
		goto I
	}
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[340])))
	if c^1|base.B2i32(dU == 0) != 0 {
		goto c
	}
	dV = m.G1
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[341])))
	if I == 0 {
		goto f
	}
	dW = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[342])))
	if T < 1 {
		goto p
	}
	bH = T + -1
	dX = *(*int32)(unsafe.Add(a, uint32(I+bH<<3)+4))
	if dX < b {
		goto f
	}
	if T == 1 {
		goto p
	}
	U = 0
	ap = bH
J:
	J = int32(uint32(ap-U)>>1) + U
	aq = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+4))
	if b < aq {
		ar = U
		as = J
		goto K
	}
	if b <= aq {
		at = J
		goto L
	}
	ar = J + 1
	as = ap
K:
	if ar < as {
		U = ar
		ap = as
		goto J
	}
	bI = J
	bJ = aq
M:
	at = bI + base.B2i32(bJ < b)
L:
	if T <= at {
		goto f
	}
	bK = I + at<<3
	d3 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if d3 != b {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bL {
		f = V
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bL + 1
	f = V
b:
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[340])))
	cn = 0
	u = m.Env.PyFrame_New(m, H, f, ei, cn)
	a = m.M
	if u == cn {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = b
	ej = m.Env.PyTraceBack_Here(m, u)
	a = m.M
N:
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < co {
		goto q
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	if cp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if u == 0 {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cq {
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cr
	if cr != 0 {
		goto c
	}
	cs = u
O:
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
c:
	ek = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[339])))
	if ab == 0 {
		goto d
	}
	el = m.G1
	*(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[339]))) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ct {
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cu
	if cu != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
d:
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[339])))
	if en != 0 {
		goto P
	}
	cv = -1
Q:
	aG = cv
	goto o
F:
	cy = m.G1
	cz = m.G6
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	m.Env.PyErr_SetString(m, cA, cy+103210)
	a = m.M
	aG = -1
	goto o
H:
	aK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aK {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aK + 1
R:
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[343]))) = aM
	if aM == 0 {
		c = ac
		b = 1
		goto a
	}
	aN = m.G1
	aO = m.Env.PyImport_AddModuleRef(m, aN+68456)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[344]))) = aO
	if aO == 0 {
		c = ac
		b = 1
		goto a
	}
	aP = 0
	ad = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[339])))
	cC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[343])))
	cD = m.Env.PyObject_SetAttrString(m, cB, ad+88099, cC)
	a = m.M
	if !(aP <= cD) {
		c = aP
		b = 1
		goto a
	}
	cE = m.G7
	ae = *(*int32)(unsafe.Add(a, uint32(cE)))
	if ae&-65536 == 51314688 {
		goto S
	}
	aQ = 16
	*(*int32)(unsafe.Add(a, uint32(e+aQ))) = int32(uint32(ae) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(ae)>>(uint(aQ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af + 43367
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af + 57703
	aR = e + 32
	cF = m.Env.PyOS_snprintf(m, aR, int32(200), af+79118, e)
	a = m.M
	aS = 1
	ag = 0
	cG = m.Env.PyErr_WarnEx(m, ag, aR, aS)
	a = m.M
	if cG < ag {
		c = ag
		b = aS
		goto a
	}
S:
	aT = 0
	cH = m.G1
	aU = m.Env.PyTuple_New(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[345]))) = aU
	if aU == 0 {
		c = aT
		b = 1
		goto a
	}
	aV = 0
	aW = m.G1
	aX = m.Env.PyBytes_FromStringAndSize(m, aW+106951, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[346]))) = aX
	if aX == 0 {
		c = aV
		b = 1
		goto a
	}
	ah = 0
	aY = m.G1
	aZ = m.Env.PyUnicode_FromStringAndSize(m, aY+106951, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[347]))) = aZ
	if aZ == ah {
		c = ah
		b = 1
		goto a
	}
	ai = 0
	a0 = 1
	cI = m.G1
	a1 = m.Env.PyUnicode_DecodeUTF8(m, cI+345520, a0, ai)
	a = m.M
	if a1 == ai {
		goto g
	}
	cJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[348]))) = a1
	O = 28
	aj = a0
T:
	a2 = m.G1
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(a2+345472+O+-24))))
	a3 = cK & 31
	a4 = 0
	a5 = m.Env.PyUnicode_DecodeUTF8(m, a2+345520+aj, a3, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a5
	if a5 == a4 {
		goto g
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if a6 == 0 {
		goto g
	}
	cL = m.G1
	*(*int32)(unsafe.Add(a, uint32(cL+950692+O))) = a6
	a7 = O + 4
	if a7 != 72 {
		O = a7
		aj = aj + a3
		goto T
	}
	g = 0
	h = 1
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[348])))
	cO = m.Env.PyObject_Hash(m, cN)
	a = m.M
	if cO == -1 {
		c = g
		b = h
		goto a
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[349])))
	cR = m.Env.PyObject_Hash(m, cQ)
	a = m.M
	if cR == -1 {
		c = g
		b = h
		goto a
	}
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[350])))
	cU = m.Env.PyObject_Hash(m, cT)
	a = m.M
	if cU == -1 {
		c = g
		b = h
		goto a
	}
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[351])))
	cX = m.Env.PyObject_Hash(m, cW)
	a = m.M
	if cX == -1 {
		c = g
		b = h
		goto a
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[352])))
	c0 = m.Env.PyObject_Hash(m, cZ)
	a = m.M
	if c0 == -1 {
		c = g
		b = h
		goto a
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[353])))
	c3 = m.Env.PyObject_Hash(m, c2)
	a = m.M
	if c3 == -1 {
		c = g
		b = h
		goto a
	}
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[354])))
	c6 = m.Env.PyObject_Hash(m, c5)
	a = m.M
	if c6 == -1 {
		c = g
		b = h
		goto a
	}
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[355])))
	c9 = m.Env.PyObject_Hash(m, c8)
	a = m.M
	if c9 == -1 {
		c = g
		b = h
		goto a
	}
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[356])))
	dc = m.Env.PyObject_Hash(m, db)
	a = m.M
	if dc == -1 {
		c = g
		b = h
		goto a
	}
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[357])))
	df = m.Env.PyObject_Hash(m, de)
	a = m.M
	if df == -1 {
		c = g
		b = h
		goto a
	}
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[358])))
	di = m.Env.PyObject_Hash(m, dh)
	a = m.M
	if di == -1 {
		c = g
		b = h
		goto a
	}
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[359])))
	dl = m.Env.PyObject_Hash(m, dk)
	a = m.M
	if dl == -1 {
		c = g
		b = h
		goto a
	}
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[360])))
	if dn == 0 {
		goto U
	}
	ak = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[339])))
	dp = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[351])))
	dq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[349])))
	dr = m.Env.PyObject_SetAttr(m, do, dp, dq)
	a = m.M
	if dr < 0 {
		goto e
	}
U:
	al = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if al == 0 {
		goto e
	}
	ds = m.G1
	dt = m.Env.PyDict_GetItemString(m, al, ds+43367)
	a = m.M
	if dt != 0 {
		goto V
	}
	a8 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[339])))
	dv = m.Env.PyDict_SetItemString(m, al, a8+43367, du)
	a = m.M
	if dv < 0 {
		goto e
	}
V:
	a9 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[340])))
	P = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[358])))
	l = m.Env.PyImport_GetModule(m, P)
	a = m.M
	if l != 0 {
		goto W
	}
	ba = 0
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto X
	}
	bb = ba
Y:
	p = ba
	C = bb
h:
	bk = 1
	if C == bk {
		ao = p
		goto r
	}
	if C != -1 {
		goto Z
	}
	c = 1
	b = bk
	goto a
e:
	bG = 1
	c = bG
	b = bG
	goto a
i:
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if bE <= 1073741823 {
		goto aa
	}
	c = 1
	b = F
	goto a
g:
	c = ai
	b = 1
	goto a
s:
	bp = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[340])))
	dB = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[358])))
	dC = m.Env.PyDict_SetItem(m, dA, dB, v)
	a = m.M
	if 0 <= dC {
		goto ab
	}
	F = 1
	G = v
	goto i
r:
	if ao == 0 {
		goto e
	}
	v = ao
	goto s
Z:
	am = m.Env.PyFrozenDict_New(m, int32(0))
	a = m.M
	if p != 0 {
		an = p
		goto t
	}
	if am == 0 {
		an = p
		goto t
	}
	bo = 0
	dz = m.Env.PyImport_ImportModuleLevelObject(m, P, dw, am, bo, bo)
	a = m.M
	an = dz
t:
	Fn5367(m, am)
	a = m.M
	ao = an
	goto r
u:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		c = 1
		b = bc
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	bn = 1
	if bm != 0 {
		c = bn
		b = bn
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto e
W:
	bc = 1
	bd = m.Env.PyUnicode_FindChar(m, P, int32(46), int32(0), int32(2147483647), bc)
	a = m.M
	switch bd + 2 {
	case 0:
		goto u
	case 1:
		v = l
		goto s
	default:
	}
	be = 0
	B = m.Env.PyUnicode_Substring(m, P, be, bd)
	a = m.M
	if B == be {
		goto u
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto v
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	Q = m.Env.PyImport_GetModule(m, B)
	a = m.M
	if Q != 0 {
		R = 1
		goto ac
	}
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy != 0 {
		goto ad
	}
	bh = 0
ae:
	R = bh
ac:
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		p = Q
		C = R
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bj
	if bj != 0 {
		p = Q
		C = R
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	p = Q
	C = R
	goto h
X:
	bb = -1
	goto Y
ad:
	bh = -1
	goto ae
ab:
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto w
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	D = 1
	E = 3
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[358])))
	j = Fn5369(m, dE)
	a = m.M
	if j == 0 {
		c = D
		b = E
		goto a
	}
	dF = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[356])))
	dG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bt == 0 {
		goto af
	}
	dH = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, j, bs)
	a = m.M
	w = dH
ag:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if w == 0 {
		goto ah
	}
	if 1073741823 < S {
		goto x
	}
	bu = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = dK
	x = Fn5370(m, w, e+36)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	if x == 0 {
		c = D
		b = E
		goto a
	}
	bx = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[340])))
	dM = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[357])))
	dN = m.Env.PyDict_SetItem(m, dL, dM, x)
	a = m.M
	if 0 <= dN {
		goto ai
	}
	F = 3
	G = x
	goto i
af:
	dI = m.Env.PyObject_GetAttr(m, j, bs)
	a = m.M
	w = dI
	goto ag
ah:
	if 1073741823 < S {
		c = D
		b = E
		goto a
	}
	bD = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		c = D
		b = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = D
	b = E
	goto a
ai:
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		goto z
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		goto e
	}
	bA = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[340])))
	dP = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[353])))
	dQ = m.Env.PyDict_SetItem(m, dO, dP, y)
	a = m.M
	if !(0 <= dQ) {
		F = 1
		G = y
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		goto d
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	if bC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
aa:
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		c = 1
		b = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	c = 1
	b = F
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(H)+88))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = au
	if k == au {
		goto aj
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bM + 1
ak:
	i = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if i == 0 {
		goto A
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bN {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bN + 1
A:
	bO = m.G1
	av = m.Env.PyCode_NewEmpty(m, bO+2327, bO+43362, b)
	a = m.M
	if av != 0 {
		goto al
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto B
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto C
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bS
	if bS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if i == 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU == 0 {
		cs = i
		goto O
	}
	goto c
p:
	d2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bI = 0
	bJ = d2
	goto M
I:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY != 0 {
		goto d
	}
	dZ = m.G1
	d0 = m.G3
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	m.Env.PyErr_SetString(m, d1, dZ+43362)
	a = m.M
	goto d
j:
	W = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = k
	if W == 0 {
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bY {
		goto k
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bZ
	if bZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	if A == 0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	if z == 0 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b2 {
		goto m
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b3
	if b3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	d6 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[341])))
	if r != 0 {
		goto am
	}
	X = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if X == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(X))) = d
	b4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[341]))) = X
	*(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[342]))) = 274877906945
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 + 1
	f = d
	goto b
aj:
	bV = 0
	bW = m.G1
	bX = m.Env.PyCode_NewEmpty(m, bW+2327, bW+43362, b)
	a = m.M
	if bX == bV {
		goto c
	}
	z = bV
	d = bX
	A = au
	goto j
al:
	d4 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if d4 == i {
		z = i
		d = av
		A = q
		goto j
	}
	d5 = m.Env.PyException_SetTraceback(m, k, i)
	a = m.M
	z = i
	d = av
	A = q
	goto j
am:
	d7 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[342])))
	if n < 1 {
		goto D
	}
	b6 = n + -1
	d8 = *(*int32)(unsafe.Add(a, uint32(r+b6<<3)+4))
	if d8 < b {
		s = n
		goto n
	}
	if n == 1 {
		goto D
	}
	Y = 0
	aw = b6
an:
	K = int32(uint32(aw-Y)>>1) + Y
	ax = *(*int32)(unsafe.Add(a, uint32(r+K<<3)+4))
	if b < ax {
		ay = Y
		az = K
		goto ao
	}
	if b <= ax {
		L = K
		goto ap
	}
	ay = K + 1
	az = aw
ao:
	if ay < az {
		Y = ay
		aw = az
		goto an
	}
	b7 = K
	b8 = ax
aq:
	L = b7 + base.B2i32(b8 < b)
ap:
	if n <= L {
		s = L
		goto n
	}
	aA = r + L<<3
	ea = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if ea != b {
		s = L
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = d
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b9 + 1
ar:
	ca = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ca {
		f = d
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cb
	if cb != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	f = d
	goto b
n:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[361])))
	if n != ec {
		o = n
		Z = r
		goto as
	}
	cc = n + 64
	aC = m.Env.PyMem_Realloc(m, r, cc<<3)
	a = m.M
	if aC == 0 {
		f = d
		goto b
	}
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[361]))) = cc
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[341]))) = aC
	ed = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[342])))
	o = ed
	Z = aC
as:
	if o <= s {
		ck = o
		goto at
	}
	aE = (o - s) & 3
	if aE == 0 {
		aF = o
		goto au
	}
	aa = o<<3 + Z + -8
	cd = aE
av:
	eo = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(aa+8))) = eo
	ce = cd + -1
	if ce != 0 {
		aa = aa + -8
		cd = ce
		goto av
	}
	aF = o - aE
au:
	if 4294967292 < uint32(s-o) {
		goto aw
	}
	t = aF<<3 + Z + -32
	cf = aF
ax:
	cg = t + 24
	ep = *(*int64)(unsafe.Add(a, uint32(cg)))
	*(*int64)(unsafe.Add(a, uint32(t+32))) = ep
	ch = t + 16
	eq = *(*int64)(unsafe.Add(a, uint32(ch)))
	ci = t + 8
	er = *(*int64)(unsafe.Add(a, uint32(ci)))
	*(*int64)(unsafe.Add(a, uint32(ch))) = er
	*(*int64)(unsafe.Add(a, uint32(cg))) = eq
	es = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(ci))) = es
	cj = cf + -4
	if s < cj {
		t = t + -32
		cf = cj
		goto ax
	}
aw:
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[342])))
	ck = ef
at:
	eg = m.G1
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[342]))) = ck + 1
	cl = Z + s<<3
	*(*int32)(unsafe.Add(a, uint32(cl))) = d
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = b
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cm + 1
	f = d
	goto b
D:
	d9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b7 = 0
	b8 = d9
	goto aq
P:
	cv = 0
	goto Q
}
func Fn5957(m *base.Module) int32 {
	a := m.M
	var J, b, s, k, d, K, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, t, l, av, aw, ax, ay, u int32
	var e, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, v, f, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, w, g, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, x, h, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, y, c, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, z, n int32
	var de, df, dg, dh, A, i, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, B, j, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, ef, eg, eh, C, o, ei, ej, ek, el, D, E, F, q int32
	var G, r, H, I, p int32
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int64
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP int64
	J = m.G0
	b = J - 256
	m.G0 = b
	s = -1
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		p = s
		goto b
	}
	d = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	em = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = em
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	en = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = en
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[397])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[398])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[399])))
	eo = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[400])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eo
	t = Fn5982(m, b+88, b+96, au, at, as, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[401]))) = t
	if t == 0 {
		goto a
	}
	l = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	ep = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[402])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ep
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[399])))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[403])))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[404])))
	u = Fn5982(m, b+80, b+96, aw, ax, ay, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[405]))) = u
	if u == 0 {
		goto a
	}
	e = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	eq = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eq
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	er = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = er
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[406])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[398])))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[399])))
	es = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = es
	v = Fn5982(m, b+72, b+96, a4, a3, a2, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[408]))) = v
	if v == 0 {
		goto a
	}
	f = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	et = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = et
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	eu = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eu
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[409])))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[398])))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[399])))
	ev = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ev
	w = Fn5982(m, b+64, b+96, bA, bz, by, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[411]))) = w
	if w == 0 {
		goto a
	}
	g = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	ew = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ew
	bC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bC
	ex = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ex
	bD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bZ
	ey = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = base.I64_rotl(ey, int64(32))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[413])))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[398])))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[399])))
	ez = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ez
	x = Fn5982(m, b+56, b+96, b5, b4, b3, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[415]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b6
	eA = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eA
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b7
	eB = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eB
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[409])))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[398])))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[399])))
	eC = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[416])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eC
	y = Fn5982(m, b+48, b+96, cB, cA, cz, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[417]))) = y
	if y == 0 {
		goto a
	}
	c = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cC
	eD = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eD
	cD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cF
	eE = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eE
	cG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = da
	db = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[420])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[398])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[399])))
	eF = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eF
	z = Fn5982(m, b+40, b+96, dd, dc, db, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[422]))) = z
	if z == 0 {
		goto a
	}
	n = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = de
	eG = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eG
	df = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[399])))
	dg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[403])))
	dh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[404])))
	A = Fn5982(m, b+32, b+96, df, dg, dh, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[424]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = di
	eH = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eH
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dk
	eI = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = eI
	dl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dG
	eJ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = base.I64_rotl(eJ, int64(32))
	dH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[425])))
	dL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[398])))
	dM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[399])))
	eK = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[426])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eK
	B = Fn5982(m, b+24, b+96, dM, dL, dK, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[427]))) = B
	if B == 0 {
		goto a
	}
	j = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dN
	eL = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eL
	dO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dP
	eM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = eM
	dQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eb
	eN = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = base.I64_rotl(eN, int64(32))
	ec = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[425])))
	eg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[398])))
	eh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[399])))
	eO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eO
	C = Fn5982(m, b+16, b+96, eh, eg, ef, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[429]))) = C
	if C == 0 {
		goto a
	}
	o = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ei
	eP = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eP
	ej = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[399])))
	ek = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[431])))
	el = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[432])))
	D = Fn5982(m, b+8, b+96, ej, ek, el, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[433]))) = D
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		p = 0
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	q = 0
	if F == q {
		I = q
		goto c
	}
	p = q
b:
	m.G0 = b + 256
	return p
c:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = I
	goto b
a:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		p = s
		goto b
	}
	r = -1
	H = G + r
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		p = r
		goto b
	}
	I = r
	goto c
}
func Fn6912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, cf, b, S, T, U, ar, V, as, W, cg, ch, at, ci, E, au int32
	var c, cj, X, ck, Y, cl, cm, cn, co, F, cp, cq, cr, av, G, cs int32
	var ct, cu, aw, ax, ay, cv, g, cw, w, cx, cy, Z, cz, cA, cB, cC int32
	var az, h, cD, cE, cF, cG, cH, aa, aA, aB, aC, cI, x, cJ, cK, ab int32
	var cL, cM, cN, cO, aD, i, cP, cQ, cR, cS, cT, ac, aE, aF, aG, cU int32
	var y, cV, cW, ad, cX, cY, cZ, c0, aH, j, c1, c2, c3, c4, c5, ae int32
	var aI, aJ, aK, c6, aL, q, aM, aN, af, c7, c8, aO, c9, da, z, ag int32
	var aP, aQ, aR, aS, aT, aU, db, ah, dc, A, aV, aW, dd, de, df, aX int32
	var k, dg, dh, ai, aj, aY, aZ, a0, a1, u, B, a2, a3, a4, r, a5 int32
	var a6, a7, a8, di, a9, dj, ba, dk, dl, bb, bc, bd, e, ak, dm, dn int32
	var do, dp, dq, dr, ds, be, dt, bf, du, dv, bg, bh, bi, bj, dw, al int32
	var dx, C, bk, bl, dy, dz, dA, bm, l, dB, dC, am, an, bn, bo, bp int32
	var bq, br, n, f, bs, dD, s, bt, t, bu, bv, bw, bx, by, bz, dE int32
	var bA, dF, bB, dG, dH, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, o, p, bO, bP, ao, ap, d, bQ, v, H, bR, bS, I, bT, bU int32
	var J, bV, bW, K, bX, bY, L, bZ, b0, b1, b2, dI, dJ, dK, dL, dM int32
	var N, b3, b4, O, b5, b6, P, b7, b8, Q, b9, ca, R, cb, cc, cd int32
	var D int32
	var ce, dN, dO, dP int64
	_, _, _, _ = co, cr, cu, dM
	aq = 0
	cf = m.G0
	b = cf - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aq
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ce
	S = m.G1
	dN = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dP
	if l3 == aq {
		goto x
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto e
	}
	if T == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F + 29040
	cp = m.G16
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, F+106331, b+16)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if O == 0 {
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b5 {
		goto i
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b6
	if b6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if P == 0 {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b7 {
		goto j
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b8
	if b8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Q == 0 {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b9 {
		goto k
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ca
	if ca != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if R == 0 {
		goto l
	}
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cb {
		goto l
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cc
	if cc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	cd = m.G1
	Fn6255(m, cd+85612, 2424, cd+2714)
	a = m.M
	D = 0
g:
	m.G0 = b + 160
	return D
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if N == 0 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto f
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto f
m:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aw != 0 {
		goto Z
	}
	b1 = b + 96 | 8
aa:
	b2 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(b1)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b2 + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dJ
	dK = m.G16
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, b2+96443, b+48)
	a = m.M
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G + 29040
	cs = m.G16
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, G+106331, b+64)
	a = m.M
	goto e
x:
	if l2 != 2 {
		goto Y
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 86808
	cl = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, Y+96443, b)
	a = m.M
	goto e
y:
	W = 0
	cg = m.G1
	ch = Fn6687(m, l3, l1+l2<<2, b+96, W, b+128, l2, T, cg+86808, W)
	a = m.M
	if ch < W {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if at != 0 {
		c = at
		goto ab
	}
	ci = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[438])))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = E
	c = E
ab:
	if 2 <= uint32(l2) {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if cj == 0 {
		av = l2
		goto A
	}
	X = l2 + 1
	if X == 2 {
		goto m
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b+128+X<<2)))
	if ck != 0 {
		goto m
	}
	av = X
	goto A
z:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < as {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = V
	goto y
X:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ar + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = U
	goto z
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ax == 0 {
		b1 = b + 96 | 12
		goto aa
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ay {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
af:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cw = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[438])))
	cx = m.G5
	if w != cx {
		goto ag
	}
	cy = m.G5
	if c != cy {
		goto h
	}
b:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aU = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[439])))
	ah = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[440])))
	dc = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, db, ah, dc)
	a = m.M
	if A == 0 {
		goto ah
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		k = A
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aV + 1
	k = A
B:
	dg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dh = m.G32
	if dg == dh {
		goto ai
	}
	u = 0
	B = k
	a2 = b + 100
	a3 = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	a4 = 0
	r = Fn6235(m, B, a2, a3, a4)
	a = m.M
	if u == a4 {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto o
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	if a6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	if r != 0 {
		goto ak
	}
	d = 2436
a:
	bQ = m.G1
	Fn6255(m, bQ+85612, d, bQ+2714)
	a = m.M
	v = 0
D:
	H = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if H == 0 {
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bR {
		goto p
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bS
	if bS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if I == 0 {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bT {
		goto q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bU
	if bU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if J == 0 {
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bV {
		goto r
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bW
	if bW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if K == 0 {
		goto s
	}
	bX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bX {
		goto s
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bY
	if bY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	L = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if L == 0 {
		D = v
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bZ {
		D = v
		goto g
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b0
	if b0 != 0 {
		D = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	D = v
	goto g
t:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	d = ao
	goto a
d:
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		d = o
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		d = o
		goto a
	}
	ao = o
	ap = p
	goto t
al:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto E
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if aL == 0 {
		goto n
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c8
	aO = 2433
	c9 = m.G12
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	z = Fn6235(m, da, b+100, -2147483647, af)
	a = m.M
	if z == af {
		d = aO
		goto a
	}
	ag = 0
	Fn6291(m, z, ag, ag, ag)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		d = aO
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	aR = 2433
	if aQ == 0 {
		ao = aR
		ap = z
		goto t
	}
	d = aR
	goto a
c:
	o = q
	p = c
	goto d
F:
	if aC == 0 {
		goto b
	}
	cI = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[442])))
	cJ = m.G5
	if x != cJ {
		goto am
	}
	cK = m.G5
	if c == cK {
		goto b
	}
u:
	aD = 2432
	i = m.Env.PyObject_RichCompare(m, c, x, int32(3))
	a = m.M
	if i == 0 {
		q = aD
		goto c
	}
	cP = m.G26
	if i == cP {
		goto G
	}
	cQ = m.G14
	if i == cQ {
		goto G
	}
	cR = m.G5
	if i != cR {
		goto an
	}
G:
	cS = m.G26
	ac = base.B2i32(i == cS)
ao:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto H
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	if ac < 0 {
		q = aD
		goto c
	}
	aG = ac
ap:
	if aG == 0 {
		goto b
	}
	cU = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[443])))
	cV = m.G5
	if y != cV {
		goto aq
	}
	cW = m.G5
	if c == cW {
		goto b
	}
v:
	aH = 2432
	j = m.Env.PyObject_RichCompare(m, c, y, int32(3))
	a = m.M
	if j == 0 {
		q = aH
		goto c
	}
	c1 = m.G26
	if j == c1 {
		goto I
	}
	c2 = m.G14
	if j == c2 {
		goto I
	}
	c3 = m.G5
	if j != c3 {
		goto ar
	}
I:
	c4 = m.G26
	ae = base.B2i32(j == c4)
as:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto J
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	if ae < 0 {
		q = aH
		goto c
	}
	aK = ae
at:
	if aK == 0 {
		goto b
	}
	c6 = m.G5
	aL = Fn6788(m, c, c6)
	a = m.M
	if 0 <= aL {
		goto al
	}
	q = 2432
	goto c
h:
	az = 2432
	h = m.Env.PyObject_RichCompare(m, c, w, int32(3))
	a = m.M
	if h == 0 {
		q = az
		goto c
	}
	cD = m.G26
	if h == cD {
		goto K
	}
	cE = m.G14
	if h == cE {
		goto K
	}
	cF = m.G5
	if h != cF {
		goto au
	}
K:
	cG = m.G26
	aa = base.B2i32(h == cG)
av:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto L
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	if aa < 0 {
		q = az
		goto c
	}
	aC = aa
	goto F
ag:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = m.G25
	if Z == cz {
		goto h
	}
	cA = m.G27
	if Z != cA {
		goto aw
	}
	if c == w {
		goto b
	}
	goto h
aw:
	cB = m.G33
	if Z != cB {
		goto h
	}
	if c == w {
		goto b
	}
	cC = m.Env.PyUnicode_Equal(m, c, w)
	a = m.M
	aC = base.B2i32(cC == 0)
	goto F
au:
	cH = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aa = cH
	goto av
am:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = m.G25
	if ab == cL {
		goto u
	}
	cM = m.G27
	if ab != cM {
		goto ax
	}
	if c == x {
		goto b
	}
	goto u
ax:
	cN = m.G33
	if ab != cN {
		goto u
	}
	if c == x {
		goto b
	}
	cO = m.Env.PyUnicode_Equal(m, c, x)
	a = m.M
	aG = base.B2i32(cO == 0)
	goto ap
an:
	cT = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	ac = cT
	goto ao
aq:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cX = m.G25
	if ad == cX {
		goto v
	}
	cY = m.G27
	if ad != cY {
		goto ay
	}
	if c == y {
		goto b
	}
	goto v
ay:
	cZ = m.G33
	if ad != cZ {
		goto v
	}
	if c == y {
		goto b
	}
	c0 = m.Env.PyUnicode_Equal(m, c, y)
	a = m.M
	aK = base.B2i32(c0 == 0)
	goto at
ar:
	c5 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	ae = c5
	goto as
ah:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto M
	}
	dd = m.G20
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, aW, de)
	a = m.M
	if df != 0 {
		goto az
	}
	d = 2436
	goto a
M:
	aX = Fn6258(m, ah)
	a = m.M
	if aX != 0 {
		k = aX
		goto B
	}
	d = 2436
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
ai:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aY {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aY + 1
aA:
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aZ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aZ + 1
aB:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a0 {
		goto N
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	u = aj
	B = ai
	a2 = b + 96
	a3 = 2
	goto aj
ak:
	di = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[444])))
	dj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dj)+76))
	if ba == 0 {
		goto aC
	}
	dk = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, g, a9, r)
	a = m.M
	bb = dk
aD:
	if 0 <= bb {
		goto aE
	}
	o = 2436
	p = r
	goto d
aC:
	dl = m.Env.PyObject_SetAttr(m, g, a9, r)
	a = m.M
	bb = dl
	goto aD
aE:
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bc {
		goto O
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bd
	if bd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	e = m.Env.PySet_New(m, int32(0))
	a = m.M
	if e == 0 {
		d = 2437
		goto a
	}
	ak = 2437
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[445])))
	do = m.Env.PySet_Add(m, e, dn)
	a = m.M
	if do < 0 {
		o = ak
		p = e
		goto d
	}
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[446])))
	dr = m.Env.PySet_Add(m, e, dq)
	a = m.M
	if dr < 0 {
		o = ak
		p = e
		goto d
	}
	ds = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[447])))
	dt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dt)+76))
	if bf == 0 {
		goto aF
	}
	du = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, g, be, e)
	a = m.M
	bg = du
aG:
	if bg < 0 {
		o = ak
		p = e
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		goto P
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	bj = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[439])))
	al = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[448])))
	dx = *(*int32)(unsafe.Add(a, uint32(al)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dw, al, dx)
	a = m.M
	if C == 0 {
		goto aH
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		l = C
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bk + 1
	l = C
Q:
	dB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dC = m.G32
	if dB == dC {
		goto aI
	}
	br = b + 96 | 4
	n = l
	f = 0
	bs = -2147483648
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	dD = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[449])))
	if s == 0 {
		goto aK
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bt + 1
aL:
	t = m.Env.PyObject_Vectorcall(m, n, br, bs, s)
	a = m.M
	if f == 0 {
		goto w
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto w
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		goto R
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto S
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	if t != 0 {
		goto aM
	}
	d = 2438
	goto a
aF:
	dv = m.Env.PyObject_SetAttr(m, g, be, e)
	a = m.M
	bg = dv
	goto aG
aH:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto T
	}
	dy = m.G20
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bl, dz)
	a = m.M
	if dA != 0 {
		goto aN
	}
	d = 2438
	goto a
T:
	bm = Fn6258(m, al)
	a = m.M
	if bm != 0 {
		l = bm
		goto Q
	}
	d = 2438
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aI:
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bn {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bn + 1
aO:
	bo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bo {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bo + 1
aP:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto U
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	br = b + 96
	n = am
	f = an
	bs = 1
	goto aJ
aK:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto V
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	bK = 2438
	if f == 0 {
		d = bK
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		d = bK
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	bN = 2438
	if bM != 0 {
		d = bN
		goto a
	}
	ao = bN
	ap = f
	goto t
aM:
	dE = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[450])))
	dF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dF)+76))
	if bB == 0 {
		goto aQ
	}
	dG = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, g, bA, t)
	a = m.M
	bC = dG
aR:
	if 0 <= bC {
		goto aS
	}
	o = 2438
	p = t
	goto d
aQ:
	dH = m.Env.PyObject_SetAttr(m, g, bA, t)
	a = m.M
	bC = dH
	goto aR
aS:
	bD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bD {
		goto W
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bE
	if bE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	bF = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < bG {
		v = bF
		goto D
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG + 1
	v = bH
	goto D
}
func Fn6945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c8, b, aX, c9, ab, aY, aA, aZ, aB, a0, aC, da, db, aD, a1, aE int32
	var a2, ac, dc, dd, de, aF, df, dg, a3, aG, aH, a4, dh, a5, a6, aI int32
	var A, B, di, dj, dk, dl, a7, a8, a9, dm, dn, aJ, do, G, ba, bb int32
	var dp, dq, dr, bc, f, ds, dt, aK, aL, bd, be, bf, bg, bh, H, C int32
	var bi, bj, d, bk, bl, bm, bn, bo, du, aM, dv, I, bp, bq, dw, dx int32
	var dy, br, p, bs, bt, bu, dz, bv, dA, bw, dB, dC, D, bx, by, bz int32
	var dD, dE, bA, c, bB, bC, bD, dF, dG, bE, bF, ad, bG, dH, aN, ae int32
	var bH, dI, aO, af, bI, dJ, bJ, aP, bK, bL, J, dK, dL, dM, dN, aQ int32
	var bM, bN, bO, dO, dP, dQ, ag, bP, ah, bQ, ai, bR, aR, bS, bT, bU int32
	var bV, aS, bW, K, L, N, O, bX, bY, e, bZ, b0, dR, dS, P, j int32
	var aT, dT, b1, q, dU, E, dV, Q, dW, dX, b2, b3, b4, b5, b6, b7 int32
	var b8, g, r, h, F, b9, ca, aj, cb, cc, cd, dY, aU, dZ, R, ce int32
	var cf, d0, d1, d2, cg, i, d3, ch, d4, ci, d5, d6, S, cj, ck, aV int32
	var ak, k, l, n, cl, cm, cn, co, aW, T, U, al, am, cp, cq, d7 int32
	var d8, d9, ea, eb, V, cr, an, cs, ct, cu, cv, W, X, Y, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, s, t, u, ao, ap, aq, cG, cH int32
	var ar, v, cI, cJ, cK, as, at, au, cL, cM, cN, cO, cP, cQ, w, x int32
	var y, z, cR, cS, cT, cU, cV, cW, cX, cY, o, av, cZ, c0, aw, c1 int32
	var c2, Z, ax, ec, ed, ee, ay, c3, c4, az, c5, c6, c7, aa int32
	var ef int64
	_, _, _, _, _ = de, dN, dQ, eb, ee
	c8 = m.G0
	b = c8 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aX = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c9
	ef = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ef
	if l3 == 0 {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto d
	}
	if ab == 0 {
		goto v
	}
	aY = l1 + l2<<2
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto w
	case 2:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 27278
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 29040
	dc = m.G16
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, ac+106331, b+48)
	a = m.M
e:
	az = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if az == 0 {
		goto l
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c5 {
		goto l
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c6
	if c6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
l:
	c7 = m.G1
	Fn6255(m, c7+27094, 3305, c7+2714)
	a = m.M
	aa = 0
f:
	m.G0 = b + 128
	return aa
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ay == 0 {
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c3 {
		goto e
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c4
	if c4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax + 27278
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax + 29040
	ec = m.G16
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, ax+106331, b+80)
	a = m.M
	goto d
ab:
	Z = A + 2
	goto a
ac:
	Z = A + 3
	goto a
g:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dn = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[439])))
	aJ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[453])))
	do = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dn, aJ, do)
	a = m.M
	if G == 0 {
		goto ad
	}
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ba {
		f = G
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ba + 1
	f = G
x:
	ds = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dt = m.G32
	if ds == dt {
		goto ae
	}
	bh = b + 108
	H = f
	C = 0
	bi = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	bj = 0
	d = Fn6235(m, H, bh, bi, bj)
	a = m.M
	if C == bj {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	if d == 0 {
		goto n
	}
	bo = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[439])))
	aM = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[454])))
	dv = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, du, aM, dv)
	a = m.M
	if I == 0 {
		goto ag
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		p = I
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bp + 1
	p = I
z:
	bs = m.Env.PyObject_IsInstance(m, d, p)
	a = m.M
	if bs != -1 {
		goto ah
	}
	k = 3308
	l = p
	n = 0
b:
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	if cl <= 1073741823 {
		goto ai
	}
	s = k
	t = n
	u = 0
c:
	if t == 0 {
		ar = s
		v = u
		goto o
	}
	ao = s
	ap = t
	aq = u
aj:
	cG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cG {
		ar = ao
		v = aq
		goto o
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cH
	if cH != 0 {
		ar = ao
		v = aq
		goto o
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ar = ao
	v = aq
o:
	if v == 0 {
		goto p
	}
	cI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cI {
		goto p
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cJ
	if cJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	cK = m.G1
	Fn6255(m, cK+27094, ar, cK+2714)
	a = m.M
	as = 0
	w = as
	x = as
	y = as
	z = as
q:
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		goto A
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cS
	if cS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if w == 0 {
		goto r
	}
	cT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cT {
		goto r
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cU
	if cU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if y == 0 {
		goto s
	}
	cV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cV {
		goto s
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cW
	if cW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if z == 0 {
		o = x
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cX {
		o = x
		goto h
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cY
	if cY != 0 {
		o = x
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	o = x
h:
	av = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if av == 0 {
		goto t
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cZ {
		goto t
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c0
	if c0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
t:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aw == 0 {
		aa = o
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c1 {
		aa = o
		goto f
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c2
	if c2 != 0 {
		aa = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aa = o
	goto f
B:
	a3 = (2 - l2) & 3
	if a3 == 0 {
		aI = l2
		goto ak
	}
	aG = l2
	aH = b + 120 + l2<<2
	a4 = a3
al:
	dh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dh == 0 {
		Z = aG
		goto a
	}
	a5 = aG + 1
	a6 = a4 + -1
	if a6 != 0 {
		aG = a5
		aH = aH + 4
		a4 = a6
		goto al
	}
	aI = a5
ak:
	if uint32(l2+1) < 3 {
		goto g
	}
	A = aI
	B = b + 120 + aI<<2
am:
	di = *(*int32)(unsafe.Add(a, uint32(B)))
	if di == 0 {
		Z = A
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dj != 0 {
		goto an
	}
	Z = A + 1
	goto a
Y:
	aF = 0
	df = m.G1
	dg = Fn6687(m, l3, aY, b+104, aF, b+120, l2, ab, df+27278, aF)
	a = m.M
	if dg < aF {
		goto d
	}
	goto B
v:
	if l2 != 2 {
		goto aa
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a1 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a2 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a2 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	goto g
w:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a0 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = 0
	da = m.G1
	db = Fn6687(m, l3, aY, b+104, aC, b+120, l2, ab, da+27278, aC)
	a = m.M
	if db < aC {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto B
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aZ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aZ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	goto w
an:
	dk = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if dk == 0 {
		goto ab
	}
	dl = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dl == 0 {
		goto ac
	}
	a7 = A + 4
	if a7 != 2 {
		A = a7
		B = B + 16
		goto am
	}
	goto g
C:
	cQ = m.G1
	Fn6255(m, cQ+27094, cN, cQ+2714)
	a = m.M
	w = cM
	x = 0
	y = cO
	z = cP
	goto q
i:
	cL = 0
	cM = cL
	cN = at
	cO = cL
	cP = au
	goto C
D:
	at = 3308
	au = 0
	goto i
E:
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	s = cC
	t = cE
	u = cF
	goto c
F:
	if j == 0 {
		goto u
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cw {
		goto u
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cx
	if cx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	cy = 3311
	if W == 0 {
		s = cy
		t = X
		u = Y
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cz {
		s = cy
		t = X
		u = Y
		goto c
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cA
	cB = 3311
	if cA != 0 {
		s = cB
		t = X
		u = Y
		goto c
	}
	cC = cB
	cD = W
	cE = X
	cF = Y
	goto E
G:
	cu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cu {
		goto H
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cv
	if cv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
H:
	W = cr
	X = cs
	Y = ct
	goto F
j:
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto I
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	if cq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	d7 = Fn6738(m)
	a = m.M
	if d7 != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	d8 = m.G1
	d9 = m.G34
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, d8+55460, b+32)
	a = m.M
as:
	V = 0
	if U == V {
		W = T
		X = V
		Y = V
		goto F
	}
	cr = T
	an = U
	cs = V
	ct = V
	goto G
J:
	at = 3313
	au = 0
	goto i
at:
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = S
	aW = 0
	w = aW
	x = ak
	y = aW
	z = aW
	goto q
n:
	co = m.G1
	Fn6255(m, co+27094, 3306, co+2714)
	a = m.M
	o = 0
	goto h
ad:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto au
	}
	dp = m.G20
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bb, dq)
	a = m.M
	if dr == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	bc = Fn6258(m, aJ)
	a = m.M
	if bc == 0 {
		goto n
	}
	f = bc
	goto x
ae:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bd {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bd + 1
av:
	be = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < be {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = be + 1
aw:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	bh = b + 104
	H = aK
	C = aL
	bi = 2
	goto af
ag:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto ax
	}
	dw = m.G20
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bq, dx)
	a = m.M
	if dy == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	br = Fn6258(m, aM)
	a = m.M
	if br == 0 {
		goto D
	}
	p = br
	goto z
ah:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto L
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	if bs == 0 {
		goto M
	}
	dz = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[455])))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bw == 0 {
		goto ay
	}
	dB = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, d, bv)
	a = m.M
	D = dB
az:
	if D != 0 {
		goto aA
	}
	at = 3309
	au = 0
	goto i
M:
	cd = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[439])))
	aU = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[456])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dY, aU, dZ)
	a = m.M
	if R == 0 {
		goto aB
	}
	ce = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ce {
		i = R
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ce + 1
	i = R
N:
	d3 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[457])))
	d4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if ci == 0 {
		goto aC
	}
	d5 = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, i, ch)
	a = m.M
	S = d5
aD:
	if S != 0 {
		goto aE
	}
	k = 3313
	l = i
	n = 0
	goto b
ay:
	dC = m.Env.PyObject_GetAttr(m, d, bv)
	a = m.M
	D = dC
	goto az
aA:
	bx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bx {
		goto O
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = by
	if by != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	if D != dm {
		goto M
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	bA = 0
	c = m.Env.PyObject_VectorcallMethod(m, dE, b+104, int32(-2147483646), bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto P
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	if c == 0 {
		at = 3311
		au = bA
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = m.G13
	if bD == dF {
		goto aG
	}
	dG = m.G11
	if bD != dG {
		goto aH
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bE != 4 {
		J = bE
		goto Q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bG {
		aN = bF
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bG + 1
	dH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = dH
aI:
	ae = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bH {
		aO = aN
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bH + 1
	dI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = dI
aJ:
	af = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bI {
		bJ = aO
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bI + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bJ = dJ
aK:
	aP = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if bK <= 1073741823 {
		bT = ad
		bU = af
		bV = ae
		aS = aP
		bW = bK
		goto R
	}
	K = ad
	L = af
	N = ae
	O = aP
S:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		g = K
		r = L
		h = N
		F = O
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	if bY == 0 {
		b4 = K
		b5 = c
		b6 = L
		b7 = N
		b8 = O
		goto T
	}
	g = K
	r = L
	h = N
	F = O
k:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	aj = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aj != 0 {
		goto aL
	}
	cM = g
	cN = 3312
	cO = h
	cP = F
	goto C
T:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	g = b4
	r = b6
	h = b7
	F = b8
	goto k
aM:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto V
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(dS)+112))
	j = m.T0[P].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j != 0 {
		goto aN
	}
	aT = 0
	T = aT
	U = aT
	al = dR + 29040
	am = aT
	goto j
W:
	k = 3311
	l = c
	n = 0
	goto b
aH:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto aM
	}
	goto W
R:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bW + 1
	K = bT
	L = bU
	N = bV
	O = aS
	goto S
aO:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bP {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bP + 1
aP:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bQ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bQ + 1
aQ:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bR {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bR + 1
aR:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741824 <= bS {
		K = ag
		L = ai
		N = ah
		O = aR
		goto S
	}
	bT = ag
	bU = ai
	bV = ah
	aS = aR
	bW = bS
	goto R
Q:
	if J < 5 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	dK = m.G1
	dL = m.G34
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, dK+106415, b)
	a = m.M
	goto W
aG:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bL == 4 {
		goto aO
	}
	J = bL
	goto Q
aS:
	aQ = 0
	bM = 3311
	if J < aQ {
		k = bM
		l = c
		n = aQ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	bN = m.G1
	if J == 1 {
		goto aT
	}
	bO = 29040
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bN + bO
	dO = m.G34
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, bN+55460, b+16)
	a = m.M
	k = bM
	l = c
	n = aQ
	goto b
aT:
	bO = 106951
	goto aU
aN:
	dT = m.G1
	b1 = 0
	q = m.T0[P].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if q == 0 {
		T = b1
		U = 0
		al = dT + 106951
		am = 1
		goto j
	}
	dU = m.G1
	E = m.T0[P].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if E == 0 {
		T = b1
		U = q
		al = dU + 29040
		am = 2
		goto j
	}
	dV = m.G1
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if Q == 0 {
		T = E
		U = q
		al = dV + 29040
		am = 3
		goto j
	}
	dW = m.T0[P].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	dX = Fn6741(m, dW, 4)
	a = m.M
	if !(0 <= dX) {
		cr = E
		an = q
		cs = Q
		ct = e
		goto G
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		g = j
		r = E
		h = q
		F = Q
		goto k
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		g = j
		r = E
		h = q
		F = Q
		goto k
	}
	b4 = j
	b5 = e
	b6 = E
	b7 = q
	b8 = Q
	goto T
aL:
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cb {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cb + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = g
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cc {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cc + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = h
	w = g
	x = aj
	y = h
	z = F
	goto q
aB:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto aX
	}
	d0 = m.G20
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, cf, d1)
	a = m.M
	if d2 == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	cg = Fn6258(m, aU)
	a = m.M
	if cg == 0 {
		goto J
	}
	i = cg
	goto N
aC:
	d6 = m.Env.PyObject_GetAttr(m, i, ch)
	a = m.M
	S = d6
	goto aD
aE:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV == 0 {
		ao = 3313
		ap = S
		aq = 0
		goto aj
	}
	ak = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ak != 0 {
		goto at
	}
	k = 3313
	l = aV
	n = S
	goto b
ai:
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	cn = 0
	if cm != 0 {
		s = k
		t = n
		u = cn
		goto c
	}
	cC = k
	cD = l
	cE = n
	cF = cn
	goto E
}
func Fn6960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, cw, b, Z, aa, ab, au, ac, av, ad, aw, ae, ax, af, cx, cy int32
	var ay, cz, az, cA, aA, x, aB, cB, aC, cC, aD, y, cD, ag, cE, ah int32
	var cF, F, aE, ai, aj, aF, ak, aG, al, aH, cG, aI, cH, aJ, aK, cI int32
	var aL, cJ, aM, z, cK, aN, aO, cL, cM, cN, A, i, cO, aP, cP, cQ int32
	var c, cR, aQ, cS, cT, f, aR, aS, cU, cV, g, aT, am, aU, aV, aW int32
	var cW, cX, cY, cZ, aX, aY, aZ, a0, a1, c0, c1, a2, G, a3, a4, a5 int32
	var a6, a7, c2, an, c3, B, a8, a9, c4, c5, c6, ba, e, c7, bb, c8 int32
	var bc, c9, da, k, bd, ao, be, l, bf, bg, db, bh, dc, bi, dd, de int32
	var n, bj, df, dg, ap, aq, bk, bl, bm, bn, bo, t, o, bp, dh, p int32
	var bq, h, br, bs, bt, bu, bv, bw, bx, by, bz, bA, di, bB, dj, bC int32
	var dk, dl, d, dm, dn, bD, H, bE, do, dp, dq, bF, I, bG, bH, dr int32
	var ar, bI, bJ, J, bK, q, K, u, r, s, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, ds, dt, L, bY, bZ, b0, b1, b2, b3 int32
	var b4, C, D, b5, as, v, w, b6, b7, b8, b9, j, N, ca, cb, O int32
	var cc, cd, P, ce, cf, Q, cg, ch, R, ci, cj, at, S, du, dv, dw int32
	var T, ck, cl, U, cm, cn, V, co, cp, W, cq, cr, X, cs, ct, cu int32
	var E int32
	var cv, dx, dy, dz int64
	_, _, _ = cK, cN, dw
	Y = 0
	cw = m.G0
	b = cw - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cv
	Z = m.G1
	dx = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dz
	if l3 == Y {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto h
	}
	if aa == 0 {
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
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 61386
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 29040
	cK = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto aa
	}
	aN = z + 7696
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	if l2 < 3 {
		goto ac
	}
	aO = 4
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	cL = m.G16
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, z+106331, b)
	a = m.M
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U == 0 {
		goto i
	}
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cm {
		goto i
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cn
	if cn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		goto j
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cp
	if cp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cq {
		goto k
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cr
	if cr != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X == 0 {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cs {
		goto l
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ct
	if ct != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	cu = m.G1
	Fn6255(m, cu+61307, 3603, cu+2714)
	a = m.M
	E = 0
d:
	m.G0 = b + 128
	return E
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ck {
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cl
	if cl != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 61386
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 29040
	du = m.G16
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, S+106331, b+32)
	a = m.M
	goto h
a:
	cO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[462])))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if aQ == 0 {
		goto ae
	}
	cS = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	f = cS
af:
	if f == 0 {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aR + 1
ag:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	g = m.Env.PyObject_VectorcallMethod(m, cV, b+96, int32(-2147483647), aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto n
	}
	am = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		aV = am
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU
ah:
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if g == 0 {
		goto D
	}
	cW = m.G26
	if i == cW {
		goto E
	}
	cX = m.G14
	if i == cX {
		goto E
	}
	cY = m.G5
	if i != cY {
		goto ai
	}
E:
	cZ = m.G26
	a0 = base.B2i32(i == cZ)
aj:
	if a0 == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	a2 = 0
	G = m.Env.PyObject_VectorcallMethod(m, c1, b+96, int32(-2147483646), a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	if G != 0 {
		goto al
	}
	C = 3613
	D = a2
f:
	b5 = m.G1
	Fn6255(m, b5+61307, C, b5+2714)
	a = m.M
	as = D
G:
	v = 0
	w = as
H:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto I
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if w == 0 {
		j = v
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b8 {
		j = v
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b9
	if b9 != 0 {
		j = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = v
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto o
	}
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ca {
		goto o
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cb
	if cb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto p
	}
	cc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cc {
		goto p
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cd
	if cd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto q
	}
	ce = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ce {
		goto q
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cf
	if cf != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		goto r
	}
	cg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cg {
		goto r
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ch
	if ch != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == 0 {
		E = j
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ci {
		E = j
		goto d
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cj
	if cj != 0 {
		E = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	E = j
	goto d
y:
	switch l2 + -3 {
	case 0:
		ai = Y
		goto J
	case 1:
		goto am
	default:
		goto Z
	}
z:
	af = 0
	cx = m.G1
	cy = Fn6687(m, l3, l1+l2<<2, b+96, af, b+64, l2, aa, cx+61386, af)
	a = m.M
	if cy < af {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay != 0 {
		x = ay
		goto an
	}
	cz = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < az {
		goto ao
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = az + 1
ao:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	x = aA
an:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aB != 0 {
		y = aB
		goto ap
	}
	cB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aC {
		goto aq
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aC + 1
aq:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	y = aD
ap:
	if 2 < uint32(l2) {
		A = x
		i = y
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cD != 0 {
		goto ar
	}
	at = l2
	goto m
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	goto z
B:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aw {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aw + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	goto A
C:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < av {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = av + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	goto B
Y:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < au {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = au + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	goto C
ar:
	ag = l2 + 1
	if ag == 3 {
		A = x
		i = y
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b+64+ag<<2)))
	if cE == 0 {
		at = ag
		goto m
	}
	ah = l2 + 2
	if ah == 3 {
		A = x
		i = y
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b+64+ah<<2)))
	if cF == 0 {
		at = ah
		goto m
	}
	A = x
	i = y
	goto a
J:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aG {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aG + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aH {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aH + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	if ai != 0 {
		aK = ai
		goto az
	}
	cG = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aI {
		goto aA
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aI + 1
aA:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	aK = aJ
az:
	cI = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < aL {
		goto aB
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aL + 1
aB:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	A = aK
	i = aM
	goto a
am:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aE {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aE + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	ai = F
	goto J
aa:
	aN = z + 8377
	goto ab
ac:
	aO = 3
	goto ad
ae:
	cT = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	f = cT
	goto af
D:
	aZ = m.G1
	Fn6255(m, aZ+61307, 3611, aZ+2714)
	a = m.M
	j = 0
	goto g
ai:
	aX = 0
	aY = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aX <= aY {
		a0 = aY
		goto aj
	}
	C = 3612
	D = aX
	goto f
e:
	a7 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[439])))
	an = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[465])))
	c3 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, c2, an, c3)
	a = m.M
	if B == 0 {
		goto aD
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		e = B
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a8 + 1
	e = B
K:
	c7 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[466])))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if bc == 0 {
		goto aE
	}
	c9 = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	k = c9
aF:
	bd = 3616
	if k != 0 {
		goto aG
	}
	ao = 0
	q = ao
	K = bd
	u = e
	r = ao
	s = ao
s:
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	if s == 0 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if q == 0 {
		goto u
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto u
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if r == 0 {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bR {
		goto v
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	bT = m.G1
	Fn6255(m, bT+61307, K, bT+2714)
	a = m.M
	as = 0
	goto G
al:
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto e
M:
	C = 3615
	D = 0
	goto f
aD:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto aH
	}
	c4 = m.G20
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, a9, c5)
	a = m.M
	if c6 == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	ba = Fn6258(m, an)
	a = m.M
	if ba == 0 {
		goto M
	}
	e = ba
	goto K
aE:
	da = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	k = da
	goto aF
b:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
aI:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bX
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	L = m.Env.PyObject_VectorcallMethod(m, dt, b+96, int32(-2147483647), bX)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	if L != 0 {
		goto aJ
	}
	C = 3623
	D = h
	goto f
aG:
	be = 0
	l = Fn6818(m, k, cQ, be)
	a = m.M
	if l == 0 {
		q = k
		K = bd
		u = e
		r = 0
		s = be
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto P
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	db = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[468])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bi == 0 {
		goto aK
	}
	dd = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, c, bh)
	a = m.M
	n = dd
aL:
	if n != 0 {
		goto aM
	}
	bj = 0
	q = bj
	K = 3620
	u = e
	r = l
	s = bj
	goto s
aK:
	de = m.Env.PyObject_GetAttr(m, c, bh)
	a = m.M
	n = de
	goto aL
aM:
	df = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dg = m.G32
	if df == dg {
		goto aN
	}
	bo = b + 96 | 4
	t = e
	o = 0
	bp = -2147483647
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	dh = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[469])))
	if p == 0 {
		goto aP
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bq + 1
aQ:
	h = m.Env.PyObject_Vectorcall(m, t, bo, bp, p)
	a = m.M
	if o == 0 {
		goto w
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto w
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bt {
		goto Q
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bu
	if bu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto R
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bx {
		goto S
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bz {
		goto T
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bA
	if bA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	if h != 0 {
		goto aR
	}
	J = 3615
x:
	bK = m.G1
	Fn6255(m, bK+61307, J, bK+2714)
	a = m.M
	as = h
	goto G
aN:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bk {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bk + 1
aS:
	bl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bl {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bl + 1
aT:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto U
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	bo = b + 96
	t = ap
	o = aq
	bp = 2
	goto aO
aP:
	q = n
	K = 3615
	u = t
	r = l
	s = o
	goto s
aR:
	di = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[470])))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bC == 0 {
		goto aU
	}
	dk = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, c, bB)
	a = m.M
	d = dk
aV:
	if d != 0 {
		goto aW
	}
	C = 3622
	D = h
	goto f
aU:
	dl = m.Env.PyObject_GetAttr(m, c, bB)
	a = m.M
	d = dl
	goto aV
aW:
	dm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dn = m.G11
	if dm != dn {
		goto aX
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bD <= H {
		goto V
	}
	if H <= bD>>1 {
		goto V
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bE + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H + 1
	do = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(do+H<<2))) = h
	goto b
W:
	ar = 3622
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		J = ar
		goto x
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		J = ar
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	J = ar
	goto x
V:
	dr = m.Env.PyList_Append(m, d, h)
	a = m.M
	if 0 <= dr {
		goto b
	}
	goto W
aX:
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	bF = 0
	I = m.Env.PyObject_VectorcallMethod(m, dq, b+96, int32(-2147483646), bF)
	a = m.M
	if I == bF {
		goto W
	}
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bG {
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bH
	if bH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto b
aJ:
	b0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b0 {
		goto X
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b1
	if b1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	b2 = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < b3 {
		v = b2
		w = h
		goto H
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = b3 + 1
	v = b4
	w = h
	goto H
}
func Fn10258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cG
	dM = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[476])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 29040
	c3 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto V
	}
	a6 = s + 7696
W:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	if l2 < 2 {
		goto X
	}
	a7 = 3
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	c4 = m.G16
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, s+106331, b)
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
	Fn10013(m, cE+85035, 1521, cE+1036)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 29040
	dJ = m.G16
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ad+106331, b+32)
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
	c8 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[478])))
	aw = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[479])))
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
	R = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[480])))
	ax = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[481])))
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
	j = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[482])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[483])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[478])))
	ay = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[484])))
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
	bC = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[485])))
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
	dy = m.G32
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
	U = Fn9997(m, v, bI, bJ, bK)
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
	Fn10013(m, b4+85035, p, b4+1036)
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
	cI = Fn10114(m, l3, l1+l2<<2, b+64, ar, b+112, l2, an, cH+86808, ar)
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
	D = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[477])))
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
	J = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[477])))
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
	a6 = s + 8377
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
	da = m.G20
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bb, db)
	a = m.M
	if dc == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bc = Fn10016(m, aw)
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
	bT = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[486])))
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
	do = m.G20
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
	bw = Fn10016(m, ay)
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
func Fn10442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, dl, b, dm, av, aw, a5, dn, do, A, ah, dp, dq, dr, ai, a6 int32
	var g, a7, i, a8, aj, ds, dt, du, a9, ba, bb, bc, dv, dw, H, bd int32
	var be, bf, ak, c, ax, bg, bh, bi, dx, Y, ay, bj, bk, dy, bl, al int32
	var j, k, az, bm, dz, d, bn, bo, dA, dB, bp, bq, am, br, dC, bs int32
	var aA, bt, bu, Z, dD, dE, dF, dG, aB, bv, bw, bx, dH, dI, dJ, an int32
	var by, aC, bz, bA, aD, bB, aa, ab, bC, bD, e, bE, bF, dK, aE, B int32
	var ac, dL, dM, bG, bH, bI, bJ, bK, h, n, bL, bM, bN, bO, dN, bP int32
	var aF, ao, dO, dP, dQ, bQ, r, dR, bR, dS, bS, dT, dU, C, I, bT int32
	var bU, dV, dW, dX, l, bV, bW, bX, dY, dZ, bY, d0, d1, bZ, b0, b1 int32
	var b2, b3, o, b4, b5, b6, b7, b8, ap, b9, d2, d3, ca, cb, cc, d4 int32
	var d5, aG, s, t, cd, d6, ce, d7, cf, d8, d9, p, ea, cg, eb, ch int32
	var ec, ed, D, ci, cj, ee, ck, aq, ef, eg, eh, cl, f, cm, cn, co int32
	var ei, aH, ej, ad, cp, cq, ek, el, em, cr, E, aI, aJ, J, cs, ct int32
	var en, cu, ar, eo, ep, eq, cv, u, cw, cx, aK, er, es, et, cy, eu int32
	var ev, cz, cA, cB, cC, cD, as, cE, cF, cG, cH, aL, cI, aM, aN, aO int32
	var aP, aQ, aR, aS, cJ, aT, aU, aV, aW, aX, aY, aZ, cK, cL, cM, ew int32
	var cN, cO, ex, ey, ez, K, F, L, N, O, cP, cQ, ae, P, Q, G int32
	var R, S, T, U, V, cR, cS, at, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var W, X, a0, a1, a2, a3, c1, c2, c3, c4, c5, c6, c7, c8, c9, v int32
	var w, x, y, da, db, dc, dd, de, df, dg, dh, z, q, au, di, dj int32
	var dk, af, ag int32
	var eA int64
	_, _, _, _, _ = dr, du, dG, dJ, ez
	a4 = 0
	dl = m.G0
	b = dl - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	dm = m.G1
	eA = *(*int64)(unsafe.Add(a, uint32(dm)+uint32(_consts[487])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eA
	if l3 == a4 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto a
	}
	if av == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 90286
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj + 106951
	ds = m.G16
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, aj+106331, b+48)
	a = m.M
a:
	dk = m.G1
	Fn10294(m, dk+90139, 545, dk+2132)
	a = m.M
	af = 0
	ag = b
c:
	m.G0 = ag + 144
	return af
b:
	au = *(*int32)(unsafe.Add(a, uint32(q)+108))
	if au == 0 {
		af = z
		ag = q
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < di {
		af = z
		ag = q
		goto c
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dj
	if dj != 0 {
		af = z
		ag = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	af = z
	ag = q
	goto c
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bb + 1
ac:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	H = m.Env.PyObject_VectorcallMethod(m, dw, b+112, int32(-2147483647), bc)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if H != 0 {
		goto ad
	}
	bf = m.G1
	Fn10294(m, bf+90139, 547, bf+2132)
	a = m.M
	ak = 0
	v = ak
	w = ak
	x = ak
	y = ak
d:
	da = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < da {
		goto v
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = db
	if db != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if y == 0 {
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dc {
		goto h
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dd
	if dd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	if x == 0 {
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < de {
		goto i
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = df
	if df != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	if w == 0 {
		z = v
		q = b
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dg {
		z = v
		q = b
		goto b
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dh
	if dh != 0 {
		z = v
		q = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	z = v
	q = b
	goto b
ae:
	if A == 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto a
j:
	a7 = 0
	i = m.Env.PyList_New(m, a7)
	a = m.M
	if i != 0 {
		goto ab
	}
	a8 = m.G1
	Fn10294(m, a8+90139, 546, a8+2132)
	a = m.M
	z = a7
	q = b
	goto b
s:
	if l2 != 1 {
		goto aa
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a6 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a6 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	g = ai
	goto j
t:
	dn = m.G1
	do = Fn10386(m, l3, l1+l2<<2, b+112, b+108, l2, av, dn+90286)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if do < 0 {
		goto ae
	}
	if l2 != 0 {
		g = A
		goto j
	}
	if A != 0 {
		g = A
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah + 90286
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah + 106951
	dp = m.G16
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, ah+106331, b+80)
	a = m.M
	goto a
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a5 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	goto t
ad:
	c = m.Env.PySequence_List(m, H)
	a = m.M
	if c != 0 {
		goto ah
	}
	ax = 0
	K = ax
	F = H
	L = 547
	N = ax
	O = ax
e:
	cP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	ae = 0
	if c == ae {
		W = K
		X = ae
		a0 = ae
		a1 = L
		a2 = N
		a3 = O
		goto x
	}
	P = ae
	Q = K
	G = c
	R = c
	S = L
	T = N
	U = O
	V = ae
f:
	cR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cR {
		goto y
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cS
	if cS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	if P == 0 {
		W = Q
		X = V
		a0 = R
		a1 = S
		a2 = T
		a3 = U
		goto x
	}
	at = P
	cT = Q
	cU = R
	cV = S
	cW = T
	cX = U
	cY = V
ai:
	cZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cZ {
		goto z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c0
	if c0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
z:
	W = cT
	X = cY
	a0 = cU
	a1 = cV
	a2 = cW
	a3 = cX
x:
	if W == 0 {
		goto k
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c1 {
		goto k
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c2
	if c2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	if X == 0 {
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c3 {
		goto l
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c4
	if c4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	c5 = a3
	c6 = a2
	c7 = a0
	c8 = a1
aj:
	c9 = m.G1
	Fn10294(m, c9+90139, c8, c9+2132)
	a = m.M
	v = 0
	w = c5
	x = c6
	y = c7
	goto d
ah:
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	bi = 0
	dx = m.Env.PyList_Sort(m, c)
	a = m.M
	if !(bi <= dx) {
		Y = 0
		P = bi
		Q = Y
		G = c
		R = Y
		S = 547
		T = Y
		U = Y
		V = Y
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		bk = ay
		goto ak
	}
	bj = ay + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	bk = bj
ak:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= dy {
		goto al
	}
	bl = 0
	aG = bk
	s = bl
	t = bl
am:
	if 1073741823 < aG {
		goto B
	}
	cd = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	d6 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[489])))
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if cf == 0 {
		goto an
	}
	d8 = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, g, ce)
	a = m.M
	p = d8
ao:
	if p != 0 {
		goto ap
	}
	c5 = s
	c6 = t
	c7 = c
	c8 = 550
	goto aj
C:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cL {
		goto D
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	if cM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	ew = Fn10406(m)
	a = m.M
	if ew != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cK
	cN = m.G1
	if B != 0 {
		goto ar
	}
	cO = 29040
as:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cN + cO
	ex = m.G34
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, cN+55460, b+32)
	a = m.M
aq:
	P = B
	Q = 0
	G = c
	R = c
	S = 548
	T = k
	U = j
	V = 0
	goto f
m:
	P = aT
	Q = aU
	G = aV
	R = c
	S = aY
	T = aX
	U = aW
	V = aZ
	goto f
n:
	cJ = 0
	aT = aR
	aU = cJ
	aV = c
	aW = h
	aX = n
	aY = aS
	aZ = cJ
	goto m
o:
	K = aQ
	F = r
	L = 549
	N = n
	O = h
	goto e
al:
	al = 0
	j = al
	k = al
	az = al
	bm = al
at:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(dz+az)))
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bn + 1
au:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dA = m.G13
	if bo == dA {
		goto av
	}
	dB = m.G11
	if bo != dB {
		goto aw
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bp != 2 {
		Z = bp
		goto E
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < br {
		bs = bq
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = br + 1
	dC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bs = dC
ax:
	aA = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bt <= 1073741823 {
		bA = bt
		aD = aA
		bB = am
		goto F
	}
	aa = aA
	ab = am
G:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		h = aa
		n = ab
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD == 0 {
		bI = d
		bJ = aa
		bK = ab
		goto H
	}
	h = aa
	n = ab
g:
	if k == 0 {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto p
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bN {
		goto q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bO
	if bO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	dN = m.G1
	bP = 549
	aF = 0
	ao = m.Env.PyObject_Str(m, n)
	a = m.M
	if ao == aF {
		aR = aF
		aS = bP
		goto n
	}
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[490])))
	dP = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dQ = m.G33
	if dP == dQ {
		r = ao
		goto ay
	}
	bQ = Fn10404(m, ao, dO)
	a = m.M
	if bQ == 0 {
		aR = aF
		aS = bP
		goto n
	}
	r = bQ
ay:
	dR = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[491])))
	dS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bS == 0 {
		goto az
	}
	dT = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, h, bR)
	a = m.M
	C = dT
aA:
	if C != 0 {
		goto aB
	}
	aQ = 0
	goto o
aC:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = d5
	s = h
	t = n
	goto am
H:
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	h = bJ
	n = bK
	goto g
aD:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto I
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	dK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(dK)+112))
	B = m.T0[aE].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if B != 0 {
		goto aE
	}
	cK = 0
	goto C
J:
	K = 0
	F = d
	L = 548
	N = k
	O = j
	goto e
aw:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e != 0 {
		goto aD
	}
	goto J
F:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bA + 1
	aa = aD
	ab = bB
	goto G
aF:
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < by {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = by + 1
aG:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741824 <= bz {
		aa = aC
		ab = an
		goto G
	}
	bA = bz
	aD = aC
	bB = an
	goto F
E:
	if Z < 3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dD = m.G1
	dE = m.G34
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, dD+106415, b)
	a = m.M
	goto J
av:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bu == 2 {
		goto aF
	}
	Z = bu
	goto E
aH:
	aB = 0
	bv = 548
	if Z < aB {
		K = aB
		F = d
		L = bv
		N = k
		O = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	bw = m.G1
	if Z == 1 {
		goto aI
	}
	bx = 29040
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bw + bx
	dH = m.G34
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, bw+55460, b+16)
	a = m.M
	K = aB
	F = d
	L = bv
	N = k
	O = j
	goto e
aI:
	bx = 106951
	goto aJ
aE:
	ac = m.T0[aE].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if ac == 0 {
		cK = 1
		goto C
	}
	dL = m.T0[aE].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	dM = Fn10401(m, dL, 2)
	a = m.M
	if !(0 <= dM) {
		P = B
		Q = ac
		G = c
		R = c
		S = 548
		T = k
		U = j
		V = e
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		h = ac
		n = B
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		h = ac
		n = B
		goto g
	}
	bI = e
	bJ = ac
	bK = B
	goto H
az:
	dU = m.Env.PyObject_GetAttr(m, h, bR)
	a = m.M
	C = dU
	goto aA
aB:
	I = m.Env.PyObject_Repr(m, C)
	a = m.M
	if I == 0 {
		aQ = C
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	dV = m.G5
	if I != dV {
		l = I
		goto aK
	}
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[492])))
	l = dX
aK:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bV + 1
aL:
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		goto L
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bX
	if bX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	bY = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	d0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b0 = 25
	b1 = 31
	b2 = 2
	b3 = 7
	o = Fn10405(m, b+132, 3, d0+d1+1, bZ<<(uint(b0)%32)>>(uint(b1)%32)+int32(uint32(bZ)>>(uint(b2)%32))&b3|(bY<<(uint(b0)%32)>>(uint(b1)%32)+int32(uint32(bY)>>(uint(b2)%32))&b3))
	a = m.M
	if o == 0 {
		aQ = l
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b4 {
		goto M
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b5
	if b5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b6 {
		goto N
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b7
	if b7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if b8 <= ap {
		goto O
	}
	if ap <= b8>>1 {
		goto O
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b9 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b9 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ap + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(d2+ap<<2))) = o
aN:
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		goto P
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	cc = bm + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cc < d4 {
		j = h
		k = n
		az = az + 4
		bm = cc
		goto at
	}
	goto aC
O:
	d3 = m.Env.PyList_Append(m, i, o)
	a = m.M
	if d3 != -1 {
		goto aN
	}
	aR = o
	aS = 549
	goto n
an:
	d9 = m.Env.PyObject_GetAttr(m, g, ce)
	a = m.M
	p = d9
	goto ao
ap:
	ea = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[494])))
	eb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if ch == 0 {
		goto aO
	}
	ec = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, p, cg)
	a = m.M
	D = ec
aP:
	if D == 0 {
		aL = p
		goto r
	}
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto Q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	ee = m.G1
	ck = 0
	aq = m.Env.PyObject_Str(m, D)
	a = m.M
	if aq == ck {
		goto R
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[490])))
	eg = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eh = m.G33
	if eg == eh {
		f = aq
		goto aQ
	}
	cl = Fn10404(m, aq, ef)
	a = m.M
	if cl == 0 {
		goto R
	}
	f = cl
aQ:
	cm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cm {
		goto S
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cn
	if cn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	co = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[495])))
	aH = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[496])))
	ej = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, ei, aH, ej)
	a = m.M
	if ad == 0 {
		goto aR
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		E = ad
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cp + 1
	E = ad
T:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = 550
	J = Fn10286(m, E, b+116, -2147483647)
	a = m.M
	if J == aI {
		aM = E
		aN = aI
		aO = f
		aP = aJ
		goto U
	}
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cs {
		goto V
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ct
	if ct != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
V:
	en = m.G1
	cu = 0
	ar = m.Env.PyObject_Str(m, J)
	a = m.M
	if ar == cu {
		goto W
	}
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[490])))
	ep = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eq = m.G33
	if ep == eq {
		u = ar
		goto aS
	}
	cv = Fn10404(m, ar, eo)
	a = m.M
	if cv == 0 {
		goto W
	}
	u = cv
aS:
	cw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cw {
		goto X
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cx
	if cx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
X:
	aK = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = er
	es = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = es
	et = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	cy = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	eu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cA = 25
	cB = 31
	cC = 2
	cD = 7
	as = Fn10405(m, b+112, 5, eu+ev+4, cz<<(uint(cA)%32)>>(uint(cB)%32)+int32(uint32(cz)>>(uint(cC)%32))&cD|(cy<<(uint(cA)%32)>>(uint(cB)%32)+int32(uint32(cy)>>(uint(cC)%32))&cD))
	a = m.M
	if as != 0 {
		goto aT
	}
	aM = u
	aN = 0
	aO = f
	aP = aJ
U:
	aT = aM
	aU = aN
	aV = aO
	aW = s
	aX = t
	aY = aP
	aZ = 0
	goto m
aO:
	ed = m.Env.PyObject_GetAttr(m, p, cg)
	a = m.M
	D = ed
	goto aP
r:
	cI = 0
	aM = cI
	aN = cI
	aO = aL
	aP = 550
	goto U
R:
	at = D
	cT = 0
	cU = c
	cV = 550
	cW = t
	cX = s
	cY = ck
	goto ai
aR:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto aU
	}
	ek = m.G20
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, cq, el)
	a = m.M
	if em == 0 {
		aL = f
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	cr = Fn10287(m, aH)
	a = m.M
	if cr == 0 {
		aL = f
		goto r
	}
	E = cr
	goto T
W:
	aT = 0
	aU = J
	aV = f
	aW = s
	aX = t
	aY = aJ
	aZ = cu
	goto m
aT:
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cE {
		goto Y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cF
	if cF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cG {
		v = as
		w = s
		x = t
		y = c
		goto d
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cH
	if cH != 0 {
		v = as
		w = s
		x = t
		y = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	v = as
	w = s
	x = t
	y = c
	goto d
ar:
	cO = 106951
	goto as
}
func Fn10999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, cH, b, cI, an, ao, aJ, ap, cJ, cK, q, ac, cL, cM, cN, ad int32
	var aK, H, aL, ae, aM, cO, aN, aO, I, cP, af, cQ, cR, cS, aP, aQ int32
	var cT, aR, aS, aT, aU, aV, aW, d, aX, J, cU, cV, cW, cX, aq, cY int32
	var ar, aY, aZ, cZ, as, c0, K, a0, a1, c1, c2, c3, a2, i, at, L int32
	var c4, c5, c6, c7, N, c8, c9, au, av, a3, a4, a5, a6, O, a7, x int32
	var a8, a9, g, ba, bb, bc, bd, be, bf, bg, da, aw, db, P, bh, bi int32
	var dc, dd, de, bj, j, ag, Q, df, dg, dh, di, R, dj, dk, ax, ay int32
	var bk, bl, bm, bn, S, bo, y, bp, bq, c, br, bs, bt, bu, bv, bw int32
	var bx, by, z, bz, az, dl, dm, e, bA, bB, bC, dn, do, dp, dq, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, r, bM, A, bN, aA, dr, ds, f int32
	var bO, bP, bQ, dt, du, dv, dw, bR, bS, s, bT, B, bU, aB, dx, dy int32
	var l, bV, bW, aC, aD, T, ah, h, dz, dA, U, V, bX, bY, aE, aF int32
	var bZ, b0, n, t, ai, aj, b1, W, b2, b3, b4, b5, b6, b7, b8, dB int32
	var dC, X, Y, b9, ca, aG, aH, cb, cc, ak, o, u, al, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, C, D, E, cn, co, cp, cq, cr, cs int32
	var ct, cu, cv, v, w, cw, Z, aa, cx, cy, cz, cA, F, G, cB, k int32
	var p, cC, cD, am, cE, cF, ab int32
	var dD, cG int64
	_, _, _ = cN, cP, cS
	aI = 0
	cH = m.G0
	b = cH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	cI = m.G1
	dD = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[500])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dD
	if l3 == aI {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto c
	}
	if an == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 26408
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 106951
	cQ = m.G16
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, af+106331, b)
	a = m.M
c:
	aW = m.G1
	Fn10725(m, aW+26351, 583, aW+3421)
	a = m.M
	ab = 0
f:
	m.G0 = b + 64
	return ab
d:
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cC {
		goto u
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cD
	if cD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am == 0 {
		ab = k
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cE {
		ab = k
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cF
	if cF != 0 {
		ab = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	ab = k
	goto f
e:
	cB = m.G1
	Fn10725(m, cB+26351, F, cB+3421)
	a = m.M
	k = 0
	p = G
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aX {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aX + 1
aa:
	J = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[503])))
	cV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[504])))
	cW = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[505])))
	cX = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[506])))
	aq = Fn10716(m, J+882580, 0, cU, d, cV, cW, cX)
	a = m.M
	if aq != 0 {
		goto ab
	}
	F = 599
	G = d
	goto e
w:
	cT = *(*int32)(unsafe.Add(a, uint32(ae)+152))
	aR = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, ae, 0)
	a = m.M
	if aR != 0 {
		d = aR
		goto v
	}
	aS = 583
	aT = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
		F = aS
		G = aT
		goto e
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU + 1
	F = aS
	G = aV
	goto e
ac:
	if q == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
h:
	aL = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[501])))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[502])))
	if aM < 1 {
		goto w
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if cO != 16 {
		goto w
	}
	aN = m.G1
	aO = aM + -1
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[502]))) = aO
	I = *(*int32)(unsafe.Add(a, uint32(aN+1016148+aO<<2)+3832))
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = cG
	*(*int64)(unsafe.Add(a, uint32(I))) = cG
	cP = m.Env.PyObject_Init(m, I, ae)
	a = m.M
	m.Env.PyObject_GC_Track(m, I)
	a = m.M
	d = I
	goto v
s:
	if l2 != 1 {
		goto Z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	H = ad
	goto h
t:
	ap = 0
	cJ = m.G1
	cK = Fn10914(m, l3, l1+l2<<2, b+56, ap, b+52, l2, an, cJ+26408, ap)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cK < ap {
		goto ac
	}
	if l2 != 0 {
		H = q
		goto h
	}
	if q != 0 {
		H = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 26408
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 106951
	cL = m.G16
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, ac+106331, b+32)
	a = m.M
	goto c
Y:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aJ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aJ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	goto t
ab:
	cY = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(aq)+64)) = ar
	aY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aY {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aY + 1
af:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aq
	aZ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[505])))
	as = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[508])))
	c0 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, as, c0)
	a = m.M
	if K == 0 {
		goto ag
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		i = K
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	i = K
x:
	at = 0
	L = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[509])))
	c5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[504])))
	c6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[505])))
	c7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[510])))
	N = Fn10716(m, L+882596, at, c4, d, c5, c6, c7)
	a = m.M
	if N == at {
		goto ah
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c9 = m.G32
	if c8 == c9 {
		goto ai
	}
	O = i
	a7 = b + 60
	x = at
	a8 = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	a9 = 0
	g = Fn10717(m, O, a7, a8, a9)
	a = m.M
	if x == a9 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bd
	if bd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < be {
		goto z
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bf
	if bf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	if g != 0 {
		goto ak
	}
	F = 606
	G = d
	goto e
ag:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto A
	}
	c1 = m.G20
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, a1, c2)
	a = m.M
	if c3 != 0 {
		goto al
	}
	F = 606
	G = d
	goto e
A:
	a2 = Fn10732(m, as)
	a = m.M
	if a2 != 0 {
		i = a2
		goto x
	}
	F = 606
	G = d
	goto e
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
B:
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cx {
		goto C
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cy
	if cy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if aa == 0 {
		k = Z
		p = d
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cz {
		k = Z
		p = d
		goto d
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA
	if cA != 0 {
		k = Z
		p = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	k = Z
	p = d
	goto d
b:
	cw = m.G1
	Fn10725(m, cw+26351, w, cw+3421)
	a = m.M
	Z = 0
	aa = v
	goto B
g:
	v = 0
	w = 614
	goto b
D:
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	v = cu
	w = cv
	goto b
j:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto E
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if E == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if C == 0 {
		v = c
		w = D
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cr {
		v = c
		w = D
		goto b
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cs
	if cs != 0 {
		v = c
		w = D
		goto b
	}
	ct = C
	cu = c
	cv = D
	goto D
F:
	C = cl
	D = cm
	E = g
	goto j
a:
	dz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dA = m.G32
	if dz == dA {
		goto am
	}
	n = 0
	t = g
	ai = b + 60
	aj = -2147483647
l:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	b1 = 0
	W = Fn10717(m, t, ai, aj, b1)
	a = m.M
	if n == b1 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b2 {
		goto m
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b3
	if b3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		goto G
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	if b5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b6 {
		goto H
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b7
	if b7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	if W != 0 {
		goto an
	}
	b8 = 0
	C = b8
	D = 619
	E = b8
	goto j
n:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	h = ah
	goto a
ao:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		h = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = T + 1
	if T == 1073741823 {
		h = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		h = l
		goto a
	}
	ah = l
	goto n
ap:
	if 1073741823 < s {
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
	if s == 1073741823 {
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s == 0 {
		ah = f
		goto n
	}
	h = f
	goto a
o:
	C = aC
	D = aD
	E = g
	goto j
I:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if bL != 0 {
		goto aq
	}
	if 1073741823 < r {
		goto J
	}
	bM = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bN {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bN + 1
ar:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	f = m.Env.PyObject_VectorcallMethod(m, ds, b+56, int32(-2147483647), aA)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bO {
		goto K
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bP
	if bP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	bQ = 621
	if f == 0 {
		aC = aA
		aD = bQ
		goto o
	}
	dt = m.G26
	if f == dt {
		goto L
	}
	du = m.G14
	if f == du {
		goto L
	}
	dv = m.G5
	if f != dv {
		goto as
	}
L:
	dw = m.G26
	bS = base.B2i32(f == dw)
at:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if bS != 0 {
		goto ap
	}
	if 1073741823 < s {
		goto M
	}
	bT = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bU + 1
au:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	l = m.Env.PyObject_VectorcallMethod(m, dy, b+56, int32(-2147483647), aB)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	if l != 0 {
		goto ao
	}
	aC = aB
	aD = 622
	goto o
av:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	bJ = 0
	bK = 614
	if bI != 0 {
		v = bJ
		w = bK
		goto b
	}
	ct = j
	cu = bJ
	cv = bK
	goto D
ah:
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto O
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	bG = m.G1
	Fn10725(m, bG+26351, 606, bG+3421)
	a = m.M
	k = 0
	p = d
	goto d
ai:
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a3 + 1
aw:
	a4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a4 + 1
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto P
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	O = au
	a7 = b + 56
	x = av
	a8 = 2
	goto aj
ak:
	bg = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[505])))
	aw = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[508])))
	db = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, da, aw, db)
	a = m.M
	if P == 0 {
		goto ay
	}
	bh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bh {
		j = P
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bh + 1
	j = P
Q:
	ag = 0
	Q = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[511])))
	dg = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[504])))
	dh = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[505])))
	di = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[512])))
	R = Fn10716(m, Q+882612, ag, df, ag, dg, dh, di)
	a = m.M
	if R == ag {
		goto av
	}
	dj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dk = m.G32
	if dj == dk {
		goto az
	}
	S = j
	bo = b + 60
	y = ag
	bp = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	bq = 0
	c = Fn10717(m, S, bo, bp, bq)
	a = m.M
	if y == bq {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	bt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	bv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bv {
		goto S
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bw
	if bw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
S:
	if c == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bx + 1
aB:
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = by + 1
aC:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bz + 1
aD:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[515])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	e = m.Env.PyObject_VectorcallMethod(m, dm, b+56, int32(-2147483647), az)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bA {
		goto T
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bB
	if bB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	bC = 620
	if e == 0 {
		aC = az
		aD = bC
		goto o
	}
	dn = m.G26
	if e == dn {
		goto U
	}
	do = m.G14
	if e == do {
		goto U
	}
	dp = m.G5
	if e != dp {
		goto aE
	}
U:
	dq = m.G26
	bL = base.B2i32(e == dq)
	goto I
ay:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aF
	}
	dc = m.G20
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, bi, dd)
	a = m.M
	if de == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bj = Fn10732(m, aw)
	a = m.M
	if bj == 0 {
		goto g
	}
	j = bj
	goto Q
az:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bk {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bk + 1
aG:
	bl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bl {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bl + 1
aH:
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto V
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	S = ax
	bo = b + 56
	y = ay
	bp = 2
	goto aA
aE:
	bD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bD {
		bL = bD
		goto I
	}
	cl = e
	cm = bC
	goto F
as:
	bR = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bR < 0 {
		cl = f
		cm = bQ
		goto F
	}
	bS = bR
	goto at
aq:
	if 1073741823 < r {
		h = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	if r == 1073741823 {
		h = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r == 0 {
		ah = e
		goto n
	}
	h = e
	goto a
am:
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bX {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bX + 1
aI:
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bY {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bY + 1
aJ:
	aE = 2
	aF = b + 56
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bZ {
		n = V
		t = U
		ai = aF
		aj = aE
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b0
	if b0 != 0 {
		n = V
		t = U
		ai = aF
		aj = aE
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = V
	t = U
	ai = aF
	aj = aE
	goto l
an:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = m.G32
	if dB == dC {
		goto aK
	}
	ak = b + 60
	o = 0
	u = c
	al = -2147483647
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	cd = 0
	ce = Fn10717(m, u, ak, al, cd)
	a = m.M
	if o == cd {
		goto r
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cf {
		goto r
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	if cg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto W
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	if ce != 0 {
		Z = ce
		aa = c
		goto B
	}
	v = c
	w = 618
	goto b
aK:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b9 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b9 + 1
aL:
	ca = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ca {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ca + 1
aM:
	aG = 2
	aH = b + 56
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		ak = aH
		o = Y
		u = X
		al = aG
		goto q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		ak = aH
		o = Y
		u = X
		al = aG
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ak = aH
	o = Y
	u = X
	al = aG
	goto q
}
func Fn11150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, dx, b, dy, aM, aN, bt, dz, bu, dA, t, X, dB, dC, dD, Y int32
	var bv, d, aO, C, dE, dF, dG, dH, Z, bw, aa, dI, dJ, dK, bx, by int32
	var c, D, ab, dL, dM, q, bz, dN, dO, E, dP, dQ, dR, dS, F, dT int32
	var dU, bA, bB, dV, dW, dX, dY, dZ, f, bC, bD, bE, d0, d1, bF, bG int32
	var bH, ac, d2, bI, d3, aP, ad, ae, af, bJ, ag, g, G, bK, i, u int32
	var j, d4, d5, bL, d6, aQ, bM, aR, bN, bO, aS, aT, bP, bQ, d7, d8 int32
	var d9, bR, bS, bT, bU, bV, bW, bX, ea, bY, eb, bZ, ec, ed, k, ee int32
	var ef, eg, eh, b0, b1, ah, b2, b3, b4, b5, b6, ei, ej, aU, b7, b8 int32
	var l, ek, aV, b9, el, em, ca, cb, ai, cc, en, eo, aj, cd, ce, cf int32
	var cg, ep, eq, ak, ch, ci, cj, ck, cl, e, cm, cn, er, es, co, cp int32
	var al, cq, et, cr, aW, cs, ct, H, eu, ev, ew, ex, aX, cu, cv, ey int32
	var ez, eA, am, cw, aY, cx, cy, cz, aZ, I, J, cA, cB, h, cC, cD int32
	var eB, a0, v, K, cE, eC, eD, cF, cG, cH, cI, cJ, n, r, cK, cL int32
	var cM, cN, cO, a1, o, cP, cQ, cR, eE, a2, eF, a3, cS, cT, an, a4 int32
	var cU, cV, cW, eG, cX, cY, eH, eI, eJ, cZ, c0, c1, ao, c2, ap, aq int32
	var ar, as, L, a5, a6, a7, a8, a9, c3, c4, c5, c6, N, c7, c8, c9 int32
	var da, db, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, at, au, av, aw, ax, ay, az, aA, dc, dd, O, P int32
	var Q, R, S, T, U, aB, aC, aD, aE, aF, aG, aH, de, df, w, aI int32
	var x, aJ, y, z, dg, dh, di, dj, dk, dl, dm, dn, do, aK, dp, A int32
	var B, dq, dr, ds, dt, s, p, aL, du, dv, dw, V, W int32
	var eK int64
	_, _, _, _, _ = dD, dK, ex, eA, eJ
	bs = 0
	dx = m.G0
	b = dx - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bs
	dy = m.G1
	eK = *(*int64)(unsafe.Add(a, uint32(dy)+uint32(_consts[516])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eK
	if l3 == bs {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto a
	}
	if aM == 0 {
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
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa + 19486
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa + 106951
	dI = m.G16
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, aa+106331, b+64)
	a = m.M
a:
	dw = m.G1
	Fn11093(m, dw+19449, 105, dw+1381)
	a = m.M
	V = 0
	W = b
d:
	m.G0 = W + 128
	return V
b:
	aL = *(*int32)(unsafe.Add(a, uint32(p)+116))
	if aL == 0 {
		V = s
		W = p
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < du {
		V = s
		W = p
		goto d
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dv
	if dv != 0 {
		V = s
		W = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	V = s
	W = p
	goto d
ac:
	c = m.Env.PyList_New(m, int32(0))
	a = m.M
	if c != 0 {
		goto ad
	}
	aK = 113
i:
	dp = m.G1
	Fn11093(m, dp+19449, aK, dp+1381)
	a = m.M
	A = c
	B = 0
A:
	dq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dq {
		goto B
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dr
	if dr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	if A == 0 {
		s = B
		p = b
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ds {
		s = B
		p = b
		goto b
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dt
	if dt != 0 {
		s = B
		p = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = B
	p = b
	goto b
ae:
	if t == 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
j:
	aO = 0
	C = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[517])))
	dF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[518])))
	dG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[519])))
	dH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[520])))
	Z = Fn11087(m, C+884224, aO, dE, aO, dF, dG, dH)
	a = m.M
	if Z != 0 {
		goto ac
	}
	bw = m.G1
	Fn11093(m, bw+19449, 106, bw+1381)
	a = m.M
	s = aO
	p = b
	goto b
y:
	if l2 != 1 {
		goto ab
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bv {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bv + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	d = Y
	goto j
z:
	dz = m.G1
	bu = 0
	dA = Fn11139(m, l3, l1+l2<<2, b+120, b+116, l2, aM, dz+19486, bu)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dA < bu {
		goto ae
	}
	if l2 != 0 {
		d = t
		goto j
	}
	if t != 0 {
		d = t
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X + 19486
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X + 106951
	dB = m.G16
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, X+106331, b+96)
	a = m.M
	goto a
aa:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bt {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bt + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aN
	goto z
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	ab = 113
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[521])))
	q = Fn11090(m, dM, b+124, -2147483647)
	a = m.M
	if q != 0 {
		goto ah
	}
	bi = c
	bj = D
	bk = ab
	bl = 0
C:
	bm = bi
	bn = 0
	bo = bj
	bp = bk
	bq = bl
D:
	br = 0
	at = bm
	au = bn
	av = bo
	aw = br
	ax = bp
	ay = bq
	az = br
	aA = br
ai:
	dc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dc {
		O = au
		P = av
		Q = aw
		R = ax
		S = ay
		T = az
		U = aA
		goto k
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dd
	if dd != 0 {
		O = au
		P = av
		Q = aw
		R = ax
		S = ay
		T = az
		U = aA
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	O = au
	P = av
	Q = aw
	R = ax
	S = ay
	T = az
	U = aA
k:
	if S == 0 {
		w = O
		aI = P
		x = Q
		aJ = R
		y = T
		z = U
		goto l
	}
	aB = O
	aC = P
	aD = Q
	aE = R
	aF = S
	aG = T
	aH = U
aj:
	de = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < de {
		w = aB
		aI = aC
		x = aD
		aJ = aE
		y = aG
		z = aH
		goto l
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = df
	if df != 0 {
		w = aB
		aI = aC
		x = aD
		aJ = aE
		y = aG
		z = aH
		goto l
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	w = aB
	aI = aC
	x = aD
	aJ = aE
	y = aG
	z = aH
l:
	if w == 0 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dg {
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dh
	if dh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if y == 0 {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < di {
		goto n
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dj
	if dj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	if x == 0 {
		goto o
	}
	dk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dk {
		goto o
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dl
	if dl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if z == 0 {
		goto p
	}
	dm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dm {
		goto p
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dn
	if dn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	do = m.G1
	Fn11093(m, do+19449, aJ, do+1381)
	a = m.M
	A = aI
	B = 0
	goto A
ah:
	bz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dN = m.G9
	dO = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[522])))
	if bz == dN {
		goto ak
	}
	dP = m.G10
	if bz != dP {
		goto al
	}
ak:
	dQ = m.Env.PyDict_GetItemRef(m, q, E, b+120)
	a = m.M
	if dQ != 0 {
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+87)))
	if dS&4 == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	F = m.Env.PyTuple_Pack(m, int32(1), b+48)
	a = m.M
	if F == 0 {
		goto c
	}
	dT = m.G21
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	m.Env.PyErr_SetObject(m, dU, F)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	f = dV
E:
	if f != 0 {
		goto an
	}
	bi = c
	bj = D
	bk = ab
	bl = q
	goto C
al:
	dZ = m.Env.PyObject_GetItem(m, q, E)
	a = m.M
	f = dZ
	goto E
c:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	f = dY
	goto E
am:
	dW = m.G21
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	m.Env.PyErr_SetObject(m, dX, E)
	a = m.M
	goto c
an:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto F
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d0 = m.G11
	if bE == d0 {
		goto ao
	}
	d1 = m.G13
	if bE != d1 {
		goto ap
	}
ao:
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if bF <= 1073741823 {
		goto aq
	}
	ag = 0
	g = f
	G = 0
q:
	bK = 0
	i = bK
	u = ag
	j = bK
ar:
	if G != 0 {
		goto as
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d5 = m.G11
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d4 != d5 {
		goto at
	}
	if bL <= u {
		goto e
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(d6+u<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if bM < 1073741824 {
		bO = bM
		aS = aQ
		goto G
	}
	aT = aQ
H:
	e = aT
	cm = u + 1
au:
	cn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	er = m.G13
	if cn == er {
		goto av
	}
	es = m.G11
	if cn != es {
		goto aw
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if co != 2 {
		H = co
		goto I
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cq {
		cr = cp
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cq + 1
	et = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cr = et
ax:
	aW = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if cs <= 1073741823 {
		cy = al
		cz = cs
		aZ = aW
		goto J
	}
	I = al
	J = aW
K:
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		n = I
		r = J
		goto f
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB == 0 {
		cH = I
		cI = e
		cJ = J
		goto L
	}
	n = I
	r = J
f:
	if i == 0 {
		goto r
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		goto r
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto s
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	cO = 0
	a1 = Fn11153(m, r)
	a = m.M
	if a1 != 0 {
		goto ay
	}
	cP = 0
az:
	cQ = 0
	L = n
	a5 = cP
	a6 = cQ
	a7 = r
	a8 = cQ
	a9 = cO
M:
	c3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c3 {
		goto N
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c4
	if c4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	c5 = a5
	c6 = a6
	N = a7
	c7 = a8
	c8 = a9
aA:
	c9 = 0
	if N == c9 {
		goto t
	}
	da = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < da {
		goto t
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = db
	if db != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	ba = c
	bb = c5
	bc = c9
	bd = c6
	be = 113
	bf = g
	bg = c7
	bh = c8
aB:
	if ba == 0 {
		O = bb
		P = bc
		Q = bd
		R = be
		S = bf
		T = bg
		U = bh
		goto k
	}
	at = ba
	au = bb
	av = bc
	aw = bd
	ax = be
	ay = bf
	az = bg
	aA = bh
	goto ai
O:
	if 1073741823 < aP {
		ag = ad
		g = ae
		G = af
		goto q
	}
	bJ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ != 0 {
		ag = ad
		g = ae
		G = af
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ag = ad
	g = ae
	G = af
	goto q
ap:
	ac = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if ac != 0 {
		goto aC
	}
	bm = c
	bn = f
	bo = D
	bp = ab
	bq = 0
	goto D
aq:
	bG = bF + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	bH = 0
	aP = bG
	ad = bH
	ae = f
	af = bH
	goto O
aC:
	d2 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(d2)+112))
	if bI == 0 {
		bm = c
		bn = f
		bo = D
		bp = ab
		bq = ac
		goto D
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = d3
	ad = -1
	ae = ac
	af = bI
	goto O
u:
	if i == 0 {
		c5 = ap
		c6 = aq
		N = j
		c7 = ar
		c8 = as
		goto aA
	}
	L = i
	a5 = ap
	a6 = aq
	a7 = j
	a8 = ar
	a9 = as
	goto M
g:
	c2 = 0
	ap = e
	aq = c2
	ar = ao
	as = c2
	goto u
P:
	c1 = 0
	ap = c1
	aq = cZ
	ar = c0
	as = c1
	goto u
aD:
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cV {
		goto Q
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cW
	if cW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	eG = Fn11154(m)
	a = m.M
	if eG != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cU
	cX = m.G1
	if v != 0 {
		goto aF
	}
	cY = 29040
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cX + cY
	eH = m.G34
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, cX+55460, b+32)
	a = m.M
aE:
	cZ = 0
	c0 = v
	goto P
e:
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	if i == 0 {
		goto v
	}
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		goto v
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bV
	if bV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if j == 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	ea = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[523])))
	eb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if bZ == 0 {
		goto aH
	}
	ec = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, d, bY)
	a = m.M
	k = ec
aI:
	if k != 0 {
		goto aJ
	}
	aK = 114
	goto i
as:
	bP = m.T0[G].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if bP != 0 {
		e = bP
		cm = u
		goto au
	}
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto e
	}
	d7 = m.G15
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = Fn11151(m, bQ, d8)
	a = m.M
	if d9 != 0 {
		goto aK
	}
	bR = 0
	cZ = bR
	c0 = bR
	goto P
G:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bO + 1
	aT = aS
	goto H
at:
	if bL <= u {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+16+u<<2)))
	bN = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bN {
		aT = aR
		goto H
	}
	bO = bN
	aS = aR
	goto G
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
aH:
	ed = m.Env.PyObject_GetAttr(m, d, bY)
	a = m.M
	k = ed
	goto aI
aJ:
	ee = m.G26
	if k == ee {
		goto S
	}
	ef = m.G14
	if k == ef {
		goto S
	}
	eg = m.G5
	if k != eg {
		goto aL
	}
S:
	eh = m.G26
	b2 = base.B2i32(k == eh)
aM:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b3 {
		goto T
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b4
	if b4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	if b2 == 0 {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 + 1
aN:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b6
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[524])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	aU = m.Env.PyObject_VectorcallMethod(m, ej, b+120, int32(-2147483647), b6)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if aU != 0 {
		goto aO
	}
	aK = 115
	goto i
aL:
	b0 = 0
	b1 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if b0 <= b1 {
		b2 = b1
		goto aM
	}
	ah = 0
	ba = k
	bb = ah
	bc = c
	bd = ah
	be = 114
	bf = ah
	bg = b0
	bh = ah
	goto aB
h:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cl + 1
aP:
	A = c
	B = c
	goto A
aO:
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l == 0 {
		bi = aU
		bj = c
		bk = 115
		bl = 0
		goto C
	}
	ek = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[525])))
	b9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b9 {
		ca = aV
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = b9 + 1
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[525])))
	ca = em
aQ:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cb <= ai {
		goto V
	}
	if ai <= cb>>1 {
		goto V
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cc {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cc + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai + 1
	en = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(en+ai<<2))) = l
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cd {
		goto W
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	if ce != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cf + 1
aT:
	cg = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[526])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	ak = m.Env.PyObject_VectorcallMethod(m, eq, b+120, int32(-2147483646), int32(0))
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ch {
		goto X
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ci
	if ci != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	if ak != 0 {
		goto aU
	}
	aK = 116
	goto i
V:
	eo = m.Env.PyList_Append(m, c, l)
	a = m.M
	if eo != -1 {
		goto aS
	}
	aj = 0
	aB = aj
	aC = c
	aD = aj
	aE = 115
	aF = l
	aG = aj
	aH = aj
	goto aj
aU:
	cj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cj {
		goto h
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ck
	if ck != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto h
Y:
	goto aD
L:
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	n = cH
	r = cJ
	goto f
aw:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto aV
	}
	ao = 0
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cz + 1
	I = cy
	J = aZ
	goto K
aW:
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cw {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cw + 1
aX:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741824 <= cx {
		I = am
		J = aY
		goto K
	}
	cy = am
	cz = cx
	aZ = aY
	goto J
I:
	if H < 3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eu = m.G1
	ev = m.G34
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, eu+106415, b)
	a = m.M
	ao = 0
	goto g
av:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ct == 2 {
		goto aW
	}
	H = ct
	goto I
aY:
	aX = 0
	if H < aX {
		ao = aX
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	cu = m.G1
	if H != 0 {
		goto aZ
	}
	cv = 29040
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cu + cv
	ey = m.G34
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, cu+55460, b+16)
	a = m.M
	ao = aX
	goto g
aZ:
	cv = 106951
	goto a0
aV:
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto Z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cD
	if cD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	eB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(eB)+112))
	v = m.T0[a0].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if v == 0 {
		cU = 0
		goto Y
	}
	K = m.T0[a0].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if K == 0 {
		cU = 1
		goto Y
	}
	cE = 0
	eC = m.T0[a0].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	eD = Fn11152(m, eC)
	a = m.M
	if !(cE <= eD) {
		ap = cE
		aq = K
		ar = v
		as = h
		goto u
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		n = v
		r = K
		goto f
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		n = v
		r = K
		goto f
	}
	cH = v
	cI = h
	cJ = K
	goto L
a1:
	cR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cR {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cR + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = n
	eE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eE <= a2 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a2 + 1
	eF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eF+a2<<2))) = o
	an = 0
x:
	a4 = 0
	if an == a4 {
		i = n
		u = cm
		j = r
		goto ar
	}
	L = n
	a5 = a4
	a6 = o
	a7 = r
	a8 = a4
	a9 = cO
	goto M
ay:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o != 0 {
		goto a1
	}
	cP = a1
	goto az
a3:
	a3 = m.Env.PyList_Append(m, c, o)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cS {
		an = a3
		goto x
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cT
	if cT != 0 {
		an = a3
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	an = a3
	goto x
aF:
	cY = 106951
	goto aG
}
