//go:build !arm64 && !amd64

package p77

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p76"
	"unsafe"
)

func Fn470(m *base.Module) int32 {
	a := m.M
	var ao, b, F, c, k, ap, aq, ar, as, at, au, av, aw, G, w, ax int32
	var ay, az, aA, aB, H, x, aC, aD, aE, aF, aG, I, y, aH, aI, aJ int32
	var aK, aL, J, z, aM, aN, aO, aP, aQ, K, t, aR, aS, aT, aU, aV int32
	var aW, L, h, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, N, i int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, O, e, bi, bj, bk, bl int32
	var bm, bn, bo, P, Q, bp, bq, br, bs, R, l, bt, bu, bv, bw, bx int32
	var by, bz, bA, S, p, bB, bC, bD, bE, bF, bG, bH, T, q, bI, bJ int32
	var bK, bL, bM, bN, bO, U, u, bP, bQ, bR, bS, bT, bU, V, n, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, W, o, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, X, f, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, Y int32
	var j, cn, co, cp, cq, cr, cs, ct, cu, cv, Z, r, cw, cx, cy, cz int32
	var cA, cB, cC, aa, A, cD, cE, cF, cG, cH, ab, v, cI, cJ, cK, cL int32
	var cM, cN, ac, s, cO, cP, cQ, cR, cS, cT, cU, ad, d, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, ae, af, c9, da, db int32
	var dc, ag, g, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, ah int32
	var B, dp, dq, dr, ds, dt, ai, aj, ak, D, al, E, am, an, C int32
	ao = m.G0
	b = ao - 176
	m.G0 = b
	F = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		C = F
		goto b
	}
	k = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[7])))
	G = Fn482(m, b+92, b+96, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8]))) = G
	if G == 0 {
		goto a
	}
	w = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[11])))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[12])))
	H = Fn482(m, b+88, b+96, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[13]))) = H
	if H == 0 {
		goto a
	}
	x = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11])))
	aG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[16])))
	I = Fn482(m, b+84, b+96, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17]))) = I
	if I == 0 {
		goto a
	}
	y = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[19])))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[20])))
	J = Fn482(m, b+80, b+96, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[21]))) = J
	if J == 0 {
		goto a
	}
	z = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	aP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[24])))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[25])))
	K = Fn482(m, b+76, b+96, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[26]))) = K
	if K == 0 {
		goto a
	}
	t = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[30])))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[31])))
	L = Fn482(m, b+72, b+96, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[32]))) = L
	if L == 0 {
		goto a
	}
	h = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	N = Fn482(m, b+68, b+96, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43]))) = N
	if N == 0 {
		goto a
	}
	i = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	O = Fn482(m, b+64, b+96, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[50]))) = O
	if O == 0 {
		goto a
	}
	e = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	R = Fn482(m, b+60, b+96, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59]))) = R
	if R == 0 {
		goto a
	}
	l = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[62])))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63])))
	S = Fn482(m, b+56, b+96, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[64]))) = S
	if S == 0 {
		goto a
	}
	p = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	bG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[68])))
	bH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[69])))
	T = Fn482(m, b+52, b+96, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[70]))) = T
	if T == 0 {
		goto a
	}
	q = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	bN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[73])))
	bO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[74])))
	U = Fn482(m, b+48, b+96, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[75]))) = U
	if U == 0 {
		goto a
	}
	u = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[79])))
	bU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80])))
	V = Fn482(m, b+44, b+96, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[81]))) = V
	if V == 0 {
		goto a
	}
	n = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[88])))
	W = Fn482(m, b+40, b+96, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[89]))) = W
	if W == 0 {
		goto a
	}
	o = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	X = Fn482(m, b+36, b+96, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94]))) = X
	if X == 0 {
		goto a
	}
	f = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cm
	Y = Fn482(m, b+32, b+96, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105]))) = Y
	if Y == 0 {
		goto a
	}
	j = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	cu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	cv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	Z = Fn482(m, b+28, b+96, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114]))) = Z
	if Z == 0 {
		goto a
	}
	r = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[117])))
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[118])))
	aa = Fn482(m, b+24, b+96, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[119]))) = aa
	if aa == 0 {
		goto a
	}
	A = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	cG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[122])))
	cH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[123])))
	ab = Fn482(m, b+20, b+96, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[124]))) = ab
	if ab == 0 {
		goto a
	}
	v = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	cM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[127])))
	cN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[128])))
	ac = Fn482(m, b+16, b+96, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[129]))) = ac
	if ac == 0 {
		goto a
	}
	s = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	cT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[132])))
	cU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[133])))
	ad = Fn482(m, b+12, b+96, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[134]))) = ad
	if ad == 0 {
		goto a
	}
	d = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c8
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = af
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	da = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	db = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dc
	ag = Fn482(m, b+8, b+96, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148]))) = ag
	if ag == 0 {
		goto a
	}
	g = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = de
	df = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = do
	ah = Fn482(m, b+4, b+96, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157]))) = ah
	if ah == 0 {
		goto a
	}
	B = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	ds = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[83])))
	dt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[159])))
	ai = Fn482(m, b, b+96, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[160]))) = ai
	if ai == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		C = 0
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	D = 0
	if ak == D {
		an = D
		goto c
	}
	C = D
b:
	m.G0 = b + 176
	return C
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = an
	goto b
a:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		C = F
		goto b
	}
	E = -1
	am = al + E
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		C = E
		goto b
	}
	an = E
	goto c
}
func Fn617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, co, b, aI, an, ao, aJ, ap, aK, aq, aL, cp, cq, aM, cr, aN int32
	var cs, aO, ar, aP, ct, aQ, cu, aR, as, cv, J, cw, cx, cy, K, aS int32
	var aT, L, aU, aV, N, aW, at, au, av, aX, cz, aY, cA, aZ, aw, cB int32
	var a0, cC, a1, d, f, g, a2, a3, a4, cD, ax, cE, F, a5, u, cF int32
	var a6, a7, a8, cG, cH, cI, O, a9, ba, P, bb, bc, bd, be, cJ, cK int32
	var cL, bf, k, cM, bg, cN, bh, cO, cP, c, bi, bj, bk, cQ, cR, cS int32
	var cT, bl, bm, bn, bo, cU, ay, bp, cV, cW, l, bq, cX, o, br, cY int32
	var cZ, e, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, c0, c1, bC, c2 int32
	var bD, c3, c4, c5, az, bE, c6, c7, Q, c8, bF, c9, bG, da, h, db int32
	var bH, R, dc, dd, de, bI, i, df, S, T, dg, dh, di, bJ, j, dj int32
	var U, dk, dl, dm, bK, n, dn, bL, bM, bN, do, dp, dq, V, aA, aB int32
	var aC, bO, W, bP, bQ, bR, bS, bT, bU, aD, bV, bW, X, bX, bY, bZ int32
	var b0, v, w, b1, b2, b3, b4, b5, b6, b7, b8, b9, x, y, z, A int32
	var B, Y, Z, aa, ab, ac, ca, cb, p, q, r, s, cc, cd, C, D int32
	var E, ad, ae, af, ce, G, ag, ah, dr, aE, aF, aG, aH, cf, ai, aj int32
	var cg, ch, t, ak, ci, cj, al, ck, cl, am, cm, cn, H int32
	var ds, dt int64
	_, _, _ = cy, cF, cI
	I = 0
	co = m.G0
	b = co - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aI = m.G1
	ds = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dt
	if l3 == I {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto k
	}
	if an == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 85752
	cF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto U
	}
	a6 = u + 7248
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	if l2 < 1 {
		goto W
	}
	a7 = 3
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	if l2 < 1 {
		goto Y
	}
	a8 = u + 24961
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, u+94797, b)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	bd = m.G1
	Fn481(m, bd+85740, 380, bd+2093)
	a = m.M
	H = 0
d:
	m.G0 = b + 112
	return H
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ak == 0 {
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ci {
		goto n
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cj
	if cj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if al == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ck {
		goto o
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cl
	if cl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == 0 {
		H = t
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cm {
		H = t
		goto d
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cn
	if cn != 0 {
		H = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	H = t
	goto d
w:
	cg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cg {
		t = aj
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ch
	if ch != 0 {
		t = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	t = aj
	goto e
x:
	if 1073741823 < aF {
		goto y
	}
	cf = aF + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cf
	if cf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
y:
	if aG == 0 {
		t = aH
		goto e
	}
	ai = aG
	aj = aH
	goto w
f:
	dr = *(*int32)(unsafe.Add(a, uint32(G)))
	aE = G
	aF = dr
	aG = ag
	aH = ah
	goto x
g:
	ce = m.G1
	Fn481(m, ce+85740, af, ce+2093)
	a = m.M
	G = ad
	ag = ae
	ah = 0
	goto f
p:
	cM = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[165])))
	cN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bh == 0 {
		goto aa
	}
	cO = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, k, bg)
	a = m.M
	c = cO
ab:
	if c == 0 {
		X = k
		goto z
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto A
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + 1
ac:
	cQ = m.G12
	if f == cQ {
		goto B
	}
	cR = m.G11
	if f == cR {
		goto B
	}
	cS = m.G5
	if f != cS {
		goto ad
	}
B:
	cT = m.G12
	bn = base.B2i32(f == cT)
ae:
	if bn == 0 {
		goto af
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		l = f
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
	l = f
q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	bq = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cX
	o = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[168])))
	if o == 0 {
		aD = l
		goto C
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = br + 1
ag:
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[169])))
	e = m.Env.PyObject_VectorcallMethod(m, cZ, b+80, int32(-2147483646), o)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto D
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bw {
		goto F
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bx
	if bx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if e != 0 {
		goto ah
	}
	ad = g
	ae = d
	af = 387
	goto g
ai:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto H
	}
	cJ = m.G15
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, be, cK)
	a = m.M
	if cL != 0 {
		goto aj
	}
	ad = g
	ae = d
	af = 387
	goto g
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a3 + 1
al:
	a4 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[163])))
	ax = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[164])))
	cE = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cD, ax, cE)
	a = m.M
	if F == 0 {
		goto ai
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		k = F
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a5 + 1
	k = F
	goto p
s:
	switch l2 + -1 {
	case 0:
		at = I
		au = 0
		goto I
	case 1:
		aV = I
		goto J
	case 2:
		goto am
	default:
		goto T
	}
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
t:
	cp = m.G1
	cq = Fn569(m, l3, l1+l2<<2, b+80, b+64, l2, an, cp+85752)
	a = m.M
	if cq < 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aM != 0 {
		ar = aM
		goto an
	}
	cr = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aN {
		goto ao
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = aN + 1
ao:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	ar = aO
an:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP != 0 {
		as = aP
		goto ap
	}
	ct = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aQ {
		goto aq
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aQ + 1
aq:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	as = aR
ap:
	if l2 != 0 {
		d = as
		f = ar
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cv != 0 {
		d = as
		f = ar
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 85752
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 95378
	cw = m.G10
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, J+94797, b+32)
	a = m.M
	goto k
u:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aL {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aL + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	goto t
v:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aK {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aK + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	goto u
S:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aJ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	goto v
I:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aX {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aX + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	if au != 0 {
		aw = au
		goto av
	}
	cz = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aY {
		goto aw
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aY + 1
aw:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	aw = aZ
av:
	if at != 0 {
		d = at
		f = aw
		goto h
	}
	cB = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < a0 {
		goto ax
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = a0 + 1
ax:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	d = a1
	f = aw
	goto h
J:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	at = aV
	au = N
	goto I
am:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aU {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aU + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	aV = L
	goto J
U:
	a6 = u + 7675
	goto V
W:
	a7 = 1
	goto X
Y:
	a8 = u + 95378
	goto Z
H:
	bf = Fn484(m, ax)
	a = m.M
	if bf != 0 {
		k = bf
		goto p
	}
	ad = g
	ae = d
	af = 387
	goto g
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aa:
	cP = m.Env.PyObject_GetAttr(m, k, bg)
	a = m.M
	c = cP
	goto ab
a:
	ad = E
	ae = C
	af = D
	goto g
i:
	if s == 0 {
		C = p
		D = q
		E = r
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cc {
		C = p
		D = q
		E = r
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cd
	if cd != 0 {
		C = p
		D = q
		E = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	C = p
	D = q
	E = r
	goto a
K:
	ca = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ca {
		p = Z
		q = aa
		r = ab
		s = ac
		goto i
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb
	if cb != 0 {
		p = Z
		q = aa
		r = ab
		s = ac
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	p = Z
	q = aa
	r = ab
	s = ac
	goto i
b:
	if x == 0 {
		p = y
		q = z
		r = A
		s = B
		goto i
	}
	Y = x
	Z = y
	aa = z
	ab = A
	ac = B
	goto K
L:
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	x = b5
	y = b6
	z = b7
	A = b8
	B = b9
	goto b
j:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b1 <= 1073741823 {
		goto aA
	}
	x = v
	y = h
	z = 392
	A = e
	B = w
	goto b
M:
	v = 0
	w = S
	goto j
z:
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if bX <= 1073741823 {
		goto aB
	}
	x = c
	y = d
	z = 387
	A = g
	B = 0
	goto b
C:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if aD != 0 {
		X = aD
		goto z
	}
	Y = c
	Z = d
	aa = 387
	ab = g
	ac = 0
	goto K
ad:
	bl = 0
	bm = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bm < bl {
		aD = bl
		goto C
	}
	bn = bm
	goto ae
af:
	cU = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[166])))
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bp {
		l = ay
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bp + 1
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[166])))
	l = cW
	goto q
ah:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto O
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	c0 = m.G5
	if f != c0 {
		goto P
	}
	c1 = m.G5
	if d != c1 {
		goto P
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	c2 = m.G5
	if bC <= 1073741823 {
		goto aC
	}
	ai = c2
	aj = e
	goto w
P:
	c4 = m.G5
	if d != c4 {
		h = d
		goto r
	}
	c5 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[167])))
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bE {
		Q = az
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bE + 1
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[167])))
	Q = c7
aD:
	c8 = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < bF {
		h = Q
		goto r
	}
	c9 = m.G5
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = bG
	if bG != 0 {
		h = Q
		goto r
	}
	da = m.G5
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	h = Q
r:
	db = m.G1
	bH = 392
	R = m.Env.PyObject_Str(m, f)
	a = m.M
	if R == 0 {
		C = h
		D = bH
		E = e
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[170])))
	dd = *(*int32)(unsafe.Add(a, uint32(R)+4))
	de = m.G20
	if dd == de {
		i = R
		goto aE
	}
	bI = Fn580(m, R, dc)
	a = m.M
	if bI == 0 {
		C = h
		D = bH
		E = e
		goto a
	}
	i = bI
aE:
	df = m.G1
	S = 0
	T = m.Env.PyObject_Str(m, h)
	a = m.M
	if T == S {
		goto M
	}
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[170])))
	dh = *(*int32)(unsafe.Add(a, uint32(T)+4))
	di = m.G20
	if dh == di {
		j = T
		goto aF
	}
	bJ = Fn580(m, T, dg)
	a = m.M
	if bJ == 0 {
		goto M
	}
	j = bJ
aF:
	dj = m.G1
	U = m.Env.PyObject_Str(m, e)
	a = m.M
	if U == 0 {
		v = j
		w = S
		goto j
	}
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[170])))
	dl = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dm = m.G20
	if dl == dm {
		n = U
		goto aG
	}
	bK = Fn580(m, U, dk)
	a = m.M
	if bK == 0 {
		v = j
		w = S
		goto j
	}
	n = bK
aG:
	dn = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	bM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	bN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	do = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	V = 2
	aA = 25
	aB = 31
	aC = 7
	bO = *(*int32)(unsafe.Add(a, uint32(n)+16))
	W = Fn581(m, b+80, 5, do+dp+dq+V, bN<<(uint(aA)%32)>>(uint(aB)%32)+int32(uint32(bN)>>(uint(V)%32))&aC|(bM<<(uint(aA)%32)>>(uint(aB)%32)+int32(uint32(bM)>>(uint(V)%32))&aC)|(bO<<(uint(aA)%32)>>(uint(aB)%32)+int32(uint32(bO)>>(uint(V)%32))&aC))
	a = m.M
	if W != 0 {
		goto aH
	}
	v = j
	w = n
	goto j
aC:
	bD = bC + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	c3 = m.G5
	aE = e
	aF = bD
	aG = c3
	aH = e
	goto x
aH:
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto R
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(bT <= 1073741823) {
		G = e
		ag = h
		ah = W
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		G = e
		ag = h
		ah = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	G = e
	ag = h
	ah = W
	goto f
aB:
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	bZ = 0
	b0 = 387
	if bY != 0 {
		x = c
		y = d
		z = b0
		A = g
		B = bZ
		goto b
	}
	b4 = X
	b5 = c
	b6 = d
	b7 = b0
	b8 = g
	b9 = bZ
	goto L
aA:
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	b3 = 392
	if b2 != 0 {
		x = v
		y = h
		z = b3
		A = e
		B = w
		goto b
	}
	b4 = i
	b5 = v
	b6 = h
	b7 = b3
	b8 = e
	b9 = w
	goto L
}
func Fn2157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b1, b, d, b2, b3, aC, b4, b5, b6, l, aD, b7, b8, b9, I, ca int32
	var cb, aE, aF, J, cc, aG, K, L, aH, aI, aJ, cd, am, h, n, ce int32
	var aK, cf, an, aL, ao, aM, aN, ap, aq, u, aO, ar, aP, aQ, cg, ch int32
	var ci, v, aR, aS, aT, aU, aV, f, aW, aX, c, aY, cj, ck, aZ, a0 int32
	var N, a1, cl, a2, as, a3, a4, w, cm, cn, co, cp, at, a5, a6, a7 int32
	var cq, cr, cs, O, a8, au, a9, ba, av, bb, x, y, bc, bd, P, e int32
	var be, bf, ct, aw, i, z, bg, cu, cv, bh, bi, bj, bk, bl, A, B int32
	var Q, bm, bn, R, bo, bp, cw, g, bq, cx, cy, cz, br, bs, cA, ax int32
	var cB, C, bt, bu, cC, cD, cE, bv, o, bw, bx, by, bz, bA, bB, j int32
	var S, ay, cF, cG, bC, bD, bE, T, U, V, bF, cH, az, W, bG, bH int32
	var bI, bJ, bK, bL, aA, cI, bM, bN, cJ, cK, cL, D, E, F, G, H int32
	var X, Y, bO, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, bP int32
	var bQ, p, q, r, s, t, bR, bS, bT, bU, bV, bW, bX, bY, k, cM int32
	var bZ, b0, al, aB int32
	_, _, _, _, _ = b9, cp, cs, cz, cL
	b1 = m.G0
	b = b1 - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch b2 {
	case 0:
		goto K
	case 1:
		goto L
	default:
		aB = 0
	}
r:
	m.G0 = b + 80
	return aB
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1817(m, l0)
	a = m.M
	aB = al
	goto r
a:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cM != 0 {
		goto M
	}
	al = 0
	goto c
d:
	if s == 0 {
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	if bS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if p == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bV {
		goto k
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bW
	if bW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if t == 0 {
		k = r
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bX {
		k = r
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bY
	if bY != 0 {
		k = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = r
	goto a
s:
	bP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bP {
		p = af
		q = ag
		r = ah
		s = aj
		t = ak
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bQ
	if bQ != 0 {
		p = af
		q = ag
		r = ah
		s = aj
		t = ak
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	p = af
	q = ag
	r = ah
	s = aj
	t = ak
	goto d
l:
	if ac == 0 {
		p = Z
		q = aa
		r = ab
		s = ad
		t = ae
		goto d
	}
	af = Z
	ag = aa
	ah = ab
	ai = ac
	aj = ad
	ak = ae
	goto s
e:
	bO = 0
	Z = bO
	aa = bO
	ab = X
	ac = f
	ad = c
	ae = Y
	goto l
b:
	Z = D
	aa = E
	ab = F
	ac = G
	ad = 0
	ae = H
	goto l
t:
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto u
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aA = 0
	cI = Fn2077(m)
	a = m.M
	if cI == aA {
		goto N
	}
	D = i
	E = 0
	F = P
	G = f
	H = aA
	goto b
v:
	bI = 0
	D = bI
	E = g
	F = 1025
	G = f
	H = bI
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aW
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto n
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bH
	if bH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aB = az
	goto r
O:
	if S <= 1073741823 {
		goto P
	}
	az = j
	goto m
f:
	bF = 0
	D = bF
	E = bF
	F = T
	G = U
	H = V
	goto b
w:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = m.G31
	if aY == cj {
		goto Q
	}
	ck = m.G30
	if aY != ck {
		goto R
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != 2 {
		w = aZ
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a1 {
		a2 = a0
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a1 + 1
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = cl
S:
	as = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if a3 <= 1073741823 {
		ba = N
		av = as
		bb = a3
		goto y
	}
	x = N
	y = as
z:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		A = x
		B = y
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd == 0 {
		bj = x
		bk = y
		bl = c
		goto A
	}
	A = x
	B = y
g:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	if Q == 0 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bm {
		goto o
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bn
	if bn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	if R == 0 {
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bo {
		goto p
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bp
	if bp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	if g != 0 {
		goto T
	}
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bq + 18571
	cx = m.G16
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, bq+55760, b+16)
	a = m.M
	T = 1025
	U = f
	V = 0
	goto f
h:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	aT = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
		al = aT
		goto c
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU + 1
	al = aV
	goto c
C:
	aP = m.T0[ar].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if aP != 0 {
		f = u
		aW = aO
		aX = ar
		c = aP
		goto w
	}
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		v = u
		goto h
	}
	cg = m.G25
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = Fn1841(m, aQ, ch)
	a = m.M
	if ci != 0 {
		goto U
	}
	T = 1026
	U = u
	V = 0
	goto f
q:
	ce = m.G30
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if am != ce {
		goto V
	}
	if aK <= n {
		v = h
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+12))
	an = *(*int32)(unsafe.Add(a, uint32(cf+n<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	if aL < 1073741824 {
		aN = aL
		ap = an
		goto D
	}
	aq = an
E:
	f = h
	aW = n + 1
	aX = 0
	c = aq
	goto w
L:
	L = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aH
	if l2 != 0 {
		goto W
	}
	T = 1025
	U = L
	V = aH
	goto f
K:
	b3 = m.G5
	if l2 == b3 {
		goto X
	}
	aC = 1025
	if l2 == 0 {
		k = aC
		goto a
	}
	b4 = m.G1
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+32934)
	a = m.M
	k = aC
	goto a
X:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l == 0 {
		aD = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = aD + 85806
		b7 = m.G37
		b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
		b9 = m.Env.PyErr_Format(m, b8, aD+9457, b)
		a = m.M
		k = 1026
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ca = m.G30
	if I == ca {
		goto Y
	}
	cb = m.G31
	if I != cb {
		goto Z
	}
Y:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		am = I
		h = l
		n = aE
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aF + 1
	am = I
	h = l
	n = aE
	goto q
Z:
	J = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if J == 0 {
		k = 1026
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cc)+112))
	if aG != 0 {
		u = J
		aO = -1
		ar = aG
		goto C
	}
	K = 0
	af = K
	ag = K
	ah = 1026
	ai = J
	aj = K
	ak = K
	goto s
W:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aJ != 0 {
		u = L
		aO = aI
		ar = aJ
		goto C
	}
	cd = *(*int32)(unsafe.Add(a, uint32(L)+4))
	am = cd
	h = L
	n = aI
	goto q
D:
	*(*int32)(unsafe.Add(a, uint32(ap))) = aN + 1
	aq = ap
	goto E
V:
	if aK <= n {
		v = h
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h+n<<2+16)))
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		aq = ao
		goto E
	}
	aN = aM
	ap = ao
	goto D
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	v = u
	goto h
A:
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	A = bj
	B = bk
	goto g
R:
	P = 1026
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto aa
	}
	X = P
	Y = 0
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(av))) = bb + 1
	x = ba
	y = av
	goto z
ab:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a8 + 1
ac:
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741824 <= a9 {
		x = O
		y = au
		goto z
	}
	ba = O
	av = au
	bb = a9
	goto y
x:
	if w < 3 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	cm = m.G1
	cn = m.G24
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, cm+94881, b+32)
	a = m.M
	X = 1026
	Y = 0
	goto e
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4 == 2 {
		goto ab
	}
	w = a4
	goto x
ad:
	at = 0
	a5 = 1026
	if w < at {
		X = a5
		Y = at
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	a6 = m.G1
	if w == 1 {
		goto ae
	}
	a7 = 24961
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + a7
	cq = m.G24
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, a6+48057, b+48)
	a = m.M
	X = a5
	Y = at
	goto e
ae:
	a7 = 95378
	goto af
aa:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ct)+112))
	i = m.T0[aw].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if i == 0 {
		bJ = 0
		goto t
	}
	z = m.T0[aw].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if z == 0 {
		bJ = 1
		goto t
	}
	bg = 0
	cu = m.T0[aw].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cv = Fn2080(m, cu, 2)
	a = m.M
	if cv < bg {
		Z = i
		aa = z
		ab = P
		ac = f
		ad = bg
		ae = e
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		A = i
		B = z
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		A = i
		B = z
		goto g
	}
	bj = i
	bk = z
	bl = e
	goto A
T:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = br + 1
ag:
	bs = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[172])))
	ax = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[173])))
	cB = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ax, cB)
	a = m.M
	if C == 0 {
		goto ah
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		o = C
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bt + 1
	o = C
G:
	bw = 1025
	bx = m.Env.PyObject_IsInstance(m, g, o)
	a = m.M
	if bx != -1 {
		goto ai
	}
	D = o
	E = g
	F = bw
	G = f
	H = 0
	goto b
ah:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto aj
	}
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, bu, cD)
	a = m.M
	if cE == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	bv = Fn1813(m, ax)
	a = m.M
	if bv == 0 {
		goto v
	}
	o = bv
	goto G
ai:
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto H
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		goto I
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if bx == 0 {
		goto O
	}
	if 1073741823 < S {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
ak:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	bC = m.Env.PyObject_VectorcallMethod(m, cG, b+72, int32(-2147483647), ay)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	if bC != 0 {
		az = bC
		goto m
	}
	T = bw
	U = f
	V = ay
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	cH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = cH
	goto m
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	bM = m.G1
	if i != 0 {
		goto al
	}
	bN = 24961
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM + bN
	cJ = m.G24
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, bM+48057, b+64)
	a = m.M
	D = i
	E = 0
	F = P
	G = f
	H = aA
	goto b
al:
	bN = 95378
	goto am
M:
	bZ = 0
	Fn2095(m, bZ)
	a = m.M
	b0 = m.G1
	Fn1806(m, b0+31976, k, b0+2056)
	a = m.M
	al = bZ
	goto c
}
func Fn2297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, cc, b, d, L, N, au, O, av, P, aw, Q, ax, R, ay, S int32
	var az, T, aA, U, aB, V, aC, cd, ce, aD, cf, aE, cg, aF, W, aG int32
	var ch, aH, ci, aI, X, aJ, cj, aK, ck, aL, Y, aM, cl, aN, cm, aO int32
	var Z, aP, cn, aQ, co, aR, aa, aS, cp, aT, cq, aU, ab, aV, cr, aW int32
	var cs, aX, ac, aY, ct, aZ, cu, a0, ad, cv, f, cw, cx, cy, g, a1 int32
	var a2, ae, a3, af, a4, ag, a5, ah, a6, ai, a7, aj, a8, ak, a9, h int32
	var ba, bb, al, bc, cz, am, cA, bd, cB, be, an, bf, cC, bg, cD, bh int32
	var ao, bi, cE, bj, cF, bk, ap, bl, cG, bm, cH, bn, aq, bo, cI, bp int32
	var cJ, bq, ar, br, cK, bs, cL, bt, as, bu, cM, bv, cN, bw, at, bx int32
	var cO, by, cP, bz, i, j, k, l, n, o, p, q, cQ, r, s, bA int32
	var bB, t, bC, bD, u, bE, bF, v, bG, bH, w, bI, bJ, x, bK, bL int32
	var y, bM, bN, z, bO, bP, A, bQ, bR, c, cR, bS, bT, bU, cS, cT int32
	var cU, B, bV, bW, C, bX, bY, D, bZ, b0, E, b1, b2, F, b3, b4 int32
	var G, b5, b6, H, b7, b8, I, b9, ca, cb, e int32
	var J, cV, cW, cX, cY, cZ int64
	_, _, _ = cy, cR, cU
	K = 0
	cc = m.G0
	b = cc - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	d = m.G1
	cV = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cZ
	if l3 == K {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8:
		goto D
	case 9:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 37908
	cR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto O
	}
	bS = c + 7248
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	if l2 < 1 {
		goto Q
	}
	bT = 9
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT
	if l2 < 1 {
		goto S
	}
	bU = c + 24961
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU
	cS = m.G10
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, c+94797, b)
	a = m.M
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if B == 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bV {
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bW
	if bW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if C == 0 {
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bX {
		goto f
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bY
	if bY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if D == 0 {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bZ {
		goto g
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b0
	if b0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if E == 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b1 {
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b2
	if b2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if F == 0 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		goto i
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if G == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if H == 0 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b7 {
		goto k
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b8
	if b8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if I == 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b9 {
		goto l
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ca
	if ca != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	cb = m.G1
	Fn2217(m, cb+37891, 129, cb+1688)
	a = m.M
	e = 0
b:
	m.G0 = b + 160
	return e
c:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	r = Fn2298(m, cQ, k, i, l, j, n, o, p, q)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bE {
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bF
	if bF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if v == 0 {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bG {
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bH
	if bH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bI {
		goto q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bJ
	if bJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	x = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if x == 0 {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bK {
		goto r
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bL
	if bL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if y == 0 {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bM {
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	if bN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if z == 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bO {
		goto t
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bP
	if bP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if A == 0 {
		e = r
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		e = r
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bR
	if bR != 0 {
		e = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = r
	goto b
u:
	switch l2 + -1 {
	case 0:
		bb = K
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto K
	case 7:
		goto L
	case 8:
		goto U
	default:
		goto N
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if g == 0 {
		goto a
	}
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
v:
	cd = m.G1
	ce = Fn2269(m, l3, l1+l2<<2, b+64, b+112, l2, L, cd+37908)
	a = m.M
	if ce < 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aD != 0 {
		W = aD
		goto V
	}
	cf = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < aE {
		goto W
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = aE + 1
W:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	W = aF
V:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG != 0 {
		X = aG
		goto X
	}
	ch = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aH {
		goto Y
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = aH + 1
Y:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	X = aI
X:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ != 0 {
		Y = aJ
		goto Z
	}
	cj = m.G12
	aK = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < aK {
		goto aa
	}
	ck = m.G12
	*(*int32)(unsafe.Add(a, uint32(ck))) = aK + 1
aa:
	aL = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	Y = aL
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aM != 0 {
		Z = aM
		goto ab
	}
	cl = m.G11
	aN = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aN {
		goto ac
	}
	cm = m.G11
	*(*int32)(unsafe.Add(a, uint32(cm))) = aN + 1
ac:
	aO = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	Z = aO
ab:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP != 0 {
		aa = aP
		goto ad
	}
	cn = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aQ {
		goto ae
	}
	co = m.G11
	*(*int32)(unsafe.Add(a, uint32(co))) = aQ + 1
ae:
	aR = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	aa = aR
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aS != 0 {
		ab = aS
		goto af
	}
	cp = m.G11
	aT = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aT {
		goto ag
	}
	cq = m.G11
	*(*int32)(unsafe.Add(a, uint32(cq))) = aT + 1
ag:
	aU = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	ab = aU
af:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aV != 0 {
		ac = aV
		goto ah
	}
	cr = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aW {
		goto ai
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = aW + 1
ai:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX
	ac = aX
ah:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aY != 0 {
		ad = aY
		goto aj
	}
	ct = m.G12
	aZ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aZ {
		goto ak
	}
	cu = m.G12
	*(*int32)(unsafe.Add(a, uint32(cu))) = aZ + 1
ak:
	a0 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a0
	ad = a0
aj:
	if l2 != 0 {
		i = X
		j = Z
		k = W
		l = Y
		n = aa
		o = ab
		p = ac
		q = ad
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cv != 0 {
		i = X
		j = Z
		k = W
		l = Y
		n = aa
		o = ab
		p = ac
		q = ad
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 37908
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 95378
	cw = m.G10
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, f+94797, b+32)
	a = m.M
	goto d
w:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aC {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aC + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	goto v
x:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	goto w
y:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aA {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aA + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	goto x
z:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < az {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = az + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	goto y
A:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ay {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ay + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	goto z
B:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ax {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ax + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	goto A
C:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
	goto B
D:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < av {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = av + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = O
	goto C
M:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < au {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = au + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = N
	goto D
E:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bc {
		am = bb
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bc + 1
	cz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	am = cz
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	if am != 0 {
		an = am
		goto av
	}
	cA = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < bd {
		goto aw
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = bd + 1
aw:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	an = be
av:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bf != 0 {
		ao = bf
		goto ax
	}
	cC = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < bg {
		goto ay
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = bg + 1
ay:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bh
	ao = bh
ax:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bi != 0 {
		ap = bi
		goto az
	}
	cE = m.G12
	bj = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < bj {
		goto aA
	}
	cF = m.G12
	*(*int32)(unsafe.Add(a, uint32(cF))) = bj + 1
aA:
	bk = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	ap = bk
az:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bl != 0 {
		aq = bl
		goto aB
	}
	cG = m.G11
	bm = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < bm {
		goto aC
	}
	cH = m.G11
	*(*int32)(unsafe.Add(a, uint32(cH))) = bm + 1
aC:
	bn = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	aq = bn
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bo != 0 {
		ar = bo
		goto aD
	}
	cI = m.G11
	bp = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < bp {
		goto aE
	}
	cJ = m.G11
	*(*int32)(unsafe.Add(a, uint32(cJ))) = bp + 1
aE:
	bq = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	ar = bq
aD:
	br = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if br != 0 {
		as = br
		goto aF
	}
	cK = m.G11
	bs = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < bs {
		goto aG
	}
	cL = m.G11
	*(*int32)(unsafe.Add(a, uint32(cL))) = bs + 1
aG:
	bt = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	as = bt
aF:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bu != 0 {
		at = bu
		goto aH
	}
	cM = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < bv {
		goto aI
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = bv + 1
aI:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bw
	at = bw
aH:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bx != 0 {
		i = ao
		j = aq
		k = an
		l = ap
		n = ar
		o = as
		p = at
		q = bx
		goto c
	}
	cO = m.G12
	by = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < by {
		goto aJ
	}
	cP = m.G12
	*(*int32)(unsafe.Add(a, uint32(cP))) = by + 1
aJ:
	bz = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bz
	i = ao
	j = aq
	k = an
	l = ap
	n = ar
	o = as
	p = at
	q = bz
	goto c
F:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ba + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	bb = h
	goto E
G:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a9 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a9 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	goto F
H:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a8 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a8 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	goto G
I:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a7 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a7 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
	goto H
J:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a6 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a6 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	goto I
K:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a5 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a5 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ag
	goto J
L:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a4 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a4 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = af
	goto K
U:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a3 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a3 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	goto L
O:
	bS = c + 7675
	goto P
Q:
	bT = 1
	goto R
S:
	bU = c + 95378
	goto T
}
func Fn4301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, ce, b, c, cf, cg, au, ch, ci, cj, ck, ab, j, cl, av, ac int32
	var aw, ad, ax, cm, x, y, z, k, ay, cn, co, cp, A, az, aA, aB int32
	var aC, aD, aE, ae, aF, aG, K, aH, aI, aJ, aK, aL, af, p, q, ag int32
	var aM, cq, L, l, h, cr, aN, cs, ct, cu, cv, cw, ah, aO, aP, ai int32
	var cx, aQ, aj, aR, cy, cz, ak, aS, al, aT, aU, cA, am, cB, B, aV int32
	var aW, cC, cD, cE, aX, d, cF, cG, an, ao, aY, aZ, a0, a1, n, r int32
	var a2, a3, cH, cI, cJ, o, a4, N, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, s, O, P, cK, cL, Q, bh, bi, bj, bk, bl, bm int32
	var R, bn, bo, C, D, bp, t, S, bq, br, bs, bt, bu, e, ap, cM int32
	var bv, bw, aq, bx, E, by, ar, bz, F, G, bA, as, bB, bC, bD, bE int32
	var T, bF, bG, bH, bI, bJ, bK, u, U, V, cN, cO, W, bL, bM, bN int32
	var bO, bP, bQ, at, f, i, bR, X, bS, bT, bU, bV, bW, bX, v, w int32
	var Y, bY, bZ, Z, b0, b1, aa, b2, b3, cP, b4, H, I, J, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cQ, cR, cd int32
	var cS int64
	_, _ = cL, cO
	g = 0
	ce = m.G0
	b = ce - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cf {
	case 0:
		goto T
	case 1:
		goto U
	default:
		cd = g
	}
V:
	m.G0 = b + 48
	return cd
C:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cd = cR
	goto V
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4157(m, l0)
	a = m.M
	goto C
D:
	if I == 0 {
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b5 {
		goto e
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b6
	if b6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
e:
	if H == 0 {
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b7 {
		goto f
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b8
	if b8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	if J == 0 {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b9 {
		goto g
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ca
	if ca != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < cc {
		goto b
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cc + 1
	goto b
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Y == 0 {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bY {
		goto h
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bZ
	if bZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Z == 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b0 {
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b1
	if b1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aa == 0 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b2 {
		goto j
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b3
	if b3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	cP = *(*int32)(unsafe.Add(a, uint32(v)+88))
	if cP == 0 {
		goto b
	}
	b4 = m.G1
	Fn4289(m)
	a = m.M
	Fn4144(m, b4+82336, w, b4+2989)
	a = m.M
	goto b
k:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cq = m.G15
	L = 164
	if aM == ag {
		f = l1
		i = L
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	h = *(*int32)(unsafe.Add(a, uint32(cq)))
	if l == h {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cr)+84))
	if aN&67108864 == 0 {
		goto W
	}
	cs = Fn4295(m, l, h)
	a = m.M
	ak = cs
E:
	if ak == 0 {
		f = l1
		i = L
		goto c
	}
l:
	aS = m.G1
	Fn4144(m, aS+81976, 164, aS+2989)
	a = m.M
	Fn4290(m, l1, b+40, b+36, b+32)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aT {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aT + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	aU = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[180])))
	am = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[181])))
	cB = *(*int32)(unsafe.Add(a, uint32(am)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cA, am, cB)
	a = m.M
	if B == 0 {
		goto Y
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		d = B
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aV + 1
	d = B
F:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cG = m.G21
	if cF == cG {
		goto Z
	}
	n = 0
	r = d
	a2 = -2147483648
	a3 = b + 4
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	cH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	cJ = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[182])))
	if o == 0 {
		bc = n
		bd = r
		goto ab
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a4 + 1
ac:
	N = m.Env.PyObject_Vectorcall(m, r, a3, a2, o)
	a = m.M
	if n == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if N != 0 {
		goto ad
	}
	bb = 0
	bc = bb
	bd = bb
ab:
	C = bc
	D = bd
	bp = 166
ae:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	if C == S {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	if D == 0 {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto o
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	bu = *(*int32)(unsafe.Add(a, uint32(t)+92))
	e = *(*int32)(unsafe.Add(a, uint32(bu)))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(bu))) = ap
	if e == ap {
		goto af
	}
	cM = m.G5
	if e != cM {
		goto ag
	}
af:
	if e == 0 {
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto p
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	bz = 0
	F = bz
	G = bz
	bA = ap
ah:
	Fn4290(m, t, b+28, b+24, b+20)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
I:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(t)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bA
	if T == bD {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bF {
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bG
	if bG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	if G == 0 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bH {
		goto r
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bI
	if bI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	if F == 0 {
		goto s
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bJ {
		goto s
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bK
	if bK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if V == 0 {
		goto J
	}
	cN = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if cN == u {
		goto J
	}
	cO = m.Env.PyException_SetTraceback(m, V, u)
	a = m.M
J:
	W = *(*int32)(unsafe.Add(a, uint32(t)+88))
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = V
	if W == 0 {
		goto t
	}
	bL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bL {
		goto t
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bM
	if bM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	if U == 0 {
		goto u
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		goto u
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bO
	if bO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	if u == 0 {
		goto v
	}
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto v
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at
	f = t
	i = bp
c:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = af
	if X == 0 {
		goto w
	}
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bS {
		goto w
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bT
	if bT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	if p == 0 {
		goto x
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		goto x
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	if bV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if q == 0 {
		v = f
		w = i
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bW {
		v = f
		w = i
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	if bX != 0 {
		v = f
		w = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	v = f
	w = i
	goto a
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	if l2 != 0 {
		H = aJ
		I = aK
		J = aL
		goto D
	}
	af = aJ
	p = aK
	q = aL
	goto k
T:
	cg = m.G5
	if l2 == cg {
		goto ai
	}
	au = 162
	if l2 == 0 {
		v = l1
		w = au
		goto a
	}
	ch = m.G1
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	m.Env.PyErr_SetString(m, cj, ch+56311)
	a = m.M
	v = l1
	w = au
	goto a
ai:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ab = ck
aj:
	j = *(*int32)(unsafe.Add(a, uint32(ab)))
	if j == 0 {
		goto ak
	}
	cl = m.G5
	if j != cl {
		goto al
	}
ak:
	av = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if av != 0 {
		ab = av
		goto aj
	}
	ac = 0
	x = ac
	y = ac
	z = ac
am:
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ay + 1
an:
	cS = *(*int64)(unsafe.Add(a, uint32(c)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(cS, int64(32))
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	A = m.Env.PyObject_VectorcallMethod(m, cp, b, int32(-2147483644), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto K
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	if A == aB {
		af = x
		p = y
		q = z
		goto k
	}
	aC = Fn4302(m, l0, A, b+44)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto L
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if aC == 1 {
		goto ao
	}
	if aC != 0 {
		af = x
		p = y
		q = z
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto M
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG
	if aG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	H = x
	I = y
	J = z
	goto D
al:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aw + 1
ap:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
aq:
	cm = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	x = j
	y = ad
	z = cm
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto C
W:
	ct = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+84))
	if -1 < cu {
		goto d
	}
	if -1 < aN {
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if cv&1073741824 == 0 {
		goto d
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if cw&64 == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if ah == 0 {
		goto ar
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if aO < 1 {
		f = l1
		i = L
		goto c
	}
	aP = aO
	ai = ah + 16
as:
	cx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cx == h {
		goto l
	}
	aQ = aP + -1
	if aQ == 0 {
		f = l1
		i = L
		goto c
	}
	aP = aQ
	ai = ai + 4
	goto as
d:
	cz = m.Env.PyErr_GivenExceptionMatches(m, l, h)
	a = m.M
	ak = cz
	goto E
ar:
	aj = l
at:
	if aj == 0 {
		goto au
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aj)+128))
	if aR != h {
		aj = aR
		goto at
	}
	goto l
au:
	cy = m.G18
	ak = base.B2i32(h == cy)
	goto E
N:
	C = bn
	D = 0
	bp = bo
	goto ae
O:
	bn = 0
	bo = 166
	goto N
Y:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto av
	}
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, aW, cD)
	a = m.M
	if cE == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aX = Fn4147(m, am)
	a = m.M
	if aX == 0 {
		goto O
	}
	d = aX
	goto F
Z:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aY {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aY + 1
aw:
	aZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aZ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aZ + 1
ax:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto P
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	n = ao
	r = an
	a2 = 1
	a3 = b
	goto aa
ad:
	be = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < be {
		goto Q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bf
	if bf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Q:
	bg = m.Env.PyThreadState_Get(m)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if P == 0 {
		goto R
	}
	cK = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if cK == s {
		goto R
	}
	cL = m.Env.PyException_SetTraceback(m, P, s)
	a = m.M
R:
	Q = *(*int32)(unsafe.Add(a, uint32(bg)+88))
	*(*int32)(unsafe.Add(a, uint32(bg)+88)) = P
	if Q == 0 {
		goto z
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		goto z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bi
	if bi != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	if O == 0 {
		goto A
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto A
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	if s == 0 {
		goto B
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	bn = R
	bo = 167
	goto N
ag:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bx {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bx + 1
ay:
	E = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if E != 0 {
		goto az
	}
	ar = 0
S:
	F = ar
	G = aq
	bA = e
	goto ah
az:
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		ar = E
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = by + 1
	ar = E
	goto S
}
func Fn4958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, b, av, bR, N, aw, aa, ax, ab, ay, bS, bT, ac, az, ad, aA int32
	var O, bU, bV, bW, bX, bY, aB, ae, af, aC, bZ, aD, aE, ag, u, v int32
	var b0, b1, b2, b3, aF, b4, g, ah, r, b5, ai, s, b6, aG, aj, aH int32
	var ak, aI, b7, h, i, j, aJ, b8, al, b9, y, aK, aL, ca, cb, cc int32
	var aM, t, cd, ce, c, aN, aO, cf, cg, ch, aP, aQ, am, ci, cj, ck int32
	var cl, an, cm, aR, aS, P, cn, co, cp, Q, z, ao, aT, aU, aV, d int32
	var cq, ap, aq, ar, aW, cr, cs, ct, aX, cu, aY, aZ, a0, cv, a1, a2 int32
	var cw, a3, cx, a4, a5, cy, cz, cA, cB, cC, k, a6, w, a7, a8, a9 int32
	var ba, R, bb, bc, bd, be, bf, x, bg, bh, bi, bj, bk, bl, bm, l int32
	var f, bn, cD, cE, bo, bp, as, e, cF, bq, br, cG, cH, cI, cJ, cK int32
	var bs, at, cL, au, bt, cM, cN, bu, S, A, B, bv, n, o, p, q int32
	var T, bw, bx, C, D, E, F, U, by, bz, bA, G, H, I, J, bB int32
	var bC, bD, bE, bF, bG, V, bH, bI, W, bJ, bK, K, X, cO, cP, cQ int32
	var Y, bL, bM, Z, bN, bO, bP, L int32
	var cR int64
	var cS float64
	_, _ = bW, cQ
	bQ = m.G0
	b = bQ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	av = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	cR = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	if l3 == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto v
	}
	aw = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto w
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 44718
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 24961
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, O+94797, b)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Z == 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bN {
		goto k
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bO
	if bO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	bP = m.G1
	Fn4859(m, bP+44708, 23, bP+1878)
	a = m.M
	L = 0
g:
	m.G0 = b + 96
	return L
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Y == 0 {
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bL {
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bM
	if bM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 44718
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 24961
	cO = m.G10
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, X+94797, b+32)
	a = m.M
	goto e
P:
	K = u + 2
	goto a
Q:
	K = u + 3
	goto a
h:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	ai = b5
R:
	s = *(*int32)(unsafe.Add(a, uint32(ai)))
	if s == 0 {
		goto S
	}
	b6 = m.G5
	if s != b6 {
		goto T
	}
S:
	aG = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aG != 0 {
		ai = aG
		goto R
	}
	aj = 0
	h = aj
	i = aj
	j = aj
U:
	aJ = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[186])))
	al = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[187])))
	b9 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, b8, al, b9)
	a = m.M
	if y == 0 {
		goto V
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		t = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	t = y
x:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[188])))
	c = m.Env.PyNumber_Power(m, b4, ce, t)
	a = m.M
	if c == 0 {
		aQ = t
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cg = m.G34
	if cf != cg {
		goto W
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ch&2 != 0 {
		goto X
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aP + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	z = g
Z:
	ao = 52
	aT = m.Env.PyObject_Hash(m, z)
	a = m.M
	if aT == -1 {
		A = c
		B = ao
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto A
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	d = m.Env.PyLong_FromSsize_t(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if d != 0 {
		goto aa
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ap = c
	aq = cq
	ar = 52
ab:
	Fn4963(m, r, i, h, j)
	a = m.M
	if aq != 0 {
		ba = ap
		R = aq
		bb = ar
		goto B
	}
	aW = 0
	n = ap
	o = aW
	p = aW
	q = ar
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if T == 0 {
		C = n
		D = o
		E = p
		F = q
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bw {
		C = n
		D = o
		E = p
		F = q
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bx
	if bx != 0 {
		C = n
		D = o
		E = p
		F = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	C = n
	D = o
	E = p
	F = q
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		goto l
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	if bz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	bA = m.G1
	Fn4859(m, bA+44708, F, bA+1878)
	a = m.M
	G = 0
	H = C
	I = D
	J = E
ac:
	if H == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	if J == 0 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bD {
		goto n
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bE
	if bE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	if I == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if V == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if W == 0 {
		L = G
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bJ {
		L = G
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bK
	if bK != 0 {
		L = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	L = G
	goto g
C:
	aB = (2 - l2) & 3
	if aB == 0 {
		ag = l2
		goto ad
	}
	ae = l2
	af = b + 80 + l2<<2
	aC = aB
ae:
	bZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if bZ == 0 {
		K = ae
		goto a
	}
	aD = ae + 1
	aE = aC + -1
	if aE != 0 {
		ae = aD
		af = af + 4
		aC = aE
		goto ae
	}
	ag = aD
ad:
	if uint32(l2+1) < 3 {
		goto h
	}
	u = ag
	v = b + 80 + ag<<2
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b0 == 0 {
		K = u
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if b1 != 0 {
		goto ag
	}
	K = u + 1
	goto a
M:
	bX = m.G1
	bY = Fn4959(m, l3, aw, b+64, b+80, l2, N, bX+44718)
	a = m.M
	if bY < 0 {
		goto e
	}
	goto C
v:
	if l2 != 2 {
		goto O
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = az + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	goto h
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	bS = m.G1
	bT = Fn4959(m, l3, aw, b+64, b+80, l2, N, bS+44718)
	a = m.M
	if bT < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto C
N:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	goto w
ag:
	b2 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if b2 == 0 {
		goto P
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if b3 == 0 {
		goto Q
	}
	aF = u + 4
	if aF != 2 {
		u = aF
		v = v + 16
		goto af
	}
	goto h
T:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aH + 1
al:
	ak = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aI {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aI + 1
am:
	b7 = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	h = s
	i = ak
	j = b7
	goto U
b:
	Fn4963(m, r, i, h, j)
	a = m.M
	bv = 0
	n = A
	o = bv
	p = bv
	q = B
	goto i
c:
	bn = 0
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[189])))
	bo = Fn4965(m, g, cE)
	a = m.M
	if bn <= bo {
		goto an
	}
	n = l
	o = bn
	p = f
	q = 53
	goto i
ao:
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	x = m.Env.PyLong_FromSsize_t(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	if x == 0 {
		A = c
		B = ao
		goto b
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	if i == bg {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if h == 0 {
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if j == 0 {
		l = c
		f = x
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		l = c
		f = x
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		l = c
		f = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = c
	f = x
	goto c
B:
	bc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
E:
	n = ba
	o = 0
	p = 0
	q = bb
	goto i
aa:
	cr = m.G5
	if d == cr {
		goto ap
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = m.G34
	if cs != ct {
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aX) {
		goto aq
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = cu * (1 - aX&3)
	if aY != 0 {
		goto ar
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		k = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
	k = d
d:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	if k == 0 {
		A = c
		B = ao
		goto b
	}
	w = k
as:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a9 = m.Env.PyObject_Hash(m, w)
	a = m.M
	if a9 != -1 {
		goto ao
	}
	Fn4963(m, r, i, h, j)
	a = m.M
	ba = c
	R = w
	bb = 52
	goto B
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	if Q != 0 {
		z = Q
		goto Z
	}
	A = c
	B = 52
	goto b
W:
	cp = m.Env.PyNumber_Absolute(m, g)
	a = m.M
	Q = cp
	goto G
at:
	an = m.G1
	Fn4859(m, an+44708, 32, an+1878)
	a = m.M
	Fn4962(m, r, b+64, b+92, b+88)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[190])))
	aR = Fn4843(m, cm)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aR != 0 {
		goto au
	}
	ap = 0
	aq = aS
	ar = 35
	goto ab
X:
	cl = Fn4961(m, g)
	a = m.M
	Q = cl
	goto G
y:
	Fn4830(m, aQ)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	ci = m.G24
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = Fn4960(m, r, cj)
	a = m.M
	if ck != 0 {
		goto at
	}
	A = am
	B = 32
	goto b
V:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto av
	}
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aL, cb)
	a = m.M
	if cc == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aM = Fn4855(m, al)
	a = m.M
	if aM != 0 {
		t = aM
		goto x
	}
aw:
	aQ = 0
	goto y
au:
	Fn4830(m, aS)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	cn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4830(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	co = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn4830(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	Fn4963(m, r, i, h, j)
	a = m.M
	l = P
	f = aR
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = c
	goto as
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + 1
	goto t
ax:
	cC = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(a1)*base.I64_extend_i32_s(aY))
	a = m.M
	k = cC
	goto d
ap:
	cA = m.G5
	cB = m.Env.PyNumber_Multiply(m, cA, c)
	a = m.M
	k = cB
	goto d
s:
	cz = Fn4964(m, d, c, 0)
	a = m.M
	k = cz
	goto d
I:
	cx = m.G34
	a4 = *(*int32)(unsafe.Add(a, uint32(cx)+48))
	if a4 == 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if a5 == 0 {
		goto s
	}
	cy = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	k = cy
	goto d
aq:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cw&1 == 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3 < 1073741824 {
		a6 = a3
		goto H
	}
	goto t
ar:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(a0) {
		goto I
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = cv * (1 - a0&3)
	if a1 != 0 {
		goto ax
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a2 {
		goto t
	}
	a6 = a2
	goto H
an:
	if bo == 0 {
		goto ay
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		e = f
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bp + 1
	e = f
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cF = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[188])))
	if e == bq {
		goto az
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cG = m.G34
	if br != cG {
		goto aA
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cH&-6 != 10 {
		goto K
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = base.B2i32(cI == 1)
L:
	if at == 0 {
		goto K
	}
az:
	cL = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[191])))
	bt = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bt {
		S = au
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bt + 1
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[191])))
	S = cN
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	G = S
	H = l
	I = e
	J = f
	goto ac
ay:
	as = m.Env.PyNumber_Negative(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	if as == 0 {
		C = l
		D = 0
		E = f
		F = 53
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	e = as
	goto J
K:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		S = e
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bu + 1
	S = e
	goto u
aA:
	cJ = m.G33
	if br == cJ {
		cS = *(*float64)(unsafe.Add(a, uint32(e)+8))
		at = base.F64_eq(cS, float64(-1))
		goto L
	}
	cK = m.Env.PyObject_RichCompare(m, e, bq, int32(2))
	a = m.M
	bs = Fn4966(m, cK)
	a = m.M
	if 0 <= bs {
		at = bs
		goto L
	}
	n = l
	o = e
	p = f
	q = 54
	goto i
}
func Fn5365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, bQ, b, bR, ae, af, av, ag, bS, bT, q, Q, bU, bV, bW, R int32
	var aw, i, ah, ax, bX, k, bY, ay, bZ, az, b0, S, b1, b2, b3, aA int32
	var aB, b4, e, b5, aC, b6, aD, b7, b8, c, b9, aE, ca, aF, cb, cc int32
	var r, F, ai, aG, aH, d, cd, aI, ce, aJ, cf, y, aK, cg, ch, ci int32
	var cj, ck, cl, aL, cm, aM, cn, co, z, aN, aO, T, aj, cp, cq, cr int32
	var aP, aQ, cs, ct, s, aR, aS, aT, aU, ak, cu, aV, aW, cv, aX, cw int32
	var aY, cx, cy, n, aZ, U, a0, cz, a1, a2, o, cA, cB, a3, a4, a5 int32
	var a6, al, am, a7, a8, t, a9, cC, G, cD, cE, cF, cG, cH, A, ba int32
	var bb, bc, bd, cI, H, be, bf, bg, bh, bi, bj, an, cJ, bk, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, V, j, ao, cV, bl, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, W, l, bm, c7, c8, p, ap int32
	var c9, da, db, bn, dc, dd, de, bo, aq, ar, as, at, bp, X, bq, br int32
	var bs, bt, bu, bv, u, B, C, D, E, bw, bx, Y, Z, aa, ab, by int32
	var bz, I, J, K, L, N, O, bA, bB, bC, bD, f, g, h, bE, v int32
	var w, x, bF, bG, bH, bI, bJ, bK, bL, bM, ac, bN, bO, bP, P int32
	var df, ad int64
	_, _, _, _, _ = bW, b3, cf, ck, cA
	au = 0
	bQ = m.G0
	b = bQ - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	bR = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = df
	if l3 == au {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto b
	}
	if ae == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S + 31994
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S + 95378
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, S+94797, b+16)
	a = m.M
b:
	bP = m.G1
	Fn5134(m, bP+31984, 359, bP+2003)
	a = m.M
	P = 0
c:
	m.G0 = b + 112
	return P
n:
	if e != 0 {
		goto J
	}
	bC = 361
K:
	bD = 0
	f = bD
	g = bC
	h = bD
a:
	bE = m.G1
	Fn5134(m, bE+31984, g, bE+2003)
	a = m.M
	v = f
	w = 0
	x = h
e:
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if e == 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if v == 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bJ {
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bK
	if bK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	if x == 0 {
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto h
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bM
	if bM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		P = w
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bN {
		P = w
		goto c
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bO
	if bO != 0 {
		P = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	P = w
	goto c
L:
	b4 = m.Env.PyObject_GetAttr(m, k, ay)
	a = m.M
	e = b4
	goto n
M:
	if q == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
i:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ax {
		k = ah
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ax + 1
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = bX
N:
	bY = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[193])))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if az == 0 {
		goto L
	}
	b0 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, k, ay)
	a = m.M
	e = b0
	goto n
l:
	if l2 != 1 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aw {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aw + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	i = R
	goto i
m:
	ag = 0
	bS = m.G1
	bT = Fn5294(m, l3, l1+l2<<2, b+80, ag, b+76, l2, ae, bS+31994, ag)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bT < ag {
		goto M
	}
	if l2 != 0 {
		i = q
		goto i
	}
	if q != 0 {
		i = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 31994
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q + 95378
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, Q+94797, b+48)
	a = m.M
	goto b
H:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < av {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = av + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	goto m
J:
	b5 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[194])))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aD == 0 {
		goto Q
	}
	b7 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, k, aC)
	a = m.M
	c = b7
R:
	if c != 0 {
		goto S
	}
	bC = 362
	goto K
Q:
	b8 = m.Env.PyObject_GetAttr(m, k, aC)
	a = m.M
	c = b8
	goto R
S:
	b9 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[195])))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aF == 0 {
		goto T
	}
	cb = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, i, aE)
	a = m.M
	r = cb
U:
	if r != 0 {
		goto V
	}
	f = c
	g = 363
	h = 0
	goto a
T:
	cc = m.Env.PyObject_GetAttr(m, i, aE)
	a = m.M
	r = cc
	goto U
V:
	F = m.Env.PyObject_Repr(m, r)
	a = m.M
	if F != 0 {
		goto W
	}
	ai = 0
	u = r
	B = ai
	C = 363
	D = ai
	E = ai
d:
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto p
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	if E == 0 {
		I = B
		J = C
		K = D
		goto j
	}
	Y = B
	Z = C
	aa = D
	ab = E
X:
	by = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < by {
		I = Y
		J = Z
		K = aa
		goto j
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bz
	if bz != 0 {
		I = Y
		J = Z
		K = aa
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	I = Y
	J = Z
	K = aa
j:
	if I == 0 {
		f = c
		g = J
		h = K
		goto a
	}
	L = I
	N = J
	O = K
q:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		f = c
		g = N
		h = O
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		f = c
		g = N
		h = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	f = c
	g = N
	h = O
	goto a
W:
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d == 0 {
		goto Y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cd))) = F
	aI = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[196])))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[197])))
	cf = m.Env.PyObject_GetOptionalAttr(m, ce, aJ, b+80)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y != 0 {
		goto Z
	}
	aK = 364
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg != 0 {
		f = c
		g = aK
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	ch = m.G1
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, ch+64208, b)
	a = m.M
	f = c
	g = aK
	h = d
	goto a
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bi {
		goto s
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	if bj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cJ = m.G20
	if an != cJ {
		goto ab
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		j = e
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bk + 1
	j = e
t:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = m.G20
	if ao != cV {
		goto ac
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		l = c
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bl + 1
	l = c
u:
	bm = 366
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[201])))
	p = m.Env.PyUnicode_Join(m, c8, d)
	a = m.M
	if p == 0 {
		u = l
		B = j
		C = bm
		D = d
		E = ak
		goto d
	}
	ap = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = da
	db = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	bn = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	dc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	de = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aq = 25
	ar = 31
	as = 2
	at = 7
	bp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	X = Fn5348(m, b+80, 6, dc+dd+de+3, bo<<(uint(aq)%32)>>(uint(ar)%32)+int32(uint32(bo)>>(uint(as)%32))&at|(bn<<(uint(aq)%32)>>(uint(ar)%32)+int32(uint32(bn)>>(uint(as)%32))&at)|(bp<<(uint(aq)%32)>>(uint(ar)%32)+int32(uint32(bp)>>(uint(as)%32))&at))
	a = m.M
	if X != 0 {
		goto ad
	}
	u = l
	B = j
	C = bm
	D = d
	E = p
	goto d
k:
	be = 365
	bf = m.G1
	Fn5134(m, bf+30077, be, bf+2003)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	u = n
	B = 0
	C = be
	D = d
	E = ak
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a9 + 1
ae:
	cC = m.G2
	G = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[205])))
	cE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[206])))
	cF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[207])))
	cG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[208])))
	cH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[209])))
	A = Fn5367(m, cD, cC+2763, cE, t, cF, cG, cH)
	a = m.M
	if A == 0 {
		H = t
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto x
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	cI = m.Env.PyList_Extend(m, d, A)
	a = m.M
	if cI != -1 {
		goto aa
	}
	L = A
	N = 365
	O = d
	goto q
Y:
	al = 363
	am = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		f = c
		g = al
		h = am
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		f = c
		g = al
		h = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	f = c
	g = al
	h = am
	goto a
Z:
	cl = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[198])))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aM == 0 {
		goto af
	}
	cn = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, i, aL)
	a = m.M
	z = cn
ag:
	if z != 0 {
		goto ah
	}
	Y = 0
	Z = 364
	aa = d
	ab = y
	goto X
af:
	co = m.Env.PyObject_GetAttr(m, i, aL)
	a = m.M
	z = co
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aN = b + 84
	aO = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[199])))
	aj = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[200])))
	if aj != cp {
		goto ai
	}
	aP = 24
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(T+aP)))
	if aQ == 0 {
		goto z
	}
	cs = m.T0[aQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, T, aN, -2147483646, 0)
	a = m.M
	s = cs
ak:
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	if s != 0 {
		goto al
	}
	f = c
	g = 364
	h = d
	goto a
z:
	ct = m.Env.PyObject_VectorcallDict(m, T, aN, int32(-2147483646), int32(0))
	a = m.M
	s = ct
	goto ak
ai:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+85)))
	if cq&8 == 0 {
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	aP = cr
	goto aj
al:
	ak = 0
	cu = m.Env.PyList_Extend(m, d, s)
	a = m.M
	if cu == -1 {
		u = s
		B = 0
		C = 364
		D = d
		E = ak
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto C
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	cv = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[210])))
	cw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aY == 0 {
		goto am
	}
	cx = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, i, aX)
	a = m.M
	n = cx
an:
	if n != 0 {
		goto ao
	}
	f = c
	g = 365
	h = d
	goto a
am:
	cy = m.Env.PyObject_GetAttr(m, i, aX)
	a = m.M
	n = cy
	goto an
ao:
	aZ = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[211])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[212])))
	if a0 < 1 {
		goto ap
	}
	cz = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if cz == 36 {
		a1 = m.G1
		a2 = a0 + -1
		*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[212]))) = a2
		o = *(*int32)(unsafe.Add(a, uint32(a1+855796+a2<<2)+2616))
		*(*int32)(unsafe.Add(a, uint32(o)+32)) = 0
		ad = 0
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = ad
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = ad
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = ad
		*(*int64)(unsafe.Add(a, uint32(o))) = ad
		cA = m.Env.PyObject_Init(m, o, U)
		a = m.M
		m.Env.PyObject_GC_Track(m, o)
		a = m.M
		t = o
		goto w
	}
ap:
	cB = *(*int32)(unsafe.Add(a, uint32(U)+152))
	a3 = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, U, 0)
	a = m.M
	if a3 != 0 {
		t = a3
		goto w
	}
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		H = a4
		goto k
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	H = a6
	goto k
ab:
	cK = m.G34
	if an != cK {
		goto aq
	}
	cL = m.G34
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+44))
	cN = m.T0[cM].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	V = cN
D:
	if V != 0 {
		j = V
		goto t
	}
	f = c
	g = 366
	h = d
	goto a
aq:
	cO = m.G33
	if an == cO {
		cP = m.G33
		cQ = *(*int32)(unsafe.Add(a, uint32(cP)+44))
		cR = m.T0[cQ].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		V = cR
		goto D
	}
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[213])))
	cU = m.Env.PyObject_Format(m, e, cT)
	a = m.M
	V = cU
	goto D
ac:
	cW = m.G34
	if ao != cW {
		goto ar
	}
	cX = m.G34
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+44))
	cZ = m.T0[cY].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	W = cZ
E:
	if W != 0 {
		l = W
		goto u
	}
	L = j
	N = 366
	O = d
	goto q
ar:
	c0 = m.G33
	if ao == c0 {
		c1 = m.G33
		c2 = *(*int32)(unsafe.Add(a, uint32(c1)+44))
		c3 = m.T0[c2].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		W = c3
		goto E
	}
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[213])))
	c6 = m.Env.PyObject_Format(m, c, c5)
	a = m.M
	W = c6
	goto E
ad:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bs {
		goto G
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	if bt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(bu <= 1073741823) {
		v = c
		w = X
		x = d
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		v = c
		w = X
		x = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	v = c
	w = X
	x = d
	goto e
}
func Fn7298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cM, c, cN, aQ, cO, cP, cQ, cR, aR, aS, aT, aU, aV, aW, cS, an int32
	var aX, cT, cU, aY, cV, ao, z, aZ, a0, f, a1, cW, cX, A, d, a2 int32
	var a3, ap, a4, cY, cZ, a5, a6, N, a7, c0, aq, O, a8, c1, a9, ar int32
	var ba, bb, B, c2, c3, c4, c5, as, bc, bd, be, c6, c7, c8, P, bf int32
	var Q, bg, at, bh, au, bi, bj, bk, C, D, E, bl, bm, g, bn, bo int32
	var c9, da, R, l, bp, db, q, dc, F, dd, de, bq, br, bs, bt, bu int32
	var bv, b, e, i, df, dg, dh, di, bw, bx, dj, dk, dl, dm, by, bz int32
	var av, dn, bA, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, S, k int32
	var bB, dz, dA, dB, bC, bD, T, bE, bF, bG, bH, j, dC, bI, dD, dE int32
	var dF, aw, r, bJ, bK, bL, dG, bM, bN, U, ax, dH, dI, dJ, bO, bP int32
	var dK, dL, h, bQ, bR, dM, dN, dO, bS, bT, bU, bV, dP, ay, V, bW int32
	var n, dQ, dR, dS, s, dT, dU, W, bX, bY, bZ, b0, b1, b2, dV, az int32
	var b3, dW, dX, G, aA, aB, aC, X, aD, b4, b5, dY, dZ, d0, d1, d2 int32
	var H, b6, b7, b8, b9, ca, aE, aF, aG, cb, o, cc, cd, ce, Y, cf int32
	var cg, ch, ci, cj, aH, aI, aJ, aK, aL, aM, aN, Z, aa, ab, ac, ad int32
	var ae, af, ck, cl, ag, p, ah, ai, aj, ak, cm, cn, aO, aP, co, cp int32
	var al, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, t, u, v, w, x int32
	var y, cA, I, am, cB, J, K, L, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL int32
	_, _, _, _ = c5, c8, dF, d2
	cM = m.G0
	c = cM - 80
	m.G0 = c
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aQ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aQ + 1
W:
	cO = m.G12
	if l1 == cO {
		goto n
	}
	cP = m.G11
	if l1 == cP {
		goto n
	}
	cQ = m.G5
	if l1 != cQ {
		goto X
	}
n:
	cR = m.G12
	aU = base.B2i32(l1 == cR)
Y:
	if aU == 0 {
		goto Z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aV <= 1073741823 {
		goto aa
	}
	f = l1
o:
	a1 = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	A = 0
	d = m.Env.PyObject_VectorcallMethod(m, cX, c+68, int32(-2147483646), A)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if d != 0 {
		goto ab
	}
	ap = 0
	t = ap
	u = f
	v = 710
	w = ap
	x = ap
	y = A
a:
	cA = m.G1
	Fn7008(m, cA+37226, v, cA+4278)
	a = m.M
	I = t
	am = u
	cB = 0
	J = w
	K = x
	L = y
ac:
	if J == 0 {
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cC {
		goto f
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cD
	if cD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	if K == 0 {
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cE {
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cF
	if cF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	if I == 0 {
		goto h
	}
	cG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cG {
		goto h
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cH
	if cH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	if L == 0 {
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cI {
		goto i
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cJ
	if cJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	cK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cK {
		goto q
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cL
	if cL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
q:
	m.G0 = c + 80
	return cB
r:
	t = cv
	u = cw
	v = cx
	w = cy
	x = cz
	y = 0
	goto a
X:
	aR = 0
	aS = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if aR <= aS {
		aU = aS
		goto Y
	}
	aT = 0
	cv = aT
	cw = l1
	cx = 709
	cy = aR
	cz = aT
	goto r
s:
	if 1073741823 < ao {
		goto t
	}
	aZ = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aZ
	if aZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		f = z
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a0 + 1
	f = z
	goto o
Z:
	cS = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[214])))
	aX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aX {
		aY = an
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aX + 1
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[214])))
	aY = cU
ad:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = cV
	z = aY
	goto s
aa:
	aW = aV + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aW
	ao = aW
	z = l1
	goto s
ab:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cY = m.G31
	if a4 == cY {
		goto ae
	}
	cZ = m.G30
	if a4 != cZ {
		goto af
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a5 != 3 {
		B = a5
		goto u
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a7 {
		aq = a6
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a7 + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = c0
ag:
	O = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a8 {
		a9 = aq
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a8 + 1
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = c1
ah:
	ar = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(ar)))
	if ba <= 1073741823 {
		au = ar
		bi = N
		bj = O
		bk = ba
		goto v
	}
	C = ar
	D = N
	E = O
w:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		b = C
		e = D
		i = E
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm == 0 {
		bs = C
		bt = d
		bu = D
		bv = E
		goto x
	}
	b = C
	e = D
	i = E
c:
	df = m.G12
	if e == df {
		goto y
	}
	dg = m.G11
	if e == dg {
		goto y
	}
	dh = m.G5
	if e != dh {
		goto ai
	}
y:
	di = m.G12
	bx = base.B2i32(e == di)
aj:
	if bx != 0 {
		goto ak
	}
	j = b
d:
	dC = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	if dC != 0 {
		goto al
	}
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI + 41953
	dD = m.G16
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, bI+55760, c)
	a = m.M
am:
	aA = 713
	aB = A
z:
	t = j
	u = f
	v = aA
	w = e
	x = i
	y = aB
	goto a
A:
	ct = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ct {
		goto B
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cu
	if cu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	t = cp
	u = f
	v = cq
	w = cr
	x = cs
	y = A
	goto a
j:
	co = 0
	cp = co
	al = d
	cq = aO
	cr = aP
	cs = co
	goto A
e:
	if p == 0 {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cm {
		goto k
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cn
	if cn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	t = ag
	u = f
	v = ah
	w = ai
	x = ak
	y = aj
	goto a
C:
	ck = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ck {
		ag = Z
		p = aa
		ah = ab
		ai = ac
		aj = ad
		ak = af
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cl
	if cl != 0 {
		ag = Z
		p = aa
		ah = ab
		ai = ac
		aj = ad
		ak = af
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ag = Z
	p = aa
	ah = ab
	ai = ac
	aj = ad
	ak = af
	goto e
D:
	aN = 0
	if aL == aN {
		ag = aH
		p = aI
		ah = aJ
		ai = aK
		aj = aN
		ak = aM
		goto e
	}
	Z = aH
	aa = aI
	ab = aJ
	ac = aK
	ad = aN
	ae = aL
	af = aM
	goto C
E:
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ci {
		goto F
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cj
	if cj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
F:
	aH = ch
	aI = cc
	aJ = cd
	aK = ce
	aL = cg
	aM = cf
	goto D
G:
	cb = 710
	o = 0
	if aF == o {
		aH = o
		aI = aE
		aJ = cb
		aK = o
		aL = aG
		aM = o
		goto D
	}
	cc = aE
	cd = cb
	ce = o
	Y = aF
	cf = o
	cg = aG
	ch = o
	goto E
H:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto I
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	aE = b8
	aF = b7
	aG = b6
	goto G
l:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto J
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	dY = Fn7204(m)
	a = m.M
	if dY != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aC
	dZ = m.G1
	d0 = m.G24
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, dZ+48057, c+48)
	a = m.M
an:
	H = 0
	if l == H {
		aE = H
		aF = X
		aG = H
		goto G
	}
	b6 = H
	b7 = X
	b8 = H
	goto H
x:
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	b = bs
	e = bu
	i = bv
	goto c
ao:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto K
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = *(*int32)(unsafe.Add(a, uint32(da)+112))
	l = m.T0[R].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if l != 0 {
		goto ap
	}
	bp = 0
	aC = c9 + 24961
	X = bp
	aD = bp
	goto l
L:
	aO = 710
	aP = 0
	goto j
af:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto ao
	}
	goto L
v:
	*(*int32)(unsafe.Add(a, uint32(au))) = bk + 1
	C = au
	D = bi
	E = bj
	goto w
aq:
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bf {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bf + 1
ar:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bg {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bg + 1
as:
	at = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741824 <= bh {
		C = at
		D = P
		E = Q
		goto w
	}
	au = at
	bi = P
	bj = Q
	bk = bh
	goto v
u:
	if B < 4 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 3
	c2 = m.G1
	c3 = m.G24
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, c2+94881, c+16)
	a = m.M
	goto L
ae:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bb == 3 {
		goto aq
	}
	B = bb
	goto u
at:
	as = 0
	bc = 710
	if B < as {
		aO = bc
		aP = as
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	bd = m.G1
	if B == 1 {
		goto au
	}
	be = 24961
av:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bd + be
	c6 = m.G24
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, bd+48057, c+32)
	a = m.M
	aO = bc
	aP = as
	goto j
au:
	be = 95378
	goto av
ap:
	db = m.G1
	q = m.T0[R].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if q == 0 {
		aC = db + 95378
		X = 0
		aD = 1
		goto l
	}
	dc = m.G1
	F = m.T0[R].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if F == 0 {
		aC = dc + 24961
		X = q
		aD = 2
		goto l
	}
	dd = m.T0[R].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	de = Fn7203(m, dd, 3)
	a = m.M
	if de < 0 {
		b6 = F
		b7 = q
		b8 = g
		goto H
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		b = F
		e = l
		i = q
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		b = F
		e = l
		i = q
		goto c
	}
	bs = F
	bt = g
	bu = l
	bv = q
	goto x
M:
	cv = b
	cw = f
	cx = 711
	cy = e
	cz = i
	goto r
ai:
	bw = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bw < 0 {
		goto M
	}
	bx = bw
	goto aj
ak:
	dj = m.G12
	if b == dj {
		goto N
	}
	dk = m.G11
	if b == dk {
		goto N
	}
	dl = m.G5
	if b != dl {
		goto aw
	}
N:
	dm = m.G12
	bz = base.B2i32(b == dm)
ax:
	if bz != 0 {
		goto ay
	}
	j = b
	goto d
aw:
	by = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if by < 0 {
		goto M
	}
	bz = by
	goto ax
ay:
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dn = m.G20
	if av != dn {
		goto az
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bA {
		k = b
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bA + 1
	k = b
O:
	bB = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dA
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = k
	dB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bC = 2
	bD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	T = Fn7240(m, c+68, 3, dB+bC, bD<<25>>31+int32(uint32(bD)>>(uint(bC)%32))&7)
	a = m.M
	if T != 0 {
		goto aA
	}
	cp = b
	al = k
	cq = 712
	cr = e
	cs = i
	goto A
az:
	do = m.G34
	if av != do {
		goto aB
	}
	dp = m.G34
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+44))
	dr = m.T0[dq].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	S = dr
P:
	if S != 0 {
		k = S
		goto O
	}
	t = b
	u = f
	v = 712
	w = e
	x = i
	y = A
	goto a
aB:
	ds = m.G33
	if av == ds {
		dt = m.G33
		du = *(*int32)(unsafe.Add(a, uint32(dt)+44))
		dv = m.T0[du].(func(*base.Module, int32) int32)(m, b)
		a = m.M
		S = dv
		goto P
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[219])))
	dy = m.Env.PyObject_Format(m, b, dx)
	a = m.M
	S = dy
	goto P
aA:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bG {
		j = T
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bH
	if bH != 0 {
		j = T
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	j = T
	goto d
aC:
	r = m.Env.PyList_New(m, int32(2))
	a = m.M
	if r != 0 {
		goto aD
	}
	bJ = 0
	cc = bJ
	cd = 713
	ce = e
	Y = aw
	cf = i
	cg = bJ
	ch = j
	goto E
al:
	aw = Fn7299(m, e)
	a = m.M
	if aw != 0 {
		goto aC
	}
	goto am
aD:
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bK {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bK + 1
aE:
	bL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(bL))) = j
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = r
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dG
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	bM = c + 60
	bN = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[220])))
	ax = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[221])))
	if ax != dH {
		goto aF
	}
	bO = 24
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(U+bO)))
	if bP == 0 {
		goto R
	}
	dK = m.T0[bP].(func(*base.Module, int32, int32, int32, int32) int32)(m, U, bM, -2147483646, 0)
	a = m.M
	h = dK
aH:
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bQ {
		goto S
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bR
	if bR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	if h != 0 {
		goto aI
	}
	aA = 713
	aB = 0
	goto z
R:
	dL = m.Env.PyObject_VectorcallDict(m, U, bM, int32(-2147483646), int32(0))
	a = m.M
	h = dL
	goto aH
aF:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+85)))
	if dI&8 == 0 {
		goto R
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	bO = dJ
	goto aG
aI:
	dM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dN = m.G30
	if dM != dN {
		goto T
	}
	dO = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, h)
	a = m.M
	if dO == 0 {
		goto T
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if bS <= 1073741823 {
		goto aJ
	}
	n = h
m:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dQ == 0 {
		goto aK
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[222])))
	s = m.Env.PyUnicode_Join(m, dS, n)
	a = m.M
	if s != 0 {
		goto aL
	}
	aA = 714
	aB = n
	goto z
b:
	I = j
	am = f
	cB = G
	J = e
	K = i
	L = n
	goto ac
aK:
	dV = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[214])))
	b3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b3 {
		G = az
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b3 + 1
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[214])))
	G = dX
	goto b
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		G = W
		goto b
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		G = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	G = W
	goto b
U:
	Z = j
	aa = bX
	ab = bY
	ac = e
	ad = bZ
	ae = b0
	af = i
	goto C
V:
	if 1073741823 < ay {
		n = V
		goto m
	}
	bW = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		n = V
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = V
	goto m
T:
	bU = m.Env.PySequence_List(m, h)
	a = m.M
	if bU != 0 {
		goto aN
	}
	bV = 0
	bX = bV
	bY = 713
	bZ = bV
	b0 = h
	goto U
aJ:
	bT = bS + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	ay = bT
	V = h
	goto V
aN:
	dP = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = dP
	V = bU
	goto V
aL:
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[223])))
	W = m.Env.PyUnicode_Concat(m, dU, s)
	a = m.M
	if W != 0 {
		goto aM
	}
	bX = 0
	bY = 714
	bZ = n
	b0 = s
	goto U
}
func Fn8432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, Z, bI, y, aa, J, ab, K, ac, bJ, bK, L, ad, N, ae int32
	var z, bL, bM, bN, bO, bP, af, O, P, ag, bQ, ah, ai, Q, n, o int32
	var bR, bS, bT, bU, aj, c, e, ak, al, am, bV, bW, A, an, ao, ap int32
	var aq, bX, ar, bY, as, bZ, b0, at, au, av, aw, ax, ay, b1, b2, B int32
	var az, aA, aB, aC, b3, aD, b4, b5, b6, aE, h, aF, b7, aG, b8, b9 int32
	var aH, ca, aI, cb, cc, aJ, aK, aL, aM, aN, aO, aP, cd, aQ, aR, d int32
	var R, ce, aS, cf, aT, cg, aU, r, ch, ci, g, cj, S, C, ck, cl int32
	var cm, aV, p, cn, co, s, q, aW, aX, aY, aZ, a0, a1, a2, cp, cq int32
	var T, U, a3, a4, a5, a6, a7, t, V, a8, u, a9, ba, bb, bc, W int32
	var bd, be, bf, cr, cs, i, bg, bh, j, bi, ct, bj, cu, bk, cv, cw int32
	var bl, bm, bn, bo, bp, bq, D, br, X, bs, bt, bu, Y, k, l, bv int32
	var bw, v, bx, f, E, by, bz, F, bA, bB, w, G, cx, cy, cz, H int32
	var bC, bD, I, bE, bF, bG, x int32
	var cA int64
	_, _ = bN, cz
	bH = m.G0
	b = bH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	cA = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cA
	if l3 == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
		goto m
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto n
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 24961
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, z+94797, b)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bG = m.G1
	Fn8063(m, bG+70547, 1269, bG+1558)
	a = m.M
	x = 0
g:
	m.G0 = b + 80
	return x
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 24961
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, G+94797, b+32)
	a = m.M
	goto e
K:
	w = n + 2
	goto c
L:
	w = n + 3
	goto c
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+84))
	if al&16777216 == 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	A = m.Env.PyObject_VectorcallMethod(m, bW, b+64, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if A != 0 {
		goto O
	}
	v = 1287
i:
	bx = m.G1
	Fn8063(m, bx+70547, v, bx+1558)
	a = m.M
	f = 0
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		x = f
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		x = f
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		x = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = f
	goto g
p:
	af = (2 - l2) & 3
	if af == 0 {
		Q = l2
		goto P
	}
	O = l2
	P = b + 56 + l2<<2
	ag = af
Q:
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if bQ == 0 {
		w = O
		goto c
	}
	ah = O + 1
	ai = ag + -1
	if ai != 0 {
		O = ah
		P = P + 4
		ag = ai
		goto Q
	}
	Q = ah
P:
	if uint32(l2+1) < 3 {
		goto h
	}
	n = Q
	o = b + 56 + Q<<2
R:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if bR == 0 {
		w = n
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bS != 0 {
		goto S
	}
	w = n + 1
	goto c
H:
	bO = m.G1
	bP = Fn8248(m, l3, aa, b+64, b+56, l2, y, bO+74495)
	a = m.M
	if bP < 0 {
		goto e
	}
	goto p
m:
	if l2 != 2 {
		goto J
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto h
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	bJ = m.G1
	bK = Fn8248(m, l3, aa, b+64, b+56, l2, y, bJ+74495)
	a = m.M
	if bK < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
I:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto n
S:
	bT = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bT == 0 {
		goto K
	}
	bU = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bU == 0 {
		goto L
	}
	aj = n + 4
	if aj != 2 {
		n = aj
		o = o + 16
		goto R
	}
	goto h
M:
	if al&134217728 == 0 {
		goto X
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ay = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	B = m.Env.PyObject_VectorcallMethod(m, b2, b+64, int32(-2147483645), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if B != 0 {
		goto Z
	}
	v = 1293
	goto i
O:
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	bX = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[229])))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bY)+76))
	if as == 0 {
		goto aa
	}
	bZ = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, e)
	a = m.M
	at = bZ
ab:
	if 0 <= at {
		goto ac
	}
	v = 1288
	goto i
aa:
	b0 = m.Env.PyObject_SetAttr(m, c, ar, e)
	a = m.M
	at = b0
	goto ab
ac:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		f = au
		goto a
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	f = aw
	goto a
d:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		f = k
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = k
	goto a
s:
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	bu = m.G1
	Fn8063(m, bu+70547, br, bu+1558)
	a = m.M
	Y = 0
	if X == Y {
		f = Y
		goto a
	}
	k = Y
	l = X
	goto d
X:
	cd = m.G20
	if ak != cd {
		goto ad
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		d = e
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ + 1
	d = e
u:
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if R&28 != 4 {
		goto ae
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if R&32 == 0 {
		goto af
	}
	if R&64 != 0 {
		goto ag
	}
	aS = 28
ah:
	aT = d + aS
ai:
	cg = m.Env.Memchr(m, aT, int32(47), ce)
	a = m.M
	if cg != 0 {
		goto v
	}
aj:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, cs, b+64, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto w
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if i != 0 {
		goto al
	}
	j = 1302
b:
	bi = m.G1
	Fn8063(m, bi+70547, j, bi+1558)
	a = m.M
	k = 0
	l = d
	goto d
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	b3 = m.G34
	aD = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aD {
		goto am
	}
	b4 = m.G34
	*(*int32)(unsafe.Add(a, uint32(b4))) = aD + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[231])))
	aE = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	h = m.Env.PyObject_VectorcallMethod(m, b6, b+64, int32(-2147483646), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		goto y
	}
	b7 = m.G34
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = aG
	if aG != 0 {
		goto y
	}
	b8 = m.G34
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
y:
	if h == 0 {
		v = 1294
		goto i
	}
	b9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[229])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ca)+76))
	if aI == 0 {
		goto an
	}
	cb = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, c, aH, h)
	a = m.M
	aJ = cb
ao:
	aK = 0
	if aK <= aJ {
		goto ap
	}
	D = h
	br = 1294
	X = aK
	goto s
an:
	cc = m.Env.PyObject_SetAttr(m, c, aH, h)
	a = m.M
	aJ = cc
	goto ao
ap:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		f = aN
		goto a
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	f = aP
	goto a
ad:
	aR = m.Env.PyObject_Str(m, e)
	a = m.M
	if aR != 0 {
		d = aR
		goto u
	}
	v = 1299
	goto i
al:
	ct = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[229])))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cu)+76))
	if bk == 0 {
		goto aq
	}
	cv = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, bj, i)
	a = m.M
	bl = cv
ar:
	if 0 <= bl {
		goto as
	}
	D = i
	br = 1302
	X = d
	goto s
v:
	r = 1301
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[232])))
	g = Fn8058(m, ci)
	a = m.M
	if g == 0 {
		j = r
		goto b
	}
	cj = m.G1
	S = 0
	C = m.Env.PyObject_Repr(m, e)
	a = m.M
	if C == S {
		q = S
		goto A
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[233])))
	cl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cm = m.G20
	if cl == cm {
		p = C
		goto at
	}
	aV = Fn8249(m, C, ck)
	a = m.M
	if aV == 0 {
		q = S
		goto A
	}
	p = aV
at:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[234])))
	s = m.Env.PyUnicode_Concat(m, co, p)
	a = m.M
	if s != 0 {
		goto au
	}
	q = p
A:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if q == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	a0 = m.G1
	Fn8063(m, a0+70547, 1301, a0+1558)
	a = m.M
	k = 0
	l = d
	goto d
ae:
	aU = m.Env.PyUnicode_FindChar(m, d, int32(47), int32(0), int32(2147483647), int32(1))
	a = m.M
	if aU != -2 {
		goto av
	}
	j = 1300
	goto b
af:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aT = cf
	goto ai
ag:
	aS = 20
	goto ah
av:
	if aU < 0 {
		goto aj
	}
	goto v
au:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cq = m.G21
	if cp == cq {
		goto aw
	}
	a7 = b + 68
	t = g
	V = 0
	a8 = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	u = Fn8056(m, t, a7, a8)
	a = m.M
	Fn8022(m, V)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	if u == 0 {
		j = r
		goto b
	}
	W = 0
	Fn8097(m, u, W, W, W)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		j = r
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		j = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = r
	goto b
aw:
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a3 + 1
ay:
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a4 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a4 + 1
az:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	a7 = b + 64
	t = T
	V = U
	a8 = 2
	goto ax
aq:
	cw = m.Env.PyObject_SetAttr(m, c, bj, i)
	a = m.M
	bl = cw
	goto ar
as:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bo = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
		k = bo
		l = d
		goto d
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp + 1
	k = bq
	l = d
	goto d
}
func Fn8448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, b, at, bQ, P, au, ac, av, ad, aw, bR, bS, ae, ax, af, ay int32
	var Q, bT, bU, bV, bW, bX, az, ag, ah, aA, bY, aB, aC, ai, y, z int32
	var bZ, b0, b1, b2, aD, aE, k, l, b3, aj, b4, F, aF, aG, b5, b6 int32
	var b7, aH, g, b8, aI, b9, aJ, ca, cb, h, R, aK, cc, cd, ak, al int32
	var aL, aM, aN, aO, G, A, aP, aQ, e, aR, aS, aT, aU, ce, H, aV int32
	var n, cf, am, o, cg, aW, an, aX, ao, aY, ch, S, p, q, ci, aZ int32
	var cj, a0, ck, cl, i, ap, T, cm, a1, cn, a2, co, cp, r, c, a3 int32
	var a4, a5, a6, cq, cr, cs, ct, a7, a8, aq, ar, a9, ba, s, bb, cu int32
	var bc, cv, bd, cw, cx, j, U, cy, be, cz, bf, cA, cB, t, d, bg int32
	var bh, bi, bj, cC, cD, cE, cF, bk, bl, bm, u, bn, bo, as, f, bp int32
	var V, bq, br, bs, bt, bu, bv, bw, bx, by, B, C, D, E, cG, cH int32
	var cI, W, bz, bA, bB, cJ, bC, cK, cL, I, J, bD, v, w, K, L int32
	var bE, bF, x, X, bG, bH, Y, bI, bJ, N, Z, cM, cN, cO, aa, bK int32
	var bL, ab, bM, bN, bO, O int32
	var cP int64
	_, _ = bV, cO
	bP = m.G0
	b = bP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	at = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	cP = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	if l3 == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
		goto r
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto s
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 69088
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 24961
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, Q+94797, b)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bM {
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bN
	if bN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	bO = m.G1
	Fn8063(m, bO+69034, 1443, bO+1558)
	a = m.M
	O = 0
h:
	m.G0 = b + 80
	return O
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa == 0 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bK {
		goto g
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bL
	if bL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 69088
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 24961
	cM = m.G10
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, Z+94797, b+32)
	a = m.M
	goto f
O:
	N = y + 2
	goto d
P:
	N = y + 3
	goto d
i:
	aE = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[237])))
	aj = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[238])))
	b4 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, b3, aj, b4)
	a = m.M
	if F == 0 {
		goto Q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aF {
		g = F
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aF + 1
	g = F
t:
	b8 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[239])))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aJ == 0 {
		goto R
	}
	ca = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, g, aI)
	a = m.M
	h = ca
S:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto T
	}
	if 1073741823 < R {
		goto u
	}
	aK = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	cc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cd = m.G21
	if cc == cd {
		goto U
	}
	G = h
	A = 0
	aP = b + 68
	aQ = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	e = Fn8056(m, G, aP, aQ)
	a = m.M
	if A == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	if e == 0 {
		goto l
	}
	ce = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[240])))
	if e != H {
		goto W
	}
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aV {
		K = H
		L = e
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aV + 1
	K = H
	L = e
w:
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bE {
		x = K
		goto m
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	if bF != 0 {
		x = K
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	x = K
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bG {
		goto n
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bH
	if bH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		O = x
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bI {
		O = x
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bJ
	if bJ != 0 {
		O = x
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	O = x
	goto h
x:
	az = (2 - l2) & 3
	if az == 0 {
		ai = l2
		goto X
	}
	ag = l2
	ah = b + 56 + l2<<2
	aA = az
Y:
	bY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bY == 0 {
		N = ag
		goto d
	}
	aB = ag + 1
	aC = aA + -1
	if aC != 0 {
		ag = aB
		ah = ah + 4
		aA = aC
		goto Y
	}
	ai = aB
X:
	if uint32(l2+1) < 3 {
		goto i
	}
	y = ai
	z = b + 56 + ai<<2
Z:
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if bZ == 0 {
		N = y
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if b0 != 0 {
		goto aa
	}
	N = y + 1
	goto d
L:
	bW = m.G1
	bX = Fn8248(m, l3, au, b+64, b+56, l2, P, bW+69088)
	a = m.M
	if bX < 0 {
		goto f
	}
	goto x
r:
	if l2 != 2 {
		goto N
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ay {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ay + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	bR = m.G1
	bS = Fn8248(m, l3, au, b+64, b+56, l2, P, bR+69088)
	a = m.M
	if bS < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto x
M:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	goto s
aa:
	b1 = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if b1 == 0 {
		goto O
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if b2 == 0 {
		goto P
	}
	aD = y + 4
	if aD != 2 {
		y = aD
		z = z + 16
		goto Z
	}
	goto i
b:
	if w == 0 {
		x = v
		goto m
	}
	K = v
	L = w
	goto w
e:
	bD = m.G1
	Fn8063(m, bD+69034, J, bD+1558)
	a = m.M
	v = 0
	w = I
	goto b
l:
	I = 0
	J = 1444
	goto e
Q:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto af
	}
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aG, b6)
	a = m.M
	if b7 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aH = Fn8070(m, aj)
	a = m.M
	if aH == 0 {
		goto l
	}
	g = aH
	goto t
R:
	cb = m.Env.PyObject_GetAttr(m, g, aI)
	a = m.M
	h = cb
	goto S
c:
	Fn8022(m, D)
	a = m.M
	Fn8022(m, B)
	a = m.M
	Fn8022(m, C)
	a = m.M
	cG = m.G4
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = Fn8262(m, n, cH)
	a = m.M
	if cI == 0 {
		goto ag
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+88))
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = bz
	if W == bz {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bA {
		goto o
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bB
	if bB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	cJ = m.G11
	bC = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < bC {
		goto ah
	}
	cK = m.G11
	*(*int32)(unsafe.Add(a, uint32(cK))) = bC + 1
ah:
	Fn8256(m, n, p, S, q)
	a = m.M
	cL = m.G11
	v = cL
	w = e
	goto b
y:
	B = 0
	C = bx
	D = ap
	E = by
	goto c
z:
	bx = 0
	by = bw
	goto y
A:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if ba != 0 {
		goto ai
	}
	if 1073741823 < s {
		goto B
	}
	bb = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	cu = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[241])))
	cv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if bd == 0 {
		goto aj
	}
	cw = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, l, bc)
	a = m.M
	j = cw
ak:
	U = 1449
	if j == 0 {
		bw = U
		goto z
	}
	cy = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[241])))
	cz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if bf == 0 {
		goto al
	}
	cA = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, k, be)
	a = m.M
	t = cA
am:
	if t != 0 {
		goto an
	}
	B = j
	C = 0
	D = ap
	E = U
	goto c
T:
	aq = 1444
	ar = 0
	if 1073741823 < R {
		I = ar
		J = aq
		goto e
	}
	a9 = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		I = ar
		J = aq
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	I = ar
	J = aq
	goto e
U:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aL {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aL + 1
ao:
	aM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aM {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aM + 1
ap:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	G = ak
	A = al
	aP = b + 64
	aQ = 3
	goto V
W:
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(n)+92))
	am = cf
aq:
	o = *(*int32)(unsafe.Add(a, uint32(am)))
	if o == 0 {
		goto ar
	}
	cg = m.G5
	if o != cg {
		goto as
	}
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if aW != 0 {
		am = aW
		goto aq
	}
	an = 0
	S = an
	p = an
	q = an
at:
	ci = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[241])))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if a0 == 0 {
		goto au
	}
	ck = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, l, aZ)
	a = m.M
	i = ck
av:
	ap = 0
	T = 1448
	if i == ap {
		bw = T
		goto z
	}
	cm = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[241])))
	cn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a2 == 0 {
		goto aw
	}
	co = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, k, a1)
	a = m.M
	r = co
ax:
	if r == 0 {
		bx = i
		by = T
		goto y
	}
	c = Fn8356(m, i, r)
	a = m.M
	if c != 0 {
		goto ay
	}
	B = 0
	C = i
	D = r
	E = T
	goto c
as:
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aX + 1
az:
	ao = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aY {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aY + 1
aA:
	ch = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	S = o
	p = ao
	q = ch
	goto at
au:
	cl = m.Env.PyObject_GetAttr(m, l, aZ)
	a = m.M
	i = cl
	goto av
aw:
	cp = m.Env.PyObject_GetAttr(m, k, a1)
	a = m.M
	r = cp
	goto ax
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	cq = m.G12
	if c == cq {
		goto F
	}
	cr = m.G11
	if c == cr {
		goto F
	}
	cs = m.G5
	if c != cs {
		goto aB
	}
F:
	ct = m.G12
	ba = base.B2i32(c == ct)
	goto A
aB:
	a7 = 0
	a8 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if a7 <= a8 {
		ba = a8
		goto A
	}
	B = c
	C = a7
	D = 0
	E = T
	goto c
a:
	bp = *(*int32)(unsafe.Add(a, uint32(n)+92))
	V = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = S
	if V == 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bq {
		goto p
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = br
	if br != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	if p == 0 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if q == 0 {
		v = f
		w = e
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		v = f
		w = e
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		v = f
		w = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	v = f
	w = e
	goto b
G:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	f = as
	goto a
al:
	cB = m.Env.PyObject_GetAttr(m, k, be)
	a = m.M
	t = cB
	goto am
ai:
	if 1073741823 < s {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
	if s == 1073741823 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s == 0 {
		as = c
		goto G
	}
	f = c
	goto a
aj:
	cx = m.Env.PyObject_GetAttr(m, l, bc)
	a = m.M
	j = cx
	goto ak
an:
	d = Fn8350(m, j, t)
	a = m.M
	if d == 0 {
		B = j
		C = 0
		D = t
		E = U
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	cC = m.G12
	if d == cC {
		goto J
	}
	cD = m.G11
	if d == cD {
		goto J
	}
	cE = m.G5
	if d != cE {
		goto aC
	}
J:
	cF = m.G12
	bm = base.B2i32(d == cF)
aD:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if bm == 0 {
		goto aE
	}
	if 1073741823 < u {
		goto K
	}
	bn = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bo + 1
	f = e
	goto a
aC:
	bk = 0
	bl = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if bk <= bl {
		bm = bl
		goto aD
	}
	B = bk
	C = d
	D = 0
	E = U
	goto c
aE:
	if 1073741823 < u {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
	if u == 1073741823 {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		f = d
		goto a
	}
	as = d
	goto G
ag:
	Fn8256(m, n, p, S, q)
	a = m.M
	I = e
	J = E
	goto e
}
func Fn8472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b7, b, b8, aa, ab, av, b9, ca, n, O, cb, cc, cd, P, aw int32
	var g, ax, ay, ce, cf, c, az, aA, Q, cg, ch, ci, aB, aC, aD, cj int32
	var ck, aE, aF, R, aG, cl, ac, S, aH, cm, aI, ad, aJ, aK, v, cn int32
	var co, cp, cq, aL, aM, cr, cs, ct, T, aN, U, aO, ae, aP, aQ, af int32
	var aR, aS, w, x, y, aT, aU, e, aV, aW, cu, cv, V, j, aX, cw int32
	var s, cx, z, cy, cz, aY, aZ, a0, a1, a2, a3, f, d, h, cA, cB int32
	var cC, cD, a4, a5, cE, a6, cF, a7, cG, a8, cH, cI, cJ, cK, cL, cM int32
	var a9, ba, cN, cO, bb, bc, cP, ag, cQ, A, bd, be, cR, cS, cT, bf int32
	var i, cU, ah, cV, bg, cW, cX, cY, cZ, t, bh, c0, c1, ai, aj, bi int32
	var bj, bk, bl, u, B, bm, bn, C, bo, bp, bq, br, bs, bt, ak, bu int32
	var bv, k, W, D, E, bw, bx, by, al, am, X, bz, bA, c2, c3, c4 int32
	var c5, c6, F, bB, bC, bD, bE, bF, an, ao, ap, bG, o, bH, bI, bJ int32
	var Y, bK, bL, bM, bN, bO, aq, ar, G, as, H, bP, bQ, bR, bS, bT int32
	var bU, at, I, J, K, L, bV, bW, p, q, r, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, l, Z, b5, b6, N int32
	var c7 int64
	_, _, _, _, _ = cd, ci, cq, ct, c6
	au = 0
	b7 = m.G0
	b = b7 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	b8 = m.G1
	c7 = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c7
	if l3 == au {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto a
	}
	if aa == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 63401
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q + 95378
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, Q+94797, b+48)
	a = m.M
a:
	b3 = m.G1
	Fn8063(m, b3+63383, 1895, b3+1558)
	a = m.M
	N = 0
c:
	m.G0 = b + 112
	return N
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z == 0 {
		N = l
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		N = l
		goto c
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b6
	if b6 != 0 {
		N = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	N = l
	goto c
d:
	b4 = m.G1
	Fn8063(m, b4+63383, 1908, b4+1558)
	a = m.M
	l = 0
	goto b
R:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = m.G31
	if aD == cj {
		goto S
	}
	ck = m.G30
	if aD != ck {
		goto T
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aE != 3 {
		v = aE
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aG {
		ac = aF
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aG + 1
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = cl
U:
	S = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aH {
		aI = ac
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aH + 1
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = cm
V:
	ad = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aJ <= 1073741823 {
		aQ = S
		af = ad
		aR = R
		aS = aJ
		goto t
	}
	w = S
	x = ad
	y = R
u:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		f = w
		d = x
		h = y
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU == 0 {
		a0 = w
		a1 = c
		a2 = x
		a3 = y
		goto v
	}
	f = w
	d = x
	h = y
e:
	cA = m.G12
	if f == cA {
		goto w
	}
	cB = m.G11
	if f == cB {
		goto w
	}
	cC = m.G5
	if f != cC {
		goto W
	}
w:
	cD = m.G12
	a5 = base.B2i32(f == cD)
X:
	if a5 != 0 {
		goto Y
	}
	cE = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < a6 {
		goto Z
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = a6 + 1
Z:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	cG = m.G5
	if 1073741823 < a7 {
		k = cG
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	cH = m.G5
	if a8 != 0 {
		k = cH
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cI = m.G5
	k = cI
h:
	W = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if W != 0 {
		goto aa
	}
	D = k
	E = 1913
f:
	bw = m.G1
	Fn8063(m, bw+63383, E, bw+1558)
	a = m.M
	I = f
	J = D
	K = 0
	L = h
x:
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bV {
		p = I
		q = J
		r = K
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bW
	if bW != 0 {
		p = I
		q = J
		r = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	p = I
	q = J
	r = K
i:
	if p == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if q == 0 {
		l = r
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		l = r
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		l = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = r
	goto b
ab:
	if n == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
k:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
ac:
	ay = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	c = m.Env.PyObject_VectorcallMethod(m, cf, b+104, int32(-2147483646), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if c != 0 {
		goto R
	}
	goto d
q:
	if l2 != 1 {
		goto Q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	g = P
	goto k
r:
	b9 = m.G1
	ca = Fn8248(m, l3, l1+l2<<2, b+104, b+100, l2, aa, b9+63401)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ca < 0 {
		goto ab
	}
	if l2 != 0 {
		g = n
		goto k
	}
	if n != 0 {
		g = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O + 63401
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O + 95378
	cb = m.G10
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, O+94797, b+80)
	a = m.M
	goto a
P:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	goto r
g:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
z:
	if H == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	if G == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	bU = m.G1
	Fn8063(m, bU+63383, bP, bU+1558)
	a = m.M
	at = 0
	if as == at {
		p = aq
		q = ar
		r = at
		goto i
	}
	I = aq
	J = ar
	K = at
	L = as
	goto x
A:
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bN {
		goto B
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bO
	if bO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
B:
	aq = bM
	ar = bI
	G = bH
	as = bJ
	H = bK
	bP = bL
	goto z
C:
	bG = 1908
	o = 0
	if ao == o {
		aq = o
		ar = o
		G = an
		as = o
		H = ap
		bP = bG
		goto z
	}
	bH = an
	bI = o
	bJ = o
	Y = ao
	bK = ap
	bL = bG
	bM = o
	goto A
D:
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto E
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	an = bD
	ao = bC
	ap = bB
	goto C
n:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto F
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	c2 = Fn8323(m)
	a = m.M
	if c2 != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	c3 = m.G1
	c4 = m.G24
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, c3+48057, b+32)
	a = m.M
af:
	F = 0
	if j == F {
		an = F
		ao = X
		ap = F
		goto C
	}
	bB = F
	bC = X
	bD = F
	goto D
v:
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	f = a0
	d = a2
	h = a3
	goto e
T:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto G
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(cv)+112))
	j = m.T0[V].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j != 0 {
		goto ag
	}
	aX = 0
	al = cu + 24961
	am = aX
	X = aX
	goto n
t:
	*(*int32)(unsafe.Add(a, uint32(af))) = aS + 1
	w = aQ
	x = af
	y = aR
	goto u
ah:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aN + 1
ai:
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aO {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aO + 1
aj:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741824 <= aP {
		w = U
		x = ae
		y = T
		goto u
	}
	aQ = U
	af = ae
	aR = T
	aS = aP
	goto t
s:
	if v < 4 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	cn = m.G1
	co = m.G24
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, cn+94881, b)
	a = m.M
	goto g
S:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aK == 3 {
		goto ah
	}
	v = aK
	goto s
ak:
	if v < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	aL = m.G1
	if v == 1 {
		goto al
	}
	aM = 24961
am:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + aM
	cr = m.G24
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, aL+48057, b+16)
	a = m.M
	goto g
al:
	aM = 95378
	goto am
ag:
	cw = m.G1
	s = m.T0[V].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if s == 0 {
		al = cw + 95378
		am = 1
		X = 0
		goto n
	}
	cx = m.G1
	z = m.T0[V].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if z == 0 {
		al = cx + 24961
		am = 2
		X = s
		goto n
	}
	cy = m.T0[V].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cz = Fn8324(m, cy, 3)
	a = m.M
	if !(0 <= cz) {
		bB = z
		bC = s
		bD = e
		goto D
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		f = s
		d = z
		h = j
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		f = s
		d = z
		h = j
		goto e
	}
	a0 = s
	a1 = e
	a2 = z
	a3 = j
	goto v
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bx + 1
an:
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = h
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = by + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = k
	I = f
	J = k
	K = W
	L = h
	goto x
W:
	a4 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= a4 {
		a5 = a4
		goto X
	}
	D = d
	E = 1909
	goto f
Y:
	cJ = m.G12
	if d == cJ {
		goto H
	}
	cK = m.G11
	if d == cK {
		goto H
	}
	cL = m.G5
	if d != cL {
		goto ap
	}
H:
	cM = m.G12
	ba = base.B2i32(d == cM)
aq:
	if ba == 0 {
		goto ar
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[243])))
	bb = m.Env.PySequence_Contains(m, d, cO)
	a = m.M
	if bb < 0 {
		goto I
	}
	if bb != 1 {
		k = d
		goto h
	}
ar:
	bc = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[237])))
	ag = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[232])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ag, cQ)
	a = m.M
	if A == 0 {
		goto as
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		i = A
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bd + 1
	i = A
J:
	cU = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[245])))
	cV = m.G5
	if ah == cV {
		goto at
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(bg)+84))
	cX = m.G20
	if bg == cX {
		goto K
	}
	if cW&268435456 == 0 {
		goto K
	}
at:
	cY = m.Env.PyNumber_Remainder(m, ah, g)
	a = m.M
	t = cY
au:
	if t != 0 {
		goto av
	}
	bh = 0
	bH = bh
	bI = d
	bJ = h
	Y = i
	bK = bh
	bL = 1912
	bM = f
	goto A
I:
	D = d
	E = 1911
	goto f
ap:
	a9 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if a9 < 0 {
		goto I
	}
	ba = a9
	goto aq
L:
	D = d
	E = 1912
	goto f
as:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto aw
	}
	cR = m.G15
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, be, cS)
	a = m.M
	if cT == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	bf = Fn8070(m, ag)
	a = m.M
	if bf == 0 {
		goto L
	}
	i = bf
	goto J
K:
	cZ = m.Env.PyUnicode_Format(m, ah, g)
	a = m.M
	t = cZ
	goto au
av:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c1 = m.G21
	if c0 == c1 {
		goto ax
	}
	u = 0
	B = i
	bm = b + 108
	bn = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	C = Fn8056(m, B, bm, bn)
	a = m.M
	if u == 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bp
	if bp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto M
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		goto N
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bt
	if bt != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	if C == 0 {
		goto p
	}
	ak = 0
	Fn8097(m, C, ak, ak, ak)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto p
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	D = d
	E = 1912
	goto f
ax:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bi {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bi + 1
az:
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bj {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bj + 1
aA:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto O
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	u = aj
	B = ai
	bm = b + 104
	bn = 2
	goto ay
}
func Fn8502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, b, at, bQ, L, au, aa, av, ab, aw, bR, bS, ac, ax, ad, ay int32
	var N, bT, bU, bV, bW, bX, az, ae, af, aA, bY, aB, aC, ag, y, z int32
	var bZ, b0, b1, b2, aD, aE, n, o, b3, ah, b4, F, aF, aG, b5, b6 int32
	var b7, aH, g, b8, aI, b9, aJ, ca, cb, h, O, aK, cc, cd, ai, aj int32
	var aL, aM, aN, aO, G, A, aP, aQ, c, aR, aS, aT, aU, ce, cf, aV int32
	var aW, p, cg, ak, q, ch, aX, al, aY, am, aZ, ci, P, r, s, cj int32
	var a0, ck, a1, cl, cm, i, an, Q, cn, a2, co, a3, cp, cq, t, d int32
	var a4, a5, a6, a7, cr, cs, ct, cu, a8, a9, ao, ap, ba, bb, u, bc int32
	var cv, bd, cw, be, cx, cy, j, R, cz, bf, cA, bg, cB, cC, v, e int32
	var bh, bi, bj, bk, cD, cE, cF, cG, bl, bm, bn, w, bo, bp, aq, f int32
	var bq, S, br, bs, bt, bu, bv, bw, bx, by, bz, B, C, D, E, cH int32
	var cI, cJ, T, bA, bB, bC, cK, bD, cL, cM, H, I, bE, x, k, cN int32
	var ar, U, as, bF, l, V, bG, bH, W, bI, bJ, J, X, cO, cP, cQ int32
	var Y, bK, bL, Z, bM, bN, bO, K int32
	var cR int64
	_, _ = bV, cQ
	bP = m.G0
	b = bP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	at = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	cR = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	if l3 == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto f
	}
	if L == 0 {
		goto r
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto s
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 69088
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 24961
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, N+94797, b)
	a = m.M
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bN
	if bN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	bO = m.G1
	Fn8063(m, bO+69003, 2237, bO+1558)
	a = m.M
	K = 0
h:
	m.G0 = b + 80
	return K
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bK {
		goto g
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bL
	if bL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 69088
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 24961
	cO = m.G10
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, X+94797, b+32)
	a = m.M
	goto f
O:
	J = y + 2
	goto d
P:
	J = y + 3
	goto d
i:
	aE = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[237])))
	ah = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[246])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, b3, ah, b4)
	a = m.M
	if F == 0 {
		goto Q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aF {
		g = F
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aF + 1
	g = F
t:
	b8 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[239])))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aJ == 0 {
		goto R
	}
	ca = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, g, aI)
	a = m.M
	h = ca
S:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto T
	}
	if 1073741823 < O {
		goto u
	}
	aK = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	cc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cd = m.G21
	if cc == cd {
		goto U
	}
	G = h
	A = 0
	aP = b + 68
	aQ = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	c = Fn8056(m, G, aP, aQ)
	a = m.M
	if A == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	if c == 0 {
		goto m
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[240])))
	if c != cf {
		goto W
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV <= 1073741823 {
		goto X
	}
	l = c
j:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bG {
		goto n
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bH
	if bH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		K = l
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bI {
		K = l
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bJ
	if bJ != 0 {
		K = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	K = l
	goto h
w:
	az = (2 - l2) & 3
	if az == 0 {
		ag = l2
		goto Y
	}
	ae = l2
	af = b + 56 + l2<<2
	aA = az
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(af)))
	if bY == 0 {
		J = ae
		goto d
	}
	aB = ae + 1
	aC = aA + -1
	if aC != 0 {
		ae = aB
		af = af + 4
		aA = aC
		goto Z
	}
	ag = aB
Y:
	if uint32(l2+1) < 3 {
		goto i
	}
	y = ag
	z = b + 56 + ag<<2
aa:
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if bZ == 0 {
		J = y
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if b0 != 0 {
		goto ab
	}
	J = y + 1
	goto d
L:
	bW = m.G1
	bX = Fn8248(m, l3, au, b+64, b+56, l2, L, bW+69088)
	a = m.M
	if bX < 0 {
		goto f
	}
	goto w
r:
	if l2 != 2 {
		goto N
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ay + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	goto i
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	bR = m.G1
	bS = Fn8248(m, l3, au, b+64, b+56, l2, L, bR+69088)
	a = m.M
	if bS < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto w
M:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto s
ab:
	b1 = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if b1 == 0 {
		goto O
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if b2 == 0 {
		goto P
	}
	aD = y + 4
	if aD != 2 {
		y = aD
		z = z + 16
		goto aa
	}
	goto i
x:
	if 1073741823 < ar {
		l = U
		goto j
	}
	bF = ar + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bF
	if bF != 0 {
		l = U
		goto j
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	l = U
	goto j
b:
	if k == 0 {
		l = x
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = cN
	U = x
	as = k
	goto x
e:
	bE = m.G1
	Fn8063(m, bE+69003, I, bE+1558)
	a = m.M
	x = 0
	k = H
	goto b
m:
	H = 0
	I = 2238
	goto e
Q:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto ag
	}
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aG, b6)
	a = m.M
	if b7 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aH = Fn8070(m, ah)
	a = m.M
	if aH == 0 {
		goto m
	}
	g = aH
	goto t
R:
	cb = m.Env.PyObject_GetAttr(m, g, aI)
	a = m.M
	h = cb
	goto S
c:
	Fn8022(m, D)
	a = m.M
	Fn8022(m, B)
	a = m.M
	Fn8022(m, C)
	a = m.M
	cH = m.G4
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = Fn8262(m, p, cI)
	a = m.M
	if cJ == 0 {
		goto ah
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+88))
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = bA
	if T == bA {
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bB {
		goto o
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bC
	if bC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	cK = m.G11
	bD = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < bD {
		goto ai
	}
	cL = m.G11
	*(*int32)(unsafe.Add(a, uint32(cL))) = bD + 1
ai:
	Fn8256(m, p, r, P, s)
	a = m.M
	cM = m.G11
	x = cM
	k = c
	goto b
y:
	B = 0
	C = by
	D = an
	E = bz
	goto c
z:
	by = 0
	bz = bx
	goto y
A:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if bb != 0 {
		goto aj
	}
	if 1073741823 < u {
		goto B
	}
	bc = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	cv = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[241])))
	cw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if be == 0 {
		goto ak
	}
	cx = m.T0[be].(func(*base.Module, int32, int32) int32)(m, o, bd)
	a = m.M
	j = cx
al:
	R = 2243
	if j == 0 {
		bx = R
		goto z
	}
	cz = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[241])))
	cA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if bg == 0 {
		goto am
	}
	cB = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, n, bf)
	a = m.M
	v = cB
an:
	if v != 0 {
		goto ao
	}
	B = j
	C = 0
	D = an
	E = R
	goto c
T:
	ao = 2238
	ap = 0
	if 1073741823 < O {
		H = ap
		I = ao
		goto e
	}
	ba = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		H = ap
		I = ao
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	H = ap
	I = ao
	goto e
U:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aL {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL + 1
ap:
	aM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aM {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aM + 1
aq:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	G = ai
	A = aj
	aP = b + 64
	aQ = 3
	goto V
W:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(p)+92))
	ak = cg
ar:
	q = *(*int32)(unsafe.Add(a, uint32(ak)))
	if q == 0 {
		goto as
	}
	ch = m.G5
	if q != ch {
		goto at
	}
as:
	aX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aX != 0 {
		ak = aX
		goto ar
	}
	al = 0
	P = al
	r = al
	s = al
au:
	cj = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[241])))
	ck = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if a1 == 0 {
		goto av
	}
	cl = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, o, a0)
	a = m.M
	i = cl
aw:
	an = 0
	Q = 2242
	if i == an {
		bx = Q
		goto z
	}
	cn = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[241])))
	co = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if a3 == 0 {
		goto ax
	}
	cp = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, n, a2)
	a = m.M
	t = cp
ay:
	if t == 0 {
		by = i
		bz = Q
		goto y
	}
	d = Fn8356(m, i, t)
	a = m.M
	if d != 0 {
		goto az
	}
	B = 0
	C = i
	D = t
	E = Q
	goto c
X:
	aW = aV + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	ar = aW
	U = c
	as = c
	goto x
at:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aY + 1
aA:
	am = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aZ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aZ + 1
aB:
	ci = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	P = q
	r = am
	s = ci
	goto au
av:
	cm = m.Env.PyObject_GetAttr(m, o, a0)
	a = m.M
	i = cm
	goto aw
ax:
	cq = m.Env.PyObject_GetAttr(m, n, a2)
	a = m.M
	t = cq
	goto ay
az:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	cr = m.G12
	if d == cr {
		goto F
	}
	cs = m.G11
	if d == cs {
		goto F
	}
	ct = m.G5
	if d != ct {
		goto aC
	}
F:
	cu = m.G12
	bb = base.B2i32(d == cu)
	goto A
aC:
	a8 = 0
	a9 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if a8 <= a9 {
		bb = a9
		goto A
	}
	B = d
	C = a8
	D = 0
	E = Q
	goto c
a:
	bq = *(*int32)(unsafe.Add(a, uint32(p)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = P
	if S == 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto q
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if s == 0 {
		x = f
		k = c
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bv {
		x = f
		k = c
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bw
	if bw != 0 {
		x = f
		k = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	x = f
	k = c
	goto b
G:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	f = aq
	goto a
am:
	cC = m.Env.PyObject_GetAttr(m, n, bf)
	a = m.M
	v = cC
	goto an
aj:
	if 1073741823 < u {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
	if u == 1073741823 {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u == 0 {
		aq = d
		goto G
	}
	f = d
	goto a
ak:
	cy = m.Env.PyObject_GetAttr(m, o, bd)
	a = m.M
	j = cy
	goto al
ao:
	e = Fn8350(m, j, v)
	a = m.M
	if e == 0 {
		B = j
		C = 0
		D = v
		E = R
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto H
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	cD = m.G12
	if e == cD {
		goto J
	}
	cE = m.G11
	if e == cE {
		goto J
	}
	cF = m.G5
	if e != cF {
		goto aD
	}
J:
	cG = m.G12
	bn = base.B2i32(e == cG)
aE:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if bn == 0 {
		goto aF
	}
	if 1073741823 < w {
		goto K
	}
	bo = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
	f = c
	goto a
aD:
	bl = 0
	bm = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bl <= bm {
		bn = bm
		goto aE
	}
	B = bl
	C = e
	D = 0
	E = R
	goto c
aF:
	if 1073741823 < w {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	if w == 1073741823 {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		f = e
		goto a
	}
	aq = e
	goto G
ah:
	Fn8256(m, p, r, P, s)
	a = m.M
	H = c
	I = E
	goto e
}
func Fn10172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bW, b, an, bX, J, ao, W, ap, X, aq, bY, ar, bZ, Y, as, Z int32
	var at, K, b0, b1, b2, b3, au, b4, av, aa, ab, aw, b5, ax, ay, ac int32
	var p, q, b6, b7, b8, b9, az, aA, L, y, ad, aB, ca, aC, aD, z int32
	var cb, cc, aE, aF, aG, aH, aI, i, aJ, e, ae, af, aK, aL, aM, aN int32
	var cd, ce, cf, aO, A, cg, ch, ci, cj, k, B, aP, ck, ag, cl, C int32
	var aQ, aR, cm, cn, co, aS, d, cp, aT, cq, aU, cr, cs, f, N, aV int32
	var ct, cu, ah, ai, aW, aX, aY, aZ, a0, D, r, a1, a2, c, a3, a4 int32
	var a5, a6, cv, cw, cx, cy, a7, a8, a9, ba, cz, cA, cB, cC, bb, bc int32
	var bd, cD, aj, cE, E, be, bf, cF, cG, cH, bg, g, cI, bh, cJ, bi int32
	var cK, cL, h, O, P, F, ak, bj, bk, bl, bm, bn, bo, cM, cN, al int32
	var am, bp, bq, br, bs, s, G, bt, bu, cO, cP, bv, Q, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, t, u, bF, bG, v, w, x, bH, bI, l int32
	var n, bJ, bK, o, j, bL, bM, R, bN, bO, S, bP, bQ, H, T, cQ int32
	var cR, cS, U, bR, bS, V, bT, bU, bV, I int32
	var cT int64
	_, _, _ = b2, cb, cS
	bW = m.G0
	b = bW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	an = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	cT = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cT
	if l3 == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto q
	}
	ao = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto r
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 38266
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 24961
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, K+94797, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	bV = m.G1
	Fn10076(m, bV+38234, 1002, bV+4010)
	a = m.M
	I = 0
f:
	m.G0 = b + 80
	return I
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bR {
		goto e
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bS
	if bS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 38266
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 24961
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, T+94797, b+32)
	a = m.M
	goto d
O:
	H = p + 2
	goto b
P:
	H = p + 3
	goto b
g:
	aA = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[249])))
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[250])))
	if aB < 1 {
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if ca != 12 {
		goto s
	}
	aC = m.G1
	aD = aB + -1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[250]))) = aD
	z = *(*int32)(unsafe.Add(a, uint32(aC+923364+aD<<2)+1312))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	cb = m.Env.PyObject_Init(m, z, L)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	i = z
Q:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ad
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
R:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto S
	}
	ae = 1003
	af = i
t:
	aK = m.G1
	Fn10076(m, aK+38234, ae, aK+4010)
	a = m.M
	o = af
	j = 0
h:
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bL {
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bN {
		goto k
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bO
	if bO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		I = j
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bP {
		I = j
		goto f
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bQ
	if bQ != 0 {
		I = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	I = j
	goto f
v:
	av = (2 - l2) & 3
	if av == 0 {
		ac = l2
		goto T
	}
	aa = l2
	ab = b + 72 + l2<<2
	aw = av
U:
	b5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b5 == 0 {
		H = aa
		goto b
	}
	ax = aa + 1
	ay = aw + -1
	if ay != 0 {
		aa = ax
		ab = ab + 4
		aw = ay
		goto U
	}
	ac = ax
T:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = ac
	q = b + 72 + ac<<2
V:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b6 == 0 {
		H = p
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if b7 != 0 {
		goto W
	}
	H = p + 1
	goto b
L:
	b3 = m.G1
	au = 0
	b4 = Fn10125(m, l3, ao, b+56, b+72, l2, J, b3+38266, au)
	a = m.M
	if b4 < au {
		goto d
	}
	goto v
q:
	if l2 != 2 {
		goto N
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	goto g
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aq + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	bY = m.G1
	ar = 0
	bZ = Fn10125(m, l3, ao, b+56, b+72, l2, J, bY+38266, ar)
	a = m.M
	if bZ < ar {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
M:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto r
W:
	b8 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if b8 == 0 {
		goto O
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if b9 == 0 {
		goto P
	}
	az = p + 4
	if az != 2 {
		p = az
		q = q + 16
		goto V
	}
	goto g
S:
	aL = 0
	aM = 1003
	aN = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[251])))
	ce = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[252])))
	cf = m.Env.PyDict_SetItem(m, e, cd, ce)
	a = m.M
	if aL <= cf {
		goto ab
	}
	O = aL
	P = 0
	F = e
	ak = aM
w:
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto x
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	bl = m.G1
	Fn10076(m, bl+38234, ak, bl+4010)
	a = m.M
	bm = 0
	if P != 0 {
		v = O
		w = P
		x = bm
		goto i
	}
	l = O
	n = bm
l:
	if l == 0 {
		o = i
		j = n
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		o = i
		j = n
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		o = i
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = i
	j = n
	goto h
s:
	cc = *(*int32)(unsafe.Add(a, uint32(L)+152))
	aE = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, L, 0)
	a = m.M
	if aE != 0 {
		i = aE
		goto Q
	}
	aF = 1002
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		ae = aF
		af = aG
		goto t
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	ae = aF
	af = aI
	goto t
i:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bH {
		l = v
		n = x
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bI
	if bI != 0 {
		l = v
		n = x
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = v
	n = x
	goto l
y:
	v = bG
	w = k
	x = 0
	goto i
a:
	bF = m.G1
	Fn10076(m, bF+38234, u, bF+4010)
	a = m.M
	bG = t
	goto y
m:
	t = 0
	u = 1010
	goto a
c:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		v = c
		w = k
		x = bC
		goto i
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	v = c
	w = k
	x = bE
	goto i
ac:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	cM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cN = m.G21
	if cM == cN {
		goto ad
	}
	s = 0
	G = h
	bt = b + 60
	bu = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cP
	bv = 0
	Q = Fn10068(m, G, bt, bu, bv)
	a = m.M
	if s == bv {
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		goto n
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		goto A
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	if bz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if Q != 0 {
		goto af
	}
	t = c
	u = 1013
	goto a
ab:
	aO = 0
	A = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[254])))
	ch = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[255])))
	ci = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[256])))
	cj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[257])))
	k = Fn10073(m, A+787652, aO, cg, i, ch, ci, cj)
	a = m.M
	if k == 0 {
		O = aO
		P = 0
		F = e
		ak = aM
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = e
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	if B == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aP = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[256])))
	ag = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[258])))
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ag, cl)
	a = m.M
	if C == 0 {
		goto ag
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		d = C
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ + 1
	d = C
B:
	cp = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[259])))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aU == 0 {
		goto ah
	}
	cr = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, d, aT)
	a = m.M
	f = cr
ai:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto aj
	}
	if 1073741823 < N {
		goto C
	}
	aV = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	ct = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cu = m.G21
	if ct == cu {
		goto ak
	}
	a0 = b + 60
	D = f
	r = 0
	a1 = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	a2 = 0
	c = Fn10068(m, D, a0, a1, a2)
	a = m.M
	if r == a2 {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	if c == 0 {
		goto m
	}
	cv = m.G12
	if y == cv {
		goto E
	}
	cw = m.G11
	if y == cw {
		goto E
	}
	cx = m.G5
	if y != cx {
		goto am
	}
E:
	cy = m.G12
	ba = base.B2i32(y == cy)
an:
	if ba == 0 {
		goto c
	}
	cz = m.G12
	if c == cz {
		goto F
	}
	cA = m.G11
	if c == cA {
		goto F
	}
	cB = m.G5
	if c != cB {
		goto ao
	}
F:
	cC = m.G12
	bc = base.B2i32(c == cC)
ap:
	if bc != 0 {
		goto c
	}
	bd = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[256])))
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[260])))
	cE = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cD, aj, cE)
	a = m.M
	if E == 0 {
		goto aq
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		g = E
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = be + 1
	g = E
G:
	cI = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[261])))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if bi == 0 {
		goto ar
	}
	cK = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, g, bh)
	a = m.M
	h = cK
as:
	if h != 0 {
		goto ac
	}
	O = c
	P = k
	F = g
	ak = 1013
	goto w
ag:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto at
	}
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aR, cn)
	a = m.M
	if co == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aS = Fn10078(m, ag)
	a = m.M
	if aS == 0 {
		goto m
	}
	d = aS
	goto B
ah:
	cs = m.Env.PyObject_GetAttr(m, d, aT)
	a = m.M
	f = cs
	goto ai
aj:
	if 1073741823 < N {
		goto H
	}
	a8 = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	a9 = m.G1
	Fn10076(m, a9+38234, 1010, a9+4010)
	a = m.M
	bG = 0
	goto y
ak:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aW + 1
au:
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aX {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aX + 1
av:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto I
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	a0 = b + 56
	D = ah
	r = ai
	a1 = 2
	goto al
am:
	a7 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= a7 {
		ba = a7
		goto an
	}
	t = c
	u = 1012
	goto a
ao:
	bb = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bb {
		bc = bb
		goto ap
	}
	t = c
	u = 1012
	goto a
aq:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto J
	}
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, bf, cG)
	a = m.M
	if cH != 0 {
		goto aw
	}
	t = c
	u = 1013
	goto a
J:
	bg = Fn10078(m, aj)
	a = m.M
	if bg != 0 {
		g = bg
		goto G
	}
	t = c
	u = 1013
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ar:
	cL = m.Env.PyObject_GetAttr(m, g, bh)
	a = m.M
	h = cL
	goto as
ad:
	al = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bp {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bp + 1
ax:
	bq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bq {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bq + 1
ay:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto K
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	s = am
	G = al
	bt = b + 56
	bu = 2
	goto ae
af:
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bA {
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bB
	if bB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
}
func Fn10303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, bK, b, al, B, am, S, an, T, ao, U, ap, bL, bM, V, aq int32
	var W, ar, X, as, C, bN, bO, bP, bQ, bR, at, au, Y, Z, bS, aa int32
	var ab, n, o, bT, bU, bV, bW, av, g, aw, ax, ay, f, az, bX, ac int32
	var bY, r, aA, aB, bZ, b0, b1, aC, aD, h, b2, aE, b3, aF, b4, b5 int32
	var j, D, aG, b6, b7, ad, ae, aH, aI, aJ, aK, p, s, aL, aM, aN int32
	var t, aO, aP, aQ, aR, aS, aT, b8, b9, aU, ca, cb, cc, cd, ce, af int32
	var aV, cf, cg, E, ch, aW, ci, aX, cj, c, aY, ck, ag, cl, u, aZ int32
	var a0, cm, cn, co, a1, a2, a3, i, cp, a4, cq, a5, cr, cs, k, F int32
	var a6, ct, cu, ah, ai, a7, a8, a9, ba, q, v, bb, bc, bd, w, be int32
	var bf, bg, bh, bi, bj, cv, cw, bk, cx, cy, cz, cA, cB, bl, cC, cD int32
	var cE, cF, bm, bn, bo, bp, bq, br, bs, d, e, bt, cG, G, H, aj int32
	var bu, x, y, I, J, bv, bw, l, K, bx, by, L, bz, bA, N, bB int32
	var bC, z, O, cH, cI, cJ, P, bD, bE, Q, bF, bG, R, bH, bI, bJ int32
	var A int32
	var cK, cL int64
	_, _ = bP, cJ
	ak = 0
	bK = m.G0
	b = bK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	al = m.G1
	cK = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cL
	if l3 == ak {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto q
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 41505
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 24961
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, C+94797, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bF {
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bG
	if bG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	bJ = m.G1
	Fn10200(m, bJ+41451, 131, bJ+1213)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P == 0 {
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bE
	if bE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 41505
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 24961
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, O+94797, b+32)
	a = m.M
	goto c
K:
	z = o + 2
	goto b
L:
	z = o + 3
	goto b
M:
	z = l2 + Z
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
N:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto O
	}
	az = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[264])))
	ac = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[265])))
	bY = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bX, ac, bY)
	a = m.M
	if r == 0 {
		goto P
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		h = r
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aA + 1
	h = r
t:
	b2 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[266])))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aF == 0 {
		goto Q
	}
	b4 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, h, aE)
	a = m.M
	j = b4
R:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto S
	}
	if 1073741823 < D {
		goto u
	}
	aG = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b7 = m.G21
	if b6 == b7 {
		goto T
	}
	p = 0
	s = j
	aL = b + 68
	aM = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aN = 0
	t = Fn10190(m, s, aL, aM, aN)
	a = m.M
	if p == aN {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if t != 0 {
		goto V
	}
	d = g
	e = 145
a:
	bt = m.G1
	Fn10200(m, bt+41451, e, bt+1213)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	G = 0
	H = d
	aj = cG
W:
	if 1073741823 < aj {
		x = G
		y = H
		goto j
	}
	bu = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		x = G
		y = H
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	x = G
	y = H
j:
	if y == 0 {
		l = x
		goto k
	}
	I = x
	J = y
X:
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bv {
		l = I
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bw
	if bw != 0 {
		l = I
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	l = I
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		A = l
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		A = l
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	if bC != 0 {
		A = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	A = l
	goto e
w:
	at = 3
	au = l2 & at
	if au == at {
		ab = l2
		goto Y
	}
	Y = b + 80 + l2<<2
	Z = 0
Z:
	bS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bS == 0 {
		goto M
	}
	aa = Z + 1
	if au^aa != 3 {
		Y = Y + 4
		Z = aa
		goto Z
	}
	ab = l2 + aa
Y:
	if uint32(l2) < 3 {
		goto f
	}
	n = b + 80 + ab<<2
	o = ab
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if bT == 0 {
		z = o
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bU != 0 {
		goto ab
	}
	z = o + 1
	goto b
H:
	bQ = m.G1
	bR = Fn10285(m, l3, am, b+64, b+80, l2, B, bQ+41505)
	a = m.M
	if bR < 0 {
		goto c
	}
	goto w
q:
	if l2 != 3 {
		goto J
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aq + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	goto f
r:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	bL = m.G1
	bM = Fn10285(m, l3, am, b+64, b+80, l2, B, bL+41505)
	a = m.M
	if bM < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto r
I:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto s
ab:
	bV = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bV == 0 {
		goto K
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bW == 0 {
		goto L
	}
	av = o + 4
	if av != 3 {
		n = n + 16
		o = av
		goto aa
	}
	goto f
O:
	aD = m.G1
	Fn10200(m, aD+41451, 143, aD+1213)
	a = m.M
	I = 0
	J = g
	goto X
P:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto x
	}
	bZ = m.G15
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aB, b0)
	a = m.M
	if b1 != 0 {
		goto ai
	}
	d = g
	e = 145
	goto a
x:
	aC = Fn10203(m, ac)
	a = m.M
	if aC != 0 {
		h = aC
		goto t
	}
	d = g
	e = 145
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
Q:
	b5 = m.Env.PyObject_GetAttr(m, h, aE)
	a = m.M
	j = b5
	goto R
y:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	d = br
	e = bs
	goto a
n:
	cp = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[266])))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if a5 == 0 {
		goto aj
	}
	cr = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, i, a4)
	a = m.M
	k = cr
ak:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		goto al
	}
	if 1073741823 < F {
		goto z
	}
	a6 = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	ct = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cu = m.G21
	if ct == cu {
		goto am
	}
	q = 0
	v = k
	bb = b + 68
	bc = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	bd = 0
	w = Fn10190(m, v, bb, bc, bd)
	a = m.M
	if q == bd {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if w != 0 {
		goto ao
	}
	d = c
	e = 152
	goto a
S:
	if D <= 1073741823 {
		goto ap
	}
	d = g
	e = 145
	goto a
T:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aH {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH + 1
aq:
	aI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aI {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aI + 1
ar:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	p = ae
	s = ad
	aL = b + 64
	aM = 2
	goto U
V:
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	b8 = m.G5
	b9 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[267])))
	if t == b8 {
		goto as
	}
	ca = m.Env.PyDict_SetItem(m, f, aU, ay)
	a = m.M
	if !(0 <= ca) {
		d = g
		e = 146
		goto a
	}
at:
	cd = m.G5
	if g != cd {
		c = g
		goto p
	}
	ce = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[268])))
	aV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aV {
		E = af
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aV + 1
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[268])))
	E = cg
au:
	ch = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aW {
		c = E
		goto p
	}
	ci = m.G5
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = aX
	if aX != 0 {
		c = E
		goto p
	}
	cj = m.G5
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	c = E
p:
	aY = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[264])))
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[269])))
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ag, cl)
	a = m.M
	if u == 0 {
		goto av
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		i = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ + 1
	i = u
	goto n
as:
	cb = m.G5
	cc = m.Env.PyDict_SetItem(m, f, aU, cb)
	a = m.M
	if 0 <= cc {
		goto at
	}
	d = g
	e = 148
	goto a
av:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto D
	}
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, a0, cn)
	a = m.M
	if co != 0 {
		goto aw
	}
	d = c
	e = 152
	goto a
D:
	a1 = Fn10203(m, ag)
	a = m.M
	if a1 != 0 {
		i = a1
		goto n
	}
	d = c
	e = 152
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ap:
	a2 = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	a3 = 145
	if a2 == 0 {
		bq = h
		br = g
		bs = a3
		goto y
	}
	d = g
	e = a3
	goto a
aj:
	cs = m.Env.PyObject_GetAttr(m, i, a4)
	a = m.M
	k = cs
	goto ak
al:
	if F <= 1073741823 {
		goto ax
	}
	d = c
	e = 152
	goto a
am:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a7 + 1
ay:
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a8 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a8 + 1
az:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	q = ai
	v = ah
	bb = b + 64
	bc = 2
	goto an
ao:
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	cv = m.G5
	cw = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[270])))
	if w == cv {
		goto aA
	}
	cx = m.Env.PyDict_SetItem(m, f, bk, c)
	a = m.M
	if !(0 <= cx) {
		d = c
		e = 153
		goto a
	}
aB:
	cA = m.G5
	cB = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[271])))
	if ax != cA {
		goto aC
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[268])))
	cE = m.Env.PyDict_SetItem(m, f, bl, cD)
	a = m.M
	if 0 <= cE {
		goto G
	}
	d = c
	e = 158
	goto a
aA:
	cy = m.G5
	cz = m.Env.PyDict_SetItem(m, f, bk, cy)
	a = m.M
	if 0 <= cz {
		goto aB
	}
	d = c
	e = 155
	goto a
G:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if bm <= 1073741823 {
		goto aD
	}
	x = f
	y = c
	goto j
aC:
	cF = m.Env.PyDict_SetItem(m, f, bl, ax)
	a = m.M
	if 0 <= cF {
		goto G
	}
	d = c
	e = 160
	goto a
aD:
	bn = bm + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	G = f
	H = c
	aj = bn
	goto W
ax:
	bo = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	bp = 152
	if bo != 0 {
		d = c
		e = bp
		goto a
	}
	bq = i
	br = c
	bs = bp
	goto y
}
func Fn10313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bZ, b, ap, b0, D, aq, T, ar, U, as, b1, b2, V, at, W, au int32
	var E, b3, b4, b5, b6, b7, av, X, Y, aw, b8, ax, ay, Z, o, p int32
	var b9, ca, cb, cc, az, cd, aA, e, aa, ce, aB, cf, cg, f, aC, ch int32
	var aD, ci, aE, cj, ck, h, F, cl, aF, cm, aG, cn, co, d, cp, aH int32
	var cq, aI, cr, cs, g, aJ, ct, ab, cu, y, aK, aL, cv, cw, cx, aM int32
	var i, cy, aN, cz, aO, cA, cB, k, G, aP, cC, cD, ac, ad, aQ, aR int32
	var aS, aT, q, aU, l, aV, cE, n, aW, c, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, ae, a5, a6, a7, cF, cG, cH, cI, cJ, cK, cL, cM, H, a8 int32
	var a9, af, cN, I, ba, bb, bc, j, cO, cP, ag, ah, bd, be, bf, bg int32
	var r, z, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, J, K, L, N, ai, aj, ak, al, am, by, s, t, u int32
	var v, an, w, x, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, ao, bP, A, O, bQ, bR, P, bS, bT, B, Q, cQ int32
	var cR, cS, R, bU, bV, S, bW, bX, bY, C int32
	var cT int64
	_, _ = b5, cS
	bZ = m.G0
	b = bZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ap = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	cT = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	if l3 == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto s
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto t
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 9265
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 24961
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, E+94797, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bX
	if bX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	bY = m.G1
	Fn10200(m, bY+8682, 275, bY+1213)
	a = m.M
	C = 0
e:
	m.G0 = b + 80
	return C
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bV
	if bV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 9265
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 24961
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, Q+94797, b+32)
	a = m.M
	goto c
P:
	B = o + 2
	goto a
Q:
	B = o + 3
	goto a
f:
	cd = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[274])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ce = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aB == 0 {
		goto R
	}
	cf = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, aa, aA)
	a = m.M
	f = cf
S:
	aC = 276
	if f == 0 {
		ao = aC
		goto u
	}
	ch = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[275])))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aE == 0 {
		goto T
	}
	cj = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	h = cj
U:
	F = 0
	if h != 0 {
		goto V
	}
	bw = 277
W:
	bx = 0
	J = F
	K = bx
	L = bw
	N = bx
h:
	ai = J
	aj = K
	ak = L
	al = N
	am = 0
v:
	by = 0
	s = by
	t = ai
	u = by
	v = aj
	an = ak
	w = al
	x = am
w:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if h == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto j
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto k
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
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
	if x == 0 {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if u == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	ao = an
u:
	bP = m.G1
	Fn10200(m, bP+8682, ao, bP+1213)
	a = m.M
	A = 0
X:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto p
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		C = A
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		C = A
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		C = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	C = A
	goto e
y:
	av = (2 - l2) & 3
	if av == 0 {
		Z = l2
		goto Y
	}
	X = l2
	Y = b + 56 + l2<<2
	aw = av
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b8 == 0 {
		B = X
		goto a
	}
	ax = X + 1
	ay = aw + -1
	if ay != 0 {
		X = ax
		Y = Y + 4
		aw = ay
		goto Z
	}
	Z = ax
Y:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = Z
	p = b + 56 + Z<<2
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b9 == 0 {
		B = o
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if ca != 0 {
		goto ab
	}
	B = o + 1
	goto a
M:
	b6 = m.G1
	b7 = Fn10285(m, l3, aq, b+64, b+56, l2, D, b6+9265)
	a = m.M
	if b7 < 0 {
		goto c
	}
	goto y
s:
	if l2 != 2 {
		goto O
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto f
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	b1 = m.G1
	b2 = Fn10285(m, l3, aq, b+64, b+56, l2, D, b1+9265)
	a = m.M
	if b2 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto y
N:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto t
ab:
	cb = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cb == 0 {
		goto P
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cc == 0 {
		goto Q
	}
	az = o + 4
	if az != 2 {
		o = az
		p = p + 16
		goto aa
	}
	goto f
R:
	cg = m.Env.PyObject_GetAttr(m, aa, aA)
	a = m.M
	f = cg
	goto S
T:
	ck = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	h = ck
	goto U
V:
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[276])))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aG == 0 {
		goto ag
	}
	cn = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, e, aF)
	a = m.M
	d = cn
ah:
	if d != 0 {
		goto ai
	}
	bw = 278
	goto W
ag:
	co = m.Env.PyObject_GetAttr(m, e, aF)
	a = m.M
	d = co
	goto ah
ai:
	cp = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[277])))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aI == 0 {
		goto aj
	}
	cr = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, e, aH)
	a = m.M
	g = cr
ak:
	if g != 0 {
		goto al
	}
	J = F
	K = d
	L = 279
	N = 0
	goto h
aj:
	cs = m.Env.PyObject_GetAttr(m, e, aH)
	a = m.M
	g = cs
	goto ak
al:
	aJ = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[264])))
	ab = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[278])))
	cu = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ct, ab, cu)
	a = m.M
	if y == 0 {
		goto am
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		i = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	i = y
z:
	cy = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[279])))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aO == 0 {
		goto an
	}
	cA = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, e, aN)
	a = m.M
	k = cA
ao:
	G = 280
	if k != 0 {
		goto ap
	}
	aP = 0
	s = i
	t = F
	u = aP
	v = d
	an = G
	w = g
	x = aP
	goto w
A:
	J = F
	K = d
	L = 280
	N = g
	goto h
am:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto aq
	}
	cv = m.G15
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aL, cw)
	a = m.M
	if cx == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aM = Fn10203(m, ab)
	a = m.M
	if aM == 0 {
		goto A
	}
	i = aM
	goto z
an:
	cB = m.Env.PyObject_GetAttr(m, e, aN)
	a = m.M
	k = cB
	goto ao
ap:
	cC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cD = m.G21
	if cC == cD {
		goto ar
	}
	q = i
	aU = b + 68
	l = 0
	aV = -2147483648
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	cE = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[280])))
	if n == 0 {
		a5 = q
		a6 = k
		a7 = l
		goto at
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aW + 1
au:
	c = m.Env.PyObject_Vectorcall(m, q, aU, aV, n)
	a = m.M
	if l == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	if c != 0 {
		goto av
	}
	ae = 0
	a5 = ae
	a6 = ae
	a7 = ae
at:
	s = a5
	t = 0
	u = a6
	v = d
	an = G
	w = g
	x = a7
	goto w
ar:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	q = ac
	aU = b + 64
	l = ad
	aV = 1
	goto as
av:
	cF = m.G5
	if c == cF {
		cG = m.G1
		cH = m.G10
		cI = *(*int32)(unsafe.Add(a, uint32(cH)))
		m.Env.PyErr_SetString(m, cI, cG+55662)
		a = m.M
		cJ = m.G5
		ai = cJ
		aj = d
		ak = G
		al = g
		am = 0
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = m.G9
	if cK != cL {
		goto ay
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if cM != 1 {
		goto az
	}
	j = c
b:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cP = m.G21
	if cO == cP {
		goto aA
	}
	r = 0
	z = f
	bh = b + 64 | 4
	bi = -2147483645
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bj = m.Env.PyObject_VectorcallDict(m, z, bh, bi, j)
	a = m.M
	if r == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	if bj != 0 {
		A = bj
		goto X
	}
	ao = aC
	goto u
K:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = bc
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	cN = m.G9
	I = Fn10190(m, cN, b+68, -2147483647, af)
	a = m.M
	if I != 0 {
		goto aC
	}
	ai = c
	aj = d
	ak = 276
	al = g
	am = af
	goto v
az:
	H = m.Env.PyDict_Copy(m, c)
	a = m.M
	if H == 0 {
		J = c
		K = d
		L = G
		N = g
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		j = H
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 == 0 {
		bc = H
		goto K
	}
	j = H
	goto b
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		j = I
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		j = I
		goto b
	}
	bc = I
	goto K
aA:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bd {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bd + 1
aD:
	be = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < be {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = be + 1
aE:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto L
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	r = ah
	z = ag
	bh = b + 64
	bi = 4
	goto aB
}
func Fn10318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bZ, b, ap, b0, D, aq, T, ar, U, as, b1, b2, V, at, W, au int32
	var E, b3, b4, b5, b6, b7, av, X, Y, aw, b8, ax, ay, Z, o, p int32
	var b9, ca, cb, cc, az, cd, aA, e, aa, ce, aB, cf, cg, f, aC, ch int32
	var aD, ci, aE, cj, ck, h, F, cl, aF, cm, aG, cn, co, d, cp, aH int32
	var cq, aI, cr, cs, g, aJ, ct, ab, cu, y, aK, aL, cv, cw, cx, aM int32
	var i, cy, aN, cz, aO, cA, cB, k, G, aP, cC, cD, ac, ad, aQ, aR int32
	var aS, aT, q, aU, l, aV, cE, n, aW, c, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, ae, a5, a6, a7, cF, cG, cH, cI, cJ, cK, cL, cM, H, a8 int32
	var a9, af, cN, I, ba, bb, bc, j, cO, cP, ag, ah, bd, be, bf, bg int32
	var r, z, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, J, K, L, N, ai, aj, ak, al, am, by, s, t, u int32
	var v, an, w, x, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, ao, bP, A, O, bQ, bR, P, bS, bT, B, Q, cQ int32
	var cR, cS, R, bU, bV, S, bW, bX, bY, C int32
	var cT int64
	_, _ = b5, cS
	bZ = m.G0
	b = bZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ap = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	cT = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	if l3 == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto s
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto t
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 9265
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 24961
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, E+94797, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bX
	if bX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	bY = m.G1
	Fn10200(m, bY+8763, 338, bY+1213)
	a = m.M
	C = 0
e:
	m.G0 = b + 80
	return C
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bV
	if bV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 9265
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 24961
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, Q+94797, b+32)
	a = m.M
	goto c
P:
	B = o + 2
	goto a
Q:
	B = o + 3
	goto a
f:
	cd = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[281])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ce = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aB == 0 {
		goto R
	}
	cf = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, aa, aA)
	a = m.M
	f = cf
S:
	aC = 339
	if f == 0 {
		ao = aC
		goto u
	}
	ch = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[275])))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aE == 0 {
		goto T
	}
	cj = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	h = cj
U:
	F = 0
	if h != 0 {
		goto V
	}
	bw = 340
W:
	bx = 0
	J = F
	K = bx
	L = bw
	N = bx
h:
	ai = J
	aj = K
	ak = L
	al = N
	am = 0
v:
	by = 0
	s = by
	t = ai
	u = by
	v = aj
	an = ak
	w = al
	x = am
w:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if h == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto j
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto k
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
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
	if x == 0 {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if u == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	ao = an
u:
	bP = m.G1
	Fn10200(m, bP+8763, ao, bP+1213)
	a = m.M
	A = 0
X:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto p
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		C = A
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		C = A
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		C = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	C = A
	goto e
y:
	av = (2 - l2) & 3
	if av == 0 {
		Z = l2
		goto Y
	}
	X = l2
	Y = b + 56 + l2<<2
	aw = av
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b8 == 0 {
		B = X
		goto a
	}
	ax = X + 1
	ay = aw + -1
	if ay != 0 {
		X = ax
		Y = Y + 4
		aw = ay
		goto Z
	}
	Z = ax
Y:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = Z
	p = b + 56 + Z<<2
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b9 == 0 {
		B = o
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if ca != 0 {
		goto ab
	}
	B = o + 1
	goto a
M:
	b6 = m.G1
	b7 = Fn10285(m, l3, aq, b+64, b+56, l2, D, b6+9265)
	a = m.M
	if b7 < 0 {
		goto c
	}
	goto y
s:
	if l2 != 2 {
		goto O
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto f
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	b1 = m.G1
	b2 = Fn10285(m, l3, aq, b+64, b+56, l2, D, b1+9265)
	a = m.M
	if b2 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto y
N:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto t
ab:
	cb = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cb == 0 {
		goto P
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cc == 0 {
		goto Q
	}
	az = o + 4
	if az != 2 {
		o = az
		p = p + 16
		goto aa
	}
	goto f
R:
	cg = m.Env.PyObject_GetAttr(m, aa, aA)
	a = m.M
	f = cg
	goto S
T:
	ck = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	h = ck
	goto U
V:
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[276])))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aG == 0 {
		goto ag
	}
	cn = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, e, aF)
	a = m.M
	d = cn
ah:
	if d != 0 {
		goto ai
	}
	bw = 341
	goto W
ag:
	co = m.Env.PyObject_GetAttr(m, e, aF)
	a = m.M
	d = co
	goto ah
ai:
	cp = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[277])))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aI == 0 {
		goto aj
	}
	cr = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, e, aH)
	a = m.M
	g = cr
ak:
	if g != 0 {
		goto al
	}
	J = F
	K = d
	L = 342
	N = 0
	goto h
aj:
	cs = m.Env.PyObject_GetAttr(m, e, aH)
	a = m.M
	g = cs
	goto ak
al:
	aJ = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[264])))
	ab = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[278])))
	cu = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ct, ab, cu)
	a = m.M
	if y == 0 {
		goto am
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		i = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	i = y
z:
	cy = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[279])))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aO == 0 {
		goto an
	}
	cA = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, e, aN)
	a = m.M
	k = cA
ao:
	G = 343
	if k != 0 {
		goto ap
	}
	aP = 0
	s = i
	t = F
	u = aP
	v = d
	an = G
	w = g
	x = aP
	goto w
A:
	J = F
	K = d
	L = 343
	N = g
	goto h
am:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto aq
	}
	cv = m.G15
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aL, cw)
	a = m.M
	if cx == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aM = Fn10203(m, ab)
	a = m.M
	if aM == 0 {
		goto A
	}
	i = aM
	goto z
an:
	cB = m.Env.PyObject_GetAttr(m, e, aN)
	a = m.M
	k = cB
	goto ao
ap:
	cC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cD = m.G21
	if cC == cD {
		goto ar
	}
	q = i
	aU = b + 68
	l = 0
	aV = -2147483648
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	cE = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[280])))
	if n == 0 {
		a5 = q
		a6 = k
		a7 = l
		goto at
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aW + 1
au:
	c = m.Env.PyObject_Vectorcall(m, q, aU, aV, n)
	a = m.M
	if l == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	if c != 0 {
		goto av
	}
	ae = 0
	a5 = ae
	a6 = ae
	a7 = ae
at:
	s = a5
	t = 0
	u = a6
	v = d
	an = G
	w = g
	x = a7
	goto w
ar:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	q = ac
	aU = b + 64
	l = ad
	aV = 1
	goto as
av:
	cF = m.G5
	if c == cF {
		cG = m.G1
		cH = m.G10
		cI = *(*int32)(unsafe.Add(a, uint32(cH)))
		m.Env.PyErr_SetString(m, cI, cG+55662)
		a = m.M
		cJ = m.G5
		ai = cJ
		aj = d
		ak = G
		al = g
		am = 0
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = m.G9
	if cK != cL {
		goto ay
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if cM != 1 {
		goto az
	}
	j = c
b:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cP = m.G21
	if cO == cP {
		goto aA
	}
	r = 0
	z = f
	bh = b + 64 | 4
	bi = -2147483645
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bj = m.Env.PyObject_VectorcallDict(m, z, bh, bi, j)
	a = m.M
	if r == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	if bj != 0 {
		A = bj
		goto X
	}
	ao = aC
	goto u
K:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = bc
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	cN = m.G9
	I = Fn10190(m, cN, b+68, -2147483647, af)
	a = m.M
	if I != 0 {
		goto aC
	}
	ai = c
	aj = d
	ak = 339
	al = g
	am = af
	goto v
az:
	H = m.Env.PyDict_Copy(m, c)
	a = m.M
	if H == 0 {
		J = c
		K = d
		L = G
		N = g
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		j = H
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 == 0 {
		bc = H
		goto K
	}
	j = H
	goto b
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		j = I
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		j = I
		goto b
	}
	bc = I
	goto K
aA:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bd {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bd + 1
aD:
	be = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < be {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = be + 1
aE:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto L
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	r = ah
	z = ag
	bh = b + 64
	bi = 4
	goto aB
}
func Fn10336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bZ, b, ap, b0, D, aq, T, ar, U, as, b1, b2, V, at, W, au int32
	var E, b3, b4, b5, b6, b7, av, X, Y, aw, b8, ax, ay, Z, o, p int32
	var b9, ca, cb, cc, az, cd, aA, e, aa, ce, aB, cf, cg, f, aC, ch int32
	var aD, ci, aE, cj, ck, h, F, cl, aF, cm, aG, cn, co, d, cp, aH int32
	var cq, aI, cr, cs, g, aJ, ct, ab, cu, y, aK, aL, cv, cw, cx, aM int32
	var i, cy, aN, cz, aO, cA, cB, k, G, aP, cC, cD, ac, ad, aQ, aR int32
	var aS, aT, q, aU, l, aV, cE, n, aW, c, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, ae, a5, a6, a7, cF, cG, cH, cI, cJ, cK, cL, cM, H, a8 int32
	var a9, af, cN, I, ba, bb, bc, j, cO, cP, ag, ah, bd, be, bf, bg int32
	var r, z, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, J, K, L, N, ai, aj, ak, al, am, by, s, t, u int32
	var v, an, w, x, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, ao, bP, A, O, bQ, bR, P, bS, bT, B, Q, cQ int32
	var cR, cS, R, bU, bV, S, bW, bX, bY, C int32
	var cT int64
	_, _ = b5, cS
	bZ = m.G0
	b = bZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ap = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	cT = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	if l3 == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto s
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto t
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 9265
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 24961
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, E+94797, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bX
	if bX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	bY = m.G1
	Fn10200(m, bY+9121, 616, bY+1213)
	a = m.M
	C = 0
e:
	m.G0 = b + 80
	return C
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bV
	if bV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 9265
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 24961
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, Q+94797, b+32)
	a = m.M
	goto c
P:
	B = o + 2
	goto a
Q:
	B = o + 3
	goto a
f:
	cd = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[282])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ce = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aB == 0 {
		goto R
	}
	cf = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, aa, aA)
	a = m.M
	f = cf
S:
	aC = 617
	if f == 0 {
		ao = aC
		goto u
	}
	ch = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[275])))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aE == 0 {
		goto T
	}
	cj = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	h = cj
U:
	F = 0
	if h != 0 {
		goto V
	}
	bw = 618
W:
	bx = 0
	J = F
	K = bx
	L = bw
	N = bx
h:
	ai = J
	aj = K
	ak = L
	al = N
	am = 0
v:
	by = 0
	s = by
	t = ai
	u = by
	v = aj
	an = ak
	w = al
	x = am
w:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if h == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto j
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto k
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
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
	if x == 0 {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if u == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	ao = an
u:
	bP = m.G1
	Fn10200(m, bP+9121, ao, bP+1213)
	a = m.M
	A = 0
X:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto p
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		C = A
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		C = A
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		C = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	C = A
	goto e
y:
	av = (2 - l2) & 3
	if av == 0 {
		Z = l2
		goto Y
	}
	X = l2
	Y = b + 56 + l2<<2
	aw = av
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b8 == 0 {
		B = X
		goto a
	}
	ax = X + 1
	ay = aw + -1
	if ay != 0 {
		X = ax
		Y = Y + 4
		aw = ay
		goto Z
	}
	Z = ax
Y:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = Z
	p = b + 56 + Z<<2
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b9 == 0 {
		B = o
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if ca != 0 {
		goto ab
	}
	B = o + 1
	goto a
M:
	b6 = m.G1
	b7 = Fn10285(m, l3, aq, b+64, b+56, l2, D, b6+9265)
	a = m.M
	if b7 < 0 {
		goto c
	}
	goto y
s:
	if l2 != 2 {
		goto O
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto f
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	b1 = m.G1
	b2 = Fn10285(m, l3, aq, b+64, b+56, l2, D, b1+9265)
	a = m.M
	if b2 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto y
N:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto t
ab:
	cb = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cb == 0 {
		goto P
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cc == 0 {
		goto Q
	}
	az = o + 4
	if az != 2 {
		o = az
		p = p + 16
		goto aa
	}
	goto f
R:
	cg = m.Env.PyObject_GetAttr(m, aa, aA)
	a = m.M
	f = cg
	goto S
T:
	ck = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	h = ck
	goto U
V:
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[276])))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aG == 0 {
		goto ag
	}
	cn = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, e, aF)
	a = m.M
	d = cn
ah:
	if d != 0 {
		goto ai
	}
	bw = 619
	goto W
ag:
	co = m.Env.PyObject_GetAttr(m, e, aF)
	a = m.M
	d = co
	goto ah
ai:
	cp = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[277])))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aI == 0 {
		goto aj
	}
	cr = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, e, aH)
	a = m.M
	g = cr
ak:
	if g != 0 {
		goto al
	}
	J = F
	K = d
	L = 620
	N = 0
	goto h
aj:
	cs = m.Env.PyObject_GetAttr(m, e, aH)
	a = m.M
	g = cs
	goto ak
al:
	aJ = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[264])))
	ab = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[278])))
	cu = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ct, ab, cu)
	a = m.M
	if y == 0 {
		goto am
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		i = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	i = y
z:
	cy = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[279])))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aO == 0 {
		goto an
	}
	cA = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, e, aN)
	a = m.M
	k = cA
ao:
	G = 621
	if k != 0 {
		goto ap
	}
	aP = 0
	s = i
	t = F
	u = aP
	v = d
	an = G
	w = g
	x = aP
	goto w
A:
	J = F
	K = d
	L = 621
	N = g
	goto h
am:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto aq
	}
	cv = m.G15
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aL, cw)
	a = m.M
	if cx == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aM = Fn10203(m, ab)
	a = m.M
	if aM == 0 {
		goto A
	}
	i = aM
	goto z
an:
	cB = m.Env.PyObject_GetAttr(m, e, aN)
	a = m.M
	k = cB
	goto ao
ap:
	cC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cD = m.G21
	if cC == cD {
		goto ar
	}
	q = i
	aU = b + 68
	l = 0
	aV = -2147483648
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	cE = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[280])))
	if n == 0 {
		a5 = q
		a6 = k
		a7 = l
		goto at
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aW + 1
au:
	c = m.Env.PyObject_Vectorcall(m, q, aU, aV, n)
	a = m.M
	if l == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	if c != 0 {
		goto av
	}
	ae = 0
	a5 = ae
	a6 = ae
	a7 = ae
at:
	s = a5
	t = 0
	u = a6
	v = d
	an = G
	w = g
	x = a7
	goto w
ar:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	q = ac
	aU = b + 64
	l = ad
	aV = 1
	goto as
av:
	cF = m.G5
	if c == cF {
		cG = m.G1
		cH = m.G10
		cI = *(*int32)(unsafe.Add(a, uint32(cH)))
		m.Env.PyErr_SetString(m, cI, cG+55662)
		a = m.M
		cJ = m.G5
		ai = cJ
		aj = d
		ak = G
		al = g
		am = 0
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = m.G9
	if cK != cL {
		goto ay
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if cM != 1 {
		goto az
	}
	j = c
b:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cP = m.G21
	if cO == cP {
		goto aA
	}
	r = 0
	z = f
	bh = b + 64 | 4
	bi = -2147483645
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bj = m.Env.PyObject_VectorcallDict(m, z, bh, bi, j)
	a = m.M
	if r == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	if bj != 0 {
		A = bj
		goto X
	}
	ao = aC
	goto u
K:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = bc
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	cN = m.G9
	I = Fn10190(m, cN, b+68, -2147483647, af)
	a = m.M
	if I != 0 {
		goto aC
	}
	ai = c
	aj = d
	ak = 617
	al = g
	am = af
	goto v
az:
	H = m.Env.PyDict_Copy(m, c)
	a = m.M
	if H == 0 {
		J = c
		K = d
		L = G
		N = g
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		j = H
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 == 0 {
		bc = H
		goto K
	}
	j = H
	goto b
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		j = I
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		j = I
		goto b
	}
	bc = I
	goto K
aA:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bd {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bd + 1
aD:
	be = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < be {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = be + 1
aE:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto L
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	r = ah
	z = ag
	bh = b + 64
	bi = 4
	goto aB
}
func Fn10809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, bN, b, c, bO, bP, ag, bQ, bR, bS, h, ah, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, f, ai, b3, b4, N, aj, ak, al, am, O int32
	var an, b5, P, b6, x, ao, ap, b7, b8, b9, Q, q, d, r, s, C int32
	var aq, R, S, T, y, e, ar, as, at, au, ca, cb, cc, cd, av, aw int32
	var ax, ay, az, aA, ce, aB, cf, aC, cg, ch, U, aD, aE, ci, V, cj int32
	var ck, aF, cl, cm, cn, co, t, aG, aH, aI, aJ, aK, aL, aM, g, cp int32
	var cq, D, E, aN, aO, aP, aQ, z, aR, u, aS, cr, cs, ct, cu, cv int32
	var i, aT, aU, aV, aW, aX, aY, aZ, a0, a1, cw, j, a2, a3, k, cx int32
	var a4, a5, a6, v, cy, a7, a8, l, a9, ba, bb, F, cz, bc, n, cA int32
	var G, W, bd, be, bf, bg, w, A, bh, bi, bj, X, bk, bl, bm, bn int32
	var bo, bp, bq, cB, Y, o, cC, br, Z, bs, aa, bt, cD, bu, bv, bw int32
	var ab, bx, by, ac, bz, cE, bA, H, bB, bC, cF, cG, ad, bD, bE, cH int32
	var cI, p, I, bF, bG, J, bH, bI, K, bJ, bK, ae, cJ, bL, L, af int32
	var bM int64
	B = 0
	bN = m.G0
	b = bN - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bO {
	case 0:
		goto J
	case 1:
		goto K
	default:
		af = B
	}
q:
	m.G0 = b + 64
	return af
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10690(m, l0)
	a = m.M
	af = L
	goto q
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bG
	if bG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J == 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bK
	if bK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	ae = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cJ == ae {
		L = ae
		goto d
	}
	bL = m.G1
	Fn10806(m)
	a = m.M
	Fn10677(m, bL+44467, p, bL+4210)
	a = m.M
	L = ae
	goto d
a:
	p = 530
	goto b
r:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cq = m.G21
	if cp == cq {
		goto L
	}
	z = g
	aR = b | 4
	u = 0
	aS = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	cr = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cu
	cv = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[283])))
	if i == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aT + 1
N:
	aU = m.Env.PyObject_Vectorcall(m, z, aR, aS, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	if u == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto t
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a1
	if aU == a1 {
		goto a
	}
	cw = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[284])))
	k = m.Env.X_PyType_Lookup(m, a2, a3)
	a = m.M
	if k == 0 {
		goto O
	}
	cx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cx)+136))
	if a4 != 0 {
		goto P
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		v = k
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a5 + 1
	v = k
u:
	cy = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[285])))
	l = m.Env.X_PyType_Lookup(m, a7, a8)
	a = m.M
	if l == 0 {
		goto Q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+136))
	if ba != 0 {
		goto R
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bb + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	bc = a9
	n = l
T:
	cA = m.G21
	if bc == cA {
		goto U
	}
	w = 0
	A = n
	bh = b + 4
	bi = -2147483648
V:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	X = Fn10663(m, A, bh, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	if w == bj {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bm {
		goto v
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bn
	if bn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo
	if X == bo {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto w
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = cB
W:
	o = *(*int32)(unsafe.Add(a, uint32(Y)))
	if o == 0 {
		goto X
	}
	cC = m.G5
	if o != cC {
		goto Y
	}
X:
	br = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if br != 0 {
		Y = br
		goto W
	}
	Z = 0
	bu = Z
	bv = Z
	bw = Z
Z:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = X
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bx {
		goto x
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = by
	if by != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
x:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bz {
		bA = ac
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bz + 1
	cE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bA = cE
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bv
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = v
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bB {
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bC
	if bC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	af = bA
	goto q
K:
	q = *(*int32)(unsafe.Add(a, uint32(c)+64))
	d = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bM
	r = *(*int32)(unsafe.Add(a, uint32(c)+72))
	s = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = bM
	if l2 != 0 {
		goto ab
	}
	C = 0
	Fn10648(m, C)
	a = m.M
	Fn10648(m, C)
	a = m.M
	Fn10648(m, C)
	a = m.M
	aq = m.G1
	Fn10677(m, aq+44387, 536, aq+4210)
	a = m.M
	Fn10804(m, l1, b+52, b+60, b+56)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if y == C {
		goto l
	}
	e = Fn10712(m, d, y, 0)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto z
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = au
	if au != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if e == 0 {
		goto l
	}
	ca = m.G12
	if e == ca {
		goto A
	}
	cb = m.G11
	if e == cb {
		goto A
	}
	cc = m.G5
	if e != cc {
		goto ac
	}
A:
	cd = m.G12
	U = base.B2i32(e == cd)
ad:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if U < 0 {
		goto l
	}
	if U != 0 {
		goto ae
	}
	ci = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10702(m, ci, R, S, T)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
l:
	Fn10805(m, l1, q, s, r)
	a = m.M
	goto a
J:
	bP = m.G5
	if l2 == bP {
		goto af
	}
	ag = 503
	if l2 == 0 {
		p = ag
		goto b
	}
	bQ = m.G1
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetString(m, bS, bQ+32934)
	a = m.M
	p = ag
	goto b
af:
	h = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + 1
ag:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bU
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b1
	b2 = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	if f == 0 {
		goto ah
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
ai:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[287])))
	N = m.Env.PyObject_VectorcallMethod(m, b4, b, int32(-2147483647), f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto C
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto D
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if N != 0 {
		goto aj
	}
ah:
	p = 519
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = N
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	an = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[288])))
	P = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[289])))
	b6 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b5, P, b6)
	a = m.M
	if x == O {
		goto ak
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	g = x
	goto r
ak:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto E
	}
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, ap, b8)
	a = m.M
	if b9 != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto a
E:
	Q = Fn10680(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	if Q != 0 {
		g = Q
		goto r
	}
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
c:
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		L = aK
		goto d
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	L = aM
	goto d
ae:
	Fn10648(m, R)
	a = m.M
	Fn10648(m, S)
	a = m.M
	Fn10648(m, T)
	a = m.M
	Fn10805(m, l1, q, s, r)
	a = m.M
	goto c
m:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto F
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if t == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
an:
	cj = m.G1
	ck = m.Env.Py_EnterRecursiveCall(m, cj+12646)
	a = m.M
	if ck != 0 {
		goto G
	}
	aF = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, d, aB, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aF != 0 {
		t = aF
		goto m
	}
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl != 0 {
		goto G
	}
	cm = m.G1
	cn = m.G14
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+45831)
	a = m.M
G:
	t = 0
	goto m
ac:
	ch = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	U = ch
	goto ad
ab:
	if q == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if s == 0 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if d == 0 {
		goto c
	}
	ce = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[290])))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cf)+64))
	if aC != 0 {
		goto an
	}
	cg = m.Env.PyObject_Call(m, d, aB, int32(0))
	a = m.M
	t = cg
	goto m
L:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aN + 1
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aO + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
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
	z = E
	aR = b
	u = D
	aS = 2
	goto M
O:
	cH = m.G4
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	m.Env.PyErr_SetObject(m, cI, a3)
	a = m.M
	goto a
P:
	a6 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, k, j, a2)
	a = m.M
	if a6 == 0 {
		goto a
	}
	v = a6
	goto u
j:
	ad = 530
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		p = ad
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		p = ad
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = ad
	goto b
Q:
	cF = m.G4
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	m.Env.PyErr_SetObject(m, cG, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto j
R:
	F = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, l, j, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	if F == 0 {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bc = cz
	n = F
	goto T
U:
	G = *(*int32)(unsafe.Add(a, uint32(n)+8))
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bd {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bd + 1
aq:
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = be + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	w = W
	A = G
	bh = b
	bi = 1
	goto V
Y:
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bs + 1
as:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bt {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bt + 1
at:
	cD = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	bu = cD
	bv = o
	bw = aa
	goto Z
}
func Fn10811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, b, aq, bU, J, ar, W, as, X, at, Y, bV, bW, Z, au, aa int32
	var av, K, bX, bY, bZ, ab, b0, b1, aw, ac, ad, ax, b2, ay, az, ae int32
	var p, q, b3, b4, b5, b6, aA, aB, L, y, af, aC, b7, aD, aE, z int32
	var b8, b9, aF, aG, aH, aI, aJ, i, aK, e, ag, ah, aL, ai, aM, aN int32
	var ca, cb, cc, A, cd, ce, cf, cg, k, B, aO, ch, aj, ci, C, aP int32
	var aQ, cj, ck, cl, aR, d, cm, aS, cn, aT, co, cp, f, N, aU, cq int32
	var cr, ak, al, aV, aW, aX, aY, aZ, D, r, a0, c, a1, a2, a3, a4 int32
	var cs, ct, cu, cv, a5, a6, a7, a8, cw, cx, cy, cz, a9, ba, bb, cA int32
	var am, cB, E, bc, bd, cC, cD, cE, be, g, cF, bf, cG, bg, cH, cI int32
	var h, O, P, F, an, bh, bi, bj, bk, bl, bm, cJ, cK, ao, ap, bn int32
	var bo, bp, bq, s, G, br, bs, cL, cM, Q, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, t, u, bC, bD, v, w, x, bE, bF, l, n, bG, bH int32
	var o, j, bI, bJ, R, bK, bL, S, bM, bN, H, T, cN, cO, cP, U int32
	var bO, bP, V, bQ, bR, bS, I int32
	var cQ int64
	_, _, _ = bZ, b8, cP
	bT = m.G0
	b = bT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aq = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	cQ = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
	if l3 == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto q
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto r
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 38688
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 24961
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, K+94797, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bQ {
		goto j
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bR
	if bR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	bS = m.G1
	Fn10677(m, bS+38668, 576, bS+4210)
	a = m.M
	I = 0
f:
	m.G0 = b + 80
	return I
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bO {
		goto e
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bP
	if bP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 38688
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 24961
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, T+94797, b+32)
	a = m.M
	goto d
O:
	H = p + 2
	goto b
P:
	H = p + 3
	goto b
g:
	aB = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[293])))
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[294])))
	if aC < 1 {
		goto s
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if b7 != 12 {
		goto s
	}
	aD = m.G1
	aE = aC + -1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[294]))) = aE
	z = *(*int32)(unsafe.Add(a, uint32(aD+928212+aE<<2)+1300))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	b8 = m.Env.PyObject_Init(m, z, L)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	i = z
Q:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = af
	aK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aK {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aK + 1
R:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto S
	}
	ag = 577
	ah = i
t:
	aL = m.G1
	Fn10677(m, aL+38668, ag, aL+4210)
	a = m.M
	o = ah
	j = 0
h:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto u
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		I = j
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		I = j
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bN
	if bN != 0 {
		I = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	I = j
	goto f
v:
	aw = (2 - l2) & 3
	if aw == 0 {
		ae = l2
		goto T
	}
	ac = l2
	ad = b + 72 + l2<<2
	ax = aw
U:
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b2 == 0 {
		H = ac
		goto b
	}
	ay = ac + 1
	az = ax + -1
	if az != 0 {
		ac = ay
		ad = ad + 4
		ax = az
		goto U
	}
	ae = ay
T:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = ae
	q = b + 72 + ae<<2
V:
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b3 == 0 {
		H = p
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if b4 != 0 {
		goto W
	}
	H = p + 1
	goto b
L:
	ab = 0
	b0 = m.G1
	b1 = Fn10779(m, l3, ar, b+56, ab, b+72, l2, J, b0+38688, ab)
	a = m.M
	if b1 < ab {
		goto d
	}
	goto v
q:
	if l2 != 2 {
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	goto g
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	Y = 0
	bV = m.G1
	bW = Fn10779(m, l3, ar, b+56, Y, b+72, l2, J, bV+38688, Y)
	a = m.M
	if bW < Y {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
M:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto r
W:
	b5 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if b5 == 0 {
		goto O
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if b6 == 0 {
		goto P
	}
	aA = p + 4
	if aA != 2 {
		p = aA
		q = q + 16
		goto V
	}
	goto g
S:
	ai = 0
	aM = 577
	aN = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[295])))
	cb = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[296])))
	cc = m.Env.PyDict_SetItem(m, e, ca, cb)
	a = m.M
	if ai <= cc {
		goto ab
	}
	O = ai
	P = 0
	F = e
	an = aM
w:
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto x
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	bj = m.G1
	Fn10677(m, bj+38668, an, bj+4210)
	a = m.M
	bk = 0
	if P != 0 {
		v = O
		w = P
		x = bk
		goto i
	}
	l = O
	n = bk
l:
	if l == 0 {
		o = i
		j = n
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		o = i
		j = n
		goto h
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		o = i
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = i
	j = n
	goto h
s:
	b9 = *(*int32)(unsafe.Add(a, uint32(L)+152))
	aF = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, L, 0)
	a = m.M
	if aF != 0 {
		i = aF
		goto Q
	}
	aG = 576
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		ag = aG
		ah = aH
		goto t
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	ag = aG
	ah = aJ
	goto t
i:
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		l = v
		n = x
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		l = v
		n = x
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = v
	n = x
	goto l
y:
	v = bD
	w = k
	x = 0
	goto i
a:
	bC = m.G1
	Fn10677(m, bC+38668, u, bC+4210)
	a = m.M
	bD = t
	goto y
m:
	t = 0
	u = 581
	goto a
c:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		v = c
		w = k
		x = bz
		goto i
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	v = c
	w = k
	x = bB
	goto i
ac:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto z
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cK = m.G21
	if cJ == cK {
		goto ad
	}
	s = 0
	G = h
	br = b + 60
	bs = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	Q = Fn10663(m, G, br, bs)
	a = m.M
	if s == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto A
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if Q != 0 {
		goto af
	}
	t = c
	u = 584
	goto a
ab:
	A = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[298])))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[299])))
	cf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[288])))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[300])))
	k = Fn10667(m, A+797556, cd, i, ce, cf, cg)
	a = m.M
	if k == 0 {
		O = ai
		P = 0
		F = e
		an = aM
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = e
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	if B == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aO = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[288])))
	aj = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[301])))
	ci = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ch, aj, ci)
	a = m.M
	if C == 0 {
		goto ag
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		d = C
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aP + 1
	d = C
B:
	cm = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[302])))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aT == 0 {
		goto ah
	}
	co = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, d, aS)
	a = m.M
	f = co
ai:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto aj
	}
	if 1073741823 < N {
		goto C
	}
	aU = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	cq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cr = m.G21
	if cq == cr {
		goto ak
	}
	aZ = b + 60
	D = f
	r = 0
	a0 = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	c = Fn10663(m, D, aZ, a0)
	a = m.M
	if r == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	if c == 0 {
		goto m
	}
	cs = m.G12
	if y == cs {
		goto E
	}
	ct = m.G11
	if y == ct {
		goto E
	}
	cu = m.G5
	if y != cu {
		goto am
	}
E:
	cv = m.G12
	a8 = base.B2i32(y == cv)
an:
	if a8 == 0 {
		goto c
	}
	cw = m.G12
	if c == cw {
		goto F
	}
	cx = m.G11
	if c == cx {
		goto F
	}
	cy = m.G5
	if c != cy {
		goto ao
	}
F:
	cz = m.G12
	ba = base.B2i32(c == cz)
ap:
	if ba != 0 {
		goto c
	}
	bb = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[288])))
	am = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[303])))
	cB = *(*int32)(unsafe.Add(a, uint32(am)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cA, am, cB)
	a = m.M
	if E == 0 {
		goto aq
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		g = E
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bc + 1
	g = E
G:
	cF = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[304])))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bg == 0 {
		goto ar
	}
	cH = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, g, bf)
	a = m.M
	h = cH
as:
	if h != 0 {
		goto ac
	}
	O = c
	P = k
	F = g
	an = 584
	goto w
ag:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto at
	}
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aQ, ck)
	a = m.M
	if cl == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aR = Fn10680(m, aj)
	a = m.M
	if aR == 0 {
		goto m
	}
	d = aR
	goto B
ah:
	cp = m.Env.PyObject_GetAttr(m, d, aS)
	a = m.M
	f = cp
	goto ai
aj:
	if 1073741823 < N {
		goto H
	}
	a6 = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	a7 = m.G1
	Fn10677(m, a7+38668, 581, a7+4210)
	a = m.M
	bD = 0
	goto y
ak:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aV + 1
au:
	aW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aW {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aW + 1
av:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	aZ = b + 56
	D = ak
	r = al
	a0 = 2
	goto al
am:
	a5 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= a5 {
		a8 = a5
		goto an
	}
	t = c
	u = 583
	goto a
ao:
	a9 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= a9 {
		ba = a9
		goto ap
	}
	t = c
	u = 583
	goto a
aq:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto J
	}
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, bd, cD)
	a = m.M
	if cE != 0 {
		goto aw
	}
	t = c
	u = 584
	goto a
J:
	be = Fn10680(m, am)
	a = m.M
	if be != 0 {
		g = be
		goto G
	}
	t = c
	u = 584
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ar:
	cI = m.Env.PyObject_GetAttr(m, g, bf)
	a = m.M
	h = cI
	goto as
ad:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bn {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bn + 1
ax:
	bo = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bo + 1
ay:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	s = ap
	G = ao
	br = b + 56
	bs = 2
	goto ae
af:
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bx {
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = by
	if by != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
}
func Fn11616(m *base.Module, l0 int32) int32 {
	a := m.M
	var bL, c, bM, af, bN, bO, bP, ag, ah, E, L, ai, aj, ak, al, am int32
	var an, N, bQ, bR, bS, bT, O, ao, P, ap, bU, aq, Q, bV, ar, bW int32
	var as, at, au, av, R, aw, ax, S, F, T, U, ay, az, aA, G, bX int32
	var H, bY, aB, aC, aD, aE, aF, V, I, bZ, aG, W, b0, b1, b2, aH int32
	var b3, aI, w, aJ, aK, aL, aM, b4, b5, aN, b6, b7, b8, b9, X, ca int32
	var cb, cc, cd, Y, ce, cf, aO, cg, ch, j, Z, ci, aP, cj, ck, aQ int32
	var cl, p, cm, q, aR, cn, aS, t, aT, co, cp, cq, aU, aV, aW, aX int32
	var aY, cr, cs, r, aZ, ct, a0, u, a1, cu, cv, cw, a2, a3, a4, a5 int32
	var aa, cx, cy, cz, b, J, l, ab, a6, cA, cB, cC, x, cD, cE, cF int32
	var cG, n, cH, y, cI, cJ, cK, a7, cL, cM, a8, a9, ba, bb, z, k int32
	var bc, bd, cN, cO, cP, ac, be, cQ, cR, cS, A, cT, cU, cV, cW, o int32
	var cX, B, cY, cZ, c0, bf, c1, c2, bg, bh, bi, bj, bk, bl, c3, c4 int32
	var s, c5, bm, bn, c6, c7, c8, bo, bp, bq, br, v, bs, bt, c9, da int32
	var db, bu, bv, C, D, bw, bx, by, f, g, i, h, bz, bA, bB, bC int32
	var bD, bE, bF, d, e, dc, bG, dd, de, ad, bH, K, df, bI, bJ, dg int32
	var dh, di, dj, dk, dl, bK, ae int32
	var dm int64
	_, _, _, _ = bU, cH, cX, c5
	bL = m.G0
	c = bL - 256
	m.G0 = c
	bM = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[305])))
	if af == 0 {
		goto v
	}
	if af != l0 {
		goto w
	}
	ae = 0
i:
	m.G0 = c + 256
	return ae
v:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ag {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag + 1
x:
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[305]))) = l0
	E = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[306]))) = E
	L = 0
	if E != 0 {
		goto y
	}
	d = L
	e = 1
a:
	dc = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[305])))
	if bG == 0 {
		goto z
	}
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[306])))
	if d^1|base.B2i32(de == 0) != 0 {
		K = bG
		goto A
	}
	ad = m.G1
	Fn11625(m, ad+60722, e, ad+3212)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[305])))
	if bH == 0 {
		goto c
	}
	K = bH
A:
	df = m.G1
	*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[305]))) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bI {
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bJ
	if bJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
c:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[305])))
	if dl != 0 {
		goto B
	}
	bK = -1
C:
	ae = bK
	goto i
w:
	bN = m.G1
	bO = m.G6
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	m.Env.PyErr_SetString(m, bP, bN+93529)
	a = m.M
	ae = -1
	goto i
y:
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ai {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ai + 1
D:
	aj = m.G1
	ak = m.Env.PyImport_AddModuleRef(m, aj+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[307]))) = ak
	if ak == 0 {
		d = L
		e = 1
		goto a
	}
	al = m.G1
	am = m.Env.PyImport_AddModuleRef(m, al+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[308]))) = am
	if am == 0 {
		d = L
		e = 1
		goto a
	}
	an = 0
	N = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[305])))
	bR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[307])))
	bS = m.Env.PyObject_SetAttrString(m, bQ, N+76223, bR)
	a = m.M
	if !(an <= bS) {
		d = an
		e = 1
		goto a
	}
	bT = m.G7
	O = *(*int32)(unsafe.Add(a, uint32(bT)))
	if O&-65536 == 51314688 {
		goto E
	}
	ao = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(O) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(O)>>(uint(ao)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P + 60727
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P + 49329
	ap = c + 48
	bU = m.Env.PyOS_snprintf(m, ap, int32(200), P+66380, c+ao)
	a = m.M
	aq = 1
	Q = 0
	bV = m.Env.PyErr_WarnEx(m, Q, ap, aq)
	a = m.M
	if bV < Q {
		d = Q
		e = aq
		goto a
	}
E:
	ar = 0
	bW = m.G1
	as = m.Env.PyTuple_New(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[309]))) = as
	if as == 0 {
		d = ar
		e = 1
		goto a
	}
	at = 0
	au = m.G1
	av = m.Env.PyBytes_FromStringAndSize(m, au+95378, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[310]))) = av
	if av == 0 {
		d = at
		e = 1
		goto a
	}
	R = 0
	aw = m.G1
	ax = m.Env.PyUnicode_FromStringAndSize(m, aw+95378, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[311]))) = ax
	if ax == R {
		d = R
		e = 1
		goto a
	}
	S = 0
	F = S
	T = S
	U = S
F:
	ay = m.G1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+624896+F))))
	aA = 0
	G = m.Env.PyUnicode_DecodeUTF8(m, ay+625072+T, az, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = G
	if G == aA {
		H = G
		goto j
	}
	if uint32(U) < 5 {
		H = G
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	H = bX
j:
	if H != 0 {
		goto G
	}
	d = 0
	e = 1
	goto a
H:
	aD = m.G1
	aE = aD + 625072 + aB
	aF = m.Env.PyBytes_FromStringAndSize(m, aE, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[312]))) = aF
	V = 1
	I = 0
	if aF == I {
		d = I
		e = V
		goto a
	}
	bZ = m.G1
	aG = m.Env.PyBytes_FromStringAndSize(m, aE+21, int32(58))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[313]))) = aG
	if aG == 0 {
		d = I
		e = V
		goto a
	}
	W = 96
I:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+934596+W)))
	b2 = m.Env.PyObject_Hash(m, b1)
	a = m.M
	if b2 == -1 {
		d = I
		e = V
		goto a
	}
	aH = W + 4
	if aH != 272 {
		W = aH
		goto I
	}
	b3 = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	aI = 1
	w = m.Env.PyTuple_Pack(m, aI, c)
	a = m.M
	if w == 0 {
		goto J
	}
	aJ = m.G1
	aK = Fn11617(m, 0, aJ+809152, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[314]))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		aN = aK
		goto K
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[314])))
	aN = b5
K:
	if aN != 0 {
		goto k
	}
J:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto k
	}
	d = aI
	e = 1
	goto a
G:
	bY = m.G1
	*(*int32)(unsafe.Add(a, uint32(bY+934596+F+96))) = H
	aB = T + az
	aC = U + 1
	if aC != 42 {
		F = F + 4
		T = aB
		U = aC
		goto F
	}
	goto H
k:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 != 0 {
		goto d
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[315])))
	if b9 == 0 {
		goto M
	}
	X = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[305])))
	cb = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[316])))
	cc = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[317])))
	cd = m.Env.PyObject_SetAttr(m, ca, cb, cc)
	a = m.M
	if cd < 0 {
		goto d
	}
M:
	Y = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if Y == 0 {
		goto d
	}
	ce = m.G1
	cf = m.Env.PyDict_GetItemString(m, Y, ce+60727)
	a = m.M
	if cf != 0 {
		goto N
	}
	aO = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[305])))
	ch = m.Env.PyDict_SetItemString(m, Y, aO+60727, cg)
	a = m.M
	if ch < 0 {
		goto d
	}
N:
	j = m.G1
	Z = m.G9
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[318]))) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[319]))) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[320]))) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[321]))) = j + 934856
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[322]))) = j + 934836
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[323]))) = j + 934828
	ci = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ci
	dm = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dm
	aP = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[326]))) = aP
	if aP == 0 {
		goto d
	}
	cj = Fn11618(m)
	a = m.M
	if cj < 0 {
		goto d
	}
	ck = Fn11619(m)
	a = m.M
	if ck < 0 {
		goto d
	}
	aQ = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cl
	p = 1
	cm = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[328])))
	q = Fn11620(m, cm, c+48)
	a = m.M
	if q != 0 {
		goto O
	}
	d = p
	e = 4
	goto a
d:
	bF = 1
	d = bF
	e = bF
	goto a
O:
	aR = 4
	cn = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[327])))
	t = Fn11621(m, q, aS)
	a = m.M
	if t == 0 {
		C = aR
		D = q
		goto e
	}
	aT = 0
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[306])))
	cq = m.Env.PyDict_SetItem(m, cp, aS, t)
	a = m.M
	if cq < aT {
		f = t
		g = aR
		i = q
		h = aT
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	aY = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[330])))
	r = Fn11620(m, cs, c+48)
	a = m.M
	if r != 0 {
		goto P
	}
	d = p
	e = 5
	goto a
b:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto n
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if f == 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto f
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if h == 0 {
		d = p
		e = g
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		d = p
		e = g
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		d = p
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = p
	e = g
	goto a
o:
	f = bw
	g = bx
	i = by
	h = 0
	goto b
e:
	bw = 0
	bx = C
	by = D
	goto o
P:
	aZ = 5
	ct = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[329])))
	u = Fn11621(m, r, a0)
	a = m.M
	if u == 0 {
		C = aZ
		D = r
		goto e
	}
	a1 = 0
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[306])))
	cw = m.Env.PyDict_SetItem(m, cv, a0, u)
	a = m.M
	if cw < a1 {
		f = u
		g = aZ
		i = r
		h = a1
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		goto q
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	aa = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[331])))
	cy = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[332])))
	cz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[333])))
	b = Fn11622(m, cx, cy, cz)
	a = m.M
	if b == 0 {
		d = p
		e = 8
		goto a
	}
	J = 14
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		C = J
		D = b
		goto e
	}
	ab = 0
	a6 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[334])))
	cB = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[335])))
	cC = m.Env.PyDict_SetItem(m, l, cA, cB)
	a = m.M
	if cC < ab {
		f = l
		g = J
		i = b
		h = ab
		goto b
	}
	x = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[336])))
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[332])))
	cF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[306])))
	cG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[337])))
	n = Fn11623(m, x+809120, cD, cE, cF, cG)
	a = m.M
	if n == 0 {
		f = l
		g = J
		i = b
		h = ab
		goto b
	}
	cH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = l
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
	if y == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cJ = m.G9
	cK = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[338])))
	if cI != cJ {
		goto Q
	}
	cL = m.Env.PyDict_SetItem(m, b, a7, n)
	a = m.M
	a8 = cL
R:
	a9 = 0
	if a9 <= a8 {
		goto S
	}
	f = a9
	g = J
	i = b
	h = n
	goto b
Q:
	cM = m.Env.PyObject_SetItem(m, b, a7, n)
	a = m.M
	a8 = cM
	goto R
S:
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto r
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	z = 18
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		C = z
		D = b
		goto e
	}
	bc = 0
	bd = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[339])))
	cO = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[340])))
	cP = m.Env.PyDict_SetItem(m, k, cN, cO)
	a = m.M
	if cP < bc {
		f = bc
		g = z
		i = b
		h = k
		goto b
	}
	ac = 0
	be = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[334])))
	cR = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[341])))
	cS = m.Env.PyDict_SetItem(m, k, cQ, cR)
	a = m.M
	if cS < ac {
		f = ac
		g = z
		i = b
		h = k
		goto b
	}
	A = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[342])))
	cU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[332])))
	cV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[306])))
	cW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[343])))
	o = Fn11623(m, A+809136, cT, cU, cV, cW)
	a = m.M
	if o == 0 {
		f = ac
		g = z
		i = b
		h = k
		goto b
	}
	cX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = k
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 1
	if B == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	if B != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cZ = m.G9
	c0 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[344])))
	if cY != cZ {
		goto T
	}
	c1 = m.Env.PyDict_SetItem(m, b, bf, o)
	a = m.M
	bg = c1
U:
	bh = 0
	if bh <= bg {
		goto V
	}
	f = o
	g = z
	i = b
	h = bh
	goto b
T:
	c2 = m.Env.PyObject_SetItem(m, b, bf, o)
	a = m.M
	bg = c2
	goto U
V:
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bi {
		goto s
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bj
	if bj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	bk = 8
	bl = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[331])))
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[309])))
	s = Fn11624(m, c3, c4, b)
	a = m.M
	if s == 0 {
		C = bk
		D = b
		goto e
	}
	c5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	bm = 0
	bn = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[306])))
	c7 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[331])))
	c8 = m.Env.PyDict_SetItem(m, c6, c7, s)
	a = m.M
	if c8 < bm {
		f = s
		g = bk
		i = b
		h = bm
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bq {
		goto u
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	if br != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		goto d
	}
	bs = 0
	bt = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[306])))
	da = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[345])))
	db = m.Env.PyDict_SetItem(m, c9, da, v)
	a = m.M
	if !(bs <= db) {
		bw = bs
		bx = 1
		by = v
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
z:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg != 0 {
		goto c
	}
	dh = m.G1
	di = m.G3
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	m.Env.PyErr_SetString(m, dj, dh+60722)
	a = m.M
	goto c
B:
	bK = 0
	goto C
}
