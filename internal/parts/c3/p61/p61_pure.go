//go:build !arm64 && !amd64

package p61

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p60"
	"unsafe"
)

func Fn3364(m *base.Module) int32 {
	a := m.M
	var aw, b, L, c, h, ax, ay, az, aA, aB, aC, N, i, aD, aE, aF int32
	var aG, aH, aI, O, t, aJ, aK, aL, aM, aN, P, u, aO, aP, aQ, aR int32
	var aS, Q, v, aT, aU, aV, aW, aX, R, w, aY, aZ, a0, a1, a2, S int32
	var d, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, T, e, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, U, j, bn, bo, bp, bq, br, bs, V int32
	var x, bt, bu, bv, bw, bx, W, k, by, bz, bA, bB, bC, bD, X, l int32
	var bE, bF, bG, bH, bI, bJ, Y, y, bK, bL, bM, bN, bO, Z, n, bP int32
	var bQ, bR, bS, bT, bU, aa, z, bV, bW, bX, bY, bZ, ab, o, b0, b1 int32
	var b2, b3, b4, b5, ac, A, b6, b7, b8, b9, ca, ad, p, cb, cc, cd int32
	var ce, cf, cg, ae, B, ch, ci, cj, ck, cl, af, q, cm, cn, co, cp int32
	var cq, cr, ag, C, cs, ct, cu, cv, cw, ah, r, cx, cy, cz, cA, cB int32
	var cC, ai, D, cD, cE, cF, cG, cH, aj, E, cI, cJ, cK, cL, cM, ak int32
	var f, cN, cO, cP, cQ, cR, cS, cT, cU, al, g, cV, cW, cX, cY, cZ int32
	var c0, c1, am, s, c2, c3, c4, c5, c6, c7, an, F, c8, c9, da, db int32
	var dc, ao, G, dd, de, df, dg, dh, ap, H, di, dj, dk, dl, dm, aq int32
	var ar, as, J, at, K, au, av, I int32
	aw = m.G0
	b = aw - 160
	m.G0 = b
	L = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		I = L
		goto b
	}
	h = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	N = Fn3381(m, b+124, b+128, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6]))) = N
	if N == 0 {
		goto a
	}
	i = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	O = Fn3381(m, b+120, b+128, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11]))) = O
	if O == 0 {
		goto a
	}
	t = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3])))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[13])))
	aN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[14])))
	P = Fn3381(m, b+116, b+128, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[15]))) = P
	if P == 0 {
		goto a
	}
	u = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17])))
	aS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18])))
	Q = Fn3381(m, b+112, b+128, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19]))) = Q
	if Q == 0 {
		goto a
	}
	v = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	aW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[21])))
	aX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	R = Fn3381(m, b+108, b+128, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[23]))) = R
	if R == 0 {
		goto a
	}
	w = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[25])))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[26])))
	S = Fn3381(m, b+104, b+128, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[27]))) = S
	if S == 0 {
		goto a
	}
	d = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	T = Fn3381(m, b+100, b+128, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))) = T
	if T == 0 {
		goto a
	}
	e = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	U = Fn3381(m, b+96, b+128, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40]))) = U
	if U == 0 {
		goto a
	}
	j = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	br = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	V = Fn3381(m, b+92, b+128, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44]))) = V
	if V == 0 {
		goto a
	}
	x = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	bw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[46])))
	bx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[47])))
	W = Fn3381(m, b+88, b+128, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[48]))) = W
	if W == 0 {
		goto a
	}
	k = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	X = Fn3381(m, b+84, b+128, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53]))) = X
	if X == 0 {
		goto a
	}
	l = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3])))
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	Y = Fn3381(m, b+80, b+128, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57]))) = Y
	if Y == 0 {
		goto a
	}
	y = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	bN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[59])))
	bO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[60])))
	Z = Fn3381(m, b+76, b+128, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[61]))) = Z
	if Z == 0 {
		goto a
	}
	n = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	bU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[64])))
	aa = Fn3381(m, b+72, b+128, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65]))) = aa
	if aa == 0 {
		goto a
	}
	z = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	bY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[67])))
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[68])))
	ab = Fn3381(m, b+68, b+128, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[69]))) = ab
	if ab == 0 {
		goto a
	}
	o = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[55])))
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
	ac = Fn3381(m, b+64, b+128, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72]))) = ac
	if ac == 0 {
		goto a
	}
	A = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	b9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[59])))
	ca = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[60])))
	ad = Fn3381(m, b+60, b+128, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[74]))) = ad
	if ad == 0 {
		goto a
	}
	p = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	cg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[76])))
	ae = Fn3381(m, b+56, b+128, ce, cf, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77]))) = ae
	if ae == 0 {
		goto a
	}
	B = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	ck = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[67])))
	cl = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[79])))
	af = Fn3381(m, b+52, b+128, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[80]))) = af
	if af == 0 {
		goto a
	}
	q = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[3])))
	cq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[55])))
	cr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[71])))
	ag = Fn3381(m, b+48, b+128, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[82]))) = ag
	if ag == 0 {
		goto a
	}
	C = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	cv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[59])))
	cw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[60])))
	ah = Fn3381(m, b+44, b+128, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[84]))) = ah
	if ah == 0 {
		goto a
	}
	r = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63])))
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[64])))
	ai = Fn3381(m, b+40, b+128, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[86]))) = ai
	if ai == 0 {
		goto a
	}
	D = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[3])))
	cG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[67])))
	cH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[88])))
	aj = Fn3381(m, b+36, b+128, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[89]))) = aj
	if aj == 0 {
		goto a
	}
	E = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	cL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	cM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[91])))
	ak = Fn3381(m, b+32, b+128, cK, cL, cM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[92]))) = ak
	if ak == 0 {
		goto a
	}
	f = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
	cT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	al = Fn3381(m, b+28, b+128, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95]))) = al
	if al == 0 {
		goto a
	}
	g = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	am = Fn3381(m, b+24, b+128, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98]))) = am
	if am == 0 {
		goto a
	}
	s = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3])))
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	c7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[43])))
	an = Fn3381(m, b+20, b+128, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[100]))) = an
	if an == 0 {
		goto a
	}
	F = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3])))
	db = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[46])))
	dc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[47])))
	ao = Fn3381(m, b+16, b+128, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[102]))) = ao
	if ao == 0 {
		goto a
	}
	G = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = de
	df = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3])))
	dg = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[21])))
	dh = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[104])))
	ap = Fn3381(m, b+12, b+128, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[105]))) = ap
	if ap == 0 {
		goto a
	}
	H = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3])))
	dl = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[17])))
	dm = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[107])))
	aq = Fn3381(m, b+8, b+128, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[108]))) = aq
	if aq == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		I = 0
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	J = 0
	if as == J {
		av = J
		goto c
	}
	I = J
b:
	m.G0 = b + 160
	return I
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = av
	goto b
a:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		I = L
		goto b
	}
	K = -1
	au = at + K
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		I = K
		goto b
	}
	av = K
	goto c
}
func Fn4154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fJ, b, a2, fK, a3, a4, bR, a5, bS, a6, bT, a7, bU, fL, fM, bV int32
	var fN, bW, fO, bX, ae, fP, a8, fQ, a9, fR, aw, bY, ba, bb, bZ, bc int32
	var b0, bd, b1, fS, b2, fT, b3, af, fU, b4, b5, fV, fW, fX, J, ax int32
	var be, d, b6, ay, fY, bf, K, fZ, b7, bg, b8, bh, b9, f0, X, v int32
	var w, f1, ca, f2, cb, f3, f4, k, cc, f5, f6, l, cd, ce, cf, cg int32
	var ch, ci, cj, f7, f8, f9, ga, c, ck, cl, cm, cn, bi, co, cp, cq int32
	var cr, cs, ct, gb, cu, gc, cv, gd, cw, cx, cy, cz, cA, bj, cB, ge int32
	var az, L, C, gf, cC, gg, gh, gi, gj, gk, bk, cD, bl, cE, gl, cF int32
	var bm, cG, gm, gn, bn, bo, ag, gp, gq, gr, bp, q, gs, x, aA, cH int32
	var aB, cI, bq, cJ, gt, gu, gv, gw, gx, gy, gz, br, gA, gB, cK, cL int32
	var cM, cN, gC, gD, cO, gE, bs, cP, gF, gG, bt, gH, D, cQ, bu, cR int32
	var cS, bv, cT, gI, bw, gJ, ah, cU, cV, gK, gL, gM, cW, bx, cX, ai int32
	var h, by, cY, cZ, gN, gO, gP, gQ, c0, c1, c2, N, c3, gR, c4, gS int32
	var c5, gT, gU, n, aj, bz, r, c6, c7, gV, bA, gW, ak, c8, c9, gX int32
	var gY, gZ, da, bB, al, i, bC, db, dc, g0, g1, g2, g3, dd, de, df int32
	var O, dg, g4, dh, g5, di, g6, g7, o, am, bD, t, dj, E, dk, dl int32
	var dm, dn, do, bE, g8, bF, P, g9, dp, bG, dq, bH, dr, ha, Y, y int32
	var z, hb, ds, hc, dt, hd, he, j, du, hf, dv, hg, dw, hh, hi, Q int32
	var hj, hk, an, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, A, hl, dO, hm, dP, hn, ho, R, dQ, dR, dS, dT int32
	var dU, hp, F, dV, hq, hr, u, dW, dX, dY, dZ, d0, d1, hs, d2, ht int32
	var d3, hu, hv, S, bI, hw, d4, hx, d5, hy, hz, T, hA, d6, d7, d8 int32
	var d9, Z, ea, eb, aa, aC, ec, ed, ee, ef, eg, aD, eh, ei, aE, ej int32
	var ek, el, aF, em, en, eo, U, hB, hC, hD, ep, hE, eq, er, es, aG int32
	var bJ, hF, hG, hH, et, eu, hI, hJ, s, aH, ev, ew, ex, ey, ez, eA int32
	var hK, hL, ao, eB, bK, eC, eD, eE, eF, eG, eH, eI, ab, aI, aJ, hM int32
	var hN, aK, eJ, eK, eL, eM, eN, eO, bL, V, eP, aL, eQ, eR, eS, eT int32
	var eU, eV, G, bM, eW, eX, bN, hO, hP, eY, eZ, e0, hQ, ac, e1, hR int32
	var e2, e3, B, e4, aM, e5, e6, e7, e8, e9, fa, fb, e, f, g, fc int32
	var ap, aq, ar, as, fd, fe, W, ad, at, aN, ff, fg, aO, fh, fi, aP int32
	var fj, fk, aQ, fl, fm, fn, hS, bO, aR, bP, aS, fo, H, p, I, fp int32
	var fq, aT, fr, fs, aU, ft, fu, aV, fv, fw, aW, fx, fy, bQ, aX, hT int32
	var hU, hV, aY, fz, fA, aZ, fB, fC, a0, fD, fE, a1, fF, fG, fH, au int32
	var av int32
	var fI, hW, hX int64
	_, _, _, _ = fU, fX, hN, hV
	fJ = m.G0
	b = fJ - 144
	m.G0 = b
	fI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fI
	a2 = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fK
	hW = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hX
	if l3 == 0 {
		goto Z
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 < 0 {
		goto n
	}
	if a3 == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto aV
	default:
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 3169
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 21920
	fU = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto aX
	}
	b4 = af + 5130
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	if l2 < 3 {
		goto aZ
	}
	b5 = 4
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b5
	fV = m.G12
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, af+104287, b)
	a = m.M
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aZ == 0 {
		goto o
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fB {
		goto o
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fC
	if fC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a0 == 0 {
		goto p
	}
	fD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fD {
		goto p
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fE
	if fE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a1 == 0 {
		goto q
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fF {
		goto q
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fG
	if fG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
q:
	fH = m.G1
	Fn4053(m, fH+3106, 361, fH+1180)
	a = m.M
	au = 0
	av = b
i:
	m.G0 = av + 144
	return au
n:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aY == 0 {
		goto h
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fz {
		goto h
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fA
	if fA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto h
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 3169
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 21920
	hT = m.G12
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, aX+104287, b+32)
	a = m.M
	goto n
f:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	be = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b6
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	bf = fY
a1:
	K = *(*int32)(unsafe.Add(a, uint32(bf)))
	if K == 0 {
		goto a2
	}
	fZ = m.G5
	if K != fZ {
		goto a3
	}
a2:
	b7 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if b7 != 0 {
		bf = b7
		goto a1
	}
	bg = 0
	X = bg
	v = bg
	w = bg
a4:
	f1 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[112])))
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if cb == 0 {
		goto a5
	}
	f3 = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, d, ca)
	a = m.M
	k = f3
a6:
	if k != 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
j:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bj
	cB = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	ge = m.G34
	az = 363
	if cB == bj {
		B = az
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ge)))
	if L == C {
		goto s
	}
	gf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(gf)+84))
	if cC&67108864 == 0 {
		goto a8
	}
	gg = Fn4094(m, L, C)
	a = m.M
	bn = gg
ae:
	if bn == 0 {
		B = az
		goto b
	}
s:
	bo = m.G1
	Fn4053(m, bo+3106, 363, bo+1180)
	a = m.M
	Fn4096(m, ay, b+132, b+136, b+140)
	a = m.M
	ag = m.Env.PyObject_Repr(m, be)
	a = m.M
	if ag != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
t:
	B = 365
b:
	e4 = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = X
	if aM == 0 {
		goto u
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e5 {
		goto u
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e6
	if e6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
u:
	if v == 0 {
		goto v
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e7 {
		goto v
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e8
	if e8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	e9 = 0
	if w == e9 {
		goto w
	}
	fa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fa {
		goto w
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fb
	if fb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	e = 0
	f = e9
	g = B
a:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fc == 0 {
		W = e
		ad = f
		at = g
		goto k
	}
	ap = fc
	aq = e
	ar = f
	as = g
af:
	fd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fd {
		W = aq
		ad = ar
		at = as
		goto k
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fe
	if fe != 0 {
		W = aq
		ad = ar
		at = as
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	W = aq
	ad = ar
	at = as
k:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aN == 0 {
		goto x
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ff {
		goto x
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fg
	if fg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aO == 0 {
		goto y
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fh {
		goto y
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fi
	if fi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aP == 0 {
		goto z
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fj {
		goto z
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fk
	if fk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aQ == 0 {
		goto A
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fl {
		goto A
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fm
	if fm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
A:
	fn = m.G1
	Fn4053(m, fn+3106, at, fn+1180)
	a = m.M
	if W != 0 {
		goto ba
	}
	H = 0
	p = b
	I = ad
l:
	if I == 0 {
		goto B
	}
	fp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fp {
		goto B
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fq
	if fq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	aT = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if aT == 0 {
		goto C
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fr {
		goto C
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fs
	if fs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
C:
	aU = *(*int32)(unsafe.Add(a, uint32(p)+100))
	if aU == 0 {
		goto D
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ft {
		goto D
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fu
	if fu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
D:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if aV == 0 {
		goto E
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fv {
		goto E
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fw
	if fw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
E:
	aW = *(*int32)(unsafe.Add(a, uint32(p)+108))
	if aW == 0 {
		au = H
		av = p
		goto i
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fx {
		au = H
		av = p
		goto i
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fy
	if fy != 0 {
		au = H
		av = p
		goto i
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	au = H
	av = p
	goto i
Z:
	switch l2 + -3 {
	case 0:
		ba = 0
		goto ag
	case 1:
		goto bb
	default:
		goto aW
	}
aa:
	fL = m.G1
	fM = Fn4093(m, l3, l1+l2<<2, b+64, b+96, l2, a3, fL+3169)
	a = m.M
	if fM < 0 {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bV != 0 {
		ae = bV
		goto bc
	}
	fN = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < bW {
		goto bd
	}
	fO = m.G5
	*(*int32)(unsafe.Add(a, uint32(fO))) = bW + 1
bd:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bX
	ae = bX
bc:
	if 2 < uint32(l2) {
		J = ae
		goto f
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if fP != 0 {
		goto be
	}
	bQ = l2
	goto r
ab:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bU {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bU + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a7
	goto aa
ac:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bT {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bT + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	goto ab
ad:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bS {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bS + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	goto ac
aV:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bR {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bR + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	goto ad
be:
	a8 = l2 + 1
	if a8 == 3 {
		J = ae
		goto f
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b+96+a8<<2)))
	if fQ == 0 {
		bQ = a8
		goto r
	}
	a9 = l2 + 2
	if a9 == 3 {
		J = ae
		goto f
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b+96+a9<<2)))
	if fR == 0 {
		bQ = a9
		goto r
	}
	J = ae
	goto f
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bZ {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bZ + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b0 + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b1 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd
	if ba != 0 {
		J = ba
		goto f
	}
	fS = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < b2 {
		goto bm
	}
	fT = m.G5
	*(*int32)(unsafe.Add(a, uint32(fT))) = b2 + 1
bm:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b3
	J = b3
	goto f
bb:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bY {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bY + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	ba = aw
	goto ag
aX:
	b4 = af + 5883
	goto aY
aZ:
	b5 = 3
	goto a0
a3:
	b8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b8 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b8 + 1
bo:
	bh = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b9 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b9 + 1
bp:
	f0 = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	X = K
	v = bh
	w = f0
	goto a4
a5:
	f4 = m.Env.PyObject_GetAttr(m, d, ca)
	a = m.M
	k = f4
	goto a6
ah:
	if 1073741823 < bP {
		H = aR
		p = b
		I = aS
		goto l
	}
	fo = bP + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fo
	if fo != 0 {
		H = aR
		p = b
		I = aS
		goto l
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	H = aR
	p = b
	I = aS
	goto l
g:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eW = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eW {
		goto ai
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = eX
	if eX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ai:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	hO = m.G34
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	eY = Fn4046(m, hP, b+68, -2147483647, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		ac = eY
		goto bq
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
br:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ac = hQ
bq:
	e1 = 365
	if ac == 0 {
		B = e1
		goto b
	}
	hR = m.G5
	Fn4097(m, ac, hR)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e2 {
		goto aj
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e3
	if e3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	B = e1
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D
	if D != 0 {
		goto bs
	}
	W = c
	ad = 0
	at = 368
	goto k
bt:
	gH = m.Env.PyObject_GetAttr(m, c, cu)
	a = m.M
	D = gH
	goto ak
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	l = m.Env.PyObject_VectorcallMethod(m, f6, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto al
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cf
	if l == cf {
		goto am
	}
	cg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+52))
	ci = *(*int32)(unsafe.Add(a, uint32(cg)+56))
	if ci == 0 {
		goto an
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if cj == 0 {
		goto an
	}
	f7 = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, k, l)
	a = m.M
	c = f7
ao:
	if c == 0 {
		goto am
	}
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto ap
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cm {
		goto aq
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	if cn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	if v == bi {
		goto F
	}
	co = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < co {
		goto F
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cp
	if cp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if X == 0 {
		goto G
	}
	cq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cq {
		goto G
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cr
	if cr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	if w == 0 {
		goto H
	}
	cs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cs {
		goto H
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ct
	if ct != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	gb = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[114])))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cv == 0 {
		goto bt
	}
	gd = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, c, cu)
	a = m.M
	D = gd
	goto ak
am:
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cw {
		goto ar
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cx
	if cx != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cy
	if l == cy {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto j
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto j
an:
	if ch == 0 {
		goto bv
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	if f8 != 0 {
		f9 = Fn4118(m, k, l)
		a = m.M
		c = f9
		goto ao
	}
bv:
	ga = Fn4119(m, k, l)
	a = m.M
	c = ga
	goto ao
a8:
	gh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+84))
	if -1 < gi {
		goto m
	}
	if -1 < cC {
		goto m
	}
	gj = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if gj&1073741824 == 0 {
		goto m
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if gk&64 == 0 {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if bk == 0 {
		goto bw
	}
	cD = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if cD < 1 {
		B = az
		goto b
	}
	bl = bk + 16
	cE = cD
bx:
	gl = *(*int32)(unsafe.Add(a, uint32(bl)))
	if gl == C {
		goto s
	}
	cF = cE + -1
	if cF == 0 {
		B = az
		goto b
	}
	bl = bl + 4
	cE = cF
	goto bx
m:
	gn = m.Env.PyErr_GivenExceptionMatches(m, L, C)
	a = m.M
	bn = gn
	goto ae
bw:
	bm = L
by:
	if bm == 0 {
		goto bz
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bm)+128))
	if cG != C {
		bm = cG
		goto by
	}
	goto s
bz:
	gm = m.G18
	bn = base.B2i32(C == gm)
	goto ae
a9:
	gp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[115])))
	gq = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gr = m.G27
	if gq != gr {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	q = ag
bB:
	gs = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[116])))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aA != 0 {
		goto bC
	}
	cH = *(*int32)(unsafe.Add(a, uint32(x)))
	if cH < 1073741824 {
		bq = x
		cJ = cH
		goto as
	}
	G = x
	goto g
bA:
	bp = Fn4155(m, ag, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
	if bp == 0 {
		goto t
	}
	q = bp
	goto bB
bD:
	if aA <= aB^2147483647 {
		goto bE
	}
	gt = m.G1
	gu = m.G30
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	m.Env.PyErr_SetString(m, gv, gt+11644)
	a = m.M
	goto t
as:
	*(*int32)(unsafe.Add(a, uint32(bq))) = cJ + 1
	G = bq
	goto g
bC:
	aB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aB != 0 {
		goto bD
	}
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= cI {
		G = q
		goto g
	}
	bq = q
	cJ = cI
	goto as
bE:
	if q == x {
		goto c
	}
	gw = *(*int32)(unsafe.Add(a, uint32(q)))
	if gw != 1 {
		goto c
	}
	gx = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if gx != -1 {
		goto c
	}
	gy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gz = m.G27
	if gy != gz {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if br&3 != 0 {
		goto c
	}
	gA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gB = m.G27
	if gA != gB {
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cL = 2
	cM = 7
	if uint32(int32(uint32(br)>>(uint(cL)%32))&cM) < uint32(int32(uint32(cK)>>(uint(cL)%32))&cM) {
		goto c
	}
	if br&64 == 0 {
		goto bF
	}
	if cK&64 == 0 {
		goto c
	}
bF:
	cN = 365
	gC = m.Env.PyUnicode_Resize(m, b+124, aB+aA)
	a = m.M
	if gC != 0 {
		B = cN
		goto b
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cO = 0
	gE = m.Env.PyUnicode_CopyCharacters(m, gD, aA, x, cO, aB)
	a = m.M
	if gE < cO {
		B = cN
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cP = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cP {
		G = bs
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cP + 1
	gF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bt = gF
bG:
	if bt != 0 {
		G = bt
		goto g
	}
	goto t
c:
	gG = m.Env.PyUnicode_Concat(m, q, x)
	a = m.M
	bt = gG
	goto bG
bs:
	cQ = 0
	bu = Fn4137(m, ax, D)
	a = m.M
	if !(cQ <= bu) {
		ap = D
		aq = c
		ar = cQ
		as = 368
		goto af
	}
	cR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cR {
		goto at
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cS
	if cS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	if bu == bv {
		A = bv
		goto au
	}
	cT = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[117])))
	bw = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[118])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bw, gJ)
	a = m.M
	if ah == 0 {
		goto bH
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cU {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = ah
bJ:
	h = Fn4133(m, ax, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	by = 369
	if h != 0 {
		goto bK
	}
	e = c
	f = 0
	g = by
	goto a
I:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aC == 0 {
		goto J
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ec {
		goto J
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ed
	if ed != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
J:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ee
	if aa == ee {
		goto K
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ef {
		goto K
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eg
	if eg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
K:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aD == 0 {
		goto L
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eh {
		goto L
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ei
	if ei != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
L:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aE == 0 {
		goto M
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ej {
		goto M
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ek
	if ek != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
M:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = el
	aF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aF == el {
		goto N
	}
	em = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < em {
		goto N
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = en
	if en != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
N:
	eo = m.G1
	Fn4053(m, eo+3106, 372, eo+1180)
	a = m.M
	Fn4096(m, bE, b+128, b+140, b+136)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != 0 {
		goto bL
	}
	hB = m.G1
	hC = m.G6
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	m.Env.PyErr_SetString(m, hD, hB+43478)
	a = m.M
	V = 374
O:
	eP = *(*int32)(unsafe.Add(a, uint32(bE)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = Y
	if aL == 0 {
		goto P
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eQ {
		goto P
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eR
	if eR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
P:
	if y == 0 {
		goto Q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eS {
		goto Q
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eT
	if eT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	if z != 0 {
		goto bM
	}
	e = c
	f = E
	g = V
	goto a
au:
	hl = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[119])))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if dP == 0 {
		goto bN
	}
	hn = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, c, dO)
	a = m.M
	R = hn
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	dQ = 377
	if R == 0 {
		e = c
		f = A
		g = dQ
		goto a
	}
	dR = Fn4137(m, J, R)
	a = m.M
	if dR < 0 {
		e = c
		f = A
		g = dQ
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dS {
		goto av
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dT
	if dT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	if dR|bu != 0 {
		goto bP
	}
	Z = c
bQ:
	ea = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ea <= 1073741823 {
		goto bR
	}
	H = Z
	p = b
	I = A
	goto l
bH:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto aw
	}
	gK = m.G16
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, cV, gL)
	a = m.M
	if gM != 0 {
		goto bS
	}
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cW
	cX = cW
bT:
	e = c
	f = cX
	g = 369
	goto a
aw:
	bx = Fn4059(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bx
	if bx != 0 {
		ai = bx
		goto bJ
	}
	cX = 0
	goto bT
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bK:
	cY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cY {
		goto ax
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cZ
	if cZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	gN = m.G9
	if h == gN {
		goto ay
	}
	gO = m.G10
	if h == gO {
		goto ay
	}
	gP = m.G5
	if h != gP {
		goto bU
	}
ay:
	gQ = m.G9
	c2 = base.B2i32(h == gQ)
bV:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if c2 == 0 {
		goto bW
	}
	if 1073741823 < N {
		goto az
	}
	c3 = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c3
	if c3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
az:
	gR = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[120])))
	gS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if c5 == 0 {
		goto bX
	}
	gT = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, d, c4)
	a = m.M
	n = gT
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	if n != 0 {
		goto bZ
	}
	e = c
	f = 0
	g = by
	goto a
bU:
	c0 = 0
	c1 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if c1 < c0 {
		e = c
		f = c0
		g = by
		goto a
	}
	c2 = c1
	goto bV
d:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c6
	c7 = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[117])))
	bA = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[121])))
	gW = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bA, gW)
	a = m.M
	if ak == c6 {
		goto b0
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c8 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c8 + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ak
	al = ak
b2:
	i = Fn4133(m, ax, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	bC = 370
	if i != 0 {
		goto b3
	}
	e = c
	f = 0
	g = bC
	goto a
aA:
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	r = bz
	goto d
bZ:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if aj < 1073741824 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	r = n
	goto d
bW:
	if N < 1073741824 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	r = h
	goto d
bX:
	gU = m.Env.PyObject_GetAttr(m, d, c4)
	a = m.M
	n = gU
	goto bY
b5:
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	if N == 1073741823 {
		r = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N == 0 {
		bz = h
		goto aA
	}
	r = h
	goto d
b4:
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if aj == 1073741823 {
		r = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		r = n
		goto d
	}
	bz = n
	goto aA
b0:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto aB
	}
	gX = m.G16
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, c9, gY)
	a = m.M
	if gZ != 0 {
		goto b6
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = da
	e = c
	f = da
	g = 370
	goto a
aB:
	bB = Fn4059(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bB
	if bB != 0 {
		al = bB
		goto b2
	}
	e = c
	f = 0
	g = 370
	goto a
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
b3:
	db = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < db {
		goto aC
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dc
	if dc != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	g0 = m.G9
	if i == g0 {
		goto aD
	}
	g1 = m.G10
	if i == g1 {
		goto aD
	}
	g2 = m.G5
	if i != g2 {
		goto b7
	}
aD:
	g3 = m.G9
	df = base.B2i32(i == g3)
b8:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if df == 0 {
		goto b9
	}
	if 1073741823 < O {
		goto aE
	}
	dg = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dg
	if dg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aE:
	g4 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[122])))
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	di = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if di == 0 {
		goto ca
	}
	g6 = m.T0[di].(func(*base.Module, int32, int32) int32)(m, d, dh)
	a = m.M
	o = g6
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	if o != 0 {
		goto cc
	}
	e = c
	f = 0
	g = bC
	goto a
b7:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if de < dd {
		e = c
		f = dd
		g = bC
		goto a
	}
	df = de
	goto b8
e:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dj
	E = Fn4132(m, r, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	if E != 0 {
		goto cd
	}
	ap = r
	aq = c
	ar = dj
	as = 370
	goto af
aF:
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	t = bD
	goto e
cc:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if am < 1073741824 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	t = o
	goto e
b9:
	if O < 1073741824 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	t = i
	goto e
ca:
	g7 = m.Env.PyObject_GetAttr(m, d, dh)
	a = m.M
	o = g7
	goto cb
cf:
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	if O == 1073741823 {
		t = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O == 0 {
		bD = i
		goto aF
	}
	t = i
	goto e
ce:
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	if am == 1073741823 {
		t = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		t = o
		goto e
	}
	bD = o
	goto aF
cd:
	dk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dk {
		goto aG
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dl
	if dl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dm {
		goto aH
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dn
	if dn != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aH:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = do
	bE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(bE)+92))
	bF = g8
cg:
	P = *(*int32)(unsafe.Add(a, uint32(bF)))
	if P == 0 {
		goto ch
	}
	g9 = m.G5
	if P != g9 {
		goto ci
	}
ch:
	dp = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if dp != 0 {
		bF = dp
		goto cg
	}
	bG = 0
	Y = bG
	y = bG
	z = bG
cj:
	hb = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[123])))
	hc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if dt == 0 {
		goto ck
	}
	hd = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, d, ds)
	a = m.M
	j = hd
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	if j != 0 {
		goto cm
	}
	aa = 0
	goto I
ci:
	dq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dq {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dq + 1
cn:
	bH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dr {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dr + 1
co:
	ha = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	Y = P
	y = bH
	z = ha
	goto cj
ck:
	he = m.Env.PyObject_GetAttr(m, d, ds)
	a = m.M
	j = he
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	du = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < du {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = du + 1
cp:
	hf = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[124])))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	if dw == 0 {
		goto cq
	}
	hh = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, c, dv)
	a = m.M
	Q = hh
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	if Q != 0 {
		goto cs
	}
	aa = j
	goto I
cq:
	hi = m.Env.PyObject_GetAttr(m, c, dv)
	a = m.M
	Q = hi
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	an = m.Env.PyObject_VectorcallMethod(m, hk, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dx {
		goto aI
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dy
	if dy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dz {
		goto aJ
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dA
	if dA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aJ:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dC {
		goto aK
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dD
	if dD != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aK:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dE
	if an == dE {
		aa = dB
		goto I
	}
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dF {
		goto aL
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dG
	if dG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aL:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dH
	if y == dH {
		goto R
	}
	dI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dI {
		goto R
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dJ
	if dJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	if Y == 0 {
		goto S
	}
	dK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dK {
		goto S
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dL
	if dL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
S:
	if z == 0 {
		goto T
	}
	dM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dM {
		goto T
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dN
	if dN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	A = E
	goto au
bN:
	ho = m.Env.PyObject_GetAttr(m, c, dO)
	a = m.M
	R = ho
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dU + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	hp = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	if F == 0 {
		goto cu
	}
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dV + 1
cv:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[127])))
	u = m.Env.PyObject_VectorcallMethod(m, hr, b+64, int32(-2147483647), F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dW {
		goto aM
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dX
	if dX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	dY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dY {
		goto aN
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dZ
	if dZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	if u != 0 {
		goto cw
	}
cu:
	e = c
	f = A
	g = 381
	goto a
cw:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d0 {
		goto aO
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d1
	if d1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	hs = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[112])))
	ht = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if d3 == 0 {
		goto cx
	}
	hu = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, d, d2)
	a = m.M
	S = hu
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	bI = 382
	if S != 0 {
		goto cz
	}
	e = u
	f = A
	g = bI
	goto a
cx:
	hv = m.Env.PyObject_GetAttr(m, d, d2)
	a = m.M
	S = hv
	goto cy
cz:
	hw = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[124])))
	hx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if d5 == 0 {
		goto cA
	}
	hy = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, u, d4)
	a = m.M
	T = hy
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	if T != 0 {
		goto cC
	}
	e = u
	f = A
	g = bI
	goto a
cA:
	hz = m.Env.PyObject_GetAttr(m, u, d4)
	a = m.M
	T = hz
	goto cB
cC:
	hA = m.Env.PyObject_SetItem(m, S, T, u)
	a = m.M
	if !(0 <= hA) {
		e = u
		f = A
		g = bI
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d6 {
		goto aP
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d7
	if d7 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d8 {
		goto aQ
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d9
	if d9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	Z = u
	goto bQ
bR:
	eb = ea + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eb
	bO = Z
	aR = Z
	bP = eb
	aS = A
	goto ah
bL:
	ep = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ep {
		eq = 0
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ep + 1
	hE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eq = hE
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eq
	er = b + 68
	es = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[128])))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[129])))
	if bJ != hF {
		goto cE
	}
	et = 24
cF:
	eu = *(*int32)(unsafe.Add(a, uint32(aG+et)))
	if eu == 0 {
		goto aR
	}
	hI = m.T0[eu].(func(*base.Module, int32, int32, int32, int32) int32)(m, aG, er, -2147483646, 0)
	a = m.M
	s = hI
cG:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aH == 0 {
		goto U
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ev {
		goto U
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ew
	if ew != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ex {
		goto aS
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ey
	if ey != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aS:
	ez = 374
	if s == 0 {
		V = ez
		goto O
	}
	eA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eA {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = eA + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	ao = m.Env.PyObject_VectorcallMethod(m, hL, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ao
	eB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eB {
		goto V
	}
	bK = eB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		eD = bK
		goto cI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eC {
		goto V
	}
	eD = eC
cI:
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eE
	if eE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	if ao == 0 {
		V = ez
		goto O
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eF {
		goto aT
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eG
	if eG != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aT:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eH
	eI = m.Env.PyThreadState_Get(m)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aJ == eH {
		goto aU
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if hM == ab {
		goto aU
	}
	hN = m.Env.PyException_SetTraceback(m, aJ, ab)
	a = m.M
aU:
	aK = *(*int32)(unsafe.Add(a, uint32(eI)+88))
	*(*int32)(unsafe.Add(a, uint32(eI)+88)) = aJ
	if aK == 0 {
		goto W
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eJ {
		goto W
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eK
	if eK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
W:
	if aI == 0 {
		goto X
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eL {
		goto X
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eM
	if eM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
X:
	if ab == 0 {
		goto Y
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eN {
		goto Y
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eO
	if eO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Y:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bL
	V = 375
	goto O
aR:
	hJ = m.Env.PyObject_VectorcallDict(m, aG, er, int32(-2147483646), int32(0))
	a = m.M
	s = hJ
	goto cG
cE:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+85)))
	if hG&8 == 0 {
		goto aR
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bJ)+28))
	et = hH
	goto cF
bM:
	eU = *(*int32)(unsafe.Add(a, uint32(z)))
	if !(eU <= 1073741823) {
		e = c
		f = E
		g = V
		goto a
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eV
	if eV != 0 {
		e = c
		f = E
		g = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	e = c
	f = E
	g = V
	goto a
ba:
	hS = *(*int32)(unsafe.Add(a, uint32(W)))
	bO = W
	aR = 0
	bP = hS
	aS = ad
	goto ah
}
func Fn4168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var he, b, cA, hf, bg, cB, bS, cC, bT, cD, hg, hh, bU, cE, bV, cF int32
	var bh, hi, hj, hk, hl, hm, cG, bW, bX, cH, hn, cI, cJ, bY, ap, aq int32
	var ho, hp, hq, hr, cK, V, hs, ht, hu, e, cL, hv, cM, cN, bi, bZ int32
	var hw, hx, hy, cO, cP, hz, hA, v, cQ, cR, cS, hB, hC, c, cT, b0 int32
	var cU, cV, cW, hD, cX, hE, cY, hF, hG, J, q, cZ, hH, b1, hI, aJ int32
	var c0, c1, hJ, hK, hL, c2, W, x, b2, c3, c4, c5, c6, hM, hN, hO int32
	var hP, c7, c8, bj, c9, da, db, dc, hQ, b3, hR, aK, dd, de, hS, hT int32
	var hU, df, C, hV, dg, hW, dh, hX, hY, i, di, dj, hZ, dk, h0, dl int32
	var h1, h2, y, b4, dm, h3, b5, h4, aL, dn, do, h5, h6, h7, dp, D int32
	var h8, dq, h9, dr, ia, ib, K, ds, dt, du, dv, ic, b6, id, aM, dw int32
	var dx, ie, ig, ih, dy, E, ii, dz, ij, dA, ik, il, ar, dB, dC, im int32
	var in, b7, b8, dD, dE, dF, dG, aN, as, dH, dI, dJ, r, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, io, dU, ip, dV, iq, ir, j, dW, is int32
	var it, dX, b9, iu, dY, dZ, iv, iw, ix, iy, iz, iA, iB, iC, d0, d1 int32
	var iD, s, d2, d3, d4, iE, d5, iF, d6, iG, iH, d7, d8, d9, ea, X int32
	var iI, ca, Y, iJ, eb, cb, ec, cc, ed, iK, Z, aa, ab, iL, ee, iM int32
	var ef, iN, iO, f, eg, at, eh, iP, ei, ej, iQ, bk, ek, el, em, en int32
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, cd, ez, eA, eB, ce int32
	var iR, L, F, iS, eC, iT, iU, iV, iW, iX, eD, cf, eE, eF, cg, eG int32
	var iY, eH, ch, eI, iZ, aO, eJ, i0, ci, eK, eL, bl, eM, eN, d, i1 int32
	var eO, i2, eP, i3, i4, N, eQ, i5, cj, i6, aP, eR, eS, i7, i8, i9 int32
	var eT, ac, z, eU, eV, eW, eX, ja, jb, jc, jd, eY, eZ, e0, e1, e2 int32
	var e3, je, ck, jf, aQ, e4, e5, jg, jh, ji, e6, G, jj, e7, jk, e8 int32
	var jl, jm, g, e9, fa, fb, jn, fc, jo, fd, jp, jq, w, cl, cm, fe int32
	var jr, cn, js, aR, ff, fg, jt, ju, jv, fh, H, jw, fi, jx, fj, jy int32
	var jz, O, fk, fl, fm, fn, fo, jA, co, jB, aS, fp, fq, jC, jD, jE int32
	var fr, I, jF, fs, jG, ft, jH, jI, au, fu, fv, jJ, jK, cp, cq, fw int32
	var fx, fy, fz, av, aT, fA, fB, fC, A, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, jL, fP, jM, fQ, jN, jO, k, fR, jP, jQ, fS int32
	var cr, jR, fT, fU, jS, jT, jU, jV, jW, jX, jY, jZ, fV, fW, j0, t int32
	var fX, fY, j1, fZ, j2, f0, j3, j4, f1, f2, cs, f3, f4, aw, j5, ct int32
	var ad, j6, f5, cu, f6, cv, f7, j7, bm, bn, bo, j8, f8, j9, f9, ka int32
	var kb, u, ga, ax, gb, kc, gc, gd, kd, bp, ge, gf, gg, gh, gi, gj int32
	var gk, gl, cw, ke, kf, kg, bq, gm, gn, gp, br, gq, gr, gs, bs, bt int32
	var bu, bv, bw, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int32
	var gG, bx, by, bz, bA, bB, bC, gH, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var gI, gJ, a2, a3, a4, a5, a6, a7, a8, ay, az, aA, aB, aC, aD, aE int32
	var gK, gL, a9, ba, ae, bb, bc, af, gM, gN, gO, gP, cx, P, Q, R int32
	var S, T, gQ, gR, aF, aG, aH, aI, bD, bE, bF, bG, bH, bI, bJ, gS int32
	var gT, ag, ah, ai, aj, ak, al, gU, gV, h, l, n, o, p, gW, kh int32
	var cy, bK, cz, bL, bM, gX, am, an, ao, gY, gZ, g0, U, B, bN, g1 int32
	var g2, bO, g3, g4, bd, bP, ki, kj, kk, bQ, g5, g6, bR, g7, g8, g9 int32
	var be, bf int32
	var kl, km, kn, ha, hb, ko, kp, hc, hd int64
	var kq, kr float64
	_, _ = hk, kk
	he = m.G0
	b = he - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cA = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hf
	kl = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kl
	if l3 == 0 {
		goto J
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bg < 0 {
		goto i
	}
	if bg == 0 {
		goto J
	}
	cB = l1 + l2<<2
	switch l2 {
	case 0:
		goto aY
	case 1:
		goto K
	case 2:
		goto aZ
	default:
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bh + 31413
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh + 21920
	hi = m.G12
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_Format(m, hj, bh+104287, b)
	a = m.M
j:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bR == 0 {
		goto q
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < g7 {
		goto q
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = g8
	if g8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
q:
	g9 = m.G1
	Fn4053(m, g9+31276, 517, g9+1180)
	a = m.M
	be = 0
	bf = b
k:
	m.G0 = bf + 80
	return be
i:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bQ == 0 {
		goto j
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < g5 {
		goto j
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = g6
	if g6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	goto j
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bP + 31413
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bP + 21920
	ki = m.G12
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = m.Env.PyErr_Format(m, kj, bP+104287, b+32)
	a = m.M
	goto i
a1:
	bd = ap + 2
	goto c
a2:
	bd = ap + 3
	goto c
l:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != 0 {
		goto a3
	}
	hs = m.G1
	ht = m.G6
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	m.Env.PyErr_SetString(m, hu, hs+43478)
	a = m.M
L:
	g0 = m.G1
	Fn4053(m, g0+31276, 518, g0+1180)
	a = m.M
	U = 0
	B = b
m:
	bN = *(*int32)(unsafe.Add(a, uint32(B)+56))
	if bN == 0 {
		goto r
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g1 {
		goto r
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = g2
	if g2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
r:
	bO = *(*int32)(unsafe.Add(a, uint32(B)+60))
	if bO == 0 {
		be = U
		bf = B
		goto k
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < g3 {
		be = U
		bf = B
		goto k
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = g4
	if g4 != 0 {
		be = U
		bf = B
		goto k
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	be = U
	bf = B
	goto k
M:
	cG = (2 - l2) & 3
	if cG == 0 {
		bY = l2
		goto a4
	}
	bW = l2
	bX = b + 56 + l2<<2
	cH = cG
a5:
	hn = *(*int32)(unsafe.Add(a, uint32(bX)))
	if hn == 0 {
		bd = bW
		goto c
	}
	cI = bW + 1
	cJ = cH + -1
	if cJ != 0 {
		bW = cI
		bX = bX + 4
		cH = cJ
		goto a5
	}
	bY = cI
a4:
	if uint32(l2+1) < 3 {
		goto l
	}
	ap = bY
	aq = b + 56 + bY<<2
a6:
	ho = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ho == 0 {
		bd = ap
		goto c
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if hp != 0 {
		goto a7
	}
	bd = ap + 1
	goto c
aY:
	hl = m.G1
	hm = Fn4093(m, l3, cB, b+64, b+56, l2, bg, hl+31413)
	a = m.M
	if hm < 0 {
		goto i
	}
	goto M
J:
	if l2 != 2 {
		goto a0
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cE {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cE + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cF {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cF + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bV
	goto l
K:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cD {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cD + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bT
	hg = m.G1
	hh = Fn4093(m, l3, cB, b+64, b+56, l2, bg, hg+31413)
	a = m.M
	if hh < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto M
aZ:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cC {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cC + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bS
	goto K
a7:
	hq = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	if hq == 0 {
		goto a1
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	if hr == 0 {
		goto a2
	}
	cK = ap + 4
	if cK != 2 {
		ap = cK
		aq = aq + 16
		goto a6
	}
	goto l
a3:
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cL {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cL + 1
bc:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cM = b + 68
	cN = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[128])))
	bZ = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[129])))
	if bZ != hw {
		goto bd
	}
	cO = 24
be:
	cP = *(*int32)(unsafe.Add(a, uint32(bi+cO)))
	if cP == 0 {
		goto N
	}
	hz = m.T0[cP].(func(*base.Module, int32, int32, int32, int32) int32)(m, bi, cM, -2147483646, 0)
	a = m.M
	v = hz
bf:
	cQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cQ {
		goto O
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cR
	if cR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
O:
	if v == 0 {
		goto L
	}
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cS {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cS + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hv
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	c = m.Env.PyObject_VectorcallMethod(m, hC, b+64, int32(-2147483646), int32(0))
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cT {
		goto s
	}
	b0 = cT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b0
	if b0 != 0 {
		cV = b0
		goto bh
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cU {
		goto s
	}
	cV = cU
bh:
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cW
	if cW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if c == 0 {
		goto L
	}
	hD = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[114])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if cY == 0 {
		goto bi
	}
	hF = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, c, cX)
	a = m.M
	J = hF
bj:
	q = 0
	if J != 0 {
		goto bk
	}
	h = c
	l = q
	n = b
	o = 519
	p = 0
a:
	gW = m.G1
	Fn4053(m, gW+31276, o, gW+1180)
	a = m.M
	kh = *(*int32)(unsafe.Add(a, uint32(h)))
	cy = h
	bK = l
	cz = kh
	bL = n
	bM = p
bl:
	if 1073741823 < cz {
		am = bK
		an = bL
		ao = bM
		goto t
	}
	gX = cz + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = gX
	if gX != 0 {
		am = bK
		an = bL
		ao = bM
		goto t
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	am = bK
	an = bL
	ao = bM
t:
	if ao == 0 {
		U = am
		B = an
		goto m
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gY {
		U = am
		B = an
		goto m
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gZ
	if gZ != 0 {
		U = am
		B = an
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	U = am
	B = an
	goto m
N:
	hA = m.Env.PyObject_VectorcallDict(m, bi, cM, int32(-2147483646), int32(0))
	a = m.M
	v = hA
	goto bf
bd:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+85)))
	if hx&8 == 0 {
		goto N
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bZ)+28))
	cO = hy
	goto be
bi:
	hG = m.Env.PyObject_GetAttr(m, c, cX)
	a = m.M
	J = hG
	goto bj
bk:
	cZ = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[117])))
	b1 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[118])))
	hI = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, hH, b1, hI)
	a = m.M
	if aJ == 0 {
		goto bm
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < c0 {
		W = aJ
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c0 + 1
	W = aJ
P:
	x = Fn4133(m, J, W)
	a = m.M
	if x != 0 {
		goto bn
	}
	b2 = 0
	bx = b2
	by = J
	bz = b2
	bA = b2
	bB = 519
	bC = W
u:
	gH = 0
	aU = bx
	aV = by
	aW = gH
	aX = bz
	aY = bA
	aZ = bB
	a0 = gH
	a1 = bC
Q:
	gI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gI {
		a2 = aU
		a3 = aW
		a4 = aX
		a5 = aY
		a6 = aZ
		a7 = a0
		a8 = a1
		goto v
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gJ
	if gJ != 0 {
		a2 = aU
		a3 = aW
		a4 = aX
		a5 = aY
		a6 = aZ
		a7 = a0
		a8 = a1
		goto v
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	a2 = aU
	a3 = aW
	a4 = aX
	a5 = aY
	a6 = aZ
	a7 = a0
	a8 = a1
v:
	if a3 == 0 {
		a9 = a2
		ba = a4
		ae = a5
		bb = a6
		bc = a7
		af = a8
		goto w
	}
	ay = a2
	az = a3
	aA = a4
	aB = a5
	aC = a6
	aD = a7
	aE = a8
x:
	gK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gK {
		a9 = ay
		ba = aA
		ae = aB
		bb = aC
		bc = aD
		af = aE
		goto w
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gL
	if gL != 0 {
		a9 = ay
		ba = aA
		ae = aB
		bb = aC
		bc = aD
		af = aE
		goto w
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	a9 = ay
	ba = aA
	ae = aB
	bb = aC
	bc = aD
	af = aE
w:
	if af == 0 {
		goto y
	}
	gM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gM {
		goto y
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gN
	if gN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
y:
	if ae == 0 {
		goto z
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gO {
		goto z
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gP
	if gP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
z:
	cx = 0
	if a9 == cx {
		aF = cx
		aG = ba
		aH = bb
		aI = bc
		goto n
	}
	P = a9
	Q = cx
	R = ba
	S = bb
	T = bc
d:
	gQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gQ {
		aF = Q
		aG = R
		aH = S
		aI = T
		goto n
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gR
	if gR != 0 {
		aF = Q
		aG = R
		aH = S
		aI = T
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aF = Q
	aG = R
	aH = S
	aI = T
n:
	if aG == 0 {
		ag = c
		ah = q
		ai = aF
		aj = b
		ak = aH
		al = aI
		goto A
	}
	bD = c
	bE = q
	bF = aF
	bG = b
	bH = aG
	bI = aH
	bJ = aI
bo:
	gS = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gS {
		ag = bD
		ah = bE
		ai = bF
		aj = bG
		ak = bI
		al = bJ
		goto A
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gT
	if gT != 0 {
		ag = bD
		ah = bE
		ai = bF
		aj = bG
		ak = bI
		al = bJ
		goto A
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	ag = bD
	ah = bE
	ai = bF
	aj = bG
	ak = bI
	al = bJ
A:
	if ai == 0 {
		h = ag
		l = ah
		n = aj
		o = ak
		p = al
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gU {
		h = ag
		l = ah
		n = aj
		o = ak
		p = al
		goto a
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gV
	if gV != 0 {
		h = ag
		l = ah
		n = aj
		o = ak
		p = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	h = ag
	l = ah
	n = aj
	o = ak
	p = al
	goto a
R:
	bx = gC
	by = gD
	bz = gE
	bA = gF
	bB = gG
	bC = 0
	goto u
S:
	gC = gy
	gD = gz
	gE = gA
	gF = 0
	gG = gB
	goto R
T:
	gx = 0
	gy = gx
	gz = gv
	gA = gx
	gB = gw
	goto S
U:
	gv = J
	gw = 519
	goto T
bm:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto bp
	}
	hJ = m.G16
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_GivenExceptionMatches(m, c1, hK)
	a = m.M
	if hL == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	c2 = Fn4059(m, b1)
	a = m.M
	if c2 == 0 {
		goto U
	}
	W = c2
	goto P
bn:
	c3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c3 {
		goto V
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c4
	if c4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
V:
	c5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c5 {
		goto W
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c6
	if c6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	hM = m.G9
	if x == hM {
		goto X
	}
	hN = m.G10
	if x == hN {
		goto X
	}
	hO = m.G5
	if x != hO {
		goto bq
	}
X:
	hP = m.G9
	c9 = base.B2i32(x == hP)
br:
	da = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < da {
		goto Y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = db
	if db != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	if c9 != 0 {
		goto bs
	}
	d = 0
e:
	i1 = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[114])))
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(i2)+72))
	if eP == 0 {
		goto bt
	}
	i3 = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, c, eO)
	a = m.M
	N = i3
bu:
	if N != 0 {
		goto bv
	}
	h = c
	l = q
	n = b
	o = 529
	p = d
	goto a
bq:
	c7 = 0
	c8 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if c7 <= c8 {
		c9 = c8
		goto br
	}
	bj = 0
	a2 = bj
	a3 = x
	a4 = bj
	a5 = bj
	a6 = 519
	a7 = c7
	a8 = bj
	goto v
B:
	h = c
	l = q
	n = b
	o = 520
	p = 0
	goto a
Z:
	gy = i
	gz = y
	gA = 0
	gB = 520
	goto S
aa:
	gC = i
	gD = y
	gE = K
	gF = 0
	gG = 521
	goto R
ab:
	gu = 0
	P = N
	Q = gu
	R = gu
	S = 529
	T = d
	goto d
o:
	gt = 0
	ay = bs
	az = bt
	aA = bu
	aB = gt
	aC = bv
	aD = bw
	aE = gt
	goto x
ac:
	e1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e1 {
		goto ad
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e2
	if e2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	if e0 != 0 {
		goto bw
	}
	br = d
ae:
	gq = *(*int32)(unsafe.Add(a, uint32(c)))
	if gq <= 1073741823 {
		goto bx
	}
	am = c
	an = b
	ao = br
	goto t
af:
	Fn4104(m, X, aa, Z, ab)
	a = m.M
	h = c
	l = q
	n = b
	o = 524
	p = r
	goto a
bs:
	dc = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[117])))
	b3 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[133])))
	hR = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, hQ, b3, hR)
	a = m.M
	if aK == 0 {
		goto by
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dd {
		C = aK
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dd + 1
	C = aK
ag:
	hV = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[134])))
	hW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if dh == 0 {
		goto bz
	}
	hX = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, C, dg)
	a = m.M
	i = hX
bA:
	if i != 0 {
		goto bB
	}
	gv = C
	gw = 520
	goto T
by:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto bC
	}
	hS = m.G16
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_GivenExceptionMatches(m, de, hT)
	a = m.M
	if hU == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	df = Fn4059(m, b3)
	a = m.M
	if df == 0 {
		goto B
	}
	C = df
	goto ag
bz:
	hY = m.Env.PyObject_GetAttr(m, C, dg)
	a = m.M
	i = hY
	goto bA
bB:
	di = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < di {
		goto ah
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dj
	if dj != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	hZ = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[124])))
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dl == 0 {
		goto bD
	}
	h1 = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, c, dk)
	a = m.M
	y = h1
bE:
	if y != 0 {
		goto bF
	}
	b4 = 0
	P = i
	Q = b4
	R = b4
	S = 520
	T = b4
	goto d
bD:
	h2 = m.Env.PyObject_GetAttr(m, c, dk)
	a = m.M
	y = h2
	goto bE
bF:
	dm = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[117])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[133])))
	h4 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, h3, b5, h4)
	a = m.M
	if aL == 0 {
		goto bG
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dn {
		D = aL
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dn + 1
	D = aL
ai:
	h8 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[135])))
	h9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if dr == 0 {
		goto bH
	}
	ia = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, D, dq)
	a = m.M
	K = ia
bI:
	ds = 0
	if K != 0 {
		goto bJ
	}
	bx = i
	by = y
	bz = 0
	bA = D
	bB = 520
	bC = ds
	goto u
bG:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto bK
	}
	h5 = m.G16
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_GivenExceptionMatches(m, do, h6)
	a = m.M
	if h7 == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dp = Fn4059(m, b5)
	a = m.M
	if dp == 0 {
		goto Z
	}
	D = dp
	goto ai
bH:
	ib = m.Env.PyObject_GetAttr(m, D, dq)
	a = m.M
	K = ib
	goto bI
bJ:
	dt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dt {
		goto aj
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = du
	if du != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	dv = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[117])))
	b6 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[133])))
	id = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, ic, b6, id)
	a = m.M
	if aM == 0 {
		goto bL
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dw {
		E = aM
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dw + 1
	E = aM
ak:
	ii = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[136])))
	ij = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if dA == 0 {
		goto bM
	}
	ik = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, E, dz)
	a = m.M
	ar = ik
bN:
	if ar != 0 {
		goto bO
	}
	bx = i
	by = y
	bz = K
	bA = E
	bB = 521
	bC = ds
	goto u
bL:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto bP
	}
	ie = m.G16
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_GivenExceptionMatches(m, dx, ig)
	a = m.M
	if ih == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	dy = Fn4059(m, b6)
	a = m.M
	if dy == 0 {
		goto aa
	}
	E = dy
	goto ak
bM:
	il = m.Env.PyObject_GetAttr(m, E, dz)
	a = m.M
	ar = il
	goto bN
bO:
	dB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dB {
		goto al
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dC
	if dC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
al:
	im = *(*int32)(unsafe.Add(a, uint32(i)+4))
	in = m.G21
	if im == in {
		goto bQ
	}
	aN = i
	as = 0
	dH = -2147483645
	dI = b + 64 | 4
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	dJ = 0
	r = Fn4046(m, aN, dI, dH, dJ)
	a = m.M
	if as == dJ {
		goto C
	}
	dK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dK {
		goto C
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dL
	if dL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
C:
	dM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dM {
		goto am
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dN
	if dN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	dO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dO {
		goto an
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dP
	if dP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
an:
	dQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dQ {
		goto ao
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dR
	if dR != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ao:
	dS = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dS {
		goto ap
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dT
	if dT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ap:
	if r == 0 {
		goto B
	}
	io = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[137])))
	ip = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(ip)+72))
	if dV == 0 {
		goto bS
	}
	iq = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, e, dU)
	a = m.M
	j = iq
bT:
	if j != 0 {
		goto bU
	}
	h = c
	l = q
	n = b
	o = 522
	p = r
	goto a
bQ:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dD {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dD + 1
bV:
	dE = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dE {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dE + 1
bW:
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dF {
		goto aq
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dG
	if dG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aq:
	aN = b7
	as = b8
	dH = 4
	dI = b + 64
	goto bR
bS:
	ir = m.Env.PyObject_GetAttr(m, e, dU)
	a = m.M
	j = ir
	goto bT
bU:
	dW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	is = m.G28
	it = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[138])))
	if dW != is {
		goto bX
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if b9&1 == 0 {
		goto bY
	}
	iu = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	s = iu
f:
	if s != 0 {
		goto bZ
	}
	d2 = 0
	bs = d2
	bt = j
	bu = d2
	bv = 522
	bw = r
	goto o
b0:
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if dY != 0 {
		goto b1
	}
	d1 = d0
b2:
	iD = m.Env.PyLong_FromLong(m, d1+-1)
	a = m.M
	s = iD
	goto f
bX:
	iA = m.G29
	if dW != iA {
		goto b3
	}
	kq = *(*float64)(unsafe.Add(a, uint32(j)+8))
	iB = m.Env.PyFloat_FromDouble(m, base.F64_add(kq, float64(-1)))
	a = m.M
	s = iB
	goto f
bY:
	dY = b9 & 2
	dZ = int32(uint32(b9) >> 3)
	if dZ == 1 {
		goto b0
	}
	if dZ != 2 {
		goto b4
	}
	km = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	kn = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	ha = km<<30 | kn
	if dY != 0 {
		goto b5
	}
	hb = ha
b6:
	iv = m.Env.PyLong_FromLongLong(m, hb+-1)
	a = m.M
	s = iv
	goto f
b4:
	iw = m.G28
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+48))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	iz = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, j, dX)
	a = m.M
	s = iz
	goto f
b5:
	hb = 0 - ha
	goto b6
b3:
	iC = m.Env.PyNumber_InPlaceSubtract(m, j, dX)
	a = m.M
	s = iC
	goto f
b1:
	d1 = 0 - d0
	goto b2
bZ:
	d3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d3 {
		goto ar
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d4
	if d4 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	iE = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[137])))
	iF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(iF)+76))
	if d6 == 0 {
		goto b7
	}
	iG = m.T0[d6].(func(*base.Module, int32, int32, int32) int32)(m, e, d5, s)
	a = m.M
	d7 = iG
b8:
	d8 = 0
	if d8 <= d7 {
		goto b9
	}
	P = s
	Q = d8
	R = 0
	S = 522
	T = r
	goto d
b7:
	iH = m.Env.PyObject_SetAttr(m, e, d5, s)
	a = m.M
	d7 = iH
	goto b8
b9:
	d9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d9 {
		goto as
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ea
	if ea != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
as:
	X = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iI = *(*int32)(unsafe.Add(a, uint32(X)+92))
	ca = iI
ca:
	Y = *(*int32)(unsafe.Add(a, uint32(ca)))
	if Y == 0 {
		goto cb
	}
	iJ = m.G5
	if Y != iJ {
		goto cc
	}
cb:
	eb = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	if eb != 0 {
		ca = eb
		goto ca
	}
	cb = 0
	Z = cb
	aa = cb
	ab = cb
cd:
	iL = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[123])))
	iM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iM)+72))
	if ef == 0 {
		goto ce
	}
	iN = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, e, ee)
	a = m.M
	f = iN
cf:
	if f == 0 {
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eg {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eg + 1
cg:
	at = m.Env.PyList_New(m, int32(1))
	a = m.M
	if at == 0 {
		goto ch
	}
	eh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eh {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eh + 1
ci:
	iP = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(iP))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ej
	iQ = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bk = m.Env.PyObject_VectorcallMethod(m, iQ, b+64, int32(-2147483644), int32(0))
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ek {
		goto at
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = el
	if el != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	em = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < em {
		goto au
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = en
	if en != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
au:
	eo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eo {
		goto av
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ep
	if ep != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
av:
	if bk == 0 {
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eq {
		goto aw
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = er
	if er != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aw:
	if aa == 0 {
		goto D
	}
	es = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < es {
		goto D
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = et
	if et != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
D:
	if Z == 0 {
		goto E
	}
	eu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eu {
		goto E
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ev
	if ev != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	if ab == 0 {
		d = r
		goto e
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ew {
		d = r
		goto e
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ex
	if ex != 0 {
		d = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	d = r
	goto e
cc:
	ec = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ec {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ec + 1
cj:
	cc = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ed {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = ed + 1
ck:
	iK = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	Z = Y
	aa = cc
	ab = iK
	goto cd
ce:
	iO = m.Env.PyObject_GetAttr(m, e, ee)
	a = m.M
	f = iO
	goto cf
b:
	ce = *(*int32)(unsafe.Add(a, uint32(X)+88))
	iR = m.G55
	if ce == 0 {
		goto af
	}
	L = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	F = *(*int32)(unsafe.Add(a, uint32(iR)))
	if L != F {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(X)+88)) = 0
	bl = ce
cm:
	eM = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eM {
		goto F
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eN
	if eN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
F:
	Fn4104(m, X, aa, Z, ab)
	a = m.M
	d = r
	goto e
ch:
	ey = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ey {
		goto b
	}
	cd = ey + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		eA = cd
		goto cn
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ez {
		goto b
	}
	eA = ez
cn:
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eB
	if eB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
cl:
	iS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(iS)+84))
	if eC&67108864 == 0 {
		goto co
	}
	iT = Fn4094(m, L, F)
	a = m.M
	ci = iT
ax:
	if ci == 0 {
		goto af
	}
	eK = *(*int32)(unsafe.Add(a, uint32(X)+88))
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(X)+88)) = eL
	if eK == eL {
		goto F
	}
	bl = eK
	goto cm
co:
	iU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+84))
	if -1 < iV {
		goto p
	}
	if -1 < eC {
		goto p
	}
	iW = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if iW&1073741824 == 0 {
		goto p
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if iX&64 == 0 {
		goto p
	}
	eD = 1
	if L == F {
		aO = eD
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if cf == 0 {
		goto cp
	}
	eE = 0
	eF = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	if eF < 1 {
		aO = eE
		goto g
	}
	cg = cf + 16
	eG = eF
cq:
	iY = *(*int32)(unsafe.Add(a, uint32(cg)))
	if iY == F {
		goto cr
	}
	eH = eG + -1
	if eH == 0 {
		aO = eE
		goto g
	}
	cg = cg + 4
	eG = eH
	goto cq
p:
	i0 = m.Env.PyErr_GivenExceptionMatches(m, L, F)
	a = m.M
	ci = i0
	goto ax
ay:
	ci = eJ
	goto ax
g:
	eJ = aO
	goto ay
cp:
	ch = L
cs:
	if ch == 0 {
		goto ct
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ch)+128))
	if eI != F {
		ch = eI
		goto cs
	}
	aO = eD
	goto g
cr:
	eJ = 1
	goto ay
ct:
	iZ = m.G18
	aO = base.B2i32(F == iZ)
	goto g
bt:
	i4 = m.Env.PyObject_GetAttr(m, c, eO)
	a = m.M
	N = i4
	goto bu
bv:
	eQ = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[117])))
	cj = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[121])))
	i6 = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, i5, cj, i6)
	a = m.M
	if aP == 0 {
		goto cu
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eR {
		ac = aP
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eR + 1
	ac = aP
az:
	z = Fn4133(m, N, ac)
	a = m.M
	if z != 0 {
		goto cv
	}
	P = N
	Q = ac
	R = 0
	S = 529
	T = d
	goto d
cu:
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS == 0 {
		goto cw
	}
	i7 = m.G16
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_GivenExceptionMatches(m, eS, i8)
	a = m.M
	if i9 == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	eT = Fn4059(m, cj)
	a = m.M
	if eT == 0 {
		goto ab
	}
	ac = eT
	goto az
cv:
	eU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eU {
		goto aA
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eV
	if eV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aA:
	eW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eW {
		goto aB
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eX
	if eX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aB:
	ja = m.G9
	if z == ja {
		goto aC
	}
	jb = m.G10
	if z == jb {
		goto aC
	}
	jc = m.G5
	if z != jc {
		goto cx
	}
aC:
	jd = m.G9
	e0 = base.B2i32(z == jd)
	goto ac
cx:
	eY = 0
	eZ = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if eY <= eZ {
		e0 = eZ
		goto ac
	}
	aF = eY
	aG = z
	aH = 529
	aI = d
	goto n
aD:
	gs = 0
	ay = w
	az = g
	aA = gs
	aB = gs
	aC = 531
	aD = d
	aE = O
	goto x
cy:
	Fn4104(m, aw, bn, bm, bo)
	a = m.M
	h = c
	l = q
	n = b
	o = 534
	p = A
	goto a
bw:
	e3 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[117])))
	ck = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[133])))
	jf = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, je, ck, jf)
	a = m.M
	if aQ == 0 {
		goto cz
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e4 {
		G = aQ
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e4 + 1
	G = aQ
aE:
	jj = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[134])))
	jk = *(*int32)(unsafe.Add(a, uint32(G)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if e8 == 0 {
		goto cA
	}
	jl = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, G, e7)
	a = m.M
	g = jl
cB:
	if g != 0 {
		goto cC
	}
	e9 = 0
	P = G
	Q = e9
	R = e9
	S = 530
	T = d
	goto d
cz:
	e5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e5 == 0 {
		goto aF
	}
	jg = m.G16
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_GivenExceptionMatches(m, e5, jh)
	a = m.M
	if ji != 0 {
		goto cD
	}
	h = c
	l = q
	n = b
	o = 530
	p = d
	goto a
aF:
	e6 = Fn4059(m, ck)
	a = m.M
	if e6 != 0 {
		G = e6
		goto aE
	}
	h = c
	l = q
	n = b
	o = 530
	p = d
	goto a
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
cA:
	jm = m.Env.PyObject_GetAttr(m, G, e7)
	a = m.M
	g = jm
	goto cB
cC:
	fa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fa {
		goto aG
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fb
	if fb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aG:
	jn = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[124])))
	jo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if fd == 0 {
		goto cE
	}
	jp = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, c, fc)
	a = m.M
	w = jp
cF:
	cl = 530
	cm = 0
	if w != 0 {
		goto cG
	}
	bs = 0
	bt = g
	bu = cm
	bv = cl
	bw = d
	goto o
cE:
	jq = m.Env.PyObject_GetAttr(m, c, fc)
	a = m.M
	w = jq
	goto cF
cG:
	fe = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[117])))
	cn = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[133])))
	js = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jr, cn, js)
	a = m.M
	if aR == 0 {
		goto cH
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ff {
		H = aR
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ff + 1
	H = aR
aH:
	jw = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[141])))
	jx = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if fj == 0 {
		goto cI
	}
	jy = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, H, fi)
	a = m.M
	O = jy
cJ:
	fk = 0
	if O != 0 {
		goto cK
	}
	fl = 0
	aU = w
	aV = H
	aW = g
	aX = fk
	aY = fl
	aZ = 530
	a0 = d
	a1 = fl
	goto Q
cH:
	fg = m.Env.PyErr_Occurred(m)
	a = m.M
	if fg == 0 {
		goto cL
	}
	jt = m.G16
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_GivenExceptionMatches(m, fg, ju)
	a = m.M
	if jv == 0 {
		bs = w
		bt = g
		bu = cm
		bv = cl
		bw = d
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	fh = Fn4059(m, cn)
	a = m.M
	if fh == 0 {
		bs = w
		bt = g
		bu = cm
		bv = cl
		bw = d
		goto o
	}
	H = fh
	goto aH
cI:
	jz = m.Env.PyObject_GetAttr(m, H, fi)
	a = m.M
	O = jz
	goto cJ
cK:
	fm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fm {
		goto aI
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fn
	if fn != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aI:
	fo = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[117])))
	co = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[133])))
	jB = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, jA, co, jB)
	a = m.M
	if aS == 0 {
		goto cM
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fp {
		I = aS
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fp + 1
	I = aS
aJ:
	jF = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[136])))
	jG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(jG)+72))
	if ft == 0 {
		goto cN
	}
	jH = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, I, fs)
	a = m.M
	au = jH
cO:
	if au != 0 {
		goto cP
	}
	aU = w
	aV = I
	aW = g
	aX = fk
	aY = 0
	aZ = 531
	a0 = d
	a1 = O
	goto Q
cM:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto cQ
	}
	jC = m.G16
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = m.Env.PyErr_GivenExceptionMatches(m, fq, jD)
	a = m.M
	if jE == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	fr = Fn4059(m, co)
	a = m.M
	if fr == 0 {
		goto aD
	}
	I = fr
	goto aJ
cN:
	jI = m.Env.PyObject_GetAttr(m, I, fs)
	a = m.M
	au = jI
	goto cO
cP:
	fu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fu {
		goto aK
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fv
	if fv != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aK:
	jJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jK = m.G21
	if jJ == jK {
		goto cR
	}
	av = 0
	aT = g
	fA = b + 64 | 4
	fB = -2147483645
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	fC = 0
	A = Fn4046(m, aT, fA, fB, fC)
	a = m.M
	if av == fC {
		goto G
	}
	fD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fD {
		goto G
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fE
	if fE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
G:
	fF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fF {
		goto aL
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fG
	if fG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aL:
	fH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fH {
		goto aM
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fI
	if fI != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aM:
	fJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fJ {
		goto aN
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fK
	if fK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aN:
	fL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fL {
		goto aO
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fM
	if fM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aO:
	if A != 0 {
		goto cT
	}
	h = c
	l = q
	n = b
	o = 530
	p = d
	goto a
cR:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fw {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fw + 1
cU:
	fx = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fx {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fx + 1
cV:
	fy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fy {
		goto aP
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fz
	if fz != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aP:
	av = cq
	aT = cp
	fA = b + 64
	fB = 4
	goto cS
cT:
	if d == 0 {
		goto H
	}
	fN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fN {
		goto H
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fO
	if fO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	jL = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[137])))
	jM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(jM)+72))
	if fQ == 0 {
		goto cW
	}
	jN = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, e, fP)
	a = m.M
	k = jN
cX:
	if k != 0 {
		goto cY
	}
	h = c
	l = q
	n = b
	o = 532
	p = A
	goto a
cW:
	jO = m.Env.PyObject_GetAttr(m, e, fP)
	a = m.M
	k = jO
	goto cX
cY:
	fR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jP = m.G28
	jQ = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[138])))
	if fR != jP {
		goto cZ
	}
	cr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cr&1 == 0 {
		goto c0
	}
	jR = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	t = jR
h:
	if t != 0 {
		goto c1
	}
	bD = c
	bE = q
	bF = 0
	bG = b
	bH = k
	bI = 532
	bJ = A
	goto bo
c2:
	fV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if fT != 0 {
		goto c3
	}
	fW = fV
c4:
	j0 = m.Env.PyLong_FromLong(m, fW+-1)
	a = m.M
	t = j0
	goto h
cZ:
	jX = m.G29
	if fR != jX {
		goto c5
	}
	kr = *(*float64)(unsafe.Add(a, uint32(k)+8))
	jY = m.Env.PyFloat_FromDouble(m, base.F64_add(kr, float64(-1)))
	a = m.M
	t = jY
	goto h
c0:
	fT = cr & 2
	fU = int32(uint32(cr) >> 3)
	if fU == 1 {
		goto c2
	}
	if fU != 2 {
		goto c6
	}
	ko = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	kp = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	hc = ko<<30 | kp
	if fT != 0 {
		goto c7
	}
	hd = hc
c8:
	jS = m.Env.PyLong_FromLongLong(m, hd+-1)
	a = m.M
	t = jS
	goto h
c6:
	jT = m.G28
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+48))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+4))
	jW = m.T0[jV].(func(*base.Module, int32, int32) int32)(m, k, fS)
	a = m.M
	t = jW
	goto h
c7:
	hd = 0 - hc
	goto c8
c5:
	jZ = m.Env.PyNumber_InPlaceSubtract(m, k, fS)
	a = m.M
	t = jZ
	goto h
c3:
	fW = 0 - fV
	goto c4
c1:
	fX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fX {
		goto aQ
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fY
	if fY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aQ:
	j1 = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[137])))
	j2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(j2)+76))
	if f0 == 0 {
		goto c9
	}
	j3 = m.T0[f0].(func(*base.Module, int32, int32, int32) int32)(m, e, fZ, t)
	a = m.M
	f1 = j3
da:
	f2 = 0
	if f2 <= f1 {
		goto db
	}
	cs = 0
	ay = cs
	az = t
	aA = f2
	aB = cs
	aC = 532
	aD = A
	aE = cs
	goto x
c9:
	j4 = m.Env.PyObject_SetAttr(m, e, fZ, t)
	a = m.M
	f1 = j4
	goto da
db:
	f3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f3 {
		goto aR
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f4
	if f4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aR:
	aw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	ct = j5
dc:
	ad = *(*int32)(unsafe.Add(a, uint32(ct)))
	if ad == 0 {
		goto dd
	}
	j6 = m.G5
	if ad != j6 {
		goto de
	}
dd:
	f5 = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if f5 != 0 {
		ct = f5
		goto dc
	}
	cu = 0
	bm = cu
	bn = cu
	bo = cu
df:
	j8 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[123])))
	j9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(j9)+72))
	if f9 == 0 {
		goto dg
	}
	ka = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, e, f8)
	a = m.M
	u = ka
dh:
	if u == 0 {
		goto aS
	}
	ga = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ga {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ga + 1
di:
	ax = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ax == 0 {
		cw = u
		goto aT
	}
	gb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gb {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gb + 1
dj:
	kc = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(kc))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gd
	kd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	bp = m.Env.PyObject_VectorcallMethod(m, kd, b+64, int32(-2147483644), int32(0))
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ge {
		goto aU
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gf
	if gf != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aU:
	gg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gg {
		goto aV
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gh
	if gh != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aV:
	gi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gi {
		goto aW
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gj
	if gj != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aW:
	if bp == 0 {
		goto aS
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gk {
		goto aX
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gl
	if gl != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aX:
	Fn4034(m, bn)
	a = m.M
	Fn4034(m, bm)
	a = m.M
	Fn4034(m, bo)
	a = m.M
	br = A
	goto ae
de:
	f6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f6 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = f6 + 1
dk:
	cv = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < f7 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = f7 + 1
dl:
	j7 = m.Env.PyException_GetTraceback(m, ad)
	a = m.M
	bm = ad
	bn = cv
	bo = j7
	goto df
dg:
	kb = m.Env.PyObject_GetAttr(m, e, f8)
	a = m.M
	u = kb
	goto dh
aT:
	Fn4034(m, cw)
	a = m.M
	Fn4034(m, cw)
	a = m.M
	ke = m.G55
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = Fn4095(m, aw, kf)
	a = m.M
	if kg == 0 {
		goto cy
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+88)) = gm
	if bq == gm {
		goto I
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gn {
		goto I
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gp
	if gp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
I:
	Fn4104(m, aw, bn, bm, bo)
	a = m.M
	br = A
	goto ae
aS:
	cw = 0
	goto aT
bx:
	gr = gq + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = gr
	cy = c
	bK = c
	cz = gr
	bL = b
	bM = br
	goto bl
}
func Fn6905(m *base.Module, l0 int32) int32 {
	a := m.M
	var fD, j, fE, bw, fF, fG, fH, bx, by, aK, aY, bz, bA, bB, bC, bD int32
	var bE, aZ, fI, fJ, fK, fL, a0, bF, a1, bG, fM, bH, a2, fN, bI, fO int32
	var bJ, bK, bL, bM, bN, bO, bP, a3, x, ao, bQ, bR, a4, fP, fQ, aa int32
	var aL, Q, fR, fS, bS, bT, fT, bU, bV, a5, ap, fU, fV, a6, aM, a7 int32
	var a8, aN, aO, a9, aP, ba, bb, fW, fX, bW, bX, aQ, fY, aR, bY, bZ int32
	var fZ, b0, b1, f0, R, b2, f1, b3, f2, b4, f3, b5, f4, b6, f5, b7 int32
	var f6, b8, b9, ca, bc, aS, aT, f7, f8, f9, cb, ga, cc, gb, cd, gc int32
	var ce, gd, ge, cf, aq, cg, ch, ci, cj, gf, gg, bd, gh, gi, gj, ck int32
	var cl, cm, cn, co, cp, cq, gk, gl, gm, gn, gp, be, gq, gr, gs, gt int32
	var bf, gu, gv, cr, gw, gx, gy, gz, gA, gB, gC, gD, S, gE, gF, gG int32
	var cs, ab, ct, cu, gH, gI, gJ, cv, cw, aU, gK, gL, ac, cx, gM, gN int32
	var gO, cy, cz, cA, gP, gQ, T, cB, gR, cC, ad, cD, gS, gT, gU, cE int32
	var cF, cG, cH, bg, gV, gW, gX, F, cI, cJ, aV, cK, ae, cL, gY, gZ int32
	var g0, cM, cN, af, cO, g1, g2, g3, cP, cQ, cR, cS, bh, g4, g5, g6 int32
	var G, cT, cU, aW, cV, ag, cW, g7, g8, g9, cX, cY, ah, cZ, ha, hb int32
	var hc, c0, c1, c2, c3, ar, hd, he, hf, hg, q, as, c4, c5, c6, c7 int32
	var H, c8, ai, c9, hh, hi, hj, da, db, aj, dc, hk, hl, hm, dd, de int32
	var ak, df, hn, ho, hp, dg, dh, al, di, hq, hr, hs, dj, dk, am, dl int32
	var ht, hu, hv, dm, dn, do, dp, bi, hw, hx, hy, hz, w, dq, at, hA int32
	var hB, hC, dr, hD, hE, hF, ds, hG, hH, hI, dt, hJ, hK, hL, bj, du int32
	var hM, hN, hO, dv, dw, dx, hP, hQ, b, y, k, dy, dz, hR, hS, hT int32
	var dA, dB, hU, hV, hW, dC, dD, hX, hY, hZ, dE, dF, h0, h1, h2, dG int32
	var dH, h3, h4, h5, dI, dJ, h6, h7, h8, dK, dL, h9, ia, ib, dM, dN int32
	var ic, id, ie, dO, dP, ig, ih, ii, dQ, dR, ij, ik, il, dS, au, im int32
	var in, io, ip, I, iq, ir, bk, dT, av, is, it, iu, dU, iv, iw, dV int32
	var dW, dX, dY, U, u, dZ, d0, ix, iy, iz, d1, d2, iA, iB, iC, d3 int32
	var d4, iD, iE, iF, bl, d5, iG, iH, iI, aw, iJ, iK, iL, iM, J, iN int32
	var ax, iO, iP, iQ, d6, iR, iS, d7, d8, d9, ea, ay, D, eb, ec, iT int32
	var iU, iV, ed, ee, iW, iX, iY, ef, az, iZ, i0, i1, i2, K, i3, aA int32
	var i4, i5, i6, eg, i7, i8, eh, ei, ej, ek, aB, E, el, em, i9, ja int32
	var jb, en, eo, jc, jd, je, bm, aC, jf, jg, jh, ji, L, jj, aD, jk int32
	var jl, jm, ep, jn, jo, eq, er, es, et, P, r, eu, ev, jp, jq, jr int32
	var ew, ex, js, jt, ju, ey, ez, jv, jw, jx, eA, eB, jy, jz, jA, bn int32
	var eC, jB, jC, jD, aE, jE, jF, jG, jH, N, jI, aF, jJ, jK, jL, eD int32
	var jM, jN, eE, eF, eG, eH, V, v, eI, eJ, jO, jP, jQ, eK, eL, jR int32
	var jS, jT, eM, eN, jU, jV, jW, bo, eO, jX, jY, jZ, aG, j0, j1, j2 int32
	var j3, O, j4, aH, j5, j6, j7, eP, j8, j9, eQ, eR, eS, eT, W, z int32
	var eU, eV, ka, kb, kc, eW, eX, kd, ke, kf, bp, eY, kg, kh, ki, aI int32
	var kj, kk, kl, km, X, kn, aJ, eZ, ko, kp, Y, e0, e1, kq, kr, ks int32
	var e2, kt, ku, e3, e4, e5, e6, e7, e8, kv, kw, Z, kx, e9, fa, ky int32
	var kz, kA, fb, fc, fd, fe, an, ff, fg, kB, kC, kD, fh, fi, s, t int32
	var A, B, C, l, n, o, p, g, c, d, e, f, fj, fk, fl, fm int32
	var fn, fo, fp, fq, fr, bq, br, fs, ft, kE, kF, kG, bs, bt, fu, fv int32
	var fw, fx, h, i, kH, fy, kI, kJ, bu, fz, aX, kK, fA, fB, kL, kM int32
	var kN, kO, kP, kQ, fC, bv int32
	var kR int64
	_, _, _, _, _, _, _, _, _ = fM, iq, iN, i3, jj, jI, j4, kn, kx
	fD = m.G0
	j = fD - 256
	m.G0 = j
	fE = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[142])))
	if bw == 0 {
		goto aa
	}
	if bw != l0 {
		goto ab
	}
	bv = 0
r:
	m.G0 = j + 256
	return bv
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bx {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bx + 1
ac:
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[142]))) = l0
	aK = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[143]))) = aK
	aY = 0
	if aK != 0 {
		goto ad
	}
	h = aY
	i = 1
b:
	kH = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[142])))
	if fy == 0 {
		goto ae
	}
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[143])))
	if h^1|base.B2i32(kJ == 0) != 0 {
		aX = fy
		goto af
	}
	bu = m.G1
	Fn6920(m, bu+14718, i, bu+1271)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[142])))
	if fz == 0 {
		goto g
	}
	aX = fz
af:
	kK = m.G1
	*(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[142]))) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fA {
		goto g
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fB
	if fB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
g:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[142])))
	if kQ != 0 {
		goto ag
	}
	fC = -1
ah:
	bv = fC
	goto r
ab:
	fF = m.G1
	fG = m.G6
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	m.Env.PyErr_SetString(m, fH, fF+100009)
	a = m.M
	bv = -1
	goto r
ad:
	bz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bz {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bz + 1
ai:
	bA = m.G1
	bB = m.Env.PyImport_AddModuleRef(m, bA+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[144]))) = bB
	if bB == 0 {
		h = aY
		i = 1
		goto b
	}
	bC = m.G1
	bD = m.Env.PyImport_AddModuleRef(m, bC+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[145]))) = bD
	if bD == 0 {
		h = aY
		i = 1
		goto b
	}
	bE = 0
	aZ = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[142])))
	fJ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[144])))
	fK = m.Env.PyObject_SetAttrString(m, fI, aZ+84169, fJ)
	a = m.M
	if !(bE <= fK) {
		h = bE
		i = 1
		goto b
	}
	fL = m.G7
	a0 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if a0&-65536 == 51314688 {
		goto aj
	}
	bF = 16
	*(*int32)(unsafe.Add(a, uint32(j+32))) = int32(uint32(a0) >> 24)
	*(*int32)(unsafe.Add(a, uint32(j+36))) = int32(uint32(a0)>>(uint(bF)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 64424509443
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = a1 + 14723
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = a1 + 46433
	bG = j + 48
	fM = m.Env.PyOS_snprintf(m, bG, int32(200), a1+68343, j+bF)
	a = m.M
	bH = 1
	a2 = 0
	fN = m.Env.PyErr_WarnEx(m, a2, bG, bH)
	a = m.M
	if fN < a2 {
		h = a2
		i = bH
		goto b
	}
aj:
	bI = 0
	fO = m.G1
	bJ = m.Env.PyTuple_New(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[146]))) = bJ
	if bJ == 0 {
		h = bI
		i = 1
		goto b
	}
	bK = 0
	bL = m.G1
	bM = m.Env.PyBytes_FromStringAndSize(m, bL+104833, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[147]))) = bM
	if bM == 0 {
		h = bK
		i = 1
		goto b
	}
	bN = 0
	bO = m.G1
	bP = m.Env.PyUnicode_FromStringAndSize(m, bO+104833, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[148]))) = bP
	if bP == 0 {
		h = bN
		i = 1
		goto b
	}
	a3 = 0
	x = m.Env.PyBytes_FromStringAndSize(m, a3, int32(2757))
	a = m.M
	if x == a3 {
		h = a3
		i = 1
		goto b
	}
	ao = x + 16
	bQ = 0
	bR = bQ
	a4 = bQ
ak:
	fP = m.G1
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP+449024+a4))))
	aa = bR
	aL = fQ | 65280
	Q = a4 + 1
al:
	if aL&1 == 0 {
		goto am
	}
	fR = m.G1
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR+449024+Q))))
	*(*uint8)(unsafe.Add(a, uint32(ao+aa))) = uint8(fS)
	bS = 1
	aN = aa + bS
	aO = Q + bS
an:
	if 2757 <= uint32(aN) {
		goto ao
	}
	if aL&512 == 0 {
		bR = aN
		a4 = aO
		goto ak
	}
	aa = aN
	aL = int32(uint32(aL) >> 1)
	Q = aO
	goto al
ao:
	if aO != 1835 {
		goto ap
	}
	a9 = 0
	aP = a9
	ba = a9
	bb = a9
aq:
	fW = m.G1
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW+448416+aP))))
	bW = fX & 127
	bX = 0
	aQ = m.Env.PyUnicode_DecodeUTF8(m, ao+ba, bW, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = aQ
	if aQ == bX {
		aR = aQ
		goto s
	}
	if uint32(bb) < 29 {
		aR = aQ
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, j+48)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(j)+48))
	aR = fY
s:
	if aR != 0 {
		goto ar
	}
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ
	if bZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	h = 0
	i = 1
	goto b
am:
	bT = Q + 2
	fT = m.G1
	bU = fT + 449024 + Q
	bV = int32(*(*int8)(unsafe.Add(a, uint32(bU))))
	a5 = bV & 255
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bU+1))))
	if bV <= -1 {
		goto as
	}
	a6 = bT
	aM = ap
	a7 = a5
u:
	a8 = aM + 3
	if a8 == 0 {
		goto at
	}
	base.MemoryCopy(m, ao+aa, ao+(aa-(a7+aM))+-3, a8)
at:
	aN = a8 + aa
	aO = a6
	goto an
as:
	if !(base.I32_extend8_s(ap) < 0) {
		a6 = bT
		aM = ap & 31
		a7 = ap<<2&384 + a5
		goto u
	}
	fU = m.G1
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU+449024+Q+2))))
	a6 = Q + 3
	aM = fV
	a7 = ap<<7&16256 + a5
	goto u
v:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = fw
	i = fx
	goto b
ap:
	kE = m.G1
	kF = m.G6
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	m.Env.PyErr_SetString(m, kG, kE+67512)
	a = m.M
	bs = 0
	bt = 1
	fu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fu {
		h = bs
		i = bt
		goto b
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fv
	if fv != 0 {
		h = bs
		i = bt
		goto b
	}
	fw = bs
	fx = bt
	goto v
au:
	f0 = m.G1
	R = ao + b0
	b2 = m.Env.PyBytes_FromStringAndSize(m, R, int32(44))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[149]))) = b2
	if b2 == 0 {
		goto h
	}
	f1 = m.G1
	b3 = m.Env.PyBytes_FromStringAndSize(m, R+44, int32(393))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[150]))) = b3
	if b3 == 0 {
		goto h
	}
	f2 = m.G1
	b4 = m.Env.PyBytes_FromStringAndSize(m, R+437, int32(62))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[151]))) = b4
	if b4 == 0 {
		goto h
	}
	f3 = m.G1
	b5 = m.Env.PyBytes_FromStringAndSize(m, R+499, int32(310))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[152]))) = b5
	if b5 == 0 {
		goto h
	}
	f4 = m.G1
	b6 = m.Env.PyBytes_FromStringAndSize(m, R+809, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[153]))) = b6
	if b6 == 0 {
		goto h
	}
	f5 = m.G1
	b7 = m.Env.PyBytes_FromStringAndSize(m, R+822, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[154]))) = b7
	if b7 == 0 {
		goto h
	}
	f6 = m.G1
	b8 = m.Env.PyBytes_FromStringAndSize(m, R+834, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[155]))) = b8
	if b8 == 0 {
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b9 {
		goto w
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ca
	if ca != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	bc = 188
av:
	aS = 0
	aT = 1
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7+933988+bc)))
	f9 = m.Env.PyObject_Hash(m, f8)
	a = m.M
	if f9 == -1 {
		h = aS
		i = aT
		goto b
	}
	cb = bc + 4
	if cb != 812 {
		bc = cb
		goto av
	}
	ga = m.G1
	cc = m.Env.PyLong_FromLong(m, int32(200))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[156]))) = cc
	if cc == 0 {
		h = aS
		i = aT
		goto b
	}
	gb = m.G1
	cd = m.Env.PyLong_FromLong(m, int32(400))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[157]))) = cd
	if cd == 0 {
		h = aS
		i = aT
		goto b
	}
	gc = m.G1
	ce = m.Env.PyLong_FromLong(m, int32(600))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[158]))) = ce
	if ce == 0 {
		h = aS
		i = aT
		goto b
	}
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd != 0 {
		goto e
	}
	ge = m.G8
	*(*int32)(unsafe.Add(a, uint32(j))) = ge
	cf = 1
	aq = m.Env.PyTuple_Pack(m, cf, j)
	a = m.M
	if aq == 0 {
		goto aw
	}
	cg = m.G1
	ch = Fn6906(m, 0, cg+779488, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[159]))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ci {
		bd = ch
		goto ax
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cj
	if cj != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ay:
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[159])))
	bd = gg
ax:
	if bd != 0 {
		ck = bd
		goto x
	}
aw:
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh == 0 {
		goto az
	}
	h = 1
	i = cf
	goto b
ar:
	fZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(fZ+933988+aP+188))) = aR
	b0 = ba + bW
	b1 = bb + 1
	if b1 != 149 {
		aP = aP + 4
		ba = b0
		bb = b1
		goto aq
	}
	goto au
h:
	bq = 0
	br = 1
	fs = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fs {
		h = bq
		i = br
		goto b
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ft
	if ft == 0 {
		fw = bq
		fx = br
		goto v
	}
	h = bq
	i = br
	goto b
e:
	fr = 1
	h = fr
	i = fr
	goto b
x:
	cl = m.G1
	cm = 0
	cn = Fn6906(m, ck, cl+779576, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[160]))) = cn
	if cn == cm {
		goto aA
	}
	co = m.G1
	cp = 0
	cq = Fn6906(m, cp, co+779596, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[161]))) = cq
	if cq != 0 {
		goto aB
	}
aA:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk != 0 {
		goto e
	}
aB:
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl != 0 {
		goto e
	}
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm != 0 {
		goto e
	}
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[162])))
	if gp == 0 {
		goto aC
	}
	be = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[142])))
	gr = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[163])))
	gs = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[164])))
	gt = m.Env.PyObject_SetAttr(m, gq, gr, gs)
	a = m.M
	if gt < 0 {
		goto e
	}
aC:
	bf = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bf == 0 {
		goto e
	}
	gu = m.G1
	gv = m.Env.PyDict_GetItemString(m, bf, gu+14723)
	a = m.M
	if gv != 0 {
		goto aD
	}
	cr = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[142])))
	gx = m.Env.PyDict_SetItemString(m, bf, cr+14723, gw)
	a = m.M
	if gx < 0 {
		goto e
	}
aD:
	gy = Fn6907(m)
	a = m.M
	if gy < 0 {
		goto e
	}
	gz = Fn6908(m)
	a = m.M
	if gz < 0 {
		goto e
	}
	gA = Fn6909(m)
	a = m.M
	if gA < 0 {
		goto e
	}
	gB = Fn6910(m)
	a = m.M
	if gB < 0 {
		goto e
	}
	gC = Fn6911(m)
	a = m.M
	if gC < 0 {
		goto e
	}
	gD = Fn6912(m)
	a = m.M
	if gD < 0 {
		goto e
	}
	S = 1
	gE = Fn6913(m)
	a = m.M
	if 0 <= gE {
		goto aE
	}
	h = S
	i = 1
	goto b
az:
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[159])))
	ck = gj
	goto x
aE:
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[165])))
	cs = 0
	ab = Fn6914(m, gG, cs, cs)
	a = m.M
	if ab == 0 {
		h = S
		i = 3
		goto b
	}
	ct = 0
	cu = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[143])))
	gI = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[165])))
	gJ = m.Env.PyDict_SetItem(m, gH, gI, ab)
	a = m.M
	if ct <= gJ {
		goto aF
	}
	A = ab
	B = 3
	C = ct
f:
	l = A
	n = B
	o = C
	p = 0
c:
	g = l
	c = n
	d = 0
	e = o
	f = p
a:
	fj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fj {
		goto y
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fk
	if fk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if d == 0 {
		goto i
	}
	fl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fl {
		goto i
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fm
	if fm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	fn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fn {
		goto j
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fo
	if fo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		h = S
		i = c
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fp {
		h = S
		i = c
		goto b
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fq
	if fq != 0 {
		h = S
		i = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = S
	i = c
	goto b
aF:
	cv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cv {
		goto z
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cw
	if cw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
z:
	aU = 0
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[166])))
	ac = Fn6914(m, gL, aU, aU)
	a = m.M
	if ac == 0 {
		h = S
		i = 4
		goto b
	}
	cx = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[143])))
	gN = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[166])))
	gO = m.Env.PyDict_SetItem(m, gM, gN, ac)
	a = m.M
	if !(0 <= gO) {
		A = ac
		B = 4
		C = aU
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		goto A
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cz
	if cz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	cA = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[168])))
	T = Fn6914(m, gQ, j+48, 1)
	a = m.M
	if T == 0 {
		h = 1
		i = 5
		goto b
	}
	cB = 5
	gR = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[167])))
	ad = Fn6915(m, T, cC)
	a = m.M
	if ad == 0 {
		A = T
		B = cB
		C = aU
		goto f
	}
	cD = 0
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[143])))
	gU = m.Env.PyDict_SetItem(m, gT, cC, ad)
	a = m.M
	if !(cD <= gU) {
		g = T
		c = cB
		d = ad
		e = cD
		f = 0
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cE {
		goto B
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cF
	if cF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	cG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cG {
		goto C
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cH
	if cH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
C:
	bg = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[171])))
	F = Fn6914(m, gX, j+48, 2)
	a = m.M
	if F == 0 {
		h = 1
		i = 7
		goto b
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[170])))
	aV = 7
	cK = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[169])))
	ae = Fn6915(m, F, cK)
	a = m.M
	if ae == 0 {
		s = F
		t = aV
		goto d
	}
	cL = 0
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[143])))
	g0 = m.Env.PyDict_SetItem(m, gZ, cK, ae)
	a = m.M
	if cL <= g0 {
		goto aG
	}
	g = F
	c = aV
	d = ae
	e = cL
	f = 0
	goto a
d:
	A = s
	B = t
	C = 0
	goto f
aG:
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cM {
		goto D
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN
	if cN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
D:
	af = Fn6915(m, F, cJ)
	a = m.M
	if af == 0 {
		s = F
		t = aV
		goto d
	}
	cO = 0
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[143])))
	g3 = m.Env.PyDict_SetItem(m, g2, cJ, af)
	a = m.M
	if !(cO <= g3) {
		g = F
		c = aV
		d = af
		e = cO
		f = 0
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cP {
		goto E
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cQ
	if cQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
E:
	cR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cR {
		goto F
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cS
	if cS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
F:
	bh = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[174])))
	G = Fn6914(m, g6, j+48, 2)
	a = m.M
	if G == 0 {
		h = 1
		i = 8
		goto b
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[173])))
	aW = 8
	cV = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[172])))
	ag = Fn6915(m, G, cV)
	a = m.M
	if ag == 0 {
		s = G
		t = aW
		goto d
	}
	cW = 0
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[143])))
	g9 = m.Env.PyDict_SetItem(m, g8, cV, ag)
	a = m.M
	if !(cW <= g9) {
		g = G
		c = aW
		d = ag
		e = cW
		f = 0
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cX {
		goto G
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cY
	if cY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
G:
	ah = Fn6915(m, G, cU)
	a = m.M
	if ah == 0 {
		s = G
		t = aW
		goto d
	}
	cZ = 0
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[143])))
	hc = m.Env.PyDict_SetItem(m, hb, cU, ah)
	a = m.M
	if !(cZ <= hc) {
		g = G
		c = aW
		d = ah
		e = cZ
		f = 0
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c0 {
		goto H
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c1
	if c1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
H:
	c2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c2 {
		goto I
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c3
	if c3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	ar = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = hf
	kR = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(j)+60)) = kR
	hg = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[179])))
	q = Fn6914(m, hg, j+48, 5)
	a = m.M
	if q == 0 {
		h = 1
		i = 9
		goto b
	}
	as = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[180])))
	c5 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[178])))
	c6 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[177])))
	c7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[176])))
	H = 9
	c8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[175])))
	ai = Fn6915(m, q, c8)
	a = m.M
	if ai == 0 {
		s = q
		t = H
		goto d
	}
	c9 = 0
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[143])))
	hj = m.Env.PyDict_SetItem(m, hi, c8, ai)
	a = m.M
	if !(c9 <= hj) {
		g = q
		c = H
		d = ai
		e = c9
		f = 0
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < da {
		goto J
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = db
	if db != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
J:
	aj = Fn6915(m, q, c7)
	a = m.M
	if aj == 0 {
		s = q
		t = H
		goto d
	}
	dc = 0
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[143])))
	hm = m.Env.PyDict_SetItem(m, hl, c7, aj)
	a = m.M
	if !(dc <= hm) {
		g = q
		c = H
		d = aj
		e = dc
		f = 0
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dd {
		goto K
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = de
	if de != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	ak = Fn6915(m, q, c6)
	a = m.M
	if ak == 0 {
		s = q
		t = H
		goto d
	}
	df = 0
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[143])))
	hp = m.Env.PyDict_SetItem(m, ho, c6, ak)
	a = m.M
	if !(df <= hp) {
		g = q
		c = H
		d = ak
		e = df
		f = 0
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dg {
		goto L
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dh
	if dh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	al = Fn6915(m, q, c5)
	a = m.M
	if al == 0 {
		s = q
		t = H
		goto d
	}
	di = 0
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[143])))
	hs = m.Env.PyDict_SetItem(m, hr, c5, al)
	a = m.M
	if !(di <= hs) {
		g = q
		c = H
		d = al
		e = di
		f = 0
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dj {
		goto M
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dk
	if dk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	am = Fn6915(m, q, c4)
	a = m.M
	if am == 0 {
		s = q
		t = H
		goto d
	}
	dl = 0
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[143])))
	hv = m.Env.PyDict_SetItem(m, hu, c4, am)
	a = m.M
	if !(dl <= hv) {
		g = q
		c = H
		d = am
		e = dl
		f = 0
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dm {
		goto N
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dn
	if dn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
N:
	do = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < do {
		goto O
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dp
	if dp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	bi = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[143])))
	hx = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[181])))
	hy = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[182])))
	hz = m.Env.PyDict_SetItem(m, hw, hx, hy)
	a = m.M
	if !(0 <= hz) {
		h = 1
		i = 11
		goto b
	}
	w = m.Env.PySet_New(m, int32(0))
	a = m.M
	if w == 0 {
		h = 1
		i = 12
		goto b
	}
	dq = 0
	at = 12
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[183])))
	hC = m.Env.PySet_Add(m, w, hB)
	a = m.M
	if hC < dq {
		A = w
		B = at
		C = dq
		goto f
	}
	dr = 0
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[184])))
	hF = m.Env.PySet_Add(m, w, hE)
	a = m.M
	if hF < dr {
		A = w
		B = at
		C = dr
		goto f
	}
	ds = 0
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[185])))
	hI = m.Env.PySet_Add(m, w, hH)
	a = m.M
	if hI < ds {
		A = w
		B = at
		C = ds
		goto f
	}
	dt = 0
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[186])))
	hL = m.Env.PySet_Add(m, w, hK)
	a = m.M
	if hL < dt {
		A = w
		B = at
		C = dt
		goto f
	}
	bj = 0
	du = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[143])))
	hN = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[187])))
	hO = m.Env.PyDict_SetItem(m, hM, hN, w)
	a = m.M
	if hO < bj {
		A = w
		B = at
		C = bj
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dv {
		goto P
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dw
	if dw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	dx = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[188])))
	hQ = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[189])))
	b = Fn6916(m, hP, hQ)
	a = m.M
	if b == 0 {
		h = 1
		i = 15
		goto b
	}
	y = 16
	k = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if k == 0 {
		A = b
		B = y
		C = bj
		goto f
	}
	dy = 0
	dz = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[190])))
	hS = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[175])))
	hT = m.Env.PyDict_SetItem(m, k, hR, hS)
	a = m.M
	if !(dy <= hT) {
		g = b
		c = y
		d = k
		e = dy
		f = 0
		goto a
	}
	dA = 0
	dB = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[191])))
	hV = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[192])))
	hW = m.Env.PyDict_SetItem(m, k, hU, hV)
	a = m.M
	if !(dA <= hW) {
		g = b
		c = y
		d = k
		e = dA
		f = 0
		goto a
	}
	dC = 0
	dD = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[193])))
	hY = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[192])))
	hZ = m.Env.PyDict_SetItem(m, k, hX, hY)
	a = m.M
	if !(dC <= hZ) {
		g = b
		c = y
		d = k
		e = dC
		f = 0
		goto a
	}
	dE = 0
	dF = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[194])))
	h1 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[192])))
	h2 = m.Env.PyDict_SetItem(m, k, h0, h1)
	a = m.M
	if !(dE <= h2) {
		g = b
		c = y
		d = k
		e = dE
		f = 0
		goto a
	}
	dG = 0
	dH = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[195])))
	h4 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[196])))
	h5 = m.Env.PyDict_SetItem(m, k, h3, h4)
	a = m.M
	if !(dG <= h5) {
		g = b
		c = y
		d = k
		e = dG
		f = 0
		goto a
	}
	dI = 0
	dJ = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[197])))
	h7 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[198])))
	h8 = m.Env.PyDict_SetItem(m, k, h6, h7)
	a = m.M
	if !(dI <= h8) {
		g = b
		c = y
		d = k
		e = dI
		f = 0
		goto a
	}
	dK = 0
	dL = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[199])))
	ia = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[196])))
	ib = m.Env.PyDict_SetItem(m, k, h9, ia)
	a = m.M
	if !(dK <= ib) {
		g = b
		c = y
		d = k
		e = dK
		f = 0
		goto a
	}
	dM = 0
	dN = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[200])))
	id = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[192])))
	ie = m.Env.PyDict_SetItem(m, k, ic, id)
	a = m.M
	if !(dM <= ie) {
		g = b
		c = y
		d = k
		e = dM
		f = 0
		goto a
	}
	dO = 0
	dP = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[201])))
	ih = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[202])))
	ii = m.Env.PyDict_SetItem(m, k, ig, ih)
	a = m.M
	if !(dO <= ii) {
		g = b
		c = y
		d = k
		e = dO
		f = 0
		goto a
	}
	dQ = 0
	dR = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[203])))
	ik = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[204])))
	il = m.Env.PyDict_SetItem(m, k, ij, ik)
	a = m.M
	if !(dQ <= il) {
		g = b
		c = y
		d = k
		e = dQ
		f = 0
		goto a
	}
	dS = 0
	au = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[205])))
	in = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[189])))
	io = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[143])))
	ip = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[206])))
	I = Fn6917(m, au+779376, dS, im, in, io, ip)
	a = m.M
	if I == 0 {
		g = b
		c = y
		d = k
		e = dS
		f = 0
		goto a
	}
	iq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	ir = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = bk
	dT = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dT {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dT + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = k
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = av + 1
	if av == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	is = *(*int32)(unsafe.Add(a, uint32(b)+4))
	it = m.G11
	iu = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[208])))
	if is != it {
		goto aI
	}
	iv = m.Env.PyDict_SetItem(m, b, dU, I)
	a = m.M
	dV = iv
aJ:
	dW = 0
	if dV < dW {
		l = b
		n = y
		o = dW
		p = I
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dX {
		goto Q
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dY
	if dY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	U = 77
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		s = b
		t = U
		goto d
	}
	dZ = 0
	d0 = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[209])))
	iy = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[178])))
	iz = m.Env.PyDict_SetItem(m, u, ix, iy)
	a = m.M
	if iz < dZ {
		l = b
		n = U
		o = dZ
		p = u
		goto c
	}
	d1 = 0
	d2 = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[210])))
	iB = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[177])))
	iC = m.Env.PyDict_SetItem(m, u, iA, iB)
	a = m.M
	if iC < d1 {
		l = b
		n = U
		o = d1
		p = u
		goto c
	}
	d3 = 0
	d4 = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[211])))
	iE = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[180])))
	iF = m.Env.PyDict_SetItem(m, u, iD, iE)
	a = m.M
	if iF < d3 {
		l = b
		n = U
		o = d3
		p = u
		goto c
	}
	bl = 0
	d5 = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[203])))
	iH = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[204])))
	iI = m.Env.PyDict_SetItem(m, u, iG, iH)
	a = m.M
	if iI < bl {
		l = b
		n = U
		o = bl
		p = u
		goto c
	}
	aw = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[212])))
	iK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[189])))
	iL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[143])))
	iM = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[213])))
	J = Fn6917(m, aw+779392, 8, iJ, iK, iL, iM)
	a = m.M
	if J == 0 {
		l = b
		n = U
		o = bl
		p = u
		goto c
	}
	iN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = u
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax + 1
	if ax == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iP = m.G11
	iQ = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[214])))
	if iO != iP {
		goto aK
	}
	iR = m.Env.PyDict_SetItem(m, b, d6, J)
	a = m.M
	d7 = iR
aL:
	d8 = 0
	if d8 <= d7 {
		goto aM
	}
	g = b
	c = U
	d = J
	e = d8
	f = 0
	goto a
aI:
	iw = m.Env.PyObject_SetItem(m, b, dU, I)
	a = m.M
	dV = iw
	goto aJ
aK:
	iS = m.Env.PyObject_SetItem(m, b, d6, J)
	a = m.M
	d7 = iS
	goto aL
aM:
	d9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d9 {
		goto R
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ea
	if ea != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
R:
	ay = 93
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		s = b
		t = ay
		goto d
	}
	eb = 0
	ec = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[215])))
	iU = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[216])))
	iV = m.Env.PyDict_SetItem(m, D, iT, iU)
	a = m.M
	if !(eb <= iV) {
		g = b
		c = ay
		d = D
		e = eb
		f = 0
		goto a
	}
	ed = 0
	ee = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[203])))
	iX = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[196])))
	iY = m.Env.PyDict_SetItem(m, D, iW, iX)
	a = m.M
	if !(ed <= iY) {
		g = b
		c = ay
		d = D
		e = ed
		f = 0
		goto a
	}
	ef = 0
	az = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[217])))
	i0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[189])))
	i1 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[143])))
	i2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[218])))
	K = Fn6917(m, az+779408, ef, iZ, i0, i1, i2)
	a = m.M
	if K == 0 {
		g = b
		c = ay
		d = D
		e = ef
		f = 0
		goto a
	}
	i3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = D
	aA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aA {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aA + 1
	if aA == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i5 = m.G11
	i6 = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[219])))
	if i4 != i5 {
		goto aN
	}
	i7 = m.Env.PyDict_SetItem(m, b, eg, K)
	a = m.M
	eh = i7
aO:
	ei = 0
	if eh < ei {
		l = b
		n = ay
		o = ei
		p = K
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ej {
		goto S
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ek
	if ek != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	aB = 102
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		s = b
		t = aB
		goto d
	}
	el = 0
	em = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[220])))
	ja = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[169])))
	jb = m.Env.PyDict_SetItem(m, E, i9, ja)
	a = m.M
	if jb < el {
		l = b
		n = aB
		o = el
		p = E
		goto c
	}
	en = 0
	eo = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[203])))
	jd = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[173])))
	je = m.Env.PyDict_SetItem(m, E, jc, jd)
	a = m.M
	if je < en {
		l = b
		n = aB
		o = en
		p = E
		goto c
	}
	bm = 0
	aC = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[221])))
	jg = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[189])))
	jh = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[143])))
	ji = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[222])))
	L = Fn6917(m, aC+779424, bm, jf, jg, jh, ji)
	a = m.M
	if L == bm {
		l = b
		n = aB
		o = bm
		p = E
		goto c
	}
	jj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = E
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD + 1
	if aD == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jl = m.G11
	jm = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[223])))
	if jk != jl {
		goto aP
	}
	jn = m.Env.PyDict_SetItem(m, b, ep, L)
	a = m.M
	eq = jn
aQ:
	er = 0
	if er <= eq {
		goto aR
	}
	g = b
	c = aB
	d = L
	e = er
	f = 0
	goto a
aN:
	i8 = m.Env.PyObject_SetItem(m, b, eg, K)
	a = m.M
	eh = i8
	goto aO
aP:
	jo = m.Env.PyObject_SetItem(m, b, ep, L)
	a = m.M
	eq = jo
	goto aQ
aR:
	es = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < es {
		goto T
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = et
	if et != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	P = 147
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		s = b
		t = P
		goto d
	}
	eu = 0
	ev = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[209])))
	jq = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[178])))
	jr = m.Env.PyDict_SetItem(m, r, jp, jq)
	a = m.M
	if !(eu <= jr) {
		g = b
		c = P
		d = r
		e = eu
		f = 0
		goto a
	}
	ew = 0
	ex = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[210])))
	jt = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[177])))
	ju = m.Env.PyDict_SetItem(m, r, js, jt)
	a = m.M
	if !(ew <= ju) {
		g = b
		c = P
		d = r
		e = ew
		f = 0
		goto a
	}
	ey = 0
	ez = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[211])))
	jw = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[180])))
	jx = m.Env.PyDict_SetItem(m, r, jv, jw)
	a = m.M
	if !(ey <= jx) {
		g = b
		c = P
		d = r
		e = ey
		f = 0
		goto a
	}
	eA = 0
	eB = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[220])))
	jz = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[169])))
	jA = m.Env.PyDict_SetItem(m, r, jy, jz)
	a = m.M
	if !(eA <= jA) {
		g = b
		c = P
		d = r
		e = eA
		f = 0
		goto a
	}
	bn = 0
	eC = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[203])))
	jC = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[204])))
	jD = m.Env.PyDict_SetItem(m, r, jB, jC)
	a = m.M
	if !(bn <= jD) {
		g = b
		c = P
		d = r
		e = bn
		f = 0
		goto a
	}
	aE = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[224])))
	jF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[189])))
	jG = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[143])))
	jH = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[225])))
	N = Fn6917(m, aE+779440, 8, jE, jF, jG, jH)
	a = m.M
	if N == 0 {
		g = b
		c = P
		d = r
		e = bn
		f = 0
		goto a
	}
	jI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = r
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aF + 1
	if aF == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jK = m.G11
	jL = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[226])))
	if jJ != jK {
		goto aS
	}
	jM = m.Env.PyDict_SetItem(m, b, eD, N)
	a = m.M
	eE = jM
aT:
	eF = 0
	if eE < eF {
		l = b
		n = P
		o = eF
		p = N
		goto c
	}
	eG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eG {
		goto U
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eH
	if eH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	V = 151
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		s = b
		t = V
		goto d
	}
	eI = 0
	eJ = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[227])))
	jP = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[176])))
	jQ = m.Env.PyDict_SetItem(m, v, jO, jP)
	a = m.M
	if jQ < eI {
		l = b
		n = V
		o = eI
		p = v
		goto c
	}
	eK = 0
	eL = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[211])))
	jS = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[180])))
	jT = m.Env.PyDict_SetItem(m, v, jR, jS)
	a = m.M
	if jT < eK {
		l = b
		n = V
		o = eK
		p = v
		goto c
	}
	eM = 0
	eN = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[220])))
	jV = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[169])))
	jW = m.Env.PyDict_SetItem(m, v, jU, jV)
	a = m.M
	if jW < eM {
		l = b
		n = V
		o = eM
		p = v
		goto c
	}
	bo = 0
	eO = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[203])))
	jY = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[204])))
	jZ = m.Env.PyDict_SetItem(m, v, jX, jY)
	a = m.M
	if jZ < bo {
		l = b
		n = V
		o = bo
		p = v
		goto c
	}
	aG = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[228])))
	j1 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[189])))
	j2 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[143])))
	j3 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[229])))
	O = Fn6917(m, aG+779456, 8, j0, j1, j2, j3)
	a = m.M
	if O == 0 {
		l = b
		n = V
		o = bo
		p = v
		goto c
	}
	j4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = v
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aH + 1
	if aH == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j6 = m.G11
	j7 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[211])))
	if j5 != j6 {
		goto aU
	}
	j8 = m.Env.PyDict_SetItem(m, b, eP, O)
	a = m.M
	eQ = j8
aV:
	eR = 0
	if eR <= eQ {
		goto aW
	}
	g = b
	c = V
	d = O
	e = eR
	f = 0
	goto a
aS:
	jN = m.Env.PyObject_SetItem(m, b, eD, N)
	a = m.M
	eE = jN
	goto aT
aU:
	j9 = m.Env.PyObject_SetItem(m, b, eP, O)
	a = m.M
	eQ = j9
	goto aV
aW:
	eS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eS {
		goto V
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eT
	if eT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
V:
	W = 174
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		s = b
		t = W
		goto d
	}
	eU = 0
	eV = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[230])))
	kb = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[170])))
	kc = m.Env.PyDict_SetItem(m, z, ka, kb)
	a = m.M
	if kc < eU {
		l = b
		n = W
		o = z
		p = eU
		goto c
	}
	eW = 0
	eX = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[215])))
	ke = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[216])))
	kf = m.Env.PyDict_SetItem(m, z, kd, ke)
	a = m.M
	if kf < eW {
		l = b
		n = W
		o = z
		p = eW
		goto c
	}
	bp = 0
	eY = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[203])))
	kh = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[204])))
	ki = m.Env.PyDict_SetItem(m, z, kg, kh)
	a = m.M
	if ki < bp {
		l = b
		n = W
		o = z
		p = bp
		goto c
	}
	aI = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[231])))
	kk = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[189])))
	kl = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[143])))
	km = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[232])))
	X = Fn6917(m, aI+779472, 1, kj, kk, kl, km)
	a = m.M
	if X == 0 {
		l = b
		n = W
		o = z
		p = bp
		goto c
	}
	kn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = z
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ + 1
	if aJ == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = eZ
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = X
	Y = Fn6918(m, kp, j+52, -2147483647)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e0 {
		goto W
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e1
	if e1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	if Y == 0 {
		A = b
		B = W
		C = eZ
		goto f
	}
	kq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kr = m.G11
	ks = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[234])))
	if kq != kr {
		goto aX
	}
	kt = m.Env.PyDict_SetItem(m, b, e2, Y)
	a = m.M
	e3 = kt
aY:
	e4 = 0
	if e4 <= e3 {
		goto aZ
	}
	g = b
	c = W
	d = Y
	e = e4
	f = 0
	goto a
aX:
	ku = m.Env.PyObject_SetItem(m, b, e2, Y)
	a = m.M
	e3 = ku
	goto aY
aZ:
	e5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e5 {
		goto X
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e6
	if e6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	e7 = 15
	e8 = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[188])))
	kw = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[146])))
	Z = Fn6919(m, kv, kw, b)
	a = m.M
	if Z == 0 {
		s = b
		t = e7
		goto d
	}
	kx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	e9 = 0
	fa = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[143])))
	kz = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[188])))
	kA = m.Env.PyDict_SetItem(m, ky, kz, Z)
	a = m.M
	if !(e9 <= kA) {
		g = b
		c = e7
		d = Z
		e = e9
		f = 0
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fb {
		goto Y
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fc
	if fc != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	fd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fd {
		goto Z
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fe
	if fe != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
Z:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		goto e
	}
	ff = 0
	fg = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[143])))
	kC = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[235])))
	kD = m.Env.PyDict_SetItem(m, kB, kC, an)
	a = m.M
	if !(ff <= kD) {
		A = an
		B = 1
		C = ff
		goto f
	}
	fh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fh {
		goto g
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fi
	if fi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto g
ae:
	kL = m.Env.PyErr_Occurred(m)
	a = m.M
	if kL != 0 {
		goto g
	}
	kM = m.G1
	kN = m.G3
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	m.Env.PyErr_SetString(m, kO, kM+14718)
	a = m.M
	goto g
ag:
	fC = 0
	goto ah
}
func Fn8337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, fY, b, R, aH, aI, bF, aJ, bG, aK, bH, aL, bI, aM, bJ, aN int32
	var bK, aO, bL, aP, bM, aQ, bN, aR, bO, aS, bP, fZ, f0, f1, f2, aT int32
	var bQ, f3, f4, bR, f5, f6, f7, f8, bS, f9, ga, gb, gc, aU, bT, gd int32
	var ge, bU, gf, gg, gh, gi, bV, gj, gk, gl, gm, bW, gn, gp, bX, gq int32
	var aq, bY, ar, bZ, gr, b0, gs, b1, as, gt, aV, gu, aW, b2, aX, b3 int32
	var aY, b4, aZ, b5, a0, b6, a1, b7, a2, b8, a3, b9, a4, ca, a5, cb int32
	var a6, cc, gv, gw, a7, cd, gx, gy, ce, gz, gA, gB, gC, cf, gD, gE int32
	var gF, gG, a8, cg, gH, gI, ch, gJ, gK, gL, gM, ci, gN, gO, gP, gQ int32
	var cj, gR, gS, ck, gT, at, cl, a9, cm, gU, cn, gV, co, ab, gW, cp int32
	var cq, gX, gY, gZ, o, r, cr, ac, ad, cs, ct, au, cu, g0, d, ba int32
	var g1, bb, g2, ae, cv, cw, g3, g4, g5, cx, s, g6, cy, g7, cz, g8 int32
	var g9, p, bc, cA, cB, cC, cD, ha, hb, c, cE, bd, cF, cG, cH, cI int32
	var hc, hd, cJ, cK, cL, cM, he, hf, hg, hh, x, cN, hi, hj, hk, cO int32
	var cP, hl, cQ, hm, be, hn, af, cR, cS, ho, hp, hq, cT, H, cU, cV int32
	var cW, cX, hr, bf, hs, ag, cY, cZ, ht, hu, hv, c0, t, hw, hx, bg int32
	var bh, c1, c2, c3, c4, c5, S, c6, I, hy, hz, J, c7, K, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, hA, hB, hC, hD, y int32
	var dl, dm, hE, hF, hG, dn, do, dp, dq, dr, ds, dt, du, hH, hI, hJ int32
	var hK, z, dv, hL, hM, hN, dw, dx, dy, hO, dz, dA, dB, dC, hP, hQ int32
	var hR, hS, A, dD, hT, hU, hV, dE, dF, hW, dG, dH, dI, dJ, hX, hY int32
	var hZ, h0, B, dK, h1, h2, h3, dL, dM, h4, h5, h6, h7, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, h8, h9, ia, ib, C, dV, ic, id, ie, ig, dW int32
	var dX, ih, ii, ij, ik, dY, dZ, d0, d1, d2, d3, d4, il, im, in, io int32
	var D, d5, ip, iq, ir, is, d6, d7, it, iu, iv, d8, bi, iw, ix, i int32
	var d9, ea, eb, bj, iy, iz, ec, ed, iA, iB, ee, ef, iC, iD, eg, eh int32
	var ei, iE, iF, ej, iG, iH, ek, el, em, en, eo, ep, eq, iI, iJ, iK int32
	var iL, E, er, iM, iN, iO, es, et, iP, iQ, iR, iS, eu, ev, ew, ex int32
	var iT, bk, iU, ah, ey, ez, iV, iW, iX, eA, u, iY, eB, iZ, eC, i0 int32
	var i1, F, eD, eE, eF, bl, i2, i3, v, i4, i5, i6, i7, i8, bm, eG int32
	var eH, eI, eJ, eK, bn, i9, ja, av, jb, jc, ai, aj, eL, eM, eN, eO int32
	var eP, eQ, jd, je, jf, jg, G, eR, jh, ji, jj, jk, eS, eT, eU, eV int32
	var jl, L, eW, jm, jn, q, eX, eY, eZ, e0, e1, e2, bo, jo, jp, h int32
	var e3, bp, e4, e5, e6, jq, e7, jr, e8, js, jt, g, e9, fa, ju, jv int32
	var bq, br, fb, fc, fd, j, jw, bs, fe, jx, jy, ff, jz, jA, fg, aw int32
	var fh, jB, jC, jD, jE, ax, fi, fj, fk, fl, fm, fn, fo, fp, fq, bt int32
	var bu, bv, fr, e, f, fs, k, l, n, T, U, V, W, bw, ft, fu int32
	var ak, al, am, an, fv, fw, fx, fy, fz, fA, fB, fC, fD, ay, bx, by int32
	var bz, bA, fE, fF, az, aA, aB, aC, aD, fG, fH, N, O, X, w, fI int32
	var fJ, fK, bB, Y, Z, aa, fL, fM, P, Q, fN, fO, ao, bC, aE, fP int32
	var fQ, fR, fS, aF, jF, jG, jH, bD, aG, fT, fU, fV, fW, fX int32
	var ap, jI, jJ, jK, jL, jM, jN int64
	_, _, _ = gW, gZ, jH
	bE = 0
	fY = m.G0
	b = fY - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bE
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	R = m.G1
	jI = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jN
	if l3 == bE {
		goto C
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto r
	}
	if aH == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto J
	case 7:
		goto K
	case 8:
		goto L
	case 9:
		goto M
	case 10:
		goto N
	case 11:
		goto aZ
	default:
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 61770
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 21920
	gW = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto a1
	}
	cp = ab + 5130
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	if l2 < 2 {
		goto a3
	}
	cq = 11
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq
	gX = m.G12
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, ab+104287, b)
	a = m.M
r:
	bD = 0
a5:
	aG = *(*int32)(unsafe.Add(a, uint32(b+112+bD)))
	if aG == 0 {
		goto s
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fT {
		goto s
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fU
	if fU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	fV = bD + 4
	if fV != 44 {
		bD = fV
		goto a5
	}
	fW = m.G1
	Fn8105(m, fW+61741, 92, fW+1715)
	a = m.M
	fX = 0
a6:
	m.G0 = b + 160
	return fX
O:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF + 61770
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF + 21920
	jF = m.G12
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, aF+104287, b+32)
	a = m.M
	goto r
d:
	cr = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+132))
	au = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	d = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+112))
	g1 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[245])))
	bb = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[246])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bb, g2)
	a = m.M
	if ae == 0 {
		goto a7
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		s = ae
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv + 1
	s = ae
P:
	g6 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[247])))
	g7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(g7)+72))
	if cz == 0 {
		goto a8
	}
	g8 = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, s, cy)
	a = m.M
	p = g8
a9:
	if p != 0 {
		goto ba
	}
	bc = 0
	az = s
	aA = bc
	aB = bc
	aC = 105
	aD = bc
bb:
	fG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fG {
		N = aA
		O = aB
		X = aC
		w = aD
		goto e
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fH
	if fH != 0 {
		N = aA
		O = aB
		X = aC
		w = aD
		goto e
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	N = aA
	O = aB
	X = aC
	w = aD
e:
	if w == 0 {
		goto t
	}
	fI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fI {
		goto t
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fJ
	if fJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	fK = m.G1
	Fn8105(m, fK+61741, X, fK+1715)
	a = m.M
	bB = 0
	if N == bB {
		P = O
		Q = bB
		goto u
	}
	Y = N
	Z = O
	aa = bB
v:
	fL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fL {
		P = Z
		Q = aa
		goto u
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fM
	if fM != 0 {
		P = Z
		Q = aa
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	P = Z
	Q = aa
u:
	if P == 0 {
		ao = Q
		goto g
	}
	fN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fN {
		ao = Q
		goto g
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fO
	if fO != 0 {
		ao = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ao = Q
g:
	bC = 0
bc:
	aE = *(*int32)(unsafe.Add(a, uint32(b+112+bC)))
	if aE == 0 {
		goto w
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fP {
		goto w
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fQ
	if fQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	fR = bC + 4
	if fR != 44 {
		bC = fR
		goto bc
	}
	fX = ao
	goto a6
C:
	switch l2 + -2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	case 7:
		goto X
	case 8:
		goto Y
	case 9:
		goto bd
	default:
		goto a0
	}
D:
	fZ = m.G1
	f0 = Fn8316(m, l3, l1+l2<<2, b+64, b+112, l2, aH, fZ+61770)
	a = m.M
	if f0 < 0 {
		goto r
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if f1 != 0 {
		goto be
	}
	f2 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[242])))
	bQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bQ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bQ + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
be:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if f3 != 0 {
		goto bg
	}
	f4 = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < bR {
		goto bh
	}
	f5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f5))) = bR + 1
bh:
	f6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f6
bg:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if f7 != 0 {
		goto bi
	}
	f8 = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < bS {
		goto bj
	}
	f9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f9))) = bS + 1
bj:
	ga = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ga
bi:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if gb != 0 {
		goto bk
	}
	gc = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[243])))
	bT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bT {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bT + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
bk:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if gd != 0 {
		goto bm
	}
	ge = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < bU {
		goto bn
	}
	gf = m.G5
	*(*int32)(unsafe.Add(a, uint32(gf))) = bU + 1
bn:
	gg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gg
bm:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if gh != 0 {
		goto bo
	}
	gi = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < bV {
		goto bp
	}
	gj = m.G10
	*(*int32)(unsafe.Add(a, uint32(gj))) = bV + 1
bp:
	gk = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gk
bo:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if gl != 0 {
		goto bq
	}
	gm = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < bW {
		goto br
	}
	gn = m.G10
	*(*int32)(unsafe.Add(a, uint32(gn))) = bW + 1
br:
	gp = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gp
bq:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bX != 0 {
		ar = bX
		goto bs
	}
	gq = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[244])))
	bY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bY {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bY + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	ar = aq
bs:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bZ != 0 {
		as = bZ
		goto bu
	}
	gr = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < b0 {
		goto bv
	}
	gs = m.G10
	*(*int32)(unsafe.Add(a, uint32(gs))) = b0 + 1
bv:
	b1 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b1
	as = b1
bu:
	if 1 < uint32(l2) {
		o = ar
		r = as
		goto d
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if gt == 0 {
		fS = l2
		goto O
	}
	aV = l2 + 1
	if aV == 2 {
		o = ar
		r = as
		goto d
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b+112+aV<<2)))
	if gu == 0 {
		fS = aV
		goto O
	}
	o = ar
	r = as
	goto d
E:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bP {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bP + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	goto D
F:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bO {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bO + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aR
	goto E
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bN {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bN + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aQ
	goto F
H:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bM {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bM + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	goto G
I:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bL {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bL + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	goto H
J:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bK {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bK + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	goto I
K:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bJ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bJ + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	goto J
L:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bI {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bI + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aL
	goto K
M:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bH = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bH {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bH + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aK
	goto L
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bG {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bG + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ
	goto M
aZ:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bF {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bF + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aI
	goto N
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cb {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cb + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cc = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cc {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cc + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	gv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gv != 0 {
		goto bJ
	}
	gw = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[242])))
	cd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cd {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cd + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a7
bJ:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gx != 0 {
		goto bL
	}
	gy = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < ce {
		goto bM
	}
	gz = m.G5
	*(*int32)(unsafe.Add(a, uint32(gz))) = ce + 1
bM:
	gA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gA
bL:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if gB != 0 {
		goto bN
	}
	gC = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < cf {
		goto bO
	}
	gD = m.G5
	*(*int32)(unsafe.Add(a, uint32(gD))) = cf + 1
bO:
	gE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gE
bN:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if gF != 0 {
		goto bP
	}
	gG = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[243])))
	cg = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cg {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cg + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
bP:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if gH != 0 {
		goto bR
	}
	gI = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < ch {
		goto bS
	}
	gJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gJ))) = ch + 1
bS:
	gK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gK
bR:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if gL != 0 {
		goto bT
	}
	gM = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < ci {
		goto bU
	}
	gN = m.G10
	*(*int32)(unsafe.Add(a, uint32(gN))) = ci + 1
bU:
	gO = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gO
bT:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if gP != 0 {
		goto bV
	}
	gQ = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < cj {
		goto bW
	}
	gR = m.G10
	*(*int32)(unsafe.Add(a, uint32(gR))) = cj + 1
bW:
	gS = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gS
bV:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ck != 0 {
		a9 = ck
		goto bX
	}
	gT = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[244])))
	cl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cl {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cl + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = at
	a9 = at
bX:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cm != 0 {
		o = a9
		r = cm
		goto d
	}
	gU = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < cn {
		goto bZ
	}
	gV = m.G10
	*(*int32)(unsafe.Add(a, uint32(gV))) = cn + 1
bZ:
	co = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
	o = a9
	r = co
	goto d
R:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ca {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ca + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a4
	goto Q
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b9 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b9 + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	goto R
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b8 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b8 + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a2
	goto S
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b7 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b7 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a1
	goto T
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < b6 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = b6 + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	goto U
W:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < b5 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b5 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ
	goto V
X:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < b4 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = b4 + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aY
	goto W
Y:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < b3 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = b3 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aX
	goto X
bd:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	b2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b2 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = b2 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aW
	goto Y
a1:
	cp = ab + 5883
	goto a2
a3:
	cq = 2
	goto a4
Z:
	fE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fE {
		goto aa
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fF
	if fF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aa:
	if bx == 0 {
		N = c
		O = by
		X = bz
		w = bA
		goto e
	}
	az = bx
	aA = c
	aB = by
	aC = bz
	aD = bA
	goto bb
ab:
	ay = fz
	bx = fA
	by = fB
	bz = fC
	bA = fD
	goto Z
ac:
	fz = fv
	fA = 0
	fB = fw
	fC = fx
	fD = fy
	goto ab
h:
	if ak != 0 {
		fv = ak
		fw = al
		fx = am
		fy = an
		goto ac
	}
	N = c
	O = al
	X = am
	w = an
	goto e
i:
	bw = 0
	ft = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ft {
		ak = U
		al = V
		am = W
		an = bw
		goto h
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fu
	if fu != 0 {
		ak = U
		al = V
		am = W
		an = bw
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	ak = U
	al = V
	am = W
	an = bw
	goto h
b:
	T = k
	U = l
	V = 0
	W = n
	goto i
a:
	fs = m.G1
	Fn8105(m, fs+61741, e, fs+1715)
	a = m.M
	Y = c
	Z = f
	aa = cI
	goto v
ad:
	e = 110
	f = 0
	goto a
ae:
	e = 111
	f = 0
	goto a
af:
	if dQ == 0 {
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+52))
	dT = *(*int32)(unsafe.Add(a, uint32(dR)+56))
	if dT == 0 {
		goto ag
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	if dU == 0 {
		goto ag
	}
	h8 = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	C = h8
ah:
	if C != 0 {
		goto b9
	}
	e = 119
	f = 0
	goto a
x:
	dP = m.G1
	Fn8105(m, dP+61741, 105, dP+1715)
	a = m.M
	ao = 0
	goto g
a7:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto ca
	}
	g3 = m.G16
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, cw, g4)
	a = m.M
	if g5 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	cx = Fn8112(m, bb)
	a = m.M
	if cx == 0 {
		goto x
	}
	s = cx
	goto P
a8:
	g9 = m.Env.PyObject_GetAttr(m, s, cy)
	a = m.M
	p = g9
	goto a9
ba:
	cA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cA {
		goto ai
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cB
	if cB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cC {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cC + 1
cb:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cD
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	c = m.Env.PyObject_VectorcallMethod(m, hb, b+64, int32(-2147483647), cD)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cE {
		goto y
	}
	bd = cE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		cG = bd
		goto cc
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto y
	}
	cG = cF
cc:
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cH
	if cH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if c == 0 {
		goto x
	}
	cI = 0
	hc = m.Env.PyObject_SetItem(m, c, d, g0)
	a = m.M
	if !(cI <= hc) {
		e = 106
		f = 0
		goto a
	}
	hd = m.G5
	if cu == hd {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+52))
	cL = *(*int32)(unsafe.Add(a, uint32(cJ)+56))
	if cL == 0 {
		goto aj
	}
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if cM == 0 {
		goto aj
	}
	he = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	x = he
ak:
	if x != 0 {
		goto cd
	}
	e = 108
	f = 0
	goto a
k:
	hl = m.G5
	if au == hl {
		goto c
	}
	cQ = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[245])))
	be = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[249])))
	hn = *(*int32)(unsafe.Add(a, uint32(be)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, hm, be, hn)
	a = m.M
	if af == 0 {
		goto ce
	}
	cR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cR {
		H = af
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cR + 1
	H = af
al:
	cU = m.Env.PyObject_IsInstance(m, au, H)
	a = m.M
	if cU != -1 {
		goto cf
	}
	k = H
	l = 0
	n = 110
	goto b
aj:
	if cK == 0 {
		goto cg
	}
	hf = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	if hf != 0 {
		hg = Fn8113(m, c, d)
		a = m.M
		x = hg
		goto ak
	}
cg:
	hh = Fn8114(m, c, d)
	a = m.M
	x = hh
	goto ak
cd:
	cN = 0
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[250])))
	hk = m.Env.PyObject_SetItem(m, x, hj, cu)
	a = m.M
	if !(cN <= hk) {
		k = x
		l = cN
		n = 108
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cO {
		goto k
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cP
	if cP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto k
c:
	hO = m.G5
	if ct == hO {
		goto l
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+52))
	dB = *(*int32)(unsafe.Add(a, uint32(dz)+56))
	if dB == 0 {
		goto am
	}
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if dC == 0 {
		goto am
	}
	hP = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	A = hP
an:
	if A != 0 {
		goto ch
	}
	e = 115
	f = 0
	goto a
ce:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto ci
	}
	ho = m.G16
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, cS, hp)
	a = m.M
	if hq == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	cT = Fn8112(m, be)
	a = m.M
	if cT == 0 {
		goto ad
	}
	H = cT
	goto al
cf:
	cV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cV {
		goto ao
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cW
	if cW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	if cU == 0 {
		goto cj
	}
	cX = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[245])))
	bf = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[251])))
	hs = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bf, hs)
	a = m.M
	if ag == 0 {
		goto ck
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cY {
		t = ag
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cY + 1
	t = ag
ap:
	hw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hx = m.G21
	if hw == hx {
		goto cl
	}
	c5 = b + 68
	S = t
	c6 = -2147483647
	I = 0
cm:
	hy = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	hz = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[252])))
	if J == 0 {
		df = S
		dg = I
		goto cn
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c7 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = c7 + 1
co:
	K = m.Env.PyObject_Vectorcall(m, S, c5, c6, J)
	a = m.M
	if I == 0 {
		goto z
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c8 {
		goto z
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c9
	if c9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	da = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < da {
		goto aq
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = db
	if db != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aq:
	dc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dc {
		goto ar
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dd
	if dd != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ar:
	if K != 0 {
		goto cp
	}
	de = 0
	df = de
	dg = de
cn:
	ak = df
	al = 0
	am = 111
	an = dg
	goto h
as:
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	goto c
cj:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+52))
	dt = *(*int32)(unsafe.Add(a, uint32(dr)+56))
	if dt == 0 {
		goto at
	}
	du = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	if du == 0 {
		goto at
	}
	hH = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	z = hH
au:
	if z != 0 {
		goto cq
	}
	e = 113
	f = 0
	goto a
ck:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto cr
	}
	ht = m.G16
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, cZ, hu)
	a = m.M
	if hv == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	c0 = Fn8112(m, bf)
	a = m.M
	if c0 == 0 {
		goto ae
	}
	t = c0
	goto ap
cl:
	bg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < c1 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = c1 + 1
cs:
	c2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c2 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c2 + 1
ct:
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c3 {
		goto av
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c4
	if c4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
av:
	c5 = b + 64
	S = bg
	c6 = 2
	I = bh
	goto cm
cp:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+52))
	dj = *(*int32)(unsafe.Add(a, uint32(dh)+56))
	if dj == 0 {
		goto aw
	}
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if dk == 0 {
		goto aw
	}
	hA = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	y = hA
ax:
	dl = 111
	if y != 0 {
		goto cu
	}
	k = K
	l = 0
	n = dl
	goto b
aw:
	if di == 0 {
		goto cv
	}
	hB = *(*int32)(unsafe.Add(a, uint32(di)+12))
	if hB != 0 {
		hC = Fn8113(m, c, d)
		a = m.M
		y = hC
		goto ax
	}
cv:
	hD = Fn8114(m, c, d)
	a = m.M
	y = hD
	goto ax
cu:
	dm = 0
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[253])))
	hG = m.Env.PyObject_SetItem(m, y, hF, K)
	a = m.M
	if hG < dm {
		T = K
		U = y
		V = dm
		W = dl
		goto i
	}
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dn {
		goto ay
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = do
	if do != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ay:
	dp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dp {
		goto c
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dq
	if dq == 0 {
		dy = K
		goto as
	}
	goto c
at:
	if ds == 0 {
		goto cw
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	if hI != 0 {
		hJ = Fn8113(m, c, d)
		a = m.M
		z = hJ
		goto au
	}
cw:
	hK = Fn8114(m, c, d)
	a = m.M
	z = hK
	goto au
cq:
	dv = 0
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[253])))
	hN = m.Env.PyObject_SetItem(m, z, hM, au)
	a = m.M
	if !(dv <= hN) {
		k = z
		l = dv
		n = 113
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dw {
		goto c
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dx
	if dx != 0 {
		goto c
	}
	dy = z
	goto as
l:
	hW = m.G5
	if cs == hW {
		goto m
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+52))
	dI = *(*int32)(unsafe.Add(a, uint32(dG)+56))
	if dI == 0 {
		goto az
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if dJ == 0 {
		goto az
	}
	hX = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	B = hX
aA:
	if B != 0 {
		goto cx
	}
	e = 117
	f = 0
	goto a
am:
	if dA == 0 {
		goto cy
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	if hQ != 0 {
		hR = Fn8113(m, c, d)
		a = m.M
		A = hR
		goto an
	}
cy:
	hS = Fn8114(m, c, d)
	a = m.M
	A = hS
	goto an
ch:
	dD = 0
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[254])))
	hV = m.Env.PyObject_SetItem(m, A, hU, ct)
	a = m.M
	if !(dD <= hV) {
		k = A
		l = dD
		n = 115
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dE {
		goto l
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dF
	if dF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto l
m:
	h4 = m.G9
	if ad == h4 {
		goto aB
	}
	h5 = m.G10
	if ad == h5 {
		goto aB
	}
	h6 = m.G5
	if ad != h6 {
		goto cz
	}
aB:
	h7 = m.G9
	dQ = base.B2i32(ad == h7)
	goto af
az:
	if dH == 0 {
		goto cA
	}
	hY = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	if hY != 0 {
		hZ = Fn8113(m, c, d)
		a = m.M
		B = hZ
		goto aA
	}
cA:
	h0 = Fn8114(m, c, d)
	a = m.M
	B = h0
	goto aA
cx:
	dK = 0
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[255])))
	h3 = m.Env.PyObject_SetItem(m, B, h2, cs)
	a = m.M
	if !(dK <= h3) {
		k = B
		l = dK
		n = 117
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dL {
		goto m
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dM
	if dM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto m
cz:
	dN = 0
	dO = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if dN <= dO {
		dQ = dO
		goto af
	}
	e = 118
	f = dN
	goto a
j:
	ih = m.G9
	if ac == ih {
		goto aC
	}
	ii = m.G10
	if ac == ii {
		goto aC
	}
	ij = m.G5
	if ac != ij {
		goto cB
	}
aC:
	ik = m.G9
	d0 = base.B2i32(ac == ik)
cC:
	if d0 == 0 {
		goto n
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+52))
	d3 = *(*int32)(unsafe.Add(a, uint32(d1)+56))
	if d3 == 0 {
		goto aD
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	if d4 == 0 {
		goto aD
	}
	il = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	D = il
aE:
	if D != 0 {
		goto cD
	}
	e = 121
	f = 0
	goto a
ag:
	if dS == 0 {
		goto cE
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	if h9 != 0 {
		ia = Fn8113(m, c, d)
		a = m.M
		C = ia
		goto ah
	}
cE:
	ib = Fn8114(m, c, d)
	a = m.M
	C = ib
	goto ah
b9:
	dV = 0
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[256])))
	ie = m.G9
	ig = m.Env.PyObject_SetItem(m, C, id, ie)
	a = m.M
	if !(dV <= ig) {
		k = C
		l = dV
		n = 119
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dW {
		goto j
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dX
	if dX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto j
cB:
	dY = 0
	dZ = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if dY <= dZ {
		d0 = dZ
		goto cC
	}
	e = 120
	f = dY
	goto a
n:
	it = m.G5
	if o == it {
		goto o
	}
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[257])))
	if iv == 0 {
		goto f
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d8 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d8 + 1
cF:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	i = m.Env.PyObject_VectorcallMethod(m, ix, b+64, int32(-2147483647), bi)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d9 {
		goto aF
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ea
	if ea != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aF:
	if i == 0 {
		ek = bi
		goto cG
	}
	eb = 0
	bj = 123
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[259])))
	ec = Fn8338(m, i, iz)
	a = m.M
	if ec < eb {
		k = i
		l = eb
		n = bj
		goto b
	}
	if ec != 0 {
		goto aG
	}
	ed = 0
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[244])))
	ee = Fn8338(m, i, iB)
	a = m.M
	if ee < ed {
		k = i
		l = ed
		n = bj
		goto b
	}
	if ee != 0 {
		goto aG
	}
	ef = 0
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[260])))
	eg = Fn8338(m, i, iD)
	a = m.M
	if eg < ef {
		k = i
		l = ef
		n = bj
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eh {
		goto aH
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ei
	if ei != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aH:
	if eg != 0 {
		goto f
	}
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[261])))
	ej = 0
	iG = m.G40
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	Fn8141(m, iH, iF, ej)
	a = m.M
	ek = ej
cG:
	e = 123
	f = ek
	goto a
aD:
	if d2 == 0 {
		goto cH
	}
	im = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	if im != 0 {
		in = Fn8113(m, c, d)
		a = m.M
		D = in
		goto aE
	}
cH:
	io = Fn8114(m, c, d)
	a = m.M
	D = io
	goto aE
cD:
	d5 = 0
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[262])))
	ir = m.G9
	is = m.Env.PyObject_SetItem(m, D, iq, ir)
	a = m.M
	if !(d5 <= is) {
		k = D
		l = d5
		n = 121
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d6 {
		goto n
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d7
	if d7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto n
o:
	iP = m.G9
	if r == iP {
		goto aI
	}
	iQ = m.G10
	if r == iQ {
		goto aI
	}
	iR = m.G5
	if r != iR {
		goto cI
	}
aI:
	iS = m.G9
	ew = base.B2i32(r == iS)
cJ:
	if ew == 0 {
		goto p
	}
	ex = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[245])))
	bk = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[263])))
	iU = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, iT, bk, iU)
	a = m.M
	if ah == 0 {
		goto cK
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ey {
		u = ah
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ey + 1
	u = ah
aJ:
	iY = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[264])))
	iZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(iZ)+72))
	if eC == 0 {
		goto cL
	}
	i0 = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, u, eB)
	a = m.M
	F = i0
cM:
	if F != 0 {
		goto cN
	}
	k = u
	l = 0
	n = 130
	goto b
f:
	en = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+52))
	ep = *(*int32)(unsafe.Add(a, uint32(en)+56))
	if ep == 0 {
		goto aK
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	if eq == 0 {
		goto aK
	}
	iI = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	E = iI
aL:
	if E != 0 {
		goto cO
	}
	e = 128
	f = 0
	goto a
aG:
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < el {
		goto f
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = em
	if em != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
aK:
	if eo == 0 {
		goto cP
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	if iJ != 0 {
		iK = Fn8113(m, c, d)
		a = m.M
		E = iK
		goto aL
	}
cP:
	iL = Fn8114(m, c, d)
	a = m.M
	E = iL
	goto aL
cO:
	er = 0
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[265])))
	iO = m.Env.PyObject_SetItem(m, E, iN, o)
	a = m.M
	if !(er <= iO) {
		k = E
		l = er
		n = 128
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < es {
		goto o
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = et
	if et != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto o
cI:
	eu = 0
	ev = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if eu <= ev {
		ew = ev
		goto cJ
	}
	e = 129
	f = eu
	goto a
aM:
	e = 130
	f = 0
	goto a
A:
	fr = 0
	ay = bt
	bx = bu
	by = fr
	bz = bv
	bA = fr
	goto Z
p:
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eU + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	eV = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jl
	L = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[266])))
	if L == 0 {
		e1 = c
		goto cR
	}
	eW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eW {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = eW + 1
cS:
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[267])))
	q = m.Env.PyObject_VectorcallMethod(m, jn, b+64, int32(-2147483647), L)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		goto aN
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eY
	if eY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aN:
	eZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eZ {
		goto aO
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e0
	if e0 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aO:
	if q != 0 {
		goto cT
	}
	e1 = 0
cR:
	N = c
	O = 0
	X = 134
	w = e1
	goto e
cK:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto cU
	}
	iV = m.G16
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_GivenExceptionMatches(m, ez, iW)
	a = m.M
	if iX == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	eA = Fn8112(m, bk)
	a = m.M
	if eA == 0 {
		goto aM
	}
	u = eA
	goto aJ
cL:
	i1 = m.Env.PyObject_GetAttr(m, u, eB)
	a = m.M
	F = i1
	goto cM
cN:
	eD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eD {
		goto aP
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eE
	if eE != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	eF = 130
	bl = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[268])))
	v = m.Env.PyObject_RichCompare(m, F, i3, bl)
	a = m.M
	if v == bl {
		bt = F
		bu = bl
		bv = eF
		goto A
	}
	i4 = m.G9
	if v == i4 {
		goto aQ
	}
	i5 = m.G10
	if v == i5 {
		goto aQ
	}
	i6 = m.G5
	if v != i6 {
		goto cV
	}
aQ:
	i7 = m.G9
	bm = base.B2i32(v == i7)
cW:
	eG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eG {
		goto aR
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eH
	if eH != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aR:
	eI = 0
	if bm < eI {
		bt = F
		bu = eI
		bv = eF
		goto A
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eJ {
		goto aS
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eK
	if eK != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aS:
	if bm == 0 {
		goto cX
	}
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bn
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ja
	av = 131
	jb = m.G22
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	ai = Fn8096(m, jc, b+68, -2147483647)
	a = m.M
	if ai == bn {
		e = av
		f = bn
		goto a
	}
	aj = 0
	Fn8141(m, ai, aj, aj)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eL {
		e = av
		f = aj
		goto a
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eM
	if eM != 0 {
		e = av
		f = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	e = av
	f = aj
	goto a
cV:
	i8 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bm = i8
	goto cW
cX:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+52))
	eP = *(*int32)(unsafe.Add(a, uint32(eN)+56))
	if eP == 0 {
		goto aT
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	if eQ == 0 {
		goto aT
	}
	jd = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	G = jd
aU:
	if G != 0 {
		goto cY
	}
	e = 132
	f = 0
	goto a
aT:
	if eO == 0 {
		goto cZ
	}
	je = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	if je != 0 {
		jf = Fn8113(m, c, d)
		a = m.M
		G = jf
		goto aU
	}
cZ:
	jg = Fn8114(m, c, d)
	a = m.M
	G = jg
	goto aU
cY:
	eR = 0
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[270])))
	jj = m.G9
	jk = m.Env.PyObject_SetItem(m, G, ji, jj)
	a = m.M
	if !(eR <= jk) {
		bt = G
		bu = eR
		bv = 132
		goto A
	}
	eS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eS {
		goto p
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eT
	if eT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto p
cT:
	e2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e2 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = e2 + 1
c0:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	h = m.Env.PyObject_VectorcallMethod(m, jp, b+64, int32(-2147483647), bo)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e3 {
		goto B
	}
	bp = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bp
	if bp != 0 {
		e5 = bp
		goto c1
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e4 {
		goto B
	}
	e5 = e4
c1:
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e6
	if e6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	if h == 0 {
		e = 134
		f = bo
		goto a
	}
	jq = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[272])))
	jr = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(jr)+72))
	if e8 == 0 {
		goto c2
	}
	js = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, ba, e7)
	a = m.M
	g = js
c3:
	if g != 0 {
		goto c4
	}
	e = 135
	f = h
	goto a
c2:
	jt = m.Env.PyObject_GetAttr(m, ba, e7)
	a = m.M
	g = jt
	goto c3
c4:
	e9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e9 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e9 + 1
c5:
	fa = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bq = 0
	br = m.Env.PyObject_VectorcallMethod(m, jv, b+64, int32(-2147483646), bq)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fb {
		goto aV
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fc
	if fc != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aV:
	fd = 135
	if br == 0 {
		fv = g
		fw = h
		fx = fd
		fy = bq
		goto ac
	}
	j = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if j == 0 {
		fz = g
		fA = br
		fB = h
		fC = fd
		fD = bq
		goto ab
	}
	jw = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[275])))
	fe = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fe {
		ff = bs
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fe + 1
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[275])))
	ff = jy
c6:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ff
	jz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jA = m.G32
	if jz != jA {
		goto c7
	}
	fg = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fg <= aw {
		goto aW
	}
	if aw <= fg>>1 {
		goto aW
	}
	fh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fh {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fh + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aw + 1
	jB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(jB+aw<<2))) = j
q:
	fk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fk {
		goto aX
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fl
	if fl != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aX:
	fm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fm {
		goto aY
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fn
	if fn != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aY:
	fo = m.G5
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if fp <= 1073741823 {
		goto c9
	}
	Y = c
	Z = h
	aa = fo
	goto v
c7:
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ax = m.Env.PyObject_VectorcallMethod(m, jE, b+64, int32(-2147483646), int32(0))
	a = m.M
	if ax != 0 {
		goto da
	}
	T = j
	U = g
	V = h
	W = 135
	goto i
aW:
	jC = m.Env.PyList_Append(m, g, j)
	a = m.M
	if 0 <= jC {
		goto q
	}
	T = j
	U = g
	V = h
	W = 135
	goto i
da:
	fi = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fi {
		goto q
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fj
	if fj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto q
c9:
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(fq))) = fp + 1
	Y = c
	Z = h
	aa = fq
	goto v
}
func Fn8431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cS, hd, b, cT, bi, cU, bS, cV, bT, cW, bU, cX, he, hf, bV, cY int32
	var bW, cZ, bX, c0, bj, hg, hh, hi, hj, hk, c1, c2, bY, bZ, hl, b0 int32
	var b1, ay, az, hm, hn, ho, hp, c3, k, aA, bk, d, c4, c5, hq, hr int32
	var c6, Q, c7, c8, c9, hs, ht, da, db, dc, dd, de, bl, aB, hu, df int32
	var aL, hv, b2, bm, bn, bo, dg, bp, g, aM, aC, n, p, i, j, f int32
	var e, hw, hx, dh, hy, b3, di, b4, dj, dk, b5, b6, b7, dl, hz, hA int32
	var hB, dm, dn, do, dp, S, V, dq, dr, ds, dt, hC, hD, c, du, dv int32
	var dw, dx, dy, hE, hF, hG, hH, b8, dz, dA, dB, dC, hI, aN, hJ, hK int32
	var hL, hM, aO, b9, dD, dE, hN, dF, hO, hP, hQ, hR, hS, dG, hT, dH int32
	var hU, aP, ca, hV, dI, dJ, dK, hW, hX, bq, aQ, dL, dM, dN, hY, dO int32
	var hZ, dP, h0, h1, Z, aD, h2, dQ, h3, dR, h4, h5, dS, cb, h6, h7 int32
	var h8, h9, dT, cc, dU, dV, A, dW, dX, dY, ia, ib, dZ, d0, br, d1 int32
	var ic, d2, cd, d3, d4, aR, id, ie, ig, ih, ce, d5, d6, d7, ii, ij int32
	var ik, aS, d8, cf, d9, cg, ea, eb, R, ec, ed, ch, il, ci, ac, ee int32
	var ef, eg, eh, ei, ej, im, ek, el, in, io, ip, iq, ir, em, en, eo int32
	var B, ep, eq, er, D, es, et, eu, ev, is, it, l, ew, ex, cj, ey int32
	var ez, eA, eB, eC, eD, iu, iv, h, eE, eF, ck, eG, eH, eI, eJ, aT int32
	var iw, cl, an, ix, eK, cm, eL, cn, eM, iy, ao, ap, aq, iz, iA, iB int32
	var eN, iC, eO, eP, eQ, iD, iE, eR, co, iF, iG, eS, cp, o, eT, iH int32
	var iI, eU, iJ, eV, eW, iK, iL, iM, iN, eX, eY, iO, iP, eZ, iQ, e0 int32
	var iR, e1, iS, iT, iU, iV, iW, e2, e3, iX, e4, e5, iY, e6, iZ, e7 int32
	var e8, i0, i1, e9, fa, i2, fb, i3, fc, i4, fd, i5, i6, i7, i8, i9 int32
	var ja, jb, jc, jd, fe, je, jf, jg, ad, cq, C, ff, fg, bs, cr, T int32
	var jh, cs, fh, ji, aU, ct, fi, cu, fj, fk, fl, fm, aV, fn, fo, cv int32
	var cw, cx, jj, jk, cy, fp, jl, jm, jn, jo, cz, jp, jq, aW, fq, bt int32
	var aX, fr, fs, cA, ft, fu, aY, fv, fw, fx, ar, fy, fz, cB, bu, U int32
	var fA, fB, fC, fD, jr, fE, fF, fG, js, jt, ju, jv, fH, fI, fJ, jw int32
	var jx, fK, cC, W, jy, cD, fL, jz, aZ, cE, fM, cF, fN, fO, fP, fQ int32
	var a0, fR, cG, cH, cI, jA, jB, cJ, fS, jC, jD, jE, jF, cK, fT, jG int32
	var jH, a1, fU, fV, as, fW, fX, fY, jI, jJ, fZ, jK, jL, ae, f0, jM int32
	var jN, f1, aa, aE, cL, f2, f3, f4, jO, jP, jQ, jR, jS, jT, jU, jV int32
	var f5, f6, jW, a2, at, bv, cM, f7, f8, f9, ga, ab, gb, gc, X, gd int32
	var ge, gf, gg, bw, gh, jX, jY, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var bx, au, av, aw, aF, jZ, by, j0, j1, j2, j3, j4, gs, cN, gt, gu int32
	var cO, gv, gw, gx, j5, bz, bA, bB, gy, E, F, G, H, I, J, K int32
	var L, N, O, P, gz, gA, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var q, r, s, t, u, v, w, x, y, z, gB, gC, gD, gE, bd, aG int32
	var af, ag, aH, aI, ax, be, aJ, aK, bC, gF, gG, bD, gH, gI, gJ, gK int32
	var gL, j6, bE, cP, bF, bG, bH, bI, cQ, bJ, bK, gM, ah, ai, Y, aj int32
	var ak, al, am, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, bL, gX, gY int32
	var bM, gZ, g0, bN, g1, g2, bf, bO, j7, j8, j9, bP, g3, g4, bQ, g5 int32
	var g6, bR, g7, g8, g9, bg, bh int32
	var ka, kb, kc, kd, ha, hb int64
	var hc, cR, ke, kf float64
	_, _, _, _, _, _ = hi, ih, ik, ip, jd, j9
	cS = 0
	hd = m.G0
	b = hd - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	cT = m.G1
	ka = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kb
	if l3 == cS {
		goto ad
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi < 0 {
		goto i
	}
	if bi == 0 {
		goto ad
	}
	cU = l1 + l2<<2
	switch l2 {
	case 0:
		goto aV
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj + 20643
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj + 21920
	hg = m.G12
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_Format(m, hh, bj+104287, b+64)
	a = m.M
j:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bQ == 0 {
		goto u
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < g5 {
		goto u
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = g6
	if g6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
u:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bR == 0 {
		goto v
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < g7 {
		goto v
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = g8
	if g8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
v:
	g9 = m.G1
	Fn8105(m, g9+20610, 583, g9+1715)
	a = m.M
	bg = 0
	bh = b
k:
	m.G0 = bh + 176
	return bg
i:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bP == 0 {
		goto j
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < g3 {
		goto j
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = g4
	if g4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bO + 20643
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bO + 21920
	j7 = m.G12
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_Format(m, j8, bO+104287, b+96)
	a = m.M
	goto i
aY:
	bf = az + 2
	goto g
aZ:
	bf = az + 3
	goto g
a0:
	bf = l2 + bZ
	goto g
l:
	k = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bk
	d = m.Env.PyList_New(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	if d != 0 {
		goto a1
	}
	gD = bk
	gE = 585
a2:
	bd = 0
	aG = bd
	af = gD
	ag = b
	aH = bd
	aI = bd
	ax = d
	be = gE
	aJ = bd
	aK = bd
m:
	bC = *(*int32)(unsafe.Add(a, uint32(ag)+168))
	if bC == 0 {
		goto w
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gF {
		goto w
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gG
	if gG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
w:
	bD = *(*int32)(unsafe.Add(a, uint32(ag)+164))
	if bD == 0 {
		goto x
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gH {
		goto x
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gI
	if gI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
x:
	if af == 0 {
		goto y
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gJ {
		goto y
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gK
	if gK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
y:
	gL = m.G1
	Fn8105(m, gL+20610, be, gL+1715)
	a = m.M
	if ax != 0 {
		goto a3
	}
	ah = aG
	ai = 0
	Y = ag
	aj = aH
	ak = aI
	al = aJ
	am = aK
n:
	if ah == 0 {
		goto z
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gN {
		goto z
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gO
	if gO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
z:
	if aj == 0 {
		goto A
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gP {
		goto A
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gQ
	if gQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	if ak == 0 {
		goto B
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gR {
		goto B
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gS
	if gS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
B:
	if al == 0 {
		goto C
	}
	gT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gT {
		goto C
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gU
	if gU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	if am == 0 {
		goto D
	}
	gV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gV {
		goto D
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gW
	if gW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
D:
	bL = *(*int32)(unsafe.Add(a, uint32(Y)+152))
	if bL == 0 {
		goto E
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gX {
		goto E
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gY
	if gY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
E:
	bM = *(*int32)(unsafe.Add(a, uint32(Y)+156))
	if bM == 0 {
		goto F
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gZ {
		goto F
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = g0
	if g0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
F:
	bN = *(*int32)(unsafe.Add(a, uint32(Y)+160))
	if bN == 0 {
		bg = ai
		bh = Y
		goto k
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g1 {
		bg = ai
		bh = Y
		goto k
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = g2
	if g2 != 0 {
		bg = ai
		bh = Y
		goto k
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	bg = ai
	bh = Y
	goto k
ag:
	c1 = 3
	c2 = l2 & c1
	if c2 == c1 {
		b1 = l2
		goto a4
	}
	bY = b + 152 + l2<<2
	bZ = 0
a5:
	hl = *(*int32)(unsafe.Add(a, uint32(bY)))
	if hl == 0 {
		goto a0
	}
	b0 = bZ + 1
	if c2^b0 != 3 {
		bY = bY + 4
		bZ = b0
		goto a5
	}
	b1 = l2 + b0
a4:
	if uint32(l2) < 3 {
		goto l
	}
	ay = b + 152 + b1<<2
	az = b1
a6:
	hm = *(*int32)(unsafe.Add(a, uint32(ay)))
	if hm == 0 {
		bf = az
		goto g
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	if hn != 0 {
		goto a7
	}
	bf = az + 1
	goto g
aV:
	hj = m.G1
	hk = Fn8316(m, l3, cU, b+128, b+152, l2, bi, hj+20643)
	a = m.M
	if hk < 0 {
		goto i
	}
	goto ag
ad:
	if l2 != 3 {
		goto aX
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cY {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cY + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cZ {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cZ + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < c0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = c0 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bX
	goto l
ae:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cX {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cX + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bU
	he = m.G1
	hf = Fn8316(m, l3, cU, b+128, b+152, l2, bi, he+20643)
	a = m.M
	if hf < 0 {
		goto i
	}
	if 2 < uint32(l2) {
		goto l
	}
	goto ag
af:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cW {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cW + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bT
	goto ae
aW:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cV {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cV + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bS
	goto af
a7:
	ho = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	if ho == 0 {
		goto aY
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	if hp == 0 {
		goto aZ
	}
	c3 = az + 4
	if c3 != 3 {
		ay = ay + 16
		az = c3
		goto a6
	}
	goto l
ah:
	if 1073741823 < cP {
		ah = bE
		ai = bF
		Y = bG
		aj = bH
		ak = bI
		al = bJ
		am = bK
		goto n
	}
	gM = cP + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gM
	if gM != 0 {
		ah = bE
		ai = bF
		Y = bG
		aj = bH
		ak = bI
		al = bJ
		am = bK
		goto n
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	ah = bE
	ai = bF
	Y = bG
	aj = bH
	ak = bI
	al = bJ
	am = bK
	goto n
a1:
	c4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c4 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = c4 + 1
be:
	c5 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aA
	c6 = 0
	Q = m.Env.PyObject_VectorcallMethod(m, hr, b+128, int32(-2147483646), c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	c7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c7 {
		goto ai
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c8
	if c8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ai:
	if Q == 0 {
		gD = c6
		gE = 587
		goto a2
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	hs = m.G32
	if c9 == hs {
		goto bf
	}
	ht = m.G31
	if c9 != ht {
		goto bg
	}
bf:
	da = *(*int32)(unsafe.Add(a, uint32(Q)))
	if da <= 1073741823 {
		goto bh
	}
	bp = 0
	g = Q
	aM = 0
G:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aC
	n = aC
	p = bp
	i = aC
	j = aC
	f = aC
	e = aC
c:
	if aM != 0 {
		goto bi
	}
	hw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hx = m.G32
	dh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hw != hx {
		goto bj
	}
	if dh <= p {
		goto o
	}
	hy = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(hy+p<<2)))
	di = *(*int32)(unsafe.Add(a, uint32(b3)))
	if di < 1073741824 {
		dk = di
		b5 = b3
		goto aj
	}
	b6 = b3
ak:
	S = b6
	V = p + 1
bk:
	if n == 0 {
		goto H
	}
	dq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dq {
		goto H
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dr
	if dr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = S
	ds = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ds {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ds + 1
bl:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dt
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	c = m.Env.PyObject_VectorcallMethod(m, hD, b+128, int32(-2147483647), dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	du = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < du {
		goto al
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dv
	if dv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dw
	if c != 0 {
		goto bm
	}
	bz = S
	bA = dw
	bB = 588
am:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if gy == 0 {
		q = bz
		r = bA
		s = b
		t = g
		u = i
		v = j
		w = d
		x = bB
		y = f
		z = e
		goto a
	}
	E = bz
	F = bA
	G = gy
	H = b
	I = g
	J = i
	K = j
	L = d
	N = bB
	O = f
	P = e
b:
	gz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gz {
		a3 = E
		a4 = F
		a5 = H
		a6 = I
		a7 = J
		a8 = K
		a9 = L
		ba = N
		bb = O
		bc = P
		goto I
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gA
	if gA != 0 {
		a3 = E
		a4 = F
		a5 = H
		a6 = I
		a7 = J
		a8 = K
		a9 = L
		ba = N
		bb = O
		bc = P
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	a3 = E
	a4 = F
	a5 = H
	a6 = I
	a7 = J
	a8 = K
	a9 = L
	ba = N
	bb = O
	bc = P
I:
	if a6 == 0 {
		aG = a3
		af = a4
		ag = a5
		aH = a7
		aI = a8
		ax = a9
		be = ba
		aJ = bb
		aK = bc
		goto m
	}
	q = a3
	r = a4
	s = a5
	t = a6
	u = a7
	v = a8
	w = a9
	x = ba
	y = bb
	z = bc
a:
	gB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gB {
		aG = q
		af = r
		ag = s
		aH = u
		aI = v
		ax = w
		be = x
		aJ = y
		aK = z
		goto m
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gC
	if gC != 0 {
		aG = q
		af = r
		ag = s
		aH = u
		aI = v
		ax = w
		be = x
		aJ = y
		aK = z
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	aG = q
	af = r
	ag = s
	aH = u
	aI = v
	ax = w
	be = x
	aJ = y
	aK = z
	goto m
an:
	if 1073741823 < b2 {
		bp = bm
		g = bn
		aM = bo
		goto G
	}
	dg = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dg
	if dg != 0 {
		bp = bm
		g = bn
		aM = bo
		goto G
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	bp = bm
	g = bn
	aM = bo
	goto G
bg:
	dd = 587
	de = 0
	bl = m.Env.PyObject_GetIter(m, Q)
	a = m.M
	if bl != 0 {
		goto bn
	}
	aB = 0
	E = de
	F = aB
	G = Q
	H = b
	I = aB
	J = aB
	K = aB
	L = d
	N = dd
	O = aB
	P = aB
	goto b
bh:
	db = da + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = db
	dc = 0
	b2 = db
	bm = dc
	bn = Q
	bo = dc
	goto an
bn:
	hu = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	df = *(*int32)(unsafe.Add(a, uint32(hu)+112))
	if df == 0 {
		aL = 0
		E = de
		F = aL
		G = Q
		H = b
		I = bl
		J = aL
		K = aL
		L = d
		N = dd
		O = aL
		P = aL
		goto b
	}
	hv = *(*int32)(unsafe.Add(a, uint32(Q)))
	b2 = hv
	bm = -1
	bn = bl
	bo = df
	goto an
bo:
	Fn8364(m, aT, ap, ao, aq)
	a = m.M
	a3 = c
	a4 = 0
	a5 = b
	a6 = g
	a7 = l
	a8 = h
	a9 = d
	ba = au
	bb = av
	bc = aw
	goto I
o:
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dm {
		goto ao
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dn
	if dn != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if do <= 1073741823 {
		goto bp
	}
	ah = n
	ai = d
	Y = b
	aj = i
	ak = j
	al = f
	am = e
	goto n
bi:
	b7 = m.T0[aM].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b7
	if b7 != 0 {
		S = b7
		V = p
		goto bk
	}
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto o
	}
	hz = m.G23
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = Fn8142(m, dl, hA)
	a = m.M
	if hB != 0 {
		goto bq
	}
	q = n
	r = 0
	s = b
	t = g
	u = i
	v = j
	w = d
	x = 587
	y = f
	z = e
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(b5))) = dk + 1
	b6 = b5
	goto ak
bj:
	if dh <= p {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g+16+p<<2)))
	dj = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dj {
		b6 = b4
		goto ak
	}
	dk = dj
	b5 = b4
	goto aj
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bp:
	dp = do + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	bE = n
	cP = dp
	bF = d
	bG = b
	bH = i
	bI = j
	cQ = d
	bJ = f
	bK = e
	goto ah
bm:
	dx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dx {
		goto ap
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dy
	if dy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hE = m.G9
	if c == hE {
		goto aq
	}
	hF = m.G10
	if c == hF {
		goto aq
	}
	hG = m.G5
	if c != hG {
		goto br
	}
aq:
	hH = m.G9
	dC = base.B2i32(c == hH)
bs:
	if dC == 0 {
		n = c
		p = V
		goto c
	}
	hI = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[281])))
	if c == aN {
		n = c
		p = V
		goto c
	}
	hJ = m.G5
	if c == hJ {
		bq = aN
		goto J
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hL = m.G27
	if hK != hL {
		goto bt
	}
	hM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hM != 1 {
		bq = aN
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b9 = aO & 32
	dD = int32(uint32(aO)>>2) & 7
	if dD == 1 {
		goto bu
	}
	if dD != 2 {
		goto bv
	}
	if b9 == 0 {
		goto bw
	}
	if aO&64 != 0 {
		goto bx
	}
	dE = 28
by:
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(c+dE))))
	aP = hN
p:
	if aP == 45 {
		n = c
		p = V
		goto c
	}
	bq = aN
J:
	aQ = 0
	dL = m.Env.PySequence_Contains(m, c, bq)
	a = m.M
	if aQ <= dL {
		goto bz
	}
	dM = 595
	dN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dN != 0 {
		E = c
		F = aQ
		G = dN
		H = b
		I = g
		J = i
		K = j
		L = d
		N = dM
		O = f
		P = e
		goto b
	}
	q = c
	r = aQ
	s = b
	t = g
	u = i
	v = j
	w = d
	x = dM
	y = f
	z = e
	goto a
br:
	b8 = 0
	dz = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if b8 <= dz {
		dC = dz
		goto bs
	}
	dA = 591
	dB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dB != 0 {
		E = c
		F = b8
		G = dB
		H = b
		I = g
		J = i
		K = j
		L = d
		N = dA
		O = f
		P = e
		goto b
	}
	q = c
	r = b8
	s = b
	t = g
	u = i
	v = j
	w = d
	x = dA
	y = f
	z = e
	goto a
bt:
	ca = 0
	hV = m.Env.PyObject_RichCompare(m, c, aN, int32(2))
	a = m.M
	dI = Fn8328(m, hV)
	a = m.M
	if ca <= dI {
		goto bA
	}
	dJ = 591
	dK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dK != 0 {
		E = c
		F = ca
		G = dK
		H = b
		I = g
		J = i
		K = j
		L = d
		N = dJ
		O = f
		P = e
		goto b
	}
	q = c
	r = ca
	s = b
	t = g
	u = i
	v = j
	w = d
	x = dJ
	y = f
	z = e
	goto a
bv:
	if b9 == 0 {
		goto bB
	}
	if aO&64 != 0 {
		goto bC
	}
	dG = 28
bD:
	dH = c + dG
bE:
	hU = *(*int32)(unsafe.Add(a, uint32(dH)))
	aP = hU
	goto p
bw:
	hR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(hR))))
	aP = hS
	goto p
bu:
	if b9 == 0 {
		goto bF
	}
	if aO&64 != 0 {
		goto bG
	}
	dF = 28
bH:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(c+dF))))
	aP = hO
	goto p
bx:
	dE = 20
	goto by
bF:
	hP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(hP))))
	aP = hQ
	goto p
bG:
	dF = 20
	goto bH
bB:
	hT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dH = hT
	goto bE
bC:
	dG = 20
	goto bD
bA:
	if dI != 0 {
		n = c
		p = V
		goto c
	}
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[281])))
	bq = hX
	goto J
bz:
	if dL == 0 {
		n = c
		p = V
		goto c
	}
	hY = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[280])))
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if dP == 0 {
		goto bI
	}
	h0 = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, c, dO)
	a = m.M
	Z = h0
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Z
	aD = 598
	if Z == 0 {
		bz = c
		bA = aQ
		bB = aD
		goto am
	}
	h2 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[282])))
	h3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(h3)+64))
	if dR == 0 {
		goto bK
	}
	h4 = m.G1
	h5 = m.Env.Py_EnterRecursiveCall(m, h4+11065)
	a = m.M
	if h5 != 0 {
		goto K
	}
	dS = 0
	cb = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, Z, dQ, dS)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cb == dS {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cb
	A = cb
bM:
	dW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	dY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ia = m.G31
	if dY == ia {
		goto bN
	}
	ib = m.G32
	if dY != ib {
		goto bO
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if dZ != 2 {
		aR = dZ
		goto as
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	br = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < d1 {
		d2 = d0
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = d1 + 1
	ic = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d2 = ic
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = br
	cd = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < d3 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = d3 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cd
	cg = br
at:
	ea = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ea {
		goto au
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eb
	if eb != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	B = cg
L:
	if i == 0 {
		goto M
	}
	ep = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ep {
		goto M
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eq
	if eq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = er
	D = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if j == er {
		goto N
	}
	es = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < es {
		goto N
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = et
	if et != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = B
	eu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eu {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = eu + 1
bR:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ev
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	l = m.Env.PyObject_VectorcallMethod(m, it, b+128, int32(-2147483647), ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l
	ew = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ew {
		goto av
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ex
	if ex != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
av:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cj
	if l != 0 {
		goto bS
	}
	ey = 599
	ez = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ez != 0 {
		E = c
		F = cj
		G = ez
		H = b
		I = g
		J = B
		K = D
		L = d
		N = ey
		O = f
		P = e
		goto b
	}
	q = c
	r = cj
	s = b
	t = g
	u = B
	v = D
	w = d
	x = ey
	y = f
	z = e
	goto a
bI:
	h1 = m.Env.PyObject_GetAttr(m, c, dO)
	a = m.M
	Z = h1
	goto bJ
bK:
	cc = m.Env.PyObject_Call(m, Z, dQ, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cc
	if cc != 0 {
		A = cc
		goto bM
	}
	dU = 0
	dV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dV != 0 {
		E = c
		F = dU
		G = dV
		H = b
		I = g
		J = i
		K = j
		L = d
		N = aD
		O = f
		P = e
		goto b
	}
	q = c
	r = dU
	s = b
	t = g
	u = i
	v = j
	w = d
	x = aD
	y = f
	z = e
	goto a
K:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dT
	E = c
	F = dT
	G = Z
	H = b
	I = g
	J = i
	K = j
	L = d
	N = 598
	O = f
	P = e
	goto b
bL:
	h6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h6 != 0 {
		goto K
	}
	h7 = m.G1
	h8 = m.G19
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	m.Env.PyErr_SetString(m, h9, h7+43629)
	a = m.M
	goto K
bO:
	R = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if R == 0 {
		bz = c
		bA = aQ
		bB = aD
		goto am
	}
	ec = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ec {
		goto aw
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ed
	if ed != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aw:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ch
	il = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(il)+112))
	ac = m.T0[ci].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ac
	if ac == ch {
		ef = ch
		goto bT
	}
	ee = m.T0[ci].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ee
	if ee != 0 {
		goto bU
	}
	ef = 1
bT:
	eg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eg {
		goto ax
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eh
	if eh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ax:
	ei = 0
	ej = 598
	im = Fn8323(m)
	a = m.M
	if im != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ef
	ek = m.G1
	if ac != 0 {
		goto bW
	}
	el = 21920
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ek + el
	in = m.G22
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_Format(m, io, ek+45284, b+48)
	a = m.M
bV:
	if ac != 0 {
		E = c
		F = ei
		G = ac
		H = b
		I = g
		J = i
		K = j
		L = d
		N = ej
		O = f
		P = e
		goto b
	}
	q = c
	r = ei
	s = b
	t = g
	u = i
	v = j
	w = d
	x = ej
	y = f
	z = e
	goto a
bY:
	aS = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aS
	d8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d8 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = d8 + 1
bZ:
	cf = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cf
	d9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d9 {
		cg = aS
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d9 + 1
	cg = aS
	goto at
as:
	if aR < 3 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	id = m.G1
	ie = m.G22
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_Format(m, ig, id+104371, b+16)
	a = m.M
	q = c
	r = 0
	s = b
	t = g
	u = i
	v = j
	w = d
	x = 598
	y = f
	z = e
	goto a
bN:
	d4 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if d4 == 2 {
		goto bY
	}
	aR = d4
	goto as
b0:
	ce = 0
	d5 = 598
	if aR < ce {
		q = c
		r = ce
		s = b
		t = g
		u = i
		v = j
		w = d
		x = d5
		y = f
		z = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR
	d6 = m.G1
	if aR == 1 {
		goto b1
	}
	d7 = 21920
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d6 + d7
	ii = m.G22
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_Format(m, ij, d6+45284, b+32)
	a = m.M
	q = c
	r = ce
	s = b
	t = g
	u = i
	v = j
	w = d
	x = d5
	y = f
	z = e
	goto a
b1:
	d7 = 104833
	goto b2
bU:
	iq = m.T0[ci].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	ir = Fn8334(m, iq)
	a = m.M
	if 0 <= ir {
		goto b3
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if em != 0 {
		E = c
		F = R
		G = em
		H = b
		I = g
		J = i
		K = j
		L = d
		N = aD
		O = f
		P = e
		goto b
	}
	q = c
	r = R
	s = b
	t = g
	u = i
	v = j
	w = d
	x = aD
	y = f
	z = e
	goto a
bW:
	el = 104833
	goto bX
b3:
	en = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < en {
		B = ac
		goto L
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eo
	if eo != 0 {
		B = ac
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	B = ac
	goto L
bS:
	eA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eA {
		goto ay
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eB
	if eB != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = D
	eC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eC {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eC + 1
b4:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eD
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	h = m.Env.PyObject_VectorcallMethod(m, iv, b+128, int32(-2147483647), eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	eE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eE {
		goto az
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eF
	if eF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
az:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ck
	if h != 0 {
		goto b5
	}
	eG = 600
	eH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if eH != 0 {
		E = c
		F = ck
		G = eH
		H = b
		I = g
		J = l
		K = D
		L = d
		N = eG
		O = f
		P = e
		goto b
	}
	q = c
	r = ck
	s = b
	t = g
	u = l
	v = D
	w = d
	x = eG
	y = f
	z = e
	goto a
b5:
	eI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eI {
		goto aA
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eJ
	if eJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	aT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	cl = iw
b6:
	an = *(*int32)(unsafe.Add(a, uint32(cl)))
	if an == 0 {
		goto b7
	}
	ix = m.G5
	if an != ix {
		goto b8
	}
b7:
	eK = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if eK != 0 {
		cl = eK
		goto b6
	}
	cm = 0
	ao = cm
	ap = cm
	aq = cm
b9:
	iz = m.G5
	iA = m.G10
	iB = m.G9
	eN = base.B2i32(l == iB) | (base.B2i32(l == iA) | base.B2i32(l == iz))
	if eN != 1 {
		goto ca
	}
	iC = m.G9
	eQ = base.B2i32(l == iC)
cb:
	if eQ == 0 {
		goto cc
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iE = m.G28
	if iD != iE {
		goto cd
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eR {
		bu = l
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eR + 1
	bu = l
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bu
	U = bu
O:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fA
	if f == fA {
		goto P
	}
	fB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fB {
		goto P
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fC
	if fC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fD
	if eN == fD {
		goto ce
	}
	jr = m.G9
	fG = base.B2i32(l == jr)
cf:
	if fG == 0 {
		goto Q
	}
	js = m.G9
	if h == js {
		goto aC
	}
	jt = m.G10
	if h == jt {
		goto aC
	}
	ju = m.G5
	if h != ju {
		goto cg
	}
aC:
	jv = m.G9
	fJ = base.B2i32(h == jv)
ch:
	if fJ == 0 {
		goto Q
	}
	jw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jx = m.G28
	if jw != jx {
		goto ci
	}
	fK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fK {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fK + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h
	W = h
ck:
	jy = m.G5
	if W == jy {
		goto aD
	}
	cD = 0
	if W == k {
		as = cD
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jz = m.G28
	if fL != jz {
		goto cl
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aZ != cE {
		goto cm
	}
	a0 = int32(uint32(aZ) >> 3)
cn:
	if a0 == 0 {
		as = cD
		goto d
	}
	if a0 == 1 {
		goto co
	}
	fR = a0 << 2
	cG = a0
	cH = W + fR + 8
	cI = k + 8 + fR
cp:
	jA = *(*int32)(unsafe.Add(a, uint32(cH)))
	jB = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = jA - jB
	if uint32(cG) < 2 {
		a1 = cJ
		goto aE
	}
	fS = -4
	if cJ == 0 {
		cG = cG + -1
		cH = cH + fS
		cI = cI + fS
		goto cp
	}
	a1 = cJ
aE:
	if a1 == 0 {
		as = cD
		goto d
	}
	if aZ&2 != 0 {
		goto cq
	}
	fU = a1
cr:
	fV = fU
cs:
	as = int32(uint32(fV) >> 31)
d:
	fW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fW {
		goto aF
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fX
	if fX != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aF:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fY
	if as == fY {
		goto Q
	}
	jI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jJ = m.G28
	if jI != jJ {
		goto ct
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fZ {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fZ + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[283])))
	aa = h
	aE = jL
cv:
	cL = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if cL&1 == 0 {
		goto cw
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < f2 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = f2 + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aE
	bv = aa
	cM = aE
cy:
	f7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f7 {
		goto aG
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f8
	if f8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cM
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f9
	ab = cM
cz:
	if e == 0 {
		goto R
	}
	gb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gb {
		goto R
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gc
	if gc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	X = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = X
	gd = 0
	if X == gd {
		goto aH
	}
	ge = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ge {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ge + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = U
	gf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gf {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = gf + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = ab
	gg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gg <= bw {
		goto aI
	}
	if bw <= gg>>1 {
		goto aI
	}
	gh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gh {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gh + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bw + 1
	jX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(jX+bw<<2))) = X
cD:
	gi = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gi {
		goto aJ
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gj
	if gj != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aJ:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gk
	if ap == gk {
		goto S
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gl {
		goto S
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gm
	if gm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	if ao == 0 {
		goto T
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gn {
		goto T
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gp
	if gp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
T:
	if aq == 0 {
		n = c
		p = V
		i = l
		j = h
		f = U
		e = ab
		goto c
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gq {
		n = c
		p = V
		i = l
		j = h
		f = U
		e = ab
		goto c
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gr
	if gr != 0 {
		n = c
		p = V
		i = l
		j = h
		f = U
		e = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	n = c
	p = V
	i = l
	j = h
	f = U
	e = ab
	goto c
b8:
	eL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eL {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = eL + 1
cE:
	cn = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < eM {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = eM + 1
cF:
	iy = m.Env.PyException_GetTraceback(m, an)
	a = m.M
	ao = an
	ap = cn
	aq = iy
	goto b9
e:
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn8067(m, jZ)
	a = m.M
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = by
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn8067(m, j0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = by
	Fn8067(m, aF)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn8067(m, j1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = by
	j2 = m.G22
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = Fn8363(m, aT, j3)
	a = m.M
	if j4 == by {
		goto bo
	}
	gs = m.G1
	Fn8105(m, gs+20610, au, gs+1715)
	a = m.M
	Fn8348(m, aT, b+168, b+172, b+164)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	gt = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gt {
		goto aK
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = gu
	if gu != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gv = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gv {
		goto aL
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = gw
	if gw != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aL:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gx
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn8067(m, j5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gx
	Fn8364(m, aT, ap, ao, aq)
	a = m.M
	n = c
	p = V
	i = l
	j = h
	f = av
	e = aw
	goto c
U:
	au = 603
	av = f
	aw = e
	aF = cB
	goto e
ca:
	eO = 0
	eP = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if eP < eO {
		cB = eO
		goto U
	}
	eQ = eP
	goto cb
V:
	cB = 0
	goto U
cc:
	iF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iG = m.G28
	if iF != iG {
		goto cG
	}
	eS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eS {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eS + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h
	o = h
cI:
	eT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iH = m.G29
	if eT != iH {
		goto cJ
	}
	iI = m.G5
	if o == iI {
		goto cK
	}
	eU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 15 < uint32(eU) {
		goto cL
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eV = iJ * (1 - eU&3)
	if eV != 0 {
		goto cM
	}
	eW = *(*int32)(unsafe.Add(a, uint32(k)))
	if eW < 1073741824 {
		cq = eW
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = k
	C = k
cN:
	ff = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ff {
		goto aM
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fg
	if fg != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aM:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bs
	cr = 603
	T = m.Env.PyLong_FromLong(m, bs)
	a = m.M
	if T == bs {
		au = cr
		av = f
		aw = e
		aF = bs
		goto e
	}
	jh = m.G5
	if T == jh {
		goto aN
	}
	cs = 0
	if T == C {
		aX = cs
		goto q
	}
	fh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ji = m.G28
	if fh != ji {
		goto cO
	}
	aU = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if aU != ct {
		goto cP
	}
	aV = int32(uint32(aU) >> 3)
cQ:
	if aV == 0 {
		aX = cs
		goto q
	}
	if aV == 1 {
		goto cR
	}
	fn = aV << 2
	fo = 8
	cv = aV
	cw = T + fn + fo
	cx = C + fn + fo
cS:
	jj = *(*int32)(unsafe.Add(a, uint32(cw)))
	jk = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = jj - jk
	if uint32(cv) < 2 {
		aW = cy
		goto aO
	}
	fp = -4
	if cy == 0 {
		cv = cv + -1
		cw = cw + fp
		cx = cx + fp
		goto cS
	}
	aW = cy
aO:
	if aW == 0 {
		aX = cs
		goto q
	}
	if aU&2 != 0 {
		goto cT
	}
	fq = aW
cU:
	bt = fq
Y:
	aX = base.B2i32(0 < bt)
q:
	fr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fr {
		goto aP
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fs
	if fs != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aP:
	if aX == 0 {
		goto cV
	}
	cA = 0
	ft = m.Env.PyLong_FromLong(m, cA)
	a = m.M
	if ft == cA {
		au = cr
		av = f
		aw = e
		aF = cA
		goto e
	}
	aY = ft
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	fv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fv {
		goto aR
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fw
	if fw != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fx {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fx + 1
cW:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ar
	fy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fy {
		U = ar
		goto O
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fz
	if fz != 0 {
		U = ar
		goto O
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	U = ar
	goto O
cd:
	co = m.Env.PyNumber_Long(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
	if co != 0 {
		bu = co
		goto aB
	}
	goto V
cG:
	cp = m.Env.PyNumber_Long(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cp
	if cp == 0 {
		goto V
	}
	o = cp
	goto cI
W:
	*(*int32)(unsafe.Add(a, uint32(k))) = cq + 1
	goto X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ad
	if ad == 0 {
		goto V
	}
	C = ad
	goto cN
cX:
	jf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	jg = m.Env.PyLong_FromSsize_t(m, jf*(1-e2&3)-e4)
	a = m.M
	ad = jg
	goto f
cY:
	je = m.Env.PyNumber_Subtract(m, k, o)
	a = m.M
	ad = je
	goto f
Z:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fe
	cB = fe
	goto U
cJ:
	iV = m.G28
	if eT != iV {
		goto cY
	}
	iW = m.G5
	if o == iW {
		goto aa
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(e2) {
		goto cZ
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 15 < uint32(e3) {
		goto aS
	}
	iX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	e4 = iX * (1 - e3&3)
	if e4 != 0 {
		goto cX
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= e5 {
		goto X
	}
	cq = e5
	goto W
cK:
	iM = m.G5
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(iN)+48))
	if eX == 0 {
		goto r
	}
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	if eY == 0 {
		goto r
	}
	iO = m.G37
	iP = m.G5
	eZ = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, k, iP)
	a = m.M
	if iO != eZ {
		ad = eZ
		goto f
	}
	iQ = m.G37
	e0 = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < e0 {
		goto r
	}
	iR = m.G37
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = e1
	if e1 != 0 {
		goto r
	}
	iS = m.G37
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
r:
	iT = m.G1
	iU = m.G5
	Fn8335(m, k, iU, iT+104199, 0)
	a = m.M
	goto Z
ab:
	ke = *(*float64)(unsafe.Add(a, uint32(k)+8))
	iL = m.Env.PyFloat_FromDouble(m, base.F64_sub(ke, cR))
	a = m.M
	ad = iL
	goto f
cL:
	hc = m.Env.PyLong_AsDouble(m, o)
	a = m.M
	if base.F64_ne(hc, float64(-1)) != 0 {
		cR = hc
		goto ab
	}
	iK = m.Env.PyErr_Occurred(m)
	a = m.M
	if iK != 0 {
		goto Z
	}
	cR = float64(-1)
	goto ab
cM:
	cR = base.F64_convert_i32_s(eV)
	goto ab
aa:
	i1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(i1)+48))
	if e9 == 0 {
		goto s
	}
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	if fa == 0 {
		goto s
	}
	i2 = m.G37
	fb = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, k, o)
	a = m.M
	if i2 != fb {
		ad = fb
		goto f
	}
	i3 = m.G37
	fc = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < fc {
		goto s
	}
	i4 = m.G37
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = fd
	if fd != 0 {
		goto s
	}
	i5 = m.G37
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 45
	i6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i7
	ja = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 128
	jb = m.G12
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_Format(m, jc, ja+104678, b)
	a = m.M
	goto Z
aS:
	iZ = m.G28
	e7 = *(*int32)(unsafe.Add(a, uint32(iZ)+48))
	if e7 == 0 {
		goto aa
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	if e8 == 0 {
		goto aa
	}
	i0 = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, k, o)
	a = m.M
	ad = i0
	goto f
cZ:
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if iY&1 == 0 {
		goto aS
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if e6 < 1073741824 {
		cq = e6
		goto W
	}
	goto X
cR:
	jp = *(*int32)(unsafe.Add(a, uint32(T)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	aW = jp - jq
	goto aO
aT:
	if 0 <= cz {
		aX = cz
		goto q
	}
	au = cr
	av = f
	aw = e
	aF = T
	goto e
aN:
	jn = m.Env.PyObject_RichCompare(m, T, C, int32(4))
	a = m.M
	jo = Fn8328(m, jn)
	a = m.M
	cz = jo
	goto aT
cO:
	jl = m.G29
	if fh != jl {
		goto aN
	}
	jm = Fn8426(m, T, C)
	a = m.M
	cz = jm
	goto aT
cP:
	fi = 3
	cu = aU & fi
	fj = ct & fi
	if !(uint32(cu) <= uint32(fj)) {
		bt = -1
		goto Y
	}
	if !(uint32(fj) <= uint32(cu)) {
		bt = 1
		goto Y
	}
	fk = 3
	fl = int32(uint32(aU) >> (uint(fk) % 32))
	fm = (fl - int32(uint32(ct)>>(uint(fk)%32))) * (1 - cu)
	if fm != 0 {
		bt = fm
		goto Y
	}
	aV = fl
	goto cQ
cT:
	fq = 0 - aW
	goto cU
cV:
	fu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fu {
		aY = C
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fu + 1
	aY = C
	goto aQ
t:
	au = 604
	av = U
	aw = e
	aF = bx
	goto e
ce:
	fE = 0
	fF = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if fF < fE {
		bx = fE
		goto t
	}
	fG = fF
	goto cf
ac:
	bx = 0
	goto t
Q:
	ga = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ga {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ga + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	ab = k
	goto cz
cg:
	fH = 0
	fI = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if fI < fH {
		bx = fH
		goto t
	}
	fJ = fI
	goto ch
ci:
	cC = m.Env.PyNumber_Long(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cC
	if cC == 0 {
		goto ac
	}
	W = cC
	goto ck
co:
	jG = *(*int32)(unsafe.Add(a, uint32(W)+12))
	jH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a1 = jG - jH
	goto aE
aU:
	fT = 0
	if cK < fT {
		bx = fT
		goto t
	}
	as = cK
	goto d
aD:
	jE = m.Env.PyObject_RichCompare(m, W, k, int32(0))
	a = m.M
	jF = Fn8328(m, jE)
	a = m.M
	cK = jF
	goto aU
cl:
	jC = m.G29
	if fL != jC {
		goto aD
	}
	jD = Fn8402(m, W, k)
	a = m.M
	cK = jD
	goto aU
cm:
	fM = 3
	cF = aZ & fM
	fN = cE & fM
	if !(uint32(cF) <= uint32(fN)) {
		as = 1
		goto d
	}
	if !(uint32(fN) <= uint32(cF)) {
		as = 0
		goto d
	}
	fO = 3
	fP = int32(uint32(aZ) >> (uint(fO) % 32))
	fQ = (fP - int32(uint32(cE)>>(uint(fO)%32))) * (1 - cF)
	if fQ != 0 {
		fV = fQ
		goto cs
	}
	a0 = fP
	goto cn
cq:
	fU = 0 - a1
	goto cr
h:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = at
	if at == 0 {
		goto ac
	}
	bv = a2
	cM = at
	goto cy
c1:
	f5 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if f3 != 0 {
		goto c2
	}
	f6 = f5
c3:
	jW = m.Env.PyLong_FromLong(m, f6+1)
	a = m.M
	a2 = aa
	at = jW
	goto h
c4:
	jT = m.G29
	if f0 != jT {
		goto c5
	}
	kf = *(*float64)(unsafe.Add(a, uint32(ae)+8))
	jU = m.Env.PyFloat_FromDouble(m, base.F64_add(kf, float64(1)))
	a = m.M
	a2 = ae
	at = jU
	goto h
ct:
	ae = m.Env.PyNumber_Long(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ae
	if ae == 0 {
		goto ac
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	jM = m.G28
	jN = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[283])))
	if f0 != jM {
		goto c4
	}
	aa = ae
	aE = f1
	goto cv
cw:
	f3 = cL & 2
	f4 = int32(uint32(cL) >> 3)
	if f4 == 1 {
		goto c1
	}
	if f4 != 2 {
		goto c6
	}
	kc = int64(*(*uint32)(unsafe.Add(a, uint32(aa)+16)))
	kd = int64(*(*uint32)(unsafe.Add(a, uint32(aa)+12)))
	ha = kc<<30 | kd
	if f3 != 0 {
		goto c7
	}
	hb = ha
c8:
	jO = m.Env.PyLong_FromLongLong(m, hb+1)
	a = m.M
	a2 = aa
	at = jO
	goto h
c6:
	jP = m.G28
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+48))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.T0[jR].(func(*base.Module, int32, int32) int32)(m, aa, aE)
	a = m.M
	a2 = aa
	at = jS
	goto h
c7:
	hb = 0 - ha
	goto c8
c5:
	jV = m.Env.PyNumber_Add(m, ae, f1)
	a = m.M
	a2 = ae
	at = jV
	goto h
c2:
	f6 = 0 - f5
	goto c3
aH:
	au = 605
	av = U
	aw = ab
	aF = gd
	goto e
aI:
	jY = m.Env.PyList_Append(m, d, X)
	a = m.M
	if jY == -1 {
		goto aH
	}
	goto cD
a3:
	j6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	bE = aG
	cP = j6
	bF = 0
	bG = ag
	bH = aH
	bI = aI
	cQ = ax
	bJ = aJ
	bK = aK
	goto ah
}
func Fn10268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fQ, b, bp, fR, aV, aW, bq, aX, br, aY, fS, fT, bs, fU, bt, fV int32
	var bu, aZ, fW, ak, fX, fY, fZ, al, bv, bw, am, bx, a0, a1, by, f0 int32
	var bz, f1, bA, w, c, V, bB, f2, f3, bC, f4, bD, f5, G, f6, bE int32
	var bF, bG, f7, f8, f9, an, bH, bI, bJ, ga, H, gb, gc, bK, gd, bL int32
	var ge, v, gf, bM, gg, bN, gh, gi, q, gj, bO, bP, x, gk, bQ, bR int32
	var bS, e, gl, bT, bU, y, bV, bW, bX, ao, gm, z, bY, gn, ap, a2 int32
	var bZ, b0, b1, b2, W, I, b3, b4, b5, X, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, Y, gp, a3, A, gq, cf, a4, cg, a5, ch, gr, aq, i int32
	var j, ci, a6, gs, gt, Z, cj, ck, cl, cm, gu, cn, gv, co, gw, gx int32
	var d, gy, cp, gz, cq, gA, gB, f, cr, gC, gD, J, a7, cs, ct, cu int32
	var gE, gF, gG, gH, gI, gJ, gK, gL, cv, cw, gM, B, gN, gO, a8, cx int32
	var cy, gP, gQ, K, cz, cA, cB, gR, cC, gS, cD, gT, gU, cE, gV, cF int32
	var cG, cH, gW, gX, L, a9, cI, cJ, cK, gY, gZ, g0, g1, g2, g3, g4 int32
	var g5, cL, cM, g6, C, aa, g7, cN, g8, cO, g9, ha, D, cP, cQ, cR int32
	var cS, cT, ar, cU, hb, hc, ab, cV, cW, cX, cY, hd, he, ac, cZ, c0 int32
	var c1, c2, c3, c4, hf, c5, hg, c6, hh, hi, h, c7, hj, hk, c8, ba int32
	var hl, c9, da, hm, hn, ho, hp, hq, hr, hs, ht, db, dc, hu, k, dd int32
	var de, df, hv, dg, hw, dh, hx, hy, di, dj, dk, dl, dm, hz, hA, ad int32
	var dn, do, dp, dq, dr, as, ds, dt, du, dv, dw, dx, dy, hB, dz, hC int32
	var dA, hD, hE, hF, dB, hG, hH, hI, hJ, N, dC, dD, dE, dF, bb, hK int32
	var ae, dG, O, at, dH, dI, dJ, au, dK, dL, dM, av, dN, dO, dP, r int32
	var bc, hL, dQ, dR, dS, bd, dT, af, dU, be, dV, bf, s, t, hM, dW int32
	var hN, dX, hO, hP, g, bg, dY, hQ, hR, dZ, bh, hS, d0, d1, hT, hU int32
	var hV, hW, hX, hY, hZ, h0, d2, d3, h1, l, d4, d5, d6, h2, d7, h3 int32
	var d8, h4, h5, d9, ea, eb, ec, ed, bi, h6, h7, ag, ee, ef, eg, eh int32
	var ei, aw, ej, ek, el, em, en, eo, ep, P, ax, ay, h8, h9, az, eq int32
	var er, es, et, eu, ev, bj, aA, aB, ew, aC, ex, ey, ez, eA, eB, eC int32
	var aD, eD, eE, eF, aE, eG, eH, eI, aF, eJ, eK, bk, bl, ah, bm, eL int32
	var eM, u, aG, eN, eO, n, E, aH, eP, eQ, eR, Q, R, S, T, ia int32
	var eS, ib, ic, id, eT, ie, ig, ih, ii, p, eU, eV, eW, eX, ij, ik int32
	var il, im, in, bn, eY, eZ, io, bo, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, aI, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, aJ, fk, fl int32
	var fm, fn, fo, fp, o, aK, fq, fr, ai, fs, ft, fu, aL, fv, fw, aM int32
	var fx, fy, fz, aN, aO, aP, aQ, aR, aS, fA, fB, F, U, fC, fD, aT int32
	var fE, fF, aU, fG, fH, aj int32
	var ip, iq, ir, fI, fJ, is, it, fK, fL, iu, iv, fM, fN, iw, ix, fO int64
	var fP int64
	var iy, iz, iA, iB float64
	_, _, _, _ = fZ, f6, f9, h9
	fQ = m.G0
	b = fQ - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bp = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fR
	ip = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ip
	if l3 == 0 {
		goto ac
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto o
	}
	if aV == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 9445
	f6 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aY
	}
	bE = G + 5130
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bE
	if l2 < 1 {
		goto a0
	}
	bF = 2
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bF
	if l2 < 1 {
		goto a2
	}
	bG = G + 21920
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	f7 = m.G12
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_Format(m, f8, G+104287, b)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	bJ = m.G1
	Fn10080(m, bJ+9402, 714, bJ+2360)
	a = m.M
	aj = 0
j:
	m.G0 = b + 112
	return aj
k:
	fC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fC {
		goto af
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fD
	if fD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
af:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aT == 0 {
		goto q
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fE {
		goto q
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fF
	if fF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aU == 0 {
		aj = F
		goto j
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fG {
		aj = F
		goto j
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fH
	if fH != 0 {
		aj = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aj = F
	goto j
ag:
	fA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fA {
		F = aQ
		U = aR
		goto k
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fB
	if fB != 0 {
		F = aQ
		U = aR
		goto k
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	F = aQ
	U = aR
	goto k
r:
	if aP == 0 {
		F = aN
		U = aO
		goto k
	}
	aQ = aN
	aR = aO
	aS = aP
	goto ag
ah:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aL == 0 {
		goto s
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fv {
		goto s
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fw
	if fw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
s:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aM == 0 {
		goto t
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fx {
		goto t
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fy
	if fy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
t:
	fz = m.G1
	Fn10080(m, fz+9402, fu, fz+2360)
	a = m.M
	aN = 0
	aO = fs
	aP = ft
	goto r
l:
	gf = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[286])))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if bN == 0 {
		goto a4
	}
	gh = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, c, bM)
	a = m.M
	q = gh
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	if q != 0 {
		goto a6
	}
	ai = 0
m:
	fs = v
	ft = ai
	fu = 725
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	gb = m.G5
	if H != 0 {
		goto a7
	}
	fs = gb
	ft = 0
	fu = 724
	goto ah
a8:
	ga = m.Env.PyObject_GetAttr(m, c, bC)
	a = m.M
	H = ga
	goto ai
n:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bB {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bB + 1
a9:
	f2 = m.G5
	if w != f2 {
		v = w
		goto l
	}
	f3 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[287])))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if bD == 0 {
		goto a8
	}
	f5 = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	H = f5
	goto ai
ac:
	switch l2 + -1 {
	case 0:
		a0 = 0
		goto aj
	case 1:
		goto ba
	default:
		goto aX
	}
o:
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bv {
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bw
	if bw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto i
ad:
	aY = 0
	fS = m.G1
	fT = Fn10172(m, l3, l1+l2<<2, b+72, aY, b+64, l2, aV, fS+9445, aY)
	a = m.M
	if fT < aY {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bs != 0 {
		aZ = bs
		goto bb
	}
	fU = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < bt {
		goto bc
	}
	fV = m.G5
	*(*int32)(unsafe.Add(a, uint32(fV))) = bt + 1
bc:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	aZ = bu
bb:
	if l2 != 0 {
		w = aZ
		goto n
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fW != 0 {
		w = aZ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 9445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak + 104833
	fX = m.G12
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_Format(m, fY, ak+104287, b+32)
	a = m.M
	goto o
ae:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < br {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = br + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	goto ad
aW:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bq {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bq + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	goto ae
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < by {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = by + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	if a0 != 0 {
		w = a0
		goto n
	}
	f0 = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < bz {
		goto bg
	}
	f1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f1))) = bz + 1
bg:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	w = bA
	goto n
ba:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bx {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bx + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	a0 = am
	goto aj
aY:
	bE = G + 5883
	goto aZ
a0:
	bF = 1
	goto a1
a2:
	bG = G + 104833
	goto a3
a7:
	gc = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < bK {
		v = H
		goto l
	}
	gd = m.G5
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = bL
	if bL != 0 {
		v = H
		goto l
	}
	ge = m.G5
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
	v = H
	goto l
a4:
	gi = m.Env.PyObject_GetAttr(m, c, bM)
	a = m.M
	q = gi
	goto a5
a6:
	gj = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[288])))
	x = m.Env.X_PyType_Lookup(m, bO, bP)
	a = m.M
	if x == 0 {
		goto bi
	}
	gk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(gk)+136))
	if bQ != 0 {
		goto bj
	}
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bR {
		e = x
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bR + 1
	e = x
ak:
	gl = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[289])))
	y = m.Env.X_PyType_Lookup(m, bT, bU)
	a = m.M
	if y == 0 {
		goto bk
	}
	bV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+136))
	if bW != 0 {
		goto bl
	}
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bX + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	z = y
	bY = bV
bn:
	gn = m.G21
	if bY == gn {
		goto bo
	}
	W = z
	I = 0
	b3 = b + 76
	b4 = -2147483648
bp:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	X = Fn10092(m, W, b3, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	if I == b5 {
		goto u
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b6 {
		goto u
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b7
	if b7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	b8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b8 {
		goto al
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b9
	if b9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	if X == ca {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cb {
		goto am
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cc
	if cc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
am:
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cd {
		goto an
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ce
	if ce != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	a3 = gp
bq:
	A = *(*int32)(unsafe.Add(a, uint32(a3)))
	if A == 0 {
		goto br
	}
	gq = m.G5
	if A != gq {
		goto bs
	}
br:
	cf = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if cf != 0 {
		a3 = cf
		goto bq
	}
	a4 = 0
	aq = a4
	i = a4
	j = a4
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
bu:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a6
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Z = m.Env.PyObject_VectorcallMethod(m, gt, b+72, int32(-2147483647), a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto ao
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	if ck != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if Z != 0 {
		goto bv
	}
	n = a6
	E = 726
b:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aH == 0 {
		goto w
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eP {
		goto w
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eQ
	if eQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
w:
	eR = m.G1
	Fn10080(m, eR+9402, E, eR+2360)
	a = m.M
	Fn10081(m, Y, b+108, b+104, b+100)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	T = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if T == 0 {
		goto x
	}
	ia = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(ia)+64))
	if eS != 0 {
		goto bw
	}
	ib = m.Env.PyObject_Call(m, e, T, int32(0))
	a = m.M
	p = ib
ap:
	eU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eU {
		goto aq
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eV
	if eV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	eW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eW {
		goto ar
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eX
	if eX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ar:
	if p == 0 {
		goto x
	}
	ij = m.G9
	if p == ij {
		goto as
	}
	ik = m.G10
	if p == ik {
		goto as
	}
	il = m.G5
	if p != il {
		goto bx
	}
as:
	im = m.G9
	bn = base.B2i32(p == im)
by:
	eY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eY {
		goto at
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eZ
	if eZ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
at:
	if bn < 0 {
		goto x
	}
	if bn != 0 {
		goto bz
	}
	io = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10170(m, io, Q, R, S)
	a = m.M
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
x:
	fj = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = aq
	if aJ == 0 {
		goto y
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fk {
		goto y
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fl
	if fl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
y:
	if i == 0 {
		goto z
	}
	fm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fm {
		goto z
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fn
	if fn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if j == 0 {
		o = n
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fo {
		o = n
		goto a
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fp
	if fp != 0 {
		o = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = n
a:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aK == 0 {
		ai = o
		goto m
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fq {
		ai = o
		goto m
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fr
	if fr != 0 {
		ai = o
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ai = o
	goto m
c:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aG == 0 {
		n = d
		E = u
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eN {
		n = d
		E = u
		goto b
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eO
	if eO != 0 {
		n = d
		E = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	n = d
	E = u
	goto b
A:
	eL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eL {
		goto au
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eM
	if eM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
au:
	u = bm
	goto c
av:
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		goto aw
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cA
	if cA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cB
	gR = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[291])))
	gS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(gS)+76))
	if cD == cB {
		goto bA
	}
	gT = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, c, cC, K)
	a = m.M
	cE = gT
bB:
	if -1 < cE {
		goto bC
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bk = gV
	bl = 728
bD:
	if bk == 0 {
		u = bl
		goto c
	}
	ah = bk
	bm = bl
	goto A
ax:
	o = 0
	goto a
bi:
	gP = m.G4
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	m.Env.PyErr_SetObject(m, gQ, bP)
	a = m.M
	goto ax
bj:
	bS = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, x, q, bO)
	a = m.M
	if bS == 0 {
		goto ax
	}
	e = bS
	goto ak
v:
	a8 = 0
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		o = a8
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	if cy != 0 {
		o = a8
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = a8
	goto a
bk:
	gN = m.G4
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	m.Env.PyErr_SetObject(m, gO, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto v
bl:
	ao = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, y, q, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	if ao == 0 {
		goto v
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	z = ao
	bY = gm
	goto bn
bo:
	ap = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bZ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bZ + 1
bE:
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = b0 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	b1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b1 {
		goto ay
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b2
	if b2 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ay:
	W = ap
	I = a2
	b3 = b + 72
	b4 = 1
	goto bp
bs:
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cg {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cg + 1
bG:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ch {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ch + 1
bH:
	gr = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	aq = A
	i = a5
	j = gr
	goto bt
bv:
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		goto az
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cm
	if cm != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
az:
	gu = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[291])))
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if co == 0 {
		goto bI
	}
	gw = m.T0[co].(func(*base.Module, int32, int32) int32)(m, c, cn)
	a = m.M
	d = gw
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if d != 0 {
		goto bK
	}
	u = 727
	goto c
bI:
	gx = m.Env.PyObject_GetAttr(m, c, cn)
	a = m.M
	d = gx
	goto bJ
bK:
	gy = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[291])))
	gz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if cq == 0 {
		goto bL
	}
	gA = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, c, cp)
	a = m.M
	f = gA
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	if f != 0 {
		goto bN
	}
	u = 728
	goto c
bL:
	gB = m.Env.PyObject_GetAttr(m, c, cp)
	a = m.M
	f = gB
	goto bM
bN:
	cr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gC = m.G28
	gD = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[292])))
	if cr != gC {
		goto bO
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a7&1 == 0 {
		goto bP
	}
	cs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cs {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cs + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	K = J
	goto av
d:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	if B != 0 {
		K = B
		goto av
	}
	ah = f
	bm = 728
	goto A
bR:
	cv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ct != 0 {
		goto bS
	}
	cw = cv
bT:
	gM = m.Env.PyLong_FromLong(m, cw+1)
	a = m.M
	B = gM
	goto d
bO:
	gJ = m.G29
	if cr != gJ {
		goto bU
	}
	iy = *(*float64)(unsafe.Add(a, uint32(f)+8))
	gK = m.Env.PyFloat_FromDouble(m, base.F64_add(iy, float64(1)))
	a = m.M
	B = gK
	goto d
bP:
	ct = a7 & 2
	cu = int32(uint32(a7) >> 3)
	if cu == 1 {
		goto bR
	}
	if cu != 2 {
		goto bV
	}
	iq = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	ir = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	fI = iq<<30 | ir
	if ct != 0 {
		goto bW
	}
	fJ = fI
bX:
	gE = m.Env.PyLong_FromLongLong(m, fJ+1)
	a = m.M
	B = gE
	goto d
bV:
	gF = m.G28
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+48))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	B = gI
	goto d
bW:
	fJ = 0 - fI
	goto bX
bU:
	gL = m.Env.PyNumber_InPlaceAdd(m, f, J)
	a = m.M
	B = gL
	goto d
bS:
	cw = 0 - cv
	goto bT
bA:
	gU = m.Env.PyObject_SetAttr(m, c, cC, K)
	a = m.M
	cE = gU
	goto bB
bC:
	cF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cF {
		goto aA
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cG
	if cG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aA:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gW = m.G28
	gX = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[292])))
	if cH != gW {
		goto bY
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a9&1 == 0 {
		goto bZ
	}
	cI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cI {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cI + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	aa = L
b1:
	g7 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[293])))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if cO == 0 {
		goto b2
	}
	g9 = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, c, cN)
	a = m.M
	D = g9
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	if D != 0 {
		goto b4
	}
	ae = 0
	dG = 730
b5:
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	if ae == at {
		goto B
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dH {
		goto B
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dI
	if dI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
B:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dJ
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au == dJ {
		goto C
	}
	dK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dK {
		goto C
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dL
	if dL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
C:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dM
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == dM {
		goto D
	}
	dN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dN {
		goto D
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dO
	if dO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
D:
	dP = *(*int32)(unsafe.Add(a, uint32(O)+92))
	r = *(*int32)(unsafe.Add(a, uint32(dP)))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(dP))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	if r == bc {
		goto b6
	}
	hL = m.G5
	if r != hL {
		goto b7
	}
b6:
	dQ = 0
	if r == dQ {
		goto E
	}
	dR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dR {
		goto E
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dS
	if dS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	dV = 0
	bf = dQ
	s = dV
	t = dV
b8:
	Fn10081(m, O, b+96, b+92, b+88)
	a = m.M
	hM = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[291])))
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if dX == 0 {
		goto b9
	}
	hO = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, c, dW)
	a = m.M
	g = hO
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	bg = 738
	if g != 0 {
		goto cb
	}
	aA = 0
	aB = bg
F:
	ew = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = bf
	if aC == 0 {
		goto G
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ex {
		goto G
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ey
	if ey != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
G:
	if s == 0 {
		goto H
	}
	ez = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ez {
		goto H
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eA
	if eA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if t == 0 {
		goto I
	}
	eB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eB {
		goto I
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eC
	if eC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aD == 0 {
		goto J
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eD {
		goto J
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eE
	if eE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
J:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eF
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aE == eF {
		goto K
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eG {
		goto K
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eH
	if eH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
K:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eI
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aF == eI {
		goto L
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eJ {
		goto L
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eK
	if eK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bk = aA
	bl = aB
	goto bD
M:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ae = hK
	dG = bb
	goto b5
aB:
	bb = 730
	goto M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	if C == 0 {
		goto aB
	}
	aa = C
	goto b1
cc:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cJ != 0 {
		goto cd
	}
	cM = cL
ce:
	g6 = m.Env.PyLong_FromLong(m, cM+1)
	a = m.M
	C = g6
	goto e
bY:
	g3 = m.G29
	if cH != g3 {
		goto cf
	}
	iz = *(*float64)(unsafe.Add(a, uint32(d)+8))
	g4 = m.Env.PyFloat_FromDouble(m, base.F64_add(iz, float64(1)))
	a = m.M
	C = g4
	goto e
bZ:
	cJ = a9 & 2
	cK = int32(uint32(a9) >> 3)
	if cK == 1 {
		goto cc
	}
	if cK != 2 {
		goto cg
	}
	is = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	it = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	fK = is<<30 | it
	if cJ != 0 {
		goto ch
	}
	fL = fK
ci:
	gY = m.Env.PyLong_FromLongLong(m, fL+1)
	a = m.M
	C = gY
	goto e
cg:
	gZ = m.G28
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+48))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, d, L)
	a = m.M
	C = g2
	goto e
ch:
	fL = 0 - fK
	goto ci
cf:
	g5 = m.Env.PyNumber_Add(m, d, L)
	a = m.M
	C = g5
	goto e
cd:
	cM = 0 - cL
	goto ce
b2:
	ha = m.Env.PyObject_GetAttr(m, c, cN)
	a = m.M
	D = ha
	goto b3
b4:
	cP = Fn10198(m, aa, D)
	a = m.M
	if cP < 0 {
		goto aB
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		goto aC
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR
	if cR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aC:
	cS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cS {
		goto aD
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cT
	if cT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if cP == 0 {
		goto cj
	}
	if 1073741823 < ar {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
ck:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cU
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, hc, b+72, int32(-2147483647), cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cV {
		goto aE
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cW
	if cW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ab != 0 {
		goto cl
	}
	bb = 732
	goto M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c4 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c4 + 1
cm:
	hf = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[291])))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	if c6 == 0 {
		goto cn
	}
	hh = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, c, c5)
	a = m.M
	h = hh
co:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	if h != 0 {
		goto cp
	}
	n = d
	E = 738
	goto b
aF:
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto f
cj:
	if 1073741823 < ar {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ac = m.Env.PyObject_VectorcallMethod(m, he, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		goto aG
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ac != 0 {
		goto cr
	}
	bb = 735
	goto M
cl:
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cX {
		goto f
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cY
	if cY == 0 {
		c3 = ab
		goto aF
	}
	goto f
cr:
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c1 {
		goto f
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c2
	if c2 != 0 {
		goto f
	}
	c3 = ac
	goto aF
cn:
	hi = m.Env.PyObject_GetAttr(m, c, c5)
	a = m.M
	h = hi
	goto co
cp:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hj = m.G28
	hk = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[292])))
	if c7 != hj {
		goto cs
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ba&1 == 0 {
		goto ct
	}
	hl = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	k = hl
g:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	if k != 0 {
		goto cu
	}
	u = 738
	goto c
cv:
	db = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if c9 != 0 {
		goto cw
	}
	dc = db
cx:
	hu = m.Env.PyLong_FromLong(m, dc+-1)
	a = m.M
	k = hu
	goto g
cs:
	hr = m.G29
	if c7 != hr {
		goto cy
	}
	iA = *(*float64)(unsafe.Add(a, uint32(h)+8))
	hs = m.Env.PyFloat_FromDouble(m, base.F64_add(iA, float64(-1)))
	a = m.M
	k = hs
	goto g
ct:
	c9 = ba & 2
	da = int32(uint32(ba) >> 3)
	if da == 1 {
		goto cv
	}
	if da != 2 {
		goto cz
	}
	iu = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	iv = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	fM = iu<<30 | iv
	if c9 != 0 {
		goto cA
	}
	fN = fM
cB:
	hm = m.Env.PyLong_FromLongLong(m, fN+-1)
	a = m.M
	k = hm
	goto g
cz:
	hn = m.G28
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+48))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+4))
	hq = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, h, c8)
	a = m.M
	k = hq
	goto g
cA:
	fN = 0 - fM
	goto cB
cy:
	ht = m.Env.PyNumber_InPlaceSubtract(m, h, c8)
	a = m.M
	k = ht
	goto g
cw:
	dc = 0 - db
	goto cx
cu:
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dd {
		goto aH
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = de
	if de != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aH:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = df
	hv = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[291])))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(hw)+76))
	if dh == df {
		goto cC
	}
	hx = m.T0[dh].(func(*base.Module, int32, int32, int32) int32)(m, c, dg, k)
	a = m.M
	di = hx
cD:
	if 0 <= di {
		goto cE
	}
	ah = k
	bm = 738
	goto A
cC:
	hy = m.Env.PyObject_SetAttr(m, c, dg, k)
	a = m.M
	di = hy
	goto cD
cE:
	dj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dj {
		goto aI
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dk
	if dk != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dl {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dl + 1
cF:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dm
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ad = m.Env.PyObject_VectorcallMethod(m, hA, b+72, int32(-2147483647), dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		goto aJ
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = do
	if do != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ad == 0 {
		n = d
		E = 740
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dp {
		goto aK
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dq
	if dq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	dr = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	as = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aq
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	if as == ds {
		goto N
	}
	dt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dt {
		goto N
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = du
	if du != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
N:
	if i == 0 {
		goto O
	}
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dv {
		goto O
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dw
	if dw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	if j == 0 {
		goto P
	}
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dx {
		goto P
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dy
	if dy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	hB = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[297])))
	hC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(hC)+64))
	if dA != 0 {
		goto cG
	}
	hD = m.Env.PyObject_Call(m, e, dz, int32(0))
	a = m.M
	N = hD
aL:
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dC {
		goto aM
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dD
	if dD != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	if N == 0 {
		o = d
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dE {
		goto aN
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dF
	if dF != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aN:
	aQ = d
	aR = v
	aS = d
	goto ag
cG:
	hE = m.G1
	hF = m.Env.Py_EnterRecursiveCall(m, hE+11065)
	a = m.M
	if hF != 0 {
		goto aO
	}
	dB = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, e, dz, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dB != 0 {
		N = dB
		goto aL
	}
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG != 0 {
		goto aO
	}
	hH = m.G1
	hI = m.G19
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	m.Env.PyErr_SetString(m, hJ, hH+43629)
	a = m.M
aO:
	N = 0
	goto aL
b7:
	bd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dT {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dT + 1
cH:
	af = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if af != 0 {
		goto cI
	}
	be = 0
aP:
	bf = r
	s = bd
	t = be
	goto b8
cI:
	dU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dU {
		be = af
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dU + 1
	be = af
	goto aP
b9:
	hP = m.Env.PyObject_GetAttr(m, c, dW)
	a = m.M
	g = hP
	goto ca
cb:
	dY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hQ = m.G28
	hR = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[292])))
	if dY != hQ {
		goto cJ
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bh&1 == 0 {
		goto cK
	}
	hS = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	l = hS
h:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	if l == 0 {
		aA = g
		aB = bg
		goto F
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d4 {
		goto aQ
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d5
	if d5 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aQ:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d6
	h2 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[291])))
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(h3)+76))
	if d8 == d6 {
		goto cL
	}
	h4 = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, c, d7, l)
	a = m.M
	d9 = h4
cM:
	ea = 0
	if d9 < ea {
		aA = ea
		aB = bg
		goto F
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		goto aR
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	ed = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ed {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ed + 1
cN:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bi
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ag = m.Env.PyObject_VectorcallMethod(m, h7, b+72, int32(-2147483647), bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	ee = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ee {
		goto aS
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ef
	if ef != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if ag != 0 {
		goto cO
	}
	aA = bi
	aB = 740
	goto F
cP:
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d0 != 0 {
		goto cQ
	}
	d3 = d2
cR:
	h1 = m.Env.PyLong_FromLong(m, d3+-1)
	a = m.M
	l = h1
	goto h
cJ:
	hY = m.G29
	if dY != hY {
		goto cS
	}
	iB = *(*float64)(unsafe.Add(a, uint32(g)+8))
	hZ = m.Env.PyFloat_FromDouble(m, base.F64_add(iB, float64(-1)))
	a = m.M
	l = hZ
	goto h
cK:
	d0 = bh & 2
	d1 = int32(uint32(bh) >> 3)
	if d1 == 1 {
		goto cP
	}
	if d1 != 2 {
		goto cT
	}
	iw = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	ix = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	fO = iw<<30 | ix
	if d0 != 0 {
		goto cU
	}
	fP = fO
cV:
	hT = m.Env.PyLong_FromLongLong(m, fP+-1)
	a = m.M
	l = hT
	goto h
cT:
	hU = m.G28
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+48))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+4))
	hX = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, g, dZ)
	a = m.M
	l = hX
	goto h
cU:
	fP = 0 - fO
	goto cV
cS:
	h0 = m.Env.PyNumber_InPlaceSubtract(m, g, dZ)
	a = m.M
	l = h0
	goto h
cQ:
	d3 = 0 - d2
	goto cR
cL:
	h5 = m.Env.PyObject_SetAttr(m, c, d7, l)
	a = m.M
	d9 = h5
	goto cM
cO:
	eg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eg {
		goto aT
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eh
	if eh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aT:
	ei = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bf
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ej
	if aw == ej {
		goto Q
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ek {
		goto Q
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = el
	if el != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Q:
	if s == 0 {
		goto R
	}
	em = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < em {
		goto R
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = en
	if en != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	if t == 0 {
		goto S
	}
	eo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eo {
		goto S
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ep
	if ep != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ay == 0 {
		goto aU
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if h8 == P {
		goto aU
	}
	h9 = m.Env.PyException_SetTraceback(m, ay, P)
	a = m.M
aU:
	az = *(*int32)(unsafe.Add(a, uint32(O)+88))
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = ay
	if az == 0 {
		goto T
	}
	eq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eq {
		goto T
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = er
	if er != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
T:
	if ax == 0 {
		goto U
	}
	es = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < es {
		goto U
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = et
	if et != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
U:
	if P == 0 {
		goto V
	}
	eu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eu {
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ev
	if ev != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
V:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	u = dG
	goto c
bw:
	ic = m.G1
	id = m.Env.Py_EnterRecursiveCall(m, ic+11065)
	a = m.M
	if id != 0 {
		goto aV
	}
	eT = m.T0[eS].(func(*base.Module, int32, int32, int32) int32)(m, e, T, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eT != 0 {
		p = eT
		goto ap
	}
	ie = m.Env.PyErr_Occurred(m)
	a = m.M
	if ie != 0 {
		goto aV
	}
	ig = m.G1
	ih = m.G19
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	m.Env.PyErr_SetString(m, ii, ig+43629)
	a = m.M
aV:
	p = 0
	goto ap
bx:
	in = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bn = in
	goto by
bz:
	if Q == 0 {
		goto W
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e0 {
		goto W
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e1
	if e1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
W:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e2
	if R == e2 {
		goto X
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e3 {
		goto X
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e4
	if e4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e5
	if S == e5 {
		goto Y
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e6 {
		goto Y
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e7
	if e7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Y:
	e8 = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = aq
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e9
	if aI == e9 {
		goto Z
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fa {
		goto Z
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fb
	if fb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Z:
	if i == 0 {
		goto aa
	}
	fc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fc {
		goto aa
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fd
	if fd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	if j == 0 {
		goto ab
	}
	fe = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fe {
		goto ab
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ff
	if ff != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	fg = m.G5
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	if !(fh <= 1073741823) {
		aN = fg
		aO = v
		aP = n
		goto r
	}
	fi = m.G5
	*(*int32)(unsafe.Add(a, uint32(fi))) = fh + 1
	aN = fi
	aO = v
	aP = n
	goto r
}
func Fn12002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, gF, b, cu, a5, cv, bD, cw, bE, cx, bF, cy, gG, gH, bG, cz int32
	var bH, cA, bI, cB, a6, gI, gJ, gK, gL, gM, cC, cD, bJ, bK, gN, bL int32
	var bM, al, am, gO, gP, gQ, gR, cE, an, cF, bN, C, gS, gT, av, D int32
	var O, gU, gV, e, G, cG, cH, gW, gX, f, H, gY, gZ, j, K, cI int32
	var cJ, g0, bO, g1, aw, cK, cL, g2, g3, g4, cM, L, g5, cN, g6, cO int32
	var g7, g8, B, bP, a7, cP, cQ, cR, g9, ha, cS, ao, cT, bQ, cU, cV int32
	var cW, cX, bR, k, cY, cZ, bS, hb, c0, hc, c1, hd, he, E, c2, c3 int32
	var hf, hg, c, c4, bT, c5, c6, c7, c8, hh, hi, c9, l, da, db, ap int32
	var ax, hj, bU, U, hk, dc, bV, dd, bW, de, hl, V, I, J, hm, df int32
	var hn, dg, ho, hp, n, hq, hr, hs, ht, dh, di, dj, dk, bX, hu, dl int32
	var a8, bY, hv, hw, hx, dm, dn, hy, hz, ay, do, dp, dq, hA, hB, aq int32
	var dr, ds, dt, hC, hD, du, o, dv, dw, dx, hE, dy, hF, dz, hG, hH int32
	var i, dA, a9, dB, dC, hI, hJ, dD, hK, hL, hM, W, dE, hN, hO, dF int32
	var hP, hQ, hR, X, hS, hT, bZ, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, b0, dY, dZ, b1, b2, b3, d0 int32
	var d1, ar, b4, d2, hU, Y, P, hV, d3, hW, hX, hY, hZ, h0, b5, d4 int32
	var b6, d5, h1, d6, b7, d7, h2, h3, b8, d8, p, d9, ea, h4, h5, eb int32
	var Z, ec, ed, h6, h7, d, ee, az, ef, eg, eh, h8, h9, aA, aB, ei int32
	var ej, b9, ca, ek, el, aa, ba, bb, aC, ia, Q, em, en, cb, cc, ib int32
	var eo, ic, ep, id, ie, as, eq, er, cd, ig, ih, bc, es, et, eu, ev int32
	var bd, ii, ij, R, ik, ew, il, ex, im, in, F, ey, ez, eA, io, ip int32
	var eB, at, eC, ce, eD, eE, eF, cf, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var iq, eO, eP, eQ, cg, ir, be, ab, bf, bg, ac, is, it, iu, iv, eR int32
	var eS, eT, iw, aD, eU, ix, iy, iz, ch, ad, iA, aE, eV, iB, iC, iD int32
	var ci, ae, iE, iF, eW, iG, iH, eX, eY, eZ, e0, e1, aF, e2, e3, e4 int32
	var e5, e6, e7, S, cj, e8, e9, iI, bh, fa, bi, bj, fb, ck, cl, cm int32
	var aG, aH, aI, aJ, aK, fc, aL, fd, aM, aN, bk, fe, ff, fg, fh, fi int32
	var fj, fk, N, cn, iJ, fl, fm, co, fn, aO, fo, cp, fp, fq, aP, aQ int32
	var fr, fs, ft, bl, fu, fv, fw, fx, fy, fz, au, bm, bn, iK, iL, bo int32
	var fA, fB, fC, fD, fE, fF, bp, fG, fH, fI, cq, af, ag, ah, ai, aj int32
	var ak, fJ, bq, fK, fL, fM, fN, aR, fO, fP, T, cr, cs, br, fQ, fR int32
	var fS, fT, fU, fV, bs, g, q, r, s, t, u, h, v, w, x, y int32
	var z, A, bt, fW, fX, fY, fZ, f0, f1, bu, f2, f3, bv, f4, f5, f6 int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, f7, f8, f9, ga, gb int32
	var gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, bw int32
	var gs, gt, bx, gu, gv, by, gw, gx, a3, bz, iM, iN, iO, bA, gy, gz int32
	var bB, gA, gB, bC, gC, gD, gE, a4 int32
	var iP, iQ int64
	_, _, _ = gK, iL, iO
	ct = 0
	gF = m.G0
	b = gF - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cu = m.G1
	iP = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iQ
	if l3 == ct {
		goto ae
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 < 0 {
		goto c
	}
	if a5 == 0 {
		goto ae
	}
	cv = l1 + l2<<2
	switch l2 {
	case 0:
		goto aU
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto aV
	default:
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a6 + 63247
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6 + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6 + 21920
	gI = m.G12
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, a6+104287, b)
	a = m.M
d:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bB == 0 {
		goto l
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gA {
		goto l
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gB
	if gB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
l:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bC == 0 {
		goto m
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gC {
		goto m
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gD
	if gD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
m:
	gE = m.G1
	Fn11626(m, gE+63229, 2328, gE+2932)
	a = m.M
	a4 = 0
e:
	m.G0 = b + 128
	return a4
c:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bA == 0 {
		goto d
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gy {
		goto d
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gz
	if gz != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bz + 63247
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bz + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bz + 21920
	iM = m.G12
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_Format(m, iN, bz+104287, b+32)
	a = m.M
	goto c
aX:
	a3 = am + 2
	goto b
aY:
	a3 = am + 3
	goto b
aZ:
	a3 = l2 + bK
	goto b
f:
	an = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[300])))
	av = Fn11622(m, gT, C, C, C, C)
	a = m.M
	if av != 0 {
		goto a0
	}
	D = 0
	g = D
	q = C
	r = D
	s = D
	t = D
	u = D
	h = D
	v = 2335
	w = D
	x = D
	y = D
	z = D
	A = D
a:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bt == 0 {
		goto n
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fW {
		goto n
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fX
	if fX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	fY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fY {
		goto o
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fZ
	if fZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f0 {
		goto p
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f1
	if f1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bu == 0 {
		goto q
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f2 {
		goto q
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f3
	if f3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
q:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bv == 0 {
		goto r
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f4 {
		goto r
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f5
	if f5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
r:
	f6 = m.G1
	Fn11626(m, f6+63229, v, f6+2932)
	a = m.M
	aS = 0
	aT = q
	aU = r
	aV = s
	aW = t
	aX = u
	aY = w
	aZ = x
	a0 = y
	a1 = z
	a2 = A
a1:
	if aX == 0 {
		goto s
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f7 {
		goto s
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f8
	if f8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	if aV == 0 {
		goto t
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f9 {
		goto t
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ga
	if ga != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
t:
	if aW == 0 {
		goto u
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gb {
		goto u
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gc
	if gc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
u:
	if a2 == 0 {
		goto v
	}
	gd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gd {
		goto v
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ge
	if ge != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
v:
	if aU == 0 {
		goto w
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gf {
		goto w
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gg
	if gg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
w:
	if a1 == 0 {
		goto x
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gh {
		goto x
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gi
	if gi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
x:
	if a0 == 0 {
		goto y
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gj {
		goto y
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gk
	if gk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
y:
	if aT == 0 {
		goto z
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gl {
		goto z
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gm
	if gm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
z:
	if aY == 0 {
		goto A
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gn {
		goto A
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gp
	if gp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
A:
	if aZ == 0 {
		goto B
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gq {
		goto B
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gr
	if gr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bw == 0 {
		goto C
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gs {
		goto C
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gt
	if gt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
C:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bx == 0 {
		goto D
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gu {
		goto D
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gv
	if gv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
D:
	by = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if by == 0 {
		a4 = aS
		goto e
	}
	gw = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gw {
		a4 = aS
		goto e
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gx
	if gx != 0 {
		a4 = aS
		goto e
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	a4 = aS
	goto e
ah:
	cC = 3
	cD = l2 & cC
	if cD == cC {
		bM = l2
		goto a2
	}
	bJ = b + 64 + l2<<2
	bK = 0
a3:
	gN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if gN == 0 {
		goto aZ
	}
	bL = bK + 1
	if cD^bL != 3 {
		bJ = bJ + 4
		bK = bL
		goto a3
	}
	bM = l2 + bL
a2:
	if uint32(l2) < 3 {
		goto f
	}
	al = b + 64 + bM<<2
	am = bM
a4:
	gO = *(*int32)(unsafe.Add(a, uint32(al)))
	if gO == 0 {
		a3 = am
		goto b
	}
	gP = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if gP != 0 {
		goto a5
	}
	a3 = am + 1
	goto b
aU:
	gL = m.G1
	gM = Fn11780(m, l3, cv, b+80, b+64, l2, a5, gL+63247)
	a = m.M
	if gM < 0 {
		goto c
	}
	goto ah
ae:
	if l2 != 3 {
		goto aW
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cz {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cz + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cA {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cA + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cB {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cB + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	goto f
af:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cy {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cy + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	gG = m.G1
	gH = Fn11780(m, l3, cv, b+80, b+64, l2, a5, gG+63247)
	a = m.M
	if gH < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto ah
ag:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cx {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cx + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bE
	goto af
aV:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cw {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cw + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	goto ag
a5:
	gQ = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if gQ == 0 {
		goto aX
	}
	gR = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if gR == 0 {
		goto aY
	}
	cE = am + 4
	if cE != 3 {
		al = al + 16
		am = cE
		goto a4
	}
	goto f
a0:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[301])))
	e = Fn11622(m, gV, O, O, O, O)
	a = m.M
	if e == 0 {
		G = 0
		g = G
		q = O
		r = G
		s = G
		t = G
		u = av
		h = G
		v = 2336
		w = G
		x = G
		y = G
		z = G
		A = G
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cG {
		goto ai
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cH
	if cH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ai:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[302])))
	f = m.Env.PyNumber_Add(m, cF, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	if f == 0 {
		H = 0
		g = H
		q = O
		r = H
		s = H
		t = H
		u = e
		h = H
		v = 2338
		w = H
		x = H
		y = H
		z = H
		A = H
		goto a
	}
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[303])))
	j = m.Env.PyNumber_Add(m, cF, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	if j == 0 {
		K = 0
		g = K
		q = O
		r = K
		s = f
		t = K
		u = e
		h = K
		v = 2339
		w = K
		x = K
		y = K
		z = K
		A = K
		goto a
	}
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cI
	cJ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[304])))
	bO = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[305])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, g0, bO, g1)
	a = m.M
	if aw == cI {
		goto bc
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cK {
		L = aw
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cK + 1
	L = aw
aj:
	g5 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[306])))
	g6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if cO == 0 {
		goto bd
	}
	g7 = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, L, cN)
	a = m.M
	B = g7
be:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	bP = 2340
	if B != 0 {
		goto bf
	}
	a7 = 0
	fQ = L
	fR = a7
	fS = a7
	fT = bP
	fU = a7
	fV = a7
bg:
	bs = 0
	g = fQ
	q = fR
	r = bs
	s = f
	t = j
	u = e
	h = fS
	v = fT
	w = fU
	x = fV
	y = bs
	z = bs
	A = bs
	goto a
E:
	br = 0
	fQ = br
	fR = cr
	fS = br
	fT = cs
	fU = br
	fV = br
	goto bg
ak:
	cr = 0
	cs = 2340
	goto E
bc:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto bh
	}
	g2 = m.G16
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_GivenExceptionMatches(m, cL, g3)
	a = m.M
	if g4 == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cM = Fn11645(m, bO)
	a = m.M
	if cM == 0 {
		goto ak
	}
	L = cM
	goto aj
bd:
	g8 = m.Env.PyObject_GetAttr(m, L, cN)
	a = m.M
	B = g8
	goto be
bf:
	cP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cP {
		goto al
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cQ
	if cQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cR + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	cS = 0
	ao = m.Env.PyObject_VectorcallMethod(m, ha, b+80, int32(-2147483646), cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	cT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cT {
		goto F
	}
	bQ = cT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bQ
	if bQ != 0 {
		cV = bQ
		goto bj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cU {
		goto F
	}
	cV = cU
bj:
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cW
	if cW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cX
	if ao == cX {
		cr = cS
		cs = bP
		goto E
	}
	bR = 0
	k = Fn11817(m, ao, 1, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	if k == bR {
		cr = bR
		cs = bP
		goto E
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cY {
		goto am
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cZ
	if cZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
am:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bS
	hb = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[308])))
	hc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if c1 == bS {
		goto bk
	}
	hd = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, e, c0)
	a = m.M
	E = hd
bl:
	if E == 0 {
		goto an
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c2 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = c2 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	c3 = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	c = m.Env.PyObject_VectorcallMethod(m, hg, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	c4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if c4 < 1073741824 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
G:
	if c == 0 {
		goto an
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c8 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c8 + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	c9 = 0
	l = m.Env.PyObject_VectorcallMethod(m, hi, b+80, int32(-2147483646), c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto ao
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	if db != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	if l != 0 {
		goto bp
	}
	ap = 0
	g = ap
	q = c9
	r = c
	s = f
	t = j
	u = e
	h = ap
	v = 2343
	w = ap
	x = ap
	y = ap
	z = ap
	A = k
	goto a
bk:
	he = m.Env.PyObject_GetAttr(m, e, c0)
	a = m.M
	E = he
	goto bl
an:
	T = 0
	g = T
	q = T
	r = T
	s = f
	t = j
	u = e
	h = T
	v = 2342
	w = T
	x = T
	y = T
	z = T
	A = k
	goto a
bn:
	bT = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bT
	if bT == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c6 = bT
br:
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c7
	if c7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto G
bq:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c5 {
		goto G
	}
	c6 = c5
	goto br
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ax = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	bU = hj
bs:
	U = *(*int32)(unsafe.Add(a, uint32(bU)))
	if U == 0 {
		goto bt
	}
	hk = m.G5
	if U != hk {
		goto bu
	}
bt:
	dc = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if dc != 0 {
		bU = dc
		goto bs
	}
	bV = 0
	V = bV
	I = bV
	J = bV
bv:
	hm = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[312])))
	hn = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(hn)+72))
	if dg == 0 {
		goto bw
	}
	ho = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, bN, df)
	a = m.M
	n = ho
bx:
	if n != 0 {
		goto by
	}
	d1 = 2345
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ar = d1
g:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
	d2 = *(*int32)(unsafe.Add(a, uint32(ax)+88))
	hU = m.G16
	if d2 == b4 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	P = *(*int32)(unsafe.Add(a, uint32(hU)))
	if Y == P {
		goto H
	}
	hV = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(hV)+84))
	if d3&67108864 == 0 {
		goto bA
	}
	hW = Fn11646(m, Y, P)
	a = m.M
	b8 = hW
ap:
	if b8 == 0 {
		goto h
	}
H:
	d8 = m.G1
	Fn11626(m, d8+63229, ar, d8+2932)
	a = m.M
	Fn11627(m, ax, b+120, b+124, b+116)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+124))
	d9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d9 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d9 + 1
bB:
	ea = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[314])))
	eb = 0
	Z = Fn11622(m, h5, b+80, 1, eb, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	ec = 2351
	if Z != 0 {
		goto bC
	}
	ed = 0
	ck = ed
	cl = ec
	cm = ed
aq:
	aG = 0
	aH = ck
	aI = cl
	aJ = cm
i:
	aK = aG
	fc = aH
	aL = 0
	fd = aI
	aM = aJ
bD:
	aN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	if aL == bk {
		goto I
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fe {
		goto I
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ff
	if ff != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
I:
	if aM == 0 {
		goto J
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fg {
		goto J
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fh
	if fh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
J:
	if aK == 0 {
		goto K
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fi {
		goto K
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fj
	if fj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
K:
	fk = *(*int32)(unsafe.Add(a, uint32(aN)+92))
	N = *(*int32)(unsafe.Add(a, uint32(fk)))
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(fk))) = cn
	if N == cn {
		goto bE
	}
	iJ = m.G5
	if N != iJ {
		goto bF
	}
bE:
	if N == 0 {
		goto L
	}
	fl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fl {
		goto L
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fm
	if fm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	fp = 0
	fq = cn
	aP = fp
	aQ = fp
bG:
	Fn11627(m, aN, b+112, b+108, b+104)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fr {
		goto ar
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fs
	if fs != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ar:
	ft = *(*int32)(unsafe.Add(a, uint32(aN)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fq
	if bl == 0 {
		goto M
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fu {
		goto M
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fv
	if fv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
M:
	if aQ == 0 {
		goto N
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fw {
		goto N
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fx
	if fx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
N:
	if aP == 0 {
		goto O
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fy {
		goto O
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fz
	if fz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
O:
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bn == 0 {
		goto as
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	if iK == au {
		goto as
	}
	iL = m.Env.PyException_SetTraceback(m, bn, au)
	a = m.M
as:
	bo = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	*(*int32)(unsafe.Add(a, uint32(aN)+88)) = bn
	if bo == 0 {
		goto P
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fA {
		goto P
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fB
	if fB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
P:
	if bm == 0 {
		goto Q
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fC {
		goto Q
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fD
	if fD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
Q:
	if au == 0 {
		goto R
	}
	fE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fE {
		goto R
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fF
	if fF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
R:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
	fG = fc
	fH = fd
	fI = bp
bH:
	cq = 0
	af = cq
	ag = fG
	ah = cq
	ai = fH
	aj = fI
	ak = cq
S:
	fJ = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = V
	if bq == 0 {
		goto T
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fK {
		goto T
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fL
	if fL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
T:
	if I == 0 {
		goto U
	}
	fM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fM {
		goto U
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fN
	if fN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
U:
	aR = 0
	if J == aR {
		g = af
		q = ag
		r = c
		s = f
		t = j
		u = e
		h = ah
		v = ai
		w = aR
		x = aj
		y = ak
		z = l
		A = k
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		g = af
		q = ag
		r = c
		s = f
		t = j
		u = e
		h = ah
		v = ai
		w = aR
		x = aj
		y = ak
		z = l
		A = k
		goto a
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		g = af
		q = ag
		r = c
		s = f
		t = j
		u = e
		h = ah
		v = ai
		w = aR
		x = aj
		y = ak
		z = l
		A = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	g = af
	q = ag
	r = c
	s = f
	t = j
	u = e
	h = ah
	v = ai
	w = aR
	x = aj
	y = ak
	z = l
	A = k
	goto a
bu:
	dd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dd {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dd + 1
bI:
	bW = *(*int32)(unsafe.Add(a, uint32(U)+4))
	de = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < de {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = de + 1
bJ:
	hl = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	V = U
	I = bW
	J = hl
	goto bv
bw:
	hp = m.Env.PyObject_GetAttr(m, bN, df)
	a = m.M
	n = hp
	goto bx
h:
	fG = b4
	fH = ar
	fI = 0
	goto bH
at:
	aG = cd
	aH = d
	aI = fb
	aJ = 0
	goto i
au:
	is = m.G9
	if an == is {
		goto av
	}
	it = m.G10
	if an == it {
		goto av
	}
	iu = m.G5
	if an != iu {
		goto bK
	}
av:
	iv = m.G9
	eT = base.B2i32(an == iv)
bL:
	if eT != 0 {
		goto bM
	}
	S = ac
V:
	cj = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cj
	if cj != 0 {
		goto bN
	}
	e8 = 0
	g = e8
	q = be
	r = c
	s = f
	t = j
	u = e
	h = e8
	v = 2366
	w = ab
	x = bf
	y = bg
	z = l
	A = S
	goto a
by:
	hq = m.G9
	if n == hq {
		goto aw
	}
	hr = m.G10
	if n == hr {
		goto aw
	}
	hs = m.G5
	if n != hs {
		goto bO
	}
aw:
	ht = m.G9
	di = base.B2i32(n == ht)
bP:
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dj {
		goto ax
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dk
	if dk != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	if di == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	bX = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hu
	dl = b + 84
	a8 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[316])))
	bY = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[317])))
	if bY != hv {
		goto bQ
	}
	dm = 24
bR:
	dn = *(*int32)(unsafe.Add(a, uint32(a8+dm)))
	if dn == 0 {
		goto az
	}
	hy = m.T0[dn].(func(*base.Module, int32, int32, int32, int32) int32)(m, a8, dl, -2147483646, 0)
	a = m.M
	ay = hy
bS:
	if ay != 0 {
		goto bT
	}
	d1 = 2346
	goto bz
W:
	d0 = 0
	af = d0
	ag = b1
	ah = d0
	ai = b2
	aj = b3
	ak = aq
	goto S
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	b0 = 2345
	dY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dY {
		ar = b0
		goto g
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dZ
	if dZ != 0 {
		ar = b0
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	ar = b0
	goto g
bO:
	dh = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if dh < 0 {
		goto bU
	}
	di = dh
	goto bP
ay:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dq + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, hB, b+80, int32(-2147483645), int32(0))
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto aA
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	if ds != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	if aq != 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ar = 2347
	goto g
az:
	hz = m.Env.PyObject_VectorcallDict(m, a8, dl, int32(-2147483646), int32(0))
	a = m.M
	ay = hz
	goto bS
bQ:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+85)))
	if hw&8 == 0 {
		goto az
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bY)+28))
	dm = hx
	goto bR
bT:
	do = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < do {
		goto aB
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dp
	if dp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto ay
bW:
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dt + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	du = 0
	o = m.Env.PyObject_VectorcallMethod(m, hD, b+80, int32(-2147483646), du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto aC
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	if dw != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	if o == 0 {
		b1 = du
		b2 = 2359
		b3 = 0
		goto W
	}
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
	hE = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[320])))
	hF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if dz == dx {
		goto bY
	}
	hG = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, e, dy)
	a = m.M
	i = hG
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	dA = 2360
	a9 = 0
	if i == a9 {
		b1 = a9
		b2 = dA
		b3 = o
		goto W
	}
	dB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dB {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dB + 1
b0:
	dC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hI = m.G11
	hJ = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[321])))
	if dC == hI {
		goto b1
	}
	hK = m.G33
	if dC != hK {
		goto b2
	}
b1:
	hL = Fn11952(m, o, dD)
	a = m.M
	W = hL
b3:
	if W != 0 {
		goto b4
	}
	af = 0
	ag = a9
	ah = i
	ai = 2361
	aj = o
	ak = aq
	goto S
bY:
	hH = m.Env.PyObject_GetAttr(m, e, dy)
	a = m.M
	i = hH
	goto bZ
b2:
	hM = m.Env.PyObject_GetItem(m, o, dD)
	a = m.M
	W = hM
	goto b3
b4:
	dE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hN = m.G11
	hO = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[322])))
	if dE == hN {
		goto b5
	}
	hP = m.G33
	if dE != hP {
		goto b6
	}
b5:
	hQ = Fn11952(m, o, dF)
	a = m.M
	X = hQ
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	if X != 0 {
		goto b8
	}
	af = W
	ag = a9
	ah = i
	ai = 2361
	aj = o
	ak = aq
	goto S
b6:
	hR = m.Env.PyObject_GetItem(m, o, dF)
	a = m.M
	X = hR
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	bZ = m.Env.PyObject_VectorcallMethod(m, hT, b+80, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	dG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dG {
		goto aD
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dH
	if dH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aD:
	dI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dI {
		goto aE
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dJ
	if dJ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aE:
	dK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dK {
		goto aF
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dL
	if dL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aF:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		goto aG
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aG:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dP
	if bZ == dP {
		b1 = dM
		b2 = dA
		b3 = o
		goto W
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dQ
	if I == dQ {
		goto X
	}
	dR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dR {
		goto X
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dS
	if dS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
X:
	if V == 0 {
		goto Y
	}
	dT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dT {
		goto Y
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dU
	if dU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Y:
	dV = 0
	if J == dV {
		goto Z
	}
	dW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dW {
		goto Z
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dX
	if dX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	be = dV
	ab = bZ
	bf = o
	bg = aq
	ac = k
	goto au
bA:
	hX = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+84))
	if -1 < hY {
		goto j
	}
	if -1 < d3 {
		goto j
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if hZ&1073741824 == 0 {
		goto j
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if h0&64 == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if b5 == 0 {
		goto b9
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if d4 < 1 {
		goto h
	}
	b6 = b5 + 16
	d5 = d4
ca:
	h1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if h1 == P {
		goto H
	}
	d6 = d5 + -1
	if d6 == 0 {
		goto h
	}
	b6 = b6 + 4
	d5 = d6
	goto ca
j:
	h3 = m.Env.PyErr_GivenExceptionMatches(m, Y, P)
	a = m.M
	b8 = h3
	goto ap
b9:
	b7 = Y
cb:
	if b7 == 0 {
		goto cc
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b7)+128))
	if d7 != P {
		b7 = d7
		goto cb
	}
	goto H
cc:
	h2 = m.G18
	b8 = base.B2i32(P == h2)
	goto ap
bC:
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[313])))
	d = Fn11629(m, Z, h7)
	a = m.M
	if d == 0 {
		ee = 0
		aG = Z
		aH = ee
		aI = ec
		aJ = ee
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
	if az == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	ef = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ef {
		goto aH
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eg
	if eg != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aH:
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eh {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eh + 1
cd:
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h9 = m.G21
	if h8 == h9 {
		goto ce
	}
	aa = d
	ba = -2147483645
	bb = b + 80 | 4
	aC = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	ia = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ia
	Q = Fn11635(m, aa, bb, ba)
	a = m.M
	Fn11604(m, aC)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < em {
		goto aI
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = en
	if en != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aI:
	cb = 2352
	cc = 0
	if Q == cc {
		ck = d
		cl = cb
		cm = cc
		goto aq
	}
	ib = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[324])))
	ic = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if ep == 0 {
		goto cf
	}
	id = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, Q, eo)
	a = m.M
	as = id
cg:
	if as != 0 {
		goto ch
	}
	aK = 0
	fc = d
	aL = Q
	fd = cb
	aM = cc
	goto bD
ce:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ei {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ei + 1
ci:
	ej = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ej {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ej + 1
cj:
	b9 = 4
	ca = b + 80
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		aa = aA
		ba = b9
		bb = ca
		aC = aB
		goto ab
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = el
	if el != 0 {
		aa = aA
		ba = b9
		bb = ca
		aC = aB
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aa = aA
	ba = b9
	bb = ca
	aC = aB
	goto ab
cf:
	ie = m.Env.PyObject_GetAttr(m, Q, eo)
	a = m.M
	as = ie
	goto cg
ch:
	eq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eq {
		goto aJ
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = er
	if er != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aJ:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	bc = Fn11635(m, ih, b+84, -2147483647)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < es {
		goto aK
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = et
	if et != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aK:
	if bc == 0 {
		fb = cb
		goto at
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eu {
		goto aL
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ev
	if ev != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aL:
	bd = 2354
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[305])))
	R = Fn11624(m, ij)
	a = m.M
	if R == 0 {
		fb = bd
		goto at
	}
	ik = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[306])))
	il = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if ex == 0 {
		goto ck
	}
	im = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, R, ew)
	a = m.M
	F = im
cl:
	if F == 0 {
		aG = cd
		aH = d
		aI = bd
		aJ = R
		goto i
	}
	ey = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ey {
		goto aM
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ez
	if ez != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aM:
	eA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eA {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eA + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	eB = 0
	at = m.Env.PyObject_VectorcallMethod(m, ip, b+80, int32(-2147483646), eB)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eC {
		goto ac
	}
	ce = eC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ce
	if ce != 0 {
		eE = ce
		goto cn
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eD {
		goto ac
	}
	eE = eD
cn:
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eF
	if eF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ac:
	if at == 0 {
		ck = d
		cl = bd
		cm = eB
		goto aq
	}
	cf = 0
	eG = Fn11817(m, at, 1, cf)
	a = m.M
	if eG == cf {
		aG = at
		aH = d
		aI = bd
		aJ = cf
		goto i
	}
	eH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eH {
		goto aN
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eI
	if eI != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aN:
	eJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eJ {
		goto aO
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eK
	if eK != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aO:
	eL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eL {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eL + 1
co:
	eM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eM {
		goto aP
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eN
	if eN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aP:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11604(m, iq)
	a = m.M
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eP {
		goto aQ
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eQ
	if eQ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aQ:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg
	ir = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn11604(m, ir)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cg
	Fn11628(m, ax, I, V, J)
	a = m.M
	be = d
	ab = l
	bf = eO
	bg = cg
	ac = eG
	goto au
ck:
	in = m.Env.PyObject_GetAttr(m, R, ew)
	a = m.M
	F = in
	goto cl
k:
	g = 0
	q = be
	r = c
	s = f
	t = j
	u = e
	h = bi
	v = bj
	w = ab
	x = bf
	y = bg
	z = l
	A = ac
	goto a
bK:
	eR = 0
	eS = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	if eR <= eS {
		eT = eS
		goto bL
	}
	bi = eR
	bj = 2363
	goto k
ad:
	bi = 0
	bj = 2364
	goto k
bM:
	iw = m.G1
	aD = m.Env.PyObject_Str(m, an)
	a = m.M
	if aD == 0 {
		eU = 0
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = eU
		bi = eU
		bj = 2364
		goto k
	}
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[325])))
	iy = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	iz = m.G27
	if iy != iz {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD
	ad = aD
cq:
	iA = m.G1
	aE = m.Env.PyObject_Str(m, ac)
	a = m.M
	if aE != 0 {
		goto cr
	}
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eV
	bi = eV
	bj = 2364
	goto k
cp:
	ch = Fn11862(m, aD, ix)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	if ch == 0 {
		goto ad
	}
	ad = ch
	goto cq
cr:
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[325])))
	iC = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	iD = m.G27
	if iC != iD {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	ae = aE
ct:
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	eW = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	iG = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	eY = 25
	eZ = 31
	e0 = 2
	e1 = 7
	aF = Fn11863(m, b+80, 3, iG+iH+1, eX<<(uint(eY)%32)>>(uint(eZ)%32)+int32(uint32(eX)>>(uint(e0)%32))&e1|(eW<<(uint(eY)%32)>>(uint(eZ)%32)+int32(uint32(eW)>>(uint(e0)%32))&e1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	if aF == 0 {
		goto ad
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e2 {
		goto aR
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e3
	if e3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e4 {
		goto aS
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e5
	if e5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e6 {
		S = aF
		goto V
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e7
	if e7 != 0 {
		S = aF
		goto V
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	S = aF
	goto V
cs:
	ci = Fn11862(m, aE, iB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ci
	if ci == 0 {
		goto ad
	}
	ae = ci
	goto ct
bN:
	e9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e9 {
		bh = cj
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = e9 + 1
	iI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bh = iI
cu:
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = S
	fa = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fa {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = fa + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(bh)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aS = bh
	aT = be
	aU = c
	aV = f
	aW = j
	aX = e
	aY = ab
	aZ = bf
	a0 = bg
	a1 = l
	a2 = S
	goto a1
bF:
	co = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fn {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fn + 1
cw:
	aO = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aO != 0 {
		goto cx
	}
	cp = 0
aT:
	fq = N
	aP = cp
	aQ = co
	goto bG
cx:
	fo = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fo {
		cp = aO
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fo + 1
	cp = aO
	goto aT
}
